package game

import "testing"

// autotap_tap93_kicker_x_test.go — #9664: the cost picker's kicker hint
// prices a kicker {X} with a floor at that floor, not at the X = 0 the
// picker asks with before the X picker opens.

const testTap93Skydiver = "test-tap93-thieving-skydiver"

// Thieving Skydiver {1}{U}, "Kicker {X}. X can't be 0." Kicked, it costs
// at least {2}{U}: two Islands pay the cast and not the kick, three pay
// both. An announced X above the floor is priced as announced.
func TestOptionalBestPricesAKickerXAtItsFloor(t *testing.T) {
	stubOptionalCosts(t, testTap93Skydiver, []AdditionalCost{
		{Optional: true, Key: KickerKey, ManaCost: "{X}", MinX: 1, Label: "Kicker {X}"},
	})
	g, p := tap21Table(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	sky := optBestCard(t, g, p, "Thieving Skydiver", "Creature — Kor Rogue", testTap93Skydiver, "{1}{U}")

	if got := g.AutoTapLargestOptionalPayments(p.ID, sky, CastSpellParams{}, nil, 0); got[0] != 0 {
		t.Fatalf("two Islands, X unset: best = %v, want kicker 0 (kicked costs {2}{U} at the least)", got)
	}
	// The gate agrees: the kick the hint now calls short is one the
	// sources can't fund at the floor.
	if err := g.CastSpell(p.ID, sky.InstanceID, CastSpellParams{Strict: true, AutoTap: true, OptionalCosts: []int{0}, XValue: 1}); err == nil {
		t.Fatal("two Islands paid Skydiver kicked with X = 1")
	}

	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	if got := g.AutoTapLargestOptionalPayments(p.ID, sky, CastSpellParams{}, nil, 0); got[0] != 1 {
		t.Fatalf("three Islands, X unset: best = %v, want kicker 1 (X = 1)", got)
	}
	if got := g.AutoTapLargestOptionalPayments(p.ID, sky, CastSpellParams{XValue: 2}, nil, 0); got[0] != 0 {
		t.Fatalf("three Islands, X = 2 announced: best = %v, want kicker 0 ({3}{U} is four mana)", got)
	}
	if err := g.CastSpell(p.ID, sky.InstanceID, CastSpellParams{Strict: true, AutoTap: true, OptionalCosts: []int{0}, XValue: 1}); err != nil {
		t.Fatalf("three Islands, kicked at X = 1, the cast the hint called payable: %v", err)
	}
}

// A kicker {X} with no floor (Verdeloth's) is a legal kick at X = 0, so
// the hint still calls it payable from the cast's own mana.
func TestOptionalBestKeepsAFloorlessKickerXAtZero(t *testing.T) {
	stubOptionalCosts(t, testTap93Skydiver, []AdditionalCost{
		{Optional: true, Key: KickerKey, ManaCost: "{X}", Label: "Kicker {X}"},
	})
	g, p := tap21Table(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	c := optBestCard(t, g, p, "Kicker X", "Creature — Elemental", testTap93Skydiver, "{1}{U}")
	if got := g.AutoTapLargestOptionalPayments(p.ID, c, CastSpellParams{}, nil, 0); got[0] != 1 {
		t.Fatalf("two Islands, floorless kicker {X}: best = %v, want kicker 1 (X = 0 is legal)", got)
	}
}
