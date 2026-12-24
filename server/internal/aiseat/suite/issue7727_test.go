package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestDralnuBlock7727WithItsViewStamped is judged-fe0de35c-1867-s3
// (#7727, Config.BlockReadsDamageSacrifices). Its frozen view predates
// Dralnu, Lich Lord's damage_sacrifices_permanents, so as captured it
// stays a known miss. With what the server sends for Dralnu now, Frenzied
// Devils join Deathbloom Ritualist's block: six sacrifices, not three.
// With the switch off the bot is done blocking.
func TestDralnuBlock7727WithItsViewStamped(t *testing.T) {
	const id = "judged-fe0de35c-1867-s3"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			// A private copy: loadStrength's positions are shared.
			own, err := LoadFile(p.path)
			if err != nil {
				t.Fatal(err)
			}
			pos = own
		}
	}
	if pos.ID != id {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	stamped := 0
	cs := pos.Input.View.Battlefield.Cards
	for i := range cs {
		if cs[i].Name == "Dralnu, Lich Lord" {
			cs[i].Purpose = &protocol.PurposeView{DamageSacrificesPermanents: true}
			stamped++
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d Dralnus, want 1", stamped)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.BlockReadsDamageSacrifices = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("passes with its switch off; the switch is not what fixes it")
		}
	}
}
