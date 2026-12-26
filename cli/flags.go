package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/katbyte/go-kt/clog"
	"github.com/katbyte/go-kt/mcp/registry"
	"github.com/katbyte/go-kt/mcp/server"
	"github.com/katbyte/go-kt/settings"
	"github.com/katbyte/pandorest/client"
	"github.com/katbyte/sonarr-mcp/sdk/sonarr"
	"github.com/katbyte/sonarr-mcp/tools"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	toolName = "sonarr-mcp"
	// envPrefix starts every environment variable the tool reads: SONARR_SERVER for --server
	envPrefix = "SONARR"
)

// FlagData is every setting the tool takes. The command line fills what was typed, and load the rest from the environment and the settings file.
type FlagData struct {
	Server string
	Token  string
	// Plain is whether Sonarr may be reached over plain http: anywhere, or at the addresses named
	Plain settings.PlainHTTP

	// Tools is which tools a session gets and Serve is how the server is reached: the settings every server shares, declared by go-kt
	Tools registry.Selection
	Serve server.Options

	// flags holds every setting, and from says where one not typed comes from
	flags *pflag.FlagSet
	from  settings.From
}

func configureFlags(root *cobra.Command) *FlagData {
	pflags := root.PersistentFlags()
	f := &FlagData{Plain: settings.PlainHTTP{Server: "Sonarr", Secret: "the API key"}, Serve: server.Options{Name: toolName, EnvPrefix: envPrefix}, flags: pflags, from: settings.From{Prefix: envPrefix, File: "." + toolName}}

	pflags.StringVarP(&f.Server, "server", "s", "", "Sonarr's url, with its URL base if it has one, e.g. https://nas:8989")
	pflags.StringVarP(&f.Token, "token", "t", "", "the Sonarr API key, from Settings → General → Security (consider exporting to SONARR_TOKEN instead)")
	settings.PlainHTTPFlags(pflags, &f.Plain)

	registry.Flags(pflags, &f.Tools, "groups of tools to register: all, "+strings.Join(toolsetOrder, ", ")+" (core by default, and always included), or a resource family like series")
	server.Flags(pflags, &f.Serve)
	settings.Flags(pflags, f.from)

	return f
}

// load fills every setting not typed on the command line from the environment, or else from the settings file. A command that reads a setting calls
// it first; one that reads none, as version, still runs beside a settings file that is wrong. A setting that is wrong is said alone, with no list of
// every flag after it.
func (f *FlagData) load(cmd *cobra.Command) error {
	if err := settings.Load(f.flags, f.from); err != nil {
		cmd.SilenceUsage = true

		return err
	}

	return nil
}

// connection fills the settings, and refuses a start with no Sonarr to reach, before anything tries to talk to it.
func (f *FlagData) connection(cmd *cobra.Command) error {
	if err := f.load(cmd); err != nil {
		return err
	}

	var missing []string
	if f.Server == "" {
		missing = append(missing, "--server ("+envPrefix+"_SERVER)")
	}
	if f.Token == "" {
		missing = append(missing, "--token ("+envPrefix+"_TOKEN)")
	}
	if len(missing) > 0 {
		cmd.SilenceUsage = true

		return fmt.Errorf("no Sonarr to reach: give %s", strings.Join(missing, " and "))
	}

	if err := f.Plain.Check(f.from); err != nil {
		cmd.SilenceUsage = true

		return err
	}

	return nil
}

// NewClient is the client for the configured Sonarr. What it sends and is sent goes to the log at trace (SONARR_LOG=trace), with the API key hidden.
func (f *FlagData) NewClient() (*sonarr.Client, error) {
	opts := []client.Option{client.WithLog(clog.Log)}
	if f.Plain.Allow {
		opts = append(opts, client.WithPlainHTTP())
	}
	if len(f.Plain.For) > 0 {
		opts = append(opts, client.WithPlainHTTPFor(f.Plain.For...))
	}

	c, err := sonarr.New(f.Server, f.Token, opts...)
	if errors.Is(err, client.ErrPlainHTTP) {
		return nil, fmt.Errorf("%w; %s", err, f.Plain.Hint(f.from, f.Server))
	}

	return c, err
}

// DefaultToolsets is what the binary registers when neither --toolsets nor --allow-tools is given: enough to find things and read them. Every tool's
// definition is spent from a client's context before a question is asked, so the rest is asked for with --toolsets, or --toolsets all for everything.
var DefaultToolsets = []string{"core"}

// ToolOptions maps the flags onto the tool registration options. An allow list with no --toolsets is the whole of what loads: it already says which
// tools, so the default set is not put beside it. Beside --toolsets it adds the tools it names to the sets.
//
// A session only reads unless --enable-write says otherwise, as a wrong change can lose a library. The deletes and asking need it too.
func (f *FlagData) ToolOptions() (tools.Options, error) {
	if err := f.Tools.Check(envPrefix); err != nil {
		return tools.Options{}, err
	}
	sel := f.Tools.WithDefaultSets(DefaultToolsets...)

	return tools.Options{
		EnableWrite:  sel.EnableWrite,
		EnableDelete: sel.EnableDelete,
		Ask:          sel.Ask,
		Toolsets:     sel.Toolsets,
		Allow:        sel.Allow,
		Deny:         sel.Deny,
	}, nil
}
