package client

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/gssquared/gssquared-mcp/internal/frame"
	"github.com/gssquared/gssquared-mcp/internal/keys"
	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/gssquared/gssquared-mcp/internal/wire"
)

type ProtocolError struct {
	Code    uint32
	Message string
}

func (e *ProtocolError) Error() string {
	name := types.ErrorName(e.Code)
	if e.Message != "" {
		return fmt.Sprintf("protocol error %d (%s): %s", e.Code, name, e.Message)
	}
	return fmt.Sprintf("protocol error %d (%s)", e.Code, name)
}

type Event struct {
	ID   uint32
	Seq  uint32
	Data []byte
}

type Client struct {
	mu         sync.Mutex
	conn       net.Conn
	nextSeq    uint32
	handshaked bool

	reqMu sync.Mutex
	busy  bool

	pendingMu  sync.Mutex
	pendingSeq uint32
	pending    chan pendingReply

	events  chan Event
	closed  chan struct{}
	readErr error
	errOnce sync.Once
}

type pendingReply struct {
	fr  frame.Frame
	err error
}

func New() *Client {
	return &Client{
		nextSeq: 1,
		events:  make(chan Event, 256),
	}
}

func (c *Client) Connect(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil {
		return fmt.Errorf("already connected")
	}
	conn, err := net.Dial("unix", path)
	if err != nil {
		return err
	}
	c.conn = conn
	c.handshaked = false
	c.nextSeq = 1
	c.closed = make(chan struct{})
	c.readErr = nil
	c.errOnce = sync.Once{}
	go c.readLoop()
	return nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	conn := c.conn
	c.conn = nil
	c.handshaked = false
	c.mu.Unlock()
	if conn == nil {
		return nil
	}
	err := conn.Close()
	if c.closed != nil {
		<-c.closed
	}
	return err
}

func (c *Client) Connected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn != nil
}

func (c *Client) Handshaked() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.handshaked
}

func (c *Client) Hello(version uint32) (wire.HelloInfo, error) {
	if version == 0 {
		version = types.PROTOCOL_VERSION
	}
	reply, err := c.Request(types.HELLO, wire.PackHelloReq(version, 0), 0)
	if err != nil {
		return wire.HelloInfo{}, err
	}
	info, err := wire.UnpackHello(reply)
	if err != nil {
		return wire.HelloInfo{}, err
	}
	c.mu.Lock()
	c.handshaked = true
	c.mu.Unlock()
	return info, nil
}

func (c *Client) Ping() error {
	if err := c.requireHello("ping"); err != nil {
		return err
	}
	reply, err := c.Request(types.PING, nil, 0)
	if err != nil {
		return err
	}
	if len(reply) != 0 {
		return fmt.Errorf("PING reply not empty (%d bytes)", len(reply))
	}
	return nil
}

func (c *Client) Quit() error {
	if err := c.requireHello("quit"); err != nil {
		return err
	}
	reply, err := c.Request(types.QUIT, nil, 0)
	if err != nil {
		return err
	}
	if len(reply) != 0 {
		return fmt.Errorf("QUIT reply not empty (%d bytes)", len(reply))
	}
	return nil
}

func (c *Client) GetStatus() (wire.StatusInfo, error) {
	if err := c.requireHello("get_status"); err != nil {
		return wire.StatusInfo{}, err
	}
	reply, err := c.Request(types.GET_STATUS, nil, 0)
	if err != nil {
		return wire.StatusInfo{}, err
	}
	return wire.UnpackStatus(reply)
}

func (c *Client) Reset(coldStart bool) error {
	if err := c.requireHello("reset"); err != nil {
		return err
	}
	reply, err := c.Request(types.RESET, wire.PackReset(coldStart), 0)
	if err != nil {
		return err
	}
	if len(reply) != 0 {
		return fmt.Errorf("RESET reply not empty (%d bytes)", len(reply))
	}
	return nil
}

func (c *Client) Pause() error {
	if err := c.requireHello("pause"); err != nil {
		return err
	}
	return c.expectEmpty(types.PAUSE, nil, "PAUSE")
}

func (c *Client) Continue() error {
	if err := c.requireHello("continue"); err != nil {
		return err
	}
	return c.expectEmpty(types.CONTINUE, nil, "CONTINUE")
}

func (c *Client) StepInto(count uint32) error {
	if err := c.requireHello("step_into"); err != nil {
		return err
	}
	if count < 1 {
		return fmt.Errorf("step_into count must be >= 1")
	}
	return c.expectEmpty(types.STEP_INTO, wire.PackStepInto(count), "STEP_INTO")
}

