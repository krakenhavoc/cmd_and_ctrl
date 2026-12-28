package game

import "strings"

// autotap_twobrid_keep.go — tap80, #9052. A twobrid pip ({2/B}, CR
// 107.4e) is paid with one mana of its colour or two mana of any kind.
// The pool's coloured pass pays it in its colour whenever that colour is
// there (#4177), so Orzhov Basilica and a Plains paid {2/B} with the
// Basilica's {B} and floated {W} beside a held {B}, where {W}{W} pays the
// {2} and the {B} floats.
//
// For an auto-paid cast whose held cards need a colour (spendWish.keep,
// tap78), the pool also allocates the cost with each twobrid pip of a
// needed colour paid as its two generic (twobridKeptAsGeneric), and
// takes that allocation only when it pays the whole cost and leaves
// strictly more of the needed colours (keepCoverage). floatAfter, the
// held-cards judge's read of what a plan floats, makes the same choice,
// so floatOneMoreLocked sees the plan that taps the Plains too as
// floating the {B}.
//
// ORDERING ONLY: the alternative is taken only when the cost as printed
// is paid too, so whether a cost can be paid never changes; paying a
// {2/B} with two mana is the player's choice under CR 107.4e and 601.2h.
// Manual payment and a cast with nothing held keep the printed order
// (keep is zero for them).

// twobridKeptAsGeneric is `cost` with every twobrid pip of a colour in
// `keep` struck and its two generic added, and whether there was one.
func twobridKeptAsGeneric(cost ParsedCost, keep [5]int) (ParsedCost, bool) {
	if keep == ([5]int{}) {
		return cost, false
	}
	var pips []int
	for i, r := range cost.Required {
		if !r.isTwobrid() || r.AnyMana || len(r.Options) != 1 {
			continue
		}
		if k := strings.Index("WUBRG", r.Options[0]); len(r.Options[0]) == 1 && k >= 0 && keep[k] > 0 {
			pips = append(pips, i)
		}
	}
	if len(pips) == 0 {
		return cost, false
	}
	alt := cost
	alt.Required = nil
	j := 0
	for i, r := range cost.Required {
		if j < len(pips) && pips[j] == i {
			alt.Generic = satAddMana(alt.Generic, r.NumericAlt)
			j++
			continue
		}
		alt.Required = append(alt.Required, r)
	}
	return alt, true
}

// twobridKept is allocateRest's choice for a twobrid pip (see the
// file comment): the allocation that pays `cost`'s twobrid pips of a
// needed colour as generic, when it pays the whole cost and leaves more
// of the needed colours than `used`; else `used` and `xUsed` as they came.
func (p ManaPool) twobridKept(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy, used, xUsed []int) ([]int, []int) {
	keep := ctx.keepColors()
	alt, ok := twobridKeptAsGeneric(cost, keep)
	if !ok {
		return used, xUsed
	}
	u, x, unpaid, need := p.allocateRestAsPrinted(alt, xValue, ctx, strategy)
	if len(unpaid) > 0 || need > 0 || p.keepCoverage(u, keep) <= p.keepCoverage(used, keep) {
		return used, xUsed
	}
	return u, x
}

// keepCoverage is how much of `keep` the mana `used` leaves in the pool
// covers: for each colour, the lesser of what is left and what is kept.
func (p ManaPool) keepCoverage(used []int, keep [5]int) int {
	var left [5]int
	for i, tok := range p {
		if k := strings.Index("WUBRG", tok.Color); len(tok.Color) == 1 && k >= 0 {
			left[k] += tok.N() - used[i]
		}
	}
	n := 0
	for k := range keep {
		n += min(left[k], keep[k])
	}
	return n
}

// floatKeepCoverage is keepCoverage for floatAfter's mana: single-colour
// mana only, since the executor's pick for the rest is not the judge's.
func floatKeepCoverage(float [][]string, keep [5]int) int {
	var left [5]int
	for _, opts := range float {
		if len(opts) != 1 {
			continue
		}
		if k := strings.Index("WUBRG", opts[0]); len(opts[0]) == 1 && k >= 0 {
			left[k]++
		}
	}
	n := 0
	for k := range keep {
		n += min(left[k], keep[k])
	}
	return n
}
