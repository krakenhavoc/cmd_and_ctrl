package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You Will Know True Suffering — Scheme (Duskmourn Commander, GAP7 batch f217,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, it deals damage equal to your
//	 commander's mana value to each noncommander creature your opponents
//	 control."
//
// The scheme is the damage's source. "Your commander" is a commander the
// archenemy owns, on the battlefield or in the command zone; with more than
// one (partner) the greatest mana value is read (Majestic Genesis's reading),
// and with none the damage is 0 and nothing is dealt. The set is every
// creature an opponent controls that is not a commander (CR 903.3, a token is
// never one), fixed before any damage is dealt, which is dealt as one event
// (CR 120.2).
//
// No simplification.
func init() {
	const name = "You Will Know True Suffering"
	effects.Register(effects.Spec{
		OracleID:     "802fb9dc-781c-4401-9d4e-b091adca8904",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — damage equal to your commander's mana value to each noncommander creature your opponents control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					amount := effects.GreatestOwnedCommanderManaValue(g, item.Controller)
					if amount <= 0 {
						return nil
					}
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.IsCreature() && g.IsOpponent(item.Controller, c.Controller) && !c.CommanderForEffect() {
							ids = append(ids, c.InstanceID)
						}
					}
					return effects.F217DamageEachAsOneEvent(ctx, ids, amount)
				}),
		},
	})
}
