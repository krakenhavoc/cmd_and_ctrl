package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hidden_pick_view_test.go — #7882. A one-card pick out of a hidden zone
// that some seat may not know is told without the card's ID, in every
// seat's log, a spectator's and the unfiltered view the replay file keeps.

// pickViewers is every seat, a spectator, and "" for the unfiltered view.
func pickViewers(g *game.Game) []string {
	return append(allViewers(g), SpectatorViewerID)
}

// replayedView is the frame a viewer downloads from the replay file: the
// unfiltered view as JSON, decoded and then filtered.
func replayedView(t *testing.T, g *game.Game, viewer string) GameView {
	t.Helper()
	raw, err := json.Marshal(ViewOfGame(g))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var v GameView
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return FilterReplayViewFor(v, viewer)
}

// checkPickLine checks the newest pick line of every viewer, live and
// replayed: its card_id, and that the card's ID and name are nowhere else in
// the entry as it is marshalled.
func checkPickLine(t *testing.T, g *game.Game, when string, card uuid.UUID, wantID bool) {
	t.Helper()
	for _, viewer := range pickViewers(g) {
		checkPickLineIn(t, when+", live", viewer, ViewOfGameFor(g, viewer), card, wantID)
		checkPickLineIn(t, when+", replayed", viewer, replayedView(t, g, viewer), card, wantID)
	}
}

func checkPickLineIn(t *testing.T, when, viewer string, v GameView, card uuid.UUID, wantID bool) {
	t.Helper()
	line := lastLogOfKind(t, v, LogChooseCards)
	// A replay names only a card the frame shows in public (#7948), and the
	// first frame still has the revealed card in a library.
	replayed := strings.HasSuffix(when, ", replayed")
	if line.Amount != 1 {
		t.Errorf("%s, viewer %q: amount %d, want 1", when, viewer, line.Amount)
	}
	raw, err := json.Marshal(line)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if wantID {
		named := strings.Contains(line.Text, "Picked Card")
		if line.CardID != card.String() || !named && (!replayed || strings.HasPrefix(when, "once it is public")) {
			t.Errorf("%s, viewer %q: a public pick lost its card: %s", when, viewer, raw)
		}
		return
	}
	if strings.Contains(string(raw), card.String()) || strings.Contains(string(raw), "Picked Card") {
		t.Errorf("%s, viewer %q: the pick gives the hidden card away: %s", when, viewer, raw)
	}
	if !strings.Contains(line.Text, " chose a card for ") {
		t.Errorf("%s, viewer %q: text %q, want an unnamed card", when, viewer, line.Text)
	}
}

func TestAPickOfOneUnrevealedCardSendsNoCardID(t *testing.T) {
	for _, tc := range []struct {
		name             string
		hidden, faceDown bool
		wantID           bool
	}{
		{name: "two face-down piles", hidden: true},
		{name: "a face-down and a face-up pile", faceDown: true},
		{name: "two piles of revealed cards", wantID: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := buildThreeSeatGame(t)
			owner, splitter := g.Seats[0], g.Seats[1]
			picked := game.NewCard("Picked Card", owner.ID)
			picked.TypeLine = "Creature — Bear"
			picked.Power, picked.Toughness = 2, 2
			g.WithWriteLock(func() {
				source := pushPublicPermanent(g, owner.ID, "Pile Maker", "Artifact")
				owner.Library.PushTop(game.NewCard("Other Card", owner.ID))
				owner.Library.PushTop(picked)
				var cards []uuid.UUID
				if tc.hidden || tc.faceDown {
					cards = g.LookAtTopOfPlayersLibraryForEffect(splitter.ID, owner.ID, 2)
				} else {
					cards = g.RevealTopOfLibraryForEffect(owner.ID, source, 2, "test")
				}
				g.QueuePileSplitForEffect(game.PileSplitPrompt{
					Splitter: splitter.ID, Chooser: owner.ID, Owner: owner.ID, Source: source,
					Cards: cards, Hidden: tc.hidden, FaceDown: tc.faceDown,
					SplitQuestion: "separate", PickQuestion: "take one",
					ThenTail: game.KeyedTail{Ref: effects.FaceDownPilesToHandTail},
				})
			})
			id := choiceFor(t, ViewOfGame(g), string(game.PendingChoiceRevealPick)).ID
			if err := g.ResolveRevealPick(uuid.MustParse(id), splitter.ID, []uuid.UUID{picked.InstanceID}); err != nil {
				t.Fatalf("ResolveRevealPick: %v", err)
			}
			checkPickLine(t, g, "as it is picked", picked.InstanceID, tc.wantID)

			// Playing the card later must not say it was the pick.
			g.WithWriteLock(func() {
				if _, err := g.PutFromLibraryOntoBattlefieldForEffect(picked.InstanceID, game.LibraryEntryOptions{Controller: owner.ID}); err != nil {
					t.Fatalf("put onto the battlefield: %v", err)
				}
			})
			checkPickLine(t, g, "once it is public", picked.InstanceID, tc.wantID)
		})
	}
}

// A permanent is a public object, whoever may look at its face: the pick
// keeps the ID, and the ordinary filter keeps the name from the others.
func TestAPickOfAFaceDownPermanentKeepsItsID(t *testing.T) {
	g := buildThreeSeatGame(t)
	chooser, of := g.Seats[0], g.Seats[1]
	var id uuid.UUID
	g.WithWriteLock(func() {
		id = pushPublicPermanent(g, of.ID, "Hidden Bear", "Creature — Bear")
		if got := g.TurnFaceDownForEffect(uuid.Nil, id); len(got) != 1 {
			t.Fatalf("turned %d permanents face down, want 1", len(got))
		}
		if _, err := g.PermanentsPickedThenKeyedForEffect(game.PermanentPickPrompt{
			Chooser: chooser.ID, Question: "choose one of theirs", Of: []uuid.UUID{of.ID},
			Candidates: func(*game.Game, uuid.UUID) ([]uuid.UUID, int, int) { return []uuid.UUID{id}, 1, 1 },
		}, testRunHookThen, runHook(func(*game.Game, game.RunDone) error { return nil })); err != nil {
			t.Fatalf("PermanentsPickedThenKeyedForEffect: %v", err)
		}
	})
	choice := choiceFor(t, ViewOfGame(g), string(game.PendingChoiceTheirPermanents)).ID
	if err := g.ResolveTheirPermanents(uuid.MustParse(choice), chooser.ID, []uuid.UUID{id}); err != nil {
		t.Fatalf("ResolveTheirPermanents: %v", err)
	}
	for _, viewer := range pickViewers(g) {
		line := lastLogOfKind(t, ViewOfGameFor(g, viewer), LogChooseCards)
		if line.CardID != id.String() || strings.Contains(line.Text, "Hidden Bear") {
			t.Errorf("viewer %q: %+v, want the permanent's ID and no name", viewer, line)
		}
	}
}
