package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

var (
	planeUnitHQ  = effectstest.PlaneFixture{Oracle: "a7641877-1a61-467c-9365-487cf5a5656d", Name: "UNIT Headquarters", TypeLine: "Plane — Earth"}
	planePyramid = effectstest.PlaneFixture{Oracle: "5910ae7e-7a74-4296-9ae1-7fa093b4e640", Name: "The Pyramid of Mars", TypeLine: "Plane — Mars"}
	planeLux     = effectstest.PlaneFixture{Oracle: "68750b81-1309-4362-84b3-8835b3d71d28", Name: "The Lux Foundation Library", TypeLine: "Plane — The Library"}
	planeTomb    = effectstest.PlaneFixture{Oracle: "fc621e94-e7c7-49ea-9547-4ab041ea39f3", Name: "The Doctor's Tomb", TypeLine: "Plane — Trenzalore"}
	planeMatrix  = effectstest.PlaneFixture{Oracle: "ed44d47b-2eea-4cb2-a091-07583bdf390f", Name: "The Matrix of Time", TypeLine: "Plane — Gallifrey"}
	planeMoon    = effectstest.PlaneFixture{Oracle: "381f510b-8696-4af1-a6c9-d1175e9f36d0", Name: "The Moonbase", TypeLine: "Plane — Moon"}
	planeDrum    = effectstest.PlaneFixture{Oracle: "9f7e1607-34b5-4332-81e3-391fb49cd6ad", Name: "The Drum, Mining Facility", TypeLine: "Plane — Earth"}
)

// The harness below is tests/p's planes_harness_test.go under d105 names: a
// test package cannot import another's helpers.

func d105PlaneswalkToPlane(t *testing.T, g *game.Game, oracle string) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat].ID
	g.WithWriteLock(func() {
		if _, ok := effectstest.FaceUpPlane(g, oracle); ok {
			if err := g.PlaneswalkForEffect(me); err != nil {
				t.Fatalf("PlaneswalkForEffect: %v", err)
			}
		}
		c, err := g.PlanarDeck.Remove(effectstest.PlaneID(g, oracle))
		if err != nil {
			t.Fatalf("plane %s is not in the planar deck: %v", oracle, err)
		}
		g.PlanarDeck.PushTop(c)
		if err := g.PlaneswalkForEffect(me); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	if _, ok := effectstest.FaceUpPlane(g, oracle); !ok {
		t.Fatalf("plane %s is not face up after the planeswalk", oracle)
	}
}

func d105RollChaos(t *testing.T, g *game.Game, roller uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
}

func d105RollBlank(t *testing.T, g *game.Game, roller uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceBlank})
	})
}

func d105RequirePlaneRegisteredFull(t *testing.T, planes ...effectstest.PlaneFixture) {
	t.Helper()
	for _, p := range planes {
		spec, ok := effects.Lookup(p.Oracle)
		if !ok {
			t.Errorf("%s is not registered", p.Name)
			continue
		}
		if spec.Name != p.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", p.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- UNIT Headquarters --------------------------------------------------------

func TestUnitHeadquartersMakesATappedSoldierOnPlaneswalkAndUpkeep(t *testing.T) {
	d105RequirePlaneRegisteredFull(t, planeUnitHQ)
	g, _ := effectstest.NewPlaneGame(t, planeUnitHQ)
	effectstest.AdvanceToMain(t, g)
	d105PlaneswalkToPlane(t, g, planeUnitHQ.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Soldier" && c.Controller == me.ID {
			n++
			if !c.Tapped || c.CurrentPower() != 1 || c.CurrentToughness() != 1 || !c.IsToken() {
				t.Errorf("Soldier: tapped %v, %d/%d, token %v; want a tapped 1/1 token", c.Tapped, c.CurrentPower(), c.CurrentToughness(), c.IsToken())
			}
		}
	}
	if n != 1 {
		t.Fatalf("%d Soldiers after planeswalking to the plane, want 1", n)
	}
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	got := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Soldier" && c.Controller == next.ID {
			got++
		}
	}
	if got != 1 {
		t.Errorf("the new planar controller has %d Soldiers after their upkeep, want 1", got)
	}
}

