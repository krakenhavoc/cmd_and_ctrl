package testsp

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Plant a Sapling // Fully-Grown Treefolk (Mystery Booster 2 playtest),
// imported through the deck road and played through the engine.

const plantASaplingOracle = "9a847227-1b19-46a9-8f14-30b2eb0e78a4"

func plantASaplingRow() cards.Card {
	return cards.Card{
		ID:       uuid.New(),
		Name:     "Plant a Sapling // Fully-Grown Treefolk",
		Layout:   "transform",
		TypeLine: "Sorcery // Creature — Treefolk",
		OracleID: uuid.MustParse(plantASaplingOracle),
		CardFaces: []cards.CardFace{
			{Name: "Plant a Sapling", TypeLine: "Sorcery", ManaCost: "{G}", Colors: []string{"G"}},
			{Name: "Fully-Grown Treefolk", TypeLine: "Creature — Treefolk", ManaCost: "{G}", Power: "*", Toughness: "*", Colors: []string{"G"}},
		},
	}
}

func plantASaplingFind(g *game.Game, id uuid.UUID) (game.Card, game.ZoneKind) {
	for _, p := range g.Seats {
		for _, z := range []*game.Zone{p.Library, p.Hand, p.Graveyard} {
			if z == nil {
				continue
			}
			for _, c := range z.Cards {
				if c.InstanceID == id {
					return c, z.Kind
				}
			}
		}
	}
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c, game.ZoneBattlefield
		}
	}
	return game.Card{}, ""
}

// plantASaplingCast casts the card in me's hand for {G} and resolves the
// stack as far as it goes.
func plantASaplingCast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, face int) error {
	t.Helper()
	effectstest.FillPoolColored(me, "G", 1)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Face: face, Strict: true}); err != nil {
		return err
	}
	effectstest.PassPriorityAroundTable(t, g)
	return nil
}

// plantASaplingResolved casts Plant a Sapling, fetches the Forest and
// returns the card's ID, now back face up in the library.
func plantASaplingResolved(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.SeedSearchLibrary(me,
		effectstest.SearchTestLand("Forest", "Basic Land — Forest"),
		effectstest.SearchTestLand("Wastes Tower", "Land"),
		game.Card{Name: "Bear", TypeLine: "Creature — Bear"},
		game.Card{Name: "Bear", TypeLine: "Creature — Bear"})
	id := effectstest.ImportToHand(plantASaplingRow(), me)
	if err := plantASaplingCast(t, g, me, id, 0); err != nil {
		t.Fatalf("cast Plant a Sapling: %v", err)
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Forest")
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, id
}

func TestPlantASaplingIsRegisteredFull(t *testing.T) {
	for _, key := range []string{plantASaplingOracle, plantASaplingOracle + "#1"} {
		spec, ok := effects.Lookup(key)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Fatalf("%s: %+v", key, spec)
		}
	}
}

// The front face: a basic land to hand, then the spell goes into its
// owner's library transformed, never to the graveyard.
func TestPlantASaplingFetchesAndShufflesItselfInTransformed(t *testing.T) {
	g, me, id := plantASaplingResolved(t)
	forest := false
	for _, c := range me.Hand.Cards {
		if c.Name == "Forest" {
			forest = true
		}
	}
	if !forest {
		t.Fatal("the Forest is not in hand")
	}
	c, zone := plantASaplingFind(g, id)
	if zone != game.ZoneLibrary {
		t.Fatalf("Plant a Sapling is in %q, want the library", zone)
	}
	if !c.SleevedTransformed || c.ActiveFace != 1 || c.Name != "Fully-Grown Treefolk" || !c.IsCreature() {
		t.Fatalf("in the library: sleeved %v, face %d, %q", c.SleevedTransformed, c.ActiveFace, c.Name)
	}
	for _, ev := range g.Events {
		if ev.CardID == id && ev.NewZone == game.ZoneGraveyard {
			t.Fatal("the spell passed through the graveyard")
		}
	}
	// Hidden: nobody is told what the library card is.
	for _, p := range g.Seats {
		if c.IsKnownTo(p.ID) {
			t.Fatalf("the library card is known to %v", p.ID)
		}
	}
}

