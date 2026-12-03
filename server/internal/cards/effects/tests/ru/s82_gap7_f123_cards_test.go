package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f123_cards_test.go — S82 GAP7 batch f123 (#6479): perpetual
// changes (seam S7-04), Edge of Eternities and Foundations Alchemy cards.

const (
	f123CandelaOracle  = "2db9e07f-d149-447a-b855-ef471274b326"
	f123KavaronOracle  = "00078ea3-0462-4a6e-b7b1-25fea012b2b7"
	f123PupaOracle     = "508be2d9-c896-4cbf-b574-2896769d7987"
	f123MarauderOracle = "3ad79bf0-f3dd-4433-b727-a3b285ea2412"
	f123DinaOracle     = "48636afb-e17a-4c7d-9e03-5a689acd4263"
)

func TestF123EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f123CandelaOracle: "Candela, Aegis of Adagia", f123KavaronOracle: "Kavaron Consumed",
		f123PupaOracle: "Mutable Pupa", f123MarauderOracle: "Network Marauder", f123DinaOracle: "Dina, Flesh Sower",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f123Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f123Put(z *game.Zone, c game.Card, owner uuid.UUID) uuid.UUID {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = owner, owner
	z.PushTop(c)
	return c.InstanceID
}

func f123Empty(me *game.Player) {
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
}

func f123Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	if z := g.FindCardZoneForEffect(id); z != nil {
		return z.Kind
	}
	return ""
}

// --- Dina, Flesh Sower -------------------------------------------------------

func TestF123DinaGrowsPerpetuallyOnLifeGainAndGivesItsPowerWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f123Empty(me)
	dina := effectstest.B12Push(g, me.ID, "Dina, Flesh Sower", "Legendary Creature — Dryad Cleric", f123DinaOracle, 1, 1)
	for i := 1; i <= 2; i++ {
		effectstest.GainLifeNow(t, g, dina, me, 1)
		effectstest.PassPriorityAroundTable(t, g)
		if c := f123Card(g, dina); c.CurrentPower() != 1+i || c.CurrentToughness() != 1+i {
			t.Fatalf("after %d gains Dina is %d/%d, want %d/%d", i, c.CurrentPower(), c.CurrentToughness(), 1+i, 1+i)
		}
	}
	// A hand without a creature card asks nothing.
	f123Put(me.Hand, game.Card{Name: "Shock", TypeLine: "Instant"}, me.ID)
	elf := f123Put(me.Hand, game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1}, me.ID)
	bear := f123Put(me.Hand, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, me.ID)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, dina); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no choose-cards prompt")
	}
	if len(pick.ChooseCards) != 2 || !slices.Contains(pick.ChooseCards, elf) || !slices.Contains(pick.ChooseCards, bear) {
		t.Fatalf("offered %v, want the two creature cards", pick.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, elf)
	effectstest.PassPriorityAroundTable(t, g)
	c := f123Card(g, elf)
	if c.CurrentPower() != 4 || c.CurrentToughness() != 4 || !slices.Contains(c.Effective().Abilities, "trample") {
		t.Errorf("the chosen card is %d/%d with %v, want 4/4 with trample", c.CurrentPower(), c.CurrentToughness(), c.Effective().Abilities)
	}
	if o := f123Card(g, bear); o.CurrentPower() != 2 || slices.Contains(o.Effective().Abilities, "trample") {
		t.Error("the other creature card changed")
	}
}

// --- Kavaron Consumed --------------------------------------------------------

func TestF123KavaronConsumedMakesAFourFourHasteArtifactCreatureThenSacrificesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f123Empty(me)
	elf := f123Put(me.Hand, game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1}, me.ID)
	f123Put(me.Hand, game.Card{Name: "Shock", TypeLine: "Instant"}, me.ID)
	effectstest.CastCatalogSpell(t, g, "Kavaron Consumed", "Sorcery", f123KavaronOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt")
	}
	if len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != elf {
		t.Fatalf("offered %v, want only the creature card", pick.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, elf)
	effectstest.PassPriorityAroundTable(t, g)
	c := f123Card(g, elf)
	if f123Zone(g, elf) != game.ZoneBattlefield || !c.IsArtifact() || !c.IsCreature() || c.CurrentPower() != 4 || c.CurrentToughness() != 4 || !slices.Contains(c.Effective().Abilities, "haste") {
		t.Fatalf("on the battlefield: %s artifact=%v %d/%d %v", f123Zone(g, elf), c.IsArtifact(), c.CurrentPower(), c.CurrentToughness(), c.Effective().Abilities)
	}
	for g.Turn.Step != game.StepEnd {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if z := f123Zone(g, elf); z != game.ZoneGraveyard {
		t.Fatalf("at the end step it is in %s, want the graveyard", z)
	}
	if c := f123Card(g, elf); c.CurrentPower() != 4 || !slices.Contains(c.Effective().Types, "Artifact") {
		t.Errorf("the change did not stay: %d, types %v", c.CurrentPower(), c.Effective().Types)
	}
}

func TestF123KavaronConsumedMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f123Empty(me)
	elf := f123Put(me.Hand, game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1}, me.ID)
	effectstest.CastCatalogSpell(t, g, "Kavaron Consumed", "Sorcery", f123KavaronOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if z := f123Zone(g, elf); z != game.ZoneHand {
		t.Errorf("a declined put left the card in %s", z)
	}
}

