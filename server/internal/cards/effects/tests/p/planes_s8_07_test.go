package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_s8_07_test.go — the planes of GAP8 seam S8-07, Planechase slice 6
// (batches g017–g018, #6479), on the real Planechase table.

var (
	s807Unyaro    = effectstest.PlaneFixture{Oracle: "503fcc43-dafd-484b-a97f-bbd11eed66de", Name: "Unyaro", TypeLine: "Plane — Zhalfir"}
	s807Celestine = effectstest.PlaneFixture{Oracle: "2979597d-c3cc-4585-a9b7-7fa15641b030", Name: "Celestine Reef", TypeLine: "Plane — Luvion"}
	s807Eloren    = effectstest.PlaneFixture{Oracle: "23fe1c21-c396-4ebf-a8b0-22d697952b34", Name: "Eloren Wilds", TypeLine: "Plane — Shandalar"}
	s807Fertile   = effectstest.PlaneFixture{Oracle: "2f3e71b6-0fd6-4ac5-a265-faaabe21177b", Name: "The Fertile Lands of Saulvinia", TypeLine: "Plane — Antausia"}
	s807Pools     = effectstest.PlaneFixture{Oracle: "f133e42a-2962-4781-b413-ce2127f17c26", Name: "Pools of Becoming", TypeLine: "Plane — Bolas's Meditation Realm"}
	s807Stairs    = effectstest.PlaneFixture{Oracle: "7a425df4-7010-462e-9cb5-20389bac721c", Name: "Stairs to Infinity", TypeLine: "Plane — Xerex"}
)

const s807MindStoneOracle = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"

func TestS807PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s807Unyaro, s807Celestine, s807Eloren, s807Fertile, s807Pools, s807Stairs)
}

func s807Knights(g *game.Game, owner uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.IsToken() && c.Name == "Knight" {
			n++
		}
	}
	return n
}

// s807PutUnyaroOnTopOfThePlanarDeck turns the top planar card into Unyaro, a
// plane whose chaos ability is easy to see (two Knights), and returns it.
func s807PutUnyaroOnTopOfThePlanarDeck(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	g.WithWriteLock(func() {
		top := &g.PlanarDeck.Cards[len(g.PlanarDeck.Cards)-1]
		top.OracleID, top.Name, top.TypeLine = s807Unyaro.Oracle, s807Unyaro.Name, s807Unyaro.TypeLine
		id = top.InstanceID
	})
	return id
}

func s807InPlanarDeck(g *game.Game, id uuid.UUID) (int, bool) {
	for i, c := range g.PlanarDeck.Cards {
		if c.InstanceID == id {
			return i, true
		}
	}
	return -1, false
}

// Unyaro: chaos makes two Knights; the end step after a planeswalk to it
// untaps every creature and phases them out until a player planeswalks.
func TestS807UnyaroPhasesCreaturesOutUntilAPlayerPlaneswalks(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s807Unyaro)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	planeswalkToPlane(t, g, s807Unyaro.Oracle)
	effectstest.PassPriorityAroundTable(t, g)

	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := s807Knights(g, me.ID); n != 2 {
		t.Fatalf("%d Knights after chaos, want 2", n)
	}
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := s807Knights(g, me.ID); n != 2 {
		t.Fatalf("%d Knights after a blank roll, want 2", n)
	}

	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(bear) })
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, bear) || s807Knights(g, me.ID) != 0 {
		t.Fatal("the creatures did not phase out at the end step")
	}
	var out *game.Card
	for i := range g.PhasedOut.Cards {
		if g.PhasedOut.Cards[i].InstanceID == bear {
			out = &g.PhasedOut.Cards[i]
		}
	}
	if out == nil || out.Tapped {
		t.Fatalf("the Bear is not phased out untapped: %+v", out)
	}
	// The opponent's untap step does not phase it in.
	effectstest.AdvanceToUpkeepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
	if effects.OnBattlefield(g, bear) {
		t.Fatal("the Bear phased in at its controller's untap step")
	}
	// The next planeswalk, by anyone, phases everything in.
	next := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(next.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	if !effects.OnBattlefield(g, bear) || s807Knights(g, me.ID) != 2 {
		t.Error("the creatures did not phase in as a player planeswalked")
	}
}

