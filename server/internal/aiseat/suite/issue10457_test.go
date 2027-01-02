package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestHexproofPickRatioPosition10457 pins judged167's window for #10457
// (hexproof_pick_ratio.go, under Config.LethalPickOverHexproof): held
// removal released at a tapped Dragonlord Ojutai (#10007) goes at the
// card's best held pick when that pick is worth more than three times as
// much. Assassin's Trophy goes at Evercoat Ursine (+8.98), not Ojutai
// (+2.00), on seed 16760000 (round 6, seq 979). With the switch off the
// cast stays at Ojutai.
func TestHexproofPickRatioPosition10457(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-a888cda5-979-s2"), func(c *heuristic.Config) { c.LethalPickOverHexproof = false })
}

// TestHexproofPickRatioKeepsACloseWindow10457 holds the move to its case:
// a best held pick worth less than three times the now-or-never one leaves
// the cast at the tapped Ojutai, as #10007 has it. judged27's Path to Exile
// (Ojutai +2.40, High Fae Trickster +5.92) is in the strength suite; this
// is the same ratio with the Trophy window's card: the Ursine's cast is
// dropped, and the next best held pick is within three times Ojutai's.
func TestHexproofPickRatioKeepsACloseWindow10457(t *testing.T) {
	const ojutai = "Cast Assassin's Trophy targeting Dragonlord Ojutai"
	pos := issue7652Position(t, "judged-a888cda5-979-s2")
	moves := pos.Input.Moves[:0]
	for _, m := range pos.Input.Moves {
		if m.Label != "Cast Assassin's Trophy targeting Evercoat Ursine" {
			moves = append(moves, m)
		}
	}
	pos.Input.Moves = moves
	r := Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(heuristic.DefaultConfig()), RunOptions{}).Results[0]
	if r.Label != ojutai {
		t.Errorf("chose %s (%s), want %s", r.Label, r.Reason, ojutai)
	}
}
