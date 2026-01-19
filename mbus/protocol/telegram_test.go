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