// Unyaro's end-step ability is an intervening if: the starting plane was not
// planeswalked to (CR 901.5), so nothing happens.
func TestS807UnyaroDoesNothingWithoutAPlaneswalkThisTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s807Unyaro)
	effectstest.AdvanceToMain(t, g)
	if _, up := effectstest.FaceUpPlane(g, s807Unyaro.Oracle); !up {
		t.Fatal("Unyaro is not the starting plane")
	}
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, bear) {
		t.Error("the Bear phased out with no planeswalk to Unyaro this turn")
	}
}

// Celestine Reef: creatures without flying or islandwalk can't attack; chaos
// keeps its controller from losing and opponents from winning until a player
// planeswalks.
func TestS807CelestineReef(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s807Celestine)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	planeswalkToPlane(t, g, s807Celestine.Oracle)
	effectstest.PassPriorityAroundTable(t, g)

	ground := effectstest.B16Creature(g, me.ID, "Walker", "Creature — Bear", 2, 2, "G")
	flyer := effectstest.Pr7bCreature(g, me.ID, "Flyer", 2, "{1}", []string{"U"}, "flying")
	walker := effectstest.Pr7bCreature(g, me.ID, "Islandwalker", 2, "{1}", []string{"U"}, "islandwalk")
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(ground, opp.ID); err == nil {
		t.Error("a creature without flying or islandwalk attacked")
	}
	if err := g.DeclareAttacker(flyer, opp.ID); err != nil {
		t.Errorf("a flyer can't attack: %v", err)
	}
	if err := g.DeclareAttacker(walker, opp.ID); err != nil {
		t.Errorf("an islandwalker can't attack: %v", err)
	}

	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	var lose []game.LossCause
	var oppWin bool
	g.ReadSnapshot(func() {
		lose = g.CantLoseCausesForEffect(me)
		oppWin = g.CantWinForEffect(opp)
	})
	if lose == nil || !oppWin {
		t.Fatalf("after chaos: can't-lose %v, opponent can't win %v", lose, oppWin)
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	g.ReadSnapshot(func() {
		lose = g.CantLoseCausesForEffect(me)
		oppWin = g.CantWinForEffect(opp)
	})
	if lose != nil || oppWin {
		t.Errorf("after a planeswalk: can't-lose %v, opponent can't win %v", lose, oppWin)
	}
}

// Eloren Wilds: every player's permanent tapped for mana adds one more of a
// type it produced; chaos bans a target player's spells until a player
// planeswalks.
func TestS807ElorenWilds(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s807Eloren)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	planeswalkToPlane(t, g, s807Eloren.Oracle)
	effectstest.PassPriorityAroundTable(t, g)

	stone := effectstest.B31Push(g, opp.ID, "Mind Stone", "Artifact", s807MindStoneOracle, "{2}", 0, 0)
	effectstest.TapForMana(t, g, opp.ID, stone)
	if got := effectstest.SortedPool(opp); len(got) != 2 || got[0] != "C" || got[1] != "C" {
		t.Errorf("opponent's pool = %v, want {C}{C}", got)
	}

	rollChaos(t, g, me.ID)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTargets(ch.ID, ch.Chooser, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(opp.Statics) != 1 || opp.Statics[0].CastBan.Kind != game.CastBanOutright {
		t.Fatalf("opponent's statics = %+v, want the cast ban", opp.Statics)
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	if len(opp.Statics) != 0 {
		t.Errorf("the cast ban outlived the planeswalk: %+v", opp.Statics)
	}
	// Face down, the plane adds nothing.
	stone2 := effectstest.B31Push(g, me.ID, "Mind Stone", "Artifact", s807MindStoneOracle, "{2}", 0, 0)
	effectstest.TapForMana(t, g, me.ID, stone2)
	if got := effectstest.SortedPool(me); len(got) != 1 {
		t.Errorf("pool = %v after the plane left, want just {C}", got)
	}
}

// The Fertile Lands of Saulvinia: a land tapped for mana adds one more; chaos
// reveals until a plane, chaos ensues on that plane (its chaos ability
// triggers from the planar deck), and the revealed cards go to the bottom.
func TestS807FertileLandsMakesChaosEnsueOnTheRevealedPlane(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s807Fertile)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	planeswalkToPlane(t, g, s807Fertile.Oracle)
	effectstest.PassPriorityAroundTable(t, g)

	forest := effectstest.B31Push(g, opp.ID, "Forest", "Basic Land — Forest", "", "", 0, 0)
	effectstest.TapForMana(t, g, opp.ID, forest)
	if got := effectstest.SortedPool(opp); len(got) != 2 || got[0] != "G" || got[1] != "G" {
		t.Errorf("opponent's pool = %v, want {G}{G}", got)
	}

	unyaro := s807PutUnyaroOnTopOfThePlanarDeck(t, g)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := s807Knights(g, me.ID); n != 2 {
		t.Fatalf("%d Knights, want Unyaro's chaos ability to have made 2", n)
	}
	if i, ok := s807InPlanarDeck(g, unyaro); !ok || i != 0 {
		t.Errorf("Unyaro is at %d (in deck %v), want the bottom of the planar deck", i, ok)
	}
	if _, up := effectstest.FaceUpPlane(g, s807Unyaro.Oracle); up {
		t.Error("Unyaro was turned face up")
	}
	if _, up := effectstest.FaceUpPlane(g, s807Fertile.Oracle); !up {
		t.Error("the Fertile Lands left the face-up set")
	}
}

