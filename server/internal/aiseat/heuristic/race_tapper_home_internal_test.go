package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8744: seed 228300 round 6, Rampaging Baloths, Goreclaw and a Beast
// already declared at heuristic1 on 26, whose one untapped creature is
// Grumgully 3/3. Boreal Druid 1/1 is next.
const druidPosition = "bad-attack-dfe852f2-995-s2"

const druidAttack = "Attack heuristic1 with Boreal Druid"

func druidBoard(t *testing.T, edit func(in *aiseat.Input, druid, grumgully *protocol.CardView)) aiseat.Input {
	t.Helper()
	in := loadStrengthInput(t, druidPosition)
	var druid, grumgully *protocol.CardView
	for i := range in.View.Battlefield.Cards {
		switch c := &in.View.Battlefield.Cards[i]; c.Name {
		case "Boreal Druid":
			druid = c
		case "Grumgully, the Generous":
			grumgully = c
		}
	}
	if druid == nil || grumgully == nil {
		t.Fatal("no Boreal Druid or no Grumgully on the board")
	}
	if edit != nil {
		edit(&in, druid, grumgully)
	}
	return in
}

func TestRaceKeepsTheDruidHome(t *testing.T) {
	in := druidBoard(t, nil)
	if got := pickIn(t, in, DefaultConfig()); got == druidAttack {
		t.Errorf("chose %q into a free block the race doesn't need", got)
	}
	off := DefaultConfig()
	off.RaceKeepsTappersHome = false
	if got := pickIn(t, in, off); got != druidAttack {
		t.Errorf("switch off: chose %q, want %q, as before", got, druidAttack)
	}
}

// The three guards: the race still takes a creature with no {T} ability
// along, one no blocker can kill, and one it needs to race at all.
func TestRaceStillSendsTheDruid(t *testing.T) {
	for name, edit := range map[string]func(in *aiseat.Input, druid, grumgully *protocol.CardView){
		"no {T} ability": func(_ *aiseat.Input, druid, _ *protocol.CardView) {
			druid.ManaAbilities, druid.ActivatedAbilities = nil, nil
		},
		"the blocker can't kill it": func(_ *aiseat.Input, _, grumgully *protocol.CardView) {
			grumgully.Power = 0
		},
		"the race needs it": func(in *aiseat.Input, _, _ *protocol.CardView) {
			for i := range in.View.Seats {
				if in.View.Seats[i].Name == "heuristic1" {
					in.View.Seats[i].Life = 32
				}
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := pickIn(t, druidBoard(t, edit), DefaultConfig()); got != druidAttack {
				t.Errorf("chose %q, want %q", got, druidAttack)
			}
		})
	}
}
