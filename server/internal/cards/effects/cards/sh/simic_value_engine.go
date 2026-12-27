package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Simic, Value Engine — Legendary Creature — Vedalken Octopus Raccoon
// {1}{U}{G} 3/2 (Unknown Event, S82 GAP8 g048, seam S8-30, #6479):
//
//	"At the beginning of your end step, if more lands entered the
//	 battlefield under your control this turn than an opponent had enter
//	 during their last turn, draw a card. Then, not counting that draw, if
//	 you drew more cards this turn than an opponent drew on their last turn,
//	 you may put a land card from your hand onto the battlefield."
//
// "An opponent" is any one opponent, each compared with their own last turn:
// the lands that entered under them and the cards they drew during the last
// turn THEY took (Player.LastTurnLandsEntered / LastTurnCardsDrawn,
// game/last_turn_lands_draws.go), which survives the turns between. An
// opponent who has not yet taken a turn has no last turn and is never the
// one compared with. The first condition is an intervening "if" (CR 603.4),
// checked as the trigger triggers and again as it resolves. "Not counting
// that draw" is the draws of the turn before the trigger draws, noted on the
// item (Params.Amount) before it draws; the land is put through the shared
// optional hand pick.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1810e9fb-4143-4919-8f39-843b40dd3715",
		Name:         "Simic, Value Engine",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return source != nil && ev.Actor == source.Controller && simicMoreLandsThanAnOpponent(g, source.Controller)
			}, "Simic, Value Engine — draw a card, then you may put a land card from your hand onto the battlefield",
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						you := ctx.Controller()
						if !simicMoreLandsThanAnOpponent(ctx.Game, you) {
							ctx.Item.Params.Amount = -1
							return nil
						}
						ctx.Item.Params.Amount = ctx.Game.TurnTallyFor(you).CardsDrawn
						return effects.DrawCards{N: 1}.Apply(ctx)
					}),
					effects.Instruction(func(ctx *effects.Context) error {
						drawn := ctx.Item.Params.Amount
						if drawn < 0 || !simicAnOpponent(ctx.Game, ctx.Controller(), func(_, oppDraws int) bool { return drawn > oppDraws }) {
							return nil
						}
						return effects.PutFromHandOntoBattlefield{Match: effects.Land(), Optional: true}.Apply(ctx)
					}),
				)),
		},
	})
}

func simicMoreLandsThanAnOpponent(g *game.Game, you uuid.UUID) bool {
	lands := g.TurnTallyFor(you).LandsEntered
	return simicAnOpponent(g, you, func(oppLands, _ int) bool { return lands > oppLands })
}

// simicAnOpponent reports whether some opponent of you who has taken a turn
// passes test on the lands that entered under them and the cards they drew
// during that last turn.
func simicAnOpponent(g *game.Game, you uuid.UUID, test func(lands, draws int) bool) bool {
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !effects.PlayerIsAnOpponent(g, you, p.ID) {
			continue
		}
		if lands, draws, ok := g.LastTurnLandsAndDrawsForEffect(p.ID); ok && test(lands, draws) {
			return true
		}
	}
	return false
}
