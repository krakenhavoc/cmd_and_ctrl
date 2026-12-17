package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// idle_rock_waits.go is #6754's Config.IdleRockPastWaits.
//
// idleRock (rocknow.go) casts a late mana rock in the turn's last
// main-phase window when no other move on offer is priced above
// LeftoverThreshold, so the rock does not take mana a better move wanted.
// But the moves it compared against included ones that are never made in
// that window: an instant or an activation with no sorcery-speed clause
// is not leftover-eligible there (leftoverEligible), since it can as well
// wait for the end step before the bot's turn. Priced at +0.20, Syr
// Konrad's {1}{B} mill and Trostani's populate vetoed the rock, were not
// made either, and the bot passed its turn with Arcane Signet in hand and
// the mana for both open (A 13017 round 9; D 13330 rounds 10 to 12 three
// turns running). In 160 self-play games, 13 of 20 such windows were
// vetoed this way.
//
// With the switch on, a move above the bar that is not leftover-eligible
// here does not veto the rock: one that can wait for the end step keeps
// the mana it costs (the rock is cast only when the untapped mana, less
// what the rock costs net of the mana it makes at once, still pays for
// the dearest such move), and one that cannot be made this turn at all
// is ignored, since this window was its last.

// waitsPastWindow reports whether m, priced above LeftoverThreshold in
// the leftover window, is one this window does not make, and the mana it
// keeps for a later window this turn.
func (p *Policy) waitsPastWindow(st *state, m legal.Move) (int, bool) {
	if !p.cfg.IdleRockPastWaits || p.leftoverEligible(st, m) {
		return 0, false
	}
	if p.instantSpeed(st, m) {
		return st.moveManaCost(m), true
	}
	return 0, true
}

// rockLeaves reports whether casting the rock m leaves `keep` mana
// untapped: the rock's cost less the mana it makes once it is on the
// battlefield (a rock enters untapped and taps at once).
func (st *state) rockLeaves(m legal.Move, keep int) bool {
	c := st.castSource(decode[castParams](m.Params).InstanceID)
	return st.myMana-st.moveManaCost(m)+repeatableMana(c) >= keep
}

// moveManaCost is manaSpentBy, falling back to a cast card's mana value
// when the move carries no declared cost.
func (st *state) moveManaCost(m legal.Move) int {
	if n := st.manaSpentBy(m); n > 0 || m.Kind != legal.KindCast {
		return n
	}
	if c := st.castSource(decode[castParams](m.Params).InstanceID); c != nil {
		return manaValue(c.ManaCost, 0)
	}
	return 0
}
