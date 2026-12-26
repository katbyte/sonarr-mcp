package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	coreTool = "series_get"
	cmdTools = "tools"
	cmdInfo  = "info"
)

// isolate keeps a developer's own settings out of a run: with a real Sonarr configured in ~/.sonarr-mcp or the environment, info would connect to it.
// A variable set to nothing is one not set.
func isolate(t *testing.T, home string) {
	t.Helper()

	t.Setenv("HOME", home)
	t.Chdir(t.TempDir())

	f := configureFlags(&cobra.Command{Use: toolName})
	f.flags.VisitAll(func(flag *pflag.Flag) { t.Setenv(f.from.EnvName(flag.Name), "") })
}

// run executes the command tree the binary builds, beside an empty home folder, and returns what it printed.
func run(t *testing.T, args ...string) (string, error) {
	t.Helper()

	return runAt(t, t.TempDir(), args...)
}

// runAt is run beside a home folder of the test's own, for one with a settings file in it.
func runAt(t *testing.T, home string, args ...string) (string, error) {
	t.Helper()

	isolate(t, home)

	root := Make()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()

	return out.String(), err
}

//nolint:paralleltest // the environment and the home folder are the process's, and run sets both
func TestMakeBuildsTheCommands(t *testing.T) {
	out, err := run(t, "--help")
	if err != nil {
		t.Fatalf("--help: %v", err)
	}
	for _, want := range []string{"serve", cmdInfo, "version", cmdTools} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing from --help:\n%s", want, out)
		}
	}

	out, err = run(t)
	if err != nil || !strings.Contains(out, "sonarr-mcp help") {
		t.Errorf("bare invocation = %q, %v", out, err)
	}
}

//nolint:paralleltest // the environment and the home folder are the process's, and run sets both
func TestVersionCommand(t *testing.T) {
	out, err := run(t, "version")
	if err != nil || !strings.HasPrefix(out, "sonarr-mcp ") {
		t.Errorf("version = %q, %v", out, err)
	}
}

// A command that talks to the server refuses to start without a server and token, before any connection is attempted.
//
//nolint:paralleltest // the environment and the home folder are the process's, and run sets both
func TestInfoNeedsConnectionParams(t *testing.T) {
	_, err := run(t, cmdInfo)
	if err == nil || !strings.Contains(err.Error(), "no Sonarr to reach: give --server (SONARR_SERVER) and --token (SONARR_TOKEN)") {
		t.Errorf("info with nothing configured = %v, want it to name both settings", err)
	}
	_, err = run(t, "serve", "--server", testServer)
	if err == nil || !strings.Contains(err.Error(), "no Sonarr to reach: give --token (SONARR_TOKEN)") {
		t.Errorf("serve with no token = %v, want it to name the token", err)
	}
}

// `sonarr-mcp tools` needs no server, so it has to work with nothing configured - which is also what makes it the one command a test can drive end to
// end.
//
//nolint:paralleltest // the environment and the home folder are the process's, and run sets both
func TestToolsCommand(t *testing.T) {
	out, err := run(t, cmdTools)
	if err != nil {
		t.Fatalf("tools: %v", err)
	}

	// the default is core, so those are listed and nothing else is
	for _, want := range []string{"core", "server_info", "series_list", coreTool} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from `tools`:\n%s", want, out)
		}
	}
	if strings.Contains(out, "audit_missing_episodes") {
		t.Error("an audit tool is listed by default; the default is core")
	}
	// and it says how to get more
	for _, want := range []string{"toolsets:", "families:", "--toolsets all", "only tools that read are listed", "--enable-write", "--enable-delete"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from the footer:\n%s", want, out)
		}
	}
}

