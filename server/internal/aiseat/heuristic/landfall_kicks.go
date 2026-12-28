package heuristic

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_kicks.go is Config.LandfallSpendCountsKicks (#7995): the spend
// search behind LandfallPayoffFirst (payoffFirstSpend) prices a card with a
// kicker at the kicks the bot would pay, not only at its printed cost.
//
// In bot75's seed 7507404 turn 7 the bot had five lands, Sol Ring and a
// Forest to play, with Marshal's Anthem, Lotus Cobra, Beast Whisperer and
// Llanowar Elves in hand and a creature card in its graveyard. Read at its
// printed four mana, the Anthem goes with Beast Whisperer when the Forest is
// first (8), and Cobra first spends 7, so the Forest went first. The bot then
// cast the Anthem kicked once (6) and Cobra, and the Elves stayed in hand.
// Cobra first pays for that same Anthem and the Elves: 2 + 6 + 1 = 9.
//
// A kick counts only when the policy prices that cast over the pass
// threshold and over every cheaper cast of the card, so one it would decline
// (a second Anthem kick with one creature card to return) stays out. The
// search still may take the card unkicked. Only a kicker or multikicker paid
// in mana alone is read; any other optional cost keeps the printed cost.
//
// The land drop's own searches (landRaisesSpend, shockBuysNoMore,
// taplandNowOverTwoTurns, landNextTurnScore) still read printed costs: they
// run while the moves are being priced, before the casts have a price.

const (
	// landfallKickRepeats is the most payments of one multikicker the
	// enumerator offers a bot (legal's maxEnumeratedRepeats).
	landfallKickRepeats = 3
	// landfallKickSearches caps the combinations of kicks payoffFirstSpend
	// searches; a card that would pass it is read at its printed cost.
	landfallKickSearches = 16
)

// landfallKicks is the kicked costs the spend search may pay for each card
// in cards, by index, that units could pay alone. Nil with the switch off.
func (p *Policy) landfallKicks(st *state, moves []legal.Move, cards []spendCard, units []manaUnit) map[int][]manaCost {
	if !p.cfg.LandfallSpendCountsKicks {
		return nil
	}
	var out map[int][]manaCost
	searches := 1
	for i := range cards {
		c := st.castSource(cards[i].id)
		if c == nil || len(c.OptionalCosts) == 0 {
			continue
		}
		costs := p.kickedCosts(st, moves, c, cards[i].cost, units)
		if len(costs) == 0 || searches*(len(costs)+1) > landfallKickSearches {
			continue
		}
		searches *= len(costs) + 1
		if out == nil {
			out = map[int][]manaCost{}
		}
		out[i] = costs
	}
	return out
}

// kickedCosts is what card c costs, over its printed cost, with each kick
// the policy prices higher than every cheaper cast of the card and units
// could pay. A kick the turn's mana does not pay for before the land is not
// on offer, so it is priced as the unkicked cast with the kick added.
func (p *Policy) kickedCosts(st *state, moves []legal.Move, c *protocol.CardView, printed manaCost, units []manaUnit) []manaCost {
	plain, plainVal := -1, 0.0
	offered := map[string]float64{}
	for i := range moves {
		if moves[i].Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](moves[i].Params)
		if cp.InstanceID != c.InstanceID || cp.AlternativeCost != "" || cp.Face != c.ActiveFace || cp.Fuse {
			continue
		}
		v := st.generalVals[i]
		if len(cp.OptionalCosts) == 0 {
			if plain < 0 || v > plainVal {
				plain, plainVal = i, v
			}
			continue
		}
		k := kickKey(cp.OptionalCosts)
		if was, ok := offered[k]; !ok || v > was {
			offered[k] = v
		}
	}
	if plain < 0 {
		return nil
	}
	best := max(plainVal, p.cfg.PassThreshold)
	var out []manaCost
	for _, set := range kickSets(c) {
		cost, mana, ok := withKicks(c, printed, set)
		if !ok {
			continue
		}
		if _, ok := payMana(slices.Clone(units), cost, nil); !ok {
			continue
		}
		v, ok := offered[kickKey(set)]
		if !ok {
			m, built := withOptionalCosts(moves[plain], set, mana)
			if !built {
				continue
			}
			v, _ = p.valueOf(st, m)
		}
		if v > best {
			best = v
			out = append(out, cost)
		}
	}
	return out
}

