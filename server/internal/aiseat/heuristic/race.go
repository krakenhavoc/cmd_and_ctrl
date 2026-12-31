package heuristic

import (
	"fmt"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race.go is the two-turn race (#1409): the attack decision's look one
// turn past this one.
//
// lethalPush asks "does everything I have kill them now?", and the
// per-creature attackValue asks "is this one attack a good trade?".
// Between the two is the board that stalled the S31 heuristic gate: two
// seats at low life behind full boards, one side a Drake up. No all-in
// is lethal this turn, every single attack is blocked at a loss, so
// neither seat ever declares the first attacker and the game waits for
// a library to run out. A player sees it at once: swing the Drakes,
// they have to trade or take it, and the Drake that is left over
// finishes them next turn — while nothing they have left can kill me
// on the turn in between.
//
// That is the whole rule, in three numbers, all computed with the same
// blocker/attacker matching lethalPush uses (unblockedPower):
//
//  1. NOW: the damage this swing connects for after the defender
//     blocks to survive, losing as few creatures as it can.
//  2. NEXT: what my survivors connect for next turn into what the
//     defender has left, assuming every one of its survivors stays
//     home to block.
//  3. CRACK-BACK: what every opponent's creatures connect for on the
//     turn in between, attacking into the creatures I kept home,
//     assuming every one of them attacks me.
//
// The race commits when NOW + NEXT is at least the defender's life and
// CRACK-BACK is less than mine. The last condition is what makes it
// never suicidal, and it is pessimistic on purpose on every axis the
// estimate has: none of my blocked attackers is home to block, the
// defender keeps every creature it did not have to lose, it is assumed
// to both attack with all of them AND keep all of them home, every
// opponent swings at me rather than at each other, a trampler is only
// held by a blocker that can absorb all of it, and a menace creature
// counts as unblockable. An estimate that is wrong errs toward not
// racing, which leaves the bot exactly where it was before #1409.
//
// NOW and NEXT count trample the other way round (#1504): a blocked
// trampler connects for whatever its blockers do not absorb, so a Bear
// in front of my Wurm still lets 5 through. Without it a one-Wurm edge
// was invisible, where a one-Drake edge was not. Where that count has
// to guess at the defender's blocks it takes a lower bound
// (trampleBound), so it too errs toward not racing.
//
// NEXT also keeps a blocked attacker of mine that lives (#1527). It
// used to count every one of them dead, so the Wurm a Bear chumped this
// turn was gone by the next, and a trampler's edge was cashed only when
// this turn's overflow closed the gap alone. A blocked attacker now
// lives into NEXT when the blockers the defender's model put in front
// of it, joined by every blocker it left spare, cannot kill it
// (survives). It is still never home: the crack-back check does not
// change.
//
// The defender gang-blocks to kill (#1548), as decideBlock does: a
// second Ogre on a Wurm one Ogre is chumping kills it for nothing. So
// the model adds spare blockers to a block that does not kill when the
// kill is worth what they cost (blockToSurvive), they soak up a
// trampler's overflow as they go, and survives counts the rest of the
// spare pool as joining too. That takes away a lot of two-turn kills —
// the full seed-1409 Wurm mirror has none left — and attrition.go is
// what cashes those edges over more turns.
//
// The defender has a second answer, and the race has to beat it too
// (#2310): block with everything whose block costs it nothing — a
// creature that lives, or its commander, since CR 903.9a sends a dying
// commander to the command zone and it is back before my next attack.
// Damage that answer stops is not damage the race may bank. Counting
// it ran a lone commander into the defender's commander for a dozen
// turns: both were cast again every turn, and the same race came round
// each time (raceNumbers).
//
// Attackers are tried evasive-first (fewest possible blockers, then
// biggest), and the plan is a prefix of that order that races. Which
// one is Config.RaceEndsSoonest's (#2400): on, the one whose kill
// comes soonest, then the one with the most damage the defender cannot
// avoid, then the shortest (swingKey); off, the shortest. Sending the
// shortest made every more accurate count of the defender's free
// blocks slow the games down, since a count that let a smaller swing
// qualify sent that smaller swing. Everything outside the plan stays
// home, because the reserve is what the crack-back check counted on.
//
// A perfect mirror has no race — equal boards trade evenly and nothing
// is left over for NEXT — and that is correct: the race converts an
// edge, it does not invent one.

// racePlan is a committed two-turn race against one defender — or an
// attrition plan (attrition.go), whose swing is sent the same way.
type racePlan struct {
	target string
	// swing is every attacker the plan sends at target, in the order
	// it should declare them — already-declared ones included.
	swing []*protocol.CardView
	// now, next and crack are the three numbers the plan was accepted
	// on, kept for the decision's Reason.
	now, next, crack int
	life, myLife     int
	// reason, when set, is the decision's Reason in place of the
	// two-turn race's.
	reason string
	// key ranks the swing under Config.RaceEndsSoonest (swingKey);
	// Config.RaceBestSeat compares it across seats.
	key swingKey
	// sturdy is sturdyRace's answer for the plan (race_sturdy.go).
	sturdy bool
}

// planRace looks for a two-turn race against any opponent, focus first.
// Nil when there is none, which is every board without an edge.
func (p *Policy) planRace(st *state, moves []legal.Move, focus string) *racePlan {
	if st.myEval == nil || st.myEval.Life <= 0 {
		return nil
	}
	// #6609: with Config.RaceBestSeat every seat's race is weighed and
	// the one that ends soonest, spends the fewest free kills and deals
	// the most damage the defender cannot avoid is sent; the focus wins
	// a tie. A race already under way (attackers declared at its seat)
	// is finished, not split.
	best := (*racePlan)(nil)
	across := p.cfg.RaceBestSeat && p.cfg.RaceEndsSoonest
	// star_kingmaker.go: no race at a Star player the bot spares.
	spared := p.starSpared(st)
	for _, def := range focusFirst(st.opps, focus) {
		if spared[def.ID] {
			continue
		}
		if def.Life <= 0 || (p.cfg.ReadLockedLife && (def.CantLoseLife || def.NoDamage)) {
			// locked_life.go: no race ends at a seat life can't finish.
			continue
		}
		committed, joinable := raceSwing(st, moves, def)
		if len(joinable) == 0 {
			continue
		}
		// #7943: no new race at a seat the table already hit hard this
		// round (attack_spread.go).
		if len(committed) == 0 && p.spreadSkips(st, def.ID) {
			continue
		}
		plan := p.raceWith(st, def, committed, joinable, nil)
		if plan == nil {
			continue
		}
		// #9813: no new race at a seat another opponent finishes before
		// the bot's next turn whatever the bot deals it now
		// (attack_next_kill_first.go). One under way is finished.
		if p.cfg.NextKillFirst && len(committed) == 0 && plan.reason == "" && st.lifeTakenFirst(def, def.Life) {
			continue
		}
		if !across || len(committed) > 0 {
			return plan
		}
		// #6724: a race that survives losing an attacker before one that
		// does not (race_sturdy.go).
		// #7943: a race at a seat the table already hit hard this round
		// is weighed a turn slower (attack_spread.go).
		key := p.spreadRaceKey(st, plan)
		var bestKey swingKey
		if best != nil {
			bestKey = p.spreadRaceKey(st, best)
		}
		beats := best == nil || key.beats(bestKey)
		if best != nil && p.cfg.RaceSturdySeat && key.turns == bestKey.turns && plan.sturdy != best.sturdy {
			beats = plan.sturdy
		}
		if beats {
			// #6985: of two races that end as soon, the runaway
			// leader's is kept.
			if best == nil || best.target != p.runawayLeader(st, moves) || key.turns < bestKey.turns {
				best = plan
			}
		} else if leader := p.runawayLeader(st, moves); plan.target == leader && leader != "" && key.turns == bestKey.turns {
			best = plan
		}
	}
	return best
}

// focusFirst is the opponents in threat order with focus moved to the
// front.
func focusFirst(opps []*SeatEval, focus string) []*SeatEval {
	order := make([]*SeatEval, 0, len(opps))
	for _, o := range opps {
		if o.ID == focus {
			order = append([]*SeatEval{o}, order...)
			continue
		}
		order = append(order, o)
	}
	return order
}

// raceSwing is what a swing at def is made of: the creatures already
// committed to it, part of every swing, and the ones still able to
// join, in the order the race tries them.
func raceSwing(st *state, moves []legal.Move, def *SeatEval) (committed, joinable []*protocol.CardView) {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		// #8521 (team_race.go): and the bot's team's attackers at def's
		// team, under Config.TeamRace.
		if st.raceCommitted(c, def.ID) {
			committed = append(committed, c)
		}
	}
	// Still able to join, read off the move list so every restriction
	// and every unpayable attack tax the enumerator applied is honoured.
	seen := map[string]bool{}
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		if ap.Target != def.ID || seen[ap.Attacker] {
			continue
		}
		seen[ap.Attacker] = true
		if c := st.bf[ap.Attacker]; c != nil {
			joinable = append(joinable, c)
		}
	}
	if st.raceNeedsPower {
		joinable = poweredJoiners(st, committed, joinable)
	}
	evasiveFirst(st, def, joinable)
	return committed, joinable
}

