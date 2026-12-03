package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hardened Bonds — Enchantment {G} (Alchemy: Tarkir Dragonstorm, S82 GAP7
// f131, #6479):
//
//	"Whenever a +1/+1 counter is put on a creature you control, seek a
//	 creature card. That card perpetually gets +1/+1. This ability triggers
//	 only once each turn."
//
// The trigger is Hollowmurk Siege's counter watcher narrowed to +1/+1
// counters and to the controller's creatures, once each turn by the same
// per-ability tally. Seek (S7-03) picks the card at random from the keyed
// pick stream; the card it found perpetually gets +1/+1 (S7-04) and is put
// into the hand. A library with no creature card does nothing. The seek is
// a tutor, declared in the purpose.
//
// No simplification.
func init() {
	const label = "Hardened Bonds — seek a creature card; it perpetually gets +1/+1"
	effects.Register(effects.Spec{
		OracleID:     "01eeb404-4fee-44d8-a00a-a6c34313bddf",
		Name:         "Hardened Bonds",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCounterPlaced, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventCounterPlaced || !effects.B11CountersWerePlaced(ev, ev.Target, game.CounterPlusOne, g) {
					return false
				}
				target, ok := g.LookupCardForEffect(ev.Target)
				if !ok || !target.IsCreature() || target.Controller != source.Controller {
					return false
				}
				return !effects.B11TriggeredThisTurn(g, source.InstanceID, label)
			}, label, effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				ids := effects.SeekPick(ctx, ctx.Controller(), func(c game.Card) bool { return c.IsCreature() }, 1)
				if len(ids) == 0 {
					return nil
				}
				for _, id := range ids {
					if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
						return err
					}
				}
				return ctx.Game.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, game.KeyedTail{})
			}))),
		},
	})
}
