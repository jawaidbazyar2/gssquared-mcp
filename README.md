# gs2-mcp

Go MCP server for the [GSSquared external debug protocol](DebugProtocol.md). Cursor, Claude Code, and Claude Desktop spawn this binary over stdio; `gs2-mcp` speaks framed binary to a GSSquared debug socket.

```
LLM host  --stdio JSON-RPC-->  gs2-mcp  --AF_UNIX frames-->  GSSquared
```

The emulator stays JSON-free. This sidecar is a developer tool, not shipped inside the GSSquared app.

## Install

Download a binary from [Releases](https://github.com/jawaidbazyar2/gssquared-mcp/releases/latest). Asset names include the release version, for example `gs2-mcp-linux-amd64-v0.1.9`.

| OS | Asset pattern |
|----|---------------|
| macOS Apple Silicon | `gs2-mcp-darwin-arm64-<version>` |
| macOS Intel | `gs2-mcp-darwin-amd64-<version>` |
| Linux ARM64 | `gs2-mcp-linux-arm64-<version>` |
| Linux x86_64 | `gs2-mcp-linux-amd64-<version>` |
| Windows x86_64 | `gs2-mcp-windows-amd64-<version>.exe` |

**macOS**

```bash
chmod +x gs2-mcp-darwin-arm64-v0.1.9
mv gs2-mcp-darwin-arm64-v0.1.9 /usr/local/bin/gs2-mcp
xattr -d com.apple.quarantine /usr/local/bin/gs2-mcp  # if Gatekeeper blocks it
```

**Linux**

```bash
chmod +x gs2-mcp-linux-amd64-v0.1.9
sudo mv gs2-mcp-linux-amd64-v0.1.9 /usr/local/bin/gs2-mcp
```

**Windows**

Download the `.exe`, rename to `gs2-mcp.exe`, and put it somewhere on your `PATH`.

## Releasing

GitHub Actions (`.github/workflows/release.yml`) is the **only** way to produce release binaries. A `v*` tag on `main` runs tests, cross-compiles `CGO_ENABLED=0` artifacts for darwin-arm64/amd64, linux-arm64/amd64, and windows-amd64, and publishes them on [Releases](https://github.com/jawaidbazyar2/gssquared-mcp/releases) with `SHA256SUMS`.

Do **not** build release assets locally, on the GSSquared Windows/Linux SSH hosts, or with `gh release upload` of hand-built files. Pure-Go cross-compile from Ubuntu is the intended path (unlike GSSquared itself, which needs native packages).

```bash
# after Version in internal/mcpserver/server.go matches the tag
git tag v0.1.9
git push origin v0.1.9
```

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

Then ask the agent to `launch` with a .gs2 platform name such as `apple2e`.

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
| `mouse_event` / `mouse_move` / `mouse_down` / `mouse_up` | Mouse (`space` WINDOW or EM; EM is IIgs Event Manager) |
| `state_get` / `state_set` | Device blobs |
| `video_text` | Linearized text page + `lines` |
| `mount` / `unmount` | Media (`MEDIA_*` status) |

Call `state_get` with `{"device_name":"ENSONIQ"}` to inspect all 32 IIgs oscillators. The other supported names are `DISK_II` and `MOUSE`. Names are case-insensitive. For `state_set`, supply `device_name` set to `MOUSE` and a hex `blob`.

The numeric `device_id` argument is deprecated. Existing clients can still send it alone, including the older Mouse and Ensoniq IDs. The server selects the wire ID for the connected emulator.

Domains: `MAIN`, `MEGAII` (IIgs), `ENSONIQ` (IIgs), `MAIN_RAW`, `MEGAII_RAW` (IIgs).

### Named arguments

Use the same platform names as .gs2 files. The choices are `apple2`, `apple2plus`, `apple2e`, `apple2e_enhanced`, `apple2e_65816`, `apple2gs` and `apple2gs_rom3`. Both `launch` and `get_status` return the reusable name in `platform_name`.

| Tool | Example arguments |
|---|---|
| `launch` | `{"platform":"apple2gs_rom3"}` |
| `tap_key` | `{"key":"RETURN","modifiers":["CTRL","SHIFT"]}` |
| `key_event` | `{"key":"LEFT","down":true}` |
| `mouse_down` | `{"button":"LEFT","x":100,"y":50}` |
| `video_text` | `{"page":"PAGE1","mode":"TEXT80"}` |
| `bp_set` | `{"kind":"EXEC","address":8192,"flags":["ENABLED","TEMPORARY"]}` |
| `set_regs` | `{"pc":8192,"a":0}` |

Keyboard tools accept physical SDL3 key names without the `SDL_SCANCODE_` prefix. Examples include `A`, `1`, `F12`, `ESCAPE`, `BACKSPACE`, `KP_ENTER` and `LCTRL`. Use `modifiers` for the event's modifier bits, or `key_down` and `key_up` to hold and release a key. Use `type_text` for characters.

Mouse buttons are `LEFT` (default), `MIDDLE`, `RIGHT`, `X1` and `X2`. Video page and mode default to `CURRENT`. Select `PAGE1` or `PAGE2` and `TEXT40` or `TEXT80` to override them. Breakpoint flags default to `["ENABLED"]`. An explicit empty array clears all flags. Use `DATA_MATCH` with a data value and mask.

Older numeric calls still work on the server, including keyboard scancodes, modifier and register masks, and breakpoint flags. Clients that validate arguments against the published schema should use the named forms. Numeric response fields remain available alongside `event_name`, `page_name`, `mode_name` and `flag_names` as appropriate.

## Tests

```bash
go test ./...
go test -tags live ./internal/mcpserver/   # real GSSquared; default GS2_BIN=/Users/bazyar/src/gssquared/build/GSSquared
```

### Raster breakpoints and stop timing

Pass `{"kind":"RASTER","v":100,"h":35}` to `bp_set` to stop when the scanner crosses line 100, cycle 35. Omit `h` for line start or omit `v` for every line. The scanner includes blanking cycles. Use `bp_list` to inspect the coordinates. A missing `v` means every line.

Call `wait_stopped` after continuing. With timing support, every stop includes `h`, `v`, and `c14m` (absolute 14 MHz ticks). Subtract two counts from the same emulation clock to measure elapsed time. Raster stops also include `trigger_h` and `trigger_v` because the CPU finishes the instruction before stopping. Older servers omit timing.

Wire contract: [DebugProtocol.md](DebugProtocol.md). Design notes: [GS2_Debug_MCP.md](GS2_Debug_MCP.md).
