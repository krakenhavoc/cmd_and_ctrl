package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Wealth Will Bury You — Scheme (Duskmourn Commander, GAP7 batch f216,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, create a number of Treasure
//	 tokens equal to the number of artifacts and enchantments your
//	 opponents control. If they control fewer than four artifacts and
//	 enchantments, create four Treasure tokens instead."
//
// Counted as the trigger resolves (CR 608.2h): each permanent your
// opponents control that is an artifact, an enchantment or both counts
// once. Fewer than four makes four.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d48e876f-bf36-4468-8653-6a22911930cb",
		Name:         "My Wealth Will Bury You",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("My Wealth Will Bury You — create a Treasure for each artifact and enchantment your opponents control, at least four",
				func(g *game.Game, item *game.StackItem) error {
					n := 0
					for _, c := range g.BattlefieldCardsForEffect() {
						if !g.SeesForEffect(item.Controller, &c) {
							continue
						}
						if g.IsOpponent(item.Controller, c.Controller) && (c.IsArtifact() || c.IsEnchantment()) {
							n++
						}
					}
					return effects.TreasureTokens(g, item.Controller, max(n, 4))
				}),
		},
	})
}