func TestUnitHeadquartersChaosPutsACounterOnEachCreatureYouControl(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, planeUnitHQ)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Giant", 5, 5)
	d105RollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.TmtB1Card(t, g, a).CurrentPower() != 2 {
		t.Fatal("a blank put a counter on a creature")
	}
	d105RollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]int{a: 3, b: 4, theirs: 5} {
		if got := effectstest.TmtB1Card(t, g, id).CurrentPower(); got != want {
			t.Errorf("a creature has power %d, want %d", got, want)
		}
	}
}

// --- The Pyramid of Mars ------------------------------------------------------

func TestThePyramidOfMarsSurveilsTwoOnPlaneswalk(t *testing.T) {
	d105RequirePlaneRegisteredFull(t, planePyramid)
	g, _ := effectstest.NewPlaneGame(t, planePyramid)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AuraSeedLibrary(me, 4)
	d105PlaneswalkToPlane(t, g, planePyramid.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.SurveilChoiceFor(g, me.ID)
	if ch == nil || len(ch.ScryCards) != 2 {
		t.Fatalf("planeswalking to the plane asked for %v, want a surveil of the top two cards", ch)
	}
	if err := g.ResolveSurveil(ch.ID, me.ID, ch.ScryCards, nil); err != nil {
		t.Fatalf("ResolveSurveil: %v", err)
	}
}

func TestThePyramidOfMarsChaosReturnsACreatureFromYourGraveyard(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, planePyramid)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.PushGraveyardCardWithTypeLineID(me, "Bear", "Creature — Bear")
	rock := effectstest.PushGraveyardCardWithTypeLineID(me, "Rock", "Artifact")
	theirs := effectstest.PushGraveyardCardWithTypeLineID(opp, "Theirs", "Creature — Giant")
	d105RollBlank(t, g, me.ID)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatal("a blank triggered the chaos ability")
	}
	d105RollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	for _, bad := range []uuid.UUID{rock, theirs} {
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(bad)); err == nil {
			t.Fatal("a noncreature card or another player's creature was accepted as the target")
		}
	}
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) || g.Battlefield.Contains(rock) {
		t.Error("the creature card did not return to the battlefield")
	}
	// Planeswalked away from, it is face down and does nothing.
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	d105RollChaos(t, g, me.ID)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Error("a face-down plane's chaos ability triggered")
	}
}

// --- The Lux Foundation Library -----------------------------------------------

func TestTheLuxFoundationLibraryRemovesTheHandSizeLimit(t *testing.T) {
	d105RequirePlaneRegisteredFull(t, planeLux)
	g, _ := effectstest.NewPlaneGame(t, planeLux)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	var mine, theirs int
	g.WithWriteLock(func() { mine, theirs = g.EffectiveMaxHandSizeLocked(me), g.EffectiveMaxHandSizeLocked(opp) })
	if mine != -1 || theirs != -1 { // -1 is "no maximum"
		t.Errorf("maximum hand sizes %d and %d under the plane, want no maximum for both players", mine, theirs)
	}
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	g.WithWriteLock(func() { mine = g.EffectiveMaxHandSizeLocked(me) })
	if mine != 7 {
		t.Errorf("maximum hand size %d after planeswalking away, want 7", mine)
	}
}

func TestTheLuxFoundationLibraryDrawsPerCreatureThatConnects(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, planeLux)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "Bear B", 2, 2)
	effectstest.AuraSeedLibrary(me, 5)
	before := me.Hand.Size()
	effectstest.AttackWith(t, g, opp.ID, a, b)
	if prompts := effectstest.OwedMays(g, me.ID); prompts != 2 {
		t.Fatalf("%d \"you may\" prompts, want 2 (one per creature that connected)", prompts)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - before; got != 1 {
		t.Errorf("hand delta %d, want 1 (one yes, one no)", got)
	}
}

func TestTheLuxFoundationLibraryChaosPutsAShadowCounter(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, planeLux)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Giant", 5, 5)
	d105RollBlank(t, g, me.ID)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatal("a blank triggered the chaos ability")
	}
	d105RollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, theirs, "shadow") {
		t.Error("the creature did not get a shadow counter")
	}
}

// --- The Drum, Mining Facility ------------------------------------------------

