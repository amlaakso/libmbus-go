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
