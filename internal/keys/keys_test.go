package keys_test

import (
	"testing"

	"github.com/gssquared/gssquared-mcp/internal/keys"
)

func TestASCIIToKey(t *testing.T) {
	cases := []struct {
		ch    rune
		scan  uint32
		shift bool
	}{
		{'a', keys.SCANCODE_A, false},
		{'A', keys.SCANCODE_A, true},
		{'1', keys.SCANCODE_1, false},
		{'!', keys.SCANCODE_1, true},
		{'\n', keys.SCANCODE_RETURN, false},
		{' ', keys.SCANCODE_SPACE, false},
		{'?', keys.SCANCODE_SLASH, true},
		{'"', keys.SCANCODE_APOSTROPHE, true},
	}
	for _, tc := range cases {
		sc, sh, err := keys.ASCIIToKey(tc.ch)
		if err != nil {
			t.Fatalf("%q: %v", tc.ch, err)
		}
		if sc != tc.scan || sh != tc.shift {
			t.Fatalf("%q sc=%d shift=%v want %d %v", tc.ch, sc, sh, tc.scan, tc.shift)
		}
	}
	if _, _, err := keys.ASCIIToKey('é'); err == nil {
		t.Fatal("expected error")
	}
}
