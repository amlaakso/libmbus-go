// Package mbus provides M-bus (Meter-Bus) protocol parsing for Go.
package mbus

import (
	"github.com/amlaakso/libmbus-go/mbus/protocol"
	"github.com/amlaakso/libmbus-go/mbus/serial"
)

// Re-export key types
type (
	Telegram   = protocol.Telegram
	DataRecord = protocol.DataRecord
	Medium     = protocol.Medium
	Config     = serial.Config
)

// DefaultConfig is the standard M-bus serial configuration.
var DefaultConfig = serial.DefaultConfig()

// Reader reads M-bus telegrams from a serial port.
type Reader struct {
	sr *serial.Reader
}

// NewSerialReader opens a serial port and returns a Reader.
func NewSerialReader(device string, config Config) (*Reader, error) {
	port, err := serial.Open(device, config)
	if err != nil {
		return nil, err
	}
	return &Reader{
		sr: serial.NewReader(port, config),
	}, nil
}

// NewReaderFromPort creates a Reader from an existing port (for testing).
func NewReaderFromPort(port serial.Port, config Config) *Reader {
	return &Reader{
		sr: serial.NewReader(port, config),
	}
}

// ReadTelegram reads and parses a complete telegram.
func (r *Reader) ReadTelegram() (*Telegram, error) {
	frame, err := r.sr.ReadFrame()
	if err != nil {
		return nil, err
	}

	return protocol.ParseTelegram(frame)
}

// Close closes the underlying serial port.
func (r *Reader) Close() error {
	return r.sr.Close()
}
