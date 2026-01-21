package main

import (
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

// cmdScan scans for devices on the M-Bus (stub - to be implemented in Task 8)
func cmdScan(args []string) {
	fmt.Fprintln(os.Stderr, "scan command not yet implemented")
	os.Exit(1)
}

// cmdRead reads data from a meter (stub - to be implemented in Task 9)
func cmdRead(args []string) {
	fmt.Fprintln(os.Stderr, "read command not yet implemented")
	os.Exit(1)
}
