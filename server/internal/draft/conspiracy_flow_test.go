package draft

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

// Draft-time text that changes how a seat drafts (#6102): more than one
// card from a pack, a pack passed undrafted, random picks, an added pack,
// and Canal Dredger's last cards.

// packWith is sixPacks with seat 0's round-one pack starting with `first`.
func packWith(first string) [][]Card {
	return sixPacks(func(r, s int, p []Card) []Card {
		if r == 0 && s == 0 {
			p[0] = named(first)
		}
		return p
	})
}

func cardNames(cs []Card) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.Name)
	}
	return out
}

// Cogwork Librarian: "As you draft a card, you may draft an additional
// card from that booster pack. If you do, put this card into that booster
// pack."
func TestCogworkLibrarianDraftsAnExtraCardAndGoesIntoThePack(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Cogwork Librarian"))
	pickNamed(t, d, seats[0], "Cogwork Librarian")
	pickNamed(t, d, seats[1], "R1S1 1")
	lib := pickedID(t, d, seats[0], "Cogwork Librarian")
	v, _ := d.ViewFor(seats[0], t0, nil)
	if len(v.Actions) != 1 || v.Actions[0].Extra != 1 {
		t.Fatalf("actions %+v, want the Librarian's extra card", v.Actions)
	}
	// Used, the pick must take one more card.
	if err := d.PickWith(seats[0], PickOptions{Cards: []string{idOf(t, d, seats[0], "R1S1 2")}, Use: []string{lib}}, t0); !errors.Is(err, ErrBadPick) {
		t.Fatalf("one card with the Librarian used = %v, want ErrBadPick", err)
	}
	if err := d.PickWith(seats[0], PickOptions{
		Cards: []string{idOf(t, d, seats[0], "R1S1 2"), idOf(t, d, seats[0], "R1S1 3")}, Use: []string{lib},
	}, t0); err != nil {
		t.Fatal(err)
	}
	pool := cardNames(d.Pool(seats[0]))
	if !slices.Equal(pool, []string{"R1S1 2", "R1S1 3"}) {
		t.Fatalf("pool %v, want the two cards and no Librarian", pool)
	}
	// The Librarian went into the pack seat 0 passed, which seat 1 holds.
	pickNamed(t, d, seats[1], "R1S0 2")
	if !slices.Contains(cardNames(d.HeldPack(seats[1])), "Cogwork Librarian") {
		t.Fatalf("seat 1 holds %v, want the Librarian in it", cardNames(d.HeldPack(seats[1])))
	}
}

// Leovold's Operative: an extra card now, then the next pack is passed
// without drafting from it (which may be looked at).
func TestLeovoldsOperativeSkipsTheNextPack(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Leovold's Operative"))
	pickNamed(t, d, seats[0], "Leovold's Operative")
	pickNamed(t, d, seats[1], "R1S1 1")
	op := pickedID(t, d, seats[0], "Leovold's Operative")
	if err := d.PickWith(seats[0], PickOptions{
		Cards: []string{idOf(t, d, seats[0], "R1S1 2"), idOf(t, d, seats[0], "R1S1 3")}, Use: []string{op},
	}, t0); err != nil {
		t.Fatal(err)
	}
	if len(d.FaceUp(0)) != 0 {
		t.Fatal("the Operative is still face up")
	}
	pickNamed(t, d, seats[1], "R1S0 2")
	// Seat 0's next pack is passed undrafted.
	v, _ := d.ViewFor(seats[0], t0, nil)
	if v.Take != 0 || len(v.Pack) != 0 || !slices.Equal(cardNames(v.Looking), []string{"R1S0 3", "R1S0 4"}) {
		t.Fatalf("seat 0 takes %d from %v, looking at %v; want nothing taken, looking at the pack", v.Take, cardNames(v.Pack), cardNames(v.Looking))
	}
	if got := len(d.Pool(seats[0])); got != 3 {
		t.Fatalf("seat 0 drafted %d cards, want 3", got)
	}
}

