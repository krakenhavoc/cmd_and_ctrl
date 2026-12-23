package game

import "testing"

// autotap_tap19_rider_fund_test.go — #7424. A rider land's mana (Path
// of Ancestry's scry) that a costed plan books to fund another source's
// cost (Arcum's Astrolabe's {1}) pays that cost. No rider fires on a
// mana ability's own cost (mana_spend_rider.go), and the solver books a
// rider source there like any other; the executor passed over the
// named token, paid the Astrolabe from the pool as a whole, spent the
// Haven's snow {C} and was refused with "insufficient mana".

// Seed 104500 game 0, round 10: Faceless Haven's {S}{S}{S} with the
// Haven ({T}: {C}, snow), Snowfield Sinkhole (snow, {W} or {B}), Arcum's
// Astrolabe (snow, "{1}, {T}: Add one mana of any color") and Path of
// Ancestry (not snow, its mana carries a spend rider). Path's {W} funds
// the Astrolabe, and the other three make the three snow mana.
func TestAutoTapSpendsARiderLandsManaOnTheFilterItFunds(t *testing.T) {
	withTwinTrigger()
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	haven := pushIntrinsicPermanent(g, p, "Test Haven", "Snow Land",
		[]ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "{T}: Add {C}"}}, nil)
	sinkhole := pushIntrinsicPermanent(g, p, "Test Sinkhole", "Snow Land — Plains Swamp",
		[]ManaAbilityShape{{TapCost: true, Produced: "{W|B}", Label: "{T}: Add {W} or {B}"}}, nil)
	astrolabe := pushIntrinsicPermanent(g, p, "Test Astrolabe", "Snow Artifact",
		[]ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W|U|B|R|G}", Label: "{1}, {T}: Add one mana of any color"}}, nil)
	path := pushIntrinsicPermanent(g, p, "Rider Land", "Land",
		[]ManaAbilityShape{{TapCost: true, Produced: "{W|B}", SpendRiders: []ManaSpendRider{twinRider()}, Label: "{T}: Add {W} or {B}"}}, nil)
	spell := pushHandSpell(p, "Snow Spell", "Sorcery", "{S}{S}{S}")

	castHeld(t, g, p, spell)
	for _, c := range []struct {
		name   string
		tapped bool
	}{
		{"Haven", tappedForTest(g, haven)}, {"Sinkhole", tappedForTest(g, sinkhole)},
		{"Astrolabe", tappedForTest(g, astrolabe)}, {"Path", tappedForTest(g, path)},
	} {
		if !c.tapped {
			t.Errorf("%s stayed untapped; all four pay {S}{S}{S}", c.name)
		}
	}
	for _, tok := range g.StackMeta[spell].Paid.Mana {
		if tok.Source == path {
			t.Errorf("the spell was paid with Path's non-snow mana %+v; it funds the Astrolabe", tok)
		}
	}
	if len(p.ManaPool) != 0 {
		t.Errorf("pool after the cast = %+v, want empty", p.ManaPool)
	}
}
