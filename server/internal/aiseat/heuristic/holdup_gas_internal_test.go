package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// holdup_gas_internal_test.go — #8517 (Config.HoldCounterReadsGas,
// holdup_gas.go): a held counterspell is priced by the bot's own
// library's nonland share, and nothing another seat hides moves it.

// gasDeck is a deck of `lands` Islands and 99 − lands Bears.
func gasDeck(lands int) []aiseat.DeckCard {
	return []aiseat.DeckCard{
		{Name: "Island", Land: true, Count: lands},
		{Name: "Bear", ManaValue: 2, Count: 99 - lands},
	}
}

// gasState is seat libMe's own main phase with a Counterspell in hand and
// a library of 90, against an opponent with four cards in hand.
func gasState(t *testing.T, deck []aiseat.DeckCard) (*Policy, aiseat.Input) {
	t.Helper()
	cs := protocol.CardView{InstanceID: "cs", Name: "Counterspell", Owner: libMe, Controller: libMe,
		TypeLine: "Instant", ManaCost: "{U}{U}", TargetMode: "stack_spell"}
	me := protocol.PlayerView{ID: libMe, Life: 40,
		Library: protocol.ZoneView{Kind: "library", Count: 90},
		Hand:    protocol.ZoneView{Kind: "hand", Count: 1, Cards: []protocol.CardView{cs}},
	}
	opp := protocol.PlayerView{ID: libOpp, Life: 40,
		Library: protocol.ZoneView{Kind: "library", Count: 90},
		Hand:    protocol.ZoneView{Kind: "hand", Count: 4},
	}
	v := protocol.GameView{Seats: []protocol.PlayerView{me, opp}}
	v.Turn.Seq = 9
	v.Turn.Step = "precombat_main"
	v.Turn.ActiveSeat = 0
	cfg := DefaultConfig()
	cfg.HoldCounterReadsGas = true
	p := NewWithConfig(cfg)
	if deck != nil {
		p.SetOwnDeck(uuid.MustParse(libMe), deck)
	}
	return p, aiseat.Input{Seat: uuid.MustParse(libMe), View: v}
}

// counterHold is the value of the Counterspell's hold card.
func counterHold(t *testing.T, p *Policy, in aiseat.Input) float64 {
	t.Helper()
	st := p.newState(in)
	for _, h := range p.holdCards(st, nil, nil) {
		if h.kind == holdCounter && h.card.InstanceID == "cs" {
			return h.value
		}
	}
	t.Fatal("no counterspell hold card")
	return 0
}

func TestCounterHoldIsPricedByTheOwnLibrarysGas(t *testing.T) {
	_, in := gasState(t, nil)
	p0 := NewWithConfig(DefaultConfig())
	plain := counterHold(t, p0, in)
	if plain <= 0 {
		t.Fatalf("plain counter hold %.3f, want a hold", plain)
	}
	// 36 lands in 99 is the base rate: no change.
	p, in := gasState(t, gasDeck(36))
	if got := counterHold(t, p, in); !near(got, plain*(1+holdGasWeight*(63.0/99-(1-drawnLandShare)))) {
		t.Errorf("at the base rate: %.4f, want about %.4f", got, plain)
	}
	rich, in := gasState(t, gasDeck(28))
	poor, in2 := gasState(t, gasDeck(44))
	r, q := counterHold(t, rich, in), counterHold(t, poor, in2)
	if !(r > plain && plain > q) {
		t.Errorf("28 lands %.3f, plain %.3f, 44 lands %.3f: want the gas-rich hold dearer and the land-rich one cheaper", r, plain, q)
	}
	// Held to its bounds.
	all, in := gasState(t, gasDeck(0))
	if got := counterHold(t, all, in); !near(got, plain*holdGasCeil) {
		t.Errorf("no lands: %.4f, want the ceiling %.4f", got, plain*holdGasCeil)
	}
	// Off, the hold keeps its price whatever the deck.
	off, in := gasState(t, gasDeck(28))
	off.cfg.HoldCounterReadsGas = false
	if got := counterHold(t, off, in); !near(got, plain) {
		t.Errorf("switch off: %.4f, want %.4f", got, plain)
	}
	// So does a policy that reads no library.
	nolib, in := gasState(t, gasDeck(28))
	nolib.cfg.DrawsReadOwnLibrary = false
	if got := counterHold(t, nolib, in); !near(got, plain) {
		t.Errorf("no own-library model: %.4f, want %.4f", got, plain)
	}
}

// TestCounterGasReadsNothingOfAnotherSeat: the opponent's library and
// hand, whatever they hold, leave the hold's price as it was (ADR 0247
// §1). Only the public hand count is read, as it was before.
func TestCounterGasReadsNothingOfAnotherSeat(t *testing.T) {
	p, in := gasState(t, gasDeck(30))
	before := counterHold(t, p, in)
	opp := &in.View.Seats[1]
	opp.Library.Cards = libCards(60, "Island", libOpp, "Basic Land — Island")
	opp.Hand.Cards = []protocol.CardView{
		{InstanceID: "o1", Name: "Counterspell", Owner: libOpp, TypeLine: "Instant", ManaCost: "{U}{U}", TargetMode: "stack_spell"},
		{InstanceID: "o2", Name: "Bear", Owner: libOpp, TypeLine: "Creature — Bear"},
		{InstanceID: "o3", Name: "Island", Owner: libOpp, TypeLine: "Basic Land — Island"},
		{InstanceID: "o4", Name: "Island", Owner: libOpp, TypeLine: "Basic Land — Island"},
	}
	if after := counterHold(t, p, in); !near(before, after) {
		t.Errorf("the opponent's hidden cards moved the hold: %.4f → %.4f", before, after)
	}
	// Nor does a decklist told for the opponent's seat.
	q, in := gasState(t, nil)
	q.SetOwnDeck(uuid.MustParse(libOpp), gasDeck(0))
	plain := counterHold(t, NewWithConfig(DefaultConfig()), in)
	if got := counterHold(t, q, in); !near(got, plain) {
		t.Errorf("another seat's decklist moved the hold: %.4f, want %.4f", got, plain)
	}
}
