package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// develop_after_kill_test.go — #6724: with a swing on board that kills a
// seat, a cast that adds nothing to it (A 5022 sw: Dryad, Oracle and
// Circuitous Route after Craterhoof) waits for the second main phase.

func developFirst() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.DevelopAfterKill = false
	return heuristic.NewWithConfig(cfg)
}

func devCreature(id, name, cost string, power, tough int, opts ...cardOpt) protocol.CardView {
	c := creature(id, 0, name, power, tough, opts...)
	c.ManaCost = cost
	return c
}

// developBoard is three ready attackers (6 power) facing a seat at 5
// with no creatures, and a seat at 30 behind a big blocker.
func developBoard(hand ...protocol.CardView) protocol.GameView {
	board := append(mountains(5, 40),
		creature(cardID(20), 0, "Grizzly Bears", 2, 2),
		creature(cardID(21), 0, "Mulldrifter", 2, 2, keywords("flying")),
		creature(cardID(22), 0, "Runeclaw Bear", 2, 2),
		creature(cardID(60), 2, "Terastodon", 9, 9))
	return newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withLife(5)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
}

func TestSwingBeforeTheDryad(t *testing.T) {
	v := developBoard(devCreature(cardID(1), "Dryad of the Ilysian Grove", "{2}{R}", 2, 4))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Dryad of the Ilysian Grove")}
	if i, why := decideOn(t, developFirst(), v, moves...); i != 1 {
		t.Fatalf("the scorer does not cast the Dryad here (%s); nothing to keep for later", why)
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 0 || !strings.Contains(why, "second main phase") {
		t.Fatalf("chose %q (%s), want the swing first", moves[i].Label, why)
	}

	// The land drop still goes first.
	v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, land(cardID(2), 0))
	v.Seats[0].Hand.Count = len(v.Seats[0].Hand.Cards)
	moves = append(moves, landMove(t, 0, cardID(2)))
	if i, why := decideOn(t, heuristic.New(), v, moves...); moves[i].Kind == legal.KindCast {
		t.Errorf("chose %q (%s), want the land or the swing", moves[i].Label, why)
	}

	// After the swing (the second main phase), the Dryad is cast.
	v = developBoard(devCreature(cardID(1), "Dryad of the Ilysian Grove", "{2}{R}", 2, 4))
	v.Turn.Step = "postcombat_main"
	moves = moves[:2]
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %q (%s) after combat, want the Dryad", moves[i].Label, why)
	}

	// With a blocker that holds the swing below 5 there is no kill to
	// wait for: the Dryad is cast.
	v = developBoard(devCreature(cardID(1), "Dryad of the Ilysian Grove", "{2}{R}", 2, 4))
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(64), 1, "Wall of Omens", 0, 4))
	v.Battlefield.Count = len(v.Battlefield.Cards)
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "second main phase") {
		t.Errorf("the Wall holds the swing below 5; nothing to wait for: %s", why)
	}
}

// A hasty creature adds its power to the swing: it is a piece of the
// kill and is cast now.
func TestHastyCreatureIsNotDeferred(t *testing.T) {
	v := developBoard(devCreature(cardID(1), "Goblin Guide", "{2}{R}", 2, 2, keywords("haste")))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Goblin Guide")}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "second main phase") {
		t.Errorf("a hasty attacker kept for later: %s", why)
	}
}

// A cast that picks an opposing permanent is no development: it is left
// to the scorer and the kill search.
func TestRemovalIsNotDeferred(t *testing.T) {
	bolt := spell(cardID(1), 0, "Murder", "{1}{R}{R}")
	v := developBoard(bolt)
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Murder targeting Terastodon",
		map[string]string{"kind": "permanent", "id": cardID(60)})}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "second main phase") {
		t.Errorf("a removal pick kept for later: %s", why)
	}
}
