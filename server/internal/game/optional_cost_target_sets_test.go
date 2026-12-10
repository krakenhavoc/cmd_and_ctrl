package game

import "testing"

// S10-15: a PaidSetTargets table picks the clause by the SET of its costs
// paid, ignores costs outside it, and wins over a per-cost Targets.
func TestPaidSetTargetsPicksTheCombinationsClause(t *testing.T) {
	specs := make([]*TargetSpec, 4)
	for i := range specs {
		specs[i] = &TargetSpec{Label: string(rune('a' + i))}
	}
	other := &TargetSpec{Label: "other"}
	costs := []AdditionalCost{
		{Optional: true, Key: "x", TargetsByPaidSet: &PaidSetTargets{Costs: []int{0, 2}, Specs: specs}},
		{Optional: true, Key: "y", Targets: other},
		{Optional: true, Key: "z"},
	}
	cases := []struct {
		paid []int
		want string
	}{
		{nil, "a"},
		{[]int{0}, "b"},
		{[]int{2}, "c"},
		{[]int{2, 0}, "d"},
		{[]int{1}, "a"},
		{[]int{1, 2}, "c"},
		{[]int{0, 0}, "b"},
	}
	for _, tc := range cases {
		got := TargetSpecUnderOptionalCosts(nil, costs, tc.paid)
		if got == nil || got.Label != tc.want {
			t.Errorf("paid %v: got %+v, want clause %q", tc.paid, got, tc.want)
		}
	}
	if !optionalCostsDeclareTargets(costs[:1]) {
		t.Error("a table alone does not declare targets")
	}
	if OptionalCostsPaidSetTargets(costs) != costs[0].TargetsByPaidSet {
		t.Error("the view's reader did not find the table")
	}
	if OptionalCostsPaidSetTargets(costs[1:]) != nil {
		t.Error("a card without a table reported one")
	}
	short := &PaidSetTargets{Costs: []int{0, 1}, Specs: specs[:2]}
	if short.Spec([]int{1}) != nil {
		t.Error("a malformed table answered past its end")
	}
}
