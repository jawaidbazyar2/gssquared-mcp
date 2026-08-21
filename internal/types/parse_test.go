package types_test

import (
	"testing"

	"github.com/gssquared/gssquared-mcp/internal/types"
)

func TestParsePlatform(t *testing.T) {
	id, err := types.ParsePlatform("IIe")
	if err != nil || id != types.PLATFORM_APPLE_IIE {
		t.Fatalf("%d %v", id, err)
	}
}

func TestParseDomainKindAccess(t *testing.T) {
	d, err := types.ParseDomain("MAIN_RAW")
	if err != nil || d != types.MEM_MAIN_RAW {
		t.Fatal(d, err)
	}
	k, err := types.ParseKind("IO")
	if err != nil || k != types.BP_KIND_IO {
		t.Fatal(k, err)
	}
	a, err := types.ParseAccess("RW")
	if err != nil || a != types.BP_ACCESS_RW {
		t.Fatal(a, err)
	}
}
