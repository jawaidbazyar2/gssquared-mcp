package mcpserver

import (
	"context"
	"fmt"
	"time"

	"github.com/gssquared/gssquared-mcp/internal/client"
	"github.com/gssquared/gssquared-mcp/internal/hexutil"
	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/gssquared/gssquared-mcp/internal/wire"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const Version = "v0.1.9"

const instructions = `GSSquared debug sidecar. Call launch first (unless attach mode via --socket) to spawn the emulator with a private Unix socket. One emulator at a time. After bp_set, step_into, or pause, call wait_stopped for EVT_STOPPED. Use quit (protocol QUIT) instead of killing the process. Prefer absolute paths for mount and load_mem. MEGAII / MEGAII_RAW / ENSONIQ domains are Apple IIgs only. mouse_event space=EM is Apple IIgs only. Do not invent workflows in the server — host-driven imperative commands only.`

func NewServer(s *Session) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "gs2-debug", Version: Version}, &mcp.ServerOptions{
		Instructions: instructions,
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "launch", Description: "Launch GSSquared with a private debug socket. Use a .gs2 platform name (apple2, apple2plus, apple2e, apple2e_enhanced, apple2e_65816, apple2gs, apple2gs_rom3). Requires --gs2-bin."}, s.toolLaunch)
	mcp.AddTool(srv, &mcp.Tool{Name: "connect", Description: "Attach or reconnect to a debug Unix socket (attach mode or after a dropped connection)."}, s.toolConnect)
	mcp.AddTool(srv, &mcp.Tool{Name: "hello", Description: "Send HELLO handshake; returns protocol version, flags, max_payload."}, s.toolHello)
	mcp.AddTool(srv, &mcp.Tool{Name: "ping", Description: "PING liveness check."}, s.toolPing)
	mcp.AddTool(srv, &mcp.Tool{Name: "quit", Description: "Force-quit the emulator (skips QuitModal), reap the process, unlink the socket. MCP server stays up so you can launch again."}, s.toolQuit)
	mcp.AddTool(srv, &mcp.Tool{Name: "get_status", Description: "Get execution mode, platform and .gs2 platform_name."}, s.toolGetStatus)
	mcp.AddTool(srv, &mcp.Tool{Name: "reset", Description: "RESET the emulated machine. cold_start=true clears $3F2–$3F4 before reset. Does not clear breakpoints."}, s.toolReset)
	mcp.AddTool(srv, &mcp.Tool{Name: "pause", Description: "PAUSE guest execution (STOP_PAUSE / EXEC_PAUSED). Follow with wait_stopped if you need the event."}, s.toolPause)
	mcp.AddTool(srv, &mcp.Tool{Name: "continue_exec", Description: "CONTINUE: resume EXEC_NORMAL from pause or step."}, s.toolContinue)
	mcp.AddTool(srv, &mcp.Tool{Name: "step_into", Description: "STEP_INTO: arm count instructions (default 1). Empty reply; wait_stopped for STOP_STEP when the batch finishes."}, s.toolStepInto)
	mcp.AddTool(srv, &mcp.Tool{Name: "get_trace", Description: "GET_TRACE: instruction ring window. ago=0 is newest; count extends into the past (max 16384)."}, s.toolGetTrace)
	mcp.AddTool(srv, &mcp.Tool{Name: "get_regs", Description: "GET_REGS: live 40-byte CPU snapshot (decoded fields plus hex)."}, s.toolGetRegs)
	mcp.AddTool(srv, &mcp.Tool{Name: "set_regs", Description: "Write CPU registers using named fields such as pc, a, x, y and sp. Omit registers to leave unchanged."}, s.toolSetRegs)
	mcp.AddTool(srv, &mcp.Tool{Name: "read_mem", Description: "READMEM. domain: MAIN, MEGAII (IIgs), ENSONIQ (IIgs DOC RAM), MAIN_RAW, MEGAII_RAW (IIgs). address and length are integers. Returns hex."}, s.toolReadMem)
	mcp.AddTool(srv, &mcp.Tool{Name: "write_mem", Description: "WRITEMEM. data is a hex string. Same domains as read_mem. data must be non-empty."}, s.toolWriteMem)
	mcp.AddTool(srv, &mcp.Tool{Name: "find_mem", Description: "FINDMEM: search a window for a hex pattern; optional hex mask (cleared bits are wildcards). Returns hit addresses."}, s.toolFindMem)
	mcp.AddTool(srv, &mcp.Tool{Name: "load_mem", Description: "LOADMEM: load a host binary file into a memory domain at address. Prefer an absolute path (the emulator, not this sidecar, reads the file). file_offset skips leading file bytes (0=start). max_length caps bytes (0=through EOF). Same domains as read_mem. Returns bytes_loaded."}, s.toolLoadMem)
	mcp.AddTool(srv, &mcp.Tool{Name: "bp_set", Description: "BP_SET: create EXEC/DATA/IO by address or RASTER by v and/or h. Omit v for every line, h for line start. access NONE/R/W/RW (required for DATA/IO). IO watches $C000–$C0FF in banks 00/01/E0/E1 only. Use flags ENABLED, TEMPORARY and DATA_MATCH. Returns id."}, s.toolBpSet)
	mcp.AddTool(srv, &mcp.Tool{Name: "bp_clear", Description: "BP_CLEAR one breakpoint by id."}, s.toolBpClear)
	mcp.AddTool(srv, &mcp.Tool{Name: "bp_clear_all", Description: "BP_CLEAR_ALL user breakpoints (shared with the built-in debugger). RESET does not clear them."}, s.toolBpClearAll)
	mcp.AddTool(srv, &mcp.Tool{Name: "bp_enable", Description: "BP_ENABLE / disable by id (sets FLAG_ENABLED only)."}, s.toolBpEnable)
	mcp.AddTool(srv, &mcp.Tool{Name: "bp_list", Description: "BP_LIST current breakpoint table."}, s.toolBpList)
	mcp.AddTool(srv, &mcp.Tool{Name: "wait_event", Description: "Wait for the next event (EVT_STOPPED or EVT_RUN_STATE). timeout_s defaults to 5."}, s.toolWaitEvent)
	mcp.AddTool(srv, &mcp.Tool{Name: "wait_stopped", Description: "Block until EVT_STOPPED; skips EVT_RUN_STATE. timeout_s default 5. Returns reason, bp_id, pc, registers/trace, scanner h/v and absolute c14m ticks. Raster hits include trigger_h and trigger_v."}, s.toolWaitStopped)
	mcp.AddTool(srv, &mcp.Tool{Name: "key_event", Description: "Send one key event. Set down to true for press or false for release." + keyboardHelp}, s.toolKeyEvent)
	mcp.AddTool(srv, &mcp.Tool{Name: "key_down", Description: "Press a key." + keyboardHelp}, s.toolKeyDown)
	mcp.AddTool(srv, &mcp.Tool{Name: "key_up", Description: "Release a key." + keyboardHelp}, s.toolKeyUp)
	mcp.AddTool(srv, &mcp.Tool{Name: "tap_key", Description: "Press and release a key. hold_s defaults to 0.02." + keyboardHelp}, s.toolTapKey)
	mcp.AddTool(srv, &mcp.Tool{Name: "type_text", Description: "Type printable ASCII via KEYEVENT (US layout). Newline becomes Return. delay_s after each char (3× after Return, default 0.05); hold_s between down/up (default 0.02). For bulk text, prefer paste_text."}, s.toolTypeText)
	mcp.AddTool(srv, &mcp.Tool{Name: "paste_text", Description: "PASTE_TEXT: fill the II/IIe keyboard or IIgs KeyGloo paste buffer (same as Edit → Paste Text / Shift+Insert). text is raw 8-bit key bytes (typically ASCII). Empty text clears/cancels an in-progress paste. Replaces, does not append. Reply is immediate; drain continues while the machine runs. Does not synthesize SDL key events (use key_event for Control-Reset, Open-Apple, etc.)."}, s.toolPasteText)
	mcp.AddTool(srv, &mcp.Tool{Name: "mouse_event", Description: "MOUSEEVENT: one SDL mouse motion/down/up. x,y are WINDOW (SDL window pixels, default) or EM (IIgs Event Manager / SHR: 0..639×0..199 or 0..319×0..199). kind: MOVE/DOWN/UP. button defaults to LEFT (ignored for motion). EM space is IIgs only."}, s.toolMouseEvent)
	mcp.AddTool(srv, &mcp.Tool{Name: "mouse_move", Description: "MOUSEEVENT motion. x,y WINDOW or EM (see mouse_event)."}, s.toolMouseMove)
	mcp.AddTool(srv, &mcp.Tool{Name: "mouse_down", Description: "MOUSEEVENT button down. button defaults to LEFT. x,y WINDOW or EM."}, s.toolMouseDown)
	mcp.AddTool(srv, &mcp.Tool{Name: "mouse_up", Description: "MOUSEEVENT button up. button defaults to LEFT. x,y WINDOW or EM."}, s.toolMouseUp)
	srv.AddReceivingMiddleware(legacyInputs)
	mcp.AddTool(srv, &mcp.Tool{Name: "state_get", Description: "Read a device snapshot by device_name (DISK_II, MOUSE, or ENSONIQ). Returns hex and decoded state."}, s.toolStateGet)
	mcp.AddTool(srv, &mcp.Tool{Name: "state_set", Description: "Apply a hex state blob to MOUSE using device_name."}, s.toolStateSet)
	mcp.AddTool(srv, &mcp.Tool{Name: "video_text", Description: "Read text lines and hex characters. page is CURRENT, PAGE1 or PAGE2. mode is CURRENT, TEXT40 or TEXT80."}, s.toolVideoText)
	mcp.AddTool(srv, &mcp.Tool{Name: "mount", Description: "MOUNT media at slot/unit (unit is 0-based). Prefer an absolute path. Returns MEDIA_* status."}, s.toolMount)
	mcp.AddTool(srv, &mcp.Tool{Name: "unmount", Description: "UNMOUNT media at slot/unit (0-based), discard dirty. Returns MEDIA_* status."}, s.toolUnmount)
	return srv
}

