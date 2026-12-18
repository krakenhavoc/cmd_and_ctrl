package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_release_test.go is #6969's Config.ReleaseBeforeCleanup: in its
// own end step the bot casts a held instant the cleanup would discard.

func holdThroughCleanup() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ReleaseBeforeCleanup = false
	return heuristic.NewWithConfig(c)
}

// bigSpell is a six-drop creature card in hand, worth more to keep than
// a three-mana removal spell.
func bigSpell(id string) protocol.CardView {
	return creature(id, 0, "Big Dragon", 6, 6, func(c *protocol.CardView) {
		c.TypeLine = "Creature — Dragon"
		c.ManaCost = "{4}{R}{R}"
		c.Abilities = []string{"flying"}
	})
}

// cleanupTable is game 37ca7ab7's turn 23: the bot's own end step with
// eight cards in hand, a Mortify-like instant among them, and an
// opposing Ogre. extra is the hand's other seven.
func cleanupTable(t *testing.T, step string, extra []protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	ogre := creature(cardID(1), 1, "Ogre", 3, 3)
	mine := cardID(20)
	hand := append([]protocol.CardView{myMortify(mine)}, extra...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{ogre}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, step),
	)
	v.Turn.PriorityHolder = 0
	const label = "Mortify the Ogre"
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(ogre.InstanceID))), label
}

func sevenBig() []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < 7; i++ {
		out = append(out, bigSpell(cardID(40+i)))
	}
	return out
}

func TestAHeldInstantTheCleanupWouldDiscardIsCast(t *testing.T) {
	in, label := cleanupTable(t, "end", sevenBig())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("the heuristic chose %q, want %q: the cleanup discards it otherwise", got, label)
	}
	if got := chose(t, in, decide(t, holdThroughCleanup(), in)); got == label {
		t.Errorf("with ReleaseBeforeCleanup off the heuristic cast it; the test no longer shows the difference")
	}
}

// At seven cards the cleanup discards nothing: the hold stands.
func TestAHeldInstantIsKeptWithRoomInHand(t *testing.T) {
	in, label := cleanupTable(t, "end", sevenBig()[:6])
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Errorf("the heuristic cast %q with room in hand; it should hold it for an opponent's turn", got)
	}
}

// In its second main phase the end step is still to come: the hold
// stands there, and the release waits for the end step.
func TestAHeldInstantIsKeptBeforeTheEndStep(t *testing.T) {
	in, label := cleanupTable(t, "postcombat_main", sevenBig())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Errorf("the heuristic cast %q in its second main phase; the release is for the end step", got)
	}
}

// With a dead extra land in hand the cleanup discards the land, so the
// removal is still held.
func TestAHeldInstantIsKeptWhenTheDiscardTakesAnotherCard(t *testing.T) {
	extra := sevenBig()[:6]
	extra = append(extra, land(cardID(60), 0))
	in, label := cleanupTable(t, "end", extra)
	// Seven lands on the battlefield: an eighth in hand is dead.
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, manaLands(4, 0, 110)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Errorf("the heuristic cast %q; the cleanup would discard the extra land, not the removal", got)
	}
}
