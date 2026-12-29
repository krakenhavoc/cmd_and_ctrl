package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// archenemy_test.go — ADR 0231 (GAP7 seam S7-19, #6479): the Archenemy
// table option, the scheme deck, setting a scheme in motion (CR 701.32,
// 904.9), the non-ongoing scheme's return to the bottom (CR 704.6e), and
// abandoning an ongoing scheme (CR 701.33). Every scheme here comes from a
// small in-memory source, never the Scryfall dump.

type fakeSchemeSource struct{ cards []Card }

func (f fakeSchemeSource) SchemeCards() []Card { return append([]Card(nil), f.cards...) }

// testScheme is a scheme template, as deck.toGameCard would build one.
func testScheme(name string, ongoing bool) Card {
	c := NewCard(name, uuid.Nil)
	c.OracleID = uuid.NewSHA1(uuid.NameSpaceOID, []byte("scheme "+name)).String()
	c.TypeLine = "Scheme"
	if ongoing {
		c.TypeLine = "Ongoing Scheme"
	}
	c.Layout = "scheme"
	return c
}

// testSchemes is n non-ongoing scheme templates in oracle-ID order.
func testSchemes(n int) []Card {
	out := make([]Card, n)
	for i := range out {
		out[i] = testScheme(fmt.Sprintf("Scheme %02d", i+1), false)
	}
	slices.SortFunc(out, func(a, b Card) int { return strings.Compare(a.OracleID, b.OracleID) })
	return out
}

// setInMotionTrigger is a test "When you set this scheme in motion" that
// counts its resolutions.
func setInMotionTrigger(resolved *int) TriggeredAbility {
	return TriggeredAbility{
		Watches: []EventKind{EventSetInMotion}, Key: "set-in-motion",
		AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
			return ev.CardID == source.InstanceID && ev.Actor == source.Controller
		},
		Effect: func(*Game, *StackItem) error {
			*resolved++
			return nil
		},
	}
}

// installSchemes installs the source and gives every scheme in it the
// counting trigger, so each is playable.
func installSchemes(t *testing.T, cards []Card, resolved *int) {
	t.Helper()
	prev := SchemeCards
	SchemeCards = fakeSchemeSource{cards: cards}
	t.Cleanup(func() { SchemeCards = prev })
	keys := map[string]bool{}
	for _, c := range cards {
		keys[c.OracleID] = true
	}
	withCatalogTriggers(t, func(key string) []TriggeredAbility {
		if keys[key] {
			return []TriggeredAbility{setInMotionTrigger(resolved)}
		}
		return nil
	})
}

func newArchenemyLobby(t *testing.T, seats, setting int) *Game {
	t.Helper()
	g := NewGame()
	for i := range seats {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Archenemy: &setting}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	return g
}

// keepAllFromStart keeps every opening hand in turn order from the
// starting player, the order the mulligan window asks in.
func keepAllFromStart(t *testing.T, g *Game) {
	t.Helper()
	for i := range g.Seats {
		p := g.Seats[(g.StartingSeat+i)%len(g.Seats)]
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
}

func archenemyOf(t *testing.T, g *Game) *Player {
	t.Helper()
	for _, p := range g.Seats {
		if p.Archenemy {
			return p
		}
	}
	t.Fatal("no archenemy")
	return nil
}

func eventsOf(g *Game, kind EventKind, card uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == kind && ev.CardID == card {
			n++
		}
	}
	return n
}