//nolint:paralleltest // the environment and the home folder are the process's, and run sets both
func TestToolsCommandToolsets(t *testing.T) {
	out, err := run(t, cmdTools, "--toolsets", "curation", "-q")
	if err != nil {
		t.Fatalf("tools --toolsets curation: %v", err)
	}
	lines := strings.Fields(out)
	if len(lines) < 20 {
		t.Errorf("curation listed %d tools, want the whole set", len(lines))
	}
	if !strings.Contains(out, "audit_missing_episodes") {
		t.Error("audit_missing_episodes missing from curation")
	}
	if !strings.Contains(out, coreTool) {
		t.Error("core was not included alongside curation")
	}

	// -q prints names only, so nothing should carry a description
	if strings.Contains(out, "read ") || strings.Contains(out, "Monitored ") {
		t.Errorf("-q printed more than names:\n%s", out)
	}

	// every tool listed only reads unless writes are enabled
	out, err = run(t, cmdTools, "--toolsets", "all")
	if err != nil {
		t.Fatalf("tools --toolsets all: %v", err)
	}
	if strings.Contains(out, " write ") || strings.Contains(out, "series_rename") || !strings.Contains(out, "only tools that read are listed") {
		t.Errorf("--toolsets all listed a tool that changes something, with writes not enabled:\n%s", out)
	}

	out, err = run(t, cmdTools, "--toolsets", "all", "--enable-write", "--enable-delete")
	if err != nil {
		t.Fatalf("tools --toolsets all: %v", err)
	}
	if !strings.Contains(out, "series_delete") || strings.Contains(out, "delete tools are hidden") {
		t.Errorf("--enable-delete did not list the delete tools:\n%s", out)
	}

	// --ask loads no tool itself: each write says it asks first, and a delete is there and asks only with --enable-delete
	out, err = run(t, cmdTools, "--toolsets", "all", "--enable-write", "--ask")
	if err != nil {
		t.Fatalf("tools --ask: %v", err)
	}
	if !strings.Contains(out, "write, asks") || strings.Contains(out, "series_delete") || !strings.Contains(out, "ask the person at the client before each call") {
		t.Errorf("--ask did not list the writes as asking, and the deletes as hidden:\n%s", out)
	}
	out, err = run(t, cmdTools, "--toolsets", "all", "--enable-write", "--ask", "--enable-delete")
	if err != nil {
		t.Fatalf("tools --ask --enable-delete: %v", err)
	}
	if !strings.Contains(out, "delete, asks") {
		t.Errorf("--ask --enable-delete did not list the deletes as asking:\n%s", out)
	}

	// with nothing that changes there is nothing to ask about
	if _, err := run(t, cmdTools, "--ask"); err == nil || !strings.Contains(err.Error(), "--ask needs --enable-write") {
		t.Errorf("--ask = %v, want it refused saying it needs --enable-write", err)
	}
}

//nolint:paralleltest // the environment and the home folder are the process's, and run sets both
func TestToolsCommandRejectsAnUnknownToolset(t *testing.T) {
	_, err := run(t, cmdTools, "--toolsets", "nope")
	if err == nil {
		t.Fatal("an unknown toolset should fail the command")
	}
	if !strings.Contains(err.Error(), "curation") {
		t.Errorf("the error should name the valid sets: %v", err)
	}
}

// Every command that reads a setting reads the settings file, and stops on one that is wrong. One that reads none still runs beside it.
//
//nolint:paralleltest // the environment and the home folder are the process's, and run sets both
func TestCommandsReadTheSettingsFile(t *testing.T) {
	home := t.TempDir()
	write(t, home, ".sonarr-mcp", "TOOLSETS=curation\n")
	out, err := runAt(t, home, cmdTools, "-q")
	if listed := strings.Fields(out); err != nil || !slices.Contains(listed, "audit_all") {
		t.Errorf("tools beside a file naming the curation set listed %v, %v", listed, err)
	}

	// a file in the folder the tool is started in is not read: isolate starts it in an empty one, so write one there
	isolate(t, t.TempDir())
	write(t, ".", ".sonarr-mcp", "TOOLSETS=curation\n")
	root := Make()
	var here bytes.Buffer
	root.SetOut(&here)
	root.SetArgs([]string{cmdTools, "-q"})
	if err := root.Execute(); err != nil || slices.Contains(strings.Fields(here.String()), "audit_all") {
		t.Errorf("a settings file in the folder started in was read: %v\n%s", err, here.String())
	}

	wrong := t.TempDir()
	path := write(t, wrong, ".sonarr-mcp", "SERVER="+testServer+"\nREAD_ONLY=true\n")
	for _, args := range [][]string{{cmdTools}, {cmdInfo}, {"serve"}} {
		if _, err := runAt(t, wrong, args...); err == nil || !strings.Contains(err.Error(), "READ_ONLY in "+path+" names no setting") {
			t.Errorf("%v beside a file with a name that is no setting = %v, want the start stopped", args, err)
		}
	}
	if out, err := runAt(t, wrong, "version"); err != nil || !strings.HasPrefix(out, "sonarr-mcp ") {
		t.Errorf("version beside a wrong settings file = %q, %v", out, err)
	}
}

// A choice of plain http that contradicts itself is refused before anything is reached: both switches, where the list narrows nothing, or a server
// listed that is https already.
//
//nolint:paralleltest // the environment and the home folder are the process's, and run sets both
func TestContradictoryPlainHTTPIsRefused(t *testing.T) {
	for want, args := range map[string][]string{
		"narrows nothing":                         {"--allow-http", "--allow-http-for", plainAt},
		"lists an address that is not plain http": {"--allow-http-for", testServer},
	} {
		if _, err := run(t, append([]string{cmdInfo, "--server", plainServer, "--token", "a-key"}, args...)...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("info %v = %v, want it refused as one that %s", args, err, want)
		}
	}
}
