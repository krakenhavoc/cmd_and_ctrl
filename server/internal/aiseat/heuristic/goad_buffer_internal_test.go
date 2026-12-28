package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// goad_buffer_internal_test.go is Config.GoadBufferSeat (#8697) on
// judged23's judged-ac9f6b48-1319-s0: Taunt from the Rampart has goaded
// heuristic1's 43 power at a bot on 39, and Nelly Borca and Tectonic Giant
// are declared at heuristic3 on 8.
const goadBufferWindow = "judged-ac9f6b48-1319-s0"

func seatID(t *testing.T, in aiseat.Input, name string) string {
	t.Helper()
	for _, s := range in.View.Seats {
		if s.Name == name || s.ID == name {
			return s.ID
		}
	}
	t.Fatalf("no seat %s", name)
	return ""
}

func TestGoadBufferIsNotFinished(t *testing.T) {
	in := loadStrengthPosition(t, goadBufferWindow)
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Attack heuristic1 with ") {
		t.Errorf("on: chose %q, want an attack at heuristic1", got)
	}
	off := DefaultConfig()
	off.GoadBufferSeat = false
	if got := decidedLabel(t, off, in); !strings.HasPrefix(got, "Attack heuristic3 with ") {
		t.Errorf("off: chose %q; the test no longer shows the switch", got)
	}
	if BaselineConfig().GoadBufferSeat {
		t.Error("GoadBufferSeat is on in BaselineConfig")
	}
}

func TestGoadBufferReadsTheGoadedArmy(t *testing.T) {
	for _, tc := range []struct {
		name   string
		edit   func(in aiseat.Input)
		buffer bool
	}{
		{"as it was", func(aiseat.Input) {}, true},
		{"the army is not goaded", func(in aiseat.Input) {
			for i := range in.View.Battlefield.Cards {
				in.View.Battlefield.Cards[i].Goaders = nil
			}
		}, false},
		{"the bot has more life than the army has power", func(in aiseat.Input) {
			for i := range in.View.Seats {
				if in.View.Seats[i].ID == in.Seat.String() {
					in.View.Seats[i].Life = 80
				}
			}
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := loadStrengthPosition(t, goadBufferWindow)
			tc.edit(in)
			p := NewWithConfig(DefaultConfig())
			st := p.newState(in)
			h3 := seatID(t, in, "heuristic3")
			if got := p.goadBuffers(st)[h3]; got != tc.buffer {
				t.Errorf("heuristic3 a buffer = %v, want %v", got, tc.buffer)
			}
			if got := p.goadBuffers(st)[seatID(t, in, "heuristic1")]; got {
				t.Error("heuristic1, the army's controller, read as a buffer")
			}
		})
	}
}

// Tectonic Giant's "3 damage to each opponent" makes the 8 with the 5
// declared; at 9 it does not, and with the switch off it costs nothing.
func TestBufferBulletCostIsTheKill(t *testing.T) {
	in := loadStrengthPosition(t, goadBufferWindow)
	p := NewWithConfig(DefaultConfig())
	if got := p.bufferBulletCost(p.newState(in), 3); got != p.cfg.LethalBonus {
		t.Errorf("3 to each opponent costs %.2f, want LethalBonus %.2f", got, p.cfg.LethalBonus)
	}
	if got := p.bufferBulletCost(p.newState(in), 2); got != 0 {
		t.Errorf("2 to each opponent costs %.2f, want 0: heuristic3 lives at 1", got)
	}
	off := DefaultConfig()
	off.GoadBufferSeat = false
	q := NewWithConfig(off)
	if got := q.bufferBulletCost(q.newState(in), 3); got != 0 {
		t.Errorf("off: costs %.2f, want 0", got)
	}
}

// Guard: an attack at the buffer with life to spare is kept, and only the
// one that would bring it to lethal is left out.
func TestBufferSafeMovesKeepsAnAttackWithLifeToSpare(t *testing.T) {
	in := loadStrengthPosition(t, goadBufferWindow)
	h3 := seatID(t, in, "heuristic3")
	count := func(in aiseat.Input) int {
		p := NewWithConfig(DefaultConfig())
		st := p.newState(in)
		kept, _ := p.bufferSafeMoves(st, in.Moves)
		n := 0
		for _, m := range kept {
			if plainAttack(m) && decode[attackParams](m.Params).Target == h3 {
				n++
			}
		}
		return n
	}
	if n := count(in); n != 0 {
		t.Errorf("at 8, %d attacks at heuristic3 kept; each finishes it with the 8 declared", n)
	}
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == h3 {
			in.View.Seats[i].Life = 20
		}
	}
	if n := count(in); n != 3 {
		t.Errorf("at 20, %d attacks at heuristic3 kept, want all 3", n)
	}
}
