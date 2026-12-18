//go:build windows

package gpuinfo

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Windows 没有免 cgo 的 DXGI/NVML 绑定，因此这里读取任务管理器使用的同一批
// GPU 性能数据（WMI 的 Win32_PerfFormattedData_GPUPerformanceCounters_* 类，
// 与 PDH 计数器同源）。实例名形如：
//
//	pid_17408_luid_0x00000000_0x0000F3A8_phys_0_eng_0_engtype_3D
//	luid_0x00000000_0x0000F3A8_phys_0
//
// phys 是物理适配器序号，luid 用来区分共享同一 phys 的虚拟显示适配器
// （例如向日葵/Parsec 的虚拟显示器），因此按 (phys, luid) 聚合。
const winPowerShell = `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$ErrorActionPreference = 'SilentlyContinue'
$out = [ordered]@{ Adapters=@(); Engines=@(); LocalAdapter=@(); AdapterMem=@(); ProcessMem=@(); WMI=@() }
$base = 'HKLM:\SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}'
Get-ChildItem -Path $base -ErrorAction SilentlyContinue | Where-Object { $_.PSChildName -match '^\d{4}$' } | ForEach-Object {
  $k = $_
  $desc = [string]$k.GetValue('DriverDesc','')
  if ($desc -match 'Basic Render|Basic Display|Remote Desktop|Hyper-V') { return }
  $vram = [uint64]0
  try {
    $v = $k.GetValue('HardwareInformation.qwMemorySize', 0)
    if ($null -ne $v) { $vram = [uint64]$v }
  } catch { }
  $out.Adapters += [pscustomobject]@{
    Index         = [int]$k.PSChildName
    Name          = $desc
    DeviceID      = [string]$k.GetValue('MatchingDeviceId','')
    DriverVersion = [string]$k.GetValue('DriverVersion','')
    VRAMTotal     = $vram
  }
}
$out.WMI = @(Get-CimInstance Win32_VideoController -ErrorAction SilentlyContinue | ForEach-Object {
  [pscustomobject]@{
    Name          = [string]$_.Name
    AdapterRAM    = [uint64]$_.AdapterRAM
    DriverVersion = [string]$_.DriverVersion
  }
})
function Add-Rows([string]$class, [string]$field, [string]$prop) {
  try {
    $rows = @(Get-CimInstance $class -ErrorAction SilentlyContinue)
    $out.$field = @($rows | ForEach-Object {
      [pscustomobject]@{ Path=[string]$_.Name; Value=[double]$_.$prop }
    })
  } catch { }
}
Add-Rows 'Win32_PerfFormattedData_GPUPerformanceCounters_GPULocalAdapterMemory' 'LocalAdapter' 'LocalUsage'
Add-Rows 'Win32_PerfFormattedData_GPUPerformanceCounters_GPUAdapterMemory'      'AdapterMem'   'DedicatedUsage'
Add-Rows 'Win32_PerfFormattedData_GPUPerformanceCounters_GPUProcessMemory'      'ProcessMem'   'LocalUsage'

# UtilizationPercentage 这个格式化计数器在部分 Windows 版本上恒为 0，
# 因此用原始 RunningTime 做两次采样：忙碌时间差 / 经过时间差 = 利用率。
function Get-RawEngine {
  @(Get-CimInstance Win32_PerfRawData_GPUPerformanceCounters_GPUEngine -ErrorAction SilentlyContinue | ForEach-Object {
    [pscustomobject]@{
      Name        = [string]$_.Name
      RunningTime = [double]$_.RunningTime
      Stamp       = [double]$_.Timestamp_Sys100NS
    }
  })
}
$eng1 = Get-RawEngine
Start-Sleep -Milliseconds 250
$eng2 = Get-RawEngine
$first = @{}
foreach ($e in $eng1) { $first[$e.Name] = $e }
foreach ($e in $eng2) {
  if (-not $first.ContainsKey($e.Name)) { continue }
  $a = $first[$e.Name]
  $dt = $e.Stamp - $a.Stamp
  if ($dt -le 0) { continue }
  $pct = 100.0 * ($e.RunningTime - $a.RunningTime) / $dt
  if ($pct -lt 0) { $pct = 0 }
  $out.Engines += [pscustomobject]@{ Path=[string]$e.Name; Value=[double]$pct }
}
if ($out.Engines.Count -eq 0) {
  Add-Rows 'Win32_PerfFormattedData_GPUPerformanceCounters_GPUEngine' 'Engines' 'UtilizationPercentage'
}

# 极少数系统未注册上述 WMI 性能类，退回 PDH 计数器。
if ($out.Engines.Count -eq 0 -and $out.LocalAdapter.Count -eq 0) {
  $paths = @(
    '\GPU Engine(*)\Utilization Percentage',
    '\GPU Local Adapter Memory(*)\Local Usage',
    '\GPU Adapter Memory(*)\Dedicated Usage',
    '\GPU Process Memory(*)\Local Usage'
  )
  try {
    $s = Get-Counter -Counter $paths -ErrorAction Stop
    foreach ($sample in $s.CounterSamples) {
      $p = [string]$sample.Path
      $o = [pscustomobject]@{ Path=$p; Value=[double]$sample.CookedValue }
      if ($p -match 'gpu engine\(')                  { $out.Engines += $o }
      elseif ($p -match 'gpu local adapter memory\('){ $out.LocalAdapter += $o }
      elseif ($p -match 'gpu adapter memory\(')      { $out.AdapterMem += $o }
      elseif ($p -match 'gpu process memory\(')      { $out.ProcessMem += $o }
    }
  } catch { }
}
$out | ConvertTo-Json -Depth 6 -Compress
`

