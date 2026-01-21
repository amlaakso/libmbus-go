package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/amlaakso/libmbus-go/mbus"
)

func main() {
	baudRate := flag.Int("baud", 2400, "Baud rate")
	jsonOutput := flag.Bool("json", false, "Output as JSON")
	timeout := flag.Duration("timeout", mbus.DefaultConfig.Timeout, "Read timeout")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: mbusread [options] <device>")
		fmt.Fprintln(os.Stderr, "  e.g., mbusread /dev/ttyUSB0")
		flag.PrintDefaults()
		os.Exit(1)
	}

	device := flag.Arg(0)
	config := mbus.DefaultConfig
	config.BaudRate = *baudRate
	config.Timeout = *timeout

	reader, err := mbus.NewSerialReader(device, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", device, err)
		os.Exit(1)
	}
	defer reader.Close()

	fmt.Fprintf(os.Stderr, "Reading from %s at %d baud...\n", device, config.BaudRate)

	telegram, err := reader.ReadTelegram()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading telegram: %v\n", err)
		os.Exit(1)
	}

	if *jsonOutput {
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
