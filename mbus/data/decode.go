package data

import (
	"encoding/binary"
	"math"
)

// DecodeInt decodes little-endian signed integer data.
func DecodeInt(data []byte) int64 {
	switch len(data) {
	case 1:
		return int64(int8(data[0]))
	case 2:
		return int64(int16(binary.LittleEndian.Uint16(data)))
	case 3:
		val := uint32(data[0]) | uint32(data[1])<<8 | uint32(data[2])<<16
		if val&0x800000 != 0 {
			val |= 0xFF000000 // sign extend
		}
		return int64(int32(val))
	case 4:
		return int64(int32(binary.LittleEndian.Uint32(data)))
	case 6:
		val := uint64(data[0]) | uint64(data[1])<<8 | uint64(data[2])<<16 |
			uint64(data[3])<<24 | uint64(data[4])<<32 | uint64(data[5])<<40
		if val&0x800000000000 != 0 {
			val |= 0xFFFF000000000000
		}
		return int64(val)
	case 8:
		return int64(binary.LittleEndian.Uint64(data))
	default:
		return 0
	}
}

// DecodeBCD decodes BCD (Binary Coded Decimal) data, little-endian.
func DecodeBCD(data []byte) int64 {
	var result int64
	var multiplier int64 = 1

	for _, b := range data {
		lo := int64(b & 0x0F)
		hi := int64((b >> 4) & 0x0F)
		result += lo * multiplier
		multiplier *= 10
		result += hi * multiplier
		multiplier *= 10
	}

	return result
}

// DecodeReal decodes a 32-bit IEEE 754 float, little-endian.
func DecodeReal(data []byte) float64 {
	if len(data) != 4 {
		return 0
	}
	bits := binary.LittleEndian.Uint32(data)
	return float64(math.Float32frombits(bits))
}
