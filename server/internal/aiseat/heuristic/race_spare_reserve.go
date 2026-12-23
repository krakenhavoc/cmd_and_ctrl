package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// race_spare_reserve.go — #7413 (judged40): Config.RaceSpendsSpareReserve.
//
// A committed race (race.go) decides the whole attack: once its swing
// is declared the bot stops, and everything outside the swing stays home
// as "the reserve the crack-back check counted on". Of the swings that
// race, Config.RaceEndsSoonest sends the one whose kill comes soonest,
// then the one that hands the defender the fewest free kills, then the
// most sure damage, and a tie keeps the smaller swing.
//
// In judged40's `judged-ed97f330-1181-s2` that sent a goaded 2/2 flying
// Bird alone at a seat on 3 (2 now, 2 next), and Rendmaw, Creaking Nest
// (5/5 menace) and Bolg of the North (5/5) stayed home at 33 life against
// a crack-back of 6. The defender's three blockers (Dockside Extortionist
// 1/2, Vorinclex 6/6, an unkicked Faerie Squadron 1/1) could not touch
// the Bird, so it was a kill next turn — and the whole of it. One removal
// spell on the Bird, and the race was over with two 5/5s at home. Sent,
// Rendmaw and Bolg make the seat on 3 spend all three blockers to live,
// and what is left next turn (Vorinclex alone) cannot hold Rendmaw's
// menace whether or not the Bird is still there.
//
// So with the switch on, a third thing ranks two swings that end the game
// as soon, before the free kills: whether next turn's kill rests on one
// attacker (fragileNext). A swing whose NEXT still covers the defender's
// life after any one of my survivors is gone beats one whose NEXT does
// not. It is counted only when the reserve is spare: every opponent
// swinging every creature it has at a board with nothing of mine home
// (spareCrack) still leaves the bot alive. Every swing still has to pass
// the race's own crack-back check, so this never sends a swing the race
// would refuse; it only chooses among the ones that qualify.
//
// Both checks are deliberately blunt. spareCrack counts the opponents'
// power at the bot's life with nothing home, so it errs toward keeping the
// reserve, which is where the bot was before the switch. fragileNext
// replays raceAfter's NEXT with one survivor removed at a time, using the
// same defender answer the race's pair came from.

// spareReserve reports whether no opponent's crack-back can kill the bot
// even with none of its creatures at home.
func (p *Policy) spareReserve(st *state) bool {
	if !p.cfg.RaceSpendsSpareReserve || st.myEval == nil {
		return false
	}
	return st.spareCrack() < st.myEval.Life
}

// spareCrack is the race's crack-back (raceAfter) with nothing home:
// every opponent's creature that can attack the bot swings at it.
func (st *state) spareCrack() int {
	crack := 0
	for _, o := range st.opps {
		if o.Life <= 0 {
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
		crack += crackBackPower(st, theirs, nil)
		if st.crackCmdr && st.myEval != nil && st.cmdrCrackLethal(theirs, nil) {
			crack = max(crack, st.myEval.Life)
		}
	}
	return crack
}

// fragileNext reports whether a two-turn race's kill next turn needs
// every one of my survivors: with any one of them gone, NEXT no longer
// covers the life the swing leaves the defender. The survivors and the
// defender's creatures are raceAfter's, under the answer the race's
// pair came from (raceEval.ans).
func (st *state) fragileNext(def *SeatEval, e raceEval) bool {
	need := def.Life - e.now
	if need <= 0 {
		return false
	}
	ans := e.ans
	var second []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		if ans.blocked[c.InstanceID] {
			if !ans.mineDead[c.InstanceID] {
				second = append(second, c)
			}
			continue
		}
		if c.AttackingTarget != "" && c.AttackingTarget != def.ID {
			continue
		}
		if !hasKeyword(c, "defender") {
			second = append(second, c)
		}
	}
	var kept []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == def.ID && isCreature(c) && !ans.dead[c.InstanceID] {
			kept = append(kept, c)
		}
	}
	if len(second) < 2 {
		return true
	}
	rest := make([]*protocol.CardView, 0, len(second)-1)
	for i := range second {
		rest = append(append(rest[:0], second[:i]...), second[i+1:]...)
		if unblockedPower(st, def.ID, rest, kept) < need {
			return true
		}
	}
	return false
}

// menacePair is the blocker that joins blockers[bi] on menace attacker a
// in the race's defender model (blockToSurvive): the cheapest other
// unused blocker that can block a (cheaperBlocker), or -1 when there is
// none and b alone cannot block it (CR 702.111b).
func menacePair(st *state, defender string, a *protocol.CardView, bi int, blockers []*protocol.CardView, used []bool) int {
	mate := -1
	for j, b := range blockers {
		if j == bi || used[j] || !couldBlock(st, defender, a, b) {
			continue
		}
		if mate < 0 || cheaperBlocker(st, b, blockers[mate]) {
			mate = j
		}
	}
	return mate
}

// spareReserveOnce is spareReserve, computed once per raceWith call and
// kept in *memo.
func (p *Policy) spareReserveOnce(st *state, memo **bool) bool {
	if !p.cfg.RaceSpendsSpareReserve {
		return false
	}
	if *memo == nil {
		s := p.spareReserve(st)
		*memo = &s
	}
	return **memo
}

// spareSure reports whether a two-turn race's swing, with the reserve
// spare, has a next-turn kill no single removal stops and sets off no
// attack-count trigger: the case where a free kill in it (givesFreeKill)
// still buys something.
func (p *Policy) spareSure(st *state, def *SeatEval, committed, swing []*protocol.CardView, e raceEval, memo **bool) bool {
	return e.now < def.Life && p.spareReserveOnce(st, memo) && !st.fragileNext(def, e) && !p.swingPunished(st, committed, swing)
}

// swingPunished reports whether declaring the rest of swing brings the
// bot's attackers to the threshold of an opponent's attack-count trigger
// (attack_punisher.go, Aurelia, the Law Above): attackPunisherGate would
// keep the attacker that does home, and the race would go out half
// declared. Such a swing is counted fragile, so the switch never prefers
// it; the ranking falls back to the free kills and the damage now.
func (p *Policy) swingPunished(st *state, committed, swing []*protocol.CardView) bool {
	if !p.cfg.AttackPunishers {
		return false
	}
	have := st.myAttackers()
	for n := have + 1; n <= have+len(swing)-len(committed); n++ {
		if gifts, _ := st.attackPunishGifts(n); len(gifts) > 0 {
			return true
		}
	}
	return false
}
