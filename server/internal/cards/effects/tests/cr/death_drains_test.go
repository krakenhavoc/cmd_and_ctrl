package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6610: an activated row whose whole cost is sacrificing one creature,
// perhaps with life, is a sacrifice outlet; a row that also costs mana
// or a tap, or sacrifices a narrower kind, is not.
func TestSacrificeOutletRowsAreReadOffTheirCost(t *testing.T) {
	cases := []struct {
		name, oracle string
		want         bool
	}{
		{"Carrion Feeder", "a1cc5e37-b09a-4b7f-afd5-77c1c35aa425", true},
		{"Viscera Seer", "f82a4e85-526d-4456-b700-7760043a31be", true},
		{"Woe Strider", "3adbd963-e85d-4569-963a-4472594f06f9", true},
		{"Spawning Pit", "ea7b0704-7715-4f8a-b32f-d2d2f3b36054", true},
		{"Warren Soultrader", "ace86e56-efde-4eb7-8815-71456a4c3abe", true},
		{"Yawgmoth, Thran Physician", "a1e232c0-dc38-47be-a5a0-f68bc1d86a29", true},
		{"Siege-Gang Commander", "ddc7f59a-bbb1-4ba1-82c8-6813fd191940", false},
		{"High Market", "86fb3749-37d6-48a6-8524-71e996850307", false},
	}
	for _, c := range cases {
		got := false
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: c.oracle}) {
			got = got || (r.Kind == game.AbilityRowActivated && r.SacrificeOutlet)
		}
		if got != c.want {
			t.Errorf("%s: sacrifice outlet row = %v, want %v", c.name, got, c.want)
		}
	}
}

// #6610: the drains say what one death does, and Teysa doubles them.
func TestDeathDrainsDeclareWhatOneDeathDoes(t *testing.T) {
	row := func(oracle string) game.Purpose {
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: oracle}) {
			if r.Purpose.DeathPayoff {
				return r.Purpose
			}
		}
		t.Fatalf("%s: no death_payoff row", oracle)
		return game.Purpose{}
	}
	if p := row("76b003e0-15af-4f22-bdf2-1ade5430964a"); p.LoseLifeEachOpponent != 1 || p.LifeGain != 1 {
		t.Errorf("Zulaport Cutthroat: %+v", p)
	}
	p := row("310f141c-7f37-4729-aed6-dd9c09db448d")
	if p.Targets == nil || len(*p.Targets) != 1 || (*p.Targets)[0].LifeLoss != 1 || p.LifeGain != 1 {
		t.Errorf("Blood Artist: %+v", p)
	}
	if n := game.CardPurposeOf(game.Card{OracleID: "644eeefd-e684-4ca8-8aef-a892ca130c07"}).DeathExtraTriggers; n != 1 {
		t.Errorf("Teysa Karlov: death_extra_triggers %d, want 1", n)
	}
}
