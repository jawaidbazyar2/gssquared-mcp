package mcpserver

import (
	"fmt"
	"sync"
	"time"

	"github.com/gssquared/gssquared-mcp/internal/client"
	"github.com/gssquared/gssquared-mcp/internal/launch"
	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/gssquared/gssquared-mcp/internal/wire"
)

type Config struct {
	GS2Bin       string
	GS2Cwd       string
	AttachSocket string
	ChildEnv     []string // optional child environment; nil inherits (tests pass GS2_FAKEEMU)
}

type Session struct {
	cfg Config

	mu     sync.Mutex
	client *client.Client
	proc   *launch.Process
}

func NewSession(cfg Config) *Session {
	return &Session{cfg: cfg}
}

func (s *Session) Shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shutdownLocked(10 * time.Second)
}

func (s *Session) shutdownLocked(grace time.Duration) {
	if s.client != nil && s.client.Handshaked() {
		_ = s.client.Quit()
		_ = s.client.Close()
		s.client = nil
	} else if s.client != nil {
		_ = s.client.Close()
		s.client = nil
	}
	if s.proc != nil {
		_ = s.proc.Reap(grace)
		s.proc.Cleanup()
		s.proc = nil
	}
}

func (s *Session) Launch(platform int, extra []string) (pid int, socket string, status wire.StatusInfo, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proc != nil && s.proc.Alive() {
		return 0, "", wire.StatusInfo{}, fmt.Errorf("emulator already running (pid %d); call quit first", s.proc.Pid())
	}
	if s.cfg.AttachSocket != "" {
		return 0, "", wire.StatusInfo{}, fmt.Errorf("attach mode (--socket) is active; use connect instead of launch")
	}
	if s.cfg.GS2Bin == "" {
		return 0, "", wire.StatusInfo{}, fmt.Errorf("set --gs2-bin or GS2_BIN to launch GSSquared")
	}
	sock, err := launch.RandomSocket()
	if err != nil {
		return 0, "", wire.StatusInfo{}, err
	}
	proc, err := launch.Start(s.cfg.GS2Bin, s.cfg.GS2Cwd, sock, platform, extra, s.cfg.ChildEnv)
	if err != nil {
		return 0, "", wire.StatusInfo{}, err
	}
	c, err := waitHello(proc, sock, 30*time.Second)
	if err != nil {
		proc.Kill()
		_ = proc.Reap(2 * time.Second)
		proc.Cleanup()
		return 0, "", wire.StatusInfo{}, err
	}
	st, err := c.GetStatus()
	if err != nil {
		_ = c.Quit()
		_ = c.Close()
		_ = proc.Reap(5 * time.Second)
		proc.Cleanup()
		return 0, "", wire.StatusInfo{}, err
	}
	s.proc = proc
	s.client = c
	return proc.Pid(), sock, st, nil
}

func waitHello(proc *launch.Process, socket string, timeout time.Duration) (*client.Client, error) {
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		if proc != nil && !proc.Alive() {
			tail := proc.LogTail(4000)
			if tail != "" {
				return nil, fmt.Errorf("GSSquared exited before debug socket was ready:\n%s", tail)
			}
			return nil, fmt.Errorf("GSSquared exited before debug socket was ready")
		}
		c := client.New()
		if err := c.Connect(socket); err != nil {
			last = err
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if _, err := c.Hello(types.PROTOCOL_VERSION); err != nil {
			_ = c.Close()
			last = err
			time.Sleep(100 * time.Millisecond)
			continue
		}
		return c, nil
	}
	tail := ""
	if proc != nil {
		tail = proc.LogTail(4000)
	}
	if tail != "" {
		return nil, fmt.Errorf("debug socket not ready: %v\n%s", last, tail)
	}
	if last != nil {
		return nil, fmt.Errorf("debug socket not ready: %w", last)
	}
	return nil, fmt.Errorf("debug socket not ready: %s", socket)
}

func (s *Session) Connect(path string) (wire.HelloInfo, wire.StatusInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if path == "" {
		path = s.cfg.AttachSocket
	}
	if path == "" {
		return wire.HelloInfo{}, wire.StatusInfo{}, fmt.Errorf("no socket path (launch first, or pass socket / --socket)")
	}
	if s.client != nil {
		_ = s.client.Close()
		s.client = nil
	}
	c := client.New()
	if err := c.Connect(path); err != nil {
		return wire.HelloInfo{}, wire.StatusInfo{}, err
	}
	hello, err := c.Hello(types.PROTOCOL_VERSION)
	if err != nil {
		_ = c.Close()
		return wire.HelloInfo{}, wire.StatusInfo{}, err
	}
	st, err := c.GetStatus()
	if err != nil {
		_ = c.Close()
		return hello, wire.StatusInfo{}, err
	}
	s.client = c
	return hello, st, nil
}

func (s *Session) Client() (*client.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.client != nil && s.client.Handshaked() {
		return s.client, nil
	}
	if s.cfg.AttachSocket != "" {
		c := client.New()
		if err := c.Connect(s.cfg.AttachSocket); err != nil {
			return nil, fmt.Errorf("not connected to emulator: %w", err)
		}
		if _, err := c.Hello(types.PROTOCOL_VERSION); err != nil {
			_ = c.Close()
			return nil, err
		}
		s.client = c
		return c, nil
	}
	return nil, fmt.Errorf("no emulator session; call launch first")
}

func (s *Session) Quit() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shutdownLocked(10 * time.Second)
	return nil
}
