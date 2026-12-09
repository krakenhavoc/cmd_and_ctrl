package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oblivion Crown — Enchantment — Aura {1}{B} (Future Sight, #5594):
//
//	"Flash
//	 Enchant creature
//	 Enchanted creature has "Discard a card: This creature gets +1/+1 until
//	 end of turn.""
//
// A granted activated ability (Immobilizing Ink's shape, ADR 0093): the
// creature, not the Aura, is the source, so its controller discards, and the
// ability is lost with the Aura. The pump is of that creature, and only while
// it is still the permanent that was activated (CR 400.7).
//
// No simplification.
func init() {
	const grant = "oblivion-crown/discard-pump"
	const text = "Discard a card: This creature gets +1/+1 until end of turn."
	effects.Register(effects.Spec{
		OracleID:        "e690461b-2925-4484-b6fa-69ca1166f5a2",
		Name:            "Oblivion Crown",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Purpose:         game.Purpose{Aura: game.AuraBenefit, Answers: game.AnswerPump},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Discards: 1, Answers: game.AnswerValue},
				Cost:    effects.DiscardACard(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.BoostUntilEOT{Target: item.SourceCardID, Power: 1, Toughness: 1, Label: "Oblivion Crown — +1/+1"}.Apply(effects.NewContext(g, item))
				},
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}
