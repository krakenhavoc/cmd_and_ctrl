package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Anvil of Bogardan — Artifact {2}:
//
//	"Players have no maximum hand size.
//	 At the beginning of each player's draw step, that player draws an
//	 additional card, then discards a card."
//
// "Players have no maximum hand size" reaches every player (ADR 0113
// §3, #2074), folded in CR 613.11 timestamp order (the 2009-10-01
// ruling: Null Profusion then Anvil is no maximum, the other order
// two). The trigger is Howling Mine's draw-step trigger, after the
// normal draw (the 2013-04-15 ruling), and then that player chooses a
// card to discard. The discard happens even if the draw was replaced
// away (the 2004-10-04 ruling); two Anvils draw-and-discard twice,
// one at a time.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9deb2a0b-f40c-4d13-8321-41dc41448d24",
		Name:         "Anvil of Bogardan",
		Completeness: effects.CompletenessFull,
		HandSize:     []game.HandSizeStatic{effects.PlayersHaveNoMaxHandSize()},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventBeginDrawStep, effects.AnyPlayer, "Anvil of Bogardan — draw an additional card, then discard a card", func(g *game.Game, item *game.StackItem) error {
				player := effects.TriggeringActor(item)
				if player == uuid.Nil {
					return nil
				}
				return effects.DrawThenDiscard(g, player, item.SourceCardID, 1, 1, "Anvil of Bogardan — discard a card")
			}), game.Purpose{DrawStepDraws: 1}), // #7974
		},
	})
}
