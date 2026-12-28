package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// fight_keeps_kill_internal_test.go is #9124 (judged112),
// Config.FightPromptKeepsKill (fight_keeps_kill.go).

const (
	fightYes = "Have this creature fight Grothama, All-Devouring?: yes"
	fightNo  = "Have this creature fight Grothama, All-Devouring?: no"
)

func noFightPromptKeepsKill() Config {
	c := DefaultConfig()
	c.FightPromptKeepsKill = false
	return c
}

// patronWindow is seed 11200302 round 7: Patron of the Vein (9/9) and
// Cruel Celebrant (6/7) attack a seat on 15 with no creature, and Patron
// is asked to fight Grothama (10/8). edit changes the window first.
func patronWindow(t *testing.T, edit func(in *aiseat.Input, defender string)) aiseat.Input {
	t.Helper()
	in := loadTestdataInput(t, "testdata/judged112-patron-fights-grothama.json.gz")
	var defender string
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Patron of the Vein" {
			defender = c.AttackingTarget
		}
	}
	if defender == "" {
		t.Fatal("Patron of the Vein is not attacking in the window")
	}
	if edit != nil {
		edit(&in, defender)
	}
	return in
}

func TestAttackerInALethalSwingDeclinesTheFight(t *testing.T) {
	in := patronWindow(t, nil)
	if got := decideLabel(t, noFightPromptKeepsKill(), in); got != fightYes {
		t.Fatalf("switch off: chose %q, want the logged %q", got, fightYes)
	}
	if got := decideLabel(t, DefaultConfig(), in); got != fightNo {
		t.Errorf("chose %q, want %q: Patron is needed for the 15", got, fightNo)
	}
}

// When Celebrant alone kills the seat, or Grothama can't kill Patron, the
// fight keeps the trade's price.
func TestFightThatLeavesTheKillKeepsItsPrice(t *testing.T) {
	for name, edit := range map[string]func(*aiseat.Input, string){
		"the seat on 6": func(in *aiseat.Input, def string) {
			for i := range in.View.Seats {
				if in.View.Seats[i].ID == def {
					in.View.Seats[i].Life = 6
				}
			}
		},
		"Patron with toughness 11": func(in *aiseat.Input, _ string) {
			for i := range in.View.Battlefield.Cards {
				if c := &in.View.Battlefield.Cards[i]; c.Name == "Patron of the Vein" {
					c.Toughness = 11
				}
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			in := patronWindow(t, edit)
			if got := decideLabel(t, DefaultConfig(), in); got != fightYes {
				t.Errorf("chose %q, want %q", got, fightYes)
			}
		})
	}
}

func TestFightPromptKeepsKillDefaults(t *testing.T) {
	if BaselineConfig().FightPromptKeepsKill {
		t.Error("BaselineConfig has FightPromptKeepsKill on")
	}
	if !DefaultConfig().FightPromptKeepsKill {
		t.Error("DefaultConfig has FightPromptKeepsKill off")
	}
}
