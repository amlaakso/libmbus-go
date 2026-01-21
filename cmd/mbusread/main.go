package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/amlaakso/libmbus-go/mbus"
)

var (
	baudRate = flag.Int("baud", 2400, "Baud rate")
	timeout  = flag.Duration("timeout", mbus.DefaultConfig.Timeout, "Read timeout")
	jsonOut  = flag.Bool("json", false, "Output as JSON")
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: mbusread <command> [options] <device>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Commands:")
		fmt.Fprintln(os.Stderr, "  scan    Scan for devices (primary addresses 0-250)")
		fmt.Fprintln(os.Stderr, "  read    Read data from a meter")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Global options:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Run 'mbusread <command> -h' for command-specific help.")
	}

	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	cmd := flag.Arg(0)
	args := flag.Args()[1:]

	switch cmd {
	case "scan":
		cmdScan(args)
	case "read":
		cmdRead(args)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		flag.Usage()
		os.Exit(1)
	}
}

func cmdScan(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	start := fs.Int("start", 0, "Start address (0-250)")
	end := fs.Int("end", 250, "End address (0-250)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: mbusread scan [options] <device>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Scan for M-Bus devices on primary addresses.")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Options:")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}

	device := fs.Arg(0)

	config := mbus.DefaultConfig
	config.BaudRate = *baudRate
	config.Timeout = *timeout

	reader, err := mbus.NewSerialReader(device, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", device, err)
		os.Exit(1)
	}
	defer reader.Close()

	type ScanResult struct {
		Address int    `json:"address"`
		Status  string `json:"status"`
	}
	type ScanOutput struct {
		Device  string       `json:"device"`
		Range   struct {
			Start int `json:"start"`
			End   int `json:"end"`
		} `json:"range"`
		Results []ScanResult `json:"results"`
		Summary struct {
			Found      int `json:"found"`
			Collisions int `json:"collisions"`
		} `json:"summary"`
	}

	output := ScanOutput{Device: device}
	output.Range.Start = *start
	output.Range.End = *end

	if !*jsonOut {
		fmt.Fprintf(os.Stderr, "Scanning %s (addresses %d-%d)...\n", device, *start, *end)
	}

	for addr := *start; addr <= *end; addr++ {
		err := reader.SendPing(byte(addr))
		if err == nil {
			output.Results = append(output.Results, ScanResult{addr, "found"})
			output.Summary.Found++
			if !*jsonOut {
				fmt.Printf("Found device at address %d\n", addr)
			}
		} else if err == mbus.ErrCollision {
			output.Results = append(output.Results, ScanResult{addr, "collision"})
			output.Summary.Collisions++
			if !*jsonOut {
				fmt.Printf("Collision at address %d\n", addr)
			}
		}
		// ErrNoResponse: no device, continue silently
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(output)
	} else {
		fmt.Fprintf(os.Stderr, "Scan complete: %d devices found, %d collisions\n",
			output.Summary.Found, output.Summary.Collisions)
	}
}

func cmdRead(args []string) {
	fs := flag.NewFlagSet("read", flag.ExitOnError)
	addr := fs.Int("addr", -1, "Primary address (0-250)")
	secondary := fs.String("secondary", "", "Secondary address (16 hex chars)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: mbusread read [options] <device>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Read data from an M-Bus meter.")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Options:")
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "If neither -addr nor -secondary is specified, performs passive read.")
	}
	fs.Parse(args)

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}

	device := fs.Arg(0)

	config := mbus.DefaultConfig
	config.BaudRate = *baudRate
	config.Timeout = *timeout

	reader, err := mbus.NewSerialReader(device, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", device, err)
		os.Exit(1)
	}
	defer reader.Close()

	var telegram *mbus.Telegram

	switch {
	case *secondary != "":
		// Secondary address read
		if !*jsonOut {
			fmt.Fprintf(os.Stderr, "Selecting secondary address %s...\n", *secondary)
		}
		if err := reader.SelectSecondary(*secondary); err != nil {
			fmt.Fprintf(os.Stderr, "Error selecting device: %v\n", err)
			os.Exit(1)
		}
		telegram, err = reader.RequestDataSecondary()

	case *addr >= 0:
		// Primary address read
		if !*jsonOut {
			fmt.Fprintf(os.Stderr, "Reading from address %d...\n", *addr)
		}
		telegram, err = reader.RequestData(byte(*addr))

	default:
		// Passive read (original behavior)
		if !*jsonOut {
			fmt.Fprintf(os.Stderr, "Reading from %s at %d baud...\n", device, config.BaudRate)
		}
		telegram, err = reader.ReadTelegram()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading telegram: %v\n", err)
		os.Exit(1)
	}

	printTelegram(telegram)
}

func printTelegram(telegram *mbus.Telegram) {
	if *jsonOut {
		data, err := telegram.JSONIndent()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
	} else {
		fmt.Printf("Address:      %d\n", telegram.Address)
		fmt.Printf("Manufacturer: %s\n", telegram.Manufacturer)
		fmt.Printf("Device ID:    %d\n", telegram.DeviceID)
		fmt.Printf("Medium:       %s\n", telegram.Medium)
		fmt.Printf("Version:      %d\n", telegram.Version)
		fmt.Printf("Status:       %#x\n", telegram.Status)
		fmt.Printf("\nData Records:\n")
		for i, rec := range telegram.DataRecords {
			fmt.Printf("  %d. %s: %v %s (%s)\n", i+1, rec.Description, rec.Value, rec.Unit, rec.Function)
		}
	}
}
