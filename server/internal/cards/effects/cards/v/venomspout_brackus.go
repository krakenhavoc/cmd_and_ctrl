package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Venomspout Brackus — Creature — Beast {6}{G}, 5/5 (Onslaught, #5610):
//
//	"{1}{G}, {T}: This creature deals 5 damage to target attacking or
//	 blocking creature with flying.
//	 Morph {3}{G}{G} (You may cast this card face down as a 2/2 creature for
//	 {3}. Turn it face up any time for its morph cost.)"
//
// Skyshooter's target clause (in combat and flying, judged at announce and
// again on resolution) with a damage body. Face down it is a 2/2 with no
// ability (CR 708.2), so the activation is only there once it is face up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "e12f00f4-89f2-4d1d-94cf-460945d80a4e",
		Name:             "Venomspout Brackus",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{G}{G}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}, {T}: This creature deals 5 damage to target attacking or blocking creature with flying.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 5)),
			Cost:    effects.Plus(effects.ManaCost("{1}{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target attacking or blocking creature with flying", effects.AttackingOrBlocking(), effects.HasKeyword("flying")),
			Effect:  effects.SourceDealsDamageToEachLegalTarget(5),
		}},
	})
}
