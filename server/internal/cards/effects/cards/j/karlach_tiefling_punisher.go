package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karlach, Tiefling Punisher — Legendary Creature — Tiefling Barbarian {1}{B}{R},
// 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Karlach, Raging Tiefling (S7-07):
//
//	"First strike, haste
//	 When this card specializes from your graveyard, return it from your
//	 graveyard to the battlefield. It perpetually gains "This creature can't
//	 block."
//	 When this card specializes from any zone, you may sacrifice a creature.
//	 If you do, you draw two cards and each opponent loses 2 life."
//
// The first trigger watches the specialization from a graveyard and gives the
// returned card the can't-block bundle perpetually (S7-04); the second
// watches it from every zone it could have been in (CR 113.6). The controller is asked (Gap7KarlachPunisherOffer): one with no creature to sacrifice is not (CR 118.3); a "no" does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2dfc72ed-d2d4-4f89-a459-39d06839a257",
		Name:            "Karlach, Tiefling Punisher",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7KarlachReturn("Karlach, Tiefling Punisher"),
			effects.Gap7KarlachFromAnyZone(effects.WhenThisSpecializes("Karlach, Tiefling Punisher — you may sacrifice a creature; if you do, you draw two cards and each opponent loses 2 life", effects.Gap7KarlachPunisherOffer)),
		},
	})
}
