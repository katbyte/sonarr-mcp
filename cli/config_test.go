package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/katbyte/pandorest/client"
	"github.com/spf13/cobra"
)

const (
	testServer  = "https://nas:8989"
	testTool    = "series_get"
	denyDeletes = "*_delete"
	testBearer  = "bearer"
	// plainServer is a Sonarr on another machine over plain http, and plainAt where it is
	plainServer = "http://nas:8989"
	plainAt     = "nas:8989"
)

// load reads a command line as the binary does and fills the rest of the settings from the environment given and the settings file in home. Reading
// the settings is go-kt's and tested there; what is tested here is that every setting of this tool is read that way.
func load(t *testing.T, home string, env map[string]string, args ...string) (*FlagData, error) {
	t.Helper()

	root := &cobra.Command{Use: toolName}
	f := configureFlags(root)
	f.from.Home = home
	f.from.Getenv = func(name string) (string, bool) {
		value, set := env[name]

		return value, set
	}
	if err := root.ParseFlags(args); err != nil {
		t.Fatalf("ParseFlags: %v", err)
	}

	err := f.load(root)

	return f, err
}

func write(t *testing.T, dir, name, body string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

// A flag beats the environment, and the environment the settings file, for this tool's own settings and the ones every server shares.
func TestSettingsComeFromFlagsTheEnvironmentAndTheHomeFile(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	write(t, home, ".sonarr-mcp", "SERVER=https://from-file\nTOKEN=from-file\nallow-http=true\nALLOW_HTTP_FOR=nas:8989, http://box\nENABLE_WRITE=true\nSONARR_ASK=true\nTOOLSETS=curation, admin\nLISTEN=:1\nAUTH_TOKEN=from-file\nALLOW_NO_AUTH=true\n")

	f, err := load(t, home, map[string]string{"SONARR_SERVER": "https://from-env", "SONARR_AUTH_TOKEN": testBearer, "SONARR_ENABLE_DELETE": "true", "SONARR_DENY_TOOLS": denyDeletes}, "--server", testServer, "--allow-tools", testTool)
	if err != nil {
		t.Fatal(err)
	}
	if f.Server != testServer || f.Token != "from-file" || !f.Plain.Allow || !slices.Equal(f.Plain.For, []string{plainAt, "http://box"}) {
		t.Errorf("this tool's settings = %+v", f)
	}
	if !f.Tools.EnableWrite || !f.Tools.EnableDelete || !f.Tools.Ask || !slices.Equal(f.Tools.Toolsets, []string{"curation", "admin"}) || !slices.Equal(f.Tools.Allow, []string{testTool}) || !slices.Equal(f.Tools.Deny, []string{denyDeletes}) {
		t.Errorf("which tools = %+v", f.Tools)
	}
	if f.Serve.Listen != ":1" || f.Serve.AuthToken != testBearer || !f.Serve.AllowNoAuth || f.Serve.Name != toolName || f.Serve.EnvPrefix != envPrefix {
		t.Errorf("how it serves = %+v", f.Serve)
	}
}

// With no settings file and nothing in the environment, nothing is set: the tool only reads, over stdio. Each setting has one name in the
// environment, so another Sonarr tool's names, or a setting that is gone, set nothing.
func TestNothingIsSetByDefault(t *testing.T) {
	t.Parallel()

	f, err := load(t, t.TempDir(), map[string]string{"SONARR_URL": "https://other", "SONARR_API_KEY": "other", "SONARR_READ_ONLY": "true"})
	if err != nil {
		t.Fatal(err)
	}
	if f.Server != "" || f.Token != "" || f.Plain.Allow || f.Plain.For != nil || f.Tools.EnableWrite || f.Tools.EnableDelete || f.Tools.Ask || f.Serve.Listen != "" || f.Serve.AllowNoAuth {
		t.Errorf("flags = %+v, want nothing set", f)
	}
}

// --config names a settings file to read in place of the one in home, and a name in either that is no setting stops the start. --read-only was a
// setting once: a file that still holds it is told so, and not quietly left to do nothing.
func TestTheSettingsFile(t *testing.T) {
	t.Parallel()

	home, elsewhere := t.TempDir(), t.TempDir()
	write(t, home, ".sonarr-mcp", "SERVER=https://from-home\nTOKEN=from-home\n")
	named := write(t, elsewhere, "work", "SERVER=https://from-named\n")

	for name, how := range map[string]struct {
		env  map[string]string
		args []string
	}{
		"the flag":     {nil, []string{"--config", named}},
		"the variable": {map[string]string{"SONARR_CONFIG": named}, nil},
	} {
		if f, err := load(t, home, how.env, how.args...); err != nil || f.Server != "https://from-named" || f.Token != "" {
			t.Errorf("a file named by %s: server %q, token set %t, %v; want the named file alone", name, f.Server, f.Token != "", err)
		}
	}

	const key = "Q_CFNjTuj7aj-not-a-real-token"
	for name, body := range map[string]string{"READ_ONLY": "SERVER=" + testServer + "\nREAD_ONLY=true\n", "API_TOKEN": "API_TOKEN=" + key + "\n"} {
		wrong := t.TempDir()
		path := write(t, wrong, ".sonarr-mcp", body)
		if _, err := load(t, wrong, nil); err == nil || !strings.Contains(err.Error(), name+" in "+path+" names no setting") || strings.Contains(err.Error(), key) {
			t.Errorf("a file holding %s: %v, want the start stopped naming it and the file, and never the value", name, err)
		}
	}
}

// NewClient is where a malformed server or API key is caught, before anything tries to talk to Sonarr.
func TestNewClientValidation(t *testing.T) {
	t.Parallel()

	if _, err := (&FlagData{}).NewClient(); err == nil {
		t.Error("a client with no server should be refused")
	}
	if _, err := (&FlagData{Server: testServer}).NewClient(); err == nil {
		t.Error("a client with no API key should be refused")
	}
	if _, err := (&FlagData{Server: "nas:8989", Token: "t"}).NewClient(); err == nil {
		t.Error("a server with no scheme should be refused")
	}
	if _, err := (&FlagData{Server: testServer, Token: "t"}).NewClient(); err != nil {
		t.Errorf("a complete configuration was refused: %v", err)
	}
}

// A Sonarr reached over plain http is refused, as the key would cross the network where anything on the way can read it, and the refusal says how to
// allow it: for this server alone, or for any. One on this machine needs nothing said.
func TestPlainHTTPIsRefusedUnlessAllowed(t *testing.T) {
	t.Parallel()

	const key = "a-key"
	reach := func(server string, args ...string) error {
		f, err := load(t, t.TempDir(), nil, append([]string{"--server", server, "--token", key}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.NewClient()

		return err
	}

	err := reach(plainServer)
	if !errors.Is(err, client.ErrPlainHTTP) || !strings.Contains(err.Error(), "--allow-http-for "+plainAt+" (SONARR_ALLOW_HTTP_FOR) allows this server alone, or --allow-http (SONARR_ALLOW_HTTP=true) any") || strings.Contains(err.Error(), key) {
		t.Errorf("plain http = %v, want it refused, saying how to allow it", err)
	}
	if err := reach(plainServer, "--allow-http"); err != nil {
		t.Errorf("plain http with --allow-http = %v", err)
	}

	// --allow-http-for allows the servers it names, by host and port, and no other
	for _, named := range []string{plainAt, "http://NAS:8989/sonarr"} {
		if err := reach(plainServer, "--allow-http-for", named); err != nil {
			t.Errorf("plain http with --allow-http-for %s = %v", named, err)
		}
	}
	if err := reach("http://other:8989", "--allow-http-for", plainAt); !errors.Is(err, client.ErrPlainHTTP) {
		t.Errorf("plain http to a server --allow-http-for does not name = %v, want it refused", err)
	}
	if err := reach("http://127.0.0.1:8989"); err != nil {
		t.Errorf("plain http on this machine = %v", err)
	}
}
