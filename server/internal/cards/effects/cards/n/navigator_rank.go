package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Navigator (Rank) — Rank (Black Lotus Unknown Planechase, GAP7 batch f236,
// seam S7-21, #6479):
//
//	"Evasive Maneuvers — Prevent the first 2 damage that would be dealt to
//	 you each turn.
//	 Hyper Thrusters — {1}: Put a flying counter on target creature.
//	 Activate only once."
//
// A Rank card in its owner's command zone (game/rank.go). Evasive
// Maneuvers is a prevention effect (CR 615) that works from there and
// prevents up to 2 damage to its owner in all each turn, across as many
// damage events as it takes. Hyper Thrusters is activated from the
// command zone, once per game.
//
// No simplification.
func init() {
	const name = "Navigator (Rank)"
	effects.Register(effects.Spec{
		OracleID:     "0bb7c0fe-985f-4734-ae39-aa33e1a036e0",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.PreventFirstDamageToYouEachTurn(2,
			name+" — prevent the first 2 damage that would be dealt to you each turn",
			"Evasive Maneuvers — Prevent the first 2 damage that would be dealt to you each turn.")},
		Activated: []effects.ActivatedAbility{{
			Label:   "Hyper Thrusters — {1}: Put a flying counter on target creature. Activate only once.",
			Zones:   effects.RankZone,
			Cost:    effects.ManaCost("{1}"),
			Targets: effects.Beneficial(effects.TargetCreature("target creature")),
			// #7635: flying helps the creature that gets it.
			Purpose:  game.Purpose{Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Lasting: game.TargetBenefit})},
			OnlyOnce: true,
			Effect:   effects.PutAFlyingCounterOnTheTarget,
		}},
	})
}
