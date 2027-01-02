# sonarr-mcp - a Sonarr MCP server, CLI and Go SDK

[![GitHub release](https://img.shields.io/github/v/release/katbyte/sonarr-mcp?color=blueviolet)](https://github.com/katbyte/sonarr-mcp/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/katbyte/sonarr-mcp?color=00ADD8)](https://github.com/katbyte/sonarr-mcp/blob/main/go.mod)
![build](https://github.com/katbyte/sonarr-mcp/actions/workflows/build.yaml/badge.svg)
![tests](https://github.com/katbyte/sonarr-mcp/actions/workflows/pr-acceptance.yaml/badge.svg)
![lint](https://github.com/katbyte/sonarr-mcp/actions/workflows/pr-golangci-lint.yaml/badge.svg)
[![coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/katbyte/sonarr-mcp/badges/coverage.json)](https://github.com/katbyte/sonarr-mcp/actions/workflows/coverage.yaml)

Lets a model find what has gone wrong in a [Sonarr](https://sonarr.tv) library, and fix it, from any [MCP](https://modelcontextprotocol.io) client.

**Detection is code, correction is judgment.** The server checks the whole library and hands back a short list of problems, each with the tool that fixes it. The model only has to decide what to do.

## Install

Take a binary from [the releases](https://github.com/katbyte/sonarr-mcp/releases), run the image `ghcr.io/katbyte/sonarr-mcp`, or `go install github.com/katbyte/sonarr-mcp@latest`. It is written for Sonarr 4.0.20.

Every release is signed with cosign and carries a record of how it was built. To check a download, or the image:

```bash
gh attestation verify sonarr-mcp_*_linux_amd64.tar.gz --repo katbyte/sonarr-mcp
gh attestation verify oci://ghcr.io/katbyte/sonarr-mcp:latest --repo katbyte/sonarr-mcp
```

## Quick start

The key is in Sonarr under Settings, General, Security.

```bash
export SONARR_SERVER=https://nas:8989
export SONARR_TOKEN=...
sonarr-mcp info
```

Register the server with Claude Code, then ask for `audit_all`. It only reads unless `--enable-write` is given, which loads the tools that fix what the audits find.

```bash
claude mcp add sonarr -e SONARR_SERVER=https://nas:8989 -e SONARR_TOKEN=... -e SONARR_TOOLSETS=curation -- sonarr-mcp serve
```

## What is here

| | |
|---|---|
| `sdk/sonarr` | a typed client with a method for each of the 239 operations of Sonarr's v3 API, generated from Sonarr's own description of it |
| `tools` | the 142 MCP tools, and which of them a session gets |
| `sonarr-mcp serve` | the MCP server, over stdio or HTTP |
| `sonarr-mcp tools` | lists the tools the flags would load, with no server |
| `sonarr-mcp info` | checks the address and key, and shows the root folders |

## Toolsets

A session loads `core` unless `--toolsets` names others, or `all`. It only reads until `--enable-write` is given, and deletes nothing until `--enable-delete` is given as well. A delete, a restart and a restore wait for `confirm`, and `--ask` has each change wait for your yes at the client.

| toolset | what it is for | tools | ~tokens |
|---|---|---|---|
| `core` | Find and read series, episodes and the queue. | 6 | 1,000 |
| `library` | Add shows and root folders. | 11 | 1,800 |
| `curation` | Every audit, and what fixes their findings. | 54 | 9,500 |
| `admin` | Health, logs, backups and restarts. | 26 | 3,500 |
| `settings` | Set Sonarr up: indexers, download clients, profiles, rules. | 54 | 10,400 |
| `all` | Everything. | 127 | 22,100 |

Counts include `core` and are with `--enable-write`. The 15 tools that delete are extra. [Toolsets](docs/toolsets.md) covers choosing single tools, and [Tools](docs/tools.md) lists every tool and the rules they follow.

## Audits

There are 18, and `audit_all` runs them all. They only read. Each name links to its full rules.

| audit | what it catches |
|---|---|
| [`audit_all`](docs/audits.md#audit_all) | Runs every audit and gives the counts. Start here. |
| [`audit_missing_episodes`](docs/audits.md#audit_missing_episodes) | Episodes that aired and never arrived. Fix with `episode_search` or `season_search`. |
| [`audit_no_files`](docs/audits.md#audit_no_files) | Series with no files at all, and why. Fix with `series_search` or `import_apply`. |
| [`audit_cutoff_unmet`](docs/audits.md#audit_cutoff_unmet) | Files below the quality their profile asks for. Fix with `series_search`. |
| [`audit_stuck_downloads`](docs/audits.md#audit_stuck_downloads) | Downloads waiting on a person, and Sonarr's reason. Fix with `import_apply` or `queue_remove`. |
| [`audit_failed_downloads`](docs/audits.md#audit_failed_downloads) | Downloads that failed in the last 30 days, or went nowhere. Fix with `release_search`. |
| [`audit_missing_files`](docs/audits.md#audit_missing_files) | Files Sonarr lists that are gone from disk. Fix with `series_rescan`. |
| [`audit_untracked_files`](docs/audits.md#audit_untracked_files) | Video files in a series folder that Sonarr does not track. Fix with `import_apply`. |
| [`audit_unmapped_folders`](docs/audits.md#audit_unmapped_folders) | Folders on disk that are not a series in Sonarr. Fix with `series_import`. |
| [`audit_missing_folders`](docs/audits.md#audit_missing_folders) | Series whose folder was moved, renamed or lost. Fix with `series_edit` and `series_rescan`. |
| [`audit_naming`](docs/audits.md#audit_naming) | Files not named the way Sonarr is set to name them. Fix with `series_rename`. |
| [`audit_quality_mismatch`](docs/audits.md#audit_quality_mismatch) | Files recorded as one quality that are really another. Fix with `file_edit`. |
| [`audit_runtime`](docs/audits.md#audit_runtime) | Files much shorter or longer than the episode. Fix with `release_search`. |
| [`audit_language`](docs/audits.md#audit_language) | Files in the wrong language. Fix with `file_edit` or `release_search`. |
| [`audit_monitoring`](docs/audits.md#audit_monitoring) | Monitoring that will quietly miss new episodes. Fix with `series_edit` or `season_monitor`. |
| [`audit_series_settings`](docs/audits.md#audit_series_settings) | Series set up wrong, such as anime not marked as anime. Fix with `series_edit`. |
| [`audit_profiles`](docs/audits.md#audit_profiles) | Profiles, tags and rules that nothing uses. Fix with `tag_delete`. |
| [`audit_health`](docs/audits.md#audit_health) | Sonarr's own health warnings, and disks running low. |
| [`audit_server`](docs/audits.md#audit_server) | No recent backup, an update waiting, errors in the log. Fix with `backup_create`. |

## Settings

| flag | environment | what it is |
|---|---|---|
| `--server` | `SONARR_SERVER` | Sonarr's address: `https://nas:8989` |
| `--token` | `SONARR_TOKEN` | Sonarr's API key |
| `--allow-http` | `SONARR_ALLOW_HTTP` | allow a plain `http` Sonarr on another machine, which sends the key where anyone on the way can read it |
| `--allow-http-for` | `SONARR_ALLOW_HTTP_FOR` | allow plain `http` only for these servers, each a url or `host:port` |
| `--enable-write` | `SONARR_ENABLE_WRITE` | load the tools that change something |
| `--enable-delete` | `SONARR_ENABLE_DELETE` | load the tools that delete too; needs `--enable-write` |
| `--ask` | `SONARR_ASK` | ask the person at the client before each change or delete; needs `--enable-write` |
| `--toolsets` | `SONARR_TOOLSETS` | which groups of tools to load; `all` for every one |
| `--allow-tools`, `--deny-tools` | `SONARR_ALLOW_TOOLS`, `SONARR_DENY_TOOLS` | add or take away tools by name |
| `--listen` | `SONARR_LISTEN` | serve over HTTP on this address, in place of stdio |
| `--auth-token` | `SONARR_AUTH_TOKEN` | the token an HTTP client must send |
| `--allow-no-auth` | `SONARR_ALLOW_NO_AUTH` | serve HTTP with no token, open to anyone who can reach it |
| `--config` | `SONARR_CONFIG` | the settings file to read, in place of `~/.sonarr-mcp` |
| `--log` | `SONARR_LOG` | how much to log: `info`, `debug` or `trace`; warnings and errors alone unless given |

[Configuration](docs/configuration.md) covers the settings file, logging, HTTP and Docker.

## Use it from Go

```go
c, err := sonarr.New("https://nas:8989", os.Getenv("SONARR_TOKEN"))
if err != nil {
	return err
}

missing, err := c.GetWantedMissingComplete(ctx, sonarr.GetWantedMissingOptions{Monitored: new(true)})
```

[The Go client](docs/sdk.md) says what it does and how it is made.

## How this is built

- **Every tool has a live test.** Each must answer against a real Sonarr 4.0.20 in Docker, where searches really grab and downloads really import. CI fails otherwise.
- **The Go client covers the whole API.** The live suite calls each of its 239 operations, or says why not, and fails otherwise.
- **Every kind of finding is tested.** The live suite must see each problem an audit can report.
- **CI also runs** the unit tests, golangci-lint, govulncheck, CodeQL, a Trivy scan of the built binary and a check of the vendored dependencies.
- **Everything else is linted too:** the workflows (actionlint, zizmor, yamllint), shell scripts, markdown, links and spelling.

## More

- [Audits](docs/audits.md), [Curation](docs/curation.md), [Tools](docs/tools.md), [Toolsets](docs/toolsets.md), [Configuration](docs/configuration.md), [The Go client](docs/sdk.md), [Development](docs/development.md), [Roadmap](docs/ROADMAP.md)
- [What Sonarr does that its description does not say](api-defs/README.md)
- [Contributing](CONTRIBUTING.md) and [the changelog](CHANGELOG.md)
