package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const simicBasiliskGrant = "simic-basilisk/combat-damage-destroy"

// Simic Basilisk — Creature — Basilisk Mutant {4}{G}{G}, 0/0 (Dissension, S82
// gap batch d075, #5598):
//
//	"Graft 3 (This creature enters with three +1/+1 counters on it. Whenever
//	 another creature enters, you may move a +1/+1 counter from this creature
//	 onto it.)
//	 {1}{G}: Until end of turn, target creature with a +1/+1 counter on it
//	 gains "Whenever this creature deals combat damage to a creature, destroy
//	 that creature at end of combat.""
//
// Graft is DisGraft (CR 702.58a). The ability grants a triggered ability for
// the turn (ADR 0093, Family's Favor's duration grant) to a target that must
// have a +1/+1 counter as it is chosen and again as the ability resolves
// (CR 608.2b): Stone-Tongue Basilisk's trigger, recording the damaged creature
// as the object it was and destroying it at the beginning of the end of combat
// step. A creature that gets the grant and loses its counters keeps it until the
// turn ends.
//
// No simplification.
func init() {
	replacements, triggered := effects.DisGraft("Simic Basilisk", 3)
	const label = "Simic Basilisk — destroy that creature at end of combat"
	effects.Register(effects.Spec{
		OracleID:     "5e0f0fd8-fdeb-44d9-b5e7-e3948f2dd10b",
		Name:         "Simic Basilisk",
		Completeness: effects.CompletenessFull,
		Replacements: replacements,
		Triggered:    triggered,
		Grants: []effects.AbilityGrant{{
			Key:       simicBasiliskGrant,
			Triggered: []game.TriggeredAbility{effects.DestroyTheCombatDamagedCreatureAtEndOfCombat(label)},
			Text:      "Whenever this creature deals combat damage to a creature, destroy that creature at end of combat.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}: Until end of turn, target creature with a +1/+1 counter on it gains \"Whenever this creature deals combat damage to a creature, destroy that creature at end of combat.\"",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)),
			Cost:    effects.ManaCost("{1}{G}"),
			Targets: effects.DisWithPlusOneCounter(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					return effects.GrantAbilitiesFor{
						Target:   t.ID,
						Keys:     []string{simicBasiliskGrant},
						Duration: effects.DurationUntilEndOfTurn(ctx),
						Label:    "Simic Basilisk — destroys what it deals combat damage to at end of combat",
					}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
