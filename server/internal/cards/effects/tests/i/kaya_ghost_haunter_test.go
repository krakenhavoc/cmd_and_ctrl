package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const kayaGhostHaunterOracle = "a51c0803-cef7-4b8b-aaed-38ded8fae3bd"

func kayaGhostTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	kaya := effectstest.PushCatalogPermanent(g, me.ID, "Kaya, Ghost Haunter", "Legendary Planeswalker — Kaya", kayaGhostHaunterOracle, false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, kaya).Counters = map[string]int{game.CounterLoyalty: 3}
	})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	return g, me, opp, kaya, bear
}

func kayaHaunted(g *game.Game, id uuid.UUID) bool {
	var out bool
	g.WithWriteLock(func() { out = g.IsHauntedForEffect(id) })
	return out
}

// The 0: Kaya is exiled haunting the creature, and comes back when it
// leaves the battlefield, under its owner's control with fresh loyalty.
func TestKayaGhostHaunterHauntsUntilTheCreatureLeaves(t *testing.T) {
	g, me, _, kaya, bear := kayaGhostTable(t)
	if err := g.ActivateCatalogAbility(me.ID, kaya, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, kaya) {
		t.Fatalf("Kaya is in %q, want exile", effectstest.ZoneOf(g, kaya))
	}
	if !kayaHaunted(g, bear) {
		t.Fatal("the Bear is not haunted by Kaya")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	// It returns as a new object (CR 400.7).
	var c *game.Card
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if b := &g.Battlefield.Cards[i]; b.Name == "Kaya, Ghost Haunter" {
				c = b
			}
		}
	})
	if c == nil {
		t.Fatal("Kaya did not return to the battlefield after the Bear died")
	}
	if c.Controller != me.ID || c.Counters[game.CounterLoyalty] != 3 {
		t.Fatalf("Kaya returned with controller %v, loyalty %d; want mine, 3", c.Controller, c.Counters[game.CounterLoyalty])
	}
}

// hauntWithACard exiles a card from `p`'s graveyard haunting `creature`, as
// a haunt ability would.
func hauntWithACard(t *testing.T, g *game.Game, p *game.Player, creature uuid.UUID) uuid.UUID {
	t.Helper()
	ghost := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{InstanceID: ghost, Name: "Ghost", TypeLine: "Creature — Spirit", Owner: p.ID, Controller: p.ID})
		if !g.HauntForEffect(ghost, creature) {
			t.Fatal("haunt failed")
		}
	})
	return ghost
}

// The −1's emblem deals 3 damage to the owner of a haunted creature at each
// of your upkeeps.
func TestKayaGhostHaunterDamageEmblem(t *testing.T) {
	g, me, opp, kaya, bear := kayaGhostTable(t)
	if err := g.ActivateCatalogAbility(me.ID, kaya, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var emblems []game.EmblemView
	g.ReadSnapshot(func() { emblems = g.EmblemsForPlayer(me.ID) })
	if len(emblems) != 1 || emblems[0].Text != "At the beginning of your upkeep, this emblem deals 3 damage to the owner of target haunted creature." {
		t.Fatalf("emblems %+v", emblems)
	}
	hauntWithACard(t, g, me, bear)
	before := opp.Life
	effectstest.AdvanceToUpkeepOf(t, g, seatOf(g, me.ID))
	effectstest.PickTriggerTarget(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - opp.Life; got != 3 {
		t.Fatalf("the Bear's owner lost %d, want 3", got)
	}
}

// The −2's emblem takes control of a haunted creature for as long as it
// remains haunted.
func TestKayaGhostHaunterControlEmblem(t *testing.T) {
	g, me, opp, kaya, bear := kayaGhostTable(t)
	if err := g.ActivateCatalogAbility(me.ID, kaya, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var emblems []game.EmblemView
	g.ReadSnapshot(func() { emblems = g.EmblemsForPlayer(me.ID) })
	if len(emblems) != 1 || emblems[0].Label != "Kaya, Ghost Haunter emblem (control)" {
		t.Fatalf("emblems %+v", emblems)
	}
	ghost := hauntWithACard(t, g, me, bear)
	effectstest.AdvanceToUpkeepOf(t, g, seatOf(g, me.ID))
	effectstest.PickTriggerTarget(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, bear); c.Controller != me.ID {
		t.Fatal("the emblem did not take the haunted Bear")
	}
	// The haunting card leaves exile: the Bear is no longer haunted.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneExile}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, ghost); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if c := effectstest.LayeredCard(t, g, bear); c.Controller != opp.ID {
		t.Fatal("control outlived the haunting")
	}
}

func seatOf(g *game.Game, id uuid.UUID) int {
	for i, p := range g.Seats {
		if p.ID == id {
			return i
		}
	}
	return -1
}
