package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7563: Ambling Stormshell's attack trigger declares its three draws, so
// the bot reads them before it declares the Stormshell.
func TestAmblingStormshellDeclaresItsAttackDraws(t *testing.T) {
	spec, ok := effects.Lookup("75070eaf-c931-46e5-9aa1-b849e33580c6")
	if !ok {
		t.Fatal("Ambling Stormshell is not registered")
	}
	var got []game.Purpose
	for _, tr := range spec.Triggered {
		if tr.Purpose.Fires != "" {
			got = append(got, tr.Purpose)
		}
	}
	if len(got) != 1 || got[0].Fires != game.FiresSelfAttacks || got[0].Draws != 3 {
		t.Fatalf("declared %+v, want one self_attacks row drawing 3", got)
	}
}
