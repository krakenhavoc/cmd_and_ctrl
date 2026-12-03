package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f054_test.go — Unknown Event, S82 gap7 batch f054 (#6479). Each
// test plays the real catalog entry.

const (
	f054ChatterstormOracle = "fba0feaa-a43d-44f3-a317-b25ba7b3dabe"
	f054CinnamonOracle     = "b6f27e98-6c12-453c-8321-891f2f7c2bbb"
	f054ColorPieOracle     = "11b9e781-4ca5-4a27-b179-eb18344b65bd"
	f054UltimatumOracle    = "941c2669-6334-49cd-aa01-c53236eb8f44"
	f054DreadmawOracle     = "6886e39a-4044-4c33-a94d-8144a6d1e624"
	f054MineOracle         = "0765d1f4-b7a2-4215-842a-6eeeefab2da0"
	f054PlantOracle        = "d01f1b05-33c2-4143-9b02-c13ea931ab01"
	f054TowerOracle        = "0895c9b7-ae7d-4bb3-af17-3b75deb50a25"
)

func TestF054EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f054ChatterstormOracle: "Chatterstorm and Awaken the Woods", f054CinnamonOracle: "Cinnamon, Seasoned Steed",
		f054ColorPieOracle: "Color Pie", f054UltimatumOracle: "Colorless Ultimatum",
		f054DreadmawOracle: "Colossal Dreadmaw and Storm Crow", f054MineOracle: "Command Mine",
		f054PlantOracle: "Command Power Plant",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f054Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

// --- Chatterstorm and Awaken the Woods --------------------------------------

func TestF054ChatterstormMakesAForestDryadSquirrelAndStormCopiesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "G", "G")
	// One spell cast first: storm makes one copy.
	f054Cast(t, g, me, game.Card{Name: "Spacer", TypeLine: "Artifact", ManaCost: "{0}"}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	f054Cast(t, g, me, game.Card{Name: "Chatterstorm and Awaken the Woods", TypeLine: "Sorcery", ManaCost: "{1}{G}", OracleID: f054ChatterstormOracle}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller != me.ID || !c.IsToken() {
			continue
		}
		if !c.IsLand() || !c.IsCreature() || !c.HasSubtype("Forest") || !c.HasSubtype("Dryad") || !c.HasSubtype("Squirrel") {
			t.Errorf("token %q (%s) is not a Forest Dryad Squirrel land creature", c.Name, c.TypeLine)
			continue
		}
		if p, tough := effectstest.EffectivePTOf(t, g, c.InstanceID); p != 1 || tough != 1 {
			t.Errorf("token is %d/%d, want 1/1", p, tough)
		}
		n++
	}
	if n != 2 {
		t.Errorf("tokens = %d, want 2 (the spell and one storm copy)", n)
	}
}

// --- Colossal Dreadmaw and Storm Crow ---------------------------------------

func TestF054ColossalDreadmawFliesAndTramples(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12Push(g, me.ID, "Colossal Dreadmaw and Storm Crow", "Legendary Creature — Dinosaur Bird", f054DreadmawOracle, 7, 8)
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "flying") || !effectstest.HasKeywordOnBattlefield(t, g, id, "trample") {
		t.Errorf("want flying and trample on the layered creature")
	}
}

// --- Colorless Ultimatum ----------------------------------------------------

func TestF054ColorlessUltimatumExilesHalfEachLibraryAndGrantsAnnihilator(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	libs := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		libs[p.ID] = p.Library.Size()
	}
	// Three {C} are required: red mana cannot pay them.
	effectstest.B10AddMana(me, "R", "R", "R", "R", "R", "R", "R")
	if err := g.CastSpell(me.ID, f054Cast0(g, me, f054UltimatumOracle), game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast for seven red mana")
	}
	me.ManaPool = game.ManaPool{}
	effectstest.B10AddMana(me, "C", "C", "C", "C", "C", "C", "C")
	f054Cast(t, g, me, game.Card{Name: "Colorless Ultimatum", TypeLine: "Sorcery", ManaCost: "{2}{C}{C}{C}{2}", OracleID: f054UltimatumOracle}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := libs[p.ID]
		if p.ID != me.ID {
			want = libs[p.ID] - (libs[p.ID]+1)/2
		}
		if got := p.Library.Size(); got != want {
			t.Errorf("%s library = %d, want %d", p.Name, got, want)
		}
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "annihilator 1") {
		t.Errorf("the Bear did not gain annihilator 1")
	}
}

