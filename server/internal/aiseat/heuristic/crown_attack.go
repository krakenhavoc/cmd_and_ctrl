package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crown_attack.go is #7225's Config.AttackForCrown: an attack at the
// opponent holding the monarch or the initiative is worth the crown its
// combat damage takes.
//
// Combat damage to the monarch makes the attacking player the monarch
// (CR 725.2), and combat damage to the player with the initiative takes
// the initiative (CR 726.3a). Before this the heuristic never read
// GameView.monarch or GameView.initiative: with two seats open to the
// same attacker it went at whichever its threat order named, and left
// the holder a card every end step (seed 310010 turn 4, seed 310011
// turn 6). With the switch on, an attack at the holder that is expected
// to connect, by attackValueOf's own read (no blocker can take it, or
// the attackers already outnumber the blockers), is worth CrownCards
// cards for each crown the holder has: the card the holder would draw
// at its next end step and the one the bot draws at its own. Only the
// first attacker at the holder this combat earns it; one hit takes the
// crown.

// crownsHeld is how many of the monarch and the initiative seat holds.
func crownsHeld(v *protocol.GameView, seat string) int {
	if v == nil || seat == "" {
		return 0
	}
	n := 0
	if v.Monarch == seat {
		n++
	}
	if v.Initiative == seat {
		n++
	}
	return n
}

// connectsReason reports whether attackValueOf's reason says the
// attacker gets past the defender's blockers.
func connectsReason(reason string) bool {
	for _, p := range []string{"undefended", "outnumbers their blockers", "lethal, unblockable"} {
		if strings.HasPrefix(reason, p) {
			return true
		}
	}
	return false
}

// crownStealValue is what attacking def with atk adds for the crowns it
// takes, given attackValueOf's reason for that attack.
func (p *Policy) crownStealValue(st *state, atk *protocol.CardView, def *SeatEval, reason string) (float64, string) {
	if !p.cfg.AttackForCrown || atk == nil || def == nil || def.ID == st.me || def.NoDamage {
		return 0, ""
	}
	n := crownsHeld(st.view, def.ID)
	if n == 0 || combatPower(atk) <= 0 || !connectsReason(reason) {
		return 0, ""
	}
	if already, _ := declaredAgainst(st, def.ID, true); already > 0 {
		return 0, ""
	}
	what := "the monarch"
	switch {
	case n == 2:
		what = "the monarch and the initiative"
	case st.view.Initiative == def.ID:
		what = "the initiative"
	}
	return float64(n) * p.cfg.CrownCards * st.w.Hand, " (takes " + what + ")"
}
