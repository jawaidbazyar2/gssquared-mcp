package mcpserver

import (
	"encoding/binary"

	"github.com/gssquared/gssquared-mcp/internal/hexutil"
	"github.com/gssquared/gssquared-mcp/internal/types"
	"github.com/gssquared/gssquared-mcp/internal/wire"
)

type traceJSON struct {
	Hex     string `json:"hex"`
	Cycle   uint64 `json:"cycle"`
	Operand uint32 `json:"operand"`
	Opcode  uint8  `json:"opcode"`
	P       uint8  `json:"p"`
	DB      uint8  `json:"db"`
	PB      uint8  `json:"pb"`
	PC      uint16 `json:"pc"`
	A       uint16 `json:"a"`
	X       uint16 `json:"x"`
	Y       uint16 `json:"y"`
	SP      uint16 `json:"sp"`
	D       uint16 `json:"d"`
	Data    uint16 `json:"data"`
	EAddr   uint32 `json:"eaddr"`
	Flags   uint16 `json:"flags"`
}

func toTraceJSON(raw []byte, ent wire.TraceEntry) traceJSON {
	return traceJSON{
		Hex:     hexutil.Encode(raw),
		Cycle:   ent.Cycle,
		Operand: ent.Operand,
		Opcode:  ent.Opcode,
		P:       ent.P,
		DB:      ent.DB,
		PB:      ent.PB,
		PC:      ent.PC,
		A:       ent.A,
		X:       ent.X,
		Y:       ent.Y,
		SP:      ent.SP,
		D:       ent.D,
		Data:    ent.Data,
		EAddr:   ent.EAddr,
		Flags:   ent.Flags,
	}
}

func decodeState(deviceID uint32, blob []byte) map[string]any {
	if len(blob) < 4 {
		return nil
	}
	ver := binary.LittleEndian.Uint32(blob[0:4])
	if ver != 1 {
		return map[string]any{"version": ver}
	}
	switch deviceID {
	case types.DEVICE_ID_ENSONIQ:
		if len(blob) < 784 {
			return map[string]any{"version": ver, "note": "short blob"}
		}
		oscs := make([]map[string]any, 32)
		for i := 0; i < 32; i++ {
			o := blob[16+i*24 : 16+(i+1)*24]
			oscs[i] = map[string]any{
				"freq":           binary.LittleEndian.Uint16(o[0:2]),
				"wtsize":         binary.LittleEndian.Uint16(o[2:4]),
				"control":        o[4],
				"vol":            o[5],
				"data":           o[6],
				"wavetblpointer": binary.LittleEndian.Uint32(o[8:12]),
				"wavetblsize":    o[12],
				"resolution":     o[13],
				"irqpend":        o[14],
				"accumulator":    binary.LittleEndian.Uint32(o[16:20]),
			}
		}
		return map[string]any{
			"version":        ver,
			"soundctl":       blob[4],
			"sounddata":      blob[5],
			"soundadrl":      blob[6],
			"soundadrh":      blob[7],
			"rege0":          blob[8],
			"rege1":          blob[9],
			"oscsenabled":    blob[10],
			"output_rate_hz": binary.LittleEndian.Uint32(blob[12:16]),
			"oscillators":    oscs,
		}
	case types.DEVICE_ID_DISK_II:
		if len(blob) < 60 {
			return map[string]any{"version": ver, "note": "short blob"}
		}
		drive := func(off int) map[string]any {
			d := blob[off : off+16]
			return map[string]any{
				"track":         int16(binary.LittleEndian.Uint16(d[0:2])),
				"max_tracks":    int16(binary.LittleEndian.Uint16(d[2:4])),
				"phase0":        d[4],
				"phase1":        d[5],
				"phase2":        d[6],
				"phase3":        d[7],
				"enable":        d[8],
				"write_protect": d[9],
				"mounted":       d[10],
			}
		}
		return map[string]any{
			"version":             ver,
			"select":              blob[4],
			"motor_on":            blob[5],
			"motor_latch":         blob[6],
			"q6":                  blob[7],
			"q7":                  blob[8],
			"data_register":       blob[9],
			"sequencer_state":     blob[10],
			"mark_cycles_turnoff": binary.LittleEndian.Uint64(blob[12:20]),
			"cpu_cycles":          binary.LittleEndian.Uint64(blob[20:28]),
			"drive0":              drive(28),
			"drive1":              drive(44),
		}
	case types.DEVICE_ID_MOUSE:
		if len(blob) < 32 {
			return map[string]any{"version": ver, "note": "short blob"}
		}
		return map[string]any{
			"version":        ver,
			"slot":           blob[4],
			"rom_bank":       blob[5],
			"operating_mode": blob[6],
			"int_state":      blob[7],
			"irq_asserted":   blob[8],
			"button0":        blob[9],
			"button1":        blob[10],
			"x":              int16(binary.LittleEndian.Uint16(blob[12:14])),
			"y":              int16(binary.LittleEndian.Uint16(blob[14:16])),
			"clamp_min_x":    int16(binary.LittleEndian.Uint16(blob[16:18])),
			"clamp_min_y":    int16(binary.LittleEndian.Uint16(blob[18:20])),
			"clamp_max_x":    int16(binary.LittleEndian.Uint16(blob[20:22])),
			"clamp_max_y":    int16(binary.LittleEndian.Uint16(blob[22:24])),
			"ora":            blob[24],
			"orb":            blob[25],
			"ddra":           blob[26],
			"ddrb":           blob[27],
			"cra":            blob[28],
			"crb":            blob[29],
			"ia":             blob[30],
			"ib":             blob[31],
		}
	default:
		return map[string]any{"version": ver}
	}
}
