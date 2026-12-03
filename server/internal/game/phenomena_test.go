package game

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// phenomena_test.go — ADR 0216 slice 5 (GAP7 seam S7-01, #6479):
// phenomena in the communal deck, the encounter (CR 312.5), the
// planeswalk away once no ability of the phenomenon is left to leave the
// stack (CR 704.6f), and the three stored rules phenomena leave behind.

// testPhenomenon is a phenomenon template, as deck.toGameCard builds one.
func testPhenomenon(name string) Card {
	c := testPlane(name)
	c.TypeLine = "Phenomenon"
	return c
}

// encounterTrigger is a test "when you encounter ~" that records how many
// times it resolved.
func encounterTrigger(resolved *int) TriggeredAbility {
	return TriggeredAbility{
		Watches: []EventKind{EventEncounter}, Key: "encounter",
		AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool { return ev.CardID == source.InstanceID },
		Effect: func(*Game, *StackItem) error {
			*resolved++
			return nil
		},
	}
}

// putPhenomenonOnTopLocked mints a phenomenon on top of the planar deck.
func putPhenomenonOnTop(g *Game, name string) Card {
	var c Card
	g.WithWriteLock(func() {
		c = testPhenomenon(name)
		c.InstanceID = uuid.New()
		c.Owner = g.Planechase.Controller
		c.Controller = g.Planechase.Controller
		g.PlanarDeck.PushTop(c)
	})
	return c
}

func phenomenonStateChecks(g *Game) {
	g.WithWriteLock(func() { g.runStateChecksLocked() })
}

func phenomenonEvents(g *Game, kind EventKind, card uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == kind && ev.CardID == card {
			n++
		}
	}
	return n
}

// ADR 0216 §2 for slice 5: the setup asks for phenomena too, keeps only
// those with an encounter ability, and at most CR 901.15a's 2 × players
// of them; a game seeded the same way keeps the same ones.
func TestPhenomenaJoinTheCommunalDeckUpToTheCap(t *testing.T) {
	cards := testPlanes(20)
	with := map[string]bool{}
	for i := range 6 {
		p := testPhenomenon(fmt.Sprintf("Event %d", i))
		cards = append(cards, p)
		with[p.OracleID] = true
	}
	silent := testPhenomenon("Silent Event")
	cards = append(cards, silent)
	installPlanes(t, cards)
	resolved := 0
	withCatalogTriggers(t, func(key string) []TriggeredAbility {
		if with[key] {
			return []TriggeredAbility{encounterTrigger(&resolved)}
		}
		return nil
	})
	kept := func(seed uint64) []string {
		g := newPlanechaseLobby(t, 2)
		if err := g.Start(rand.New(rand.NewPCG(seed, 3))); err != nil {
			t.Fatalf("Start: %v", err)
		}
		var names []string
		planes := 0
		for _, z := range [][]Card{g.PlanarDeckCards(), g.PlanarFaceUpCards()} {
			for _, c := range z {
				if !isPhenomenonCard(&c) {
					planes++
					continue
				}
				if c.OracleID == silent.OracleID {
					t.Errorf("a phenomenon with no encounter ability joined the deck")
				}
				names = append(names, c.Name)
			}
		}
		if planes != 20 {
			t.Errorf("%d planes, want all 20", planes)
		}
		if len(names) != MaxCommunalPlanarPhenomena(2) {
			t.Errorf("%d phenomena %v, want %d", len(names), names, MaxCommunalPlanarPhenomena(2))
		}
		return names
	}
	a, b := kept(5), kept(5)
	if fmt.Sprint(a) != fmt.Sprint(b) {
		t.Errorf("the same seed kept %v then %v", a, b)
	}
}

