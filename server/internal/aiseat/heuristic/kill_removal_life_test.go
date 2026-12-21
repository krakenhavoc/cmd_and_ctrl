package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_removal_life_test.go — #7059, #7062 (Config.KillCountsRemovalLife):
// a blocker's removal that gives its controller life equal to its power
// (Swords to Plowshares) raises what the kill search's line must deal.

func noRemovalLife() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.KillCountsRemovalLife = false
	return heuristic.NewWithConfig(cfg)
}

func exileReturning(id, name string, r protocol.TargetReturnView) protocol.CardView {
	c := spell(id, 0, name, "{W}")
	c.TypeLine = "Instant"
	c.Purpose = targetEntries(protocol.TargetPurposeView{Slot: 0, Exiles: true, Returns: &r})
	return c
}

// P4 82415 `0b5958b8-1991`, turn 39, in small: Olivia (7) and Zulaport
// Cutthroat (5) into a seat on 10 whose only untapped blocker is Omnath,
// Locus of Rage (5/5). Swords on Omnath gives the seat 5 (15 against 12):
// no kill. Path to Exile on Omnath gives no life: 12 into 10 kills.
func TestSwordsLifeLeavesTheKillShort(t *testing.T) {
	removal := func(r protocol.TargetReturnView, name string) (protocol.GameView, []legal.Move) {
		sw := exileReturning(cardID(1), name, r)
		board := append([]protocol.CardView{plains(cardID(40)), plains(cardID(41))},
			creature(cardID(20), 0, "Olivia", 7, 4),
			creature(cardID(21), 0, "Zulaport Cutthroat", 5, 2),
			creature(cardID(60), 1, "Omnath, Locus of Rage", 5, 5))
		v := newView([]protocol.PlayerView{newSeat(0, withHand(sw)), newSeat(1, withLife(10)), newSeat(2, withLife(30))},
			withBattlefield(board...), withTurn(39, 0, "precombat_main"))
		return v, []legal.Move{passMove(0),
			castMove(t, 0, cardID(1), "Cast "+name+" targeting Omnath, Locus of Rage", cardTarget(cardID(60))),
		}
	}
	v, moves := removal(protocol.TargetReturnView{LifeEqualToPower: true}, "Swords to Plowshares")
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("Swords on the 5-power blocker of a seat on 10 read as lethal against 12: %s", why)
	}
	if _, why := decideOn(t, noRemovalLife(), v, moves...); !strings.Contains(why, "lethal line") {
		t.Errorf("KillCountsRemovalLife off should still see the (wrong) Swords line: %s", why)
	}
	v, moves = removal(protocol.TargetReturnView{Lands: 1}, "Path to Exile")
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 || !strings.Contains(why, "lethal line") {
		t.Errorf("Path on the only blocker is the kill: %q (%s)", moves[i].Label, why)
	}
}

// 56002 A turn 23, in small (#7059): an exactly lethal swing behind one
// 2-power blocker. Swords on it is 0 to spare minus 2; Path is the kill.
func TestSwordsOnTheOnlyBlockerOfAnExactKill(t *testing.T) {
	for _, tc := range []struct {
		name string
		r    protocol.TargetReturnView
		kill bool
	}{
		{"Swords to Plowshares", protocol.TargetReturnView{LifeEqualToPower: true}, false},
		{"Path to Exile", protocol.TargetReturnView{Lands: 1}, true},
	} {
		sw := exileReturning(cardID(1), tc.name, tc.r)
		board := append([]protocol.CardView{plains(cardID(40)), plains(cardID(41))},
			creature(cardID(20), 0, "Ogre", 3, 3),
			creature(cardID(21), 0, "Ogre", 3, 3),
			creature(cardID(22), 0, "Bear", 2, 2),
			creature(cardID(60), 1, "Charming Scoundrel", 2, 2))
		v := newView([]protocol.PlayerView{newSeat(0, withHand(sw)), newSeat(1, withLife(8)), newSeat(2, withLife(30))},
			withBattlefield(board...), withTurn(23, 0, "precombat_main"))
		moves := []legal.Move{passMove(0),
			castMove(t, 0, cardID(1), "Cast "+tc.name+" targeting Charming Scoundrel", cardTarget(cardID(60))),
		}
		_, why := decideOn(t, heuristic.New(), v, moves...)
		if got := strings.Contains(why, "lethal line"); got != tc.kill {
			t.Errorf("%s: lethal line %v, want %v (%s)", tc.name, got, tc.kill, why)
		}
		if _, why := decideOn(t, noRemovalLife(), v, moves...); !strings.Contains(why, "lethal line") {
			t.Errorf("%s with KillCountsRemovalLife off: no lethal line (%s)", tc.name, why)
		}
	}
}
