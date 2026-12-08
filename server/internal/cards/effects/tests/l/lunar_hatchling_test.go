package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lunar_hatchling_test.go — S9-12: "Escape—{4}{G}{U}, Exile a land you
// control, Exile five other cards from your graveyard."

const lunarHatchlingOracle = "cb2c8ea9-c125-4742-a562-b693254152e5"

type hatchlingTable struct {
	g        *game.Game
	me       *game.Player
	hatch    uuid.UUID
	fuel     []uuid.UUID
	land     uuid.UUID
	creature uuid.UUID
}

func hatchlingSetup(t *testing.T, withLand bool) hatchlingTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	w := hatchlingTable{g: g, me: me}
	for i := range 5 {
		id := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Fuel " + string(rune('A'+i)), TypeLine: "Sorcery", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
		w.fuel = append(w.fuel, id)
	}
	if withLand {
		w.land = uuid.New()
		g.Battlefield.PushTop(game.Card{InstanceID: w.land, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	}
	w.creature = effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	w.hatch = effectstest.SeedGraveyardCard(t, g, "Lunar Hatchling", "Creature — Alien Beast", lunarHatchlingOracle)
	return w
}

func (w hatchlingTable) escape(exile []uuid.UUID) error {
	return w.g.CastSpell(w.me.ID, w.hatch, game.CastSpellParams{
		FromZone: "graveyard", AlternativeCost: "escape", AltCostIDs: w.fuel, ExilePermanentIDs: exile,
	})
}

func TestLunarHatchlingIsFull(t *testing.T) {
	spec, ok := effects.Lookup(lunarHatchlingOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Lunar Hatchling: registered %v, spec %+v", ok, spec)
	}
	offers := game.AlternativeCostsOfferedFromZone(lunarHatchlingOracle, game.ZoneGraveyard)
	if len(offers) != 1 || offers[0].Key != "escape" || offers[0].ExileFromGraveyard == nil ||
		offers[0].ExileFromGraveyard.Min != 5 || offers[0].ExilePermanents == nil {
		t.Fatalf("graveyard offers = %+v, want escape exiling five cards and a land", offers)
	}
}

func TestLunarHatchlingEscapesExilingALandAndFiveCards(t *testing.T) {
	w := hatchlingSetup(t, true)
	if err := w.escape([]uuid.UUID{w.land}); err != nil {
		t.Fatalf("escape with a land and five cards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, w.g)
	if !w.g.Battlefield.Contains(w.hatch) {
		t.Fatal("the escaped Hatchling is not on the battlefield")
	}
	if w.g.Battlefield.Contains(w.land) || !w.g.Exile.Contains(w.land) {
		t.Error("the land should have been exiled to pay the escape cost")
	}
	for _, id := range w.fuel {
		if !w.g.Exile.Contains(id) {
			t.Error("each of the five graveyard cards should have been exiled")
		}
	}
}

func TestLunarHatchlingRefusesAnEscapeWithoutTheLand(t *testing.T) {
	w := hatchlingSetup(t, true)
	if err := w.escape(nil); err == nil {
		t.Fatal("an escape that exiled no land was accepted")
	}
	if err := w.escape([]uuid.UUID{w.creature}); err == nil {
		t.Fatal("an escape that exiled a creature instead of a land was accepted")
	}
	if !w.me.Graveyard.Contains(w.hatch) {
		t.Error("a refused escape moved the card")
	}
}

func TestLunarHatchlingIsNotOfferedEscapeWithNoLand(t *testing.T) {
	w := hatchlingSetup(t, false)
	var payable bool
	w.g.ReadSnapshot(func() {
		c, _ := w.g.LookupCardForEffect(w.hatch)
		offers := game.AlternativeCostsOfferedFromZone(lunarHatchlingOracle, game.ZoneGraveyard)
		payable = w.g.AlternativeCostPayableLocked(w.me.ID, c.InstanceID, &offers[0])
	})
	if payable {
		t.Error("escape should not be payable while the caster controls no land")
	}
}
