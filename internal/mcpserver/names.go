package mcpserver

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gssquared/gssquared-mcp/internal/types"
)

// Contiguous SDL3 scancode ranges from SDL_scancode.h. Keep the Go sidecar
// independent of the SDL runtime. Digit names refer to the physical keys.
var keyCodes = func() map[string]uint32 {
	codes := make(map[string]uint32)
	add := func(start uint32, names string) {
		for i, name := range strings.Fields(names) {
			codes[name] = start + uint32(i)
		}
	}
	add(4, `A B C D E F G H I J K L M N O P Q R S T U V W X Y Z 1 2 3 4 5 6 7 8 9 0 RETURN ESCAPE BACKSPACE
TAB SPACE MINUS EQUALS LEFTBRACKET RIGHTBRACKET BACKSLASH NONUSHASH SEMICOLON APOSTROPHE GRAVE
COMMA PERIOD SLASH CAPSLOCK F1 F2 F3 F4 F5 F6 F7 F8 F9 F10 F11 F12 PRINTSCREEN SCROLLLOCK PAUSE
INSERT HOME PAGEUP DELETE END PAGEDOWN RIGHT LEFT DOWN UP NUMLOCKCLEAR KP_DIVIDE KP_MULTIPLY
KP_MINUS KP_PLUS KP_ENTER KP_1 KP_2 KP_3 KP_4 KP_5 KP_6 KP_7 KP_8 KP_9 KP_0 KP_PERIOD
NONUSBACKSLASH APPLICATION POWER KP_EQUALS F13 F14 F15 F16 F17 F18 F19 F20 F21 F22 F23 F24
EXECUTE HELP MENU SELECT STOP AGAIN UNDO CUT COPY PASTE FIND MUTE VOLUMEUP VOLUMEDOWN`)
	add(133, `KP_COMMA KP_EQUALSAS400 INTERNATIONAL1 INTERNATIONAL2 INTERNATIONAL3 INTERNATIONAL4
INTERNATIONAL5 INTERNATIONAL6 INTERNATIONAL7 INTERNATIONAL8 INTERNATIONAL9 LANG1 LANG2 LANG3
LANG4 LANG5 LANG6 LANG7 LANG8 LANG9 ALTERASE SYSREQ CANCEL CLEAR PRIOR RETURN2 SEPARATOR OUT
OPER CLEARAGAIN CRSEL EXSEL FRONT`)
	add(176, `KP_00 KP_000 THOUSANDSSEPARATOR DECIMALSEPARATOR CURRENCYUNIT CURRENCYSUBUNIT KP_LEFTPAREN
KP_RIGHTPAREN KP_LEFTBRACE KP_RIGHTBRACE KP_TAB KP_BACKSPACE KP_A KP_B KP_C KP_D KP_E KP_F
KP_XOR KP_POWER KP_PERCENT KP_LESS KP_GREATER KP_AMPERSAND KP_DBLAMPERSAND KP_VERTICALBAR
KP_DBLVERTICALBAR KP_COLON KP_HASH KP_SPACE KP_AT KP_EXCLAM KP_MEMSTORE KP_MEMRECALL
KP_MEMCLEAR KP_MEMADD KP_MEMSUBTRACT KP_MEMMULTIPLY KP_MEMDIVIDE KP_PLUSMINUS KP_CLEAR
KP_CLEARENTRY KP_BINARY KP_OCTAL KP_DECIMAL KP_HEXADECIMAL`)
	add(224, `LCTRL LSHIFT LALT LGUI RCTRL RSHIFT RALT RGUI`)
	add(257, `MODE SLEEP WAKE CHANNEL_INCREMENT CHANNEL_DECREMENT MEDIA_PLAY MEDIA_PAUSE MEDIA_RECORD
MEDIA_FAST_FORWARD MEDIA_REWIND MEDIA_NEXT_TRACK MEDIA_PREVIOUS_TRACK MEDIA_STOP MEDIA_EJECT
MEDIA_PLAY_PAUSE MEDIA_SELECT AC_NEW AC_OPEN AC_CLOSE AC_EXIT AC_SAVE AC_PRINT AC_PROPERTIES
AC_SEARCH AC_HOME AC_BACK AC_FORWARD AC_STOP AC_REFRESH AC_BOOKMARKS SOFTLEFT SOFTRIGHT CALL
ENDCALL`)
	codes["ENTER"] = codes["RETURN"]
	codes["ESC"] = codes["ESCAPE"]
	return codes
}()

