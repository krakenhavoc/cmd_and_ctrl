package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cautery Sliver — Creature — Sliver {R}{W}, 2/2 (Planar Chaos, #5595, S82 gap
// batch d081):
//
//	"All Slivers have "{1}, Sacrifice this permanent: This permanent deals 1
//	 damage to any target."
//	 All Slivers have "{1}, Sacrifice this permanent: Prevent the next 1
//	 damage that would be dealt to target player, planeswalker, or Sliver
//	 creature this turn.""
//
// Two ability grants to every Sliver at the table (Acidic Sliver's shape), the
// grantee's own abilities. The damage ability is Acidic Sliver's at 1; the
// prevention is Barrenton Medic's next-1 shield (PreventNextOneDamageToTheTarget)
// over a clause that takes a player, a planeswalker or a Sliver creature.
//
// No simplification.
func init() {
	const damage = "cautery-sliver/sacrifice-deal-1"
	const prevent = "cautery-sliver/sacrifice-prevent-1"
	spec := effects.Spec{
		OracleID:     "93a9423c-2b1b-41ce-80f4-157140c684ad",
		Name:         "Cautery Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			{
				Key: damage,
				Activated: []effects.ActivatedAbility{{
					Label:   "{1}, Sacrifice this permanent: This permanent deals 1 damage to any target",
					Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeThis()),
					Targets: effects.TargetAny(),
					Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
					Effect:  effects.DealDamageToTheTarget(1),
				}},
				Text: "{1}, Sacrifice this permanent: This permanent deals 1 damage to any target.",
			},
			{
				Key: prevent,
				Activated: []effects.ActivatedAbility{{
					Label:   "{1}, Sacrifice this permanent: Prevent the next 1 damage that would be dealt to target player, planeswalker, or Sliver creature this turn.",
					Purpose: game.Purpose{Answers: game.AnswerPrevent},
					Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeThis()),
					Targets: &game.TargetSpec{
						Mode:    "any",
						Label:   "target player, planeswalker, or Sliver creature",
						Players: true,
						Zones:   []game.ZoneKind{game.ZoneBattlefield},
						CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
							return c.IsPlaneswalker() || (c.IsCreature() && c.HasSubtypeWord("Sliver"))
						},
						Min: 1, Max: 1,
					},
					Effect: effects.PreventNextOneDamageToTheTarget("Cautery Sliver"),
				}},
				Text: "{1}, Sacrifice this permanent: Prevent the next 1 damage that would be dealt to target player, planeswalker, or Sliver creature this turn.",
			},
		},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, damage),
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, prevent),
		},
	}
	effects.Register(spec)
}
