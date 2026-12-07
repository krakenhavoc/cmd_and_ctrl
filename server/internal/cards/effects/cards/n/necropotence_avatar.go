package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Necropotence Avatar — Vanguard (MTGO Vanguard, hand +0, life +4):
//
//	"Skip your draw step.
//	 At the beginning of your end step, if it's not the first turn of the
//	 game, put a death counter on Necropotence Avatar. You draw X cards and
//	 you lose X life, where X is the number of death counters on
//	 Necropotence Avatar."
//
// A replacement and a triggered ability of a vanguard (CR 902.7, ADR 0232).
// The counters live on the vanguard (game.AddVanguardCounterForEffect: it
// is in no card index). The intervening "if" (CR 603.4) is checked as the
// end step begins and as the ability resolves. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "635a872f-50ca-4e9b-841d-21d844058270",
		Name:         "Necropotence Avatar",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SkipYourDrawStep()},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(CondNotTheFirstTurnOfTheGame{},
				effects.AtYourEndStep("Necropotence Avatar — put a death counter on it; you draw X cards and lose X life, where X is the number of death counters on it",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						g.AddVanguardCounterForEffect(item.SourceCardID, necropotenceAvatarCounter, 1)
						x := g.VanguardCountersForEffect(item.SourceCardID, necropotenceAvatarCounter)
						if x <= 0 {
							return nil
						}
						if err := (effects.DrawCards{Player: item.Controller, N: x}).Apply(ctx); err != nil {
							return err
						}
						return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -x)
					})),
		},
	})
}

// necropotenceAvatarCounter is the counter kind the avatar keeps.
const necropotenceAvatarCounter = "death"

// CondNotTheFirstTurnOfTheGame is the intervening "if it's not the first
// turn of the game": the game's turn counter is past the first turn.
type CondNotTheFirstTurnOfTheGame struct{}

func (CondNotTheFirstTurnOfTheGame) Holds(ctx *effects.Context) bool { return ctx.Game.Turn.Seq > 1 }

func (CondNotTheFirstTurnOfTheGame) Condition() (game.FootprintStep, bool) {
	return game.FootprintStep{}, false
}
