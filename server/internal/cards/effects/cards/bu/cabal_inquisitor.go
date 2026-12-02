package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cabal Inquisitor — Creature — Human Minion {1}{B}, 1/1 (Odyssey, S82 gap batch
// d011, #5613):
//
//	"Threshold — {1}{B}, {T}, Exile two cards from your graveyard: Target player
//	 discards a card. Activate only as a sorcery and only if there are seven or
//	 more cards in your graveyard."
//
// The gate is read as the ability is activated (CR 602.5b), before the two cards
// are exiled as a cost. The target player chooses what they discard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5bebf38e-bff6-470b-a2b8-cb0a87a7372f",
		Name:         "Cabal Inquisitor",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "Threshold — {1}{B}, {T}, Exile two cards from your graveyard: Target player discards a card. Activate only as a sorcery and only if there are seven or more cards in your graveyard.",
			Cost:         effects.Plus(effects.ManaCost("{1}{B}"), effects.TapCost(), effects.ExileFromGraveyard(2, "two cards", nil)),
			SorcerySpeed: true,
			Condition:    effects.GraveyardAtLeast(7, nil),
			Targets:      effects.TargetPlayer("target player"),
			Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
			Effect:       effects.TargetPlayerDiscards(1),
		}},
	})
}
