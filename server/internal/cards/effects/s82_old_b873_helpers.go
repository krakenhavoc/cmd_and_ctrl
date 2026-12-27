package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b873_helpers.go — shared reads for Legends, S82 OLD batch 873
// (#5639).

// OldB873DealtDamageToAnOpponentThisTurn is "this creature dealt damage to an
// opponent this turn": a damage event this turn, from this very object (CR
// 400.7), to a player other than its controller. Combat and noncombat damage
// both count (TurnTally.DamagedPlayers).
func OldB873DealtDamageToAnOpponentThisTurn(g *game.Game, source *game.Card) bool {
	if source == nil {
		return false
	}
	ref := game.ObjectRef{ID: source.InstanceID, Epoch: source.ObjectEpoch}
	for _, rec := range g.TurnTally.DamagedPlayers {
		if rec.Source == ref && g.IsOpponent(source.Controller, rec.Victim) && rec.Amount > 0 {
			return true
		}
	}
	return false
}
