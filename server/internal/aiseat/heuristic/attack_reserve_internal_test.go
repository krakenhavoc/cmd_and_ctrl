package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestTheAttackReserveCountsSummoningSickBlockers pins #3615 judged28's
// judged-27c82f68-1139-s0: at 13 life, below ReserveLife, with Olivia,
// Opulent Outlaw untapped and Kamber, the Plunderer and Laurine, the
// Diversion summoning sick, and no untapped flyer at the table. Kamber
// and Laurine block the crack-back, so Olivia is not the reserve and
// attacks. With the switch off she was the only creature offered an
// attack, so she stayed home. The guard: with Kamber and Laurine tapped
// she is the only blocker again, and the reserve keeps her home.
func TestTheAttackReserveCountsSummoningSickBlockers(t *testing.T) {
	in := loadStrengthPosition(t, "judged-27c82f68-1139-s0")
	chose := func(cfg Config) string {
		t.Helper()
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := chose(DefaultConfig()); !strings.HasPrefix(got, "Attack ") {
		t.Errorf("chose %q: Kamber and Laurine hold the reserve, so Olivia attacks", got)
	}
	off := DefaultConfig()
	off.ReserveCountsBlockers = false
	if got := chose(off); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the old pass", got)
	}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name == "Kamber, the Plunderer" || c.Name == "Laurine, the Diversion" {
			c.Tapped = true
		}
	}
	if got := chose(DefaultConfig()); got != "Pass priority" {
		t.Errorf("Kamber and Laurine tapped: chose %q, want Olivia kept home as the reserve", got)
	}
}

// TestTheAttackReserveYieldsWhileNoCrackBackKills pins #7284's
// judged-d2b2ab61-871-s1: at 17 life Shredder, Shadow Master, the bot's
// only creature, faces 10 power on the three boards together (9 on the
// boards, and the Human Adeline makes at the bot as her side attacks,
// #10363), so the bot lives through all of it and half again, and
// Shredder attacks. With the switch off, or on a life total that swing
// would take, the reserve keeps him home.
func TestTheAttackReserveYieldsWhileNoCrackBackKills(t *testing.T) {
	choseAt := func(cfg Config, life int) string {
		t.Helper()
		in := loadStrengthPosition(t, "judged-d2b2ab61-871-s1")
		for i := range in.View.Seats {
			if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
				s.Life = life
			}
		}
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	// 10 power and half again is 15.
	for _, life := range []int{17, 16} {
		if got := choseAt(DefaultConfig(), life); !strings.HasPrefix(got, "Attack ") {
			t.Errorf("at %d life: chose %q, want Shredder to attack", life, got)
		}
	}
	if got := choseAt(DefaultConfig(), 15); got != "Pass priority" {
		t.Errorf("at 15 life: chose %q, want Shredder kept home as the reserve", got)
	}
	off := DefaultConfig()
	off.ReserveYieldsToCrackBack = false
	if got := choseAt(off, 17); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the old pass", got)
	}
	unpriced := DefaultConfig()
	unpriced.AttackKeepsBlockers = false
	if got := choseAt(unpriced, 17); got != "Pass priority" {
		t.Errorf("crack-back unpriced: chose %q, want the reserve to hold", got)
	}
}

// TestTheAttackReserveKeepsTheOnlyBlockerFromAKill pins the other half,
// judged18's judged-61af93ae-1230-s3: at 8 life Kynaios and Tiro, the
// only blocker, face 10 power across the table (tapped creatures untap
// before they swing). The priced crack-back alone would send them at
// Lord Windgrace; the reserve holds, because that swing kills the bot.
func TestTheAttackReserveKeepsTheOnlyBlockerFromAKill(t *testing.T) {
	in := loadStrengthPosition(t, "judged-61af93ae-1230-s3")
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Pass priority" {
		t.Errorf("chose %q, want Kynaios and Tiro kept home", got)
	}
	unreserved := DefaultConfig()
	unreserved.AttackReserve = 0
	// #8135's dogpile death term (crack_focus.go) prices the same kill
	// and keeps them home on its own; without it the reserve is the guard.
	unreserved.CrackBackFocus = false
	if d, err = NewWithConfig(unreserved).Decide(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; !strings.HasPrefix(got, "Attack ") {
		t.Errorf("no reserve: chose %q; the test needs the reserve to be what keeps them home", got)
	}
}
