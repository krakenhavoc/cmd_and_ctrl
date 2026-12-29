package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Izzet Charm — Instant for {U}{R}:
//
//	"Choose one —
//	 • Counter target noncreature spell unless its controller pays {2}.
//	 • Izzet Charm deals 2 damage to target creature.
//	 • Draw two cards, then discard two cards."
//
// S20 sub-PR 4. Mode 0 composes the S19 PayUnless prompt with
// CounterTarget: the targeted spell's controller gets the pay
// prompt, and declining counters the spell.
//
// #338 stale-simplification sweep: mode 2 used to note that "the
// 'you choose' picker is still deferred" and discard at random. The
// picker exists — lootOne, what Faithless Looting and Frantic Search
// already use — so the controller now picks their two discards, in
// the printed order (draw first, so a drawn card is a legal
// discard), and the mode does not finish until they have.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a07698f6-5ad5-49a3-9da2-f82d407f5cd7",
		Name:         "Izzet Charm",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.Mode("Counter target noncreature spell unless its controller pays {2}.",
				effects.TargetSpell("target noncreature spell", effects.Noncreature())), game.Purpose{Answers: game.AnswerRemove, CounterUnlessPays: 2}),
			effects.ModeWithPurpose(effects.Mode("Izzet Charm deals 2 damage to target creature.",
				effects.TargetCreature("target creature")), effects.ForTargets(effects.DamageToTarget(0, 2))),
			effects.ModeWithPurpose(effects.Mode("Draw two cards, then discard two cards."), game.Purpose{Draws: 2, Discards: 2}),
		),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			switch {
			case ctx.HasMode(0):
				if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
					return nil
				}
				return effects.CounterUnlessPaid{
					StackID:  item.Targets[0].ID,
					Cost:     "{2}",
					Question: "Izzet Charm — pay {2} or your spell is countered?",
				}.Apply(ctx)
			case ctx.HasMode(1):
				if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
					return nil
				}
				return effects.DealDamage{Source: ctx.Source(), Target: item.Targets[0].ID, Amount: 2}.Apply(ctx)
			case ctx.HasMode(2):
				return effects.LootOne(ctx.Game, item, 2)
			}
			return nil
		},
	})
}
