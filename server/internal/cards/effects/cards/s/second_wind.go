package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Second Wind — Enchantment — Aura {2}{U} (Future Sight, #5594):
//
//	"Enchant creature
//	 {T}: Tap enchanted creature.
//	 {T}: Untap enchanted creature."
//
// Two activated abilities of the Aura itself, so its controller pays and
// taps the Aura (not the creature), whoever controls the creature. "Enchanted
// creature" is the host as each ability resolves; an Aura that has left
// means the creature it last enchanted (CR 608.2h). An Aura is not a creature, so the {T} symbol is
// not held back by summoning sickness (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d8569c1-0b10-40a7-9a87-38571a782dd9",
		Name:         "Second Wind",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Tap enchanted creature.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.TapCost(),
				Effect:  effects.TapAttachedHost,
			},
			{
				Label:   "{T}: Untap enchanted creature.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.TapCost(),
				Effect:  effects.UntapAttachedHost,
			},
		},
	})
}
