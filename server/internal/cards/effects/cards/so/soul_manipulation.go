package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Manipulation — Instant {1}{U}{B} (Commander 2013, S82 gap batch c016,
// #5560):
//
//	"Choose one or both —
//	 • Counter target creature spell.
//	 • Return target creature card from your graveyard to your hand."
//
// Run Ashore's one-or-both modes: the bullets resolve in printed order (CR
// 608.2c), each on its own target and skipped if that target has gone (CR
// 608.2b), so a counter that finds its spell gone still returns the card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "419c2ae1-fec7-4c27-a7a0-99f777abb4de",
		Name:         "Soul Manipulation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Modes: effects.ChooseN("Choose one or both", 1, 2,
			effects.ModeDoing("Counter target creature spell.", effects.TargetSpell("target creature spell", effects.Creature()), effects.CounterTheModesTarget),
			effects.ModeDoing("Return target creature card from your graveyard to your hand.",
				effects.TargetCardInGraveyard("target creature card from your graveyard", effects.YouOwn(), effects.Creature()),
				effects.ReturnTheModesGraveyardTargetToHand),
		),
	})
}
