package serial

import (
	"time"

	goserial "go.bug.st/serial"
)

// serialPort wraps go.bug.st/serial.Port to implement our Port interface.
type serialPort struct {
	goserial.Port
}

func (s *serialPort) SetReadTimeout(t time.Duration) error {
	return s.Port.SetReadTimeout(t)
}

// Open opens a serial port with the given configuration.
func Open(device string, config Config) (Port, error) {
	mode := &goserial.Mode{
		BaudRate: config.BaudRate,
		DataBits: config.DataBits,
		StopBits: goserial.StopBits(config.StopBits),
	}

	switch config.Parity {
	case "none":
		mode.Parity = goserial.NoParity
	case "odd":
		mode.Parity = goserial.OddParity
	case "even":
		mode.Parity = goserial.EvenParity
	}

	port, err := goserial.Open(device, mode)
	if err != nil {
		return nil, err
	}

	if err := port.SetReadTimeout(config.Timeout); err != nil {
		port.Close()
		return nil, err
	}

	return &serialPort{port}, nil
}
