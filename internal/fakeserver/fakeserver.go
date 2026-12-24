package fakeserver

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"

	"github.com/gssquared/gssquared-mcp/internal/frame"
	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/gssquared/gssquared-mcp/internal/wire"
)

// Server is a scriptable AF_UNIX debug-protocol peer for tests.
type Server struct {
	Path       string
	PlatformID uint32
	Mode       uint32

	ln   net.Listener
	quit chan struct{}

	mu          sync.Mutex
	mem         map[uint32]map[uint32]byte
	nextBP      uint32
	bps         []wire.BpInfo
	events      [][]byte // raw EVENT payloads to inject before the next reply
	lastType    uint32
	lastPayload []byte
	closed      bool
	died        chan struct{}
	dieOnce     sync.Once
	conns       []net.Conn

	// ReplyDelay sleeps before writing a command reply (tests: single-flight).
	ReplyDelay time.Duration
}

func New(path string) *Server {
	return &Server{
		Path:       path,
		PlatformID: types.PLATFORM_APPLE_IIE,
		Mode:       types.EXEC_NORMAL,
		quit:       make(chan struct{}),
		mem:        map[uint32]map[uint32]byte{},
		nextBP:     1,
		died:       make(chan struct{}),
	}
}

func (s *Server) InjectEvent(eventID uint32, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, wire.PackEvent(eventID, data))
}

func (s *Server) SetReplyDelay(d time.Duration) {
	s.mu.Lock()
	s.ReplyDelay = d
	s.mu.Unlock()
}

func (s *Server) Start() error {
	_ = os.Remove(s.Path)
	ln, err := net.Listen("unix", s.Path)
	if err != nil {
		return err
	}
	s.ln = ln
	go s.acceptLoop()
	return nil
}

func (s *Server) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	conns := s.conns
	s.conns = nil
	s.mu.Unlock()
	close(s.quit)
	if s.ln != nil {
		_ = s.ln.Close()
	}
	for _, c := range conns {
		_ = c.Close()
	}
	_ = os.Remove(s.Path)
	return nil
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.conns = append(s.conns, conn)
		s.mu.Unlock()
		go s.serve(conn)
	}
}