// f054Cast0 puts the card in hand without casting it.
func f054Cast0(g *game.Game, p *game.Player, oracle string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: "Colorless Ultimatum", TypeLine: "Sorcery", ManaCost: "{2}{C}{C}{C}{2}", OracleID: oracle, Owner: p.ID, Controller: p.ID})
	})
	return id
}

// --- Color Pie --------------------------------------------------------------

func TestF054ColorPieDoesFiveThings(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	pie := effectstest.B12Push(g, me.ID, "Color Pie", "Artifact — Food", f054ColorPieOracle, 0, 0)
	junk := effectstest.PushGraveyardPermanent(opp, "Old Rock", "Artifact", "{1}")
	effectstest.B10AddMana(me, "R", "R")
	life, hand := effectstest.LifeOf(g, me.ID), me.Hand.Size()
	oppLife := effectstest.LifeOf(g, opp.ID)
	if err := g.ActivateCatalogAbility(me.ID, pie, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: junk, Slot: 0}, {Kind: game.TargetPlayer, ID: me.ID, Slot: 1}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B10ResolveAllManaPicks(t, g, me.ID, "U")
	if g.Battlefield.Contains(pie) {
		t.Error("Color Pie was not sacrificed")
	}
	if got := effectstest.LifeOf(g, me.ID); got != life+3 {
		t.Errorf("your life = %d, want %d", got, life+3)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand = %d, want %d", got, hand+1)
	}
	if _, ok := effectstest.CardInZone(opp.Graveyard, junk); ok {
		t.Error("the targeted graveyard card was not exiled")
	}
	if got := effectstest.LifeOf(g, opp.ID); got != oppLife-1 {
		t.Errorf("an opponent's life = %d, want %d", got, oppLife-1)
	}
	if me.ManaPool.Total() != 1 {
		t.Errorf("mana in the target player's pool = %d, want 1", me.ManaPool.Total())
	}
}

// --- Cinnamon, Seasoned Steed -----------------------------------------------

