package heuristic

import (
	"fmt"
	"slices"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_win.go is Config.DrainWinsNow: #6610's aristocrats windows
// judged-1fead797-1582-s2 and judged-60d3ebac-2032-s3.
//
// In the first, on the last opponent's turn, the bot had Teysa Karlov,
// Blood Artist, a 5/5 Elenda, the Dusk Rose, four Spirit tokens and
// Spawning Pit against 23 life, and passed. Each Spirit sacrificed drains
// 2 and puts two counters on Elenda; Elenda then dies into twice her
// power in Vampires, and each of those drains 2 more. death_drain.go saw
// none of it, for two reasons: it looks only at sorcery speed with an
// empty stack, and it counts the creatures on the battlefield but not
// what their deaths make.
//
// With the switch on, whenever the bot has priority, drainWin plays the
// sacrifices through once: the fodder, then each creature whose own
// death makes creature tokens (self_dies) and those tokens, the ones that
// grow with each death (SourceCounters) last, then the payoffs, then the
// doublers and the commander. When every opponent left is dead before
// the bodies run out, it makes the first of those sacrifices.
//
// It asks for every opponent, not one: the line spends the whole board,
// which costs nothing only when the game ends with it. A kill that leaves
// an opponent stays with drainSacrifice.
//
// The count errs toward "not a win":
//
//   - It counts only creatures the wire says one outlet can take
//     (sacrifice_options: the moves on offer are capped, and Elenda's
//     Vampires run past the cap), the outlet itself stays, and only what
//     rows declare pays. A row with no declared
//     amount (Nadier's Nightblade) and an outlet's own ping count nothing.
//   - Triggers on the stack count nothing. A window that needs them
//     finds no win and passes; they resolve, and the next window counts
//     again. When the bot's own waiting drains are lethal by themselves,
//     it makes no sacrifice at all (DrainWinCountsStack,
//     drain_win_stack.go).
//   - One death's targeted drains all go to the opponent closest to dead,
//     and what is over is lost.
//   - What each opponent gains per sacrifice, death or entering creature
//     comes first. The outlet's life, the opponents' drains and a point
//     and a card for each of the bot's death draws (Midnight Reaper) must
//     leave the bot alive with a library.
//
// A creature that would be exiled instead of dying, or whose death sets
// nothing off, is left out where a row declares it (deathStopped: Rest in
// Peace, Hushbringer), and an opponent with hexproof is out of reach of
// the targeted drains. For a board the wire still doesn't show, the bot
// checks its own work (drainWinFailed): when a sacrifice it made for this
// left no drain on the stack and no opponent lower, it makes no other that
// turn. Such a board costs it one creature.
//
// It is one pass over the board in a fixed order, not a search, of at
// most drainWinDeaths deaths, and runs only with an outlet's sacrifice on
// offer and a drain row on the battlefield.

// drainWinDeaths bounds the deaths one count plays through.
const drainWinDeaths = 200

// winBody is one creature of the bot's in the count.
type winBody struct {
	drainBody
	card *protocol.CardView
	// dies is whether the outlet can take it, and move the offered move
	// that sacrifices it, -1 when none does.
	dies bool
	move int
	// power and counters are its own, grown by the deaths before it.
	power, counters int
	// grows is the +1/+1 counters each other creature's death puts on it.
	grows int
	// makes is whether its own death makes creature tokens.
	makes bool
	// draws is the cards its death_payoff rows draw per death.
	draws int
	dead  bool
}

// winBodyOf reads permanent c for the count.
func (st *state) winBodyOf(c *protocol.CardView) winBody {
	b := winBody{drainBody: st.bodyOf(c), card: c, move: -1, power: c.Power, counters: c.Counters["+1/+1"]}
	if c.Unimplemented {
		return b
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil {
			continue
		}
		if r.Purpose.DeathPayoff {
			b.draws += r.Purpose.Draws
			if !c.CantHaveCounters {
				b.grows += r.Purpose.SourceCounters
			}
		}
		if r.Purpose.Fires == "self_dies" && (r.Purpose.CreatureTokens > 0 || r.Purpose.TokensCounted != "") {
			b.makes = true
		}
	}
	return b
}

// winRank orders the deaths (see the file comment).
func (b *winBody) winRank() int {
	switch {
	case b.makes && b.grows > 0:
		return 2
	case b.makes:
		return 1
	case b.deathRank() == 0 || (b.outlet && len(b.rows) == 0 && b.extra == 0 && !b.commander):
		return 0
	case b.deathRank() == 1:
		return 3
	}
	return 4
}

// tokensOnDeath is the creature tokens one trigger of each of b's own
// self_dies rows makes, with b as the count has grown it.
func (b *winBody) tokensOnDeath() int {
	if !b.makes {
		return 0
	}
	n := 0
	for i := range b.card.AbilityRows {
		r := &b.card.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "self_dies" {
			continue
		}
		switch r.Purpose.TokensCounted {
		case "":
			n += r.Purpose.CreatureTokens
		case "source_plus_one_counters":
			n += max(b.counters, 0)
		case "source_power":
			n += max(b.power, 0)
		}
	}
	return n
}

// winSeat is one opponent in the count.
type winSeat struct {
	id   string
	life int
	// perDeath is the life it gains per sacrifice and creature death,
	// perEntry per creature the bot's deaths make.
	perDeath, perEntry int
	// each is how many times an each-opponent drain comes off life (#9573).
	each int
	// shielded: the bot's targeted drains can't be aimed at it.
	shielded bool
}

// drainWinMemo is the last sacrifice made for a drain win.
type drainWinMemo struct {
	seat   string
	turn   int
	victim string
	// life is the opponents' life together before it.
	life int
	// failed: it drained nothing, so there is no other this turn.
	failed bool
}

// drainWin is the sacrifice that starts or continues a drain that kills
// every opponent left (see the file comment).
func (p *Policy) drainWin(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.DrainWinsNow || !p.cfg.DeathDrains || st.view == nil || st.seat == nil || st.myEval == nil {
		return aiseat.Decision{}, false
	}
	outlet, victims, lifeCost := st.winOutlet(moves)
	if outlet == nil {
		return aiseat.Decision{}, false
	}
	var bodies []winBody
	drains := false
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || isLand(c) && !isCreature(c) {
			continue
		}
		b := st.winBodyOf(c)
		if move, ok := victims[c.InstanceID]; ok {
			b.dies, b.move = isCreature(c) && !st.deathStopped(c), move
		}
		for _, r := range b.rows {
			drains = drains || r.each+r.target > 0
		}
		if b.dies || len(b.rows) > 0 || b.extra > 0 || b.draws > 0 {
			bodies = append(bodies, b)
		}
	}
	if !drains || p.drainWinFailed(st) {
		return aiseat.Decision{}, false
	}
	if p.cfg.DrainWinCountsStack && st.waitingDrainsKill() {
		return aiseat.Decision{}, false
	}
	first, deaths, ok := st.playDrain(bodies, lifeCost)
	if !ok {
		return aiseat.Decision{}, false
	}
	m := &drainWinMemo{seat: st.me, turn: st.view.Turn.Seq, victim: first.id}
	for _, o := range st.opps {
		if !o.Eliminated {
			m.life += o.Life
		}
	}
	p.drainWinLast = m
	return aiseat.Decision{
		Index:  first.move,
		Reason: fmt.Sprintf("drain win: %d deaths to %s drain out every opponent, %s first", deaths, outlet.Name, first.card.Name),
	}, true
}

