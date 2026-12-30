package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_reflect_back_internal_test.go, #10330: judged157's window. On 5
// life the bot's Curator Beastie divides its damage among Dire Fleet
// Daredevil, Otepec Huntmaster and an opponent's Wrathful Raptors.

const reflectBackPos = "../suite/testdata/strength/judged-5d2b2c0e-2313-s3.json.gz"

// raptorsFive is the division that puts 5 on the Raptors.
const raptorsFive = "5 to Wrathful Raptors"

func TestDivisionKeepsTheRaptorsOffTheBotsLastLife(t *testing.T) {
	in := loadTestdataInput(t, reflectBackPos)
	if got := decideLabel(t, DefaultConfig(), in); strings.Contains(got, raptorsFive) {
		t.Errorf("chose %q: the Raptors hand the 5 back at 5 life", got)
	}
	off := DefaultConfig()
	off.DamageReflectBack = false
	if got := decideLabel(t, off, in); !strings.Contains(got, raptorsFive) {
		t.Errorf("switch off: chose %q, want the logged %q", got, raptorsFive)
	}
}

// reflectedBack counts each division's damage to the Raptors, once per
// reflecting row, and nothing at a seat the trigger can't target.
func TestReflectedBackCountsTheDinosaursDamage(t *testing.T) {
	in := loadTestdataInput(t, reflectBackPos)
	want := map[string]int{"5 to Dire Fleet Daredevil": 2, raptorsFive: 5, "4 to Elemental": 0}
	check := func(in2 aiseat.Input, scale int, what string) {
		t.Helper()
		p := NewWithConfig(DefaultConfig())
		st := p.newState(in2)
		for _, m := range in2.Moves {
			for prefix, n := range want {
				if strings.Contains(m.Label, "— "+prefix) {
					if got := st.reflectedBack(decode[damageAssignParams](m.Params)); got != n*scale {
						t.Errorf("%s: %q hands back %d, want %d", what, m.Label, got, n*scale)
					}
				}
			}
		}
	}
	check(in, 1, "as logged")

	// A second Raptors under the same opponent reflects it again.
	two := in
	two.View.Battlefield.Cards = append([]protocol.CardView(nil), in.View.Battlefield.Cards...)
	for _, c := range in.View.Battlefield.Cards {
		if c.Name == "Wrathful Raptors" {
			c.InstanceID = "second-raptors"
			two.View.Battlefield.Cards = append(two.View.Battlefield.Cards, c)
			break
		}
	}
	check(two, 2, "two Raptors")

	// A bot with hexproof can't be the trigger's target.
	hex := in
	hex.View.Seats = append([]protocol.PlayerView(nil), in.View.Seats...)
	for i := range hex.View.Seats {
		if hex.View.Seats[i].ID == in.Seat.String() {
			hex.View.Seats[i].Keywords = append([]string{"hexproof"}, hex.View.Seats[i].Keywords...)
		}
	}
	check(hex, 0, "hexproof")
}