func (c *Client) GetTrace(ago, count uint32) (wire.TraceWindow, error) {
	if err := c.requireHello("get_trace"); err != nil {
		return wire.TraceWindow{}, err
	}
	if count < 1 {
		return wire.TraceWindow{}, fmt.Errorf("get_trace count must be >= 1")
	}
	reply, err := c.Request(types.GET_TRACE, wire.PackGetTrace(ago, count), 0)
	if err != nil {
		return wire.TraceWindow{}, err
	}
	return wire.UnpackGetTrace(reply)
}

func (c *Client) GetRegs() ([]byte, wire.TraceEntry, error) {
	if err := c.requireHello("get_regs"); err != nil {
		return nil, wire.TraceEntry{}, err
	}
	reply, err := c.Request(types.GET_REGS, nil, 0)
	if err != nil {
		return nil, wire.TraceEntry{}, err
	}
	if len(reply) != types.TraceEntrySize {
		return nil, wire.TraceEntry{}, fmt.Errorf("GET_REGS reply length %d, expected %d", len(reply), types.TraceEntrySize)
	}
	ent, err := wire.UnpackTraceEntry(reply)
	return reply, ent, err
}

func (c *Client) SetRegs(r wire.SetRegs) error {
	if err := c.requireHello("set_regs"); err != nil {
		return err
	}
	if r.E > 1 {
		return fmt.Errorf("set_regs e must be 0 or 1")
	}
	return c.expectEmpty(types.SET_REGS, wire.PackSetRegs(r), "SET_REGS")
}

// Before GSSquared 1.1, Mouse and Ensoniq had different wire IDs.
// Only retry a rejected lookup. A timeout could mean a write already ran.
func legacyDeviceID(op, id uint32, err error) (uint32, bool) {
	var protocolErr *ProtocolError
	if !errors.As(err, &protocolErr) || protocolErr.Code != types.E_INTERNAL || protocolErr.Message != "unknown device" {
		return 0, false
	}
	if id == types.DEVICE_ID_MOUSE {
		return 17, true
	}
	if op == types.STATE_GET && id == types.DEVICE_ID_ENSONIQ {
		return 22, true
	}
	return 0, false
}

func (c *Client) StateGet(deviceID uint32) ([]byte, error) {
	if err := c.requireHello("state_get"); err != nil {
		return nil, err
	}
	reply, err := c.Request(types.STATE_GET, wire.PackStateGet(deviceID), 0)
	if legacy, ok := legacyDeviceID(types.STATE_GET, deviceID, err); ok {
		return c.Request(types.STATE_GET, wire.PackStateGet(legacy), 0)
	}
	return reply, err
}

func (c *Client) StateSet(deviceID uint32, blob []byte) ([]byte, error) {
	if err := c.requireHello("state_set"); err != nil {
		return nil, err
	}
	reply, err := c.Request(types.STATE_SET, wire.PackStateSet(deviceID, blob), 0)
	if legacy, ok := legacyDeviceID(types.STATE_SET, deviceID, err); ok {
		return c.Request(types.STATE_SET, wire.PackStateSet(legacy, blob), 0)
	}
	return reply, err
}

func (c *Client) BpSet(kind, flags, access uint8, domain, address, length, addrMask, dataValue, dataMask, ignoreCount uint32) (uint32, error) {
	if err := c.requireHello("bp_set"); err != nil {
		return 0, err
	}
	reply, err := c.Request(types.BP_SET, wire.PackBpSet(kind, flags, access, domain, address, length, addrMask, dataValue, dataMask, ignoreCount), 0)
	if err != nil {
		return 0, err
	}
	return wire.UnpackBpID(reply)
}

func (c *Client) BpClear(id uint32) error {
	if err := c.requireHello("bp_clear"); err != nil {
		return err
	}
	return c.expectEmpty(types.BP_CLEAR, wire.PackBpClear(id), "BP_CLEAR")
}

func (c *Client) BpClearAll() error {
	if err := c.requireHello("bp_clear_all"); err != nil {
		return err
	}
	return c.expectEmpty(types.BP_CLEAR_ALL, nil, "BP_CLEAR_ALL")
}

func (c *Client) BpEnable(id uint32, enabled bool) error {
	if err := c.requireHello("bp_enable"); err != nil {
		return err
	}
	return c.expectEmpty(types.BP_ENABLE, wire.PackBpEnable(id, enabled), "BP_ENABLE")
}