// winOutlet is the free sacrifice outlet of the bot's the count feeds,
// each creature it can take with the move that sacrifices it (-1 when the
// enumerator's cap left it out), and the life one activation costs. A noncreature outlet goes before a creature one,
// then the one that takes the most creatures. The outlet itself is no
// victim, and a row that takes a target (a ping) is left out.
func (st *state) winOutlet(moves []legal.Move) (outlet *protocol.CardView, victims map[string]int, lifeCost int) {
	type offer struct {
		src     *protocol.CardView
		victims map[string]int
		life    int
	}
	var offers []*offer
	for i := range moves {
		src, victim, ok := st.freeOutletSacrifice(moves[i])
		if !ok || victim == src || !hasSacrificeOutlet(src) {
			continue
		}
		cp := decode[activateParams](moves[i].Params)
		if len(cp.Targets) > 0 {
			continue
		}
		var o *offer
		for _, x := range offers {
			if x.src == src {
				o = x
			}
		}
		row := rowAt(src, cp.AbilityIndex)
		if o == nil {
			o = &offer{src: src, victims: map[string]int{}}
			if so := row.SacrificeOptions; so != nil {
				for _, id := range so.Cards {
					if id != src.InstanceID {
						o.victims[id] = -1
					}
				}
			}
			offers = append(offers, o)
		}
		if at, seen := o.victims[victim.InstanceID]; !seen || at < 0 {
			o.victims[victim.InstanceID] = i
		}
		o.life = max(o.life, row.LifeCost)
	}
	var best *offer
	for _, o := range offers {
		if best == nil || (isCreature(best.src) && !isCreature(o.src)) ||
			(isCreature(best.src) == isCreature(o.src) && len(o.victims) > len(best.victims)) {
			best = o
		}
	}
	if best == nil {
		return nil, nil, 0
	}
	return best.src, best.victims, best.life
}

