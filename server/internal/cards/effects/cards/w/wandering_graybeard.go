package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wandering Graybeard — {3}{W}{W}, Creature — Giant Wizard, 4/4 (Morningtide, S82 OLD, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card
//	 of your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, you gain 4 life."
//
// The shared kinship upkeep trigger (KinshipUpkeep): a private look, a reveal
// offered only for a card that shares a creature type, and the consequence only
// when it is revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ea7d5ada-78ac-405b-887e-b262e4935bd3",
		Name:         "Wandering Graybeard",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.KinshipUpkeep("Wandering Graybeard", graybeardKinship, "you gain 4 life"),
		},
	})
}

// graybeardKinship is the consequence of the reveal. An on-disk key: never renamed, never
// reused.
var graybeardKinship = effects.AskedPick("choose-cards/s82-old-d062-wandering-graybeard-kinship", func(ctx *effects.Context, r game.CardsChosen) error {
	if ok, err := effects.KinshipReveal(ctx, r, "Wandering Graybeard"); !ok || err != nil {
		return err
	}
	return effects.GainLife{Amount: 4}.Apply(ctx)
})
