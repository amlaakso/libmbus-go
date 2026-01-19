package protocol

// DecodeManufacturer decodes a 2-byte manufacturer ID into a 3-letter code.
// The encoding uses 5 bits per character: (char - 64) for A-Z.
func DecodeManufacturer(id1, id2 byte) string {
	// 16-bit value, little-endian
	val := uint16(id2)<<8 | uint16(id1)

	c1 := byte((val>>10)&0x1F) + 64
	c2 := byte((val>>5)&0x1F) + 64
	c3 := byte(val&0x1F) + 64

	return string([]byte{c1, c2, c3})
}

// EncodeManufacturer encodes a 3-letter manufacturer code into 2 bytes.
func EncodeManufacturer(code string) (id1, id2 byte) {
	if len(code) != 3 {
		return 0, 0
	}
	c1 := uint16(code[0] - 64)
	c2 := uint16(code[1] - 64)
	c3 := uint16(code[2] - 64)

	val := (c1 << 10) | (c2 << 5) | c3
	return byte(val & 0xFF), byte(val >> 8)
}
