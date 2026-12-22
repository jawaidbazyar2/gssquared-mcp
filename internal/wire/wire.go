package wire

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/gssquared/gssquared-mcp/internal/types"
)

type HelloReq struct {
	Version uint32
	Flags   uint32
}

type HelloInfo struct {
	Version    uint32
	Flags      uint32
	MaxPayload uint32
}

type StatusInfo struct {
	ExecutionMode uint32
	PlatformID    uint32
}

type TraceEntry struct {
	Cycle   uint64
	Operand uint32
	Opcode  uint8
	P       uint8
	DB      uint8
	PB      uint8
	PC      uint16
	A       uint16
	X       uint16
	Y       uint16
	SP      uint16
	D       uint16
	Data    uint16
	EAddr   uint32
	Flags   uint16
	Unused  uint16
}

type TraceWindow struct {
	Available uint32
	Entries   []TraceEntry
	Raw       [][]byte
}

type VideoText struct {
	Cols  uint32
	Rows  uint32
	Page  uint32
	Mode  uint32
	Flags uint32
	Chars []byte
}

type BpInfo struct {
	ID          uint32
	HitCount    uint32
	Kind        uint8
	Flags       uint8
	Access      uint8
	Domain      uint32
	Address     uint32
	Length      uint32
	AddrMask    uint32
	DataValue   uint32
	DataMask    uint32
	IgnoreCount uint32
}

type StoppedEvent struct {
	H, V          *uint16
	C14M          *uint64
	Reason        uint32
	BpID          uint32
	PC            uint32
	EAddr         uint32
	Value         uint32
	Access        uint8
	Kind          uint8
	ExecutionMode uint32
	Trace         []byte
	TraceEntry    TraceEntry
}

type RunStateEvent struct {
	ExecutionMode     uint32
	PrevExecutionMode uint32
}

type SetRegs struct {
	Mask uint32
	PC   uint16
	PB   uint8
	DB   uint8
	A    uint16
	X    uint16
	Y    uint16
	SP   uint16
	D    uint16
	P    uint8
	E    uint8
}

func PackHelloReq(version, flags uint32) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b[0:4], version)
	binary.LittleEndian.PutUint32(b[4:8], flags)
	return b
}

func UnpackHello(payload []byte) (HelloInfo, error) {
	if len(payload) != 12 {
		return HelloInfo{}, fmt.Errorf("HELLO reply length %d, expected 12", len(payload))
	}
	return HelloInfo{
		Version:    binary.LittleEndian.Uint32(payload[0:4]),
		Flags:      binary.LittleEndian.Uint32(payload[4:8]),
		MaxPayload: binary.LittleEndian.Uint32(payload[8:12]),
	}, nil
}

func UnpackStatus(payload []byte) (StatusInfo, error) {
	if len(payload) != 8 {
		return StatusInfo{}, fmt.Errorf("GET_STATUS reply length %d, expected 8", len(payload))
	}
	return StatusInfo{
		ExecutionMode: binary.LittleEndian.Uint32(payload[0:4]),
		PlatformID:    binary.LittleEndian.Uint32(payload[4:8]),
	}, nil
}

func PackReset(coldStart bool) []byte {
	b := make([]byte, 4)
	if coldStart {
		binary.LittleEndian.PutUint32(b, 1)
	}
	return b
}

func PackStepInto(count uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, count)
	return b
}

func PackReadMem(domain, address, length uint32) []byte {
	b := make([]byte, 12)
	binary.LittleEndian.PutUint32(b[0:4], domain)
	binary.LittleEndian.PutUint32(b[4:8], address)
	binary.LittleEndian.PutUint32(b[8:12], length)
	return b
}

func PackWriteMem(domain, address uint32, data []byte) []byte {
	b := make([]byte, 12+len(data))
	binary.LittleEndian.PutUint32(b[0:4], domain)
	binary.LittleEndian.PutUint32(b[4:8], address)
	binary.LittleEndian.PutUint32(b[8:12], uint32(len(data)))
	copy(b[12:], data)
	return b
}

