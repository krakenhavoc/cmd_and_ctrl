package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Patchplate Resolute — Artifact Creature — Soldier {3}, 3/3 (Alchemy:
// Brothers' War, S82 GAP7 f093, #6479):
//
//	"When Patchplate Resolute enters or leaves the battlefield, you get a
//	 one-time boon with "When you cast a creature spell, that creature
//	 enters with an additional +1/+1 counter on it."
//	 Unearth {1}{W}"
//
// One enters-or-leaves trigger, one boon per trigger (ADR 0099 amendment
// 2026-11-24): the boon's own trigger marks the creature spell it watched.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a266e841-429c-4b1d-afa3-acda187c5a0b",
		Name:         "Patchplate Resolute",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Unearth("{1}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrLeaves("Patchplate Resolute — you get a one-time boon", effects.Do(effects.CreateEmblem{})),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Patchplate Resolute boon",
			Text:      "When you cast a creature spell, that creature enters with an additional +1/+1 counter on it.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{effects.OldF093BoonCreatureEntersWithPlusOne("Patchplate Resolute")},
		},
	})
}
