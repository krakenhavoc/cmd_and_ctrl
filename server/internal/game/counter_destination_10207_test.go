package game

import "testing"

// #10207: a counter's event says where the countered card went
// (CounteredTo). At an
// Oathbreaker table a countered signature spell goes straight home
// (ADR 0249), so its one event, EventCounterSpell, is the only record
// of the move; before this it named no zone and the log could only say
// "X countered Y".
func TestACounteredSignatureSpellsEventNamesTheCommandZone(t *testing.T) {
	g := newOathbreakerTable(t)
	me := g.Seats[0]
	ob, sig := commandCards(t, me)
	addMana(me, 6)
	if err := g.CastSpell(me.ID, ob.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatal(err)
	}
	resolveTop(t, g)
	if err := g.CastSpell(me.ID, sig.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatal(err)
	}
	before := len(g.Events)
	var err error
	g.WithWriteLock(func() { err = g.CounterTargetForEffect(sig.InstanceID) })
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, ev := range g.Events[before:] {
		if ev.Kind != EventCounterSpell || ev.CardID != sig.InstanceID {
			continue
		}
		found = true
		if ev.CounteredTo != ZoneCommand {
			t.Errorf("counter event went to %q, want the command zone", ev.CounteredTo)
		}
		if ev.OldZone != "" || ev.NewZone != "" {
			t.Errorf("counter event carries zones %q → %q; the zone-keyed listeners must not see a counter", ev.OldZone, ev.NewZone)
		}
	}
	if !found {
		t.Fatal("no EventCounterSpell for the signature spell")
	}
}

// A plain counter still names the graveyard, where the card went.
func TestACounteredSpellsEventNamesTheGraveyard(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	spell := pushSpellFor(t, g, "Sorcery", me, me)
	before := len(g.Events)
	var err error
	g.WithWriteLock(func() { err = g.CounterTargetForEffect(spell) })
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range g.Events[before:] {
		if ev.Kind == EventCounterSpell && ev.CardID == spell {
			if ev.CounteredTo != ZoneGraveyard {
				t.Errorf("counter event went to %q, want the graveyard", ev.CounteredTo)
			}
			return
		}
	}
	t.Fatal("no EventCounterSpell for the spell")
}
