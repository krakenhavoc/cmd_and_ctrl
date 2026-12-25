package lobby

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_tap_preview_fuse_test.go — tap53 (#8344). A FUSED cast of a
// split card (CR 702.102a, ADR 0103) pays both halves' costs (CR
// 702.102c), and the cast_spell payload says so with `fuse: true`. The
// preview read no `fuse`, so it priced the left half alone: "ok" with a
// plan one half short, for a cast CastSpell{AutoTap: true} then refused,
// or a plan that tapped fewer lands than the cast did.

func fusedRedSplit() game.Card {
	c := game.Card{
		OracleID: "5e6f7a8b-0053-4f05-8e00-000000008344",
		Layout:   game.LayoutSplit,
		Faces: []game.Face{
			{Name: "Spark", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"},
				OracleText: "Spark text.\nFuse (You may cast one or both halves of this card from your hand.)"},
			{Name: "Flare", TypeLine: "Instant", ManaCost: "{1}{R}", Colors: []string{"R"},
				OracleText: "Flare text.\nFuse (You may cast one or both halves of this card from your hand.)"},
		},
	}
	c.SettleImported()
	return c
}

// Two Mountains pay Spark ({R}) but not Spark // Flare fused
// ({1}{R}{R}): the fused preview must say so, as the cast does.
func TestAutoTapPreviewPricesAFusedCastAsBothHalves(t *testing.T) {
	f := newPreviewFixture(t)
	f.mainPhase()
	card := f.spawn(f.alice, game.ZoneHand, fusedRedSplit(), 1)[0]
	f.mountains(2)

	if left := f.previewWith(card, ""); !left.OK {
		t.Fatalf("the left half alone: ok=%v missing=%v, want ok with two Mountains", left.OK, left.Missing)
	}
	fused := f.previewWith(card, "&fuse=1")
	if fused.OK {
		t.Errorf("fused with two Mountains: ok with plan %v; both halves cost {1}{R}{R} (CR 702.102c)", fused.Plan)
	}
	if len(fused.Missing) == 0 {
		t.Errorf("fused with two Mountains: missing is empty, want the third mana")
	}
	if f.castsWithAutoTap(card, game.CastSpellParams{Fuse: true}) {
		t.Fatalf("CastSpell took the fused cast on two Mountains; the fixture no longer prices both halves")
	}
}

// Three Mountains pay the fused cast, and the plan taps all three.
func TestAutoTapPreviewPlansAFusedCastsWholeCost(t *testing.T) {
	f := newPreviewFixture(t)
	f.mainPhase()
	card := f.spawn(f.alice, game.ZoneHand, fusedRedSplit(), 1)[0]
	f.mountains(3)

	fused := f.previewWith(card, "&fuse=true")
	if !fused.OK || len(fused.Plan) != 3 {
		t.Errorf("fused with three Mountains: ok=%v plan=%v, want ok tapping all three", fused.OK, fused.Plan)
	}
	if !f.castsWithAutoTap(card, game.CastSpellParams{Fuse: true}) {
		t.Errorf("the preview's board: CastSpell refused the fused cast")
	}
}
