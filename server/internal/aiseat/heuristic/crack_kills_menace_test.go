package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_kills_menace_test.go pins Config.CrackKillsMenacePairs (#8707):
// seed 22300403, round 9, cut down. I am on 15 with 16 commander damage
// from the last opponent's Satya (5/7 menace) and five untapped
// creatures; the opponent is on 9. Any two of mine double-block Satya,
// and the 2/2, 3/3 and 2/2 beside it can't kill me through the other
// three, so the crack-back can't kill me and there is no "dead anyway"
// swing.
func menaceCrackBoard(home ...protocol.CardView) protocol.GameView {
	cards := append([]protocol.CardView{}, home...)
	cards = append(cards,
		creature(cardID(900), 1, "Satya, Aetherflux Genius", 5, 7, keywords("menace", "haste"), commander()),
		creature(cardID(901), 1, "Overclocked Electromancer", 2, 2),
		creature(cardID(902), 1, "Eldrazi Displacer", 3, 3),
		creature(cardID(903), 1, "Thopter", 2, 2),
		creature(cardID(904), 1, "Drowner of Hope", 5, 5, sick()),
	)
	me := newSeat(0, withLife(15))
	me.CommanderDamage = map[string]int{cardID(900): 16}
	seats := []protocol.PlayerView{me, newSeat(1, withLife(9)), newSeat(2, withEliminated()), newSeat(3, withEliminated())}
	return newView(seats, withBattlefield(cards...), withTurn(18, 0, "declare_attackers"))
}

func menaceHome() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(1), 0, "Boros Reckoner", 9, 9, keywords("double strike")),
		creature(cardID(2), 0, "Triumph of Saint Katherine", 5, 5, keywords("lifelink")),
		creature(cardID(3), 0, "Selfless Squire", 4, 4),
		creature(cardID(4), 0, "Stalking Leonin", 3, 3),
		creature(cardID(5), 0, "Agitator Ant", 2, 2),
	}
}

func menaceCrackInput(t *testing.T, v protocol.GameView) aiseat.Input {
	moves := []legal.Move{passMove(0)}
	for _, c := range v.Battlefield.Cards {
		if c.Controller == v.Seats[0].ID {
			moves = append(moves, attackMove(t, 0, c.InstanceID, 1))
		}
	}
	return input(0, v, moves...)
}

func TestCrackKillsReadMenacePairs(t *testing.T) {
	in := menaceCrackInput(t, menaceCrackBoard(menaceHome()...))
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): two of my five block Satya, the crack-back can't kill me", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CrackKillsMenacePairs = false })
	if !strings.Contains(off.Reason, "only out") {
		t.Fatalf("knob off: decided %q (%s); the unblockable-menace read calls Satya's 21st point lethal", chose(t, in, off), off.Reason)
	}
}

// With one creature home Satya can't be paired: still dead anyway.
func TestCrackKillsMenaceNeedsTwoBlockers(t *testing.T) {
	in := menaceCrackInput(t, menaceCrackBoard(menaceHome()[0]))
	if d := decideWith(t, in, nil); !strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): one blocker can't stop Satya's 21st point: dead anyway", chose(t, in, d), d.Reason)
	}
}

// With two creatures home that pair off Satya, the other three
// attackers connect for 7 at a bot on 6: still dead anyway.
func TestCrackKillsMenacePairStillLosesTheRest(t *testing.T) {
	v := menaceCrackBoard(menaceHome()[0], menaceHome()[1])
	v.Seats[0].Life = 6
	in := menaceCrackInput(t, v)
	if d := decideWith(t, in, nil); !strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): pairing Satya lets 7 through at 6 life: dead anyway", chose(t, in, d), d.Reason)
	}
}
