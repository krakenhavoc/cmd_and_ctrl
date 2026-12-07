package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sanguine Soothsayer — Creature — Bat Cleric {1}{B}, 2/2 (Alchemy:
// Bloomburrow, S82 GAP8 g006, #6479):
//
//	"Flying, lifelink
//	 Whenever this creature attacks, conjure a card named Sanguine Bond into
//	 the top fifteen cards of your library at random. It perpetually gains
//	 'You may pay {0} rather than pay this spell's mana cost' and 'When this
//	 permanent enters, draw a card.'"
//
// Both gained abilities are one bundle this card registers (ADR 0093), granted
// perpetually (S7-04) to the conjured card as it lands: the alternative cost is
// the card's own offer wherever it is cast from (S8-02,
// game/perpetual_self_costs.go), and the draw is a permanent's trigger.
//
// No simplification.
func init() {
	const key = "sanguine-soothsayer/free-and-draw"
	landed := effects.CardTail("sanguine-soothsayer/conjured", func(ctx *effects.Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(key)); err != nil {
				return err
			}
		}
		return nil
	})
	conjure := effects.CheckConjure("Sanguine Soothsayer", effects.Conjure{
		Names:      []string{"Sanguine Bond"},
		Zone:       game.ZoneLibrary,
		RandomTopN: 15,
		ThenTail:   landed,
	})
	effects.Register(effects.Spec{
		OracleID:        "2d9a20d6-6e41-49ed-a9ef-e0d91710d7f0",
		Name:            "Sanguine Soothsayer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		Grants: []effects.AbilityGrant{{
			Key:                  key,
			SelfAlternativeCosts: []game.GrantedAlternativeCost{effects.Gap8PayRatherThan("perpetual-sanguine-soothsayer-free", "{0}")},
			Triggered: []game.TriggeredAbility{
				effects.WhenThisEnters("Sanguine Soothsayer's gift — draw a card", effects.Do(effects.DrawCards{N: 1})),
			},
			Text: "You may pay {0} rather than pay this spell's mana cost. When this permanent enters, draw a card.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Sanguine Soothsayer — conjure a card named Sanguine Bond into the top fifteen cards of your library at random; it perpetually gains a {0} alternative cost and \"When this permanent enters, draw a card.\"",
				effects.Do(conjure)),
		},
	})
}
