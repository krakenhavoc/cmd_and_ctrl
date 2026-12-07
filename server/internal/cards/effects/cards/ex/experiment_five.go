package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Experiment Five — Creature — Bear Snake Mutant {G}, 1/1 (Mystery Booster
// 2 playtest, S82 gap8 g034, seam S8-19, #6479):
//
//	"{1}{Z}: Put a +1/+2 counter on Experiment Five. ({Z} is paid with one
//	 mana from any source that could produce two or more colors of mana.)"
//
// {Z} is S8-19's rainbow mana symbol: ManaCost parses it and only mana from
// a source that could add two or more colours pays it. A +1/+2 counter adds
// 1 to power and 2 to toughness (CR 122.1a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b917712a-7a4e-444a-b156-724bdb4e4490",
		Name:         "Experiment Five",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{Z}: Put a +1/+2 counter on Experiment Five.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{1}{Z}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: "+1/+2", N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
