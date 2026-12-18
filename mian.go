package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"text/tabwriter"
	"time"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/agreements"
	"github.com/gedo4547/camgo/cluster"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/metrics/machine/gpuinfo"
	"github.com/gedo4547/camgo/wraps"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

var (
	TEL *agreements.AgreementTell[string]         = agreements.NewAgreementTell[string]()
	CAL *agreements.AgreementCall[string, string] = agreements.NewAgreementCall[string, string]()
)

func printTable(gpus []gpuinfo.GPU) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "序号\t名称\t厂商\t使用率\t已用显存\t总显存\t状态\t来源")
	for _, g := range gpus {
		util := "-"
		if g.UtilAvail == gpuinfo.Available || g.UtilAvail == gpuinfo.Partial {
			util = fmt.Sprintf("%.1f%%", g.Utilization)
		}
		used, total := "-", "-"
		if g.VRAMAvail == gpuinfo.Available || g.VRAMAvail == gpuinfo.Partial {
			used = humanBytes(g.VRAMUsed)
			total = humanBytes(g.VRAMTotal)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\t%s/%s\t%s\n",
			g.Index, g.Name, g.Vendor, util, used, total,
			g.UtilAvail, g.VRAMAvail, g.Source)
	}
	w.Flush()
}

func humanBytes(b uint64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	f, i := float64(b), 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", b)
	}
	return fmt.Sprintf("%.2f %s", f, units[i])
}

/*
集群状态：宿主环境状态（实体机/容器），当前进程状态
actor状态：当前组件列表、当前邮箱消息数量

*/

const base = "http://192.168.10.61:8080"

func main() {
	// base := "192.168.10.61:8080"
	// 两个真实服务 + 一个不存在的，验证“未命中跳过、按请求顺序返回”。
	body := `{"services":[
		{"clusterId":"jianjie","serviceId":"----1"},
		{"clusterId":"jianjie","serviceId":"----2"},
		{"clusterId":"jianjie","serviceId":"not-exist"}
		]}`

	resp, err := http.Post(base+"/api/clusters/services/query", "application/json", bytes.NewBufferString(body))
	if err != nil {
		fmt.Println("请求失败:", err)
		return
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	fmt.Printf("HTTP %d\n%s\n", resp.StatusCode, data)
}

//
// func main() {
//
//
//
//
// 	jsonOut := flag.Bool("json", false, "以 JSON 输出")
//
// 	interval := flag.Duration("interval", 1, "采样间隔，例如 2s；默认只采样一次")
// 	flag.Parse()
//
// 	for {
// 		gpus, errs := gpuinfo.GetGPUsWithErrors()
// 		if len(gpus) == 0 {
// 			for _, err := range errs {
// 				fmt.Fprintln(os.Stderr, "gpuinfo:", err)
// 			}
// 			os.Exit(1)
// 		}
//
// 		if *jsonOut {
// 			if err := json.NewEncoder(os.Stdout).Encode(gpus); err != nil {
// 				fmt.Fprintln(os.Stderr, err)
// 				os.Exit(1)
// 			}
// 		} else {
// 			printTable(gpus)
// 		}
//
// 		if *interval <= 0 {
// 			return
// 		}
// 		time.Sleep(*interval)
// 	}
//
// 	return
// 	// logical, err := cpu.Counts(true)
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }
// 	// physical, err := cpu.Counts(false)
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }
// 	// fmt.Printf("逻辑 CPU: %d, 物理核心: %d\n", logical, physical)
//
// 	// const interval = time.Second
//
// 	// total, err := CPUPercent(interval, false)
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }
// 	// fmt.Printf("整机 CPU 使用率: %.2f%%\n", total[0])
//
// 	// per, err := CPUPercent(interval, true)
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }
// 	// for i, p := range per {
// 	// 	fmt.Printf("  CPU%-3d: %6.2f%%\n", i, p)
// 	// }
//
// 	// totalMem, usedMem, usedPct, err := MemoryUsage()
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }
// 	// const gib = float64(1 << 30)
// 	// fmt.Printf("物理内存: 总 %.2f GiB, 已用 %.2f GiB (%.2f%%)\n",
// 	// 	float64(totalMem)/gib, float64(usedMem)/gib, usedPct)
//
// 	return
// 	// set := collections.NewConcurrentHashset[reflect.Type]()
// 	// println("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA,", protoregistry.GlobalTypes.NumMessages())
// 	// protoregistry.GlobalTypes.RangeMessages(func(mt protoreflect.MessageType) bool {
//
// 	// 	m := mt.Zero()
// 	// 	if m == nil { // map entry 等合成消息可能返回 nil
// 	// 		return false
// 	// 	}
// 	// 	t := reflect.TypeOf(m.Interface()) // 通常是 *pb.Foo
// 	// 	for t.Kind() == reflect.Ptr {
// 	// 		t = t.Elem()
// 	// 	}
// 	// 	set.TryAdd(t)
// 	// 	if t.PkgPath() == "" || t.Name() == "" {
// 	// 		println(t.String())
// 	// 		return true
// 	// 	}
// 	// 	str := t.PkgPath() + "." + t.Name()
// 	// 	println(str)
// 	// 	return true
// 	// })
//
// 	// tt := reflect.TypeFor[protos.PAddress]()
// 	// println(set.Contains(tt))
//
// 	// GetFullNameByType[*protos.PAddress]()
//
// 	opt := &runtime.RuntimeOptions{}
// 	opt.Address = addresses.NewAddress("jianjie", "shabi")
// 	opt.LoggerOptions = runtime.NewLoggerOptions().
// 		MinlevelWithDBG().
// 		SetWriter(os.Stdout)
// 	opt.MetricsOptions = runtime.NewMetricsCollectorOptions().
// 		SetRefreshPeriod(5 * 1000).
// 		SetEnvironmentCollector(&machine.DefaultMachineEnvCollector{})
// 	// opt.RemoteOptions = runtime.NewRemoteOptions().
// 	// 	SetBindEndpoint("0.0.0.0", 20001).
// 	// 	SetClusterDiscover(consul.NewConsulProvider(
// 	// 		consul.NewConsulOptions("127.0.0.1:8500", 3*1000, 5*1000, 60*1000, "jianjie"),
// 	// 		func(clusterId string, serviceId string) bool {
// 	// 			return true
// 	// 		}))
//
// 	runtime := runtime.NewRuntime(opt)
// 	runtime.Start()
//
// 	jianjiePid, err := runtime.GetProduce().AddActor("jianjie", func(silo *cmpnts.Silo) {
// 		silo.AddComponentT(func() *Jianjie { return &Jianjie{} })
// 	})
// 	runtime.GetDetector().AddClusterListenerC("jianjie", OnClusterNotify)
//
// 	if err != nil {
// 		println(err.Error())
// 	} else {
// 		max1 := int64(1_000_000)
//
// 		max2 := max1
//
// 		start := time.Now()
// 		for i := int64(0); i < max2; i++ {
// 			// println("sender")
// 			CAL.Call(runtime.GetActorwrap(), jianjiePid, "shabi", 15*1000, func(result commons.OpResult[string]) {
//
// 				// max--
// 				max1--
// 				// println("max:%/", max1)
// 				if max1 < 1 {
// 					elapsed := time.Since(start)
// 					fmt.Println("耗时:", elapsed)
// 				}
// 			})
// 		}
//
// 	}
//
// 	for {
// 		time.Sleep(1)
// 	}
// }

