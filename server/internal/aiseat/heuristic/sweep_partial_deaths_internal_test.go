package heuristic

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_partial_deaths_internal_test.go pins Config.CountPartialSweepDeaths
// (#9144): a partial sweep's deaths count for partialShare each, for every
// reader of what a sweep's deaths set off.

var (
	partialDestroy = []protocol.SweepView{{Matches: "creatures", How: "destroy", Partial: true}}
	// cauldronRow is Cauldron of Essence's: a creature its controller
	// controls dies, each opponent loses 1.
	cauldronRow = protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1}
)

// partialPolicies is the default policy and the same with the switch off.
func partialPolicies() (on, off *Policy) {
	cfg := DefaultConfig()
	on = NewWithConfig(cfg)
	cfg.CountPartialSweepDeaths = false
	return on, NewWithConfig(cfg)
}

// cauldronBoard is #8272's: seat B's Cauldron of Essence and n creatures.
func cauldronBoard(t *testing.T, p *Policy, life, n int) *state {
	bf := []protocol.CardView{loopEnchantment("cauldron", seatB.String(), cauldronRow)}
	for i := range n {
		bf = append(bf, deathBody(string(rune('a'+i)), seatB))
	}
	return deathBoard(t, p, [3]int{life, 30, 30}, nil, bf...)
}

func TestAPartialSweepPaysTheDrainsItExpects(t *testing.T) {
	on, off := partialPolicies()
	for _, c := range []struct {
		n, life, loss int
		refused       bool
	}{
		{n: 14, life: 14, loss: 7},
		{n: 14, life: 8, loss: 7},
		{n: 14, life: 7, loss: 7, refused: true},
		{n: 13, life: 20, loss: 7}, // half a point rounds up
		{n: 1, life: 20, loss: 1},
	} {
		st := cauldronBoard(t, on, c.life, c.n)
		if got := st.sweepDrainLoss(partialDestroy, 0, true); got != c.loss {
			t.Errorf("%d creatures: expected drain %d, want %d", c.n, got, c.loss)
		}
		cost, refused := on.sweepDrainCost(st, partialDestroy, 0, nil)
		if refused != c.refused || (!refused && cost != st.w.LifeCostValue(c.life, c.loss)) {
			t.Errorf("%d creatures at %d life: cost %.2f, refused %v; want refused %v", c.n, c.life, cost, refused, c.refused)
		}
		if cost, refused := off.sweepDrainCost(cauldronBoard(t, off, c.life, c.n), partialDestroy, 0, nil); cost != 0 || refused {
			t.Errorf("switch off: cost %.2f, refused %v; the test no longer shows the difference", cost, refused)
		}
	}
	// A whole sweep is what it was.
	if got := cauldronBoard(t, on, 20, 14).sweepDrainLoss(destroyAll, 0, true); got != 14 {
		t.Errorf("a whole sweep's drain = %d, want 14", got)
	}
	// One that deals X damage drains for what dies at that X.
	xDamage := []protocol.SweepView{{Matches: "creatures", How: "damage", AmountIsX: true}}
	for x, want := range map[int]int{0: 0, 20: 14} {
		if got := cauldronBoard(t, on, 20, 14).sweepDrainLoss(xDamage, x, true); got != want {
			t.Errorf("X damage at X = %d: drain %d, want %d", x, got, want)
		}
	}
}

// Beside a whole sweep, a partial one adds half of what it takes besides.
func TestAPartialSweepBesideAWholeOne(t *testing.T) {
	on, _ := partialPolicies()
	st := cauldronBoard(t, on, 30, 4)
	for _, id := range []string{"a", "b"} {
		st.bf[id].Power = 5
	}
	both := []protocol.SweepView{{Matches: "creatures_power_4_or_greater", How: "destroy"}, partialDestroy[0]}
	if got := st.sweepDrainLoss(both, 0, true); got != 3 {
		t.Errorf("two sure deaths and two possible ones drain %d, want 3", got)
	}
}

// What the sweep is known to spare, or takes without killing, is no death.
func TestAPartialSweepsSparedCreaturesDoNotDie(t *testing.T) {
	on, off := partialPolicies()
	for name, s := range map[string]protocol.SweepView{
		"exile":             {Matches: "creatures", How: "exile", Partial: true},
		"bounce":            {Matches: "creatures", How: "bounce", Partial: true},
		"spares Humans":     {Matches: "creatures", How: "destroy", Partial: true, SparesSubtype: "Human"},
		"below its X floor": {Matches: "creatures", How: "destroy", Partial: true, MinX: 5},
	} {
		if got := cauldronBoard(t, on, 20, 4).sweepDrainLoss([]protocol.SweepView{s}, 0, true); got != 0 {
			t.Errorf("%s: drain %d, want 0", name, got)
		}
	}
	// The cast's spares: Showstopping Surprise's target.
	spares := map[string]bool{"a": true}
	if got := cauldronBoard(t, on, 20, 4).sweepDrainLossSparing(destroyAll, 0, spares, true); got != 3 {
		t.Errorf("a whole sweep that spares one of four drains %d, want 3", got)
	}
	if got := cauldronBoard(t, off, 20, 4).sweepDrainLossSparing(destroyAll, 0, spares, true); got != 4 {
		t.Errorf("switch off: %d, want 4", got)
	}
}