// evasiveFirst sorts would-be attackers in the order the race tries
// them: fewest possible blockers first, then biggest. Stable, so board
// order breaks ties and the plan never depends on a sort's whim.
func evasiveFirst(st *state, def *SeatEval, joinable []*protocol.CardView) {
	blockers := defenderBlockers(st, def.ID)
	answers := make(map[string]int, len(joinable))
	for _, a := range joinable {
		for _, b := range blockers {
			if couldBlock(st, def.ID, a, b) {
				answers[a.InstanceID]++
			}
		}
	}
	sort.SliceStable(joinable, func(i, j int) bool {
		ai, aj := answers[joinable[i].InstanceID], answers[joinable[j].InstanceID]
		if ai != aj {
			return ai < aj
		}
		return combatPower(joinable[i]) > combatPower(joinable[j])
	})
}

// raceWith tries the prefixes of the evasion-sorted attack order
// against one defender and returns the one it sends. budget, when not
// nil, is the attrition search's (attrition.go): every swing tried
// spends one, an empty budget finds nothing, and the search only asks
// whether some swing races, so the first that does is the answer.
//
// Otherwise it is the first prefix that races, unless
// Config.RaceEndsSoonest is on (#2400): then every prefix is tried and
// the one sent is the one whose kill comes soonest (swingKey).
func (p *Policy) raceWith(st *state, def *SeatEval, committed, joinable []*protocol.CardView, budget *int) *racePlan {
	blockers := defenderBlockers(st, def.ID)
	// #9457 (seen_attack.go): and a flash creature seen in def's hand.
	if p.cfg.AttackReadsSeenFlash && !st.laterTurn {
		blockers = append(blockers, st.seenFlashBlockers(def.ID)...)
	}
	soonest := p.cfg.RaceEndsSoonest && budget == nil
	// The empty prefix is tried when something is already declared: a
	// swing that already races needs nobody else, and adding to it only
	// spends the reserve.
	first := 1
	if len(committed) > 0 {
		first = 0
	}
	var spare *bool
	// try is the plan for one swing: nil when it doesn't race.
	try := func(swing []*protocol.CardView) *racePlan {
		// #9967 (seen_attack.go): the race is read without the attackers
		// def's seen removal takes, and the whole swing is still sent.
		st, committed, full := st, committed, swing
		if p.cfg.AttackPlansReadSeenRemoval && !st.laterTurn {
			var left bool
			if st, committed, swing, left = st.raceWithoutSeenRemoval(def.ID, committed, swing); !left {
				return nil
			}
		}
		e, ok := p.raceIfAny(st, def, swing, blockers)
		if !ok {
			return nil
		}
		// #10112: the other opponents swing again after the kill
		// (race_second_crack.go).
		if p.raceSecondCrackFails(st, def, swing, e) {
			return nil
		}
		// #7413: a free kill that buys a next-turn kill one removal
		// can't stop is not refused while the reserve is spare
		// (race_spare_reserve.go); the free kills still rank it.
		if p.cfg.RaceRefusesFreeKills && e.now < def.Life && p.givesFreeKill(st, def, committed, swing, blockers, e) &&
			!(soonest && p.spareSure(st, def, committed, swing, e, &spare)) {
			return nil
		}
		plan := &racePlan{
			target: def.ID, swing: full,
			now: e.now, next: e.next, crack: e.crack,
			life: def.Life, myLife: st.myEval.Life,
			sturdy: st.sturdyRace(def, e),
		}
		if !soonest {
			return plan
		}
		turns := 2
		if e.now >= def.Life {
			turns = 1
		}
		plan.key = swingKey{turns: turns, sure: e.sure()}
		if p.cfg.RaceSparesFreeKills {
			plan.key.lost = p.freeLosses(st, def, swing, blockers)
		}
		// #7413: a next-turn kill one removal can't stop, while the
		// reserve is spare (race_spare_reserve.go).
		if turns == 2 && p.spareReserveOnce(st, &spare) && (st.fragileNext(def, e) || p.swingPunished(st, committed, swing)) {
			plan.key.fragile = 1
		}
		return plan
	}
	var best *racePlan
	for k := first; k <= len(joinable); k++ {
		if budget != nil {
			if *budget <= 0 {
				return nil
			}
			*budget--
		}
		swing := make([]*protocol.CardView, 0, len(committed)+k)
		swing = append(swing, committed...)
		swing = append(swing, joinable[:k]...)
		plan := try(swing)
		if plan == nil {
			continue
		}
		if !soonest {
			return plan
		}
		if best == nil || plan.key.beats(best.key) {
			best = plan
		}
	}
	if !soonest {
		return nil
	}
	// #8744: a mana creature the race doesn't need stays home
	// (race_tapper_home.go).
	best = p.raceSparesTappers(st, def, committed, blockers, best, try)
	// #9019: nor does an attacker a free block eats (race_freebie_home.go).
	return p.raceSparesFreebies(st, def, committed, blockers, best, try)
}

