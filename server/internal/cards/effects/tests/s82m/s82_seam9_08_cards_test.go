package testss82m

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_08_cards_test.go — S82 seam S9-08 (#6479, GAP9 batch h016):
// Selfie Preservation and three Scavenger Hunt variants read the Scryfall
// Tagger art tags, driven through the engine; Scavenger Hunt's ten seconds
// run on the table clock (S9-09).

const (
	s908Selfie = "905fead2-3f6b-48e7-89f4-db157569079d"
	s908HatHnt = "4d919a53-6ec9-49be-8632-6b53eeabcfd7"
	s908FoodHn = "05b9c160-e160-455e-8939-6096fae31769"
	s908TailHn = "6478d795-fcf1-4d4f-bc2d-bafd9433efbe"
)

func TestS908CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s908Selfie: "Selfie Preservation", s908HatHnt: "Scavenger Hunt",
		s908FoodHn: "Scavenger Hunt", s908TailHn: "Scavenger Hunt",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s (%s): %v %+v", name, oracle, ok, spec.Name)
		}
	}
}

// s908Art is a printing Tagger has tagged with tags.
func s908Art(tags ...string) *game.PrintedFacts {
	return &game.PrintedFacts{IllustrationID: uuid.NewString(), ArtTagged: true, ArtTags: tags}
}

// s908Library replaces p's library with cards, the first on top.
func s908Library(g *game.Game, p *game.Player, cards ...game.Card) []uuid.UUID {
	ids := make([]uuid.UUID, len(cards))
	g.WithWriteLock(func() {
		p.Library = &game.Zone{Kind: game.ZoneLibrary, Owner: p.ID}
		for i := len(cards) - 1; i >= 0; i-- {
			c := cards[i]
			c.InstanceID = uuid.New()
			c.Owner, c.Controller = p.ID, p.ID
			p.Library.PushTop(c)
			ids[i] = c.InstanceID
		}
	})
	return ids
}

func s908Basic(name string, art *game.PrintedFacts) game.Card {
	return game.Card{Name: name, TypeLine: "Basic Land — " + name, Printed: art}
}

func s908Search(t *testing.T, g *game.Game, who uuid.UUID) *game.PendingChoice {
	t.Helper()
	c := effectstest.PendingOfKind(g, game.PendingChoiceSearchLibrary)
	if c == nil || c.Chooser != who {
		t.Fatalf("no search prompt for the player: %+v", c)
	}
	return c
}

// ---- Selfie Preservation -------------------------------------------------

func s908CastSelfie(t *testing.T) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.InMainPhase(t)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := s908Library(g, me,
		s908Basic("Forest", s908Art("tree")),
		s908Basic("Plains", s908Art()),
		game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Printed: s908Art("tree")},
	)
	effectstest.CastCatalogSpell(t, g, "Selfie Preservation", "Sorcery", s908Selfie, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, ids
}

func TestS908SelfiePreservationPutsATreeLandOntoTheBattlefieldTapped(t *testing.T) {
	g, me, ids := s908CastSelfie(t)
	c := s908Search(t, g, me.ID)
	if !slices.Contains(c.SearchCards, ids[0]) || !slices.Contains(c.SearchCards, ids[1]) || slices.Contains(c.SearchCards, ids[2]) {
		t.Fatalf("candidates %v: want the two basic lands only", c.SearchCards)
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{ids[0]}); err != nil {
		t.Fatal(err)
	}
	effectstest.FrSettle(t, g)
	land := effectstest.FindBattlefieldCardForTest(g, ids[0])
	if land == nil || !land.Tapped || land.Controller != me.ID {
		t.Fatalf("the Forest with a tree is not on the battlefield tapped: %+v", land)
	}
	if me.Hand.Contains(ids[0]) {
		t.Error("the Forest also went to the hand")
	}
}

func TestS908SelfiePreservationPutsALandWithoutATreeIntoTheHand(t *testing.T) {
	g, me, ids := s908CastSelfie(t)
	c := s908Search(t, g, me.ID)
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{ids[1]}); err != nil {
		t.Fatal(err)
	}
	effectstest.FrSettle(t, g)
	if !me.Hand.Contains(ids[1]) {
		t.Fatal("the Plains without a tree is not in the hand")
	}
	if effectstest.FindBattlefieldCardForTest(g, ids[1]) != nil {
		t.Error("the Plains entered the battlefield")
	}
	if me.Library.Size() != 2 {
		t.Errorf("library %d cards, want 2", me.Library.Size())
	}
}

