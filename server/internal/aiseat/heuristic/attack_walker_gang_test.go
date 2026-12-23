package heuristic_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_walker_gang_test.go pins Config.AttackWalkerGangs (#7332):
// judged32's judged-7e1bb3a6-962-s1 (seed 610200, round 6) cut down. The
// bot's Elemental token and Smirking Spelljacker sent both at a player
// with untapped blockers, while Elspeth, Storm Slayer sat on 3 loyalty
// behind one Atraxa: Atraxa blocks one of the two, and the other kills
// Elspeth.

const elspethName = "Elspeth, Storm Slayer"

// elspethBoard is the window with the attackers given declared already.
// Seat 1 controls Elspeth on `loyalty` and Atraxa; seats 2 and 3 each
// have a 4/4 untapped.
func elspethBoard(t *testing.T, loyalty int, declared map[string]string) (protocol.GameView, []legal.Move) {
	t.Helper()
	elemental := creature(cardID(1), 0, "Elemental", 3, 3)
	elemental.IsToken = true
	jacker := creature(cardID(2), 0, "Smirking Spelljacker", 3, 3)
	elspeth := walkerCard(cardID(900), 1, elspethName, loyalty)
	elspeth.TypeLine = "Legendary Planeswalker — Elspeth"
	elspeth.ManaCost = "{3}{W}{W}"
	atraxa := creature(cardID(901), 1, "Atraxa, Praetors' Voice", 4, 4, keywords("flying", "vigilance", "deathtouch", "lifelink"))
	atraxa.ManaCost = "{G}{W}{U}{B}"
	cards := []protocol.CardView{elemental, jacker, elspeth, atraxa,
		creature(cardID(902), 2, "Troll", 4, 4), creature(cardID(903), 3, "Ogre", 4, 4)}
	for i := range cards {
		if tgt, ok := declared[cards[i].InstanceID]; ok {
			cards[i].AttackingTarget = tgt
		}
	}
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	v := newView(seats, withBattlefield(cards...), withTurn(24, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0)}
	for _, a := range []string{cardID(1), cardID(2)} {
		if _, done := declared[a]; done {
			continue
		}
		moves = append(moves, attackMove(t, 0, a, 1), attackMove(t, 0, a, 2), attackMove(t, 0, a, 3),
			walkerAttackMove(t, 0, a, cardID(900), elspethName))
	}
	return v, moves
}

func TestTwoAttackersKillAPlaneswalkerPastOneBlocker(t *testing.T) {
	v, moves := elspethBoard(t, 3, nil)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	got := chose(t, in, d)
	if !strings.Contains(got, elspethName) {
		t.Fatalf("first attacker: decided %q (%s); want Elspeth, which two attackers kill past Atraxa", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackWalkerGangs = false })
	if got := chose(t, in, off); strings.Contains(got, elspethName) {
		t.Fatalf("switch off: decided %q (%s); the test wants the old pricing to keep away from Elspeth", got, off.Reason)
	}

	// The second attacker finishes it: the first one's 3 is not read as
	// a dead Elspeth, since Atraxa can still block it.
	var ap struct {
		Attacker string `json:"attacker"`
	}
	if err := json.Unmarshal(in.Moves[d.Index].Params, &ap); err != nil {
		t.Fatal(err)
	}
	first := ap.Attacker
	v2, moves2 := elspethBoard(t, 3, map[string]string{first: cardID(900)})
	in2 := input(0, v2, moves2...)
	d2 := decideWith(t, in2, nil)
	if got := chose(t, in2, d2); !strings.Contains(got, elspethName) {
		t.Fatalf("second attacker: decided %q (%s); want Elspeth", got, d2.Reason)
	}
}

// With a loyalty the two cannot reach past the block, nothing changes.
func TestNoWalkerGangWhenTheUnblockedPowerFallsShort(t *testing.T) {
	v, moves := elspethBoard(t, 4, nil)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, elspethName) {
		t.Fatalf("decided %q (%s); 3 unblocked power does not kill Elspeth on 4", got, d.Reason)
	}
}

func TestAttackWalkerGangsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().AttackWalkerGangs {
		t.Error("DefaultConfig: AttackWalkerGangs off")
	}
	if heuristic.BaselineConfig().AttackWalkerGangs {
		t.Error("BaselineConfig: AttackWalkerGangs on")
	}
}
