package launch

import (
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

type Process struct {
	Cmd     *exec.Cmd
	Socket  string
	LogPath string
	logFile *os.File
}

func RandomSocket() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	name := fmt.Sprintf("gs2-mcp-%d-%x.sock", os.Getpid(), b)
	return filepath.Join(os.TempDir(), name), nil
}

func Start(bin, cwd, socket string, platform int, extra, env []string) (*Process, error) {
	if bin == "" {
		return nil, fmt.Errorf("GSSquared binary path is empty (set --gs2-bin or GS2_BIN)")
	}
	if _, err := os.Stat(bin); err != nil {
		return nil, fmt.Errorf("GSSquared binary: %w", err)
	}
	if cwd == "" {
		cwd = filepath.Dir(bin)
	}
	_ = os.Remove(socket)
	logPath := socket + ".log"
	logFile, err := os.Create(logPath)
	if err != nil {
		return nil, fmt.Errorf("emu log: %w", err)
	}
	args := []string{"--debug", socket, "--no-quit-confirm", "-p", strconv.Itoa(platform)}
	args = append(args, extra...)
	cmd := exec.Command(bin, args...)
	cmd.Dir = cwd
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if env != nil {
		cmd.Env = env
	}
	setPgid(cmd)
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return nil, fmt.Errorf("start GSSquared: %w", err)
	}
	return &Process{Cmd: cmd, Socket: socket, LogPath: logPath, logFile: logFile}, nil
}

func (p *Process) Alive() bool {
	if p == nil || p.Cmd == nil || p.Cmd.Process == nil {
		return false
	}
	err := p.Cmd.Process.Signal(syscall.Signal(0))
	return err == nil
}

func (p *Process) Reap(grace time.Duration) error {
	if p == nil || p.Cmd == nil {
		return nil
	}
	done := make(chan error, 1)
	go func() { done <- p.Cmd.Wait() }()
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case err := <-done:
		p.closeLog()
		return err
	case <-timer.C:
		p.Kill()
		err := <-done
		p.closeLog()
		if err != nil {
			return err
		}
		return fmt.Errorf("emu still running after QUIT — killed")
	}
}

func (p *Process) Kill() {
	if p == nil || p.Cmd == nil {
		return
	}
	killGroup(p.Cmd)
}

func (p *Process) Cleanup() {
	if p == nil {
		return
	}
	p.closeLog()
	if p.Socket != "" {
		_ = os.Remove(p.Socket)
	}
}

func (p *Process) LogTail(n int) string {
	if p == nil || p.LogPath == "" {
		return ""
	}
	b, err := os.ReadFile(p.LogPath)
	if err != nil {
		return ""
	}
	if len(b) > n {
		b = b[len(b)-n:]
	}
	return string(b)
}

func (p *Process) closeLog() {
	if p.logFile != nil {
		_ = p.logFile.Close()
		p.logFile = nil
	}
}

func (p *Process) Pid() int {
	if p == nil || p.Cmd == nil || p.Cmd.Process == nil {
		return 0
	}
	return p.Cmd.Process.Pid
}
