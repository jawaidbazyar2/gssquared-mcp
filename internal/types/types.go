// Package types holds GSSquared debug protocol constants.
package types

const (
	HELLO        = 0x00000001
	PING         = 0x00000002
	ERROR        = 0x00000003
	EVENT        = 0x00000004
	QUIT         = 0x00000005
	GET_STATUS   = 0x00000101
	RESET        = 0x00000102
	PAUSE        = 0x00000103
	CONTINUE     = 0x00000104
	STEP_INTO    = 0x00000105
	GET_TRACE    = 0x00000201
	GET_REGS     = 0x00000202
	SET_REGS     = 0x00000203
	READMEM      = 0x00000301
	WRITEMEM     = 0x00000302
	FINDMEM      = 0x00000303
	LOADMEM      = 0x00000304
	BP_SET       = 0x00000401
	BP_CLEAR     = 0x00000402
	BP_CLEAR_ALL = 0x00000403
	BP_ENABLE    = 0x00000404
	BP_LIST      = 0x00000405
	KEYEVENT     = 0x00000501
	PASTE_TEXT   = 0x00000502
	MOUSEEVENT   = 0x00000503
	STATE_GET    = 0x00000601
	STATE_SET    = 0x00000602
	VIDEO_TEXT   = 0x00000701
	MOUNT        = 0x00000801
	UNMOUNT      = 0x00000802

	MOUSE_KIND_MOVE = 0
	MOUSE_KIND_DOWN = 1
	MOUSE_KIND_UP   = 2

	MOUSE_SPACE_WINDOW = 0
	MOUSE_SPACE_EM     = 1

	VIDEO_PAGE_CURRENT = 0
	VIDEO_MODE_CURRENT = 0
	VIDEO_MODE_TEXT40  = 1
	VIDEO_MODE_TEXT80  = 2

	VF_TEXT    = 1 << 0
	VF_MIX     = 1 << 1
	VF_PAGE2   = 1 << 2
	VF_HIRES   = 1 << 3
	VF_80COL   = 1 << 4
	VF_ALTCHAR = 1 << 5

	MEDIA_OK             = 0
	MEDIA_NO_DRIVE       = 1
	MEDIA_MOUNT_FAILED   = 2
	MEDIA_UNMOUNT_FAILED = 3
	MEDIA_BAD_PATH       = 4

	MEM_MAIN       = 0
	MEM_MEGAII     = 1
	MEM_ENSONIQ    = 2
	MEM_ADBMICRO   = 3
	MEM_MAIN_RAW   = 4
	MEM_MEGAII_RAW = 5

	DEVICE_ID_DISK_II       = 9
	DEVICE_ID_MOUSE         = 16
	DEVICE_ID_ENSONIQ       = 21
	DEVICE_ID_APPLEMOUSEIII = DEVICE_ID_MOUSE

	BP_KIND_EXEC   = 1
	BP_KIND_DATA   = 2
	BP_KIND_IO     = 3
	BP_KIND_RASTER = 4

	BP_ACCESS_NONE = 0
	BP_ACCESS_R    = 1
	BP_ACCESS_W    = 2
	BP_ACCESS_RW   = 3

	BP_FLAG_ENABLED    = 1 << 0
	BP_FLAG_TEMPORARY  = 1 << 1
	BP_FLAG_DATA_MATCH = 1 << 2

	REG_PC = 1 << 0
	REG_PB = 1 << 1
	REG_DB = 1 << 2
	REG_A  = 1 << 3
	REG_X  = 1 << 4
	REG_Y  = 1 << 5
	REG_SP = 1 << 6
	REG_D  = 1 << 7
	REG_P  = 1 << 8
	REG_E  = 1 << 9

	FINDMEM_HAS_MASK = 1 << 0

	EVT_STOPPED   = 1
	EVT_RUN_STATE = 2

	STOP_BP_EXEC   = 1
	STOP_BP_DATA   = 2
	STOP_BP_IO     = 3
	STOP_STEP      = 4
	STOP_PAUSE     = 5
	STOP_BP_RASTER = 6

	EXEC_NORMAL    = 0
	EXEC_STEP_INTO = 1
	EXEC_PAUSED    = 2

	FLAGS_MASK = 0xFF000000
	MAIN_MASK  = 0x00FFFF00
	SUB_MASK   = 0x000000FF
	TYPE_MASK  = 0x00FFFFFF

	MAX_PAYLOAD      = 0x00100000
	PROTOCOL_VERSION = 1

	E_UNKNOWN_TYPE   = 1
	E_BAD_LENGTH     = 2
	E_BAD_VERSION    = 3
	E_NOT_HANDSHAKED = 4
	E_BUSY           = 5
	E_INTERNAL       = 6

	PLATFORM_APPLE_II           = 0
	PLATFORM_APPLE_II_PLUS      = 1
	PLATFORM_APPLE_IIE          = 2
	PLATFORM_APPLE_IIE_ENHANCED = 3
	PLATFORM_APPLE_IIE_65816    = 4
	PLATFORM_APPLE_IIGS         = 5
	PLATFORM_APPLE_IIGS_ROM3    = 6

	TraceEntrySize = 40
	BPSetSize      = 32
	BPRecordSize   = 40
	StoppedHeader  = 32
)

