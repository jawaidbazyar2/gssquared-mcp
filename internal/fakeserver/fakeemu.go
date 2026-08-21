package fakeserver

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// FakeEmuMain is a GSSquared stand-in: parse --debug / -p, listen, speak the protocol.
func FakeEmuMain() {
	debug := ""
	platform := 2
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--debug":
			if i+1 < len(args) {
				debug = args[i+1]
				i++
			}
		case "-p":
			if i+1 < len(args) {
				platform, _ = strconv.Atoi(args[i+1])
				i++
			}
		case "--no-quit-confirm":
		default:
			if strings.HasPrefix(args[i], "-p") && len(args[i]) > 2 {
				platform, _ = strconv.Atoi(args[i][2:])
			}
		}
	}
	if p := os.Getenv("GS2_FAKEEMU_ARGV"); p != "" {
		_ = os.WriteFile(p, []byte(strings.Join(os.Args, "\n")), 0o644)
	}
	if debug == "" {
		fmt.Fprintln(os.Stderr, "fakeemu: missing --debug")
		os.Exit(2)
	}
	s := New(debug)
	s.PlatformID = uint32(platform)
	if err := s.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	<-s.Died()
	_ = s.Close()
}

// Died is closed when a client sends QUIT.
func (s *Server) Died() <-chan struct{} {
	return s.died
}
