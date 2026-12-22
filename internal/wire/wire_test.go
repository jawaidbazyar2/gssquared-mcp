package wire_test

import (
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/gssquared/gssquared-mcp/internal/wire"
)

func TestSetRegsRoundtrip(t *testing.T) {
	in := wire.SetRegs{Mask: types.REG_PC | types.REG_A, PC: 0x300, A: 0x1234, E: 1}
	raw := wire.PackSetRegs(in)
	if len(raw) != 24 {
		t.Fatalf("len=%d", len(raw))
	}
	out, err := wire.UnpackSetRegs(raw)
	if err != nil {
		t.Fatal(err)
	}
	if out.Mask != in.Mask || out.PC != in.PC || out.A != in.A || out.E != in.E {
		t.Fatalf("%+v vs %+v", out, in)
	}
}

func TestPackMouseEvent(t *testing.T) {
	raw := wire.PackMouseEvent(types.MOUSE_KIND_DOWN, 100.5, 200.25, 1, types.MOUSE_SPACE_EM)
	if len(raw) != 20 {
		t.Fatalf("len=%d", len(raw))
	}
	if binary.LittleEndian.Uint32(raw[0:4]) != types.MOUSE_KIND_DOWN {
		t.Fatal("kind")
	}
	if math.Float32frombits(binary.LittleEndian.Uint32(raw[4:8])) != 100.5 {
		t.Fatal("x")
	}
	if math.Float32frombits(binary.LittleEndian.Uint32(raw[8:12])) != 200.25 {
		t.Fatal("y")
	}
	if binary.LittleEndian.Uint32(raw[12:16]) != 1 {
		t.Fatal("button")
	}
	if binary.LittleEndian.Uint32(raw[16:20]) != types.MOUSE_SPACE_EM {
		t.Fatal("space")
	}
}

func TestBpSetSize(t *testing.T) {
	raw := wire.PackBpSet(types.BP_KIND_EXEC, types.BP_FLAG_ENABLED, 0, 0, 0x300, 1, 0xFFFFFFFF, 0, 0xFF, 0)
	if len(raw) != 32 {
		t.Fatalf("len=%d", len(raw))
	}
}

func TestLoadMemPack(t *testing.T) {
	path := []byte("/tmp/payload.bin")
	raw := wire.PackLoadMem(types.MEM_MAIN, 0x2000, 512, 256, path)
	if len(raw) != 16+len(path) {
		t.Fatalf("len=%d", len(raw))
	}
	if string(raw[16:]) != string(path) {
		t.Fatalf("path %q", raw[16:])
	}
	n, err := wire.UnpackLoadMem([]byte{0x80, 0x00, 0x00, 0x00})
	if err != nil || n != 0x80 {
		t.Fatalf("%d %v", n, err)
	}
	if _, err := wire.UnpackLoadMem([]byte{1, 2}); err == nil {
		t.Fatal("expected short reply error")
	}
}

func TestFindMemPackMask(t *testing.T) {
	no := wire.PackFindMem(0, 0x400, 0x100, 16, []byte{0xAA, 0xBB}, nil)
	if len(no) != 24+2 {
		t.Fatalf("no mask len=%d", len(no))
	}
	yes := wire.PackFindMem(0, 0x400, 0x100, 16, []byte{0xAA, 0xBB}, []byte{0xFF, 0x00})
	if len(yes) != 24+4 {
		t.Fatalf("mask len=%d", len(yes))
	}
}

