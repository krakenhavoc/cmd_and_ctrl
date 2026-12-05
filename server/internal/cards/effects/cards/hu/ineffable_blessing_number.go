package cardshu

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ineffable Blessing — Enchantment {1}{G} (Unstable's silver-bordered
// printing 113f, S82 gap7 f168, #6479):
//
//	"As Ineffable Blessing enters, choose a number.
//	 Whenever a creature you control with exactly the chosen number of words
//	 in its name enters, draw a card. (Hyphenated words are one word.)"
//
// The number is an as-enters option pick over 1 to 25, the most words any
// card's name has (a name has at least one, so no larger or smaller number
// can ever match). The words are those of the creature's name as the layers
// give it as it enters (a copy, a name sticker), a hyphenated word counting
// as one. The source itself is never a creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f876a190-8c4f-4dce-a603-f5b825e6be9d",
		Name:         "Ineffable Blessing",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEntersAsking("Ineffable Blessing — choose a number", effects.F168NumberOptions()),
		Triggered: []game.TriggeredAbility{
			effects.F168IneffableEnters("Ineffable Blessing — draw a card (a creature with exactly the chosen number of words in its name entered)",
				func(chosen string, c game.Card) bool {
					n, err := strconv.Atoi(chosen)
					return err == nil && effects.F168EnteredCreatureNameWords(c) == n
				}),
		},
	})
}
