package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// race_second_crack.go — #10112: a two-turn race at a table where more
// than the defender is left has two crack-backs to live through.
//
// The race (race.go) commits when NOW + NEXT kills the defender and the
// crack-back, every opponent swinging at the bot once into what it keeps
// home, is less than the bot's life. Against the last opponent that is
// the whole risk: NEXT ends the game. With another opponent left, the
// kill comes on the bot's next turn, its swing taps again for it, and
// every other opponent has one more turn before the bot untaps. In
// judged136 (seed 13610400, round 7) heuristic0 on 30 raced a seat on 23,
// "11 now + 15 next turn; crack-back 27 < my 30". It took 26, killed
// the seat as planned on 4 life, and the next seat's Rocs finished it.
// The two other opponents' part of the crack-back was 25 by itself.
//
// Config.RaceSurvivesSecondCrack: a race that is not a kill this turn
// counts the crack-back of every opponent but the defender a second
// time, into the same creatures kept home, and is no race unless the
// two crack-backs together leave the bot alive. It is refused only when
// keeping the swing home would make the bot safe from those opponents
// (raceSecondCrackFails): otherwise it is dead to them whatever it does. A swing that kills now
// has only the one crack-back, and the last opponent's race is
// unchanged.

// raceSecondCrackFails reports whether e's race at def leaves the bot
// dead to the other opponents' second crack-back.
func (p *Policy) raceSecondCrackFails(st *state, def *SeatEval, swing []*protocol.CardView, e raceEval) bool {
	if !p.cfg.RaceSurvivesSecondCrack || st.myEval == nil || e.now >= def.Life {
		return false
	}
	second := st.raceCrackOthers(def, swing, e.ans)
	if second <= 0 || e.crack+second < st.myEval.Life {
		return false
	}
	// Refusing helps only when keeping the swing home makes the bot safe
	// from the other seats: it lives through their crack-back twice, and
	// none of their creatures kills it alone, past one removed blocker.
	// Otherwise it is dead to them whatever it keeps home, and the race at
	// least ends a seat (judged-6574b032-1382-s1: on 5 life beside
	// Adeline, Resplendent Cathar 6/4, The Ur-Dragon and Jegantha race a
	// seat on 12).
	return 2*st.raceCrackOthers(def, nil, answer{}) < st.myEval.Life && !st.othersHitKills(def)
}

// othersHitKills reports whether a creature of an opponent other than def
// deals at least the bot's life in one hit.
func (st *state) othersHitKills(def *SeatEval) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == def.ID || st.fallsWith(c.Controller, def.ID) || !isCreature(c) || hasKeyword(c, "defender") {
			continue
		}
		if st.isOpponent(c.Controller) && combatDamage(c) >= st.myEval.Life {
			return true
		}
	}
	return false
}

// raceCrackOthers is the crack-back of every live opponent except def
// (and def's teammate) into what the bot keeps home after swing meets
// ans: raceCrack's count without the defender's seat.
func (st *state) raceCrackOthers(def *SeatEval, swing []*protocol.CardView, ans answer) (crack int) {
	home, _ := st.raceStays(swing, ans)
	for _, o := range st.opps {
		if o.ID == def.ID || o.Eliminated || o.Life <= 0 || st.fallsWith(o.ID, def.ID) {
			continue
		}
		var theirs []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != o.ID || !isCreature(c) || hasKeyword(c, "defender") || st.goadedAway(c) {
				continue
			}
			theirs = append(theirs, c)
		}
		theirs = st.grownTeam(o.ID, theirs)
		crack += st.attackTriggerCrack(theirs)     // #10156
		theirs = st.withAttackTokens(o.ID, theirs) // #10363
		crack += crackBackPower(st, theirs, home)
	}
	return crack
}