// Pools of Becoming: the end step swaps the hand for as many draws; chaos
// triggers every revealed plane's chaos ability, and the three go to the
// bottom in the planar controller's order.
func TestS807PoolsOfBecoming(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s807Pools)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	planeswalkToPlane(t, g, s807Pools.Oracle)
	effectstest.PassPriorityAroundTable(t, g)

	unyaro := s807PutUnyaroOnTopOfThePlanarDeck(t, g)
	top3 := []uuid.UUID{}
	for i := len(g.PlanarDeck.Cards) - 1; i >= len(g.PlanarDeck.Cards)-3; i-- {
		top3 = append(top3, g.PlanarDeck.Cards[i].InstanceID)
	}
	rollChaos(t, g, me.ID)
	for range 2 {
		effectstest.PassPriorityAroundTable(t, g)
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoiceOptionPick && pc.Chooser == me.ID {
				if err := g.ResolveOptionPick(pc.ID, me.ID, 0); err != nil {
					t.Fatalf("ResolveOptionPick: %v", err)
				}
				break
			}
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Kind == game.PendingChoiceOptionPick {
			if err := g.ResolveOptionPick(pc.ID, pc.Chooser, 0); err != nil {
				t.Fatalf("ResolveOptionPick: %v", err)
			}
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := s807Knights(g, me.ID); n != 2 {
		t.Fatalf("%d Knights, want Unyaro's revealed chaos ability to have made 2", n)
	}
	for _, id := range top3 {
		if i, ok := s807InPlanarDeck(g, id); !ok || i > 2 {
			t.Errorf("revealed card %v at %d (in deck %v), want the bottom three", id, i, ok)
		}
	}
	if i, ok := s807InPlanarDeck(g, unyaro); !ok || i > 2 {
		t.Errorf("Unyaro at %d, want among the bottom three", i)
	}

	hand := me.Hand.Size()
	lib := me.Library.Size()
	if hand == 0 {
		t.Fatal("the test needs cards in hand")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	order := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if order == nil {
		t.Fatal("no prompt to order the hand on the bottom of the library")
	}
	put := append([]uuid.UUID(nil), order.ScryCards...)
	if len(put) != hand {
		t.Fatalf("%d cards to put on the bottom, want the whole hand of %d", len(put), hand)
	}
	if err := g.ResolvePutInLibrary(order.ID, me.ID, put, nil); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand || me.Library.Size() != lib {
		t.Errorf("hand %d library %d after the swap, want %d and %d", me.Hand.Size(), me.Library.Size(), hand, lib)
	}
	for _, id := range put {
		if me.Hand.Contains(id) {
			t.Errorf("card %v is still in hand: it was put on the bottom and the draws came from the top", id)
		}
	}
}

// Stairs to Infinity: no maximum hand size for anyone; a planar roll draws;
// chaos reveals the top planar card and may bottom it.
func TestS807StairsToInfinity(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s807Stairs)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	planeswalkToPlane(t, g, s807Stairs.Oracle)
	effectstest.PassPriorityAroundTable(t, g)

	hand := me.Hand.Size()
	rollBlank(t, g, me.ID)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Fatalf("hand %d after a planar roll, want %d", me.Hand.Size(), hand+1)
	}

	top := g.PlanarDeck.Cards[len(g.PlanarDeck.Cards)-1].InstanceID
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	// The roll's draw and the chaos ability trigger together.
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.PassPriorityAroundTable(t, g)
	if i, ok := s807InPlanarDeck(g, top); !ok || i != 0 {
		t.Errorf("the revealed card is at %d, want the bottom", i)
	}
	// A "no" leaves the top card where it is.
	top = g.PlanarDeck.Cards[len(g.PlanarDeck.Cards)-1].InstanceID
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, me, false)
	effectstest.PassPriorityAroundTable(t, g)
	if i, _ := s807InPlanarDeck(g, top); i != len(g.PlanarDeck.Cards)-1 {
		t.Errorf("declined, the revealed card is at %d, want the top", i)
	}
	for _, p := range g.Seats {
		var size int
		g.ReadSnapshot(func() { size = g.EffectiveMaxHandSizeLocked(p) })
		if size != game.NoMaxHandSize {
			t.Errorf("%s's maximum hand size is %d, want none", p.Name, size)
		}
	}
}