// swingKey is how Config.RaceEndsSoonest ranks the swings that qualify
// (#2400). Sending the smallest swing that qualifies made a more
// accurate count of the defender's free blocks slow the games down: a
// count that let a smaller swing qualify sent the smaller swing, and
// it was the bigger one that ended the game. So the race and the
// attrition horizon rank what qualifies by how soon it ends the game:
//
//  1. turns: the fewest turns to the kill the model sees — the
//     attrition line's exchanges before its race, or for a race, one
//     when the swing kills now and two otherwise;
//  2. sure: the most damage the defender cannot avoid this turn, the
//     least of what it takes blocking to survive and what gets past
//     its free blocks.
//
// A tie keeps the earlier, smaller swing, so the reserve the
// crack-back check counted on is spent only when it buys something.
// Creatures traded are not a tie-break: in the full seed-1409 Wurm
// mirror, preferring the exchange that killed more sent both Wurms
// into theirs and an Ogre, and the edge left was an Ogre the defender's
// commander could trade away for free.
//
// With Config.RaceSparesFreeKills (#6597) a third key sits between the
// two: lost, the attackers the swing hands the defender as free kills
// (freeLosses). Of two swings that end the game as soon, the one that
// gives away fewer creatures is sent, whatever more damage the other
// deals now. Ranking by sure alone made the race spend its spare
// creatures to make NOW bigger: eight 1/1 Soldiers went along with a
// Sphinx and Y'shtola at a seat on 14 behind three 2/2s, and three of
// them died for nothing, when the Sphinx and Y'shtola raced on their
// own (6 now + 8 next). Next turn's kill is the same either way.
//
// With Config.RaceSpendsSpareReserve (#7413) one more key sits between
// turns and lost: fragile, 1 when a two-turn kill rests on a single
// attacker of mine (fragileNext), counted only while no crack-back
// could kill the bot with nothing home (spareReserve). Of two swings
// that end the game as soon, the one whose next-turn kill survives the
// loss of any one attacker is sent.
type swingKey struct {
	turns, fragile, lost, sure int
}

// beats reports whether k ranks strictly ahead of o.
func (k swingKey) beats(o swingKey) bool {
	if k.turns != o.turns {
		return k.turns < o.turns
	}
	if k.fragile != o.fragile {
		return k.fragile < o.fragile
	}
	if k.lost != o.lost {
		return k.lost < o.lost
	}
	return k.sure > o.sure
}

// freeLosses is how many attackers of swing the defender can kill for
// free (#6597): the most of them it can block at once, each with an
// untapped creature that kills it and lives (soloExchange), counted as
// a matching so that one blocker eats one attacker. It asks what the
// defender can do, not what blockToSurvive guessed it would: the
// defender's own block decision takes every free kill it is offered,
// and the guess often traded a 3/1 for the creature a 2/4 then ate.
func (p *Policy) freeLosses(st *state, def *SeatEval, swing, blockers []*protocol.CardView) int {
	_, by := matchBlocks(st.menaceBlocks, swing, blockers, func(a, b *protocol.CardView) bool {
		if !couldBlock(st, def.ID, a, b) {
			return false
		}
		bk, ak := st.soloExchange(a, b, p.cfg.AttackStrikeOrder)
		return bk && !ak
	})
	n := 0
	for _, bi := range by {
		if bi >= 0 {
			n++
		}
	}
	return n
}

// givesFreeKill reports whether a swing that does not kill now sends an
// attacker of mine, beyond those already committed, into a block that
// kills it while every creature blocking it lives, and that buys
// nothing: the swing without it connects for as much now (#6569). That
// attacker deals nothing and is lost, and NEXT already counts it dead,
// so a race that still qualifies qualified without it: a 4/4 Zombie went
// into an untapped 4/6 Sphinx on "0 now + 46 next turn", the rest of its
// board being lethal next turn whatever the Zombie did. An attacker that
// draws the free block so that the rest connects is not refused: a Bear
// the defender's 3/3 eats is the price of the commander getting past it.
// A swing that kills now is the all-in, which may spend what it likes.
func (p *Policy) givesFreeKill(st *state, def *SeatEval, committed, swing, blockers []*protocol.CardView, e raceEval) bool {
	if e.d.sparesTraded && !st.noSpareTrades {
		// Nor is a trade for an ordinary attacker (race_trade_spare.go):
		// what was a free kill without it still is.
		other := st.withoutSpareTrades()
		if p.givesFreeKill(other, def, committed, swing, blockers, p.raceNumbers(other, def, swing, blockers)) {
			return true
		}
	}
	if e.d.turned {
		// #7544: a trade the defender could make is not what makes a free
		// kill dear; it may take the kill instead.
		plain := e
		plain.d, plain.mineDead = e.plainD, e.plainDead
		if p.givesFreeKill(st, def, committed, swing, blockers, plain) {
			return true
		}
	}
	if e.d.guessed {
		return false
	}
	sent := make(map[string]bool, len(committed))
	for _, c := range committed {
		sent[c.InstanceID] = true
	}
	for i, a := range swing {
		if sent[a.InstanceID] || !e.mineDead[a.InstanceID] {
			continue
		}
		free := true
		for _, b := range e.d.blockedBy[a.InstanceID] {
			if e.d.deadDef[b.InstanceID] {
				free = false
				break
			}
		}
		if !free {
			continue
		}
		rest := make([]*protocol.CardView, 0, len(swing)-1)
		rest = append(append(rest, swing[:i]...), swing[i+1:]...)
		now := 0
		if len(rest) > 0 {
			now = p.raceNumbers(st, def, rest, blockers).now
		}
		if now >= e.now {
			return true
		}
	}
	return false
}

// sure is the damage the swing connects for however the defender
// answers it: the least of blockToSurvive's, with and without its trades
// (#7544), and the free answer's.
func (e raceEval) sure() int { return min(e.d.through, e.free, e.plain) }

// raceEval is the race's estimate for one swing at one defender: its
// three numbers, the defender's blocks, and which of my attackers those
// blocks kill.
type raceEval struct {
	// now and next are the pair from whichever of the defender's two
	// answers leaves it more life after next turn (#2310); crack is the
	// larger of the two answers' crack-backs.
	now, next, crack int
	// d and mineDead are blockToSurvive's answer: its blocks, and every
	// attacker of mine it kills — blocked, and not surviving the blocks
	// (defence.survives). The attrition search plays them forward.
	d        defence
	mineDead map[string]bool
	// free is what the swing connects for past the defender's free
	// blocks (freeAnswer), and freeAns that whole answer, which the
	// attrition search can play forward instead of d (#2474).
	free    int
	freeAns answer
	// ans is the answer whose pair now and next are (#7413).
	ans answer
	// plain is what connects when the defender makes none of the blocks
	// that spend a creature for a better one (#7544, plainAnswer), and
	// plainD and plainDead are that answer's d and mineDead.
	plain     int
	plainD    defence
	plainDead map[string]bool
	// fogged marks the answer of a seen fog (#9457, fogRace): no damage
	// connects and nothing dies this turn.
	fogged bool
}

