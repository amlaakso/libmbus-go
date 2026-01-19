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
