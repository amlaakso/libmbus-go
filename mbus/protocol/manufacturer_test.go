package protocol

import "testing"

func TestDecodeManufacturer(t *testing.T) {
	tests := []struct {
		id1, id2 byte
		want     string
	}{
		{0x77, 0x04, "ACW"}, // Actaris (A=1, C=3, W=23) = 0x0477
		{0x2D, 0x2C, "KAM"}, // Kamstrup (K=11, A=1, M=13) = 0x2C2D
		{0x42, 0x04, "ABB"}, // ABB (A=1, B=2, B=2) = 0x0442
	}
	for _, tt := range tests {
		got := DecodeManufacturer(tt.id1, tt.id2)
		if got != tt.want {
			t.Errorf("DecodeManufacturer(%#x, %#x) = %q, want %q", tt.id1, tt.id2, got, tt.want)
		}
	}
}

func TestEncodeManufacturer(t *testing.T) {
	tests := []struct {
		code     string
		wantID1  byte
		wantID2  byte
	}{
		{"ACW", 0x77, 0x04}, // Actaris
		{"KAM", 0x2D, 0x2C}, // Kamstrup
		{"ABB", 0x42, 0x04}, // ABB
	}
	for _, tt := range tests {
		id1, id2 := EncodeManufacturer(tt.code)
		if id1 != tt.wantID1 || id2 != tt.wantID2 {
			t.Errorf("EncodeManufacturer(%q) = %#x %#x, want %#x %#x",
				tt.code, id1, id2, tt.wantID1, tt.wantID2)
		}
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	codes := []string{"ACW", "KAM", "ABB", "ZZZ", "AAA"}
	for _, code := range codes {
		id1, id2 := EncodeManufacturer(code)
		got := DecodeManufacturer(id1, id2)
		if got != code {
			t.Errorf("Round-trip failed for %q: got %q", code, got)
		}
	}
}

func TestEncodeManufacturerInvalidInput(t *testing.T) {
	// Test invalid length
	id1, id2 := EncodeManufacturer("AB")
	if id1 != 0 || id2 != 0 {
		t.Errorf("EncodeManufacturer(\"AB\") = %#x %#x, want 0x0 0x0", id1, id2)
	}

	id1, id2 = EncodeManufacturer("ABCD")
	if id1 != 0 || id2 != 0 {
		t.Errorf("EncodeManufacturer(\"ABCD\") = %#x %#x, want 0x0 0x0", id1, id2)
	}
}