func TestF054CinnamonTurnsAFoodIntoAKnightAndGivesFoodCreaturesHorsemanship(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Cinnamon, Seasoned Steed", "Legendary Artifact Creature — Food Horse", f054CinnamonOracle, 1, 1)
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.FoodToken(), 1) })
	var food uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.HasSubtype("Food") && !c.IsCreature() {
			food = c.InstanceID
		}
	}
	if food == uuid.Nil {
		t.Fatal("no noncreature Food")
	}
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	for round := 0; round < 4; round++ {
		for i := 0; i < 8; i++ {
			if p := effectstest.LatestTriggerPromptFor(g, me.ID); p != nil {
				if err := g.ResolveTriggerPrompt(p.ID, me.ID, true); err != nil {
					t.Fatalf("confirm: %v", err)
				}
				continue
			}
			if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
				effectstest.PickTriggerTarget(t, g, me.ID, food)
				continue
			}
			break
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	c := effectstest.GaLayered(t, g, food)
	if !c.IsCreature() || !c.HasSubtype("Knight") || !c.HasSubtype("Food") {
		t.Fatalf("the Food is %q, want a Food Knight creature", c.TypeLine)
	}
	if p, tough := effectstest.PtOf(t, g, food); p != 1 || tough != 1 {
		t.Errorf("the Knight is %d/%d, want 1/1 (a 0/0 with a +1/+1 counter)", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, food, "horsemanship") {
		t.Errorf("the Food creature did not gain horsemanship")
	}
}

func TestF054CinnamonSacrificesItselfToGainThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	horse := effectstest.B12Push(g, me.ID, "Cinnamon, Seasoned Steed", "Legendary Artifact Creature — Food Horse", f054CinnamonOracle, 1, 1)
	effectstest.B10AddMana(me, "R", "R")
	before := effectstest.LifeOf(g, me.ID)
	if err := g.ActivateCatalogAbility(me.ID, horse, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(horse) {
		t.Error("Cinnamon was not sacrificed")
	}
	if got := effectstest.LifeOf(g, me.ID); got != before+3 {
		t.Errorf("life = %d, want %d", got, before+3)
	}
}

// --- Command Mine and Command Power Plant -----------------------------------

func f054Mana(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, index int) int {
	t.Helper()
	before := me.ManaPool.Total()
	if err := g.ActivateManaAbility(me.ID, id, index, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	effectstest.B10ResolveAllManaPicks(t, g, me.ID, "G")
	return me.ManaPool.Total() - before
}

func TestF054CommandMineAddsOneOrTwoMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.RiderGiveCommander(g, me, "{2}{G}")
	mine := effectstest.PushCatalogPermanent(g, me.ID, "Command Mine", "Land", f054MineOracle, false)
	if got := f054Mana(t, g, me, mine, 0); got != 1 {
		t.Errorf("Command Mine alone added %d mana, want 1", got)
	}
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	f054UntapAll(g, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, "Command Tower", "Land", f054TowerOracle, false)
	if got := f054Mana(t, g, me, mine, 0); got != 1 {
		t.Errorf("with a Tower only, Command Mine added %d mana, want 1", got)
	}
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	f054UntapAll(g, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, "Command Power Plant", "Land", f054PlantOracle, false)
	if got := f054Mana(t, g, me, mine, 0); got != 2 {
		t.Errorf("with a Tower and a Power Plant, Command Mine added %d mana, want 2", got)
	}
}

func TestF054CommandPowerPlantGivesCommandTowersThreeMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.RiderGiveCommander(g, me, "{2}{G}")
	plant := effectstest.PushCatalogPermanent(g, me.ID, "Command Power Plant", "Land", f054PlantOracle, false)
	tower := effectstest.PushCatalogPermanent(g, me.ID, "Command Tower", "Land", f054TowerOracle, false)
	if got := f054Mana(t, g, me, plant, 0); got != 1 {
		t.Errorf("Power Plant with a Tower only added %d mana, want 1", got)
	}
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	f054UntapAll(g, me.ID)
	// Without a Command Mine the granted ability adds nothing.
	before := me.ManaPool.Total()
	if err := effectstest.TapGrantedMana(t, g, me.ID, tower, "G"); err != nil {
		t.Fatalf("tap the granted ability: %v", err)
	}
	effectstest.B10ResolveAllManaPicks(t, g, me.ID, "G")
	if got := me.ManaPool.Total() - before; got != 0 {
		t.Errorf("granted ability added %d mana without a Command Mine, want 0", got)
	}
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	f054UntapAll(g, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, "Command Mine", "Land", f054MineOracle, false)
	if err := effectstest.TapGrantedMana(t, g, me.ID, tower, "G"); err != nil {
		t.Fatalf("tap the granted ability: %v", err)
	}
	effectstest.B10ResolveAllManaPicks(t, g, me.ID, "G")
	if got := me.ManaPool.Total(); got != 3 {
		t.Errorf("granted ability added %d mana, want 3", got)
	}
	// The plant now makes two for itself.
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	f054UntapAll(g, me.ID)
	if got := f054Mana(t, g, me, plant, 0); got != 2 {
		t.Errorf("Power Plant with a Tower and a Mine added %d mana, want 2", got)
	}
}

// f054UntapAll untaps everything a player controls.
func f054UntapAll(g *game.Game, player uuid.UUID) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Controller == player {
				g.Battlefield.Cards[i].Tapped = false
			}
		}
	})
}
