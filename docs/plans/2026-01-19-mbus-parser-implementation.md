# M-bus Parser Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a pure Go library for reading and parsing M-bus meter data from serial ports.

**Architecture:** Three-layer design: `serial` (communication), `protocol` (frame parsing), `data` (record interpretation). Public API wraps all layers into simple `Reader` that yields parsed `Telegram` structs with JSON support.

**Tech Stack:** Go 1.21+, `go.bug.st/serial` for serial ports, standard library for everything else.

---

## Task 1: Project Setup

**Files:**
- Create: `go.mod`
- Create: `mbus/mbus.go`

**Step 1: Initialize Go module**

Run:
```bash
go mod init github.com/antti/libmbus-go
```
Expected: Creates go.mod file

**Step 2: Create placeholder main package**

Create `mbus/mbus.go`:
```go
// Package mbus provides M-bus (Meter-Bus) protocol parsing for Go.
package mbus
```

**Step 3: Verify module builds**

Run: `go build ./...`
Expected: No output (success)

**Step 4: Commit**

```bash
git add go.mod mbus/
git commit -m "feat: initialize Go module and mbus package"
```

---

## Task 2: Frame Types

**Files:**
- Create: `mbus/protocol/frame.go`
- Create: `mbus/protocol/frame_test.go`

**Step 1: Write failing test for frame type constants**

Create `mbus/protocol/frame_test.go`:
```go
package protocol

import "testing"

func TestFrameTypeConstants(t *testing.T) {
	if FrameTypeSingleChar != 0 {
		t.Error("FrameTypeSingleChar should be 0")
	}
	if FrameTypeShort != 1 {
		t.Error("FrameTypeShort should be 1")
	}
	if FrameTypeLong != 2 {
		t.Error("FrameTypeLong should be 2")
	}
}

func TestFrameStartStopBytes(t *testing.T) {
	if StartByteLong != 0x68 {
		t.Errorf("StartByteLong = %#x, want 0x68", StartByteLong)
	}
	if StopByte != 0x16 {
		t.Errorf("StopByte = %#x, want 0x16", StopByte)
	}
	if AckByte != 0xE5 {
		t.Errorf("AckByte = %#x, want 0xE5", AckByte)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/protocol/... -v`
Expected: FAIL - package doesn't exist

**Step 3: Write implementation**

Create `mbus/protocol/frame.go`:
```go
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
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/protocol/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/protocol/
git commit -m "feat(protocol): add frame types and constants"
```

---

## Task 3: Checksum Calculation

**Files:**
- Modify: `mbus/protocol/frame.go`
- Modify: `mbus/protocol/frame_test.go`

**Step 1: Write failing test for checksum**

Add to `mbus/protocol/frame_test.go`:
```go
func TestChecksum(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want byte
	}{
		{"empty", []byte{}, 0x00},
		{"single", []byte{0x10}, 0x10},
		{"overflow", []byte{0xFF, 0x02}, 0x01}, // 0x101 & 0xFF = 0x01
		{"typical", []byte{0x08, 0x01, 0x72}, 0x7B},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Checksum(tt.data)
			if got != tt.want {
				t.Errorf("Checksum(%v) = %#x, want %#x", tt.data, got, tt.want)
			}
		})
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/protocol/... -v -run TestChecksum`
Expected: FAIL - Checksum not defined

**Step 3: Write implementation**

Add to `mbus/protocol/frame.go`:
```go
// Checksum calculates the M-bus checksum (sum of bytes mod 256).
func Checksum(data []byte) byte {
	var sum byte
	for _, b := range data {
		sum += b
	}
	return sum
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/protocol/... -v -run TestChecksum`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/protocol/
git commit -m "feat(protocol): add checksum calculation"
```

---

## Task 4: Parse Long Frame

**Files:**
- Modify: `mbus/protocol/frame.go`
- Modify: `mbus/protocol/frame_test.go`
- Create: `testdata/` with sample frames

**Step 1: Create test data**

Create `testdata/frame_long_simple.hex`:
```
68 0B 0B 68 08 01 72 01 02 03 04 05 06 07 08 8B 16
```

**Step 2: Write failing test for long frame parsing**

Add to `mbus/protocol/frame_test.go`:
```go
func TestParseLongFrame(t *testing.T) {
	// Simple long frame: Start(68) Len(0B) Len(0B) Start(68) C(08) A(01) CI(72) Data(8 bytes) Checksum Stop(16)
	raw := []byte{0x68, 0x0B, 0x0B, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x8B, 0x16}

	frame, err := ParseFrame(raw)
	if err != nil {
		t.Fatalf("ParseFrame() error = %v", err)
	}

	if frame.Type != FrameTypeLong {
		t.Errorf("Type = %v, want FrameTypeLong", frame.Type)
	}
	if frame.Control != 0x08 {
		t.Errorf("Control = %#x, want 0x08", frame.Control)
	}
	if frame.Address != 0x01 {
		t.Errorf("Address = %#x, want 0x01", frame.Address)
	}
	if frame.CI != 0x72 {
		t.Errorf("CI = %#x, want 0x72", frame.CI)
	}
	if len(frame.Data) != 8 {
		t.Errorf("len(Data) = %d, want 8", len(frame.Data))
	}
}

func TestParseLongFrameInvalidChecksum(t *testing.T) {
	// Same frame but wrong checksum
	raw := []byte{0x68, 0x0B, 0x0B, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0xFF, 0x16}

	_, err := ParseFrame(raw)
	if err == nil {
		t.Error("ParseFrame() should return error for invalid checksum")
	}
}

