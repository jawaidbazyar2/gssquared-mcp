package mcpserver_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gssquared/gssquared-mcp/internal/fakeserver"
	"github.com/gssquared/gssquared-mcp/internal/mcpserver"
	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMain(m *testing.M) {
	if os.Getenv("GS2_FAKEEMU") == "1" {
		fakeserver.FakeEmuMain()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func connectMCP(t *testing.T, sess *mcpserver.Session) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	srv := mcpserver.NewServer(sess)
	st, ct := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cli := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	cs, err := cli.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cs.Close()
		sess.Shutdown()
	})
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return res
}

func toolText(res *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			b.WriteString(t.Text)
		}
	}
	return b.String()
}

func errText(res *mcp.CallToolResult) string {
	if res == nil {
		return ""
	}
	var b strings.Builder
	for _, c := range res.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			b.WriteString(t.Text)
		}
	}
	return b.String()
}

func decodeOut(t *testing.T, res *mcp.CallToolResult, dest any) {
	t.Helper()
	if res.StructuredContent == nil {
		t.Fatalf("no structured content: %+v", res.Content)
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, dest); err != nil {
		t.Fatal(err)
	}
}

func TestListTools(t *testing.T) {
	sess := mcpserver.NewSession(mcpserver.Config{})
	cs := connectMCP(t, sess)
	want := map[string]bool{
		"launch": true, "connect": true, "hello": true, "ping": true, "quit": true,
		"get_status": true, "reset": true, "pause": true, "continue_exec": true, "step_into": true,
		"get_trace": true, "get_regs": true, "set_regs": true, "read_mem": true, "write_mem": true,
		"find_mem": true, "load_mem": true, "bp_set": true, "bp_clear": true, "bp_clear_all": true, "bp_enable": true,
		"bp_list": true, "wait_event": true, "wait_stopped": true, "key_event": true, "key_down": true,
		"key_up": true, "tap_key": true, "type_text": true, "paste_text": true, "mouse_event": true,
		"mouse_move": true, "mouse_down": true, "mouse_up": true, "state_get": true, "state_set": true,
		"video_text": true, "mount": true, "unmount": true,
	}
	got := map[string]bool{}
	for tool, err := range cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		got[tool.Name] = true
		if tool.Name == "state_get" || tool.Name == "state_set" {
			schema, err := json.Marshal(tool.InputSchema)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(tool.Description+string(schema), "device_id") || !strings.Contains(string(schema), `"device_name"`) {
				t.Errorf("%s must advertise only device_name: %s %s", tool.Name, tool.Description, schema)
			}
		}
		// Cursor rejects JSON Schema boolean forms (`true` = any). Go `any`
		// infers to that and listOfferingsForUI then drops every tool.
		for _, raw := range []any{tool.InputSchema, tool.OutputSchema} {
			if raw == nil {
				continue
			}
			b, err := json.Marshal(raw)
			if err != nil {
				t.Fatalf("%s: marshal schema: %v", tool.Name, err)
			}
			if err := forbidBooleanPropertySchemas(b); err != nil {
				t.Errorf("%s: %v (schema %s)", tool.Name, err, b)
			}
		}
	}
	for name := range want {
		if !got[name] {
			t.Errorf("missing tool %s", name)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("tool count %d want %d extra=%v", len(got), len(want), got)
	}
}

