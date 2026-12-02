package game

import (
	"testing"

	"github.com/google/uuid"
)

// {L} (Keeper of the Crown, S82 #6479): one mana from a legendary source.

func legendaryTok(color string, legendary bool) ManaToken {
	k := ManaSourceLand
	if legendary {
		k |= ManaSourceLegendary
	}
	return ManaToken{Color: color, Source: uuid.New(), SourceKinds: k}
}

func TestLegendaryManaSymbolParsesAsASourceSlot(t *testing.T) {
	cost, err := ParseCost("{2}{L}")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(cost.Required) != 1 || !cost.Required[0].Legendary || !cost.Required[0].SourceOnly() || cost.Required[0].Snow {
		t.Fatalf("required %+v, want one {L} slot", cost.Required)
	}
	if got := cost.String(); got != "{2}{L}" {
		t.Errorf("String() = %q, want {2}{L}", got)
	}
	if got := cost.ManaValue(); got != 3 {
		t.Errorf("mana value %d, want 3", got)
	}
}

// Only mana from a legendary source pays an {L}, of any colour; snow
// mana or ordinary mana doesn't.
func TestLegendaryManaPaysOnlyAnLSlot(t *testing.T) {
	snowy := legendaryTok("G", false)
	snowy.SourceKinds |= ManaSourceSnow
	for _, c := range []struct {
		cost string
		pool []ManaToken
		want bool
	}{
		{"{L}", []ManaToken{legendaryTok("R", true)}, true},
		{"{L}", []ManaToken{legendaryTok("C", true)}, true},
		{"{L}", []ManaToken{legendaryTok("R", false)}, false},
		{"{L}", []ManaToken{snowy}, false},
		{"{2}{L}", []ManaToken{legendaryTok("G", false), legendaryTok("G", false), legendaryTok("G", true)}, true},
		{"{2}{L}", []ManaToken{legendaryTok("G", true), legendaryTok("G", false), legendaryTok("G", false)}, true},
		{"{2}{L}", []ManaToken{legendaryTok("G", false), legendaryTok("G", false), legendaryTok("G", false)}, false},
		// A legendary source's {G} still pays a {G}.
		{"{G}", []ManaToken{legendaryTok("G", true)}, true},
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

// The mint records the legendary supertype, and the auto-tapper books a
// legendary source for the {L}.
func TestAutoTapBooksALegendarySourceForL(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	plain := pushTreasures(g, me, 2)
	crowned := pushIntrinsicPermanent(g, me, "Crown Treasure", "Legendary Token Artifact — Treasure", treasureManaAbility(), nil)
	if k := manaSourceKindsOf(*findBattlefieldCard(g, crowned)); !k.Has(ManaSourceLegendary) {
		t.Fatalf("a legendary source's kinds %b lack ManaSourceLegendary", k)
	}
	if k := manaSourceKindsOf(*findBattlefieldCard(g, plain[0])); k.Has(ManaSourceLegendary) {
		t.Fatalf("a plain Treasure's kinds %b have ManaSourceLegendary", k)
	}
	plan, ok := g.AutoTapForCost(me.ID, costFor(t, "{1}{L}"), 0)
	if !ok || !containsID(plan, crowned) || len(plan) != 2 {
		t.Fatalf("{1}{L}: ok=%v plan=%v, want the legendary Treasure and one other", ok, plan)
	}
	if _, ok := g.AutoTapForCost(me.ID, costFor(t, "{L}{L}"), 0); ok {
		t.Error("{L}{L} planned with one legendary source")
	}
}
