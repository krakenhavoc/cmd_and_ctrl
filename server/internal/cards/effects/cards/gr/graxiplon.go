package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Graxiplon — Creature — Beast {5}{U}, 3/4 (Onslaught):
//
//	"This creature can't be blocked unless defending player controls three
//	 or more creatures that share a creature type."
//
// A "can't be blocked as long as" block rule on this creature (Waterlogged
// Hulk's shape): while the defending player, the player it attacks (CR
// 506.2), does NOT control three creatures sharing a type, no blocker is
// legal. The sharing count is Basalt Ravager's greatest-group reading, in
// which a changeling counts for every type.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b81ed78a-1bcc-4a98-8d06-6c9fdff0a8d3",
		Name:         "Graxiplon",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{effects.CantBeBlockedWhile(effects.OnSelf(), func(g *game.Game, _ uuid.UUID, c game.Card) bool {
			if c.AttackingTarget == uuid.Nil {
				return false
			}
			defender := g.DefendingPlayerForAttackForEffect(c.AttackingTarget)
			return defender != uuid.Nil && effects.S82OldB064GreatestCreaturesSharingAType(g, defender) < 3
		})},
	})
}
