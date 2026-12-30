package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// retaliationTurn is the bot's declare-attackers window on turn with a
// single 2/2 and three opponents with five cards in hand each (Threat 4.0
// apiece), seat 1 at life1 so that its threat leads, and opts for the log.
func retaliationTurn(t *testing.T, turn, life1 int, opts ...viewOpt) (protocol.GameView, []legal.Move) {
	t.Helper()
	seats := []protocol.PlayerView{newSeat(0)}
	for i := 1; i <= 3; i++ {
		life := 40
		if i == 1 {
			life = life1
		}
		seats = append(seats, newSeat(i, withLife(life), withHandCount(5)))
	}
	v := newView(seats, append([]viewOpt{
		withBattlefield(creature(cardID(10), 0, "Bear", 2, 2)),
		withTurn(turn, 0, "declare_attackers"),
	}, opts...)...)
	moves := []legal.Move{passMove(0)}
	for i := 1; i <= 3; i++ {
		moves = append(moves, attackMove(t, 0, cardID(10), i))
	}
	return v, moves
}

// hitBy is a log line: seat attacked the bot (seat 0) on turn.
func hitBy(seat, turn int) protocol.LogEvent {
	zero := 0
	return protocol.LogEvent{Kind: protocol.LogAttack, Turn: turn, Seat: seat, TargetSeat: &zero, CardID: cardID(90 + seat)}
}

func retaliationTarget(t *testing.T, p *heuristic.Policy, turn, life1 int, opts ...viewOpt) string {
	t.Helper()
	v, moves := retaliationTurn(t, turn, life1, opts...)
	in := input(0, v, moves...)
	who := attackedSeat(t, chose(t, in, decide(t, p, in)))
	if who == "" {
		t.Fatalf("turn %d: no attack", turn)
	}
	return who
}

func withRetaliation(r float64) *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.Weights.Retaliation = r })
}

// #9938: seat 3 swung at the bot last turn. Seat 1's threat leads by a
// tenth (36 life, 4.4 against 4.0), well inside the quarter the bonus
// gives, so the bot hits back at seat 3. Off, it goes at seat 1 as before.
func TestRetaliationHitsBackARecentAttacker(t *testing.T) {
	for _, tc := range []struct {
		name string
		r    float64
		want int
	}{{"on", 0.25, 3}, {"off", 0, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			got := retaliationTarget(t, withRetaliation(tc.r), 4, 36, withLog(hitBy(3, 3)))
			if want := newSeat(tc.want).Name; got != want {
				t.Errorf("attacked %s, want %s", got, want)
			}
		})
	}
}

// The default is on.
func TestRetaliationIsOnByDefault(t *testing.T) {
	if got, want := retaliationTarget(t, heuristic.New(), 4, 36, withLog(hitBy(3, 3))), newSeat(3).Name; got != want {
		t.Errorf("attacked %s, want %s", got, want)
	}
	if b := heuristic.BaselineConfig(); b.Retaliate || b.Weights.Retaliation != 0 {
		t.Error("BaselineConfig keeps Retaliation")
	}
	off := withConfig(func(c *heuristic.Config) { c.Retaliate = false })
	if got, want := retaliationTarget(t, off, 4, 36, withLog(hitBy(3, 3))), newSeat(1).Name; got != want {
		t.Errorf("Retaliate off: attacked %s, want %s", got, want)
	}
}

// The threat read still dominates: a leader far enough ahead (20 life,
// 6.0 against 5.0 with the bonus) keeps the focus.
func TestRetaliationDoesNotOverrideAClearThreatLeader(t *testing.T) {
	if got, want := retaliationTarget(t, heuristic.New(), 4, 20, withLog(hitBy(3, 3))), newSeat(1).Name; got != want {
		t.Errorf("attacked %s, want the threat leader %s", got, want)
	}
}

// The bonus fades over the round after the attack: at four live seats an
// attack on turn 3 earns it whole through turn 7, half on turn 9 (4.5
// over 4.4), a quarter on turn 10 (4.25, under it) and nothing after.
func TestRetaliationFadesOverARound(t *testing.T) {
	for _, tc := range []struct {
		turn, want int
	}{{7, 3}, {9, 3}, {10, 1}, {12, 1}} {
		got := retaliationTarget(t, heuristic.New(), tc.turn, 36, withLog(hitBy(3, 3)))
		if want := newSeat(tc.want).Name; got != want {
			t.Errorf("turn %d: attacked %s, want %s", tc.turn, got, want)
		}
	}
}

// The policy remembers the attack after the log's tail has dropped it.
func TestRetaliationRemembersAnAttackOffTheLog(t *testing.T) {
	p := heuristic.New()
	// Seat 3's turn: the bot sees the attack in a window it decides in.
	v, moves := retaliationTurn(t, 3, 36, withLog(hitBy(3, 3)))
	v.Turn.ActiveSeat, v.Turn.PriorityHolder = 3, 0
	in := input(0, v, moves...)
	decide(t, p, in)
	if got, want := retaliationTarget(t, p, 4, 36), newSeat(3).Name; got != want {
		t.Errorf("attacked %s, want %s", got, want)
	}
}

// An attack at another seat earns nothing.
func TestRetaliationIgnoresAttacksElsewhere(t *testing.T) {
	two := 2
	e := hitBy(3, 3)
	e.TargetSeat = &two
	if got, want := retaliationTarget(t, heuristic.New(), 4, 36, withLog(e)), newSeat(1).Name; got != want {
		t.Errorf("attacked %s, want %s", got, want)
	}
}

// In danger the bot plays its out, not a grudge: at Weights.DangerLife or
// less the bonus is not given (judged-806a72d5-2043-s1).
func TestRetaliationIsNotGivenInDanger(t *testing.T) {
	v, moves := retaliationTurn(t, 4, 36, withLog(hitBy(3, 3)))
	v.Seats[0].Life = 10
	in := input(0, v, moves...)
	if got, want := attackedSeat(t, chose(t, in, decide(t, heuristic.New(), in))), newSeat(1).Name; got != want {
		t.Errorf("at 10 life attacked %s, want the threat leader %s", got, want)
	}
}