func MakeType(main, sub, flags uint32) uint32 {
	return ((flags & 0xFF) << 24) | ((main & 0xFFFF) << 8) | (sub & 0xFF)
}

func TypeMain(t uint32) uint32  { return (t & MAIN_MASK) >> 8 }
func TypeSub(t uint32) uint32   { return t & SUB_MASK }
func TypeFlags(t uint32) uint32 { return (t & FLAGS_MASK) >> 24 }

func ErrorName(code uint32) string {
	switch code {
	case E_UNKNOWN_TYPE:
		return "E_UNKNOWN_TYPE"
	case E_BAD_LENGTH:
		return "E_BAD_LENGTH"
	case E_BAD_VERSION:
		return "E_BAD_VERSION"
	case E_NOT_HANDSHAKED:
		return "E_NOT_HANDSHAKED"
	case E_BUSY:
		return "E_BUSY"
	case E_INTERNAL:
		return "E_INTERNAL"
	default:
		return "E_UNKNOWN"
	}
}

func MediaName(code uint32) string {
	switch code {
	case MEDIA_OK:
		return "MEDIA_OK"
	case MEDIA_NO_DRIVE:
		return "MEDIA_NO_DRIVE"
	case MEDIA_MOUNT_FAILED:
		return "MEDIA_MOUNT_FAILED"
	case MEDIA_UNMOUNT_FAILED:
		return "MEDIA_UNMOUNT_FAILED"
	case MEDIA_BAD_PATH:
		return "MEDIA_BAD_PATH"
	default:
		return "MEDIA_UNKNOWN"
	}
}

func PlatformName(id uint32) string {
	switch id {
	case PLATFORM_APPLE_II:
		return "II"
	case PLATFORM_APPLE_II_PLUS:
		return "II Plus"
	case PLATFORM_APPLE_IIE:
		return "IIe"
	case PLATFORM_APPLE_IIE_ENHANCED:
		return "IIe Enhanced"
	case PLATFORM_APPLE_IIE_65816:
		return "IIe 65816"
	case PLATFORM_APPLE_IIGS:
		return "IIgs"
	case PLATFORM_APPLE_IIGS_ROM3:
		return "IIgs ROM 03"
	case 0xFFFFFFFF:
		return "unknown"
	default:
		return "unknown"
	}
}

func ExecModeName(mode uint32) string {
	switch mode {
	case EXEC_NORMAL:
		return "NORMAL"
	case EXEC_STEP_INTO:
		return "STEP_INTO"
	case EXEC_PAUSED:
		return "PAUSED"
	default:
		return "UNKNOWN"
	}
}

func StopReasonName(reason uint32) string {
	switch reason {
	case STOP_BP_EXEC:
		return "STOP_BP_EXEC"
	case STOP_BP_DATA:
		return "STOP_BP_DATA"
	case STOP_BP_IO:
		return "STOP_BP_IO"
	case STOP_BP_RASTER:
		return "STOP_BP_RASTER"
	case STOP_STEP:
		return "STOP_STEP"
	case STOP_PAUSE:
		return "STOP_PAUSE"
	default:
		return ""
	}
}
