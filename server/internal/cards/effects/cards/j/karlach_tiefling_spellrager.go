package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karlach, Tiefling Spellrager — Legendary Creature — Tiefling Barbarian {1}{U}{R},
// 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Karlach, Raging Tiefling (S7-07):
//
//	"First strike, haste
//	 When this card specializes from your graveyard, return it from your
//	 graveyard to the battlefield. It perpetually gains "This creature can't
//	 block."
//	 When this card specializes from any zone, seek an instant or sorcery
//	 card with mana value 3 or less. Until end of turn, you may cast that card without paying its mana cost."
//
// The first trigger watches the specialization from a graveyard and gives the
// returned card the can't-block bundle perpetually (S7-04); the second
// watches it from every zone it could have been in (CR 113.6). Seek (S7-03) picks the card at random from the keyed pick stream and puts it into the hand; the permission is a hand grant naming a {0} price (CR 118.9) over that one card until end of turn. A library with no such card does nothing. The seek is a tutor, declared in the purpose.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7a24b1ed-962b-42a6-b4dd-2979523050ff",
		Name:            "Karlach, Tiefling Spellrager",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7KarlachReturn("Karlach, Tiefling Spellrager"),
			spellragerSeek(),
		},
	})
}

// spellragerSeek is the second trigger: a seek, so a tutor (the purpose).
func spellragerSeek() game.TriggeredAbility {
	t := effects.WhenThisSpecializes("Karlach, Tiefling Spellrager — seek an instant or sorcery card with mana value 3 or less; until end of turn, you may cast it without paying its mana cost", effects.Gap7KarlachSpellragerSeek)
	t.Purpose = game.Purpose{Tutors: 1}
	return effects.Gap7KarlachFromAnyZone(t)
}
