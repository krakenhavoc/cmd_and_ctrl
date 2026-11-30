package draft

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Regicide and Paliano, the High City: "The player to your right chooses
// a color, you choose another color, then the player to your left
// chooses a third color." (#6102)

// threeSeatPacks is three rounds of three packs of four, seat 1's first
// pack starting with `first`.
func threeSeatPacks(first string) [][]Card {
	var out [][]Card
	for r := range Rounds {
		for s := range 3 {
			p := fillers(fmt.Sprintf("R%dS%d", r+1, s), 4)
			if r == 0 && s == 1 {
				p[0] = named(first)
			}
			out = append(out, p)
		}
	}
	return out
}

func TestRegicideAsksRightThenDrafterThenLeft(t *testing.T) {
	d, seats := newDraft(t, PickOne, 3, 3, 7)
	if err := d.Start(seats[0], fixedDealer{threeSeatPacks("Regicide")}, t0); err != nil {
		t.Fatal(err)
	}
	pickNamed(t, d, seats[1], "Regicide")
	// Seat 0 is to seat 1's right (the next lower seat), seat 2 its left.
	for i, want := range []int{1, 0, 0} {
		v, _ := d.ViewFor(seats[i], t0, nil)
		if len(v.Prompts) != want {
			t.Fatalf("seat %d has %d prompts, want %d", i, len(v.Prompts), want)
		}
	}
	v, _ := d.ViewFor(seats[0], t0, nil)
	p := v.Prompts[0]
	if p.Card != "Regicide" || p.For != 1 || len(p.Options) != 5 {
		t.Fatalf("prompt %+v", p)
	}
	if err := d.ChooseColor(seats[1], p.ID, "B", t0); !errors.Is(err, ErrBadChoice) {
		t.Fatalf("the drafter answering first = %v, want ErrBadChoice", err)
	}
	if err := d.ChooseColor(seats[0], p.ID, "B", t0); err != nil {
		t.Fatal(err)
	}
	if err := d.ChooseColor(seats[1], p.ID, "B", t0); !errors.Is(err, ErrBadChoice) {
		t.Fatalf("a colour already chosen = %v, want ErrBadChoice", err)
	}
	if err := d.ChooseColor(seats[1], p.ID, "G", t0); err != nil {
		t.Fatal(err)
	}
	if err := d.ChooseColor(seats[2], p.ID, "W", t0); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range d.Notes(1) {
		if n.Card == "Regicide" && n.Kind == game.DraftNoteColor {
			got = append(got, n.Values...)
		}
	}
	if !slices.Equal(got, []string{"B", "G", "W"}) {
		t.Fatalf("seat 1 noted %v, want B G W", got)
	}
	if r := d.Reveals(); len(r) != 1 || r[0].Card.Name != "Regicide" {
		t.Fatalf("Regicide was not revealed: %+v", r)
	}
}

// A person who does not answer within the next pick step is answered for,
// and every colour is chosen by the end of the draft.
func TestUnansweredColoursAreChosenForThePlayer(t *testing.T) {
	d, seats := newDraft(t, PickOne, 3, 3, 7)
	if err := d.Start(seats[0], fixedDealer{threeSeatPacks("Paliano, the High City")}, t0); err != nil {
		t.Fatal(err)
	}
	pickNamed(t, d, seats[1], "Paliano, the High City")
	for d.State() == StatePicking {
		for _, id := range seats {
			if d.Take(id) > 0 {
				if err := d.Pick(id, firstCards(d, id), t0); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	n := 0
	for _, note := range d.Notes(1) {
		if note.Kind == game.DraftNoteColor {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("%d colours noted, want 3", n)
	}
}

// A bot answers its choice at once: seat 0 drafts Regicide, its right
// (seat 2, a bot) has already chosen, and seat 0 is asked next.
func TestBotsChooseColoursAtOnce(t *testing.T) {
	d, seats := newDraft(t, PickOne, 3, 1, 7)
	packs := threeSeatPacks("R1S1 x")
	packs[0][0] = named("Regicide")
	if err := d.Start(seats[0], fixedDealer{packs}, t0); err != nil {
		t.Fatal(err)
	}
	pickNamed(t, d, seats[0], "Regicide")
	v, _ := d.ViewFor(seats[0], t0, nil)
	if len(v.Prompts) != 1 || len(v.Prompts[0].Chosen) != 1 || len(v.Prompts[0].Options) != 4 {
		t.Fatalf("seat 0's prompts %+v, want its own choice after the bot's", v.Prompts)
	}
}
