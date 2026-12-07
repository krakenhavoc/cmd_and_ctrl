package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Night of the Flying Merfolk — Enchantment — Saga {2}{U} (Mystery Booster 2
// playtest, S82 GAP8b, #6479):
//
//	"Bedtime story (Don't put a lore counter on this Saga as it enters. Put a
//	 lore counter on it at the beginning of your end step rather than your
//	 main phase. Sacrifice after III.)
//	 I — Create two 1/1 blue Merfolk creature tokens.
//	 II — Put a flying counter on each tapped creature you control.
//	 III — Draw a card for each creature you control that dealt combat damage
//	 to a player this turn."
//
// Bedtime story is the engine's (Spec.BedtimeStory, game/sagas.go): the Saga
// enters with no lore counter, the precombat main phase passes it by, and its
// controller puts its lore counter on it as their end step begins, which
// triggers the chapter. It is still sacrificed after III (CR 714.4). Chapter
// II reads which of your creatures are tapped as it resolves; chapter III
// counts, as it resolves, the creatures you control then that dealt combat
// damage to a player this turn (a creature that has since left the
// battlefield, or been flickered, CR 400.7, is not one you control).
//
// No simplification.
func init() {
	const name = "Night of the Flying Merfolk"
	effects.Register(effects.Spec{
		OracleID:     "ddcd5366-0a7d-4878-95b2-b3e3d12f8571",
		Name:         name,
		Completeness: effects.CompletenessFull,
		BedtimeStory: true,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1, "create two 1/1 blue Merfolk creature tokens"),
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 blue Merfolk"), N: 2})),
			effects.ChapterTrigger(2, effects.SagaChapterLabel(name, 2, "put a flying counter on each tapped creature you control"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() && c.Tapped {
							ids = append(ids, c.InstanceID)
						}
					}
					for _, id := range ids {
						if err := (effects.AddCounter{Target: id, Kind: game.CounterFlying, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.ChapterTrigger(3, effects.SagaChapterLabel(name, 3, "draw a card for each creature you control that dealt combat damage to a player this turn"),
				func(g *game.Game, item *game.StackItem) error {
					n := 0
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() && nightMerfolkDealtCombatDamageToAPlayer(g, c.InstanceID) {
							n++
						}
					}
					return effects.DrawCards{N: n}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// nightMerfolkDealtCombatDamageToAPlayer reports whether the permanent `id`,
// as the object it is now, dealt combat damage to any player this turn.
func nightMerfolkDealtCombatDamageToAPlayer(g *game.Game, id uuid.UUID) bool {
	for _, p := range g.Seats {
		if p != nil && g.ObjectDealtCombatDamageToPlayerThisTurn(id, p.ID) {
			return true
		}
	}
	return false
}
