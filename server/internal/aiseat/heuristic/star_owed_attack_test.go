package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_owed_attack_test.go pins star_owed_attack.go (#10294).

// starOwedInput is Star seed 15411002's turn 5 (seq 1074), seated as
// seat 0: a goaded Ulalek, Fused Atrocity (2/5) owes an attack, and
// the goader (seat 2) is no legal seat. Its allies on seats 1 and 4
// have nothing untapped. Its enemy on seat 3 has an untapped 3/3 that
// blocks it without killing it. Every move is always-legal, with no pass.
func starOwedInput(t *testing.T, seats []protocol.PlayerView, cfg func(*heuristic.Config)) (string, string) {
	t.Helper()
	board := []protocol.CardView{
		creature(cardID(1), 0, "Ulalek, Fused Atrocity", 2, 5),
		creature(cardID(20), 3, "Beast", 3, 3),
	}
	var moves []legal.Move
	for _, s := range []int{1, 3, 4} {
		m := attackMove(t, 0, cardID(1), s)
		m.AlwaysLegal = true
		moves = append(moves, m)
	}
	v := newView(seats, withBattlefield(board...), withTurn(5, 0, "declare_attackers"))
	in := input(0, v, moves...)
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	if cfg != nil {
		cfg(&c)
	}
	d := decide(t, heuristic.NewWithConfig(c), in)
	return chose(t, in, d), d.Reason
}

func TestStarOwedAttackGoesAtAnEnemyNotAnAllyOfConvenience(t *testing.T) {
	got, why := starOwedInput(t, starSeats(), nil)
	if !strings.Contains(got, "Seat3") {
		t.Errorf("chose %q (%s), want the owed attack at the enemy on seat 3", got, why)
	}
	// Without the Star rules the seat the attacker does most against
	// is an ally with nothing untapped: the test still shows the case.
	off, offWhy := starOwedInput(t, starSeats(), func(c *heuristic.Config) { c.StarAllyChipAttacks = false })
	if strings.Contains(off, "Seat3") {
		t.Errorf("StarAllyChipAttacks off chose %q (%s), want an ally; the test no longer shows the difference", off, offWhy)
	}
}

// When the requirement leaves only allies of convenience, the owed
// attack still goes: there is no pass to fall back on.
func TestStarOwedAttackAtAnAllyWhenNoEnemyIsLegal(t *testing.T) {
	board := []protocol.CardView{creature(cardID(1), 0, "Ulalek, Fused Atrocity", 2, 5)}
	m := attackMove(t, 0, cardID(1), 1)
	m.AlwaysLegal = true
	v := newView(starSeats(), withBattlefield(board...), withTurn(5, 0, "declare_attackers"))
	in := input(0, v, m)
	d := decide(t, starPolicy(true), in)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") {
		t.Errorf("chose %q (%s), want the only owed attack", got, d.Reason)
	}
}

// A racing ally (one of its own enemies out) is no ally of convenience:
// the owed attack may go there when it does most there.
func TestStarOwedAttackMayGoAtARacingAlly(t *testing.T) {
	seats := starSeats()
	seats[2].Eliminated = true // seat 4's enemies are 1 and 2
	got, why := starOwedInput(t, seats, nil)
	if strings.Contains(got, "Seat1") {
		t.Errorf("chose %q (%s), want the enemy or the racing ally on seat 4, not the ally of convenience on seat 1", got, why)
	}
}
