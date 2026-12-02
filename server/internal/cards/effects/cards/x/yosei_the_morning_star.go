package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Yosei, the Morning Star — Legendary Creature — Dragon Spirit {4}{W}{W}, 5/5
// (Champions of Kamigawa, #5603):
//
//	"Flying
//	When Yosei dies, target player skips their next untap step. Tap up to
//	five target permanents that player controls."
//
// Two target clauses: the player, and up to five permanents that player
// controls (ControlledByTargetPlayer, a relation to the first clause), so a
// permanent another player controls is never offered. Each is judged again
// as the trigger resolves (CR 608.2b): a player who has become an illegal
// target skips nothing, and a permanent that has changed controller is not
// tapped while the rest are.
func init() {
	t := effects.WhenThisDies("Yosei, the Morning Star — target player skips their next untap step; tap up to five target permanents that player controls",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			if player, ok := ctx.ClauseTarget(0); ok && player.Kind == game.TargetPlayer && ctx.IsTargetLegal(player) {
				g.SkipNextStepForEffect(player.ID, game.StepUntap, ctx.Source(), "Yosei, the Morning Star — that player skips their next untap step")
			}
			for _, t := range ctx.ClauseTargets(1) {
				if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
					continue
				}
				if err := g.TapTargetForEffect(t.ID); err != nil {
					return err
				}
			}
			return nil
		})
	t.Targets = effects.Clauses(
		effects.TargetPlayer("target player"),
		effects.ControlledByTargetPlayer(
			effects.TargetPermanent("up to five target permanents that player controls").WithCount(0, 5), 0))
	effects.Register(effects.Spec{
		OracleID:        "5c2d0ead-8bfc-4ca7-9b38-2fc07af1c1d5",
		Name:            "Yosei, the Morning Star",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{t},
	})
}