func TestTheDrumPumpsOnEveryPlanarRoll(t *testing.T) {
	d105RequirePlaneRegisteredFull(t, planeDrum)
	g, _ := effectstest.NewPlaneGame(t, planeDrum)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Giant", 5, 5)
	d105RollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.TmtB1Card(t, g, mine)
	if c.CurrentPower() != 3 || c.CurrentToughness() != 3 || !effectstest.HasEffectiveKeyword(t, g, mine, "haste") {
		t.Errorf("after a blank roll my creature is %d/%d (haste %v), want 3/3 with haste", c.CurrentPower(), c.CurrentToughness(), effectstest.HasEffectiveKeyword(t, g, mine, "haste"))
	}
	if effectstest.TmtB1Card(t, g, theirs).CurrentPower() != 5 {
		t.Error("an opponent's creature got the pump")
	}
	// An opponent's roll is not "you roll".
	d105RollBlank(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.TmtB1Card(t, g, mine).CurrentPower(); got != 3 {
		t.Errorf("an opponent's planar roll pumped again: power %d, want 3", got)
	}
}

func TestTheDrumChaosEndsTheTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, planeDrum)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	d105RollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	// The pump and the chaos ability are both on the stack by now or resolved;
	// the chaos ability ends the turn, so the table is in the cleanup of this
	// turn or the next turn.
	if g.Stack.Size() != 0 {
		t.Errorf("%d objects left on the stack after the turn was ended", g.Stack.Size())
	}
}

// --- The Moonbase -------------------------------------------------------------

func TestTheMoonbaseGivesEveryCreatureASorceryFlyingAbility(t *testing.T) {
	d105RequirePlaneRegisteredFull(t, planeMoon)
	g, _ := effectstest.NewPlaneGame(t, planeMoon)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.BumpLayerVersionForTest()
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("the creature cannot activate the granted ability in the main phase: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Error("the creature did not gain flying")
	}
	// Sorcery speed: not in combat.
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	other := effectstest.PushVanillaCreature(g, me.ID, "Other", 2, 2)
	g.BumpLayerVersionForTest()
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, other, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the granted ability was activated outside a main phase")
	}
	// Planeswalked away from, the grant is gone.
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	g.BumpLayerVersionForTest()
	if err := g.ActivateCatalogAbility(me.ID, other, 0, game.ActivateAbilityParams{}); err == nil {
		t.Error("the ability outlasted the plane")
	}
}

func TestTheMoonbaseChaosReanimatesFaceDownCybermen(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, planeMoon)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	giant := effectstest.PushGraveyardCardWithTypeLineID(opp, "Giant", "Creature — Giant")
	rock := effectstest.PushGraveyardCardWithTypeLineID(opp, "Rock", "Artifact")
	mine := effectstest.PushGraveyardCardWithTypeLineID(me, "Mine", "Creature — Bear")
	d105RollBlank(t, g, me.ID)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatal("a blank triggered the chaos ability")
	}
	d105RollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	for _, bad := range []uuid.UUID{rock, mine} {
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(bad)); err == nil {
			t.Fatal("a noncreature card or a card from my own graveyard was accepted")
		}
	}
	effectstest.AnswerPickTarget(t, g, giant)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.TmtB1Card(t, g, giant)
	if !g.Battlefield.Contains(giant) || c.Controller != me.ID || !c.FaceDownIsPermanent() ||
		c.CurrentPower() != 2 || c.CurrentToughness() != 2 || !c.HasSubtypeWord("Cyberman") || !c.IsArtifact() {
		t.Errorf("the creature is not a face-down 2/2 Cyberman artifact creature under my control: %q %d/%d", c.Effective().Subtypes, c.CurrentPower(), c.CurrentToughness())
	}
	if g.Battlefield.Contains(mine) {
		t.Error("my own graveyard card was returned")
	}
}

// --- The Doctor's Tomb --------------------------------------------------------

func TestTheDoctorsTombExilesEveryDyingCreatureAndDrainsItsController(t *testing.T) {
	d105RequirePlaneRegisteredFull(t, planeTomb)
	g, _ := effectstest.NewPlaneGame(t, planeTomb)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Giant", 5, 5)
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	myLife, theirLife := me.Life, opp.Life
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(mine); err != nil {
			t.Fatalf("destroy: %v", err)
		}
		if err := g.DestroyPermanentForEffect(theirs); err != nil {
			t.Fatalf("destroy: %v", err)
		}
		if err := g.DestroyPermanentForEffect(rock); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mine, theirs} {
		if !g.Exile.Contains(id) || g.Battlefield.Contains(id) {
			t.Errorf("a destroyed creature was not exiled instead of dying")
		}
	}
	if me.Life != myLife-2 || opp.Life != theirLife-2 {
		t.Errorf("life %d and %d, want each creature's controller down 2 from %d and %d", me.Life, opp.Life, myLife, theirLife)
	}
	if g.Exile.Contains(rock) {
		t.Error("a noncreature permanent was exiled")
	}
	// Planeswalked away from, a creature dies normally.
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	again := effectstest.B12Creature(g, me.ID, "Again", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(again) })
	if g.Exile.Contains(again) {
		t.Error("a creature was exiled after planeswalking away from the plane")
	}
}

