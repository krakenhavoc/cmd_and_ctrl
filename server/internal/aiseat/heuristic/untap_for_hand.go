package heuristic

import (
	"math/bits"
	"slices"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_for_hand.go is Config.UntapForHand (#7634): which lands an "untap
// up to N lands" untaps.
//
// untap_pick.go names as many of the bot's own lands as the prompt allows
// and any of them alike, and the enumerator offers only a few sets, built
// on the first lands of the battlefield. So plan_land_refunds.go took the
// worst N to come back, and counted no colour the bot's other tapped
// lands could crowd out. That is nothing lost on an empty board. Late in
// a turn it is everything: with nine lands tapped and four untapped,
// Frantic Search promised three mana of no colour, so the plan never cast
// it ahead of a {3}{U} card (the board of judged-ccf70abc-2151-s2).
//
// With the switch the bot decides. At the prompt it names the lands that,
// with its untapped mana, pay for the cards in hand and the commander, the
// most valuable first (untapsForHand); UntapPrice puts those lands first
// in the enumerator's pool, so the set is on offer. And the plan counts
// the lands its later members need, by the same pick (refundWalk.untap).
//
// The plan's floor holds as far as the prompt agrees with it: the hand's
// most valuable cards by resolvedValueFor are nearly always the ones the
// plan casts next, but a loot may draw a better one in between, and then
// the lands go to that.

// untapNeededPrice is what a land untapsForHand names adds to a pick, per
// rank there: it orders sets of the same size, and never outweighs a land.
const untapNeededPrice = 0.01

// pickUntaps is the indexes into tapped of the n lands to untap so that
// they and units pay the coloured symbols in needs: a land for each symbol
// units cannot pay, the symbol with the fewest payers first, then the
// lands of the most colours. The first forced of them are the ones a
// symbol needs.
func pickUntaps(units, tapped []manaUnit, n int, needs []manaUnit) (out []int, forced int) {
	n = min(n, len(tapped))
	makers := func(sym manaUnit) int {
		k := 0
		for _, us := range [][]manaUnit{units, tapped} {
			for _, u := range us {
				if u&manaAny&sym != 0 {
					k++
				}
			}
		}
		return k
	}
	syms := slices.Clone(needs)
	sort.SliceStable(syms, func(i, j int) bool { return makers(syms[i]) < makers(syms[j]) })
	colours := func(u manaUnit) int { return bits.OnesCount32(uint32(u & manaAnyColor)) }
	// narrowest is the free unit of the fewest colours that makes sym.
	narrowest := func(us []manaUnit, used []bool, sym manaUnit) int {
		best := -1
		for k, u := range us {
			if !used[k] && u&manaAny&sym != 0 && (best < 0 || colours(u) < colours(us[best])) {
				best = k
			}
		}
		return best
	}
	spent, picked := make([]bool, len(units)), make([]bool, len(tapped))
	for _, sym := range syms {
		if k := narrowest(units, spent, sym); k >= 0 {
			spent[k] = true
		} else if k := narrowest(tapped, picked, sym); k >= 0 && len(out) < n {
			picked[k] = true
			out = append(out, k)
		}
	}
	forced = len(out)
	for len(out) < n {
		best := -1
		for k, u := range tapped {
			if !picked[k] && (best < 0 || colours(u) > colours(tapped[best])) {
				best = k
			}
		}
		picked[best] = true
		out = append(out, best)
	}
	return out, forced
}

// untapsForHand is the lands among options the bot would untap with ch:
// up to ch.ChooseMax of its own that make mana, ranked 2 for one a colour
// needs and 1 for one that only makes up the number. Nil with the switch off,
// or when the prompt is no untap of the bot's.
func (p *Policy) untapsForHand(st *state, ch *protocol.PendingChoiceView) map[string]float64 {
	if !p.cfg.UntapForHand || ch == nil || ch.ChooseDestination != chooseUntap || ch.Chooser != st.me || st.seat == nil {
		return nil
	}
	mm := p.manaModel(st)
	var ids []string
	var tapped []manaUnit
	for i := range ch.Options {
		c := st.bf[ch.Options[i].InstanceID]
		if c == nil || c.Controller != st.me || !c.Tapped || !isLand(c) || (isCreature(c) && c.ActivationSick()) {
			continue
		}
		if src, ok := manaSourceOf(c, mm); ok && src.input == 0 && src.units[0].class() == 0 {
			ids, tapped = append(ids, c.InstanceID), append(tapped, src.units[0])
		}
	}
	units := st.manaAvailable(mm)
	var want manaCost
	for _, cost := range p.handCosts(st) {
		both := manaCost{generic: want.generic + cost.generic, colored: append(slices.Clone(want.colored), cost.colored...)}
		have := slices.Clone(units)
		picks, _ := pickUntaps(units, tapped, ch.ChooseMax, both.colored)
		for _, k := range picks {
			have = append(have, tapped[k])
		}
		if _, ok := payMana(have, both, nil); ok {
			want = both
		}
	}
	out := map[string]float64{}
	picks, forced := pickUntaps(units, tapped, ch.ChooseMax, want.colored)
	for i, k := range picks {
		out[ids[k]] = 1
		if i < forced {
			out[ids[k]] = 2
		}
	}
	return out
}

// handCosts is the mana costs of the cards in the bot's hand and command
// zone, the card worth most once it resolves first.
func (p *Policy) handCosts(st *state) []manaCost {
	type card struct {
		cost  manaCost
		value float64
	}
	var cards []card
	add := func(zone []protocol.CardView, command bool) {
		for i := range zone {
			c := &zone[i]
			if isLand(c) || c.ManaCost == "" {
				continue
			}
			cost := parseManaCost(c.ManaCost, 0)
			if command {
				cost.generic += 2 * st.seat.CommanderCasts[c.InstanceID]
			}
			cards = append(cards, card{cost, p.resolvedValueFor(st, c, 0, cardPurpose(c), false, false)})
		}
	}
	add(st.seat.Hand.Cards, false)
	add(st.seat.Command.Cards, true)
	sort.SliceStable(cards, func(i, j int) bool { return cards[i].value > cards[j].value })
	out := make([]manaCost, len(cards))
	for i := range cards {
		out[i] = cards[i].cost
	}
	return out
}

// untapForHandBonus is what an answer to ch adds for the lands
// untapsForHand names.
func (p *Policy) untapForHandBonus(st *state, ch *protocol.PendingChoiceView, ids []string) float64 {
	var v float64
	want := p.untapsForHand(st, ch)
	for _, id := range ids {
		v += untapNeededPrice * want[id]
	}
	return v
}

// UntapPricer is implemented by Policy. See aiseat.UntapPricer.
var _ aiseat.UntapPricer = (*Policy)(nil)

// UntapPrice implements aiseat.UntapPricer: the lands untapsForHand names,
// then the bot's other lands, then anyone else's. Nil when no untap
// prompt of the bot's is open or Config.UntapForHand is off, which keeps
// the prompt's order.
func (p *Policy) UntapPrice(in aiseat.Input) legal.UntapOrder {
	if !p.cfg.UntapForHand {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	st := p.newState(in)
	var want map[string]float64
	for i := range st.view.PendingChoices {
		if want = p.untapsForHand(st, &st.view.PendingChoices[i]); want != nil {
			break
		}
	}
	if want == nil {
		return nil
	}
	mine := map[string]bool{}
	for _, c := range st.bfCards() {
		id := c.InstanceID
		mine[id] = c.Controller == st.me
	}
	return func(c legal.TargetCandidate) float64 {
		id := c.ID.String()
		if mine[id] {
			return 1 + want[id]
		}
		return 0
	}
}
