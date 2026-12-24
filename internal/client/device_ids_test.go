package client

import (
	"errors"
	"testing"

	"github.com/gssquared/gssquared-mcp/internal/types"
)

func TestDeviceIDs(t *testing.T) {
	for name, want := range map[string]uint32{"DISK_II": 9, "MOUSE": 16, "ENSONIQ": 21, "16": 16, "21": 21} {
		if got, err := types.ParseDevice(name); err != nil || got != want {
			t.Errorf("ParseDevice(%q) = %d, %v, want %d", name, got, err, want)
		}
	}
}

func TestLegacyDeviceID(t *testing.T) {
	unknown := &ProtocolError{Code: types.E_INTERNAL, Message: "unknown device"}
	for _, tc := range []struct {
		op, id uint32
		err    error
		want   uint32
	}{
		{types.STATE_GET, 16, unknown, 17},
		{types.STATE_SET, 16, unknown, 17},
		{types.STATE_GET, 21, unknown, 22},
		{types.STATE_SET, 21, unknown, 0},
		{types.STATE_GET, 9, unknown, 0},
		{types.STATE_SET, 16, errors.New("timeout"), 0},
		{types.STATE_SET, 16, nil, 0},
		{types.STATE_GET, 21, &ProtocolError{Code: types.E_INTERNAL, Message: "no ensoniq"}, 0},
	} {
		if got, ok := legacyDeviceID(tc.op, tc.id, tc.err); got != tc.want || ok != (tc.want != 0) {
			t.Errorf("legacyDeviceID(%d, %d, %v) = %d, %v, want %d", tc.op, tc.id, tc.err, got, ok, tc.want)
		}
	}
}