// Agent of Acquisitions: the whole pack, then nothing more this round.
func TestAgentOfAcquisitionsDraftsTheWholePack(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Agent of Acquisitions"))
	pickNamed(t, d, seats[0], "Agent of Acquisitions")
	pickNamed(t, d, seats[1], "R1S1 1")
	agent := pickedID(t, d, seats[0], "Agent of Acquisitions")
	var all []string
	for _, c := range d.HeldPack(seats[0]) {
		all = append(all, c.ID)
	}
	if err := d.PickWith(seats[0], PickOptions{Cards: all[:2], Use: []string{agent}}, t0); !errors.Is(err, ErrBadPick) {
		t.Fatalf("part of the pack with the Agent = %v, want ErrBadPick", err)
	}
	if err := d.PickWith(seats[0], PickOptions{Cards: all, Use: []string{agent}}, t0); err != nil {
		t.Fatal(err)
	}
	if got := len(d.Pool(seats[0])); got != 4 {
		t.Fatalf("seat 0 drafted %d cards, want 4", got)
	}
	// The rest of the round: seat 0 passes what it is handed.
	for d.Round() == 1 && d.State() == StatePicking {
		if d.Take(seats[0]) != 0 {
			t.Fatalf("seat 0 is asked to draft in round 1 after the Agent")
		}
		if err := d.Pick(seats[1], firstCards(d, seats[1]), t0); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(d.Pool(seats[0])); got != 4 {
		t.Fatalf("seat 0 drafted %d cards in round 1, want 4", got)
	}
	if d.Take(seats[0]) != 1 {
		t.Fatal("seat 0 does not draft in round 2")
	}
}

// Archdemon of Paliano: while face up, its drafter can't look at packs
// and drafts at random; after three such cards it turns face down.
func TestArchdemonOfPalianoDraftsThreeCardsAtRandom(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Archdemon of Paliano"))
	pickNamed(t, d, seats[0], "Archdemon of Paliano")
	for n := 1; n <= 3; n++ {
		if d.Take(seats[1]) > 0 {
			if err := d.Pick(seats[1], firstCards(d, seats[1]), t0); err != nil {
				t.Fatal(err)
			}
		}
		v, _ := d.ViewFor(seats[0], t0, nil)
		if !v.Random || len(v.Pack) != 0 || v.PackSize == 0 {
			t.Fatalf("random pick %d: view random %v, pack %v, size %d", n, v.Random, cardNames(v.Pack), v.PackSize)
		}
		held := d.HeldPack(seats[0])
		if err := d.Pick(seats[0], []string{held[0].ID}, t0); !errors.Is(err, ErrBadPick) {
			t.Fatalf("a chosen pick while drafting at random = %v, want ErrBadPick", err)
		}
		if err := d.PickWith(seats[0], PickOptions{Random: true}, t0); err != nil {
			t.Fatalf("random pick %d: %v", n, err)
		}
	}
	if len(d.FaceUp(0)) != 0 {
		t.Fatal("the Archdemon is still face up after three random cards")
	}
	if got := len(d.Pool(seats[0])); got != 4 {
		t.Fatalf("seat 0 drafted %d cards, want 4", got)
	}
}

// seekerDealer is fixedDealer that can also make a pack on its own.
type seekerDealer struct{ fixedDealer }

func (s seekerDealer) Pack(*rand.Rand) ([]Card, error) { return fillers("Added", 3), nil }

// Lore Seeker: "After you draft this card, you may add a booster pack to
// the draft. (Your next pick is from that booster pack. Pass it to the
// next player and it's drafted this draft round.)"
func TestLoreSeekerAddsABoosterPack(t *testing.T) {
	d, seats := newDraft(t, PickOne, 2, 2, 7)
	if err := d.Start(seats[0], seekerDealer{fixedDealer{packWith("Lore Seeker")}}, t0); err != nil {
		t.Fatal(err)
	}
	v, _ := d.ViewFor(seats[0], t0, nil)
	if !v.AddPack {
		t.Fatal("the pick does not offer Lore Seeker's pack")
	}
	if err := d.PickWith(seats[0], PickOptions{Cards: []string{idOf(t, d, seats[0], "Lore Seeker")}, AddPack: true}, t0); err != nil {
		t.Fatal(err)
	}
	if r := d.Reveals(); len(r) != 1 || r[0].Card.Name != "Lore Seeker" {
		t.Fatalf("Lore Seeker was not revealed: %+v", r)
	}
	pickNamed(t, d, seats[1], "R1S1 1")
	// Seat 0's next pick is from the added pack; the passed one waits.
	if got := cardNames(d.HeldPack(seats[0])); !slices.Equal(got, []string{"Added 1", "Added 2", "Added 3"}) {
		t.Fatalf("seat 0 holds %v, want the added pack", got)
	}
	if d.Queued(0) != 1 {
		t.Fatalf("%d packs wait behind it, want 1", d.Queued(0))
	}
	// Every card is drafted this round.
	for d.Round() == 1 && d.State() == StatePicking {
		for _, id := range seats {
			if d.Round() == 1 && d.Take(id) > 0 {
				if err := d.Pick(id, firstCards(d, id), t0); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if got := len(d.Pool(seats[0])) + len(d.Pool(seats[1])); got != 11 {
		t.Fatalf("%d cards drafted in round 1, want 11 (two packs of four and the added three)", got)
	}
}

// Canal Dredger: the last card of every pack goes to its drafter.
func TestCanalDredgerGetsTheLastCardOfEachPack(t *testing.T) {
	d, seats := conspiracyDraft(t, packWith("Canal Dredger"))
	pickNamed(t, d, seats[0], "Canal Dredger")
	for d.Round() == 1 && d.State() == StatePicking {
		for _, id := range seats {
			if d.Round() == 1 && d.Take(id) > 0 {
				if err := d.Pick(id, firstCards(d, id), t0); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	// Two packs of four: each pack's last card is seat 0's, so it drafts
	// five and seat 1 three.
	if a, b := len(d.Pool(seats[0])), len(d.Pool(seats[1])); a != 5 || b != 3 {
		t.Fatalf("seat 0 drafted %d and seat 1 %d in round 1, want 5 and 3", a, b)
	}
}

// Bots draft a whole draft with every flow card without stalling.
func TestBotsDraftWithFlowCards(t *testing.T) {
	packs := sixPacks(func(r, s int, p []Card) []Card {
		if r == 0 {
			p[0] = named([]string{"Archdemon of Paliano", "Canal Dredger"}[s])
			p[1] = named([]string{"Cogwork Librarian", "Leovold's Operative"}[s])
			p[2] = named([]string{"Agent of Acquisitions", "Lore Seeker"}[s])
		}
		return p
	})
	d, seats := newDraft(t, PickOne, 2, 1, 7)
	if err := d.Start(seats[0], seekerDealer{fixedDealer{packs}}, t0); err != nil {
		t.Fatal(err)
	}
	if err := d.Leave(seats[0], t0); err != nil {
		t.Fatal(err)
	}
	if d.State() != StateDone {
		t.Fatalf("an all-bot draft stopped in %s", d.State())
	}
}