type empty struct{}

func fail[T any](err error) (*mcp.CallToolResult, T, error) {
	var zero T
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
	}, zero, nil
}

func (s *Session) cl() (*client.Client, error) { return s.Client() }

type launchIn struct {
	Platform  string   `json:"platform" jsonschema:"Config platform name: apple2, apple2plus, apple2e, apple2e_enhanced, apple2e_65816, apple2gs, apple2gs_rom3"`
	ExtraArgs []string `json:"extra_args,omitempty" jsonschema:"extra GSSquared CLI arguments after -p"`
}

type launchOut struct {
	Pid               int    `json:"pid"`
	Socket            string `json:"socket"`
	PlatformID        uint32 `json:"platform_id"`
	Platform          string `json:"platform"`
	PlatformName      string `json:"platform_name"`
	ExecutionMode     uint32 `json:"execution_mode"`
	ExecutionModeName string `json:"execution_mode_name"`
}

func (s *Session) toolLaunch(_ context.Context, _ *mcp.CallToolRequest, in launchIn) (*mcp.CallToolResult, launchOut, error) {
	plat, err := types.ParsePlatform(in.Platform)
	if err != nil {
		return fail[launchOut](err)
	}
	pid, sock, st, err := s.Launch(int(plat), in.ExtraArgs)
	if err != nil {
		return fail[launchOut](err)
	}
	return nil, launchOut{
		Pid: pid, Socket: sock, PlatformID: st.PlatformID, Platform: types.PlatformName(st.PlatformID), PlatformName: types.ConfigPlatformName(st.PlatformID),
		ExecutionMode: st.ExecutionMode, ExecutionModeName: types.ExecModeName(st.ExecutionMode),
	}, nil
}

