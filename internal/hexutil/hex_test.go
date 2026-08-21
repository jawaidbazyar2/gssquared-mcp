package hexutil_test

import (
	"bytes"
	"testing"

	"github.com/gssquared/gssquared-mcp/internal/hexutil"
)

func TestEncodeDecode(t *testing.T) {
	in := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	if hexutil.Encode(in) != "deadbeef" {
		t.Fatal(hexutil.Encode(in))
	}
	out, err := hexutil.Decode("0xDEADBEEF")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, in) {
		t.Fatalf("%x", out)
	}
}
