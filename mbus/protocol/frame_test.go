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

func TestParseLongFrame(t *testing.T) {
	// Simple long frame: Start(68) Len(0B) Len(0B) Start(68) C(08) A(01) CI(72) Data(8 bytes) Checksum Stop(16)
	// Checksum: 0x08+0x01+0x72+0x01+0x02+0x03+0x04+0x05+0x06+0x07+0x08 = 0x9F
	raw := []byte{0x68, 0x0B, 0x0B, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x9F, 0x16}

	frame, err := ParseFrame(raw)
	if err != nil {
		t.Fatalf("ParseFrame() error = %v", err)
	}

	if frame.Type != FrameTypeLong {
		t.Errorf("Type = %v, want FrameTypeLong", frame.Type)
	}
	if frame.Control != 0x08 {
		t.Errorf("Control = %#x, want 0x08", frame.Control)
	}
	if frame.Address != 0x01 {
		t.Errorf("Address = %#x, want 0x01", frame.Address)
	}
	if frame.CI != 0x72 {
		t.Errorf("CI = %#x, want 0x72", frame.CI)
	}
	if len(frame.Data) != 8 {
		t.Errorf("len(Data) = %d, want 8", len(frame.Data))
	}
}

func TestParseLongFrameInvalidChecksum(t *testing.T) {
	// Same frame but wrong checksum
	raw := []byte{0x68, 0x0B, 0x0B, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0xFF, 0x16}

	_, err := ParseFrame(raw)
	if err == nil {
		t.Error("ParseFrame() should return error for invalid checksum")
	}
}

func TestParseLongFrameLengthMismatch(t *testing.T) {
	// Length bytes don't match
	raw := []byte{0x68, 0x0B, 0x0C, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x8B, 0x16}

	_, err := ParseFrame(raw)
	if err == nil {
		t.Error("ParseFrame() should return error for length mismatch")
	}
}

func TestParseAckFrame(t *testing.T) {
	raw := []byte{0xE5}

	frame, err := ParseFrame(raw)
	if err != nil {
		t.Fatalf("ParseFrame() error = %v", err)
	}

	if frame.Type != FrameTypeSingleChar {
		t.Errorf("Type = %v, want FrameTypeSingleChar", frame.Type)
	}
}

func TestParseShortFrame(t *testing.T) {
	// Short frame: Start(10) C(5B) A(01) Checksum(5C) Stop(16)
	// Checksum: 0x5B + 0x01 = 0x5C
	raw := []byte{0x10, 0x5B, 0x01, 0x5C, 0x16}

	frame, err := ParseFrame(raw)
	if err != nil {
		t.Fatalf("ParseFrame() error = %v", err)
	}

	if frame.Type != FrameTypeShort {
		t.Errorf("Type = %v, want FrameTypeShort", frame.Type)
	}
	if frame.Control != 0x5B {
		t.Errorf("Control = %#x, want 0x5B", frame.Control)
	}
	if frame.Address != 0x01 {
		t.Errorf("Address = %#x, want 0x01", frame.Address)
	}
}

func TestParseShortFrameInvalidChecksum(t *testing.T) {
	// Short frame with wrong checksum
	raw := []byte{0x10, 0x5B, 0x01, 0xFF, 0x16}

	_, err := ParseFrame(raw)
	if err == nil {
		t.Error("ParseFrame() should return error for invalid checksum")
	}
}

func TestParseFrameEmpty(t *testing.T) {
	_, err := ParseFrame([]byte{})
	if err == nil {
		t.Error("ParseFrame() should return error for empty input")
	}
}

func TestParseFrameInvalidStart(t *testing.T) {
	_, err := ParseFrame([]byte{0x00})
	if err == nil {
		t.Error("ParseFrame() should return error for invalid start byte")
	}
}
