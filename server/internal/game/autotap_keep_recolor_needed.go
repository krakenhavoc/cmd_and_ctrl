package game

// autotap_keep_recolor_needed.go — tap123, #10097. The executor books
// each planned mana against the cost's coloured pips one at a time,
// greedily (bookColorRequirement), and tap78's keepRecolor (#8987) remakes
// mana that books no pip in a colour a held card needs. With hybrid pips
// the greedy booking can strand a planned colour that the plan needs.
// Ulalek {C/W}{C/U}{C/B}{C/R}{C/G} on Plains, Sol Ring, Talisman of Impulse
// and Clifftop Retreat: the plan is {W}, {C}{C}, {C} and {R}, and pays.
// But Sol Ring's {C}{C} and the Talisman's {C} booked {C/U}, {C/B} and
// {C/R}, so the Clifftop's {R} booked nothing. With Eldrazi Displacer
// {2}{W} in hand it was remade as {W}, {C/G} went unpaid, the clone check
// (planFundsLocked) refused the plan, and the cast was refused although
// the move list offered it.
//
// planColourNeeded asks the order-free question instead: does the plan
// cover fewer of the cost's coloured pips without this slot? Only mana the
// plan doesn't need may be recoloured, so the recolour stays an ordering
// choice and never decides whether a cost can be paid.

// planSlotRef names one slot of one plan entry.
type planSlotRef struct{ entry, slot int }

// planColourNeeded reports whether the plan's booked colour at `at` is
// needed to cover `ledger`: the most pips the plan's booked colours can
// cover together (a bipartite matching, each mana paying one pip it
// admits) is smaller without it. Slots in `freed` (already recoloured)
// and mana that funds a Costed entry's cost don't count. Mana the plan
// doesn't book a colour for (a picker's slot, a one-colour source, a
// trigger) is left out, which can only make a slot look needed: a slot
// every larger set needs is needed by this one too.
func planColourNeeded(plan tapPlan, ledger []ColorRequirement, at planSlotRef, freed map[planSlotRef]bool) bool {
	return planColourNeededKinds(plan, ledger, at, freed, nil)
}

// planColourNeededKinds is planColourNeeded with the plan's source kinds:
// kinds(i) is what plan entry i's mana carries (snow, legendary,
// rainbow), and `ledger` may then hold the pips only a kind of source
// pays ({S}, {L}, {Z}), each matched by ColorRequirement.PaidBy.
//
// tap126 (#10282): without them a snow source's {W} booked for an {S}
// looked free to cover the {W} pip. With Snowfield Sinkhole for an {S}
// and Scrubland for the {W} of {S}{S}{W}, a held {B} card had Scrubland
// make {B}, the clone check refused the plan, and a payable cast was
// refused. A nil kinds matches by colour alone, as before.
func planColourNeededKinds(plan tapPlan, ledger []ColorRequirement, at planSlotRef, freed map[planSlotRef]bool, kinds func(entry int) ManaSourceKinds) bool {
	var colours []kindedColour
	self := -1
	for i, pt := range plan {
		var k ManaSourceKinds
		if kinds != nil {
			k = kinds(i)
		}
		for j, ps := range pt.Slots {
			ref := planSlotRef{i, j}
			if ps.Funds || ps.Color == "" || freed[ref] {
				continue
			}
			if ref == at {
				self = len(colours)
			}
			colours = append(colours, kindedColour{ps.Color, k})
		}
	}
	if self < 0 {
		return false
	}
	return pipMatching(colours, ledger, -1) > pipMatching(colours, ledger, self)
}

// kindedColour is one booked mana: its colour and its source's kinds.
type kindedColour struct {
	color string
	kinds ManaSourceKinds
}

// pays reports whether the mana can pay `req`: a source-kind pip by its
// source (PaidBy), any other as the executor books it (preferredOption).
func (c kindedColour) pays(req ColorRequirement) bool {
	if req.SourceOnly() || (req.SnowAny && c.kinds.Has(ManaSourceSnow)) {
		return req.PaidBy(c.color, c.kinds)
	}
	_, _, ok := preferredOption([]string{c.color}, req)
	return ok
}

// pipMatching is the most pips of `ledger` that `colours` cover, one pip
// each, leaving out colours[skip] (none when skip < 0). Kuhn's augmenting
// paths: a cost has a handful of pips and a plan a handful of mana.
func pipMatching(colours []kindedColour, ledger []ColorRequirement, skip int) int {
	owner := make([]int, len(ledger))
	for j := range owner {
		owner[j] = -1
	}
	var try func(c int, seen []bool) bool
	try = func(c int, seen []bool) bool {
		for j, req := range ledger {
			if seen[j] {
				continue
			}
			if !colours[c].pays(req) {
				continue
			}
			seen[j] = true
			if owner[j] < 0 || try(owner[j], seen) {
				owner[j] = c
				return true
			}
		}
		return false
	}
	n := 0
	for c := range colours {
		if c == skip {
			continue
		}
		if try(c, make([]bool, len(ledger))) {
			n++
		}
	}
	return n
}
