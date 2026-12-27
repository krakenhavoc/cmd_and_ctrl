package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// looked_at_card_left_test.go — #8910: a player can draw or move a card by
// hand while a prompt over it is open. The card is then no longer part of
// the answer, the cards still there are placed as answered, and the rest of
// the effect happens. Before, the whole answer was refused, every time, and
// the table waited on a prompt nobody could answer.

// askScryThenDraw opens Opt's prompt: scry n, then draw a card.
func askScryThenDraw(t *testing.T, g *Game, p *Player, n int) *PendingChoice {
	t.Helper()
	g.WithWriteLock(func() {
		g.ScryKeyedForEffect(p.ID, uuid.Nil, n, hookTail(func(g *Game, _ TailOutcome) error {
			return g.DrawNForEffect(p.ID, 1)
		}))
	})
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceScry {
			return c
		}
	}
	t.Fatal("no scry prompt was queued")
	return nil
}

func TestScryIsAnswerableOnceItsCardWasDrawnByHand(t *testing.T) {
	// The answer may still name the drawn card (a client that has not seen
	// the draw) or leave it out (one that has).
	for name, answer := range map[string]func(uuid.UUID) (bottom, top []uuid.UUID){
		"kept on top": func(id uuid.UUID) (_, _ []uuid.UUID) { return nil, []uuid.UUID{id} },
		"bottomed":    func(id uuid.UUID) (_, _ []uuid.UUID) { return []uuid.UUID{id}, nil },
		"left out":    func(uuid.UUID) (_, _ []uuid.UUID) { return nil, nil },
	} {
		t.Run(name, func(t *testing.T) {
			g := newActiveGame(t)
			me := g.Seats[0]
			next := libraryCard(me, "Next")
			seen := libraryCard(me, "Seen")
			c := askScryThenDraw(t, g, me, 1)
			if err := g.DrawCard(me.ID); err != nil {
				t.Fatalf("DrawCard: %v", err)
			}
			bottom, top := answer(seen)
			if err := g.ResolveScry(c.ID, me.ID, bottom, top); err != nil {
				t.Fatalf("ResolveScry: %v", err)
			}
			if len(g.PendingChoices) != 0 {
				t.Error("the answered prompt is still open")
			}
			if !me.Hand.Contains(seen) {
				t.Error("the card drawn by hand left the hand")
			}
			if !me.Hand.Contains(next) {
				t.Error("the effect's own draw did not happen")
			}
		})
	}
}

// The cards that are still there are placed as answered, whichever way the
// other one left.
func TestScryPlacesTheCardsStillInTheLibrary(t *testing.T) {
	for name, leave := range map[string]func(*Game, *Player, uuid.UUID) error{
		"drawn": func(g *Game, p *Player, _ uuid.UUID) error { return g.DrawCard(p.ID) },
		"moved to the graveyard": func(g *Game, p *Player, id uuid.UUID) error {
			return g.MoveCardByID(ZoneRef{Kind: ZoneLibrary, Owner: p.ID}, ZoneRef{Kind: ZoneGraveyard, Owner: p.ID}, id)
		},
		"moved to the battlefield": func(g *Game, p *Player, id uuid.UUID) error {
			return g.MoveCardByID(ZoneRef{Kind: ZoneLibrary, Owner: p.ID}, ZoneRef{Kind: ZoneBattlefield}, id)
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := newActiveGame(t)
			me := g.Seats[0]
			ids := loSeed(me.Library, me.ID, "First", "Second", "Third")
			c := openScry(t, g, me, 3)
			if err := leave(g, me, ids[0]); err != nil {
				t.Fatalf("leave: %v", err)
			}
			if live := g.LiveLookedAtCardsLocked(c); !loEqual(live, ids[1:]) {
				t.Fatalf("still asked about %v, want the two left", live)
			}
			// A card that is still there must be named, and only once.
			for bad, top := range map[string][]uuid.UUID{
				"omits one that is there": {ids[2]},
				"repeats one":             {ids[2], ids[2], ids[1]},
				"names a stranger":        {ids[2], ids[1], uuid.New()},
				"repeats the one gone":    {ids[0], ids[0], ids[1], ids[2]},
			} {
				if err := g.ResolveScry(c.ID, me.ID, nil, top); !errors.Is(err, ErrInvalidParam) {
					t.Errorf("%s: %v, want ErrInvalidParam", bad, err)
				}
			}
			if err := g.ResolveScry(c.ID, me.ID, []uuid.UUID{ids[1]}, []uuid.UUID{ids[2]}); err != nil {
				t.Fatalf("ResolveScry: %v", err)
			}
			if got := loTop(me.Library, 1); got[0] != ids[2] {
				t.Error("the kept card is not on top")
			}
			if got := loBottom(me.Library, 1); got[0] != ids[1] {
				t.Error("the bottomed card is not on the bottom")
			}
			if ev := onlyEventOfKind(t, g, EventScry); ev.LookedAt != 3 || ev.Amount != 1 {
				t.Errorf("scry event size %d / bottomed %d, want 3 / 1", ev.LookedAt, ev.Amount)
			}
		})
	}
}

