package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cantor of the Refrain — Creature — Human Pilot {B} 2/1 (Alchemy: Edge of
// Eternities, S82 GAP8 g049, seam S8-30, #6479):
//
//	"This creature can't block.
//	 When you cast a spell for its warp cost, return this card from your
//	 graveyard to the battlefield under its owner's control. It perpetually
//	 gets +1/+0."
//
// The trigger works only from the graveyard (CR 113.6, "return this card
// from your graveyard"): Zones {ZoneGraveyard}. "For its warp cost" is the
// cast's alternative cost, read off the spell's stack item as it is cast
// (Game.SpellCastForWarpForEffect: the card's own warp or a warp a static
// gave it). A card that left the graveyard before the trigger resolved stays
// where it is and gets nothing; one that returns is a new object and
// perpetually gets +1/+0 (seam S7-04), wherever it goes after.
//
// No simplification.
func init() {
	t := effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return source != nil && ev.Actor == source.Controller && g.SpellCastForWarpForEffect(ev.CardID)
	}, "Cantor of the Refrain — return this card from your graveyard to the battlefield; it perpetually gets +1/+0",
		func(g *game.Game, item *game.StackItem) error {
			if err := effects.ReturnThisFromGraveyardToBattlefield(g, item); err != nil {
				return err
			}
			if !effects.OnBattlefield(g, item.SourceCardID) {
				return nil
			}
			return effects.PerpetuallyModifyCard(effects.NewContext(g, item), item.SourceCardID, game.ModifyPTMod(1, 0))
		})
	t.Zones = []game.ZoneKind{game.ZoneGraveyard}
	effects.Register(effects.Spec{
		OracleID:     "567a71f0-2e7c-4f90-b763-d321d04a088c",
		Name:         "Cantor of the Refrain",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBlock)},
		Triggered:    []game.TriggeredAbility{t},
	})
}
