<p align="center">
  <img src="screenshots/banner.png" alt="mcp-servers: Live answers for your AI assistant." width="100%">
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white">
  <img alt="MCP" src="https://img.shields.io/badge/MCP-server-6f42c1">
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-8957e5"></a>
</p>

Three small [MCP](https://modelcontextprotocol.io) servers that give an AI
assistant like Claude live answers to everyday questions:

| Server | Ask it things like | Tools |
|---|---|---|
| **weather** | "What's the weather in Portland, OR this weekend?" · "Any storm warnings in Miami?" | `weather_forecast`, `weather_alerts`, `geocode` |
| **cloudstatus** | "Is Outlook down?" · "Is anything having an outage right now?" | `service_status`, `current_outages`, `list_services` |
| **ixstatus** | "Is NYIIX having problems?" · "Which internet exchanges are in Frankfurt?" | `ix_status`, `find_ix` |

They run on your own machine: your MCP client starts them when it needs them.
Every data source is free and public. [SOURCES.md](SOURCES.md) lists them all.

<img src="screenshots/mcp-servers.png" width="560" alt="weather_forecast MCP call for Chicago (abridged)">

## Quick start

macOS or Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/baldwinsung/mcp-servers/main/install.sh | sh
```

This installs the three servers and
[onlinepresence](https://github.com/baldwinsung/online-presence) into
`~/.local/bin` and, if you have Claude Code, registers them. No account, token,
limit or background process.

For Claude Desktop or another local MCP client, add the command
`~/.local/bin/mcp-weather stdio` (and likewise for the others).

[GETTING_STARTED.md](GETTING_STARTED.md) has the rest: building from source,
example calls and troubleshooting.

The hosted copies at `mcp.baldwinsung.com` were retired in December 2026.

## Good to know

- **weather** can't tell where you are, so give it a place name or
  coordinates. Weather alerts cover the US and its territories only.
- **cloudstatus** covers 32 services, including Microsoft 365, Google,
  AWS, Azure, Slack, GitHub, Zoom and OpenAI. Ask by product name too
  (`gmail`, `outlook`, `teams`). Business Microsoft 365 tenants have no
  public status feed, so only consumer services and admin-center notices
  are covered.
- **ixstatus** uses PeeringDB for exchange details. Most exchanges publish
  no machine-readable status, so for those it can only say whether their
  web pages respond. It says so in its answer.

## How it works

Each server is a single Go binary using only the standard library. It speaks
MCP over stdio (`mcp-weather stdio`), or over Streamable HTTP on `127.0.0.1`
when started without arguments.

| Directory | What's in it |
|---|---|
| `cmd/mcp-weather`, `cmd/mcp-cloudstatus`, `cmd/mcp-ixstatus` | One server each |
| `internal/mcp` | The shared MCP layer: JSON-RPC, stdio and HTTP, a per-tool cache, a limit of 8 concurrent calls |
| `internal/egress` | The one HTTP client for all outbound calls: 25 s timeout, 8 MiB response cap. In stdio mode (unless a proxy is set) and with `MCP_PUBLIC=1` it refuses private and reserved addresses, because ixstatus follows URLs taken from PeeringDB |
| `internal/textutil` | HTML to plain text |
| `deploy/` | Hardened systemd units (throwaway user, 128 MB memory cap) |

## Develop

```bash
go vet ./... && go test -race ./...   # tests run offline
MCP_LISTEN_ADDR=127.0.0.1:19103 go run ./cmd/mcp-cloudstatus
```

Needs Go 1.26+. Build release binaries with `CGO_ENABLED=0 go build ./cmd/...`.

## License

MIT, see [LICENSE](LICENSE).
