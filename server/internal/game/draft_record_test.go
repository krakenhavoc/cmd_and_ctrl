package game

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// The draft record (#6102): what a drafted deck brings to its table.
// CR 905.2b: "Some cards instruct players to reveal them as they're
// drafted and then note some information, such as a number or color.
// This information can be referred to by other abilities during the
// game."

// draftedGame seats two players, gives each the record, and starts.
func draftedGame(t *testing.T, recs ...*DraftRecord) *Game {
	t.Helper()
	g := NewGame()
	for i := range 2 {
		p, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1)))
		if err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
		if i < len(recs) {
			if err := g.SetDraftRecord(p.ID, recs[i]); err != nil {
				t.Fatalf("SetDraftRecord: %v", err)
			}
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

func TestDraftHighestNumberReadsTheNotesForThatName(t *testing.T) {
	g := draftedGame(t, &DraftRecord{Seat: 3, Notes: []DraftNote{
		{Card: "Garbage Fire", Kind: DraftNoteNumber, Number: 4},
		{Card: "Garbage Fire", Kind: DraftNoteNumber, Number: 9},
		{Card: "Pyretic Hunter", Kind: DraftNoteNumber, Number: 12},
		{Card: "Cogwork Tracker", Kind: DraftNotePlayer, Seat: 5},
	}}, &DraftRecord{Seat: 5})
	p0, p1 := g.Seats[0].ID, g.Seats[1].ID
	g.mu.RLock()
	defer g.mu.RUnlock()
	if n, ok := g.DraftHighestNumber(p0, "Garbage Fire"); !ok || n != 9 {
		t.Fatalf("highest Garbage Fire note = %d, %v; want 9", n, ok)
	}
	if _, ok := g.DraftHighestNumber(p0, "Lurking Automaton"); ok {
		t.Fatal("a name never noted has a number")
	}
	// The other player drafted, and noted nothing.
	if _, ok := g.DraftHighestNumber(p1, "Garbage Fire"); ok {
		t.Fatal("another player's notes were read")
	}
	if got := g.DraftNotedPlayers(p0, "Cogwork Tracker"); !reflect.DeepEqual(got, []uuid.UUID{p1}) {
		t.Fatalf("noted players = %v, want the player of draft seat 5", got)
	}
}

// A player whose deck was not drafted noted nothing: the draft-dependent
// text of a card reads no value, as ante text does (#5724).
func TestAPlayerWithNoDraftNotedNothing(t *testing.T) {
	g := newActiveGame(t)
	p := g.Seats[0].ID
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.DraftRecordOf(p) != nil {
		t.Fatal("an undrafted deck has a record")
	}
	if _, ok := g.DraftHighestNumber(p, "Garbage Fire"); ok {
		t.Fatal("an undrafted deck has a noted number")
	}
	if got := g.DraftNotedPlayers(p, "Cogwork Tracker"); len(got) != 0 {
		t.Fatalf("an undrafted deck noted %v", got)
	}
}

// A noted seat that is not at this table names nobody here.
func TestANotedSeatAtAnotherTableNamesNobody(t *testing.T) {
	g := draftedGame(t, &DraftRecord{Seat: 0, Notes: []DraftNote{{Card: "Cogwork Tracker", Kind: DraftNotePlayer, Seat: 6}}}, &DraftRecord{Seat: 1})
	g.mu.RLock()
	defer g.mu.RUnlock()
	if got := g.DraftNotedPlayers(g.Seats[0].ID, "Cogwork Tracker"); len(got) != 0 {
		t.Fatalf("noted players = %v, want nobody", got)
	}
}

// The record is set before the game starts, never after.
func TestTheDraftRecordIsRefusedOnceTheGameHasStarted(t *testing.T) {
	g := newActiveGame(t)
	if err := g.SetDraftRecord(g.Seats[0].ID, &DraftRecord{}); err != ErrGameNotInLobby {
		t.Fatalf("SetDraftRecord after Start = %v, want ErrGameNotInLobby", err)
	}
}

// The record is carried by the snapshot (additive within v9) and by
// Clone, and the copy shares nothing with the original.
func TestTheDraftRecordRoundTrips(t *testing.T) {
	rec := &DraftRecord{Seat: 2, Notes: []DraftNote{
		{Card: "Garbage Fire", Kind: DraftNoteNumber, Number: 7},
		{Card: "Paliano Vanguard", Kind: DraftNoteTypes, Values: []string{"Human", "Soldier"}},
	}}
	g := draftedGame(t, rec)
	_, restored := roundTrip(t, g)
	got := restored.DraftRecordCopy(restored.Seats[0].ID)
	// The deal asked its pregame question (draft_pregame.go): that flag
	// is the game's, not the draft's.
	if got != nil {
		got.PregameAsked = false
	}
	if !reflect.DeepEqual(got, rec) {
		t.Fatalf("restored record %+v, want %+v", got, rec)
	}
	if restored.DraftRecordCopy(restored.Seats[1].ID) != nil {
		t.Fatal("the undrafted seat restored with a record")
	}
	c := g.Clone()
	c.Seats[0].Draft.Notes[1].Values[0] = "Elf"
	if g.Seats[0].Draft.Notes[1].Values[0] != "Human" {
		t.Fatal("Clone shares the record's notes with the original")
	}
}

// The next game of a match is played by the same drafted decks, so it
// keeps the notes.
func TestTheNextGameOfAMatchKeepsTheDraftRecord(t *testing.T) {
	rec := &DraftRecord{Seat: 1, Notes: []DraftNote{{Card: "Lurking Automaton", Kind: DraftNoteNumber, Number: 5}}}
	g := draftedGame(t, rec)
	np := restartedPlayer(g.Seats[0])
	if !reflect.DeepEqual(np.Draft, rec) {
		t.Fatalf("the restarted player has %+v, want %+v", np.Draft, rec)
	}
}