func PackLoadMem(domain, address, fileOffset, maxLength uint32, path []byte) []byte {
	b := make([]byte, 16+len(path))
	binary.LittleEndian.PutUint32(b[0:4], domain)
	binary.LittleEndian.PutUint32(b[4:8], address)
	binary.LittleEndian.PutUint32(b[8:12], fileOffset)
	binary.LittleEndian.PutUint32(b[12:16], maxLength)
	copy(b[16:], path)
	return b
}

func UnpackLoadMem(payload []byte) (uint32, error) {
	if len(payload) != 4 {
		return 0, fmt.Errorf("LOADMEM reply length %d, expected 4", len(payload))
	}
	return binary.LittleEndian.Uint32(payload), nil
}

func PackFindMem(domain, address, length, maxHits uint32, pattern, mask []byte) []byte {
	flags := uint32(0)
	body := append([]byte{}, pattern...)
	if mask != nil {
		flags = types.FINDMEM_HAS_MASK
		body = append(body, mask...)
	}
	b := make([]byte, 24+len(body))
	binary.LittleEndian.PutUint32(b[0:4], domain)
	binary.LittleEndian.PutUint32(b[4:8], address)
	binary.LittleEndian.PutUint32(b[8:12], length)
	binary.LittleEndian.PutUint32(b[12:16], maxHits)
	binary.LittleEndian.PutUint32(b[16:20], uint32(len(pattern)))
	binary.LittleEndian.PutUint32(b[20:24], flags)
	copy(b[24:], body)
	return b
}

func UnpackFindMem(payload []byte) ([]uint32, error) {
	if len(payload) < 4 {
		return nil, fmt.Errorf("FINDMEM reply too short (%d)", len(payload))
	}
	hitCount := binary.LittleEndian.Uint32(payload[0:4])
	need := 4 + int(hitCount)*4
	if len(payload) != need {
		return nil, fmt.Errorf("FINDMEM reply length %d, expected %d", len(payload), need)
	}
	out := make([]uint32, hitCount)
	for i := uint32(0); i < hitCount; i++ {
		out[i] = binary.LittleEndian.Uint32(payload[4+i*4:])
	}
	return out, nil
}

func PackGetTrace(ago, count uint32) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b[0:4], ago)
	binary.LittleEndian.PutUint32(b[4:8], count)
	return b
}

func UnpackGetTrace(payload []byte) (TraceWindow, error) {
	if len(payload) < 8 {
		return TraceWindow{}, fmt.Errorf("GET_TRACE reply too short (%d bytes)", len(payload))
	}
	available := binary.LittleEndian.Uint32(payload[0:4])
	returned := binary.LittleEndian.Uint32(payload[4:8])
	need := 8 + int(returned)*types.TraceEntrySize
	if len(payload) != need {
		return TraceWindow{}, fmt.Errorf("GET_TRACE reply length %d, expected %d", len(payload), need)
	}
	w := TraceWindow{Available: available}
	for i := 0; i < int(returned); i++ {
		raw := payload[8+i*types.TraceEntrySize : 8+(i+1)*types.TraceEntrySize]
		cp := append([]byte{}, raw...)
		w.Raw = append(w.Raw, cp)
		ent, err := UnpackTraceEntry(raw)
		if err != nil {
			return TraceWindow{}, err
		}
		w.Entries = append(w.Entries, ent)
	}
	return w, nil
}

func UnpackTraceEntry(b []byte) (TraceEntry, error) {
	if len(b) != types.TraceEntrySize {
		return TraceEntry{}, fmt.Errorf("trace entry length %d, expected %d", len(b), types.TraceEntrySize)
	}
	return TraceEntry{
		Cycle:   binary.LittleEndian.Uint64(b[0:8]),
		Operand: binary.LittleEndian.Uint32(b[8:12]),
		Opcode:  b[12],
		P:       b[13],
		DB:      b[14],
		PB:      b[15],
		PC:      binary.LittleEndian.Uint16(b[16:18]),
		A:       binary.LittleEndian.Uint16(b[18:20]),
		X:       binary.LittleEndian.Uint16(b[20:22]),
		Y:       binary.LittleEndian.Uint16(b[22:24]),
		SP:      binary.LittleEndian.Uint16(b[24:26]),
		D:       binary.LittleEndian.Uint16(b[26:28]),
		Data:    binary.LittleEndian.Uint16(b[28:30]),
		EAddr:   binary.LittleEndian.Uint32(b[32:36]),
		Flags:   binary.LittleEndian.Uint16(b[36:38]),
		Unused:  binary.LittleEndian.Uint16(b[38:40]),
	}, nil
}