func (c *Client) BpList() ([]wire.BpInfo, error) {
	if err := c.requireHello("bp_list"); err != nil {
		return nil, err
	}
	reply, err := c.Request(types.BP_LIST, nil, 0)
	if err != nil {
		return nil, err
	}
	return wire.UnpackBpList(reply)
}

func (c *Client) ReadMem(domain, address, length uint32) ([]byte, error) {
	if err := c.requireHello("read_mem"); err != nil {
		return nil, err
	}
	reply, err := c.Request(types.READMEM, wire.PackReadMem(domain, address, length), 0)
	if err != nil {
		return nil, err
	}
	if uint32(len(reply)) != length {
		return nil, fmt.Errorf("READMEM reply length %d, expected %d", len(reply), length)
	}
	return reply, nil
}

func (c *Client) WriteMem(domain, address uint32, data []byte) error {
	if err := c.requireHello("write_mem"); err != nil {
		return err
	}
	if len(data) == 0 {
		return fmt.Errorf("data must be non-empty")
	}
	return c.expectEmpty(types.WRITEMEM, wire.PackWriteMem(domain, address, data), "WRITEMEM")
}

func (c *Client) LoadMem(domain, address uint32, path string, fileOffset, maxLength uint32) (uint32, error) {
	if err := c.requireHello("load_mem"); err != nil {
		return 0, err
	}
	if path == "" {
		return 0, fmt.Errorf("path must be non-empty")
	}
	reply, err := c.Request(types.LOADMEM, wire.PackLoadMem(domain, address, fileOffset, maxLength, []byte(path)), 0)
	if err != nil {
		return 0, err
	}
	return wire.UnpackLoadMem(reply)
}

func (c *Client) FindMem(domain, address, length uint32, pattern, mask []byte, maxHits uint32) ([]uint32, error) {
	if err := c.requireHello("find_mem"); err != nil {
		return nil, err
	}
	if len(pattern) == 0 {
		return nil, fmt.Errorf("pattern must be non-empty")
	}
	if length < 1 {
		return nil, fmt.Errorf("length must be >= 1")
	}
	if maxHits < 1 {
		return nil, fmt.Errorf("max_hits must be >= 1")
	}
	if mask != nil && len(mask) != len(pattern) {
		return nil, fmt.Errorf("mask length must match pattern")
	}
	reply, err := c.Request(types.FINDMEM, wire.PackFindMem(domain, address, length, maxHits, pattern, mask), 0)
	if err != nil {
		return nil, err
	}
	return wire.UnpackFindMem(reply)
}

func (c *Client) Mount(slot, unit uint32, path string) (uint32, error) {
	if err := c.requireHello("mount"); err != nil {
		return 0, err
	}
	if unit > 5 {
		return 0, fmt.Errorf("unit must be 0..5")
	}
	reply, err := c.Request(types.MOUNT, wire.PackMount(slot, unit, []byte(path)), 0)
	if err != nil {
		return 0, err
	}
	return wire.UnpackMediaStatus(reply)
}

func (c *Client) Unmount(slot, unit uint32) (uint32, error) {
	if err := c.requireHello("unmount"); err != nil {
		return 0, err
	}
	if unit > 5 {
		return 0, fmt.Errorf("unit must be 0..5")
	}
	reply, err := c.Request(types.UNMOUNT, wire.PackUnmount(slot, unit), 0)
	if err != nil {
		return 0, err
	}
	return wire.UnpackMediaStatus(reply)
}

func (c *Client) VideoText(page, mode uint32) (wire.VideoText, error) {
	if err := c.requireHello("video_text"); err != nil {
		return wire.VideoText{}, err
	}
	reply, err := c.Request(types.VIDEO_TEXT, wire.PackVideoText(page, mode), 0)
	if err != nil {
		return wire.VideoText{}, err
	}
	return wire.UnpackVideoText(reply)
}

func (c *Client) KeyEvent(down bool, scancode, mod uint32) error {
	if err := c.requireHello("key_event"); err != nil {
		return err
	}
	return c.expectEmpty(types.KEYEVENT, wire.PackKeyEvent(down, scancode, mod), "KEYEVENT")
}

func (c *Client) MouseEvent(kind uint32, x, y float32, button, space uint32) error {
	if err := c.requireHello("mouse_event"); err != nil {
		return err
	}
	return c.expectEmpty(types.MOUSEEVENT, wire.PackMouseEvent(kind, x, y, button, space), "MOUSEEVENT")
}

func (c *Client) MouseMove(x, y float32, space uint32) error {
	return c.MouseEvent(types.MOUSE_KIND_MOVE, x, y, 1, space)
}

