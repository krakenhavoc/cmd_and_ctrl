package game

import (
	"testing"

	"github.com/google/uuid"
)

// cast_amount_footprint_test.go — #8833 and #8838: what the new steps
// read and write, and when a changed source spares fixed damage.

func TestCastAmountSettlesToTheSpellsOwnNumber(t *testing.T) {
	g := newActiveGameWithSeats(t, 2)
	me := g.Seats[0].ID
	spell := uuid.New()
	g.lastKnownStack = map[uuid.UUID]lastKnownSpell{spell: {
		card: Card{InstanceID: spell, TypeLine: "Sorcery", ManaCost: "{2}{U}{R}", Colors: []string{"U", "R"}},
		item: StackItem{ID: spell, Kind: StackItemSpell, Controller: me}}}
	g.SpellsCastThisTurn = map[uuid.UUID]CastTally{me: {Total: 3, Noncreature: 2}}
	cast := &StackItem{Controller: me, Trigger: &TriggerContext{Event: Event{Kind: EventCast, Actor: me, CardID: spell}}}
	for _, c := range []struct {
		name    string
		item    *StackItem
		step    FootprintStep
		n       int
		nothing bool
		ok      bool
	}{
		{"mana value", cast, FootprintStep{Kind: FootprintLoseLife, N: 1, AmountFromCast: CastAmountManaValue}, 4, false, true},
		{"twice its colors", cast, FootprintStep{Kind: FootprintGainLife, N: 2, AmountFromCast: CastAmountColors}, 4, false, true},
		{"spells you cast", cast, FootprintStep{Kind: FootprintGainLife, N: 1, AmountFromCast: CastAmountSpellsYouCast}, 3, false, true},
		{"their noncreature spells", cast, FootprintStep{Kind: FootprintDamageCaster, N: 1, AmountFromCast: CastAmountNoncreatureTheyCast}, 2, false, true},
		{"a plain step", cast, FootprintStep{Kind: FootprintGainLife, N: 7}, 7, false, true},
		{"no spell", &StackItem{Controller: me}, FootprintStep{Kind: FootprintGainLife, N: 1, AmountFromCast: CastAmountManaValue}, 0, false, false},
		{"a step the amount can't scale", cast, FootprintStep{Kind: FootprintSurveil, N: 1, AmountFromCast: CastAmountManaValue}, 0, false, false},
		{"none", &StackItem{Controller: g.Seats[1].ID}, FootprintStep{Kind: FootprintGainLife, N: 1, AmountFromCast: CastAmountSpellsYouCast}, 0, true, true},
	} {
		s, nothing, ok := g.settleCastAmountLocked(c.item, c.step)
		if ok != c.ok || nothing != c.nothing || ok && s.N != c.n {
			t.Errorf("%s: N %d, nothing %v, ok %v, want %d, %v, %v", c.name, s.N, nothing, ok, c.n, c.nothing, c.ok)
		}
	}
}

// A spell whose color an effect set counts the color it has now.
func TestCastAmountColorsReadsASetColor(t *testing.T) {
	g := newActiveGameWithSeats(t, 2)
	spell := uuid.New()
	g.lastKnownStack = map[uuid.UUID]lastKnownSpell{spell: {
		card: Card{InstanceID: spell, TypeLine: "Sorcery", Colors: []string{"U", "R"}, stackColored: true, stackColors: []string{"G"}}}}
	item := &StackItem{Trigger: &TriggerContext{Event: Event{Kind: EventCast, CardID: spell}}}
	if n, ok := g.CastAmountForEffect(item, CastAmountColors); !ok || n != 1 {
		t.Errorf("colors = %d, %v, want 1", n, ok)
	}
}

// Fixed damage from a source another item changes in a way damage doesn't
// read, and the ways it does.
func TestDamageSourceSpared(t *testing.T) {
	me, src := uuid.New(), uuid.New()
	item := func(steps ...FootprintStep) *triggerAccess {
		a := newTriggerAccess(me)
		a.source, a.steps = src, steps
		return &a
	}
	bolt := func() *triggerAccess { return item(FootprintStep{Kind: FootprintDamageTargetPlayer, N: 3}) }
	menace := FootprintStep{Kind: FootprintKeywordOnSubject, PlainKeywords: true}
	for _, c := range []struct {
		name string
		a, b *triggerAccess
		want bool
	}{
		{"menace", item(menace), bolt(), true},
		{"a pump", item(FootprintStep{Kind: FootprintPumpSource, N: 1}), bolt(), true},
		{"a +1/+1 counter", item(FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne}), bolt(), true},
		{"lifelink", item(FootprintStep{Kind: FootprintKeywordOnSubject}), bolt(), false},
		{"a lifelink counter", item(FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: "lifelink"}), bolt(), false},
		{"exiled", item(FootprintStep{Kind: FootprintExileTargets}), bolt(), false},
		{"menace beside a draw too", item(menace), item(FootprintStep{Kind: FootprintDamageTargetPlayer, N: 3}, FootprintStep{Kind: FootprintDraw, N: 1}), false},
		{"another source", item(menace), func() *triggerAccess { b := bolt(); b.source = uuid.New(); return b }(), false},
		{"its own target", item(menace), func() *triggerAccess { b := bolt(); b.damageTargets = map[uuid.UUID]bool{src: true}; return b }(), false},
	} {
		if got := damageSourceSpared(c.a, c.b, src); got != c.want {
			t.Errorf("%s: spared %v, want %v", c.name, got, c.want)
		}
	}
	if PlainDamageKeywords([]string{"flying", "deathtouch"}) || PlainDamageKeywords(nil) || !PlainDamageKeywords([]string{"menace", "haste"}) {
		t.Error("PlainDamageKeywords reads deathtouch, or nothing, as plain, or menace and haste as not")
	}
}

func TestTargetDamageDeclaresADeathOnlyWhenItCanHappen(t *testing.T) {
	g := newActiveGameWithSeats(t, 2)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	src := Card{InstanceID: uuid.New(), Name: "Ship", TypeLine: "Artifact Creature — Vehicle", Power: 6, Toughness: 5, Owner: me, Controller: me}
	foe := Card{InstanceID: uuid.New(), Name: "Foe", TypeLine: "Creature — Bear", Power: 4, Toughness: 4, Owner: opp, Controller: opp}
	g.Battlefield.Cards = append(g.Battlefield.Cards, src, foe)
	for _, c := range []struct {
		n    int
		dies bool
	}{{3, false}, {4, true}} {
		a := newTriggerAccess(me)
		item := &StackItem{Controller: me, SourceCardID: src.InstanceID, Targets: []TargetRef{{Kind: TargetCard, ID: foe.InstanceID}}}
		if !g.addTargetDamageLocked(&a, item, c.n, []uuid.UUID{foe.InstanceID}) {
			t.Fatalf("%d damage: refused", c.n)
		}
		if a.emits[EventLTB] != c.dies || a.cards[opp] != c.dies || !a.writes[foe.InstanceID] {
			t.Errorf("%d damage: leaves %v, graveyard %v, written %v, want a death %v", c.n, a.emits[EventLTB], a.cards[opp], a.writes[foe.InstanceID], c.dies)
		}
	}
}
