package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// power_unlock.go is Config.PowerUnlockPicks (#7380): a trigger that
// puts a +1/+1 counter on target creature its controller controls and
// then checks for a creature with power N or greater (Fight Rigging's
// "then if you control a creature with power 7 or greater, you may play
// the exiled card without paying its mana cost") declares N on its row
// (Purpose.UnlocksAtPower). The pick had no price of its own, so both
// of the bot's creatures tied and the counter went on the first one
// listed: judged36's dsc-jump-scare (seed 951908, round 6) grew Zimone
// 4/4 to 5/5 beside a 6/6 Fear of Sleep Paralysis the counter takes to
// 7.
//
// When no creature of the bot's already has the power and one on offer
// reaches it with the counter, a pick that reaches it is worth what the
// check pays, priced as one card (Weights.Hand), and a pick that does
// not is worth nothing. Otherwise the pick keeps the price it had.

// powerUnlockPickValue is the value of picking targets for ch's
// counter. ok is false when the source declares no power check, the bot
// already meets it, or no candidate reaches it.
func (p *Policy) powerUnlockPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PowerUnlockPicks || ch == nil || ch.PickTarget == nil || ch.PickTarget.Harmful {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return 0, false
	}
	n := 0
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.UnlocksAtPower > n {
			n = r.Purpose.UnlocksAtPower
		}
	}
	if n <= 0 {
		return 0, false
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isCreature(c) && c.Power >= n {
			return 0, false
		}
	}
	reaches := func(id string) bool {
		c := st.bf[id]
		return c != nil && c.Controller == st.me && isCreature(c) && c.Power+1 >= n
	}
	any := false
	for _, id := range ch.PickTarget.Cards {
		if reaches(id) {
			any = true
			break
		}
	}
	if !any {
		return 0, false
	}
	for _, t := range targets {
		if t.Kind != "player" && reaches(t.ID) {
			return st.w.Hand, true
		}
	}
	return 0, true
}
