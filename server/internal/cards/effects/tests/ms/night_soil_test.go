package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const nightSoilOracle = "3165fe8f-52d7-40f7-bb14-8f4300a564e6"

func TestNightSoilIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(nightSoilOracle)
	if !ok {
		t.Fatal("Night Soil is not registered")
	}
	if spec.Name != "Night Soil" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func nightSoilGraveyard(p *game.Player, typeLines ...string) []uuid.UUID {
	var out []uuid.UUID
	for _, tl := range typeLines {
		c := game.NewCard("Dead "+tl, p.ID)
		c.TypeLine = tl
		p.Graveyard.PushTop(c)
		out = append(out, c.InstanceID)
	}
	return out
}

func nightSoilSaprolings(g *game.Game, owner uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.Name == "Saproling" {
			n++
		}
	}
	return n
}

func nightSoilInExile(g *game.Game, id uuid.UUID) bool {
	for _, c := range g.Exile.Cards {
		if c.InstanceID == id {
			return true
		}
	}
	return false
}

// CR 601.2h / 602.2b: two creature cards from one opponent's graveyard pay
// the cost; the Saproling is made.
func TestNightSoilExilesTwoCreatureCardsFromAnOpponentsGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	soil := effectstest.B12Push(g, me.ID, "Night Soil", "Enchantment", nightSoilOracle, 0, 0)
	theirs := nightSoilGraveyard(opp, "Creature — Bear", "Creature — Elf")
	effectstest.FloatMana(t, g, me, "{C}")
	effectstest.B16Activate(t, g, me.ID, soil, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: theirs})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range theirs {
		if !nightSoilInExile(g, id) {
			t.Error("a creature card named to the cost is not in exile")
		}
	}
	if n := nightSoilSaprolings(g, me.ID); n != 1 {
		t.Errorf("%d Saprolings, want 1", n)
	}
}

// Two creature cards split between two graveyards don't pay, a noncreature
// card doesn't, and one creature card per graveyard leaves it unpayable
// (CR 118.3).
func TestNightSoilRefusesASplitPayment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	soil := effectstest.B12Push(g, me.ID, "Night Soil", "Enchantment", nightSoilOracle, 0, 0)
	mine := nightSoilGraveyard(me, "Creature — Bear", "Instant")
	theirs := nightSoilGraveyard(opp, "Creature — Elf", "Sorcery")
	effectstest.FloatMana(t, g, me, "{C}")
	try := func(ids []uuid.UUID, what string) {
		t.Helper()
		if err := g.ActivateCatalogAbility(me.ID, soil, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: ids}); err == nil {
			t.Errorf("%s paid the cost", what)
		}
	}
	try([]uuid.UUID{mine[0], theirs[0]}, "a creature card from each of two graveyards")
	try([]uuid.UUID{theirs[0], theirs[1]}, "a creature card and a sorcery")
	try([]uuid.UUID{mine[0], mine[1]}, "a creature card and an instant")
	if n := nightSoilSaprolings(g, me.ID); n != 0 {
		t.Errorf("%d Saprolings after refused activations", n)
	}
	for _, id := range append(mine, theirs...) {
		if nightSoilInExile(g, id) {
			t.Error("a refused activation exiled a card")
		}
	}
}
