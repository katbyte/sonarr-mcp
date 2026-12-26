package cli

import (
	"github.com/katbyte/go-kt/clog"
	"github.com/katbyte/go-kt/mcp/server"
	"github.com/katbyte/go-kt/version"
	"github.com/katbyte/sonarr-mcp/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

func serveCmd(f *FlagData) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the MCP server (stdio by default, HTTP with --listen)",
		Long: `Runs the MCP server for AI clients such as Claude Code.

Without --listen it speaks MCP over stdio: register it in .mcp.json with the SONARR_*
environment variables set. With --listen (SONARR_LISTEN, e.g. :8080) it serves the
Streamable HTTP transport at /mcp instead, for an always-on deployment such as the
docker-compose.yml in this repo. --auth-token (SONARR_AUTH_TOKEN) is then required, and
clients must send "Authorization: Bearer <token>"; to serve with no token at all, which
lets anyone who can reach the port use every tool, say so with --allow-no-auth
(SONARR_ALLOW_NO_AUTH=true).

Every tool only reads unless --enable-write (SONARR_ENABLE_WRITE=true) is given, and the
tools that delete need --enable-delete beside it.`,
		Args:          cobra.NoArgs,
		PreRunE:       func(cmd *cobra.Command, _ []string) error { return f.connection(cmd) },
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true

			opts, err := f.ToolOptions()
			if err != nil {
				return err
			}
			client, err := f.NewClient()
			if err != nil {
				return err
			}

			// what a client is told when it connects: go-kt's words for every server, then this one's rules for the tools it is given
			own, err := tools.Instructions(opts)
			if err != nil {
				return err
			}

			// tools that take or answer the same type share its schema once they are first called
			srv := mcp.NewServer(&mcp.Implementation{
				Name:    "sonarr",
				Title:   "Sonarr Library Auditor",
				Version: version.Version,
			}, &mcp.ServerOptions{Instructions: server.Instructions(own...), Capabilities: server.FixedTools(), SchemaCache: mcp.NewSchemaCache()})

			registered, err := tools.RegisterAll(srv, client, opts)
			if err != nil {
				return err
			}
			clog.Log.Infof("registered %d tools", len(registered))

			return server.Run(cmd.Context(), srv, f.Serve)
		},
	}
}
