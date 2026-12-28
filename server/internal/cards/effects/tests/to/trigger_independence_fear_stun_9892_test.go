package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_fear_stun_9892_test.go — #9892 (data147, seed
// 14711202): two Fear of Sleep Paralysis eerie triggers asked for an order
// eight times in one game, because the row was a closure. Each trigger
// taps its own target and puts a stun counter on it, both chosen as it
// went on the stack (CR 603.3d): two taps and two stun counters give the
// same board in either order, even on one creature, and a draw beside
// them changes nothing. The row now declares the two steps.

const (
	t9892UntapProbe = "test-9892-eerie-untap-probe"
	t9892DrawProbe  = "test-9892-eerie-draw-probe"
)

func init() {
	// "Eerie — untap up to one target creature": writes the tapped state
	// the Fear's tap writes, so the two still ask on one creature.
	effects.Register(effects.Spec{
		OracleID: t9892UntapProbe,
		Name:     "Eerie Untap Probe",
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Eerie("Eerie Untap Probe — untap up to one target creature",
				effects.Do(effects.UntapChosenTarget{})), effects.TargetCreature("up to one target creature").WithCount(0, 1)),
		},
	})
	// "Eerie — draw a card" (They Came from the Pipes' draw, as data).
	effects.Register(effects.Spec{
		OracleID: t9892DrawProbe,
		Name:     "Eerie Draw Probe",
		Triggered: []game.TriggeredAbility{
			effects.Eerie("Eerie Draw Probe — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}

func TestFearOfSleepParalysisDeclaresTapAndStun(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Fear of Sleep Paralysis"))
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	fp := rows[0].Footprint
	if len(fp) != 2 || fp[0].Kind != game.FootprintTapTargets || fp[1].Kind != game.FootprintCounterOnTargets || fp[1].Counter != game.CounterStun || fp[1].N != 1 {
		t.Fatalf("footprint %+v, want a tap of the target, then one stun counter on it", fp)
	}
}

// t9892Enchant puts two Fears and the probes named under me, n Grizzly
// Bears under the next seat, then casts an enchantment. Each target pick
// takes pick(i) among the Bears. It settles the stack and returns the
// first order prompt.
func t9892Enchant(t *testing.T, bears int, pick func(i int) int, beside ...string) (*game.Game, *game.Player, []uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 2; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Fear of Sleep Paralysis", "Enchantment Creature — Nightmare", effectstest.OracleByName("Fear of Sleep Paralysis"), false)
	}
	for _, o := range beside {
		effectstest.PushCatalogPermanent(g, me.ID, "Probe", "Artifact", o, false)
	}
	var theirs []uuid.UUID
	for i := 0; i < bears; i++ {
		theirs = append(theirs, effectstest.B21Push(g, opp.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2))
	}
	effectstest.CastCatalogSpell(t, g, "Test Aura", "Enchantment", "", nil)
	var first *game.PendingChoice
	n := 0
	for i := 0; i < 128; i++ {
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: theirs[pick(n)%len(theirs)]}); err != nil {
				t.Fatalf("pick: %v", err)
			}
			n++
			continue
		}
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if first == nil {
				cp := *c
				first = &cp
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingTriggers) == 0 {
			return g, me, theirs, first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil, nil, nil, nil
}

func t9892Bear(t *testing.T, g *game.Game, id uuid.UUID, stun int) {
	t.Helper()
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		t.Fatal("a Bear left the battlefield")
	}
	if !c.Tapped || c.Counters[game.CounterStun] != stun {
		t.Errorf("Bear: tapped %v, %d stun counters, want tapped with %d", c.Tapped, c.Counters[game.CounterStun], stun)
	}
}

func TestTwoFearsOfSleepParalysisDoNotAsk(t *testing.T) {
	t.Run("different targets", func(t *testing.T) {
		g, _, theirs, first := t9892Enchant(t, 2, func(i int) int { return i })
		if first != nil {
			t.Fatalf("two Fears at two Bears asked: %q", first.TriggerOrderWhy)
		}
		t9892Bear(t, g, theirs[0], 1)
		t9892Bear(t, g, theirs[1], 1)
	})
	t.Run("one target", func(t *testing.T) {
		g, _, theirs, first := t9892Enchant(t, 1, func(int) int { return 0 })
		if first != nil {
			t.Fatalf("two Fears at one Bear asked: %q", first.TriggerOrderWhy)
		}
		t9892Bear(t, g, theirs[0], 2)
	})
	t.Run("beside a draw", func(t *testing.T) {
		g, me, theirs, first := t9892Enchant(t, 2, func(i int) int { return i }, t9892DrawProbe)
		_ = me
		if first != nil {
			t.Fatalf("two Fears beside a draw asked: %q", first.TriggerOrderWhy)
		}
		t9892Bear(t, g, theirs[0], 1)
	})
}

// An untap of the creature a Fear taps: tap then untap leaves it untapped,
// untap then tap leaves it tapped. That batch still asks.
func TestFearOfSleepParalysisStillAsksBesideAnUntapOfItsTarget(t *testing.T) {
	_, _, _, first := t9892Enchant(t, 1, func(int) int { return 0 }, t9892UntapProbe)
	if first == nil {
		t.Fatal("a Fear's tap beside an untap of the same Bear did not ask")
	}
	if !strings.Contains(first.TriggerOrderWhy, "Grizzly Bears") {
		t.Logf("why: %q", first.TriggerOrderWhy)
	}
}
