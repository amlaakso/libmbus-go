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
