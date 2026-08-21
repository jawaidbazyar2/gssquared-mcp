package wire

import (
	"encoding/binary"
	"encoding/json"

	"github.com/gssquared/gssquared-mcp/internal/hexutil"
	"github.com/gssquared/gssquared-mcp/internal/types"
)

func TraceEntryMap(e TraceEntry, raw []byte) map[string]any {
	return map[string]any{
		"cycle":   e.Cycle,
		"operand": e.Operand,
		"opcode":  e.Opcode,
		"p":       e.P,
		"db":      e.DB,
		"pb":      e.PB,
		"pc":      e.PC,
		"a":       e.A,
		"x":       e.X,
		"y":       e.Y,
		"sp":      e.SP,
		"d":       e.D,
		"data":    e.Data,
		"eaddr":   e.EAddr,
		"flags":   e.Flags,
		"hex":     hexutil.Encode(raw),
	}
}

func DecodeStateBlob(deviceID uint32, blob []byte) any {
	if len(blob) < 4 {
		return nil
	}
	ver := binary.LittleEndian.Uint32(blob[0:4])
	switch deviceID {
	case types.DEVICE_ID_ENSONIQ:
		if ver != 1 || len(blob) < 784 {
			return nil
		}
		oscs := make([]map[string]any, 32)
		for i := 0; i < 32; i++ {
			off := 16 + i*24
			oscs[i] = map[string]any{
				"freq":           binary.LittleEndian.Uint16(blob[off : off+2]),
				"wtsize":         binary.LittleEndian.Uint16(blob[off+2 : off+4]),
				"control":        blob[off+4],
				"vol":            blob[off+5],
				"data":           blob[off+6],
				"wavetblpointer": binary.LittleEndian.Uint32(blob[off+8 : off+12]),
				"wavetblsize":    blob[off+12],
				"resolution":     blob[off+13],
				"irqpend":        blob[off+14],
				"accumulator":    binary.LittleEndian.Uint32(blob[off+16 : off+20]),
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
		if ver != 1 || len(blob) < 60 {
			return nil
		}
		drive := func(off int) map[string]any {
			return map[string]any{
				"track":         int16(binary.LittleEndian.Uint16(blob[off : off+2])),
				"max_tracks":    int16(binary.LittleEndian.Uint16(blob[off+2 : off+4])),
				"phase0":        blob[off+4],
				"phase1":        blob[off+5],
				"phase2":        blob[off+6],
				"phase3":        blob[off+7],
				"enable":        blob[off+8],
				"write_protect": blob[off+9],
				"mounted":       blob[off+10],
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
		if ver != 1 || len(blob) < 32 {
			return nil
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
		return nil
	}
}

func MustJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmtJSONError(err)
	}
	return string(b)
}

func fmtJSONError(err error) string {
	return `{"error":"` + err.Error() + `"}`
}
