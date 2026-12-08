package game

import "testing"

// S9-15 (#6479), CR 107.3c: a free cast whose permission says what X is has
// that X whatever was announced, and a card with no X is untouched; without
// XIs the same free cast still locks X at 0 (CR 107.3b).
func TestPermissionXIsSetsXOnAFreeCast(t *testing.T) {
	if got := withPermissionX(Card{ManaCost: "{X}{R}"}, &CastPermission{XIs: 3}, CastSpellParams{}); got.XValue != 3 {
		t.Errorf("X = %d, want 3", got.XValue)
	}
	if got := withPermissionX(Card{ManaCost: "{X}{R}"}, &CastPermission{XIs: 3}, CastSpellParams{XValue: 7}); got.XValue != 3 {
		t.Errorf("an announced 7: X = %d, want 3", got.XValue)
	}
	if got := withPermissionX(Card{ManaCost: "{1}{R}"}, &CastPermission{XIs: 3}, CastSpellParams{}); got.XValue != 0 {
		t.Errorf("no X in the cost: X = %d, want 0", got.XValue)
	}
	if got := withPermissionX(Card{ManaCost: "{X}{R}"}, &CastPermission{}, CastSpellParams{XValue: 2}); got.XValue != 2 {
		t.Errorf("no XIs: X = %d, want the announced 2", got.XValue)
	}
	if got := withPermissionX(Card{ManaCost: "{X}{R}"}, nil, CastSpellParams{XValue: 2}); got.XValue != 2 {
		t.Errorf("no permission: X = %d, want the announced 2", got.XValue)
	}

	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	for _, tc := range []struct {
		xIs, want int
	}{{3, 3}, {0, 0}} {
		c := NewCard("X Spell", me.ID)
		c.TypeLine, c.ManaCost, c.Controller = "Sorcery", "{X}{R}", me.ID
		g.Exile.PushTop(c)
		g.GrantCastPermissionToCardsForEffect(CastPermission{
			Player: me.ID, Zone: ZoneExile, Duration: g.UntilEndOfTurnDuration(),
			Cost: "{0}", Timing: TimingFlash, CastOnly: true, XIs: tc.xIs, Label: "test",
		}, []Card{c})
		if err := g.CastSpell(me.ID, c.InstanceID, CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
			t.Fatalf("XIs %d: cast: %v", tc.xIs, err)
		}
		if item := g.StackMeta[c.InstanceID]; item == nil || item.XValue != tc.want {
			t.Fatalf("XIs %d: stack item %+v, want X %d", tc.xIs, item, tc.want)
		}
	}
}
