package frame

import (
	"encoding/binary"
	"fmt"

	"github.com/gssquared/gssquared-mcp/internal/types"
)

const HeaderSize = 12

type Frame struct {
	Type    uint32
	Seq     uint32
	Payload []byte
}

func Pack(typeWord, seq uint32, payload []byte) ([]byte, error) {
	if payload == nil {
		payload = []byte{}
	}
	if len(payload) > types.MAX_PAYLOAD {
		return nil, fmt.Errorf("payload length %d exceeds max %d", len(payload), types.MAX_PAYLOAD)
	}
	buf := make([]byte, HeaderSize+len(payload))
	binary.LittleEndian.PutUint32(buf[0:4], typeWord)
	binary.LittleEndian.PutUint32(buf[4:8], seq)
	binary.LittleEndian.PutUint32(buf[8:12], uint32(len(payload)))
	copy(buf[HeaderSize:], payload)
	return buf, nil
}

func UnpackHeader(data []byte) (typeWord, seq, length uint32, err error) {
	if len(data) < HeaderSize {
		return 0, 0, 0, fmt.Errorf("short header")
	}
	typeWord = binary.LittleEndian.Uint32(data[0:4])
	seq = binary.LittleEndian.Uint32(data[4:8])
	length = binary.LittleEndian.Uint32(data[8:12])
	if length > types.MAX_PAYLOAD {
		return 0, 0, 0, fmt.Errorf("frame length %d exceeds max %d", length, types.MAX_PAYLOAD)
	}
	return typeWord, seq, length, nil
}
