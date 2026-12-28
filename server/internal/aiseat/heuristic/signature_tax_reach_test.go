package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// signature_tax_reach_test.go is Config.SignatureTaxPricesOut (#9481): a
// signature counter whose cast prices the next one off the bot's mana is
// a card more spent in the keep rule.

func noSignatureReach() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SignatureTaxPricesOut = false
	return heuristic.NewWithConfig(c)
}

// sigReachTable: the bot's Counterspell is its signature spell in the
// command zone, cast `casts` times before, with `lands` lands. Seat 1
// casts threat; the opponents hold two cards each (the seed 26600108
// shape: near empty-handed).
func sigReachTable(t *testing.T, casts, lands int, threat protocol.CardView) aiseat.Input {
	t.Helper()
	counter := spell(cardID(1), 0, "Counterspell", "{U}{U}")
	counter.IsCommander, counter.IsSignatureSpell = true, true
	item := protocol.StackItemView{
		ID: "item-" + threat.InstanceID, Kind: "spell", Controller: threat.Controller,
		SourceCardID: threat.InstanceID,
	}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, func(s *protocol.PlayerView) {
				s.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{counter}}
				s.CommanderCasts = map[string]int{counter.InstanceID: casts}
			}),
			newSeat(1, withHandCount(2)), newSeat(2, withHandCount(2)), newSeat(3, withHandCount(2)),
		},
		withBattlefield(manaLands(lands, 0, 100)...),
		withStack(threat), withStackItems(item),
		withTurn(9, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castFromCommand(t, counter.InstanceID, "Counter it", cardTarget(threat.InstanceID)))
}

// wellspring stands in for seed 26600108's Ichor Wellspring: a small
// artifact a Counterspell in hand is spent on at this table.
func wellspring() protocol.CardView {
	w := artifact(cardID(30), 1, "Ichor Wellspring")
	w.ManaCost = "{2}"
	return w
}

// Seed 26600108 turn 11: a third cast, for {4}{U}{U}, on six lands. The
// next would cost eight, beyond the six lands and a land drop: it is kept
// off the Wellspring. With the switch off it is cast.
func TestSignatureCounterKeptWhenItPricesTheNextOut(t *testing.T) {
	in := sigReachTable(t, 2, 6, wellspring())
	if got := chose(t, in, decide(t, noSignatureReach(), in)); got != "Counter it" {
		t.Fatalf("with the switch off the heuristic chose %q, want the counter: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the third cast chose %q, want to keep the signature Counterspell", got)
	}
}

// The same third cast on eight lands leaves the next payable: priced as
// a card in hand, and cast.
func TestSignatureCounterCastWhenTheNextStaysPayable(t *testing.T) {
	in := sigReachTable(t, 2, 8, wellspring())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("on eight lands the heuristic chose %q, want the counter", got)
	}
}

// A big threat (a Wurmcoil, standing in for the Sheoldred class) is
// still answered at the tally that prices the next cast out: the bar
// grows to two cards, never more.
func TestSignatureCounterPricedOutStillTakesABigThreat(t *testing.T) {
	wurm := creature(cardID(30), 1, "Wurmcoil Engine", 6, 6, keywords("lifelink", "deathtouch"))
	wurm.ManaCost = "{6}"
	in := sigReachTable(t, 2, 6, wurm)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("at a Wurmcoil the heuristic chose %q, want the counter", got)
	}
}

func TestSignatureTaxPricesOutIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().SignatureTaxPricesOut || !heuristic.DefaultConfig().SignatureTaxPricesOut {
		t.Error("SignatureTaxPricesOut: want on in DefaultConfig and off in BaselineConfig")
	}
}