func (s *Server) serve(conn net.Conn) {
	defer conn.Close()
	handshaked := false
	for {
		hdr := make([]byte, frame.HeaderSize)
		if _, err := io.ReadFull(conn, hdr); err != nil {
			return
		}
		typeWord, seq, length, err := frame.UnpackHeader(hdr)
		if err != nil {
			return
		}
		payload := make([]byte, length)
		if length > 0 {
			if _, err := io.ReadFull(conn, payload); err != nil {
				return
			}
		}
		s.mu.Lock()
		pendingEvents := s.events
		s.events = nil
		s.lastType = typeWord
		s.lastPayload = payload
		s.mu.Unlock()
		for i, ev := range pendingEvents {
			raw, err := frame.Pack(types.EVENT, uint32(1000+i), ev)
			if err != nil {
				return
			}
			if _, err := conn.Write(raw); err != nil {
				return
			}
		}

		replyType := typeWord
		var reply []byte
		if typeWord != types.HELLO && !handshaked {
			replyType = types.ERROR
			reply = wire.PackError(types.E_NOT_HANDSHAKED, "hello required")
		} else {
			switch typeWord {
			case types.HELLO:
				handshaked = true
				reply = make([]byte, 12)
				binary.LittleEndian.PutUint32(reply[0:4], 1)
				binary.LittleEndian.PutUint32(reply[8:12], types.MAX_PAYLOAD)
			case types.PING:
				reply = nil
			case types.QUIT:
				raw, _ := frame.Pack(types.QUIT, seq, nil)
				_, _ = conn.Write(raw)
				s.dieOnce.Do(func() { close(s.died) })
				return
			case types.GET_STATUS:
				reply = make([]byte, 8)
				s.mu.Lock()
				binary.LittleEndian.PutUint32(reply[0:4], s.Mode)
				binary.LittleEndian.PutUint32(reply[4:8], s.PlatformID)
				s.mu.Unlock()
			case types.RESET, types.PAUSE, types.CONTINUE, types.STEP_INTO, types.SET_REGS,
				types.KEYEVENT, types.PASTE_TEXT, types.MOUSEEVENT, types.WRITEMEM, types.BP_CLEAR, types.BP_CLEAR_ALL, types.BP_ENABLE:
				if typeWord == types.PAUSE {
					s.mu.Lock()
					s.Mode = types.EXEC_PAUSED
					s.mu.Unlock()
				}
				if typeWord == types.CONTINUE {
					s.mu.Lock()
					s.Mode = types.EXEC_NORMAL
					s.mu.Unlock()
				}
				if typeWord == types.WRITEMEM && len(payload) >= 12 {
					domain := binary.LittleEndian.Uint32(payload[0:4])
					addr := binary.LittleEndian.Uint32(payload[4:8])
					n := binary.LittleEndian.Uint32(payload[8:12])
					data := payload[12:]
					if uint32(len(data)) >= n {
						s.writeMem(domain, addr, data[:n])
					}
				}
				if typeWord == types.BP_CLEAR_ALL {
					s.mu.Lock()
					s.bps = nil
					s.mu.Unlock()
				}
				reply = nil
			case types.READMEM:
				if len(payload) != 12 {
					replyType = types.ERROR
					reply = wire.PackError(types.E_BAD_LENGTH, "READMEM payload")
					break
				}
				domain := binary.LittleEndian.Uint32(payload[0:4])
				addr := binary.LittleEndian.Uint32(payload[4:8])
				n := binary.LittleEndian.Uint32(payload[8:12])
				reply = s.readMem(domain, addr, n)
			case types.FINDMEM:
				hits := s.findMem(payload)
				reply = make([]byte, 4+4*len(hits))
				binary.LittleEndian.PutUint32(reply[0:4], uint32(len(hits)))
				for i, h := range hits {
					binary.LittleEndian.PutUint32(reply[4+i*4:], h)
				}
			case types.LOADMEM:
				loaded, errCode, errMsg := s.loadMem(payload)
				if errCode != 0 {
					replyType = types.ERROR
					reply = wire.PackError(errCode, errMsg)
					break
				}
				reply = make([]byte, 4)
				binary.LittleEndian.PutUint32(reply, loaded)
			case types.GET_REGS:
				reply = make([]byte, types.TraceEntrySize)
			case types.GET_TRACE:
				reply = make([]byte, 8) // available=0 returned=0
			case types.BP_SET:
				s.mu.Lock()
				id := s.nextBP
				s.nextBP++
				info := wire.BpInfo{ID: id, Kind: payload[0], Flags: payload[1], Access: payload[2]}
				if len(payload) >= 32 {
					info.Domain = binary.LittleEndian.Uint32(payload[4:8])
					info.Address = binary.LittleEndian.Uint32(payload[8:12])
					info.Length = binary.LittleEndian.Uint32(payload[12:16])
					info.AddrMask = binary.LittleEndian.Uint32(payload[16:20])
					info.DataValue = binary.LittleEndian.Uint32(payload[20:24])
					info.DataMask = binary.LittleEndian.Uint32(payload[24:28])
					info.IgnoreCount = binary.LittleEndian.Uint32(payload[28:32])
				}
				s.bps = append(s.bps, info)
				s.mu.Unlock()
				reply = make([]byte, 4)
				binary.LittleEndian.PutUint32(reply, id)
			case types.BP_LIST:
				s.mu.Lock()
				n := len(s.bps)
				reply = make([]byte, 4+n*types.BPRecordSize)
				binary.LittleEndian.PutUint32(reply[0:4], uint32(n))
				for i, bp := range s.bps {
					off := 4 + i*types.BPRecordSize
					binary.LittleEndian.PutUint32(reply[off:off+4], bp.ID)
					binary.LittleEndian.PutUint32(reply[off+4:off+8], bp.HitCount)
					reply[off+8] = bp.Kind
					reply[off+9] = bp.Flags
					reply[off+10] = bp.Access
					binary.LittleEndian.PutUint32(reply[off+12:off+16], bp.Domain)
					binary.LittleEndian.PutUint32(reply[off+16:off+20], bp.Address)
					binary.LittleEndian.PutUint32(reply[off+20:off+24], bp.Length)
					binary.LittleEndian.PutUint32(reply[off+24:off+28], bp.AddrMask)
					binary.LittleEndian.PutUint32(reply[off+28:off+32], bp.DataValue)
					binary.LittleEndian.PutUint32(reply[off+32:off+36], bp.DataMask)
					binary.LittleEndian.PutUint32(reply[off+36:off+40], bp.IgnoreCount)
				}
				s.mu.Unlock()
			case types.STATE_GET:
				id := uint32(0)
				if len(payload) >= 4 {
					id = binary.LittleEndian.Uint32(payload)
				}
				switch id {
				case types.DEVICE_ID_ENSONIQ:
					reply = make([]byte, 784)
					binary.LittleEndian.PutUint32(reply[0:4], 1)
				case types.DEVICE_ID_DISK_II:
					reply = make([]byte, 60)
					binary.LittleEndian.PutUint32(reply[0:4], 1)
				case types.DEVICE_ID_MOUSE:
					reply = make([]byte, 32)
					binary.LittleEndian.PutUint32(reply[0:4], 1)
				default:
					reply = []byte{}
				}
			case types.STATE_SET:
				reply = nil
			case types.VIDEO_TEXT:
				reply = make([]byte, 20+40*24)
				binary.LittleEndian.PutUint32(reply[0:4], 40)
				binary.LittleEndian.PutUint32(reply[4:8], 24)
				binary.LittleEndian.PutUint32(reply[8:12], 1)
				binary.LittleEndian.PutUint32(reply[12:16], 1)
				binary.LittleEndian.PutUint32(reply[16:20], types.VF_TEXT)
				for i := 20; i < len(reply); i++ {
					reply[i] = ' '
				}
				copy(reply[20:], []byte("HELLO"))
			case types.MOUNT, types.UNMOUNT:
				reply = make([]byte, 4) // MEDIA_OK
			default:
				replyType = types.ERROR
				reply = wire.PackError(types.E_UNKNOWN_TYPE, fmt.Sprintf("unknown type 0x%08x", typeWord))
			}
		}
		s.mu.Lock()
		delay := s.ReplyDelay
		s.mu.Unlock()
		if delay > 0 {
			time.Sleep(delay)
		}
		raw, err := frame.Pack(replyType, seq, reply)
		if err != nil {
			return
		}
		if _, err := conn.Write(raw); err != nil {
			return
		}
	}
}

