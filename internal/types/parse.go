package types

import "strings"

// ConfigPlatformName uses the spelling written to .gs2 by SystemConfig.cpp.
func ConfigPlatformName(id uint32) string {
	names := [...]string{"apple2", "apple2plus", "apple2e", "apple2e_enhanced", "apple2e_65816", "apple2gs", "apple2gs_rom3"}
	if id >= uint32(len(names)) {
		return "unknown"
	}
	return names[id]
}

func ParsePlatform(s string) (uint32, error) {
	name := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	for id := uint32(0); id <= PLATFORM_APPLE_IIGS_ROM3; id++ {
		if name == ConfigPlatformName(id) {
			return id, nil
		}
	}
	switch name {
	case "0", "ii", "appleii":
		return PLATFORM_APPLE_II, nil
	case "1", "ii+", "iiplus", "appleiiplus":
		return PLATFORM_APPLE_II_PLUS, nil
	case "2", "iie", "appleiie":
		return PLATFORM_APPLE_IIE, nil
	case "3", "iieenhanced", "iieenh", "enhanced":
		return PLATFORM_APPLE_IIE_ENHANCED, nil
	case "4", "iie65816", "65816":
		return PLATFORM_APPLE_IIE_65816, nil
	case "5", "iigs", "gs", "appleiigs":
		return PLATFORM_APPLE_IIGS, nil
	case "6", "iigsrom3", "iigsrom03":
		return PLATFORM_APPLE_IIGS_ROM3, nil
	default:
		return 0, &ParseError{Msg: "unknown platform " + s + " (use a .gs2 platform name)"}
	}
}

// ParseError is a user-facing parse failure.
type ParseError struct{ Msg string }

func (e *ParseError) Error() string { return e.Msg }

func ParseDomain(s string) (uint32, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "", "MAIN", "0":
		return MEM_MAIN, nil
	case "MEGAII", "1":
		return MEM_MEGAII, nil
	case "ENSONIQ", "2":
		return MEM_ENSONIQ, nil
	case "ADBMICRO", "3":
		return MEM_ADBMICRO, nil
	case "MAIN_RAW", "4":
		return MEM_MAIN_RAW, nil
	case "MEGAII_RAW", "5":
		return MEM_MEGAII_RAW, nil
	default:
		return 0, &ParseError{Msg: "unknown domain " + s}
	}
}

func DomainName(d uint32) string {
	switch d {
	case MEM_MAIN:
		return "MAIN"
	case MEM_MEGAII:
		return "MEGAII"
	case MEM_ENSONIQ:
		return "ENSONIQ"
	case MEM_ADBMICRO:
		return "ADBMICRO"
	case MEM_MAIN_RAW:
		return "MAIN_RAW"
	case MEM_MEGAII_RAW:
		return "MEGAII_RAW"
	default:
		return ""
	}
}

func ParseKind(s string) (uint32, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "EXEC", "1":
		return BP_KIND_EXEC, nil
	case "DATA", "2":
		return BP_KIND_DATA, nil
	case "IO", "3":
		return BP_KIND_IO, nil
	default:
		return 0, &ParseError{Msg: "unknown kind " + s + " (EXEC/DATA/IO)"}
	}
}

func KindName(k uint32) string {
	switch k {
	case BP_KIND_EXEC:
		return "EXEC"
	case BP_KIND_DATA:
		return "DATA"
	case BP_KIND_IO:
		return "IO"
	default:
		return ""
	}
}

func ParseAccess(s string) (uint32, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "", "NONE", "0":
		return BP_ACCESS_NONE, nil
	case "R", "1":
		return BP_ACCESS_R, nil
	case "W", "2":
		return BP_ACCESS_W, nil
	case "RW", "3":
		return BP_ACCESS_RW, nil
	default:
		return 0, &ParseError{Msg: "unknown access " + s + " (NONE/R/W/RW)"}
	}
}

func AccessName(a uint32) string {
	switch a {
	case BP_ACCESS_NONE:
		return "NONE"
	case BP_ACCESS_R:
		return "R"
	case BP_ACCESS_W:
		return "W"
	case BP_ACCESS_RW:
		return "RW"
	default:
		return ""
	}
}

func ParseDevice(s string) (uint32, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "9", "DISK_II", "DISKII":
		return DEVICE_ID_DISK_II, nil
	case "16", "MOUSE", "APPLEMOUSEIII", "APPLEMOUSE":
		return DEVICE_ID_MOUSE, nil
	case "21", "ENSONIQ":
		return DEVICE_ID_ENSONIQ, nil
	default:
		return 0, &ParseError{Msg: "unknown device " + s}
	}
}

func DeviceName(id uint32) string {
	switch id {
	case DEVICE_ID_DISK_II:
		return "DISK_II"
	case DEVICE_ID_MOUSE:
		return "MOUSE"
	case DEVICE_ID_ENSONIQ:
		return "ENSONIQ"
	default:
		return ""
	}
}
