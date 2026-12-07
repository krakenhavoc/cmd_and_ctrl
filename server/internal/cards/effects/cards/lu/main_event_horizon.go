package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Main Event Horizon — Sorcery {3}{W}{W} (Unfinity, S82 GAP9 h022):
//
//	"As an additional cost to cast this spell, choose A through M or N
//	 through Z.
//	 Destroy each creature whose name begins with a letter in the chosen
//	 range."
//
// S9-12's named-choice additional cost: two ChoiceBranch options of an
// either/or cost, announced as the spell is cast (CR 601.2b) on
// cast_spell's `cost_branch`, and read back at resolution. A name begins
// with its first letter, a leading character that is not a letter
// skipped (CR 123.6d's reading, NameBeginsWithLetter), and the name is
// the creature's effective one, so a copy's copied name counts.
func init() {
	cost := effects.EitherCost(
		effects.ChoiceBranch(mehFirstHalf, "Choose A through M"),
		effects.ChoiceBranch(mehSecondHalf, "Choose N through Z"),
	)
	cost.Label = "Choose A through M or N through Z"
	effects.Register(effects.Spec{
		OracleID:       "9af1c8b1-c60b-4110-b8ba-ee7e4c7d22d1",
		Name:           "Main Event Horizon",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: cost,
		Purpose:        game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			letters := effects.Alphabet[:13]
			if ctx.PaidCostBranch(mehSecondHalf) {
				letters = effects.Alphabet[13:]
			}
			return effects.DestroyAllMatching{Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
				if !c.IsCreature() {
					return false
				}
				for _, l := range letters {
					if effects.NameBeginsWithLetter(c.Effective().Name, string(l)) {
						return true
					}
				}
				return false
			}}.Apply(ctx)
		},
	})
}

const (
	mehFirstHalf  = "a-m"
	mehSecondHalf = "n-z"
)
