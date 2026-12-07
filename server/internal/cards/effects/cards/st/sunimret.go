package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sunimret — Sorcery {4}{B}{B} (Mystery Booster Commander playtest card;
// S82 GAP9 S9-13, batch h023, #6479):
//
//	"Reverse miracle {B} (If this card is on the bottom of your library as
//	 you begin searching it, you may cast it by paying its reverse miracle
//	 cost.)
//	 Exile all creatures."
//
// Reverse miracle is a cast inside the search prompt (game/reverse_miracle.go,
// on #6216's cast-while-searching window): while its owner has an open
// search of their own library that began with this card at the bottom, the
// prompt offers it (search_castable), and it is cast from the library for
// {B} only, an alternative cost (CR 118.9) whose entry is available in that
// window alone. During the resolution that is searching (CR 608.2g), so its
// sorcery timing is waived; it goes on the stack above the searching
// effect and the search goes on. From the hand it costs {4}{B}{B} as
// usual. "Exile all creatures" is Final Judgment's sweep.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:           "9a3b308f-5d92-45ca-9e91-cc79fcaf7a81",
		Name:               "Sunimret",
		Completeness:       effects.CompletenessFull,
		ReverseMiracleCost: "{B}",
		AlternativeCosts: []game.AlternativeCost{{
			Key:            game.AltCostKeyReverseMiracle,
			Label:          "Reverse miracle {B}",
			ManaCost:       "{B}",
			SpellCondition: game.ReverseMiracleCastOpen,
		}},
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ExileAllMatching{Match: effects.Creature()}.Apply(ctx)
		},
	})
}