// CR 312.5, 701.31d, 704.6f: planeswalking to a phenomenon is a
// planeswalk to it and an encounter; its encounter ability triggers; the
// planar controller planeswalks away only once that ability has left the
// stack. (Its restore is checked by the card tests.)
func TestEncounteringAPhenomenonThenPlaneswalkingAway(t *testing.T) {
	g, p := planechaseMain(t)
	ph := putPhenomenonOnTop(g, "Odd Event")
	resolved := 0
	withCatalogTriggers(t, func(key string) []TriggeredAbility {
		if key == ph.OracleID {
			return []TriggeredAbility{encounterTrigger(&resolved)}
		}
		return nil
	})
	forcePlanarFace(t, g, p.ID, 6)
	g.WithWriteLock(func() { g.drainPendingTriggersAPNAPLocked() })
	resolveTop(t, g)

	if up := g.PlanarFaceUpCards(); len(up) != 1 || up[0].InstanceID != ph.InstanceID {
		t.Fatalf("face up %v, want the phenomenon", attrNames(up))
	}
	if phenomenonEvents(g, EventPlaneswalkTo, ph.InstanceID) != 1 || phenomenonEvents(g, EventEncounter, ph.InstanceID) != 1 {
		t.Fatal("turning the phenomenon up was not a planeswalk to it and an encounter")
	}
	if countSourced(g, ph.InstanceID) != 1 {
		t.Fatalf("%d abilities from the phenomenon, want its encounter ability", countSourced(g, ph.InstanceID))
	}
	for _, it := range g.PendingTriggers {
		if it.SourceCardID == ph.InstanceID && it.Controller != p.ID {
			t.Errorf("the encounter ability is controlled by %v, want the planar controller", it.Controller)
		}
	}

	// It waits while the ability has not left the stack.
	phenomenonStateChecks(g)
	if _, ok := faceUpByID(g, ph.InstanceID); !ok {
		t.Fatal("the planar controller planeswalked away while the encounter ability was on the stack")
	}

	// (A registered card's encounter ability is a restore point; the card
	// tests check it. This test trigger is a bare closure.)

	resolveTop(t, g)
	if resolved != 1 {
		t.Fatalf("the encounter ability resolved %d times", resolved)
	}
	phenomenonStateChecks(g)
	if _, ok := faceUpByID(g, ph.InstanceID); ok {
		t.Fatal("the phenomenon is still face up once its ability left the stack (CR 704.6f)")
	}
	up := g.PlanarFaceUpCards()
	if len(up) != 1 || isPhenomenonCard(&up[0]) {
		t.Fatalf("face up %v, want one plane", attrNames(up))
	}
	deck := g.PlanarDeckCards()
	if deck[0].InstanceID != ph.InstanceID || deck[0].IsKnownTo(p.ID) {
		t.Errorf("the phenomenon is not face down on the bottom")
	}
	if phenomenonEvents(g, EventPlaneswalkFrom, ph.InstanceID) != 1 {
		t.Error("no planeswalk away from the phenomenon")
	}
	phenomenonStateChecks(g)
	if phenomenonEvents(g, EventPlaneswalkFrom, up[0].InstanceID) != 0 {
		t.Error("the state check planeswalked away from a plane")
	}
}

// A phenomenon with no encounter ability (a test card; the setup keeps
// none) is planeswalked away from at once, and two in a row are both
// passed by.
func TestAPhenomenonWithNothingWaitingIsPlaneswalkedAwayAtOnce(t *testing.T) {
	g, p := planechaseMain(t)
	first := putPhenomenonOnTop(g, "Quiet Event")
	second := putPhenomenonOnTop(g, "Quieter Event")
	forcePlanarFace(t, g, p.ID, 6)
	g.WithWriteLock(func() { g.drainPendingTriggersAPNAPLocked() })
	resolveTop(t, g)
	phenomenonStateChecks(g)
	for _, c := range g.PlanarFaceUpCards() {
		if isPhenomenonCard(&c) {
			t.Errorf("%s is still face up", c.Name)
		}
	}
	if phenomenonEvents(g, EventEncounter, second.InstanceID) != 1 || phenomenonEvents(g, EventEncounter, first.InstanceID) != 1 {
		t.Error("each phenomenon should have been encountered once")
	}
}