// The option deals the chosen seat a twenty-card scheme deck of different
// names, gives them 60 life and the first turn (CR 904.3, 904.6, 904.13b,
// 904.13d), and is locked once the game starts.
func TestArchenemyStartDealsTheSchemeDeckAndTheFirstTurn(t *testing.T) {
	resolved := 0
	installSchemes(t, testSchemes(25), &resolved)
	g := newArchenemyLobby(t, 4, 3)
	if err := g.Start(rand.New(rand.NewPCG(7, 3))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	arch := archenemyOf(t, g)
	if arch.Seat != 2 {
		t.Fatalf("the archenemy is seat %d, want the chosen seat 3 (index 2)", arch.Seat)
	}
	deck := arch.SchemeDeckCards()
	if len(deck) != SchemeDeckSize {
		t.Fatalf("%d schemes, want %d", len(deck), SchemeDeckSize)
	}
	names := map[string]bool{}
	for _, c := range deck {
		if names[c.Name] {
			t.Errorf("%s is in the scheme deck twice (CR 904.13d)", c.Name)
		}
		names[c.Name] = true
		if c.Owner != arch.ID || c.Controller != arch.ID || len(c.KnownBy) != 0 {
			t.Errorf("%s: owner %v controller %v knowers %v; want the archenemy's, face down", c.Name, c.Owner, c.Controller, c.KnownBy)
		}
	}
	for _, p := range g.Seats {
		want := g.Settings.StartingLife
		if p.Archenemy {
			want = ArchenemyStartingLife
		} else if p.SchemeDeck != nil {
			t.Errorf("seat %d has a scheme deck", p.Seat)
		}
		if p.Life != want {
			t.Errorf("seat %d starts at %d life, want %d", p.Seat, p.Life, want)
		}
	}
	keepAllFromStart(t, g)
	if g.Turn.ActiveSeat != arch.Seat {
		t.Errorf("seat %d takes the first turn, want the archenemy (CR 904.6)", g.Turn.ActiveSeat)
	}
	off := 0
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Archenemy: &off}); !errors.Is(err, ErrArchenemyLocked) {
		t.Errorf("turning the option off mid-game: %v, want ErrArchenemyLocked", err)
	}
}

// "Random" picks the same seat for the same key, and the deck order is the
// same; a table without the option has no scheme state at all.
func TestArchenemyRandomSeatIsSeededAndTheOptionIsOffByDefault(t *testing.T) {
	resolved := 0
	installSchemes(t, testSchemes(25), &resolved)
	run := func() (int, []string) {
		g := newArchenemyLobby(t, 4, ArchenemyRandom)
		if err := g.Start(rand.New(rand.NewPCG(9, 9))); err != nil {
			t.Fatalf("Start: %v", err)
		}
		arch := archenemyOf(t, g)
		var order []string
		for _, c := range arch.SchemeDeckCards() {
			order = append(order, c.Name)
		}
		return arch.Seat, order
	}
	s1, o1 := run()
	s2, o2 := run()
	if s1 != s2 || fmt.Sprint(o1) != fmt.Sprint(o2) {
		t.Errorf("the same key chose seat %d %v then seat %d %v", s1, o1, s2, o2)
	}

	g := newRestorableGame(t)
	for _, p := range g.Seats {
		if p.Archenemy || p.SchemeDeck != nil {
			t.Fatalf("scheme state on a plain table")
		}
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "schemeDeck") || strings.Contains(string(raw), `"archenemy"`) {
		t.Error("a plain table's snapshot names the archenemy option")
	}
}

// Start is refused, and nothing moves, with fewer than ten catalogued
// schemes, with no source, or with a chosen seat that is not at the table.
func TestArchenemyStartRefusals(t *testing.T) {
	resolved := 0
	installSchemes(t, testSchemes(MinSchemeDeck-1), &resolved)
	g := newArchenemyLobby(t, 2, 1)
	if err := g.Start(rand.New(rand.NewPCG(1, 1))); !errors.Is(err, ErrSchemeDeckTooSmall) {
		t.Fatalf("Start with 9 schemes: %v, want ErrSchemeDeckTooSmall", err)
	}
	if g.State != StateLobby {
		t.Fatal("a refused Start left the lobby")
	}
	installSchemes(t, testSchemes(MinSchemeDeck), &resolved)
	g = newArchenemyLobby(t, 2, 4)
	if err := g.Start(rand.New(rand.NewPCG(1, 1))); !errors.Is(err, ErrArchenemySeat) {
		t.Fatalf("Start with seat 4 of 2: %v, want ErrArchenemySeat", err)
	}
	prev := SchemeCards
	SchemeCards = nil
	t.Cleanup(func() { SchemeCards = prev })
	g = newArchenemyLobby(t, 2, 1)
	if err := g.Start(rand.New(rand.NewPCG(1, 1))); !errors.Is(err, ErrNoSchemeCards) {
		t.Fatalf("Start with no source: %v, want ErrNoSchemeCards", err)
	}
	bad := 9
	if err := (SettingsPatch{Archenemy: &bad}).Validate(); !errors.Is(err, ErrInvalidSetting) {
		t.Errorf("seat 9: %v, want ErrInvalidSetting", err)
	}
}

