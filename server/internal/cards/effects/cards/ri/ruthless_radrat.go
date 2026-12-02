package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ruthless Radrat — Creature — Rat Mutant {1}{B}{B}, 2/2 (Fallout, S82 GAP
// batch 61, #6084):
//
//	"Squad—Exile four cards from your graveyard. (As an additional cost to
//	 cast this spell, you may pay its squad cost any number of times. When
//	 this creature enters, create that many tokens that are copies of it.)
//	 Menace"
//
// Squad with a non-mana cost (SquadExileFromGraveyard): each payment exiles
// four cards from the caster's graveyard, named on exile_ids and exiled
// with the spell on the stack, and the squad trigger makes one token copy
// per payment. Menace is printed, so every copy has it.
//
// The announcement is capped at 20 payments (SquadMana's reason); squad is
// unbounded in paper, and 20 payments is eighty graveyard cards.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "344671d1-8abf-4be1-93c9-ef917e88e6c9",
		Name:            "Ruthless Radrat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		OptionalCosts:   []game.AdditionalCost{effects.SquadExileFromGraveyard(4, "four cards", 20)},
		Triggered:       []game.TriggeredAbility{effects.Squad("Ruthless Radrat")},
	})
}
