package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/katbyte/sonarr-mcp/tools"
)

// options is the tool options a command line gives, with nothing in the environment or a settings file.
func options(t *testing.T, args ...string) (tools.Options, error) {
	t.Helper()

	f, err := load(t, t.TempDir(), nil, args...)
	if err != nil {
		t.Fatalf("load with %v: %v", args, err)
	}

	return f.ToolOptions()
}

// The binary registers core and nothing else unless asked, so a client that just points sonarr-mcp at a server does not spend thousands of tokens of
// context on tools it will not call, and none of them changes anything.
func TestDefaultToolsetsIsCore(t *testing.T) {
	t.Parallel()

	opts, err := options(t)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(opts.Toolsets, []string{"core"}) || opts.EnableWrite || opts.EnableDelete || opts.Ask {
		t.Errorf("with nothing asked for = %+v; want [core], only reading", opts)
	}

	got, err := tools.Describe(opts)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(got))
	for _, ti := range got {
		names = append(names, ti.Name)
		if ti.Kind != "read" {
			t.Errorf("%s is %s; the default set should never change Sonarr's state", ti.Name, ti.Kind)
		}
	}
	want := slices.Clone(tools.Toolsets["core"])
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("default registered %v, want %v", names, want)
	}
}

// An explicit --toolsets replaces the default rather than adding to it, and the other flags reach the options.
func TestExplicitToolsetsOverrideTheDefault(t *testing.T) {
	t.Parallel()

	opts, err := options(t, "--toolsets", "all", "--enable-write", "--enable-delete", "--ask", "--allow-tools", "a", "--deny-tools", "b")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(opts.Toolsets, []string{"all"}) || !opts.EnableWrite || !opts.EnableDelete || !opts.Ask || !slices.Equal(opts.Allow, []string{"a"}) || !slices.Equal(opts.Deny, []string{"b"}) {
		t.Errorf("options lost a flag: %+v", opts)
	}
}

// A session only reads unless --enable-write is given, and the deletes and asking need it, each refusal naming this tool's variable.
func TestOnlyReadingUnlessWritesAreEnabled(t *testing.T) {
	t.Parallel()

	for _, alone := range []string{"--enable-delete", "--ask"} {
		if _, err := options(t, alone); err == nil || !strings.Contains(err.Error(), alone+" needs --enable-write (SONARR_ENABLE_WRITE=true)") {
			t.Errorf("%s with writes off = %v", alone, err)
		}
	}
	if opts, err := options(t, "--enable-write"); err != nil || !opts.EnableWrite || opts.EnableDelete {
		t.Errorf("--enable-write = %+v, %v; want the writes and not the deletes", opts, err)
	}
}

// An allow list with no --toolsets is the whole of what loads, chosen from every tool, with the default core not put beside it: narrowed by core as
// well, --allow-tools essential loaded four of its five tools in silence. Beside --toolsets it adds the tools it names to the sets.
func TestAnAllowListChoosesFromEveryTool(t *testing.T) {
	t.Parallel()

	names := func(args ...string) []string {
		opts, err := options(t, append([]string{"--enable-write"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		list, err := tools.Describe(opts)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(list))
		for _, ti := range list {
			out = append(out, ti.Name)
		}

		return out
	}
	with := func(base []string, more ...string) []string {
		out := slices.Clone(base)
		for _, name := range more {
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
		slices.Sort(out)

		return out
	}
	want := slices.Clone(tools.EssentialTools)
	slices.Sort(want)

	if got := names("--allow-tools", "essential"); !slices.Equal(got, want) {
		t.Errorf("--allow-tools essential = %v, want %v", got, want)
	}
	if got := names("--allow-tools", "tag_*"); !slices.Equal(got, []string{"tag_create", "tag_list", "tag_rename"}) {
		t.Errorf("--allow-tools tag_* = %v", got)
	}

	// beside --toolsets it adds to them: the sets, and the tools named as well
	library := names("--toolsets", "library")
	if got := names("--toolsets", "library", "--allow-tools", "essential"); !slices.Equal(got, with(library, want...)) || !slices.Contains(got, "series_search") {
		t.Errorf("--toolsets library --allow-tools essential = %v, want %v", got, with(library, want...))
	}
	if got := names("--toolsets", "library", "--allow-tools", "task_list"); !slices.Equal(got, with(library, "task_list")) {
		t.Errorf("--toolsets library --allow-tools task_list = %v", got)
	}
}

// The tools command lists the sets in an order of its own, and a set left out of that order is a set whose tools it does not list.
func TestToolsListsEveryToolset(t *testing.T) {
	t.Parallel()

	for _, set := range tools.ToolsetNames() {
		if !slices.Contains(toolsetOrder, set) {
			t.Errorf("the tools command does not list the %s toolset", set)
		}
	}
}
