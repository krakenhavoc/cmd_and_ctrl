package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// keep_answers_stack.go is Config.KeepAnswersThroughStack: an instant
// answer kept for a real threat (keep_answers.go, #6626) is let go by an
// opponent's stack item only when that item targets one of its picks.
//
// keepsAnswer returned false whenever anything of an opponent's was on the
// stack, on the premise that the answer "answers something" there. Nothing
// checked that it did. A third player's Burnished Hart being cast let Utter
// End go at a Thought Vessel (arena seed 1582002, round 3), and
// any trigger or spell at the table did the same for every noncreature
// pick, since #6596's creature hold (hold_removal.go) was the only other
// guard and it never holds a noncreature pick. Removing a permanent does
// not stop a spell or ability already on the stack; what it can stop is an
// item that needs the permanent, which targets it. #6691 (stack_hold.go)
// narrowed the creature hold to exactly that; this is the same rule for
// the kept answer. An opponent's spell being cast is a reason
// to wait: it may be the better target once it resolves.

// stackReleasesAnswer reports whether the stack lets kept answer card,
// cast with cp, go now: with the switch off, any opponent's item on the
// stack; with it on, only one that targets a pick (stackReleasesRemoval,
// which leaves out an Equip that is no reason to answer).
func (st *state) stackReleasesAnswer(cfg Config, card *protocol.CardView, cp castParams) bool {
	if !st.opponentOnStack() {
		return false
	}
	if !cfg.KeepAnswersThroughStack {
		return true
	}
	for _, t := range spellTargets(card, cp) {
		if t.Kind == "card" && st.stackReleasesRemoval(cfg, card, t.ID) {
			return true
		}
	}
	return false
}
