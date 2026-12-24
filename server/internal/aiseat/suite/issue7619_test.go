package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestClampPositions7619 pins #7619's five fixed judged windows, each with the
// switch that fixes it (heuristic/clamp_host.go).
func TestClampPositions7619(t *testing.T) {
	host := func(c *heuristic.Config) { c.ClampHostByGain = false }
	off := map[string]func(*heuristic.Config){
		"judged-ac3bec77-613-s1":  host,
		"judged-387f4bf0-1478-s3": host,
		"judged-7a8f723e-1465-s2": host,
		"judged-bebcd802-2528-s2": host,
		"judged-e722502e-419-s3":  func(c *heuristic.Config) { c.SacrificeReadsClamps = false },
	}
	ctx := context.Background()
	found := 0
	for _, p := range loadStrength(t) {
		sw := off[p.ID]
		if sw == nil {
			continue
		}
		found++
		for _, r := range Run(ctx, []Position{p}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		sw(&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with its switch off it still agrees; the switch is not what fixes it", r.ID)
			}
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of %d #7619 positions in %s", found, len(off), strengthDir)
	}
}

// TestClampPositions7619Stamped is the four windows whose frozen views
// predate a declaration, so as captured they stay known misses. With what
// the server sends for the rows now (ability_rows[i].spent, and Bloodghast's
// returns_source) the bot takes the two cards; without the switch it passes
// or equips a survivor as before.
func TestClampPositions7619Stamped(t *testing.T) {
	spent := func(r *protocol.AbilityRowView) { r.Spent = true }
	// #7146's ClampBodyBySize caps the same body, so both go off.
	spentOff := func(c *heuristic.Config) { c.ClampDropsSpentRows, c.ClampBodyBySize = false, false }
	for _, tc := range []struct {
		id, card, label string
		stamp           func(*protocol.AbilityRowView)
		off             func(*heuristic.Config)
	}{
		{"judged-7b5279b7-1257-s0", "Cloud of Faeries", "Untap up to two lands", spent, spentOff},
		{"judged-8a0076f9-1085-s3", "Cloud of Faeries", "Untap up to two lands", spent, spentOff},
		{"judged-e21b873b-1020-s3", "Ainok Survivalist", "Destroy target artifact or enchantment an opponent controls", spent, spentOff},
		{"judged-507a68ad-927-s2", "Bloodghast", "", func(r *protocol.AbilityRowView) {
			r.Purpose = &protocol.PurposeView{ReturnsSource: "battlefield"}
		}, func(c *heuristic.Config) { c.ClampFodderReturns = false }},
	} {
		t.Run(tc.id, func(t *testing.T) {
			var pos Position
			for _, p := range loadStrength(t) {
				if p.ID == tc.id {
					// A private copy: loadStrength's positions are shared.
					own, err := LoadFile(p.path)
					if err != nil {
						t.Fatal(err)
					}
					pos = own
				}
			}
			if pos.ID != tc.id {
				t.Fatalf("not in %s", strengthDir)
			}
			stamped := 0
			for i := range pos.Input.View.Battlefield.Cards {
				c := &pos.Input.View.Battlefield.Cards[i]
				if c.Name != tc.card {
					continue
				}
				for j := range c.AbilityRows {
					if r := &c.AbilityRows[j]; r.Kind == "triggered" && (tc.label == "" || r.Label == tc.label) {
						tc.stamp(r)
						stamped++
					}
				}
			}
			if stamped != 1 {
				t.Fatalf("stamped %d rows, want 1", stamped)
			}
			ctx := context.Background()
			for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
				if r.Outcome != OutcomeAgree {
					t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
				}
			}
			cfg := heuristic.DefaultConfig()
			tc.off(&cfg)
			for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
				if r.Outcome == OutcomeAgree {
					t.Error("with its switch off it still agrees; the switch is not what fixes it")
				}
			}
		})
	}
}
