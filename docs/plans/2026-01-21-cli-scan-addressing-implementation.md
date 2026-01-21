# CLI Scan and Addressing Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add scanning and addressed reading to the mbusread CLI with subcommand structure.

**Architecture:** Build bottom-up: frame building → serial write → mbus API → CLI restructure. Each layer is testable independently.

**Tech Stack:** Go, go.bug.st/serial, standard flag package for CLI.

---

## Task 1: Add Frame Building Functions

**Files:**
- Create: `mbus/protocol/frame_builder.go`
- Create: `mbus/protocol/frame_builder_test.go`

**Step 1: Write test for BuildShortFrame**

```go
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/protocol -run TestBuildShortFrame -v`
Expected: FAIL - undefined: BuildShortFrame, ControlSndNke

**Step 3: Write minimal implementation**

```go
// mbus/protocol/frame_builder.go
package protocol

// Control field values for master-to-slave communication
const (
	ControlSndNke  byte = 0x40 // SND_NKE - initialization
	ControlReqUD2  byte = 0x7B // REQ_UD2 - request user data class 2 (FCB=1, FCV=1)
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
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/protocol -run TestBuildShortFrame -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/protocol/frame_builder.go mbus/protocol/frame_builder_test.go
git commit -m "feat(protocol): add short frame builder"
```

---

## Task 2: Add Secondary Address Frame Builder

**Files:**
- Modify: `mbus/protocol/frame_builder.go`
- Modify: `mbus/protocol/frame_builder_test.go`

**Step 1: Write test for BuildSelectSecondaryFrame**

Add to `mbus/protocol/frame_builder_test.go`:

```go
func TestBuildSelectSecondaryFrame(t *testing.T) {
	// Secondary address: 12345678 (ID) + ACM (manufacturer) + 01 (version) + 07 (water)
	// Encoded as: ID(4) + Manuf(2) + Ver(1) + Medium(1) = 8 bytes
	frame, err := BuildSelectSecondaryFrame("7856341201AC0107")
	if err != nil {
		t.Fatalf("BuildSelectSecondaryFrame error: %v", err)
	}

	// Long frame: 68 L L 68 C A CI [Data] Checksum 16
	// C=0x53 (SND_UD), A=0xFD (network layer), CI=0x52 (select)
	// L = 3 (C+A+CI) + 8 (secondary addr) = 11
	if frame[0] != 0x68 {
		t.Errorf("start1 = %#x, want 0x68", frame[0])
	}
	if frame[1] != 11 {
		t.Errorf("length = %d, want 11", frame[1])
	}
	if frame[4] != 0x53 {
		t.Errorf("control = %#x, want 0x53", frame[4])
	}
	if frame[5] != 0xFD {
		t.Errorf("address = %#x, want 0xFD", frame[5])
	}
	if frame[6] != 0x52 {
		t.Errorf("CI = %#x, want 0x52", frame[6])
	}
}

func TestBuildSelectSecondaryFrameInvalidLength(t *testing.T) {
	_, err := BuildSelectSecondaryFrame("123456")
	if err == nil {
		t.Error("expected error for invalid length")
	}
}

func TestBuildSelectSecondaryFrameInvalidHex(t *testing.T) {
	_, err := BuildSelectSecondaryFrame("123456789ABCDEFG")
	if err == nil {
		t.Error("expected error for invalid hex")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/protocol -run TestBuildSelectSecondary -v`
Expected: FAIL - undefined: BuildSelectSecondaryFrame

**Step 3: Write minimal implementation**

Add to `mbus/protocol/frame_builder.go`:

```go
import (
	"encoding/hex"
	"errors"
)

// Control and CI values for secondary addressing
const (
	ControlSndUD       byte = 0x53 // SND_UD - send user data
	CISelectSecondary  byte = 0x52 // CI for secondary address selection
	AddressNetworkLayer byte = 0xFD // Network layer address
)

var ErrInvalidSecondaryAddress = errors.New("invalid secondary address: must be 16 hex characters")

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
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/protocol -run TestBuildSelectSecondary -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/protocol/frame_builder.go mbus/protocol/frame_builder_test.go
git commit -m "feat(protocol): add secondary address frame builder"
```

---

## Task 3: Add Write Method to Serial Reader

