package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// response_pick.go is #9038's Config.BestPickKeepsResponse: a removal cast
// let go because an opponent's stack item targets its pick keeps that pick
// when KeepBestPick weighs it.
//
// hold_removal.go lets held instant removal go when an opponent's stack item
// targets the pick (stack_hold.go). KeepBestPick (held_pick.go) then moved
// such a cast to the card's best held pick whenever that was priced more
// than HeldPickMargin above it, though the held pick answers nothing. What
// the response stops is not priced, so the pick keeps the card unless the
// best held pick is worth InCombatPickRatio times its price. In seed
// 24600102, turn 11, a kicked Inscription of Abundance put two counters on
// Body of Knowledge and had it fight the bot's 4/4 Angelic Aberration. Path
// to Exile at Body of Knowledge (+3.36) answered it, and was moved to
// another seat's Sanguinary Priest (+4.68): the fight killed the Aberration
// (the suite's removal-timing-975d1fb8-2272-s3). An Equip onto a 2/2
// (+2.63) still gives way to a 7/7 at +7.33 (seed 24600200, turn 5).
//
// #9038's other half, a pick let go for the attack its removal opens, had
// its window (removal-timing-975d1fb8-1772-s2) held by develop's newer
// hold rules before this landed, so it is left out until a window shows it.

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
