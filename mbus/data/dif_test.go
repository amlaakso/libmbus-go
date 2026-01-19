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
