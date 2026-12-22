package mcpserver

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/gssquared/gssquared-mcp/internal/types"
)

func parsePlatformAny(v any) (int, error) {
	if v == nil {
		return 0, fmt.Errorf("platform is required (0-5 or II/IIe/IIgs/...)")
	}
	switch x := v.(type) {
	case string:
		return parsePlatformString(x)
	case float64:
		id := int(x)
		if id < 0 || id > 5 {
			return 0, fmt.Errorf("platform id must be 0-5, got %d", id)
		}
		return id, nil
	case json.Number:
		n, err := x.Int64()
		if err != nil {
			return 0, fmt.Errorf("invalid platform: %w", err)
		}
		id := int(n)
		if id < 0 || id > 5 {
			return 0, fmt.Errorf("platform id must be 0-5, got %d", id)
		}
		return id, nil
	case json.RawMessage:
		return parsePlatform(x)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return 0, fmt.Errorf("invalid platform %v", v)
		}
		return parsePlatform(b)
	}
}

func parsePlatform(raw json.RawMessage) (int, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 {
		return 0, fmt.Errorf("platform is required (0-5 or II/IIe/IIgs/...)")
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return 0, fmt.Errorf("invalid platform: %w", err)
		}
		return parsePlatformString(s)
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, fmt.Errorf("invalid platform: %w", err)
	}
	id := int(n)
	if id < 0 || id > 5 {
		return 0, fmt.Errorf("platform id must be 0-5, got %d", id)
	}
	return id, nil
}

func parsePlatformString(s string) (int, error) {
	s = strings.TrimSpace(s)
	if n, err := strconv.Atoi(s); err == nil {
		if n < 0 || n > 5 {
			return 0, fmt.Errorf("platform id must be 0-5, got %d", n)
		}
		return n, nil
	}
	switch strings.ToLower(strings.ReplaceAll(s, " ", "")) {
	case "ii", "appleii", "0":
		return types.PLATFORM_APPLE_II, nil
	case "ii+", "iiplus", "appleiiplus", "1":
		return types.PLATFORM_APPLE_II_PLUS, nil
	case "iie", "appleiie", "2":
		return types.PLATFORM_APPLE_IIE, nil
	case "iieenhanced", "enhanced", "3":
		return types.PLATFORM_APPLE_IIE_ENHANCED, nil
	case "iie65816", "65816", "4":
		return types.PLATFORM_APPLE_IIE_65816, nil
	case "iigs", "gs", "appleiigs", "5":
		return types.PLATFORM_APPLE_IIGS, nil
	default:
		return 0, fmt.Errorf("unknown platform %q (use 0-5 or II, II Plus, IIe, IIe Enhanced, IIe 65816, IIgs)", s)
	}
}

func parseDomain(s string) (uint32, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return types.MEM_MAIN, nil
	}
	if n, err := strconv.Atoi(s); err == nil {
		return uint32(n), nil
	}
	switch strings.ToUpper(strings.ReplaceAll(s, "-", "_")) {
	case "MAIN":
		return types.MEM_MAIN, nil
	case "MEGAII":
		return types.MEM_MEGAII, nil
	case "ENSONIQ":
		return types.MEM_ENSONIQ, nil
	case "ADBMICRO":
		return types.MEM_ADBMICRO, nil
	case "MAIN_RAW", "MAINRAW":
		return types.MEM_MAIN_RAW, nil
	case "MEGAII_RAW", "MEGAIIRAW":
		return types.MEM_MEGAII_RAW, nil
	default:
		return 0, fmt.Errorf("unknown domain %q (MAIN, MEGAII, ENSONIQ, MAIN_RAW, MEGAII_RAW)", s)
	}
}

func parseKind(s string) (uint8, error) {
	s = strings.TrimSpace(s)
	if n, err := strconv.Atoi(s); err == nil {
		return uint8(n), nil
	}
	switch strings.ToUpper(s) {
	case "EXEC":
		return types.BP_KIND_EXEC, nil
	case "DATA":
		return types.BP_KIND_DATA, nil
	case "IO":
		return types.BP_KIND_IO, nil
	case "RASTER":
		return types.BP_KIND_RASTER, nil
	default:
		return 0, fmt.Errorf("unknown kind %q (EXEC, DATA, IO, RASTER)", s)
	}
}

