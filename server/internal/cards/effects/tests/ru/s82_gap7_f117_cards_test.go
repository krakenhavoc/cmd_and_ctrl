package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f117_cards_test.go — S82 GAP7 batch f117 (#6479): perpetual
// changes (seam S7-04): the Jumpstart 2021 and Bloomburrow cards.

const (
	f117ChargerOracle   = "28a92014-c911-4e64-9072-7f7d9c3d7544"
	f117BrawlerOracle   = "e942ac2b-eba2-46b2-b6c6-6f07883a3965"
	f117GuideOracle     = "06a2b72c-573c-46db-bc35-2429f696d026"
	f117HordemasterOrcl = "dcd91d2b-8cf2-411b-8fa1-e199590c8838"
)

func TestF117EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f117ChargerOracle: "Veteran Charger", f117BrawlerOracle: "Bramblearmor Brawler",
		f117GuideOracle: "Leaf-Leap Guide", f117HordemasterOrcl: "Marshland Hordemaster",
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

func f117Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func TestF117VeteranChargerPumpsAHandCreatureByTwoTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	bear := effectstest.HandCard(me, "Grizzly Bears", "Creature — Bear")
	effectstest.HandCard(me, "Shock", "Instant")
	effectstest.CastCatalogSpell(t, g, "Veteran Charger", "Creature — Centaur Soldier", f117ChargerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != bear {
		t.Fatalf("offered %v, want only the creature card", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f117Card(g, bear).PerpetualPTDelta(); dp != 2 || dt != 2 {
		t.Errorf("the chosen card's perpetual change is %+d/%+d, want +2/+2", dp, dt)
	}
}

func TestF117BramblearmorBrawlerGrowsLibraryCreaturesOnOpposingNoncreatureSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	n := len(g.Seats)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%n]
	effectstest.B12Push(g, me.ID, "Bramblearmor Brawler", "Creature — Raccoon Warrior", f117BrawlerOracle, 5, 5)
	bear := uuid.New()
	land := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: bear, Name: "Library Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: land, Name: "Library Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	// An opponent's creature spell does nothing; a noncreature spell does.
	oppCreature := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: oppCreature, Name: "Opp Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Keywords: []string{"flash"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	effectstest.B06AddMana(opp, "G", "G")
	if err := g.CastSpell(opp.ID, oppCreature, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if dp, _ := f117Card(g, bear).PerpetualPTDelta(); dp != 0 {
		t.Fatalf("a creature spell grew the library: %+d", dp)
	}
	spell := effectstest.HandSpell(opp, "Opp Instant", "Instant", "{R}")
	effectstest.B06AddMana(opp, "R")
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the instant: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f117Card(g, bear).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("the library creature's perpetual change is %+d/%+d, want +1/+1", dp, dt)
	}
	if dp, _ := f117Card(g, land).PerpetualPTDelta(); dp != 0 {
		t.Error("a land card in the library was changed")
	}
}

func TestF117LeafLeapGuideGrowsItselfAndTheNewCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	guide := effectstest.B12Push(g, me.ID, "Leaf-Leap Guide", "Creature — Frog Scout", f117GuideOracle, 1, 1)
	bear := effectstest.CastHoldCreature(t, g, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f117Card(g, guide).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("the Guide's perpetual change is %+d/%+d, want +1/+1", dp, dt)
	}
	if dp, dt := f117Card(g, bear).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("the new creature's perpetual change is %+d/%+d, want +1/+1", dp, dt)
	}
	// {1},{T}: return another target creature you control.
	effectstest.B06AddMana(me, "G")
	if err := g.ActivateCatalogAbility(me.ID, guide, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: guide}}}); err == nil {
		t.Error("the Guide returned itself")
	}
}

func TestF117MarshlandHordemasterGainsBattleCryPerLizardAndDrains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.CastCatalogSpell(t, g, "Marshland Hordemaster", "Creature — Lizard Warlock", f117HordemasterOrcl, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var master uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Marshland Hordemaster" {
			master = c.InstanceID
		}
	}
	if master == uuid.Nil {
		t.Fatal("the Hordemaster did not enter")
	}
	if got := len(f117Card(g, master).Perpetual); got != 1 {
		t.Fatalf("%d perpetual grants after entering, want 1 (battle cry)", got)
	}
	// Another Lizard entering adds a second battle cry.
	lizard := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: lizard, Name: "Cast Lizard", TypeLine: "Creature — Lizard", ManaCost: "{B}", Power: 1, Toughness: 1, Keywords: []string{"flash"}, Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "B")
	if err := g.CastSpell(me.ID, lizard, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(f117Card(g, master).Perpetual); got != 2 {
		t.Errorf("%d perpetual grants after a second Lizard, want 2", got)
	}
	// A Lizard you control dying drains an opponent.
	life, mine := opp.Life, me.Life
	effectstest.B18Kill(t, g, lizard)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 || me.Life != mine+1 {
		t.Errorf("life after a Lizard died: opponent %d (was %d), me %d (was %d)", opp.Life, life, me.Life, mine)
	}
}

const f117CollectorOracle = "508fcd20-b88e-4213-af83-57314861429d"

func TestF117ResourcefulCollectorMakesARandomGraveyardPermanentAFood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Resourceful Collector", "Creature — Raccoon Druid", f117CollectorOracle, 3, 3)
	food := effectstest.PushGraveyardCardTyped(me, "Old Food", "Artifact — Food")
	spell := effectstest.PushGraveyardCardTyped(me, "Lightning Bolt", "Instant")
	bear := effectstest.PushGraveyardCardTyped(me, "Grizzly Bears", "Creature — Bear")
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c := f117Card(g, bear)
	eff := c.Effective()
	hasType := func(xs []string, want string) bool {
		for _, x := range xs {
			if x == want {
				return true
			}
		}
		return false
	}
	if !hasType(eff.Types, "Artifact") || !hasType(eff.Subtypes, "Food") || !hasType(eff.Types, "Creature") {
		t.Fatalf("the Bear is %v %v, want an artifact creature Food", eff.Types, eff.Subtypes)
	}
	for _, id := range []uuid.UUID{food, spell} {
		if got := len(f117Card(g, id).Perpetual); got != 0 {
			t.Errorf("a card that was not eligible got %d perpetual changes", got)
		}
	}
	granted := 0
	for _, perm := range me.CastPermissions {
		for _, ref := range perm.Cards {
			if ref.ID == bear {
				granted++
			}
		}
	}
	if granted != 1 {
		t.Errorf("%d play permissions over the Bear, want 1", granted)
	}
	// It can be played from the graveyard, on a later turn of mine.
	effectstest.AdvanceToMainOf(t, g, g.Turn.ActiveSeat)
	for g.Turn.ActiveSeat != indexOfSeat(g, me.ID) {
		effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	}
	effectstest.B06AddMana(me, "G", "G", "G")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err != nil {
		t.Fatalf("cast the Food creature from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(bear); z == nil || z.Kind != game.ZoneBattlefield {
		t.Fatalf("the Bear is in %v, want the battlefield", z)
	}
	// On the battlefield it is a Food with the life-gain ability.
	effectstest.B06AddMana(me, "G", "G")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate the Food ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d", me.Life, life+3)
	}
	if z := g.FindCardZoneForEffect(bear); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the Food is in %v, want exile", z)
	}
}

func indexOfSeat(g *game.Game, id uuid.UUID) int {
	for i, s := range g.Seats {
		if s.ID == id {
			return i
		}
	}
	return -1
}
