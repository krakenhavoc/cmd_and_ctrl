package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cleanup_danger_answer.go is #10021's Config.CleanupKeepsDangerAnswer: the
// hand-size discard keeps an answer the bot can cast before its next turn
// when the table's next attack would kill it.
//
// The cleanup discard prices each card as a card to cast on the bot's
// next turn. look25's seed 2525002 (round 7) had esper-control on 11 life
// discard nine of sixteen cards, Force of Negation among them, and keep
// Farewell, Elspeth, Exsanguinate and other sorcery-speed cards. On the
// next opponent's turn Living Death and Falkenrath Noble's drains killed
// it; Force of Negation, free on that turn by exiling the kept Mystic
// Confluence, counters Living Death.
//
// With the switch on, in the bot's own end step or cleanup, while
// heldLethalReach (fog_hold_blockers.go) reads the opponents' attack as
// lethal: an instant or flash counterspell (answerPurpose, aimed at a
// spell on the stack) that the bot can cast on the coming opponent turns
// (its mana value is within the bot's untapped mana, which stays open
// until its own untap step, or it has a free alternative cost and
// another card in hand to pay it with) is kept at more than every
// sorcery-speed card in hand.
//
// Counterspells only: instant removal at a permanent can be cast in the
// end step before the discard takes it (cleanup_release.go, #6969), and
// the strength suite's cleanup-discard-a4edaf13-978-s3 labels that cast
// right at 12 life; a counter has nothing to answer until an opponent
// casts.

// dangerAnswerEdge is how far above the best sorcery-speed keep price
// such an answer is kept.
const dangerAnswerEdge = 0.25

// dangerAnswerKeep is the keep price v of hand card c, raised for an
// answer the bot needs before its next turn.
func (st *state) dangerAnswerKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.CleanupKeepsDangerAnswer || c == nil || st.seat == nil || !st.myTurn || (st.step != "cleanup" && st.step != "end") {
		return v
	}
	if !st.answersBeforeMyTurn(c) {
		return v
	}
	if !(&Policy{cfg: cfg}).heldLethalReach(st) {
		return v
	}
	top := v
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == c.InstanceID || isLand(h) || instantSpeed(h) {
			continue
		}
		top = max(top, st.keepFromDiscard(cfg, h)-st.discardPayoff(cfg, h)+dangerAnswerEdge)
	}
	return top
}

// answersBeforeMyTurn reports whether hand card c is an instant-speed
// counterspell the bot can cast on an opponent's turn before its own
// untap.
func (st *state) answersBeforeMyTurn(c *protocol.CardView) bool {
	if !instantSpeed(c) || isLand(c) || !answerPurpose(c) || c.TargetMode != "stack_spell" {
		return false
	}
	if manaValue(c.ManaCost, 0) <= st.myMana {
		return true
	}
	if len(st.seatHand()) < 2 {
		return false
	}
	for _, ac := range c.AlternativeCosts {
		if ac.ManaCost == "" {
			return true
		}
	}
	return false
}
