// Package mbus provides M-bus (Meter-Bus) protocol parsing for Go.
package mbus

import (
	"errors"

	"github.com/amlaakso/libmbus-go/mbus/protocol"
	"github.com/amlaakso/libmbus-go/mbus/serial"
)

var (
	ErrNoResponse = errors.New("no response from device")
	ErrCollision  = errors.New("collision detected (multiple devices responded)")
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

// SendPing sends SND_NKE to an address and waits for ACK.
// Returns nil if device responds, ErrNoResponse if no response.
func (r *Reader) SendPing(address byte) error {
	frame := protocol.BuildShortFrame(protocol.ControlSndNke, address)
	if err := r.sr.WriteFrame(frame); err != nil {
		return err
	}

	resp, err := r.sr.ReadFrame()
	if err != nil {
		return ErrNoResponse
	}

	if resp.Type != protocol.FrameTypeSingleChar {
		return ErrCollision
	}

	return nil
}

// RequestData sends REQ_UD2 to request data from a primary address.
func (r *Reader) RequestData(address byte) (*Telegram, error) {
	frame := protocol.BuildShortFrame(protocol.ControlReqUD2, address)
	if err := r.sr.WriteFrame(frame); err != nil {
		return nil, err
	}

	respFrame, err := r.sr.ReadFrame()
	if err != nil {
		return nil, err
	}

	return protocol.ParseTelegram(respFrame)
}

// SelectSecondary sends a SELECT command with the secondary address.
// After selection, the device responds on the network layer address (0xFD).
func (r *Reader) SelectSecondary(secondaryAddr string) error {
	frame, err := protocol.BuildSelectSecondaryFrame(secondaryAddr)
	if err != nil {
		return err
	}

	if err := r.sr.WriteFrame(frame); err != nil {
		return err
	}

	resp, err := r.sr.ReadFrame()
	if err != nil {
		return ErrNoResponse
	}

	if resp.Type != protocol.FrameTypeSingleChar {
		return ErrCollision
	}

	return nil
}

// RequestDataSecondary requests data from a previously selected device.
// Must be called after SelectSecondary.
func (r *Reader) RequestDataSecondary() (*Telegram, error) {
	return r.RequestData(protocol.AddressNetworkLayer)
}
