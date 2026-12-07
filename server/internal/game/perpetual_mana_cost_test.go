package game

import (
	"encoding/json"
	"slices"
	"testing"
)

// perpetual_mana_cost_test.go — S82 GAP8 seam S8-01 (#6479): a perpetual set
// mana cost and incorporate, read as the card's mana cost, mana value, cast
// price and colours in every zone; and the perpetual loss of one own ability.

func TestIncorporateManaCostSumsGenericAndKeepsSymbols(t *testing.T) {
	cases := []struct{ a, b, want string }{
		{"{2}{U}", "{1}{G}", "{3}{U}{G}"},
		{"{X}{R}", "{R}", "{X}{R}{R}"},
		{"", "{U}", "{U}"},
		{"{B}", "{1}{B}", "{1}{B}{B}"},
		{"{0}", "{U}", "{U}"},
		{"{W/U}", "{2}", "{2}{W/U}"},
	}
	for _, c := range cases {
		if got := incorporateManaCost(c.a, c.b); got != c.want {
			t.Errorf("incorporate %q into %q = %q, want %q", c.b, c.a, got, c.want)
		}
	}
}

func TestPerpetualIncorporateChangesCostValueAndColoursInHand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := spellInHand(t, g, me, "Test Bear", "Creature — Bear", "{2}{U}")
	perpetuallyForTest(t, g, id, IncorporateMod("{1}{G}"))
	c := lookupForTest(t, g, id)
	if got := c.CurrentManaCost(); got != "{3}{U}{G}" {
		t.Errorf("mana cost %q, want {3}{U}{G}", got)
	}
	if c.ManaCost != "{2}{U}" {
		t.Errorf("printed ManaCost %q changed: a copy must copy the printed cost (CR 707.2)", c.ManaCost)
	}
	if mv := c.ManaValue(); mv != 5 {
		t.Errorf("mana value %d, want 5", mv)
	}
	if got := c.EffectiveColors(); !slices.Equal(got, []string{"U", "G"}) {
		t.Errorf("colours %v, want [U G]", got)
	}
	if got := c.Effective().Colors; !slices.Equal(got, []string{"U", "G"}) {
		t.Errorf("Effective colours %v, want [U G]", got)
	}
	if got := priceOf(t, g, me, id, CastSpellParams{}); got.ManaValue() != 5 || got.Generic != 3 || len(got.Required) != 2 {
		t.Errorf("cast price %+v, want {3}{U}{G}", got)
	}
}

func TestPerpetualIncorporateAddsToAStampedColourList(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := spellInHand(t, g, me, "Test Bolt", "Instant", "{R}")
	g.WithWriteLock(func() {
		me.Hand.Cards[len(me.Hand.Cards)-1].Colors = []string{"R"}
	})
	perpetuallyForTest(t, g, id, IncorporateMod("{U}"))
	if got := lookupForTest(t, g, id).EffectiveColors(); !slices.Equal(got, []string{"R", "U"}) {
		t.Errorf("colours %v, want [R U]", got)
	}
}

// Thought Partition: "it perpetually becomes white and its mana cost
// perpetually becomes {5}". The cost's colour is none; the layer-5 white
// applies on top of it.
func TestPerpetualSetManaCostAndColour(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := spellInHand(t, g, me, "Test Drake", "Creature — Drake", "{1}{U}{U}")
	perpetuallyForTest(t, g, id, SetColorsMod("W"), SetManaCostMod("{5}"))
	c := lookupForTest(t, g, id)
	if got := c.CurrentManaCost(); got != "{5}" {
		t.Errorf("mana cost %q, want {5}", got)
	}
	if mv := c.ManaValue(); mv != 5 {
		t.Errorf("mana value %d, want 5", mv)
	}
	if got := c.EffectiveColors(); !slices.Equal(got, []string{"W"}) {
		t.Errorf("colours %v, want [W]", got)
	}
	if got := priceOf(t, g, me, id, CastSpellParams{}); got.ManaValue() != 5 || got.Generic != 5 || len(got.Required) != 0 {
		t.Errorf("cast price %+v, want {5}", got)
	}
}

