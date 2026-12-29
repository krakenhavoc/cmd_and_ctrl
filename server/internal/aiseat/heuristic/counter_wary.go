package heuristic

import (
	"fmt"
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary.go is #7978's Config.WaryOfOpenCounters (ADR 0246): the
// bot plays around an opponent's open counter mana with its key spells.
//
// In the bot74 counterspell audit (32 four-seat games, seeds 7400100–
// 7400407) a commander cast was countered 19 times: Lord Windgrace three
// times in seed 7400407, each time into a blue seat with every land
// untapped and five or six cards in hand, the second and third casts
// after that seat had already shown a counter. Nothing in the policy read
// the three things it can see: a seat's untapped blue sources, its hand
// and the counters it has cast this game.
//
// counterChance is, per opponent, the chance it holds a counter it can
// cast now:
//
//   - zero for a seat with no card in hand or no mana open; for a seat
//     that may be blue, with no untapped source of blue; and for a seat
//     whose commanders are all visible and none is blue, unless it has
//     countered a spell this game (Mana Tithe, Pyroblast);
//   - otherwise the chance one of its hand's cards is a counter, each
//     card one with share counterCardShare, raised by counterSeenShare
//     for each counter the seat has cast this game (to three), and
//     counterOneManaShare of that with one mana open: Spell Pierce and
//     Swan Song cost one, Counterspell and Arcane Denial two.
//
// counterRisk combines the opponents' chances: the chance at least one of
// them counters. A seat's counters this game are read from the public
// log's counter entries and kept per game (Policy.counterSeen), since the
// log holds only the last PublicLogMax entries.
//
// The risk then bears on one decision: in the bot's own main phase, with
// the stack empty, a cast of a key spell (its commander from the command
// zone, or a spell of counterKeyMana mana or more priced at counterKeyValue
// or more) with the risk at counterWaryRisk or above:
//
//   - waits for another cast that clears the bar first, the cheaper one
//     as bait, when the key spell is still payable after it, or when the
//     key spell would wait anyway;
//   - otherwise waits for a later turn, when the expected value of
//     casting now, (1−r)·v less r times the tax a countered commander adds
//     (CR 903.8), is below what the same cast is worth a turn later,
//     counterWaitShare·v, with half the risk expected to remain.
//
// A key spell waits on at most counterMaxWaits turns a game, and never
// with the bot at counterWaryLife or less. When no seat can plausibly
// counter (no blue open, no cards, none seen) the risk is zero and the
// policy is unchanged.

const (
	// counterCardShare is the chance one unseen card of a blue seat is a
	// counter it can cast before any is seen: a blue precon holds two to
	// eight in 99 cards, and some none.
	counterCardShare = 0.03
	// counterSeenShare is what each counter a seat has cast this game
	// adds to counterCardShare: it shows a deck built around them.
	counterSeenShare = 0.06
	// counterSeenMax caps the counters counted.
	counterSeenMax = 3
	// counterOneManaShare is the share of the chance with one mana open.
	counterOneManaShare = 0.5
	// counterWaryRisk is the risk at which a key spell plays around it.
	counterWaryRisk = 0.40
	// counterKeyMana and counterKeyValue mark a key spell from hand.
	counterKeyMana  = 4
	counterKeyValue = 4.0
	// counterWaitShare is a key spell's value cast a turn later, as a
	// share of its value now: the tempo a turn's wait costs.
	counterWaitShare = 0.75
	// counterWaitRiskShare is the share of the risk expected to remain on
	// the bot's next turn: a blue seat taps out on its own turn often.
	counterWaitRiskShare = 0.5
	// counterMaxWaits is the turns one key spell may wait a game.
	counterMaxWaits = 2
	// counterWaryLife is the bot's life at or below which nothing waits.
	counterWaryLife = 10
)

// counterMemo is what the policy has seen of the table's counters this
// game (Policy.counterSeen).
type counterMemo struct {
	game string
	// seq is the last log entry read.
	seq uint64
	// bySeat counts each seat's counters this game, by player id.
	bySeat map[string]int
	// waits counts, per key spell's name, the turns it waited, and
	// waitTurn the last turn counted.
	waits    map[string]int
	waitTurn map[string]int
}

// noteCounters reads the log's new counter entries into the policy's
// per-game memo. Called with p.mu held, on every decision.
func (p *Policy) noteCounters(st *state) {
	if !p.cfg.WaryOfOpenCounters || st.view == nil {
		return
	}
	game := st.view.ID + "/" + st.me
	m := p.counterSeen
	if m == nil || m.game != game {
		m = &counterMemo{game: game, bySeat: map[string]int{}, waits: map[string]int{}, waitTurn: map[string]int{}}
		p.counterSeen = m
	}
	for i := range st.view.Log {
		e := &st.view.Log[i]
		if e.Seq <= m.seq && m.seq != 0 {
			continue
		}
		if e.Seq > m.seq {
			m.seq = e.Seq
		}
		if e.Kind != protocol.LogCounter {
			continue
		}
		if id := st.counterLogSeat(e); id != "" {
			m.bySeat[id]++
		}
	}
}

// counterLogSeat is the player who cast the counter a log entry tells:
// the owner of the countering card where it now is, else the entry's seat.
func (st *state) counterLogSeat(e *protocol.LogEvent) string {
	if e.CardID != "" {
		for i := range st.view.Seats {
			s := &st.view.Seats[i]
			for j := range s.Graveyard.Cards {
				if s.Graveyard.Cards[j].InstanceID == e.CardID {
					return s.ID
				}
			}
		}
		if c := st.stack[e.CardID]; c != nil {
			return c.Controller
		}
	}
	for i := range st.view.Seats {
		if st.view.Seats[i].Seat == e.Seat {
			return st.view.Seats[i].ID
		}
	}
	return ""
}

// countersSeenBy is how many counters seat has cast this game.
func (p *Policy) countersSeenBy(seat string) int {
	if p.counterSeen == nil {
		return 0
	}
	return p.counterSeen.bySeat[seat]
}

// mayCastBlue reports whether seat's deck can hold blue cards.
func (st *state) mayCastBlue(seat string) bool { return st.mayCastColor(seat, "U") }

// mayCastColor reports whether seat's deck can hold cards of color: true
// unless its commanders are all visible and none of them has it. The
// wire carries no colour identity, so a commander's colours stand in.
func (st *state) mayCastColor(seat, color string) bool {
	found := false
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != seat {
			continue
		}
		for j := range s.Command.Cards {
			c := &s.Command.Cards[j]
			if !c.IsCommander {
				continue
			}
			found = true
			if hasColor(c, color) {
				return true
			}
		}
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !c.IsCommander || c.Owner != seat {
			continue
		}
		found = true
		if hasColor(c, color) {
			return true
		}
	}
	return !found
}

