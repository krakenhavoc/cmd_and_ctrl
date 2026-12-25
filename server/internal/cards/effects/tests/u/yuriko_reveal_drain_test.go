package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #7953: Yuriko's reveal and drain declares RevealsTopDrains, the field
// the bot reads when it chooses what to leave on top of its library.
func TestYurikoDeclaresHerRevealDrain(t *testing.T) {
	spec, ok := effects.Lookup("a7043fbd-1dfd-42cf-be4b-cc343d0949e5")
	if !ok || len(spec.Triggered) != 1 {
		t.Fatal("Yuriko, the Tiger's Shadow is not registered with one triggered row")
	}
	if p := spec.Triggered[0].Purpose; !p.RevealsTopDrains || p.Fires != "" {
		t.Errorf("Yuriko's trigger declares %+v, want RevealsTopDrains alone", p)
	}
}