// answer is one way the defender can meet a swing, as the race counts
// it: the damage that connects, every attacker of mine it blocks and
// the ones it kills, the defender's creatures that die, and the dead
// commanders it casts again (recast). A recast commander is back to
// block my next attack, but it was cast on the defender's own turn and
// is too new to attack on it (CR 302.6), so it counts for NEXT and not
// for the crack-back.
type answer struct {
	through  int
	blocked  map[string]bool
	mineDead map[string]bool
	dead     map[string]bool
	recast   map[string]bool
	// gangs is, per attacker of mine the free answer kills, the blockers
	// it counts as killing it (#7544).
	gangs map[string][]*protocol.CardView
}

// raceNumbersNow is the three-number estimate for one swing at def, made
// afresh (raceNumbers, race_memo.go, remembers it).
//
// The defender has two cheap answers, and the race has to win against
// both (#2310). blockToSurvive's takes whatever damage it survives, and
// blocks only to live or to kill for free. The free answer (freeAnswer)
// takes as little as it can without losing anything for good: it
// blocks with every creature whose block costs it nothing (freeBlock),
// a blocker that lives, or its commander. Without the second answer
// the full seed-1409 Wurm mirror looped for a dozen turns: a lone 3/3
// commander raced for "3 now + 4 next", the defender blocked it with
// its own commander, both were cast again, and the same race came
// round. Against the free answer that swing is 0 now and 2 next, which
// is no race.
//
// So NOW and NEXT are the pair from whichever answer leaves the
// defender more life after next turn — under the free answer an
// attacker of mine a free block kills is dead for NEXT, and the
// commander is back to block — and CRACK-BACK is the larger of the
// two: the free answer loses nothing that can attack, so whatever
// blockToSurvive's chumps took out of the crack-back is back in it.
// The free answer is only an answer when the defender survives it; if
// it still dies to the swing it has to block the first way.
func (p *Policy) raceNumbersNow(st *state, def *SeatEval, swing, blockers []*protocol.CardView) raceEval {
	e := p.raceFirst(st, def, swing, blockers)
	p.raceRest(st, def, swing, blockers, &e)
	return e
}

// raceFirst is raceNumbersNow against blockToSurvive's answer alone, the
// first of the defender's, and without its crack-back.
func (p *Policy) raceFirst(st *state, def *SeatEval, swing, blockers []*protocol.CardView) raceEval {
	// #9457 (seen_fog.go): a seen fog takes this turn's damage away.
	if p.cfg.RaceReadsSeenFog && !st.laterTurn && st.seenFog(def.ID) {
		return st.fogRace(def, swing)
	}
	d := p.blockToSurvive(st, def, swing, blockers)
	took := p.answerOf(st, def, swing, d)
	e := raceEval{now: took.through, d: d, mineDead: took.mineDead, ans: took}
	e.next = st.raceNext(def, swing, took)
	e.plain = d.through
	return e
}

// raceRest has raceFirst's e count that answer's crack-back and the
// defender's other answers. Each only lowers now + next and raises crack, so
// a swing that is no race before it is none after it (raceFails).
func (p *Policy) raceRest(st *state, def *SeatEval, swing, blockers []*protocol.CardView, e *raceEval) {
	d := e.d
	e.crack = st.raceCrack(def, swing, e.ans)
	if e.fogged {
		// #9457: the fog is the defender's answer, and it costs nothing
		// on the board, so no other answer can leave it better off.
		e.free, e.freeAns = 0, e.ans
		return
	}
	if d.turned {
		// #7544: the defender may also decline the trade and keep the
		// blocker for my next attack, so the race has to beat that answer
		// too.
		p.plainAnswer(st, def, swing, blockers, e)
	}
	if p.cfg.RaceDefenderTradesSpares && (d.sparesTraded || d.ganged) {
		p.otherAnswers(st, def, swing, blockers, d, e)
	}

	free := st.freeAnswer(def.ID, swing, blockers, p.freeRules())
	e.free, e.freeAns = free.through, free
	if free.through < def.Life {
		next, crack := st.raceAfter(def, swing, free)
		if free.through+next < e.now+e.next {
			e.now, e.next, e.ans = free.through, next, free
		}
		e.crack = max(e.crack, crack)
	}
}

// raceFails reports whether e is no race: its two turns do not kill, or its
// crack-back kills the bot.
func (e *raceEval) raceFails(st *state, def *SeatEval) bool {
	return e.now+e.next < def.Life || e.crack >= st.myEval.Life
}

// answerOf is defence d as an answer.
func (p *Policy) answerOf(st *state, def *SeatEval, swing []*protocol.CardView, d defence) answer {
	took := answer{through: d.through, blocked: d.blockedMine, mineDead: map[string]bool{}, dead: d.deadDef}
	if p.cfg.RecastChumpForNext {
		took.dead, took.recast = recastCommanders(st, d.deadDef)
	}
	for _, a := range swing {
		// Counted dead unless no block the defender could make
		// kills it (#1527): a Wurm chumped by the last Bear
		// tramples over again next turn.
		if d.blockedMine[a.InstanceID] && !d.survives(st, def.ID, a) {
			took.mineDead[a.InstanceID] = true
		}
	}
	return took
}

// raceAfter is NEXT and CRACK-BACK after the defender meets swing with
// ans.
func (st *state) raceAfter(def *SeatEval, swing []*protocol.CardView, ans answer) (next, crack int) {
	return st.raceNext(def, swing, ans), st.raceCrack(def, swing, ans)
}

// raceStays is my creatures after swing meets ans: home, untapped on the
// turn in between, and second, able to attack on the one after.
func (st *state) raceStays(swing []*protocol.CardView, ans answer) (home, second []*protocol.CardView) {
	inSwing := make(map[string]bool, len(swing))
	for _, c := range swing {
		inSwing[c.InstanceID] = true
	}
	// Home: what I will have untapped on the turn in between. A swing
	// attacker stays untapped only with vigilance, and only if nothing
	// blocked it. A blocked attacker is never home, even one that lives
	// (#1527): the crack-back check stays exactly as pessimistic as it
	// was, and only NEXT hears about the survivors.
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		// #8521 (team_race.go): the teammate's too, under Config.TeamRace.
		if !st.ourSide(c) || !isCreature(c) || st.borrowed[c.InstanceID] {
			// #7640: a borrowed creature is gone by then (home_worth.go).
			continue
		}
		later := st.laterSwing(c)
		if ans.blocked[c.InstanceID] {
			if !ans.mineDead[c.InstanceID] && later {
				second = append(second, c)
			}
			continue
		}
		if c.AttackingTarget != "" && !inSwing[c.InstanceID] {
			continue // attacking somebody else, and may die doing it
		}
		if inSwing[c.InstanceID] {
			if hasKeyword(c, "vigilance") && !c.Tapped {
				home = append(home, c)
			}
		} else if !c.Tapped && !st.leavesHome(c) {
			home = append(home, c)
		}
		if !hasKeyword(c, "defender") && later {
			second = append(second, c)
		}
	}

	return home, second
}

