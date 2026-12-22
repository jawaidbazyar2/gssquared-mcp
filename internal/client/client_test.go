package client_test

import (
	"encoding/binary"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gssquared/gssquared-mcp/internal/client"
	"github.com/gssquared/gssquared-mcp/internal/fakeserver"
	"github.com/gssquared/gssquared-mcp/internal/keys"
	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/gssquared/gssquared-mcp/internal/wire"
)

func startFake(t *testing.T) (*fakeserver.Server, *client.Client) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gs2.sock")
	s := fakeserver.New(path)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	c := client.New()
	if err := c.Connect(path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if _, err := c.Hello(0); err != nil {
		t.Fatal(err)
	}
	return s, c
}

func TestHelloPingStatus(t *testing.T) {
	_, c := startFake(t)
	if err := c.Ping(); err != nil {
		t.Fatal(err)
	}
	st, err := c.GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if st.PlatformID != types.PLATFORM_APPLE_IIE {
		t.Fatalf("platform %d", st.PlatformID)
	}
}

func TestReadWriteFindMem(t *testing.T) {
	_, c := startFake(t)
	data := []byte{0xAA, 0xBB, 0xCC, 0xDD}
	if err := c.WriteMem(types.MEM_MAIN, 0x400, data); err != nil {
		t.Fatal(err)
	}
	got, err := c.ReadMem(types.MEM_MAIN, 0x400, 4)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Fatalf("%x", got)
	}
	hits, err := c.FindMem(types.MEM_MAIN, 0x400, 16, []byte{0xBB, 0xCC}, nil, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0] != 0x401 {
		t.Fatalf("%v", hits)
	}
}

