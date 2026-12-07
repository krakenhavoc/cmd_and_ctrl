package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Temp of the Damned — Creature — Zombie {2}{B}, 3/3 (Unglued, S82 GAP8
// g015, #6479):
//
//	"As this creature enters, roll a six-sided die. This creature enters
//	 with a number of funk counters on it equal to the result.
//	 At the beginning of your upkeep, remove a funk counter from this
//	 creature. If you can't, sacrifice it."
//
// The entry roll is S8-05's (game/entry_roll.go), rolled however it
// enters. "If you can't" is read as the trigger resolves: a Temp with no
// funk counter left is sacrificed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f7461c8f-eec1-4335-813e-1a6d25976137",
		Name:         "Temp of the Damned",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersRolling("As this creature enters, roll a six-sided die. It enters with that many funk counters.",
				game.EntryRoll{Sides: 6, N: 1, Counters: tempOfTheDamnedFunk}),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Temp of the Damned — remove a funk counter from it; if you can't, sacrifice it",
				func(g *game.Game, item *game.StackItem) error {
					c, ok := g.LookupCardForEffect(item.SourceCardID)
					if !ok || !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
						return nil
					}
					if c.Counters[tempOfTheDamnedFunk] > 0 {
						return effects.AddCounter{Target: item.SourceCardID, Kind: tempOfTheDamnedFunk, N: -1}.Apply(effects.NewContext(g, item))
					}
					return effects.SacrificeThisIfStillOnBattlefield(g, item)
				}),
		},
	})
}

// tempOfTheDamnedFunk is the card's own counter kind.
const tempOfTheDamnedFunk = "funk"
