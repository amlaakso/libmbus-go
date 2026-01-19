// Package protocol handles M-bus frame parsing and telegram decoding.
package protocol

import (
	"errors"
	"fmt"
)

// Frame start/stop bytes
const (
	StartByteLong  byte = 0x68
	StartByteShort byte = 0x10
	StopByte       byte = 0x16
	AckByte        byte = 0xE5
)

// FrameType identifies the M-bus frame format.
type FrameType int

const (
	FrameTypeSingleChar FrameType = iota // Single character (ACK)
	FrameTypeShort                       // Short frame (5 bytes)
	FrameTypeLong                        // Long frame (variable)
)

// Frame represents a parsed M-bus frame.
type Frame struct {
	Type    FrameType
	Control byte   // C field
	Address byte   // A field
	CI      byte   // Control Information (long frames only)
	Data    []byte // User data (long frames only)
}

// Checksum calculates the M-bus checksum (sum of bytes mod 256).
func Checksum(data []byte) byte {
	var sum byte
	for _, b := range data {
		sum += b
	}
	return sum
}

var (
	ErrFrameTooShort   = errors.New("frame too short")
	ErrInvalidStart    = errors.New("invalid start byte")
	ErrLengthMismatch  = errors.New("length bytes do not match")
	ErrInvalidStop     = errors.New("invalid stop byte")
	ErrInvalidChecksum = errors.New("checksum mismatch")
)

// ParseFrame parses raw bytes into a Frame.
func ParseFrame(raw []byte) (*Frame, error) {
	if len(raw) < 1 {
		return nil, ErrFrameTooShort
	}

	switch raw[0] {
	case AckByte:
		return &Frame{Type: FrameTypeSingleChar}, nil
	case StartByteShort:
		return parseShortFrame(raw)
	case StartByteLong:
		return parseLongFrame(raw)
	default:
		return nil, ErrInvalidStart
	}
}

func parseShortFrame(raw []byte) (*Frame, error) {
	if len(raw) < 5 {
		return nil, ErrFrameTooShort
	}
	// Short frame: Start(10) C A Checksum Stop(16)
	if raw[4] != StopByte {
		return nil, ErrInvalidStop
	}
	checkData := raw[1:3]
	if Checksum(checkData) != raw[3] {
		return nil, ErrInvalidChecksum
	}
	return &Frame{
		Type:    FrameTypeShort,
		Control: raw[1],
		Address: raw[2],
	}, nil
}

func parseLongFrame(raw []byte) (*Frame, error) {
	if len(raw) < 9 {
		return nil, ErrFrameTooShort
	}
	// Long frame: Start(68) L L Start(68) C A CI [Data...] Checksum Stop(16)
	l1, l2 := raw[1], raw[2]
	if l1 != l2 {
		return nil, ErrLengthMismatch
	}
	if raw[3] != StartByteLong {
		return nil, ErrInvalidStart
	}

	length := int(l1)
	totalLen := 4 + length + 2 // header(4) + data(length) + checksum(1) + stop(1)
	if len(raw) < totalLen {
		return nil, fmt.Errorf("%w: need %d bytes, got %d", ErrFrameTooShort, totalLen, len(raw))
	}

	if raw[totalLen-1] != StopByte {
		return nil, ErrInvalidStop
	}

	checkData := raw[4 : 4+length]
	if Checksum(checkData) != raw[4+length] {
		return nil, ErrInvalidChecksum
	}

	frame := &Frame{
		Type:    FrameTypeLong,
		Control: raw[4],
		Address: raw[5],
		CI:      raw[6],
	}
	if length > 3 {
		frame.Data = make([]byte, length-3)
		copy(frame.Data, raw[7:4+length])
	}
	return frame, nil
}