func forbidBooleanPropertySchemas(raw []byte) error {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	var walk func(any) error
	walk = func(node any) error {
		m, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		if props, ok := m["properties"].(map[string]any); ok {
			for name, schema := range props {
				if _, isBool := schema.(bool); isBool {
					return fmt.Errorf("properties.%s is a boolean schema; Cursor requires an object", name)
				}
				if err := walk(schema); err != nil {
					return err
				}
			}
		}
		for k, child := range m {
			if k == "properties" {
				continue
			}
			switch c := child.(type) {
			case map[string]any:
				if err := walk(c); err != nil {
					return err
				}
			case []any:
				for _, el := range c {
					if err := walk(el); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	return walk(v)
}

func TestReadMemBeforeLaunch(t *testing.T) {
	sess := mcpserver.NewSession(mcpserver.Config{})
	cs := connectMCP(t, sess)
	res := call(t, cs, "read_mem", map[string]any{"address": 0x400, "length": 8})
	if !res.IsError {
		t.Fatal("expected error")
	}
}

func TestLaunchRoundTrip(t *testing.T) {
	argvPath := filepath.Join(t.TempDir(), "argv.txt")
	sess := mcpserver.NewSession(mcpserver.Config{
		GS2Bin:   os.Args[0],
		ChildEnv: append(os.Environ(), "GS2_FAKEEMU=1", "GS2_FAKEEMU_ARGV="+argvPath),
	})
	cs := connectMCP(t, sess)

	res := call(t, cs, "launch", map[string]any{"platform": 2})
	if res.IsError {
		t.Fatalf("launch: %s", errText(res))
	}
	var launch struct {
		Pid        int    `json:"pid"`
		Socket     string `json:"socket"`
		PlatformID uint32 `json:"platform_id"`
	}
	decodeOut(t, res, &launch)
	if launch.Pid == 0 || launch.Socket == "" || launch.PlatformID != types.PLATFORM_APPLE_IIE {
		t.Fatalf("%+v", launch)
	}
	argv, err := os.ReadFile(argvPath)
	if err != nil {
		t.Fatal(err)
	}
	sargv := string(argv)
	if !strings.Contains(sargv, "--debug") || !strings.Contains(sargv, "--no-quit-confirm") || !strings.Contains(sargv, launch.Socket) {
		t.Fatalf("argv %s", argv)
	}

	res = call(t, cs, "ping", map[string]any{})
	if res.IsError {
		t.Fatal(res.Content)
	}

	res = call(t, cs, "write_mem", map[string]any{"address": 0x400, "data": "aabbcc"})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "read_mem", map[string]any{"address": 0x400, "length": 3})
	if res.IsError {
		t.Fatal(res.Content)
	}
	var mem struct {
		Hex string `json:"hex"`
	}
	decodeOut(t, res, &mem)
	if mem.Hex != "aabbcc" {
		t.Fatalf("hex %s", mem.Hex)
	}

	blob := []byte{0xDE, 0xAD, 0xBE, 0xEF, 0x01, 0x02}
	binPath := filepath.Join(t.TempDir(), "payload.bin")
	if err := os.WriteFile(binPath, blob, 0o644); err != nil {
		t.Fatal(err)
	}
	res = call(t, cs, "load_mem", map[string]any{"address": 0x2000, "path": binPath, "file_offset": 2, "max_length": 3})
	if res.IsError {
		t.Fatal(res.Content)
	}
	var loaded struct {
		BytesLoaded uint32 `json:"bytes_loaded"`
	}
	decodeOut(t, res, &loaded)
	if loaded.BytesLoaded != 3 {
		t.Fatalf("bytes_loaded %d", loaded.BytesLoaded)
	}
	res = call(t, cs, "read_mem", map[string]any{"address": 0x2000, "length": 3})
	if res.IsError {
		t.Fatal(res.Content)
	}
	decodeOut(t, res, &mem)
	if mem.Hex != "beef01" {
		t.Fatalf("load_mem hex %s", mem.Hex)
	}

	res = call(t, cs, "bp_set", map[string]any{"kind": "EXEC", "address": 0x300})
	if res.IsError {
		t.Fatal(res.Content)
	}
	zero := 0.0
	res = call(t, cs, "type_text", map[string]any{"text": "A", "delay_s": zero, "hold_s": zero})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "paste_text", map[string]any{"text": "PRINT \"HI\"\n"})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "paste_text", map[string]any{"text": ""})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "mouse_move", map[string]any{"x": 100, "y": 200})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "mouse_event", map[string]any{"kind": "DOWN", "x": 23, "y": 7, "space": "EM"})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "mouse_up", map[string]any{"x": 23, "y": 7, "space": "EM"})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "mouse_event", map[string]any{"kind": "MOVE", "x": 0, "y": 0, "space": "guest"})
	if !res.IsError {
		t.Fatal("expected bad mouse space")
	}

	res = call(t, cs, "quit", map[string]any{})
	if res.IsError {
		t.Fatal(res.Content)
	}
}

func TestHexDecodeError(t *testing.T) {
	sess := mcpserver.NewSession(mcpserver.Config{
		GS2Bin:   os.Args[0],
		ChildEnv: append(os.Environ(), "GS2_FAKEEMU=1"),
	})
	cs := connectMCP(t, sess)
	res := call(t, cs, "launch", map[string]any{"platform": "IIe"})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "write_mem", map[string]any{"address": 0, "data": "gg"})
	if !res.IsError {
		t.Fatal("expected hex error")
	}
}

func TestWaitStoppedAttach(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gs2.sock")
	fs := fakeserver.New(path)
	if err := fs.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fs.Close() })

	sess := mcpserver.NewSession(mcpserver.Config{AttachSocket: path})
	cs := connectMCP(t, sess)
	res := call(t, cs, "connect", map[string]any{})
	if res.IsError {
		t.Fatal(res.Content)
	}
	header := make([]byte, 72)
	header[0] = types.STOP_PAUSE
	header[28] = 40
	fs.InjectEvent(types.EVT_STOPPED, header)
	res = call(t, cs, "ping", map[string]any{})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "wait_stopped", map[string]any{"timeout_s": 2.0})
	if res.IsError {
		t.Fatal(res.Content)
	}
	var st struct {
		Reason uint32 `json:"reason"`
	}
	decodeOut(t, res, &st)
	if st.Reason != types.STOP_PAUSE {
		t.Fatalf("%+v", st)
	}
}

