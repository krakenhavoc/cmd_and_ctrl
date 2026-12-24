package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_loss_untapped_test.go is Config.OwnLossUntapped (#7749,
// net_removal.go): removal with a declared return at the bot's own
// tapped land charges the land at what it is worth untapped.

func ownLossTapped() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.OwnLossUntapped = false })
}

// beastWithinTable is seed 7930106's round 4 (data61): the end step of
// the seat before the bot's turn, the bot on 38 life with a tapped
// Forest beside three untapped lands and Beast Within in hand. own is
// the bot's permanent the second cast aims at.
func beastWithinTable(t *testing.T, own protocol.CardView) aiseat.Input {
	t.Helper()
	forest := land(cardID(10), 0, tapped())
	forest.Name, forest.TypeLine = "Forest", "Basic Land — Forest"
	bw := beastWithin(cardID(1))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(38), withHand(bw)), newSeat(1, withHandCount(5)), newSeat(2, withHandCount(5))},
		withBattlefield(append([]protocol.CardView{forest, own}, manaLands(3, 0, 100)...)...),
		withTurn(4, 2, "end"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, bw.InstanceID, "Beast Within the tapped Forest", cardTarget(forest.InstanceID)),
		castMove(t, 0, bw.InstanceID, "Beast Within "+own.Name, cardTarget(own.InstanceID)))
}

// The miss: the tapped Forest was charged TappedManaSource, so the cast
// cleared the leftover bar. It untaps next turn and the removal takes it
// for good, so the bot keeps its land and its card.
func TestBeastWithinKeepsTheBotsOwnTappedLand(t *testing.T) {
	rock := protocol.CardView{InstanceID: cardID(11), Name: "Talisman", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{2}", KnownByYou: true}
	in := beastWithinTable(t, rock)
	// #7631's OwnRemovalKeepsNoProxy also keeps Beast Within off the bot's
	// own Forest, for its own reason, so the old play needs both off.
	old := withConfig(func(c *heuristic.Config) { c.OwnLossUntapped, c.OwnRemovalKeepsNoProxy = false, false })
	if got := chose(t, in, decide(t, old, in)); got != "Beast Within the tapped Forest" {
		t.Fatalf("with OwnLossUntapped off it chose %q, want the cast at the tapped Forest that was the miss: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want Beast Within kept", got, d.Reason)
	}
	if heuristic.BaselineConfig().OwnLossUntapped {
		t.Error("BaselineConfig must price the loss as before")
	}
}

// A creature is priced as it was: the switch reads only a mana source,
// so the 3/3 for the bot's own tapped 1/1 keeps the same price.
func TestOwnLossUntappedLeavesCreaturesAlone(t *testing.T) {
	elf := creature(cardID(12), 0, "Llanowar Elves", 1, 1, tapped())
	in := beastWithinTable(t, elf)
	label := "Beast Within " + elf.Name
	if on, off := rankValue(t, heuristic.New(), in, label), rankValue(t, ownLossTapped(), in, label); on != off {
		t.Errorf("Beast Within at the bot's tapped 1/1: %.3f with the switch, %.3f without; want the same", on, off)
	}
}