func (c *Client) MouseDown(x, y float32, button, space uint32) error {
	return c.MouseEvent(types.MOUSE_KIND_DOWN, x, y, button, space)
}

func (c *Client) MouseUp(x, y float32, button, space uint32) error {
	return c.MouseEvent(types.MOUSE_KIND_UP, x, y, button, space)
}

func (c *Client) KeyDown(scancode, mod uint32) error {
	return c.KeyEvent(true, scancode, mod)
}

func (c *Client) KeyUp(scancode, mod uint32) error {
	return c.KeyEvent(false, scancode, mod)
}

func (c *Client) TapKey(scancode, mod uint32, hold time.Duration) error {
	if err := c.KeyDown(scancode, mod); err != nil {
		return err
	}
	if hold > 0 {
		time.Sleep(hold)
	}
	return c.KeyUp(scancode, mod)
}

// PasteText fills the II/IIe keyboard or IIgs KeyGloo paste buffer (PASTE_TEXT).
// Payload is raw 8-bit key bytes; an empty slice clears/cancels an in-progress paste.
// Replaces, does not append. Reply is immediate; drain continues asynchronously.
func (c *Client) PasteText(text []byte) error {
	if err := c.requireHello("paste_text"); err != nil {
		return err
	}
	return c.expectEmpty(types.PASTE_TEXT, text, "PASTE_TEXT")
}

func (c *Client) TypeText(text string, delay, hold time.Duration) error {
	if err := c.requireHello("type_text"); err != nil {
		return err
	}
	for _, ch := range text {
		sc, needShift, err := keys.ASCIIToKey(ch)
		if err != nil {
			return err
		}
		if needShift {
			if err := c.KeyDown(keys.SCANCODE_LSHIFT, keys.KMOD_LSHIFT); err != nil {
				return err
			}
			if err := c.TapKey(sc, keys.KMOD_LSHIFT, hold); err != nil {
				return err
			}
			if err := c.KeyUp(keys.SCANCODE_LSHIFT, 0); err != nil {
				return err
			}
		} else {
			if err := c.TapKey(sc, 0, hold); err != nil {
				return err
			}
		}
		pause := delay
		if (ch == '\n' || ch == '\r') && delay > 0 {
			pause = delay * 3
		}
		if pause > 0 {
			time.Sleep(pause)
		}
	}
	return nil
}

func (c *Client) WaitEvent(timeout time.Duration) (Event, error) {
	c.reqMu.Lock()
	if c.busy {
		c.reqMu.Unlock()
		return Event{}, fmt.Errorf("cannot wait_event while a request is outstanding")
	}
	c.reqMu.Unlock()

	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case ev, ok := <-c.events:
		if !ok {
			return Event{}, c.fail("connection closed")
		}
		return ev, nil
	case <-timer.C:
		return Event{}, fmt.Errorf("wait_event timed out")
	case <-c.closed:
		return Event{}, c.fail("connection closed")
	}
}

func (c *Client) WaitStopped(timeout time.Duration) (wire.StoppedEvent, error) {
	deadline := time.Now().Add(timeout)
	if timeout <= 0 {
		timeout = 5 * time.Second
		deadline = time.Now().Add(timeout)
	}
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return wire.StoppedEvent{}, fmt.Errorf("wait_stopped timed out")
		}
		ev, err := c.WaitEvent(remaining)
		if err != nil {
			return wire.StoppedEvent{}, err
		}
		if ev.ID != types.EVT_STOPPED {
			continue
		}
		return wire.UnpackStopped(ev.Data)
	}
}

func (c *Client) Request(typeWord uint32, payload []byte, timeout time.Duration) ([]byte, error) {
	c.reqMu.Lock()
	if c.busy {
		c.reqMu.Unlock()
		return nil, fmt.Errorf("only one outstanding request allowed")
	}
	c.busy = true
	c.reqMu.Unlock()
	defer func() {
		c.reqMu.Lock()
		c.busy = false
		c.reqMu.Unlock()
	}()

	c.mu.Lock()
	conn := c.conn
	c.mu.Unlock()
	if conn == nil {
		return nil, fmt.Errorf("not connected")
	}

	seq := c.allocSeq()
	raw, err := frame.Pack(typeWord, seq, payload)
	if err != nil {
		return nil, err
	}

	ch := make(chan pendingReply, 1)
	c.pendingMu.Lock()
	c.pendingSeq = seq
	c.pending = ch
	c.pendingMu.Unlock()
	defer func() {
		c.pendingMu.Lock()
		c.pending = nil
		c.pendingSeq = 0
		c.pendingMu.Unlock()
	}()

	if _, err := conn.Write(raw); err != nil {
		return nil, err
	}

	var timer <-chan time.Time
	if timeout > 0 {
		t := time.NewTimer(timeout)
		defer t.Stop()
		timer = t.C
	}
	select {
	case pr := <-ch:
		return c.finishReply(pr, typeWord)
	case <-timer:
		return nil, fmt.Errorf("request timed out")
	case <-c.closed:
		// QUIT may close the socket immediately after the reply. Prefer a
		// reply that already arrived over the close notification.
		select {
		case pr := <-ch:
			return c.finishReply(pr, typeWord)
		default:
			return nil, c.fail("connection closed")
		}
	}
}

