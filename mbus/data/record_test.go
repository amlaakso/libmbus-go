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
