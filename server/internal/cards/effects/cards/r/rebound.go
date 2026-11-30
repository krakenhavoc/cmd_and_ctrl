package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rebound — {1}{U} Instant (Stronghold, S82 seam retarget-to-players, #5458,
// #5627):
//
//	"Change the target of target spell that targets only a player. The new
//	 target must be a player."
//
// The clause is a spell whose every target is a player
// (SpellTargetsOnlyAPlayer), judged as Rebound is cast and again as it
// resolves (CR 608.2b). The retarget is Bolt Bend's RetargetChangeOne with
// the destination limited to players (RetargetOffer.NewTargetPlayer, the
// player twin of Silver Wyvern's NewTargetCreature) on top of the spell's own
// clause: the new target must be legal for that spell (CR 115.7a), and
// Rebound's controller chooses it. With no other player to move to, the
// target is unchanged.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9769ed80-b546-49f5-9329-689e619dabdd",
		Name:         "Rebound",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerSurvive},
		Targets:      effects.TargetSpell("target spell that targets only a player", effects.SpellTargetsOnlyAPlayer()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.Item.Targets {
				if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
					continue
				}
				return effects.ChangeTargets{
					StackID:         t.ID,
					Policy:          game.RetargetChangeOne,
					Reason:          "Rebound — choose a new target (a player)",
					NewTargetPlayer: true,
				}.Apply(ctx)
			}
			return nil
		},
	})
}
