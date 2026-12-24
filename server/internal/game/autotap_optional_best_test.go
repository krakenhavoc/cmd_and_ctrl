package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_optional_best_test.go — #7760: the largest number of times the
// auto-tapper can pay each optional cost, the cost picker's hint.

const (
	testOptBestRoil    = "test-optbest-into-the-roil"
	testOptBestJustice = "test-optbest-primitive-justice"
	testOptBestForage  = "test-optbest-forage"
	testOptBestEnergy  = "test-optbest-energy-only"
)

// optBestCard puts a card with `oracle` and `cost` in the active seat's
// hand and returns it as the preview looks it up.
func optBestCard(t *testing.T, g *Game, p *Player, name, typeLine, oracle, cost string) Card {
	t.Helper()
	c := Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost, Owner: p.ID, Controller: p.ID}
	p.Hand.PushTop(c)
	return c
}

// Into the Roil {1}{U}, "Kicker {1}{U}", from two Islands and a
// Mountain: the cast pays, the kicker can't. With a third Island it can.
func TestOptionalBestReadsAKickerTheSourcesCantFund(t *testing.T) {
	stubOptionalCosts(t, testOptBestRoil, []AdditionalCost{
		{Optional: true, Key: KickerKey, ManaCost: "{1}{U}", Label: "Kicker {1}{U}"},
	})
	g, p := tap21Table(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	roil := optBestCard(t, g, p, "Into the Roil", "Instant", testOptBestRoil, "{1}{U}")

	got := g.AutoTapLargestOptionalPayments(p.ID, roil, CastSpellParams{}, nil, 0)
	if n, ok := got[0]; !ok || n != 0 {
		t.Fatalf("three lands, two of them Islands: best = %v, want kicker 0 (the cast pays, the kicker can't)", got)
	}

	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	got = g.AutoTapLargestOptionalPayments(p.ID, roil, CastSpellParams{}, nil, 0)
	if got[0] != 1 {
		t.Fatalf("four lands, three of them Islands: best = %v, want kicker 1", got)
	}
	// The cast, kicked, is what the hint said it would be: funded.
	if err := g.CastSpell(p.ID, roil.InstanceID, CastSpellParams{Strict: true, AutoTap: true, OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("kicked cast the hint called payable: %v", err)
	}
}

// Primitive Justice {1}{R}: "pay {1}{R}" and "pay {1}{G}" any number of
// times (Repeat 20). Five Mountains and two Forests: the cast takes two
// lands; five are left, so two more payments of either and no more. With
// one {1}{G} announced, the {1}{R} offer has three lands left: one more.
func TestOptionalBestCapsAMultikickerByTheMana(t *testing.T) {
	stubOptionalCosts(t, testOptBestJustice, []AdditionalCost{
		{Optional: true, Key: "test/1r", ManaCost: "{1}{R}", Repeat: 20, Label: "Pay {1}{R}"},
		{Optional: true, Key: "test/1g", ManaCost: "{1}{G}", Repeat: 20, Label: "Pay {1}{G}"},
	})
	g, p := tap21Table(t)
	for range 5 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	}
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap21Forest)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap21Forest)
	justice := optBestCard(t, g, p, "Primitive Justice", "Sorcery", testOptBestJustice, "{1}{R}")

	got := g.AutoTapLargestOptionalPayments(p.ID, justice, CastSpellParams{}, nil, 0)
	if got[0] != 2 || got[1] != 2 {
		t.Fatalf("seven lands: best = %v, want {1}{R} 2 and {1}{G} 2", got)
	}
	got = g.AutoTapLargestOptionalPayments(p.ID, justice, CastSpellParams{OptionalCosts: []int{1}}, nil, 0)
	if got[0] != 1 || got[1] != 2 {
		t.Fatalf("one {1}{G} announced: best = %v, want {1}{R} 1 and {1}{G} 2 (its own count is rescanned)", got)
	}
	// Two Forests are the only green: three {1}{G} payments would need a
	// third, so the cap is two even with mana to spare.
	for range 4 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	}
	got = g.AutoTapLargestOptionalPayments(p.ID, justice, CastSpellParams{}, nil, 0)
	if got[0] != 4 || got[1] != 2 {
		t.Fatalf("eleven lands, two Forests: best = %v, want {1}{R} 4 and {1}{G} 2", got)
	}
}

// Two offers in one exclusive group (Traverse Valley's "Kicker—Forage"
// shape, here both mana): the scan of one drops the other, so an
// announced {3} does not count against the {1} offer. A cost with no
// mana part is not answered. An unpayable cast answers nothing.
func TestOptionalBestDropsGroupMatesAndSkipsNonManaCosts(t *testing.T) {
	stubOptionalCosts(t, testOptBestForage, []AdditionalCost{
		{Optional: true, Key: "test/a", ManaCost: "{3}", ExclusiveGroup: "g", Label: "Kicker {3}"},
		{Optional: true, Key: "test/b", ManaCost: "{1}", ExclusiveGroup: "g", Label: "Kicker {1}"},
		{Optional: true, Key: "test/e", Energy: 2, Label: "Pay {E}{E}"},
	})
	g, p := tap21Table(t)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	spell := optBestCard(t, g, p, "Forager", "Sorcery", testOptBestForage, "{R}")

	got := g.AutoTapLargestOptionalPayments(p.ID, spell, CastSpellParams{OptionalCosts: []int{0}}, nil, 0)
	if got[0] != 0 || got[1] != 1 {
		t.Fatalf("two Mountains, {3} announced: best = %v, want {3} 0 and {1} 1", got)
	}
	if _, ok := got[2]; ok {
		t.Errorf("an energy-only cost was answered: %v", got)
	}

	broke := optBestCard(t, g, p, "Forager", "Sorcery", testOptBestForage, "{U}")
	if got := g.AutoTapLargestOptionalPayments(p.ID, broke, CastSpellParams{}, nil, 0); len(got) != 0 {
		t.Errorf("a {U} cast from two Mountains: best = %v, want nothing", got)
	}
}
