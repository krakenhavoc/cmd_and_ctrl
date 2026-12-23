package game

import (
	"errors"
	"testing"
)

// autotap_tapaudit17_test.go — tapaudit17: a Spirit Guide cast as a
// spell is on the stack by the time its cost is paid (CR 601.2a, then
// CR 601.2g and 601.2h), so its own "Exile this card from your hand:
// Add {R}" is not a source for that payment. The audit's tables
// (ta17k decks, seeds 97000–98799) offered Cast Elvish Spirit Guide
// and Cast Simian Spirit Guide beside two lands eight times; each cast
// was refused with "card instance not found in zone", after the
// auto-tap had already exiled the Guide.

func guideCard(t *testing.T, g *Game, p *Player, name string) (Card, ParsedCost) {
	t.Helper()
	id := seedSpiritGuide(p, name, "{R}")
	for _, c := range p.Hand.Cards {
		if c.InstanceID == id {
			return c, costFor(t, c.ManaCost)
		}
	}
	t.Fatalf("%s is not in hand", name)
	return Card{}, ParsedCost{}
}

// The board: two Mountains and Simian Spirit Guide {2}{R}. The move
// list's probe must not count the Guide for its own cast, and the cast
// is refused before anything is spent: the Guide stays in hand.
func TestAutoTapDoesNotPayASpiritGuideWithItself(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	guide, cost := guideCard(t, g, p, "Simian Spirit Guide")

	var ok bool
	g.ReadSnapshot(func() {
		ok = g.AutoTapTopUpForEffectExcluding(p.ID, cost, 0, ManaSpendForCast(guide).PaidBy(p.ID), nil)
	})
	if ok {
		t.Error("the affordability probe pays Simian Spirit Guide {2}{R} with two Mountains and the Guide itself")
	}
	err := g.CastSpell(p.ID, guide.InstanceID, CastSpellParams{Strict: true, AutoTap: true})
	if !errors.Is(err, ErrInsufficientMana) {
		t.Errorf("cast with two Mountains: err = %v, want insufficient mana", err)
	}
	if !p.Hand.Contains(guide.InstanceID) {
		t.Error("the refused cast spent the Guide out of hand")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("the refused cast left %d mana floating", n)
	}
}

// With three Mountains it is cast, paid by the lands.
func TestAutoTapCastsASpiritGuideFromThreeLands(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	for range 3 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	}
	guide, _ := guideCard(t, g, p, "Simian Spirit Guide")
	if err := g.CastSpell(p.ID, guide.InstanceID, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast with three Mountains: %v", err)
	}
	if !onStack(g, guide.InstanceID) {
		t.Error("Simian Spirit Guide is not on the stack")
	}
}

// Guard: ANOTHER Spirit Guide in hand still pays. Two Mountains and a
// second Guide's exile pay the first Guide's {2}{R}.
func TestAutoTapPaysASpiritGuideWithAnotherGuide(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	other, _ := guideCard(t, g, p, "Simian Spirit Guide")
	guide, _ := guideCard(t, g, p, "Simian Spirit Guide")
	if err := g.CastSpell(p.ID, guide.InstanceID, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast with two Mountains and a second Guide: %v", err)
	}
	if !onStack(g, guide.InstanceID) {
		t.Error("the cast Guide is not on the stack")
	}
	if p.Hand.Contains(other.InstanceID) {
		t.Error("the second Guide was not exiled for the {R}")
	}
}
