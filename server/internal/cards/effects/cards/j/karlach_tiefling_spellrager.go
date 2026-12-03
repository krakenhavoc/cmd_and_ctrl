package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karlach, Tiefling Spellrager — Legendary Creature — Tiefling Barbarian {1}{U}{R}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f140, #6479), a specialized
// Karlach, Raging Tiefling (S7-07):
//
//	"First strike, haste
//	 When this card specializes from your graveyard, return it from your
//	 graveyard to the battlefield. It perpetually gains "This creature can't
//	 block."
//	 When this card specializes from any zone, seek an instant or sorcery
//	 card with mana value 3 or less. Until end of turn, you may cast that card
//	 without paying its mana cost."
//
// Two triggers, each watching the specialization. The first works only from the
// graveyard (CR 113.6k), returns the card if it is still there, and gives its
// card a perpetual "can't block" (a registered bundle, ADR 0093). The second
// works from every zone, seeks the spell (S7-03) into the hand and opens a free
// cast over it that lasts the turn with the card's own timing.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7a24b1ed-962b-42a6-b4dd-2979523050ff",
		Name:            "Karlach, Tiefling Spellrager",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "haste"},
		Purpose:         game.Purpose{Tutors: 1},
		Grants:          []effects.AbilityGrant{effects.KarlachCantBlockBundle("karlach-tiefling-spellrager/cant-block")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisCardSpecializesFromYourGraveyard("Karlach, Tiefling Spellrager — return it from your graveyard to the battlefield; it perpetually gains \"This creature can't block.\"", effects.KarlachReturnFromYourGraveyard("karlach-tiefling-spellrager/cant-block")),
			effects.WhenThisCardSpecializesFromAnyZone("Karlach, Tiefling Spellrager — seek an instant or sorcery card with mana value 3 or less; until end of turn you may cast it without paying its mana cost", effects.KarlachSeekSpellThenMayCastFree),
		},
	})
}
