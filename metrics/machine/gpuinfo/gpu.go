package gpuinfo

// Package gpuinfo 以纯 Go（不使用 cgo）方式读取本机 GPU 的实时使用率、
// 显存总量和已用显存，支持一块物理机上的多块 GPU。
//
// 数据来源按优先级排列：
//   - NVIDIA（Windows / Linux / WSL）：nvidia-smi
//   - Linux：/sys/class/drm/card*/device 的 DRM sysfs
//   - Windows：显示适配器注册表 + PDH 性能计数器（与任务管理器同源）
//   - macOS：system_profiler + ioreg
//
// 由于各平台暴露的能力不同，GPU 结构体里的 UtilAvail / VRAMAvail 会明确
// 标记该字段是 Available / Partial / Unsupported / Failed，调用方可以据此
// 决定是展示数值还是展示 “-”，不要简单地把 0 当成“没有数据”。

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Vendor 显卡厂商。
type Vendor uint8

const (
	VendorUnknown Vendor = iota
	VendorNVIDIA
	VendorAMD
	VendorIntel
	VendorApple
)

func (v Vendor) String() string {
	switch v {
	case VendorNVIDIA:
		return "NVIDIA"
	case VendorAMD:
		return "AMD"
	case VendorIntel:
		return "Intel"
	case VendorApple:
		return "Apple"
	default:
		return "Unknown"
	}
}

// Availability 标记某个指标在这个平台/驱动上的可用程度。
type Availability uint8

const (
	Available   Availability = iota // 数值可信
	Partial                         // 部分可信（例如 Apple 统一内存的近似值）
	Unsupported                     // 平台或驱动不提供
	Failed                          // 提供了但读取失败
)

func (a Availability) String() string {
	switch a {
	case Available:
		return "ok"
	case Partial:
		return "partial"
	case Unsupported:
		return "unsupported"
	default:
		return "failed"
	}
}

// GPU 是一块物理 GPU 的一次采样结果。显存单位统一为字节。
type GPU struct {
	Index         int
	Name          string
	Vendor        Vendor
	Utilization   float64 // 百分比，0~100
	UtilAvail     Availability
	VRAMTotal     uint64 // 总显存，字节
	VRAMUsed      uint64 // 已用显存，字节
	VRAMAvail     Availability
	DriverVersion string
	Source        string // nvidia-smi / sysfs / wddm / ioreg
	Note          string // 平台相关的补充说明，可为空
}

func (g GPU) String() string {
	util := "-"
	if g.UtilAvail == Available || g.UtilAvail == Partial {
		util = fmt.Sprintf("%.1f%%", g.Utilization)
	}
	vram := "-"
	if g.VRAMAvail == Available || g.VRAMAvail == Partial {
		vram = fmt.Sprintf("%s / %s", formatBytes(g.VRAMUsed), formatBytes(g.VRAMTotal))
	}
	return fmt.Sprintf("#%d %s [%s] 使用率:%s 显存:%s 来源:%s",
		g.Index, g.Name, g.Vendor, util, vram, g.Source)
}

// GetGPUs 返回当前物理机上所有 GPU 的一次采样。
// 只要拿到了任意一块 GPU 就返回 nil error；单个数据源失败不算整体失败。
func GetGPUs() ([]GPU, error) {
	gpus, _ := collectAll()
	if len(gpus) == 0 {
		return nil, errors.New("gpuinfo: 未检测到 GPU")
	}
	return gpus, nil
}

// GetGPUsWithErrors 与 GetGPUs 相同，但额外返回各数据源的诊断信息，
// 便于排查“某个字段为什么是 Unsupported”。
func GetGPUsWithErrors() ([]GPU, []error) {
	return collectAll()
}

func collectAll() ([]GPU, []error) {
	var errs []error

	smi, err := collectNVIDIA()
	if err != nil {
		errs = append(errs, err)
	}

	other, err := collectPlatform(len(smi) > 0)
	if err != nil {
		errs = append(errs, err)
	}

	gpus := make([]GPU, 0, len(smi)+len(other))
	gpus = append(gpus, smi...)
	gpus = append(gpus, other...)
	for i := range gpus {
		gpus[i].Index = i // 统一重新编号，调用方不必关心各后端自己的编号
	}
	return gpus, errs
}

// ---------- 通用工具 ----------

func runCommand(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("%s 执行超时", name)
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("%s: %w: %s", name, err, msg)
		}
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return stdout.Bytes(), nil
}

// parseNum 兼容 nvidia-smi 的 nounits 输出，并把 "12 %"、"1,024 MiB" 等形式归一化。
func parseNum(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(strings.TrimSuffix(s, "%")), "MiB"))
	s = strings.TrimSpace(strings.TrimSuffix(s, "MB"))
	if s == "" || strings.ContainsAny(s, "[]") || strings.Contains(strings.ToUpper(s), "NA") {
		return 0, fmt.Errorf("无效数值 %q", s)
	}
	return strconv.ParseFloat(s, 64)
}

func readFileTrim(path string) (string, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(b)), true
}

func readUintFile(path string) (uint64, bool) {
	s, ok := readFileTrim(path)
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 10, 64)
	return v, err == nil
}

func readFloatFile(path string) (float64, bool) {
	s, ok := readFileTrim(path)
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

func clampPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func formatBytes(b uint64) string {
	if b == 0 {
		return "0 B"
	}
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	f, i := float64(b), 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", b)
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}

func vendorFromPCI(vendor string) Vendor {
	switch strings.ToLower(strings.TrimSpace(vendor)) {
	case "0x10de":
		return VendorNVIDIA
	case "0x1002":
		return VendorAMD
	case "0x8086":
		return VendorIntel
	case "0x106b":
		return VendorApple
	default:
		return VendorUnknown
	}
}

// vendorFromDeviceID 解析 Windows 的 "PCI\\VEN_10DE&DEV_...."。
func vendorFromDeviceID(id string) Vendor {
	upper := strings.ToUpper(id)
	i := strings.Index(upper, "VEN_")
	if i < 0 || len(upper) < i+8 {
		return VendorUnknown
	}
	return vendorFromPCI("0x" + upper[i+4:i+8])
}

// parseHumanBytes 解析 "8 GB" / "1536 MB" / "1.5 GiB" 这类字符串。
func parseHumanBytes(s string) (uint64, bool) {
	fields := strings.Fields(strings.ReplaceAll(strings.TrimSpace(s), ",", ""))
	if len(fields) < 2 {
		return 0, false
	}
	v, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || v < 0 {
		return 0, false
	}
	unit := strings.ToUpper(fields[1])
	var mul float64
	switch {
	case strings.HasPrefix(unit, "K"):
		mul = 1 << 10
	case strings.HasPrefix(unit, "M"):
		mul = 1 << 20
	case strings.HasPrefix(unit, "G"):
		mul = 1 << 30
	case strings.HasPrefix(unit, "T"):
		mul = 1 << 40
	default:
		mul = 1
	}
	return uint64(v * mul), true
}

func nvidiaSMICandidates() []string {
	var out []string
	switch runtime.GOOS {
	case "windows":
		roots := []string{os.Getenv("SystemRoot"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")}
		for _, root := range roots {
			if root == "" {
				continue
			}
			out = append(out,
				filepath.Join(root, "System32", "nvidia-smi.exe"),
				filepath.Join(root, "NVIDIA Corporation", "NVSMI", "nvidia-smi.exe"),
			)
		}
	case "linux":
		out = append(out, "/usr/bin/nvidia-smi", "/usr/local/bin/nvidia-smi")
	}
	return out
}
