// Package protocol handles M-bus frame parsing and telegram decoding.
package protocol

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
