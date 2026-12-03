package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Archaeomancer's Spade — Artifact {1}{R}{W} (Alchemy: Strixhaven, S82 GAP7
// batch f111, #6479):
//
//	"When this artifact enters, seek two cards with flashback and put them
//	 into your graveyard.
//	 {T}: Add {R}{W}. This mana can't be spent to cast spells from your
//	 hand."
//
// A card has flashback when its printed text or catalog entry says so
// (CR 702.34a). The seek (seek.go, seam S7-03) takes two different such
// cards at random and puts them into the graveyard, never the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52a55694-c32f-448f-991b-40986e78edcd",
		Name:         "Archaeomancer's Spade",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{R}{W}",
			Label:        "{T}: Add {R}{W}. This mana can't be spent to cast spells from your hand.",
			Restrictions: []string{effects.ManaRestrictNotFromHand},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Archaeomancer's Spade — seek two cards with flashback and put them into your graveyard",
				effects.Do(effects.Instruction(effects.S82F111SeekToGraveyard))),
		},
	})
}