func PackTraceEntry(e TraceEntry) []byte {
	b := make([]byte, types.TraceEntrySize)
	binary.LittleEndian.PutUint64(b[0:8], e.Cycle)
	binary.LittleEndian.PutUint32(b[8:12], e.Operand)
	b[12] = e.Opcode
	b[13] = e.P
	b[14] = e.DB
	b[15] = e.PB
	binary.LittleEndian.PutUint16(b[16:18], e.PC)
	binary.LittleEndian.PutUint16(b[18:20], e.A)
	binary.LittleEndian.PutUint16(b[20:22], e.X)
	binary.LittleEndian.PutUint16(b[22:24], e.Y)
	binary.LittleEndian.PutUint16(b[24:26], e.SP)
	binary.LittleEndian.PutUint16(b[26:28], e.D)
	binary.LittleEndian.PutUint16(b[28:30], e.Data)
	binary.LittleEndian.PutUint32(b[32:36], e.EAddr)
	binary.LittleEndian.PutUint16(b[36:38], e.Flags)
	binary.LittleEndian.PutUint16(b[38:40], e.Unused)
	return b
}

func PackSetRegs(r SetRegs) []byte {
	b := make([]byte, 24)
	binary.LittleEndian.PutUint32(b[0:4], r.Mask)
	binary.LittleEndian.PutUint16(b[4:6], r.PC)
	b[6] = r.PB
	b[7] = r.DB
	binary.LittleEndian.PutUint16(b[8:10], r.A)
	binary.LittleEndian.PutUint16(b[10:12], r.X)
	binary.LittleEndian.PutUint16(b[12:14], r.Y)
	binary.LittleEndian.PutUint16(b[14:16], r.SP)
	binary.LittleEndian.PutUint16(b[16:18], r.D)
	b[18] = r.P
	b[19] = r.E
	return b
}

func UnpackSetRegs(payload []byte) (SetRegs, error) {
	if len(payload) != 24 {
		return SetRegs{}, fmt.Errorf("SET_REGS payload length %d, expected 24", len(payload))
	}
	return SetRegs{
		Mask: binary.LittleEndian.Uint32(payload[0:4]),
		PC:   binary.LittleEndian.Uint16(payload[4:6]),
		PB:   payload[6],
		DB:   payload[7],
		A:    binary.LittleEndian.Uint16(payload[8:10]),
		X:    binary.LittleEndian.Uint16(payload[10:12]),
		Y:    binary.LittleEndian.Uint16(payload[12:14]),
		SP:   binary.LittleEndian.Uint16(payload[14:16]),
		D:    binary.LittleEndian.Uint16(payload[16:18]),
		P:    payload[18],
		E:    payload[19],
	}, nil
}

func PackBpSet(kind, flags, access uint8, domain, address, length, addrMask, dataValue, dataMask, ignoreCount uint32) []byte {
	b := make([]byte, types.BPSetSize)
	b[0] = kind
	b[1] = flags
	b[2] = access
	b[3] = 0
	binary.LittleEndian.PutUint32(b[4:8], domain)
	binary.LittleEndian.PutUint32(b[8:12], address)
	binary.LittleEndian.PutUint32(b[12:16], length)
	binary.LittleEndian.PutUint32(b[16:20], addrMask)
	binary.LittleEndian.PutUint32(b[20:24], dataValue)
	binary.LittleEndian.PutUint32(b[24:28], dataMask)
	binary.LittleEndian.PutUint32(b[28:32], ignoreCount)
	return b
}

func UnpackBpID(payload []byte) (uint32, error) {
	if len(payload) != 4 {
		return 0, fmt.Errorf("BP_SET reply length %d, expected 4", len(payload))
	}
	return binary.LittleEndian.Uint32(payload), nil
}

func PackBpClear(id uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, id)
	return b
}

func PackBpEnable(id uint32, enabled bool) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b[0:4], id)
	if enabled {
		binary.LittleEndian.PutUint32(b[4:8], 1)
	}
	return b
}

