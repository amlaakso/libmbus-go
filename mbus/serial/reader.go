package serial

import (
	"errors"
	"io"
	"time"

	"github.com/amlaakso/libmbus-go/mbus/protocol"
)

var (
	ErrTimeout  = errors.New("read timeout")
	ErrSyncLost = errors.New("frame synchronization lost")
)

// Port is an interface for serial port operations.
type Port interface {
	io.ReadWriteCloser
	SetReadTimeout(t time.Duration) error
}

// Reader reads and parses M-bus frames from a serial port.
type Reader struct {
	port   Port
	config Config
	buf    []byte
}

// NewReader creates a Reader from an existing port.
func NewReader(port Port, config Config) *Reader {
	return &Reader{
		port:   port,
		config: config,
		buf:    make([]byte, 256),
	}
}

// ReadFrame reads and parses a single M-bus frame.
func (r *Reader) ReadFrame() (*protocol.Frame, error) {
	// Read until we find a start byte
	start, err := r.readUntilStart()
	if err != nil {
		return nil, err
	}

	if start == protocol.AckByte {
		return &protocol.Frame{Type: protocol.FrameTypeSingleChar}, nil
	}

	// Read rest of frame based on type
	if start == protocol.StartByteLong {
		return r.readLongFrame()
	}

	return r.readShortFrame()
}

func (r *Reader) readUntilStart() (byte, error) {
	buf := make([]byte, 1)
	for {
		n, err := r.port.Read(buf)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, ErrTimeout
		}

		b := buf[0]
		if b == protocol.StartByteLong || b == protocol.StartByteShort || b == protocol.AckByte {
			return b, nil
		}
		// Discard non-start bytes
	}
}

func (r *Reader) readLongFrame() (*protocol.Frame, error) {
	// Read L, L, Start2
	header := make([]byte, 3)
	if _, err := io.ReadFull(r.port, header); err != nil {
		return nil, err
	}

	length := int(header[0])
	if header[1] != header[0] {
		return nil, ErrSyncLost
	}
	if header[2] != protocol.StartByteLong {
		return nil, ErrSyncLost
	}

	// Read C, A, CI, Data, Checksum, Stop
	frameData := make([]byte, length+2)
	if _, err := io.ReadFull(r.port, frameData); err != nil {
		return nil, err
	}

	// Reconstruct full frame for parsing
	full := make([]byte, 4+length+2)
	full[0] = protocol.StartByteLong
	full[1] = header[0]
	full[2] = header[1]
	full[3] = header[2]
	copy(full[4:], frameData)

	return protocol.ParseFrame(full)
}

func (r *Reader) readShortFrame() (*protocol.Frame, error) {
	// Read C, A, Checksum, Stop
	rest := make([]byte, 4)
	if _, err := io.ReadFull(r.port, rest); err != nil {
		return nil, err
	}

	full := make([]byte, 5)
	full[0] = protocol.StartByteShort
	copy(full[1:], rest)

	return protocol.ParseFrame(full)
}

// WriteFrame writes a raw frame to the serial port.
func (r *Reader) WriteFrame(frame []byte) error {
	_, err := r.port.Write(frame)
	return err
}

// Close closes the underlying port.
func (r *Reader) Close() error {
	return r.port.Close()
}
