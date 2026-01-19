package data

import (
	"math"
	"testing"
)

func TestDecodeInt(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want int64
	}{
		{"8-bit", []byte{0x7F}, 127},
		{"16-bit LE", []byte{0x01, 0x02}, 0x0201},
		{"32-bit LE", []byte{0x78, 0x56, 0x34, 0x12}, 0x12345678},
		{"negative 8-bit", []byte{0xFF}, -1},
		{"negative 16-bit", []byte{0xFE, 0xFF}, -2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeInt(tt.data)
			if got != tt.want {
				t.Errorf("DecodeInt(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestDecodeBCD(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want int64
	}{
		{"2-digit", []byte{0x12}, 12},
		{"4-digit LE", []byte{0x34, 0x12}, 1234},
		{"8-digit LE", []byte{0x78, 0x56, 0x34, 0x12}, 12345678},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeBCD(tt.data)
			if got != tt.want {
				t.Errorf("DecodeBCD(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestDecodeReal(t *testing.T) {
	data := []byte{0x00, 0x00, 0x80, 0x3F} // 1.0 in IEEE 754 LE
	got := DecodeReal(data)
	if math.Abs(got-1.0) > 0.0001 {
		t.Errorf("DecodeReal() = %f, want 1.0", got)
	}
}
