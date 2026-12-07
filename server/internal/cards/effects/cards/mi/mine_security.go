package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mine Security — Creature — Kavu Soldier {1}{R}, 3/1 (Alchemy: Edge of
// Eternities, S82 GAP8 g007, #6479):
//
//	"Trample
//	 When this creature enters, conjure a card named Flametongue Kavu into the
//	 top eight cards of your library at random. It perpetually gains 'You may
//	 pay {0} rather than pay this spell's mana cost.'"
//
// The gained alternative cost is a bundle this card registers (ADR 0093),
// granted perpetually (S7-04) to the conjured card as it lands: the card's own
// offer wherever it is cast from (S8-02, game/perpetual_self_costs.go).
//
// No simplification.
func init() {
	const key = "mine-security/free"
	landed := effects.CardTail("mine-security/conjured", func(ctx *effects.Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(key)); err != nil {
				return err
			}
		}
		return nil
	})
	conjure := effects.CheckConjure("Mine Security", effects.Conjure{
		Names:      []string{"Flametongue Kavu"},
		Zone:       game.ZoneLibrary,
		RandomTopN: 8,
		ThenTail:   landed,
	})
	effects.Register(effects.Spec{
		OracleID:        "000492bf-7eaa-4939-a51c-4eef74e4c1d1",
		Name:            "Mine Security",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Grants: []effects.AbilityGrant{{
			Key:                  key,
			SelfAlternativeCosts: []game.GrantedAlternativeCost{effects.Gap8PayRatherThan("perpetual-mine-security-free", "{0}")},
			Text:                 "You may pay {0} rather than pay this spell's mana cost.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Mine Security — conjure a card named Flametongue Kavu into the top eight cards of your library at random; it perpetually gains \"You may pay {0} rather than pay this spell's mana cost.\"",
				effects.Do(conjure)),
		},
	})
}
