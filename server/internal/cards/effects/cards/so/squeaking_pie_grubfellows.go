package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Squeaking Pie Grubfellows — {3}{B}, Creature — Goblin Shaman, 3/2 (Morningtide, S82 OLD, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card
//	 of your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, each opponent discards a card."
//
// The shared kinship upkeep trigger (KinshipUpkeep): a private look, a reveal
// offered only for a card that shares a creature type, and the consequence only
// when it is revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bb4107f8-817c-43b2-b64c-f3b4c64eb3f0",
		Name:         "Squeaking Pie Grubfellows",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.KinshipUpkeep("Squeaking Pie Grubfellows", grubfellowsKinship, "each opponent discards a card"),
		},
	})
}

// grubfellowsKinship is the consequence of the reveal. An on-disk key: never renamed, never
// reused.
var grubfellowsKinship = effects.AskedPick("choose-cards/s82-old-d061-squeaking-pie-grubfellows-kinship", func(ctx *effects.Context, r game.CardsChosen) error {
	if ok, err := effects.KinshipReveal(ctx, r, "Squeaking Pie Grubfellows"); !ok || err != nil {
		return err
	}
	return effects.EachOpponentDiscardsOne(ctx.Game, ctx.Item)
})
