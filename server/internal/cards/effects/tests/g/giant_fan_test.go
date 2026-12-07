package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Giant Fan and Everythingamajig (S82 gap8 g024, seam S8-12): move a counter
// from one permanent onto another; it becomes a kind the second permanent's
// text refers to, or a +1/+1 counter.

const (
	giantFanOracle         = "5e91120b-3375-44bb-8e6b-6dc05082eb41"
	everythingamajigOracle = "41beff6c-1496-4d74-a5d6-0459c2704072"
)

func TestGiantFanAndEverythingamajigAreFull(t *testing.T) {
	for oracle, name := range map[string]string{giantFanOracle: "Giant Fan", everythingamajigOracle: "Everythingamajig"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

type fanBoard struct {
	g                     *game.Game
	me                    *game.Player
	fan, from, time, none uuid.UUID
}

func fanTable(t *testing.T, name, oracle string) fanBoard {
	t.Helper()
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		"timey": {Name: "Timey", Text: "At the beginning of your upkeep, remove a time counter from this. Vanishing 2 (This enters with two time counters on it. At the beginning of your upkeep, remove a time counter from it.)"},
		"both":  {Name: "Both", Text: "{T}: Put a charge counter or an oil counter on this."},
		"none":  {Name: "None", Text: "Flying"},
	})
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	b := fanBoard{g: g, me: me}
	b.fan = effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", oracle, false)
	b.from = effectstest.B12Creature(g, opp.ID, "Holder", "Creature — Bear", 2, 2)
	b.time = effectstest.B12Creature(g, me.ID, "Timey", "Creature — Spirit", 1, 1)
	b.none = effectstest.B12Creature(g, me.ID, "None", "Creature — Bird", 1, 1)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, b.from).Counters = map[string]int{"charge": 2}
		effectstest.FindBattlefieldCardForTest(g, b.time).OracleID = "timey"
		effectstest.FindBattlefieldCardForTest(g, b.none).OracleID = "none"
	})
	return b
}

func (b fanBoard) activate(t *testing.T, idx int, targets []game.TargetRef) {
	t.Helper()
	effectstest.FloatForTest(b.g, b.me, "CCCC")
	if err := b.g.ActivateCatalogAbility(b.me.ID, b.fan, idx, game.ActivateAbilityParams{Strict: true, Targets: targets}); err != nil {
		t.Fatalf("activate %d: %v", idx, err)
	}
	effectstest.PassPriorityAroundTable(t, b.g)
}

func (b fanBoard) counters(id uuid.UUID) map[string]int {
	return effectstest.FindBattlefieldCardForTest(b.g, id).Counters
}

func TestGiantFanMovedCounterBecomesTheKindTheTextRefersTo(t *testing.T) {
	b := fanTable(t, "Giant Fan", giantFanOracle)
	b.activate(t, 0, nil)
	effectstest.AnswerChooseCards(t, b.g, b.me.ID, b.from)
	effectstest.AnswerChooseCards(t, b.g, b.me.ID, b.time)
	effectstest.PassPriorityAroundTable(t, b.g)
	if got := b.counters(b.from)["charge"]; got != 1 {
		t.Errorf("source has %d charge counters, want 1", got)
	}
	if got := b.counters(b.time)["time"]; got != 1 {
		t.Errorf("Timey has %d time counters, want 1 (counters %v)", got, b.counters(b.time))
	}
}

func TestGiantFanOtherwiseMakesAPlusOneCounter(t *testing.T) {
	b := fanTable(t, "Giant Fan", giantFanOracle)
	b.activate(t, 0, nil)
	effectstest.AnswerChooseCards(t, b.g, b.me.ID, b.from)
	effectstest.AnswerChooseCards(t, b.g, b.me.ID, b.none)
	effectstest.PassPriorityAroundTable(t, b.g)
	if got := b.counters(b.none)[game.CounterPlusOne]; got != 1 {
		t.Errorf("None has %d +1/+1 counters, want 1 (counters %v)", got, b.counters(b.none))
	}
	if got := b.counters(b.from)["charge"]; got != 1 {
		t.Errorf("source has %d charge counters, want 1", got)
	}
}

func TestEverythingamajigAsksWhichKindWhenTheTextNamesSeveral(t *testing.T) {
	b := fanTable(t, "Everythingamajig", everythingamajigOracle)
	both := effectstest.B12Permanent(b.g, b.me.ID, "Both", "Artifact")
	b.g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(b.g, b.from)
		c.Counters = map[string]int{"charge": 1, game.CounterPlusOne: 1}
		effectstest.FindBattlefieldCardForTest(b.g, both).OracleID = "both"
	})
	b.activate(t, 0, nil)
	effectstest.AnswerChooseCards(t, b.g, b.me.ID, b.from)
	effectstest.AnswerChooseCards(t, b.g, b.me.ID, both)
	effectstest.PassPriorityAroundTable(t, b.g)
	effectstest.BlbSTPickOption(t, b.g, b.me.ID, game.CounterPlusOne) // which counter moves
	effectstest.PassPriorityAroundTable(t, b.g)
	effectstest.BlbSTPickOption(t, b.g, b.me.ID, "oil") // what it becomes
	effectstest.PassPriorityAroundTable(t, b.g)
	if got := b.counters(both)["oil"]; got != 1 {
		t.Errorf("Both has %d oil counters, want 1 (counters %v)", got, b.counters(both))
	}
	if c := b.counters(b.from); c[game.CounterPlusOne] != 0 || c["charge"] != 1 {
		t.Errorf("source counters %v, want the +1/+1 gone and the charge kept", c)
	}
}

func TestEverythingamajigCounterAndProliferate(t *testing.T) {
	b := fanTable(t, "Everythingamajig", everythingamajigOracle)
	b.activate(t, 1, []game.TargetRef{{Kind: game.TargetCard, ID: b.none}})
	if got := b.counters(b.none)[game.CounterPlusOne]; got != 1 {
		t.Fatalf("None has %d +1/+1 counters, want 1", got)
	}
	b.g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(b.g, b.fan).Tapped = false })
	b.activate(t, 2, nil)
	effectstest.SettleAnsweringProliferate(t, b.g)
	if got := b.counters(b.none)[game.CounterPlusOne]; got != 2 {
		t.Errorf("after proliferate None has %d +1/+1 counters, want 2", got)
	}
}
