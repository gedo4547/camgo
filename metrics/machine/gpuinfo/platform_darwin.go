//go:build darwin

package gpuinfo

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// macOS 没有免 cgo 的 Metal/IOKit 绑定。这里用两个系统自带命令组合：
// system_profiler 拿型号与显存规格，ioreg 的 IOAccelerator 拿实时利用率和占用。
// Apple Silicon 使用统一内存，“显存总量”只能近似为系统物理内存，会标记 Partial。
func collectPlatform(skipNVIDIA bool) ([]GPU, error) {
	out, err := runCommand(15*time.Second, "system_profiler", "SPDisplaysDataType", "-json")
	if err != nil {
		return nil, err
	}

	var root struct {
		SPDisplaysDataType []map[string]any `json:"SPDisplaysDataType"`
	}
	if err := json.Unmarshal(out, &root); err != nil {
		return nil, fmt.Errorf("解析 system_profiler 输出: %w", err)
	}

	var gpus []GPU
	for _, item := range root.SPDisplaysDataType {
		name := stringField(item, "_name")
		if name == "" || strings.EqualFold(name, "Displays") {
			continue
		}
		if _, isDisplay := item["spdisplays_display-product-id"]; isDisplay {
			continue
		}
		vendor := vendorFromDarwin(item, name)
		if skipNVIDIA && vendor == VendorNVIDIA {
			continue
		}

		g := GPU{
			Name:      name,
			Vendor:    vendor,
			Source:    "system_profiler",
			UtilAvail: Unsupported,
			VRAMAvail: Unsupported,
		}

		total, ok := parseHumanBytes(firstStringField(item, "VRAM", "spdisplays_vram", "spdisplays_vram_dynamic"))
		if ok {
			g.VRAMTotal = total
		}
		if !ok && vendor == VendorApple {
			if b, err := runCommand(3*time.Second, "sysctl", "-n", "hw.memsize"); err == nil {
				if n, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64); err == nil {
					g.VRAMTotal = n
					g.Note = "Apple 统一内存：总量近似为系统物理内存"
				}
			}
		}
		if g.VRAMTotal > 0 && g.Note == "" {
			g.Note = "系统报告只提供显存规格，不包含实时占用"
		}
		if g.VRAMTotal > 0 {
			g.VRAMAvail = Partial
		}
		gpus = append(gpus, g)
	}

	stats, err := collectIOAcceleratorStats()
	if err == nil {
		for i := range gpus {
			if i >= len(stats) {
				break
			}
			if stats[i].util >= 0 {
				gpus[i].Utilization = clampPercent(stats[i].util)
				gpus[i].UtilAvail = Available
			}
			if stats[i].used > 0 {
				gpus[i].VRAMUsed = stats[i].used
				if gpus[i].VRAMTotal > 0 && gpus[i].VRAMUsed > gpus[i].VRAMTotal {
					gpus[i].VRAMUsed = gpus[i].VRAMTotal
				}
				gpus[i].VRAMAvail = Partial
				if gpus[i].Note == "" {
					gpus[i].Note = "ioreg 的占用值为近似值（统一内存）"
				}
			}
		}
	}

	if len(gpus) == 0 {
		return nil, fmt.Errorf("未从 system_profiler 读到 GPU")
	}
	return gpus, nil
}

type ioStat struct {
	util float64
	used uint64
}

var (
	reIOUtil    = regexp.MustCompile(`"Device Utilization %"\s*=\s*([0-9]+(?:\.[0-9]+)?)`)
	reIOUsed    = regexp.MustCompile(`"In use system memory"\s*=\s*([0-9]+)`)
	reIOUsedAlt = regexp.MustCompile(`"VRAM used"\s*=\s*([0-9]+)`)
)

func collectIOAcceleratorStats() ([]ioStat, error) {
	out, err := runCommand(10*time.Second, "ioreg", "-r", "-c", "IOAccelerator", "-l", "-w", "0")
	if err != nil {
		return nil, err
	}

	var stats []ioStat
	var current strings.Builder
	flush := func() {
		block := current.String()
		current.Reset()
		if !strings.Contains(block, "PerformanceStatistics") {
			return
		}
		s := ioStat{util: -1}
		if m := reIOUtil.FindStringSubmatch(block); m != nil {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				s.util = v
			}
		}
		used := reIOUsed.FindStringSubmatch(block)
		if used == nil {
			used = reIOUsedAlt.FindStringSubmatch(block)
		}
		if used != nil {
			if v, err := strconv.ParseUint(used[1], 10, 64); err == nil {
				s.used = v
			}
		}
		if s.util >= 0 || s.used > 0 {
			stats = append(stats, s)
		}
	}

	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "+-o ") {
			flush()
		}
		current.WriteString(line)
		current.WriteByte('\n')
	}
	flush()
	return stats, nil
}

func stringField(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func firstStringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v := stringField(m, k); v != "" {
			return v
		}
	}
	return ""
}

func vendorFromDarwin(item map[string]any, name string) Vendor {
	v := strings.ToLower(firstStringField(item, "spdisplays_vendor", "sppci_vendor", "vendor"))
	n := strings.ToLower(name)
	switch {
	case strings.Contains(v, "apple") || strings.HasPrefix(n, "apple"):
		return VendorApple
	case strings.Contains(v, "nvidia") || strings.Contains(n, "nvidia") || strings.Contains(n, "geforce"):
		return VendorNVIDIA
	case strings.Contains(v, "amd") || strings.Contains(v, "ati") || strings.Contains(n, "radeon"):
		return VendorAMD
	case strings.Contains(v, "intel") || strings.Contains(n, "intel"):
		return VendorIntel
	default:
		return VendorUnknown
	}
}
