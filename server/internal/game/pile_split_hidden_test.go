package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// pile_split_hidden_test.go — #5458: a pile split whose two piles both stay
// face down (Phyrexian Portal: "target opponent looks at the top ten cards
// of your library and separates them into two face-down piles. Exile one of
// those piles."). CR 700.3c: the cards grouped into piles never leave the
// library, and nothing is revealed: the chooser picks a pile blind.

// phsSetup puts n cards on top of the owner's library, lets the splitter
// look at them, and queues a hidden split.
func phsSetup(t *testing.T, g *Game, owner, splitter *Player, n int) []uuid.UUID {
	t.Helper()
	for i := 0; i < n; i++ {
		owner.Library.PushTop(Card{InstanceID: uuid.New(), Name: "Secret", TypeLine: "Sorcery", Owner: owner.ID, Controller: owner.ID})
	}
	var looked []uuid.UUID
	resetProbes()
	g.WithWriteLock(func() {
		looked = g.LookAtTopOfPlayersLibraryForEffect(splitter.ID, owner.ID, n)
		g.QueuePileSplitForEffect(PileSplitPrompt{
			Splitter:      splitter.ID,
			Chooser:       owner.ID,
			Owner:         owner.ID,
			SplitQuestion: "Separate them into two face-down piles",
			PickQuestion:  "Exile one of those piles",
			Cards:         looked,
			Hidden:        true,
			ThenTail:      probeTail(),
		})
	})
	return looked
}

func phsOptionPick(g *Game) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceOptionPick {
			return c
		}
	}
	return nil
}

// TestHiddenPileSplitRevealsNothing is the positive case: the splitter
// separates, the chooser is offered two face-down piles, nothing is
// revealed, and the chooser is never made a knower of a card.
func TestHiddenPileSplitRevealsNothing(t *testing.T) {
	g := newActiveGame(t)
	owner, splitter := g.Seats[0], g.Seats[1]
	looked := phsSetup(t, g, owner, splitter, 4)
	split := g.PendingChoices[0]
	if split.Kind != PendingChoiceRevealPick || split.Chooser != splitter.ID {
		t.Fatalf("split prompt %+v", split)
	}
	before := len(g.Events)
	if err := g.ResolveRevealPick(split.ID, splitter.ID, looked[:1]); err != nil {
		t.Fatalf("split: %v", err)
	}
	pick := phsOptionPick(g)
	if pick == nil || len(pick.PickOptions) != 2 {
		t.Fatalf("pile pick %+v", pick)
	}
	if pick.PickOptions[0].Label != "Face-down pile 1 (1 card)" || pick.PickOptions[1].Label != "Face-down pile 2 (3 cards)" {
		t.Errorf("labels %q / %q", pick.PickOptions[0].Label, pick.PickOptions[1].Label)
	}
	for _, ev := range g.Events[before:] {
		if ev.Kind == EventRevealCards {
			t.Fatal("a hidden split revealed a pile")
		}
	}
	for _, c := range owner.Library.Cards {
		if c.KnownBy[owner.ID] {
			t.Fatalf("the chooser was made a knower of %s", c.InstanceID)
		}
	}
	if err := g.ResolveOptionPick(pick.ID, owner.ID, 1); err != nil {
		t.Fatalf("pick: %v", err)
	}
	if len(testProbeHeard) != 1 || testProbeHeard[0].Amount != 3 || len(testProbeHeard[0].IDs) != 4 {
		t.Fatalf("tail heard %+v, want the three-card pile taken first", testProbeHeard)
	}
	if testProbeHeard[0].IDs[3] != looked[0] {
		t.Error("the splitter's pile is not the pile left")
	}
}

// TestHiddenPileSplitRefusesAnUnknownPile: a pick outside the two options
// is refused and the prompt stays.
func TestHiddenPileSplitRefusesAnUnknownPile(t *testing.T) {
	g := newActiveGame(t)
	owner, splitter := g.Seats[0], g.Seats[1]
	looked := phsSetup(t, g, owner, splitter, 3)
	if err := g.ResolveRevealPick(g.PendingChoices[0].ID, splitter.ID, looked[:2]); err != nil {
		t.Fatalf("split: %v", err)
	}
	pick := phsOptionPick(g)
	if err := g.ResolveOptionPick(pick.ID, owner.ID, 2); err == nil {
		t.Fatal("a third pile was accepted")
	}
	if err := g.ResolveOptionPick(pick.ID, splitter.ID, 0); err == nil {
		t.Fatal("the splitter answered the chooser's pick")
	}
	if phsOptionPick(g) == nil || len(testProbeHeard) != 0 {
		t.Fatal("a refused answer consumed the pick")
	}
}

// TestHiddenPileSplitSurvivesASnapshotRoundTrip: the mode rides the split
// prompt as data (PickNums), so a table waiting on the split restores into
// the same blind pick.
func TestHiddenPileSplitSurvivesASnapshotRoundTrip(t *testing.T) {
	g := newActiveGame(t)
	owner, splitter := g.Seats[0], g.Seats[1]
	looked := phsSetup(t, g, owner, splitter, 2)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var back GameSnapshot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	r, err := back.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := r.ResolveRevealPick(r.PendingChoices[0].ID, splitter.ID, looked[:1]); err != nil {
		t.Fatalf("split after restore: %v", err)
	}
	pick := phsOptionPick(r)
	if pick == nil || pick.PickOptions[0].Label != "Face-down pile 1 (1 card)" {
		t.Fatalf("restored pick %+v: want the hidden labels", pick)
	}
}