// archenemyGame is a started two-seat Archenemy game (seat 1 the
// archenemy) with the hands kept, at the archenemy's turn-1 draw step.
func archenemyGame(t *testing.T, cards []Card, resolved *int) (*Game, *Player) {
	t.Helper()
	return archenemyGameSeats(t, cards, resolved, 2)
}

func archenemyGameSeats(t *testing.T, cards []Card, resolved *int, seats int) (*Game, *Player) {
	t.Helper()
	installSchemes(t, cards, resolved)
	g := newArchenemyLobby(t, seats, 1)
	if err := g.Start(rand.New(rand.NewPCG(5, 5))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	keepAllFromStart(t, g)
	return g, archenemyOf(t, g)
}

// CR 904.9, 701.32, 704.6e: as the archenemy's precombat main phase begins
// the top scheme is set in motion; its trigger fires; once it has left the
// stack the non-ongoing scheme goes face down to the bottom.
func TestSettingASchemeInMotionThenItGoesToTheBottom(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	top := arch.SchemeDeckCards()[len(arch.SchemeDeckCards())-1]
	advanceIntoStep(t, g, StepPrecombatMain)
	if eventsOf(g, EventSetInMotion, top.InstanceID) != 1 {
		t.Fatal("the top scheme was not set in motion as the precombat main phase began")
	}
	up := g.SchemesOf(arch.ID)
	if len(up) != 1 || up[0].InstanceID != top.InstanceID {
		t.Fatalf("face up %v, want the top scheme", up)
	}
	if !up[0].IsKnownTo(g.Seats[1].ID) {
		t.Error("the face-up scheme is hidden from the team")
	}
	if len(g.EmblemsForPlayer(arch.ID)) != 0 {
		t.Error("a face-up scheme is listed as an emblem")
	}
	if len(arch.SchemeDeckCards()) != 11 {
		t.Errorf("%d schemes left, want 11", len(arch.SchemeDeckCards()))
	}
	g.WithWriteLock(func() { g.drainPendingTriggersAPNAPLocked() })
	if countSourced(g, top.InstanceID) != 1 {
		t.Fatalf("%d abilities from the scheme, want its set-in-motion trigger", countSourced(g, top.InstanceID))
	}
	phenomenonStateChecks(g)
	if len(g.SchemesOf(arch.ID)) != 1 {
		t.Fatal("the scheme left while its ability was on the stack (CR 704.6e)")
	}
	resolveTop(t, g)
	if resolved != 1 {
		t.Fatalf("the set-in-motion ability resolved %d times", resolved)
	}
	phenomenonStateChecks(g)
	if len(g.SchemesOf(arch.ID)) != 0 {
		t.Fatal("the non-ongoing scheme is still face up once its ability left the stack")
	}
	deck := arch.SchemeDeckCards()
	if deck[0].InstanceID != top.InstanceID || deck[0].IsKnownTo(arch.ID) {
		t.Error("the scheme is not face down on the bottom of the scheme deck")
	}
}

// No scheme is set in motion on another player's turn.
func TestNoSchemeIsSetInMotionOnTheTeamsTurn(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 1 - arch.Seat
		g.Turn.Step = StepPrecombatMain
		g.runStepEntryHooksLocked()
	})
	if len(arch.SchemeDeckCards()) != 12 || len(g.SchemesOf(arch.ID)) != 0 {
		t.Fatal("a scheme was set in motion on the team's turn")
	}
	if g.SetSchemeInMotionForEffect(g.Seats[1-arch.Seat].ID) {
		t.Error("a player who is not the archenemy set a scheme in motion (CR 701.32a)")
	}
}

