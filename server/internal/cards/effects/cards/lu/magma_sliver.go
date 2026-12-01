package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const magmaSliverGrant = "magma-sliver/pump"

// Magma Sliver — Creature — Sliver {3}{R}, 3/3 (Secret Lair Drop):
//
//	"All Slivers have "{T}: Target Sliver creature gets +X/+0 until end of turn,
//	 where X is the number of Slivers on the battlefield.""
//
// Firewake Sliver's grant (ADR 0093): one activated ability, with a {T} cost, given
// to every Sliver at the table, so only a Sliver that can tap (no summoning
// sickness) can use it, and only its controller. X is counted as the ability
// resolves (CR 608.2h), on every Sliver permanent of every player, and is fixed
// for the turn (CR 611.2c). "Sliver" is a word of the Sliver's text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "008ac258-763c-4379-bfcd-b9cc4d7296dd",
		Name:         "Magma Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: magmaSliverGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: Target Sliver creature gets +X/+0 until end of turn, where X is the number of Slivers on the battlefield.",
				Cost:    effects.TapCost(),
				Targets: effects.TargetCreature("target Sliver creature", effects.HasSubtype("Sliver")),
				Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)),
				Effect:  effects.OldC002PumpTargetSliverByTheSlivers("Magma Sliver — +X/+0 until end of turn"),
			}},
			Text: "{T}: Target Sliver creature gets +X/+0 until end of turn, where X is the number of Slivers on the battlefield.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, magmaSliverGrant),
		},
	})
}