// raceCrack is raceAfter's CRACK-BACK: every opponent swings everything at
// me — except a defender this swing already killed, and the defender's
// creatures that died, a recast commander among them.
func (st *state) raceCrack(def *SeatEval, swing []*protocol.CardView, ans answer) (crack int) {
	home, _ := st.raceStays(swing, ans)
	for _, o := range st.opps {
		// #8521 (team_race.go): a kill takes def's teammate out too.
		if st.fallsWith(o.ID, def.ID) && ans.through >= def.Life {
			continue
		}
		var theirs []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != o.ID || !isCreature(c) || hasKeyword(c, "defender") || st.goadedAway(c) {
				continue
			}
			if st.fallsWith(o.ID, def.ID) && (ans.dead[c.InstanceID] || ans.recast[c.InstanceID]) {
				continue
			}
			theirs = append(theirs, c)
		}
		if st.fallsWith(o.ID, def.ID) {
			theirs = st.grownTeam(o.ID, theirs, ans.dead, ans.recast)
			crack += st.attackTriggerCrack(theirs, ans.dead)                 // #10156
			theirs = st.withAttackTokens(o.ID, theirs, ans.dead, ans.recast) // #10363
		} else {
			theirs = st.grownTeam(o.ID, theirs)
			crack += st.attackTriggerCrack(theirs)     // #10156
			theirs = st.withAttackTokens(o.ID, theirs) // #10363
		}
		crack += raceCrackPower(st, theirs, home) // #10114
		if st.myEval == nil || crack >= st.myEval.Life {
			continue // already lethal: neither read below adds to it (#7962)
		}
		if st.crackCmdr && st.cmdrCrackLethal(theirs, home) {
			// #7055: a commander's lethal hit is a lethal crack-back.
			crack = st.myEval.Life
		} else if st.swingOpensAnswer(o.ID, theirs, home) {
			// #6791: their board answers the one blocker left.
			crack = st.myEval.Life
		}
	}

	return crack
}

// raceNext is raceAfter's NEXT: my survivors into everything the defender
// kept, a recast commander included.
func (st *state) raceNext(def *SeatEval, swing []*protocol.CardView, ans answer) int {
	if ans.through >= def.Life {
		return 0
	}
	_, second := st.raceStays(swing, ans)
	var kept []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		// #8521 (team_race.go): the defending team blocks together.
		if st.theirSide(c, def.ID) && isCreature(c) && !ans.dead[c.InstanceID] {
			kept = append(kept, c)
		}
	}
	return unblockedPower(st, def.ID, second, kept)
}

// freeBlock reports whether blocking a with b costs the defender
// nothing it keeps (#2310): b lives through it, or b is its commander.
// CR 903.9a lets a dying commander go back to the command zone; the
// defender casts it again on its own turn, and it is back in time to
// block my next attack. It is the attrition horizon's definition of a
// free block (#1548), now the race's too.
//
// With freeRules.tax (Config.FreeCommanderNeedsTax, #2400) a commander
// is free only while the defender can pay the tax (CR 903.8) to cast it
// again (canRecast). Without it the commander always comes back, which
// errs toward not racing, the race's usual direction. Under #2310's
// objective, asking made the heuristic gate's games longer: a
// commander the tax had priced out let a smaller swing qualify, and
// the race and the attrition horizon sent the smallest swing that did.
func freeBlock(st *state, defender string, a, b *protocol.CardView, rules freeRules) bool {
	if !couldBlock(st, defender, a, b) {
		return false
	}
	if b.IsCommander && (!rules.tax || st.canRecast(defender, b)) {
		return true
	}
	return !blockerDies(a, b)
}

// freeRules is how the free answer counts (#2400): tax is
// Config.FreeCommanderNeedsTax, trample Config.FreeTrampleOverflow.
type freeRules struct {
	tax, trample bool
}

func (p *Policy) freeRules() freeRules {
	return freeRules{tax: p.cfg.FreeCommanderNeedsTax, trample: p.cfg.FreeTrampleOverflow}
}

// canRecast reports whether seat's mana sources, tapped or not, make
// enough mana to cast its commander c again from the command zone: c's
// mana value plus {2} for each earlier cast from there (CR 903.8). The
// commander's own mana ability is not counted, since it is the card
// that died.
func (st *state) canRecast(seat string, c *protocol.CardView) bool {
	return st.paysCommander(seat, c, false)
}

// paysCommander is canRecast, counting only the untapped sources when
// untapped is set.
func (st *state) paysCommander(seat string, c *protocol.CardView, untapped bool) bool {
	casts := 0
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == seat {
			casts = st.view.Seats[i].CommanderCasts[c.InstanceID]
		}
	}
	mana := 0
	for i := range st.view.Battlefield.Cards {
		s := &st.view.Battlefield.Cards[i]
		if s.Controller == seat && s.InstanceID != c.InstanceID && !(untapped && s.Tapped) {
			mana += repeatableMana(s)
		}
	}
	return mana >= manaValue(c.ManaCost, 0)+2*casts
}

// recastCommanders splits the defender's creatures that die blocking
// into those that stay dead and its commanders, which CR 903.9a sends
// to the command zone to be cast again before my next attack
// (Config.RecastChumpForNext, #2400). A commander with haste is in
// neither: it is back, and can attack on the turn in between.
func recastCommanders(st *state, deadDef map[string]bool) (dead, recast map[string]bool) {
	dead, recast = map[string]bool{}, map[string]bool{}
	for id := range deadDef {
		c := st.bf[id]
		switch {
		case c == nil || !c.IsCommander:
			dead[id] = true
		case !hasKeyword(c, "haste"):
			recast[id] = true
		}
	}
	return dead, recast
}