// counterChance is the chance opponent o holds a counter it can cast now
// (see the file comment).
func (p *Policy) counterChance(st *state, o *SeatEval) float64 {
	if o == nil || o.Eliminated || o.Hand <= 0 {
		return 0
	}
	seen := min(p.countersSeenBy(o.ID), counterSeenMax)
	open := st.openManaOf(o.ID)
	if open <= 0 {
		return 0
	}
	if blue := st.mayCastBlue(o.ID); blue && st.openSourcesOf(o.ID, "U") == 0 || !blue && seen == 0 {
		// A blue deck's counters are blue; a seat with no blue commander
		// counts only once it has countered something (Mana Tithe).
		return 0
	}
	q := counterCardShare + counterSeenShare*float64(seen)
	chance := 1 - math.Pow(1-q, float64(o.Hand))
	if open < 2 {
		chance *= counterOneManaShare
	}
	// #9957 (counter_spent.go): the share of it that is spent.
	return p.counterSpent(chance)
}

// counterRisk is the chance at least one opponent counters the bot's next
// spell, and the opponent most likely to.
func (p *Policy) counterRisk(st *state) (float64, *SeatEval) {
	miss := 1.0
	var top *SeatEval
	topChance := 0.0
	for _, o := range st.opps {
		c := p.counterChance(st, o)
		if c <= 0 {
			continue
		}
		miss *= 1 - c
		if c > topChance {
			top, topChance = o, c
		}
	}
	return 1 - miss, top
}

