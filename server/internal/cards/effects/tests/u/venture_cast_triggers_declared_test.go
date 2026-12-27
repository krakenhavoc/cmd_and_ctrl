package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestVentureCastTriggersAreDeclared (#8338): Varis, Silverymoon
// Ranger's once-a-turn cast trigger and Radiant Solar's enters trigger
// declare Ventures beside their Fires, so the bot prices the creature's
// cast with the ventures its hand sets off (venture_triggers.go).
func TestVentureCastTriggersAreDeclared(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         game.Purpose
	}{
		{"Varis, Silverymoon Ranger", "bd751b25-9ea7-4ce4-b532-48be281c6da9",
			game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsCreature, OncePerTurn: true, Ventures: 1}},
		{"Radiant Solar", "21a86dcd-03e3-409b-b214-5feed07db584",
			game.Purpose{Fires: game.FiresCreatureEnters, Ventures: 1}},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		n := 0
		for _, r := range s.Triggered {
			if r.Purpose.Ventures == 0 {
				continue
			}
			n++
			p := r.Purpose
			if p.Fires != c.want.Fires || p.CastSpells != c.want.CastSpells || p.OncePerTurn != c.want.OncePerTurn || p.Ventures != c.want.Ventures {
				t.Errorf("%s's row declares %+v, want %+v", c.name, p, c.want)
			}
		}
		if n != 1 {
			t.Errorf("%s declares Ventures on %d triggered rows, want 1", c.name, n)
		}
	}
}

// TestVenturesAcceptedOnCastAndEntersRows (#8338): a you_cast or
// creature_enters row may declare Ventures; an end-step row still may
// not.
func TestVenturesAcceptedOnCastAndEntersRows(t *testing.T) {
	refused := func(p game.Purpose) (bad bool) {
		defer func() { bad = recover() != nil }()
		effects.CheckPurpose("Test Card", "ability 0", effects.PurposeOnTriggered, p)
		return false
	}
	for _, f := range []game.TriggerFrequency{game.FiresYouCast, game.FiresCreatureEnters} {
		if refused(game.Purpose{Fires: f, Ventures: 1}) {
			t.Errorf("Ventures beside Fires %s was refused", f)
		}
	}
	if !refused(game.Purpose{Fires: game.FiresYourEndStep, Ventures: 1}) {
		t.Error("Ventures on an end-step row was accepted")
	}
}
