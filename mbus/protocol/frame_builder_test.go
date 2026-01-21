// mbus/protocol/frame_builder_test.go
package protocol

import "testing"

func TestBuildShortFrame(t *testing.T) {
	// SND_NKE to address 5
	frame := BuildShortFrame(ControlSndNke, 5)

	// Short frame: Start(10) C A Checksum Stop(16)
	expected := []byte{0x10, 0x40, 0x05, 0x45, 0x16}
	if len(frame) != len(expected) {
		t.Fatalf("len = %d, want %d", len(frame), len(expected))
	}
	for i, b := range expected {
		if frame[i] != b {
			t.Errorf("frame[%d] = %#x, want %#x", i, frame[i], b)
		}
	}
}

func TestBuildShortFrameReqUD2(t *testing.T) {
	// REQ_UD2 to address 10
	frame := BuildShortFrame(ControlReqUD2, 10)

	// Control: 0x7B (REQ_UD2 with FCB=1, FCV=1)
	expected := []byte{0x10, 0x7B, 0x0A, 0x85, 0x16}
	if len(frame) != len(expected) {
		t.Fatalf("len = %d, want %d", len(frame), len(expected))
	}
	for i, b := range expected {
		if frame[i] != b {
			t.Errorf("frame[%d] = %#x, want %#x", i, frame[i], b)
		}
	}
}

func TestBuildSelectSecondaryFrame(t *testing.T) {
	// Secondary address: 12345678 (ID) + ACM (manufacturer) + 01 (version) + 07 (water)
	// Encoded as: ID(4) + Manuf(2) + Ver(1) + Medium(1) = 8 bytes
	frame, err := BuildSelectSecondaryFrame("7856341201AC0107")
	if err != nil {
		t.Fatalf("BuildSelectSecondaryFrame error: %v", err)
	}

	// Long frame: 68 L L 68 C A CI [Data] Checksum 16
	// C=0x53 (SND_UD), A=0xFD (network layer), CI=0x52 (select)
	// L = 3 (C+A+CI) + 8 (secondary addr) = 11
	if frame[0] != 0x68 {
		t.Errorf("start1 = %#x, want 0x68", frame[0])
	}
	if frame[1] != 11 {
		t.Errorf("length = %d, want 11", frame[1])
	}
	if frame[4] != 0x53 {
		t.Errorf("control = %#x, want 0x53", frame[4])
	}
	if frame[5] != 0xFD {
		t.Errorf("address = %#x, want 0xFD", frame[5])
	}
	if frame[6] != 0x52 {
		t.Errorf("CI = %#x, want 0x52", frame[6])
	}
}

func TestBuildSelectSecondaryFrameInvalidLength(t *testing.T) {
	_, err := BuildSelectSecondaryFrame("123456")
	if err == nil {
		t.Error("expected error for invalid length")
	}
}

func TestBuildSelectSecondaryFrameInvalidHex(t *testing.T) {
	_, err := BuildSelectSecondaryFrame("123456789ABCDEFG")
	if err == nil {
		t.Error("expected error for invalid hex")
	}
}
