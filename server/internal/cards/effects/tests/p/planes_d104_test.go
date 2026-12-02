package testsp

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_d104_test.go — Doctor Who planes, gap batch d104 (#5473, S82).

var (
	d104Spectrox  = effectstest.PlaneFixture{Oracle: "4f387b4c-3e4a-419d-9dbe-95c5f797747e", Name: "Spectrox Mines", TypeLine: "Plane — Androzani Minor"}
	d104Stormcage = effectstest.PlaneFixture{Oracle: "204ee01c-74ca-4c4c-92db-aebeebb89406", Name: "Stormcage Containment Facility", TypeLine: "Plane — Unknown Planet"}
	d104Cheetah   = effectstest.PlaneFixture{Oracle: "0c4679a1-f92f-44a9-9a44-066a137c8cd7", Name: "The Cheetah Planet", TypeLine: "Plane — Outside Mutter's Spiral"}
)

func TestD104PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, d104Spectrox, d104Stormcage, d104Cheetah)
}

func TestD104SpectroxMinesCostsLifeForTreasureOnArrivalAndUpkeep(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d104Spectrox)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	life := me.Life
	planeswalkToPlane(t, g, d104Spectrox.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-3 {
		t.Errorf("life %d after planeswalking to the plane, want %d", me.Life, life-3)
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Treasure"); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
	next := effectstest.ToNextUpkeep(t, g)
	nextLife := next.Life
	effectstest.PassPriorityAroundTable(t, g)
	if next.Life != nextLife-3 {
		t.Errorf("the new planar controller's life %d, want %d", next.Life, nextLife-3)
	}
}

func TestD104SpectroxMinesChaosMakesAFoodAndARogue(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d104Spectrox)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Food"); n != 1 {
		t.Errorf("%d Foods, want 1", n)
	}
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Human Rogue" && c.Controller == me.ID {
			found = c.Power == 2 && c.Toughness == 2 && c.HasColor("B")
		}
	}
	if !found {
		t.Error("no 2/2 black Human Rogue token")
	}
}

func TestD104StormcageGivesCreatureCardsEscapeAndDetains(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d104Stormcage)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Dead Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	spell := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Ritual", "Sorcery")
	fodder := []uuid.UUID{
		effectstest.PushGraveyardCardWithTypeLineID(me, "F1", "Sorcery"),
		effectstest.PushGraveyardCardWithTypeLineID(me, "F2", "Sorcery"),
		effectstest.PushGraveyardCardWithTypeLineID(me, "F3", "Sorcery"),
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "escape", AltCostIDs: fodder}); err == nil {
		t.Fatal("a noncreature card escaped from the graveyard")
	}
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "escape", AltCostIDs: fodder}); err != nil {
		t.Fatalf("escape cast of a creature card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, bear); !ok {
		t.Error("the escaped creature is not on the battlefield")
	}
	for _, f := range fodder {
		if !g.Exile.Contains(f) {
			t.Error("a graveyard card paying for escape was not exiled")
		}
	}

	theirs := uuid.New()
	g.WithWriteLock(func() {
		opp.Graveyard.PushTop(game.Card{InstanceID: theirs, Name: "Their Dead Bear", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	})
	var theirFodder []uuid.UUID
	for _, n := range []string{"T1", "T2", "T3"} {
		theirFodder = append(theirFodder, effectstest.PushGraveyardCardWithTypeLineID(opp, n, "Sorcery"))
	}
	if err := g.CastSpell(opp.ID, theirs, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "escape", AltCostIDs: theirFodder}); err == nil {
		t.Error("an opponent escaped a creature card off the planar controller's plane")
	}

	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Ogre", 3, 3)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AssertRestrictions(t, g, victim, game.CantAttack|game.CantBlock|game.CantActivate|game.CantActivateMana)
}

func TestD104CheetahPlanetCountersACreatureAndMakesItACat(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d104Cheetah)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	cat := effectstest.B12Creature(g, me.ID, "Housecat", "Creature — Cat", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	planeswalkToPlane(t, g, d104Cheetah.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if ch := effectstest.PickTargetPrompt(t, g); ch != nil {
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(cat)); err == nil {
			t.Fatal("a Cat was accepted as the target of \"target non-Cat creature\"")
		}
	}
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, bear)
	if c.CurrentPower() != 4 || !c.HasSubtype("Cat") || !c.HasSubtype("Bear") {
		t.Errorf("the Bear is %d/%d %q, want a 4/4 Bear Cat", c.CurrentPower(), c.CurrentToughness(), c.TypeLine)
	}
}

func TestD104CheetahPlanetChaosGivesEveryCatProvoke(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d104Cheetah)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "Housecat", "Creature — Cat", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Lion", "Creature — Cat", 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]bool{mine: true, theirs: true, bear: false} {
		if got := strings.Contains(game.CatalogAbilityKey(effectstest.LayeredCard(t, g, id)), "cheetah-planet/provoke"); got != want {
			t.Errorf("creature %v has provoke = %v, want %v", id, got, want)
		}
	}
}
