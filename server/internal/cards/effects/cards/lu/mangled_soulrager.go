package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mangled Soulrager — Creature — Spirit {1}{U}{R}, 1/4 (Alchemy:
// Duskmourn, S82 GAP7 f094, #6479):
//
//	"Flying
//	 When Mangled Soulrager enters, switch the power and toughness of each
//	 creature on the battlefield. You get a twelve-time boon with "Whenever
//	 a creature you control enters, switch its power and toughness."
//	 Cycling {1}{U}"
//
// The ETB is one ability: the switch (layer 7d, CR 613.4d), then the boon.
// A twelve-time boon is a boon whose one trigger triggers twelve times
// (EmblemSpec.BoonTimes, TriggeredAbility.OnlyTimes) and is gone after the
// twelfth; each trigger switches the creature that entered while it is still
// the same object.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c4478c23-2690-4a2c-bb34-cb3fe9537793",
		Name:            "Mangled Soulrager",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.Cycling("{1}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Mangled Soulrager — switch the power and toughness of each creature; you get a twelve-time boon",
				effects.Do(effects.Instruction(effects.OldF094SwitchEachCreature), effects.CreateEmblem{})),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Mangled Soulrager boon",
			Text:      "Whenever a creature you control enters, switch its power and toughness.",
			Boon:      true,
			BoonTimes: 12,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
					return ok && c.IsCreature()
				}, "Mangled Soulrager boon — switch its power and toughness", effects.OldF094SwitchEnteredCreature),
			},
		},
	})
}
