package data

import "math"

// VIFInfo contains parsed Value Information Field values.
type VIFInfo struct {
	Description string
	Unit        string
	Multiplier  float64
}

// ParseVIF parses a Value Information Field byte.
func ParseVIF(vif byte) VIFInfo {
	// Remove extension bit for lookup
	v := vif & 0x7F

	switch {
	// Energy Wh (0x00-0x07)
	case v >= 0x00 && v <= 0x07:
		exp := int(v&0x07) - 3
		return VIFInfo{
			Description: "Energy",
			Unit:        energyUnit(exp),
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Energy J (0x08-0x0F)
	case v >= 0x08 && v <= 0x0F:
		exp := int(v&0x07) - 3
		return VIFInfo{
			Description: "Energy",
			Unit:        "J",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Volume m³ (0x10-0x17)
	case v >= 0x10 && v <= 0x17:
		exp := int(v&0x07) - 6
		return VIFInfo{
			Description: "Volume",
			Unit:        volumeUnit(exp),
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Mass kg (0x18-0x1F)
	case v >= 0x18 && v <= 0x1F:
		exp := int(v&0x07) - 3
		return VIFInfo{
			Description: "Mass",
			Unit:        "kg",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Power W (0x28-0x2F)
	case v >= 0x28 && v <= 0x2F:
		exp := int(v&0x07) - 3
		return VIFInfo{
			Description: "Power",
			Unit:        powerUnit(exp),
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Volume Flow m³/h (0x38-0x3F)
	case v >= 0x38 && v <= 0x3F:
		exp := int(v&0x07) - 6
		return VIFInfo{
			Description: "Volume Flow",
			Unit:        "m³/h",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Flow Temperature °C (0x58-0x5B)
	case v >= 0x58 && v <= 0x5B:
		exp := int(v&0x03) - 3
		return VIFInfo{
			Description: "Flow Temperature",
			Unit:        "°C",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Return Temperature °C (0x5C-0x5F)
	case v >= 0x5C && v <= 0x5F:
		exp := int(v&0x03) - 3
		return VIFInfo{
			Description: "Return Temperature",
			Unit:        "°C",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	// Temperature Difference K (0x60-0x63)
	case v >= 0x60 && v <= 0x63:
		exp := int(v&0x03) - 3
		return VIFInfo{
			Description: "Temperature Difference",
			Unit:        "K",
			Multiplier:  math.Pow(10, float64(exp)),
		}

	default:
		return VIFInfo{
			Description: "Unknown",
			Unit:        "",
			Multiplier:  1,
		}
	}
}

func energyUnit(exp int) string {
	switch {
	case exp < 0:
		return "Wh"
	case exp < 3:
		return "Wh"
	case exp < 6:
		return "kWh"
	default:
		return "MWh"
	}
}

func volumeUnit(exp int) string {
	if exp == -3 {
		return "m³"
	}
	return "l"
}

func powerUnit(exp int) string {
	if exp < 3 {
		return "W"
	}
	return "kW"
}
