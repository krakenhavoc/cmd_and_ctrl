package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f122_helpers.go — S82 GAP7 batches f122 to f125 (#6479): the
// shared vocabulary of the perpetual-change cards that change a whole zone
// of cards at once (seam S7-04).

// Gap7F122HandCards lists the cards in `player`'s hand that match, as they
// are as the ability resolves ("creature cards in your hand"); a nil match
// is every card.
func Gap7F122HandCards(g *game.Game, player uuid.UUID, match func(c game.Card) bool) []game.Card {
	return gap7F122ZoneCards(g, player, game.ZoneHand, match)
}

// Gap7F122ZoneCards is Gap7F122HandCards for a library, a graveyard or a hand.
func Gap7F122ZoneCards(g *game.Game, player uuid.UUID, zone game.ZoneKind, match func(c game.Card) bool) []game.Card {
	return gap7F122ZoneCards(g, player, zone, match)
}

func gap7F122ZoneCards(g *game.Game, player uuid.UUID, zone game.ZoneKind, match func(c game.Card) bool) []game.Card {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return nil
	}
	var z *game.Zone
	switch zone {
	case game.ZoneHand:
		z = p.Hand
	case game.ZoneLibrary:
		z = p.Library
	case game.ZoneGraveyard:
		z = p.Graveyard
	}
	if z == nil {
		return nil
	}
	var out []game.Card
	for _, c := range z.Cards {
		if match == nil || match(c) {
			out = append(out, c)
		}
	}
	return out
}

// Gap7F122PerpetuallyEach is "<those cards> perpetually <mods>": every card
// of the list changes, each at the same timestamp it would get one by one.
func Gap7F122PerpetuallyEach(ctx *Context, cards []game.Card, mods ...game.Mod) error {
	for _, c := range cards {
		if err := PerpetuallyModifyCard(ctx, c.InstanceID, mods...); err != nil {
			return err
		}
	}
	return nil
}

// Gap7F122CreatureCardsInHandGrow is "creature cards in your hand perpetually
// get +p/+t".
func Gap7F122CreatureCardsInHandGrow(ctx *Context, player uuid.UUID, p, t int) error {
	return Gap7F122PerpetuallyEach(ctx, Gap7F122HandCards(ctx.Game, player, Gap7CreatureCard), game.ModifyPTMod(p, t))
}

// Gap7F122ExileIfInHandBody is the delayed body of "At the beginning of the
// next end step, if that card is in your hand, exile it": each listed card
// that is still in its controller's hand goes to exile.
var Gap7F122ExileIfInHandBody = game.SimpleDelayedBody("exile/s82-gap7-f122-exile-if-in-hand", func(g *game.Game, item *game.StackItem) error {
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard || t.ID == uuid.Nil {
			continue
		}
		z := g.FindCardZoneForEffect(t.ID)
		if z == nil || z.Kind != game.ZoneHand || z.Owner != item.Controller {
			continue
		}
		if err := g.ExileCardForEffect(t.ID); err != nil {
			return err
		}
	}
	return nil
})

// Gap7F122CreatureEnteredAndCreatureDied is "a creature entered and a
// creature died this turn" (Perennial Gravewarden): any creature, any
// controller, a token included. Caller must hold g.mu (every effect body and
// every trigger harvest does).
func Gap7F122CreatureEnteredAndCreatureDied(g *game.Game) bool {
	if g.TurnTally.CreaturesDied == 0 {
		return false
	}
	for _, s := range g.Seats {
		if g.EnteredWithCardTypeThisTurn(s.ID, "creature") > 0 {
			return true
		}
	}
	return false
}

// Gap7F122CreatureEnteredAndDiedWhen is that condition as the When of an
// intervening "if" for a trigger on its owner's end step.
func Gap7F122CreatureEnteredAndDiedWhen(_ game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	return Gap7F122CreatureEnteredAndCreatureDied(g)
}

// Gap7F122IfCreatureEnteredAndDied is the CR 603.4 recheck half of it.
func Gap7F122IfCreatureEnteredAndDied(effect Effect) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if !Gap7F122CreatureEnteredAndCreatureDied(g) {
			return nil
		}
		return effect(g, item)
	}
}