// Chaotic Aether: each blank roll of the planar die is a chaos roll until
// a player planeswalks away from a plane, which a phenomenon is not. The
// state survives a snapshot.
func TestBlankPlanarRollsAreChaosUntilAPlaneIsLeft(t *testing.T) {
	g, p := planechaseMain(t)
	ph := putPhenomenonOnTop(g, "Aether Event")
	g.WithWriteLock(func() { g.SetBlankPlanarRollsAreChaosForEffect() })
	forcePlanarFace(t, g, p.ID, 3)
	if ev, _ := lastRoll(g); ev.PlanarFace != PlanarFaceChaos {
		t.Fatalf("a blank showed %q, want chaos", ev.PlanarFace)
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.RestoreStrict()
	if err != nil || !r.Planechase.BlankIsChaos {
		t.Fatalf("the restore lost the rule: %v", err)
	}
	// Planeswalking to the phenomenon leaves a plane, which ends the
	// rule; set it again with the phenomenon face up, as Chaotic Aether's
	// own encounter ability does.
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(p.ID); err != nil {
			t.Fatal(err)
		}
		g.SetBlankPlanarRollsAreChaosForEffect()
	})
	if _, ok := faceUpByID(g, ph.InstanceID); !ok {
		t.Fatal("the phenomenon is not face up")
	}
	phenomenonStateChecks(g)
	if !g.Planechase.BlankIsChaos {
		t.Fatal("planeswalking away from a phenomenon ended the rule")
	}
	forcePlanarFace(t, g, p.ID, 4)
	if ev, _ := lastRoll(g); ev.PlanarFace != PlanarFaceChaos {
		t.Fatalf("a blank showed %q, want chaos", ev.PlanarFace)
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(p.ID); err != nil {
			t.Fatal(err)
		}
	})
	if g.Planechase.BlankIsChaos {
		t.Fatal("planeswalking away from a plane did not end the rule")
	}
	forcePlanarFace(t, g, p.ID, 4)
	if ev, _ := lastRoll(g); ev.PlanarFace != PlanarFaceBlank {
		t.Fatalf("a blank showed %q after the rule ended", ev.PlanarFace)
	}
}

// Fixed Point in Time: until your next turn, the planeswalking ability
// makes chaos ensue instead; a planeswalk an effect asks for is left
// alone; the rule ends as its controller's next turn begins.
func TestPlanarDieWalksAreChaosUntilYourNextTurn(t *testing.T) {
	g, p := planechaseMain(t)
	from := g.PlanarFaceUpCards()[0]
	source := uuid.New()
	g.WithWriteLock(func() {
		if !g.PlanarDieWalksAreChaosUntilYourNextTurnForEffect(source, p.ID, "Fixed Point in Time") {
			t.Fatal("no record")
		}
	})
	forcePlanarFace(t, g, p.ID, 6)
	g.WithWriteLock(func() { g.drainPendingTriggersAPNAPLocked() })
	resolveTop(t, g)
	if up := g.PlanarFaceUpCards(); len(up) != 1 || up[0].InstanceID != from.InstanceID {
		t.Fatal("the planeswalking ability planeswalked under the rule")
	}
	chaos := 0
	for _, ev := range g.Events {
		if ev.Kind == EventChaosEnsues && ev.Actor == p.ID && ev.Source == source {
			chaos++
		}
	}
	if chaos != 1 {
		t.Fatalf("chaos ensued %d times, want 1", chaos)
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(p.ID); err != nil {
			t.Fatal(err)
		}
	})
	if up := g.PlanarFaceUpCards(); len(up) == 1 && up[0].InstanceID == from.InstanceID {
		t.Fatal("an effect's planeswalk was replaced too")
	}
	if _, ok := g.planarDieWalkIsChaosLocked(); !ok {
		t.Fatal("the rule ended early")
	}
}

// Probability Flux: every roll, by any player, is one die more and the
// roller chooses the one to ignore.
func TestEachRollIsOneDieMoreAndTheRollerIgnoresOne(t *testing.T) {
	g, p := planechaseMain(t)
	other := g.Seats[1-g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		if !g.EachRollOneMoreDieUntilYourNextTurnForEffect(uuid.New(), p.ID, "Probability Flux") {
			t.Fatal("no record")
		}
	})
	for _, roller := range []*Player{p, other} {
		g.WithWriteLock(func() {
			if err := g.RollDiceThenForEffect(DiceRoll{Player: roller.ID, Sides: 20, N: 1}); err != nil {
				t.Fatal(err)
			}
		})
		if len(g.PendingChoices) != 1 {
			t.Fatalf("%d pending choices, want the ignore prompt", len(g.PendingChoices))
		}
		pc := g.PendingChoices[0]
		if pc.Chooser != roller.ID || len(pc.PickOptions) != 2 {
			t.Fatalf("the prompt goes to %v with %d options, want the roller with 2", pc.Chooser, len(pc.PickOptions))
		}
		if err := g.ResolveOptionPick(pc.ID, pc.Chooser, 0); err != nil {
			t.Fatal(err)
		}
	}
}

func faceUpByID(g *Game, id uuid.UUID) (Card, bool) {
	for _, c := range g.PlanarFaceUpCards() {
		if c.InstanceID == id {
			return c, true
		}
	}
	return Card{}, false
}
