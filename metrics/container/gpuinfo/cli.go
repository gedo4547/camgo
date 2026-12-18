package gpuinfo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// nvidiaSMICollector is a portable fallback for NVIDIA drivers. It only needs
// the nvidia-smi binary on PATH, which the NVIDIA container runtime mounts.
type nvidiaSMICollector struct{}

func (c *nvidiaSMICollector) Name() string { return "nvidia-smi" }

func (c *nvidiaSMICollector) Available() bool {
	_, err := exec.LookPath("nvidia-smi")
	return err == nil
}

func (c *nvidiaSMICollector) Collect(ctx context.Context) ([]GPU, error) {
	const fields = "index,uuid,name,utilization.gpu,utilization.memory," +
		"memory.total,memory.used,memory.free,driver_version"
	out, err := exec.CommandContext(ctx, "nvidia-smi",
		"--query-gpu="+fields, "--format=csv,noheader,nounits").Output()
	if err != nil {
		return nil, fmt.Errorf("nvidia-smi query: %w", err)
	}
	return parseNvidiaSMI(out)
}

func parseNvidiaSMI(out []byte) ([]GPU, error) {
	var gpus []GPU
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 9 {
			continue
		}
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		toBytes := func(s string) uint64 {
			v := parseFloat(s)
			if v <= 0 { // nvidia-smi nounits reports memory in MiB
				return 0
			}
			return uint64(v * 1024 * 1024)
		}
		gpus = append(gpus, GPU{
			Index:         parseInt(parts[0]),
			UUID:          notNA(parts[1]),
			Name:          notNA(parts[2]),
			Vendor:        VendorNVIDIA,
			UtilGPU:       toPercent(parts[3]),
			UtilMemory:    toPercent(parts[4]),
			MemoryTotal:   toBytes(parts[5]),
			MemoryUsed:    toBytes(parts[6]),
			MemoryFree:    toBytes(parts[7]),
			DriverVersion: notNA(parts[8]),
		})
	}
	return gpus, nil
}

// rocmSMICollector covers AMD GPUs inside ROCm containers.
type rocmSMICollector struct{}

func (c *rocmSMICollector) Name() string { return "rocm-smi" }

func (c *rocmSMICollector) Available() bool {
	_, err := exec.LookPath("rocm-smi")
	return err == nil
}

func (c *rocmSMICollector) Collect(ctx context.Context) ([]GPU, error) {
	out, err := exec.CommandContext(ctx, "rocm-smi",
		"--json", "--showproductname", "--showuse", "--showmeminfo", "vram").Output()
	if err != nil {
		return nil, fmt.Errorf("rocm-smi query: %w", err)
	}
	return parseROCmSMI(out)
}

var reCardIndex = regexp.MustCompile(`(\d+)`)

func parseROCmSMI(out []byte) ([]GPU, error) {
	dec := json.NewDecoder(bytes.NewReader(out))
	dec.UseNumber()
	var top map[string]any
	if err := dec.Decode(&top); err != nil {
		return nil, fmt.Errorf("parse rocm-smi JSON: %w", err)
	}

	var gpus []GPU
	for key, value := range top {
		fields, ok := value.(map[string]any)
		if !ok {
			continue
		}
		name := stringField(fields, "Card Series")
		util := percentField(fields, "GPU use (%)")
		memUtil := percentField(fields, "Memory use (%)")
		total := bytesField(fields, "VRAM Total Memory (B)")
		used := bytesField(fields, "VRAM Total Used Memory (B)")
		if name == "" && util == Unknown && total == 0 {
			continue
		}
		idx := 0
		if m := reCardIndex.FindStringSubmatch(key); len(m) > 1 {
			idx, _ = strconv.Atoi(m[1])
		}
		gpus = append(gpus, GPU{
			Index:       idx,
			UUID:        stringField(fields, "GUID"),
			Name:        name,
			Vendor:      VendorAMD,
			UtilGPU:     util,
			UtilMemory:  memUtil,
			MemoryTotal: total,
			MemoryUsed:  used,
			MemoryFree:  safeSub(total, used),
		})
	}
	return gpus, nil
}

func stringField(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	return notNA(strings.TrimSpace(fmt.Sprint(v)))
}

func percentField(m map[string]any, key string) int {
	return toPercent(stringField(m, key))
}

func bytesField(m map[string]any, key string) uint64 {
	s := strings.ReplaceAll(stringField(m, key), ",", "")
	v := parseFloat(s)
	if v <= 0 {
		return 0
	}
	return uint64(v)
}

func parseFloat(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || v < 0 {
		return -1
	}
	return v
}

func parseInt(s string) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return v
}

func toPercent(s string) int {
	v := parseFloat(s)
	if v < 0 {
		return Unknown
	}
	return int(math.Round(v))
}

func notNA(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "n/a", "na", "unknown", "null":
		return ""
	default:
		return s
	}
}

func safeSub(total, used uint64) uint64 {
	if used > total {
		return 0
	}
	return total - used
}