func TestS908SelfiePreservationMayFindNothing(t *testing.T) {
	g, me, ids := s908CastSelfie(t)
	c := s908Search(t, g, me.ID)
	if err := g.ResolveSearchLibrary(c.ID, me.ID, nil); err != nil {
		t.Fatal(err)
	}
	effectstest.FrSettle(t, g)
	if me.Library.Size() != 3 || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Errorf("finding nothing moved a card: library %d", me.Library.Size())
	}
}

// ---- Scavenger Hunt ------------------------------------------------------

type s908Hunt struct {
	g      *game.Game
	me     *game.Player
	hunt   uuid.UUID
	opened uuid.UUID
	wall   *time.Time
}

// s908Visit puts the Scavenger Hunt variant `oracle` on the battlefield, a
// one-card Attraction deck behind it, the library `cards`, and visits it.
func s908Visit(t *testing.T, oracle string, cards ...game.Card) (*s908Hunt, []uuid.UUID) {
	t.Helper()
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	t.Cleanup(game.SetWallClockNowForTest(func() time.Time { return now }))
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	hunt := effectstest.AttractionCard(me.ID, "Scavenger Hunt", oracle, effectstest.EveryNumber...)
	next := effectstest.AttractionCard(me.ID, "Filler Attraction", "", 1)
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(hunt)
		me.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: me.ID}
		me.AttractionDeck.PushTop(next)
	})
	ids := s908Library(g, me, cards...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return &s908Hunt{g: g, me: me, hunt: hunt.InstanceID, opened: next.InstanceID, wall: &now}, ids
}

func (h *s908Hunt) claims() int {
	n := 0
	h.g.ReadSnapshot(func() {
		for _, ev := range h.g.Events {
			if ev.Kind == game.EventClaimPrize && ev.CardID == h.hunt {
				n++
			}
		}
	})
	return n
}

func (h *s908Hunt) tickets() int {
	n := 0
	h.g.ReadSnapshot(func() { n = h.me.Counters["ticket"] })
	return n
}

func (h *s908Hunt) assertPrize(t *testing.T, claimed bool) {
	t.Helper()
	gone := effectstest.FindBattlefieldCardForTest(h.g, h.hunt) == nil
	opened := effectstest.FindBattlefieldCardForTest(h.g, h.opened) != nil
	if claimed {
		if h.claims() != 1 || h.tickets() != 2 || !gone || !opened {
			t.Fatalf("prize: claims %d tickets %d sacrificed %v opened %v; want 1 2 true true", h.claims(), h.tickets(), gone, opened)
		}
		return
	}
	if h.claims() != 0 || h.tickets() != 0 || gone || opened {
		t.Fatalf("no prize expected: claims %d tickets %d sacrificed %v opened %v", h.claims(), h.tickets(), gone, opened)
	}
}

// Every variant's three items are what the card prints, and the visit
// offers exactly the library cards whose art shows the chosen item.
func TestS908ScavengerHuntOffersOnlyTheChosenItem(t *testing.T) {
	type tc struct {
		oracle string
		items  map[string]*game.PrintedFacts // label -> an artwork showing it
		none   *game.PrintedFacts            // an artwork showing none
	}
	for _, c := range []tc{
		{s908HatHnt, map[string]*game.PrintedFacts{
			"a creature wearing a hat": s908Art("hat"),
			"a book or scroll":         s908Art("scroll"),
			"teeth":                    s908Art("teeth"),
		}, s908Art("tree")},
		{s908FoodHn, map[string]*game.PrintedFacts{
			"a humanoid animal or alien": s908Art("alien"),
			"food":                       s908Art("food"),
			"horns and tusks":            s908Art("horns", "tusks"),
		}, s908Art("horns")},
		{s908TailHn, map[string]*game.PrintedFacts{
			"an elf or goblin":                    s908Art("goblin"),
			"a tail":                              s908Art("tail"),
			"a flying creature or flying vehicle": s908Art("flying"),
		}, s908Art("vehicle", "tusks")},
	} {
		labels := make([]string, 0, 3)
		cards := []game.Card{{Name: "Nothing", TypeLine: "Sorcery", Printed: c.none}}
		for label, art := range c.items {
			labels = append(labels, label)
			cards = append(cards, game.Card{Name: label, TypeLine: "Sorcery", Printed: art})
		}
		h, ids := s908Visit(t, c.oracle, cards...)
		chosen := h.g.ChosenOptionOf(h.hunt)
		if !slices.Contains(labels, chosen) {
			t.Fatalf("%s: chose %q, want one of %v", c.oracle, chosen, labels)
		}
		p := s908Search(t, h.g, h.me.ID)
		var want uuid.UUID
		for i, card := range cards {
			if card.Name == chosen {
				want = ids[i]
			}
		}
		if len(p.SearchCards) != 1 || p.SearchCards[0] != want {
			t.Fatalf("%s %q: candidates %v, want only %s", c.oracle, chosen, p.SearchCards, want)
		}
	}
}

