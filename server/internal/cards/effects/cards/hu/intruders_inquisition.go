package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Intruder's Inquisition — Sorcery {B}{R} (Alchemy: Outlaws of Thunder Junction, S82
// GAP7 f099, #6479):
//
//	"Target creature you control deals damage equal to its power to target
//	 creature an opponent controls. If excess damage was dealt to a creature
//	 this way, its controller discards a card with the greatest mana value
//	 among cards in their hand."
//
// Two targets, each judged again as the spell resolves (CR 608.2b): with either
// gone the creature deals no damage. The creature is the damage's source, its
// power read as the spell resolves; the excess is CR 120.10's, read after the
// damage lands. The damaged creature's controller (read before it dies)
// chooses among the cards tying for the greatest mana value in their hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d51f0f1f-4468-4ad3-8412-d38c6222b203",
		Name:         "Intruder's Inquisition",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.Clauses(
			effects.TargetCreature("target creature you control", effects.YouControl()),
			effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			mine, ok := ctx.ClauseTarget(0)
			theirs, ok2 := ctx.ClauseTarget(1)
			if !ok || !ok2 || mine.Kind != game.TargetCard || theirs.Kind != game.TargetCard ||
				!ctx.IsTargetLegal(mine) || !ctx.IsTargetLegal(theirs) {
				return nil
			}
			dealer, found := ctx.Game.LookupCardForEffect(mine.ID)
			victim, found2 := ctx.Game.LookupCardForEffect(theirs.ID)
			if !found || !found2 {
				return nil
			}
			excess, err := effects.DamageWithExcessFrom(ctx, mine.ID, theirs.ID, dealer.CurrentPower())
			if err != nil || excess <= 0 {
				return err
			}
			return effects.DiscardGreatestManaValueCard(ctx, victim.Controller, game.KeyedTail{})
		},
	})
}
