//go:build linux || windows

package gpuinfo

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// nvmlMemory mirrors nvmlMemory_t: total, free, used (all unsigned long long).
type nvmlMemory struct {
	Total uint64
	Free  uint64
	Used  uint64
}

// nvmlUtilization mirrors nvmlUtilization_t: gpu and memory (both unsigned int).
type nvmlUtilization struct {
	GPU    uint32
	Memory uint32
}

type nvmlAPI struct {
	init      uintptr
	getCount  uintptr
	getHandle uintptr
	getName   uintptr
	getUUID   uintptr
	getUtil   uintptr
	getMem    uintptr
	getDriver uintptr
}

type nvmlCollector struct {
	once sync.Once
	mu   sync.Mutex // NVML init/shutdown and queries are serialized
	ok   bool
	err  error
	api  nvmlAPI
}

func newNVMLCollector() Collector { return &nvmlCollector{} }

func (c *nvmlCollector) Name() string { return "nvml" }

func (c *nvmlCollector) Available() bool {
	c.init()
	return c.ok
}

func (c *nvmlCollector) init() {
	c.once.Do(func() {
		lib, err := nvmlOpenLibrary()
		if err != nil {
			c.err = fmt.Errorf("load NVML library: %w", err)
			return
		}

		syms := map[string]uintptr{}
		needed := []struct {
			key   string
			names []string
		}{
			{"init", []string{"nvmlInit_v2", "nvmlInit"}},
			{"getCount", []string{"nvmlDeviceGetCount_v2", "nvmlDeviceGetCount"}},
			{"getHandle", []string{"nvmlDeviceGetHandleByIndex_v2", "nvmlDeviceGetHandleByIndex"}},
			{"getName", []string{"nvmlDeviceGetName"}},
			{"getUUID", []string{"nvmlDeviceGetUUID"}},
			{"getUtil", []string{"nvmlDeviceGetUtilizationRates"}},
			{"getMem", []string{"nvmlDeviceGetMemoryInfo"}},
			{"getDriver", []string{"nvmlSystemGetDriverVersion"}},
		}
		for _, n := range needed {
			var loaded uintptr
			var loadErr error
			for _, name := range n.names {
				loaded, loadErr = nvmlLoadSymbol(lib, name)
				if loadErr == nil {
					break
				}
			}
			if loadErr != nil {
				c.err = fmt.Errorf("resolve %s: %w", n.key, loadErr)
				return
			}
			syms[n.key] = loaded
		}

		c.api = nvmlAPI{
			init:      syms["init"],
			getCount:  syms["getCount"],
			getHandle: syms["getHandle"],
			getName:   syms["getName"],
			getUUID:   syms["getUUID"],
			getUtil:   syms["getUtil"],
			getMem:    syms["getMem"],
			getDriver: syms["getDriver"],
		}
		if rc := c.call(c.api.init); rc != 0 {
			c.err = fmt.Errorf("nvmlInit failed with code %d", rc)
			return
		}
		c.ok = true
	})
}

func (c *nvmlCollector) call(fn uintptr, args ...uintptr) uint32 {
	r, _, _ := purego.SyscallN(fn, args...)
	return uint32(r)
}

func (c *nvmlCollector) Collect(ctx context.Context) ([]GPU, error) {
	c.init()
	if !c.ok {
		return nil, c.err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var count uint32
	if rc := c.call(c.api.getCount, uintptr(unsafe.Pointer(&count))); rc != 0 {
		return nil, fmt.Errorf("nvmlDeviceGetCount: code %d", rc)
	}

	driverBuf := make([]byte, 80)
	c.call(c.api.getDriver, uintptr(unsafe.Pointer(&driverBuf[0])), uintptr(len(driverBuf)))
	driver := cString(driverBuf)
	runtime.KeepAlive(driverBuf)

	gpus := make([]GPU, 0, count)
	for i := uint32(0); i < count; i++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var dev uintptr
		if rc := c.call(c.api.getHandle, uintptr(i), uintptr(unsafe.Pointer(&dev))); rc != 0 {
			continue
		}

		nameBuf := make([]byte, 64)
		c.call(c.api.getName, dev, uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(len(nameBuf)))
		name := cString(nameBuf)
		runtime.KeepAlive(nameBuf)

		uuidBuf := make([]byte, 80)
		c.call(c.api.getUUID, dev, uintptr(unsafe.Pointer(&uuidBuf[0])), uintptr(len(uuidBuf)))
		uuid := cString(uuidBuf)
		runtime.KeepAlive(uuidBuf)

		var mem nvmlMemory
		var util nvmlUtilization
		c.call(c.api.getMem, dev, uintptr(unsafe.Pointer(&mem)))
		runtime.KeepAlive(&mem)
		c.call(c.api.getUtil, dev, uintptr(unsafe.Pointer(&util)))
		runtime.KeepAlive(&util)

		gpus = append(gpus, GPU{
			Index:         int(i),
			UUID:          uuid,
			Name:          name,
			Vendor:        VendorNVIDIA,
			UtilGPU:       int(util.GPU),
			UtilMemory:    int(util.Memory),
			MemoryTotal:   mem.Total,
			MemoryUsed:    mem.Used,
			MemoryFree:    mem.Free,
			DriverVersion: driver,
			Source:        "nvml",
		})
	}
	return gpus, nil
}
