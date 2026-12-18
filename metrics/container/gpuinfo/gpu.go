// Package gpustat provides GPU utilization and memory statistics from inside a
// container, without cgo and without requiring any GPU vendor SDK headers.
//
// It combines several collectors (NVML loaded directly, vendor CLI tools,
// Linux sysfs) and returns one normalized record per physical GPU.
package gpuinfo

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Vendor identifies the GPU manufacturer.
type Vendor string

const (
	VendorNVIDIA  Vendor = "NVIDIA"
	VendorAMD     Vendor = "AMD"
	VendorIntel   Vendor = "Intel"
	VendorApple   Vendor = "Apple"
	VendorUnknown Vendor = "Unknown"
)

// Unknown is used for values a platform cannot report. Callers should treat
// any negative percentage or memory value as "not available".
const Unknown = -1

// GPU is one normalized GPU reading. All memory values are in bytes.
type GPU struct {
	Index         int    `json:"index"`
	UUID          string `json:"uuid,omitempty"`
	Name          string `json:"name"`
	Vendor        Vendor `json:"vendor"`
	UtilGPU       int    `json:"util_gpu_percent"`    // 0..100, Unknown if unavailable
	UtilMemory    int    `json:"util_memory_percent"` // 0..100, Unknown if unavailable
	MemoryTotal   uint64 `json:"memory_total_bytes"`
	MemoryUsed    uint64 `json:"memory_used_bytes"`
	MemoryFree    uint64 `json:"memory_free_bytes"`
	DriverVersion string `json:"driver_version,omitempty"`
	Source        string `json:"source"` // nvml, nvidia-smi, drm-sysfs, rocm-smi, system_profiler
}

// MemoryTotalGiB returns total VRAM in GiB (1024^3 bytes).
func (g GPU) MemoryTotalGiB() float64 { return float64(g.MemoryTotal) / (1 << 30) }

// MemoryUsedGiB returns used VRAM in GiB (1024^3 bytes).
func (g GPU) MemoryUsedGiB() float64 { return float64(g.MemoryUsed) / (1 << 30) }

// MemoryUsedPercent returns the fraction of VRAM in use, or Unknown.
func (g GPU) MemoryUsedPercent() int {
	if g.MemoryTotal == 0 {
		return Unknown
	}
	return int(g.MemoryUsed * 100 / g.MemoryTotal)
}

func (g GPU) String() string {
	util := "n/a"
	if g.UtilGPU >= 0 {
		util = fmt.Sprintf("%d%%", g.UtilGPU)
	}
	return fmt.Sprintf("%s #%d %s: GPU %s, VRAM %.2f/%.2f GiB (%s)",
		g.Vendor, g.Index, g.Name, util, g.MemoryUsedGiB(), g.MemoryTotalGiB(), g.Source)
}

// Collector is implemented by each platform/backend specific data source.
type Collector interface {
	Name() string
	Available() bool
	Collect(ctx context.Context) ([]GPU, error)
}

// DefaultTimeout caps how long any single collector may block.
const DefaultTimeout = 3 * time.Second

// Report contains merged GPU readings and the errors of collectors that failed.
type Report struct {
	GPUs   []GPU             `json:"gpus"`
	Errors map[string]string `json:"errors,omitempty"`
}

// Collect gathers statistics with the platform's default collectors.
func Collect(ctx context.Context) ([]GPU, error) {
	r := CollectDetailed(ctx)
	if len(r.GPUs) == 0 && len(r.Errors) > 0 {
		errs := make([]error, 0, len(r.Errors))
		for source, msg := range r.Errors {
			errs = append(errs, fmt.Errorf("%s: %s", source, msg))
		}
		return nil, errors.Join(errs...)
	}
	return r.GPUs, nil
}

// CollectDetailed is like Collect but keeps per-collector failures.
func CollectDetailed(ctx context.Context) Report {
	return CollectDetailedWith(ctx, DefaultCollectors(), DefaultTimeout)
}

// CollectDetailedWith runs the supplied collectors concurrently, then merges
// their results. Earlier collectors in the slice win when the same GPU is
// reported more than once.
func CollectDetailedWith(ctx context.Context, collectors []Collector, timeout time.Duration) Report {
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	type outcome struct {
		gpus []GPU
		err  error
	}
	results := make([]outcome, len(collectors))
	var wg sync.WaitGroup

	for i, c := range collectors {
		if c == nil || !c.Available() {
			continue
		}
		wg.Add(1)
		go func(i int, c Collector) {
			defer wg.Done()
			defer func() {
				if p := recover(); p != nil {
					results[i].err = fmt.Errorf("panic: %v", p)
				}
			}()
			cctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			results[i].gpus, results[i].err = c.Collect(cctx)
		}(i, c)
	}
	wg.Wait()

	report := Report{Errors: map[string]string{}}
	seen := make(map[string]bool)
	for i, c := range collectors {
		if c == nil {
			continue
		}
		if err := results[i].err; err != nil {
			report.Errors[c.Name()] = err.Error()
		}
		for _, g := range results[i].gpus {
			g.Source = c.Name()
			key := dedupKey(g)
			if seen[key] {
				continue
			}
			seen[key] = true
			report.GPUs = append(report.GPUs, g)
		}
	}

	sort.SliceStable(report.GPUs, func(i, j int) bool {
		if report.GPUs[i].Vendor != report.GPUs[j].Vendor {
			return report.GPUs[i].Vendor < report.GPUs[j].Vendor
		}
		return report.GPUs[i].Index < report.GPUs[j].Index
	})
	if len(report.Errors) == 0 {
		report.Errors = nil
	}
	return report
}

func dedupKey(g GPU) string {
	id := g.UUID
	if id == "" {
		id = fmt.Sprintf("%d:%s", g.Index, strings.ToLower(g.Name))
	}
	return string(g.Vendor) + "|" + id
}

func cString(b []byte) string {
	if i := strings.IndexByte(string(b), 0); i >= 0 {
		b = b[:i]
	}
	return strings.TrimSpace(string(b))
}