// freeAnswer is the defender's free answer to a swing (#2310): block
// with every creature whose block is free (freeBlock), and take the
// rest. Its damage is unblockedPower's matching over the free blocks
// alone, and a blocked attacker counts as held in full, trample or
// not, which only ever lowers it — so it too errs toward not racing.
// With rules.trample (Config.FreeTrampleOverflow, #2400) a trampler
// the free blocks stop puts over what they do not absorb, counted as
// unblockedPower counts it: the larger of the matching and
// trampleBound over the free blocks, both lower bounds.
// An attacker of mine it blocks dies when the blocker, joined by every
// free blocker the matching left spare, kills it — the gang
// blockToSurvive's answer assumes too (defence.survives). Nothing of
// the defender's dies for good: a blocker that lives lives, and a
// commander that dies is cast again.
func (st *state) freeAnswer(defender string, swing, blockers []*protocol.CardView, rules freeRules) answer {
	free := func(a, b *protocol.CardView) bool { return freeBlock(st, defender, a, b, rules) }
	through, stoppedBy := matchBlocks(st.menaceBlocks, swing, blockers, free)
	if rules.trample {
		for _, a := range swing {
			if hasKeyword(a, "trample") && combatPower(a) > 0 {
				through = max(through, trampleBoundBy(swing, blockers, free))
				break
			}
		}
	}
	ans := answer{through: through, blocked: map[string]bool{}, mineDead: map[string]bool{}, recast: map[string]bool{}, gangs: map[string][]*protocol.CardView{}}
	used := make([]bool, len(blockers))
	for _, bi := range stoppedBy {
		if bi >= 0 {
			used[bi] = true
		}
	}
	for ai, bi := range stoppedBy {
		if bi < 0 {
			continue
		}
		a, b := swing[ai], blockers[bi]
		ans.blocked[a.InstanceID] = true
		if blockerDies(a, b) && !hasKeyword(b, "haste") {
			// Cast again on the defender's turn, it cannot attack on
			// it — unless it has haste (CR 702.10).
			ans.recast[b.InstanceID] = true
		}
		gang := []*protocol.CardView{b}
		for si, s := range blockers {
			if !used[si] && free(a, s) {
				gang = append(gang, s)
			}
		}
		if gangKills(a, gang) {
			ans.mineDead[a.InstanceID] = true
			ans.gangs[a.InstanceID] = gang
		}
	}
	return ans
}

// defence is blockToSurvive's answer to one swing.
type defence struct {
	// through is the damage that connects.
	through int
	// deadDef is the defender's creatures that die blocking.
	deadDef map[string]bool
	// blockedMine is every attacker of mine that was blocked at all.
	blockedMine map[string]bool
	// blockedBy is, per blocked attacker, the blockers the model put in
	// front of it; spare is every blocker the model left unassigned.
	blockedBy map[string][]*protocol.CardView
	spare     []*protocol.CardView
	// guessed marks the fallback answer, where the model did not find
	// the defender's blocks and assumed every attacker was blocked by
	// something it cannot name.
	guessed bool
	// turned marks an answer that spends a blocker for a better attacker
	// (#7544), which the defender may also decline.
	turned bool
	// sparesTraded marks one that trades a spare blocker for an ordinary
	// attacker (Config.RaceDefenderTradesSpares).
	sparesTraded bool
	// ganged marks one built round a gang (gangTheBest).
	ganged bool
}

// survives reports whether my blocked attacker a lives through the
// defender's blocks (#1527). A blocked attacker used to be counted dead
// whatever blocked it, so a Wurm chumped by a Bear was as gone as one
// traded with a Wurm, and a trampler's edge was cashed only when this
// turn's overflow alone closed the gap.
//
// It says yes only when the blockers the model put in front of it,
// joined by every blocker the model left spare that could block it
// too, do not kill it (gangKills). The defender gang-blocks to kill
// (#1548): decideBlock values a second Ogre on a chumped Wurm as the
// kill it is, so the model assumes the defender makes it. A spare that
// kills alone is the same question — a group with it in kills whenever
// it does — so "blocks to kill when it can" needs no separate swap.
//
// Each attacker is asked against the whole spare pool, as if nothing
// else needed those blockers, so two chumped Wurms can both be counted
// dead to the same spare Ogres. That only ever says "dead" about an
// attacker that lives, which costs a race and never a suicidal swing:
// survivors are counted into NEXT, never into crack-back.
//
// Where the model only guessed at the blocks, nothing survives.
func (d *defence) survives(st *state, defender string, a *protocol.CardView) bool {
	if d.guessed {
		return false
	}
	gang := append([]*protocol.CardView(nil), d.blockedBy[a.InstanceID]...)
	for _, b := range d.spare {
		if couldBlock(st, defender, a, b) {
			gang = append(gang, b)
		}
	}
	return !gangKills(a, gang)
}

// blockerDies reports whether blocker b, blocking a alone, is killed
// by a (#1549). It is kills with the first-strike timing kills does
// not read: a blocker that deals first-strike damage when a does not
// (CR 510.4, CR 702.7b) and kills a with that damage first takes none
// back, so it lives. A double striker's first-strike hit is one power
// (CR 702.4b), not two. If a also has first strike or double strike,
// both deal damage in the same step and b dies as kills says.
func blockerDies(a, b *protocol.CardView) bool {
	if !kills(a, b) {
		return false
	}
	return !(firstStrikes(b) && !firstStrikes(a) && firstStrikeKills(b, a))
}

// firstStrikeKills reports whether b's damage in the first combat
// damage step alone kills a: one power, not a double striker's two.
func firstStrikeKills(b, a *protocol.CardView) bool {
	dmg := limitedDamage(a, combatPower(b))
	if hasKeyword(a, "indestructible") || dmg <= 0 || protectedFrom(a, b) {
		return false
	}
	return hasKeyword(b, "deathtouch") || dmg >= effectiveToughness(a)
}

// combatDamage is all the damage creature c deals in one combat: its
// power, twice over with double strike.
func combatDamage(c *protocol.CardView) int {
	if hasKeyword(c, "double strike") {
		return 2 * combatPower(c)
	}
	return combatPower(c)
}

// blockToSurvive is the defender's answer to a swing: first every
// block it survives (those cost it nothing), and only if the damage
// still getting through would kill it, the cheapest blocks it does not
// survive, biggest attacker first, until it would live. It returns the
// damage that connects, the defender's creatures that die blocking,
// every attacker of mine that was blocked at all and who blocked it,
// and the blockers it left spare. A blocked trampler connects for what
// its blockers do not absorb (#1504), so a chump in front of one saves
// only the chump's toughness. Last, it gang-blocks to kill (#1548):
// spare blockers join a block that does not kill its attacker when
// that turns it into one cheaply enough (gangJoin), soaking up a
// trampler's overflow as they do. With Config.RaceDefenderTrades (#7544)
// it then trades a cheaper spare blocker for a commander nothing blocks
// (tradeUp, race_trade.go). With Config.RaceFindsGangKill (#7545) the
// blocks are made round a gang that kills the attacker worth the most,
// when the defender is better off for it (gangTheBest, race_gang.go).
//
// It is an estimate of a player trying to lose as little as possible,
// and to kill what it can for free, not a proof: where the greedy
// second step cannot get the defender
// below lethal but unblockedPower — exact without trample, a lower
// bound with it — says it might live, the answer falls back to the
// pessimistic one: the defender loses nothing and every attacker is
// blocked (guessed).
func (p *Policy) blockToSurvive(st *state, def *SeatEval, swing, blockers []*protocol.CardView) defence {
	d := p.blockWith(st, def, swing, blockers, -1, nil)
	if p.cfg.RaceFindsGangKill && !st.noTrades && !st.noGang {
		d = p.gangTheBest(st, def, swing, blockers, d)
	}
	return d
}