// kickSets is the kicks the enumerator offers for c (legal's
// optionalCostSets): each kicker or multikicker once, or up to
// landfallKickRepeats times, and both of two kickers. Cheapest first.
func kickSets(c *protocol.CardView) [][]int {
	var sets [][]int
	var kickers []protocol.OptionalCostView
	for _, oc := range c.OptionalCosts {
		if oc.Key == "kicker" {
			kickers = append(kickers, oc)
		}
		for k := 1; k <= min(max(oc.MaxTimes, 1), landfallKickRepeats); k++ {
			sets = append(sets, slices.Repeat([]int{oc.Index}, k))
		}
	}
	if len(kickers) == 2 && (kickers[0].ExclusiveGroup == "" || kickers[0].ExclusiveGroup != kickers[1].ExclusiveGroup) {
		sets = append(sets, []int{kickers[0].Index, kickers[1].Index})
	}
	total := func(set []int) int {
		cost, _, _ := withKicks(c, manaCost{}, set)
		return cost.total()
	}
	slices.SortStableFunc(sets, func(a, b []int) int { return total(a) - total(b) })
	return sets
}

// withKicks is cost with the mana of the optional costs in set added, and
// that mana as printed. False when one of them is not a kicker or
// multikicker paid in mana alone, or has X.
func withKicks(c *protocol.CardView, cost manaCost, set []int) (manaCost, string, bool) {
	cost.colored = slices.Clone(cost.colored)
	mana := ""
	for _, idx := range set {
		if idx < 0 || idx >= len(c.OptionalCosts) {
			return cost, "", false
		}
		oc := c.OptionalCosts[idx]
		if strings.Contains(oc.ManaCost, "{X}") || !manaOnlyKicker(oc) {
			return cost, "", false
		}
		kick := parseManaCost(oc.ManaCost, 0)
		cost.generic += kick.generic
		cost.colored = append(cost.colored, kick.colored...)
		mana += oc.ManaCost
	}
	return cost, mana, true
}

// withOptionalCosts is cast move m paying the optional costs in set, whose
// mana is mana.
func withOptionalCosts(m legal.Move, set []int, mana string) (legal.Move, bool) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(m.Params, &obj); err != nil {
		return m, false
	}
	raw, err := json.Marshal(set)
	if err != nil {
		return m, false
	}
	obj["optional_costs"] = raw
	if m.Params, err = json.Marshal(obj); err != nil {
		return m, false
	}
	if m.Cost != nil {
		c := *m.Cost
		if c.Mana != "" {
			c.Mana += mana
		}
		m.Cost = &c
	}
	return m, true
}

// kickKey names a set of optional costs whatever its order.
func kickKey(set []int) string {
	s := slices.Clone(set)
	slices.Sort(s)
	raw, _ := json.Marshal(s)
	return string(raw)
}

// maxSpendKicked is maxSpendSet's total with each card in kicks paid at its
// printed cost or at one of its kicked costs, whichever spends the most.
func maxSpendKicked(units []manaUnit, cards []spendCard, kicks map[int][]manaCost, gone uint, rocks bool) int {
	if len(kicks) == 0 {
		best, _ := maxSpendSet(units, cards, gone, rocks)
		return best
	}
	best := 0
	kicked := slices.Clone(cards)
	var try func(i int)
	try = func(i int) {
		if i == len(cards) {
			n, _ := maxSpendSet(units, kicked, gone, rocks)
			best = max(best, n)
			return
		}
		try(i + 1)
		if gone&(1<<i) != 0 {
			return
		}
		for _, cost := range kicks[i] {
			kicked[i].cost = cost
			try(i + 1)
		}
		kicked[i].cost = cards[i].cost
	}
	try(0)
	return best
}
