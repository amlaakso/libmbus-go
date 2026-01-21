package protocol

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/amlaakso/libmbus-go/mbus/data"
)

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

var (
	ErrNotRSPUD     = errors.New("not a RSP_UD frame")
	ErrDataTooShort = errors.New("telegram data too short")
)

// ParseTelegram parses a Frame into a Telegram.
func ParseTelegram(frame *Frame) (*Telegram, error) {
	if frame == nil {
		return nil, errors.New("nil frame")
	}
	if frame.Type != FrameTypeLong {
		return nil, ErrNotRSPUD
	}

	// CI=0x72 is RSP_UD (response with variable data)
	if frame.CI != 0x72 {
		return nil, fmt.Errorf("%w: CI=%#x", ErrNotRSPUD, frame.CI)
	}

	if len(frame.Data) < 12 {
		return nil, ErrDataTooShort
	}

	d := frame.Data

	tel := &Telegram{
		Address:      int(frame.Address),
		DeviceID:     binary.LittleEndian.Uint32(d[0:4]),
		Manufacturer: DecodeManufacturer(d[4], d[5]),
		Version:      d[6],
		Medium:       Medium(d[7]),
		AccessNumber: int(d[8]),
		Status:       d[9],
		// d[10:12] is signature, ignored
	}

	// Parse data records
	if len(d) > 12 {
		rawRecords, err := data.ParseRawRecords(d[12:])
		if err != nil {
			return tel, err // return partial result
		}
		tel.DataRecords = make([]DataRecord, len(rawRecords))
		for i, raw := range rawRecords {
			var value any
			if raw.IsFloat {
				value = raw.FloatValue * raw.Multiplier
			} else {
				value = float64(raw.RawValue) * raw.Multiplier
			}
			tel.DataRecords[i] = DataRecord{
				Function:    raw.Function,
				StorageNum:  raw.StorageNum,
				Description: raw.Description,
				Value:       value,
				Unit:        raw.Unit,
			}
		}
	}

	return tel, nil
}

// JSON returns the telegram as JSON bytes.
func (t *Telegram) JSON() ([]byte, error) {
	return json.Marshal(t)
}

// JSONIndent returns the telegram as indented JSON bytes.
func (t *Telegram) JSONIndent() ([]byte, error) {
	return json.MarshalIndent(t, "", "  ")
}
