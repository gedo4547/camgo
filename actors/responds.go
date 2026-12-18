package actors

import (
	"errors"
	"time"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/loops"
	"github.com/gedo4547/camgo/worlds"
)

var (
	timeoutError = errors.New("Operation timeout")
)

type RespondKeeper struct {
	id         commons.SuId
	startpoint addresses.PID
	fn         func(result commons.OpResult[any])
	due        time.Time
}

type Responds struct {
	ft            *cmpnts.Feature
	loop          *loops.PostLoop
	responsiveDic *collections.ConcurrentDictionary[commons.SuId, RespondKeeper]
	templist      *collections.List[commons.SuId]
}

func (r *Responds) Awake(ft *cmpnts.Feature) {
	r.ft = ft
	r.loop = loops.NewPostLoop(1024, r.looprcv, r.loopdrn)
	r.templist = collections.NewListCap[commons.SuId](512)
	r.responsiveDic = collections.NewConcurrentDictionary[commons.SuId, RespondKeeper]()
	r.run()
}

func (r *Responds) run() {
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {

			r.templist.Clear()

			for k, v := range r.responsiveDic.All() {
				t := v.due
				u := worlds.WorldTime.CurrentTime()
				if t.Compare(u) <= 0 {
					r.templist.Add(k)
				}
			}
			for _, v := range r.templist.All() {
				value, ok := r.responsiveDic.TryRemove(v)
				if ok {
					println("超时")
					r.respond1(value, timeoutError)
				}
			}
		}
	}()
}

func (r *Responds) looprcv(item any) {
	if v, ok := item.(func()); ok {
		v()
	}
}

func (r *Responds) loopdrn(item any) {
	//忽略
}

func (r *Responds) getSystem() *ActorSystem {
	as, ok := r.ft.GetCarrierT[*ActorSystem]()
	if ok {
		return as
	}
	return nil
}

func (r *Responds) RegisterRespondKeeper(id commons.SuId, startpoint addresses.PID, timeoutms uint32, fn func(result commons.OpResult[any])) bool {
	keeper := RespondKeeper{
		id:         id,
		startpoint: startpoint,
		fn:         fn,
		due:        worlds.WorldTime.GetNextTimingMilliseconds(int64(timeoutms)),
	}
	return r.responsiveDic.TryAdd(keeper.id, keeper)
}

func (r *Responds) UnregisterRespondKeeper(id commons.SuId) bool {
	_, ok := r.responsiveDic.TryRemove(id)
	return ok
}

func (r *Responds) Respond(id commons.SuId, message any) error {
	value, ok := r.responsiveDic.TryRemove(id)
	if !ok {
		return errors.New("No matching mail was found.")
	}
	return r.respond1(value, message)
}

func (r *Responds) respond1(keeper RespondKeeper, message any) error {
	fn := func() {
		e, ok := message.(error)
		if ok {
			keeper.fn(commons.NewResultErr[any](e))
		} else {
			keeper.fn(commons.NewResultVal(message))
		}
	}

	if keeper.startpoint.GetAddress() != r.getSystem().GetAddress() {
		//远程
		r.loop.Write(fn)
		return nil
	}
	act, err := r.getSystem().GetInvoks().getSuitedActor(keeper.startpoint)
	if err != nil {
		return err
	}
	return r.getSystem().GetInvoks().Send(act, fn)
}

func (r *Responds) Stop() {
	r.loop.Stop()
}
