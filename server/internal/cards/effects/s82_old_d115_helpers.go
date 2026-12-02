package effects

import (
	"errors"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d115_helpers.go — shared pieces of S82 OLD gap batch d115 (#5603).

// OathkeeperReturnIfSamurai is Oathkeeper's "return that card to the battlefield
// under your control if it's a Samurai card": the creature the equipment was on
// when it died, put back as a new object (CR 400.7) under the trigger's controller,
// but only when the card in the graveyard is a Samurai card (its printed types
// there, CR 204). The check is made as the ability resolves, since the "if" is part
// of the instruction and not a condition of the trigger. A card that has since left
// the graveyard is nothing to return.
func OathkeeperReturnIfSamurai(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	c, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok || !c.HasSubtype(ctx.TextSubtype("Samurai")) {
		return nil
	}
	_, err := g.ReturnToBattlefieldForEffect(c.InstanceID, item.Controller, false)
	if errors.Is(err, game.ErrCardNotFound) {
		return nil
	}
	return err
}

// ExileEquippedCreatureAsItLeft is "exile equipped creature" for an Equipment that
// has left the battlefield (Oathkeeper): the creature it was attached to as it last
// existed (CR 608.2h), and only while that creature is still the same object on the
// battlefield (CR 400.7).
func ExileEquippedCreatureAsItLeft(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	host, ok := avB7EnchantedCreatureOnBattlefield(ctx)
	if !ok {
		return nil
	}
	return ExileTarget{Target: host}.Apply(ctx)
}
