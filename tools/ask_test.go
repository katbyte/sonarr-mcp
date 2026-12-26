package tools

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/katbyte/sonarr-mcp/sdk/sonarr"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// askingSession is a session of every tool, chosen by opts, to a client that answers each question it is asked with reply. asked is what it has
// been asked so far.
func askingSession(t *testing.T, f *fakeServer, opts Options, reply string) (cs *mcp.ClientSession, asked func() []string) {
	t.Helper()

	client, err := sonarr.New(f.srv.URL, "k")
	if err != nil {
		t.Fatal(err)
	}
	client.Client.HTTPClient = f.srv.Client()
	srv := newServer()
	opts.Toolsets = []string{"all"}
	if _, err := RegisterAll(srv, client, opts); err != nil {
		t.Fatal(err)
	}

	st, ct := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(context.Background(), st, nil); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var questions []string
	answer := func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		mu.Lock()
		defer mu.Unlock()
		questions = append(questions, req.Params.Message)

		return &mcp.ElicitResult{Action: reply}, nil
	}
	cs, err = mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, &mcp.ClientOptions{ElicitationHandler: answer}).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	return cs, func() []string {
		mu.Lock()
		defer mu.Unlock()

		return slices.Clone(questions)
	}
}

// With Ask, each call of a tool that changes runs only once the person at the client says yes to it, and a tool that only reads is not asked about.
func TestAsk(t *testing.T) {
	t.Parallel()

	for _, reply := range []string{"accept", "decline", "cancel"} {
		t.Run(reply, func(t *testing.T) {
			t.Parallel()

			f := newFakeServer(t)
			f.answer(t, "GET /api/v3/tag", []any{})
			f.answer(t, "GET /api/v3/tag/detail", []any{})
			f.answer(t, "GET /api/v3/series", []any{})
			f.mux.HandleFunc("POST /api/v3/tag", keeper(t, 3))
			cs, asked := askingSession(t, f, Options{EnableWrite: true, Ask: true}, reply)

			mustCall(t, cs, "tag_list", nil)
			if got := asked(); len(got) != 0 {
				t.Errorf("a tool that only reads asked %q", got)
			}

			out, failed := callTool(t, cs, "tag_create", map[string]any{"label": "Anime"})
			got := asked()
			if len(got) != 1 || !strings.Contains(got[0], "tag_create") || !strings.Contains(got[0], "Anime") {
				t.Errorf("the question = %q, want one naming the tool and what it was called with", got)
			}
			sent := len(f.sent(http.MethodPost, "/api/v3/tag"))
			if reply == "accept" {
				if failed != "" || sent != 1 || out["label"] != "anime" {
					t.Errorf("said yes: %v %q, %d sent, want the tag made", out, failed, sent)
				}
				return
			}
			if !strings.Contains(failed, "did not say yes") || sent != 0 {
				t.Errorf("said %s: %q, %d sent, want it refused and nothing sent", reply, failed, sent)
			}
		})
	}
}

// The question shows what a call was given with its credentials blanked, those under a name that does not say so too; a call that only shows what
// it would do is not asked about; the risk is this call's own; and a client that cannot ask its user is refused a tool that asks.
func TestAskShowsNoCredentialAndNeedsAClientThatAsks(t *testing.T) {
	t.Parallel()

	f := newFakeServer(t)
	cs, asked := askingSession(t, f, Options{EnableWrite: true, Ask: true, EnableDelete: true}, "decline")
	mustFail(t, cs, "config_edit", map[string]any{"section": "host", "set": map[string]any{"apiKey": "not-for-showing", "port": 8990}, "confirm": true})
	mustFail(t, cs, "notification_edit", map[string]any{"which": "Discord", "settings": map[string]any{"webHookUrl": "https://discord.test/api/webhooks/1/not-for-showing", "username": "Sonarr"}})
	got := asked()
	if len(got) != 2 || !strings.Contains(got[0], "set.apiKey: (hidden)") || !strings.Contains(got[0], "set.port: 8990") || !strings.Contains(got[0], "cut this server off") || !strings.Contains(got[1], "settings.webHookUrl: (hidden)") || !strings.Contains(got[1], "settings.username: Sonarr") {
		t.Errorf("the questions = %q, want what each call sets", got)
	}
	for _, q := range got {
		if strings.Contains(q, "not-for-showing") {
			t.Errorf("a question shows a credential: %q", q)
		}
	}

	// a dry run, a delete without confirm and a host change without confirm run unasked, and the calls they show go on to be asked about
	callTool(t, cs, "series_rename", map[string]any{"series": "Firefly", "dry_run": true})
	callTool(t, cs, "series_delete", map[string]any{"series": "Firefly", "delete_files": true})
	callTool(t, cs, "config_edit", map[string]any{"section": "Host", "set": map[string]any{"port": 8990}})
	if after := asked(); len(after) != 2 {
		t.Errorf("a call that only shows what it would do was asked about: %q", after[2:])
	}

	asks := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"series_rename", map[string]any{"series": "Firefly"}, "Files are renamed on disk"},
		{"series_delete", map[string]any{"series": "Firefly", "confirm": true}, "run series_delete? The files stay on disk."},
		{"series_delete", map[string]any{"series": "Firefly", "confirm": true, "delete_files": true}, "run series_delete? It deletes the folder and every file in it."},
		{"config_edit", map[string]any{"section": "naming", "set": map[string]any{"renameEpisodes": true}}, "It can change or remove what is there"},
		{"config_edit", map[string]any{"section": "host", "set": map[string]any{"backupInterval": 7}, "confirm": true}, "It can change or remove what is there"},
	}
	for i, a := range asks {
		mustFail(t, cs, a.tool, a.args)
		if after := asked(); len(after) != 3+i || !strings.Contains(after[2+i], a.want) {
			t.Errorf("%s %v: the questions = %q, want one more saying %q", a.tool, a.args, after[2:], a.want)
		}
	}

	plain := session(t, f, Options{EnableWrite: true, Ask: true})
	if msg := mustFail(t, plain, "tag_create", map[string]any{"label": "anime"}); !strings.Contains(msg, "cannot ask its user") || len(f.sent(http.MethodPost, "/api/v3/tag")) != 0 {
		t.Errorf("a client that cannot ask = %q", msg)
	}
}
