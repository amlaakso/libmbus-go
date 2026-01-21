package serial

import (
	"bytes"
	"testing"
	"time"

	"github.com/amlaakso/libmbus-go/mbus/protocol"
)

type mockPort struct {
	*bytes.Reader
}

func (m *mockPort) Write(p []byte) (int, error)            { return len(p), nil }
func (m *mockPort) Close() error                           { return nil }
func (m *mockPort) SetReadTimeout(t time.Duration) error   { return nil }

func TestReadFrameLong(t *testing.T) {
	// Valid long frame
	data := []byte{0x68, 0x0B, 0x0B, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x9F, 0x16}
	port := &mockPort{bytes.NewReader(data)}
	reader := NewReader(port, DefaultConfig())

	frame, err := reader.ReadFrame()
	if err != nil {
		t.Fatalf("ReadFrame() error = %v", err)
	}

	if frame.Type != protocol.FrameTypeLong {
		t.Errorf("Type = %v, want FrameTypeLong", frame.Type)
	}
	if frame.Address != 0x01 {
		t.Errorf("Address = %#x, want 0x01", frame.Address)
	}
}

func TestReadFrameWithGarbage(t *testing.T) {
	// Garbage bytes before valid frame
	data := append([]byte{0xFF, 0x00, 0x55}, []byte{0x68, 0x0B, 0x0B, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x9F, 0x16}...)
	port := &mockPort{bytes.NewReader(data)}
	reader := NewReader(port, DefaultConfig())

	frame, err := reader.ReadFrame()
	if err != nil {
		t.Fatalf("ReadFrame() error = %v", err)
	}

	if frame.Type != protocol.FrameTypeLong {
		t.Errorf("Type = %v, want FrameTypeLong", frame.Type)
	}
}

func TestReadFrameACK(t *testing.T) {
	data := []byte{0xE5}
	port := &mockPort{bytes.NewReader(data)}
	reader := NewReader(port, DefaultConfig())

	frame, err := reader.ReadFrame()
	if err != nil {
		t.Fatalf("ReadFrame() error = %v", err)
	}

	if frame.Type != protocol.FrameTypeSingleChar {
		t.Errorf("Type = %v, want FrameTypeSingleChar", frame.Type)
	}
}

func TestWriteFrame(t *testing.T) {
	var written []byte
	port := &mockWritePort{
		Reader:  bytes.NewReader([]byte{protocol.AckByte}),
		written: &written,
	}
	reader := NewReader(port, DefaultConfig())

	frame := []byte{0x10, 0x40, 0x05, 0x45, 0x16}
	err := reader.WriteFrame(frame)
	if err != nil {
		t.Fatalf("WriteFrame error: %v", err)
	}

	if !bytes.Equal(written, frame) {
		t.Errorf("written = %v, want %v", written, frame)
	}
}

type mockWritePort struct {
	*bytes.Reader
	written *[]byte
}

func (m *mockWritePort) Write(p []byte) (int, error) {
	*m.written = append(*m.written, p...)
	return len(p), nil
}
func (m *mockWritePort) Close() error                         { return nil }
func (m *mockWritePort) SetReadTimeout(t time.Duration) error { return nil }
