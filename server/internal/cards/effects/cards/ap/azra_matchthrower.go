package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Azra Matchthrower — Creature — Azra Warrior {3}{R} 4/4 (Unknown Event
// playtest, GAP9 seam S9-18, #6479):
//
//	"Battlebond (You may pair this creature with an unpaired battle you
//	 control when either enters the battlefield. They remain paired for
//	 as long as you control both of them.)
//	 As long as Azra Matchthrower is paired with a battle, each of those
//	 permanents has "Whenever this permanent is dealt combat damage, this
//	 permanent deals 1 damage to any target.""
//
// Battlebond is soulbond's pairing with a battle (effects.Battlebond,
// game.PairBattlebondForEffect): the pair lasts while its controller
// controls both. The granted trigger fires once for all the combat damage
// a permanent is dealt at once (CR 510.2), and the damage is the
// permanent's own ("this permanent deals").
//
// No simplification.
func init() {
	const grant = "azra-matchthrower/dealt-combat-damage-ping"
	effects.Register(effects.Spec{
		OracleID:     "ccdbb801-adbd-4248-8b1f-d509fdf52404",
		Name:         "Azra Matchthrower",
		Completeness: effects.CompletenessFull,
		Triggered:    effects.Battlebond("Azra Matchthrower"),
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.Targeting(effects.WheneverThisIsDealtCombatDamage("Azra Matchthrower — this permanent deals 1 damage to any target",
					effects.DamageToFirstTarget(1)), effects.TargetAny()),
			},
			Text: "Whenever this permanent is dealt combat damage, this permanent deals 1 damage to any target.",
		}},
		Static: []game.StaticAbility{
			effects.PairedPermanentsHave("As long as Azra Matchthrower is paired with a battle, each of those permanents has \"Whenever this permanent is dealt combat damage, this permanent deals 1 damage to any target.\"", grant),
		},
	})
}
