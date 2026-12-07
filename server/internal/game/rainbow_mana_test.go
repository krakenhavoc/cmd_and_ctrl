package game

import (
	"testing"

	"github.com/google/uuid"
)

// {Z}, rainbow mana (S82 seam S8-19): one mana from any source that could
// add two or more colors of mana.

func rainbowTok(color string, rainbow bool) ManaToken {
	k := ManaSourceLand
	if rainbow {
		k |= ManaSourceRainbow
	}
	return ManaToken{Color: color, Source: uuid.New(), SourceKinds: k}
}

func TestRainbowManaSymbolParsesAsASourceSlot(t *testing.T) {
	cost, err := ParseCost("{4}{Z}")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(cost.Required) != 1 || !cost.Required[0].Rainbow || !cost.Required[0].SourceOnly() || cost.Required[0].Legendary {
		t.Fatalf("required %+v, want one {Z} slot", cost.Required)
	}
	if got := cost.String(); got != "{4}{Z}" {
		t.Errorf("String() = %q, want {4}{Z}", got)
	}
	if got := cost.ManaValue(); got != 5 {
		t.Errorf("mana value %d, want 5", got)
	}
	if got := formatRequirement(cost.Required[0]); got != "Z" {
		t.Errorf("formatRequirement = %q, want Z", got)
	}
}

// Only rainbow mana pays a {Z}, of any colour or colourless; legendary or
// ordinary mana doesn't.
func TestRainbowManaPaysOnlyAZSlot(t *testing.T) {
	legendary := rainbowTok("G", false)
	legendary.SourceKinds |= ManaSourceLegendary
	for _, c := range []struct {
		cost string
		pool []ManaToken
		want bool
	}{
		{"{Z}", []ManaToken{rainbowTok("R", true)}, true},
		{"{Z}", []ManaToken{rainbowTok("C", true)}, true},
		{"{Z}", []ManaToken{rainbowTok("R", false)}, false},
		{"{Z}", []ManaToken{legendary}, false},
		{"{1}{Z}", []ManaToken{rainbowTok("G", false), rainbowTok("G", true)}, true},
		{"{1}{Z}", []ManaToken{rainbowTok("G", true), rainbowTok("G", false)}, true},
		{"{1}{Z}", []ManaToken{rainbowTok("G", false), rainbowTok("G", false)}, false},
		{"{Z}{L}", []ManaToken{rainbowTok("G", true), legendary}, true},
		// A rainbow source's {G} still pays a {G}.
		{"{G}", []ManaToken{rainbowTok("G", true)}, true},
	} {
		cost, err := ParseCost(c.cost)
		if err != nil {
			t.Fatalf("parse %s: %v", c.cost, err)
		}
		var pool ManaPool
		pool.AddMana(c.pool...)
		if got := pool.CanPayFor(cost, 0, ManaSpendContext{}); got != c.want {
			t.Errorf("%s with %+v: payable %v, want %v", c.cost, c.pool, got, c.want)
		}
	}
}

// A source that could add two or more colours is rainbow: a Treasure, a
// card whose printed text makes two colours; a basic land and a colourless
// rock are not.
func TestCouldAddTwoOrMoreColors(t *testing.T) {
	for _, c := range []struct {
		name string
		card Card
		want bool
	}{
		{"Forest", Card{Name: "Forest", TypeLine: "Basic Land — Forest"}, false},
		{"Taiga", Card{Name: "Taiga", TypeLine: "Land — Mountain Forest"}, true},
		{"Sol Ring", Card{Name: "Sol Ring", TypeLine: "Artifact", ProducedMana: []string{"C"}}, false},
		{"Birds", Card{Name: "Birds", TypeLine: "Creature — Bird", ProducedMana: []string{"W", "U", "B", "R", "G"}}, true},
		{"Signet", Card{Name: "Signet", TypeLine: "Artifact", ProducedMana: []string{"C", "W"}}, false},
	} {
		if got := CouldAddTwoOrMoreColors(c.card); got != c.want {
			t.Errorf("%s: CouldAddTwoOrMoreColors = %v, want %v", c.name, got, c.want)
		}
	}
}

// The mint records a rainbow source, and the auto-tapper books one for the
// {Z} and leaves the single-colour Forest for the generic.
func TestAutoTapBooksARainbowSourceForZ(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	forest := pushForest(g, me)
	treasure := pushTreasures(g, me, 1)[0]
	if k := manaSourceKindsOf(*findBattlefieldCard(g, treasure)); !k.Has(ManaSourceRainbow) {
		t.Fatalf("a Treasure's kinds %b lack ManaSourceRainbow", k)
	}
	if k := manaSourceKindsOf(*findBattlefieldCard(g, forest)); k.Has(ManaSourceRainbow) {
		t.Fatalf("a Forest's kinds %b have ManaSourceRainbow", k)
	}
	plan, ok := g.AutoTapForCost(me.ID, costFor(t, "{1}{Z}"), 0)
	if !ok || !containsID(plan, treasure) || !containsID(plan, forest) {
		t.Fatalf("{1}{Z}: ok=%v plan=%v, want the Treasure and the Forest", ok, plan)
	}
	if _, ok := g.AutoTapForCost(me.ID, costFor(t, "{Z}{Z}"), 0); ok {
		t.Error("{Z}{Z} planned with one rainbow source")
	}
}
