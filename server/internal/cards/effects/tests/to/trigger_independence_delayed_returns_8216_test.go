package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_delayed_returns_8216_test.go — #8216: the delayed
// returns to hand (Ilharg's, Greasefang's and Zara's object-keyed body;
// The Locust God's return from a graveyard) and Otherworldly Journey's
// return with a +1/+1 counter declare their footprints, so they are
// compared with the rest of their batch instead of always asking.

// graveyardBear puts a vanilla creature card into owner's graveyard, as a
// dies trigger leaves it.
func graveyardBear(owner *game.Player) uuid.UUID {
	id := uuid.New()
	owner.Graveyard.PushTop(game.Card{InstanceID: id, Owner: owner.ID, Controller: owner.ID, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	return id
}

// Each return beside God-Pharaoh's Statue gives no prompt, and the card
// ends where the return puts it.
func TestDelayedReturnsBesideStatueDoNotAsk(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player) uuid.UUID
		check func(g *game.Game, me *game.Player, id uuid.UUID) bool
	}{
		{"Ilharg's return to hand", func(g *game.Game, me *game.Player) uuid.UUID {
			b := effectstest.PushBattlefieldCreature(g, me.ID)
			scheduleObjectAtEndStep(g, me.ID, "Ilharg, the Raze-Boar — return the creature", effects.ZaraReturnToHandBody, b, game.EffectParams{})
			return b
		}, func(g *game.Game, me *game.Player, id uuid.UUID) bool { return me.Hand.Contains(id) }},
		{"The Locust God's return from the graveyard", func(g *game.Game, me *game.Player) uuid.UUID {
			b := graveyardBear(me)
			scheduleAtEndStep(g, me.ID, "The Locust God — return it to its owner's hand", effects.ReturnListedGraveyardToHandBody, b)
			return b
		}, func(g *game.Game, me *game.Player, id uuid.UUID) bool { return me.Hand.Contains(id) }},
		{"Otherworldly Journey's return with a counter", func(g *game.Game, me *game.Player) uuid.UUID {
			b := exiledBear(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Otherworldly Journey — return the exiled card", effects.ReturnExiledWithAPlusOneCounterBody, b)
			return b
		}, func(g *game.Game, me *game.Player, id uuid.UUID) bool {
			bears := effectstest.BattlefieldIDsNamed(g, "Bear")
			if len(bears) != 1 {
				return false
			}
			c, _ := g.LookupCardForEffect(bears[0])
			return c.Counters[game.CounterPlusOne] == 1
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		pushStatue(g, me.ID)
		id := c.setup(g, me)
		life := opp.Life
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Errorf("%s: asked for an order: %q", c.name, ch.TriggerOrderWhy)
			continue
		}
		effectstest.SettleWithoutPrompts(t, g)
		if !c.check(g, me, id) {
			t.Errorf("%s: the card isn't where the return puts it", c.name)
		}
		if opp.Life != life-1 {
			t.Errorf("%s: opponent at %d, want %d", c.name, opp.Life, life-1)
		}
	}
}

// What can show keeps the prompt: a watcher of permanents leaving, and the
// same creature both returned and sacrificed.
func TestDelayedReturnsStillAskWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"Zulaport Cutthroat beside a return to hand", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
			pushStatue(g, me.ID)
			scheduleObjectAtEndStep(g, me.ID, "Ilharg, the Raze-Boar — return the creature", effects.ZaraReturnToHandBody, effectstest.PushBattlefieldCreature(g, me.ID), game.EffectParams{})
		}},
		{"a return and a sacrifice of one creature", func(g *game.Game, me *game.Player) {
			b := effectstest.PushBattlefieldCreature(g, me.ID)
			scheduleObjectAtEndStep(g, me.ID, "Ilharg, the Raze-Boar — return the creature", effects.ZaraReturnToHandBody, b, game.EffectParams{})
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice the token", effects.SacrificeListedCardsBody, b)
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		c.setup(g, me)
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
			t.Errorf("%s: no prompt, want one", c.name)
		} else {
			t.Logf("%s: %q", c.name, ch.TriggerOrderWhy)
		}
	}
}
