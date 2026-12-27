package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_paid_proxy_test.go is Config.CounterProxyByManaPaid (#8613):
// a counterspell cast for an alternative cost keeps the mana-value proxy
// of the mana it pays.

func withoutCounterProxyByManaPaid() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterProxyByManaPaid = false
	return heuristic.NewWithConfig(c)
}

// forcePitchTable is bot206's seed 206101 turn 19: seat 2's Lightning
// Strike at the bot's Welcoming Vampire, the bot holding Force of
// Negation, An Offer You Can't Refuse and Windfall with one Island up.
func forcePitchTable(t *testing.T) aiseat.Input {
	t.Helper()
	vamp := creature(cardID(10), 0, "Welcoming Vampire", 2, 3, keywords("flying"))
	vamp.ManaCost = "{2}{W}"
	strike := spell(cardID(30), 2, "Lightning Strike", "{1}{R}")
	strike.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	force := spell(cardID(2), 0, "Force of Negation", "{1}{U}{U}")
	force.TargetMode = "stack_spell"
	force.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	force.AlternativeCosts = []protocol.AlternativeCostView{{Key: "pitch", TargetMode: "stack_spell"}}
	offer := paying(spell(cardID(3), 0, "An Offer You Can't Refuse", "{U}"), protocol.TargetReturnView{Treasures: 2})
	offer.TargetMode = "stack_spell"
	windfall := spell(cardID(4), 0, "Windfall", "{2}{U}")
	windfall.TypeLine = "Sorcery"
	item := protocol.StackItemView{
		ID: "item-strike", Kind: "spell", Controller: strike.Controller, SourceCardID: strike.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: vamp.InstanceID}},
	}
	me := newSeat(0, withHand(force, offer, windfall))
	me.Life = 30
	v := newView(
		[]protocol.PlayerView{me, newSeat(1, withHandCount(9)), newSeat(2, withHandCount(5)), newSeat(3, withHandCount(7))},
		withBattlefield(append([]protocol.CardView{vamp}, manaLands(1, 0, 100)...)...),
		withStack(strike), withStackItems(item), withTurn(19, 1, "end"),
	)
	pitch := func(label, id string) legal.Move {
		return legal.Move{
			Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: label, Source: uuid.MustParse(force.InstanceID),
			Params: mustJSON(t, map[string]any{
				"instance_id": force.InstanceID, "from_zone": "hand", "alternative_cost": "pitch",
				"alt_cost_ids": []string{id}, "targets": []map[string]string{cardTarget(strike.InstanceID)},
			}),
		}
	}
	return input(0, v, passMove(0),
		pitch("Force (exiling the Offer)", offer.InstanceID),
		pitch("Force (exiling Windfall)", windfall.InstanceID),
		castMove(t, 0, offer.InstanceID, "Offer it", cardTarget(strike.InstanceID)))
}

// The Offer cast alone beats spending two counters on one spell: the
// pitched Force keeps no proxy for the {1}{U}{U} it doesn't pay.
func TestOneCounterBeatsTwoForOneSpell(t *testing.T) {
	in := forcePitchTable(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Offer it" {
		t.Errorf("the heuristic chose %q, want the Offer cast alone", got)
	}
	if got := chose(t, in, decide(t, withoutCounterProxyByManaPaid(), in)); got != "Force (exiling the Offer)" {
		t.Errorf("with CounterProxyByManaPaid off the heuristic chose %q; the test no longer shows #8613", got)
	}
}

// A counter cast for its printed cost keeps its proxy: Force of Negation
// hard-cast is priced as before.
func TestCounterCastForItsCostKeepsItsProxy(t *testing.T) {
	in := forcePitchTable(t)
	force := in.View.Seats[0].Hand.Cards[0]
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, manaLands(2, 0, 110)...)
	in.Moves = append(in.Moves, castMove(t, 0, force.InstanceID, "Force it", cardTarget(cardID(30))))
	on, off := rankValue(t, heuristic.New(), in, "Force it"), rankValue(t, withoutCounterProxyByManaPaid(), in, "Force it")
	if on != off {
		t.Errorf("the hard-cast Force priced %.2f with the switch on and %.2f off, want no change", on, off)
	}
	pitchOn, pitchOff := rankValue(t, heuristic.New(), in, "Force (exiling Windfall)"), rankValue(t, withoutCounterProxyByManaPaid(), in, "Force (exiling Windfall)")
	if d := pitchOff - pitchOn; d < 1.79 || d > 1.81 {
		t.Errorf("the pitch priced %.2f on and %.2f off, want it 1.80 (three mana's proxy) lower on", pitchOn, pitchOff)
	}
}

// A pitch that is the only counter on offer keeps its proxy, as
// judged-b1ff2c1d-1510-s3's Force at a Damnation does.
func TestLonePitchKeepsItsProxy(t *testing.T) {
	in := forcePitchTable(t)
	in.Moves = in.Moves[:3]
	on, off := rankValue(t, heuristic.New(), in, "Force (exiling Windfall)"), rankValue(t, withoutCounterProxyByManaPaid(), in, "Force (exiling Windfall)")
	if on != off {
		t.Errorf("the lone pitch priced %.2f with the switch on and %.2f off, want no change", on, off)
	}
}
