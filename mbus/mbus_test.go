package mbus

import (
	"bytes"
	"testing"
	"time"

	"github.com/amlaakso/libmbus-go/mbus/protocol"
)

type mockPort struct {
	readData []byte
	readPos  int
	written  *[]byte
}

func (m *mockPort) Read(p []byte) (int, error) {
	if m.readPos >= len(m.readData) {
		return 0, nil // Simulate timeout
	}
	n := copy(p, m.readData[m.readPos:])
	m.readPos += n
	return n, nil
}

func (m *mockPort) Write(p []byte) (int, error) {
	*m.written = append(*m.written, p...)
	return len(p), nil
}

func (m *mockPort) Close() error                         { return nil }
func (m *mockPort) SetReadTimeout(t time.Duration) error { return nil }

// mockPortFromReader wraps bytes.Reader for backward compatibility with existing tests
type mockPortFromReader struct {
	*bytes.Reader
}

func (m *mockPortFromReader) Write(p []byte) (int, error)          { return len(p), nil }
func (m *mockPortFromReader) Close() error                         { return nil }
func (m *mockPortFromReader) SetReadTimeout(t time.Duration) error { return nil }

func TestReaderReadTelegram(t *testing.T) {
	// Complete frame with RSP_UD telegram
	// Using manufacturer ACW encoded as 0x77, 0x04
	// L = 21 bytes (C, A, CI + 18 data bytes)
	data := []byte{
		0x68, 0x15, 0x15, 0x68, // Long frame header (L=21)
		0x08, 0x01, 0x72, // C, A, CI (3 bytes)
		0x78, 0x56, 0x34, 0x12, // Device ID (4 bytes)
		0x77, 0x04, // Manufacturer ACW (2 bytes)
		0x01,       // Version (1 byte)
		0x07,       // Medium Water (1 byte)
		0x05,       // Access number (1 byte)
		0x00,       // Status (1 byte)
		0x00, 0x00, // Signature (2 bytes)
		0x04, 0x13, 0x52, 0x03, 0x00, 0x00, // Data record (6 bytes)
	}
	// Calculate and append checksum
	checkData := data[4:len(data)]
	var sum byte
	for _, b := range checkData {
		sum += b
	}
	data = append(data, sum, 0x16)

	port := &mockPortFromReader{bytes.NewReader(data)}
	reader := NewReaderFromPort(port, DefaultConfig)

	tel, err := reader.ReadTelegram()
	if err != nil {
		t.Fatalf("ReadTelegram() error = %v", err)
	}

	if tel.Manufacturer != "ACW" {
		t.Errorf("Manufacturer = %q, want ACW", tel.Manufacturer)
	}
	if tel.DeviceID != 0x12345678 {
		t.Errorf("DeviceID = %#x, want 0x12345678", tel.DeviceID)
	}
	if tel.Medium.String() != "Water" {
		t.Errorf("Medium = %q, want Water", tel.Medium.String())
	}
}

func TestTelegramJSON(t *testing.T) {
	// Same test data with ACW manufacturer bytes (L=21)
	data := []byte{
		0x68, 0x15, 0x15, 0x68,
		0x08, 0x01, 0x72,
		0x78, 0x56, 0x34, 0x12,
		0x77, 0x04, // ACW
		0x01,
		0x07,
		0x05,
		0x00,
		0x00, 0x00,
		0x04, 0x13, 0x52, 0x03, 0x00, 0x00,
	}
	checkData := data[4:]
	var sum byte
	for _, b := range checkData {
		sum += b
	}
	data = append(data, sum, 0x16)

	port := &mockPortFromReader{bytes.NewReader(data)}
	reader := NewReaderFromPort(port, DefaultConfig)

	tel, err := reader.ReadTelegram()
	if err != nil {
		t.Fatalf("ReadTelegram() error = %v", err)
	}

	jsonBytes, err := tel.JSON()
	if err != nil {
		t.Fatalf("JSON() error = %v", err)
	}

	json := string(jsonBytes)
	if !bytes.Contains(jsonBytes, []byte(`"manufacturer":"ACW"`)) {
		t.Errorf("JSON missing manufacturer: %s", json)
	}
	if !bytes.Contains(jsonBytes, []byte(`"medium":"Water"`)) {
		t.Errorf("JSON missing medium: %s", json)
	}
}

