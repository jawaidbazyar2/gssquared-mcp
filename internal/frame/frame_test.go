package frame_test

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/gssquared/gssquared-mcp/internal/frame"
	"github.com/gssquared/gssquared-mcp/internal/types"
)

func golden(t *testing.T, name string) []byte {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", "golden", name)
	txt, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	b, err := hex.DecodeString(string(txt))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestGoldenHelloPingStatusMem(t *testing.T) {
	cases := []struct {
		file    string
		typ     uint32
		seq     uint32
		payload int
	}{
		{"hello_req.hex", types.HELLO, 1, 8},
		{"hello_reply.hex", types.HELLO, 1, 12},
		{"get_status_req.hex", types.GET_STATUS, 2, 0},
		{"get_status_reply.hex", types.GET_STATUS, 2, 8},
		{"readmem_req.hex", types.READMEM, 3, 12},
		{"readmem_reply.hex", types.READMEM, 3, 0x28},
		{"writemem_req.hex", types.WRITEMEM, 4, 12 + 0x28},
		{"writemem_reply.hex", types.WRITEMEM, 4, 0},
		{"ping_req.hex", types.PING, 5, 0},
		{"ping_reply.hex", types.PING, 5, 0},
		{"bp_set_req.hex", types.BP_SET, 6, 32},
		{"evt_stopped.hex", types.EVENT, 99, 4 + 72},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			raw := golden(t, tc.file)
			typ, seq, n, err := frame.UnpackHeader(raw)
			if err != nil {
				t.Fatal(err)
			}
			if typ != tc.typ || seq != tc.seq || int(n) != tc.payload {
				t.Fatalf("header type=0x%x seq=%d n=%d want type=0x%x seq=%d n=%d", typ, seq, n, tc.typ, tc.seq, tc.payload)
			}
			packed, err := frame.Pack(typ, seq, raw[frame.HeaderSize:])
			if err != nil {
				t.Fatal(err)
			}
			if string(packed) != string(raw) {
				t.Fatalf("roundtrip mismatch\n got %x\nwant %x", packed, raw)
			}
		})
	}
}

func TestPackUnpackEmpty(t *testing.T) {
	raw, err := frame.Pack(types.PING, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 12 {
		t.Fatalf("len=%d", len(raw))
	}
	typ, seq, n, err := frame.UnpackHeader(raw)
	if err != nil {
		t.Fatal(err)
	}
	if typ != types.PING || seq != 2 || n != 0 {
		t.Fatalf("got %d %d %d", typ, seq, n)
	}
}

func TestRejectOversize(t *testing.T) {
	_, err := frame.Pack(types.PING, 1, make([]byte, types.MAX_PAYLOAD+1))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUnpackShortHeader(t *testing.T) {
	if _, _, _, err := frame.UnpackHeader([]byte{1, 2, 3, 4}); err == nil {
		t.Fatal("expected short header")
	}
}

func TestUnpackOversizeLength(t *testing.T) {
	hdr := make([]byte, 12)
	hdr[8] = 1 // length = 1 + (1<<24) via putting 0x01 at the high byte of LE uint32
	hdr[11] = 0x10
	if _, _, _, err := frame.UnpackHeader(hdr); err == nil {
		t.Fatal("expected oversize length")
	}
}
