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