var s807Fractured = effectstest.PlaneFixture{Oracle: "e7816393-1a8a-4116-8f69-3cb745a49108", Name: "Fractured Realities", TypeLine: "Phenomenon"}

const s807AntarcticOracle = "d65ff607-1ff5-42bd-8db2-f082cc2f0b5e"

func TestS807FracturedRealitiesIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s807Fractured)
}

// Fractured Realities: planeswalk to the next two planes at once, and each
// of their triggered abilities triggers twice, the planeswalk-to ones
// included, until they are planeswalked away from.
func TestS807FracturedRealitiesDoublesBothPlanesTriggers(t *testing.T) {
	g, id := encounterPhenomenon(t, s807Fractured)
	me := g.Seats[g.Turn.ActiveSeat]
	var antarctic, unyaro uuid.UUID
	g.WithWriteLock(func() {
		n := len(g.PlanarDeck.Cards)
		top, second := &g.PlanarDeck.Cards[n-1], &g.PlanarDeck.Cards[n-2]
		top.OracleID, top.Name, top.TypeLine = s807AntarcticOracle, "Antarctic Research Base", "Plane — Antarctica"
		second.OracleID, second.Name, second.TypeLine = s807Unyaro.Oracle, s807Unyaro.Name, s807Unyaro.TypeLine
		antarctic, unyaro = top.InstanceID, second.InstanceID
	})
	_ = id
	resolveEncounterBothPlanes(t, g, s807Fractured)
	up := g.PlanarFaceUpCards()
	if len(up) != 2 {
		t.Fatalf("%d cards face up, want both planes", len(up))
	}
	clues := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Clue" {
			clues++
		}
	}
	if clues != 2 {
		t.Errorf("%d Clues from the planeswalk to Antarctic Research Base, want 2", clues)
	}
	rollChaos(t, g, me.ID)
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := s807Knights(g, me.ID); n != 4 {
		t.Errorf("%d Knights from Unyaro's doubled chaos ability, want 4", n)
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Kind == game.PendingChoiceOptionPick {
			if err := g.ResolveOptionPick(pc.ID, pc.Chooser, 0); err != nil {
				t.Fatalf("ResolveOptionPick: %v", err)
			}
			break
		}
	}
	for _, c := range g.PlanarDeck.Cards {
		if (c.InstanceID == antarctic || c.InstanceID == unyaro) && c.PlanarTriggersTwice {
			t.Errorf("%s still triggers twice in the planar deck", c.Name)
		}
	}
}

// resolveEncounterBothPlanes resolves the encounter and settles: the
// phenomenon leaves, and the planeswalk-to triggers resolve.
func resolveEncounterBothPlanes(t *testing.T, g *game.Game, fx effectstest.PlaneFixture) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, g.Seats[g.Turn.ActiveSeat].ID)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.FaceUpPlane(g, fx.Oracle); ok {
		t.Fatalf("%s is still face up", fx.Name)
	}
}