func UnpackBpList(payload []byte) ([]BpInfo, error) {
	if len(payload) < 4 {
		return nil, fmt.Errorf("BP_LIST reply too short (%d)", len(payload))
	}
	count := binary.LittleEndian.Uint32(payload[0:4])
	need := 4 + int(count)*types.BPRecordSize
	if len(payload) != need {
		return nil, fmt.Errorf("BP_LIST reply length %d, expected %d", len(payload), need)
	}
	out := make([]BpInfo, 0, count)
	for i := 0; i < int(count); i++ {
		off := 4 + i*types.BPRecordSize
		rec := payload[off : off+types.BPRecordSize]
		out = append(out, BpInfo{
			ID:          binary.LittleEndian.Uint32(rec[0:4]),
			HitCount:    binary.LittleEndian.Uint32(rec[4:8]),
			Kind:        rec[8],
			Flags:       rec[9],
			Access:      rec[10],
			Domain:      binary.LittleEndian.Uint32(rec[12:16]),
			Address:     binary.LittleEndian.Uint32(rec[16:20]),
			Length:      binary.LittleEndian.Uint32(rec[20:24]),
			AddrMask:    binary.LittleEndian.Uint32(rec[24:28]),
			DataValue:   binary.LittleEndian.Uint32(rec[28:32]),
			DataMask:    binary.LittleEndian.Uint32(rec[32:36]),
			IgnoreCount: binary.LittleEndian.Uint32(rec[36:40]),
		})
	}
	return out, nil
}

func PackKeyEvent(down bool, scancode, mod uint32) []byte {
	b := make([]byte, 12)
	if down {
		binary.LittleEndian.PutUint32(b[0:4], 1)
	}
	binary.LittleEndian.PutUint32(b[4:8], scancode)
	binary.LittleEndian.PutUint32(b[8:12], mod)
	return b
}

// PackMouseEvent always sends the 20-byte form (kind, x, y, button, space).
func PackMouseEvent(kind uint32, x, y float32, button, space uint32) []byte {
	b := make([]byte, 20)
	binary.LittleEndian.PutUint32(b[0:4], kind)
	binary.LittleEndian.PutUint32(b[4:8], math.Float32bits(x))
	binary.LittleEndian.PutUint32(b[8:12], math.Float32bits(y))
	binary.LittleEndian.PutUint32(b[12:16], button)
	binary.LittleEndian.PutUint32(b[16:20], space)
	return b
}

func PackStateGet(deviceID uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, deviceID)
	return b
}

func PackStateSet(deviceID uint32, blob []byte) []byte {
	b := make([]byte, 4+len(blob))
	binary.LittleEndian.PutUint32(b[0:4], deviceID)
	copy(b[4:], blob)
	return b
}

func PackVideoText(page, mode uint32) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b[0:4], page)
	binary.LittleEndian.PutUint32(b[4:8], mode)
	return b
}

func UnpackVideoText(payload []byte) (VideoText, error) {
	if len(payload) < 20 {
		return VideoText{}, fmt.Errorf("VIDEO_TEXT reply too short (%d)", len(payload))
	}
	v := VideoText{
		Cols:  binary.LittleEndian.Uint32(payload[0:4]),
		Rows:  binary.LittleEndian.Uint32(payload[4:8]),
		Page:  binary.LittleEndian.Uint32(payload[8:12]),
		Mode:  binary.LittleEndian.Uint32(payload[12:16]),
		Flags: binary.LittleEndian.Uint32(payload[16:20]),
	}
	need := 20 + int(v.Cols)*int(v.Rows)
	if len(payload) != need {
		return VideoText{}, fmt.Errorf("VIDEO_TEXT reply length %d, expected %d", len(payload), need)
	}
	v.Chars = append([]byte{}, payload[20:]...)
	return v, nil
}

func (v VideoText) AsLines(mask7 bool) []string {
	lines := make([]string, 0, v.Rows)
	cols := int(v.Cols)
	for r := 0; r < int(v.Rows); r++ {
		row := v.Chars[r*cols : (r+1)*cols]
		out := make([]byte, cols)
		for i, b := range row {
			c := b
			if mask7 {
				c = b & 0x7F
			}
			if c >= 0x20 && c <= 0x7E {
				out[i] = c
			} else {
				out[i] = ' '
			}
		}
		lines = append(lines, string(out))
	}
	return lines
}

