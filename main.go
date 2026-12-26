// Package main implements sonarr-mcp, an MCP server and CLI that audits a Sonarr library and fixes what it finds.
package main

import (
	"os"

	"github.com/gookit/color"
	"github.com/katbyte/go-kt/clog"
	"github.com/katbyte/sonarr-mcp/cli"
)

func main() {
	if err := cli.Make().Execute(); err != nil {
		clog.Log.Error(color.Sprintf("<red>sonarr-mcp:</> %v", err))

		os.Exit(1)
	}

	os.Exit(0)
}
