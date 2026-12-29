package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// crack_spare.go is Config.CrackBackSpare (#8700): against two or more
// attackers that are each lethal, the bot keeps one more blocker home
// than it needs.
//
// The crack-back asks whether the creatures at home stop the next swing,
// and a chump each stops it. In `judged-1023ce24-1342-s0` the bot was at
// 18 life facing one opponent's Ouroboroid, Grumgully and Elvish Mystic
// at 27, 27 and 21 power. Three creatures at home could chump all three,
// so a fourth, Kokusho, was worth nothing there and attacked a 33-life
// player for 5. One removal spell on any of the three then kills the bot.
//
// With the switch on, an opponent with two or more creatures that would
// each kill the bot unblocked counts as one more that could kill it when
// the loss of some one creature at home lets the swing through. It joins answeredKillers (crack_answered.go), so it is
// the same charge, Config.CrackBackDeath at the chance that opponent
// swings at the bot: an attacker that is the spare pays it, and one that
// leaves a spare behind does not. It is a price, not a bar: a kill, or an
// attack worth more, still goes.
//
// It asks for one spare and no more (the owner's decision on #8700), and
// only against two lethal attackers. One lethal attacker and one blocker
// is the ordinary state of a Commander game, and holding a second blocker
// for every one of those would stop the bot attacking at all.
//
// The race and the attrition exchanges read it as they read an answered
// blocker (swingOpensAnswer): a swing that gives up the spare counts their
// crack-back as lethal, and one made with no spare at home to begin with
// is not stopped by it.
//
// Their attackers are read as the crack-back reads them, with what grows
// them before they attack (grownAttackers): in the position above the
// three are 9/9, 9/9 and 3/3 until Ouroboroid's trigger.

// spareLethalAttackers is how many lethal attackers one opponent needs
// before the bot keeps a spare blocker.
const spareLethalAttackers = 2

// needsSpare reports whether theirs holds enough lethal attackers for a
// spare and kills the bot with some one creature gone from home. It stays
// true of a home that is short already: a home with no spare pays for
// that, and one that then loses a blocker it needs must pay the kill on
// top, not in its place.
func (st *state) needsSpare(theirs, home []*protocol.CardView) bool {
	return st.needsSpareBy(theirs, home, func(home []*protocol.CardView) bool { return st.crackKills(theirs, home) })
}

// needsSpareBy is needsSpare with kills as its crackKills of theirs.
func (st *state) needsSpareBy(theirs, home []*protocol.CardView, kills func(home []*protocol.CardView) bool) bool {
	lethal := 0
	for _, a := range theirs {
		if st.crackKills([]*protocol.CardView{a}, nil) {
			lethal++
		}
	}
	if lethal < spareLethalAttackers {
		return false
	}
	if kills(home) {
		return true
	}
	for _, b := range home {
		if kills(withoutCard(home, b)) {
			return true
		}
	}
	return false
}

// grownAttackers is seat's attackers as crackBackSwings has them swing.
func (p *Policy) grownAttackers(st *state, seat string, theirs []*protocol.CardView) []*protocol.CardView {
	theirs = st.combatGrown(seat, theirs) // #7692
	if p.cfg.CrackBackAttackPumps {
		theirs = attackPumped(theirs)
	}
	theirs = st.equippedGrown(seat, theirs) // #9811 (crack_back_equips.go)
	return st.activatedGrown(seat, theirs)  // #7546
}
