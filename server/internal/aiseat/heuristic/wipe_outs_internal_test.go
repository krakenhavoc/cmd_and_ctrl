package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// wipe_outs_internal_test.go — #8470 (ADR 0247 amendment 1): the wipe
// reserve is scaled by the chance the bot's next draws find no wipe of
// its own deck, and no card of another seat's moves that chance.

// wipeOutsState is libState with four Wraths in the deck: one in hand
// (the one being cast) and one in the graveyard, so two are left in a
// library of lib.
func wipeOutsState(lib int) (*Policy, *state) {
	p, st := libState(lib)
	deck := append([]aiseat.DeckCard{{Name: "Wrath", ManaValue: 4, Wipe: true, Count: 4}}, libDeck...)
	p.SetOwnDeck(uuid.MustParse(libMe), deck)
	st.seat.Hand.Cards = append(st.seat.Hand.Cards, libCard("Wrath", libMe, "Sorcery"))
	st.seat.Graveyard.Cards = append(st.seat.Graveyard.Cards, libCard("Wrath", libMe, "Sorcery"))
	p.cfg.WipeReserveCountsOuts = true
	st.ownLib = p.ownLibraryFor(st)
	return p, st
}

func TestWipeOutsCountTheOwnLibrarysWipes(t *testing.T) {
	// 103 cards less 3 Forests, 2 Bears, a Wrath in hand, a Dragon and a
	// Wrath in the graveyard and 4 Forests on the battlefield: 91.
	p, st := wipeOutsState(91)
	if st.ownLib == nil || st.ownLib.wipeCount() != 2 {
		t.Fatalf("model = %+v, want 2 wipes left", st.ownLib)
	}
	want := (89.0 / 91) * (88.0 / 90) // the next two draws miss both
	if got := st.wipeOutsShare(p.cfg); !near(got, want) {
		t.Errorf("share = %.4f, want %.4f", got, want)
	}
	// With every Wrath in sight, the next draws hold none: the reserve
	// is whole.
	st.seat.Graveyard.Cards = append(st.seat.Graveyard.Cards, libCard("Wrath", libMe, "Sorcery"), libCard("Wrath", libMe, "Sorcery"))
	st.seat.Library.Count = 89
	st.ownLib = p.ownLibraryFor(st)
	if got := st.wipeOutsShare(p.cfg); got != 1 {
		t.Errorf("no wipe left: share = %.4f, want 1", got)
	}
}

func TestWipeOutsNeedTheSwitchAndTheModel(t *testing.T) {
	p, st := wipeOutsState(91)
	p.cfg.WipeReserveCountsOuts = false
	if got := st.wipeOutsShare(p.cfg); got != 1 {
		t.Errorf("switch off: share = %.4f, want 1", got)
	}
	p, st = wipeOutsState(91)
	st.ownLib = nil
	if got := st.wipeOutsShare(p.cfg); got != 1 {
		t.Errorf("no decklist: share = %.4f, want 1", got)
	}
	if BaselineConfig().WipeReserveCountsOuts || !DefaultConfig().WipeReserveCountsOuts {
		t.Error("want the switch off in BaselineConfig and on in DefaultConfig")
	}
}

// TestWipeOutsReadNothingOfAnotherSeat: the opponent's wipes, in its
// library (were the view ever to carry it), hand, graveyard, the
// battlefield and exile, are not the bot's outs and do not move them.
func TestWipeOutsReadNothingOfAnotherSeat(t *testing.T) {
	p, st := wipeOutsState(91)
	before := st.wipeOutsShare(p.cfg)
	opp := &st.view.Seats[1]
	opp.Library.Cards = libCards(30, "Wrath", libOpp, "Sorcery")
	opp.Library.Count = 30
	opp.Hand.Cards = libCards(7, "Wrath", libOpp, "Sorcery")
	opp.Graveyard.Cards = libCards(4, "Wrath", libOpp, "Sorcery")
	st.view.Exile.Cards = libCards(3, "Wrath", libOpp, "Sorcery")
	st.view.Battlefield.Cards = append(st.view.Battlefield.Cards, libCard("Wrath", libOpp, "Enchantment"))
	st.ownLib = p.ownLibraryFor(st)
	if after := st.wipeOutsShare(p.cfg); !near(before, after) {
		t.Errorf("the opponent's wipes moved the bot's outs: %.4f → %.4f", before, after)
	}
	// And a decklist told for the opponent's seat is never used.
	p.SetOwnDeck(uuid.MustParse(libOpp), []aiseat.DeckCard{{Name: "Wrath", Wipe: true, Count: 90}})
	st.ownLib = p.ownLibraryFor(st)
	if got := st.wipeOutsShare(p.cfg); got != 1 {
		t.Errorf("another seat's list: share = %.4f, want 1", got)
	}
}
