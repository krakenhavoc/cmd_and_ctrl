package botarena

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// lockstep_load_internal_test.go is #7387: `boteval strength` games of
// one binary on one deal came out different between runs, which the
// report put down to CPU load.
//
// The load was not the cause. The same 16 deals played byte-identical
// move logs idle, with every decision delayed by a random sleep, with
// engine timestamps rounded to the millisecond, and on one P with GOGC
// at 5 beside six busy goroutines (windows up to 0.8 s). What changed
// between two runs was the IDs: every card and seat gets a fresh UUID in
// every game, and the heuristic's cleanup release (cleanup_release.go)
// broke a tie between two equally priced cards in hand on the IDs'
// value, so which card it cast depended on the draw of UUIDs. Seed
// 990906 on the issue's table (the chairs `--seed 990906` gives its
// first deal, unswapped) forked at decision 1077
// (Opt cast, "discarded at cleanup otherwise", against a pass) under
// one of four seeded UUID streams and ended a turn later with the other
// side winning.

// TestStrengthBaseHasNoThinkDeadlineShorterThanTheGame pins the one
// wall-clock read a heuristic window still makes: its deadline. A
// strength game's is its wall clock, so a slow window on a busy machine
// finishes its search instead of choosing from part of the list.
func TestStrengthBaseHasNoThinkDeadlineShorterThanTheGame(t *testing.T) {
	b := strengthBase(Config{Wall: 7 * time.Minute})
	if !b.Lockstep || !b.Rotate || b.Games != 1 {
		t.Fatalf("strengthBase: lockstep %v, rotate %v, games %d; want lockstep, rotated, one game", b.Lockstep, b.Rotate, b.Games)
	}
	if b.Runner.MaxThink != 7*time.Minute {
		t.Errorf("a strength window's deadline is %s, want the game's wall clock (7m)", b.Runner.MaxThink)
	}
	if got := strengthBase(Config{}).Runner.MaxThink; got != defaultWall {
		t.Errorf("with no wall set, the deadline is %s, want the default wall %s", got, defaultWall)
	}
	if got := strengthBase(Config{Runner: aiseat.Config{MaxThink: time.Second}}).Runner.MaxThink; got != time.Second {
		t.Errorf("a caller's own MaxThink became %s, want it kept (1s)", got)
	}
}

// TestLockstepStrengthDealIsTheSameGameUnderLoadAndOtherIDs plays the
// deal that forked twice: once on an idle machine with one stream of
// UUIDs, and once with another stream while the machine is contended
// (one P, GOGC at 5, busy goroutines beside the game), and compares the
// move logs line for line. Before the fix the second game cast Opt at
// decision 1077 where the first passed.
//
// Gated on CMDCTRL_SCRYFALL_DUMP like the other curated-deck tests: the
// decks are built from the real catalog, and a contended game of ~2,000
// moves takes minutes. The nightly's curated-decks job sets the dump.
// Not parallel: it sets the process's UUID source, GOMAXPROCS and GOGC.
func TestLockstepStrengthDealIsTheSameGameUnderLoadAndOtherIDs(t *testing.T) {
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		t.Skip("needs CMDCTRL_SCRYFALL_DUMP: the decks are built from the real catalog")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatalf("load %s: %v", dump, err)
	}
	const seed, rot = 990906, 0 // the first deal of `--seed 990906`
	sc := StrengthConfig{
		Tables:   [][]string{{"azorius-counters", "group-hug", "mardu-vampires", "dimir-ninjas"}},
		Baseline: SeatSpec{Tier: "heuristic", Variant: VariantPinned},
		Current:  SeatSpec{Tier: "heuristic"},
	}
	cfg := strengthBase(Config{TurnBudget: 60, Wall: 20 * time.Minute, Index: idx, Runner: aiseat.Config{BlockGrace: -1}})
	cfg.Seats = strengthSeats(sc, 0, false)
	cfg = cfg.withDefaults()

	play := func(stream byte, contended bool) (GameResult, []string) {
		s := uint64(seed)
		uuid.SetRand(rand.NewChaCha8([32]byte{stream, byte(s), byte(s >> 8), byte(s >> 16)}))
		defer uuid.SetRand(nil)
		if contended {
			defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
			defer debug.SetGCPercent(debug.SetGCPercent(5))
			var stop atomic.Bool
			var wg sync.WaitGroup
			for range 6 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for n := 0; !stop.Load(); n++ {
						if n%1000 == 0 {
							runtime.Gosched()
						}
					}
				}()
			}
			defer wg.Wait()
			defer stop.Store(true)
		}
		log := &idFreeLog{}
		c := cfg
		c.Runner.Observer = log
		res, err := Play(context.Background(), c, seed, Order(len(c.Seats), rot, true))
		if err != nil {
			t.Fatalf("Play: %v", err)
		}
		return res, log.out
	}
	a, logA := play(1, false)
	b, logB := play(4, true)
	if a.Stalled || b.Stalled {
		t.Fatalf("a game stalled:\n%s\n%s", a.StallDump, b.StallDump)
	}
	if len(logA) < 50 {
		t.Fatalf("the first game logged %d moves; too few to mean anything", len(logA))
	}
	for i := 0; i < len(logA) && i < len(logB); i++ {
		if logA[i] != logB[i] {
			t.Fatalf("the deal forked at decision %d of %d/%d:\n  idle:      %s\n  contended: %s", i, len(logA), len(logB), logA[i], logB[i])
		}
	}
	if len(logA) != len(logB) || a.Turns != b.Turns || a.Winner != b.Winner {
		t.Fatalf("moves %d/%d, turns %d/%d, winner %d/%d", len(logA), len(logB), a.Turns, b.Turns, a.Winner, b.Winner)
	}
	t.Logf("deal %d replayed exactly: %d decisions, turn %d, winner %d, in %s idle and %s contended",
		seed, len(logA), a.Turns, a.Winner, a.Elapsed.Round(time.Millisecond), b.Elapsed.Round(time.Millisecond))
}

var idPattern = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// idFreeLog is a move log with every ID replaced by the order it was
// first seen in, so two games on different UUIDs compare line for line.
type idFreeLog struct {
	mu  sync.Mutex
	ids map[string]string
	out []string
}

func (l *idFreeLog) canon(id string) string {
	if c, ok := l.ids[id]; ok {
		return c
	}
	c := fmt.Sprintf("#%d", len(l.ids))
	l.ids[id] = c
	return c
}

func (l *idFreeLog) Observe(ev aiseat.DecisionEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ids == nil {
		l.ids = map[string]string{}
	}
	params := ""
	if ev.Index >= 0 && ev.Index < len(ev.Input.Moves) {
		params = string(ev.Input.Moves[ev.Index].Params)
	}
	l.out = append(l.out, idPattern.ReplaceAllStringFunc(fmt.Sprintf("%s applied=%v %q %s {%s}",
		ev.Seat, ev.Applied, ev.Label, params, ev.Reason), l.canon))
}
