package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// TestTheAttackReserveYieldsToACertainWalkerKill pins #7284's
// judged-b48f7045-1194-s2: at 11 life Malcolm, the bot's only creature,
// kills Elspeth on 1 loyalty past a tapped board. The guards change one
// fact each, and the reserve keeps Malcolm home again.
func TestTheAttackReserveYieldsToACertainWalkerKill(t *testing.T) {
	const kill = "Attack Elspeth, Sun's Champion with Malcolm, Keen-Eyed Navigator"
	const position = "judged-b48f7045-1194-s2"
	chose := func(cfg Config, in aiseat.Input) string {
		t.Helper()
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	in := loadStrengthPosition(t, position)
	if got := chose(DefaultConfig(), in); got != kill {
		t.Errorf("chose %q, want %q", got, kill)
	}
	off := DefaultConfig()
	off.ReserveYieldsToWalkerKill = false
	if got := chose(off, in); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the old pass", got)
	}

	for name, change := range map[string]func(in *aiseat.Input){
		"Elspeth survives the hit": func(in *aiseat.Input) {
			for i := range in.View.Battlefield.Cards {
				if c := &in.View.Battlefield.Cards[i]; c.Name == "Elspeth, Sun's Champion" {
					c.Counters["loyalty"] = 3
				}
			}
		},
		"an untapped flyer can block": func(in *aiseat.Input) {
			for i := range in.View.Battlefield.Cards {
				if c := &in.View.Battlefield.Cards[i]; c.Name == "Soldier" {
					c.Tapped = false
					c.Abilities = append(c.Abilities, "flying")
				}
			}
		},
		// heuristic0 swings for 7: 10 life is within half again of that.
		"the crack-back comes close to a kill": func(in *aiseat.Input) {
			for i := range in.View.Seats {
				if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
					s.Life = 10
				}
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			in := loadStrengthPosition(t, position)
			change(&in)
			if got := chose(DefaultConfig(), in); got != "Pass priority" {
				t.Errorf("chose %q, want Malcolm kept home as the reserve", got)
			}
		})
	}
}

// TestTheAttackReserveKeepsKynaiosHome is the other half of #7284, still
// the owner's to decide: at 8 life the only blocker stays home though the
// priced crack-back would send it at Lord Windgrace, even were Windgrace
// on 2 loyalty and the attack a kill.
func TestTheAttackReserveKeepsKynaiosHome(t *testing.T) {
	for _, loyalty := range []int{3, 2} {
		in := loadStrengthPosition(t, "judged-61af93ae-1230-s3")
		for i := range in.View.Battlefield.Cards {
			if c := &in.View.Battlefield.Cards[i]; c.Name == "Lord Windgrace" {
				c.Counters["loyalty"] = loyalty
			}
		}
		d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if got := in.Moves[d.Index].Label; got != "Pass priority" {
			t.Errorf("Windgrace on %d: chose %q, want Kynaios and Tiro kept home", loyalty, got)
		}
	}
}
