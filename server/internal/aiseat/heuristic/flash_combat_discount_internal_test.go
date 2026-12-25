package heuristic

import "testing"

// flash_combat_discount_internal_test.go pins #8218's
// Config.FlashHoldReleasesCombatDiscount (flash_combat_discount.go) on
// data91's seed 9191202, round 10: another seat attacks with six
// creatures, and Ancient Stone Idol is offered at {4} beside 4 untapped
// lands. With the switch the Idol is cast; off, the flash hold passes it
// for an end step that offers it at {10}.
func TestFlashHoldReleasesACombatOnlyDiscount(t *testing.T) {
	const idol = "Cast Ancient Stone Idol"
	in := loadStrengthPosition(t, "judged-57e8bf4e-1896-s3")
	if got := spareRockChose(t, in, DefaultConfig()); got != idol {
		t.Errorf("chose %q, want %q", got, idol)
	}
	off := DefaultConfig()
	off.FlashHoldReleasesCombatDiscount = false
	if got := spareRockChose(t, in, off); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the old hold's pass", got)
	}
}

// TestFlashCombatDiscountGuards is the guard: a discount the bot's mana
// pays past, or one outside combat, keeps the hold.
func TestFlashCombatDiscountGuards(t *testing.T) {
	in := loadStrengthPosition(t, "judged-57e8bf4e-1896-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	idx := -1
	for i := range in.Moves {
		if in.Moves[i].Label == "Cast Ancient Stone Idol" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no Idol cast on offer")
	}
	m := in.Moves[idx]
	card := st.castCard(decode[castParams](m.Params))
	if card == nil {
		t.Fatal("no Idol card in hand")
	}
	if !p.flashCombatDiscount(st, m, card) {
		t.Fatal("the Idol at {4} with 4 lands: want the discount read as combat-only")
	}
	cheap := *card
	cheap.ManaCost = "{4}"
	if p.flashCombatDiscount(st, m, &cheap) {
		t.Error("no discount (printed cost paid now): want the hold kept")
	}
	standing := *card
	standing.ManaCost = "{5}"
	if p.flashCombatDiscount(st, m, &standing) {
		t.Error("{1} off with six attackers is no discount per attacker: want the hold kept")
	}
	// Two attackers left, {2} off a printed {4} the bot's 4 lands pay.
	kept := 0
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.AttackingTarget != "" {
			if kept == 2 {
				c.AttackingTarget = ""
				continue
			}
			kept++
		}
	}
	payable := *card
	payable.ManaCost = "{4}"
	cost := *m.Cost
	cost.Mana = "{2}"
	m2 := m
	m2.Cost = &cost
	if p.flashCombatDiscount(st, m2, &payable) {
		t.Error("a discount whose printed cost the bot's 4 lands pay: want the hold kept")
	}
	cost.Mana = "{3}"
	if p.flashCombatDiscount(st, m2, &payable) {
		t.Error("{1} off: want the hold kept")
	}
	for i := range st.view.Battlefield.Cards {
		st.view.Battlefield.Cards[i].AttackingTarget = ""
	}
	if p.flashCombatDiscount(st, m, card) {
		t.Error("nothing attacking: want the hold kept")
	}
}
