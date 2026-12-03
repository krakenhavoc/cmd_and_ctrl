package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Semblance Scanner — Artifact Creature — Equipment Shapeshifter {2}{U},
// 3/2 (Alchemy: Neon Dynasty; S82 GAP7 batch f186, #6479):
//
//	"Whenever Semblance Scanner or equipped creature deals combat damage to
//	 a player, if it's not a token, conjure a duplicate of it into your
//	 hand.
//	 Reconfigure {1} ({1}: Attach to target creature you control; or
//	 unattach from a creature. Reconfigure only as a sorcery. While
//	 attached, this isn't a creature.)"
//
// "It" is the creature that dealt the damage, the Scanner or the equipped
// creature (the event's source). The intervening "if" (CR 603.4) is
// checked as the damage is dealt, against the dealer as it was then, and
// again as the ability resolves: a token has no printed card, so the
// duplicate (S7-13) of a token is nothing. The duplicate is the dealer's
// printed card and perpetual changes, wherever that card is as the
// ability resolves, conjured into the Scanner's controller's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3840aac2-75bf-4e7b-bb8e-38073d7a2471",
		Name:         "Semblance Scanner",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, semblanceScannerDealt,
				"Semblance Scanner — conjure a duplicate of it into your hand", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, game.KeyedTail{}, ctx.Trigger().Event.Source)
					return err
				}),
		},
		Activated: effects.Reconfigure("{1}"),
	})
}

// semblanceScannerDealt is "this creature or equipped creature deals combat
// damage to a player, if it's not a token".
func semblanceScannerDealt(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
	if !effects.ThisOrEquippedCreatureDealsCombatDamageToAPlayer(ev, source, ch, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && !c.IsToken()
}
