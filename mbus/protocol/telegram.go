package protocol

import "fmt"

// Medium represents the type of meter.
type Medium byte

const (
	MediumOther       Medium = 0x00
	MediumOil         Medium = 0x01
	MediumElectricity Medium = 0x02
	MediumGas         Medium = 0x03
	MediumHeat        Medium = 0x04
	MediumSteam       Medium = 0x05
	MediumHotWater    Medium = 0x06
	MediumWater       Medium = 0x07
	MediumHCA         Medium = 0x08 // Heat Cost Allocator
	MediumCooling     Medium = 0x0A
)

func (m Medium) String() string {
	switch m {
	case MediumOther:
		return "Other"
	case MediumOil:
		return "Oil"
	case MediumElectricity:
		return "Electricity"
	case MediumGas:
		return "Gas"
	case MediumHeat:
		return "Heat"
	case MediumSteam:
		return "Steam"
	case MediumHotWater:
		return "Hot Water"
	case MediumWater:
		return "Water"
	case MediumHCA:
		return "Heat Cost Allocator"
	case MediumCooling:
		return "Cooling"
	default:
		return fmt.Sprintf("Unknown (%#x)", byte(m))
	}
}

func (m Medium) MarshalJSON() ([]byte, error) {
	return []byte(`"` + m.String() + `"`), nil
}

// Telegram is a parsed M-bus telegram with structured data.
type Telegram struct {
	Address      int          `json:"address"`
	Manufacturer string       `json:"manufacturer"`
	DeviceID     uint32       `json:"device_id"`
	Medium       Medium       `json:"medium"`
	Version      byte         `json:"version"`
	AccessNumber int          `json:"access_number"`
	Status       byte         `json:"status"`
	DataRecords  []DataRecord `json:"data_records"`
}

// DataRecord holds a single parsed data value from the telegram.
type DataRecord struct {
	Function    string `json:"function"`
	StorageNum  int    `json:"storage_number,omitempty"`
	Description string `json:"description"`
	Value       any    `json:"value"`
	Unit        string `json:"unit"`
}
