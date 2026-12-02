package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shimatsu the Bloodcloaked — Legendary Creature — Demon Spirit {3}{R}, 0/0
// (Champions of Kamigawa, #5603):
//
//	"As Shimatsu enters, sacrifice any number of permanents. Shimatsu enters
//	 with that many +1/+1 counters on it."
//
// Devour 1 over every permanent (devour.go's as-enters sacrifice): the
// permanents go as it enters, so their dies triggers fire and nothing can
// respond in between; the counters ride the entry event; Shimatsu is never a
// candidate; sacrificing none is legal and it dies as a 0/0 (CR 704.5f).
func init() {
	r := effects.DevourOver("Shimatsu the Bloodcloaked", 1, "permanents", func(game.Card) bool { return true })
	r.RowLabel = "As this creature enters, sacrifice any number of permanents; it enters with that many +1/+1 counters on it."
	r.PromptQuestion = "Shimatsu the Bloodcloaked — sacrifice any number of permanents as it enters."
	effects.Register(effects.Spec{
		OracleID:     "af24dc1c-6726-4788-8be8-609ee19ad2c8",
		Name:         "Shimatsu the Bloodcloaked",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{r},
	})
}
