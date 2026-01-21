# libmbus-go

Pure Go library for reading and parsing M-bus meter data.

## Installation

```bash
go get github.com/amlaakso/libmbus-go
```

## Usage

```go
package main

import (
    "fmt"
    "log"

    "github.com/amlaakso/libmbus-go/mbus"
)

func main() {
    reader, err := mbus.NewSerialReader("/dev/ttyUSB0", mbus.DefaultConfig)
    if err != nil {
        log.Fatal(err)
    }
    defer reader.Close()

    telegram, err := reader.ReadTelegram()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Manufacturer: %s\n", telegram.Manufacturer)
    fmt.Printf("Device ID: %d\n", telegram.DeviceID)
    fmt.Printf("Medium: %s\n", telegram.Medium)

    for _, rec := range telegram.DataRecords {
        fmt.Printf("%s: %v %s\n", rec.Description, rec.Value, rec.Unit)
    }
}
```

## CLI Tool

```bash
go install github.com/amlaakso/libmbus-go/cmd/mbusread@latest
```

### Scan for devices

```bash
mbusread scan /dev/ttyUSB0
mbusread scan -start 1 -end 50 /dev/ttyUSB0
mbusread scan -json /dev/ttyUSB0
```

### Read from a meter

```bash
# Passive read (wait for data)
mbusread read /dev/ttyUSB0

# Read by primary address
mbusread read -addr 5 /dev/ttyUSB0

# Read by secondary address
mbusread read -secondary 007251601AC48411 /dev/ttyUSB0

# JSON output
mbusread read -addr 5 -json /dev/ttyUSB0
```

### Global options

- `-baud`: Baud rate (default 2400)
- `-timeout`: Read timeout (default 3s)
- `-json`: Output as JSON

## Configuration

Default serial settings (standard M-bus):
- Baud rate: 2400
- Data bits: 8
- Parity: Even
- Stop bits: 1
- Timeout: 3 seconds

## Supported Features

- Primary address scanning (0-250)
- Primary and secondary address reads
- Long frame parsing with checksum validation
- RSP_UD telegram decoding
- Common data types: integers, BCD, 32-bit real
- Common units: energy (Wh/kWh), volume (m³/l), power (W/kW), temperature (°C)
- JSON serialization

## License

MIT
