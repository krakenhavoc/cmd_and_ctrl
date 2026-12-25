package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_delayed_same_source_8215_test.go — #8215: delayed
// triggers from one source share its label, but each lists its own
// creature (Kiki-Jiki twice, Sneak Attack twice). The sub-PR 8 skip read
// them as copies of one trigger and never asked, though Zulaport
// Cutthroat sacrificed after the other creature sees both deaths and
// before it sees only its own (CR 603.3b).

const kikiJiki8215Oracle = "a34b7416-cfe3-4a1e-a8c1-a3056b747519"

// sameSourceSacrifices queues one delayed sacrifice per creature, all from
// source with one label, as two activations of source schedule them.
// byObject names each creature in Params.Object (Sneak Attack's body)
// rather than in the card list (Kiki-Jiki's).
func sameSourceSacrifices(g *game.Game, controller, source uuid.UUID, byObject bool, creatures ...uuid.UUID) {
	g.WithWriteLock(func() {
		for _, id := range creatures {
			dt := game.DelayedTrigger{At: game.StepEnd, Controller: controller, SourceCardID: source, Label: "Sacrifice the creature"}
			if byObject {
				c, _ := g.LookupCardForEffect(id)
				dt.Body = effects.StdB66MeekAttackSacrifice
				dt.Params = game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}}
			} else {
				dt.Body = effects.SacrificeListedCardsBody
				dt.Cards = []uuid.UUID{id}
			}
			g.ScheduleDelayedTriggerForEffect(dt)
		}
	})
}

// listedCard is the creature a delayed sacrifice item names.
func listedCard(g *game.Game, itemID uuid.UUID) uuid.UUID {
	for _, it := range g.PendingTriggers {
		if it == nil || it.ID != itemID {
			continue
		}
		if it.Params.Object.ID != uuid.Nil {
			return it.Params.Object.ID
		}
		if len(it.Targets) > 0 {
			return it.Targets[0].ID
		}
	}
	return uuid.Nil
}

// zulaportBoard is the issue's board: Kiki-Jiki's two sacrifices, one of a
// Zulaport Cutthroat and one of a vanilla token.
func zulaportBoard(t *testing.T, byObject bool) (g *game.Game, me, opp *game.Player, zulaport, token uuid.UUID) {
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	kiki := effectstest.PushCatalogPermanent(g, me.ID, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", kikiJiki8215Oracle, false)
	zulaport = effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	token = vanillaToken(g, me.ID)
	sameSourceSacrifices(g, me.ID, kiki, byObject, zulaport, token)
	return g, me, opp, zulaport, token
}

// The prompt opens, and the order it asks about is real: the token first
// drains twice, Zulaport first once.
func TestSameSourceDelayedSacrificesAskWhenOneSeesTheOtherDie(t *testing.T) {
	for _, byObject := range []bool{false, true} {
		for _, tokenFirst := range []bool{true, false} {
			g, me, opp, zulaport, token := zulaportBoard(t, byObject)
			life := opp.Life
			effectstest.AdvanceTo(t, g, game.StepEnd)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				t.Fatalf("byObject %v: no prompt, want one", byObject)
			}
			first, second := zulaport, token
			if tokenFirst {
				first, second = token, zulaport
			}
			order := make([]uuid.UUID, 0, 2)
			for _, want := range []uuid.UUID{first, second} {
				for _, id := range ch.TriggerOrderIDs {
					if listedCard(g, id) == want {
						order = append(order, id)
					}
				}
			}
			if len(order) != 2 {
				t.Fatalf("byObject %v: prompt items %v don't name both creatures", byObject, ch.TriggerOrderIDs)
			}
			if err := g.ResolveTriggerOrder(ch.ID, me.ID, order); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			effectstest.SettleWithoutPrompts(t, g)
			want := life - 1
			if tokenFirst {
				want = life - 2
			}
			if opp.Life != want {
				t.Errorf("byObject %v, token first %v: opponent at %d, want %d", byObject, tokenFirst, opp.Life, want)
			}
		}
	}
}

// Where nothing sees the deaths, the batch still gives no prompt, and so
// does a batch the check can't describe (the sub-PR 8 skip holds for it).
func TestSameSourceDelayedSacrificesThatCannotShowDoNotAsk(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"two vanilla tokens from Kiki-Jiki", func(g *game.Game, me *game.Player) {
			kiki := effectstest.PushCatalogPermanent(g, me.ID, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", kikiJiki8215Oracle, false)
			sameSourceSacrifices(g, me.ID, kiki, false, vanillaToken(g, me.ID), vanillaToken(g, me.ID))
		}},
		{"two Sneak Attack sacrifices of vanilla creatures", func(g *game.Game, me *game.Player) {
			kiki := effectstest.PushCatalogPermanent(g, me.ID, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", kikiJiki8215Oracle, false)
			sameSourceSacrifices(g, me.ID, kiki, true, effectstest.PushBattlefieldCreature(g, me.ID), effectstest.PushBattlefieldCreature(g, me.ID))
		}},
		{"two returns to hand from one source", func(g *game.Game, me *game.Player) {
			kiki := effectstest.PushCatalogPermanent(g, me.ID, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", kikiJiki8215Oracle, false)
			ids := []uuid.UUID{effectstest.PushBattlefieldCreature(g, me.ID), effectstest.PushBattlefieldCreature(g, me.ID)}
			g.WithWriteLock(func() {
				for _, id := range ids {
					c, _ := g.LookupCardForEffect(id)
					g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{At: game.StepEnd, Controller: me.ID, SourceCardID: kiki,
						Label: "Return the creature", Body: effects.ZaraReturnToHandBody,
						Params: game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}}})
				}
			})
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		c.setup(g, me)
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Errorf("%s: asked for an order: %q", c.name, ch.TriggerOrderWhy)
		}
	}
}
