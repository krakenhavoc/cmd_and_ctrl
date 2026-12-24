package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestBombardmentCopyOnItsWindow pins #7895's
// Config.PriceGraveyardCopyCasts on judged-de7e1a83-1994-s3 (judged60, seed
// 8060100, round 12). The frozen view predates Arcane Bombardment's
// cast_payoff, so it stays a known miss; with the payoff stamped as a live
// view now carries it, today's heuristic casts Ponder (or mills with
// Leyline Dowser first), and with the switch off it moves Winged Boots.
func TestBombardmentCopyOnItsWindow(t *testing.T) {
	const id = "judged-de7e1a83-1994-s3"
	var pos *Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = &p
			break
		}
	}
	if pos == nil {
		t.Fatalf("no %s in %s", id, strengthDir)
	}
	live := stampBombardment(t, *pos)
	if r := Run(context.Background(), []Position{live}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s with the live payoff: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.PriceGraveyardCopyCasts = false
	if r := Run(context.Background(), []Position{live}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s agrees with PriceGraveyardCopyCasts off too; the switch is not what fixes it", r.ID)
	}
}

// stampBombardment returns pos with Arcane Bombardment's triggered row
// carrying the #7895 cast_payoff, on copies. The frozen position is left
// alone.
func stampBombardment(t *testing.T, pos Position) Position {
	t.Helper()
	view := pos.Input.View
	view.Battlefield.Cards = slices.Clone(view.Battlefield.Cards)
	stamped := 0
	for i := range view.Battlefield.Cards {
		c := &view.Battlefield.Cards[i]
		if c.Name != "Arcane Bombardment" {
			continue
		}
		c.AbilityRows = slices.Clone(c.AbilityRows)
		for j := range c.AbilityRows {
			if r := &c.AbilityRows[j]; r.Kind == "triggered" && r.Purpose == nil {
				r.Purpose = &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{
					Spells: "instant_or_sorcery", FirstEachTurn: true, GraveyardCopy: true}}
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("%s: stamped %d of 1 rows", pos.ID, stamped)
	}
	pos.Input.View = view
	return pos
}
