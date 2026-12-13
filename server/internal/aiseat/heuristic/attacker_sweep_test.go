package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attacker_sweep_test.go is #3615's Config.PriceAttackerSweeps:
// Aetherize returns the creatures attacking as it resolves, so it is
// worth something only while they attack.

func aetherize(id string) protocol.CardView {
	c := spell(id, 0, "Aetherize", "{3}{U}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "attacking_creatures", How: "bounce"}, Answers: &[]string{"remove"}}
	return c
}

func noAttackerSweeps() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceAttackerSweeps = false
	return heuristic.NewWithConfig(c)
}

// aetherizeTable: the bot (seat 0) holds Aetherize with four lands up,
// and seat 1 has three 4/4s, attacking the bot when `attacking`.
func aetherizeTable(attack bool, active int, step string) (protocol.GameView, string) {
	id := cardID(1)
	cards := manaLands(4, 0, 100)
	for i := 0; i < 3; i++ {
		var opts []cardOpt
		if attack {
			opts = append(opts, attacking(0))
		}
		cards = append(cards, creature(cardID(10+i), 1, "Ogre", 4, 4, opts...))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(aetherize(id))), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(5, active, step),
	)
	return v, id
}

// In the bot's own main phase nothing attacks, so Aetherize bounces
// nothing and the bot keeps it. Read the old way, it is a wipe of seat
// 1's board and the bot casts it.
func TestAetherizeWaitsForAnAttack(t *testing.T) {
	v, id := aetherizeTable(false, 0, "precombat_main")
	in := input(0, v, passMove(0), castMove(t, 0, id, "Cast Aetherize"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q in its own main phase, want to keep Aetherize", got)
	}
	if got := chose(t, in, decide(t, noAttackerSweeps(), in)); got == "Pass priority" {
		t.Errorf("with PriceAttackerSweeps off the heuristic passed; the test no longer shows the difference")
	}
}

// Three Ogres attacking the bot: Aetherize returns all three.
func TestAetherizeAnswersTheAttack(t *testing.T) {
	v, id := aetherizeTable(true, 1, "declare_attackers")
	in := input(0, v, passMove(0), castMove(t, 0, id, "Cast Aetherize"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Aetherize" {
		t.Errorf("the heuristic chose %q with three Ogres attacking it, want Aetherize", got)
	}
}