// blockWith is blockToSurvive with one block made before the others:
// the blockers at gang, by index, on attacker swing[first]. first is -1
// for none.
func (p *Policy) blockWith(st *state, def *SeatEval, swing, blockers []*protocol.CardView, first int, gang []int) defence {
	d := defence{
		deadDef:     map[string]bool{},
		blockedMine: map[string]bool{},
		blockedBy:   map[string][]*protocol.CardView{},
	}
	// #7413: with Config.RaceSpendsSpareReserve a menace attacker is
	// never stopped by one blocker (CR 702.111b): it is left out of the
	// one-to-one matching and blocked by a pair below (menacePair).
	pairs := p.cfg.RaceSpendsSpareReserve
	survives := func(a, b *protocol.CardView) bool {
		return couldBlock(st, def.ID, a, b) && !blockerDies(a, b) && !(pairs && hasKeyword(a, "menace"))
	}
	used := make([]bool, len(blockers))
	if first >= 0 {
		taken := map[string]bool{swing[first].InstanceID: true}
		for _, bi := range gang {
			taken[blockers[bi].InstanceID] = true
		}
		free := survives
		survives = func(a, b *protocol.CardView) bool {
			return !taken[a.InstanceID] && !taken[b.InstanceID] && free(a, b)
		}
	}
	_, blockerOf := matchBlocks(st.menaceBlocks, swing, blockers, survives)
	block := func(a *protocol.CardView, bi int) {
		used[bi] = true
		d.blockedMine[a.InstanceID] = true
		d.blockedBy[a.InstanceID] = append(d.blockedBy[a.InstanceID], blockers[bi])
	}
	done := func() defence {
		for bi, b := range blockers {
			if !used[bi] {
				d.spare = append(d.spare, b)
			}
		}
		return d
	}
	// left is what each attacker still connects for under the blocks
	// chosen so far. A blocked attacker connects for nothing — unless
	// it tramples (#1504), when it connects for whatever its blockers
	// do not absorb. A block the blocker survives usually absorbs all
	// of a trampler, but not when it survives by being indestructible
	// or protected: those take lethal assignment like anything else,
	// and the rest goes over.
	left := make([]int, len(swing))
	for ai, a := range swing {
		left[ai] = combatPower(a)
		if bi := blockerOf[ai]; bi >= 0 {
			block(a, bi)
			left[ai] = overflowPast(a, blockers[bi], left[ai])
		}
		if ai == first {
			for _, bi := range gang {
				block(a, bi)
			}
			for _, b := range orderedKills(a, d.blockedBy[a.InstanceID]) {
				d.deadDef[b.InstanceID] = true
			}
			left[ai] = connects(a, d.blockedBy[a.InstanceID])
		}
		d.through += left[ai]
	}
	order := byPower(swing)
	// The defender gang-blocks to kill (#1548). The minimal-losses
	// blocks stop the moment the defender would live, but a block that
	// does not kill its attacker can often be made one by adding spare
	// blockers to it for next to nothing — a second Ogre on a chumped
	// Wurm costs nothing, since the Wurm's 7 kills one Ogre either way.
	// decideBlock makes that block, so the model does too: biggest
	// attacker first, the cheapest join that kills it, whenever the
	// kill is worth what the join costs (gangJoin). The joiners also
	// soak up a trampler's overflow, so NOW falls by what they absorb.
	//
	// The defender's dead are recounted the way this bot's damage is
	// assigned: down the blockers in the order they were declared,
	// lethal to each while it lasts (orderedKills) — the chump first,
	// then the joiners. A second Ogre on a chumped Wurm leaves the
	// first Ogre dead and the second alive.
	gangUp := func() {
		for _, ai := range order {
			a := swing[ai]
			if !d.blockedMine[a.InstanceID] {
				continue
			}
			var cands []*protocol.CardView
			var at []int
			for bi, b := range blockers {
				if !used[bi] && couldBlock(st, def.ID, a, b) {
					cands = append(cands, b)
					at = append(at, bi)
				}
			}
			join, ok := st.gangJoin(a, d.blockedBy[a.InstanceID], cands)
			if !ok {
				continue
			}
			for _, j := range join {
				block(a, at[j])
			}
			gang := d.blockedBy[a.InstanceID]
			for _, b := range gang {
				delete(d.deadDef, b.InstanceID)
			}
			for _, b := range orderedKills(a, gang) {
				d.deadDef[b.InstanceID] = true
			}
			over := connects(a, gang)
			d.through -= left[ai] - over
			left[ai] = over
		}
	}
	// #7544: with Config.RaceDefenderTrades a commander of the bot's still
	// unblocked is traded for a cheaper spare blocker that kills it alone
	// (tradeUp, race_trade.go), and with Config.RaceDefenderTradesSpares
	// any other attacker is, as decideBlock would (spareTrade,
	// race_trade_spare.go).
	trade := func() {
		if st.noTrades {
			return
		}
		take := func(ai, bi int) {
			a := swing[ai]
			block(a, bi)
			d.turned = true
			for _, b := range orderedKills(a, d.blockedBy[a.InstanceID]) {
				d.deadDef[b.InstanceID] = true
			}
			over := connects(a, d.blockedBy[a.InstanceID])
			d.through -= left[ai] - over
			left[ai] = over
		}
		worth := st.byWorth(swing)
		if p.cfg.RaceDefenderTrades {
			for _, ai := range worth {
				a := swing[ai]
				if !a.IsCommander || a.Owner != st.me || d.blockedMine[a.InstanceID] {
					continue
				}
				if bi := p.tradeUp(st, def, a, blockers, used); bi >= 0 {
					take(ai, bi)
				}
			}
		}
		if !p.cfg.RaceDefenderTradesSpares || st.noSpareTrades {
			return
		}
		for _, ai := range worth {
			a := swing[ai]
			if (a.IsCommander && a.Owner == st.me) || d.blockedMine[a.InstanceID] {
				continue
			}
			if bi := p.spareTrade(st, def, a, blockers, used, d.through, left[ai]); bi >= 0 {
				take(ai, bi)
				d.sparesTraded = true
			}
		}
	}
	if d.through < def.Life {
		gangUp()
		trade()
		return done()
	}
	// Chump or trade until the defender would live: each time the one
	// block that saves the most, biggest attacker first on a tie, with
	// the least the defender can spare. An attacker without trample
	// takes one blocker and stops; a trampler can take a second and a
	// third while its overflow is still what kills.
	for d.through >= def.Life {
		bestA, bestB, bestSave := -1, -1, 0
		for _, ai := range order {
			if left[ai] <= 0 {
				continue
			}
			a := swing[ai]
			for bi, b := range blockers {
				if used[bi] || !couldBlock(st, def.ID, a, b) {
					continue
				}
				if pairs && hasKeyword(a, "menace") && !d.blockedMine[a.InstanceID] && menacePair(st, def.ID, a, bi, blockers, used) < 0 {
					continue
				}
				save := left[ai] - overflowPast(a, b, left[ai])
				switch {
				case save > bestSave:
				case save == bestSave && ai == bestA && cheaperBlocker(st, b, blockers[bestB]):
				default:
					continue
				}
				bestA, bestB, bestSave = ai, bi, save
			}
		}
		if bestA < 0 {
			break
		}
		a, b := swing[bestA], blockers[bestB]
		if pairs && hasKeyword(a, "menace") && !d.blockedMine[a.InstanceID] {
			// The pair: b and the cheapest blocker that can join it, both
			// dying as this bot assigns the menace attacker's damage.
			mate := menacePair(st, def.ID, a, bestB, blockers, used)
			block(a, bestB)
			block(a, mate)
			pair := d.blockedBy[a.InstanceID]
			for _, k := range orderedKills(a, pair) {
				d.deadDef[k.InstanceID] = true
			}
			over := connects(a, pair)
			d.through -= left[bestA] - over
			left[bestA] = over
			continue
		}
		block(a, bestB)
		// The blocker dies only when it is assigned lethal damage: all
		// of a non-trampler's power, or its share of a trampler's —
		// and not when it strikes first at a trampler, since that
		// block is counted as killing the trampler before it deals any.
		dies := blockerDies(a, b)
		if hasKeyword(a, "trample") {
			need := effectiveToughness(b)
			if hasKeyword(a, "deathtouch") {
				need = 1
			}
			dies = dies && bestSave >= need && !(firstStrikes(b) && !firstStrikes(a))
		}
		if dies {
			d.deadDef[b.InstanceID] = true
		}
		left[bestA] -= bestSave
		d.through -= bestSave
	}
	if d.through >= def.Life {
		best := unblockedPower(st, def.ID, swing, blockers)
		if best < def.Life {
			// The greedy missed a way to live that the defender may
			// have: assume it finds one and loses nothing doing so.
			g := defence{through: best, deadDef: map[string]bool{}, blockedMine: map[string]bool{}, guessed: true}
			for _, a := range swing {
				g.blockedMine[a.InstanceID] = true
			}
			return g
		}
	}
	gangUp()
	trade()
	return done()
}