**Files:**
- Modify: `mbus/serial/reader.go`
- Modify: `mbus/serial/reader_test.go`

**Step 1: Write test for WriteFrame**

Add to `mbus/serial/reader_test.go`:

```go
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/serial -run TestWriteFrame -v`
Expected: FAIL - reader.WriteFrame undefined

**Step 3: Write minimal implementation**

Add to `mbus/serial/reader.go`:

```go
// WriteFrame writes a raw frame to the serial port.
func (r *Reader) WriteFrame(frame []byte) error {
	_, err := r.port.Write(frame)
	return err
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/serial -run TestWriteFrame -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/serial/reader.go mbus/serial/reader_test.go
git commit -m "feat(serial): add WriteFrame method"
```

---

## Task 4: Add SendPing to mbus.Reader

**Files:**
- Modify: `mbus/mbus.go`
- Modify: `mbus/mbus_test.go`

**Step 1: Write test for SendPing**

Add to `mbus/mbus_test.go`:

```go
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
```

Also add mock helpers at top of test file if not present:

```go
import (
	"bytes"
	"testing"

	"github.com/amlaakso/libmbus-go/mbus/protocol"
	"github.com/amlaakso/libmbus-go/mbus/serial"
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

func (m *mockPort) Close() error                           { return nil }
func (m *mockPort) SetReadTimeout(d time.Duration) error   { return nil }
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus -run TestSendPing -v`
Expected: FAIL - reader.SendPing undefined

**Step 3: Write minimal implementation**

Add to `mbus/mbus.go`:

```go
import (
	"errors"

	"github.com/amlaakso/libmbus-go/mbus/protocol"
	"github.com/amlaakso/libmbus-go/mbus/serial"
)

var (
	ErrNoResponse = errors.New("no response from device")
	ErrCollision  = errors.New("collision detected (multiple devices responded)")
)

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
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus -run TestSendPing -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/mbus.go mbus/mbus_test.go
git commit -m "feat(mbus): add SendPing for device discovery"
```

---

## Task 5: Add RequestData to mbus.Reader

**Files:**
- Modify: `mbus/mbus.go`
- Modify: `mbus/mbus_test.go`

**Step 1: Write test for RequestData**

Add to `mbus/mbus_test.go`:

```go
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
		0xB6, 0x16,             // Checksum, Stop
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus -run TestRequestData -v`
Expected: FAIL - reader.RequestData undefined

**Step 3: Write minimal implementation**

Add to `mbus/mbus.go`:

```go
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
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus -run TestRequestData -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/mbus.go mbus/mbus_test.go
git commit -m "feat(mbus): add RequestData for primary address reads"
```

---

## Task 6: Add Secondary Address Methods

**Files:**
- Modify: `mbus/mbus.go`
- Modify: `mbus/mbus_test.go`

**Step 1: Write test for SelectSecondary and RequestDataSecondary**

Add to `mbus/mbus_test.go`:

```go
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
		0x08, 0xFD, 0x72,       // A=0xFD (network layer)
		0x01, 0x02, 0x03, 0x04,
		0x05, 0x06, 0x07, 0x08,
		0x09, 0x00, 0x00, 0x00,
		0x97, 0x16,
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus -run "TestSelectSecondary|TestRequestDataSecondary" -v`
Expected: FAIL - undefined methods

**Step 3: Write minimal implementation**

Add to `mbus/mbus.go`:

```go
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
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus -run "TestSelectSecondary|TestRequestDataSecondary" -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/mbus.go mbus/mbus_test.go
git commit -m "feat(mbus): add secondary address selection and read"
```

---

## Task 7: Restructure CLI with Subcommands

**Files:**
- Modify: `cmd/mbusread/main.go`

**Step 1: Rewrite main.go with subcommand structure**

```go
// cmd/mbusread/main.go
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/amlaakso/libmbus-go/mbus"
)

var (
	baudRate = flag.Int("baud", 2400, "Baud rate")
	timeout  = flag.Duration("timeout", mbus.DefaultConfig.Timeout, "Read timeout")
	jsonOut  = flag.Bool("json", false, "Output as JSON")
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: mbusread <command> [options] <device>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Commands:")
		fmt.Fprintln(os.Stderr, "  scan    Scan for devices (primary addresses 0-250)")
		fmt.Fprintln(os.Stderr, "  read    Read data from a meter")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Global options:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Run 'mbusread <command> -h' for command-specific help.")
	}

	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	cmd := flag.Arg(0)
	args := flag.Args()[1:]

	switch cmd {
	case "scan":
		cmdScan(args)
	case "read":
		cmdRead(args)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		flag.Usage()
		os.Exit(1)
	}
}
```

