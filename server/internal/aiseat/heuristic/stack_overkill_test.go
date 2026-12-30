package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_overkill_test.go is data180's finding: the ping and activation
// kills (pinger.go, activation_kill.go) counted what the next activation
// adds but not what the bot's own copies already on the stack take.
// Seed 18010202: a Walking Ballista cast for 11 put all eleven pings on
// the stack at a seat on 4, and seven were countered on resolution,
// with the last opponent on 33. Seed 18010209: Ishkanah drained a seat
// on 7 twice with seven Spiders, and the second {6}{B} fizzled.

// pingsOnStack is n copies of b's ping row on the stack at seat.
func pingsOnStack(b protocol.CardView, seat, n int) []protocol.StackItemView {
	var items []protocol.StackItemView
	for range n {
		items = append(items, protocol.StackItemView{
			ID: cardID(90 + len(items)), Kind: "activated", Controller: seatID(0).String(),
			SourceCardID: b.InstanceID, Label: b.ActivatedAbilities[0].Label,
			Targets: []protocol.TargetRefView{{Kind: "player", ID: seatID(seat).String()}},
		})
	}
	return items
}

func TestBallistaStopsPingingASeatItsStackAlreadyKills(t *testing.T) {
	// Seven counters left, four pings on the stack at seat 2 on 4, seat 1
	// on 33: the stack kills seat 2, and seven pings don't reach seat 1.
	b := ballista(cardID(1), 7)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(33)), newSeat(2, withLife(4))},
		withBattlefield(append(swamps(3, 40), b)...), withTurn(15, 0, "precombat_main"),
		withStackItems(pingsOnStack(b, 2, 4)...))
	moves := []legal.Move{passMove(0),
		pingMove(t, cardID(1), 1, 1, "Walking Ballista: ping heuristic1"),
		pingMove(t, cardID(1), 1, 2, "Walking Ballista: ping heuristic2"),
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 2 || strings.Contains(why, "kill") {
		t.Fatalf("four pings on the stack at a seat on 4: chose %q (%s); the fifth is wasted", moves[i].Label, why)
	}
	// Three on the stack at the seat on 4: one more is the kill.
	v.StackItems = pingsOnStack(b, 2, 3)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 || !strings.Contains(why, "ping kill") {
		t.Fatalf("three pings on the stack at a seat on 4: chose %q (%s); want the fourth", moves[i].Label, why)
	}
}

func TestIshkanahDoesNotDrainASeatItsStackAlreadyKills(t *testing.T) {
	// Seven Spiders drain 7 (Ishkanah and six tokens), one drain is on
	// the stack at seat 1 on 7, and seven Swamps pay a second.
	in := ishkanahTwice(t, 7, 6, 7, 1)
	if d := decide(t, heuristic.New(), in); strings.Contains(d.Reason, "activation kill") {
		t.Fatalf("a 7-point drain on the stack at a seat on 7: chose %q (%s); the second is wasted", chose(t, in, d), d.Reason)
	}
	// Off the stack, the same drain is still the kill.
	in = ishkanahTwice(t, 7, 6, 7, 0)
	if d := decide(t, heuristic.New(), in); !strings.Contains(d.Reason, "activation kill") {
		t.Fatalf("no drain on the stack: chose %q (%s); want the drain", chose(t, in, d), d.Reason)
	}
}

// Seed 18010009: Yawgmoth's "-1/-1 counter on up to one target creature"
// three times at a Carrion Grub the first one killed. With a counter
// already on the stack at the 1/1 Pest, the next goes elsewhere.
func TestLastingShrinkSkipsAPickItsStackAlreadyKills(t *testing.T) {
	in := scarTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != shrinkSmall {
		t.Fatalf("nothing on the stack: chose %q, want %q", got, shrinkSmall)
	}
	engine := in.View.Battlefield.Cards[0]
	in.View.StackItems = []protocol.StackItemView{{
		ID: cardID(90), Kind: "activated", Controller: seatID(0).String(),
		SourceCardID: engine.InstanceID, Label: engine.ActivatedAbilities[0].Label,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(21)}},
	}}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == shrinkSmall {
		t.Fatalf("a counter on the stack at the 1/1: chose %q again; it is already dead", got)
	}
}

// Seed 18010209: three Shapeshifter tokens (changeling) beside Ishkanah
// and three Spiders. The drain counted 4, the engine took 7, and the bot
// drained the seat on 7 twice.
func TestIshkanahCountsChangelingsAsSpiders(t *testing.T) {
	in := ishkanahTwice(t, 7, 3, 7, 0)
	for i := range 3 {
		sh := creature(cardID(60+i), 0, "Shapeshifter", 2, 2)
		sh.TypeLine = "Token Creature — Shapeshifter"
		sh.Abilities = []string{"changeling"}
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, sh)
	}
	in.View.Battlefield.Count = len(in.View.Battlefield.Cards)
	d := decide(t, heuristic.New(), in)
	if !strings.Contains(d.Reason, "activation kill") || !strings.Contains(d.Reason, "'s 7 for") {
		t.Fatalf("Ishkanah, three Spiders and three changelings at a seat on 7: chose %q (%s); want a 7-point drain", chose(t, in, d), d.Reason)
	}
}
