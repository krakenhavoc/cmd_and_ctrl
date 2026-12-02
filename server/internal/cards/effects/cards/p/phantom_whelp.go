package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phantom Whelp — Creature — Illusion Dog {1}{U}, 2/2 (Odyssey, S82 gap batch
// d018, #5613):
//
//	"When this creature attacks or blocks, return it to its owner's hand at end
//	 of combat. (Return it only if it's on the battlefield.)"
//
// One trigger on either event that schedules a delayed trigger for this
// combat's end of combat step (CR 511.2, 603.7) naming this object, Wall of
// Junk's ReturnObjectToHandBody: it returns it only if it is still that
// object and still on the battlefield (CR 400.7).
func init() {
	const label = "Phantom Whelp — return it to its owner's hand at end of combat"
	effects.Register(effects.Spec{
		OracleID:     "9b020aeb-7b27-43f2-9767-d93dae3d102a",
		Name:         "Phantom Whelp",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.ThisAttacksOrBlocks, label,
				func(g *game.Game, item *game.StackItem) error {
					if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
						return nil
					}
					return effects.ScheduleDelayedTrigger{
						At:     game.StepEndCombat,
						Label:  label,
						Body:   effects.ReturnObjectToHandBody,
						Params: game.EffectParams{Object: game.ObjectRef{ID: item.SourceCardID, Epoch: g.ObjectEpochForEffect(item.SourceCardID)}},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