**Step 2: Verify build succeeds**

Run: `go build ./cmd/mbusread`
Expected: Build succeeds (commands not yet implemented, will fail at runtime)

**Step 3: Commit**

```bash
git add cmd/mbusread/main.go
git commit -m "refactor(cli): restructure with subcommand skeleton"
```

---

## Task 8: Implement Scan Command

**Files:**
- Modify: `cmd/mbusread/main.go`

**Step 1: Add scan command implementation**

Add to `cmd/mbusread/main.go`:

```go
import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/amlaakso/libmbus-go/mbus"
)

func cmdScan(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	start := fs.Int("start", 0, "Start address (0-250)")
	end := fs.Int("end", 250, "End address (0-250)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: mbusread scan [options] <device>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Scan for M-Bus devices on primary addresses.")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Options:")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}

	device := fs.Arg(0)

	config := mbus.DefaultConfig
	config.BaudRate = *baudRate
	config.Timeout = *timeout

	reader, err := mbus.NewSerialReader(device, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", device, err)
		os.Exit(1)
	}
	defer reader.Close()

	type ScanResult struct {
		Address int    `json:"address"`
		Status  string `json:"status"`
	}
	type ScanOutput struct {
		Device  string       `json:"device"`
		Range   struct {
			Start int `json:"start"`
			End   int `json:"end"`
		} `json:"range"`
		Results []ScanResult `json:"results"`
		Summary struct {
			Found      int `json:"found"`
			Collisions int `json:"collisions"`
		} `json:"summary"`
	}

	output := ScanOutput{Device: device}
	output.Range.Start = *start
	output.Range.End = *end

	if !*jsonOut {
		fmt.Fprintf(os.Stderr, "Scanning %s (addresses %d-%d)...\n", device, *start, *end)
	}

	for addr := *start; addr <= *end; addr++ {
		err := reader.SendPing(byte(addr))
		if err == nil {
			output.Results = append(output.Results, ScanResult{addr, "found"})
			output.Summary.Found++
			if !*jsonOut {
				fmt.Printf("Found device at address %d\n", addr)
			}
		} else if err == mbus.ErrCollision {
			output.Results = append(output.Results, ScanResult{addr, "collision"})
			output.Summary.Collisions++
			if !*jsonOut {
				fmt.Printf("Collision at address %d\n", addr)
			}
		}
		// ErrNoResponse: no device, continue silently
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(output)
	} else {
		fmt.Fprintf(os.Stderr, "Scan complete: %d devices found, %d collisions\n",
			output.Summary.Found, output.Summary.Collisions)
	}
}
```

**Step 2: Verify build succeeds**

Run: `go build ./cmd/mbusread`
Expected: Build succeeds

**Step 3: Commit**

```bash
git add cmd/mbusread/main.go
git commit -m "feat(cli): implement scan command"
```

---

## Task 9: Implement Read Command

**Files:**
- Modify: `cmd/mbusread/main.go`

**Step 1: Add read command implementation**

Add to `cmd/mbusread/main.go`:

