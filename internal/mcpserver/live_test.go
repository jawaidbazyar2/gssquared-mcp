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
