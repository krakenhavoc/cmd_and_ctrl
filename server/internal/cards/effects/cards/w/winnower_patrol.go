package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Winnower Patrol — {2}{G}, Creature — Elf Warrior, 3/2 (Morningtide, S82 OLD, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card
//	 of your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, put a +1/+1 counter on this creature."
//
// The shared kinship upkeep trigger (KinshipUpkeep): a private look, a reveal
// offered only for a card that shares a creature type, and the consequence only
// when it is revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "41618227-a1c9-41e2-b567-7dfb493974c4",
		Name:         "Winnower Patrol",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.KinshipUpkeep("Winnower Patrol", patrolKinship, "put a +1/+1 counter on this creature"),
		},
	})
}

// patrolKinship is the consequence of the reveal. An on-disk key: never renamed, never
// reused.
var patrolKinship = effects.AskedPick("choose-cards/s82-old-d062-winnower-patrol-kinship", func(ctx *effects.Context, r game.CardsChosen) error {
	if ok, err := effects.KinshipReveal(ctx, r, "Winnower Patrol"); !ok || err != nil {
		return err
	}
	return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
})
