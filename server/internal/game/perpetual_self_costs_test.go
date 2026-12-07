package game

import (
	"testing"

	"github.com/google/uuid"
)

// perpetual_self_costs_test.go — S8-02 (S82 GAP8, #6479): an alternative or
// optional cost a card gains perpetually is offered for that card alone, and a
// graveyard or exile bundle's trigger works on the card that has it there.

const (
	selfFreeBundle     = "grant:test-self/free"
	selfOptionalBundle = "grant:test-self/optional"
	selfGraveBundle    = "grant:test-self/graveyard-watch"
)

func withSelfCostCatalog(t *testing.T) {
	t.Helper()
	prevAlt, prevOpt, prevGranted, prevGrantedOpt := CatalogSelfAlternativeCosts, CatalogSelfOptionalCosts, CatalogGrantedAlternativeCosts, CatalogGrantedOptionalCosts
	t.Cleanup(func() {
		CatalogSelfAlternativeCosts, CatalogSelfOptionalCosts = prevAlt, prevOpt
		CatalogGrantedAlternativeCosts, CatalogGrantedOptionalCosts = prevGranted, prevGrantedOpt
	})
	CatalogSelfAlternativeCosts = func(key string) []GrantedAlternativeCost {
		if key != selfFreeBundle {
			return nil
		}
		return []GrantedAlternativeCost{{Offer: AlternativeCost{Key: "test-self-free", Label: "Pay {0}", ManaCost: "{0}"}}}
	}
	CatalogSelfOptionalCosts = func(key string) []AdditionalCost {
		if key != selfOptionalBundle {
			return nil
		}
		return []AdditionalCost{{Key: "test-self-optional", ManaCost: "{1}", Label: "Optional {1}"}}
	}
	CatalogGrantedAlternativeCosts = func(string) []GrantedAlternativeCost { return nil }
	CatalogGrantedOptionalCosts = func(string) []GrantedOptionalCost { return nil }
}

func selfOfferKeys(offers []*AlternativeCost) map[string]bool {
	out := map[string]bool{}
	for _, o := range offers {
		if o != nil {
			out[o.Key] = true
		}
	}
	return out
}

func TestPerpetualSelfAlternativeCostIsOfferedForThatCardOnly(t *testing.T) {
	withSelfCostCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	granted := spellInHand(t, g, me, "Granted", "Creature — Bear", "{4}{B}")
	other := spellInHand(t, g, me, "Other", "Creature — Bear", "{4}{B}")
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(granted, "test", GrantAbilitiesMod(selfFreeBundle)); err != nil {
			t.Fatal(err)
		}
	})
	card, _ := g.LookupCardForEffect(granted)
	plain, _ := g.LookupCardForEffect(other)
	g.WithWriteLock(func() {
		if !selfOfferKeys(g.CastOffersForLocked(me.ID, card, ZoneHand, nil))["test-self-free"] {
			t.Error("the card that gained the cost is not offered it")
		}
		if selfOfferKeys(g.CastOffersForLocked(me.ID, plain, ZoneHand, nil))["test-self-free"] {
			t.Error("another card in the same hand is offered the cost")
		}
	})
	if got := priceOf(t, g, me, granted, CastSpellParams{AlternativeCost: "test-self-free"}); got.ManaValue() != 0 {
		t.Errorf("the claimed {0} costs mana value %d, want 0", got.ManaValue())
	}
	if got := priceOf(t, g, me, granted, CastSpellParams{}); got.ManaValue() != 5 {
		t.Errorf("the printed cost is mana value %d, want 5", got.ManaValue())
	}
}

func TestPerpetualSelfAlternativeCostIsNotAPermanentsOfferToOtherSpells(t *testing.T) {
	withSelfCostCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	perm := NewCard("Granted Permanent", me.ID)
	perm.TypeLine = "Creature — Bear"
	perm.Controller = me.ID
	g.Battlefield.PushTop(perm)
	spell := spellInHand(t, g, me, "Other", "Sorcery", "{2}{B}")
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(perm.InstanceID, "test", GrantAbilitiesMod(selfFreeBundle)); err != nil {
			t.Fatal(err)
		}
	})
	card, _ := g.LookupCardForEffect(spell)
	g.WithWriteLock(func() {
		if selfOfferKeys(g.CastOffersForLocked(me.ID, card, ZoneHand, nil))["test-self-free"] {
			t.Error("a permanent's perpetual self cost is offered to another spell")
		}
	})
}

func TestPerpetualSelfCostIsGoneAfterALaterAbilityLoss(t *testing.T) {
	withSelfCostCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	id := spellInHand(t, g, me, "Granted", "Creature — Bear", "{3}")
	g.WithWriteLock(func() {
		_ = g.PerpetuallyModifyForEffect(id, "test", GrantAbilitiesMod(selfFreeBundle))
		_ = g.PerpetuallyModifyForEffect(id, "test", Mod{Kind: ModLoseAllAbilities})
	})
	card, _ := g.LookupCardForEffect(id)
	g.WithWriteLock(func() {
		if selfOfferKeys(g.CastOffersForLocked(me.ID, card, ZoneHand, nil))["test-self-free"] {
			t.Error("a card that perpetually lost all abilities after the grant still has the cost")
		}
	})
}

