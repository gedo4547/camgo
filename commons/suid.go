package commons

import (
	"encoding/binary"
	"fmt"
	"uuid"
)

func NewSuId() SuId {
	b := uuid.New()
	return SuId{
		Low:  binary.LittleEndian.Uint64(b[:8]),
		High: binary.LittleEndian.Uint64(b[8:16]),
	}
}

var (
	EmptySuId SuId = SuId{Low: 0, High: 0}
)

type SuId struct {
	Low  uint64
	High uint64
}

func (s SuId) IsEmpty() bool {
	return s.Low == 0 && s.High == 0
}

func (s SuId) String() string {
	return fmt.Sprintf("%d-%d", s.Low, s.High)
}
