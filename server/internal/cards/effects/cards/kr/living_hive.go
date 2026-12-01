package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Living Hive — Creature — Elemental Insect {6}{G}{G} 6/6 (Mirrodin, #5606):
//
//	"Trample
//	 Whenever this creature deals combat damage to a player, create that many
//	 1/1 green Insect creature tokens."
//
// Lathril's trigger: one token per point of combat damage dealt to the
// player, the amount read off the damage event as it was dealt (so trample
// damage counts and damage prevented does not). Damage dealt to a planeswalker
// or a creature does not trigger it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1aa5df06-a61d-47e8-b12d-34009854d088",
		Name:            "Living Hive",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Living Hive — create that many 1/1 green Insect creature tokens",
				effects.Do(effects.CreateTokensForEach{
					Template: effects.TokenCard("1/1 green Insect"),
					Name:     "the combat damage dealt",
					Count:    func(ctx *effects.Context) int { return ctx.Trigger().Event.Amount },
				})),
		},
	})
}