func TestPerpetualSelfOptionalCostJoinsTheGrantedIndexSpace(t *testing.T) {
	withSelfCostCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	id := spellInHand(t, g, me, "Granted", "Instant", "{1}{U}")
	other := spellInHand(t, g, me, "Other", "Instant", "{1}{U}")
	g.WithWriteLock(func() {
		_ = g.PerpetuallyModifyForEffect(id, "test", GrantAbilitiesMod(selfOptionalBundle))
	})
	card, _ := g.LookupCardForEffect(id)
	plain, _ := g.LookupCardForEffect(other)
	g.WithWriteLock(func() {
		costs := g.OptionalCostsForCastLocked(me.ID, card)
		if len(costs) != 1 || costs[0].Key != "test-self-optional" || !costs[0].Granted || !costs[0].Optional {
			t.Fatalf("optional costs %+v, want the one granted test-self-optional", costs)
		}
		if n := len(g.OptionalCostsForCastLocked(me.ID, plain)); n != 0 {
			t.Errorf("another card has %d optional costs, want 0", n)
		}
	})
	if got := priceOf(t, g, me, id, CastSpellParams{OptionalCosts: []int{0}}); got.ManaValue() != 3 {
		t.Errorf("paying the optional {1} costs mana value %d, want 3", got.ManaValue())
	}
}

func TestPerpetualGraveyardBundleTriggerFiresFromTheGraveyardOnly(t *testing.T) {
	for _, tc := range []struct {
		name string
		zone func(g *Game) *Zone
		want int
	}{
		{"graveyard", func(g *Game) *Zone { return g.Seats[0].Graveyard }, 1},
		{"hand", func(g *Game) *Zone { return g.Seats[0].Hand }, 0},
		{"exile", func(g *Game) *Zone { return g.Exile }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			owner := g.Seats[0]
			var w zoneWatch
			withZoneTriggerCard(t, selfGraveBundle, []TriggeredAbility{w.ability(ZoneGraveyard, EventDrawCard)})
			c := Card{InstanceID: uuid.New(), Name: "Granted Card", TypeLine: "Creature — Test", Owner: owner.ID, Controller: owner.ID}
			c.Perpetual = []PerpetualMod{{Mod: GrantAbilitiesMod(selfGraveBundle), Timestamp: 1}}
			tc.zone(g).PushTop(c)
			// A card without the grant in the same zone is silent.
			tc.zone(g).PushTop(Card{InstanceID: uuid.New(), Name: "Plain Card", TypeLine: "Creature — Test", Owner: owner.ID})
			g.WithWriteLock(func() { g.EmitEvent(Event{Kind: EventDrawCard, Actor: owner.ID}) })
			if w.fired != tc.want {
				t.Fatalf("fired %d times from the %s, want %d", w.fired, tc.name, tc.want)
			}
			if tc.want == 1 && (w.seenSource.InstanceID != c.InstanceID || w.seenSource.Controller != owner.ID) {
				t.Errorf("the source handed to the trigger is %+v, want the granted card under its owner", w.seenSource.InstanceID)
			}
		})
	}
}

func TestExileGrantBundleTriggerFiresFromExile(t *testing.T) {
	g := newActiveGame(t)
	owner := g.Seats[0]
	const key = "grant:test-self/exile-watch"
	var w zoneWatch
	withZoneTriggerCard(t, key, []TriggeredAbility{w.ability(ZoneExile, EventBeginUpkeep)})
	c := Card{InstanceID: uuid.New(), Name: "Exiled Card", TypeLine: "Sorcery", Owner: owner.ID}
	g.Exile.PushTop(c)
	g.WithWriteLock(func() {
		g.EmitEvent(Event{Kind: EventBeginUpkeep, Actor: owner.ID})
		if w.fired != 0 {
			t.Fatalf("fired %d times before the grant", w.fired)
		}
		if !g.GrantAbilityToExiledCardForEffect(c.InstanceID, uuid.Nil, owner.ID, key) {
			t.Fatal("the grant did not land")
		}
		g.EmitEvent(Event{Kind: EventBeginUpkeep, Actor: owner.ID})
	})
	if w.fired != 1 {
		t.Fatalf("fired %d times after the grant, want 1", w.fired)
	}
}

func TestPerpetualSetCreatureTypesReplacesThePrintedOnesOffTheBattlefield(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := spellInHand(t, g, me, "Giant", "Creature — Giant Warrior", "{5}")
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(id, "test", SetCreatureTypesMod("Spirit")); err != nil {
			t.Fatal(err)
		}
	})
	c, _ := g.LookupCardForEffect(id)
	if !c.HasSubtype("Spirit") || c.HasSubtype("Giant") || c.HasSubtype("Warrior") {
		t.Errorf("in hand: Spirit %v, Giant %v, Warrior %v; want a Spirit only", c.HasSubtype("Spirit"), c.HasSubtype("Giant"), c.HasSubtype("Warrior"))
	}
}
