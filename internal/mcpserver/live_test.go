//go:build live

package mcpserver_test

import (
	"os"
	"testing"
	"time"

	"github.com/gssquared/gssquared-mcp/internal/mcpserver"
	"github.com/gssquared/gssquared-mcp/internal/types"
)

func TestLiveLaunchPingQuit(t *testing.T) {
	bin := os.Getenv("GS2_BIN")
	if bin == "" {
		bin = "/Users/bazyar/src/gssquared/build/GSSquared"
	}
	if _, err := os.Stat(bin); err != nil {
		t.Skipf("GSSquared binary not found: %s", bin)
	}
	sess := mcpserver.NewSession(mcpserver.Config{GS2Bin: bin})
	defer sess.Shutdown()

	pid, sock, st, err := sess.Launch(types.PLATFORM_APPLE_IIE, nil)
	if err != nil {
		t.Fatal(err)
	}
	if pid == 0 || sock == "" {
		t.Fatalf("pid=%d sock=%s", pid, sock)
	}
	if st.PlatformID != types.PLATFORM_APPLE_IIE {
		t.Fatalf("platform_id=%d", st.PlatformID)
	}
	c, err := sess.Client()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := sess.Quit(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("socket still present: %s", sock)
	}
}

func TestLiveRasterStop(t *testing.T) {
	bin := os.Getenv("GS2_BIN")
	if bin == "" {
		bin = "/Users/bazyar/src/gssquared/build/GSSquared"
	}
	if _, err := os.Stat(bin); err != nil {
		t.Skipf("GSSquared binary not found: %s", bin)
	}
	sess := mcpserver.NewSession(mcpserver.Config{GS2Bin: bin})
	cs := connectMCP(t, sess)
	if _, _, _, err := sess.Launch(types.PLATFORM_APPLE_IIE, nil); err != nil {
		t.Fatal(err)
	}
	defer sess.Quit()
	empty := map[string]any{}
	// The socket is available before power-on reset releases the CPU.
	for deadline := time.Now().Add(3 * time.Second); ; {
		var regs struct{ PC uint16 }
		decodeOut(t, call(t, cs, "get_regs", empty), &regs)
		if regs.PC != 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("CPU still in reset")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if res := call(t, cs, "pause", empty); res.IsError {
		t.Fatal(res.Content)
	}
	type timing struct {
		H, V uint16
		C14M *uint64
	}
	var paused, stepped timing
	decodeOut(t, call(t, cs, "wait_stopped", empty), &paused)
	// Use a deterministic JMP $0300 loop instead of depending on boot ROM timing.
	if res := call(t, cs, "write_mem", map[string]any{"address": 0x300, "data": "4c0003"}); res.IsError {
		t.Fatal(errText(res))
	}
	if res := call(t, cs, "set_regs", map[string]any{"pc": 0x300}); res.IsError {
		t.Fatal(errText(res))
	}
	if res := call(t, cs, "step_into", map[string]any{"count": 65}); res.IsError {
		t.Fatal(errText(res))
	}
	res := call(t, cs, "wait_stopped", empty)
	if res.IsError {
		t.Fatal(errText(res))
	}
	decodeOut(t, res, &stepped)
	// 65 three-cycle instructions span three complete 912-tick lines.
	if paused.C14M == nil || stepped.C14M == nil || *stepped.C14M-*paused.C14M != 3*912 || stepped.H != paused.H || stepped.V != (paused.V+3)%262 {
		t.Fatalf("unexpected timing before %+v after %+v, event %s", paused, stepped, toolText(res))
	}
	if res := call(t, cs, "bp_set", map[string]any{"kind": "RASTER", "v": 100, "h": 35}); res.IsError {
		t.Fatal(res.Content)
	}
	if res := call(t, cs, "continue_exec", empty); res.IsError {
		t.Fatal(res.Content)
	}
	var st struct {
		ReasonName string `json:"reason_name"`
		TriggerH   uint16 `json:"trigger_h"`
		TriggerV   uint16 `json:"trigger_v"`
		H, V       uint16
		C14M       *uint64
	}
	res = call(t, cs, "wait_stopped", empty)
	if res.IsError {
		t.Fatal(errText(res))
	}
	decodeOut(t, res, &st)
	if st.ReasonName != "STOP_BP_RASTER" || st.TriggerH != 35 || st.TriggerV != 100 || st.V != 100 || st.H < 35 || paused.C14M == nil || st.C14M == nil || *st.C14M <= *paused.C14M {
		t.Fatalf("%+v", st)
	}
}
