//go:build linux

package gpuinfo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// drmSysFSCollector reads the kernel DRM sysfs interface. It needs no GPU
// tools and no special privileges, only /sys/class/drm to be mounted.
type drmSysFSCollector struct{}

const drmRoot = "/sys/class/drm"

func (c *drmSysFSCollector) Name() string { return "drm-sysfs" }

func (c *drmSysFSCollector) Available() bool {
	st, err := os.Stat(drmRoot)
	return err == nil && st.IsDir()
}

func (c *drmSysFSCollector) Collect(ctx context.Context) ([]GPU, error) {
	entries, err := os.ReadDir(drmRoot)
	if err != nil {
		return nil, err
	}

	var gpus []GPU
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "card") {
			continue
		}
		m := reCardIndex.FindStringSubmatch(name)
		if len(m) < 2 {
			continue
		}
		idx, _ := strconv.Atoi(m[1])

		devDir := filepath.Join(drmRoot, name, "device")
		if st, err := os.Stat(devDir); err != nil || !st.IsDir() {
			continue
		}

		util := readIntFile(filepath.Join(devDir, "gpu_busy_percent"))
		total := readUintFile(filepath.Join(devDir, "mem_info_vram_total"))
		used := readUintFile(filepath.Join(devDir, "mem_info_vram_used"))
		if util == Unknown && total == 0 {
			continue
		}

		vendor := detectPCIVendor(devDir)
		model := readTrimmedFile(filepath.Join(devDir, "product_name"))
		if model == "" {
			deviceID := readTrimmedFile(filepath.Join(devDir, "device"))
			model = fmt.Sprintf("%s GPU %s", vendor, deviceID)
		}

		uuid := ""
		if target, err := os.Readlink(devDir); err == nil {
			addr := filepath.Base(target)
			if strings.Contains(addr, ":") {
				uuid = addr
			}
		}

		gpus = append(gpus, GPU{
			Index:       idx,
			UUID:        uuid,
			Name:        model,
			Vendor:      vendor,
			UtilGPU:     util,
			UtilMemory:  Unknown, // not exposed by DRM sysfs
			MemoryTotal: total,
			MemoryUsed:  used,
			MemoryFree:  safeSub(total, used),
		})
	}
	return gpus, nil
}

func detectPCIVendor(devDir string) Vendor {
	switch strings.ToLower(readTrimmedFile(filepath.Join(devDir, "vendor"))) {
	case "0x1002":
		return VendorAMD
	case "0x8086":
		return VendorIntel
	case "0x10de":
		return VendorNVIDIA
	default:
		return VendorUnknown
	}
}

func readTrimmedFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readIntFile(path string) int {
	s := readTrimmedFile(path)
	if s == "" {
		return Unknown
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return Unknown
	}
	return v
}

func readUintFile(path string) uint64 {
	s := readTrimmedFile(path)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return v
}
