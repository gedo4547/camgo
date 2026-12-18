//go:build darwin

package gpuinfo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// macOSCollector reports what macOS exposes without root privileges: the GPU
// model and total VRAM. macOS does not expose live GPU utilization or used
// VRAM to unprivileged processes, so those fields are Unknown.
type macOSCollector struct{}

func (c *macOSCollector) Name() string { return "system_profiler" }

func (c *macOSCollector) Available() bool {
	_, err := exec.LookPath("system_profiler")
	return err == nil
}

func (c *macOSCollector) Collect(ctx context.Context) ([]GPU, error) {
	out, err := exec.CommandContext(ctx, "system_profiler", "SPDisplaysDataType", "-json").Output()
	if err != nil {
		return nil, fmt.Errorf("system_profiler: %w", err)
	}
	return parseSystemProfiler(out)
}

var reVRAM = regexp.MustCompile(`(?i)([0-9]+(?:\.[0-9]+)?)\s*(GB|MB|KB|B)?`)

func parseSystemProfiler(out []byte) ([]GPU, error) {
	dec := json.NewDecoder(bytes.NewReader(out))
	dec.UseNumber()
	var top map[string]any
	if err := dec.Decode(&top); err != nil {
		return nil, fmt.Errorf("parse system_profiler JSON: %w", err)
	}

	var entries []any
	switch v := top["SPDisplaysDataType"].(type) {
	case []any:
		entries = v
	default:
		for _, item := range top {
			if m, ok := item.(map[string]any); ok {
				for _, nested := range m {
					if list, ok := nested.([]any); ok {
						entries = append(entries, list...)
					}
				}
			}
		}
	}

	var gpus []GPU
	for _, entry := range entries {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		name := stringField(m, "Chipset Model")
		if name == "" {
			name = stringField(m, "Chipset_Model")
		}
		if name == "" {
			name = stringField(m, "sppci_model")
		}
		total := parseAppleVRAM(stringField(m, "VRAM"))
		if name == "" && total == 0 {
			continue
		}
		gpus = append(gpus, GPU{
			Index:       len(gpus),
			Name:        name,
			Vendor:      VendorApple,
			UtilGPU:     Unknown,
			UtilMemory:  Unknown,
			MemoryTotal: total,
			Source:      "system_profiler",
		})
	}
	return gpus, nil
}

func parseAppleVRAM(s string) uint64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	m := reVRAM.FindStringSubmatch(s)
	if len(m) < 2 {
		return 0
	}
	var value float64
	if _, err := fmt.Sscanf(m[1], "%f", &value); err != nil {
		return 0
	}
	switch strings.ToUpper(m[2]) {
	case "GB":
		return uint64(value * (1 << 30))
	case "MB":
		return uint64(value * (1 << 20))
	case "KB":
		return uint64(value * (1 << 10))
	default:
		return uint64(value)
	}
}