func PackMount(slot, unit uint32, path []byte) []byte {
	b := make([]byte, 8+len(path))
	binary.LittleEndian.PutUint32(b[0:4], slot)
	binary.LittleEndian.PutUint32(b[4:8], unit)
	copy(b[8:], path)
	return b
}

func PackUnmount(slot, unit uint32) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b[0:4], slot)
	binary.LittleEndian.PutUint32(b[4:8], unit)
	return b
}

func UnpackMediaStatus(payload []byte) (uint32, error) {
	if len(payload) != 4 {
		return 0, fmt.Errorf("media reply length %d, expected 4", len(payload))
	}
	return binary.LittleEndian.Uint32(payload), nil
}

func UnpackError(payload []byte) (code uint32, message string) {
	if len(payload) < 4 {
		return 0, ""
	}
	code = binary.LittleEndian.Uint32(payload[0:4])
	message = string(payload[4:])
	return code, message
}

func PackError(code uint32, message string) []byte {
	msg := []byte(message)
	b := make([]byte, 4+len(msg))
	binary.LittleEndian.PutUint32(b[0:4], code)
	copy(b[4:], msg)
	return b
}

func UnpackEvent(payload []byte) (eventID uint32, data []byte, err error) {
	if len(payload) < 4 {
		return 0, nil, fmt.Errorf("EVENT payload too short")
	}
	return binary.LittleEndian.Uint32(payload[0:4]), append([]byte{}, payload[4:]...), nil
}

func PackEvent(eventID uint32, data []byte) []byte {
	b := make([]byte, 4+len(data))
	binary.LittleEndian.PutUint32(b[0:4], eventID)
	copy(b[4:], data)
	return b
}

func UnpackStopped(data []byte) (StoppedEvent, error) {
	if len(data) < types.StoppedHeader {
		return StoppedEvent{}, fmt.Errorf("EVT_STOPPED data too short (%d)", len(data))
	}
	st := StoppedEvent{
		Reason:        binary.LittleEndian.Uint32(data[0:4]),
		BpID:          binary.LittleEndian.Uint32(data[4:8]),
		PC:            binary.LittleEndian.Uint32(data[8:12]),
		EAddr:         binary.LittleEndian.Uint32(data[12:16]),
		Value:         binary.LittleEndian.Uint32(data[16:20]),
		Access:        data[20],
		Kind:          data[21],
		ExecutionMode: binary.LittleEndian.Uint32(data[24:28]),
	}
	traceSize := binary.LittleEndian.Uint32(data[28:32])
	if traceSize > uint32(len(data)-types.StoppedHeader) {
		return StoppedEvent{}, fmt.Errorf("EVT_STOPPED truncated trace")
	}
	end := types.StoppedHeader + int(traceSize)
	if traceSize > 0 {
		st.Trace = append([]byte{}, data[32:end]...)
		if len(st.Trace) == types.TraceEntrySize {
			ent, err := UnpackTraceEntry(st.Trace)
			if err == nil {
				st.TraceEntry = ent
			}
		}
	}
	// Older emulators end the event immediately after the trace.
	if timing := data[end:]; len(timing) != 0 {
		if len(timing) < 12 {
			return StoppedEvent{}, fmt.Errorf("EVT_STOPPED truncated timing")
		}
		h, v := binary.LittleEndian.Uint16(timing), binary.LittleEndian.Uint16(timing[2:])
		ticks := binary.LittleEndian.Uint64(timing[4:])
		st.C14M = &ticks
		if h != 0xffff || v != 0xffff {
			st.H, st.V = &h, &v
		}
	}
	return st, nil
}

func UnpackRunState(data []byte) (RunStateEvent, error) {
	if len(data) < 8 {
		return RunStateEvent{}, fmt.Errorf("EVT_RUN_STATE data too short (%d)", len(data))
	}
	return RunStateEvent{
		ExecutionMode:     binary.LittleEndian.Uint32(data[0:4]),
		PrevExecutionMode: binary.LittleEndian.Uint32(data[4:8]),
	}, nil
}
