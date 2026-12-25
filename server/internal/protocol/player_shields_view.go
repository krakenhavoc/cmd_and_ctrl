package protocol

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// PlayerShieldView is one whole damage shield on a player (#7728,
// GameView.PlayerShields).
type PlayerShieldView struct {
	// Player is the protected player's id; "" is every player.
	Player string `json:"player,omitempty"`
	// CombatOnly is "all combat damage".
	CombatOnly bool `json:"combat_only,omitempty"`
}

func viewOfPlayerShields(in []game.PlayerDamageShield) []PlayerShieldView {
	if len(in) == 0 {
		return nil
	}
	out := make([]PlayerShieldView, 0, len(in))
	for _, s := range in {
		v := PlayerShieldView{CombatOnly: s.CombatOnly}
		if s.Player != uuid.Nil {
			v.Player = s.Player.String()
		}
		out = append(out, v)
	}
	return out
}