func TestSurveilIsAnswerableOnceACardWasDrawnByHand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := loSeed(me.Library, me.ID, "First", "Second")
	then := false
	c := openSurveil(t, g, me, 2, func(*Game) error { then = true; return nil })
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	if err := g.ResolveSurveil(c.ID, me.ID, ids, nil); err != nil {
		t.Fatalf("ResolveSurveil: %v", err)
	}
	if !me.Hand.Contains(ids[0]) || !me.Graveyard.Contains(ids[1]) || me.Graveyard.Contains(ids[0]) {
		t.Error("want the drawn card in hand and the other in the graveyard")
	}
	if !then {
		t.Error("the rest of the effect did not run")
	}
}

func TestLookAtTopIsAnswerableOnceACardWasDrawnByHand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := loSeed(me.Library, me.ID, "First", "Second", "Third")
	then := false
	g.WithWriteLock(func() {
		g.LookAtTopKeyedForEffect(me.ID, uuid.Nil, 3, hookTail(func(*Game, TailOutcome) error { then = true; return nil }))
	})
	c := g.PendingChoices[0]
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	if err := g.ResolveLookAtTop(c.ID, me.ID, []uuid.UUID{ids[2], ids[1]}); err != nil {
		t.Fatalf("ResolveLookAtTop: %v", err)
	}
	if got := loTop(me.Library, 2); !loEqual(got, []uuid.UUID{ids[2], ids[1]}) || !then {
		t.Errorf("order %v, then ran %v", got, then)
	}
}

// Cream of the Crop's "put one of those cards on top": with one card left
// it takes that one, and an answer that leaves the top empty is refused.
func TestPutInLibraryTopCountFollowsTheCardsLeft(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := loSeed(me.Library, me.ID, "First", "Second")
	loQueue(t, g, PutInLibrarySpec{
		Chooser: me.ID, Cards: ids, From: ZoneLibrary, Placement: LibraryPlaceTopOrBottom, TopCount: 1,
	})
	c := loPrompt(t, g)
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	if err := g.ResolvePutInLibrary(c.ID, me.ID, ids[1:], nil); !errors.Is(err, ErrInvalidParam) {
		t.Errorf("nothing on top: %v, want ErrInvalidParam", err)
	}
	if err := g.ResolvePutInLibrary(c.ID, me.ID, nil, ids[1:]); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	if got := loTop(me.Library, 1); got[0] != ids[1] {
		t.Error("the card left is not on top")
	}
}

// A graveyard being ordered can lose a card by hand and gain one.
func TestGraveyardOrderIsAnswerableOnceThePileChanged(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := gopPile(me, 3) // bottom: ids[0], top: ids[2]
	c := gopAsk(t, g, me)
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, ZoneRef{Kind: ZoneHand, Owner: me.ID}, ids[2]); err != nil {
		t.Fatalf("move out: %v", err)
	}
	arrived := libraryCard(me, "Arrived")
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneLibrary, Owner: me.ID}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, arrived); err != nil {
		t.Fatalf("move in: %v", err)
	}
	if err := g.ResolveGraveyardOrder(c.ID, me.ID, []uuid.UUID{ids[0], ids[1]}); err != nil {
		t.Fatalf("ResolveGraveyardOrder: %v", err)
	}
	if got := loTop(me.Graveyard, 3); len(me.Graveyard.Cards) != 3 || !loEqual(got, []uuid.UUID{arrived, ids[0], ids[1]}) {
		t.Errorf("pile top-first %v, want the arrival above the chosen order", got)
	}
}

// A draw by hand withdraws a pick from the library whose last candidate it
// took, as moving the card by hand already did (#1045).
func TestALibraryPickIsWithdrawnWhenItsLastCardIsDrawnByHand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	top := libraryCard(me, "Only")
	var id uuid.UUID
	g.WithWriteLock(func() {
		id = g.QueueChooseCardsForEffect(chooseCardsHooked(ChooseCardsPrompt{
			Chooser: me.ID, Question: "Choose a card", Cards: []uuid.UUID{top}, Min: 1, Max: 1, Zone: ZoneLibrary,
		}, func(*Game, []uuid.UUID) error { return nil }, nil))
	})
	if findChoice(g, id) == nil {
		t.Fatal("setup: the pick was not queued")
	}
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	if findChoice(g, id) != nil {
		t.Error("the pick is still open with nothing left to pick")
	}
}
