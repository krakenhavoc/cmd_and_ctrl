package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_ally_chip_test.go pins Config.StarAllyChipAttacks (#10183,
// star_ally_chip.go).

// starChipInput is Star seed 17230201's round 4 (chair 2), seated as
// seat 0: Y'shtola, Night's Blessed (2/4) can attack any of the four
// others. Its enemies on seats 2 and 3, at 38 and 40, each hold an
// untapped 4/4 that blocks it at a profit; its allies on seats 1 and 4,
// neither racing, have nothing untapped. Today it swings at an ally,
// "undefended … free damage".
func starChipInput(t *testing.T, cfg func(*heuristic.Config)) (string, string) {
	t.Helper()
	seats := starSeats()
	seats[2].Life, seats[3].Life = 38, 40
	board := []protocol.CardView{
		creature(cardID(1), 0, "Y'shtola, Night's Blessed", 2, 4),
		creature(cardID(20), 2, "Enemy Wall", 4, 4),
		creature(cardID(21), 3, "Enemy Wall", 4, 4),
	}
	moves := []legal.Move{passMove(0)}
	for s := 1; s < 5; s++ {
		moves = append(moves, attackMove(t, 0, cardID(1), s))
	}
	v := newView(seats, withBattlefield(board...), withTurn(16, 0, "declare_attackers"))
	in := input(0, v, moves...)
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	if cfg != nil {
		cfg(&c)
	}
	d := decide(t, heuristic.NewWithConfig(c), in)
	return chose(t, in, d), d.Reason
}

func TestStarBotDoesNotChipAnAllyOfConvenience(t *testing.T) {
	on, onWhy := starChipInput(t, nil)
	off, offWhy := starChipInput(t, func(c *heuristic.Config) { c.StarAllyChipAttacks = false })
	t.Logf("on: %s (%s)\noff: %s (%s)", on, onWhy, off, offWhy)
	if strings.Contains(on, "Seat1") || strings.Contains(on, "Seat4") {
		t.Errorf("StarAllyChipAttacks chose %q (%s), want no attack at an ally of convenience", on, onWhy)
	}
	if !strings.Contains(off, "Seat1") && !strings.Contains(off, "Seat4") {
		t.Errorf("switch off chose %q (%s), want the chip at an ally; the test no longer shows the difference", off, offWhy)
	}
}

// A racing ally (one of its own enemies out) is not an ally of
// convenience, and the switch leaves an attack at it alone.
func TestStarBotStillAttacksARacingAllyWithChipAttacksOn(t *testing.T) {
	seats := starSeats()
	seats[3].Eliminated = true // seat 1's enemies are 3 and 4
	got, _ := starAttackInput(t, seats)
	on, _, _ := strings.Cut(got, "|")
	if !strings.Contains(on, "Seat1") {
		t.Errorf("chose %q, want the racing ally on seat 1", on)
	}
}

func TestStarAllyChipAttacksIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().StarAllyChipAttacks || !heuristic.DefaultConfig().StarAllyChipAttacks {
		t.Error("StarAllyChipAttacks: want on in DefaultConfig and off in BaselineConfig")
	}
}
