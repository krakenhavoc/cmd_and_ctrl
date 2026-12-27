package heuristic

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lands_wanted_library_internal_test.go — #8666 (Config.
// LandsWantedReadsLibrary, lands_wanted_library.go): the sources a land
// is wanted up to read the top end the bot's own library still holds,
// and nothing another seat has moves them.

// topEndDeck is 36 Forests, `top` Dragons of mana value 7, 4 Giants of
// mana value 6 and Bears of mana value 2 to make 99.
func topEndDeck(top int) []aiseat.DeckCard {
	return []aiseat.DeckCard{
		{Name: "Forest", Land: true, Count: 36},
		{Name: "Dragon", ManaValue: 7, Count: top},
		{Name: "Giant", ManaValue: 6, Count: 4},
		{Name: "Bear", ManaValue: 2, Count: 59 - top},
	}
}

// aggroDeck is 36 Mountains and 63 two-drops.
var aggroDeck = []aiseat.DeckCard{
	{Name: "Mountain", Land: true, Count: 36},
	{Name: "Goblin", ManaValue: 2, Count: 63},
}

func forestView(id string) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Forest", Owner: libMe, Controller: libMe,
		TypeLine: "Basic Land — Forest"}
	c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	return c
}

// topEndState is seat libMe's main phase with five Forests out, two Bears
// in hand and a library of 89 (99 less the seven cards in sight, less
// three it can't see), told `deck`, or no list when deck is nil.
func topEndState(t *testing.T, deck []aiseat.DeckCard) (*Policy, aiseat.Input) {
	t.Helper()
	var bf []protocol.CardView
	for i := range 5 {
		bf = append(bf, forestView(fmt.Sprintf("f%d", i)))
	}
	hand := []protocol.CardView{
		{InstanceID: "b1", Name: "Bear", Owner: libMe, Controller: libMe, TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
		{InstanceID: "b2", Name: "Bear", Owner: libMe, Controller: libMe, TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
	}
	me := protocol.PlayerView{ID: libMe, Life: 40,
		Library: protocol.ZoneView{Kind: "library", Count: 89},
		Hand:    protocol.ZoneView{Kind: "hand", Count: len(hand), Cards: hand},
	}
	opp := protocol.PlayerView{ID: libOpp, Life: 40,
		Library: protocol.ZoneView{Kind: "library", Count: 90},
		Hand:    protocol.ZoneView{Kind: "hand", Count: 4},
	}
	v := protocol.GameView{Seats: []protocol.PlayerView{me, opp},
		Battlefield: protocol.ZoneView{Kind: "battlefield", Cards: bf}}
	v.Turn.Seq = 9
	v.Turn.Step = "precombat_main"
	v.Turn.ActiveSeat = 0
	p := NewWithConfig(DefaultConfig())
	p.cfg.LandsWantedReadsLibrary = true
	if deck != nil {
		p.SetOwnDeck(uuid.MustParse(libMe), deck)
	}
	return p, aiseat.Input{Seat: uuid.MustParse(libMe), View: v}
}

func TestLandsWantedReadTheOwnLibrarysTopEnd(t *testing.T) {
	cases := []struct {
		name string
		deck []aiseat.DeckCard
		want int
	}{
		// 8 Dragons and 4 Giants scaled to 89 of 92: about 7.7 at seven.
		{"eight seven-drops", topEndDeck(8), 7},
		// 4 Dragons and 4 Giants: about 3.9 at seven, 7.7 at six.
		{"four seven-drops", topEndDeck(4), 6},
		// 1 Dragon and 4 Giants: about 4.8 at six, under the six cards.
		{"one seven-drop", topEndDeck(1), 5},
		{"two-drops only", aggroDeck, 5},
		{"no list told", nil, 5},
	}
	for _, c := range cases {
		p, in := topEndState(t, c.deck)
		st := p.newState(in)
		if got := st.landsWanted(p.cfg); got != c.want {
			t.Errorf("%s: landsWanted = %d, want %d", c.name, got, c.want)
		}
	}
	// The top end drawn is no longer in the library: with five Dragons
	// in the graveyard, three are left and six are wanted for them and
	// the Giants (7 of 87, scaled to 84: 6.8).
	p, in := topEndState(t, topEndDeck(8))
	for i := range 5 {
		in.View.Seats[0].Graveyard.Cards = append(in.View.Seats[0].Graveyard.Cards,
			protocol.CardView{InstanceID: fmt.Sprintf("d%d", i), Name: "Dragon", Owner: libMe, Controller: libMe, TypeLine: "Creature — Dragon"})
	}
	in.View.Seats[0].Library.Count = 84
	if got := p.newState(in).landsWanted(p.cfg); got != 6 {
		t.Errorf("five Dragons drawn: landsWanted = %d, want 6", got)
	}
}

func TestLandsWantedNeedTheSwitchAndTheModel(t *testing.T) {
	p, in := topEndState(t, topEndDeck(8))
	p.cfg.LandsWantedReadsLibrary = false
	if got := p.newState(in).landsWanted(p.cfg); got != p.cfg.LandsWanted {
		t.Errorf("switch off: %d, want LandsWanted %d", got, p.cfg.LandsWanted)
	}
	p, in = topEndState(t, topEndDeck(8))
	p.cfg.DrawsReadOwnLibrary = false
	if got := p.newState(in).landsWanted(p.cfg); got != p.cfg.LandsWanted {
		t.Errorf("no model: %d, want LandsWanted %d", got, p.cfg.LandsWanted)
	}
	if BaselineConfig().LandsWantedReadsLibrary || !DefaultConfig().LandsWantedReadsLibrary {
		t.Error("want the switch off in BaselineConfig and on in DefaultConfig")
	}
}

// TestLandsWantedReadNothingOfAnotherSeat: an opponent's seven-drops in
// its library (were the view ever to carry it), hand, graveyard, the
// battlefield, the stack and exile are not the bot's top end, and a list
// told for another seat is not read.
func TestLandsWantedReadNothingOfAnotherSeat(t *testing.T) {
	p, in := topEndState(t, aggroDeck)
	before := p.newState(in).landsWanted(p.cfg)
	dragons := func(n int, zone string) []protocol.CardView {
		out := make([]protocol.CardView, n)
		for i := range out {
			out[i] = protocol.CardView{InstanceID: fmt.Sprintf("%s%d", zone, i), Name: "Dragon", Owner: libOpp, Controller: libOpp,
				TypeLine: "Creature — Dragon", ManaCost: "{5}{R}{R}"}
		}
		return out
	}
	opp := &in.View.Seats[1]
	opp.Library.Cards = dragons(30, "lib")
	opp.Hand.Cards = dragons(4, "hand")
	opp.Graveyard.Cards = dragons(6, "gy")
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, dragons(3, "bf")...)
	in.View.Stack.Cards = dragons(1, "stack")
	in.View.Exile.Cards = dragons(5, "ex")
	if after := p.newState(in).landsWanted(p.cfg); after != before {
		t.Errorf("an opponent's seven-drops moved landsWanted: %d → %d", before, after)
	}
	// The opponent's deck, told to the bot as if it were its own, is not
	// read for the bot's seat.
	p, in = topEndState(t, nil)
	p.SetOwnDeck(uuid.MustParse(libOpp), topEndDeck(8))
	if got := p.newState(in).landsWanted(p.cfg); got != p.cfg.LandsWanted {
		t.Errorf("another seat's list: %d, want LandsWanted %d", got, p.cfg.LandsWanted)
	}
}

// TestScryKeepsTheSixthLandWhileTheLibraryHoldsTheTopEnd is the window:
// five sources, a Forest on top. A deck with its seven-drops still in the
// library keeps it; a deck of two-drops, and the switch off, bottom it.
func TestScryKeepsTheSixthLandWhileTheLibraryHoldsTheTopEnd(t *testing.T) {
	top := forestView("top")
	keep := func(p *Policy, in aiseat.Input) bool {
		st := p.newState(in)
		return st.drawValue(p.cfg, &top) > p.cfg.ScryKeep
	}
	p, in := topEndState(t, topEndDeck(8))
	if !keep(p, in) {
		t.Error("seven-drops left: the Forest is bottomed, want it kept")
	}
	p.cfg.LandsWantedReadsLibrary = false
	if keep(p, in) {
		t.Error("switch off: the Forest is kept, want it bottomed as before")
	}
	p, in = topEndState(t, aggroDeck)
	if keep(p, in) {
		t.Error("two-drops only: the Forest is kept, want it bottomed")
	}
}