func (c *Client) finishReply(pr pendingReply, typeWord uint32) ([]byte, error) {
	if pr.err != nil {
		return nil, pr.err
	}
	if pr.fr.Type == types.ERROR {
		code, msg := wire.UnpackError(pr.fr.Payload)
		return nil, &ProtocolError{Code: code, Message: msg}
	}
	if pr.fr.Type != typeWord {
		return nil, fmt.Errorf("type mismatch: got 0x%08x, want 0x%08x", pr.fr.Type, typeWord)
	}
	return pr.fr.Payload, nil
}

func (c *Client) expectEmpty(typeWord uint32, payload []byte, name string) error {
	reply, err := c.Request(typeWord, payload, 0)
	if err != nil {
		return err
	}
	if len(reply) != 0 {
		return fmt.Errorf("%s reply not empty (%d bytes)", name, len(reply))
	}
	return nil
}

func (c *Client) requireHello(op string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.handshaked {
		return fmt.Errorf("hello() required before %s()", op)
	}
	return nil
}

func (c *Client) allocSeq() uint32 {
	c.mu.Lock()
	defer c.mu.Unlock()
	seq := c.nextSeq
	if seq == 0xFFFFFFFF {
		c.nextSeq = 1
	} else {
		c.nextSeq = seq + 1
	}
	return seq
}

func (c *Client) fail(msg string) error {
	c.mu.Lock()
	err := c.readErr
	c.mu.Unlock()
	if err != nil {
		return err
	}
	return errors.New(msg)
}

func (c *Client) readLoop() {
	defer close(c.closed)
	for {
		c.mu.Lock()
		conn := c.conn
		c.mu.Unlock()
		if conn == nil {
			return
		}
		hdr := make([]byte, frame.HeaderSize)
		if _, err := io.ReadFull(conn, hdr); err != nil {
			c.setReadErr(err)
			c.failPending(err)
			return
		}
		typeWord, seq, length, err := frame.UnpackHeader(hdr)
		if err != nil {
			c.setReadErr(err)
			c.failPending(err)
			return
		}
		var payload []byte
		if length > 0 {
			payload = make([]byte, length)
			if _, err := io.ReadFull(conn, payload); err != nil {
				c.setReadErr(err)
				c.failPending(err)
				return
			}
		}
		fr := frame.Frame{Type: typeWord, Seq: seq, Payload: payload}
		if typeWord == types.EVENT {
			id := uint32(0)
			data := payload
			if len(payload) >= 4 {
				id = binary.LittleEndian.Uint32(payload[:4])
				data = append([]byte{}, payload[4:]...)
			}
			ev := Event{ID: id, Seq: seq, Data: data}
			select {
			case c.events <- ev:
			default:
				select {
				case <-c.events:
				default:
				}
				select {
				case c.events <- ev:
				default:
				}
			}
			continue
		}
		c.pendingMu.Lock()
		ch := c.pending
		want := c.pendingSeq
		c.pendingMu.Unlock()
		if ch == nil {
			continue
		}
		if seq != want {
			select {
			case ch <- pendingReply{err: fmt.Errorf("seq mismatch: got %d, want %d", seq, want)}:
			default:
			}
			continue
		}
		select {
		case ch <- pendingReply{fr: fr}:
		default:
		}
	}
}

func (c *Client) setReadErr(err error) {
	c.errOnce.Do(func() {
		c.mu.Lock()
		if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
			c.readErr = fmt.Errorf("connection closed")
		} else {
			c.readErr = err
		}
		c.mu.Unlock()
	})
}

func (c *Client) failPending(err error) {
	c.pendingMu.Lock()
	ch := c.pending
	c.pendingMu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- pendingReply{err: err}:
	default:
	}
}
