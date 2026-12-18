//go:build linux

package gpuinfo

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var drmCardRe = regexp.MustCompile(`^card[0-9]+$`)

// collectPlatform 从 DRM sysfs 读取 AMD / Intel 等走开源驱动的 GPU。
// NVIDIA 闭源驱动不在 DRM 里暴露完整指标，所以由 nvidia-smi 负责。
func collectPlatform(skipNVIDIA bool) ([]GPU, error) {
	matches, err := filepath.Glob("/sys/class/drm/card[0-9]*")
	if err != nil {
		return nil, err
	}

	var gpus []GPU
	for _, card := range matches {
		if !drmCardRe.MatchString(filepath.Base(card)) {
			continue
		}
		dev := filepath.Join(card, "device")

		vendorPCI, _ := readFileTrim(filepath.Join(dev, "vendor"))
		vendor := vendorFromPCI(vendorPCI)
		if skipNVIDIA && vendor == VendorNVIDIA {
			continue
		}

		deviceID, _ := readFileTrim(filepath.Join(dev, "device"))
		name := firstNonEmpty(
			readFileTrimOrEmpty(filepath.Join(dev, "product_name")),
			readFileTrimOrEmpty(filepath.Join(dev, "name")),
			readFileTrimOrEmpty(filepath.Join(dev, "label")),
		)
		if name == "" {
			name = fmt.Sprintf("PCI %s:%s", vendorPCI, deviceID)
		}

		g := GPU{
			Name:      name,
			Vendor:    vendor,
			UtilAvail: Unsupported,
			VRAMAvail: Unsupported,
			Source:    "sysfs",
		}

		if busy, ok := readFloatFile(filepath.Join(dev, "gpu_busy_percent")); ok {
			g.Utilization = clampPercent(busy)
			g.UtilAvail = Available
		}

		total, totOK := readUintFile(filepath.Join(dev, "mem_info_vram_total"))
		used, usedOK := readUintFile(filepath.Join(dev, "mem_info_vram_used"))
		if !totOK {
			total, totOK = readUintFile(filepath.Join(dev, "mem_info_vis_vram_total"))
		}
		if !usedOK {
			used, usedOK = readUintFile(filepath.Join(dev, "mem_info_vis_vram_used"))
		}

		switch {
		case totOK && usedOK:
			g.VRAMTotal, g.VRAMUsed = total, used
			if g.VRAMUsed > g.VRAMTotal {
				g.VRAMUsed = g.VRAMTotal
			}
			g.VRAMAvail = Available
		case totOK:
			g.VRAMTotal = total
			g.VRAMAvail = Partial
			g.Note = "驱动只暴露了总显存，未暴露已用显存"
		}

		gpus = append(gpus, g)
	}

	if len(gpus) == 0 {
		return nil, fmt.Errorf("未从 /sys/class/drm 读到 GPU")
	}
	return gpus, nil
}

func readFileTrimOrEmpty(path string) string {
	s, _ := readFileTrim(path)
	return s
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
