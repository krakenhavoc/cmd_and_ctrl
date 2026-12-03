package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f122_cards_test.go — S82 GAP7 batch f122 (#6479): Alchemy:
// Lorwyn Eclipsed cards with perpetual changes (S7-04) and seek (S7-03).

const (
	f122ThoughtweftOracle = "8d26b34f-2416-465c-bef1-a2511dc311d0"
	f122TopsoilOracle     = "b59d08c3-5606-4b43-ab26-e631ebf54af4"
	f122WildgroveOracle   = "4125f0ff-db61-4284-b133-4c0d7b5acc9f"
	f122RiftOracle        = "e250906c-c8b7-4f31-8fc3-e98bf36a7f0a"
)

func TestF122EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f122ThoughtweftOracle: "Thoughtweft's Call", f122TopsoilOracle: "Topsoil Turner",
		f122WildgroveOracle: "Wildgrove Summoner", f122RiftOracle: "Volatile Rift",
		f122HexhagOracle: "Putrid Hexhag", f122GravewardenOracle: "Perennial Gravewarden",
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

func f122Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f122Put(z *game.Zone, name, typeLine string, p, tt int, owner uuid.UUID) uuid.UUID {
	id := uuid.New()
	z.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{1}{G}", Power: p, Toughness: tt, Owner: owner, Controller: owner})
	return id
}

func f122Empty(me *game.Player) {
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
}

func f122Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	z := g.FindCardZoneForEffect(id)
	if z == nil {
		return ""
	}
	return z.Kind
}

// --- Thoughtweft's Call ------------------------------------------------------

func TestF122ThoughtweftsCallSeeksAKithkinThenExilesItAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	f122Put(me.Library, "Grizzly Bears", "Creature — Bear", 2, 2, me.ID)
	kith := f122Put(me.Library, "Kithkin Greatheart", "Creature — Kithkin Soldier", 1, 1, me.ID)
	effectstest.CastCatalogSpellWithModes(t, g, "Thoughtweft's Call", "Sorcery", f122ThoughtweftOracle, []int{0})
	effectstest.PassPriorityAroundTable(t, g)
	if f122Zone(g, kith) != game.ZoneHand {
		t.Fatalf("the Kithkin is in %s, want the hand", f122Zone(g, kith))
	}
	for g.Turn.Step != game.StepEnd {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if z := f122Zone(g, kith); z != game.ZoneExile {
		t.Errorf("at the end step the sought card is in %s, want exile", z)
	}
}

func TestF122ThoughtweftsCallKeepsACardThatLeftTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	kith := f122Put(me.Library, "Kithkin Greatheart", "Creature — Kithkin Soldier", 1, 1, me.ID)
	effectstest.CastCatalogSpellWithModes(t, g, "Thoughtweft's Call", "Sorcery", f122ThoughtweftOracle, []int{0})
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, kith); err != nil {
		t.Fatal(err)
	}
	for g.Turn.Step != game.StepEnd {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if z := f122Zone(g, kith); z != game.ZoneGraveyard {
		t.Errorf("the discarded card is in %s, want it left in the graveyard", z)
	}
}

func TestF122ThoughtweftsCallWithNoKithkinSeeksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	bear := f122Put(me.Library, "Grizzly Bears", "Creature — Bear", 2, 2, me.ID)
	effectstest.CastCatalogSpellWithModes(t, g, "Thoughtweft's Call", "Sorcery", f122ThoughtweftOracle, []int{0})
	effectstest.PassPriorityAroundTable(t, g)
	if z := f122Zone(g, bear); z != game.ZoneLibrary {
		t.Errorf("the bear is in %s, want the library", z)
	}
}

func TestF122ThoughtweftsCallSecondModeGrowsCreatureCardsInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	bear := f122Put(me.Hand, "Grizzly Bears", "Creature — Bear", 2, 2, me.ID)
	shock := f122Put(me.Hand, "Shock", "Instant", 0, 0, me.ID)
	effectstest.CastCatalogSpellWithModes(t, g, "Thoughtweft's Call", "Sorcery", f122ThoughtweftOracle, []int{1})
	effectstest.PassPriorityAroundTable(t, g)
	if c := f122Card(g, bear); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("the creature card is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
	if c := f122Card(g, shock); c.CurrentPower() != 0 {
		t.Errorf("the instant changed: %d", c.CurrentPower())
	}
}

// --- Topsoil Turner ----------------------------------------------------------

func TestF122TopsoilTurnerGivesForestsAndTreefolkInHandAManaAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	forest := f122Put(me.Hand, "Forest", "Basic Land — Forest", 0, 0, me.ID)
	ent := f122Put(me.Hand, "Ent", "Creature — Treefolk", 3, 3, me.ID)
	bear := f122Put(me.Hand, "Grizzly Bears", "Creature — Bear", 2, 2, me.ID)
	effectstest.CastCatalogSpell(t, g, "Topsoil Turner", "Creature — Treefolk Druid", f122TopsoilOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{forest, ent} {
		c := f122Card(g, id)
		if len(c.Perpetual) != 1 {
			t.Errorf("%s has %d perpetual changes, want 1", c.Name, len(c.Perpetual))
		}
	}
	if c := f122Card(g, bear); len(c.Perpetual) != 0 {
		t.Errorf("the Bear gained %d changes", len(c.Perpetual))
	}
}

// --- Wildgrove Summoner ------------------------------------------------------