// winSeats is every opponent left, and what one creature death costs the
// bot through their rows. False when one can't lose to life.
func (st *state) winSeats() (seats []winSeat, hurts int, ok bool) {
	gains := st.sacrificeGains()
	for _, o := range st.opps {
		if o.Eliminated {
			continue
		}
		if o.CantLoseLife || o.NoDamage {
			return nil, 0, false
		}
		s := winSeat{id: o.ID, life: o.Life, each: st.eachLossOn(o.ID, true), perDeath: gains[o.ID], shielded: st.seatShielded(o.ID)}
		mult := 1 + st.seatDeathExtraTriggers(o.ID)
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != o.ID || c.Unimplemented {
				continue
			}
			for _, r := range deathDrainRows(c) {
				if r.any {
					s.perDeath += mult * r.gain
					hurts += mult * (r.each*st.eachLossOn(st.me, true) + r.target)
				}
			}
			for j := range c.AbilityRows {
				if pay := untypedEnterPayoff(c.AbilityRows[j].Purpose); pay != nil {
					s.perEntry += pay.LifeGain
				}
			}
		}
		// #9573: teammates on one life total are one seat to drain out.
		if at := slices.IndexFunc(seats, func(x winSeat) bool { return st.sameLife(x.id, s.id) }); at >= 0 {
			seats[at].perDeath += s.perDeath
			seats[at].perEntry += s.perEntry
			seats[at].shielded = seats[at].shielded && s.shielded
			continue
		}
		seats = append(seats, s)
	}
	return seats, hurts, len(seats) > 0
}

// playDrain sacrifices the bodies in order until every opponent is dead:
// the first creature to go, how many deaths it takes, and whether it
// gets there with the bot alive.
func (st *state) playDrain(bodies []winBody, lifeCost int) (first *winBody, deaths int, ok bool) {
	seats, hurts, ok := st.winSeats()
	if !ok {
		return nil, 0, false
	}
	var order []*winBody
	for i := range bodies {
		if bodies[i].dies {
			order = append(order, &bodies[i])
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		if ri, rj := order[i].winRank(), order[j].winRank(); ri != rj {
			return ri < rj
		}
		// A token before a card: a line an answer breaks off keeps the
		// cards.
		if order[i].card.IsToken != order[j].card.IsToken {
			return order[i].card.IsToken
		}
		return order[i].value < order[j].value
	})
	// The first to go needs a move on offer.
	at := slices.IndexFunc(order, func(b *winBody) bool { return b.move >= 0 })
	if at < 0 {
		return nil, 0, false
	}
	b := order[at]
	order = slices.Insert(slices.Delete(order, at, at+1), 0, b)
	life, library := st.myEval.Life, st.seat.Library.Count
	// die plays one death: of b, or of a token when b is nil. It reports
	// the tokens the death makes and whether the count goes on.
	die := func(b *winBody) (tokens int, alive bool) {
		mult := 1
		for i := range bodies {
			if !bodies[i].dead {
				mult += bodies[i].extra
			}
		}
		each, target, draws := 0, 0, 0
		for i := range bodies {
			x := &bodies[i]
			if x.dead {
				continue
			}
			for _, r := range x.rows {
				if r.othersOnly && x == b {
					continue
				}
				each += mult * r.each
				target += mult * r.target
			}
			draws += mult * x.draws
			if x != b {
				x.power += mult * x.grows
				x.counters += mult * x.grows
			}
		}
		if b != nil {
			b.dead = true
			tokens = mult * b.tokensOnDeath()
		}
		var low *winSeat
		for i := range seats {
			s := &seats[i]
			if s.life <= 0 {
				continue
			}
			s.life += s.perDeath + tokens*s.perEntry - each*s.each
			if s.life > 0 && !s.shielded && (low == nil || s.life < low.life) {
				low = s
			}
		}
		if low != nil {
			low.life -= target
		}
		life -= lifeCost + hurts + draws
		library -= draws
		return tokens, life > 0 && library >= 0
	}
	won := func() bool {
		for i := range seats {
			if seats[i].life > 0 {
				return false
			}
		}
		return true
	}
	for _, b := range order {
		tokens, alive := die(b)
		deaths++
		for {
			if !alive {
				return nil, 0, false
			}
			if won() {
				return order[0], deaths, true
			}
			if tokens <= 0 {
				break
			}
			if deaths >= drainWinDeaths {
				return nil, 0, false
			}
			_, alive = die(nil)
			tokens--
			deaths++
		}
	}
	return nil, 0, false
}

// drainWinFailed reports whether a sacrifice the bot made for a drain win
// this turn drained nothing: its creature is gone, no opponent is lower
// than before it, and none of the bot's drains is on the stack.
func (p *Policy) drainWinFailed(st *state) bool {
	m := p.drainWinLast
	if m == nil {
		return false
	}
	if m.seat != st.me || m.turn != st.view.Turn.Seq {
		p.drainWinLast = nil
		return false
	}
	if m.failed {
		return true
	}
	if c := st.bf[m.victim]; c != nil && c.Controller == st.me {
		return false
	}
	life := 0
	for _, o := range st.opps {
		if !o.Eliminated {
			life += o.Life
		}
	}
	if life < m.life {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind != "triggered" {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil {
			src = st.graveyard[it.SourceCardID]
		}
		if len(deathDrainRows(src)) > 0 {
			return false
		}
	}
	m.failed = true
	return true
}
