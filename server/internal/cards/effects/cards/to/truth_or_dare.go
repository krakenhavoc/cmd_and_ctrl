package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Truth or Dare — Sorcery {1}{U}{U} (Mystery Booster 2 playtest, S82 seam
// S8-08, #6479):
//
//	"Target opponent chooses one —
//	 • Truth — That player plays with their hand revealed for the rest of
//	   the game.
//	 • Dare — Mill all but the bottom ten cards of that player's library."
//
// An opponent chooses the mode as the spell is cast (CR 700.2e, CR 601.2b,
// OpponentChoosesOne): the caster names the opponent, who must be a legal
// target of the spell (TheOpponentWhoChoseTheMode, so a hexproof or shroud
// opponent can't be named, CR 700.2a), that opponent chooses the bullet, and
// the caster targets them (CR 601.2c). If they are an illegal target as the
// spell resolves, it does nothing (CR 608.2b). Truth reveals their hand for
// the rest of the game (an indefinite player grant); Dare mills their library
// down to its bottom ten cards, read as it resolves (CR 701.17).
//
// No simplification.
const truthOrDareName = "Truth or Dare"

func init() {
	thatOpponent := func() *game.TargetSpec {
		return effects.TheOpponentWhoChoseTheMode(effects.TargetPlayer("target opponent", effects.Opponent()))
	}
	effects.Register(effects.Spec{
		OracleID:     "0deeaca6-730a-425a-a117-875c928c9913",
		Name:         truthOrDareName,
		Completeness: effects.CompletenessFull,
		Modes: effects.OpponentChoosesOne(
			effects.Mode("Truth — That player plays with their hand revealed for the rest of the game.", thatOpponent()),
			effects.Mode("Dare — Mill all but the bottom ten cards of that player's library.", thatOpponent()),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for opt := range 2 {
				if !ctx.HasMode(opt) {
					continue
				}
				for _, t := range effects.OptionTargets(ctx, opt) {
					if t.Kind != game.TargetPlayer {
						continue
					}
					p := ctx.Game.PlayerByIDForEffect(t.ID)
					if p == nil {
						continue
					}
					if opt == 0 {
						ctx.Game.GrantHandRevealedForEffect(p.ID, truthOrDareName+" — plays with their hand revealed for the rest of the game", ctx.Source(), game.IndefiniteDuration())
						continue
					}
					if n := p.Library.Size() - 10; n > 0 {
						if err := (effects.MillCards{Player: p.ID, N: n}).Apply(ctx); err != nil {
							return err
						}
					}
				}
			}
			return nil
		},
	})
}
