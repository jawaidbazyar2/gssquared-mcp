package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gssquared/gssquared-mcp/internal/fakeserver"
	"github.com/gssquared/gssquared-mcp/internal/mcpserver"
	"github.com/gssquared/gssquared-mcp/internal/types"
)

func TestNamedSchemas(t *testing.T) {
	cs := connectMCP(t, mcpserver.NewSession(mcpserver.Config{}))
	for tool, err := range cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(tool.InputSchema)
		var schema struct {
			Properties map[string]struct{ Type any }
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatal(err)
		}
		check := func(field, want string) {
			got := schema.Properties[field].Type
			if want == "" && got == nil {
				return
			}
			if alternatives, ok := got.([]any); ok {
				for _, v := range alternatives {
					if v == want {
						return
					}
				}
			}
			if got != want {
				t.Errorf("%s.%s type %v want %s: %s", tool.Name, field, got, want, raw)
			}
		}
		switch tool.Name {
		case "key_event", "tap_key", "key_down", "key_up":
			check("key", "string")
			check("modifiers", "array")
			check("scancode", "")
			check("mod", "")
			if !strings.Contains(tool.Description, "RETURN") {
				t.Error(tool.Name, "missing key names")
			}
		case "launch":
			check("platform", "string")
		case "video_text":
			check("mode", "string")
			check("page", "string")
		case "mouse_event", "mouse_down", "mouse_up":
			check("button", "string")
		case "bp_set":
			check("flags", "array")
		case "set_regs":
			check("mask", "")
		}
	}
}

func TestConfigPlatforms(t *testing.T) {
	for id, name := range []string{"apple2", "apple2plus", "apple2e", "apple2e_enhanced", "apple2e_65816", "apple2gs", "apple2gs_rom3"} {
		got, err := types.ParsePlatform(name)
		if err != nil || got != uint32(id) || types.ConfigPlatformName(got) != name {
			t.Errorf("%s: %d %v", name, got, err)
		}
	}
}

func TestNamedRequestsMatchLegacy(t *testing.T) {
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
	type args = map[string]any
	for _, tc := range []struct {
		name          string
		op            uint32
		named, legacy args
	}{
		{"key_event", types.KEYEVENT, args{"key": "1", "down": true, "modifiers": []string{"LSHIFT", "LCTRL"}}, args{"scancode": 30, "down": true, "mod": 65}},
		{"key_down", types.KEYEVENT, args{"key": "f12", "modifiers": []string{"CTRL"}}, args{"scancode": 69, "mod": 192}},
		{"key_up", types.KEYEVENT, args{"key": "LEFT"}, args{"scancode": 80}},
		{"tap_key", types.KEYEVENT, args{"key": "RETURN"}, args{"scancode": 40}},
		{"mouse_down", types.MOUSEEVENT, args{"button": "RIGHT", "x": 12, "y": 30}, args{"button": 3, "x": 12, "y": 30}},
		{"video_text", types.VIDEO_TEXT, args{"page": "PAGE2", "mode": "TEXT80"}, args{"page": 2, "mode": 2}},
		{"bp_set", types.BP_SET, args{"kind": "EXEC", "address": 8192, "flags": []string{"ENABLED", "TEMPORARY"}}, args{"kind": "EXEC", "address": 8192, "flags": 3}},
		{"bp_set", types.BP_SET, args{"kind": "EXEC", "address": 8192, "flags": []string{}}, args{"kind": "EXEC", "address": 8192, "flags": 0}},
		{"set_regs", types.SET_REGS, args{"pc": 0, "a": 2}, args{"mask": 1, "a": 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			send := func(a args) []byte {
				res := call(t, cs, tc.name, a)
				if res.IsError {
					t.Fatal(errText(res))
				}
				op, payload := fs.LastRequest()
				if op != tc.op {
					t.Fatalf("wrong command %x", op)
				}
				return payload
			}
			if a, b := send(tc.named), send(tc.legacy); !bytes.Equal(a, b) {
				t.Fatalf("named %x, legacy %x", a, b)
			}
		})
	}
	for _, a := range []args{{"key": "NOT_A_KEY"}, {"key": "A", "scancode": 5}, {"key": "B", "modifiers": []string{"BAD"}}} {
		if res := call(t, cs, "key_down", a); !res.IsError {
			t.Errorf("accepted %v", a)
		}
	}
	fs.InjectEvent(types.EVT_RUN_STATE, []byte{0, 0, 0, 0})
	if res := call(t, cs, "ping", args{}); res.IsError {
		t.Fatal(errText(res))
	}
	var event struct {
		ID   uint32 `json:"event_id"`
		Name string `json:"event_name"`
	}
	decodeOut(t, call(t, cs, "wait_event", args{"timeout_s": 1}), &event)
	if event.ID != types.EVT_RUN_STATE || event.Name != "EVT_RUN_STATE" {
		t.Errorf("event %+v", event)
	}
}
