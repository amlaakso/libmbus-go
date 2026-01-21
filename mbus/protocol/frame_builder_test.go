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
