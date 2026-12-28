package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_chump_before_untap.go is Config.BlockChumpBeforeUntap (#8175, owner
// decision 2026-12-25): chumpsNowNotNext for two or more opponents.
//
// chumpsNowNotNext reads the attacking player's next swing, so it needs one
// opponent: with more, that seat takes its next turn after the bot has
// untapped, and the seats between them swing first. In bot109's seed
// 10900502 (round 8) the bot is on 34 with Angelic Aberration home; seat 2's
// 14/14 and 10/10 attack it, it takes the 24 and goes to 10, and seat 3's 17
// power then attacks it before it untaps: the Aberration chumps one, 10
// connects and the bot is dead. Chumping the 14/14 leaves 24, and 7 after
// seat 3.
//
// With the switch on and two or more opponents left, the "next swing" is
// the swings of the opponents who take a turn after this one and before the
// bot's, each weighted by the chance it attacks the bot (crackFocusChance,
// #8135: 1/len(opps), more when the bot is the lowest seat), each against
// the bot's untapped creatures only, one stopping each of its biggest
// attackers (a creature tapped now stays tapped until the bot untaps). The
// creature chumps now when, kept home, the expected life after those swings
// is at BlockChumpLife or less, chumping leaves more, and no opponent's
// death on the bot's next attack needs it. A commander is not spent.
// judged-23fddf44-1781-s2 still keeps Syr Konrad home: the seat after the
// attacker has nothing that brings the bot near the bar.

// chumpsBeforeUntap reports whether the creatures in adding chump now
// rather than wait for the swings of the seats before the bot untaps.
func (p *Policy) chumpsBeforeUntap(st *state, adding []*protocol.CardView, life, through, saved int) bool {
	if !p.cfg.BlockChumpBeforeUntap || st.view == nil || len(st.opps) < 2 {
		return false
	}
	for _, c := range adding {
		if c.IsCommander {
			return false
		}
	}
	seats := st.seatsBeforeUntap()
	if len(seats) == 0 {
		return false
	}
	home := st.expectedAfterSwings(seats, life-through, nil)
	now := st.expectedAfterSwings(seats, life-(through-saved), adding)
	if home > float64(st.lifeBar(p.cfg.BlockChumpLife)) || now <= home {
		return false
	}
	for _, o := range st.opps {
		if st.swingNeeds(o.ID, adding) {
			return false
		}
	}
	return true
}

// expectedAfterSwings is the bot's life left, from left, once each seat in
// seats has swung at it at its crackFocusChance, with the creatures in gone
// dead.
func (st *state) expectedAfterSwings(seats []*SeatEval, left int, gone []*protocol.CardView) float64 {
	lowest := st.lowestAt(left)
	v := float64(left)
	for _, o := range seats {
		v -= st.crackFocusChance(o, lowest) * float64(st.swingBeforeUntap(o.ID, gone))
	}
	return v
}

// lowestAt reports whether life is no more than every living opponent's.
func (st *state) lowestAt(life int) bool {
	for _, o := range st.opps {
		if o != nil && !o.Eliminated && o.Life < life {
			return false
		}
	}
	return true
}

// seatsBeforeUntap is the living opponents who take a turn after this one
// and before the bot's next, in turn order.
func (st *state) seatsBeforeUntap() []*SeatEval {
	seats := st.view.Seats
	n := len(seats)
	next := st.turnAfter()
	if next < 0 {
		return nil
	}
	var out []*SeatEval
	for k := range n {
		s := seats[(next+k)%n]
		if st.oursIsTurnOf(s.ID) { // #9576 (shared_turn_next.go)
			break
		}
		if s.Eliminated {
			continue
		}
		if o := st.evals[s.ID]; o != nil && !o.Eliminated {
			out = append(out, o)
		}
	}
	return out
}

// swingBeforeUntap is swingAfter for a seat that swings before the bot
// untaps: only the bot's untapped creatures, less those in gone, block.
func (st *state) swingBeforeUntap(seat string, gone []*protocol.CardView) int {
	var swing []int
	blockers := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case !isCreature(c) || containsCard(gone, c):
		case c.Controller == st.me:
			if !c.Tapped {
				blockers++
			}
		case c.Controller == seat:
			swing = append(swing, max(combatPower(c), 0))
		}
	}
	slices.Sort(swing)
	n := 0
	for _, pw := range swing[:max(len(swing)-blockers, 0)] {
		n += pw
	}
	return n
}
