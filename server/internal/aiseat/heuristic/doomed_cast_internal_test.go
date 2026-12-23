package heuristic

import (
	"context"
	"testing"
)

// TestRaptorKeepsItsOwnCastsAlive pins judged44's judged-d1c33589-1332-s3
// (seed 7501510, round 9, lcc-ahoy-mateys, #7461): with
// Config.PriceDoomedCasts the bot does not cast Malcolm, Keen-Eyed
// Navigator (2/2) or Benthic Biomancer (1/1) into its own Marauding
// Raptor's 2 damage; off, it casts Malcolm.
func TestRaptorKeepsItsOwnCastsAlive(t *testing.T) {
	in := loadStrengthPosition(t, "judged-d1c33589-1332-s3")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	doomed := map[string]bool{"Cast Malcolm, Keen-Eyed Navigator": true, "Cast Benthic Biomancer": true}
	if got := pick(DefaultConfig()); doomed[got] {
		t.Errorf("the bot chose %q: Marauding Raptor kills it as it enters", got)
	}
	off := DefaultConfig()
	off.PriceDoomedCasts = false
	if got := pick(off); got != "Cast Malcolm, Keen-Eyed Navigator" {
		t.Errorf("switch off: the bot chose %q; the test no longer shows the difference", got)
	}
}

// doomedCastDelta charges only a creature the damage reaches.
func TestDoomedCastDeltaReadsToughness(t *testing.T) {
	in := loadStrengthPosition(t, "judged-d1c33589-1332-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	if d := st.enteringDamage(); d != 2 {
		t.Fatalf("entering damage %d, want Marauding Raptor's 2", d)
	}
	for _, name := range []string{"Malcolm, Keen-Eyed Navigator", "Benthic Biomancer", "Pitiless Plunderer", "Seafloor Oracle"} {
		c := handCard(t, st, name)
		got := p.doomedCastDelta(st, c)
		if want := c.Toughness <= 2; (got < 0) != want {
			t.Errorf("%s (toughness %d): delta %.2f, want charged %v", name, c.Toughness, got, want)
		}
	}
	tough := *handCard(t, st, "Benthic Biomancer")
	tough.Abilities = append(tough.Abilities, "indestructible")
	if p.doomedCastDelta(st, &tough) != 0 {
		t.Errorf("an indestructible creature is charged")
	}
	off := DefaultConfig()
	off.PriceDoomedCasts = false
	if NewWithConfig(off).doomedCastDelta(st, handCard(t, st, "Benthic Biomancer")) != 0 {
		t.Errorf("switch off: the cast is charged")
	}
}