func TestAPartialSweepsOtherDeathReaders(t *testing.T) {
	on, off := partialPolicies()
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	b := seatB.String()

	// Aftermath: half of what the same whole sweep gives back.
	wurm := deathBody("wurmcoil", seatB, protocol.PurposeView{Fires: "self_dies", Tokens: 2, CreatureTokens: 2, CreatureTokenPower: 3, CreatureTokenToughness: 3})
	st := deathBoard(t, on, [3]int{20, 20, 20}, nil, wurm)
	whole, half := st.sweepAftermath(destroyAll, 0, nil)[b], st.sweepAftermath(partialDestroy, 0, nil)[b]
	if whole >= 0 || !near(half, whole/2) {
		t.Errorf("aftermath: partial %.2f, whole %.2f; want half", half, whole)
	}
	if got := deathBoard(t, off, [3]int{20, 20, 20}, nil, wurm).sweepAftermath(partialDestroy, 0, nil)[b]; got != 0 {
		t.Errorf("switch off: aftermath %.2f, want 0", got)
	}

	// The bot's own Life Insurance.
	insurance := loopEnchantment("insurance", seatA.String(), protocol.PurposeView{Fires: "nontoken_creature_dies", ControllerLosesLife: 1})
	st = deathBoard(t, on, [3]int{20, 20, 20}, nil, insurance, deathBody("x", seatB), deathBody("y", seatB), deathBody("z", seatC))
	if w, h := st.sweepOwnDeathLoss(destroyAll, 0, nil), st.sweepOwnDeathLoss(partialDestroy, 0, nil); w != 3 || h != 2 {
		t.Errorf("own death loss: whole %d, partial %d; want 3 and 2", w, h)
	}

	// The bot's own drains: half the value, and no kill claimed on deaths
	// that may not happen.
	mine := loopEnchantment("artist", seatA.String(), protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: 1})
	bodies := []protocol.CardView{mine, deathBody("x", seatB), deathBody("y", seatB), deathBody("z", seatC), deathBody("w", seatC)}
	st = deathBoard(t, on, [3]int{20, 30, 30}, nil, bodies...)
	w, _ := on.ownSweepDrainValue(st, destroyAll, 0, nil)
	h, _ := on.ownSweepDrainValue(st, partialDestroy, 0, nil)
	if w <= 0 || !near(h, w/2) {
		t.Errorf("own drains: partial %.2f, whole %.2f; want half", h, w)
	}
	st = deathBoard(t, on, [3]int{20, 4, 30}, nil, bodies...)
	w, _ = on.ownSweepDrainValue(st, destroyAll, 0, nil)
	h, _ = on.ownSweepDrainValue(st, partialDestroy, 0, nil)
	if w < on.cfg.LethalBonus || h >= on.cfg.LethalBonus {
		t.Errorf("own drains at 4 life: whole %.2f, partial %.2f; want only the whole sweep to claim the kill", w, h)
	}
}

// A partial sweep into an assembled loop is refused when it is expected to
// drain at least 1: two possible deaths, not one.
func TestAPartialSweepIntoAnAssembledLoop(t *testing.T) {
	on, off := partialPolicies()
	b := seatB.String()
	board := func(p *Policy, n int) *state {
		bf := []protocol.CardView{loopEnchantment("bond", b, bondRow), loopEnchantment("blood", b, bloodRow),
			loopEnchantment("cauldron", b, cauldronRow)}
		for i := range n {
			bf = append(bf, deathBody(string(rune('a'+i)), seatB))
		}
		return deathBoard(t, p, [3]int{12, 8, 20}, nil, bf...)
	}
	if !board(on, 2).sweepStartsDrainLoop(on.cfg, partialDestroy, 0, nil) {
		t.Errorf("two possible deaths into the loop do not read as starting it")
	}
	if board(on, 1).sweepStartsDrainLoop(on.cfg, partialDestroy, 0, nil) {
		t.Errorf("one possible death reads as starting the loop")
	}
	if board(off, 2).sweepStartsDrainLoop(off.cfg, partialDestroy, 0, nil) {
		t.Errorf("switch off reads a partial sweep's deaths")
	}
}

func TestCountPartialSweepDeathsIsOffInTheBaseline(t *testing.T) {
	if BaselineConfig().CountPartialSweepDeaths || !DefaultConfig().CountPartialSweepDeaths {
		t.Errorf("CountPartialSweepDeaths wants on in DefaultConfig and off in BaselineConfig")
	}
}
