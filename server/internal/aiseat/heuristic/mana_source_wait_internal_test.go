package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Tests for #7624's Config.ManaSourceWaitsForUse (mana_source_wait.go).

const (
	sphereWindow = "judged-e52e798a-1208-s2"
	seerWindow   = "judged-e920c565-1340-s0"
	seerReturn   = "Atzocan Seer: Sacrifice this creature: Return target Dinosaur card from your graveyard to your hand. targeting Shifting Ceratops"
)

// TestAManaSourceWaitsForACardTheBotCanUse pins the two judged windows,
// and the next windows of the same turn cycle, where the row is still on
// offer and the mana still spent.
func TestAManaSourceWaitsForACardTheBotCanUse(t *testing.T) {
	off := DefaultConfig()
	off.ManaSourceWaitsForUse = false
	for id, old := range map[string]string{sphereWindow: sphereDraw, seerWindow: seerReturn} {
		in := loadStrengthPosition(t, id)
		if got := spareRockChose(t, in, DefaultConfig()); got != "Pass priority" {
			t.Errorf("%s: chose %q, want the pass", id, got)
		}
		if got := spareRockChose(t, in, off); got != old {
			t.Errorf("%s, switch off: chose %q, want the old %q", id, got, old)
		}
		me := in.View.Turn.ActiveSeat
		for _, w := range []struct {
			step   string
			active int
		}{{"begin_combat", me}, {"postcombat_main", me}, {"end", me}, {"upkeep", (me + 1) % 4}, {"end", (me + 3) % 4}} {
			in.View.Turn.Step, in.View.Turn.Phase, in.View.Turn.ActiveSeat = w.step, w.step, w.active
			if got := spareRockChose(t, in, DefaultConfig()); got != "Pass priority" {
				t.Errorf("%s in seat %d's %s: chose %q, want the pass", id, w.active, w.step, got)
			}
		}
	}
}

// TestAManaSourceIsGivenUpForACardTheBotCanUse is the other direction.
func TestAManaSourceIsGivenUpForACardTheBotCanUse(t *testing.T) {
	untap := func(n int) func(*aiseat.Input) {
		return func(in *aiseat.Input) {
			for i := range in.View.Battlefield.Cards {
				c := &in.View.Battlefield.Cards[i]
				if n > 0 && c.Controller == in.Seat.String() && isLand(c) && c.Tapped {
					c.Tapped = false
					n--
				}
			}
		}
	}
	landDrop := func(in *aiseat.Input) {
		for i := range in.View.Seats {
			if in.View.Seats[i].ID == in.Seat.String() {
				in.View.Seats[i].LandsPlayedThisTurn = 0
			}
		}
	}
	for _, tc := range []struct {
		name, id, want string
		change         func(*aiseat.Input)
	}{
		{"one land open for the drawn card", sphereWindow, sphereDraw, untap(1)},
		{"a land drop left for the drawn card", sphereWindow, sphereDraw, landDrop},
		{"four lands open for a four-drop", seerWindow, seerReturn, untap(4)},
		{"three lands open for a four-drop", seerWindow, "Pass priority", untap(3)},
		{"a land drop does not cast the creature", seerWindow, "Pass priority", landDrop},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := loadStrengthPosition(t, tc.id)
			tc.change(&in)
			if got := spareRockChose(t, in, DefaultConfig()); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
		})
	}
}

// TestAManaSourceDyingAnywayDoesNotWait: an opponent's spell on the stack
// that targets the source ends the wait, with no mana open.
func TestAManaSourceDyingAnywayDoesNotWait(t *testing.T) {
	for id, want := range map[string]string{sphereWindow: sphereDraw, seerWindow: seerReturn} {
		in := loadStrengthPosition(t, id)
		me := in.Seat.String()
		opp := ""
		for i := range in.View.Seats {
			if in.View.Seats[i].ID != me {
				opp = in.View.Seats[i].ID
			}
		}
		spell := protocol.CardView{InstanceID: "removal", Name: "Removal", Owner: opp, Controller: opp, TypeLine: "Instant", ManaCost: "{B}", KnownByYou: true}
		in.View.Stack.Cards = []protocol.CardView{spell}
		in.View.Stack.Count = 1
		in.View.StackItems = []protocol.StackItemView{{
			Kind: "spell", Controller: opp, SourceCardID: spell.InstanceID,
			Targets: []protocol.TargetRefView{{Kind: "card", ID: in.Moves[1].Source.String()}},
		}}
		if got := spareRockChose(t, in, DefaultConfig()); got != want {
			t.Errorf("%s: chose %q, want %q in response", id, got, want)
		}
	}
}
