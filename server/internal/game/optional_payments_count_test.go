package game

import "testing"

// optional_payments_count_test.go — the S82 seam multiple-multikickers
// (#5634): a target count of one plus every payment of the spell's
// optional costs, whatever their keys (CR 601.2b announces the payments,
// CR 601.2c fixes the count before targets are chosen).
func TestCountFromOptionalPaymentsCountsEveryPayment(t *testing.T) {
	optional := []AdditionalCost{
		{Optional: true, Key: "test/1r", ManaCost: "{1}{R}", Repeat: 20},
		{Optional: true, Key: "test/1g", ManaCost: "{1}{G}", Repeat: 20},
	}
	base := &TargetSpec{Min: 1, Max: 1, CountFromOptionalPayments: true}
	got := TargetSpecUnderOptionalCosts(base, optional, []int{0, 1, 1})
	if got.Min != 4 || got.Max != 4 || got.CountFromOptionalPayments {
		t.Fatalf("bound to %d..%d (flag %v), want 4..4 and the flag cleared", got.Min, got.Max, got.CountFromOptionalPayments)
	}
	if base.Min != 1 || !base.CountFromOptionalPayments {
		t.Error("the catalog's clause was rewritten")
	}
	if got := TargetSpecUnderOptionalCosts(base, optional, nil); got.Min != 1 || got.Max != 1 {
		t.Errorf("unpaid: %d..%d, want 1..1", got.Min, got.Max)
	}
	// A kick-counted clause still counts kicks only.
	kicks := &TargetSpec{Min: 1, Max: 1, CountFromKicks: true}
	if got := TargetSpecUnderOptionalCosts(kicks, optional, []int{0, 1}); got.Max != 1 {
		t.Errorf("a kick-counted clause counted non-kicker payments: %d", got.Max)
	}
}