type winSample struct {
	Path  string  `json:"Path"`
	Value float64 `json:"Value"`
}

type winAdapter struct {
	Index         int    `json:"Index"`
	Name          string `json:"Name"`
	DeviceID      string `json:"DeviceID"`
	DriverVersion string `json:"DriverVersion"`
	VRAMTotal     uint64 `json:"VRAMTotal"`
}

type winWMIAdapter struct {
	Name          string `json:"Name"`
	AdapterRAM    uint64 `json:"AdapterRAM"`
	DriverVersion string `json:"DriverVersion"`
}

type winSnapshot struct {
	Adapters     []winAdapter    `json:"Adapters"`
	Engines      []winSample     `json:"Engines"`
	LocalAdapter []winSample     `json:"LocalAdapter"`
	AdapterMem   []winSample     `json:"AdapterMem"`
	ProcessMem   []winSample     `json:"ProcessMem"`
	WMI          []winWMIAdapter `json:"WMI"`
}

type winKey struct {
	phys int
	luid string
}

type winAgg struct {
	util      map[winKey]float64
	local     map[winKey]float64
	dedicated map[winKey]float64
	process   map[winKey]float64
	realLUID  map[int]map[string]bool
}

var (
	rePhys    = regexp.MustCompile(`phys[_ ](\d+)`)
	reLUID    = regexp.MustCompile(`luid_(0x[0-9a-f]+)_(0x[0-9a-f]+)`)
	reEngType = regexp.MustCompile(`engtype[_ ]?([a-z0-9]+)`)
)

var realEngines = map[string]bool{
	"3d": true, "compute": true, "copy": true,
	"videodecode": true, "videoencode": true, "videoprocessing": true,
}

