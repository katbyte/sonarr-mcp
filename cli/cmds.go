// Package cli implements the sonarr-mcp command line interface: the commands, the settings each takes, and the MCP server exposing Sonarr's library,
// download and audit tools to AI clients.
package cli

import (
	"fmt"
	"strings"

	"github.com/katbyte/go-kt/text"
	"github.com/katbyte/go-kt/version"
	"github.com/katbyte/sonarr-mcp/sdk/sonarr"
	"github.com/katbyte/sonarr-mcp/tools"
	"github.com/spf13/cobra"
)

// toolsetOrder is how `sonarr-mcp tools` lists the sets: the base first, then the job most sessions are for.
var toolsetOrder = []string{"core", "curation", "library", "admin", "settings"}

// Make is the command tree the binary runs. The settings are made here and handed to each command, which reads them before it runs.
func Make() *cobra.Command {
	root := &cobra.Command{
		Use:   "sonarr-mcp [command]",
		Short: "sonarr-mcp is an MCP server and CLI that audits a Sonarr library and fixes what it finds",
		Long: `An MCP server (and CLI) for Sonarr: find what is wrong with a TV library - episodes
missing or below cutoff, downloads stuck or failing, files and folders Sonarr has lost track
of, profiles and settings that do nothing - and fix it, from an AI client such as Claude Code.
Complete documentation is available at https://github.com/katbyte/sonarr-mcp`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Run \"sonarr-mcp help\" for more information about available sonarr-mcp commands.")
			return nil
		},
	}
	f := configureFlags(root)

	root.AddCommand(&cobra.Command{
		Use:           "version",
		Short:         "Print the version number of sonarr-mcp",
		Long:          `Print the version number of sonarr-mcp`,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		Run: func(cmd *cobra.Command, _ []string) {
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "sonarr-mcp "+version.Version)
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "tools",
		Short: "List the tools and toolsets, and what the current flags would register",
		Long: `Lists every tool sonarr-mcp would register with the current flags, grouped by toolset,
with its kind (read, write or delete) and what it does.

Needs no server: it reports what would be registered, not what a server accepts.

  sonarr-mcp tools                                      # the default set (core)
  sonarr-mcp tools --toolsets all                       # every tool that only reads
  sonarr-mcp tools --toolsets curation --enable-write   # audits and the tools that fix what they find
  sonarr-mcp tools --toolsets all --enable-write --ask  # every tool but the deletes, each that changes asking first
  sonarr-mcp tools -q                                   # names only`,
		Args:          cobra.NoArgs,
		PreRunE:       func(cmd *cobra.Command, _ []string) error { return f.load(cmd) },
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			out := cmd.OutOrStdout()
			quiet, _ := cmd.Flags().GetBool("quiet")

			opts, err := f.ToolOptions()
			if err != nil {
				return err
			}
			list, err := tools.Describe(opts)
			if err != nil {
				return err
			}

			if quiet {
				for _, t := range list {
					_, _ = fmt.Fprintln(out, t.Name)
				}
				return nil
			}

			byset := map[string][]tools.ToolInfo{}
			for _, t := range list {
				byset[t.Toolset] = append(byset[t.Toolset], t)
			}
			counts := map[string]int{}
			asks := 0
			for _, t := range list {
				counts[t.Kind]++
				if t.Asks {
					asks++
				}
			}

			// a tool that asks the person first says so beside its kind
			width := 6
			if asks > 0 {
				width = 12
			}
			for _, set := range toolsetOrder {
				in := byset[set]
				if len(in) == 0 {
					continue
				}
				_, _ = fmt.Fprintf(out, "\n%s (%d)\n", set, len(in))
				for _, t := range in {
					kind := t.Kind
					if t.Asks {
						kind += ", asks"
					}
					_, _ = fmt.Fprintf(out, "  %-32s %-*s %s\n", t.Name, width, kind, text.FirstSentence(t.Description))
				}
			}
			_, _ = fmt.Fprintf(out, "\n%d tools: %d read, %d write, %d delete\n", len(list), counts["read"], counts["write"], counts["delete"])
			if asks > 0 {
				_, _ = fmt.Fprintf(out, "%d ask the person at the client before each call (--ask)\n", asks)
			}
			switch {
			case !opts.EnableWrite:
				_, _ = fmt.Fprintln(out, "only tools that read are listed; --enable-write registers the ones that change something, and --enable-delete beside it the ones that delete; --ask beside them has each ask the person at the client first")
			case !opts.EnableDelete:
				_, _ = fmt.Fprintln(out, "delete tools are hidden; --enable-delete registers them")
			}
			_, _ = fmt.Fprintf(out, "\ntoolsets: all, %s\n", strings.Join(tools.ToolsetNames(), ", "))
			_, _ = fmt.Fprintf(out, "families: %s\n", strings.Join(tools.FamilyNames(), ", "))
			_, _ = fmt.Fprintf(out, "select with --toolsets / SONARR_TOOLSETS; core is always included. Default is %s - use --toolsets all for every tool; --allow-tools adds tools by name to the sets, and with no --toolsets loads only the tools it names.\n", strings.Join(DefaultToolsets, ","))

			return nil
		},
	})
	if c, _, err := root.Find([]string{"tools"}); err == nil {
		c.Flags().BoolP("quiet", "q", false, "print tool names only")
	}

	root.AddCommand(&cobra.Command{
		Use:           "info",
		Short:         "Check connectivity and print Sonarr's version and root folders",
		Long:          `Connects to the configured Sonarr and prints its name, version and operating system, how many series it holds, and its root folders with their free space.`,
		Args:          cobra.NoArgs,
		PreRunE:       func(cmd *cobra.Command, _ []string) error { return f.connection(cmd) },
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			out := cmd.OutOrStdout()

			client, err := f.NewClient()
			if err != nil {
				return err
			}

			status, err := client.GetSystemStatus(cmd.Context())
			if err != nil {
				return err
			}
			series, err := client.GetSeries(cmd.Context(), sonarr.GetSeriesOptions{})
			if err != nil {
				return err
			}
			folders, err := client.GetRootFolder(cmd.Context())
			if err != nil {
				return err
			}

			s := status.Answer
			_, _ = fmt.Fprintf(out, "%s %s on %s at %s - %d series\n", s.InstanceName, s.Version, s.OsName, client.Client.BaseURL, len(series.Answer))
			for _, folder := range folders.Answer {
				_, _ = fmt.Fprintf(out, "  root folder %s - %s free, %d folders not in Sonarr\n", folder.Path, tools.HumanSize(folder.FreeSpace), len(folder.UnmappedFolders))
			}
			return nil
		},
	})

	root.AddCommand(serveCmd(f))

	return root
}
