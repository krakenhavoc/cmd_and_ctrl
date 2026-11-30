package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_retarget_to_players_helpers.go — S82 seam retarget-to-players
// (#5458, #5627).

// SpellTargetsOnlyAPlayer matches a spell on the stack that has at least one
// target and whose every target is a player (Rebound's "target spell that
// targets only a player"). A spell with a target that is an object, or with
// no target, does not qualify. Judged as the spell is cast (CR 601.2c) and
// again as it resolves (CR 608.2b).
func SpellTargetsOnlyAPlayer() CardPredicate {
	return func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		item := g.StackItemForEffect(c.InstanceID)
		if item == nil {
			return false
		}
		n := 0
		for _, t := range item.Targets {
			switch t.Kind {
			case game.TargetSelf, game.TargetNone:
				continue
			case game.TargetPlayer:
				n++
			default:
				return false
			}
		}
		return n > 0
	}
}