// counterKeySpell reports whether cast m, priced v, is a key spell the
// bot plays around a counter with: its commander, or a costly spell
// priced high. It returns the card and the mana the cast costs.
func (st *state) counterKeySpell(m legal.Move, v float64) (*protocol.CardView, castParams, int, bool) {
	if m.Kind != legal.KindCast || !planEligible(m) {
		return nil, castParams{}, 0, false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil || isLand(card) {
		return nil, cp, 0, false
	}
	if st.keyUncounterable(card, cp) {
		// #9589 (counter_wary_uncounterable.go): no counter can touch it.
		return nil, cp, 0, false
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok {
		return nil, cp, 0, false
	}
	n := cost.total()
	if cp.FromZone == "command" {
		return card, cp, n, n > 0
	}
	if cp.FromZone != "" && cp.FromZone != "hand" {
		return nil, cp, 0, false
	}
	return card, cp, n, n >= counterKeyMana && v >= counterKeyValue
}

// counterWary is the main-phase decision rewrite (see the file comment):
// d, a cast of a key spell into likely counter mana, becomes another cast
// first or a pass.
func (p *Policy) counterWary(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.WaryOfOpenCounters || !st.sorcerySpeed || !st.myTurn || d.Index < 0 || d.Index >= len(moves) || len(st.generalVals) != len(moves) {
		return d, false
	}
	if st.seat == nil || st.seat.Life <= counterWaryLife {
		return d, false
	}
	vals := st.generalVals
	v := vals[d.Index]
	card, cp, cost, ok := st.counterKeySpell(moves[d.Index], v)
	if !ok {
		return d, false
	}
	risk, top := p.counterRiskFor(st, card)
	if risk < counterWaryRisk || top == nil {
		return d, false
	}
	m := p.counterSeen
	if m != nil && m.waits[card.Name] >= counterMaxWaits && m.waitTurn[card.Name] != st.turn {
		return d, false
	}
	// Casting now against a turn later.
	now, later, wait := p.counterWaitTest(risk, v, cp.FromZone == "command")
	// #9870 (counter_wary_pressure.go): not a wipe the board is beating
	// the bot with.
	later, wait = p.counterWaitUnderPressure(st, card, cp, now, later, wait)
	threshold := p.cfg.PassThreshold
	alt, altVal, altCost := -1, 0.0, 0
	held := p.baitHeldCards(st, moves, d.Index, card, cost, risk)
	for j := range moves {
		if j == d.Index || moves[j].Kind != legal.KindCast || !planEligible(moves[j]) || vals[j] <= threshold {
			continue
		}
		jcp := decode[castParams](moves[j].Params)
		jc := st.castCard(jcp)
		if jc == nil || isLand(jc) || jc.InstanceID == card.InstanceID || held[jc.InstanceID] {
			continue
		}
		jcost, ok := st.planCastCost(moves[j], jc, jcp)
		if !ok {
			continue
		}
		if jk, _, _, key := st.counterKeySpell(moves[j], vals[j]); key {
			if jcost.total() >= cost {
				continue
			}
			if p.cfg.BaitPassesWaitTest && p.keyWouldWait(st, jk, p.baitRisk(st, jk, risk), vals[j], jcp.FromZone == "command") {
				// #8142 (counter_wary_bait.go): no bait the rule would hold.
				continue
			}
		}
		if alt < 0 || vals[j] > altVal {
			alt, altVal, altCost = j, vals[j], jcost.total()
		}
	}
	if p.lethalStandsDown(st, moves, alt) {
		// #10016 (counter_wary_lethal.go): no turn later to wait for.
		return d, false
	}
	why := fmt.Sprintf("%s may hold a counter (%.0f%% at the table)", top.ID, 100*risk)
	if name := st.seatName(top.ID); name != "" {
		why = fmt.Sprintf("%s may hold a counter (%.0f%% at the table)", name, 100*risk)
	}
	if alt >= 0 && altCost < cost && (wait || st.myMana >= altCost+cost) {
		if wait && p.cfg.CounterBaitCountsWait {
			// #9592 (counter_wary_bait_wait.go): the turn waits all the same.
			p.noteCounterWait(st, card.Name)
		}
		return aiseat.Decision{Index: alt, Reason: fmt.Sprintf("bait before %s, %s: %s (+%.2f)", card.Name, why, moves[alt].Label, altVal)}, true
	}
	if !wait {
		return d, false
	}
	p.noteCounterWait(st, card.Name)
	if alt >= 0 {
		return aiseat.Decision{Index: alt, Reason: fmt.Sprintf("hold %s, %s: %s (+%.2f)", card.Name, why, moves[alt].Label, altVal)}, true
	}
	if q, ok := p.counterQueueCast(st, moves, d.Index, card, cost, why); ok {
		// #8459 (counter_wary_queue.go): the lesser key spell goes now.
		return q, true
	}
	hold := fmt.Sprintf("hold %s for a later turn, %s (+%.2f now, +%.2f a turn later)", card.Name, why, now, later)
	if a, ok := p.counterHoldLoyalty(st, moves, d.Index, hold); ok {
		// #8619 (counter_wary_activate.go): the walkers are used first.
		return a, true
	}
	pass := passOrDecline(moves)
	if pass < 0 {
		return d, false
	}
	return aiseat.Decision{Index: pass, Reason: hold}, true
}

// noteCounterWait counts a turn the key spell named waited.
func (p *Policy) noteCounterWait(st *state, name string) {
	m := p.counterSeen
	if m == nil || m.waitTurn[name] == st.turn {
		return
	}
	m.waitTurn[name] = st.turn
	m.waits[name]++
}

// seatName is the display name of seat id, "" when unknown.
func (st *state) seatName(id string) string {
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == id {
			return st.view.Seats[i].Name
		}
	}
	return ""
}
