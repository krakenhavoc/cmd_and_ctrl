package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// players_being_attacked.go — "for each player being attacked" and "each
// opponent you're attacking". CR 508.6: a player is attacking another only
// while they control a creature that is attacking that player. A creature
// attacking a planeswalker or a battle attacks that permanent, not its
// controller or protector, although that player is the defending player for
// it (CR 508.5). Commander Liara Portyr's ruling says the same.

// PlayersBeingAttacked is the set of players in the game some creature is
// attacking right now: a creature `by` controls, or any creature when `by`
// is uuid.Nil.
//
// Caller must hold g.mu.
func PlayersBeingAttacked(g *game.Game, by uuid.UUID) map[uuid.UUID]bool {
	attacked := map[uuid.UUID]bool{}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.AttackingTarget == uuid.Nil || (by != uuid.Nil && c.Controller != by) {
			continue
		}
		if p := g.PlayerByIDForEffect(c.AttackingTarget); p != nil && !p.Eliminated {
			attacked[p.ID] = true
		}
	}
	return attacked
}

// OpponentsYoureAttacking counts the opponents of `you` a creature `you`
// control is attacking right now.
//
// Caller must hold g.mu.
func OpponentsYoureAttacking(g *game.Game, you uuid.UUID) int {
	n := 0
	for p := range PlayersBeingAttacked(g, you) {
		if g.IsOpponent(you, p) {
			n++
		}
	}
	return n
}
