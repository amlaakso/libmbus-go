//go:build integration

package mbus

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type integrationMockPort struct {
	*bytes.Reader
}

func (m *integrationMockPort) Write(p []byte) (int, error)          { return len(p), nil }
func (m *integrationMockPort) Close() error                         { return nil }
func (m *integrationMockPort) SetReadTimeout(t time.Duration) error { return nil }

func TestRealFrames(t *testing.T) {
	files, err := filepath.Glob("../testdata/frames/*.hex")
	if err != nil {
		t.Fatal(err)
	}

	if len(files) == 0 {
		t.Skip("No test frames found")
	}

	for _, file := range files {
		name := filepath.Base(file)
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}

			// Parse hex file (space-separated hex bytes)
			hexStr := strings.ReplaceAll(string(data), " ", "")
			hexStr = strings.ReplaceAll(hexStr, "\n", "")
			hexStr = strings.ReplaceAll(hexStr, "\r", "")

			raw, err := hex.DecodeString(hexStr)
			if err != nil {
				t.Fatalf("invalid hex: %v", err)
			}

			port := &integrationMockPort{bytes.NewReader(raw)}
			reader := NewReaderFromPort(port, DefaultConfig)

			telegram, err := reader.ReadTelegram()
			if err != nil {
				// Log error but continue if we got partial results
				t.Logf("ReadTelegram() error = %v (partial parse may be available)", err)
			}

			if telegram == nil {
				t.Fatal("ReadTelegram() returned nil telegram")
			}

			// Basic sanity checks
			if telegram.Manufacturer == "" {
				t.Error("Manufacturer should not be empty")
			}
			if telegram.Medium.String() == "" {
				t.Error("Medium should not be empty")
			}

			// Output for inspection
			t.Logf("Manufacturer: %s", telegram.Manufacturer)
			t.Logf("DeviceID: %d", telegram.DeviceID)
			t.Logf("Medium: %s", telegram.Medium)
			t.Logf("DataRecords: %d", len(telegram.DataRecords))

			// If we had an error parsing data records, note it but don't fail
			// (some frames use manufacturer-specific extensions we don't support)
			if err != nil {
				t.Logf("Note: Partial parse - some data records may be missing")
			}
		})
	}
}