type connectIn struct {
	Socket string `json:"socket,omitempty" jsonschema:"unix socket path; defaults to --socket attach path"`
}

type helloOut struct {
	Version    uint32 `json:"version"`
	Flags      uint32 `json:"flags"`
	MaxPayload uint32 `json:"max_payload"`
}

type connectOut struct {
	Hello  helloOut  `json:"hello"`
	Status statusOut `json:"status"`
}

func (s *Session) toolConnect(_ context.Context, _ *mcp.CallToolRequest, in connectIn) (*mcp.CallToolResult, connectOut, error) {
	h, st, err := s.Connect(in.Socket)
	if err != nil {
		return fail[connectOut](err)
	}
	return nil, connectOut{Hello: helloOut{h.Version, h.Flags, h.MaxPayload}, Status: statusFrom(st)}, nil
}

func (s *Session) toolHello(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, helloOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[helloOut](err)
	}
	h, err := c.Hello(types.PROTOCOL_VERSION)
	if err != nil {
		return fail[helloOut](err)
	}
	return nil, helloOut{h.Version, h.Flags, h.MaxPayload}, nil
}

type okOut struct {
	OK bool `json:"ok"`
}

func (s *Session) toolPing(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, okOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.Ping(); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

func (s *Session) toolQuit(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, okOut, error) {
	if err := s.Quit(); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type statusOut struct {
	ExecutionMode     uint32 `json:"execution_mode"`
	ExecutionModeName string `json:"execution_mode_name"`
	PlatformID        uint32 `json:"platform_id"`
	Platform          string `json:"platform"`
	PlatformName      string `json:"platform_name"`
}

func statusFrom(st wire.StatusInfo) statusOut {
	return statusOut{st.ExecutionMode, types.ExecModeName(st.ExecutionMode), st.PlatformID, types.PlatformName(st.PlatformID), types.ConfigPlatformName(st.PlatformID)}
}

func (s *Session) toolGetStatus(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, statusOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[statusOut](err)
	}
	st, err := c.GetStatus()
	if err != nil {
		return fail[statusOut](err)
	}
	return nil, statusFrom(st), nil
}

type resetIn struct {
	ColdStart bool `json:"cold_start,omitempty" jsonschema:"true for cold start (clears $3F2-$3F4)"`
}

func (s *Session) toolReset(_ context.Context, _ *mcp.CallToolRequest, in resetIn) (*mcp.CallToolResult, okOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.Reset(in.ColdStart); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

func (s *Session) toolPause(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, okOut, error) {
	return s.okCall(func(c *client.Client) error { return c.Pause() })
}

func (s *Session) toolContinue(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, okOut, error) {
	return s.okCall(func(c *client.Client) error { return c.Continue() })
}

type stepIn struct {
	Count uint32 `json:"count,omitempty" jsonschema:"instruction count, default 1"`
}

func (s *Session) toolStepInto(_ context.Context, _ *mcp.CallToolRequest, in stepIn) (*mcp.CallToolResult, okOut, error) {
	n := in.Count
	if n == 0 {
		n = 1
	}
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.StepInto(n); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

func (s *Session) okCall(fn func(*client.Client) error) (*mcp.CallToolResult, okOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := fn(c); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type traceIn struct {
	Ago   uint32 `json:"ago,omitempty" jsonschema:"how many instructions before newest; 0=most recent"`
	Count uint32 `json:"count,omitempty" jsonschema:"records to return into the past, default 100"`
}

type traceOut struct {
	Available uint32      `json:"available"`
	Entries   []traceJSON `json:"entries"`
}

func (s *Session) toolGetTrace(_ context.Context, _ *mcp.CallToolRequest, in traceIn) (*mcp.CallToolResult, traceOut, error) {
	count := in.Count
	if count == 0 {
		count = 100
	}
	c, err := s.cl()
	if err != nil {
		return fail[traceOut](err)
	}
	w, err := c.GetTrace(in.Ago, count)
	if err != nil {
		return fail[traceOut](err)
	}
	out := traceOut{Available: w.Available}
	for i, ent := range w.Entries {
		raw := []byte{}
		if i < len(w.Raw) {
			raw = w.Raw[i]
		}
		out.Entries = append(out.Entries, toTraceJSON(raw, ent))
	}
	return nil, out, nil
}

func (s *Session) toolGetRegs(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, traceJSON, error) {
	c, err := s.cl()
	if err != nil {
		return fail[traceJSON](err)
	}
	raw, ent, err := c.GetRegs()
	if err != nil {
		return fail[traceJSON](err)
	}
	return nil, toTraceJSON(raw, ent), nil
}

type setRegsIn struct {
	PC *uint32 `json:"pc,omitempty"`
	PB *uint32 `json:"pb,omitempty"`
	DB *uint32 `json:"db,omitempty"`
	A  *uint32 `json:"a,omitempty"`
	X  *uint32 `json:"x,omitempty"`
	Y  *uint32 `json:"y,omitempty"`
	SP *uint32 `json:"sp,omitempty"`
	D  *uint32 `json:"d,omitempty"`
	P  *uint32 `json:"p,omitempty"`
	E  *uint32 `json:"e,omitempty" jsonschema:"emulation flag 0 or 1"`
}

func (s *Session) toolSetRegs(ctx context.Context, _ *mcp.CallToolRequest, in setRegsIn) (*mcp.CallToolResult, okOut, error) {
	var r wire.SetRegs
	r.Mask, _ = ctx.Value(registerMaskKey{}).(uint32)
	set := func(bit uint32, present bool) {
		if present {
			r.Mask |= bit
		}
	}
	if in.PC != nil {
		r.PC = uint16(*in.PC)
		set(types.REG_PC, true)
	}
	if in.PB != nil {
		r.PB = uint8(*in.PB)
		set(types.REG_PB, true)
	}
	if in.DB != nil {
		r.DB = uint8(*in.DB)
		set(types.REG_DB, true)
	}
	if in.A != nil {
		r.A = uint16(*in.A)
		set(types.REG_A, true)
	}
	if in.X != nil {
		r.X = uint16(*in.X)
		set(types.REG_X, true)
	}
	if in.Y != nil {
		r.Y = uint16(*in.Y)
		set(types.REG_Y, true)
	}
	if in.SP != nil {
		r.SP = uint16(*in.SP)
		set(types.REG_SP, true)
	}
	if in.D != nil {
		r.D = uint16(*in.D)
		set(types.REG_D, true)
	}
	if in.P != nil {
		r.P = uint8(*in.P)
		set(types.REG_P, true)
	}
	if in.E != nil {
		r.E = uint8(*in.E)
		set(types.REG_E, true)
	}
	if r.Mask == 0 {
		return fail[okOut](fmt.Errorf("set_regs requires named register fields"))
	}
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.SetRegs(r); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type memIn struct {
	Domain  string `json:"domain,omitempty" jsonschema:"MAIN, MEGAII, ENSONIQ, MAIN_RAW, MEGAII_RAW (default MAIN)"`
	Address uint32 `json:"address" jsonschema:"base address"`
	Length  uint32 `json:"length" jsonschema:"byte count"`
}

type hexOut struct {
	Hex    string `json:"hex"`
	Length int    `json:"length"`
}

func (s *Session) toolReadMem(_ context.Context, _ *mcp.CallToolRequest, in memIn) (*mcp.CallToolResult, hexOut, error) {
	dom, err := parseDomain(in.Domain)
	if err != nil {
		return fail[hexOut](err)
	}
	c, err := s.cl()
	if err != nil {
		return fail[hexOut](err)
	}
	data, err := c.ReadMem(dom, in.Address, in.Length)
	if err != nil {
		return fail[hexOut](err)
	}
	return nil, hexOut{Hex: hexutil.Encode(data), Length: len(data)}, nil
}

type writeIn struct {
	Domain  string `json:"domain,omitempty"`
	Address uint32 `json:"address"`
	Data    string `json:"data" jsonschema:"hex bytes to write"`
}

func (s *Session) toolWriteMem(_ context.Context, _ *mcp.CallToolRequest, in writeIn) (*mcp.CallToolResult, okOut, error) {
	dom, err := parseDomain(in.Domain)
	if err != nil {
		return fail[okOut](err)
	}
	data, err := hexutil.Decode(in.Data)
	if err != nil {
		return fail[okOut](err)
	}
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.WriteMem(dom, in.Address, data); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type findIn struct {
	Domain  string `json:"domain,omitempty"`
	Address uint32 `json:"address"`
	Length  uint32 `json:"length"`
	Pattern string `json:"pattern" jsonschema:"hex pattern"`
	Mask    string `json:"mask,omitempty" jsonschema:"optional hex mask, same length as pattern"`
	MaxHits uint32 `json:"max_hits,omitempty" jsonschema:"default 16"`
}

type findOut struct {
	Hits []uint32 `json:"hits"`
}

func (s *Session) toolFindMem(_ context.Context, _ *mcp.CallToolRequest, in findIn) (*mcp.CallToolResult, findOut, error) {
	dom, err := parseDomain(in.Domain)
	if err != nil {
		return fail[findOut](err)
	}
	pat, err := hexutil.Decode(in.Pattern)
	if err != nil {
		return fail[findOut](err)
	}
	var mask []byte
	if in.Mask != "" {
		mask, err = hexutil.Decode(in.Mask)
		if err != nil {
			return fail[findOut](err)
		}
	}
	maxHits := in.MaxHits
	if maxHits == 0 {
		maxHits = 16
	}
	c, err := s.cl()
	if err != nil {
		return fail[findOut](err)
	}
	hits, err := c.FindMem(dom, in.Address, in.Length, pat, mask, maxHits)
	if err != nil {
		return fail[findOut](err)
	}
	if hits == nil {
		hits = []uint32{}
	}
	return nil, findOut{Hits: hits}, nil
}

type loadIn struct {
	Domain     string `json:"domain,omitempty" jsonschema:"MAIN, MEGAII, ENSONIQ, MAIN_RAW, MEGAII_RAW (default MAIN)"`
	Address    uint32 `json:"address" jsonschema:"destination base address"`
	Path       string `json:"path" jsonschema:"absolute host filesystem path; the emulator reads the file"`
	FileOffset uint32 `json:"file_offset,omitempty" jsonschema:"byte offset into the host file; 0 = start"`
	MaxLength  uint32 `json:"max_length,omitempty" jsonschema:"max bytes to load; 0 = through EOF"`
}

type loadOut struct {
	BytesLoaded uint32 `json:"bytes_loaded"`
}

func (s *Session) toolLoadMem(_ context.Context, _ *mcp.CallToolRequest, in loadIn) (*mcp.CallToolResult, loadOut, error) {
	dom, err := parseDomain(in.Domain)
	if err != nil {
		return fail[loadOut](err)
	}
	c, err := s.cl()
	if err != nil {
		return fail[loadOut](err)
	}
	n, err := c.LoadMem(dom, in.Address, in.Path, in.FileOffset, in.MaxLength)
	if err != nil {
		return fail[loadOut](err)
	}
	return nil, loadOut{BytesLoaded: n}, nil
}

type bpSetIn struct {
	Kind        string   `json:"kind" jsonschema:"EXEC, DATA, IO, or RASTER"`
	Address     *uint32  `json:"address,omitempty" jsonschema:"required for EXEC, DATA, IO"`
	V           *uint16  `json:"v,omitempty" jsonschema:"RASTER line 0-261 (PAL 0-311), omit for every line"`
	H           *uint16  `json:"h,omitempty" jsonschema:"RASTER horizontal slot 0-64, default 0"`
	Length      uint32   `json:"length,omitempty" jsonschema:"byte span, default 1"`
	Flags       []string `json:"flags,omitempty" jsonschema:"ENABLED, TEMPORARY, DATA_MATCH. Defaults to ENABLED. Empty disables all flags."`
	Access      string   `json:"access,omitempty" jsonschema:"NONE, R, W, RW"`
	Domain      string   `json:"domain,omitempty"`
	AddrMask    *uint32  `json:"addr_mask,omitempty" jsonschema:"default 0xFFFFFFFF; ignored for IO"`
	DataValue   uint32   `json:"data_value,omitempty"`
	DataMask    *uint32  `json:"data_mask,omitempty" jsonschema:"default 0xFF when DATA_MATCH"`
	IgnoreCount uint32   `json:"ignore_count,omitempty"`
}

type bpIDOut struct {
	ID uint32 `json:"id"`
}

func (s *Session) toolBpSet(_ context.Context, _ *mcp.CallToolRequest, in bpSetIn) (*mcp.CallToolResult, bpIDOut, error) {
	kind, err := parseKind(in.Kind)
	if err != nil {
		return fail[bpIDOut](err)
	}
	var address uint32
	if kind == types.BP_KIND_RASTER {
		if in.Address != nil || (in.V == nil && in.H == nil) {
			return fail[bpIDOut](fmt.Errorf("RASTER requires v and/or h without address"))
		}
		if (in.V != nil && *in.V >= 312) || (in.H != nil && *in.H >= 65) {
			return fail[bpIDOut](fmt.Errorf("raster position out of range"))
		}
		address = 0xffff0000
		if in.V != nil {
			address = uint32(*in.V) << 16
		}
		if in.H != nil {
			address |= uint32(*in.H)
		}
	} else {
		if in.Address == nil || in.V != nil || in.H != nil {
			return fail[bpIDOut](fmt.Errorf("non-raster breakpoints require address without v or h"))
		}
		address = *in.Address
	}
	access, err := parseAccess(in.Access)
	if err != nil {
		return fail[bpIDOut](err)
	}
	dom, err := parseDomain(in.Domain)
	if err != nil {
		return fail[bpIDOut](err)
	}
	length := in.Length
	if length == 0 {
		length = 1
	}
	flags := uint8(types.BP_FLAG_ENABLED)
	if in.Flags != nil {
		mask, err := namedMask("breakpoint flag", in.Flags, breakpointFlags)
		if err != nil {
			return fail[bpIDOut](err)
		}
		if mask > 255 {
			return fail[bpIDOut](fmt.Errorf("breakpoint flags out of range"))
		}
		flags = uint8(mask)
	}
	addrMask := uint32(0xFFFFFFFF)
	if in.AddrMask != nil {
		addrMask = *in.AddrMask
	}
	dataMask := uint32(0xFF)
	if in.DataMask != nil {
		dataMask = *in.DataMask
	}
	c, err := s.cl()
	if err != nil {
		return fail[bpIDOut](err)
	}
	id, err := c.BpSet(kind, flags, access, dom, address, length, addrMask, in.DataValue, dataMask, in.IgnoreCount)
	if err != nil {
		return fail[bpIDOut](err)
	}
	return nil, bpIDOut{ID: id}, nil
}

type idIn struct {
	ID uint32 `json:"id"`
}

func (s *Session) toolBpClear(_ context.Context, _ *mcp.CallToolRequest, in idIn) (*mcp.CallToolResult, okOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.BpClear(in.ID); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

func (s *Session) toolBpClearAll(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, okOut, error) {
	return s.okCall(func(c *client.Client) error { return c.BpClearAll() })
}

type bpEnableIn struct {
	ID      uint32 `json:"id"`
	Enabled *bool  `json:"enabled,omitempty" jsonschema:"default true"`
}

func (s *Session) toolBpEnable(_ context.Context, _ *mcp.CallToolRequest, in bpEnableIn) (*mcp.CallToolResult, okOut, error) {
	en := true
	if in.Enabled != nil {
		en = *in.Enabled
	}
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.BpEnable(in.ID, en); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type bpListOut struct {
	Breakpoints []bpJSON `json:"breakpoints"`
}

type bpJSON struct {
	H           *uint16  `json:"h,omitempty"`
	V           *uint16  `json:"v,omitempty"`
	ID          uint32   `json:"id"`
	HitCount    uint32   `json:"hit_count"`
	Kind        string   `json:"kind"`
	Flags       uint8    `json:"flags"`
	FlagNames   []string `json:"flag_names"`
	Access      string   `json:"access"`
	Domain      string   `json:"domain"`
	Address     uint32   `json:"address"`
	Length      uint32   `json:"length"`
	AddrMask    uint32   `json:"addr_mask"`
	DataValue   uint32   `json:"data_value"`
	DataMask    uint32   `json:"data_mask"`
	IgnoreCount uint32   `json:"ignore_count"`
}

func (s *Session) toolBpList(_ context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, bpListOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[bpListOut](err)
	}
	list, err := c.BpList()
	if err != nil {
		return fail[bpListOut](err)
	}
	out := bpListOut{Breakpoints: []bpJSON{}}
	for _, bp := range list {
		item := bpJSON{
			ID: bp.ID, HitCount: bp.HitCount, Kind: kindName(bp.Kind), Flags: bp.Flags, FlagNames: flagNames(uint32(bp.Flags), breakpointFlags),
			Access: accessName(bp.Access), Domain: domainName(bp.Domain), Address: bp.Address,
			Length: bp.Length, AddrMask: bp.AddrMask, DataValue: bp.DataValue, DataMask: bp.DataMask,
			IgnoreCount: bp.IgnoreCount,
		}
		if bp.Kind == types.BP_KIND_RASTER {
			h, v := uint16(bp.Address), uint16(bp.Address>>16)
			item.H = &h
			if v != 0xffff {
				item.V = &v
			}
		}
		out.Breakpoints = append(out.Breakpoints, item)
	}
	return nil, out, nil
}

type waitIn struct {
	TimeoutS *float64 `json:"timeout_s,omitempty" jsonschema:"timeout seconds, default 5"`
}

func waitDur(in waitIn) time.Duration {
	if in.TimeoutS == nil {
		return 5 * time.Second
	}
	return time.Duration(*in.TimeoutS * float64(time.Second))
}

type eventOut struct {
	EventID   uint32 `json:"event_id"`
	EventName string `json:"event_name"`
	Seq       uint32 `json:"seq"`
	Hex       string `json:"hex"`
}

func (s *Session) toolWaitEvent(_ context.Context, _ *mcp.CallToolRequest, in waitIn) (*mcp.CallToolResult, eventOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[eventOut](err)
	}
	ev, err := c.WaitEvent(waitDur(in))
	if err != nil {
		return fail[eventOut](err)
	}
	return nil, eventOut{EventID: ev.ID, EventName: valueName(ev.ID, events), Seq: ev.Seq, Hex: hexutil.Encode(ev.Data)}, nil
}

type stoppedOut struct {
	H                 *uint16   `json:"h,omitempty"`
	V                 *uint16   `json:"v,omitempty"`
	C14M              *uint64   `json:"c14m,omitempty"`
	TriggerH          *uint16   `json:"trigger_h,omitempty"`
	TriggerV          *uint16   `json:"trigger_v,omitempty"`
	Reason            uint32    `json:"reason"`
	ReasonName        string    `json:"reason_name"`
	BpID              uint32    `json:"bp_id"`
	PC                uint32    `json:"pc"`
	EAddr             uint32    `json:"eaddr"`
	Value             uint32    `json:"value"`
	Access            string    `json:"access"`
	Kind              string    `json:"kind"`
	ExecutionMode     uint32    `json:"execution_mode"`
	ExecutionModeName string    `json:"execution_mode_name"`
	Trace             traceJSON `json:"trace"`
}

func (s *Session) toolWaitStopped(_ context.Context, _ *mcp.CallToolRequest, in waitIn) (*mcp.CallToolResult, stoppedOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[stoppedOut](err)
	}
	st, err := c.WaitStopped(waitDur(in))
	if err != nil {
		return fail[stoppedOut](err)
	}
	out := stoppedOut{
		H: st.H, V: st.V, C14M: st.C14M,
		Reason: st.Reason, ReasonName: types.StopReasonName(st.Reason), BpID: st.BpID, PC: st.PC,
		EAddr: st.EAddr, Value: st.Value, Access: accessName(st.Access), Kind: kindName(st.Kind),
		ExecutionMode: st.ExecutionMode, ExecutionModeName: types.ExecModeName(st.ExecutionMode),
		Trace: toTraceJSON(st.Trace, st.TraceEntry),
	}
	if out.ReasonName == "" {
		out.ReasonName = "UNKNOWN"
	}
	if st.Reason == types.STOP_BP_RASTER {
		h, v := uint16(st.EAddr), uint16(st.EAddr>>16)
		out.TriggerH, out.TriggerV = &h, &v
	}
	return nil, out, nil
}

type keyInput struct {
	Key       string   `json:"key" jsonschema:"Physical key name, for example A, 1, RETURN, F12, LEFT, KP_ENTER or LCTRL"`
	Modifiers []string `json:"modifiers,omitempty" jsonschema:"SHIFT, CTRL, ALT, GUI, their L/R variants, NUM, CAPS, MODE, SCROLL or LEVEL5"`
}

func (in keyInput) codes() (uint32, uint32, error) {
	sc, err := namedValue("key", in.Key, keyCodes)
	if err != nil {
		return 0, 0, err
	}
	mod, err := namedMask("modifier", in.Modifiers, modifiers)
	return sc, mod, err
}

type keyIn struct {
	keyInput
	Down bool `json:"down,omitempty" jsonschema:"true for key down, false for key up"`
}

func (s *Session) toolKeyEvent(_ context.Context, _ *mcp.CallToolRequest, in keyIn) (*mcp.CallToolResult, okOut, error) {
	return s.sendKey(in.keyInput, in.Down)
}

func (s *Session) toolKeyDown(_ context.Context, _ *mcp.CallToolRequest, in keyIn) (*mcp.CallToolResult, okOut, error) {
	return s.sendKey(in.keyInput, true)
}

func (s *Session) toolKeyUp(_ context.Context, _ *mcp.CallToolRequest, in keyIn) (*mcp.CallToolResult, okOut, error) {
	return s.sendKey(in.keyInput, false)
}

func (s *Session) sendKey(in keyInput, down bool) (*mcp.CallToolResult, okOut, error) {
	code, mod, err := in.codes()
	if err != nil {
		return fail[okOut](err)
	}
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.KeyEvent(down, code, mod); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type tapIn struct {
	keyInput
	HoldS *float64 `json:"hold_s,omitempty" jsonschema:"seconds between down and up, default 0.02"`
}

func (s *Session) toolTapKey(_ context.Context, _ *mcp.CallToolRequest, in tapIn) (*mcp.CallToolResult, okOut, error) {
	code, mod, err := in.codes()
	if err != nil {
		return fail[okOut](err)
	}
	hold := 20 * time.Millisecond
	if in.HoldS != nil {
		hold = time.Duration(*in.HoldS * float64(time.Second))
	}
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.TapKey(code, mod, hold); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type typeIn struct {
	Text   string   `json:"text" jsonschema:"printable ASCII; newline becomes Return"`
	DelayS *float64 `json:"delay_s,omitempty" jsonschema:"pause after each char, default 0.05; 3x after Return"`
	HoldS  *float64 `json:"hold_s,omitempty" jsonschema:"pause between down/up, default 0.02"`
}

func (s *Session) toolTypeText(_ context.Context, _ *mcp.CallToolRequest, in typeIn) (*mcp.CallToolResult, okOut, error) {
	delay := 50 * time.Millisecond
	hold := 20 * time.Millisecond
	if in.DelayS != nil {
		delay = time.Duration(*in.DelayS * float64(time.Second))
	}
	if in.HoldS != nil {
		hold = time.Duration(*in.HoldS * float64(time.Second))
	}
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.TypeText(in.Text, delay, hold); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type pasteIn struct {
	Text string `json:"text" jsonschema:"raw 8-bit key bytes as a string, typically ASCII; empty clears/cancels an in-progress paste"`
}

func (s *Session) toolPasteText(_ context.Context, _ *mcp.CallToolRequest, in pasteIn) (*mcp.CallToolResult, okOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.PasteText([]byte(in.Text)); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

type mouseIn struct {
	Kind   string  `json:"kind,omitempty" jsonschema:"MOVE, DOWN, or UP (mouse_event only)"`
	X      float64 `json:"x" jsonschema:"window x, or Event Manager x when space=EM"`
	Y      float64 `json:"y" jsonschema:"window y, or Event Manager y when space=EM"`
	Button string  `json:"button,omitempty" jsonschema:"LEFT (default), MIDDLE, RIGHT, X1 or X2. Ignored for motion."`
	Space  string  `json:"space,omitempty" jsonschema:"WINDOW (default) or EM (IIgs Event Manager / SHR pixels)"`
}

func (s *Session) doMouse(kind uint32, in mouseIn) (*mcp.CallToolResult, okOut, error) {
	space, err := parseMouseSpace(in.Space)
	if err != nil {
		return fail[okOut](err)
	}
	if in.Button == "" {
		in.Button = "LEFT"
	}
	button, err := namedValue("button", in.Button, buttons)
	if err != nil {
		return fail[okOut](err)
	}
	if button == 0 {
		button = 1
	}
	c, err := s.cl()
	if err != nil {
		return fail[okOut](err)
	}
	if err := c.MouseEvent(kind, float32(in.X), float32(in.Y), button, space); err != nil {
		return fail[okOut](err)
	}
	return nil, okOut{true}, nil
}

func (s *Session) toolMouseEvent(_ context.Context, _ *mcp.CallToolRequest, in mouseIn) (*mcp.CallToolResult, okOut, error) {
	kind, err := parseMouseKind(in.Kind)
	if err != nil {
		return fail[okOut](err)
	}
	return s.doMouse(kind, in)
}

func (s *Session) toolMouseMove(_ context.Context, _ *mcp.CallToolRequest, in mouseIn) (*mcp.CallToolResult, okOut, error) {
	return s.doMouse(types.MOUSE_KIND_MOVE, in)
}

func (s *Session) toolMouseDown(_ context.Context, _ *mcp.CallToolRequest, in mouseIn) (*mcp.CallToolResult, okOut, error) {
	return s.doMouse(types.MOUSE_KIND_DOWN, in)
}

func (s *Session) toolMouseUp(_ context.Context, _ *mcp.CallToolRequest, in mouseIn) (*mcp.CallToolResult, okOut, error) {
	return s.doMouse(types.MOUSE_KIND_UP, in)
}

type stateGetIn struct {
	DeviceName string `json:"device_name" jsonschema:"DISK_II, MOUSE, or ENSONIQ (IIgs only)"`
}

type stateOut struct {
	Hex    string         `json:"hex"`
	Length int            `json:"length"`
	Parsed map[string]any `json:"parsed,omitempty"`
}

func (s *Session) toolStateGet(_ context.Context, _ *mcp.CallToolRequest, in stateGetIn) (*mcp.CallToolResult, stateOut, error) {
	id, err := types.ParseDevice(in.DeviceName)
	if err != nil {
		return fail[stateOut](err)
	}
	c, err := s.cl()
	if err != nil {
		return fail[stateOut](err)
	}
	blob, err := c.StateGet(id)
	if err != nil {
		return fail[stateOut](err)
	}
	return nil, stateOut{Hex: hexutil.Encode(blob), Length: len(blob), Parsed: decodeState(id, blob)}, nil
}

type stateSetIn struct {
	DeviceName string `json:"device_name" jsonschema:"MOUSE"`
	Blob       string `json:"blob" jsonschema:"hex device blob"`
}

func (s *Session) toolStateSet(_ context.Context, _ *mcp.CallToolRequest, in stateSetIn) (*mcp.CallToolResult, hexOut, error) {
	id, err := types.ParseDevice(in.DeviceName)
	if err != nil {
		return fail[hexOut](err)
	}
	if id != types.DEVICE_ID_MOUSE {
		return fail[hexOut](fmt.Errorf("state_set supports only MOUSE"))
	}
	blob, err := hexutil.Decode(in.Blob)
	if err != nil {
		return fail[hexOut](err)
	}
	c, err := s.cl()
	if err != nil {
		return fail[hexOut](err)
	}
	ack, err := c.StateSet(id, blob)
	if err != nil {
		return fail[hexOut](err)
	}
	return nil, hexOut{Hex: hexutil.Encode(ack), Length: len(ack)}, nil
}

type videoIn struct {
	Page string `json:"page,omitempty" jsonschema:"CURRENT (default), PAGE1 or PAGE2"`
	Mode string `json:"mode,omitempty" jsonschema:"CURRENT (default), TEXT40 or TEXT80"`
}

type videoOut struct {
	PageName  string   `json:"page_name"`
	ModeName  string   `json:"mode_name"`
	FlagNames []string `json:"flag_names"`
	Cols      uint32   `json:"cols"`
	Rows      uint32   `json:"rows"`
	Page      uint32   `json:"page"`
	Mode      uint32   `json:"mode"`
	Flags     uint32   `json:"flags"`
	Lines     []string `json:"lines"`
	Hex       string   `json:"hex"`
}

func (s *Session) toolVideoText(_ context.Context, _ *mcp.CallToolRequest, in videoIn) (*mcp.CallToolResult, videoOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[videoOut](err)
	}
	if in.Page == "" {
		in.Page = "CURRENT"
	}
	if in.Mode == "" {
		in.Mode = "CURRENT"
	}
	page, err := namedValue("page", in.Page, pages)
	if err != nil {
		return fail[videoOut](err)
	}
	mode, err := namedValue("mode", in.Mode, modes)
	if err != nil {
		return fail[videoOut](err)
	}
	v, err := c.VideoText(page, mode)
	if err != nil {
		return fail[videoOut](err)
	}
	return nil, videoOut{
		PageName: valueName(v.Page, pages), ModeName: valueName(v.Mode, modes), FlagNames: flagNames(v.Flags, videoFlags), Cols: v.Cols, Rows: v.Rows, Page: v.Page, Mode: v.Mode, Flags: v.Flags,
		Lines: v.AsLines(true), Hex: hexutil.Encode(v.Chars),
	}, nil
}

type mountIn struct {
	Slot uint32 `json:"slot"`
	Unit uint32 `json:"unit" jsonschema:"0-based drive"`
	Path string `json:"path" jsonschema:"absolute filesystem path"`
}

type mediaOut struct {
	Status     uint32 `json:"status"`
	StatusName string `json:"status_name"`
}

func (s *Session) toolMount(_ context.Context, _ *mcp.CallToolRequest, in mountIn) (*mcp.CallToolResult, mediaOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[mediaOut](err)
	}
	st, err := c.Mount(in.Slot, in.Unit, in.Path)
	if err != nil {
		return fail[mediaOut](err)
	}
	return nil, mediaOut{Status: st, StatusName: types.MediaName(st)}, nil
}

type unmountIn struct {
	Slot uint32 `json:"slot"`
	Unit uint32 `json:"unit"`
}

func (s *Session) toolUnmount(_ context.Context, _ *mcp.CallToolRequest, in unmountIn) (*mcp.CallToolResult, mediaOut, error) {
	c, err := s.cl()
	if err != nil {
		return fail[mediaOut](err)
	}
	st, err := c.Unmount(in.Slot, in.Unit)
	if err != nil {
		return fail[mediaOut](err)
	}
	return nil, mediaOut{Status: st, StatusName: types.MediaName(st)}, nil
}
