package protocol

import "testing"

func TestFrameTypeConstants(t *testing.T) {
	if FrameTypeSingleChar != 0 {
		t.Error("FrameTypeSingleChar should be 0")
	}
	if FrameTypeShort != 1 {
		t.Error("FrameTypeShort should be 1")
	}
	if FrameTypeLong != 2 {
		t.Error("FrameTypeLong should be 2")
	}
}

func TestFrameStartStopBytes(t *testing.T) {
	if StartByteLong != 0x68 {
		t.Errorf("StartByteLong = %#x, want 0x68", StartByteLong)
	}
	if StopByte != 0x16 {
		t.Errorf("StopByte = %#x, want 0x16", StopByte)
	}
	if AckByte != 0xE5 {
		t.Errorf("AckByte = %#x, want 0xE5", AckByte)
	}
}

func TestChecksum(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want byte
	}{
		{"empty", []byte{}, 0x00},
		{"single", []byte{0x10}, 0x10},
		{"overflow", []byte{0xFF, 0x02}, 0x01}, // 0x101 & 0xFF = 0x01
		{"typical", []byte{0x08, 0x01, 0x72}, 0x7B},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Checksum(tt.data)
			if got != tt.want {
				t.Errorf("Checksum(%v) = %#x, want %#x", tt.data, got, tt.want)
			}
		})
	}
}
