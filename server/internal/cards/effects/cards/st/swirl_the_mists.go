package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Swirl the Mists — Enchantment {2}{U}{U} (Champions of Kamigawa, #5603):
//
//	"As this enchantment enters, choose a color word.
//	 All instances of color words in the text of spells and permanents are
//	 changed to the chosen color word."
//
// The colour is the permanent's ChosenColor. The change is a static text change
// over every permanent and every spell on the stack, composed in timestamp
// order with the per-object changes (game.SwirlTheMistsOracleID in the text
// layer, CR 612.2, 613.7): it reaches everything that reads a colour word of
// its object's text through the text lens, which is every colour word of the
// catalog. It lasts while Swirl is on the battlefield.
func init() {
	effects.Register(effects.Spec{
		OracleID:     game.SwirlTheMistsOracleID,
		Name:         "Swirl the Mists",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForFilter, "Swirl the Mists"),
	})
}
