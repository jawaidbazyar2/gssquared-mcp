package launch_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gssquared/gssquared-mcp/internal/client"
	"github.com/gssquared/gssquared-mcp/internal/fakeserver"
	"github.com/gssquared/gssquared-mcp/internal/launch"
	"github.com/gssquared/gssquared-mcp/internal/types"
)

func TestMain(m *testing.M) {
	switch os.Getenv("GS2_FAKEEMU") {
	case "1":
		fakeserver.FakeEmuMain()
		os.Exit(0)
	case "sleep":
		time.Sleep(60 * time.Second)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeEnv() []string {
	return append(os.Environ(), "GS2_FAKEEMU=1")
}

func TestStartArgvAndHello(t *testing.T) {
	argvPath := t.TempDir() + "/argv.txt"
	sock, err := launch.RandomSocket()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(sock)
	env := append(fakeEnv(), "GS2_FAKEEMU_ARGV="+argvPath)
	proc, err := launch.Start(os.Args[0], "", sock, 2, []string{"--extra-flag"}, env)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		c := client.New()
		if err := c.Connect(sock); err == nil {
			_, _ = c.Hello(0)
			_ = c.Quit()
			_ = c.Close()
		}
		_ = proc.Reap(3 * time.Second)
		proc.Cleanup()
	}()

	if err := launch.WaitHello(sock, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	c := client.New()
	if err := c.Connect(sock); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Hello(0); err != nil {
		t.Fatal(err)
	}
	st, err := c.GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if st.PlatformID != types.PLATFORM_APPLE_IIE {
		t.Fatalf("platform %d", st.PlatformID)
	}
	b, err := os.ReadFile(argvPath)
	if err != nil {
		t.Fatal(err)
	}
	joined := string(b)
	if !strings.Contains(joined, "--debug") || !strings.Contains(joined, sock) {
		t.Fatalf("argv missing --debug: %s", joined)
	}
	if !strings.Contains(joined, "--no-quit-confirm") {
		t.Fatalf("argv missing --no-quit-confirm: %s", joined)
	}
	if !strings.Contains(joined, "-p") {
		t.Fatalf("argv missing -p: %s", joined)
	}
}

func TestRandomSocketsDiffer(t *testing.T) {
	a, err := launch.RandomSocket()
	if err != nil {
		t.Fatal(err)
	}
	b, err := launch.RandomSocket()
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("expected unique sockets")
	}
}

func TestWaitHelloTimeout(t *testing.T) {
	sock, err := launch.RandomSocket()
	if err != nil {
		t.Fatal(err)
	}
	err = launch.WaitHello(sock, 150*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout")
	}
}

func TestWaitHelloNeverListens(t *testing.T) {
	sock, err := launch.RandomSocket()
	if err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "GS2_FAKEEMU=sleep")
	proc, err := launch.Start(os.Args[0], "", sock, 2, nil, env)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		proc.Kill()
		_ = proc.Reap(2 * time.Second)
		proc.Cleanup()
	}()
	if err := launch.WaitHello(sock, 200*time.Millisecond); err == nil {
		t.Fatal("expected wait-ready timeout")
	}
}

func TestReapUnlink(t *testing.T) {
	sock, err := launch.RandomSocket()
	if err != nil {
		t.Fatal(err)
	}
	proc, err := launch.Start(os.Args[0], "", sock, 3, nil, fakeEnv())
	if err != nil {
		t.Fatal(err)
	}
	if err := launch.WaitHello(sock, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	c := client.New()
	if err := c.Connect(sock); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Hello(0); err != nil {
		t.Fatal(err)
	}
	if err := c.Quit(); err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	if err := proc.Reap(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	proc.Cleanup()
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("socket still exists: %v", err)
	}
}
