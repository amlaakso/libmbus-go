// mbus/protocol/frame_builder.go
package protocol

import (
	"encoding/hex"
	"errors"
)

// Control field values for master-to-slave communication
const (
	ControlSndNke byte = 0x40 // SND_NKE - initialization
	ControlReqUD2 byte = 0x7B // REQ_UD2 - request user data class 2 (FCB=1, FCV=1)
)

// Control and CI values for secondary addressing
const (
	ControlSndUD        byte = 0x53 // SND_UD - send user data
	CISelectSecondary   byte = 0x52 // CI for secondary address selection
	AddressNetworkLayer byte = 0xFD // Network layer address
)

var ErrInvalidSecondaryAddress = errors.New("invalid secondary address: must be 16 hex characters")

// BuildShortFrame builds a short frame (5 bytes).
// Used for SND_NKE and REQ_UD2 commands.
func BuildShortFrame(control, address byte) []byte {
	frame := make([]byte, 5)
	frame[0] = StartByteShort
	frame[1] = control
	frame[2] = address
	frame[3] = Checksum(frame[1:3])
	frame[4] = StopByte
	return frame
}

// BuildSelectSecondaryFrame builds a long frame to select a device by secondary address.
// The secondaryAddr must be exactly 16 hex characters (8 bytes).
func BuildSelectSecondaryFrame(secondaryAddr string) ([]byte, error) {
	if len(secondaryAddr) != 16 {
		return nil, ErrInvalidSecondaryAddress
	}

	addrBytes, err := hex.DecodeString(secondaryAddr)
	if err != nil {
		return nil, ErrInvalidSecondaryAddress
	}

	// Long frame: 68 L L 68 C A CI [Data] Checksum 16
	dataLen := 3 + len(addrBytes) // C + A + CI + secondary address
	frame := make([]byte, 4+dataLen+2)

	frame[0] = StartByteLong
	frame[1] = byte(dataLen)
	frame[2] = byte(dataLen)
	frame[3] = StartByteLong
	frame[4] = ControlSndUD
	frame[5] = AddressNetworkLayer
	frame[6] = CISelectSecondary
	copy(frame[7:], addrBytes)
	frame[4+dataLen] = Checksum(frame[4 : 4+dataLen])
	frame[4+dataLen+1] = StopByte

	return frame, nil
}