func collectPlatform(skipNVIDIA bool) ([]GPU, error) {
	out, err := runCommand(20*time.Second, "powershell.exe",
		"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-Command", winPowerShell)
	if err != nil {
		return nil, fmt.Errorf("读取 Windows GPU 计数器: %w", err)
	}

	var snap winSnapshot
	if err := json.Unmarshal(out, &snap); err != nil {
		return nil, fmt.Errorf("解析 Windows GPU 数据: %v: %s", err, strings.TrimSpace(string(out))[:min(200, len(out))])
	}

	agg := &winAgg{
		util:      map[winKey]float64{},
		local:     map[winKey]float64{},
		dedicated: map[winKey]float64{},
		process:   map[winKey]float64{},
		realLUID:  map[int]map[string]bool{},
	}

	for _, s := range snap.Engines {
		k, ok := winKeyFromPath(s.Path)
		if !ok {
			continue
		}
		kind := ""
		if m := reEngType.FindStringSubmatch(strings.ToLower(s.Path)); m != nil {
			kind = m[1]
		}
		// legacyoverlay 属于显示输出而不是计算负载，虚拟显示器会制造噪声。
		if realEngines[kind] {
			agg.util[k] += s.Value
			if agg.realLUID[k.phys] == nil {
				agg.realLUID[k.phys] = map[string]bool{}
			}
			agg.realLUID[k.phys][k.luid] = true
		}
	}
	for _, s := range snap.LocalAdapter {
		if k, ok := winKeyFromPath(s.Path); ok {
			agg.local[k] += s.Value
		}
	}
	for _, s := range snap.AdapterMem {
		if k, ok := winKeyFromPath(s.Path); ok {
			agg.dedicated[k] += s.Value
		}
	}
	for _, s := range snap.ProcessMem {
		if k, ok := winKeyFromPath(s.Path); ok {
			agg.process[k] += s.Value
		}
	}

	// 只有 PCI 设备算物理 GPU；Root\* 的虚拟显示器不单独输出。
	// 被 nvidia-smi 接管的适配器也要从计数器侧剔除，否则会生成一条重复的 "GPU N"。
	skipPhys := map[int]bool{}
	var adapters []winAdapter
	for _, a := range snap.Adapters {
		if !strings.HasPrefix(strings.ToLower(a.DeviceID), `pci\`) {
			continue
		}
		if skipNVIDIA && vendorFromDeviceID(a.DeviceID) == VendorNVIDIA {
			skipPhys[a.Index] = true
			continue // nvidia-smi 的数据更准，避免重复输出
		}
		adapters = append(adapters, a)
	}
	sort.Slice(adapters, func(i, j int) bool { return adapters[i].Index < adapters[j].Index })

	physSet := map[int]bool{}
	for k := range agg.util {
		physSet[k.phys] = true
	}
	for k := range agg.local {
		physSet[k.phys] = true
	}
	for k := range agg.dedicated {
		physSet[k.phys] = true
	}
	for k := range agg.process {
		physSet[k.phys] = true
	}
	physList := make([]int, 0, len(physSet))
	for p := range physSet {
		if skipPhys[p] {
			continue
		}
		physList = append(physList, p)
	}
	sort.Ints(physList)

	// phys 与注册表 Index 优先按数值对应；对不上的再按序配对。
	physToAdapter := map[int]*winAdapter{}
	usedAdapter := map[int]bool{}
	for _, p := range physList {
		for i := range adapters {
			if adapters[i].Index == p && !usedAdapter[i] {
				physToAdapter[p] = &adapters[i]
				usedAdapter[i] = true
				break
			}
		}
	}
	next := 0
	for _, p := range physList {
		if physToAdapter[p] != nil {
			continue
		}
		for next < len(adapters) && usedAdapter[next] {
			next++
		}
		if next < len(adapters) {
			physToAdapter[p] = &adapters[next]
			usedAdapter[next] = true
		}
	}

	var gpus []GPU
	added := map[int]bool{}
	for _, p := range physList {
		a := physToAdapter[p]
		name, driver, vendor := fmt.Sprintf("GPU %d", p), "", VendorUnknown
		if a != nil {
			if a.Name != "" {
				name = a.Name
			}
			driver = a.DriverVersion
			vendor = vendorFromDeviceID(a.DeviceID)
			added[a.Index] = true
		}

		g := GPU{Name: name, Vendor: vendor, DriverVersion: driver, Source: "wddm"}
		if a != nil {
			g.VRAMTotal = a.VRAMTotal
			if g.VRAMTotal == 0 {
				g.VRAMTotal = wmiRAMFor(snap.WMI, name)
			}
		}
		fillWinMetrics(&g, p, agg)
		gpus = append(gpus, g)
	}

	// 注册表里存在、但性能计数器没有对应项的 GPU（例如驱动未启用计数器）。
	for i := range adapters {
		if added[adapters[i].Index] {
			continue
		}
		g := GPU{
			Name:          adapters[i].Name,
			Vendor:        vendorFromDeviceID(adapters[i].DeviceID),
			DriverVersion: adapters[i].DriverVersion,
			Source:        "wddm",
			UtilAvail:     Unsupported,
			VRAMAvail:     Unsupported,
		}
		g.VRAMTotal = adapters[i].VRAMTotal
		if g.VRAMTotal == 0 {
			g.VRAMTotal = wmiRAMFor(snap.WMI, g.Name)
		}
		if g.VRAMTotal > 0 {
			g.VRAMAvail = Partial
			g.Note = "未拿到已用显存"
		}
		gpus = append(gpus, g)
	}

	if len(gpus) == 0 {
		return nil, fmt.Errorf("未从注册表/性能计数器读到 GPU")
	}
	return gpus, nil
}

func winKeyFromPath(path string) (winKey, bool) {
	s := strings.ToLower(path)
	phys := 0
	if m := rePhys.FindStringSubmatch(s); m != nil {
		v, err := strconv.Atoi(m[1])
		if err != nil {
			return winKey{}, false
		}
		phys = v
	} else {
		return winKey{}, false
	}
	luid := ""
	if m := reLUID.FindStringSubmatch(s); m != nil {
		luid = m[0]
	}
	return winKey{phys: phys, luid: luid}, true
}

func fillWinMetrics(g *GPU, phys int, agg *winAgg) {
	keys := map[winKey]bool{}
	for k := range agg.util {
		if k.phys == phys {
			keys[k] = true
		}
	}
	for k := range agg.local {
		if k.phys == phys {
			keys[k] = true
		}
	}
	for k := range agg.dedicated {
		if k.phys == phys {
			keys[k] = true
		}
	}
	for k := range agg.process {
		if k.phys == phys {
			keys[k] = true
		}
	}

	// 同一 phys 上若有虚拟适配器，只保留有真实 3D/计算引擎的 LUID。
	if real := agg.realLUID[phys]; len(real) > 0 {
		for k := range keys {
			if !real[k.luid] {
				delete(keys, k)
			}
		}
	}

	var util float64
	hasUtil := false
	var local, dedicated, process float64
	for k := range keys {
		if v, ok := agg.util[k]; ok {
			util += v
			hasUtil = true
		}
		local += agg.local[k]
		dedicated += agg.dedicated[k]
		process += agg.process[k]
	}
	if hasUtil {
		g.Utilization = clampPercent(util)
		g.UtilAvail = Available
	}

	used, ok := 0.0, false
	if v, exists := findByPreference(keys, agg.local); exists {
		used, ok = v, true
	} else if v, exists := findByPreference(keys, agg.dedicated); exists {
		used, ok = v, true
	} else if v, exists := findByPreference(keys, agg.process); exists {
		used, ok = v, true
	}
	if ok {
		g.VRAMUsed = uint64(used)
		if g.VRAMTotal > 0 && g.VRAMUsed > g.VRAMTotal {
			g.VRAMUsed = g.VRAMTotal
		}
		if g.VRAMTotal > 0 {
			g.VRAMAvail = Available
		} else {
			g.VRAMAvail = Partial
			g.Note = "只拿到已用显存，未拿到总量"
		}
	}
}

func findByPreference(keys map[winKey]bool, m map[winKey]float64) (float64, bool) {
	var sum float64
	found := false
	for k := range keys {
		if v, ok := m[k]; ok {
			sum += v
			found = true
		}
	}
	return sum, found
}

func wmiRAMFor(list []winWMIAdapter, name string) uint64 {
	lower := strings.ToLower(name)
	for _, a := range list {
		if strings.ToLower(a.Name) == lower {
			return a.AdapterRAM
		}
	}
	for _, a := range list {
		if strings.Contains(strings.ToLower(a.Name), lower) || strings.Contains(lower, strings.ToLower(a.Name)) {
			return a.AdapterRAM
		}
	}
	return 0
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
