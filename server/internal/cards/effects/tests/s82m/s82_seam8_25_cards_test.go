package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_25_cards_test.go — S82 GAP8 seam S8-25 (#6479), batch g041: a
// card cast or played as though it were another card (game/cast_as.go),
// with the catalog pool installed as the server installs the real one.

const (
	s825Form     = "ffbaefad-4207-4d5e-bf35-d6e2ab079617"
	s825Richard  = "f2a71b45-85dd-448c-9dc0-6564b3411adf"
	s825Fourth   = "1b62005b-648e-4407-856a-525c19042706"
	s825Dakkon   = "43e77b55-b1bf-414e-aee9-bbff7377c13e"
	s825Mull     = "24d0f5e7-0d9e-4b76-900e-a7274e80312d"
	s825Forest   = "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6"
	s825Island   = "b2c6aa39-2d2a-459c-a555-fb48ba993373"
	s825Bears    = "14c8cad7-2b8d-4ac4-b2fe-1ba4d6eb0b06"
	s825Runeclaw = "runeclaw-bear-test"
)

func TestS825CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s825Form: "Form of the Mulldrifter", s825Richard: "Richard Garfield, Ph.D.",
		s825Fourth: "Fourth Stage of Magic Design", s825Dakkon: "Dakkon Blackblade Avatar",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func s825Pool(t *testing.T) {
	t.Helper()
	mull := s803Card(s825Mull, "Mulldrifter", "Creature — Elemental", "{4}{U}", 2, 2)
	mull.Keywords = []string{"flying"}
	forest := s803Card(s825Forest, "Forest", "Basic Land — Forest", "", 0, 0)
	forest.ProducedMana = []string{"G"}
	island := s803Card(s825Island, "Island", "Basic Land — Island", "", 0, 0)
	island.ProducedMana = []string{"U"}
	s803Install(t, mull, forest, island,
		s803Card(s825Bears, "Grizzly Bears", "Creature — Bear", "{1}{G}", 2, 2),
		s803Card(s825Runeclaw, "Runeclaw Bear", "Creature — Bear", "{1}{G}", 2, 2))
}

func s825Hand(g *game.Game, p *game.Player, name, typeLine, cost string, colors ...string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Colors: colors,
			Power: 3, Toughness: 3, PrintedPTKnown: true, Owner: p.ID, Controller: p.ID})
	})
	return id
}

func s825Where(g *game.Game, id uuid.UUID) (game.Card, game.ZoneKind) {
	var out game.Card
	var zone game.ZoneKind
	g.ReadSnapshot(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			zone = z.Kind
			for _, c := range z.Cards {
				if c.InstanceID == id {
					out = c
				}
			}
		}
	})
	return out, zone
}

func s825Choose(t *testing.T, g *game.Game, who uuid.UUID, name string) []string {
	t.Helper()
	open := s803NamePrompt(g, who)
	if open == nil {
		t.Fatal("no card-name prompt")
	}
	vocab := slices.Clone(open.NameVocabulary)
	if err := g.ResolveCardNameChoice(open.ID, who, name); err != nil {
		t.Fatalf("choose %q: %v (offered %v)", name, err, vocab)
	}
	return vocab
}

// --- Form of the Mulldrifter -------------------------------------------------

func TestS825FormOfTheMulldrifterDrawsTwoAsItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	effectstest.EnterFromHand(t, g, me.ID, "Form of the Mulldrifter", "Tribal Enchantment — Elemental", s825Form)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+2 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+2)
	}
}

