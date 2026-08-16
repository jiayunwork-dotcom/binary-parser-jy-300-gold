package tree

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"strings"
	"testing"

	"binary-parser/internal/format"
)

func encodeOne(payload []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString(format.Magic)
	_ = binary.Write(&buf, binary.BigEndian, uint16(1))
	_ = binary.Write(&buf, binary.BigEndian, uint16(1))
	buf.WriteByte(1)
	_ = binary.Write(&buf, binary.BigEndian, uint32(7))
	_ = binary.Write(&buf, binary.BigEndian, uint32(len(payload)))
	buf.Write(payload)
	_ = binary.Write(&buf, binary.BigEndian, crc32.ChecksumIEEE(payload))
	return buf.Bytes()
}

func TestRender_ChecksumOK(t *testing.T) {
	c, err := format.Parse(bytes.NewReader(encodeOne([]byte("hello"))))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	out := Render(c)
	if !strings.Contains(out, "crc=ok") {
		t.Fatalf("valid checksum should render crc=ok, got %q", out)
	}
}
