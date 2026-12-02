package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Decree of Silence — Enchantment {6}{U}{U} (Scourge, S82 older-set gap d026,
// #5608):
//
//	"Whenever an opponent casts a spell, counter that spell and put a
//	 depletion counter on this enchantment. If there are three or more
//	 depletion counters on this enchantment, sacrifice it.
//	 Cycling {4}{U}{U}
//	 When you cycle this card, you may counter target spell."
//
// One trigger per spell an opponent casts: it counters that spell (if it is
// still on the stack), puts a depletion counter on the enchantment and, with
// three or more, sacrifices it, all as one resolution so the counters are
// counted after the new one is placed. The cycling trigger is Complicate's:
// from the graveyard, optional, with a target spell.
//
// No simplification.
func init() {
	const label = "Decree of Silence — counter that spell and put a depletion counter on this enchantment; sacrifice it with three or more"
	effects.Register(effects.Spec{
		OracleID:     "920684d0-aef3-4408-a66b-a0c9394c58f4",
		Name:         "Decree of Silence",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Cycling("{4}{U}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.AnOpponentCast(nil), label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if ev := ctx.Trigger().Event; ev.CardID != uuid.Nil && g.StackItemForEffect(ev.CardID) != nil {
					if err := (effects.CounterTarget{StackID: ev.CardID}).Apply(ctx); err != nil {
						return err
					}
				}
				if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				if err := (effects.CounterOnThis{Kind: "depletion", N: 1}).Apply(ctx); err != nil {
					return err
				}
				if c, ok := g.LookupCardForEffect(item.SourceCardID); ok && c.Counters["depletion"] >= 3 {
					return effects.SacrificeThisIfStillOnBattlefield(g, item)
				}
				return nil
			}),
			effects.Targeting(
				effects.Optional(
					effects.InGraveyard(effects.On(game.EventCycle, effects.Self, "Decree of Silence — cycled: you may counter target spell",
						effects.CounterTheChosenSpell)),
					"Decree of Silence — counter target spell?"),
				effects.TargetSpell("target spell"),
			),
		},
	})
}
