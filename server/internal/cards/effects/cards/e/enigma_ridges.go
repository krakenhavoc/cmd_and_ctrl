package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Enigma Ridges — Plane — Echoir (March of the Machine Commander, S82 gap7
// f001, #6479):
//
//	"When you planeswalk to Enigma Ridges, each player who controls fewer
//	 lands than the player who controls the most lands searches their
//	 library for a number of basic land cards less than or equal to the
//	 difference, reveals them, puts them into their hand, then shuffles.
//	 Whenever chaos ensues, draw a card, then you may put a land card from
//	 your hand onto the battlefield."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6). The
// planeswalk trigger (CR 901.11b) counts every player's lands once, as it
// resolves (CR 611.2c), and each player behind the leader searches in APNAP
// order for up to the difference in basic land cards (CR 701.23), revealed,
// into their hand, then shuffles; the leader, and a table where everyone
// is level, search nothing. The chaos ability (CR 311.7) is the planar
// controller's draw, then their optional land from hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "93b3acc1-2d41-4f5f-9225-7a30ea2d8158",
		Name:         "Enigma Ridges",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Lands: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Enigma Ridges — each player with fewer lands than the most searches for up to the difference in basic land cards, reveals them and puts them into their hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					players := effects.TablePlayers(ctx)
					lands := map[uuid.UUID]int{}
					most := 0
					for _, c := range effects.MatchingBattlefield(ctx, effects.Land()) {
						lands[c.Controller]++
					}
					for _, p := range players {
						most = max(most, lands[p])
					}
					for _, p := range effects.ApnapOrder(g, players) {
						diff := most - lands[p]
						if diff <= 0 {
							continue
						}
						if err := (effects.SearchLibrary{
							Player:    p,
							Predicate: effects.IsBasicLand,
							Dest:      game.ZoneHand,
							Limit:     diff,
							Reveal:    true,
							Shuffle:   true,
							Reason:    "Enigma Ridges — up to the difference in basic land cards, revealed, into your hand",
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.WheneverChaosEnsues("Enigma Ridges — draw a card, then you may put a land card from your hand onto the battlefield",
				effects.Do(effects.DrawCards{N: 1}, effects.MayPutALandFromHand("Enigma Ridges"))),
		},
	})
}
