package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Earwig Squad — Creature — Goblin Rogue {3}{B}{B}, 5/3 (Morningtide, #5592):
//
//	"Prowl {2}{B} (You may cast this for its prowl cost if you dealt combat
//	 damage to a player this turn with a Goblin or Rogue.)
//	 When this creature enters, if its prowl cost was paid, search target
//	 opponent's library for three cards and exile them. Then that player
//	 shuffles."
//
// Latchkey Faerie's prowl gate (an intervening if over the cast provenance,
// CR 603.4) with Jester's Cap's search of the target's library by the
// controller, here a target opponent's; "three cards" is a ceiling when the
// library holds fewer (CR 701.23b), and the library's owner shuffles.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "f8526509-2e14-4ac0-b1de-cf4ee7d4f875",
		Name:             "Earwig Squad",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Prowl("{2}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.On(game.EventETB, effects.AllOf(effects.Self, effects.MorCastWithProwl),
				"Earwig Squad — search target opponent's library for three cards and exile them",
				func(g *game.Game, item *game.StackItem) error {
					if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
						return nil
					}
					ctx := effects.NewContext(g, item)
					return effects.SearchLibrary{
						Player:       ctx.Controller(),
						LibraryOwner: item.Targets[0].ID,
						Dest:         game.ZoneExile,
						Limit:        3,
						Shuffle:      true,
						Reason:       "Earwig Squad — search target opponent's library for three cards and exile them",
					}.Apply(ctx)
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
