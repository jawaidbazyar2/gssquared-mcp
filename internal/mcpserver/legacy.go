package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type registerMaskKey struct{}

// Translate deprecated inputs before SDK validation. Keep the legacy mask in
// the request context so explicit zero writes and unknown bits survive intact.
func legacyInputs(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		call, ok := req.(*mcp.CallToolRequest)
		if !ok {
			return next(ctx, method, req)
		}
		switch call.Params.Name {
		case "state_get", "state_set", "launch", "key_event", "key_down", "key_up", "tap_key", "mouse_event", "mouse_move", "mouse_down", "mouse_up", "video_text", "bp_set", "set_regs":
		default:
			return next(ctx, method, req)
		}
		var args map[string]json.RawMessage
		if json.Unmarshal(call.Params.Arguments, &args) != nil {
			return next(ctx, method, req)
		}
		changed := false
		var invalid error
		convert := func(old, key string) {
			raw, ok := args[old]
			if !ok || invalid != nil {
				return
			}
			if old != key && args[key] != nil {
				invalid = fmt.Errorf("specify only %s", key)
				return
			}
			if old == key && len(raw) > 0 && (raw[0] == '"' || raw[0] == '[') {
				return
			}
			var n uint32
			if string(raw) == "null" && (old == "flags" || old == "mask") {
				delete(args, old)
				changed = true
				return
			}
			if string(raw) == "null" || json.Unmarshal(raw, &n) != nil {
				invalid = fmt.Errorf("invalid %s", key)
				return
			}
			delete(args, old)
			changed = true
			switch old {
			case "device_id":
				// Early MCP releases advertised the pre-1.1 IDs.
				switch n {
				case 17:
					n = types.DEVICE_ID_MOUSE
				case 22:
					n = types.DEVICE_ID_ENSONIQ
				}
				name := types.DeviceName(n)
				if name == "" {
					invalid = fmt.Errorf("unknown device, use DISK_II, MOUSE or ENSONIQ")
					return
				}
				args[key], invalid = json.Marshal(name)
			case "mask":
				ctx = context.WithValue(ctx, registerMaskKey{}, n)
			case "platform":
				args[key] = json.RawMessage(fmt.Sprintf(`"%d"`, n))
			case "mod", "flags":
				args[key] = json.RawMessage(fmt.Sprintf(`["#%d"]`, n))
			default:
				args[key] = json.RawMessage(fmt.Sprintf(`"#%d"`, n))
			}
		}
		switch call.Params.Name {
		case "state_get", "state_set":
			convert("device_id", "device_name")
		case "launch":
			convert("platform", "platform")
		case "key_event", "key_down", "key_up", "tap_key":
			convert("scancode", "key")
			convert("mod", "modifiers")
		case "video_text":
			convert("page", "page")
			convert("mode", "mode")
		case "bp_set":
			convert("flags", "flags")
		case "set_regs":
			convert("mask", "mask")
		default:
			convert("button", "button")
		}
		if invalid != nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: invalid.Error()}}}, nil
		}
		if changed {
			raw, err := json.Marshal(args)
			if err != nil {
				return nil, err
			}
			call.Params.Arguments = raw
		}
		return next(ctx, method, req)
	}
}
