package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cards that name a step or phase of "the next" or "this" turn, on turns
// that hold more, or fewer, phases than usual.

const (
	turnStructManaSculptOracle = "35e2f82e-7ca3-4a92-9134-b7999eef5337"
)

// turnStructOpponentCasts has opp cast a three-mana instant at me in the
// step in progress.
func turnStructOpponentCasts(t *testing.T, g *game.Game, opp, me *game.Player) uuid.UUID {
	t.Helper()
	id := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Big Bolt", TypeLine: "Instant",
		OracleID: effectstest.LightningBoltOracle, ManaCost: "{2}{R}", Owner: opp.ID, Controller: opp.ID})
	effectstest.FloatMana(t, g, opp, "{C}{C}{R}")
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}},
	}); err != nil {
		t.Fatalf("the opponent casts Big Bolt: %v", err)
	}
	return id
}

// turnStructRefundCounters are the two counterspells whose refund comes "at
// the beginning of your next main phase" without a clash to win first.
var turnStructRefundCounters = []struct{ name, oracle string }{
	{"Mana Drain", effectstest.ManaDrainOracle},
	{"Mana Sculpt", turnStructManaSculptOracle},
}

// turnStructCounter counters an opponent's three-mana spell in the step in
// progress on my turn, and checks that no mana has come yet.
func turnStructCounter(t *testing.T, g *game.Game, me, opp *game.Player, name, oracle string) {
	t.Helper()
	effectstest.PushCatalogPermanent(g, me.ID, "Wizard", "Creature — Human Wizard", "", false)
	bolt := turnStructOpponentCasts(t, g, opp, me)
	effectstest.CastCatalogSpell(t, g, name, "Instant", oracle, []game.TargetRef{{Kind: game.TargetCard, ID: bolt}})
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(bolt) {
		t.Fatalf("%s did not counter the spell", name)
	}
	if n := len(effectstest.Batch01PoolColors(me)); n != 0 {
		t.Fatalf("%s: %d mana before the next main phase", name, n)
	}
}

// "Your next main phase" is an added one of the same turn when there is one:
// cast in the second main phase, after Relentless Assault, the refund comes
// in the main phase that spell added.
func TestNextMainPhaseRefundComesInAnAddedMainPhaseOfTheSameTurn(t *testing.T) {
	for _, c := range turnStructRefundCounters {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPostcombatMain)
			effectstest.CastCatalogSpell(t, g, "Relentless Assault", "Sorcery", effectstest.RelentlessAssaultOracle, nil)
			effectstest.PassPriorityAroundTable(t, g)
			turnStructCounter(t, g, me, opp, c.name, c.oracle)

			seq := g.Turn.Seq
			effectstest.StepOnce(t, g)
			effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
			effectstest.PassPriorityAroundTable(t, g)
			if g.Turn.Seq != seq {
				t.Fatalf("setup: turn %d, want the added main phase of turn %d", g.Turn.Seq, seq)
			}
			if got := len(effectstest.Batch01PoolColors(me)); got != 3 {
				t.Errorf("%d mana at the beginning of the added main phase, want 3", got)
			}
		})
	}
}

// Cast in the first main phase of a turn that ends before its second, the
// refund comes in the first main phase of the caster's next turn, and once.
func TestNextMainPhaseRefundComesInTheNextTurnsFirstMainWhenTheTurnEndsEarly(t *testing.T) {
	for _, c := range turnStructRefundCounters {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			sundial := effectstest.PushCatalogPermanent(g, me.ID, "Sundial of the Infinite", "Artifact", effectstest.SundialOracle, false)
			effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
			turnStructCounter(t, g, me, opp, c.name, c.oracle)
			effectstest.FloatMana(t, g, me, "{C}")
			if err := g.ActivateCatalogAbility(me.ID, sundial, 0, game.ActivateAbilityParams{}); err != nil {
				t.Fatalf("activate Sundial: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.DiscardIfOwed(t, g)
			effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepPostcombatMain)
			effectstest.PassPriorityAroundTable(t, g)
			if got := len(effectstest.Batch01PoolColors(me)); got != 0 {
				t.Fatalf("%d mana in another player's main phase", got)
			}

			effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
			effectstest.PassPriorityAroundTable(t, g)
			if got := len(effectstest.Batch01PoolColors(me)); got != 3 {
				t.Errorf("%d mana at the beginning of the next first main phase, want 3", got)
			}
			effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPostcombatMain)
			effectstest.PassPriorityAroundTable(t, g)
			if got := len(effectstest.Batch01PoolColors(me)); got != 0 {
				t.Errorf("%d mana again in the second main phase, want 0", got)
			}
		})
	}
}
