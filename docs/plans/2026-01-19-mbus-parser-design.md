# M-bus Parser Library Design

Pure Go library for reading and parsing M-bus meter data from serial ports.

## Scope

- Parse incoming M-bus frames from serial devices
- Strongly typed Go structs with JSON serialization
- Common protocol subset (standard data types, common units)
- No master/controller functionality (read-only)

## Package Structure

```
libmbus-go/
├── mbus/
│   ├── serial/      # Serial port communication
│   ├── protocol/    # Frame parsing & telegram decoding
│   ├── data/        # Data record interpretation
│   └── mbus.go      # Public API
├── cmd/
│   └── mbusread/    # CLI tool
├── testdata/        # Test frames from C library
├── go.mod
└── README.md
```

## Dependencies

- `go.bug.st/serial` - Cross-platform serial port library
- Standard library only for everything else

## Protocol Layer

### Frame Types

- Single Character - ACK (0xE5)
- Short Frame - 5 bytes
- Long Frame - Variable length (primary focus)

### Long Frame Structure

```
Start (0x68) | Length | Length | Start (0x68) | C | A | CI | User Data... | Checksum | Stop (0x16)
```

### Types

```go
type Frame struct {
    Type     FrameType
    Control  byte
    Address  byte
    CI       byte
    Data     []byte
}

type Telegram struct {
    Address        int
    Manufacturer   string
    DeviceID       uint32
    Medium         Medium
    AccessNumber   int
    Status         byte
    DataRecords    []DataRecord
}
```

## Data Layer

### Record Structure

```
DIF (Data Information Field) | VIF (Value Information Field) | Data bytes
```

- DIF: data type and length
- VIF: meaning, unit, and scale

### Types

```go
type DataRecord struct {
    Function    Function
    StorageNum  int
    Value       any
    Unit        string
    Description string
    RawDIF      byte
    RawVIF      byte
}

type Function int
const (
    Instantaneous Function = iota
    Maximum
    Minimum
    ErrorState
)
```

### Supported Subset

Data types:
- 8/16/24/32-bit integers
- 2-8 digit BCD
- 32-bit real

Units:
- Energy: Wh, kWh, MWh, J
- Volume: m³, l
- Power: W, kW
- Flow: m³/h
- Temperature: °C

Not supported initially:
- Manufacturer-specific VIFs
- Extension blocks
- Compact frames

## Serial Layer

### Configuration

```go
type Config struct {
    BaudRate int
    DataBits int
    Parity   serial.Parity
    StopBits int
    Timeout  time.Duration
}

var DefaultConfig = Config{
    BaudRate: 2400,
    DataBits: 8,
    Parity:   serial.EvenParity,
    StopBits: 1,
    Timeout:  3 * time.Second,
}
```

### Frame Synchronization

1. Scan for start byte (0x68)
2. Read and validate length bytes
3. Read full frame
4. Validate checksum
5. Discard garbage and resync on errors

## Public API

```go
package mbus

func NewSerialReader(device string, config Config) (*Reader, error)

type Reader struct { ... }

func (r *Reader) ReadTelegram() (*Telegram, error)
func (r *Reader) Close() error
```

## JSON Output

```go
type Telegram struct {
    Address      int          `json:"address"`
    Manufacturer string       `json:"manufacturer"`
    DeviceID     uint32       `json:"device_id"`
    Medium       string       `json:"medium"`
    Status       byte         `json:"status"`
    DataRecords  []DataRecord `json:"data_records"`
}

type DataRecord struct {
    Description string  `json:"description"`
    Value       any     `json:"value"`
    Unit        string  `json:"unit"`
    Function    string  `json:"function"`
}
```

Example output:

```json
{
  "address": 1,
  "manufacturer": "ACW",
  "device_id": 12345678,
  "medium": "Water",
  "data_records": [
    {"description": "Volume", "value": 123.456, "unit": "m³", "function": "instantaneous"}
  ]
}
```

## CLI Tool

```bash
mbusread /dev/ttyUSB0
mbusread -baud 9600 -timeout 5s -json /dev/ttyUSB0
```

## Testing Strategy

1. **Unit tests** - Each package in isolation
2. **Integration tests** - 20-30 representative test frames from C library
3. **Golden file tests** - Expected JSON output comparison

Test frame selection covers:
- Each supported medium type
- Each supported data encoding
- Different manufacturers
- Edge cases (negative values, large numbers)
