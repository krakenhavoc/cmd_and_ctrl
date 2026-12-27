package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// opened_pick.go is #9038's Config.BestPickKeepsOpening: a removal cast let
// go for the attack it opens keeps that attack when KeepBestPick weighs it.
//
// hold_removal.go lets held instant removal go in the bot's own turn before
// its attack when removing the pick opens that attack (removalOpens over
// opensAttackBar). KeepBestPick (held_pick.go) then moved such a cast to
// the card's best held pick whenever that was priced more than
// HeldPickMargin above it, though the price leaves the opened attack out
// and the held pick usually opens nothing. In seed 24600102, turn 9,
// Swords to Plowshares was let go at Laurine, the Diversion (+4.35, opening
// 1.80 at a seat on 8 life), moved to another seat's Whisperwood Elemental
// (+5.76), and the bot attacked nobody.
//
// A pick in combat with the bot is credited what its removal saves this
// combat before that comparison (attackerSaved, blockerSaved). An opener
// is credited what it opens, under the same margin: Swords stays at
// Laurine, and a Shapeshifter opening 1.94 at +0.94 still gives way to a
// 6/6 Curator Beastie at +9.55 (seed 24600100, turn 8). Not under
// InCombatPickRatio as well: the opened swing is priced, where an
// attacker's damage is cut short, and with the ratio Utter End stayed at
// Ancient Greenwarden (+11.51, opening 3.60) and the window passed, when a
// Kalonian Hydra lethal next turn was on offer at +27.01 (the suite's
// judged-b8821bec-1134-s2).
//
// Config.BestPickKeepsResponse does the same for a pick released because an
// opponent's stack item targets it (stack_hold.go). What the response stops
// is not priced, so the pick keeps the card unless the best held pick is
// worth InCombatPickRatio times its price. In seed 24600102, turn 11, a
// kicked Inscription of Abundance put two counters on Body of Knowledge and
// had it fight the bot's 4/4 Angelic Aberration. Path to Exile at Body of
// Knowledge (+3.36) answered it, and was moved to another seat's Sanguinary
// Priest (+4.68): the fight killed the Aberration. An Equip onto a 2/2
// (+2.63) still gives way to a 7/7 at +7.33 (seed 24600200, turn 5).

// openedRelease returns what the attack m's removal opens is worth, the
// most any of its picks opens, when that attack is the only reason
// hold_removal.go lets m go.
func (p *Policy) openedRelease(st *state, m legal.Move) (float64, bool) {
	if !p.cfg.BestPickKeepsOpening || m.Kind != legal.KindCast || p.holdsRemoval(st, m) ||
		!p.holdsRemovalOpening(st, m, st.inCombatWithMe, false) {
		return 0, false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return 0, false
	}
	opens := 0.0
	for _, t := range spellTargets(card, cp) {
		if bc := st.bf[t.ID]; bc != nil && t.Kind == "card" {
			opens = max(opens, p.removalOpens(st, card, cp, t, bc))
		}
	}
	return opens, opens > 0
}

// stackRelease reports whether m is removal that hold_removal.go would hold
// but for an opponent's stack item that targets one of its picks.
func (p *Policy) stackRelease(st *state, m legal.Move) bool {
	if !p.cfg.BestPickKeepsResponse || !p.cfg.HoldRemovalThroughStack || m.Kind != legal.KindCast || !st.opponentOnStack() {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil || p.holdsRemoval(st, m) {
		return false
	}
	for _, t := range spellTargets(card, cp) {
		if t.Kind == "card" && st.stackReleasesRemoval(p.cfg, card, t.ID) {
			return true
		}
	}
	return false
}
