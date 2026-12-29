package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// gang_without_survivor_test.go pins Config.GangWithoutSurvivor: the
// swing's model of the defender sees a gang in which every blocker dies
// to the attacker alone. Seed 14310102, turn 5 (data143): The Master of
// Keys (4/4, flying) was declared at a seat with four untapped 2/2
// Squirrels, and Aminatou, Veil Piercer (2/4, the bot's commander)
// joined it as "a swing of 2 at a seat with fewer blockers, 6 through".
// Three Squirrels blocked Aminatou; it killed one and died.
func gangWithoutSurvivorBoard(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	keys := creature(cardID(1), 0, "The Master of Keys", 4, 4, tapped())
	keys.Abilities = []string{"flying"}
	keys.AttackingTarget = seatID(1).String()
	aminatou := creature(cardID(2), 0, "Aminatou, Veil Piercer", 2, 4)
	aminatou.IsCommander = true
	cards := []protocol.CardView{keys, aminatou}
	for i := 0; i < 4; i++ {
		cards = append(cards, creature(cardID(900+i), 1, "Squirrel", 2, 2, func(c *protocol.CardView) { c.IsToken = true }))
	}
	cards = append(cards,
		creature(cardID(910), 2, "Ayara, First of Locthwain", 2, 3),
		creature(cardID(911), 2, "Zulaport Cutthroat", 1, 1),
		creature(cardID(920), 3, "Steelburr Champion", 3, 3))
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[0].Life, seats[1].Life, seats[2].Life, seats[3].Life = 31, 29, 40, 37
	v := newView(seats, withBattlefield(cards...), withTurn(5, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(2), 1),
		attackMove(t, 0, cardID(2), 2),
		attackMove(t, 0, cardID(2), 3),
	}
}

func TestACommanderStaysOutOfAGangOfTokens(t *testing.T) {
	v, moves := gangWithoutSurvivorBoard(t)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Seat1") {
		t.Fatalf("decided %q (%s); want Aminatou kept out of the four Squirrels", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.GangWithoutSurvivor = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat1") || !strings.Contains(off.Reason, "swing of") {
		t.Fatalf("knob off: decided %q (%s); want the old swing into the Squirrels", got, off.Reason)
	}
}

// With one Squirrel the gang isn't there, and the swing goes as before.
func TestASwingStillGoesPastOneToken(t *testing.T) {
	v, moves := gangWithoutSurvivorBoard(t)
	var kept []protocol.CardView
	squirrels := 0
	for _, c := range v.Battlefield.Cards {
		if c.Name == "Squirrel" {
			if squirrels++; squirrels > 1 {
				continue
			}
		}
		kept = append(kept, c)
	}
	v.Battlefield.Cards = kept
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, nil))
	off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.GangWithoutSurvivor = false }))
	if on != off {
		t.Fatalf("one Squirrel: decided %q with the knob and %q without; want the same", on, off)
	}
}
