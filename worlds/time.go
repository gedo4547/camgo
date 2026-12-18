package worlds

import (
	"sync/atomic"
	"time"

	"github.com/gedo4547/camgo/loops"
)

var (
	WorldTime    *DatesTime      = NewDateTime()
	dateTimeLoop *loops.TimeLoop = loops.NewTimeLoopMS(5)
)

func NewDateTime() *DatesTime {
	t := &DatesTime{}
	t.refreshCurrentTimestamp()
	dateTimeLoop.AddListener(t.loop)
	return t
}

type DatesTime struct {
	// currentTimeStamp 存储当前 UTC 毫秒时间戳，通过 atomic 保证并发安全
	currentTimeStamp atomic.Int64
}

func (datetime *DatesTime) loop() {
	datetime.refreshCurrentTimestamp()
}

// Zero 返回零值 TimeSpan（Go 中对应 time.Duration(0)）
func (datetime *DatesTime) Zero() time.Duration {
	return 0
}

// CurrentTimestamp 返回缓存的当前 UTC 毫秒时间戳（无锁读取）
func (datetime *DatesTime) CurrentTimestamp() int64 {
	return datetime.currentTimeStamp.Load()
}

// CurrentTime 返回缓存时间戳对应的 UTC time.Time
func (datetime *DatesTime) CurrentTime() time.Time {
	return datetime.GetTime(datetime.CurrentTimestamp())
}

// GetTimestamp 将 time.Time 转换为 UTC 毫秒时间戳
func (datetime *DatesTime) GetTimestamp(t time.Time) int64 {
	return t.UTC().UnixMilli()
}

// GetTime 将 UTC 毫秒时间戳转换为 time.Time
func (datetime *DatesTime) GetTime(timestamp int64) time.Time {
	return time.UnixMilli(timestamp).UTC()
}

// GetNextTimestampMilliseconds 返回从当前缓存时间起，经过指定毫秒数后的时间戳
func (datetime *DatesTime) GetNextTimestampMilliseconds(milliseconds int64) int64 {
	return datetime.GetTimestamp(datetime.GetNextTimingMilliseconds(milliseconds))
}

// GetNextTimeStampDuration 返回从当前缓存时间起，经过指定 Duration 后的时间戳
func (datetime *DatesTime) GetNextTimeStampDuration(d time.Duration) int64 {
	return datetime.GetTimestamp(datetime.GetNextTimingDuration(d))
}

// GetNextTimingMilliseconds 返回从当前缓存时间起，经过指定毫秒数后的 time.Time
func (datetime *DatesTime) GetNextTimingMilliseconds(milliseconds int64) time.Time {
	return datetime.GetNextTimingDuration(time.Duration(milliseconds) * time.Millisecond)
}

// GetNextTimingDuration 返回从当前缓存时间起，经过指定 Duration 后的 time.Time
func (datetime *DatesTime) GetNextTimingDuration(d time.Duration) time.Time {
	return datetime.CurrentTime().Add(d)
}

// refreshCurrentTimestamp 刷新缓存的时间戳（原子写入）
func (t *DatesTime) refreshCurrentTimestamp() {
	ts := time.Now().UTC().UnixMilli()
	t.currentTimeStamp.Store(ts)
}