// Drawn, it is still the Treefolk; cast for {G}, its power and toughness are
// the lands its controller controls. It can't be cast as Plant a Sapling.
func TestPlantASaplingTreefolkIsCastFromHandAsTheBackFace(t *testing.T) {
	g, me, id := plantASaplingResolved(t)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, id); err != nil {
		t.Fatalf("draw it: %v", err)
	}
	c, zone := plantASaplingFind(g, id)
	if zone != game.ZoneHand || c.ActiveFace != 1 || c.Name != "Fully-Grown Treefolk" {
		t.Fatalf("in hand: zone %q, face %d, %q", zone, c.ActiveFace, c.Name)
	}
	if got := c.CastableFaces(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("castable faces %v, want just the back", got)
	}
	// Not without {G}, and not as a face it does not offer.
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("the Treefolk was cast with no mana")
	}
	effectstest.FillPoolColored(me, "G", 1)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Face: 2, Strict: true}); err == nil {
		t.Fatal("a face the card does not offer was cast")
	}
	effectstest.PushLands(g, me.ID, 3)
	if err := plantASaplingCast(t, g, me, id, 0); err != nil {
		t.Fatalf("cast the Treefolk: %v", err)
	}
	c, zone = plantASaplingFind(g, id)
	if zone != game.ZoneBattlefield || c.Name != "Fully-Grown Treefolk" {
		t.Fatalf("after the cast: zone %q, %q", zone, c.Name)
	}
	lands := 0
	for _, p := range g.Battlefield.Cards {
		if p.Controller == me.ID && p.IsLand() {
			lands++
		}
	}
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != lands || tough != lands || lands < 3 {
		t.Fatalf("P/T %d/%d, want %d/%d", p, tough, lands, lands)
	}
	effectstest.PushLands(g, me.ID, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != lands+2 || tough != lands+2 {
		t.Fatalf("with two more lands P/T %d/%d, want %d/%d", p, tough, lands+2, lands+2)
	}
	// It stays the Treefolk wherever it goes.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, id); err != nil {
		t.Fatalf("to the graveyard: %v", err)
	}
	if c, zone = plantASaplingFind(g, id); zone != game.ZoneGraveyard || c.ActiveFace != 1 || !c.IsCreature() {
		t.Fatalf("in the graveyard: zone %q, face %d", zone, c.ActiveFace)
	}
}

// A Plant a Sapling that was never transformed by its front face offers only
// that front face: the Treefolk can't be cast.
func TestPlantASaplingTreefolkCannotBeCastUntransformed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.ImportToHand(plantASaplingRow(), me)
	c, _ := plantASaplingFind(g, id)
	if got := c.CastableFaces(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("castable faces %v, want just the front", got)
	}
	effectstest.FillPoolColored(me, "G", 1)
	err := g.CastSpell(me.ID, id, game.CastSpellParams{Face: 1, Strict: true})
	if !errors.Is(err, game.ErrInvalidFace) {
		t.Fatalf("casting the untransformed back face: %v, want ErrInvalidFace", err)
	}
}

// With no basic land to find, the spell still goes into the library
// transformed.
func TestPlantASaplingFindingNothingStillShufflesItIn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.SeedSearchLibrary(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear"})
	id := effectstest.ImportToHand(plantASaplingRow(), me)
	if err := plantASaplingCast(t, g, me, id, 0); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if effectstest.SearchChoiceFor(g, me.ID) != nil {
		effectstest.AnswerSearchNamed(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	c, zone := plantASaplingFind(g, id)
	if zone != game.ZoneLibrary || !c.SleevedTransformed || c.ActiveFace != 1 {
		t.Fatalf("zone %q, sleeved %v, face %d", zone, c.SleevedTransformed, c.ActiveFace)
	}
}
