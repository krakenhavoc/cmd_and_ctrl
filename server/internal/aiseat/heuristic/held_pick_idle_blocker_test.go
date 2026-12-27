package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_pick_idle_blocker_test.go is #8935's Config.BestPickIdleBlocker (held_pick.go).

func noBestPickIdleBlocker() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.BestPickIdleBlocker = false
	return heuristic.NewWithConfig(c)
}

// blockedAttackTable is the bot's own declare blockers step: its attacker
// (power/toughness given) attacks seat 1 and is blocked by n 2/2 Warrior tokens.
// The bot holds a Mortify-like instant, offered at the first Warrior and
// at seat 1's 2/2 Bear at home, the card's best pick: worth more than the
// Warrior by HeldPickMargin, but less than InCombatPickRatio times it,
// as Lamentation (+5.82) was against the Warrior (+3.30).
func blockedAttackTable(t *testing.T, power, toughness, n int, keywords ...string) (aiseat.Input, string) {
	t.Helper()
	atk := creature(cardID(5), 0, "Meren", power, toughness)
	atk.Abilities = append(atk.Abilities, keywords...)
	atk.AttackingTarget = seatID(1).String()
	atk.AttackingTargetKind = "player"
	bear := creature(cardID(1), 1, "Bear", 2, 2, func(c *protocol.CardView) {
		c.ManaCost = "{1}{G}"
	})
	cards := []protocol.CardView{atk, bear}
	for i := 0; i < n; i++ {
		w := creature(cardID(10+i), 1, "Warrior", 2, 2)
		w.IsToken = true
		w.BlockingTarget = atk.InstanceID
		cards = append(cards, w)
	}
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append(cards, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "declare_blockers"),
	)
	v.Turn.PriorityHolder = 0
	const label = "Mortify a Warrior"
	return input(0, v, passMove(0),
		castMove(t, 0, mine, label, cardTarget(cardID(10))),
		castMove(t, 0, mine, "Mortify the Bear", cardTarget(bear.InstanceID))), label
}

// Seed 11000200, round 7: Meren (3/4) blocked by three 2/2 Warriors. With
// one gone the other two still deal it 4, so removing it saves nothing,
// and the card goes at its best pick, the Bear.
func TestRemovalAtAnIdleBlockerGoesAtTheBestPick8935(t *testing.T) {
	in, label := blockedAttackTable(t, 3, 4, 3)
	if got := chose(t, in, decide(t, noBestPickIdleBlocker(), in)); got != label {
		t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Mortify the Bear" || !strings.Contains(d.Reason, "best pick") {
		t.Errorf("chose %q (%q), want the Bear at the card's best pick", got, d.Reason)
	}
}

// Removing one of two Warriors leaves 2 damage on Meren's 4 toughness:
// the removal saves the attacker, so the ratio stays and the Warrior is
// answered. So it is when it is the only blocker of an attacker it would
// kill.
func TestRemovalAtABlockerThatSavesTheAttackerIsKept8935(t *testing.T) {
	for _, tc := range []struct {
		name     string
		p, t, n  int
		keywords []string
	}{
		{"two Warriors on a 3/4", 3, 4, 2, nil},
		{"one Warrior on a 2/2", 2, 2, 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := blockedAttackTable(t, tc.p, tc.t, tc.n, tc.keywords...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
				t.Errorf("chose %q, want %q", got, label)
			}
		})
	}
}

func TestBestPickIdleBlockerDefaults8935(t *testing.T) {
	if heuristic.BaselineConfig().BestPickIdleBlocker {
		t.Error("BaselineConfig has BestPickIdleBlocker on")
	}
	if !heuristic.DefaultConfig().BestPickIdleBlocker {
		t.Error("DefaultConfig has BestPickIdleBlocker off")
	}
}
