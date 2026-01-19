// Package serial handles M-bus serial port communication.
package serial

import "time"

// Config holds serial port configuration.
type Config struct {
	BaudRate int
	DataBits int
	Parity   string // "none", "odd", "even"
	StopBits int
	Timeout  time.Duration
}

// DefaultConfig returns typical M-bus serial settings.
func DefaultConfig() Config {
	return Config{
		BaudRate: 2400,
		DataBits: 8,
		Parity:   "even",
		StopBits: 1,
		Timeout:  3 * time.Second,
	}
}
