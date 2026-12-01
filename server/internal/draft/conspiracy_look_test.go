package draft

import (
	"errors"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cards that look at what others draft or hold (#6102).

// Cogwork Spy: "You may look at the next card drafted from this booster
// pack." Only its drafter sees it.
func TestCogworkSpySeesTheNextCardDraftedFromThePack(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Cogwork Spy"))
	pickNamed(t, d, seats[0], "Cogwork Spy")
	pickNamed(t, d, seats[1], "R1S1 1")
	pickNamed(t, d, seats[0], "R1S1 2")
	// Seat 1 now drafts from the Spy's pack.
	pickNamed(t, d, seats[1], "R1S0 3")
	seen := d.SeenBy(0)
	if len(seen) != 1 || seen[0].Card == nil || seen[0].Card.Name != "R1S0 3" || seen[0].By != 1 || seen[0].Why != "Cogwork Spy" {
		t.Fatalf("seat 0 saw %+v, want seat 1's R1S0 3", seen)
	}
	if len(d.SeenBy(1)) != 0 {
		t.Fatal("seat 1 saw something")
	}
	// Only the next card.
	pickNamed(t, d, seats[0], "R1S0 2")
	pickNamed(t, d, seats[1], "R1S1 4")
	if len(d.SeenBy(0)) != 1 {
		t.Fatalf("seat 0 saw %d cards, want 1", len(d.SeenBy(0)))
	}
}

// Spire Phantasm: the guess, the next card revealed, the note says right.
func TestSpirePhantasmGuessesTheNextCard(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Spire Phantasm"))
	v, _ := d.ViewFor(seats[0], t0, nil)
	if !v.Guess {
		t.Fatal("the pick does not offer the Phantasm's guess")
	}
	ph := idOf(t, d, seats[0], "Spire Phantasm")
	if err := d.PickWith(seats[0], PickOptions{Cards: []string{ph}, Guess: ph}, t0); !errors.Is(err, ErrBadPick) {
		t.Fatalf("guessing the card taken = %v, want ErrBadPick", err)
	}
	if err := d.PickWith(seats[0], PickOptions{Cards: []string{ph}, Guess: idOf(t, d, seats[0], "R1S0 3")}, t0); err != nil {
		t.Fatal(err)
	}
	pickNamed(t, d, seats[1], "R1S1 1")
	pickNamed(t, d, seats[0], "R1S1 2")
	pickNamed(t, d, seats[1], "R1S0 3")
	var guess []game.DraftNote
	for _, n := range d.Notes(0) {
		if n.Kind == game.DraftNoteGuess {
			guess = append(guess, n)
		}
	}
	if len(guess) != 1 || guess[0].Card != "Spire Phantasm" || guess[0].Name != "R1S0 3" || !guess[0].Right {
		t.Fatalf("noted %+v, want a right guess of R1S0 3", guess)
	}
	r := d.Reveals()
	if !slices.ContainsFunc(r, func(x Reveal) bool { return x.Card.Name == "R1S0 3" && x.Seat == 1 && x.Why == "Spire Phantasm" }) {
		t.Fatalf("the drafted card was not revealed: %+v", r)
	}
}

func TestSpirePhantasmWrongGuess(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Spire Phantasm"))
	if err := d.PickWith(seats[0], PickOptions{Cards: []string{idOf(t, d, seats[0], "Spire Phantasm")}, Guess: idOf(t, d, seats[0], "R1S0 4")}, t0); err != nil {
		t.Fatal(err)
	}
	pickNamed(t, d, seats[1], "R1S1 1")
	pickNamed(t, d, seats[0], "R1S1 2")
	pickNamed(t, d, seats[1], "R1S0 3")
	n := d.Notes(0)
	if len(n) != 1 || n[0].Right {
		t.Fatalf("noted %+v, want a wrong guess", n)
	}
}

// Illusionary Informant: turned face down, its drafter sees the next card
// the chosen seat drafts.
func TestIllusionaryInformantWatchesASeat(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Illusionary Informant"))
	pickNamed(t, d, seats[0], "Illusionary Informant")
	inf := pickedID(t, d, seats[0], "Illusionary Informant")
	v, _ := d.ViewFor(seats[0], t0, nil)
	if len(v.LookActions) != 1 {
		t.Fatalf("look actions %+v", v.LookActions)
	}
	if err := d.Look(seats[1], LookAction{Card: inf, Seat: 0}, t0); !errors.Is(err, ErrBadLook) && !errors.Is(err, ErrNoSuchSeat) {
		t.Fatalf("another seat using the Informant = %v", err)
	}
	if err := d.Look(seats[0], LookAction{Card: inf, Seat: 1}, t0); err != nil {
		t.Fatal(err)
	}
	if len(d.FaceUp(0)) != 0 {
		t.Fatal("the Informant is still face up")
	}
	pickNamed(t, d, seats[1], "R1S1 2")
	if s := d.SeenBy(0); len(s) != 1 || s[0].Card.Name != "R1S1 2" {
		t.Fatalf("seat 0 saw %+v, want R1S1 2", s)
	}
	if err := d.Look(seats[0], LookAction{Card: inf, Seat: 1}, t0); !errors.Is(err, ErrBadLook) {
		t.Fatalf("a face-down Informant = %v, want ErrBadLook", err)
	}
}

// Whispergear Sneak: looks at an unopened pack.
func TestWhispergearSneakLooksAtAnUnopenedPack(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Whispergear Sneak"))
	pickNamed(t, d, seats[0], "Whispergear Sneak")
	v, _ := d.ViewFor(seats[0], t0, nil)
	if len(v.PackTargets) != 4 {
		t.Fatalf("pack targets %+v, want the four unopened packs", v.PackTargets)
	}
	sneak := pickedID(t, d, seats[0], "Whispergear Sneak")
	if err := d.Look(seats[0], LookAction{Card: sneak, Pack: "u:9:9"}, t0); !errors.Is(err, ErrBadLook) {
		t.Fatalf("an unknown pack = %v", err)
	}
	if err := d.Look(seats[0], LookAction{Card: sneak, Pack: "u:2:1"}, t0); err != nil {
		t.Fatal(err)
	}
	s := d.SeenBy(0)
	if len(s) != 1 || !slices.Equal(cardNames(s[0].Pack), []string{"R3S1 1", "R3S1 2", "R3S1 3", "R3S1 4"}) {
		t.Fatalf("seat 0 saw %+v, want seat 1's round-3 pack", s)
	}
}
