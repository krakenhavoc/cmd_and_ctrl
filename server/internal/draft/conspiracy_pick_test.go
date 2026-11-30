package draft

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Face-up cards that act as their drafter drafts a later card (CR
// 905.2c, #6102): "As you draft a card, you may ...".

// idOf is the ID of the card of that name in a seat's pack.
func idOf(t *testing.T, d *Draft, seat uuid.UUID, name string) string {
	t.Helper()
	for _, c := range d.HeldPack(seat) {
		if c.Name == name {
			return c.ID
		}
	}
	t.Fatalf("%s is not in the pack the seat holds", name)
	return ""
}

// pickedID is the ID of a card of that name in a seat's pool.
func pickedID(t *testing.T, d *Draft, seat uuid.UUID, name string) string {
	t.Helper()
	for _, c := range d.Pool(seat) {
		if c.Name == name {
			return c.ID
		}
	}
	t.Fatalf("%s is not in the seat's pool", name)
	return ""
}

// withCreature makes a filler a creature card with types and keywords.
func withCreature(c Card, typeLine string, keywords ...string) Card {
	c.TypeLine, c.Keywords = typeLine, keywords
	return c
}

// A pack of four for seat 0's round one, whose first card is `first`.
func faceUpPacks(first string, rest ...Card) [][]Card {
	return sixPacks(func(r, s int, p []Card) []Card {
		if r == 0 && s == 0 {
			p[0] = named(first)
			for i, c := range rest {
				p[i+1] = c
			}
		}
		if r == 0 && s == 1 {
			p[0] = withCreature(p[0], "Creature — Elf Warrior", "Reach")
			p[1] = withCreature(p[1], "Artifact — Equipment")
		}
		return p
	})
}

// CR 905.2c: "Each such card remains face up until the draft is
// complete, an effect instructs the player who drafted it to turn it
// face down, or the card leaves that player's drafted cards pile. While
// the card is face up, all players may look at it." Noble Banneret:
// "As you draft a creature card, you may reveal it, note its name, then
// turn this card face down."
func TestNobleBanneretNotesACreatureNameThenTurnsFaceDown(t *testing.T) {
	d, seats := conspiracyDraft(t, faceUpPacks("Noble Banneret"))
	pickNamed(t, d, seats[0], "Noble Banneret")
	other, _ := d.ViewFor(seats[1], t0, nil)
	if len(other.Players[0].FaceUp) != 1 || other.Players[0].FaceUp[0].Name != "Noble Banneret" {
		t.Fatalf("seat 1 sees seat 0's face-up cards %+v, want the Banneret", other.Players[0].FaceUp)
	}
	pickNamed(t, d, seats[1], "R1S1 4")
	mine, _ := d.ViewFor(seats[0], t0, nil)
	if len(mine.Actions) != 1 || mine.Actions[0].Name != "Noble Banneret" || !mine.Actions[0].Creature {
		t.Fatalf("seat 0's actions %+v, want the Banneret's", mine.Actions)
	}
	banneret := pickedID(t, d, seats[0], "Noble Banneret")
	// Not on a card that is not a creature card.
	if err := d.PickUsing(seats[0], []string{idOf(t, d, seats[0], "R1S1 2")}, []string{banneret}, t0); !errors.Is(err, ErrBadPick) {
		t.Fatalf("using the Banneret on an Equipment = %v, want ErrBadPick", err)
	}
	if err := d.PickUsing(seats[0], []string{idOf(t, d, seats[0], "R1S1 1")}, []string{banneret}, t0); err != nil {
		t.Fatalf("using the Banneret on a creature: %v", err)
	}
	got := d.Notes(0)
	if len(got) != 1 || got[0].Card != "Noble Banneret" || got[0].Kind != game.DraftNoteName || got[0].Name != "R1S1 1" {
		t.Fatalf("seat 0 noted %+v, want the Banneret naming R1S1 1", got)
	}
	if len(d.FaceUp(0)) != 0 {
		t.Fatalf("the Banneret is still face up: %+v", d.FaceUp(0))
	}
	// Face down, it can't be used again.
	pickNamed(t, d, seats[1], "R1S0 2")
	if err := d.PickUsing(seats[0], []string{idOf(t, d, seats[0], "R1S0 3")}, []string{banneret}, t0); !errors.Is(err, ErrBadPick) {
		t.Fatalf("using a face-down Banneret = %v, want ErrBadPick", err)
	}
	// The noted creature is in the pool, revealed to everyone.
	if !slices.ContainsFunc(d.Pool(seats[0]), func(c Card) bool { return c.Name == "R1S1 1" }) {
		t.Fatal("the noted creature is not in the pool")
	}
	if r := d.Reveals(); len(r) != 1 || r[0].Card.Name != "R1S1 1" || r[0].Why != "Noble Banneret" {
		t.Fatalf("reveals %+v, want the noted creature for the Banneret", r)
	}
}

// Paliano Vanguard notes the creature types.
func TestPalianoVanguardNotesCreatureTypes(t *testing.T) {
	d, seats := conspiracyDraft(t, faceUpPacks("Paliano Vanguard"))
	pickNamed(t, d, seats[0], "Paliano Vanguard")
	pickNamed(t, d, seats[1], "R1S1 4")
	v := pickedID(t, d, seats[0], "Paliano Vanguard")
	if err := d.PickUsing(seats[0], []string{idOf(t, d, seats[0], "R1S1 1")}, []string{v}, t0); err != nil {
		t.Fatal(err)
	}
	got := d.Notes(0)
	if len(got) != 1 || got[0].Kind != game.DraftNoteTypes || !slices.Equal(got[0].Values, []string{"Elf", "Warrior"}) {
		t.Fatalf("noted %+v, want Elf Warrior", got)
	}
}

// Cogwork Grinder removes the card face down, stays face up, and notes a
// removal with no name; the card is not in the pool, and nobody sees it.
func TestCogworkGrinderRemovesCardsFaceDown(t *testing.T) {
	d, seats := conspiracyDraft(t, faceUpPacks("Cogwork Grinder"))
	pickNamed(t, d, seats[0], "Cogwork Grinder")
	pickNamed(t, d, seats[1], "R1S1 4")
	g := pickedID(t, d, seats[0], "Cogwork Grinder")
	if err := d.PickUsing(seats[0], []string{idOf(t, d, seats[0], "R1S1 2")}, []string{g}, t0); err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(d.Pool(seats[0]), func(c Card) bool { return c.Name == "R1S1 2" }) {
		t.Fatal("the removed card is in the pool")
	}
	if len(d.FaceUp(0)) != 1 {
		t.Fatal("the Grinder turned face down")
	}
	pickNamed(t, d, seats[1], "R1S0 2")
	if err := d.PickUsing(seats[0], []string{idOf(t, d, seats[0], "R1S0 3")}, []string{g}, t0); err != nil {
		t.Fatalf("using the Grinder again: %v", err)
	}
	got := d.Notes(0)
	if len(got) != 2 || got[0].Kind != game.DraftNoteRemoved || !got[0].FaceDown || got[0].Name != "" {
		t.Fatalf("noted %+v, want two nameless face-down removals", got)
	}
	if len(d.Reveals()) != 0 {
		t.Fatalf("a face-down removal was revealed: %+v", d.Reveals())
	}
	other, _ := d.ViewFor(seats[1], t0, nil)
	for _, n := range other.Players[0].Notes {
		if n.Name != "" {
			t.Fatalf("seat 1 sees the name of a card removed face down: %+v", n)
		}
	}
}

// Animus of Predation removes the card face up and keeps its keywords.
func TestAnimusOfPredationRemovesFaceUpAndKeepsKeywords(t *testing.T) {
	d, seats := conspiracyDraft(t, faceUpPacks("Animus of Predation"))
	pickNamed(t, d, seats[0], "Animus of Predation")
	pickNamed(t, d, seats[1], "R1S1 4")
	a := pickedID(t, d, seats[0], "Animus of Predation")
	if err := d.PickUsing(seats[0], []string{idOf(t, d, seats[0], "R1S1 1")}, []string{a}, t0); err != nil {
		t.Fatal(err)
	}
	got := d.Notes(0)
	if len(got) != 1 || got[0].Kind != game.DraftNoteRemoved || got[0].FaceDown || got[0].Name != "R1S1 1" ||
		!slices.Equal(got[0].Values, []string{"reach"}) || got[0].TypeLine != "Creature — Elf Warrior" {
		t.Fatalf("noted %+v, want the removed Elf Warrior with reach", got)
	}
	if r := d.Reveals(); len(r) != 1 || r[0].Card.Name != "R1S1 1" {
		t.Fatalf("a face-up removal was not revealed: %+v", r)
	}
	if slices.ContainsFunc(d.Pool(seats[0]), func(c Card) bool { return c.Name == "R1S1 1" }) {
		t.Fatal("the removed card is in the pool")
	}
}

// A card that is not one of the seat's face-up cards, or one named twice,
// refuses the pick, and nothing changes.
func TestABadUseRefusesThePick(t *testing.T) {
	d, seats := conspiracyDraft(t, faceUpPacks("Smuggler Captain"))
	pickNamed(t, d, seats[0], "Smuggler Captain")
	pickNamed(t, d, seats[1], "R1S1 4")
	c := pickedID(t, d, seats[0], "Smuggler Captain")
	card := idOf(t, d, seats[0], "R1S1 1")
	for name, uses := range map[string][]string{
		"a card in the pack":  {card},
		"a card nobody holds": {"c999"},
		"the same card twice": {c, c},
	} {
		if err := d.PickUsing(seats[0], []string{card}, uses, t0); !errors.Is(err, ErrBadPick) {
			t.Fatalf("%s: %v, want ErrBadPick", name, err)
		}
	}
	if len(d.Pool(seats[0])) != 1 || len(d.Notes(0)) != 0 {
		t.Fatal("a refused pick changed the draft")
	}
	if err := d.PickUsing(seats[0], []string{card}, []string{c}, t0); err != nil {
		t.Fatal(err)
	}
	if got := d.Notes(0); len(got) != 1 || got[0].Card != "Smuggler Captain" || got[0].Name != "R1S1 1" {
		t.Fatalf("noted %+v", got)
	}
}

// Once the draft is complete, no card is face up (CR 905.2c).
func TestFaceUpCardsTurnDownWhenTheDraftIsComplete(t *testing.T) {
	d, seats := conspiracyDraft(t, faceUpPacks("Cogwork Grinder"))
	for d.State() == StatePicking {
		for _, id := range seats {
			if err := d.Pick(id, firstCards(d, id), t0); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(d.FaceUp(0)) != 0 {
		t.Fatal("a card is face up after the draft")
	}
}

// A bot uses a noting card on the first creature it takes.
func TestABotUsesItsBanneret(t *testing.T) {
	d, seats := conspiracyDraft(t, faceUpPacks("Noble Banneret"))
	// Seat 0 passes the Banneret's pack; seat 1 takes it, then leaves,
	// and a bot drafts for its seat from then on.
	pickNamed(t, d, seats[0], "R1S0 2")
	pickNamed(t, d, seats[1], "R1S1 4")
	pickNamed(t, d, seats[0], "R1S1 3")
	pickNamed(t, d, seats[1], "Noble Banneret")
	if err := d.Leave(seats[1], t0); err != nil {
		t.Fatal(err)
	}
	for d.State() == StatePicking {
		if err := d.Pick(seats[0], firstCards(d, seats[0]), t0); err != nil {
			t.Fatal(err)
		}
	}
	if notes := d.Notes(1); len(notes) != 1 || notes[0].Card != "Noble Banneret" || notes[0].Kind != game.DraftNoteName {
		t.Fatalf("the bot noted %+v, want one Banneret note", notes)
	}
}
