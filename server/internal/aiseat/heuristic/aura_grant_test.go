package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// aura_grant_test.go pins #7072's Config.CounterPricesAuraGrant: a
// counter at an opponent's Aura spell is priced by what the Aura gives
// its host when the host can then hit the bot.

// battleMasteryInput is 56308 A round 5 in small: seat 1 casts Battle
// Mastery at its 6/4 flier in its own main phase, and the bot (seat 0,
// 20 life) holds Counterspell with two Islands. blocker adds a 2/3
// flier of the bot's that can block the host.
func battleMasteryInput(t *testing.T, blocker bool) (aiseat.Input, string) {
	t.Helper()
	host := creature(cardID(1), 1, "Aurelia", 6, 4, keywords("flying"))
	host.ManaCost = "{2}{R}{R}{W}{W}"
	aura := enchantment(cardID(9), 1, "Battle Mastery", "{2}{W}")
	aura.TypeLine = "Enchantment — Aura"
	aura.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature has double strike."}}
	item := protocol.StackItemView{ID: "bm", Kind: "spell", Controller: seatID(1).String(), SourceCardID: aura.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: host.InstanceID}}}
	counter := spell(cardID(20), 0, "Counterspell", "{U}{U}")
	counter.Purpose = &protocol.PurposeView{Answers: &[]string{"counter"}}
	cards := []protocol.CardView{host}
	if blocker {
		cards = append(cards, creature(cardID(5), 0, "Drake", 2, 3, keywords("flying")))
	}
	islands := manaLands(2, 0, 100)
	for i := range islands {
		islands[i].ManaAbilities[0].Produced = "{U}"
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(counter)), newSeat(1), newSeat(2)},
		withBattlefield(append(cards, islands...)...),
		withStack(aura), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	// Opponents with full hands: a counter is worth keeping for a threat.
	v.Seats[1].Hand.Count, v.Seats[2].Hand.Count = 5, 5
	label := "Cast Counterspell targeting Battle Mastery"
	return input(0, v, passMove(0), castMove(t, 0, counter.InstanceID, label, cardTarget(aura.InstanceID))), label
}

func TestBattleMasteryOnAFlierThatReachesTheBotIsCountered(t *testing.T) {
	in, label := battleMasteryInput(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("the heuristic chose %q, want %q", got, label)
	}
	off := heuristic.DefaultConfig()
	off.CounterPricesAuraGrant = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == label {
		t.Errorf("with CounterPricesAuraGrant off the heuristic still countered; the test no longer shows the difference")
	}
	// A host the bot can block is not its problem: the counter is kept.
	in, _ = battleMasteryInput(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Errorf("with a flier to block the host the heuristic countered; want it kept")
	}
}
