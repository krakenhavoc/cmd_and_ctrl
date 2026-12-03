package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Andrios, Roaming Explorer — Legendary Artifact Creature — Wizard {5}{G},
// 4/3 (Unknown Event playtest, gap7 f045, #6479):
//
//	"Reach
//	 As long as Andrios is attacking, tapped creatures you control with
//	 base power and toughness 4/3 have base power and toughness 16/9.
//	 {T}: Add {W}{U}{B}{R}{G}. Creature spells you spend this mana to cast
//	 have their base power and toughness become 4/3."
//
// The static is a layer 7b set (CR 613.4b) that reads the base power and
// toughness the creature has by then, so it declares ReadsBasePT and the
// layer bucket applies it after every other base-power-and-toughness effect
// (CR 613.8a/b): a creature spell the mana made 4/3 is 16/9 while Andrios
// attacks, whichever came first. Andrios itself is a tapped 4/3 attacker,
// so it is 16/9 too. The mana's rider is a layer 7b effect on the spell
// (game.SetSpellBasePTForEffect) that the permanent keeps (CR 400.7a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e1c8c6bf-09e2-49de-9de0-17174b3b8a59",
		Name:            "Andrios, Roaming Explorer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		ReadsManaSpent:  game.ReadsPoolManaOnly,
		Static: []game.StaticAbility{{
			Label:                    "As long as Andrios is attacking, tapped creatures you control with base power and toughness 4/3 have base power and toughness 16/9.",
			Layer:                    game.Layer7PT,
			SubLayer:                 game.SubLayer7B_Set,
			ReadsBasePT:              true,
			DependsOnAttackingStatus: true,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target != nil && source != nil && source.AttackingTarget != uuid.Nil &&
					target.Controller == source.Controller && target.Tapped && target.IsCreature()
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				if c.Power == 4 && c.Toughness == 3 {
					c.Power, c.Toughness = 16, 9
				}
			},
		}},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W}{U}{B}{R}{G}",
			Label:    "{T}: Add {W}{U}{B}{R}{G}. Creature spells you spend this mana to cast have their base power and toughness become 4/3.",
			SpendRiders: []game.ManaSpendRider{
				effects.SpentSpellBecomesBasePT(4, 3, effects.ManaRestrictCast, effects.ManaRestrictType("Creature")),
			},
		}},
	})
}
