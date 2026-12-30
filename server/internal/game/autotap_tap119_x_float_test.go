package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap119_x_float_test.go — tap119 (#10165). The held-cards judge
// weighs a held card at X as zero, and #7905 credits the mana a plan
// leaves floating toward a held card cast in this step. Together they
// made a plan that taps one more land look better: with Nissa out,
// Thought Vessel's {2} tapped a Mountain beside the doubled Forest, so a
// {G} floated that "paid" Heaven // Earth's Heaven for X = 0 (seed
// 1181810104, turn 18). Heaven for X = 0 does nothing, the bot never cast
// it, and the {G} was lost at the step's end. The float credit now weighs
// an X spell at X as one. Here the planner tests' Crypt Ghast stub
// doubles the Swamp, as Nissa doubles a Forest.

// tap119Table is a doubled Swamp, a Mountain and Thought Vessel in hand,
// in the precombat main phase, beside `held`.
func tap119Table(t *testing.T, held func(owner uuid.UUID) Card) (g *Game, p *Player, swamp, mountain, vessel uuid.UUID) {
	t.Helper()
	g, p, _ = triggerTable(t)
	advanceTo(t, g, StepPrecombatMain)
	p.Hand.Cards = nil
	pushPlannerSource(g, p, "Crypt Ghast", "Creature — Spirit", plannerGhastOracle)
	swamp = pushLandFor(g, p, "Swamp", "Basic Land — Swamp")
	mountain = pushLandFor(g, p, "Mountain", "Basic Land — Mountain")
	c := held(p.ID)
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	vessel = pushHandSpell(p, "Thought Vessel", "Artifact", "{2}")
	return g, p, swamp, mountain, vessel
}

// tap119Paid fails unless the doubled Swamp alone paid and nothing floats.
func tap119Paid(t *testing.T, g *Game, p *Player, swamp, mountain uuid.UUID) {
	t.Helper()
	if !tappedForTest(g, swamp) || tappedForTest(g, mountain) {
		t.Errorf("tapped: Swamp %v, Mountain %v; want the doubled Swamp alone",
			tappedForTest(g, swamp), tappedForTest(g, mountain))
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

func TestAutoTapDoesNotFloatManaForAHeldXSpellAtXZero(t *testing.T) {
	for name, held := range map[string]func(uuid.UUID) Card{
		"an X instant": func(o uuid.UUID) Card {
			c := NewCard("Drain the Well", o)
			c.TypeLine, c.ManaCost = "Instant", "{X}{B}"
			return c
		},
		"a split card's X halves (Heaven // Earth)": func(o uuid.UUID) Card {
			return splitFixture(o,
				Face{Name: "Heaven", TypeLine: "Instant", ManaCost: "{X}{B}", Colors: []string{"B"}, OracleText: "Heaven text."},
				Face{Name: "Earth", TypeLine: "Sorcery", ManaCost: "{X}{R}{R}", Colors: []string{"R"}, OracleText: "Earth text."})
		},
	} {
		t.Run(name, func(t *testing.T) {
			g, p, swamp, mountain, vessel := tap119Table(t, held)
			castHeld(t, g, p, vessel)
			tap119Paid(t, g, p, swamp, mountain)
		})
	}
}

// The guard, #7905's owner decision: a held instant with no X that the
// floated {B} pays still has the Mountain tapped beside the Swamp, so the
// instant can be cast in this step.
func TestAutoTapStillFloatsManaForAHeldInstantWithoutX(t *testing.T) {
	g, p, swamp, mountain, vessel := tap119Table(t, func(o uuid.UUID) Card {
		c := NewCard("Fatal Push", o)
		c.TypeLine, c.ManaCost = "Instant", "{B}"
		return c
	})
	castHeld(t, g, p, vessel)
	if !tappedForTest(g, swamp) || !tappedForTest(g, mountain) {
		t.Errorf("tapped: Swamp %v, Mountain %v; want both, floating {B} for the held instant",
			tappedForTest(g, swamp), tappedForTest(g, mountain))
	}
}