func TestPingAfterQuit(t *testing.T) {
	sess := mcpserver.NewSession(mcpserver.Config{
		GS2Bin:   os.Args[0],
		ChildEnv: append(os.Environ(), "GS2_FAKEEMU=1"),
	})
	cs := connectMCP(t, sess)
	res := call(t, cs, "launch", map[string]any{"platform": 2})
	if res.IsError {
		t.Fatalf("launch: %s", errText(res))
	}
	res = call(t, cs, "quit", map[string]any{})
	if res.IsError {
		t.Fatalf("quit: %s", errText(res))
	}
	res = call(t, cs, "ping", map[string]any{})
	if !res.IsError {
		t.Fatal("expected ping error after quit")
	}
}

func TestPingAfterDisconnect(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gs2.sock")
	fs := fakeserver.New(path)
	if err := fs.Start(); err != nil {
		t.Fatal(err)
	}
	sess := mcpserver.NewSession(mcpserver.Config{AttachSocket: path})
	cs := connectMCP(t, sess)
	res := call(t, cs, "connect", map[string]any{})
	if res.IsError {
		t.Fatalf("connect: %s", errText(res))
	}
	_ = fs.Close()
	res = call(t, cs, "ping", map[string]any{})
	if !res.IsError {
		t.Fatal("expected ping error after disconnect")
	}
}

func TestDoubleLaunchRejected(t *testing.T) {
	sess := mcpserver.NewSession(mcpserver.Config{
		GS2Bin:   os.Args[0],
		ChildEnv: append(os.Environ(), "GS2_FAKEEMU=1"),
	})
	cs := connectMCP(t, sess)
	res := call(t, cs, "launch", map[string]any{"platform": 2})
	if res.IsError {
		t.Fatal(res.Content)
	}
	res = call(t, cs, "launch", map[string]any{"platform": 2})
	if !res.IsError {
		t.Fatal("expected double-launch error")
	}
}

func TestRasterBreakpoints(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gs2.sock")
	fs := fakeserver.New(path)
	if err := fs.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fs.Close() })
	cs := connectMCP(t, mcpserver.NewSession(mcpserver.Config{AttachSocket: path}))
	if res := call(t, cs, "connect", map[string]any{}); res.IsError {
		t.Fatal(res.Content)
	}
	for _, args := range []map[string]any{{"kind": "RASTER", "v": 0}, {"kind": "RASTER", "h": 35}} {
		if res := call(t, cs, "bp_set", args); res.IsError {
			t.Fatal(res.Content)
		}
	}
	var list struct {
		Breakpoints []struct {
			Kind    string
			V, H    *uint16
			Address uint32
		}
	}
	decodeOut(t, call(t, cs, "bp_list", map[string]any{}), &list)
	b := list.Breakpoints
	if len(b) != 2 || b[0].Kind != "RASTER" || b[0].V == nil || *b[0].V != 0 || b[0].H == nil || *b[0].H != 0 || b[1].V != nil || b[1].H == nil || *b[1].H != 35 || b[1].Address != 0xffff0023 {
		t.Fatalf("%+v", list)
	}
	for _, args := range []map[string]any{{"kind": "EXEC"}, {"kind": "RASTER"}, {"kind": "RASTER", "h": 65}, {"kind": "RASTER", "v": 312}, {"kind": "RASTER", "address": 0, "v": 1}} {
		if res := call(t, cs, "bp_set", args); !res.IsError {
			t.Fatalf("accepted %+v", args)
		}
	}
}

func TestStateDeviceNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gs2.sock")
	fs := fakeserver.New(path)
	if err := fs.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fs.Close() })
	cs := connectMCP(t, mcpserver.NewSession(mcpserver.Config{AttachSocket: path}))
	if res := call(t, cs, "connect", map[string]any{}); res.IsError {
		t.Fatal(errText(res))
	}

	for _, tc := range []struct {
		selector any
		length   int
	}{
		{"ENSONIQ", 784}, {"ensoniq", 784}, {"DISK_II", 60}, {"MOUSE", 32},
		{9, 60}, {16, 32}, {17, 32}, {21, 784}, {22, 784},
	} {
		key := "device_name"
		if _, ok := tc.selector.(int); ok {
			key = "device_id"
		}
		res := call(t, cs, "state_get", map[string]any{key: tc.selector})
		if res.IsError {
			t.Fatalf("%v: %s", tc.selector, errText(res))
		}
		var out struct {
			Length int
			Parsed struct{ Oscillators []any }
		}
		decodeOut(t, res, &out)
		if out.Length != tc.length || (tc.length == 784 && len(out.Parsed.Oscillators) != 32) {
			t.Errorf("device %v: length %d, oscillators %d", tc.selector, out.Length, len(out.Parsed.Oscillators))
		}
	}
	for _, args := range []map[string]any{{"device_name": "mouse"}, {"device_id": 16}, {"device_id": 17}} {
		args["blob"] = "0100000000000000"
		if res := call(t, cs, "state_set", args); res.IsError {
			t.Fatal(errText(res))
		}
	}
	for _, args := range []map[string]any{{"device_name": "missing"}, {"device_name": "MOUSE", "device_id": 21}, {"device_name": "ENSONIQ"}} {
		args["blob"] = "0100000000000000"
		if res := call(t, cs, "state_set", args); !res.IsError {
			t.Errorf("unexpected success for %v", args)
		}
	}
}
