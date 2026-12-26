package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_induced_gain_8553_test.go — #8553: a described
// "whenever you gain life, (target / each) opponent loses …" row's
// triggers are read as items of the batch, like #8152's draws, so it is
// no longer a reactor to every gain.

const vitoOracle = "7336a541-3ae9-4ab2-acb8-f574c0a5b3a9"

// gainDrainBoard is Zulaport Cutthroat's drain beside Pitiless Plunderer's
// Treasure, on a Bear's death, with the life-gain row given.
func gainDrainBoard(t *testing.T, name, typeLine, oracle string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	return g, me, bear
}

func gainOpponentsLife(g *game.Game, me *game.Player) int {
	n := 0
	for _, p := range g.Seats {
		if p != nil && p.ID != me.ID {
			n += p.Life
		}
	}
	return n
}

// The drain's gain triggers Vito (a target opponent), Sanguine Bond (the
// same row) or Marauding Blight-Priest (each opponent). The induced loss
// commutes with the Treasure and the drain, so none asks.
func TestALifeGainDrainBesideATokenDoesNotAsk(t *testing.T) {
	for _, row := range []struct{ name, typeLine, oracle string }{
		{"Vito, Thorn of the Dusk Rose", "Legendary Creature — Vampire Cleric", vitoOracle},
		{"Sanguine Bond", "Enchantment", effectstest.B04SanguineBondOracle},
		{"Marauding Blight-Priest", "Creature — Vampire Cleric", effectstest.B10MaraudingBlightPriestOracle},
	} {
		g, me, bear := gainDrainBoard(t, row.name, row.typeLine, row.oracle)
		life, opps := me.Life, gainOpponentsLife(g, me)
		wipe(g, bear)
		asked := false
		for i := 0; i < 8 && !asked; i++ {
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Errorf("%s: asked for an order: %q", row.name, ch.TriggerOrderWhy)
				asked = true
			}
			// The induced trigger's "target opponent", as it goes on the stack.
			effectstest.AnswerPickTargetPlayerIfOpen(t, g, g.Seats[1].ID)
		}
		if asked {
			continue
		}
		if me.Life != life+1 {
			t.Errorf("%s: my life %d → %d, want +1", row.name, life, me.Life)
		}
		if opps <= gainOpponentsLife(g, me)+3 {
			t.Errorf("%s: the opponents lost %d in all, want more than the drain's 3", row.name, opps-gainOpponentsLife(g, me))
		}
	}
}

// Where the induced loss can show, it still asks: Blood Artist's drain
// aims at an opponent at 2 life, whom the drains and Sanguine Bond's
// losses can take out partway. If that happens before Blood Artist
// resolves, its target is gone, I gain nothing from it, and the Bond
// triggers once fewer (the elimination rule).
func TestALifeGainDrainThatCanEliminateStillAsks(t *testing.T) {
	g, me, bear := gainDrainBoard(t, "Sanguine Bond", "Enchantment", effectstest.B04SanguineBondOracle)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", effectstest.BloodArtistOracle, false)
	low := g.Seats[1]
	g.WithWriteLock(func() { low.Life = 2 })
	wipe(g, bear)
	effectstest.SettleUntilOrderPrompt(t, g)
	effectstest.AnswerPickTargetPlayerIfOpen(t, g, low.ID)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Error("an opponent the losses can take out partway must keep the prompt")
	}
}

// An undescribed reactor to the induced loss keeps asking: Exquisite
// Blood gains me life off each opponent's loss, which triggers Vito again.
func TestALifeGainDrainBesideExquisiteBloodStillAsks(t *testing.T) {
	g, me, bear := gainDrainBoard(t, "Vito, Thorn of the Dusk Rose", "Legendary Creature — Vampire Cleric", vitoOracle)
	effectstest.PushCatalogPermanent(g, me.ID, "Exquisite Blood", "Enchantment", effectstest.B04ExquisiteBloodOracle, false)
	wipe(g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Error("Exquisite Blood must keep the prompt")
	}
}

// The issue's repro (8080307): an opponent's creature dies, Sangromancer
// may gain me 3 and Elenda, the Dusk Rose gets a +1/+1 counter, under my
// Vito. Vito's loss lands on an opponent and commutes with the counter.
func TestSangromancerBesideElendaUnderVitoDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Vito, Thorn of the Dusk Rose", "Legendary Creature — Vampire Cleric", vitoOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Sangromancer", "Creature — Vampire Shaman", effectstest.B18SangromancerOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Elenda, the Dusk Rose", "Legendary Creature — Vampire Knight", "ce35f262-b93f-4409-8b33-26a7ed7abac8", false)
	bear := effectstest.PushCatalogPermanent(g, opp.ID, "Bear", "Creature — Bear", "", false)
	wipe(g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}
