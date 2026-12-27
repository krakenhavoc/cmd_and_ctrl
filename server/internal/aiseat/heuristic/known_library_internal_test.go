package heuristic

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// known_library_internal_test.go — ADR 0247 amendment 4 (#8625): a
// library card the bot knows is read where it lies, and only that card.

// knownState is libState(89) with its library on the view: 89 nameless
// cards, and the named ones at their depth (0 is the top).
func knownState(at map[int]protocol.CardView) (*Policy, *state) {
	p, st := libState(89)
	p.cfg.KnownLibraryCards = true
	cards := make([]protocol.CardView, 89)
	for i := range cards {
		cards[i].Owner = libMe
	}
	for depth, c := range at {
		c.KnownByYou = true
		cards[88-depth] = c
	}
	st.seat.Library.Cards = cards
	st.ownLib = p.ownLibraryFor(st)
	return p, st
}

func forest() protocol.CardView { return libCard("Forest", libMe, "Basic Land — Forest") }

func bear() protocol.CardView {
	c := libCard("Bear", libMe, "Creature — Bear")
	c.ManaCost = "{1}{G}"
	return c
}

func TestALandLeftOnTopIsACertainDraw(t *testing.T) {
	_, st := knownState(map[int]protocol.CardView{0: forest()})
	if got := st.drawFindsLand(1); got != 1 {
		t.Errorf("a draw with a Forest on top finds a land %.4f, want 1", got)
	}
	if got := st.expectedLandsInNext(2); !near(got, 1+22.0/88) {
		t.Errorf("two draws bring %.4f lands, want 1 + 22/88", got)
	}
	// The whole library still holds all 23.
	if m := st.ownLib; m.lib != 89 || m.landCount() != 23 {
		t.Errorf("library = %d cards, %d lands, want 89 and 23", m.lib, m.landCount())
	}
}

func TestALandOnTheBottomIsNoDraw(t *testing.T) {
	_, st := knownState(map[int]protocol.CardView{88: forest(), 87: forest()})
	if got := st.drawFindsLand(1); !near(got, 21.0/87) {
		t.Errorf("a draw finds a land %.4f, want 21/87: two of the 23 are on the bottom", got)
	}
	// A draw deep enough to reach them does find one.
	if got := st.drawFindsLand(88); got != 1 {
		t.Errorf("88 draws find a land %.4f, want 1", got)
	}
}

func TestAKnownSpellOnTopIsNoLand(t *testing.T) {
	_, st := knownState(map[int]protocol.CardView{0: bear()})
	if got := st.drawFindsLand(1); got != 0 {
		t.Errorf("a draw with a Bear on top finds a land %.4f, want 0", got)
	}
	if got := st.ownLib.nextHoldsSpell(1, 2); got != 1 {
		t.Errorf("the top card is a two-drop %.4f, want 1", got)
	}
	if got := st.ownLib.nextHoldsSpell(1, 1); got != 0 {
		t.Errorf("the top card is a one-drop %.4f, want 0", got)
	}
}

func TestAKnownWipeIsAnOutOnlyWhereItLies(t *testing.T) {
	deck := append(libDeck[:len(libDeck):len(libDeck)], aiseat.DeckCard{Name: "Wrath", ManaValue: 4, Count: 1, Wipe: true})
	wipe := libCard("Wrath", libMe, "Sorcery")
	for depth, want := range map[int]float64{0: 0, 1: 0, 88: 1} {
		p, st := knownState(map[int]protocol.CardView{depth: wipe})
		p.cfg.WipeReserveCountsOuts = true
		p.SetOwnDeck(uuid.MustParse(libMe), deck)
		st.ownLib = p.ownLibraryFor(st)
		if got := st.wipeOutsShare(p.cfg); !near(got, want) {
			t.Errorf("the deck's one wipe at depth %d keeps %.4f of the reserve, want %.0f", depth, got, want)
		}
	}
}

// TestKnownLibraryChangesNothingWithoutAKnownCard: no known card, the
// switch off, or a card the view does not mark known leaves the model of
// ADR 0247 §2 as it was.
func TestKnownLibraryChangesNothingWithoutAKnownCard(t *testing.T) {
	p, plain := libState(89)
	want := p.ownLibraryFor(plain)

	_, st := knownState(nil)
	if !reflect.DeepEqual(*st.ownLib, *want) {
		t.Errorf("no known card: %+v, want %+v", *st.ownLib, *want)
	}
	p, st = knownState(map[int]protocol.CardView{0: forest()})
	p.cfg.KnownLibraryCards = false
	if got := p.ownLibraryFor(st); !reflect.DeepEqual(*got, *want) {
		t.Errorf("switch off: %+v, want %+v", *got, *want)
	}
	p.cfg.KnownLibraryCards = true
	st.seat.Library.Cards[88].KnownByYou = false
	if got := p.ownLibraryFor(st); !reflect.DeepEqual(*got, *want) {
		t.Errorf("a card the seat doesn't know was read: %+v, want %+v", *got, *want)
	}
}

func TestKnownLibraryIsNotReadWhileItIsHandled(t *testing.T) {
	p, st := knownState(map[int]protocol.CardView{0: forest()})
	for kind := range libraryHandled {
		st.view.PendingChoices = []protocol.PendingChoiceView{{Kind: kind, Chooser: libMe}}
		if m := p.ownLibraryFor(st); m.known != nil {
			t.Errorf("%s open: the known cards were read", kind)
		}
		st.view.PendingChoices[0].Chooser = libOpp
		if m := p.ownLibraryFor(st); m.known == nil {
			t.Errorf("an opponent's %s: the known cards were not read", kind)
		}
	}
}

// TestKnownLibraryReadsNothingOfAnotherSeat: an opponent's library, even
// one whose cards the view names and marks known, never moves the model.
func TestKnownLibraryReadsNothingOfAnotherSeat(t *testing.T) {
	p, st := knownState(map[int]protocol.CardView{0: forest()})
	want := *st.ownLib
	opp := libCards(40, "Forest", libOpp, "Basic Land — Forest")
	for i := range opp {
		opp[i].KnownByYou = true
	}
	st.view.Seats[1].Library.Cards = opp
	if got := *p.ownLibraryFor(st); !reflect.DeepEqual(got, want) {
		t.Errorf("an opponent's library moved the model: %+v, want %+v", got, want)
	}
}

func TestALibraryKnownWhole(t *testing.T) {
	p, st := libState(2)
	p.cfg.KnownLibraryCards = true
	st.seat.Library.Cards = []protocol.CardView{forest(), bear()}
	for i := range st.seat.Library.Cards {
		st.seat.Library.Cards[i].KnownByYou = true
	}
	st.ownLib = p.ownLibraryFor(st)
	if one, two := st.drawFindsLand(1), st.drawFindsLand(2); one != 0 || two != 1 {
		t.Errorf("one draw finds a land %.2f and two %.2f, want 0 and 1", one, two)
	}
}
