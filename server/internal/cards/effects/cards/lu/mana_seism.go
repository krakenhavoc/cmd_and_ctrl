package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mana Seism — Sorcery {1}{R} (Champions of Kamigawa, S82 OLD gap batch d113,
// #5603):
//
//	"Sacrifice any number of lands, then add that much {C}."
//
// Pitiless Carnage's pick without a floor or ceiling, over the lands the
// controller controls, with mana in place of the cards: one {C} for each land
// actually sacrificed. The mana is added as the spell resolves, so it empties
// at the end of the step like any other (CR 500.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6faa6b62-d516-415c-8029-223c3f18f8af",
		Name:         "Mana Seism",
		Completeness: effects.CompletenessFull,
		OnResolve:    effects.SacrificeAnyNumberOfLands("Mana Seism — sacrifice any number of lands", manaSeismSacrificed),
	})
}

var manaSeismSacrificed = effects.RegisterPermanentsPick("prompt-run/mana-seism-sacrifice", effects.PermanentsDef{
	Sacrifice: true,
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		n := picked.Count()
		if n == 0 {
			return nil
		}
		mana := ""
		for i := 0; i < n; i++ {
			mana += "{C}"
		}
		return ctx.Game.AddManaForEffect(ctx.Controller(), ctx.Source(), mana)
	},
})