// Revealing a card in time claims the prize: {TK}{TK}, then sacrifice it
// and open an Attraction.
func TestS908ScavengerHuntRevealInTimeClaimsThePrize(t *testing.T) {
	all := s908Art("alien", "food", "horns", "tusks")
	h, ids := s908Visit(t, s908FoodHn, game.Card{Name: "Everything", TypeLine: "Sorcery", Printed: all})
	p := s908Search(t, h.g, h.me.ID)
	*h.wall = h.wall.Add(9 * time.Second)
	if err := h.g.ResolveSearchLibrary(p.ID, h.me.ID, []uuid.UUID{ids[0]}); err != nil {
		t.Fatal(err)
	}
	effectstest.FrSettle(t, h.g)
	h.assertPrize(t, true)
	if !h.me.Library.Contains(ids[0]) {
		t.Error("the revealed card left the library")
	}
}

// Ten seconds pass on the table clock: the search has found nothing, so
// no prize; the library is still searched and shuffled.
func TestS908ScavengerHuntTimeRunsOut(t *testing.T) {
	all := s908Art("elf", "tail", "flying")
	h, ids := s908Visit(t, s908TailHn, game.Card{Name: "Everything", TypeLine: "Sorcery", Printed: all})
	p := s908Search(t, h.g, h.me.ID)
	var timer game.WallTimer
	var ok bool
	h.g.ReadSnapshot(func() { timer, ok = h.g.PromptTimerLocked(p.ID) })
	if !ok || timer.LengthMS != 10_000 || timer.Controller != h.me.ID {
		t.Fatalf("prompt timer %+v %v, want ten seconds", timer, ok)
	}
	*h.wall = h.wall.Add(10 * time.Second)
	if !h.g.WallTimersDue() || !h.g.FireEndedWallTimers() {
		t.Fatal("the ten seconds did not run out")
	}
	effectstest.FrSettle(t, h.g)
	if effectstest.PendingOfKind(h.g, game.PendingChoiceSearchLibrary) != nil {
		t.Fatal("the search is still open")
	}
	h.assertPrize(t, false)
	if !h.me.Library.Contains(ids[0]) {
		t.Error("the card left the library")
	}
}

// A pick that reaches the server after the ten seconds does not count.
func TestS908ScavengerHuntLatePickDoesNotCount(t *testing.T) {
	all := s908Art("hat", "book", "teeth")
	h, ids := s908Visit(t, s908HatHnt, game.Card{Name: "Everything", TypeLine: "Sorcery", Printed: all})
	p := s908Search(t, h.g, h.me.ID)
	*h.wall = h.wall.Add(12 * time.Second)
	if err := h.g.ResolveSearchLibrary(p.ID, h.me.ID, []uuid.UUID{ids[0]}); err != nil {
		t.Fatal(err)
	}
	effectstest.FrSettle(t, h.g)
	h.assertPrize(t, false)
}

// Choosing to reveal nothing in time claims nothing.
func TestS908ScavengerHuntRevealingNothingClaimsNothing(t *testing.T) {
	all := s908Art("hat", "book", "teeth")
	h, _ := s908Visit(t, s908HatHnt, game.Card{Name: "Everything", TypeLine: "Sorcery", Printed: all})
	p := s908Search(t, h.g, h.me.ID)
	if err := h.g.ResolveSearchLibrary(p.ID, h.me.ID, nil); err != nil {
		t.Fatal(err)
	}
	effectstest.FrSettle(t, h.g)
	h.assertPrize(t, false)
}
