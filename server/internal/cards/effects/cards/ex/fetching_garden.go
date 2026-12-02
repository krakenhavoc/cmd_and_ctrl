package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fetching Garden — Land — Forest Plains (Mystery Booster 2 playtest card, S82
// gap batch d133, #5465):
//
//	"({T}: Add {G} or {W}.)
//	 Fetching Garden enters the battlefield tapped if it was played from your
//	 hand."
//
// A tapped-when-played dual. The entry is one CR 614.1c self-replacement
// (EntersTappedIfPlayedFromHand): it taps the land only for a land play from a
// hand (CR 305.1, 305.2), so a land put onto the battlefield from a fetch, a
// graveyard or by an effect enters untapped. The two basic land types are read
// off the printed type line; the mana ability is spelled out because the engine's
// synthetic land ability only fires for a basic.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ac155543-2535-4885-a0cb-0febac869e55",
		Name:         "Fetching Garden",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.EntersTappedIfPlayedFromHand()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{G|W}",
			Label:    "Add {G} or {W}",
		}},
	})
}
