package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jeska and Kamahl — Legendary Creature — Human Barbarian Warrior {3}{R}, 4/1
// (Unknown Event, S82 gap7 batch f059, #6479):
//
//	"Haste, first strike
//	 {T}: Jeska and Kamahl deals 2 damage to target opponent, battle, or
//	 planeswalker."
//
// Jeska's ping with a target clause of an opponent, a battle or a planeswalker
// (CR 115.4): a creature is not a legal pick, and the pick is re-judged as the
// ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "852d2a7f-5082-4668-978d-51776cad2cfd",
		Name:            "Jeska and Kamahl",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste", "first strike"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Jeska and Kamahl deals 2 damage to target opponent, battle, or planeswalker.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
			Cost:    effects.TapCost(),
			Targets: &game.TargetSpec{
				Mode:    "any",
				Label:   "target opponent, battle, or planeswalker",
				Players: true,
				PlayerOK: func(_ *game.Game, caster uuid.UUID, p *game.Player) bool {
					return p.ID != caster
				},
				Zones: []game.ZoneKind{game.ZoneBattlefield},
				CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
					return c.IsPlaneswalker() || c.IsBattle()
				},
				Min: 1, Max: 1,
			},
			Effect: effects.GapTwoDamageToChosenTarget,
		}},
	})
}