func TestS825FormOfTheMulldrifterEvokesACreatureCardAsMulldrifter(t *testing.T) {
	s825Pool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Form of the Mulldrifter", "Tribal Enchantment — Elemental", s825Form, 0, 0)
	ogre := s825Hand(g, me, "Hill Giant", "Creature — Giant", "{3}{R}", "R")
	shock := s825Hand(g, me, "Shock", "Instant", "{R}", "R")
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, shock, game.SpecialActionCastAs, game.SpecialActionParams{}); err == nil {
		t.Error("a noncreature card was declared as Mulldrifter")
	}
	if err := g.PerformSpecialAction(me.ID, ogre, game.SpecialActionCastAs, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.B06AddMana(me, "U", "C", "C")
	hand := me.Hand.Size()
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{Strict: true, AlternativeCost: "evoke"}); err != nil {
		t.Fatalf("evoke as Mulldrifter: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g) // the spell
	effectstest.FrSettle(t, g)                // the enters and evoke triggers
	if me.Hand.Size() != hand-1+2 {
		t.Errorf("hand %d, want %d (cast one, drew two)", me.Hand.Size(), hand+1)
	}
	c, zone := s825Where(g, ogre)
	if zone != game.ZoneGraveyard || c.Name != "Hill Giant" {
		t.Errorf("after the evoke sacrifice the card is %q in %s, want its own Hill Giant in the graveyard", c.Name, zone)
	}
}

// --- Richard Garfield, Ph.D. ---------------------------------------------------

func TestS825RichardGarfieldCastsAsAnotherCardWithTheSameCostNeverTwice(t *testing.T) {
	s825Pool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Richard Garfield, Ph.D.", "Legendary Creature — Human Designer", s825Richard, 2, 2)
	elf := s825Hand(g, me, "Some Elf", "Creature — Elf", "{1}{G}", "G")
	elf2 := s825Hand(g, me, "Other Elf", "Creature — Elf", "{G}{1}", "G")
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, elf, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	if vocab := s825Choose(t, g, me.ID, "Runeclaw Bear"); !slices.Equal(vocab, []string{"Grizzly Bears", "Runeclaw Bear"}) {
		t.Errorf("vocabulary %v, want the two catalog cards costing {1}{G}", vocab)
	}
	effectstest.B06AddMana(me, "G", "C")
	if err := g.CastSpell(me.ID, elf, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, zone := s825Where(g, elf); zone != game.ZoneBattlefield || c.Name != "Runeclaw Bear" || c.Power != 2 {
		t.Fatalf("resolved as %q %d/%d in %s", c.Name, c.Power, c.Toughness, zone)
	}
	if err := g.PerformSpecialAction(me.ID, elf2, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	if vocab := s825Choose(t, g, me.ID, "Grizzly Bears"); slices.Contains(vocab, "Runeclaw Bear") {
		t.Errorf("Runeclaw Bear offered a second time: %v", vocab)
	}
}

func TestS825RichardGarfieldPlaysALandAsAnotherLand(t *testing.T) {
	s825Pool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Richard Garfield, Ph.D.", "Legendary Creature — Human Designer", s825Richard, 2, 2)
	swamp := s825Hand(g, me, "Swamp", "Basic Land — Swamp", "")
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, swamp, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	if vocab := s825Choose(t, g, me.ID, "Island"); slices.Contains(vocab, "Grizzly Bears") || slices.Contains(vocab, "Swamp") {
		t.Errorf("a land's vocabulary %v", vocab)
	}
	if err := g.CastSpell(me.ID, swamp, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	if c, zone := s825Where(g, swamp); zone != game.ZoneBattlefield || c.Name != "Island" {
		t.Fatalf("played as %q in %s", c.Name, zone)
	}
}

// --- Fourth Stage of Magic Design ---------------------------------------------

func TestS825FourthStageIsOncePerTurnAndNotForLands(t *testing.T) {
	s825Pool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Fourth Stage of Magic Design", "Enchantment", s825Fourth, 0, 0)
	elf := s825Hand(g, me, "Some Elf", "Creature — Elf", "{1}{G}", "G")
	elf2 := s825Hand(g, me, "Other Elf", "Creature — Elf", "{1}{G}", "G")
	swamp := s825Hand(g, me, "Swamp", "Basic Land — Swamp", "")
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, swamp, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err == nil {
		t.Error("a land was declared under Fourth Stage")
	}
	if err := g.PerformSpecialAction(me.ID, elf, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	s825Choose(t, g, me.ID, "Grizzly Bears")
	effectstest.B06AddMana(me, "G", "C")
	if err := g.CastSpell(me.ID, elf, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.PerformSpecialAction(me.ID, elf2, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err == nil {
		t.Error("a second cast as another card this turn was declared")
	}
}

// --- Dakkon Blackblade Avatar -------------------------------------------------

func TestS825DakkonAvatarPlaysAColoredCardAsARandomMatchingBasicLand(t *testing.T) {
	s825Pool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, s825Dakkon, 0, 0)
	blue := s825Hand(g, me, "Blue Spell", "Instant", "{U}", "U")
	artifact := s825Hand(g, me, "Colorless Thing", "Artifact", "{2}")
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, artifact, game.SpecialActionPlayAsBasicLand, game.SpecialActionParams{}); err == nil {
		t.Error("a colorless card was played as a land")
	}
	if err := g.PerformSpecialAction(me.ID, blue, game.SpecialActionPlayAsBasicLand, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	c, zone := s825Where(g, blue)
	if zone != game.ZoneBattlefield || c.Name != "Island" {
		t.Fatalf("played as %q in %s; want an Island (the only basic that makes blue)", c.Name, zone)
	}
	second := s825Hand(g, me, "Blue Spell 2", "Instant", "{U}", "U")
	if err := g.PerformSpecialAction(me.ID, second, game.SpecialActionPlayAsBasicLand, game.SpecialActionParams{}); err == nil {
		t.Error("a second land was played with no land drop left")
	}
}
