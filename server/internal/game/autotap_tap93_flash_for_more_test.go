package game

import "testing"

// autotap_tap93_flash_for_more_test.go — #9668: off its player's turn, a
// held card that can be cast at instant speed only by paying more for it
// ("you may cast this spell as though it had flash if you pay {2} more",
// Harbinger of the Tides) is kept for at that dearer price.

const testTap93Harbinger = "test-tap93-harbinger-of-the-tides"

// pushHarbingers holds n Harbinger of the Tides ({U}{U}, flash for {2}
// more) in p's hand.
func pushHarbingers(t *testing.T, p *Player, n int) {
	t.Helper()
	for range n {
		c := NewCard("Harbinger of the Tides", p.ID)
		c.TypeLine, c.ManaCost, c.OracleID = "Creature — Merfolk Wizard", "{U}{U}", testTap93Harbinger
		p.Hand.PushTop(c)
	}
}

// The issue: on an opponent's turn, two Islands and a Mountain, Lightning
// Bolt and two Harbingers held, a {1} instant to pay. Read at {U}{U}, the
// two Harbingers outweighed the Bolt and the Mountain paid. Neither can
// be cast before the lands untap for less than {2}{U}{U}, which the two
// lands left can't pay, so an Island pays and the Bolt stays castable.
func TestAutoTapKeepsNoManaForAFlashForMoreCardItCantAffordOffTurn(t *testing.T) {
	stubOptionalCosts(t, testTap93Harbinger, []AdditionalCost{
		{Optional: true, Key: "flash-for-more", ManaCost: "{2}", AsThoughFlash: true, Label: "Pay {2} more to cast it as though it had flash"},
	})
	for _, order := range landOrdersIIM {
		g, p := heldTimingBoard(t, false)
		pushLands(t, g, p, order...)
		pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
		pushHarbingers(t, p, 2)
		if got := paidLands(t, g, p, "Instant", "{1}"); !got["Island"] || got["Mountain"] {
			t.Errorf("opponent's turn, lands %v: tapped %v, want an Island (the Bolt keeps the Mountain)", order, got)
		}
	}
}

// In its player's own main phase a Harbinger is cast for {U}{U} with no
// surcharge, so the two of them keep the Islands and the Mountain pays,
// as before.
func TestAutoTapKeepsAFlashForMoreCardAtItsPrintedCostOnItsOwnTurn(t *testing.T) {
	stubOptionalCosts(t, testTap93Harbinger, []AdditionalCost{
		{Optional: true, Key: "flash-for-more", ManaCost: "{2}", AsThoughFlash: true, Label: "Pay {2} more to cast it as though it had flash"},
	})
	for _, order := range landOrdersIIM {
		g, p := heldTimingBoard(t, true)
		pushLands(t, g, p, order...)
		pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
		pushHarbingers(t, p, 2)
		if got := paidLands(t, g, p, "Instant", "{1}"); !got["Mountain"] || got["Island"] {
			t.Errorf("own main phase, lands %v: tapped %v, want the Mountain (two Harbingers at {U}{U} keep the Islands)", order, got)
		}
	}
}

// Off its player's turn the held Harbinger's price is {2}{U}{U}, and in
// its player's main phase it is {U}{U}.
func TestHeldCostAddsTheFlashSurchargeOnlyOffTurn(t *testing.T) {
	stubOptionalCosts(t, testTap93Harbinger, []AdditionalCost{
		{Optional: true, Key: "flash-for-more", ManaCost: "{2}", AsThoughFlash: true, Label: "Pay {2} more to cast it as though it had flash"},
	})
	for _, own := range []bool{false, true} {
		g, p := heldTimingBoard(t, own)
		pushHarbingers(t, p, 1)
		g.mu.Lock()
		h := p.Hand.Cards[0]
		cost, ok := g.heldCostLocked(p.ID, &h, ZoneHand)
		g.mu.Unlock()
		want := 4
		if own {
			want = 2
		}
		if !ok || cost.ManaValue() != want || cost.String() == "" {
			t.Errorf("own turn %v: held Harbinger priced %v (ok %v), want mana value %d", own, cost, ok, want)
		}
	}
}

var landOrdersIIM = [][]string{
	{"Island", "Island", "Mountain"}, {"Island", "Mountain", "Island"}, {"Mountain", "Island", "Island"},
}
