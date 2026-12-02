package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nova Cleric — Creature — Human Cleric {W}, 1/2 (Onslaught, S82 gap batch d048,
// #5610):
//
//	"{2}{W}, {T}, Sacrifice this creature: Destroy all enchantments."
//
// Back to Nature's sweep behind a cost that taps and sacrifices the Cleric itself:
// the sacrifice is paid on activation, so the ability resolves from the graveyard
// and still destroys every enchantment on the battlefield, whoever controls it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d71bc551-3fd9-43a9-9477-2acc8683a784",
		Name:         "Nova Cleric",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{W}, {T}, Sacrifice this creature: Destroy all enchantments.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepEnchantments, How: game.SweepDestroy}},
			Cost:    effects.Plus(effects.ManaCost("{2}{W}"), effects.TapCost(), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DestroyAllMatching{Match: effects.Enchantment()}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
