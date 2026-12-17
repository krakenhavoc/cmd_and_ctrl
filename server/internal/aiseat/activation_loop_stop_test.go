package aiseat_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// activation_loop_stop_test.go is #6761: a bot-only table stalled
// after a loop notice's "stop here".
//
// The breaker's notice suspends automatic passing, and a bot seat held
// every pass while one stood. That is right for a trigger loop, which a
// pass feeds. It is wrong for an activation loop (#810): the
// activation feeds it, the runner already holds that, and a pass only
// resolves what is on the stack. With the pass held too, nobody at an
// all-bot table had a non-pass move left, so nobody made the decision
// that clears the notice and the game sat there (precon seed 32022:
// Mortivore's regeneration, 25 times, with two triggers under it).

// cranker activates one permanent's ability whenever it is offered,
// the shape of the heuristic fault behind #6761 (one at a time, letting
// each resolve), and otherwise answers
// as scripted does. It counts the loop shortcut's stops, a number that
// only climbs, for the wait below.
type cranker struct {
	engine uuid.UUID
	inner  *scripted
	mu     sync.Mutex
	stops  int
	// cranked is set by an activation and cleared by the next
	// decision, which passes so the activation resolves before the
	// next one: a loop counts resolutions, not activations.
	cranked bool
}

func (c *cranker) Name() string { return "cranker" }

func (c *cranker) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	c.mu.Lock()
	cranked := c.cranked
	c.cranked = false
	c.mu.Unlock()
	for i, m := range in.Moves {
		if !cranked && m.Kind == legal.KindActivate && m.Source == c.engine {
			c.mu.Lock()
			c.cranked = true
			c.mu.Unlock()
			return aiseat.Decision{Index: i}, nil
		}
	}
	d, err := c.inner.Decide(ctx, in)
	if err == nil && d.Index >= 0 && d.Index < len(in.Moves) && strings.HasSuffix(in.Moves[d.Index].Label, ": stop here") {
		c.mu.Lock()
		c.stops++
		c.mu.Unlock()
	}
	return d, err
}

func (c *cranker) stopCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stops
}

func TestBotsPassOnAfterStoppingAnActivationLoop(t *testing.T) {
	room := newRoom(t, 2, 6761)
	g := room.Game
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// The engine goes in before the runners exist (see #924 in
	// loop_breaker_test.go): no bot goroutine is racing the setup.
	owner := g.Seats[0].ID
	engine := uuid.New()
	var startSeq int
	g.WithWriteLock(func() {
		g.LoopThreshold = 3
		c := game.NewCard("Free Engine", owner)
		c.InstanceID = engine
		c.TypeLine = "Enchantment"
		c.Controller = owner
		c.AddKnowersAll(seatIDs(g))
		c.ActivatedAbilities = []game.ActivatedAbilityShape{{
			Label:  "Free Engine: do nothing, repeatedly",
			Effect: func(*game.Game, *game.StackItem) error { return nil },
		}}
		g.Battlefield.PushTop(c)
		startSeq = g.Turn.Seq
	})

	// The loop's only CR 732 answer is stop (internal/legal), and it is
	// the lone move on offer, so the scripted fallback takes it.
	looper := &cranker{engine: engine, inner: &scripted{prefer: []string{"Keep hand"}}}
	startBot(t, ctx, room, g.Seats[0].ID, looper, aiseat.Config{}, nil, testLogger())
	startBot(t, ctx, room, g.Seats[1].ID, &scripted{prefer: []string{"Keep hand"}}, aiseat.Config{}, nil, testLogger())

	// Monotone (#634): stops only climb and so does the turn sequence.
	// Before the fix the first stop was the last thing that happened.
	waitFor(t, "the table to go on after the loop's stop", func() bool {
		seq := 0
		g.ReadSnapshot(func() { seq = g.Turn.Seq })
		return looper.stopCount() >= 1 && seq >= startSeq+2
	})
}