// cheaperBlocker is the defender's tie-break between two blocks that
// save the same damage: the smaller body, then the one it values less.
func cheaperBlocker(st *state, b, than *protocol.CardView) bool {
	if b.Power != than.Power {
		return b.Power < than.Power
	}
	return st.w.CombatValue(b) < st.w.CombatValue(than)
}

// crackBackPower is unblockedPower from the other side of the table,
// made pessimistic where unblockedPower is optimistic: it is the
// answer to "can this kill me?", so every simplification has to err
// toward yes. A trampler is held only by a blocker that absorbs all of
// its power (and a deathtouch trampler by nothing — CR 702.19c lets it
// assign one point per blocker), and menace counts as unblockable
// rather than as needing two blockers.
func crackBackPower(st *state, attackers, blockers []*protocol.CardView) int {
	through, _ := matchBlocks(st.menaceBlocks, attackers, blockers, func(a, b *protocol.CardView) bool {
		return crackBackBlocks(st, a, b)
	})
	return through
}

// crackBackBlocks is crackBackPower's edge test: whether b holds a in the
// crack-back. A menace attacker is held by nothing, so the menace rule in
// matchBlocks never moves an answer here (crack_grid.go relies on it).
func crackBackBlocks(st *state, a, b *protocol.CardView) bool {
	if !couldBlock(st, st.me, a, b) || hasKeyword(a, "menace") {
		return false
	}
	if hasKeyword(a, "trample") {
		return !hasKeyword(a, "deathtouch") && effectiveToughness(b) >= combatPower(a)
	}
	return true
}

// raceAttack declares the next attacker of a committed race, or reports
// that every attacker in it has been declared — in which case the bot
// is done attacking: the creatures outside the swing are the reserve
// the crack-back check counted on.
//
// ADR 0130 §9: an attacker whose exert is free (exertFree) and gains
// something is declared with its exert twin. A race counts on its
// attackers next turn, so an exert that would keep one tapped is never
// taken here.
func (p *Policy) raceAttack(st *state, moves []legal.Move, plan *racePlan) (aiseat.Decision, bool) {
	want := make(map[string]int, len(plan.swing))
	for i, c := range plan.swing {
		want[c.InstanceID] = i
	}
	best, bestRank := -1, 0
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		rank, ok := want[ap.Attacker]
		if !ok || ap.Target != plan.target {
			continue
		}
		if best < 0 || rank < bestRank {
			best, bestRank = i, rank
		}
	}
	if best < 0 {
		// #8017: a leftover attacker that certainly kills a
		// planeswalker, while the reserve is spare (race_walker_extra.go).
		if d, ok := p.raceWalkerExtra(st, moves); ok {
			return d, true
		}
		// #3615 judged40: an attacker outside the swing that is no
		// reserve and that nothing blocks (race_free_extra.go).
		if d, ok := p.raceFreeExtra(st, moves, plan); ok {
			return d, true
		}
		// judged47: an attacker that forces a block it survives at the
		// race's seat (race_forcing_extra.go).
		if d, ok := p.raceForcingExtra(st, moves, plan); ok {
			return d, true
		}
		// #7638: an attacker whose attack trigger pumps the team
		// (attack_own_pump.go).
		if d, ok := p.racePumpExtra(st, moves, plan); ok {
			return d, true
		}
		// #8698: an attacker whose own attack trigger pays for whatever
		// blocks it (race_trigger_extra.go).
		return p.raceTriggerExtra(st, moves, plan)
	}
	reason := plan.reason
	if reason == "" {
		reason = fmt.Sprintf("attack: two-turn race — %d now + %d next turn ≥ their %d life; crack-back %d < my %d",
			plan.now, plan.next, plan.life, plan.crack, plan.myLife)
	}
	if p.cfg.PriceExert {
		ap := decode[attackParams](moves[best].Params)
		if twin := exertTwin(moves, ap); twin >= 0 {
			if atk := st.bf[ap.Attacker]; atk != nil && st.exertFree(atk) {
				rows := st.exertRows(atk)
				if gain := p.exertGain(st, atk, rows, plan.target); gain > 0 || pumps(rows) {
					return aiseat.Decision{Index: twin, Reason: reason + " (exerted: free)"}, true
				}
			}
		}
	}
	return aiseat.Decision{Index: best, Reason: reason}, true
}
