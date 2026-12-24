package aiseat_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// Two starts of one seat's stand-in at once, a hand-over beside the
// restart of a reopened game (lobby/reopen.go), leave one runner: the
// other is stopped, not forgotten.
func TestTwoStandInStartsAtOnceLeaveOneRunner(t *testing.T) {
	room := newRoom(t, 2, 7)
	seat := room.Game.Seats[0].ID
	f := &meetingFactory{stubFactory: stubFactory{available: allTiers()}}
	f.meet.Add(2)
	m := newManager(t, nil, aiseat.Config{MaxThink: time.Hour}, testLogger())
	m.SetPolicyFactory(f)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			m.StartStandIn(room, aiseat.SeatSpec{PlayerID: seat, Tier: string(aiseat.TierRandom)})
		})
	}
	wg.Wait()
	waitFor(t, "the kept runner to be asked for a move", func() bool { return f.asked.Load() >= 1 })
	m.StopStandIn(room.Game.ID, seat)

	// Every runner that began a decision has given it up. A forgotten
	// one holds its decision for good, so this never comes true.
	waitFor(t, "every runner on the seat to stop", func() bool { return f.released.Load() >= f.asked.Load() })
	if n := len(m.Runners(room.Game.ID)); n != 0 {
		t.Errorf("%d runners after the stop, want 0", n)
	}
}

// meetingFactory lets two NewPolicy calls return only once both have
// been made, and builds policies that hold their decision until stopped.
type meetingFactory struct {
	stubFactory
	meet            sync.WaitGroup
	asked, released atomic.Int64
}

func (f *meetingFactory) NewPolicy(aiseat.SeatSpec) (aiseat.Policy, error) {
	f.meet.Done()
	f.meet.Wait()
	return holdingPolicy{f}, nil
}

type holdingPolicy struct{ f *meetingFactory }

func (holdingPolicy) Name() string { return "holding" }

func (p holdingPolicy) Decide(ctx context.Context, _ aiseat.Input) (aiseat.Decision, error) {
	p.f.asked.Add(1)
	<-ctx.Done()
	p.f.released.Add(1)
	return aiseat.Decision{}, ctx.Err()
}