func parseMouseKind(s string) (uint32, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return types.MOUSE_KIND_MOVE, nil
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n < 0 || n > 2 {
			return 0, fmt.Errorf("mouse kind must be 0-2 (MOVE/DOWN/UP), got %d", n)
		}
		return uint32(n), nil
	}
	switch strings.ToUpper(s) {
	case "MOVE", "MOTION":
		return types.MOUSE_KIND_MOVE, nil
	case "DOWN":
		return types.MOUSE_KIND_DOWN, nil
	case "UP":
		return types.MOUSE_KIND_UP, nil
	default:
		return 0, fmt.Errorf("unknown mouse kind %q (MOVE, DOWN, UP)", s)
	}
}

func parseMouseSpace(s string) (uint32, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return types.MOUSE_SPACE_WINDOW, nil
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n != 0 && n != 1 {
			return 0, fmt.Errorf("mouse space must be 0 (WINDOW) or 1 (EM), got %d", n)
		}
		return uint32(n), nil
	}
	switch strings.ToUpper(strings.ReplaceAll(s, " ", "_")) {
	case "WINDOW", "SDL":
		return types.MOUSE_SPACE_WINDOW, nil
	case "EM", "EVENT_MANAGER", "EVENTMANAGER", "SHR":
		return types.MOUSE_SPACE_EM, nil
	default:
		return 0, fmt.Errorf("unknown mouse space %q (WINDOW or EM)", s)
	}
}

func parseAccess(s string) (uint8, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return types.BP_ACCESS_NONE, nil
	}
	if n, err := strconv.Atoi(s); err == nil {
		return uint8(n), nil
	}
	switch strings.ToUpper(s) {
	case "NONE":
		return types.BP_ACCESS_NONE, nil
	case "R":
		return types.BP_ACCESS_R, nil
	case "W":
		return types.BP_ACCESS_W, nil
	case "RW":
		return types.BP_ACCESS_RW, nil
	default:
		return 0, fmt.Errorf("unknown access %q (NONE, R, W, RW)", s)
	}
}

func domainName(d uint32) string {
	switch d {
	case types.MEM_MAIN:
		return "MAIN"
	case types.MEM_MEGAII:
		return "MEGAII"
	case types.MEM_ENSONIQ:
		return "ENSONIQ"
	case types.MEM_ADBMICRO:
		return "ADBMICRO"
	case types.MEM_MAIN_RAW:
		return "MAIN_RAW"
	case types.MEM_MEGAII_RAW:
		return "MEGAII_RAW"
	default:
		return strconv.FormatUint(uint64(d), 10)
	}
}

func kindName(k uint8) string {
	switch k {
	case types.BP_KIND_EXEC:
		return "EXEC"
	case types.BP_KIND_DATA:
		return "DATA"
	case types.BP_KIND_RASTER:
		return "RASTER"
	case types.BP_KIND_IO:
		return "IO"
	default:
		return strconv.Itoa(int(k))
	}
}

func accessName(a uint8) string {
	switch a {
	case types.BP_ACCESS_NONE:
		return "NONE"
	case types.BP_ACCESS_R:
		return "R"
	case types.BP_ACCESS_W:
		return "W"
	case types.BP_ACCESS_RW:
		return "RW"
	default:
		return strconv.Itoa(int(a))
	}
}

func bytesTrim(b []byte) []byte {
	i, j := 0, len(b)
	for i < j && (b[i] == ' ' || b[i] == '\n' || b[i] == '\t' || b[i] == '\r') {
		i++
	}
	for j > i && (b[j-1] == ' ' || b[j-1] == '\n' || b[j-1] == '\t' || b[j-1] == '\r') {
		j--
	}
	return b[i:j]
}
