package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tetsuo Umezawa — Legendary Creature — Human Archer {U}{B}{R}, 3/3 (Legends, S82 OLD
// batch 876, #5639):
//
//	"Tetsuo Umezawa can't be the target of Aura spells.
//	 {U}{B}{B}{R}, {T}: Destroy target tapped or blocking creature."
//
// Bartel Runeaxe's #6196 targeting bar, and a destroy over a creature that is tapped or is
// blocking (judged as the ability is activated and again as it resolves).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ff132d04-c3a9-4949-83ba-d80bcbcd7b9b",
		Name:         "Tetsuo Umezawa",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.CantBeTargetedByAuraSpells("Tetsuo Umezawa can't be the target of Aura spells."),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{U}{B}{B}{R}, {T}: Destroy target tapped or blocking creature.",
			Cost:  effects.Plus(effects.ManaCost("{U}{B}{B}{R}"), effects.TapCost()),
			Targets: effects.TargetCreature("target tapped or blocking creature",
				effects.Or(func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.Tapped }, effects.BlockingCreature())),
			Effect: effects.DestroyChosenPermanent,
		}},
	})
}
