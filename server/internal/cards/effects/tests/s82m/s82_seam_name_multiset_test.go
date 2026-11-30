package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_name_multiset_test.go — the S82 "name multiset search" group
// (#5458): Doubling Chant and Clarion Ultimatum, a library search limited
// to one card per named permanent sharing its name (CR 201.2a).

const (
	nmsChantOracle   = "be48877f-97b1-4a10-a618-cbc57515e617"
	nmsClarionOracle = "5fbd39e9-8736-4722-bb9b-6a7da8e47c84"
)

func TestS82SeamNameMultisetCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{nmsChantOracle: "Doubling Chant", nmsClarionOracle: "Clarion Ultimatum"} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func nmsLibrary(p *game.Player, typeLine string, names ...string) []uuid.UUID {
	var ids []uuid.UUID
	for _, n := range names {
		ids = append(ids, effectstest.B02TopOfLibrary(p, n, typeLine))
	}
	return ids
}

func nmsTapped(g *game.Game, id uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Tapped
		}
	}
	return false
}

func TestS82SeamDoublingChantFindsOneCreaturePerCreatureWithItsName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	bears := nmsLibrary(me, "Creature — Bear", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears")
	elf := nmsLibrary(me, "Creature — Elf Druid", "Llanowar Elves")[0]
	forest := nmsLibrary(me, "Basic Land — Forest", "Forest")[0]

	effectstest.CastCatalogSpell(t, g, "Doubling Chant", "Sorcery", nmsChantOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search")
	}
	for _, id := range c.SearchCards {
		if id == forest {
			t.Error("a Forest was offered: \"a creature card\", and no creature is named Forest")
		}
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{bears[0], bears[1], bears[2]}); err == nil {
		t.Fatal("three Grizzly Bears were taken for two")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{bears[0], bears[1], elf}); err != nil {
		t.Fatalf("two Bears and an Elf: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{bears[0], bears[1], elf} {
		if !g.Battlefield.Contains(id) {
			t.Fatal("a found creature is not on the battlefield")
		}
		if nmsTapped(g, id) {
			t.Error("Doubling Chant's finds entered tapped")
		}
	}
	if !me.Library.Contains(bears[2]) {
		t.Error("the third Bear left the library")
	}
}

func TestS82SeamDoublingChantMayFindNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	bear := nmsLibrary(me, "Creature — Bear", "Grizzly Bears")[0]
	effectstest.CastCatalogSpell(t, g, "Doubling Chant", "Sorcery", nmsChantOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, nil); err != nil {
		t.Fatalf("fail to find: %v", err)
	}
	if !me.Library.Contains(bear) {
		t.Error("a declined find left the library")
	}
}

func TestS82SeamClarionUltimatumChoosesFiveAndFindsTheirNamesTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	p1 := effectstest.B12Permanent(g, me.ID, "Plains", "Basic Land — Plains")
	p2 := effectstest.B12Permanent(g, me.ID, "Plains", "Basic Land — Plains")
	bearPerm := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	elfPerm := effectstest.B12Creature(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	island := effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	plains := nmsLibrary(me, "Basic Land — Plains", "Plains", "Plains", "Plains")
	bear := nmsLibrary(me, "Creature — Bear", "Grizzly Bears")[0]
	forest := nmsLibrary(me, "Basic Land — Forest", "Forest")[0]

	effectstest.CastCatalogSpell(t, g, "Clarion Ultimatum", "Sorcery", nmsClarionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || pick.ChooseMin != 5 || pick.ChooseMax != 5 || len(pick.ChooseCards) != 6 {
		t.Fatalf("pick %+v: want exactly five of my six permanents", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, p1, p2, bearPerm, elfPerm, island)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search")
	}
	for _, id := range c.SearchCards {
		if id == forest {
			t.Error("a Forest was offered: no chosen permanent is named Forest")
		}
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{plains[0], plains[1], plains[2]}); err == nil {
		t.Fatal("three Plains were taken for two chosen Plains")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{plains[0], plains[1], bear}); err != nil {
		t.Fatalf("two Plains and a Bear: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{plains[0], plains[1], bear} {
		if !g.Battlefield.Contains(id) {
			t.Fatal("a found card is not on the battlefield")
		}
		if !nmsTapped(g, id) {
			t.Error("a find entered untapped: \"onto the battlefield tapped\"")
		}
	}
}

// With five or fewer permanents, all of them are chosen: nothing to ask.
func TestS82SeamClarionUltimatumWithFewPermanentsSkipsTheChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Permanent(g, me.ID, "Plains", "Basic Land — Plains")
	nmsLibrary(me, "Basic Land — Plains", "Plains")
	effectstest.CastCatalogSpell(t, g, "Clarion Ultimatum", "Sorcery", nmsClarionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Error("asked to choose among one permanent")
	}
	if effectstest.SearchChoiceFor(g, me.ID) == nil {
		t.Error("no search for the Plains")
	}
}
