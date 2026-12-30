package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wheel of Not Ideal — Sorcery {4}{B}{R} (Unknown Event playtest, gap7 f181, #6479):
//
//	"Each player discards their hand, passes their library to the player to their
//	 left, then draws seven cards. (You draw from your new library, the one passed
//	 to you. Please be careful with their cards.)
//	 Flashback {8}{R}{B}"
//
// Windfall's three beats as one resolution: every hand is discarded (a prompt a
// discard asks, a madness offer, is waited for), then every library moves one
// seat to the left at once (game.PassLibrariesForEffect: each card keeps its owner
// and its place), then each player draws seven from the library they were passed
// (CR 608.2c). The player to the left is the next seat in turn order
// (PlayerToTheLeftOf), skipping a player who has left the game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "fe65db84-4a19-42e0-8ef8-993c240ae504",
		Name:             "Wheel of Not Ideal",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Draws: 7, EachPlayerLosesHand: true},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{8}{R}{B}")},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(effects.OldB497ChandraDiscardHands),
			effects.Instruction(func(ctx *effects.Context) error {
				to := map[uuid.UUID]uuid.UUID{}
				for _, id := range effects.TablePlayers(ctx) {
					to[id] = effects.PlayerToTheLeftOf(ctx.Game, id)
				}
				ctx.Game.PassLibrariesForEffect(to)
				return nil
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				for _, id := range effects.TablePlayers(ctx) {
					if err := (effects.DrawCards{Player: id, N: 7}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			}),
		),
	})
}
