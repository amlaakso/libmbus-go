// mbus/protocol/frame_builder.go
package protocol

// Control field values for master-to-slave communication
const (
	ControlSndNke byte = 0x40 // SND_NKE - initialization
	ControlReqUD2 byte = 0x7B // REQ_UD2 - request user data class 2 (FCB=1, FCV=1)
)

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
