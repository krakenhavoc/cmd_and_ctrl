package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Slaughterhouse Bouncer — Creature — Ogre Warrior {4}{B}, 3/3 (Dissension,
// S82 gap batch d075, #5598):
//
//	"Hellbent — When this creature dies, if you have no cards in hand, target
//	 creature gets -3/-3 until end of turn."
//
// Wretched Camel's intervening "if" (CR 603.4) about the controller, read as the
// creature dies and again as the trigger resolves: the hand is the controller's
// as it stands then (a hand of one that is cast in response turns the trigger
// off). The target is chosen as the trigger goes on the stack and is any
// creature, the Bouncer's own controller's included; one that has gone or no
// longer is a legal target is left alone (CR 608.2b). Festering Goblin's
// -N/-N until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82076865-7917-4d3b-8fe8-c21bfcd64d29",
		Name:         "Slaughterhouse Bouncer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.InterveningIfPlayers("you have no cards in hand",
					effects.PlayerReads{effects.HandAtMost(game.FootprintYou)}, func(g *game.Game, you uuid.UUID) bool {
						return effects.CardsInHand(g, you) == 0
					}, effects.WhenThisDies("Slaughterhouse Bouncer — target creature gets -3/-3 until end of turn",
						func(g *game.Game, item *game.StackItem) error {
							ctx := effects.NewContext(g, item)
							id, ok := effects.B16FirstLegalTargetCard(ctx)
							if !ok {
								return nil
							}
							return effects.BoostUntilEOT{Target: id, Power: -3, Toughness: -3, Label: "Slaughterhouse Bouncer — -3/-3 until end of turn"}.Apply(ctx)
						})),
				effects.TargetCreature("target creature")),
		},
	})
}