func (s *Server) writeMem(domain, addr uint32, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.mem[domain]
	if !ok {
		m = map[uint32]byte{}
		s.mem[domain] = m
	}
	for i, b := range data {
		m[addr+uint32(i)] = b
	}
}

func (s *Server) readMem(domain, addr, n uint32) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]byte, n)
	m := s.mem[domain]
	for i := uint32(0); i < n; i++ {
		if m != nil {
			out[i] = m[addr+i]
		}
	}
	return out
}

func (s *Server) loadMem(payload []byte) (loaded uint32, errCode uint32, errMsg string) {
	if len(payload) < 16 {
		return 0, types.E_BAD_LENGTH, "LOADMEM payload too short"
	}
	domain := binary.LittleEndian.Uint32(payload[0:4])
	addr := binary.LittleEndian.Uint32(payload[4:8])
	fileOffset := binary.LittleEndian.Uint32(payload[8:12])
	maxLength := binary.LittleEndian.Uint32(payload[12:16])
	path := string(payload[16:])
	if path == "" {
		return 0, types.E_BAD_LENGTH, "LOADMEM empty path"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, types.E_INTERNAL, "LOADMEM failed to open file"
	}
	if fileOffset > uint32(len(data)) {
		return 0, types.E_BAD_LENGTH, "LOADMEM file_offset past EOF"
	}
	slice := data[fileOffset:]
	if maxLength > 0 && uint32(len(slice)) > maxLength {
		slice = slice[:maxLength]
	}
	s.writeMem(domain, addr, slice)
	return uint32(len(slice)), 0, ""
}

func (s *Server) findMem(payload []byte) []uint32 {
	if len(payload) < 24 {
		return nil
	}
	domain := binary.LittleEndian.Uint32(payload[0:4])
	addr := binary.LittleEndian.Uint32(payload[4:8])
	length := binary.LittleEndian.Uint32(payload[8:12])
	maxHits := binary.LittleEndian.Uint32(payload[12:16])
	patLen := binary.LittleEndian.Uint32(payload[16:20])
	flags := binary.LittleEndian.Uint32(payload[20:24])
	if 24+int(patLen) > len(payload) {
		return nil
	}
	pattern := payload[24 : 24+patLen]
	var mask []byte
	if flags&types.FINDMEM_HAS_MASK != 0 {
		if 24+int(2*patLen) > len(payload) {
			return nil
		}
		mask = payload[24+patLen : 24+2*patLen]
	}
	window := s.readMem(domain, addr, length)
	var hits []uint32
	for i := 0; i+int(patLen) <= len(window); i++ {
		ok := true
		for j := 0; j < int(patLen); j++ {
			m := byte(0xFF)
			if mask != nil {
				m = mask[j]
			}
			if (window[i+j] & m) != (pattern[j] & m) {
				ok = false
				break
			}
		}
		if ok {
			hits = append(hits, addr+uint32(i))
			if uint32(len(hits)) >= maxHits {
				break
			}
		}
	}
	return hits
}

// WaitPath waits until the unix socket file exists (listener bound).
func WaitPath(path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("socket not ready: %s", path)
}

// LastRequest returns the command and binary payload received by the test peer.
func (s *Server) LastRequest() (uint32, []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastType, append([]byte(nil), s.lastPayload...)
}