func TestPerpetualSetManaCostAloneMakesTheCardTheCostsColour(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := spellInHand(t, g, me, "Test Drake", "Creature — Drake", "{1}{U}{U}")
	perpetuallyForTest(t, g, id, SetManaCostMod("{5}"))
	if got := lookupForTest(t, g, id).EffectiveColors(); len(got) != 0 {
		t.Errorf("colours %v, want none: the cost {5} has no colour", got)
	}
	// A later incorporate adds to the set cost.
	perpetuallyForTest(t, g, id, IncorporateMod("{B}"))
	c := lookupForTest(t, g, id)
	if got := c.CurrentManaCost(); got != "{5}{B}" {
		t.Errorf("mana cost %q, want {5}{B}", got)
	}
	if got := c.EffectiveColors(); !slices.Equal(got, []string{"B"}) {
		t.Errorf("colours %v, want [B]", got)
	}
}

// The change follows the card onto the battlefield: the layer pass starts
// from the same baseline.
func TestPerpetualIncorporateOnTheBattlefield(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].ManaCost = "{1}{G}"
			}
		}
	})
	perpetuallyForTest(t, g, bear, IncorporateMod("{W}"))
	c := lookupForTest(t, g, bear)
	if got := c.EffectiveColors(); !slices.Equal(got, []string{"G", "W"}) {
		t.Errorf("colours on the battlefield %v, want [G W]", got)
	}
	if mv := c.ManaValue(); mv != 3 {
		t.Errorf("mana value %d, want 3", mv)
	}
}

func TestPerpetualManaCostModsAreCheckedAndPersist(t *testing.T) {
	if !PerpetualModKindAllowed(ModSetManaCost) || !PerpetualModKindAllowed(ModIncorporate) || !PerpetualModKindAllowed(ModLoseOwnAbility) {
		t.Fatal("an S8-01 kind is not a perpetual kind")
	}
	for _, m := range []Mod{{Kind: ModSetManaCost}, {Kind: ModIncorporate, Text: "{Q}"}, LoseOwnAbilityMod("static", 0)} {
		if perpetualModProblem(m) == "" {
			t.Errorf("mod %+v was accepted", m)
		}
	}
	if p := perpetualModProblem(LoseOwnAbilityMod(AbilitySlotTriggered, 0)); p != "" {
		t.Errorf("a triggered-row loss refused: %s", p)
	}
	raw, err := json.Marshal(PerpetualMod{Mod: IncorporateMod("{1}{G}"), Timestamp: 7})
	if err != nil {
		t.Fatal(err)
	}
	var back PerpetualMod
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back.Mod.Kind != ModIncorporate || back.Mod.Text != "{1}{G}" {
		t.Errorf("round trip %+v", back)
	}
	if u := unknownPerpetualKeys([]cardSnapshot{{Perpetual: []PerpetualMod{back, {Mod: SetManaCostMod("{5}")}}}}); len(u) != 0 {
		t.Errorf("restore refuses the S8-01 kinds: %v", u)
	}
}

// "It perpetually loses this ability" for one of the card's own rows is the
// layer-6 loseOwnAbility removal, applied on the battlefield from the card's
// record (Runeblade Raiser).
func TestPerpetualLossOfOneOwnRowIsLayer6OnTheBattlefield(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 2, 1)
	perpetuallyForTest(t, g, bear, LoseOwnAbilityMod(AbilitySlotTriggered, 0))
	c := lookupForTest(t, g, bear)
	want := OwnAbilityRemoval{Slot: AbilitySlotTriggered, Row: 0}
	if c.effective == nil || !slices.Contains(c.effective.RemovedOwnAbilities, want) {
		t.Fatalf("removed rows %+v, want %+v", c.effective, want)
	}
}
