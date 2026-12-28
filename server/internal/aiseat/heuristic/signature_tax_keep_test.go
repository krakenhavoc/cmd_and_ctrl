package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// signature_tax_keep_test.go is Config.SignatureKeepsItsTax: a signature
// counter's keep bar counts each {2} of its tax as one more card spent.

func noSignatureTaxKeep() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SignatureKeepsItsTax = false
	return heuristic.NewWithConfig(c)
}

// sigCounterTable is threatTable with the bot's Counterspell as its
// signature spell in the command zone, cast `casts` times before, and
// mana enough for its tax. Seat 1 casts a Wind Drake, which a Counterspell
// in hand is spent on (TestPitchCounterNeedsABiggerThreat).
func sigCounterTable(t *testing.T, casts int) aiseat.Input {
	t.Helper()
	drake := creature(cardID(30), 1, "Wind Drake", 2, 2, keywords("flying"))
	drake.ManaCost = "{2}{U}"
	counter := spell(cardID(1), 0, "Counterspell", "{U}{U}")
	counter.IsCommander, counter.IsSignatureSpell = true, true
	item := protocol.StackItemView{
		ID: "item-" + drake.InstanceID, Kind: "spell", Controller: drake.Controller,
		SourceCardID: drake.InstanceID,
	}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, func(s *protocol.PlayerView) {
				s.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{counter}}
				s.CommanderCasts = map[string]int{counter.InstanceID: casts}
			}),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(2+2*casts, 0, 100)...),
		withStack(drake), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castFromCommand(t, counter.InstanceID, "Counter it", cardTarget(drake.InstanceID)))
}

// The first cast is priced as a Counterspell in hand: the Drake is
// countered either way.
func TestSignatureCounterFirstCastIsAsInHand(t *testing.T) {
	in := sigCounterTable(t, 0)
	for name, p := range map[string]*heuristic.Policy{"on": heuristic.New(), "off": noSignatureTaxKeep()} {
		if got := chose(t, in, decide(t, p, in)); got != "Counter it" {
			t.Errorf("switch %s: the first cast chose %q, want the counter", name, got)
		}
	}
}

// Seed 26600108 turn 11: a third cast, for {4}{U}{U}, is kept off a
// spell a first cast is spent on. With the switch off it is cast.
func TestSignatureCounterKeepsItsTax(t *testing.T) {
	in := sigCounterTable(t, 2)
	if got := chose(t, in, decide(t, noSignatureTaxKeep(), in)); got != "Counter it" {
		t.Fatalf("with the switch off the heuristic chose %q, want the counter: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the third cast chose %q, want to keep the signature Counterspell", got)
	}
}

// A threat worth the bar at its tax is still countered: a Wurmcoil.
func TestSignatureCounterAtItsTaxStillTakesABigThreat(t *testing.T) {
	in := sigCounterTable(t, 2)
	wurm := creature(cardID(30), 1, "Wurmcoil Engine", 6, 6, keywords("lifelink", "deathtouch"))
	wurm.ManaCost = "{6}"
	in.View.Stack.Cards[0] = wurm
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("at a Wurmcoil the heuristic chose %q, want the counter", got)
	}
}

func TestBaselineDoesNotKeepTheSignatureTax(t *testing.T) {
	if heuristic.BaselineConfig().SignatureKeepsItsTax {
		t.Error("BaselineConfig keeps the signature tax; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().SignatureKeepsItsTax {
		t.Error("DefaultConfig does not keep the signature tax")
	}
}
