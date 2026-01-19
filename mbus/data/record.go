package data

import "errors"

var ErrInvalidRecord = errors.New("invalid data record")

// RawRecord holds raw parsed data from a data record before it's converted
// to a protocol.DataRecord. This avoids import cycles.
type RawRecord struct {
	Function    string
	StorageNum  int
	Description string
	Unit        string
	Multiplier  float64
	RawValue    int64
	FloatValue  float64
	IsFloat     bool
}

// ParseRawRecord parses a single data record from the given bytes.
// Returns the parsed raw record and number of bytes consumed.
func ParseRawRecord(data []byte) (*RawRecord, int, error) {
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
	record := &RawRecord{
		Function:    difInfo.Function.String(),
		StorageNum:  difInfo.StorageNum,
		Description: vifInfo.Description,
		Unit:        vifInfo.Unit,
		Multiplier:  vifInfo.Multiplier,
	}

	switch difInfo.DataType {
	case TypeInt:
		record.RawValue = DecodeInt(valueData)
	case TypeBCD:
		record.RawValue = DecodeBCD(valueData)
	case TypeReal:
		record.FloatValue = DecodeReal(valueData)
		record.IsFloat = true
	}

	return record, pos, nil
}

// ParseRawRecords parses all data records from the given bytes.
func ParseRawRecords(data []byte) ([]*RawRecord, error) {
	var records []*RawRecord
	pos := 0

	for pos < len(data) {
		record, n, err := ParseRawRecord(data[pos:])
		if err != nil {
			return records, err
		}
		records = append(records, record)
		pos += n
	}

	return records, nil
}
