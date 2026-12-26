# Configuration

Every setting can be a flag, an environment variable, or a line in the settings file, and wins in that order. Only the server and the key are required. The [README](../README.md#settings) lists them all.

## The server and the key

`SONARR_SERVER` is Sonarr's address, with its URL base if it has one: `https://nas:8989`, or `https://nas/sonarr` behind a proxy. The key is under Settings → General → Security.

A plain `http` address is refused unless Sonarr is on this machine, as the key would cross the network unprotected. `--allow-http-for nas:8989` allows the servers it names and no other; `--allow-http` allows any. Give one, not both.

## The settings file

The settings file is `~/.sonarr-mcp`, or the one `--config` (`SONARR_CONFIG`) names, read alone. No file is read from the folder the program starts in. Each line is `NAME=value`, the name written as the flag or as the environment writes it, such as `ALLOW_TOOLS` or `SONARR_ALLOW_TOOLS`. A name that is no setting stops the program, naming it.

```env
SERVER=https://nas:8989
TOKEN=0123456789abcdef...
TOOLSETS=curation
ENABLE_WRITE=true
```

## Logging

`--log` (`SONARR_LOG`, or `LOG=` in the settings file) sets how much is logged: `info`, `debug` or `trace`, and warnings and errors alone unless given. At `trace` every request and answer is logged, with the key hidden.

## In a project's `.mcp.json`

```json
{
  "mcpServers": {
    "sonarr": {
      "command": "sonarr-mcp",
      "args": ["serve"],
      "env": {
        "SONARR_SERVER": "https://nas:8989",
        "SONARR_TOKEN": "...",
        "SONARR_TOOLSETS": "curation",
        "SONARR_ENABLE_WRITE": "true"
      }
    }
  }
}
```

## Over HTTP

`sonarr-mcp serve --listen :8080` serves at `/mcp`, so one server can be shared between machines. It will not start without `SONARR_AUTH_TOKEN`, which clients send as a bearer token. `--allow-no-auth` serves with none, open to anyone who can reach the port.

```bash
claude mcp add --transport http sonarr http://nas:8080/mcp --header "Authorization: Bearer $SONARR_AUTH_TOKEN"
```

`/healthz` answers without the token, for a container's health check.

## In Docker

Each release publishes an image to `ghcr.io/katbyte/sonarr-mcp`, and `docker-compose.yml` runs it as an HTTP server. Set `SONARR_SERVER` and `TZ` in that file, then:

```bash
cp .env.example .env      # fill in SONARR_TOKEN and SONARR_AUTH_TOKEN
docker compose up -d
```
