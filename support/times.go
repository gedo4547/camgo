package support

import (
	"time"

	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/worlds"
)

type Times struct {
}

func (t *Times) Awake(ft *cmpnts.Feature) {
}

func (t *Times) CurrentTime() time.Time {
	return worlds.WorldTime.CurrentTime()
}

func (t *Times) CurrentTimestamp() int64 {
	return worlds.WorldTime.CurrentTimestamp()
}

func (t *Times) GetNextTimeStampDuration(d time.Duration) int64 {
	return worlds.WorldTime.GetNextTimeStampDuration(d)
}

func (t *Times) GetNextTimestampMilliseconds(milliseconds int64) int64 {
	return worlds.WorldTime.GetNextTimestampMilliseconds(milliseconds)
}

func (t *Times) GetNextTimingDuration(d time.Duration) time.Time {
	return worlds.WorldTime.GetNextTimingDuration(d)
}

func (t *Times) GetNextTimingMilliseconds(milliseconds int64) time.Time {
	return worlds.WorldTime.GetNextTimingMilliseconds(milliseconds)
}

func (t *Times) GetTime(timestamp int64) time.Time {
	return worlds.WorldTime.GetTime(timestamp)
}

func (*Times) GetTimestamp(t time.Time) int64 {
	return worlds.WorldTime.GetTimestamp(t)
}
