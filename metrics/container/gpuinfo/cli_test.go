package gpuinfo

import (
	"testing"
)

func TestParseNvidiaSMI(t *testing.T) {
	out := []byte(`0, GPU-aaaa, NVIDIA A100-SXM4-40GB, 37, 12, 40960, 15360, 25600, 535.104.05
1, GPU-bbbb, NVIDIA RTX 4090, 0, 0, 24564, 512, 24052, 535.104.05
`)
	gpus, err := parseNvidiaSMI(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 2 {
		t.Fatalf("want 2 GPUs, got %d", len(gpus))
	}
	if gpus[0].UtilGPU != 37 || gpus[0].UtilMemory != 12 {
		t.Fatalf("bad utilization: %+v", gpus[0])
	}
	if gpus[0].MemoryTotal != 40960*(1<<20) || gpus[0].MemoryUsed != 15360*(1<<20) {
		t.Fatalf("bad memory conversion: %+v", gpus[0])
	}
	if gpus[0].UUID != "GPU-aaaa" || gpus[0].Vendor != VendorNVIDIA {
		t.Fatalf("bad identity: %+v", gpus[0])
	}
}

func TestParseROCmSMI(t *testing.T) {
	out := []byte(`{
  "card0": {
    "Card Series": "Radeon RX 7900 XT",
    "GPU use (%)": "42",
    "Memory use (%)": "10",
    "VRAM Total Memory (B)": "21458059264",
    "VRAM Total Used Memory (B)": "27856896",
    "GUID": "1234"
  },
  "card1": {
    "Card Series": "AMD Instinct MI300X",
    "GPU use (%)": "N/A",
    "VRAM Total Memory (B)": "205822885888",
    "VRAM Total Used Memory (B)": "830152704"
  }
}`)
	gpus, err := parseROCmSMI(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 2 {
		t.Fatalf("want 2 GPUs, got %d", len(gpus))
	}
	if gpus[0].Index != 0 || gpus[1].Index != 1 {
		t.Fatalf("bad indices: %+v", gpus)
	}
	if gpus[0].UtilGPU != 42 || gpus[0].UtilMemory != 10 {
		t.Fatalf("bad utilization: %+v", gpus[0])
	}
	if gpus[0].MemoryTotal != 21458059264 || gpus[0].MemoryUsed != 27856896 {
		t.Fatalf("bad memory: %+v", gpus[0])
	}
	if gpus[1].UtilGPU != Unknown {
		t.Fatalf("N/A should map to Unknown, got %d", gpus[1].UtilGPU)
	}
}

func TestMemoryUsedPercent(t *testing.T) {
	g := GPU{MemoryTotal: 200, MemoryUsed: 50}
	if got := g.MemoryUsedPercent(); got != 25 {
		t.Fatalf("want 25, got %d", got)
	}
	if got := (GPU{}).MemoryUsedPercent(); got != Unknown {
		t.Fatalf("want Unknown, got %d", got)
	}
}