func TestLoadMem(t *testing.T) {
	_, c := startFake(t)
	blob := []byte{0x11, 0x22, 0x33, 0x44, 0x55}
	path := filepath.Join(t.TempDir(), "payload.bin")
	if err := os.WriteFile(path, blob, 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := c.LoadMem(types.MEM_MAIN, 0x2000, path, 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("bytes_loaded %d", n)
	}
	got, err := c.ReadMem(types.MEM_MAIN, 0x2000, 3)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(blob[1:4]) {
		t.Fatalf("%x", got)
	}
	n, err = c.LoadMem(types.MEM_MAIN, 0x3000, path, 0, 0)
	if err != nil || n != uint32(len(blob)) {
		t.Fatalf("whole file %d %v", n, err)
	}
	_, err = c.LoadMem(types.MEM_MAIN, 0x2000, path, uint32(len(blob)+1), 0)
	pe, ok := err.(*client.ProtocolError)
	if !ok || pe.Code != types.E_BAD_LENGTH {
		t.Fatalf("file_offset past EOF: %v", err)
	}
	_, err = c.LoadMem(types.MEM_MAIN, 0x2000, filepath.Join(t.TempDir(), "missing.bin"), 0, 0)
	pe, ok = err.(*client.ProtocolError)
	if !ok || pe.Code != types.E_INTERNAL {
		t.Fatalf("missing file: %v", err)
	}
	if _, err := c.LoadMem(types.MEM_MAIN, 0x2000, "", 0, 0); err == nil {
		t.Fatal("expected empty path error")
	}
}

func TestBreakpoints(t *testing.T) {
	_, c := startFake(t)
	id, err := c.BpSet(types.BP_KIND_EXEC, types.BP_FLAG_ENABLED, 0, 0, 0x300, 1, 0xFFFFFFFF, 0, 0xFF, 0)
	if err != nil || id == 0 {
		t.Fatal(id, err)
	}
	list, err := c.BpList()
	if err != nil || len(list) != 1 || list[0].ID != id {
		t.Fatalf("%+v %v", list, err)
	}
	if err := c.BpEnable(id, false); err != nil {
		t.Fatal(err)
	}
	if err := c.BpClear(id); err != nil {
		t.Fatal(err)
	}
	if err := c.BpClearAll(); err != nil {
		t.Fatal(err)
	}
}

func TestRegsTraceVideoKeys(t *testing.T) {
	_, c := startFake(t)
	raw, _, err := c.GetRegs()
	if err != nil || len(raw) != 40 {
		t.Fatal(len(raw), err)
	}
	if err := c.SetRegs(wire.SetRegs{Mask: types.REG_A, A: 1}); err != nil {
		t.Fatal(err)
	}
	tr, err := c.GetTrace(0, 10)
	if err != nil || tr.Available != 0 {
		t.Fatal(tr, err)
	}
	v, err := c.VideoText(0, 0)
	if err != nil || v.Cols != 40 {
		t.Fatal(v, err)
	}
	if err := c.KeyEvent(true, keys.SCANCODE_A, 0); err != nil {
		t.Fatal(err)
	}
	if err := c.TypeText("Hi\n", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := c.PasteText([]byte("PRINT 1\n")); err != nil {
		t.Fatal(err)
	}
	if err := c.PasteText(nil); err != nil {
		t.Fatal(err)
	}
	if err := c.MouseMove(100, 200, types.MOUSE_SPACE_WINDOW); err != nil {
		t.Fatal(err)
	}
	if err := c.MouseDown(23, 7, 1, types.MOUSE_SPACE_EM); err != nil {
		t.Fatal(err)
	}
	if err := c.MouseUp(23, 7, 1, types.MOUSE_SPACE_EM); err != nil {
		t.Fatal(err)
	}
	if _, err := c.StateGet(types.DEVICE_ID_ENSONIQ); err != nil {
		t.Fatal(err)
	}
	st, err := c.Mount(6, 0, "/tmp/foo.dsk")
	if err != nil || st != 0 {
		t.Fatal(st, err)
	}
}

func TestProtocolErrorUnknownType(t *testing.T) {
	_, c := startFake(t)
	_, err := c.Request(0x00009999, nil, 2*time.Second)
	pe, ok := err.(*client.ProtocolError)
	if !ok || pe.Code != types.E_UNKNOWN_TYPE {
		t.Fatalf("%v", err)
	}
}

func TestInterleavedEvent(t *testing.T) {
	s, c := startFake(t)
	s.InjectEvent(types.EVT_RUN_STATE, []byte{0, 0, 0, 0, 1, 0, 0, 0})
	if err := c.Ping(); err != nil {
		t.Fatal(err)
	}
	ev, err := c.WaitEvent(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ev.ID != types.EVT_RUN_STATE {
		t.Fatalf("%+v", ev)
	}
}

func TestWaitStopped(t *testing.T) {
	s, c := startFake(t)
	header := make([]byte, 72)
	header[0] = types.STOP_PAUSE
	header[28] = 40
	s.InjectEvent(types.EVT_RUN_STATE, make([]byte, 8))
	s.InjectEvent(types.EVT_STOPPED, header)
	if err := c.Ping(); err != nil {
		t.Fatal(err)
	}
	st, err := c.WaitStopped(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if st.Reason != types.STOP_PAUSE {
		t.Fatalf("%+v", st)
	}
}

func TestWaitStoppedTimeout(t *testing.T) {
	_, c := startFake(t)
	_, err := c.WaitEvent(50 * time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout")
	}
}

func TestHelloRequired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gs2.sock")
	s := fakeserver.New(path)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	c := client.New()
	if err := c.Connect(path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if err := c.Ping(); err == nil {
		t.Fatal("expected hello required")
	}
}

func TestQuit(t *testing.T) {
	for i := 0; i < 50; i++ {
		_, c := startFake(t)
		if err := c.Quit(); err != nil {
			t.Fatalf("quit %d: %v", i, err)
		}
	}
}

func TestSingleFlight(t *testing.T) {
	s, c := startFake(t)
	s.SetReplyDelay(200 * time.Millisecond)
	errc := make(chan error, 1)
	go func() { errc <- c.Ping() }()
	time.Sleep(40 * time.Millisecond)
	err := c.Ping()
	if err == nil || !strings.Contains(err.Error(), "outstanding") {
		t.Fatalf("second ping: %v", err)
	}
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
}

func TestOversizedIncoming(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gs2.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = io.ReadFull(conn, make([]byte, 12))
		hdr := make([]byte, 12)
		binary.LittleEndian.PutUint32(hdr[0:4], types.HELLO)
		binary.LittleEndian.PutUint32(hdr[4:8], 1)
		binary.LittleEndian.PutUint32(hdr[8:12], types.MAX_PAYLOAD+1)
		_, _ = conn.Write(hdr)
	}()
	c := client.New()
	if err := c.Connect(path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if _, err := c.Hello(0); err == nil {
		t.Fatal("expected oversize error")
	}
}

func TestShortIncomingHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gs2.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = io.ReadFull(conn, make([]byte, 12))
		_, _ = conn.Write([]byte{1, 2, 3, 4})
	}()
	c := client.New()
	if err := c.Connect(path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if _, err := c.Hello(0); err == nil {
		t.Fatal("expected short-header error")
	}
}