```go
func cmdRead(args []string) {
	fs := flag.NewFlagSet("read", flag.ExitOnError)
	addr := fs.Int("addr", -1, "Primary address (0-250)")
	secondary := fs.String("secondary", "", "Secondary address (16 hex chars)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: mbusread read [options] <device>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Read data from an M-Bus meter.")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Options:")
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "If neither -addr nor -secondary is specified, performs passive read.")
	}
	fs.Parse(args)

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}

	device := fs.Arg(0)

	config := mbus.DefaultConfig
	config.BaudRate = *baudRate
	config.Timeout = *timeout

	reader, err := mbus.NewSerialReader(device, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", device, err)
		os.Exit(1)
	}
	defer reader.Close()

	var telegram *mbus.Telegram

	switch {
	case *secondary != "":
		// Secondary address read
		if !*jsonOut {
			fmt.Fprintf(os.Stderr, "Selecting secondary address %s...\n", *secondary)
		}
		if err := reader.SelectSecondary(*secondary); err != nil {
			fmt.Fprintf(os.Stderr, "Error selecting device: %v\n", err)
			os.Exit(1)
		}
		telegram, err = reader.RequestDataSecondary()

	case *addr >= 0:
		// Primary address read
		if !*jsonOut {
			fmt.Fprintf(os.Stderr, "Reading from address %d...\n", *addr)
		}
		telegram, err = reader.RequestData(byte(*addr))

	default:
		// Passive read (original behavior)
		if !*jsonOut {
			fmt.Fprintf(os.Stderr, "Reading from %s at %d baud...\n", device, config.BaudRate)
		}
		telegram, err = reader.ReadTelegram()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading telegram: %v\n", err)
		os.Exit(1)
	}

	printTelegram(telegram)
}

func printTelegram(telegram *mbus.Telegram) {
	if *jsonOut {
		data, err := telegram.JSONIndent()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
	} else {
		fmt.Printf("Address:      %d\n", telegram.Address)
		fmt.Printf("Manufacturer: %s\n", telegram.Manufacturer)
		fmt.Printf("Device ID:    %d\n", telegram.DeviceID)
		fmt.Printf("Medium:       %s\n", telegram.Medium)
		fmt.Printf("Version:      %d\n", telegram.Version)
		fmt.Printf("Status:       %#x\n", telegram.Status)
		fmt.Printf("\nData Records:\n")
		for i, rec := range telegram.DataRecords {
			fmt.Printf("  %d. %s: %v %s (%s)\n", i+1, rec.Description, rec.Value, rec.Unit, rec.Function)
		}
	}
}
```

**Step 2: Verify build succeeds**

Run: `go build ./cmd/mbusread`
Expected: Build succeeds

**Step 3: Commit**

```bash
git add cmd/mbusread/main.go
git commit -m "feat(cli): implement read command with address options"
```

---

## Task 10: Run All Tests and Final Verification

**Step 1: Run all tests**

Run: `go test ./... -v`
Expected: All tests pass

**Step 2: Build and verify CLI help**

Run: `go build ./cmd/mbusread && ./mbusread -h`
Expected: Shows usage with scan and read commands

Run: `./mbusread scan -h`
Expected: Shows scan options

Run: `./mbusread read -h`
Expected: Shows read options

**Step 3: Final commit if any cleanup needed**

If tests pass and help looks good, no additional commit needed.

---

## Task 11: Update README

**Files:**
- Modify: `README.md`

**Step 1: Update CLI documentation in README**

Update the CLI Tool section:

```markdown
## CLI Tool

```bash
go install github.com/amlaakso/libmbus-go/cmd/mbusread@latest
```

### Scan for devices

```bash
mbusread scan /dev/ttyUSB0
mbusread scan -start 1 -end 50 /dev/ttyUSB0
mbusread scan -json /dev/ttyUSB0
```

### Read from a meter

```bash
# Passive read (wait for data)
mbusread read /dev/ttyUSB0

# Read by primary address
mbusread read -addr 5 /dev/ttyUSB0

# Read by secondary address
mbusread read -secondary 007251601AC48411 /dev/ttyUSB0

# JSON output
mbusread read -addr 5 -json /dev/ttyUSB0
```

### Global options

- `-baud`: Baud rate (default 2400)
- `-timeout`: Read timeout (default 3s)
- `-json`: Output as JSON
```

**Step 2: Commit**

```bash
git add README.md
git commit -m "docs: update README with new CLI commands"
```

---

## Summary

| Task | Description | Files |
|------|-------------|-------|
| 1 | Short frame builder | protocol/frame_builder.go |
| 2 | Secondary frame builder | protocol/frame_builder.go |
| 3 | Serial WriteFrame | serial/reader.go |
| 4 | SendPing | mbus/mbus.go |
| 5 | RequestData | mbus/mbus.go |
| 6 | Secondary methods | mbus/mbus.go |
| 7 | CLI subcommand skeleton | cmd/mbusread/main.go |
| 8 | Scan command | cmd/mbusread/main.go |
| 9 | Read command | cmd/mbusread/main.go |
| 10 | Final verification | - |
| 11 | README update | README.md |
