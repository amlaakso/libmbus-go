package data

import (
	"testing"
)

func TestParseRawRecord(t *testing.T) {
	// DIF=0x04 (32-bit int), VIF=0x13 (volume m³, 10^-3), Data=0x52 0x03 0x00 0x00 (850)
	data := []byte{0x04, 0x13, 0x52, 0x03, 0x00, 0x00}

	record, n, err := ParseRawRecord(data)
	if err != nil {
		t.Fatalf("ParseRawRecord() error = %v", err)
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
	// Raw value = 850, Multiplier = 10^-3, so final = 850 * 0.001 = 0.850
	if record.RawValue != 850 {
		t.Errorf("RawValue = %d, want 850", record.RawValue)
	}
	if record.Multiplier < 0.0009 || record.Multiplier > 0.0011 {
		t.Errorf("Multiplier = %f, want ~0.001", record.Multiplier)
	}
}

func TestParseRawRecords(t *testing.T) {
	// Two records back to back
	data := []byte{
		0x04, 0x13, 0x52, 0x03, 0x00, 0x00, // Volume
		0x02, 0x5B, 0xE8, 0x03, // Temperature (1000 * 10^-2 = 10.0°C)
	}

	records, err := ParseRawRecords(data)
	if err != nil {
		t.Fatalf("ParseRawRecords() error = %v", err)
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
