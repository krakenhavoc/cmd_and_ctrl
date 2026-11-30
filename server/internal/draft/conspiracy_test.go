package draft

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The draft-time text of Conspiracy cards (#6102): what is revealed and
// noted as a card is drafted (CR 905.2b), and what a seat's record hands
// to the games.

// fixedDealer deals the packs it holds, in order: round by round, seat
// by seat.
type fixedDealer struct{ packs [][]Card }

func (f fixedDealer) Pack(*rand.Rand) ([]Card, error) {
	return nil, fmt.Errorf("fixedDealer only deals")
}

func (f fixedDealer) Deal(_ *rand.Rand, n int) ([][]Card, error) {
	if n != len(f.packs) {
		return nil, fmt.Errorf("fixedDealer holds %d packs, asked for %d", len(f.packs), n)
	}
	out := make([][]Card, n)
	for i, p := range f.packs {
		out[i] = append([]Card(nil), p...)
	}
	return out, nil
}

// named is a draft card of a real oracle id, or a filler.
func named(name string) Card {
	for id, t := range draftTexts {
		if t.name == name {
			return Card{OracleID: id, Name: name, TypeLine: "Creature — Construct", ScryfallID: uuid.NewSHA1(uuid.NameSpaceOID, []byte(name))}
		}
	}
	return Card{OracleID: uuid.NewSHA1(uuid.NameSpaceOID, []byte("oracle "+name)), ScryfallID: uuid.NewSHA1(uuid.NameSpaceOID, []byte(name)), Name: name, TypeLine: "Creature — Bear"}
}

// fillers is n filler cards named prefix 1..n.
func fillers(prefix string, n int) []Card {
	out := make([]Card, n)
	for i := range out {
		out[i] = named(fmt.Sprintf("%s %d", prefix, i+1))
	}
	return out
}

// conspiracyDraft starts a two-seat pick-one draft of fixed packs of
// four cards, both seats people, and returns it with the seat ids.
func conspiracyDraft(t *testing.T, packs [][]Card) (*Draft, []uuid.UUID) {
	t.Helper()
	d, seats := newDraft(t, PickOne, 2, 2, 7)
	if err := d.Start(seats[0], fixedDealer{packs}, t0); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return d, seats
}

// pickNamed has a seat take the card of that name from its pack.
func pickNamed(t *testing.T, d *Draft, seat uuid.UUID, name string) {
	t.Helper()
	for _, c := range d.HeldPack(seat) {
		if c.Name == name {
			if err := d.Pick(seat, []string{c.ID}, t0); err != nil {
				t.Fatalf("Pick %s: %v", name, err)
			}
			return
		}
	}
	t.Fatalf("%s is not in the pack the seat holds", name)
}

// sixPacks is three rounds of two packs of four: pack (r, s) is the
// one seat s opens in round r.
func sixPacks(edit func(r, s int, p []Card) []Card) [][]Card {
	var out [][]Card
	for r := range Rounds {
		for s := range 2 {
			p := fillers(fmt.Sprintf("R%dS%d", r+1, s), 4)
			if edit != nil {
				p = edit(r, s, p)
			}
			out = append(out, p)
		}
	}
	return out
}

// CR 905.2b: "Some cards instruct players to reveal them as they're
// drafted and then note some information, such as a number ... This
// information can be referred to by other abilities during the game.
// Any player can look at this information at any time during the draft
// or game." Garbage Fire notes "how many cards you've drafted this
// draft round, including this card".
func TestGarbageFireNotesHowManyCardsDraftedThisRound(t *testing.T) {
	d, seats := conspiracyDraft(t, sixPacks(func(r, s int, p []Card) []Card {
		// Seat 0 opens Garbage Fire in round 1 and takes it as the third
		// card it drafts that round, when its pack comes back.
		if r == 0 && s == 0 {
			p[3] = named("Garbage Fire")
		}
		return p
	}))
	pickNamed(t, d, seats[0], "R1S0 1")
	pickNamed(t, d, seats[1], "R1S1 1")
	pickNamed(t, d, seats[0], "R1S1 2")
	pickNamed(t, d, seats[1], "R1S0 2")
	pickNamed(t, d, seats[0], "Garbage Fire")

	want := game.DraftNote{Card: "Garbage Fire", Kind: game.DraftNoteNumber, Number: 3}
	if got := d.Notes(0); len(got) != 1 || got[0].Card != want.Card || got[0].Kind != want.Kind || got[0].Number != want.Number {
		t.Fatalf("seat 0 noted %+v, want %+v", got, want)
	}
	// Revealed to every seat, the other included.
	other, _ := d.ViewFor(seats[1], t0, nil)
	if len(other.Reveals) != 1 || other.Reveals[0].Card.Name != "Garbage Fire" || other.Reveals[0].Seat != 0 ||
		other.Reveals[0].Note == nil || other.Reveals[0].Note.Number != 3 {
		t.Fatalf("seat 1 sees reveals %+v, want seat 0's Garbage Fire noting 3", other.Reveals)
	}
	if len(other.Players[0].Notes) != 1 {
		t.Fatalf("seat 1 sees seat 0's notes %+v, want the one", other.Players[0].Notes)
	}
	// The count starts again each round: nothing noted by seat 1.
	if got := d.Notes(1); len(got) != 0 {
		t.Fatalf("seat 1 noted %+v, want nothing", got)
	}
	rec := d.Record(0)
	if rec == nil || rec.Seat != 0 || len(rec.Notes) != 1 || rec.Notes[0].Number != 3 {
		t.Fatalf("Record(0) = %+v, want seat 0 with the note of 3", rec)
	}
}

// The count is of this draft round only: a Garbage Fire opened in round
// two notes 1.
func TestTheRoundCountStartsAgainEachRound(t *testing.T) {
	d, seats := conspiracyDraft(t, sixPacks(func(r, s int, p []Card) []Card {
		if r == 1 && s == 0 {
			p[0] = named("Lurking Automaton")
		}
		return p
	}))
	for d.Round() == 1 {
		for _, id := range seats {
			if err := d.Pick(id, firstCards(d, id), t0); err != nil {
				t.Fatal(err)
			}
		}
	}
	pickNamed(t, d, seats[0], "Lurking Automaton")
	if got := d.Notes(0); len(got) != 1 || got[0].Number != 1 || got[0].Card != "Lurking Automaton" {
		t.Fatalf("seat 0 noted %+v, want Lurking Automaton 1", got)
	}
}

// Cogwork Tracker: "Reveal this card as you draft it and note the player
// who passed it to you." A Tracker opened in a pack was passed by nobody,
// so nothing is noted; one passed by the other seat notes that seat.
func TestCogworkTrackerNotesThePlayerWhoPassedIt(t *testing.T) {
	d, seats := conspiracyDraft(t, sixPacks(func(r, s int, p []Card) []Card {
		if r == 0 {
			p[3] = named("Cogwork Tracker")
		}
		return p
	}))
	// Seat 0 takes the Tracker from the pack it opened.
	pickNamed(t, d, seats[0], "Cogwork Tracker")
	if got := d.Notes(0); len(got) != 0 {
		t.Fatalf("a Tracker opened by its drafter noted %+v, want nothing", got)
	}
	if len(d.Reveals()) != 1 {
		t.Fatalf("the Tracker was not revealed: %+v", d.Reveals())
	}
	pickNamed(t, d, seats[1], "R1S1 1")
	// Seat 0 now holds seat 1's pack, which still has its Tracker.
	pickNamed(t, d, seats[0], "Cogwork Tracker")
	got := d.Notes(0)
	if len(got) != 1 || got[0].Kind != game.DraftNotePlayer || got[0].Seat != 1 {
		t.Fatalf("seat 0 noted %+v, want the player in seat 1", got)
	}
}

// Aether Searcher: "Reveal this card as you draft it. Reveal the next
// card you draft and note its name."
func TestAetherSearcherNotesTheNextCardDrafted(t *testing.T) {
	d, seats := conspiracyDraft(t, sixPacks(func(r, s int, p []Card) []Card {
		if r == 0 && s == 0 {
			p[0] = named("Aether Searcher")
		}
		return p
	}))
	pickNamed(t, d, seats[0], "Aether Searcher")
	pickNamed(t, d, seats[1], "R1S1 1")
	if got := d.Notes(0); len(got) != 0 {
		t.Fatalf("noted %+v before the next card was drafted", got)
	}
	pickNamed(t, d, seats[0], "R1S1 3")
	got := d.Notes(0)
	if len(got) != 1 || got[0].Card != "Aether Searcher" || got[0].Kind != game.DraftNoteName || got[0].Name != "R1S1 3" {
		t.Fatalf("seat 0 noted %+v, want Aether Searcher naming R1S1 3", got)
	}
	r := d.Reveals()
	if len(r) != 2 || r[1].Card.Name != "R1S1 3" || r[1].Why != "Aether Searcher" {
		t.Fatalf("reveals %+v, want the Searcher then the card it revealed", r)
	}
	// Only the next card: the one after is neither revealed nor noted.
	pickNamed(t, d, seats[1], "R1S0 2")
	pickNamed(t, d, seats[0], "R1S0 3")
	if len(d.Notes(0)) != 1 || len(d.Reveals()) != 2 {
		t.Fatalf("a later card was noted or revealed: %+v %+v", d.Notes(0), d.Reveals())
	}
}

// A seat that drafted none of these cards has an empty record: its games
// read no notes, as a constructed table's do.
func TestASeatThatNotedNothingHasAnEmptyRecord(t *testing.T) {
	d, seats := conspiracyDraft(t, sixPacks(nil))
	for d.State() == StatePicking {
		for _, id := range seats {
			if err := d.Pick(id, firstCards(d, id), t0); err != nil {
				t.Fatal(err)
			}
		}
	}
	rec := d.Record(1)
	if rec == nil || rec.Seat != 1 || len(rec.Notes) != 0 || len(d.Reveals()) != 0 {
		t.Fatalf("Record(1) = %+v, reveals %+v; want seat 1 with nothing", rec, d.Reveals())
	}
}
