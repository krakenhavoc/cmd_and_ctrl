package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_removes_blockers_test.go — #6699 (Config.KillRemovesBlockers): a
// cast that removes an opposing blocker is a piece of the kill search.

func noBlockerRemoval() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.KillRemovesBlockers = false
	return heuristic.NewWithConfig(cfg)
}

// judged-848aa8f2-1122-s2 in small: three 3/3s into a seat at 5 that
// holds two blockers. Shock on the 1/1 leaves one blocker, and two 3/3s
// connect for 6. A Shock at the 2/5 kills nothing, so it opens nothing,
// and neither does a Shock at an indestructible blocker.
func TestRemovingABlockerOpensTheKill(t *testing.T) {
	shock := spell(cardID(1), 0, "Shock", "{R}")
	shock.TypeLine = "Instant"
	shock.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 2}}}
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	bear.ManaCost = "{1}{G}"
	board := append(mountains(3, 40),
		creature(cardID(20), 0, "Ogre", 3, 3),
		creature(cardID(21), 0, "Ogre", 3, 3),
		creature(cardID(22), 0, "Ogre", 3, 3),
		creature(cardID(60), 1, "Wall", 2, 5),
		creature(cardID(61), 1, "Spirit", 1, 1))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(shock, bear)), newSeat(1, withLife(5)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(10, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(2), "Cast Grizzly Bears"),
		castMove(t, 0, cardID(1), "Cast Shock targeting Wall", cardTarget(cardID(60))),
		castMove(t, 0, cardID(1), "Cast Shock targeting Spirit", cardTarget(cardID(61))),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 3 || !strings.Contains(why, "lethal line") {
		t.Fatalf("cast %q (%s), want Shock at the Spirit for the kill", moves[i].Label, why)
	}
	if _, why := decideOn(t, noBlockerRemoval(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("KillRemovesBlockers off still saw the kill: %s", why)
	}

	// An indestructible Spirit survives the Shock: no line.
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.InstanceID == cardID(61) {
			c.Abilities = append(c.Abilities, "indestructible")
		}
	}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("a Shock at an indestructible blocker opens no kill: %s", why)
	}
}
