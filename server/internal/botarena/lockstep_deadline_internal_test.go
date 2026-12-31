package botarena

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// lockstep_deadline_internal_test.go is #10077: one lockstep deal played
// two different games on one commit. The heuristic reads its window's
// deadline in its plan, rank and lookahead loops and returns a partial
// pick once it has passed, and outside `boteval strength` (#7387's
// strengthBase) a lockstep seat still had its tier's two seconds. A
// window a loaded machine stretched past them chose from part of its
// list. In lockstep a seat that needs no model now has the game's wall
// clock instead (seatMaxThink).

func TestSeatMaxThink(t *testing.T) {
	const wall = 7 * time.Minute
	cases := []struct {
		name string
		cfg  Config
		tier tiers.Tier
		want time.Duration
	}{
		{"lockstep heuristic", Config{Lockstep: true, Wall: wall}, tiers.Heuristic, wall},
		{"lockstep random", Config{Lockstep: true, Wall: wall}, tiers.Random, wall},
		{"lockstep, no wall set", Config{Lockstep: true}, tiers.Heuristic, defaultWall},
		{"lockstep model seat keeps its tier's", Config{Lockstep: true, Wall: wall}, tiers.Assisted, tiers.Assisted.MaxThink()},
		{"lockstep model seat keeps --max-think", Config{Lockstep: true, Wall: wall, MaxThink: 9 * time.Second}, tiers.Strong, 9 * time.Second},
		{"concurrent heuristic keeps production's", Config{Wall: wall}, tiers.Heuristic, tiers.Heuristic.MaxThink()},
		{"the caller's own is kept", Config{Lockstep: true, Wall: wall, Runner: aiseat.Config{MaxThink: time.Second}}, tiers.Heuristic, time.Second},
	}
	for _, c := range cases {
		if got := seatMaxThink(c.cfg, SeatSpec{Tier: c.tier}); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// slowWindows delays a seat's first few real choices past the tier's
// two-second deadline before asking the policy, as a machine at load ~26
// did to seed 156000. It touches nothing else.
type slowWindows struct {
	inner aiseat.Policy
	delay time.Duration

	mu   sync.Mutex
	left int
	held int
}

func (p *slowWindows) Name() string          { return p.inner.Name() }
func (p *slowWindows) Unwrap() aiseat.Policy { return p.inner }

func (p *slowWindows) hold(in aiseat.Input) {
	p.mu.Lock()
	slow := p.left > 0 && len(in.Moves) >= 4
	if slow {
		p.left--
		p.held++
	}
	p.mu.Unlock()
	if slow {
		time.Sleep(p.delay)
	}
}

func (p *slowWindows) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	p.hold(in)
	return p.inner.Decide(ctx, in)
}

// DecideTraced is what the runner asks when an Observer is set, so the
// hold must sit here too: Capability would otherwise unwrap past it.
func (p *slowWindows) DecideTraced(ctx context.Context, in aiseat.Input) (aiseat.Decision, aiseat.Trace, error) {
	p.hold(in)
	if t, ok := aiseat.Capability[aiseat.Tracer](p.inner); ok {
		return t.DecideTraced(ctx, in)
	}
	d, err := p.inner.Decide(ctx, in)
	return d, aiseat.Trace{HeuristicIndex: aiseat.Decline}, err
}

// TestLockstepSlowWindowsPlayTheSameGame plays one lockstep deal twice:
// once as it is, once with three of the first seat's windows held past
// the tier's deadline. The move logs must match line for line. Before
// the fix the held windows ran out of time and the deal forked (seed
// 10077 at decision 217: the held window passed instead of casting a
// Bear).
func TestLockstepSlowWindowsPlayTheSameGame(t *testing.T) {
	if testing.Short() {
		t.Skip("holds three windows past two seconds")
	}
	ParallelGame(t) // #10342: a lockstep game, beside the others like it
	cfg := Config{
		Seats: []SeatSpec{
			{Tier: tiers.Heuristic}, {Tier: tiers.Heuristic},
			{Tier: tiers.Heuristic}, {Tier: tiers.Heuristic},
		},
		Games: 1, Seed: 10077, TurnBudget: 6, Wall: 15 * time.Minute, Lockstep: true,
	}
	assertSlowWindowsReplay(t, cfg, 0)
}

// TestLockstepSeed156000ReplaysWithSlowWindows is the issue's own deal:
// seed 156000 on curated table 1, chairs Order(4, 0, true), played as it
// is and again with three windows held past two seconds, as a machine
// at load ~26 held them in the run that ended on turn 8.
//
// Gated on CMDCTRL_SCRYFALL_DUMP like the other curated-deck tests.
func TestLockstepSeed156000ReplaysWithSlowWindows(t *testing.T) {
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		t.Skip("needs CMDCTRL_SCRYFALL_DUMP: the decks are built from the real catalog")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatalf("load %s: %v", dump, err)
	}
	seats := make([]SeatSpec, 0, 4)
	for _, d := range DefaultStrengthTables[0] {
		seats = append(seats, SeatSpec{Tier: tiers.Heuristic, Deck: d})
	}
	cfg := Config{Seats: seats, Games: 1, Seed: 156000, TurnBudget: 60, Wall: 20 * time.Minute, Lockstep: true, Index: idx}
	assertSlowWindowsReplay(t, cfg, 0)
}

func assertSlowWindowsReplay(t *testing.T, cfg Config, game int) {
	t.Helper()
	cfg.Runner.BlockGrace = -1
	delay := tiers.Heuristic.MaxThink() + 300*time.Millisecond
	var held *slowWindows
	play := func(slow bool) (GameResult, []string) {
		c := cfg
		if slow {
			c.wrapSeat = func(pos int, p aiseat.Policy) aiseat.Policy {
				if pos != 0 {
					return p
				}
				held = &slowWindows{inner: p, delay: delay, left: 3}
				return held
			}
		}
		log := &idFreeLog{}
		c.Runner.Observer = log
		res, err := Play(context.Background(), c, cfg.Seed+uint64(game), Order(len(c.Seats), game, true))
		if err != nil {
			t.Fatalf("Play: %v", err)
		}
		return res, log.out
	}
	a, logA := play(false)
	b, logB := play(true)
	if held == nil || held.held != 3 {
		n := 0
		if held != nil {
			n = held.held
		}
		t.Fatalf("held %d windows past the deadline, want 3", n)
	}
	if a.Stalled || b.Stalled {
		t.Fatalf("a game stalled:\n%s\n%s", a.StallDump, b.StallDump)
	}
	if len(logA) < 50 {
		t.Fatalf("the first game logged %d moves; too few to mean anything", len(logA))
	}
	for i := 0; i < len(logA) && i < len(logB); i++ {
		if logA[i] != logB[i] {
			t.Fatalf("the deal forked at decision %d of %d/%d:\n  as is: %s\n  slow:  %s", i, len(logA), len(logB), logA[i], logB[i])
		}
	}
	if len(logA) != len(logB) || a.Turns != b.Turns || a.Winner != b.Winner {
		t.Fatalf("moves %d/%d, turns %d/%d, winner %d/%d", len(logA), len(logB), a.Turns, b.Turns, a.Winner, b.Winner)
	}
	t.Logf("seed %d replayed exactly with three windows held %s: %d decisions, turn %d, winner %d, in %s and %s",
		cfg.Seed+uint64(game), delay, len(logA), a.Turns, a.Winner,
		a.Elapsed.Round(time.Millisecond), b.Elapsed.Round(time.Millisecond))
}
