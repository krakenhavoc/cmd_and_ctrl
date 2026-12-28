package heuristic

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_known.go is Config.ReadKnownCounters (#8425): ADR 0246's
// counter risk reads the counters the bot knows are in a hand.
//
// counterChance prices each unseen card of a seat's hand at the same small
// share, so a hand the bot has looked at (a Ninja's hit trigger, a reveal)
// read the same as one it never saw. In bot155's seed 1552005, round 7,
// heuristic2 knew heuristic1 held Force of Negation, Dovin's Veto and
// Resculpt with two lands open, and the table's risk read 48% from the
// per-card share alone.
//
// With the switch on, a seat whose known hand card is a counter it can
// cast now (an instant that targets a spell on the stack and declares
// remove, its mana cost paid by the seat's open mana in amount and colour)
// counts at least counterKnownShare for a noncreature key spell. The wire
// does not say what a counter can target: Negate, Dovin's Veto and Force
// of Negation counter only noncreature spells, so a creature spell keeps
// the per-card share. Off (the baseline and the arena's
// `heuristic-without:ReadKnownCounters`) a known counter is one more
// unseen card.

// counterKnownShare is a seat's chance to counter with a counter the bot
// knows it holds and can pay for: high, short of certain, since it may
// keep the counter for a bigger threat.
const counterKnownShare = 0.85

// counterRiskFor is counterRisk for a cast of spell: the chance at least
// one opponent counters it, and the opponent most likely to.
func (p *Policy) counterRiskFor(st *state, spell *protocol.CardView) (float64, *SeatEval) {
	if !p.cfg.ReadKnownCounters || spell == nil || isCreature(spell) {
		return p.counterRisk(st)
	}
	miss := 1.0
	var top *SeatEval
	topChance := 0.0
	for _, o := range st.opps {
		c := p.counterChance(st, o)
		if k := st.knownCounterChance(o); k > c {
			c = k
		}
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

// knownCounterChance is counterKnownShare when opponent o holds a counter
// the bot knows of and can cast it now, else zero.
func (st *state) knownCounterChance(o *SeatEval) float64 {
	if o == nil || o.Eliminated {
		return 0
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != o.ID {
			continue
		}
		for j := range s.Hand.Cards {
			if c := &s.Hand.Cards[j]; st.knownCounterCastable(o.ID, c) {
				return counterKnownShare
			}
		}
	}
	return 0
}

// knownCounterCastable reports whether c, a card in seat's hand, is a
// known counter that seat's open mana pays for.
func (st *state) knownCounterCastable(seat string, c *protocol.CardView) bool {
	if !c.KnownByYou || c.Name == "" || c.TargetMode != "stack_spell" || c.ManaCost == "" ||
		!c.Purpose.Declares("remove") || !isType(c, "instant") && !hasKeyword(c, "flash") {
		return false
	}
	return st.knownCostPayable(seat, c.ManaCost)
}

// knownCostPayable reports whether seat's open mana pays for cost, a
// known card's mana cost: a hybrid or Phyrexian symbol counts one mana
// of any colour, and X counts zero, the least the card can be cast for.
func (st *state) knownCostPayable(seat, cost string) bool {
	total := 0
	need := map[string]int{}
	for _, sym := range manaSymbols(cost) {
		if n, err := strconv.Atoi(sym); err == nil {
			total += n
			continue
		}
		switch sym {
		case "X", "Y", "Z":
		case "W", "U", "B", "R", "G":
			total++
			need[sym]++
		default:
			total++
		}
	}
	if total > st.openManaOf(seat) {
		return false
	}
	for color, n := range need {
		if st.openSourcesOf(seat, color) < n {
			return false
		}
	}
	return true
}

// baitRisk is the risk counterWary tests bait key spell jk against: its
// own, when known counters are read, else the table's risk for the
// decision.
func (p *Policy) baitRisk(st *state, jk *protocol.CardView, risk float64) float64 {
	if !p.cfg.ReadKnownCounters {
		return risk
	}
	r, _ := p.counterRiskFor(st, jk)
	return r
}
