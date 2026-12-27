package heuristic

import (
	"math"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_library_internal_test.go — ADR 0247 §2 (#8362): the bot's library
// is its own decklist less its own cards it can see, scaled to the
// library's count, and nothing another seat owns moves it.

const (
	libMe  = "00000000-0000-0000-0000-00000000000a"
	libOpp = "00000000-0000-0000-0000-00000000000b"
)

func libCard(name, owner, typeLine string) protocol.CardView {
	return protocol.CardView{Name: name, Owner: owner, TypeLine: typeLine}
}

func libCards(n int, name, owner, typeLine string) []protocol.CardView {
	out := make([]protocol.CardView, n)
	for i := range out {
		out[i] = libCard(name, owner, typeLine)
	}
	return out
}

// libDeck is 30 Forests, 40 two-drops and 29 six-drops.
var libDeck = []aiseat.DeckCard{
	{Name: "Bear", ManaValue: 2, Count: 40},
	{Name: "Dragon", ManaValue: 6, Count: 29},
	{Name: "Forest", Land: true, Count: 30},
}

// libState is a decision state for seat libMe: three Forests and two
// Bears in hand, a Dragon in the graveyard, four Forests on the
// battlefield, and a library of lib. The opponent has Forests of its own
// on the battlefield, in its graveyard and (were the view ever to carry
// them) in its library.
func libState(lib int) (*Policy, *state) {
	me := protocol.PlayerView{ID: libMe,
		Library:   protocol.ZoneView{Kind: "library", Count: lib},
		Hand:      protocol.ZoneView{Kind: "hand", Cards: append(libCards(3, "Forest", libMe, "Basic Land — Forest"), libCards(2, "Bear", libMe, "Creature — Bear")...)},
		Graveyard: protocol.ZoneView{Kind: "graveyard", Cards: libCards(1, "Dragon", libMe, "Creature — Dragon")},
	}
	opp := protocol.PlayerView{ID: libOpp,
		Library:   protocol.ZoneView{Kind: "library", Count: 80, Cards: libCards(5, "Bear", libOpp, "Creature — Bear")},
		Hand:      protocol.ZoneView{Kind: "hand", Count: 7},
		Graveyard: protocol.ZoneView{Kind: "graveyard", Cards: libCards(6, "Forest", libOpp, "Basic Land — Forest")},
	}
	bf := append(libCards(4, "Forest", libMe, "Basic Land — Forest"), libCards(5, "Forest", libOpp, "Basic Land — Forest")...)
	// A token this seat owns is not a deck card.
	tok := libCard("Bear", libMe, "Token Creature — Bear")
	tok.IsToken = true
	bf = append(bf, tok)
	v := &protocol.GameView{Seats: []protocol.PlayerView{me, opp}, Battlefield: protocol.ZoneView{Kind: "battlefield", Cards: bf}}
	cfg := DefaultConfig()
	cfg.DrawsReadOwnLibrary = true
	p := NewWithConfig(cfg)
	p.SetOwnDeck(uuid.MustParse(libMe), libDeck)
	return p, &state{me: libMe, view: v, seat: &v.Seats[0]}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestOwnLibraryIsTheDeckLessTheOwnCardsInSight(t *testing.T) {
	p, st := libState(89) // 99 − 3 − 2 − 1 − 4
	m := p.ownLibraryFor(st)
	if m == nil {
		t.Fatal("no model with the switch on and the deck told")
	}
	if !near(m.lands, 23) || m.landCount() != 23 {
		t.Errorf("lands = %.2f, want 23 (30 less 3 in hand and 4 on the battlefield; the opponent's 11 don't count)", m.lands)
	}
	if got := m.spellShare(2); !near(got, 38.0/89) {
		t.Errorf("share at two mana = %.4f, want 38/89", got)
	}
	if got := m.spellShare(-1); !near(got, 66.0/89) {
		t.Errorf("share of spells = %.4f, want 66/89", got)
	}
	if got := m.landShare(); !near(got, 23.0/89) {
		t.Errorf("land share = %.4f, want 23/89", got)
	}
}

func TestOwnLibraryScalesToTheLibraryOnTheView(t *testing.T) {
	// Half the library left unseen (milled into exile face down by an
	// opponent, say): the model keeps its make-up and holds no more cards
	// than the view's count.
	p, st := libState(44)
	m := p.ownLibraryFor(st)
	if m == nil || !near(m.lands, 23*44.0/89) || !near(m.landShare(), 23.0/89) {
		t.Fatalf("model = %+v, want 23/89 of 44 lands", m)
	}
}

func TestOwnLibraryNeedsTheSwitchAndThisSeatsDeck(t *testing.T) {
	p, st := libState(89)
	p.cfg.DrawsReadOwnLibrary = false
	if m := p.ownLibraryFor(st); m != nil {
		t.Errorf("switch off: model %+v, want none", m)
	}
	p, st = libState(89)
	p.SetOwnDeck(uuid.MustParse(libOpp), libDeck)
	if m := p.ownLibraryFor(st); m != nil {
		t.Errorf("deck told for another seat: model %+v, want none", m)
	}
	p, st = libState(0)
	if m := p.ownLibraryFor(st); m != nil {
		t.Errorf("empty library: model %+v, want none", m)
	}
	// With the switch off every consumer keeps its constant.
	st.ownLib = nil
	if st.libraryLandShare() != 0.4 || st.spellShareOr(3, 0.4) != 0.4 || !near(st.drawFindsLand(2), 1-0.64*0.64) {
		t.Error("a consumer moved off its constant with no model")
	}
}

// TestOwnLibraryReadsNothingOfAnotherSeat: changing everything the
// opponent has, in every zone the view carries, leaves the model as it
// was (ADR 0247 §1's fairness line, on the policy side).
func TestOwnLibraryReadsNothingOfAnotherSeat(t *testing.T) {
	p, st := libState(89)
	before := *p.ownLibraryFor(st)
	opp := &st.view.Seats[1]
	opp.Library.Cards = libCards(40, "Forest", libOpp, "Basic Land — Forest")
	opp.Library.Count = 3
	opp.Hand.Cards = libCards(7, "Dragon", libOpp, "Creature — Dragon")
	opp.Graveyard.Cards = nil
	st.view.Exile.Cards = libCards(9, "Bear", libOpp, "Creature — Bear")
	after := *p.ownLibraryFor(st)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("the opponent's zones moved the model: %+v → %+v", before, after)
	}
}

func TestDrawFindsLandIsHypergeometric(t *testing.T) {
	p, st := libState(89)
	st.ownLib = p.ownLibraryFor(st)
	want := 1 - (66.0/89)*(65.0/88)
	if got := st.drawFindsLand(2); !near(got, want) {
		t.Errorf("two draws find a land %.4f, want %.4f", got, want)
	}
	if hypergeomAny(10, 10, 1) != 1 || hypergeomAny(10, 0, 5) != 0 || hypergeomAny(5, 1, 9) != 1 {
		t.Error("hypergeomAny's edges")
	}
}
