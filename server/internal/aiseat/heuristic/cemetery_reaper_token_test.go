package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// #10177, data171's window on develop 6a22a272c: seed 17101016, turn 7,
// the bot's precombat main phase (seq 1279). Cemetery Reaper is untapped
// with {2}{B} open and three creature cards in graveyards to exile. The
// window is saved with the row as the catalog now declares it: one 2/2
// Zombie token. Undeclared, the activation was +0.60, the flat activation
// price, and the bot cast Panoptic Projektor (+1.70); in 66 logged offers
// over four games it never made a Zombie.
const reaperZombie = "data171-cemetery-reaper-zombie"

func TestCemeteryReaperMakesItsZombie(t *testing.T) {
	in := loadWindow(t, reaperZombie)
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Cemetery Reaper:") {
		t.Errorf("declared: chose %q, want Cemetery Reaper's Zombie", got)
	}
	// The row's old declaration, with no token: the window's old pick.
	undeclareReaperToken(t, &in)
	if got := decidedLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Cemetery Reaper:") {
		t.Errorf("undeclared: chose %q, want the old pick", got)
	}
}

// undeclareReaperToken strips the Zombie from Cemetery Reaper's row, as
// the catalog declared it before #10177.
func undeclareReaperToken(t *testing.T, in *aiseat.Input) {
	t.Helper()
	found := false
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Cemetery Reaper" {
			continue
		}
		for j := range c.ActivatedAbilities {
			if r := &c.ActivatedAbilities[j]; r.Purpose != nil {
				old := *r.Purpose
				old.Tokens, old.CreatureTokens, old.CreatureTokenPower, old.CreatureTokenToughness = 0, 0, 0, 0
				r.Purpose, found = &old, true
			}
		}
		for j := range c.AbilityRows {
			if r := &c.AbilityRows[j]; r.Purpose != nil {
				old := *r.Purpose
				old.Tokens, old.CreatureTokens, old.CreatureTokenPower, old.CreatureTokenToughness = 0, 0, 0, 0
				r.Purpose = &old
			}
		}
	}
	if !found {
		t.Fatal("no Cemetery Reaper row with a purpose on the battlefield")
	}
}
