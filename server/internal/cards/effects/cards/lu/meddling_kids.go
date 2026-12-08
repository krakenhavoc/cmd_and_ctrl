package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Meddling Kids — Creature — Human Child {2}{W}{U}, 2/3 (Unhinged):
//
//	"As this creature enters, choose a word with four or more letters.
//	 Spells with the chosen word in their text box can't be cast."
//
// S82 seam S8-35 (#6479, Q17 (a)): the word is letters only, four or
// more, and is matched case-insensitively and as a whole word against the
// spell's Oracle text (game.RulesTextHasWord), as the owner chose for "text
// box". Every player's spells, Meddling Mage's shape. Before a word is
// chosen nothing is stopped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "39701169-d61e-4bc8-be4b-72f905080859",
		Name:         "Meddling Kids",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseWordAsEnters("Meddling Kids — choose a word with four or more letters", 4),
		CastRestrictions: []game.CastRestriction{{
			Label: "Spells with the chosen word in their text box can't be cast.",
			Forbids: func(q game.CastQuery) bool {
				word := effects.ChosenWordOf(&q.Source)
				return word != "" && game.RulesTextHasWord(&q.Card, word)
			},
		}},
	})
}
