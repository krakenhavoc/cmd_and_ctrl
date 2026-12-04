package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Will Savor Your Agony — Scheme (Duskmourn Commander, GAP7 batch f215,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, choose three. You may choose the
//	 same mode more than once.
//	 • Destroy target creature.
//	 • Target player draws a card.
//	 • Target player gains 5 life."
//
// A modal triggered ability (CR 700.2, 603.3c) with Mystic Confluence's
// repeatable choice (CR 700.2d): the modes and each occurrence's own target
// are chosen as the ability is put on the stack, and the occurrences run in
// printed order as it resolves. An occurrence whose target is gone does
// nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "354d3f60-15f7-4fea-ac3f-836b1e7d11d4",
		Name:         "I Will Savor Your Agony",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.F215WithModes(effects.WhenYouSetThisSchemeInMotion("I Will Savor Your Agony — choose three (you may choose the same mode more than once)",
				func(*game.Game, *game.StackItem) error { return nil }),
				effects.ChooseNRepeating("Choose three (you may choose the same mode more than once)", 3, 3,
					effects.ModeDoing("Destroy target creature.",
						effects.TargetCreature("target creature"),
						effects.DestroyTheModesTarget),
					effects.ModeWithPurpose(effects.ModeDoing("Target player draws a card.",
						effects.TargetPlayer("target player"),
						effects.ModeTargetPlayerDraws), game.Purpose{Draws: 1}),
					effects.ModeWithPurpose(effects.ModeDoing("Target player gains 5 life.",
						effects.TargetPlayer("target player"),
						effects.TitanOfIndustryGainLife), effects.ForTargets(game.TargetPurpose{Slot: 0, LifeGain: 5})),
				)),
		},
	})
}