// CR 904.11, 701.33: an ongoing scheme stays face up until abandoned;
// abandoning it puts it face down on the bottom and is announced; a
// non-ongoing scheme cannot be abandoned.
func TestAnOngoingSchemeStaysUntilAbandoned(t *testing.T) {
	resolved := 0
	cards := testSchemes(11)
	ongoing := testScheme("Lasting Plot", true)
	cards = append(cards, ongoing)
	g, arch := archenemyGame(t, cards, &resolved)
	var id uuid.UUID
	g.WithWriteLock(func() {
		for _, c := range arch.SchemeDeck.Cards {
			if c.OracleID == ongoing.OracleID {
				id = c.InstanceID
			}
		}
		c, _ := arch.SchemeDeck.Remove(id)
		arch.SchemeDeck.PushTop(c)
		if !g.SetSchemeInMotionForEffect(arch.ID) {
			t.Fatal("not set in motion")
		}
		g.drainPendingTriggersAPNAPLocked()
	})
	resolveTop(t, g)
	phenomenonStateChecks(g)
	phenomenonStateChecks(g)
	if len(g.SchemesOf(arch.ID)) != 1 {
		t.Fatal("the ongoing scheme left the face-up schemes on its own")
	}
	g.WithWriteLock(func() {
		if !g.AddCounterToSchemeForEffect(id, "doom", 2) {
			t.Error("no counter on the face-up scheme")
		}
		if !g.AbandonSchemeForEffect(id) {
			t.Fatal("not abandoned")
		}
		if g.AbandonSchemeForEffect(id) {
			t.Error("abandoned twice")
		}
	})
	if len(g.SchemesOf(arch.ID)) != 0 || eventsOf(g, EventAbandonScheme, id) != 1 {
		t.Fatal("the abandoned scheme is still face up, or no abandon was announced")
	}
	if bottom := arch.SchemeDeckCards()[0]; bottom.InstanceID != id || len(bottom.Counters) != 0 {
		t.Error("the abandoned scheme is not on the bottom, face down with no counters")
	}
	// A non-ongoing scheme cannot be abandoned (CR 701.33a).
	g.WithWriteLock(func() {
		g.SetSchemeInMotionForEffect(arch.ID)
		up := g.SchemesOf(arch.ID)
		if len(up) != 1 || g.AbandonSchemeForEffect(up[0].InstanceID) {
			t.Error("a non-ongoing scheme was abandoned")
		}
	})
}

// The scheme state rides the snapshot and a clone: the archenemy, the deck
// order and a face-up ongoing scheme.
func TestArchenemyStateSurvivesASnapshotAndAClone(t *testing.T) {
	resolved := 0
	cards := testSchemes(11)
	cards = append(cards, testScheme("Lasting Plot", true))
	g, arch := archenemyGame(t, cards, &resolved)
	g.WithWriteLock(func() {
		for arch.SchemeDeck.Cards[len(arch.SchemeDeck.Cards)-1].TypeLine != "Ongoing Scheme" {
			c, _ := arch.SchemeDeck.PopTop()
			arch.SchemeDeck.PushBottom(c)
		}
		g.SetSchemeInMotionForEffect(arch.ID)
	})
	order := func(g *Game) string {
		a := archenemyOf(t, g)
		var s []string
		for _, c := range a.SchemeDeckCards() {
			s = append(s, c.InstanceID.String())
		}
		for _, c := range g.SchemesOf(a.ID) {
			s = append(s, "up:"+c.InstanceID.String())
		}
		return fmt.Sprintf("%d %v %d", a.Seat, s, a.Life)
	}
	want := order(g)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got := order(r); got != want {
		t.Errorf("restored %s, want %s", got, want)
	}
	if got := order(g.Clone()); got != want {
		t.Errorf("cloned %s, want %s", got, want)
	}
}

// An archenemy who leaves ends the game (ADR 0231 slice 2b, #10028): the
// team is the only side left and wins (CR 104.2c). The departure that ends
// the game keeps the final board (ADR 0060 Decision 5), so the schemes stay
// where they were rather than leaving with the archenemy (CR 800.4a's
// sweep is for a game that goes on).
func TestALeavingArchenemyEndsTheGameAndKeepsTheSchemes(t *testing.T) {
	resolved := 0
	g, arch := archenemyGameSeats(t, testSchemes(12), &resolved, 3)
	g.WithWriteLock(func() { g.SetSchemeInMotionForEffect(arch.ID) })
	if err := g.Concede(arch.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want the game over once the archenemy left", g.State)
	}
	if got := g.Outcome.WinnerSeatList(); len(got) != 2 || slices.Contains(got, arch.Seat) {
		t.Errorf("winners %v, want the two team members", got)
	}
	if len(arch.SchemeDeckCards()) != 11 || len(g.SchemesOf(arch.ID)) != 1 {
		t.Errorf("%d schemes in the deck and %d face up after the game ended, want the board kept (11 and 1)", len(arch.SchemeDeckCards()), len(g.SchemesOf(arch.ID)))
	}
}
