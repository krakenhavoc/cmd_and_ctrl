package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// rock_hold_cleanup.go is Config.CleanupRockKeepsHold (#8505):
// rockBeforeHold's cleanup path (hold_keeps_colours.go, #7061) keeps the
// hold it casts in front of.
//
// A hold's pass casts first a mana rock the cleanup would discard, when
// "the untapped mana less its cost, plus what it makes at once, still
// pays" the reserve. Two reads of that were wrong:
//
//   - "What it makes at once" was repeatableMana, a row's mana with no
//     look at whether the row can be used this turn. A creature can't
//     use a {T} ability the turn it comes under its controller's control
//     unless it has haste (CR 302.6), so a mana dork makes nothing here.
//   - The colour check, rockKeepsHoldColours (#7220), ran only on
//     RockBeforeAnyHold's path, for a rock the cleanup would not
//     discard. A rock the cleanup would discard was checked by count
//     alone.
//
// judged95's seed 9510102, round 7: simic-ramp held Krosan Grip and
// Counterspell on Forest, three Islands and Strip Mine. The pass cast
// Delighted Halfling ({G}, a creature) "discarded at cleanup otherwise":
// 5 − 1 + 1 cleared the 5-mana reserve. The Forest, the only green
// source, paid for it, so Krosan Grip was stranded and the Halfling made
// nothing until the next turn.
//
// With the switch on, a creature without haste makes nothing at once,
// and every rock rockBeforeHold casts keeps the held cards' colours
// payable. ORDERING ONLY: what is cast is still a rock the cleanup or
// the hold would otherwise leave unused.

// holdRockLeaves is st.rockLeaves under Config.CleanupRockKeepsHold: a
// rock's own mana counts only when it can make it this turn.
func (p *Policy) holdRockLeaves(st *state, m legal.Move, keep int) bool {
	if !p.cfg.CleanupRockKeepsHold {
		return st.rockLeaves(m, keep)
	}
	c := st.castSource(decode[castParams](m.Params).InstanceID)
	now := repeatableMana(c)
	if c != nil && isCreature(c) && !hasKeyword(c, "haste") {
		now = 0
	}
	return st.myMana-st.moveManaCost(m)+now >= keep
}
