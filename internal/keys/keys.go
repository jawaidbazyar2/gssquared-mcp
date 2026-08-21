// Package keys holds SDL3 scancode / keymod constants and a US-layout ASCII map.
package keys

import "fmt"

const (
	SCANCODE_A = 4
	SCANCODE_B = 5
	SCANCODE_C = 6
	SCANCODE_D = 7
	SCANCODE_E = 8
	SCANCODE_F = 9
	SCANCODE_G = 10
	SCANCODE_H = 11
	SCANCODE_I = 12
	SCANCODE_J = 13
	SCANCODE_K = 14
	SCANCODE_L = 15
	SCANCODE_M = 16
	SCANCODE_N = 17
	SCANCODE_O = 18
	SCANCODE_P = 19
	SCANCODE_Q = 20
	SCANCODE_R = 21
	SCANCODE_S = 22
	SCANCODE_T = 23
	SCANCODE_U = 24
	SCANCODE_V = 25
	SCANCODE_W = 26
	SCANCODE_X = 27
	SCANCODE_Y = 28
	SCANCODE_Z = 29

	SCANCODE_1 = 30
	SCANCODE_2 = 31
	SCANCODE_3 = 32
	SCANCODE_4 = 33
	SCANCODE_5 = 34
	SCANCODE_6 = 35
	SCANCODE_7 = 36
	SCANCODE_8 = 37
	SCANCODE_9 = 38
	SCANCODE_0 = 39

	SCANCODE_RETURN    = 40
	SCANCODE_ESCAPE    = 41
	SCANCODE_BACKSPACE = 42
	SCANCODE_TAB       = 43
	SCANCODE_SPACE     = 44

	SCANCODE_MINUS        = 45
	SCANCODE_EQUALS       = 46
	SCANCODE_LEFTBRACKET  = 47
	SCANCODE_RIGHTBRACKET = 48
	SCANCODE_BACKSLASH    = 49
	SCANCODE_SEMICOLON    = 51
	SCANCODE_APOSTROPHE   = 52
	SCANCODE_GRAVE        = 53
	SCANCODE_COMMA        = 54
	SCANCODE_PERIOD       = 55
	SCANCODE_SLASH        = 56

	SCANCODE_F12 = 69

	SCANCODE_RIGHT = 79
	SCANCODE_LEFT  = 80
	SCANCODE_DOWN  = 81
	SCANCODE_UP    = 82

	SCANCODE_LCTRL  = 224
	SCANCODE_LSHIFT = 225
	SCANCODE_RCTRL  = 228
	SCANCODE_RSHIFT = 229

	KMOD_NONE   = 0
	KMOD_LSHIFT = 0x0001
	KMOD_RSHIFT = 0x0002
	KMOD_LCTRL  = 0x0040
	KMOD_RCTRL  = 0x0080
	KMOD_CTRL   = KMOD_LCTRL | KMOD_RCTRL
	KMOD_SHIFT  = KMOD_LSHIFT | KMOD_RSHIFT
)

type asciiKey struct {
	scancode   uint32
	needsShift bool
}

var asciiKeys = map[rune]asciiKey{
	' ':  {SCANCODE_SPACE, false},
	'\n': {SCANCODE_RETURN, false},
	'\r': {SCANCODE_RETURN, false},
	'\t': {SCANCODE_TAB, false},
	'`':  {SCANCODE_GRAVE, false},
	'~':  {SCANCODE_GRAVE, true},
	'1':  {SCANCODE_1, false},
	'!':  {SCANCODE_1, true},
	'2':  {SCANCODE_2, false},
	'@':  {SCANCODE_2, true},
	'3':  {SCANCODE_3, false},
	'#':  {SCANCODE_3, true},
	'4':  {SCANCODE_4, false},
	'$':  {SCANCODE_4, true},
	'5':  {SCANCODE_5, false},
	'%':  {SCANCODE_5, true},
	'6':  {SCANCODE_6, false},
	'^':  {SCANCODE_6, true},
	'7':  {SCANCODE_7, false},
	'&':  {SCANCODE_7, true},
	'8':  {SCANCODE_8, false},
	'*':  {SCANCODE_8, true},
	'9':  {SCANCODE_9, false},
	'(':  {SCANCODE_9, true},
	'0':  {SCANCODE_0, false},
	')':  {SCANCODE_0, true},
	'-':  {SCANCODE_MINUS, false},
	'_':  {SCANCODE_MINUS, true},
	'=':  {SCANCODE_EQUALS, false},
	'+':  {SCANCODE_EQUALS, true},
	'[':  {SCANCODE_LEFTBRACKET, false},
	'{':  {SCANCODE_LEFTBRACKET, true},
	']':  {SCANCODE_RIGHTBRACKET, false},
	'}':  {SCANCODE_RIGHTBRACKET, true},
	'\\': {SCANCODE_BACKSLASH, false},
	'|':  {SCANCODE_BACKSLASH, true},
	';':  {SCANCODE_SEMICOLON, false},
	':':  {SCANCODE_SEMICOLON, true},
	'\'': {SCANCODE_APOSTROPHE, false},
	'"':  {SCANCODE_APOSTROPHE, true},
	',':  {SCANCODE_COMMA, false},
	'<':  {SCANCODE_COMMA, true},
	'.':  {SCANCODE_PERIOD, false},
	'>':  {SCANCODE_PERIOD, true},
	'/':  {SCANCODE_SLASH, false},
	'?':  {SCANCODE_SLASH, true},
}

func init() {
	for i, ch := range "abcdefghijklmnopqrstuvwxyz" {
		sc := uint32(SCANCODE_A + i)
		asciiKeys[ch] = asciiKey{sc, false}
		asciiKeys[ch-'a'+'A'] = asciiKey{sc, true}
	}
}

func ASCIIToKey(ch rune) (scancode uint32, needsShift bool, err error) {
	k, ok := asciiKeys[ch]
	if !ok {
		return 0, false, fmt.Errorf("unsupported character for type_text: %q", ch)
	}
	return k.scancode, k.needsShift, nil
}