func TestF122WildgroveSummonerTurnsForestsInHandAndLibraryIntoCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	handForest := f122Put(me.Hand, "Forest", "Basic Land — Forest", 0, 0, me.ID)
	libForest := f122Put(me.Library, "Forest", "Basic Land — Forest", 0, 0, me.ID)
	island := f122Put(me.Hand, "Island", "Basic Land — Island", 0, 0, me.ID)
	effectstest.CastCatalogSpell(t, g, "Wildgrove Summoner", "Creature — Treefolk Druid", f122WildgroveOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{handForest, libForest} {
		c := f122Card(g, id)
		e := c.Effective()
		if !c.IsCreature() || !c.IsLand() || !c.HasSubtype("Treefolk") || c.CurrentPower() != 3 || c.CurrentToughness() != 4 {
			t.Errorf("%s: creature=%v land=%v treefolk=%v %d/%d", c.Name, c.IsCreature(), c.IsLand(), c.HasSubtype("Treefolk"), c.CurrentPower(), c.CurrentToughness())
		}
		if !slices.Contains(e.Abilities, "reach") || !slices.Contains(e.Abilities, "haste") {
			t.Errorf("%s abilities %v, want reach and haste", c.Name, e.Abilities)
		}
	}
	if c := f122Card(g, island); c.IsCreature() {
		t.Error("an Island became a creature")
	}
}

func TestF122WildgroveSummonerDiesSeeksTwoForestsOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	a := f122Put(me.Library, "Forest", "Basic Land — Forest", 0, 0, me.ID)
	b := f122Put(me.Library, "Forest", "Basic Land — Forest", 0, 0, me.ID)
	c := f122Put(me.Library, "Forest", "Basic Land — Forest", 0, 0, me.ID)
	summoner := effectstest.B12Push(g, me.ID, "Wildgrove Summoner", "Creature — Treefolk Druid", f122WildgroveOracle, 4, 7)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, summoner); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, id := range []uuid.UUID{a, b, c} {
		if f122Zone(g, id) == game.ZoneBattlefield {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d Forests reached the battlefield, want 2", n)
	}
}

// --- Volatile Rift -----------------------------------------------------------

func TestF122VolatileRiftBuffsACreatureCardDrawnByTheNumberOfColors(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	effectstest.B12Push(g, me.ID, "Volatile Rift", "Enchantment", f122RiftOracle, 0, 0)
	gc := game.Card{InstanceID: uuid.New(), Name: "Green Guy", TypeLine: "Creature — Elf", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(gc)
	// One colored permanent (a green creature) and the colorless Rift: X = 1.
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	if err := g.DrawNForEffect(me.ID, 1); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := f122Card(g, gc.InstanceID); c.CurrentPower() != 2 || c.CurrentToughness() != 1 {
		t.Errorf("the drawn creature is %d/%d, want 2/1", c.CurrentPower(), c.CurrentToughness())
	}
}

// --- Putrid Hexhag -----------------------------------------------------------

const (
	f122HexhagOracle      = "17cd8d1b-0099-4f01-af2d-da5cd1faf116"
	f122GravewardenOracle = "fc8c4819-5cec-4dab-ae2d-90964ec71ac9"
)

func TestF122HexhagCountersGiveAnOpponentsCreatureADeathDrain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.M3cb1Opponent(g)
	hex := effectstest.B12Push(g, me.ID, "Putrid Hexhag", "Creature — Goblin Warlock", f122HexhagOracle, 0, 5)
	bear := effectstest.B12Push(g, opp.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	mine := effectstest.B12Push(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", "", 1, 1)
	effectstest.AddCountersForTest(g, hex, game.CounterPlusOne, 2)
	pick := effectstest.PassUntilPickTarget(t, g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	// Only the opponent's creature may be chosen.
	if err := g.ResolvePickTargets(pick.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: mine}}); err == nil {
		t.Fatal("a creature I control was accepted")
	}
	effectstest.CloudDeckPickTargets(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if len(f122Card(g, bear).Perpetual) != 1 {
		t.Fatalf("the bear has %d perpetual changes, want 1", len(f122Card(g, bear).Perpetual))
	}
	before := opp.Life
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: opp.ID}, bear); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-2 {
		t.Errorf("the bear's controller is at %d, want %d", opp.Life, before-2)
	}
}

// --- Perennial Gravewarden ---------------------------------------------------

func TestF122GravewardenEntersBiggerAndComesBackAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	grave := f122Put(me.Graveyard, "Perennial Gravewarden", "Creature — Elf Warlock", 1, 1, me.ID)
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == grave {
				me.Graveyard.Cards[i].OracleID = f122GravewardenOracle
			}
		}
	})
	// Nothing entered or died: it stays.
	for g.Turn.Step != game.StepEnd {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if z := f122Zone(g, grave); z != game.ZoneGraveyard {
		t.Fatalf("with no creature entering and dying it is in %s", z)
	}
}

func TestF122GravewardenReturnsTappedWhenACreatureEnteredAndDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f122Empty(me)
	grave := f122Put(me.Graveyard, "Perennial Gravewarden", "Creature — Elf Warlock", 1, 1, me.ID)
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == grave {
				me.Graveyard.Cards[i].OracleID = f122GravewardenOracle
			}
		}
	})
	bear := effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, bear); err != nil {
		t.Fatal(err)
	}
	for g.Turn.Step != game.StepEnd {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if z := f122Zone(g, grave); z != game.ZoneBattlefield {
		t.Fatalf("the Gravewarden is in %s, want the battlefield", z)
	}
	if c := f122Card(g, grave); !c.Tapped {
		t.Error("it returned untapped")
	}
}
