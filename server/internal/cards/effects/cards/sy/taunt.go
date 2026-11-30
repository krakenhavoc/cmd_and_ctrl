package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Taunt — {U} Sorcery (Portal, S82 seam forced-attack-on-you, #5458, #5630):
//
//	"During target player's next turn, creatures that player controls
//	 attack you if able."
//
// Gideon Jura's +2 with "you" in place of the planeswalker
// (PlayersCreaturesAttackYouIfAble): a record over the live set of creatures
// the target player controls, so later arrivals are bound too, requiring
// each to attack Taunt's controller if able (CR 508.1d) — an attack on that
// player's planeswalker does not obey it. It binds from the turn after the
// one Taunt resolved in until the end of the target player's next turn. A
// creature that can't attack, or can attack only at a cost, need not (CR
// 508.1d); targeting yourself asks nothing, since no player can attack
// themself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "24cf7fad-233b-49fd-b2a1-a29e3e30041c",
		Name:         "Taunt",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetPlayer {
					continue
				}
				return effects.PlayersCreaturesAttackYouIfAble{
					Player: t.ID,
					Label:  "Taunt — creatures that player controls attack you if able",
				}.Apply(ctx)
			}
			return nil
		},
	})
}
