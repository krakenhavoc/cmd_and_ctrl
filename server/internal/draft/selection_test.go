package draft

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

// #8792: when a pick is made for a person, it is the card they had
// selected; the bot chooses only what they had not.

// selecting is a started two-person draft whose first seat is connected,
// with the card the bot would take first and one it would not.
func selecting(t *testing.T, mode Mode, seed uint64) (r *Room, clock *fakeTime, ids []uuid.UUID, mine *sink, detach func(), other string) {
	t.Helper()
	r, clock, ids = newRoom(t, mode, 2, 2, seed)
	if err := r.Start(ids[0]); err != nil {
		t.Fatal(err)
	}
	mine, detach = attach(t, r, ids[0])
	attach(t, r, ids[1])
	v := mine.last(t)
	bot := BotPicker{Seed: seed}.Pick(PickRequest{Pack: v.Pack, Mode: mode, Take: v.Take, Seats: 2, Round: 1, Pick: 1})
	i := slices.IndexFunc(v.Pack, func(c Card) bool { return !slices.Contains(bot, c.ID) })
	return r, clock, ids, mine, detach, v.Pack[i].ID
}

func pickIDs(v View) []string {
	var out []string
	for _, c := range v.Picks {
		out = append(out, c.ID)
	}
	return out
}

func TestTheTimerTakesTheSelectedCard(t *testing.T) {
	r, clock, ids, mine, _, want := selecting(t, PickOne, 21)
	first := mine.last(t).Pack[0].ID
	if first == want {
		first = mine.last(t).Pack[1].ID
	}
	// Changed: the last selection counts.
	r.Select(ids[0], 1, 1, []string{first})
	r.Select(ids[0], 1, 1, []string{want})
	clock.Advance(DefaultPickTimeout)
	v := mine.last(t)
	if got := pickIDs(v); !slices.Equal(got, []string{want}) {
		t.Fatalf("picks = %v, want the selected %s", got, want)
	}
	if !slices.Equal(v.PickedFor, []string{want}) {
		t.Errorf("picked_for = %v", v.PickedFor)
	}
	if len(v.Selected) != 0 {
		t.Errorf("the next pick opens with %v selected", v.Selected)
	}
}

func TestPickTwoKeepsTheOneSelectedAndTheBotPicksTheOther(t *testing.T) {
	r, clock, ids, mine, _, want := selecting(t, PickTwo, 22)
	r.Select(ids[0], 1, 1, []string{want})
	clock.Advance(DefaultPickTimeout)
	got := pickIDs(mine.last(t))
	if len(got) != 2 || got[0] != want || got[1] == want {
		t.Fatalf("picks = %v, want %s and one other", got, want)
	}
}

func TestAClearedOrStaleSelectionDoesNotCount(t *testing.T) {
	for name, act := range map[string]func(r *Room, seat uuid.UUID, card string){
		"cleared": func(r *Room, seat uuid.UUID, card string) {
			r.Select(seat, 1, 1, []string{card})
			r.Select(seat, 1, 1, nil)
		},
		"other pick":  func(r *Room, seat uuid.UUID, card string) { r.Select(seat, 1, 2, []string{card}) },
		"other round": func(r *Room, seat uuid.UUID, card string) { r.Select(seat, 2, 1, []string{card}) },
		"not held":    func(r *Room, seat uuid.UUID, card string) { r.Select(seat, 1, 1, []string{card, "nope"}) },
		"twice":       func(r *Room, seat uuid.UUID, card string) { r.Select(seat, 1, 1, []string{card, card}) },
	} {
		t.Run(name, func(t *testing.T) {
			r, clock, ids, mine, _, card := selecting(t, PickOne, 23)
			act(r, ids[0], card)
			clock.Advance(DefaultPickTimeout)
			if got := pickIDs(mine.last(t)); len(got) != 1 || got[0] == card {
				t.Errorf("picks = %v, want the bot's one card and not %s", got, card)
			}
		})
	}
}

// A selection that arrives once the pick was made does not touch the next
// one, and a pick the person makes themselves is not "picked for" them.
func TestASelectionAfterThePickIsDropped(t *testing.T) {
	r, _, ids, mine, _, card := selecting(t, PickOne, 24)
	r.Select(ids[0], 1, 1, []string{card})
	pickFirst(t, r, ids[0])
	r.Select(ids[0], 1, 1, []string{card})
	pickFirst(t, r, ids[1])
	v := mine.last(t)
	if v.Pick != 2 || len(v.Selected) != 0 || len(v.PickedFor) != 0 {
		t.Errorf("pick %d opens with selected %v, picked_for %v", v.Pick, v.Selected, v.PickedFor)
	}
}

func TestASelectionSurvivesADropAndCountsWhileAway(t *testing.T) {
	r, clock, ids, _, detach, card := selecting(t, PickOne, 25)
	r.Select(ids[0], 1, 1, []string{card})
	detach()
	clock.Advance(AwayGrace / 2)
	back, detach := attach(t, r, ids[0])
	if v := back.last(t); !slices.Equal(v.Selected, []string{card}) {
		t.Fatalf("after a reconnect selected = %v, want %s", v.Selected, card)
	}
	detach()
	clock.Advance(AwayGrace + time.Second)
	if v, _ := r.View(ids[0]); !slices.Equal(pickIDs(v), []string{card}) || !slices.Equal(v.PickedFor, []string{card}) {
		t.Errorf("picked while away: %v, picked_for %v; want %s", pickIDs(v), v.PickedFor, card)
	}
}

func TestNobodyElseSeesASelection(t *testing.T) {
	r, _, ids := newRoom(t, PickOne, 2, 2, 26)
	if err := r.Start(ids[0]); err != nil {
		t.Fatal(err)
	}
	mine, _ := attach(t, r, ids[0])
	theirs, _ := attach(t, r, ids[1])
	before, sent := theirs.last(t), theirs.count()
	r.Select(ids[0], 1, 1, []string{mine.last(t).Pack[0].ID})
	if theirs.count() != sent {
		t.Error("a selection sent the other seat a view")
	}
	after, _ := r.View(ids[1])
	if after.Seq != before.Seq || len(after.Selected) != 0 {
		t.Errorf("the other seat's view moved: seq %d to %d, selected %v", before.Seq, after.Seq, after.Selected)
	}
}
