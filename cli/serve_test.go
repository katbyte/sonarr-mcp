package cli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/katbyte/go-kt/mcp/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	testToken  = "s3cret"
	testListen = ":8080"
	// testName is this tool's name, as an operator and a client are told it
	testName = "sonarr-mcp"
)

// serving is how this tool would serve with these flags: the names an operator and a client are told, beside what was typed.
func serving(t *testing.T, args ...string) server.Options {
	t.Helper()

	f, err := load(t, t.TempDir(), nil, args...)
	if err != nil {
		t.Fatal(err)
	}

	return f.Serve
}

// Serving itself is go-kt's, tested there. What is this tool's own is what it hands over: the flags, and the names an operator and a client are told.
func TestServeOptions(t *testing.T) {
	t.Parallel()

	if got, want := serving(t, "--listen", testListen, "--auth-token", testToken, "--allow-no-auth"), (server.Options{Listen: testListen, AuthToken: testToken, AllowNoAuth: true, Name: testName, EnvPrefix: "SONARR"}); got != want {
		t.Errorf("serving = %+v, want %+v", got, want)
	}
}

// The health probe has to stay outside the auth check, or a container with a token configured never becomes healthy; the MCP endpoint is behind it,
// and a client sent away is told whose token it lacks.
func TestServeRoutes(t *testing.T) {
	t.Parallel()

	srv := mcp.NewServer(&mcp.Implementation{Name: testName, Version: "test"}, nil)
	routes := server.Handler(srv, serving(t, "--auth-token", testToken))

	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, server.HealthPath, http.NoBody))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "ok" {
		t.Errorf("%s with a token configured = %d %q, want 200 ok", server.HealthPath, rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	routes.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, server.Path, strings.NewReader("{}")))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("%s without a token = %d, want 401", server.Path, rec.Code)
	}
	if got := rec.Header().Get("WWW-Authenticate"); !strings.Contains(got, "Bearer") || !strings.Contains(got, testName) {
		t.Errorf("WWW-Authenticate = %q, want a Bearer challenge naming sonarr-mcp", got)
	}
}

// --listen with no bearer token is an open port, so it is refused unless the operator said so in as many words, and the refusal names this tool's own
// variables.
func TestServeNeedsAnAuthToken(t *testing.T) {
	t.Parallel()

	if err := server.CheckAuth(serving(t, "--listen", testListen)); err == nil {
		t.Error("no token and no --allow-no-auth was not refused")
	} else if !strings.Contains(err.Error(), "SONARR_AUTH_TOKEN") || !strings.Contains(err.Error(), "SONARR_ALLOW_NO_AUTH") {
		t.Errorf("the refusal does not say how to fix it: %v", err)
	}
	if err := server.CheckAuth(serving(t, "--listen", testListen, "--allow-no-auth")); err != nil {
		t.Errorf("--allow-no-auth was refused: %v", err)
	}
	if err := server.CheckAuth(serving(t, "--listen", testListen, "--auth-token", testToken)); err != nil {
		t.Errorf("a token was refused: %v", err)
	}
}
