package heuristic

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wipe_outs_hand_internal_test.go — #8588 (ADR 0247 amendment 2): a
// second wipe of the bot's own deck in its hand, or a tutor for any card
// with a wipe left in its library, means the cast is not its last wipe,
// and no card of another seat counts as one.

// handOutState is wipeOutsState with Config.WipeOutsCountHand on, a
// Demonic Tutor and a Mystical Tutor in the deck, and the Wrath in hand
// (the one cast) given an instance ID.
func handOutState(lib int) (*Policy, *state) {
	p, st := libState(lib)
	deck := append([]aiseat.DeckCard{
		{Name: "Wrath", ManaValue: 4, Wipe: true, Count: 4},
		{Name: "Demonic Tutor", ManaValue: 2, TutorsAnyCard: true, Count: 1},
		{Name: "Mystical Tutor", ManaValue: 1, Count: 1},
	}, libDeck...)
	p.SetOwnDeck(uuid.MustParse(libMe), deck)
	cast := libCard("Wrath", libMe, "Sorcery")
	cast.InstanceID = "cast-wrath"
	st.seat.Hand.Cards = append(st.seat.Hand.Cards, cast)
	st.seat.Graveyard.Cards = append(st.seat.Graveyard.Cards, libCard("Wrath", libMe, "Sorcery"))
	p.cfg.WipeReserveCountsOuts = true
	p.cfg.WipeOutsCountHand = true
	st.ownLib = p.ownLibraryFor(st)
	return p, st
}

func addToHand(st *state, p *Policy, name, owner, id string) {
	c := libCard(name, owner, "Sorcery")
	c.InstanceID = id
	st.seat.Hand.Cards = append(st.seat.Hand.Cards, c)
	st.ownLib = p.ownLibraryFor(st)
}

func TestWipeHandOutsCountASecondWipeAndAnAnyCardTutor(t *testing.T) {
	// Only the Wrath being cast: no out in hand.
	p, st := handOutState(91)
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("the cast wipe alone: share = %v, want 1", got)
	}
	// A second Wrath in hand is an out.
	addToHand(st, p, "Wrath", libMe, "second-wrath")
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 0 {
		t.Errorf("a second Wrath in hand: share = %v, want 0", got)
	}

	// Demonic Tutor finds one of the Wraths left in the library.
	p, st = handOutState(90)
	addToHand(st, p, "Demonic Tutor", libMe, "dt")
	if st.ownLib.wipeCount() == 0 {
		t.Fatal("the model holds no wipe")
	}
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 0 {
		t.Errorf("Demonic Tutor with a Wrath to find: share = %v, want 0", got)
	}
	// With every Wrath in sight it has nothing to find.
	st.seat.Graveyard.Cards = append(st.seat.Graveyard.Cards, libCard("Wrath", libMe, "Sorcery"), libCard("Wrath", libMe, "Sorcery"))
	st.seat.Library.Count = 88
	st.ownLib = p.ownLibraryFor(st)
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("Demonic Tutor with no wipe left: share = %v, want 1", got)
	}

	// Mystical Tutor's search names a card type: it is not an out.
	p, st = handOutState(90)
	addToHand(st, p, "Mystical Tutor", libMe, "mt")
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("Mystical Tutor: share = %v, want 1", got)
	}
}

func TestWipeHandOutsNeedTheSwitches(t *testing.T) {
	p, st := handOutState(90)
	addToHand(st, p, "Wrath", libMe, "second-wrath")
	p.cfg.WipeOutsCountHand = false
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("switch off: share = %v, want 1", got)
	}
	p.cfg.WipeOutsCountHand, p.cfg.WipeReserveCountsOuts = true, false
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("WipeReserveCountsOuts off: share = %v, want 1", got)
	}
	p.cfg.WipeReserveCountsOuts = true
	st.ownLib = nil
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("no decklist: share = %v, want 1", got)
	}
	if BaselineConfig().WipeOutsCountHand {
		t.Error("want the switch off in BaselineConfig")
	}
}

