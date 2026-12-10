package game

// optional_cost_target_sets.go — S10-15 (#6479): a target clause chosen
// by the SET of optional costs paid together.
//
// Cleaver Blow's "Multicleave {1} (You may pay an additional {1} any
// number of times as you cast this spell. For each time you do, choose a
// paired set of square brackets and remove the words in between.)" puts
// three brackets in one target clause: "Destroy target [nonblack]
// creature [with mana value 3 or less] [an opponent controls]". Each
// bracket is its own optional cost, and the clause the targets are
// judged against (CR 601.2c, after the costs are announced at 601.2b) is
// the one with every paid bracket removed: eight clauses, one per
// combination. AdditionalCost.Targets can't say that, because the first
// paid cost's clause wins outright.
//
// PaidSetTargets is the table: the optional costs whose payment changes
// the clause, and one clause per combination of them. It hangs off an
// AdditionalCost (catalog data, never on Game), and
// TargetSpecUnderOptionalCosts reads it first, so announce, the CR
// 608.2b re-check, the legal-move enumerator and the view all judge the
// same clause.

// PaidSetTargets is a target clause per combination of paid optional
// costs.
type PaidSetTargets struct {
	// Costs are the indices, in the card's OptionalCosts, of the costs
	// whose payment changes the clause. Bit k of a combination is set
	// when Costs[k] was paid.
	Costs []int
	// Specs has one clause per combination, 1<<len(Costs) entries,
	// indexed by the combination's bits. Specs[0] is the clause with
	// none of them paid, which is the card's printed clause.
	Specs []*TargetSpec
}

// Mask is the combination `paid` announces: bit k is set when Costs[k]
// is among the paid indices. A cost paid twice counts once.
func (t *PaidSetTargets) Mask(paid []int) int {
	mask := 0
	for k, idx := range t.Costs {
		for _, p := range paid {
			if p == idx {
				mask |= 1 << k
				break
			}
		}
	}
	return mask
}

// Spec is the clause for `paid`, nil when the table is malformed.
func (t *PaidSetTargets) Spec(paid []int) *TargetSpec {
	m := t.Mask(paid)
	if m < 0 || m >= len(t.Specs) {
		return nil
	}
	return t.Specs[m]
}

// targetSpecByPaidSet is the clause an optional cost's PaidSetTargets
// gives `paid`, and whether a table was found. The first cost carrying a
// table answers; effects.Register allows one per card.
func targetSpecByPaidSet(optional []AdditionalCost, paid []int) (*TargetSpec, bool) {
	for i := range optional {
		if t := optional[i].TargetsByPaidSet; t != nil {
			return t.Spec(paid), true
		}
	}
	return nil, false
}

// OptionalCostsPaidSetTargets returns the card's per-combination target
// table, or nil: the view's reader.
func OptionalCostsPaidSetTargets(optional []AdditionalCost) *PaidSetTargets {
	for i := range optional {
		if t := optional[i].TargetsByPaidSet; t != nil {
			return t
		}
	}
	return nil
}
