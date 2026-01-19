// Package data handles M-Bus data record interpretation.
package data

// Function indicates the data record function.
type Function int

const (
	Instantaneous Function = iota
	Maximum
	Minimum
	ErrorState
)

func (f Function) String() string {
	switch f {
	case Instantaneous:
		return "instantaneous"
	case Maximum:
		return "maximum"
	case Minimum:
		return "minimum"
	case ErrorState:
		return "error"
	default:
		return "unknown"
	}
}

// DataType indicates the encoding of the data value.
type DataType int

const (
	TypeNone DataType = iota
	TypeInt
	TypeBCD
	TypeReal
	TypeString
)

// DIFInfo contains parsed Data Information Field values.
type DIFInfo struct {
	Function   Function
	DataLen    int
	DataType   DataType
	StorageNum int
}

// ParseDIF parses a Data Information Field byte.
func ParseDIF(dif byte) DIFInfo {
	info := DIFInfo{
		StorageNum: int((dif >> 6) & 0x01),
	}

	// Function (bits 4-5)
	switch (dif >> 4) & 0x03 {
	case 0:
		info.Function = Instantaneous
	case 1:
		info.Function = Maximum
	case 2:
		info.Function = Minimum
	case 3:
		info.Function = ErrorState
		// Error state records have no data
		return info
	}

	// Data field (bits 0-3)
	dataField := dif & 0x0F
	switch dataField {
	case 0x00:
		info.DataLen = 0
		info.DataType = TypeNone
	case 0x01:
		info.DataLen = 1
		info.DataType = TypeInt
	case 0x02:
		info.DataLen = 2
		info.DataType = TypeInt
	case 0x03:
		info.DataLen = 3
		info.DataType = TypeInt
	case 0x04:
		info.DataLen = 4
		info.DataType = TypeInt
	case 0x05:
		info.DataLen = 4
		info.DataType = TypeReal
	case 0x06:
		info.DataLen = 6
		info.DataType = TypeInt
	case 0x07:
		info.DataLen = 8
		info.DataType = TypeInt
	case 0x09:
		info.DataLen = 1
		info.DataType = TypeBCD
	case 0x0A:
		info.DataLen = 2
		info.DataType = TypeBCD
	case 0x0B:
		info.DataLen = 3
		info.DataType = TypeBCD
	case 0x0C:
		info.DataLen = 4
		info.DataType = TypeBCD
	case 0x0D:
		info.DataLen = 0 // variable length
		info.DataType = TypeString
	case 0x0E:
		info.DataLen = 6
		info.DataType = TypeBCD
	case 0x0F:
		info.DataLen = 0 // special functions
		info.DataType = TypeNone
	}

	return info
}
