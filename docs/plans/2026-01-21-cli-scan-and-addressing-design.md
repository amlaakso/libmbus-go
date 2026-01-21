# CLI Scan and Addressing Design

## Overview

Add scanning and addressed reading capabilities to the `mbusread` CLI tool.

## CLI Structure

The CLI will be restructured to use subcommands:

```
mbusread <command> [options] <device>

Commands:
  scan     Scan for devices on the bus (primary addresses)
  read     Read data from a meter

Global options:
  -baud int           Baud rate (default 2400)
  -timeout duration   Read timeout (default 3s)
  -json               Output as JSON
```

### Scan Command

```
mbusread scan [options] <device>

Options:
  -start int    Start address (default 0)
  -end int      End address (default 250)

Examples:
  mbusread scan /dev/ttyUSB0
  mbusread scan -start 1 -end 50 /dev/ttyUSB0
  mbusread scan -json /dev/ttyUSB0
```

### Read Command

```
mbusread read [options] <device>

Options:
  -addr int           Primary address (1-250)
  -secondary string   Secondary address (16 hex chars)

Examples:
  mbusread read /dev/ttyUSB0                                  # passive read
  mbusread read -addr 5 /dev/ttyUSB0                          # primary address
  mbusread read -secondary 007251601AC48411 /dev/ttyUSB0      # secondary address
```

## Protocol Layer

New functions in the `mbus` package:

### Ping (for scanning)

```go
// SendPing sends SND_NKE to an address and waits for ACK.
// Returns nil if device responds, ErrTimeout if no response,
// or ErrCollision if multiple devices respond.
func (r *Reader) SendPing(address byte) error
```

### Primary Address Read

```go
// RequestData sends REQ_UD2 to request data from a primary address.
// The device must first be initialized with SendPing.
func (r *Reader) RequestData(address byte) (*Telegram, error)
```

### Secondary Address Selection and Read

```go
// SelectSecondary sends a SELECT command with the secondary address.
// After selection, the device responds on the network layer address (0xFD).
func (r *Reader) SelectSecondary(secondaryAddr string) error

// RequestDataSecondary requests data from a previously selected device.
// Must be called after SelectSecondary.
func (r *Reader) RequestDataSecondary() (*Telegram, error)
```

### Frame Building (internal)

```go
// BuildShortFrame builds a short frame (SND_NKE, REQ_UD2)
func BuildShortFrame(control, address byte) []byte

// BuildSelectSecondaryFrame builds a long frame for secondary selection
func BuildSelectSecondaryFrame(secondaryAddr string) ([]byte, error)
```

## Output Formats

### Scan - Text Output (default)

```
Scanning /dev/ttyUSB0 (addresses 0-250)...
Found device at address 5
Found device at address 12
Collision at address 15
Scan complete: 2 devices found, 1 collision
```

### Scan - JSON Output

```json
{
  "device": "/dev/ttyUSB0",
  "range": {"start": 0, "end": 250},
  "results": [
    {"address": 5, "status": "found"},
    {"address": 12, "status": "found"},
    {"address": 15, "status": "collision"}
  ],
  "summary": {"found": 2, "collisions": 1}
}
```

### Read Output

Text and JSON output unchanged from current behavior.

### Error Handling

Errors go to stderr with exit code 1.

## Serial Port

The current `Reader` is passive. For active communication:

- `serial.Port` interface already supports `Write()`
- No interface changes required
- `Reader` will write commands then read responses

### Request/Response Flow

```
SendPing(addr):
    1. Build short frame: [0x10, 0x40, addr, checksum, 0x16]
    2. port.Write(frame)
    3. ReadFrame() - expect ACK (0xE5) or timeout

RequestData(addr):
    1. Build short frame: [0x10, 0x7B, addr, checksum, 0x16]
    2. port.Write(frame)
    3. ReadFrame() - expect long frame with data

SelectSecondary(secondaryAddr):
    1. Build long frame with secondary address
    2. port.Write(frame)
    3. ReadFrame() - expect ACK (0xE5)
```

## Future Work

### Secondary Address Scanning

Not in current scope. When added:

```
mbusread scan-secondary [options] <device>

Options:
  -mask string    Address mask with F wildcards (default "FFFFFFFFFFFFFFFF")

Examples:
  mbusread scan-secondary /dev/ttyUSB0
  mbusread scan-secondary -mask "0725FFFFFFFFFFFF" /dev/ttyUSB0
```

Algorithm uses binary search with wildcard masks, recursively narrowing on collisions.

## Scope Summary

**In scope:**
- Restructure CLI with `scan` and `read` subcommands
- Primary address scanning (0-250, optional range)
- Reading by primary address (`-addr`)
- Reading by secondary address (`-secondary`)
- JSON and text output for all commands

**Out of scope:**
- Secondary address scanning with wildcards
