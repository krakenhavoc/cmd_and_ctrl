package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_free_kill_test.go pins #6569: a two-turn race that does not
// kill now never sends an attacker into a block that kills it for free
// (Config.RaceRefusesFreeKills).

// sphinxBoard is the strength position's board, cut down: both seats on
// 23, my 4/4 Zombie the only creature able to attack, five 6/6 Beasts
// that came in this turn, and their untapped 4/6 Sphinx. The Beasts are
// lethal next turn whatever the Zombie does, so the race qualified on
// "0 now + 24 next turn" and sent the Zombie into the Sphinx.
func sphinxBoard(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{creature(cardID(1), 0, "Zombie", 4, 4)}
	for i := 0; i < 5; i++ {
		cards = append(cards, creature(cardID(10+i), 0, "Beast", 6, 6, sick()))
	}
	cards = append(cards, creature(cardID(900), 1, "Consecrated Sphinx", 4, 6, keywords("flying")))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(23)), newSeat(1, withLife(23))},
		withBattlefield(cards...), withTurn(9, 0, "declare_attackers"))
	return v, []legal.Move{attackMove(t, 0, cardID(1), 1), passMove(0)}
}

func TestRaceDoesNotSendAnAttackerIntoAFreeKill(t *testing.T) {
	v, moves := sphinxBoard(t)
	in := input(0, v, moves...)
	if d := decideWith(t, in, nil); !strings.Contains(chose(t, in, d), "Pass") {
		t.Fatalf("decided %q (%s); want to keep the Zombie home", chose(t, in, d), d.Reason)
	}
	off := func(c *heuristic.Config) { c.RaceRefusesFreeKills = false }
	d := decideWith(t, in, off)
	if !strings.Contains(chose(t, in, d), cardID(1)) || !strings.Contains(d.Reason, "two-turn race") {
		t.Fatalf("knob off: decided %q (%s); want the old race into the Sphinx", chose(t, in, d), d.Reason)
	}
}

// TestRaceStillSendsAnAttackerTheBlockerDiesTo is the same board with a
// 4/4 Sphinx: blocking the Zombie now trades, which is not free, so the
// race may still send it.
func TestRaceStillSendsAnAttackerTheBlockerDiesTo(t *testing.T) {
	v, moves := sphinxBoard(t)
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].InstanceID == cardID(900) {
			v.Battlefield.Cards[i].Toughness = 4
		}
	}
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, nil))
	off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.RaceRefusesFreeKills = false }))
	if on != off {
		t.Fatalf("a trade: decided %q with the refusal and %q without; want the same", on, off)
	}
}