func TestUnpackFindMem(t *testing.T) {
	hits, err := wire.UnpackFindMem([]byte{2, 0, 0, 0, 0x00, 0x04, 0, 0, 0x10, 0x04, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 || hits[0] != 0x400 || hits[1] != 0x410 {
		t.Fatalf("%v", hits)
	}
}

func TestErrorPayload(t *testing.T) {
	raw := wire.PackError(types.E_BAD_LENGTH, "nope")
	code, msg := wire.UnpackError(raw)
	if code != types.E_BAD_LENGTH || msg != "nope" {
		t.Fatalf("%d %q", code, msg)
	}
}

func TestGoldenTraceAndVideoPayloads(t *testing.T) {
	traceHex, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "get_trace_payload.hex"))
	if err != nil {
		t.Fatal(err)
	}
	trace, err := hex.DecodeString(string(traceHex))
	if err != nil {
		t.Fatal(err)
	}
	w, err := wire.UnpackGetTrace(trace)
	if err != nil {
		t.Fatal(err)
	}
	if w.Available != 3 || len(w.Entries) != 1 {
		t.Fatalf("%+v", w)
	}

	vidHex, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "video_text_payload.hex"))
	if err != nil {
		t.Fatal(err)
	}
	vid, err := hex.DecodeString(string(vidHex))
	if err != nil {
		t.Fatal(err)
	}
	v, err := wire.UnpackVideoText(vid)
	if err != nil {
		t.Fatal(err)
	}
	if v.Cols != 40 || v.Rows != 24 || v.Page != 1 || v.Mode != 1 {
		t.Fatalf("%+v", v)
	}
	lines := v.AsLines(true)
	if len(lines) != 24 || len(lines[0]) != 40 {
		t.Fatalf("lines %d %q", len(lines), lines[0])
	}
}

func TestStoppedGolden(t *testing.T) {
	rawHex, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "evt_stopped.hex"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(string(rawHex))
	if err != nil {
		t.Fatal(err)
	}
	id, data, err := wire.UnpackEvent(raw[12:])
	if err != nil {
		t.Fatal(err)
	}
	if id != types.EVT_STOPPED {
		t.Fatalf("event %d", id)
	}
	st, err := wire.UnpackStopped(data)
	if err != nil {
		t.Fatal(err)
	}
	if st.Reason != types.STOP_BP_EXEC || st.BpID != 7 || st.PC != 0x300 {
		t.Fatalf("%+v", st)
	}
}

func TestTraceEntryRoundtrip(t *testing.T) {
	in := wire.TraceEntry{Cycle: 99, Opcode: 0xA9, PC: 0x300, A: 0x42, EAddr: 0xC000}
	raw := wire.PackTraceEntry(in)
	if len(raw) != 40 {
		t.Fatal(len(raw))
	}
	out, err := wire.UnpackTraceEntry(raw)
	if err != nil {
		t.Fatal(err)
	}
	if out.Cycle != 99 || out.Opcode != 0xA9 || out.PC != 0x300 || out.A != 0x42 || out.EAddr != 0xC000 {
		t.Fatalf("%+v", out)
	}
}

func TestBpListUnpack(t *testing.T) {
	rec := make([]byte, 4+40)
	rec[0] = 1 // count
	rec[12] = types.BP_KIND_IO
	rec[13] = types.BP_FLAG_ENABLED
	rec[14] = types.BP_ACCESS_W
	list, err := wire.UnpackBpList(rec)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Kind != types.BP_KIND_IO {
		t.Fatalf("%+v", list)
	}
}

func TestStopTiming(t *testing.T) {
	data := make([]byte, 84)
	data[28] = 40
	data[74] = 100
	const ticks = uint64(1<<46 + 77)
	binary.LittleEndian.PutUint64(data[76:], ticks)
	st, err := wire.UnpackStopped(data)
	if err != nil || st.H == nil || *st.H != 0 || st.V == nil || *st.V != 100 || st.C14M == nil || *st.C14M != ticks {
		t.Fatalf("%+v %v", st, err)
	}
	legacy, err := wire.UnpackStopped(data[:72])
	if err != nil || legacy.H != nil || legacy.V != nil || legacy.C14M != nil {
		t.Fatalf("%+v %v", legacy, err)
	}
	if _, err := wire.UnpackStopped(data[:83]); err == nil {
		t.Fatal("accepted truncated timing")
	}
}
