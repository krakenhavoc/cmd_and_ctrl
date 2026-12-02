package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Psychic Overload — Enchantment — Aura {3}{U} (Darksteel, S82 OLD gap batch
// d066, #5605):
//
//	"Enchant permanent
//	 When this Aura enters, tap enchanted permanent.
//	 Enchanted permanent doesn't untap during its controller's untap step.
//	 Enchanted permanent has "Discard two artifact cards: Untap this permanent.""
//
// Ringing Strike Mastery's shape over any permanent: the entry trigger taps the
// host (the permanent the Aura enchants as it resolves, or the one it last
// enchanted, CR 608.2h), the untap-step restriction keeps it tapped, and the
// granted ability is a layer-6 bundle the host's controller activates, paying
// two artifact cards from their hand; "this permanent" is the host, untapped if
// it is still on the battlefield as the ability resolves.
//
// No simplification.
func init() {
	const grant = "psychic-overload/untap"
	effects.Register(effects.Spec{
		OracleID:              "c50354fc-7dfe-4ea7-87dd-488ca6213344",
		Name:                  "Psychic Overload",
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantPermanent(),
		Purpose:               game.Purpose{Aura: game.AuraHarm},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.EnchantedDoesntUntap()},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   "Discard two artifact cards: Untap this permanent.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.DiscardCardsMatching(2, "two artifact cards", game.Card.IsArtifact),
				Effect:  effects.B31UntapSelf,
			}},
			Text: "Discard two artifact cards: Untap this permanent.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Psychic Overload — tap enchanted permanent", effects.TapEnchantedCreatureOnEntry),
		},
	})
}
