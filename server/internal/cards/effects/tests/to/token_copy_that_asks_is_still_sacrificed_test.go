package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards" // every card: tests look cards up by name
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fault 3: "Sacrifice it at the beginning of the next end step" is dropped
// when the token asks a question as it enters (riot here), because the card
// reads the token back on the next line, before the question is answered
// (CR 608.2c, 603.7, 707.5).

const tcaKikiJikiOracle = "a34b7416-cfe3-4a1e-a8c1-a3056b747519"

// tcaCopyThenEndStep activates row idx of source on the Goblin, answers
// riot with the counter and reports whether the token outlives the end step.
func tcaCopyThenEndStep(t *testing.T, g *game.Game, source, goblin uuid.UUID, idx int) (survived bool) {
	t.Helper()
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	if err := g.ActivateCatalogAbility(me.ID, source, idx, game.ActivateAbilityParams{
		Targets: effectstest.CardTargets(goblin),
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerRiotFor(t, g, true)
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.TokensNamed(g, "Zhur-Taa Goblin")
	if len(toks) != 1 {
		t.Fatalf("%d Goblin tokens, want 1", len(toks))
	}
	effectstest.AdvanceToEndStepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(goblin) {
		t.Error("the copied Goblin itself is gone")
	}
	return g.Battlefield.Contains(toks[0].InstanceID)
}

// CONTROL: Kiki-Jiki, Mirror Breaker schedules the sacrifice
// from the creation's own tail.
func TestControlKikiJikiSacrificesARiotCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	kiki := effectstest.B12Push(g, me.ID, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", tcaKikiJikiOracle, 2, 2)
	if tcaCopyThenEndStep(t, g, kiki, effectstest.RiotGoblin(g, me.ID), 0) {
		t.Error("Kiki-Jiki's token survived the end step")
	}
}

// Reflection of Kiki-Jiki: the event-cursor form.
func TestReflectionOfKikiJikiSacrificesARiotCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	card := effectstest.ImportToHand(effectstest.TransformRow(effects.FableOfTheMirrorBreakerOracleID,
		"Fable of the Mirror-Breaker", "Enchantment — Saga", "{2}{R}",
		"Reflection of Kiki-Jiki", "Enchantment Creature — Goblin Shaman",
		"2", "2", []string{"R"}), me)
	var reflection uuid.UUID
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == card {
				me.Hand.Cards[i].SetFace(1)
			}
		}
		var err error
		if reflection, err = g.PutFromHandOntoBattlefieldForEffect(card, game.HandEntryOptions{}); err != nil {
			t.Errorf("put Reflection onto the battlefield: %v", err)
			return
		}
		effectstest.FindBattlefieldCardForTest(g, reflection).SummonedThisTurn = false
	})
	if tcaCopyThenEndStep(t, g, reflection, effectstest.RiotGoblin(g, me.ID), 0) {
		t.Error("Reflection of Kiki-Jiki's token survived the end step: the sacrifice was never scheduled")
	}
}

// Saheeli Rai: the form that reads CreateTokensForEffect's returned slice.
func TestSaheeliRaiExilesARiotCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	saheeli := effectstest.PushWalkerForTest(g, me.ID, "Saheeli Rai", effectstest.SaheeliRaiOracle, 3)
	if tcaCopyThenEndStep(t, g, saheeli, effectstest.RiotGoblin(g, me.ID), 1) {
		t.Error("Saheeli Rai's token survived the end step: the exile was never scheduled")
	}
}