func TestParseLongFrameLengthMismatch(t *testing.T) {
	// Length bytes don't match
	raw := []byte{0x68, 0x0B, 0x0C, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x8B, 0x16}

	_, err := ParseFrame(raw)
	if err == nil {
		t.Error("ParseFrame() should return error for length mismatch")
	}
}
```

**Step 3: Run test to verify it fails**

Run: `go test ./mbus/protocol/... -v -run TestParseLongFrame`
Expected: FAIL - ParseFrame not defined

**Step 4: Write implementation**

Add to `mbus/protocol/frame.go`:
```go
import (
	"errors"
	"fmt"
)

var (
	ErrFrameTooShort    = errors.New("frame too short")
	ErrInvalidStart     = errors.New("invalid start byte")
	ErrLengthMismatch   = errors.New("length bytes do not match")
	ErrInvalidStop      = errors.New("invalid stop byte")
	ErrInvalidChecksum  = errors.New("checksum mismatch")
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
```

**Step 5: Run test to verify it passes**

Run: `go test ./mbus/protocol/... -v`
Expected: PASS

**Step 6: Commit**

```bash
git add mbus/protocol/ testdata/
git commit -m "feat(protocol): add frame parsing with checksum validation"
```

---

## Task 5: Telegram Structure

**Files:**
- Create: `mbus/protocol/telegram.go`
- Create: `mbus/protocol/telegram_test.go`

**Step 1: Write failing test for telegram fields**

Create `mbus/protocol/telegram_test.go`:
```go
package protocol

import (
	"encoding/json"
	"testing"
)

func TestTelegramJSON(t *testing.T) {
	tel := &Telegram{
		Address:      1,
		Manufacturer: "ACW",
		DeviceID:     12345678,
		Medium:       MediumWater,
		AccessNumber: 5,
		Status:       0,
	}

	data, err := json.Marshal(tel)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if decoded["manufacturer"] != "ACW" {
		t.Errorf("manufacturer = %v, want ACW", decoded["manufacturer"])
	}
	if decoded["medium"] != "Water" {
		t.Errorf("medium = %v, want Water", decoded["medium"])
	}
}

func TestMediumString(t *testing.T) {
	tests := []struct {
		m    Medium
		want string
	}{
		{MediumElectricity, "Electricity"},
		{MediumWater, "Water"},
		{MediumHeat, "Heat"},
		{MediumGas, "Gas"},
		{Medium(0xFF), "Unknown (0xff)"},
	}
	for _, tt := range tests {
		if got := tt.m.String(); got != tt.want {
			t.Errorf("Medium(%#x).String() = %q, want %q", tt.m, got, tt.want)
		}
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/protocol/... -v -run TestTelegram`
Expected: FAIL - types not defined

**Step 3: Write implementation**

Create `mbus/protocol/telegram.go`:
```go
package protocol

import "fmt"

// Medium represents the type of meter.
type Medium byte

const (
	MediumOther       Medium = 0x00
	MediumOil         Medium = 0x01
	MediumElectricity Medium = 0x02
	MediumGas         Medium = 0x03
	MediumHeat        Medium = 0x04
	MediumSteam       Medium = 0x05
	MediumHotWater    Medium = 0x06
	MediumWater       Medium = 0x07
	MediumHCA         Medium = 0x08 // Heat Cost Allocator
	MediumCooling     Medium = 0x0A
)

func (m Medium) String() string {
	switch m {
	case MediumOther:
		return "Other"
	case MediumOil:
		return "Oil"
	case MediumElectricity:
		return "Electricity"
	case MediumGas:
		return "Gas"
	case MediumHeat:
		return "Heat"
	case MediumSteam:
		return "Steam"
	case MediumHotWater:
		return "Hot Water"
	case MediumWater:
		return "Water"
	case MediumHCA:
		return "Heat Cost Allocator"
	case MediumCooling:
		return "Cooling"
	default:
		return fmt.Sprintf("Unknown (%#x)", byte(m))
	}
}

func (m Medium) MarshalJSON() ([]byte, error) {
	return []byte(`"` + m.String() + `"`), nil
}

// Telegram is a parsed M-bus telegram with structured data.
type Telegram struct {
	Address      int          `json:"address"`
	Manufacturer string       `json:"manufacturer"`
	DeviceID     uint32       `json:"device_id"`
	Medium       Medium       `json:"medium"`
	Version      byte         `json:"version"`
	AccessNumber int          `json:"access_number"`
	Status       byte         `json:"status"`
	DataRecords  []DataRecord `json:"data_records"`
}

// DataRecord holds a single parsed data value from the telegram.
type DataRecord struct {
	Function    string `json:"function"`
	StorageNum  int    `json:"storage_number,omitempty"`
	Description string `json:"description"`
	Value       any    `json:"value"`
	Unit        string `json:"unit"`
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/protocol/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/protocol/
git commit -m "feat(protocol): add Telegram and Medium types with JSON support"
```

---

## Task 6: Manufacturer Decoding

**Files:**
- Create: `mbus/protocol/manufacturer.go`
- Create: `mbus/protocol/manufacturer_test.go`

**Step 1: Write failing test for manufacturer decode**

Create `mbus/protocol/manufacturer_test.go`:
```go
package protocol

import "testing"

func TestDecodeManufacturer(t *testing.T) {
	tests := []struct {
		id1, id2 byte
		want     string
	}{
		{0x2D, 0x2C, "ACW"}, // Actaris
		{0x93, 0x44, "KAM"}, // Kamstrup
		{0xA7, 0x01, "ABB"}, // ABB
	}
	for _, tt := range tests {
		got := DecodeManufacturer(tt.id1, tt.id2)
		if got != tt.want {
			t.Errorf("DecodeManufacturer(%#x, %#x) = %q, want %q", tt.id1, tt.id2, got, tt.want)
		}
	}
}

func TestEncodeManufacturer(t *testing.T) {
	id1, id2 := EncodeManufacturer("ACW")
	if id1 != 0x2D || id2 != 0x2C {
		t.Errorf("EncodeManufacturer(ACW) = %#x %#x, want 0x2D 0x2C", id1, id2)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/protocol/... -v -run TestManufacturer`
Expected: FAIL - functions not defined

**Step 3: Write implementation**

Create `mbus/protocol/manufacturer.go`:
```go
package protocol

// DecodeManufacturer decodes a 2-byte manufacturer ID into a 3-letter code.
// The encoding uses 5 bits per character: (char - 64) for A-Z.
func DecodeManufacturer(id1, id2 byte) string {
	// 16-bit value, little-endian
	val := uint16(id2)<<8 | uint16(id1)

	c1 := byte((val>>10)&0x1F) + 64
	c2 := byte((val>>5)&0x1F) + 64
	c3 := byte(val&0x1F) + 64

	return string([]byte{c1, c2, c3})
}

// EncodeManufacturer encodes a 3-letter manufacturer code into 2 bytes.
func EncodeManufacturer(code string) (id1, id2 byte) {
	if len(code) != 3 {
		return 0, 0
	}
	c1 := uint16(code[0] - 64)
	c2 := uint16(code[1] - 64)
	c3 := uint16(code[2] - 64)

	val := (c1 << 10) | (c2 << 5) | c3
	return byte(val & 0xFF), byte(val >> 8)
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/protocol/... -v -run TestManufacturer`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/protocol/
git commit -m "feat(protocol): add manufacturer ID encoding/decoding"
```

---

## Task 7: Data Layer - DIF Parsing

**Files:**
- Create: `mbus/data/dif.go`
- Create: `mbus/data/dif_test.go`

**Step 1: Write failing test for DIF parsing**

Create `mbus/data/dif_test.go`:
```go
package data

import "testing"

func TestParseDIF(t *testing.T) {
	tests := []struct {
		name     string
		dif      byte
		wantFunc Function
		wantLen  int
		wantType DataType
	}{
		{"instantaneous 32-bit int", 0x04, Instantaneous, 4, TypeInt},
		{"maximum 16-bit int", 0x12, Maximum, 2, TypeInt},
		{"minimum 8-digit BCD", 0x2C, Minimum, 4, TypeBCD},
		{"error state", 0x37, ErrorState, 0, TypeNone},
		{"32-bit real", 0x05, Instantaneous, 4, TypeReal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := ParseDIF(tt.dif)
			if info.Function != tt.wantFunc {
				t.Errorf("Function = %v, want %v", info.Function, tt.wantFunc)
			}
			if info.DataLen != tt.wantLen {
				t.Errorf("DataLen = %d, want %d", info.DataLen, tt.wantLen)
			}
			if info.DataType != tt.wantType {
				t.Errorf("DataType = %v, want %v", info.DataType, tt.wantType)
			}
		})
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/data/... -v`
Expected: FAIL - package doesn't exist

**Step 3: Write implementation**

Create `mbus/data/dif.go`:
```go
// Package data handles M-bus data record interpretation.
package data

// Function indicates the data record function.
type Function int

const (
	Instantaneous Function = iota
	Maximum
	Minimum
	ErrorState
)

func (f Function) String() string {
	switch f {
	case Instantaneous:
		return "instantaneous"
	case Maximum:
		return "maximum"
	case Minimum:
		return "minimum"
	case ErrorState:
		return "error"
	default:
		return "unknown"
	}
}

// DataType indicates the encoding of the data value.
type DataType int

const (
	TypeNone DataType = iota
	TypeInt
	TypeBCD
	TypeReal
	TypeString
)

// DIFInfo contains parsed Data Information Field values.
type DIFInfo struct {
	Function   Function
	DataLen    int
	DataType   DataType
	StorageNum int
}

// ParseDIF parses a Data Information Field byte.
func ParseDIF(dif byte) DIFInfo {
	info := DIFInfo{
		StorageNum: int((dif >> 6) & 0x01),
	}

	// Function (bits 4-5)
	switch (dif >> 4) & 0x03 {
	case 0:
		info.Function = Instantaneous
	case 1:
		info.Function = Maximum
	case 2:
		info.Function = Minimum
	case 3:
		info.Function = ErrorState
	}

	// Data field (bits 0-3)
	dataField := dif & 0x0F
	switch dataField {
	case 0x00:
		info.DataLen = 0
		info.DataType = TypeNone
	case 0x01:
		info.DataLen = 1
		info.DataType = TypeInt
	case 0x02:
		info.DataLen = 2
		info.DataType = TypeInt
	case 0x03:
		info.DataLen = 3
		info.DataType = TypeInt
	case 0x04:
		info.DataLen = 4
		info.DataType = TypeInt
	case 0x05:
		info.DataLen = 4
		info.DataType = TypeReal
	case 0x06:
		info.DataLen = 6
		info.DataType = TypeInt
	case 0x07:
		info.DataLen = 8
		info.DataType = TypeInt
	case 0x09:
		info.DataLen = 1
		info.DataType = TypeBCD
	case 0x0A:
		info.DataLen = 2
		info.DataType = TypeBCD
	case 0x0B:
		info.DataLen = 3
		info.DataType = TypeBCD
	case 0x0C:
		info.DataLen = 4
		info.DataType = TypeBCD
	case 0x0D:
		info.DataLen = 0 // variable length
		info.DataType = TypeString
	case 0x0E:
		info.DataLen = 6
		info.DataType = TypeBCD
	case 0x0F:
		info.DataLen = 0 // special functions
		info.DataType = TypeNone
	}

	return info
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/data/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/data/
git commit -m "feat(data): add DIF parsing for data type and function"
```

---

## Task 8: Data Layer - VIF Parsing

**Files:**
- Create: `mbus/data/vif.go`
- Create: `mbus/data/vif_test.go`

**Step 1: Write failing test for VIF parsing**

Create `mbus/data/vif_test.go`:
```go
package data

import "testing"

func TestParseVIF(t *testing.T) {
	tests := []struct {
		name     string
		vif      byte
		wantDesc string
		wantUnit string
	}{
		{"energy Wh", 0x03, "Energy", "Wh"},
		{"energy kWh", 0x06, "Energy", "kWh"},
		{"volume m3", 0x13, "Volume", "m³"},
		{"volume l", 0x15, "Volume", "l"},
		{"power W", 0x2B, "Power", "W"},
		{"flow m3/h", 0x3B, "Volume Flow", "m³/h"},
		{"temp C", 0x5B, "Flow Temperature", "°C"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := ParseVIF(tt.vif)
			if info.Description != tt.wantDesc {
				t.Errorf("Description = %q, want %q", info.Description, tt.wantDesc)
			}
			if info.Unit != tt.wantUnit {
				t.Errorf("Unit = %q, want %q", info.Unit, tt.wantUnit)
			}
		})
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/data/... -v -run TestParseVIF`
Expected: FAIL - ParseVIF not defined

**Step 3: Write implementation**

Create `mbus/data/vif.go`:
```go
package data

import "math"

// VIFInfo contains parsed Value Information Field values.
type VIFInfo struct {
	Description string
	Unit        string
	Multiplier  float64
}

// ParseVIF parses a Value Information Field byte.
func ParseVIF(vif byte) VIFInfo {
	// Remove extension bit for lookup
	v := vif & 0x7F

	switch {
	// Energy Wh (0x00-0x07)
	case v >= 0x00 && v <= 0x07:
		exp := int(v & 0x07) - 3
		return VIFInfo{
			Description: "Energy",
			Unit:        energyUnit(exp),
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Energy J (0x08-0x0F)
	case v >= 0x08 && v <= 0x0F:
		exp := int(v&0x07) - 3
		return VIFInfo{
			Description: "Energy",
			Unit:        "J",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Volume m³ (0x10-0x17)
	case v >= 0x10 && v <= 0x17:
		exp := int(v&0x07) - 6
		return VIFInfo{
			Description: "Volume",
			Unit:        volumeUnit(exp),
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Mass kg (0x18-0x1F)
	case v >= 0x18 && v <= 0x1F:
		exp := int(v&0x07) - 3
		return VIFInfo{
			Description: "Mass",
			Unit:        "kg",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Power W (0x28-0x2F)
	case v >= 0x28 && v <= 0x2F:
		exp := int(v&0x07) - 3
		return VIFInfo{
			Description: "Power",
			Unit:        powerUnit(exp),
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Volume Flow m³/h (0x38-0x3F)
	case v >= 0x38 && v <= 0x3F:
		exp := int(v&0x07) - 6
		return VIFInfo{
			Description: "Volume Flow",
			Unit:        "m³/h",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Flow Temperature °C (0x58-0x5B)
	case v >= 0x58 && v <= 0x5B:
		exp := int(v&0x03) - 3
		return VIFInfo{
			Description: "Flow Temperature",
			Unit:        "°C",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Return Temperature °C (0x5C-0x5F)
	case v >= 0x5C && v <= 0x5F:
		exp := int(v&0x03) - 3
		return VIFInfo{
			Description: "Return Temperature",
			Unit:        "°C",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Temperature Difference K (0x60-0x63)
	case v >= 0x60 && v <= 0x63:
		exp := int(v&0x03) - 3
		return VIFInfo{
			Description: "Temperature Difference",
			Unit:        "K",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	default:
		return VIFInfo{
			Description: "Unknown",
			Unit:        "",
			Multiplier:  1,
		}
	}
}

func energyUnit(exp int) string {
	switch {
	case exp < 0:
		return "Wh"
	case exp < 3:
		return "Wh"
	case exp < 6:
		return "kWh"
	default:
		return "MWh"
	}
}

func volumeUnit(exp int) string {
	if exp < -3 {
		return "l"
	}
	return "m³"
}

func powerUnit(exp int) string {
	if exp < 3 {
		return "W"
	}
	return "kW"
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/data/... -v -run TestParseVIF`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/data/
git commit -m "feat(data): add VIF parsing for common units"
```

---

## Task 9: Data Layer - Value Decoding

**Files:**
- Create: `mbus/data/decode.go`
- Create: `mbus/data/decode_test.go`

**Step 1: Write failing test for value decoding**

Create `mbus/data/decode_test.go`:
```go
package data

import (
	"math"
	"testing"
)

func TestDecodeInt(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want int64
	}{
		{"8-bit", []byte{0x7F}, 127},
		{"16-bit LE", []byte{0x01, 0x02}, 0x0201},
		{"32-bit LE", []byte{0x78, 0x56, 0x34, 0x12}, 0x12345678},
		{"negative 8-bit", []byte{0xFF}, -1},
		{"negative 16-bit", []byte{0xFE, 0xFF}, -2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeInt(tt.data)
			if got != tt.want {
				t.Errorf("DecodeInt(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestDecodeBCD(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want int64
	}{
		{"2-digit", []byte{0x12}, 12},
		{"4-digit LE", []byte{0x34, 0x12}, 1234},
		{"8-digit LE", []byte{0x78, 0x56, 0x34, 0x12}, 12345678},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeBCD(tt.data)
			if got != tt.want {
				t.Errorf("DecodeBCD(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestDecodeReal(t *testing.T) {
	data := []byte{0x00, 0x00, 0x80, 0x3F} // 1.0 in IEEE 754 LE
	got := DecodeReal(data)
	if math.Abs(got-1.0) > 0.0001 {
		t.Errorf("DecodeReal() = %f, want 1.0", got)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/data/... -v -run TestDecode`
Expected: FAIL - functions not defined

**Step 3: Write implementation**

Create `mbus/data/decode.go`:
```go
package data

import (
	"encoding/binary"
	"math"
)

// DecodeInt decodes little-endian signed integer data.
func DecodeInt(data []byte) int64 {
	switch len(data) {
	case 1:
		return int64(int8(data[0]))
	case 2:
		return int64(int16(binary.LittleEndian.Uint16(data)))
	case 3:
		val := uint32(data[0]) | uint32(data[1])<<8 | uint32(data[2])<<16
		if val&0x800000 != 0 {
			val |= 0xFF000000 // sign extend
		}
		return int64(int32(val))
	case 4:
		return int64(int32(binary.LittleEndian.Uint32(data)))
	case 6:
		val := uint64(data[0]) | uint64(data[1])<<8 | uint64(data[2])<<16 |
			uint64(data[3])<<24 | uint64(data[4])<<32 | uint64(data[5])<<40
		if val&0x800000000000 != 0 {
			val |= 0xFFFF000000000000
		}
		return int64(val)
	case 8:
		return int64(binary.LittleEndian.Uint64(data))
	default:
		return 0
	}
}

// DecodeBCD decodes BCD (Binary Coded Decimal) data, little-endian.
func DecodeBCD(data []byte) int64 {
	var result int64
	var multiplier int64 = 1

	for _, b := range data {
		lo := int64(b & 0x0F)
		hi := int64((b >> 4) & 0x0F)
		result += lo * multiplier
		multiplier *= 10
		result += hi * multiplier
		multiplier *= 10
	}

	return result
}

// DecodeReal decodes a 32-bit IEEE 754 float, little-endian.
func DecodeReal(data []byte) float64 {
	if len(data) != 4 {
		return 0
	}
	bits := binary.LittleEndian.Uint32(data)
	return float64(math.Float32frombits(bits))
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/data/... -v -run TestDecode`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/data/
git commit -m "feat(data): add value decoding for int, BCD, and real types"
```

---

## Task 10: Data Layer - Record Parser

**Files:**
- Create: `mbus/data/record.go`
- Create: `mbus/data/record_test.go`

**Step 1: Write failing test for record parsing**

Create `mbus/data/record_test.go`:
```go
package data

import (
	"testing"
)

func TestParseRecord(t *testing.T) {
	// DIF=0x04 (32-bit int), VIF=0x13 (volume m³, 10^-3), Data=0x52 0x03 0x00 0x00 (850)
	data := []byte{0x04, 0x13, 0x52, 0x03, 0x00, 0x00}

	record, n, err := ParseRecord(data)
	if err != nil {
		t.Fatalf("ParseRecord() error = %v", err)
	}
	if n != 6 {
		t.Errorf("bytes consumed = %d, want 6", n)
	}
	if record.Description != "Volume" {
		t.Errorf("Description = %q, want Volume", record.Description)
	}
	if record.Unit != "m³" {
		t.Errorf("Unit = %q, want m³", record.Unit)
	}
	// 850 * 10^-3 = 0.850
	val, ok := record.Value.(float64)
	if !ok {
		t.Fatalf("Value type = %T, want float64", record.Value)
	}
	if val < 0.849 || val > 0.851 {
		t.Errorf("Value = %f, want ~0.850", val)
	}
}

func TestParseRecords(t *testing.T) {
	// Two records back to back
	data := []byte{
		0x04, 0x13, 0x52, 0x03, 0x00, 0x00, // Volume
		0x02, 0x5B, 0xE8, 0x03, // Temperature (1000 * 10^-2 = 10.0°C)
	}

	records, err := ParseRecords(data)
	if err != nil {
		t.Fatalf("ParseRecords() error = %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("len(records) = %d, want 2", len(records))
	}
	if records[0].Description != "Volume" {
		t.Errorf("records[0].Description = %q, want Volume", records[0].Description)
	}
	if records[1].Description != "Flow Temperature" {
		t.Errorf("records[1].Description = %q, want Flow Temperature", records[1].Description)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/data/... -v -run TestParse`
Expected: FAIL - functions not defined

**Step 3: Write implementation**

Create `mbus/data/record.go`:
```go
package data

import (
	"errors"

	"github.com/antti/libmbus-go/mbus/protocol"
)

var ErrInvalidRecord = errors.New("invalid data record")

// ParseRecord parses a single data record from the given bytes.
// Returns the parsed record and number of bytes consumed.
func ParseRecord(data []byte) (*protocol.DataRecord, int, error) {
	if len(data) < 2 {
		return nil, 0, ErrInvalidRecord
	}

	pos := 0

	// Parse DIF
	dif := data[pos]
	pos++
	difInfo := ParseDIF(dif)

	// Skip DIFE bytes (extension)
	for pos < len(data) && data[pos-1]&0x80 != 0 {
		pos++
	}

	// Parse VIF
	if pos >= len(data) {
		return nil, 0, ErrInvalidRecord
	}
	vif := data[pos]
	pos++
	vifInfo := ParseVIF(vif)

	// Skip VIFE bytes (extension)
	for pos < len(data) && data[pos-1]&0x80 != 0 {
		pos++
	}

	// Read data bytes
	if pos+difInfo.DataLen > len(data) {
		return nil, 0, ErrInvalidRecord
	}
	valueData := data[pos : pos+difInfo.DataLen]
	pos += difInfo.DataLen

	// Decode value
	var rawValue int64
	var floatValue float64
	var isFloat bool

	switch difInfo.DataType {
	case TypeInt:
		rawValue = DecodeInt(valueData)
	case TypeBCD:
		rawValue = DecodeBCD(valueData)
	case TypeReal:
		floatValue = DecodeReal(valueData)
		isFloat = true
	}

	// Apply multiplier
	var finalValue any
	if isFloat {
		finalValue = floatValue * vifInfo.Multiplier
	} else {
		finalValue = float64(rawValue) * vifInfo.Multiplier
	}

	record := &protocol.DataRecord{
		Function:    difInfo.Function.String(),
		StorageNum:  difInfo.StorageNum,
		Description: vifInfo.Description,
		Value:       finalValue,
		Unit:        vifInfo.Unit,
	}

	return record, pos, nil
}

// ParseRecords parses all data records from the given bytes.
func ParseRecords(data []byte) ([]protocol.DataRecord, error) {
	var records []protocol.DataRecord
	pos := 0

	for pos < len(data) {
		record, n, err := ParseRecord(data[pos:])
		if err != nil {
			return records, err
		}
		records = append(records, *record)
		pos += n
	}

	return records, nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/data/... -v -run TestParse`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/data/
git commit -m "feat(data): add data record parsing"
```

---

## Task 11: Telegram Parsing

**Files:**
- Modify: `mbus/protocol/telegram.go`
- Modify: `mbus/protocol/telegram_test.go`

**Step 1: Write failing test for telegram parsing**

Add to `mbus/protocol/telegram_test.go`:
```go
func TestParseTelegram(t *testing.T) {
	// RSP_UD frame: CI=0x72, then fixed header, then variable data
	// Fixed header: ID(4) Manuf(2) Version(1) Medium(1) AccessNo(1) Status(1) Signature(2)
	frame := &Frame{
		Type:    FrameTypeLong,
		Control: 0x08,
		Address: 0x01,
		CI:      0x72, // RSP_UD
		Data: []byte{
			0x78, 0x56, 0x34, 0x12, // ID: 12345678
			0x2D, 0x2C, // Manufacturer: ACW
			0x01,       // Version
			0x07,       // Medium: Water
			0x05,       // Access number
			0x00,       // Status
			0x00, 0x00, // Signature
			// Data record: DIF=0x04, VIF=0x13, Value=850
			0x04, 0x13, 0x52, 0x03, 0x00, 0x00,
		},
	}

	tel, err := ParseTelegram(frame)
	if err != nil {
		t.Fatalf("ParseTelegram() error = %v", err)
	}

	if tel.Address != 1 {
		t.Errorf("Address = %d, want 1", tel.Address)
	}
	if tel.DeviceID != 12345678 {
		t.Errorf("DeviceID = %d, want 12345678", tel.DeviceID)
	}
	if tel.Manufacturer != "ACW" {
		t.Errorf("Manufacturer = %q, want ACW", tel.Manufacturer)
	}
	if tel.Medium != MediumWater {
		t.Errorf("Medium = %v, want MediumWater", tel.Medium)
	}
	if len(tel.DataRecords) != 1 {
		t.Fatalf("len(DataRecords) = %d, want 1", len(tel.DataRecords))
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/protocol/... -v -run TestParseTelegram`
Expected: FAIL - ParseTelegram not defined

**Step 3: Write implementation**

Add to `mbus/protocol/telegram.go`:
```go
import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/antti/libmbus-go/mbus/data"
)

var (
	ErrNotRSPUD     = errors.New("not a RSP_UD frame")
	ErrDataTooShort = errors.New("telegram data too short")
)

// ParseTelegram parses a Frame into a Telegram.
func ParseTelegram(frame *Frame) (*Telegram, error) {
	if frame.Type != FrameTypeLong {
		return nil, ErrNotRSPUD
	}

	// CI=0x72 is RSP_UD (response with variable data)
	if frame.CI != 0x72 {
		return nil, fmt.Errorf("%w: CI=%#x", ErrNotRSPUD, frame.CI)
	}

	if len(frame.Data) < 12 {
		return nil, ErrDataTooShort
	}

	d := frame.Data

	tel := &Telegram{
		Address:      int(frame.Address),
		DeviceID:     binary.LittleEndian.Uint32(d[0:4]),
		Manufacturer: DecodeManufacturer(d[4], d[5]),
		Version:      d[6],
		Medium:       Medium(d[7]),
		AccessNumber: int(d[8]),
		Status:       d[9],
		// d[10:12] is signature, ignored
	}

	// Parse data records
	if len(d) > 12 {
		records, err := data.ParseRecords(d[12:])
		if err != nil {
			return tel, err // return partial result
		}
		tel.DataRecords = records
	}

	return tel, nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/protocol/... -v -run TestParseTelegram`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/protocol/ mbus/data/
git commit -m "feat(protocol): add telegram parsing with data record extraction"
```

---

## Task 12: Serial Layer

**Files:**
- Create: `mbus/serial/config.go`
- Create: `mbus/serial/reader.go`
- Create: `mbus/serial/reader_test.go`

**Step 1: Create serial config**

Create `mbus/serial/config.go`:
```go
// Package serial handles M-bus serial port communication.
package serial

import "time"

// Config holds serial port configuration.
type Config struct {
	BaudRate int
	DataBits int
	Parity   string // "none", "odd", "even"
	StopBits int
	Timeout  time.Duration
}

// DefaultConfig returns typical M-bus serial settings.
func DefaultConfig() Config {
	return Config{
		BaudRate: 2400,
		DataBits: 8,
		Parity:   "even",
		StopBits: 1,
		Timeout:  3 * time.Second,
	}
}
```

**Step 2: Create serial reader with mock support for testing**

Create `mbus/serial/reader.go`:
```go
package serial

import (
	"errors"
	"io"
	"time"

	"github.com/antti/libmbus-go/mbus/protocol"
)

var (
	ErrTimeout     = errors.New("read timeout")
	ErrSyncLost    = errors.New("frame synchronization lost")
)

// Port is an interface for serial port operations.
type Port interface {
	io.ReadWriteCloser
	SetReadTimeout(t time.Duration) error
}

// Reader reads and parses M-bus frames from a serial port.
type Reader struct {
	port    Port
	config  Config
	buf     []byte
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

// Close closes the underlying port.
func (r *Reader) Close() error {
	return r.port.Close()
}
```

**Step 3: Write test with mock port**

Create `mbus/serial/reader_test.go`:
```go
package serial

import (
	"bytes"
	"testing"
	"time"

	"github.com/antti/libmbus-go/mbus/protocol"
)

type mockPort struct {
	*bytes.Reader
}

func (m *mockPort) Write(p []byte) (int, error) { return len(p), nil }
func (m *mockPort) Close() error                { return nil }
func (m *mockPort) SetReadTimeout(t time.Duration) error { return nil }

func TestReadFrameLong(t *testing.T) {
	// Valid long frame
	data := []byte{0x68, 0x0B, 0x0B, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x8B, 0x16}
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
	data := append([]byte{0xFF, 0x00, 0x55}, []byte{0x68, 0x0B, 0x0B, 0x68, 0x08, 0x01, 0x72, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x8B, 0x16}...)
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
```

**Step 4: Add serial dependency**

Run:
```bash
go get go.bug.st/serial
```
Expected: Dependency added to go.mod

**Step 5: Run tests**

Run: `go test ./mbus/serial/... -v`
Expected: PASS

**Step 6: Commit**

```bash
git add mbus/serial/ go.mod go.sum
git commit -m "feat(serial): add serial reader with frame synchronization"
```

---

## Task 13: Public API

**Files:**
- Modify: `mbus/mbus.go`
- Create: `mbus/mbus_test.go`

**Step 1: Write failing test for public API**

Create `mbus/mbus_test.go`:
```go
package mbus

import (
	"bytes"
	"testing"
	"time"
)

type mockPort struct {
	*bytes.Reader
}

func (m *mockPort) Write(p []byte) (int, error)           { return len(p), nil }
func (m *mockPort) Close() error                          { return nil }
func (m *mockPort) SetReadTimeout(t time.Duration) error  { return nil }

func TestReaderReadTelegram(t *testing.T) {
	// Complete frame with RSP_UD telegram
	data := []byte{
		0x68, 0x13, 0x13, 0x68, // Long frame header
		0x08, 0x01, 0x72,       // C, A, CI
		0x78, 0x56, 0x34, 0x12, // Device ID
		0x2D, 0x2C,             // Manufacturer (ACW)
		0x01,                   // Version
		0x07,                   // Medium (Water)
		0x05,                   // Access number
		0x00,                   // Status
		0x00, 0x00,             // Signature
		0x04, 0x13, 0x52, 0x03, 0x00, 0x00, // Data record
	}
	// Calculate and append checksum
	checkData := data[4 : len(data)]
	var sum byte
	for _, b := range checkData {
		sum += b
	}
	data = append(data, sum, 0x16)

	port := &mockPort{bytes.NewReader(data)}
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
	// Same test data
	data := []byte{
		0x68, 0x13, 0x13, 0x68,
		0x08, 0x01, 0x72,
		0x78, 0x56, 0x34, 0x12,
		0x2D, 0x2C,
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

	port := &mockPort{bytes.NewReader(data)}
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./mbus/... -v -run TestReader`
Expected: FAIL - functions not defined

**Step 3: Write implementation**

Replace `mbus/mbus.go`:
```go
// Package mbus provides M-bus (Meter-Bus) protocol parsing for Go.
package mbus

import (
	"encoding/json"
	"time"

	"github.com/antti/libmbus-go/mbus/protocol"
	"github.com/antti/libmbus-go/mbus/serial"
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
	// This would use go.bug.st/serial to open the actual port
	// For now, return error since we can't open real ports in tests
	return nil, nil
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

// JSON returns the telegram as JSON bytes.
func (t *Telegram) JSON() ([]byte, error) {
	return json.Marshal(t)
}

// JSONIndent returns the telegram as indented JSON bytes.
func (t *Telegram) JSONIndent() ([]byte, error) {
	return json.MarshalIndent(t, "", "  ")
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./mbus/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add mbus/
git commit -m "feat: add public API with Reader and JSON support"
```

---

## Task 14: Real Serial Port Support

**Files:**
- Modify: `mbus/mbus.go`
- Create: `mbus/serial/open.go`

**Step 1: Implement real serial port opening**

Create `mbus/serial/open.go`:
```go
package serial

import (
	"time"

	goserial "go.bug.st/serial"
)

// serialPort wraps go.bug.st/serial.Port to implement our Port interface.
type serialPort struct {
	goserial.Port
}

func (s *serialPort) SetReadTimeout(t time.Duration) error {
	return s.Port.SetReadTimeout(t)
}

// Open opens a serial port with the given configuration.
func Open(device string, config Config) (Port, error) {
	mode := &goserial.Mode{
		BaudRate: config.BaudRate,
		DataBits: config.DataBits,
		StopBits: goserial.StopBits(config.StopBits),
	}

	switch config.Parity {
	case "none":
		mode.Parity = goserial.NoParity
	case "odd":
		mode.Parity = goserial.OddParity
	case "even":
		mode.Parity = goserial.EvenParity
	}

	port, err := goserial.Open(device, mode)
	if err != nil {
		return nil, err
	}

	if err := port.SetReadTimeout(config.Timeout); err != nil {
		port.Close()
		return nil, err
	}

	return &serialPort{port}, nil
}
```

**Step 2: Update mbus.go to use Open**

Add to `mbus/mbus.go`:
```go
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
```

**Step 3: Run all tests**

Run: `go test ./... -v`
Expected: PASS

**Step 4: Commit**

```bash
git add mbus/
git commit -m "feat: add real serial port support"
```

---

## Task 15: CLI Tool

**Files:**
- Create: `cmd/mbusread/main.go`

**Step 1: Create CLI tool**

Create `cmd/mbusread/main.go`:
```go
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/antti/libmbus-go/mbus"
)

func main() {
	baudRate := flag.Int("baud", 2400, "Baud rate")
	jsonOutput := flag.Bool("json", false, "Output as JSON")
	timeout := flag.Duration("timeout", mbus.DefaultConfig.Timeout, "Read timeout")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: mbusread [options] <device>")
		fmt.Fprintln(os.Stderr, "  e.g., mbusread /dev/ttyUSB0")
		flag.PrintDefaults()
		os.Exit(1)
	}

	device := flag.Arg(0)
	config := mbus.DefaultConfig
	config.BaudRate = *baudRate
	config.Timeout = *timeout

	reader, err := mbus.NewSerialReader(device, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", device, err)
		os.Exit(1)
	}
	defer reader.Close()

	fmt.Fprintf(os.Stderr, "Reading from %s at %d baud...\n", device, config.BaudRate)

	telegram, err := reader.ReadTelegram()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading telegram: %v\n", err)
		os.Exit(1)
	}

	if *jsonOutput {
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

**Step 2: Build and verify**

Run: `go build ./cmd/mbusread`
Expected: Binary created successfully

**Step 3: Commit**

```bash
git add cmd/
git commit -m "feat: add mbusread CLI tool"
```

---

## Task 16: Integration Test with Real Frames

**Files:**
- Create: `testdata/frames/` directory
- Create: `mbus/integration_test.go`

**Step 1: Copy sample test frames from C library**

Run:
```bash
mkdir -p testdata/frames
# Copy a few representative frames from the C library
cp /Users/antti/repos/libmbus/test/test-frames/abb_delta.hex testdata/frames/ 2>/dev/null || true
cp /Users/antti/repos/libmbus/test/test-frames/ACW_Itron-BM-plus-m.hex testdata/frames/ 2>/dev/null || true
cp /Users/antti/repos/libmbus/test/test-frames/els_falcon.hex testdata/frames/ 2>/dev/null || true
```

**Step 2: Write integration test**

Create `mbus/integration_test.go`:
```go
//go:build integration

package mbus

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type mockPort struct {
	*bytes.Reader
}

func (m *mockPort) Write(p []byte) (int, error)          { return len(p), nil }
func (m *mockPort) Close() error                         { return nil }
func (m *mockPort) SetReadTimeout(t time.Duration) error { return nil }

func TestRealFrames(t *testing.T) {
	files, err := filepath.Glob("../testdata/frames/*.hex")
	if err != nil {
		t.Fatal(err)
	}

	if len(files) == 0 {
		t.Skip("No test frames found")
	}

	for _, file := range files {
		name := filepath.Base(file)
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}

			// Parse hex file (space-separated hex bytes)
			hexStr := strings.ReplaceAll(string(data), " ", "")
			hexStr = strings.ReplaceAll(hexStr, "\n", "")
			hexStr = strings.ReplaceAll(hexStr, "\r", "")

			raw, err := hex.DecodeString(hexStr)
			if err != nil {
				t.Fatalf("invalid hex: %v", err)
			}

			port := &mockPort{bytes.NewReader(raw)}
			reader := NewReaderFromPort(port, DefaultConfig)

			telegram, err := reader.ReadTelegram()
			if err != nil {
				t.Fatalf("ReadTelegram() error = %v", err)
			}

			// Basic sanity checks
			if telegram.Manufacturer == "" {
				t.Error("Manufacturer should not be empty")
			}
			if telegram.Medium.String() == "" {
				t.Error("Medium should not be empty")
			}

			// Output for inspection
			t.Logf("Manufacturer: %s", telegram.Manufacturer)
			t.Logf("DeviceID: %d", telegram.DeviceID)
			t.Logf("Medium: %s", telegram.Medium)
			t.Logf("DataRecords: %d", len(telegram.DataRecords))
		})
	}
}
```

**Step 3: Run integration tests**

Run: `go test ./mbus/... -v -tags=integration`
Expected: Tests run against real frames (may skip if no frames copied)

**Step 4: Commit**

```bash
git add testdata/ mbus/integration_test.go
git commit -m "test: add integration tests with real M-bus frames"
```

---

## Task 17: README

**Files:**
- Create: `README.md`

**Step 1: Create README**

Create `README.md`:
```markdown
# libmbus-go

Pure Go library for reading and parsing M-bus (Meter-Bus) meter data.

## Installation

```bash
go get github.com/antti/libmbus-go
```

## Usage

```go
package main

import (
    "fmt"
    "log"

    "github.com/antti/libmbus-go/mbus"
)

func main() {
    reader, err := mbus.NewSerialReader("/dev/ttyUSB0", mbus.DefaultConfig)
    if err != nil {
        log.Fatal(err)
    }
    defer reader.Close()

    telegram, err := reader.ReadTelegram()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Manufacturer: %s\n", telegram.Manufacturer)
    fmt.Printf("Device ID: %d\n", telegram.DeviceID)
    fmt.Printf("Medium: %s\n", telegram.Medium)

    for _, rec := range telegram.DataRecords {
        fmt.Printf("%s: %v %s\n", rec.Description, rec.Value, rec.Unit)
    }
}
```

## CLI Tool

```bash
go install github.com/antti/libmbus-go/cmd/mbusread@latest

mbusread /dev/ttyUSB0
mbusread -baud 9600 -json /dev/ttyUSB0
```

## Configuration

Default serial settings (standard M-bus):
- Baud rate: 2400
- Data bits: 8
- Parity: Even
- Stop bits: 1
- Timeout: 3 seconds

## Supported Features

- Long frame parsing with checksum validation
- RSP_UD telegram decoding
- Common data types: integers, BCD, 32-bit real
- Common units: energy (Wh/kWh), volume (m³/l), power (W/kW), temperature (°C)
- JSON serialization

## License

MIT
```

**Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add README with usage examples"
```

---

## Summary

17 tasks covering:
1. Project setup
2. Frame types and constants
3. Checksum calculation
4. Long frame parsing
5. Telegram structure
6. Manufacturer decoding
7. DIF parsing
8. VIF parsing
9. Value decoding
10. Record parsing
11. Telegram parsing
12. Serial layer
13. Public API
14. Real serial port support
15. CLI tool
16. Integration tests
17. Documentation
