package game

import (
	"testing"

	"github.com/google/uuid"
)

// team_untap_test.go: CR 502.3 under shared team turns (ADR 0248 §7,
// slice 2c, team_untap.go). Seats 0 and 1 are team 1.

// teamUntapBoard puts two tapped lands for each of team 1's players and
// an untapped Winter Orb ("players can't untap more than one land during
// their untap steps") for the other team.
func teamUntapBoard(t *testing.T, g *Game) (a1, a2, b1, b2 uuid.UUID) {
	t.Helper()
	const orb = "winter-orb"
	active, mate := g.Seats[0].ID, g.Seats[1].ID
	a1 = pushTappedPermanent(g, active, "Forest", "", "Land", true)
	a2 = pushTappedPermanent(g, active, "Island", "", "Land", true)
	b1 = pushTappedPermanent(g, mate, "Mountain", "", "Land", true)
	b2 = pushTappedPermanent(g, mate, "Plains", "", "Land", true)
	pushTappedPermanent(g, g.Seats[2].ID, "Orb", orb, "Artifact", false)
	withCatalogUntapCaps(t, capOverLands(orb, 1))
	return a1, a2, b1, b2
}

// CR 502.3: "the active player determines which permanents they control
// will untap." Under shared team turns each active player does, for the
// permanents they control: the active seat is asked about its own lands,
// then its teammate about theirs, each under Winter Orb's cap of one, and
// nothing untaps until both have answered. Before slice 2c only the
// active seat was asked, and the teammate's lands all untapped.
func TestEachActivePlayerDeterminesWhichOfTheirPermanentsUntap(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	a1, a2, b1, b2 := teamUntapBoard(t, g)
	active, mate := g.Seats[0].ID, g.Seats[1].ID

	var paused bool
	g.WithWriteLock(func() { paused = g.performUntapStepLocked(0) })
	if !paused {
		t.Fatal("the step did not pause")
	}
	first := openUntapChoice(t, g)
	if first.Chooser != active || len(first.ChooseCards) != 2 || first.ChooseMax != 1 {
		t.Fatalf("first prompt: chooser %v, candidates %v, max %d; want the active seat's two lands, one",
			first.Chooser, first.ChooseCards, first.ChooseMax)
	}
	for _, id := range first.ChooseCards {
		if id != a1 && id != a2 {
			t.Errorf("the active seat was asked about %v, not one of its lands", id)
		}
	}
	if err := g.ResolveUntapChoice(first.ID, active, []uuid.UUID{a2}); err != nil {
		t.Fatalf("ResolveUntapChoice (active seat): %v", err)
	}
	if !cardByIDForUntapTest(g, a2).Tapped {
		t.Error("a land untapped before the team's determination was complete")
	}

	second := openUntapChoice(t, g)
	if second.Chooser != mate || len(second.ChooseCards) != 2 || second.ChooseMax != 1 {
		t.Fatalf("second prompt: chooser %v, candidates %v, max %d; want the teammate's two lands, one",
			second.Chooser, second.ChooseCards, second.ChooseMax)
	}
	if err := g.ResolveUntapChoice(second.ID, mate, []uuid.UUID{b1, b2}); err == nil {
		t.Fatal("the teammate untapped two lands under a cap of one")
	}
	if err := g.ResolveUntapChoice(second.ID, mate, []uuid.UUID{b1}); err != nil {
		t.Fatalf("ResolveUntapChoice (teammate): %v", err)
	}
	for id, want := range map[uuid.UUID]bool{a1: true, a2: false, b1: false, b2: true} {
		if got := cardByIDForUntapTest(g, id).Tapped; got != want {
			t.Errorf("%s tapped = %v, want %v", cardByIDForUntapTest(g, id).Name, got, want)
		}
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceUntapChoice {
			t.Error("an untap prompt is still open after both answers")
		}
	}
}

// CR 502.3 with ADR 0070's pause: the team's paused step is a restore
// point. The active seat's prompt carries the teammate's lands, and the
// restored game asks the teammate after the active seat answers.
func TestTeamUntapDeterminationIsARestorePoint(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	a1, a2, b1, b2 := teamUntapBoard(t, g)
	active, mate := g.Seats[0].ID, g.Seats[1].ID
	g.WithWriteLock(func() { g.performUntapStepLocked(0) })
	first := openUntapChoice(t, g)

	r := restoreStrictForTest(t, g)
	if err := r.ResolveUntapChoice(first.ID, active, []uuid.UUID{a1}); err != nil {
		t.Fatalf("ResolveUntapChoice on the restored game: %v", err)
	}
	second := openUntapChoice(t, r)
	if second.Chooser != mate {
		t.Fatalf("second prompt asks %v, want the teammate", second.Chooser)
	}
	if err := r.ResolveUntapChoice(second.ID, mate, []uuid.UUID{b2}); err != nil {
		t.Fatalf("ResolveUntapChoice (teammate): %v", err)
	}
	for id, want := range map[uuid.UUID]bool{a1: false, a2: true, b1: true, b2: false} {
		if got := cardByIDForUntapTest(r, id).Tapped; got != want {
			t.Errorf("%s tapped = %v, want %v", cardByIDForUntapTest(r, id).Name, got, want)
		}
	}
}

// CR 502.3: when only the teammate's permanents are in question, only
// the teammate is asked, and the active seat's untap with the answer.
func TestOnlyTheTeammateIsAskedWhenOnlyTheirUntapIsInQuestion(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	_, _, b1, b2 := teamUntapBoard(t, g)
	active, mate := g.Seats[0].ID, g.Seats[1].ID
	// The active seat's second land is untapped already: one tapped land
	// under a cap of one is no question.
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == active && c.Name == "Island" {
			c.Tapped = false
		}
	}
	g.WithWriteLock(func() { g.performUntapStepLocked(0) })
	prompt := openUntapChoice(t, g)
	if prompt.Chooser != mate {
		t.Fatalf("prompt asks %v, want the teammate", prompt.Chooser)
	}
	if err := g.ResolveUntapChoice(prompt.ID, mate, []uuid.UUID{b2}); err != nil {
		t.Fatalf("ResolveUntapChoice: %v", err)
	}
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == active && c.IsLand() && c.Tapped {
			t.Errorf("the active seat's %s stayed tapped", c.Name)
		}
	}
	if cardByIDForUntapTest(g, b1).Tapped == cardByIDForUntapTest(g, b2).Tapped {
		t.Error("the teammate's answer was not what untapped")
	}
}