// --- Network Marauder --------------------------------------------------------

func TestF123NetworkMarauderGrowsArtifactCreatureAndSpacecraftCardsYouOwn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.M3cb1Opponent(g)
	f123Empty(me)
	robot := f123Put(me.Hand, game.Card{Name: "Robot", TypeLine: "Artifact Creature — Robot", Power: 2, Toughness: 2}, me.ID)
	ship := f123Put(me.Library, game.Card{Name: "Ship", TypeLine: "Artifact — Spacecraft", Power: 0, Toughness: 0}, me.ID)
	bear := f123Put(me.Hand, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, me.ID)
	rock := f123Put(me.Graveyard, game.Card{Name: "Sol Ring", TypeLine: "Artifact"}, me.ID)
	theirs := f123Put(opp.Hand, game.Card{Name: "Their Robot", TypeLine: "Artifact Creature — Robot", Power: 2, Toughness: 2}, opp.ID)
	marauder := effectstest.CastCatalogSpell(t, g, "Network Marauder", "Artifact Creature — Robot Pirate", f123MarauderOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if c := f123Card(g, robot); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("the artifact creature card is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
	if n := len(f123Card(g, ship).Perpetual); n != 1 {
		t.Errorf("the Spacecraft card has %d changes, want 1", n)
	}
	for name, id := range map[string]uuid.UUID{"a Bear": bear, "a plain artifact": rock, "an opponent's robot": theirs} {
		if n := len(f123Card(g, id).Perpetual); n != 0 {
			t.Errorf("%s changed (%d)", name, n)
		}
	}
	if n := len(f123Card(g, marauder).Perpetual); n != 1 {
		t.Errorf("Network Marauder itself has %d changes, want 1", n)
	}
}

func TestF123NetworkMarauderTriggersOnAnotherArtifactOfManaValueThreeOrMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f123Empty(me)
	effectstest.B12Push(g, me.ID, "Network Marauder", "Artifact Creature — Robot Pirate", f123MarauderOracle, 1, 2)
	robot := f123Put(me.Hand, game.Card{Name: "Robot", TypeLine: "Artifact Creature — Robot", Power: 2, Toughness: 2}, me.ID)
	small := effectstest.CastCatalogSpell(t, g, "Cheap Rock", "Artifact", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	_ = small
	if n := len(f123Card(g, robot).Perpetual); n != 0 {
		t.Fatalf("a mana value 0 artifact triggered it (%d changes)", n)
	}
	big := game.Card{InstanceID: uuid.New(), Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(big)
	if err := g.CastSpell(me.ID, big.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f123Card(g, robot).Perpetual); n != 1 {
		t.Errorf("after a mana value 3 artifact entered the robot has %d changes, want 1", n)
	}
}

// --- Mutable Pupa ------------------------------------------------------------

func TestF123MutablePupaCopiesTheListedKeywordsOfAnEnteringCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f123Empty(me)
	pupa := effectstest.B12Push(g, me.ID, "Mutable Pupa", "Creature — Insect", f123PupaOracle, 1, 1)
	id := f123Put(me.Hand, game.Card{Name: "Dragon", TypeLine: "Creature — Dragon", Power: 2, Toughness: 2, Keywords: []string{"flying", "haste", "ward"}}, me.ID)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		// Evolve and the keyword copy trigger together: order them.
		effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	}
	ab := f123Card(g, pupa).Effective().Abilities
	if !slices.Contains(ab, "flying") || !slices.Contains(ab, "haste") {
		t.Errorf("Pupa has %v, want flying and haste", ab)
	}
	if slices.Contains(ab, "trample") || slices.Contains(ab, "ward") {
		t.Errorf("Pupa copied an unlisted or absent keyword: %v", ab)
	}
}

// --- Candela, Aegis of Adagia ------------------------------------------------

func TestF123CandelaReturnsACreatureAndItPerpetuallyGrows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f123Empty(me)
	bear := effectstest.B12Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Candela, Aegis of Adagia", "Legendary Artifact — Spacecraft", f123CandelaOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.PassUntilPickTarget(t, g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	effectstest.CloudDeckPickTargets(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if z := f123Zone(g, bear); z != game.ZoneHand {
		t.Fatalf("the bear is in %s, want the hand", z)
	}
	if c := f123Card(g, bear); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("the bear is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
}