const keyboardHelp = " Use key names A-Z, 0-9, F1-F24, RETURN, ESCAPE, SPACE, TAB, BACKSPACE, DELETE, LEFT, RIGHT, UP, DOWN, LCTRL, RCTRL, LSHIFT, RSHIFT, LALT, RALT, LGUI, RGUI or any SDL3 scancode name without the prefix. Optional modifiers include CTRL, SHIFT, ALT and GUI."

var modifiers = map[string]uint32{
	"LSHIFT": 1, "RSHIFT": 2, "SHIFT": 3, "LEVEL5": 4,
	"LCTRL": 0x40, "RCTRL": 0x80, "CTRL": 0xc0,
	"LALT": 0x100, "RALT": 0x200, "ALT": 0x300,
	"LGUI": 0x400, "RGUI": 0x800, "GUI": 0xc00,
	"NUM": 0x1000, "CAPS": 0x2000, "MODE": 0x4000, "SCROLL": 0x8000,
}
var buttons = map[string]uint32{"LEFT": 1, "MIDDLE": 2, "RIGHT": 3, "X1": 4, "X2": 5}
var pages = map[string]uint32{"CURRENT": 0, "PAGE1": 1, "PAGE2": 2}
var modes = map[string]uint32{"CURRENT": 0, "TEXT40": types.VIDEO_MODE_TEXT40, "TEXT80": types.VIDEO_MODE_TEXT80}
var breakpointFlags = map[string]uint32{"ENABLED": types.BP_FLAG_ENABLED, "TEMPORARY": types.BP_FLAG_TEMPORARY, "DATA_MATCH": types.BP_FLAG_DATA_MATCH}
var videoFlags = map[string]uint32{"TEXT": types.VF_TEXT, "MIX": types.VF_MIX, "PAGE2": types.VF_PAGE2, "HIRES": types.VF_HIRES, "80COL": types.VF_80COL, "ALTCHAR": types.VF_ALTCHAR}
var events = map[string]uint32{"EVT_STOPPED": types.EVT_STOPPED, "EVT_RUN_STATE": types.EVT_RUN_STATE}

func namedValue(field, name string, values map[string]uint32) (uint32, error) {
	name = strings.ToUpper(strings.TrimSpace(name))
	if v, ok := values[name]; ok {
		return v, nil
	}
	// The compatibility middleware prefixes old integers to distinguish them from digit keys.
	if strings.HasPrefix(name, "#") {
		if v, err := strconv.ParseUint(name[1:], 10, 32); err == nil {
			return uint32(v), nil
		}
	}
	return 0, fmt.Errorf("unknown %s %q", field, name)
}

func namedMask(field string, names []string, values map[string]uint32) (uint32, error) {
	var mask uint32
	for _, name := range names {
		v, err := namedValue(field, name, values)
		if err != nil {
			return 0, err
		}
		mask |= v
	}
	return mask, nil
}

func valueName(v uint32, values map[string]uint32) string {
	for name, value := range values {
		if v == value {
			return name
		}
	}
	return "UNKNOWN"
}

func flagNames(mask uint32, values map[string]uint32) []string {
	names := []string{}
	for bit := uint32(1); bit != 0; bit <<= 1 {
		if mask&bit != 0 {
			names = append(names, valueName(bit, values))
		}
	}
	return names
}
