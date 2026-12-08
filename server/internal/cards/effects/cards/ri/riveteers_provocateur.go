package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riveteers Provocateur — Creature — Lizard Warrior {B}{R}, 3/1 (Alchemy: New
// Capenna, S82 GAP8 g008, #6479):
//
//	"Menace
//	 When this creature enters, choose a creature card in your hand without
//	 blitz. It perpetually gains blitz. The blitz cost is equal to its mana
//	 cost.
//	 Blitz {B}{R}"
//
// The gained blitz is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04): the card's own alternative cost wherever it is cast
// from (S8-02, game/perpetual_self_costs.go), priced at its mana cost as it is
// cast and keyed game.GrantedAltCostBlitz, so the creature cast for it has
// haste and "When this creature dies, draw a card." and is sacrificed at the
// next end step (CR 702.152a). "Without blitz" leaves out a card that prints
// blitz or already gained it.
//
// No simplification.
func init() {
	const key = "riveteers-provocateur/blitz"
	effects.Register(effects.Spec{
		OracleID:         "6c9f860e-8647-4f19-8747-3373f995a3c2",
		Name:             "Riveteers Provocateur",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"menace"},
		AlternativeCosts: []game.AlternativeCost{effects.Blitz("{B}{R}")},
		Grants: []effects.AbilityGrant{{
			Key: key,
			SelfAlternativeCosts: []game.GrantedAlternativeCost{{
				Offer:            game.AlternativeCost{Key: effects.GrantedAltCostBlitz, Label: "Blitz", Blitz: true},
				PricedAtManaCost: true,
			}},
			Text: "Blitz. The blitz cost is equal to its mana cost.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Riveteers Provocateur — choose a creature card in your hand without blitz; it perpetually gains blitz equal to its mana cost",
				effects.Gap7ChooseInHand("choose-cards/riveteers-provocateur-blitz", "Riveteers Provocateur — choose a creature card in your hand without blitz",
					func(c game.Card) bool { return c.IsCreature() && !effects.Gap8HasBlitz(c) },
					effects.Gap7PerpetualMods("Riveteers Provocateur", game.GrantAbilitiesMod(key)))),
		},
	})
}
