package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Juggle the Performance — Sorcery {1}{B}{R} (Alchemy: Murders at Karlov
// Manor; S82 GAP8 batch g062, seam S8-34, #6479):
//
//	"Each player discards their hand, then conjures a duplicate of each of
//	 seven random cards from the library of the player to their right into
//	 their hand. The duplicates perpetually gain prismatic."
//
// Every hand is discarded first (APNAP from the caster), then each player
// in the same order conjures duplicates (S7-13) of seven random cards (or
// as many as there are) of the library of the player to their right: the
// previous player still in the game in turn order (Inniaz, the Gale
// Force's reading, game.AttackDirectionRight). The cards are picked on the
// keyed random stream and stay in that library; the duplicates gain
// prismatic (S8-34). A player alone at the table conjures nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0ff41fce-fbd4-4892-81b2-62f9c4bc5724",
		Name:         "Juggle the Performance",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{DiscardsHand: true, EachPlayerLosesHand: true},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			players := effects.TablePlayers(ctx)
			for _, id := range players {
				if _, err := effects.DiscardWholeHand(ctx.Game, id); err != nil {
					return err
				}
			}
			for _, id := range players {
				right := ctx.Game.NearestOpponentForEffect(id, game.AttackDirectionRight)
				if right == uuid.Nil || right == id {
					continue
				}
				picked := effects.RandomLibraryCards(ctx, right, nil, 7)
				if len(picked) == 0 {
					continue
				}
				if _, err := effects.ConjureDuplicatesWithPrismatic(ctx, id, game.ZoneHand, picked...); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
