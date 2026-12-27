package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// An Offer You Can't Refuse — Instant for {U}:
//
//	"Counter target noncreature spell. Its controller creates two
//	 Treasure tokens."
//
// A one-mana counterspell that pays its victim off. In a Treasure
// deck the drawback is smaller than it looks and the tempo is the
// point.
//
// The two Treasures go to the COUNTERED spell's controller, not to
// you — the one detail worth getting right, and the reason this
// card resolves the target's controller rather than using
// item.Controller.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "234a734b-ba28-4f1b-9d01-3c3e7d516590",
		Name:         "An Offer You Can't Refuse",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Counters: true, Returns: game.TargetReturn{Treasures: 2}})}, // #7977: its controller's two Treasures; #4734: a counterspell (the enumerator reads the counter itself; remove, as sweep ruling 8's stack removal)
		Targets:      effects.TargetSpell("target noncreature spell", effects.Noncreature()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			target := item.Targets[0].ID
			victim, ok := effects.ControllerOfTarget(ctx, target)
			if err := (effects.CounterTarget{StackID: target}).Apply(ctx); err != nil {
				return err
			}
			if !ok {
				return nil
			}
			return effects.CreateToken{
				Controller: victim,
				Template:   effects.TreasureToken(),
				N:          2,
			}.Apply(ctx)
		},
	})
}
