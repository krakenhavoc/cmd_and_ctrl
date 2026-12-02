package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sensation Gorger — {1}{R}{R}, Creature — Goblin Shaman, 2/2 (Morningtide, S82 OLD, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card
//	 of your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, each player discards their hand, then draws four cards."
//
// The shared kinship upkeep trigger (KinshipUpkeep): a private look, a reveal
// offered only for a card that shares a creature type, and the consequence only
// when it is revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "42a7daf1-59a9-4e85-a664-47061758e748",
		Name:         "Sensation Gorger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.KinshipUpkeep("Sensation Gorger", gorgerKinship, "each player discards their hand, then draws four cards"),
		},
	})
}

// gorgerKinship is the consequence of the reveal. An on-disk key: never renamed, never
// reused.
var gorgerKinship = effects.AskedPick("choose-cards/s82-old-d061-sensation-gorger-kinship", func(ctx *effects.Context, r game.CardsChosen) error {
	if ok, err := effects.KinshipReveal(ctx, r, "Sensation Gorger"); !ok || err != nil {
		return err
	}
	return effects.EachPlayerDiscardsHandThenDraws(ctx.Game, ctx.Item, 4)
})
