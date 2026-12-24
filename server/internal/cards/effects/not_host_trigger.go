package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// NotHostTrigger marks an Equipment's row that watches attacks or damage
// but does not trigger on the equipped creature attacking or dealing combat
// damage to a player (game.TriggeredAbility.NotHostTrigger, #7669): "is
// dealt damage", "to a creature", or another creature's attack.
func NotHostTrigger(t game.TriggeredAbility) game.TriggeredAbility {
	t.NotHostTrigger = true
	return t
}