// TestWipeHandOutsReadNothingOfAnotherSeat: an opponent's wipes and
// tutors, in its hand, its library (were the view ever to carry them) or
// anywhere else, are not the bot's outs; nor is a card of another
// owner's in the bot's own hand, nor a list told for another seat.
func TestWipeHandOutsReadNothingOfAnotherSeat(t *testing.T) {
	p, st := handOutState(90)
	opp := &st.view.Seats[1]
	opp.Hand.Cards = append(libCards(4, "Wrath", libOpp, "Sorcery"), libCards(2, "Demonic Tutor", libOpp, "Sorcery")...)
	opp.Library.Cards = libCards(20, "Wrath", libOpp, "Sorcery")
	opp.Graveyard.Cards = libCards(3, "Demonic Tutor", libOpp, "Sorcery")
	st.view.Exile.Cards = libCards(3, "Wrath", libOpp, "Sorcery")
	st.ownLib = p.ownLibraryFor(st)
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("the opponent's wipes and tutors counted as outs: share = %v, want 1", got)
	}
	// A Wrath another seat owns, in the bot's hand, is not of its deck.
	addToHand(st, p, "Wrath", libOpp, "their-wrath")
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("another owner's Wrath in hand: share = %v, want 1", got)
	}
	// A decklist told for the opponent's seat is never used.
	p, st = handOutState(90)
	addToHand(st, p, "Wrath", libMe, "second-wrath")
	p.SetOwnDeck(uuid.MustParse(libOpp), []aiseat.DeckCard{{Name: "Wrath", Wipe: true, Count: 90}})
	st.ownLib = p.ownLibraryFor(st)
	if got := st.wipeHandOutShare(p.cfg, "cast-wrath"); got != 1 {
		t.Errorf("another seat's list: share = %v, want 1", got)
	}
}

// decideToldHand is decideTold (wipe_outs_window_internal_test.go) with
// one more card of the bot's own in its hand, told in its decklist.
func decideToldHand(t *testing.T, cfg Config, extra aiseat.DeckCard) string {
	t.Helper()
	in := loadStrengthInput(t, "judged-d33b07ff-591-s1")
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		if s.ID != in.Seat.String() {
			continue
		}
		s.Hand.Cards = append(s.Hand.Cards, protocol.CardView{InstanceID: "extra-" + extra.Name, Name: extra.Name, Owner: s.ID, TypeLine: "Sorcery"})
		s.Hand.Count = len(s.Hand.Cards)
	}
	p := NewWithConfig(cfg)
	st := p.newState(in)
	deck := toldDeck(st, 2)
	for i := range deck {
		if deck[i].Name == extra.Name {
			deck[i].Wipe, deck[i].TutorsAnyCard = extra.Wipe, extra.TutorsAnyCard
		}
	}
	p.SetOwnDeck(uuid.MustParse(st.me), deck)
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

// TestWipeHandOutsOnTheTurnThreeDayOfJudgment: on #6658's window the bot
// keeps its only Day of Judgment against full hands (two left in the
// library). With a second wipe in hand, or Demonic Tutor, the one cast is
// not its last, and it clears the board; a Mystical Tutor-like tutor for
// a card type is not an out, and with the switch off it waits as before.
func TestWipeHandOutsOnTheTurnThreeDayOfJudgment(t *testing.T) {
	on := DefaultConfig()
	on.WipeOutsCountHand = true
	off := on
	off.WipeOutsCountHand = false
	wipe := aiseat.DeckCard{Name: "Second Wrath", ManaValue: 4, Wipe: true, Count: 1}
	tutor := aiseat.DeckCard{Name: "Demonic Tutor", ManaValue: 2, TutorsAnyCard: true, Count: 1}
	typed := aiseat.DeckCard{Name: "Mystical Tutor", ManaValue: 1, Count: 1}
	for _, c := range []struct {
		name  string
		cfg   Config
		extra aiseat.DeckCard
		want  string
	}{
		{"a second wipe in hand", on, wipe, "Cast Day of Judgment"},
		{"Demonic Tutor in hand", on, tutor, "Cast Day of Judgment"},
		{"a tutor for a card type", on, typed, "Pass priority"},
		{"a second wipe, switch off", off, wipe, "Pass priority"},
		{"Demonic Tutor, switch off", off, tutor, "Pass priority"},
	} {
		if got := decideToldHand(t, c.cfg, c.extra); got != c.want {
			t.Errorf("%s: chose %q, want %q", c.name, got, c.want)
		}
	}
}
