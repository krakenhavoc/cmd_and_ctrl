package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestClampHosts7146Positions pins #7146's later windows to the switch that
// fixes each.
func TestClampHosts7146Positions(t *testing.T) {
	hosts := func(c *heuristic.Config) { c.PriceClampHosts = false }
	body := func(c *heuristic.Config) { c.ClampBodyBySize = false }
	off := map[string]func(*heuristic.Config){
		"judged-7a8f723e-1465-s2": hosts,
		"judged-387f4bf0-1478-s3": hosts,
		"judged-bebcd802-2528-s2": hosts,
		"judged-ac3bec77-613-s1":  hosts,
		"judged-7b5279b7-1257-s0": body,
		"judged-8a0076f9-1085-s3": body,
	}
	ctx := context.Background()
	found := 0
	for _, p := range loadStrength(t) {
		sw := off[p.ID]
		if sw == nil {
			continue
		}
		found++
		if r := Run(ctx, []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		cfg := heuristic.DefaultConfig()
		sw(&cfg)
		if r := Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: with its switch off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
	if found != len(off) {
		t.Errorf("found %d of %d positions in %s", found, len(off), strengthDir)
	}
}

// TestClamp7146BloodghastWithItsReturnStamped is judged28's Bloodghast
// window. Its frozen view predates returns_source on Bloodghast's landfall
// row, so as captured it stays a known miss. With what the server sends now,
// the bot clamps Bloodghast for two cards.
func TestClamp7146BloodghastWithItsReturnStamped(t *testing.T) {
	const id = "judged-507a68ad-927-s2"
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
	cards := pos.Input.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Name != "Bloodghast" {
			continue
		}
		for j := range cards[i].AbilityRows {
			if r := &cards[i].AbilityRows[j]; r.Kind == "triggered" {
				r.Purpose = &protocol.PurposeView{ReturnsSource: "battlefield"}
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d rows, want 1", stamped)
	}
	ctx := context.Background()
	if r := Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.ClampReturningHost = false
	if r := Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Error("with ClampReturningHost off it still agrees; the switch is not what fixes it")
	}
}
