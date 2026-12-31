package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// held_pick_doomed.go is judged161's narrowing of attackerSaved's lethal
// rule (Config.BestPickInCombat, #10380).
//
// attackerSaved leaves a removal card on an attacker whenever the attack
// at the bot is lethal as it stands: answering the attack comes first.
// That is right when the answer can stop the kill. When it can't, the
// card saves nothing there and KeepBestPick should still move it to the
// card's best held pick. In judged161's seed 16120003 (round 13, seq
// 2735), dsc-endless-punishment on 5 life faced 19 trampling power from
// golgari-reanimator's Plants and Six. It cast Terminate at one attacking
// 5/6 Plant (+5.92) while Terminate at Avenger of Zendikar (+151.94) was
// held. Without that Plant 14 still came through its three blockers, and
// it died in that combat with the Avenger still out.
//
// Now the rule holds only while the bot's blocks could keep it alive
// without the attacker. Otherwise attackerSaved prices the pick as
// saving nothing this combat, and bestPickOf compares it as any other.
// The test is a floor on the damage, so it errs toward answering the
// attack: every untapped creature of the bot's is credited the most
// that one block of it could stop, even if two of them would block the
// same attacker. A menace attacker counts as blockable, and a fog in hand
// is not read.

// lethalPastBlocks reports whether the attackers at the bot other than
// skip deal it at least life even after each of its untapped creatures
// has stopped the most damage one block of it could.
func (st *state) lethalPastBlocks(skip string, life int) bool {
	var atks, blks []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case c.InstanceID != skip && c.Controller != st.me && st.atUs(c.AttackingTarget) && !st.leavesCombat(c.InstanceID):
			atks = append(atks, c)
		case c.Controller == st.me && isCreature(c) && !c.Tapped:
			blks = append(blks, c)
		}
	}
	dmg := 0
	through := make([]int, len(atks))
	for i, a := range atks {
		through[i] = blockedThrough(a, blockersOn(st, a.InstanceID))
		dmg += through[i]
	}
	for _, b := range blks {
		best := 0
		for i, a := range atks {
			if through[i] <= 0 || !couldBlock(st, st.me, a, b) {
				continue
			}
			best = max(best, through[i]-blockedThrough(a, []*protocol.CardView{b}))
		}
		dmg -= best
	}
	return dmg >= life
}
