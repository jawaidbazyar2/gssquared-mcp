# gs2-mcp

Go MCP server for the [GSSquared external debug protocol](DebugProtocol.md). Cursor, Claude Code, and Claude Desktop spawn this binary over stdio; `gs2-mcp` speaks framed binary to a GSSquared debug socket.

```
LLM host  --stdio JSON-RPC-->  gs2-mcp  --AF_UNIX frames-->  GSSquared
```

The emulator stays JSON-free. This sidecar is a developer tool, not shipped inside the GSSquared app.

## Install

Download a binary from [Releases](https://github.com/jawaidbazyar2/gssquared-mcp/releases/latest). Asset names include the release version, for example `gs2-mcp-linux-amd64-v0.1.5`.

| OS | Asset pattern |
|----|---------------|
| macOS Apple Silicon | `gs2-mcp-darwin-arm64-<version>` |
| macOS Intel | `gs2-mcp-darwin-amd64-<version>` |
| Linux ARM64 | `gs2-mcp-linux-arm64-<version>` |
| Linux x86_64 | `gs2-mcp-linux-amd64-<version>` |
| Windows x86_64 | `gs2-mcp-windows-amd64-<version>.exe` |

**macOS**

```bash
chmod +x gs2-mcp-darwin-arm64-v0.1.5
mv gs2-mcp-darwin-arm64-v0.1.5 /usr/local/bin/gs2-mcp
xattr -d com.apple.quarantine /usr/local/bin/gs2-mcp  # if Gatekeeper blocks it
```

**Linux**

```bash
chmod +x gs2-mcp-linux-amd64-v0.1.5
sudo mv gs2-mcp-linux-amd64-v0.1.5 /usr/local/bin/gs2-mcp
```

**Windows**

Download the `.exe`, rename to `gs2-mcp.exe`, and put it somewhere on your `PATH`.

New releases are published automatically when a `v*` tag is pushed (for example `v0.1.5`).

## Build

```bash
CGO_ENABLED=0 go build -o gs2-mcp ./cmd/gs2-mcp
```

Requires Go 1.25+.

## Run

Point the server at your GSSquared binary. The agent calls the `launch` tool; `gs2-mcp` creates a unique `$TMPDIR/gs2-mcp-<pid>-<rand>.sock` and starts:

```
GSSquared --debug <socket> --no-quit-confirm -p <platform> [extra_args...]
```

```bash
./gs2-mcp --gs2-bin /Users/bazyar/src/gssquared/build/GSSquared
```

Equivalent: `GS2_BIN`. Optional `--gs2-cwd` / `GS2_CWD` (default: directory of the binary).

Attach to an already-running emulator instead of launching:

```bash
./gs2-mcp --socket /tmp/gs2.sock
```

Logs go to stderr. GSSquared stdout/stderr go to `<socket>.log`.

## Cursor

Copy [`cursor-mcp.json`](cursor-mcp.json) into `~/.cursor/mcp.json` (merge the `gs2-debug` entry if that file already has other servers), or into a project `.cursor/mcp.json`.

Install from [Releases](https://github.com/jawaidbazyar2/gssquared-mcp/releases/latest) or build locally (`CGO_ENABLED=0 go build -o gs2-mcp ./cmd/gs2-mcp`). The sample uses this machine’s paths:

- command: `/Users/bazyar/src/gssquared-mcp/gs2-mcp`
- `--gs2-bin`: `/Users/bazyar/src/gssquared/build/GSSquared`

Equivalent: `"env": { "GS2_BIN": "/Users/bazyar/src/gssquared/build/GSSquared" }`.

Then ask the agent to `launch` with a platform (for example `IIe` / `2`).

## Claude Code

Project `.mcp.json`, or:

```bash
claude mcp add --transport stdio --env GS2_BIN=/Users/bazyar/src/gssquared/build/GSSquared gs2-debug -- /usr/local/bin/gs2-mcp
```

## Claude Desktop

Same `mcpServers` object in `claude_desktop_config.json` (macOS: `~/Library/Application Support/Claude/`).

## Tools

Call `launch` first (unless `--socket` attach mode). One emulator at a time. After `bp_set` / `step_into` / `pause`, use `wait_stopped`. Prefer `quit` over killing the process. `mount` and `load_mem` paths should be absolute.

| Tool | Purpose |
|------|---------|
| `launch` | Spawn GSSquared; `{platform, extra_args?}` |
| `connect` | Attach/reconnect to a Unix socket |
| `hello` / `ping` / `quit` | Handshake, liveness, force-quit + reap |
| `get_status` / `reset` / `pause` / `continue_exec` / `step_into` | Run-control |
| `get_trace` / `get_regs` / `set_regs` | CPU |
| `read_mem` / `write_mem` / `find_mem` / `load_mem` | Memory (hex blobs; `load_mem` loads a host file by path) |
| `bp_set` / `bp_clear` / `bp_clear_all` / `bp_enable` / `bp_list` | Breakpoints |
| `wait_event` / `wait_stopped` | Unsolicited EVENT frames |
| `key_event` / `key_down` / `key_up` / `tap_key` / `type_text` / `paste_text` | Keyboard |
| `state_get` / `state_set` | Device blobs |
| `video_text` | Linearized text page + `lines` |
| `mount` / `unmount` | Media (`MEDIA_*` status) |

Domains: `MAIN`, `MEGAII` (IIgs), `ENSONIQ` (IIgs), `MAIN_RAW`, `MEGAII_RAW` (IIgs). Platforms: `0`–`5` or `II` / `II Plus` / `IIe` / `IIe Enhanced` / `IIe 65816` / `IIgs`.

## Tests

```bash
go test ./...
go test -tags live ./internal/mcpserver/   # real GSSquared; default GS2_BIN=/Users/bazyar/src/gssquared/build/GSSquared
```

Wire contract: [DebugProtocol.md](DebugProtocol.md). Design notes: [GS2_Debug_MCP.md](GS2_Debug_MCP.md).
