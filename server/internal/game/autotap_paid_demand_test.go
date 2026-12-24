package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_paid_demand_test.go — #6704. The hand's colour demand (#3604)
// leaves out the spell being paid for. Counted, a black spell's own {B}
// made every Swamp look needed, so its generic was paid by a Strip Mine
// with Swamps untapped beside it.

// paidDemandPlan is the plan the cast of the hand card `spell` would
// make, priced as the cast and the preview price it (the spell's spend
// context names the card).
func paidDemandPlan(t *testing.T, g *Game, p *Player, spell uuid.UUID, cost string) map[uuid.UUID]bool {
	t.Helper()
	var card Card
	for _, c := range p.Hand.Cards {
		if c.InstanceID == spell {
			card = c
		}
	}
	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, cost), 0, ManaSpendForCast(card).PaidBy(p.ID), nil, 0)
	if !ok {
		t.Fatalf("no plan for %s", cost)
	}
	out := map[uuid.UUID]bool{}
	for _, e := range entries {
		out[e.CardID] = true
	}
	return out
}

func TestAutoTapDoesNotKeepAColorForTheSpellBeingCast(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Warren Soultrader", "Creature — Zombie Rogue", "{2}{B}")
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	for range 3 {
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	}

	if got := paidDemandPlan(t, g, p, spell, "{2}{B}"); got[strip] || len(got) != 3 {
		t.Errorf("plan = %v, want the three Swamps and not the Strip Mine (%v)", got, strip)
	}
}

// Another black card in hand still keeps a Swamp, as #3604 means it to.
func TestAutoTapStillKeepsAColorAnotherCardInHandNeeds(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Warren Soultrader", "Creature — Zombie Rogue", "{2}{B}")
	pushHandSpell(p, "Village Rites", "Instant", "{B}")
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	for range 3 {
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	}

	if got := paidDemandPlan(t, g, p, spell, "{2}{B}"); !got[strip] || len(got) != 3 {
		t.Errorf("plan = %v, want the Strip Mine (%v) and two Swamps, one Swamp kept for Village Rites", got, strip)
	}
}

// A payment that names no spell keeps counting the whole hand.
func TestHandColorDemandLeavesOutOnlyThePaidCard(t *testing.T) {
	g := newActiveGame(t)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Warren Soultrader", "Creature — Zombie Rogue", "{2}{B}")
	pushHandSpell(p, "Counterspell", "Instant", "{U}{U}")
	g.ReadSnapshot(func() {
		all := handColorDemand(g, p.ID, uuid.Nil)
		if all["B"] != 1 || all["U"] != 2 {
			t.Errorf("whole hand: %v, want B 1 and U 2", all)
		}
		rest := handColorDemand(g, p.ID, spell)
		if rest["B"] != 0 || rest["U"] != 2 {
			t.Errorf("without the spell: %v, want no B and U 2", rest)
		}
	})
}

// A colour the board has plenty of is not kept: with five Swamps, a
// Village Rites in hand still has Swamps after the cast, so the Swamps
// pay and the Strip Mine stays untapped.
func TestAutoTapSpendsAPlentifulColorBeforeAUtilityLand(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Warren Soultrader", "Creature — Zombie Rogue", "{2}{B}")
	pushHandSpell(p, "Village Rites", "Instant", "{B}")
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	for range 5 {
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	}

	if got := paidDemandPlan(t, g, p, spell, "{2}{B}"); got[strip] || len(got) != 3 {
		t.Errorf("plan = %v, want three Swamps and not the Strip Mine (%v)", got, strip)
	}
}

// The count is the most one card needs: a {B}{B} card keeps two Swamps.
// (A three-drop: since #6777 the hold is only for a card the three
// sources left could pay.)
func TestAutoTapKeepsAsManyOfAColorAsOneCardNeeds(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Warren Soultrader", "Creature — Zombie Rogue", "{2}{B}")
	pushHandSpell(p, "Pawn of Ulamog", "Creature — Vampire Shaman", "{1}{B}{B}")
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	mind := pushBattlefieldForTest(g, p.ID, "Mind Stone", "Artifact", testKeepMindStone)
	for range 4 {
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	}

	// {B} from a Swamp leaves three; one more Swamp for the generic
	// leaves the two Pawn of Ulamog needs, so the second generic is the
	// Strip Mine's or the Mind Stone's.
	got := paidDemandPlan(t, g, p, spell, "{2}{B}")
	if len(got) != 3 || (got[strip] == got[mind]) {
		t.Errorf("plan = %v, want two Swamps and exactly one of the Strip Mine (%v) and the Mind Stone (%v)", got, strip, mind)
	}
}

// handColorDemand is, per colour, the most symbols of it any one card
// `controller` holds asks for, with `paid` being cast.
func handColorDemand(g *Game, controller, paid uuid.UUID) map[string]int {
	ctx := ManaSpendContext{Purpose: SpendPurposeCast, spellCard: paid}
	return demandOf(g.autoTapWishFor(controller, ctx, 0).handNeeds(g, controller), -1)
}
