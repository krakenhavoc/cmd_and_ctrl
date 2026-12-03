package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Geistpack Alpha — Creature — Wolf {3}{G}, 5/4 (Alchemy: Innistrad:
// Midnight Hunt, S82 GAP7 batch f108, #6479):
//
//	"Trample
//	 When Geistpack Alpha dies, seek a permanent card with mana value equal to
//	 the number of lands you control."
//
// The lands are counted as the trigger resolves. The seek (seek.go, seam
// S7-03) finds one permanent card (artifact, battle, creature, enchantment,
// land or planeswalker) of exactly that mana value: a land card for 0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "17408ccd-d13c-46f7-adee-1d49832a9c50",
		Name:            "Geistpack Alpha",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Geistpack Alpha — seek a permanent card with mana value equal to the number of lands you control",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					n := 0
					for _, c := range ctx.Game.BattlefieldCardsForEffect() {
						if c.Controller == ctx.Controller() && c.IsLand() {
							n++
						}
					}
					return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsPermanent() && c.ManaValue() == n }}.Apply(ctx)
				}))),
		},
	})
}
