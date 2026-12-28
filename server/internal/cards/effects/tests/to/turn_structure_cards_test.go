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
	turnStructHazeOracle       = "daff0e7b-08f2-435f-97b9-9b000e94ffa8"
	turnStructSanctuaryOracle  = "6f98f270-f6ff-4029-bcdd-3e7f6483eb5d"
	turnStructEnervateOracle   = "f763d95e-87af-473f-9b1f-cf16221e5792"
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

// "At the beginning of the next turn's upkeep" is not an additional upkeep
// of the turn in progress (Sphinx of the Second Sun).
func TestNextTurnsUpkeepIsNotAnAddedUpkeepOfThisTurn(t *testing.T) {
	for _, c := range []struct {
		name string
		play func(t *testing.T, g *game.Game, me, opp *game.Player)
	}{
		{"Arcane Denial", func(t *testing.T, g *game.Game, me, opp *game.Player) {
			bolt := turnStructOpponentCasts(t, g, opp, me)
			effectstest.CastCatalogSpell(t, g, "Arcane Denial", "Instant", effectstest.ArcaneDenialOracle,
				[]game.TargetRef{{Kind: game.TargetCard, ID: bolt}})
		}},
		{"Mishra's Bauble", func(t *testing.T, g *game.Game, me, opp *game.Player) {
			bauble := effectstest.PushCatalogPermanent(g, me.ID, "Mishra's Bauble", "Artifact", effectstest.RprB13BaubleOracle, false)
			effectstest.B16Activate(t, g, me.ID, bauble, 0, game.ActivateAbilityParams{
				Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
			})
		}},
		{"Enervate", func(t *testing.T, g *game.Game, me, _ *game.Player) {
			bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
			effectstest.CastCatalogSpell(t, g, "Enervate", "Instant", turnStructEnervateOracle,
				[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.PushDiesCreatureForTest(g, me.ID, "Sphinx of the Second Sun", effectstest.SphinxOfTheSecondSunOracle, "Creature — Sphinx", 6, 6)
			effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
			c.play(t, g, me, opp)
			effectstest.PassPriorityAroundTable(t, g)
			if pick := effectstest.ChooseCardsChoiceFor(g, me.ID); pick != nil {
				effectstest.AnswerChooseCards(t, g, me.ID, pick.ChooseCards...)
			}
			if n := len(g.DelayedTriggers); n != 1 {
				t.Fatalf("setup: %d delayed triggers, want 1", n)
			}

			seq := g.Turn.Seq
			effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AdvanceTo(t, g, game.StepUpkeep)
			if g.Turn.Seq != seq {
				t.Fatalf("setup: turn %d, want the added upkeep of turn %d", g.Turn.Seq, seq)
			}
			if n := len(g.DelayedTriggers); n != 1 {
				t.Fatalf("the draw came in an additional upkeep of this turn, not the next turn's")
			}
			effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepUpkeep)
			if n := len(g.DelayedTriggers); n != 0 {
				t.Errorf("the draw did not come in the next turn's upkeep")
			}
		})
	}
}

// Paradox Haze adds an upkeep step "after this step": the draw step follows
// both upkeeps, and each of two Hazes adds one.
func TestParadoxHazeAddsTheUpkeepBeforeTheDrawStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for range 2 {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Paradox Haze", TypeLine: "Enchantment — Aura", OracleID: turnStructHazeOracle,
			Owner: me.ID, Controller: me.ID,
			AttachedTo: game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID},
		})
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.BlbGLSettleTriggerOrder(g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	var got []game.Step
	for len(got) < 4 {
		got = append(got, effectstest.StepOnce(t, g).Step)
	}
	want := []game.Step{game.StepUpkeep, game.StepUpkeep, game.StepDraw, game.StepPrecombatMain}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("after the first upkeep: %v, want %v", got, want)
		}
	}
}

// Elfhame Sanctuary's "you skip your draw step this turn" is this turn's
// alone: a second Sanctuary skips the same step, not the next turn's.
func TestTwoElfhameSanctuariesSkipOneTurnsDrawStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 0)
	for range 12 {
		effectstest.SeedLibraryTop(me, "Filler", "Sorcery", "{1}")
	}
	for range 2 {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		effectstest.PushCatalogPermanent(g, me.ID, "Elfhame Sanctuary", "Enchantment", turnStructSanctuaryOracle, false)
	}
	drawStepCame := func(accept bool) bool {
		t.Helper()
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		seq := g.Turn.Seq
		effectstest.BlbGLSettleTriggerOrder(g, me.ID)
		for range 2 {
			effectstest.TfSettle(t, g)
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, accept)
			effectstest.TfSettle(t, g)
			if accept {
				effectstest.AnswerSearchNamed(t, g, me.ID, "Forest")
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		start := len(g.Events)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		if g.Turn.Seq != seq {
			t.Fatalf("setup: turn %d, want %d", g.Turn.Seq, seq)
		}
		for _, ev := range g.Events[start:] {
			if ev.Kind == game.EventStepBegan && ev.Step == game.StepDraw {
				return true
			}
		}
		return false
	}
	if drawStepCame(true) {
		t.Fatal("the draw step of the turn of the searches was not skipped")
	}
	if !drawStepCame(false) {
		t.Error("the next turn's draw step was skipped, with no search that turn")
	}
}
