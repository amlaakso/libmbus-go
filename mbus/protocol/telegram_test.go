package protocol

import (
	"encoding/json"
	"errors"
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

func TestParseTelegram(t *testing.T) {
	// RSP_UD frame: CI=0x72, then fixed header, then variable data
	// Fixed header: ID(4) Manuf(2) Version(1) Medium(1) AccessNo(1) Status(1) Signature(2)
	frame := &Frame{
		Type:    FrameTypeLong,
		Control: 0x08,
		Address: 0x01,
		CI:      0x72, // RSP_UD
		Data: []byte{
			0x4E, 0x61, 0xBC, 0x00, // ID: 12345678 (0x00BC614E in little-endian)
			0x77, 0x04, // Manufacturer: ACW (corrected from task)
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

func TestParseTelegram_NilFrame(t *testing.T) {
	_, err := ParseTelegram(nil)
	if err == nil {
		t.Fatal("expected error for nil frame, got nil")
	}
	if err.Error() != "nil frame" {
		t.Errorf("error = %q, want %q", err.Error(), "nil frame")
	}
}

func TestParseTelegram_NonLongFrame(t *testing.T) {
	frame := &Frame{
		Type:    FrameTypeSingleChar,
		Control: 0xE5,
	}
	_, err := ParseTelegram(frame)
	if err != ErrNotRSPUD {
		t.Errorf("error = %v, want ErrNotRSPUD", err)
	}
}

func TestParseTelegram_WrongCI(t *testing.T) {
	frame := &Frame{
		Type:    FrameTypeLong,
		Control: 0x08,
		Address: 0x01,
		CI:      0x51, // Wrong CI (not 0x72)
		Data:    make([]byte, 20),
	}
	_, err := ParseTelegram(frame)
	if err == nil {
		t.Fatal("expected error for wrong CI, got nil")
	}
	// Check that error wraps ErrNotRSPUD
	if !errors.Is(err, ErrNotRSPUD) {
		t.Errorf("error = %v, want wrapped ErrNotRSPUD", err)
	}
}

func TestParseTelegram_DataTooShort(t *testing.T) {
	frame := &Frame{
		Type:    FrameTypeLong,
		Control: 0x08,
		Address: 0x01,
		CI:      0x72,
		Data:    []byte{0x01, 0x02, 0x03}, // Only 3 bytes, need at least 12
	}
	_, err := ParseTelegram(frame)
	if err != ErrDataTooShort {
		t.Errorf("error = %v, want ErrDataTooShort", err)
	}
}
