package gpuinfo

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// collectNVIDIA 用 nvidia-smi 读取所有 NVIDIA GPU。
// nvidia-smi 在 Windows / Linux / WSL 上都存在，且是唯一能在这些平台上
// 同时给出“GPU 使用率 + 显存总量 + 已用显存”的免 cgo 途径。
func collectNVIDIA() ([]GPU, error) {
	exe, err := findNvidiaSMI()
	if err != nil {
		return nil, err
	}

	const query = "index,name,utilization.gpu,memory.total,memory.used,driver_version"
	out, err := runCommand(5*time.Second, exe,
		"--query-gpu="+query,
		"--format=csv,noheader,nounits",
	)
	if err != nil {
		return nil, fmt.Errorf("nvidia-smi: %w", err)
	}

	r := csv.NewReader(strings.NewReader(string(out)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.TrimLeadingSpace = true

	var gpus []GPU
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("解析 nvidia-smi 输出: %w", err)
		}
		if len(rec) < 5 {
			continue
		}

		g := GPU{
			Name:      strings.TrimSpace(rec[1]),
			Vendor:    VendorNVIDIA,
			UtilAvail: Unsupported,
			VRAMAvail: Unsupported,
			Source:    "nvidia-smi",
		}
		if len(rec) >= 6 {
			g.DriverVersion = strings.TrimSpace(rec[5])
		}

		if v, err := parseNum(rec[2]); err == nil {
			g.Utilization = clampPercent(v)
			g.UtilAvail = Available
		} else {
			g.UtilAvail = Failed
		}

		totalMiB, tErr := parseNum(rec[3])
		usedMiB, uErr := parseNum(rec[4])
		const MiB = 1024 * 1024
		switch {
		case tErr == nil && uErr == nil:
			g.VRAMTotal = uint64(totalMiB * MiB)
			g.VRAMUsed = uint64(usedMiB * MiB)
			if g.VRAMUsed > g.VRAMTotal {
				g.VRAMUsed = g.VRAMTotal
			}
			g.VRAMAvail = Available
		case tErr == nil:
			g.VRAMTotal = uint64(totalMiB * MiB)
			g.VRAMAvail = Partial
			g.Note = "nvidia-smi 未返回已用显存（WDDM 下常见）"
		default:
			g.VRAMAvail = Failed
		}

		gpus = append(gpus, g)
	}

	if len(gpus) == 0 {
		return nil, errors.New("nvidia-smi 未返回任何 GPU")
	}
	return gpus, nil
}

func findNvidiaSMI() (string, error) {
	if p, err := exec.LookPath("nvidia-smi"); err == nil {
		return p, nil
	}
	for _, p := range nvidiaSMICandidates() {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", errors.New("未找到 nvidia-smi（机器可能没有 NVIDIA GPU 或驱动未安装）")
}
