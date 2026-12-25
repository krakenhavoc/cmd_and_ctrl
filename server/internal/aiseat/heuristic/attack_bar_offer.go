package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_bar_offer.go is Config.DeclineHeadsUpAttackBars (#8331): City
// Hall's chaos offer, read heads-up.
//
// City Hall (a plane) asks each player, as chaos ensues, "create two
// tapped Treasure tokens? (you then can't attack the planar controller
// during your next turn)". No reader knew the question, so every answer
// was choiceConfirm's "take the offer": in bot139's Planechase games the
// bot took 14 of 14. At four players that is a fair trade. Heads-up it
// is not: in seed 1390104's turn 8 heuristic0 took the Treasures with
// the planar controller its only opponent, and so could not attack
// anyone on its next turn.
//
// With the switch on, the bot declines when the planar controller is
// its only living opponent and it controls a creature with power that is
// no defender (tapped or summoning-sick now, it may attack next turn).
// Otherwise the answer is left to choiceConfirm, as before. The planar
// controller's own question bars nothing (a player can't attack
// themselves) and is left alone too.

// attackBarPlanarWords is the part of City Hall's question that names the
// bar (cards/ch/city_hall.go).
const attackBarPlanarWords = "can't attack the planar controller during your next turn"

// attackBarOfferAnswer prices the yes (yes true) or no of an offer whose
// yes bars attacking the planar controller. ok is false with the switch
// off, for another question, or when the bar costs the bot no attack.
func (p *Policy) attackBarOfferAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if !p.cfg.DeclineHeadsUpAttackBars || ch == nil || ch.Chooser != st.me || !strings.Contains(ch.Reason, attackBarPlanarWords) {
		return 0, "", false
	}
	if st.view == nil || st.view.Planechase == nil {
		return 0, "", false
	}
	planar := st.view.Planechase.PlanarController
	if planar == "" || planar == st.me || !st.onlyOpponentLeft(planar) || !st.hasAttacker() {
		return 0, "", false
	}
	const why = "attack bar: the planar controller is the only opponent left"
	if yes {
		return 0.25, why, true
	}
	return 1, why, true
}

// onlyOpponentLeft reports whether seat is the bot's one living opponent.
func (st *state) onlyOpponentLeft(seat string) bool {
	found := false
	for _, s := range st.view.Seats {
		if s.ID == st.me || s.Eliminated {
			continue
		}
		if s.ID != seat {
			return false
		}
		found = true
	}
	return found
}

// hasAttacker reports whether the bot controls a creature that could
// attack on its next turn: some power, and no defender.
func (st *state) hasAttacker() bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && c.Power > 0 && !hasKeyword(c, "defender") {
			return true
		}
	}
	return false
}
