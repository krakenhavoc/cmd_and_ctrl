package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fog_extras_test.go covers #7169's Config.PriceFogExtras
// (shield_save.go).

func fogsFlat() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceFogExtras = false })
}

// takeTheBait is Take the Bait as the catalog declares it.
func takeTheBait(id string) protocol.CardView {
	c := spell(id, 0, "Take the Bait", "{2}{R}{W}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent", "combat_grant"}, ShieldsController: true}
	return c
}

// baitTable is 154501 (table 15, r12) cut down: mkc-blame-game on `life`
// with no flier, Thrummingbird (11/11) and Atraxa (12/10), both flying,
// attacking it, and Take the Bait in hand with four lands.
func baitTable(t *testing.T, life int, step string, bait protocol.CardView) aiseat.Input {
	t.Helper()
	me := seatID(0).String()
	bird := creature(cardID(1), 1, "Thrummingbird", 11, 11, keywords("flying"))
	bird.AttackingTarget = me
	atraxa := creature(cardID(2), 1, "Atraxa, Praetors' Voice", 12, 10, keywords("flying"))
	atraxa.AttackingTarget = me
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(bait)), newSeat(1, withHandCount(2))},
		withBattlefield(append([]protocol.CardView{bird, atraxa}, manaLands(4, 0, 100)...)...),
		withTurn(12, 1, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, bait.InstanceID, "Cast "+bait.Name))
}

// 154501: the bot passed holding Take the Bait at 16 life against 23
// unblockable damage, and died.
func TestFogWithMoreOnItIsCastAgainstLethal(t *testing.T) {
	in := baitTable(t, 16, "declare_blockers", takeTheBait(cardID(20)))
	if got := chose(t, in, decide(t, fogsFlat(), in)); got != "Pass priority" {
		t.Fatalf("with PriceFogExtras off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Take the Bait" || !strings.Contains(d.Reason, "lethal") {
		t.Errorf("chose %q (%q), want Take the Bait against lethal combat damage", got, d.Reason)
	}
}

// When the damage is not lethal, the bait is held.
func TestFogWithMoreOnItIsHeldWhenTheDamageIsNotLethal(t *testing.T) {
	in := baitTable(t, 40, "declare_blockers", takeTheBait(cardID(20)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("at 40 life chose %q, want to hold Take the Bait", got)
	}
}

// A Fog with a token on it still is cast for its token where the shield
// saves nothing: its own price is kept, not shieldIdle's.
func TestFogWithMoreOnItKeepsItsOwnPriceWhenItSavesNothing(t *testing.T) {
	deliverance := spell(cardID(21), 0, "Druid's Deliverance", "{1}{G}")
	deliverance.TypeLine = "Instant"
	deliverance.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent", "makes_blocker"}, ShieldsController: true}
	in := baitTable(t, 40, "declare_blockers", deliverance)
	want := chose(t, in, decide(t, fogsFlat(), in))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("at 40 life chose %q, want %q as with the switch off", got, want)
	}
}
