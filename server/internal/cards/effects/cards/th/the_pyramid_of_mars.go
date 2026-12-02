package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Pyramid of Mars — Plane — Mars (Doctor Who, S82 #5473):
//
//	"When you planeswalk to The Pyramid of Mars and at the beginning of
//	 your upkeep, surveil 2.
//	 Whenever chaos ensues, return target creature card from your
//	 graveyard to the battlefield."
//
// A plane (ADR 0216 §6). The surveil is the one-ability planeswalk and
// upkeep shape. The chaos ability targets a creature card in the planar
// controller's graveyard and returns it under its owner's (the same
// player's) control, through the shared "return target card from your
// graveyard to the battlefield" body.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5910ae7e-7a74-4296-9ae1-7fa093b4e640",
		Name:         "The Pyramid of Mars",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("The Pyramid of Mars — surveil 2", effects.Do(effects.Surveil{N: 2})),
			effects.Targeting(effects.WheneverChaosEnsues("The Pyramid of Mars — return target creature card from your graveyard to the battlefield",
				effects.S82Bro10ReturnTargetToBattlefield(false)),
				effects.TargetCardInGraveyard("target creature card from your graveyard", effects.YouOwn(), effects.Creature())),
		},
	})
}