func TestTheDoctorsTombChaosRedistributesLifeTotals(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, planeTomb)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		for i, p := range g.Seats {
			p.Life = []int{5, 40, 20, 10}[i]
		}
	})
	d105RollBlank(t, g, me.ID)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatal("a blank triggered the chaos ability")
	}
	d105RollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceRedistributeLife, me.ID)
	if c == nil {
		t.Fatal("no redistribute_life prompt for the planar controller")
	}
	ids := func(seats ...int) []uuid.UUID {
		out := make([]uuid.UUID, len(seats))
		for i, s := range seats {
			out[i] = g.Seats[s].ID
		}
		return out
	}
	// Seat 0 takes seat 1's 40 and seat 1 takes seat 0's 5; the rest keep theirs.
	if err := g.ResolveRedistributeLife(c.ID, me.ID, ids(1, 0, 2, 3)); err != nil {
		t.Fatalf("redistribute: %v", err)
	}
	var got [4]int
	g.ReadSnapshot(func() {
		for i, p := range g.Seats {
			got[i] = p.Life
		}
	})
	if want := [4]int{40, 5, 20, 10}; got != want {
		t.Errorf("life totals %v, want %v", got, want)
	}
}

// --- The Matrix of Time -------------------------------------------------------

func TestTheMatrixOfTimeExilesEveryPlayersTopCardAndLetsYouCastFromThem(t *testing.T) {
	d105RequirePlaneRegisteredFull(t, planeMatrix)
	g, _ := effectstest.NewPlaneGame(t, planeMatrix)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.TopOfLibrary(me, "My Spell", "Sorcery", "{1}")
	theirs := effectstest.TopOfLibrary(opp, "Their Spell", "Sorcery", "{1}")
	d105PlaneswalkToPlane(t, g, planeMatrix.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Exile.Size() != len(g.Seats) || !g.Exile.Contains(mine) || !g.Exile.Contains(theirs) {
		t.Fatalf("%d cards exiled, want each player's top card (%d)", g.Exile.Size(), len(g.Seats))
	}
	effectstest.AdvanceToMain(t, g)
	myLife, theirLife := me.Life, opp.Life
	myLibrary, theirLibrary := me.Library.Size(), opp.Library.Size()
	cast := func(id uuid.UUID) error {
		return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "exile"})
	}
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := cast(theirs); err != nil {
		t.Fatalf("cast an opponent's exiled card on my turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != theirLife-3 || me.Life != myLife {
		t.Errorf("life %d and %d, want only the card's owner down 3 (from %d)", me.Life, opp.Life, theirLife)
	}
	if opp.Library.Size() != theirLibrary-1 {
		t.Errorf("the owner's library is %d, want %d: it exiles its top card", opp.Library.Size(), theirLibrary-1)
	}
	if err := cast(mine); err != nil {
		t.Fatalf("cast my own exiled card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife-3 || me.Library.Size() != myLibrary-1 {
		t.Errorf("my life %d and library %d, want %d and %d", me.Life, me.Library.Size(), myLife-3, myLibrary-1)
	}
	// The two other players' cards from the planeswalk and the two newly
	// exiled ones are all exiled with the plane.
	var linked int
	for _, c := range g.Exile.Cards {
		if c.ExiledWith != (game.PermissionCardRef{}) {
			linked++
		}
	}
	if linked != 4 {
		t.Errorf("%d exiled cards carry the plane's link, want 4", linked)
	}
	// A card that was not exiled with the plane cannot be cast.
	stray := effectstest.TopOfLibrary(me, "Stray", "Sorcery", "{1}")
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(stray) })
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := cast(stray); err == nil {
		t.Error("a card exiled by something else was castable")
	}
}

func TestTheMatrixOfTimeChaosMakesTwoTreasures(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, planeMatrix)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	d105RollBlank(t, g, me.ID)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatal("a blank triggered the chaos ability")
	}
	d105RollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldByName(g, "Treasure"); n != 2 {
		t.Errorf("%d Treasures, want 2", n)
	}
}