func TestSendPing(t *testing.T) {
	var written []byte
	port := &mockPort{
		readData: []byte{protocol.AckByte}, // Device responds with ACK
		written:  &written,
	}
	reader := NewReaderFromPort(port, DefaultConfig)

	err := reader.SendPing(5)
	if err != nil {
		t.Fatalf("SendPing error: %v", err)
	}

	// Verify SND_NKE frame was sent
	expected := []byte{0x10, 0x40, 0x05, 0x45, 0x16}
	if !bytes.Equal(written, expected) {
		t.Errorf("written = %x, want %x", written, expected)
	}
}

func TestSendPingTimeout(t *testing.T) {
	port := &mockPort{
		readData: []byte{}, // No response
		written:  new([]byte),
	}
	reader := NewReaderFromPort(port, DefaultConfig)

	err := reader.SendPing(5)
	if err == nil {
		t.Error("expected timeout error")
	}
}

func TestRequestData(t *testing.T) {
	// Valid RSP_UD long frame response
	response := []byte{
		0x68, 0x0F, 0x0F, 0x68, // Long frame header
		0x08, 0x05, 0x72,       // C=0x08, A=5, CI=0x72 (RSP_UD)
		0x01, 0x02, 0x03, 0x04, // Device ID
		0x05, 0x06,             // Manufacturer
		0x07,                   // Version
		0x08,                   // Medium
		0x09,                   // Access number
		0x00,                   // Status
		0x00, 0x00,             // Signature
		0xAC, 0x16,             // Checksum, Stop
	}

	var written []byte
	port := &mockPort{
		readData: response,
		written:  &written,
	}
	reader := NewReaderFromPort(port, DefaultConfig)

	telegram, err := reader.RequestData(5)
	if err != nil {
		t.Fatalf("RequestData error: %v", err)
	}

	if telegram.Address != 5 {
		t.Errorf("Address = %d, want 5", telegram.Address)
	}

	// Verify REQ_UD2 frame was sent
	if written[1] != protocol.ControlReqUD2 {
		t.Errorf("control = %#x, want %#x", written[1], protocol.ControlReqUD2)
	}
}

func TestSelectSecondary(t *testing.T) {
	var written []byte
	port := &mockPort{
		readData: []byte{protocol.AckByte}, // ACK response
		written:  &written,
	}
	reader := NewReaderFromPort(port, DefaultConfig)

	err := reader.SelectSecondary("7856341201AC0107")
	if err != nil {
		t.Fatalf("SelectSecondary error: %v", err)
	}

	// Verify long frame was sent with correct CI
	if written[0] != 0x68 {
		t.Errorf("start = %#x, want 0x68", written[0])
	}
	if written[6] != protocol.CISelectSecondary {
		t.Errorf("CI = %#x, want %#x", written[6], protocol.CISelectSecondary)
	}
}

func TestRequestDataSecondary(t *testing.T) {
	// Valid RSP_UD response
	response := []byte{
		0x68, 0x0F, 0x0F, 0x68,
		0x08, 0xFD, 0x72, // A=0xFD (network layer)
		0x01, 0x02, 0x03, 0x04,
		0x05, 0x06, 0x07, 0x08,
		0x09, 0x00, 0x00, 0x00,
		0xA4, 0x16, // Checksum, Stop
	}

	var written []byte
	port := &mockPort{
		readData: response,
		written:  &written,
	}
	reader := NewReaderFromPort(port, DefaultConfig)

	telegram, err := reader.RequestDataSecondary()
	if err != nil {
		t.Fatalf("RequestDataSecondary error: %v", err)
	}

	if telegram == nil {
		t.Fatal("telegram is nil")
	}

	// Verify REQ_UD2 was sent to network layer address
	if written[2] != protocol.AddressNetworkLayer {
		t.Errorf("address = %#x, want %#x", written[2], protocol.AddressNetworkLayer)
	}
}