// CPUPercent 返回物理机的 CPU 使用百分比。
// interval 是采样间隔，建议 >= 200ms（通常用 1s），太短会得到无意义的瞬时值。
// perCPU=true 时返回每个逻辑 CPU 的使用率，false 时只有一个元素：整机使用率。
func CPUPercent(interval time.Duration, perCPU bool) ([]float64, error) {
	return cpu.Percent(interval, perCPU)
}

// MemoryUsage 返回物理机的总内存、已使用内存（字节）和使用百分比。
// Total 为物理内存总量，不含 swap；Used 为各平台统一口径的已用内存。
func MemoryUsage() (total, used uint64, usedPercent float64, err error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0, 0, err
	}
	return v.Total, v.Used, v.UsedPercent, nil
}

func GetFullNameByType[T any]() {
	// d := protos.NewDescriptor()
	// fullName, exists := d.GetFullName(reflect.TypeFor[T]())
	// if exists {
	// 	println("Full name:", fullName)
	// }
}

// func GetFullNameByType(t reflect.Type) (protoreflect.FullName, error) {
// 	// 确保传入的是指针类型，因为 pb 方法通常绑定在指针上
// 	if t.Kind() != reflect.Ptr {
// 		t = reflect.PointerTo(t)
// 	}

// 	// 遍历全局注册表，匹配 Go 类型
// 	var foundName protoreflect.FullName
// 	// var err error

// 	protoregistry.GlobalTypes.RangeMessages(func(mt protoreflect.MessageType) bool {
// 		itf := mt.Zero().Interface()
// 		if itf == nil {

// 		} else {
// 			reflect.TypeOf(itf)
// 		}

// 		// 比较注册表中的 Go 类型与目标类型
// 		// if mt.Descriptor().FullName() == t {
// 		// 	foundName = mt.Descriptor().FullName()
// 		// 	return false // 找到后停止遍历
// 		// }
// 		// return true
// 	})

// 	if foundName == "" {
// 		return "", fmt.Errorf("type %v not found in proto registry", t)
// 	}
// 	return foundName, nil
// }

func OnClusterNotify(addr addresses.Address, state cluster.ClusterState) {

}

type Jianjie struct {
	actor *wraps.Actorwrap
}

// Awake implements [cmpnts.Component].
func (j *Jianjie) Awake(ft *cmpnts.Feature) {
	actor, err := wraps.NewActorwrapFT(ft)
	if err != nil {
		println("err" + err.Error())
	} else {
		j.actor = actor
	}
	// actor.GetDepend().Add()
}

// Start implements [cmpnts.Startable].
func (j *Jianjie) Start(args any) {
	CAL.Receive(j.actor, func(context wraps.Calltextwrap[string, string]) {
		var result commons.OpResult[string] = context.GetMessage()
		if err := result.GetError(); err != nil {
			println("err" + err.Error())
		} else {
			// println("收到：" + result.GetValue())
			err1 := context.RespondVal(result.GetValue())
			if err1 != nil {
				println("err" + err1.Error())
			}
		}
	})

	// j.actor.GetAsyncify().Job()

	// keer, err := j.actor.GetAsyncs().Tempipe[string](15*1000, func(result commons.OpResult[string]) {
	// 	result.GetError()
	// })

	// if err != nil {
	// 	println("err" + err.Error())
	// } else {
	// 	keer.SendVal("jianjie")
	// }

	// Sum[int](1, 2)
}

type Number interface {
	int8 | int16 | int32 | int64 | int | uint8 | uint16 | uint32 | uint64 | uint
}

func Sum[T Number](a, b T) T {
	return a + b
}
