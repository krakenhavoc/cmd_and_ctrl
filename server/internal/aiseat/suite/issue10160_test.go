package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestHexproofPickLethalPosition10160 pins judged141's window for
// Config.LethalPickOverHexproof: on 8 life with no creature, across from
// an 8/8 flying Wan Shi Tong, Librarian, Assassin's Trophy goes at Wan Shi
// Tong, not at a tapped Dragonlord Ojutai (seed 14110302, round 11, seq
// 1763). With the switch off the line's cast stays at Ojutai (#10007).
func TestHexproofPickLethalPosition10160(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-ebcc847c-1763-s2"), func(c *heuristic.Config) { c.LethalPickOverHexproof = false })
}

// TestHexproofPickLethalPositionNeedsTheKill10160 holds the release to its
// case: with a creature of the bot's that can block a flier, Wan Shi Tong's
// attack alone is no kill, and the cast stays at the tapped Ojutai as #10007
// has it. On 9 life it is no kill either, but since #10457
// (hexproof_pick_ratio.go) the Trophy still goes at Wan Shi Tong: +21.68 is
// more than three times Ojutai's +6.39.
func TestHexproofPickLethalPositionNeedsTheKill10160(t *testing.T) {
	const (
		ojutai = "Cast Assassin's Trophy targeting Dragonlord Ojutai"
		wanShi = "Cast Assassin's Trophy targeting Wan Shi Tong, Librarian"
	)
	for _, tc := range []struct {
		name string
		want string
		edit func(pos *Position)
	}{
		{"on 9 life", wanShi, func(pos *Position) {
			for i := range pos.Input.View.Seats {
				if pos.Input.View.Seats[i].ID == pos.Input.Seat.String() {
					pos.Input.View.Seats[i].Life = 9
				}
			}
		}},
		{"with a flying blocker", ojutai, func(pos *Position) {
			bf := &pos.Input.View.Battlefield
			for i := range bf.Cards {
				if bf.Cards[i].Name == "Wan Shi Tong, Librarian" {
					c := bf.Cards[i]
					c.InstanceID = "10160-own-flier"
					c.Owner, c.Controller = pos.Input.Seat.String(), pos.Input.Seat.String()
					c.Power, c.Toughness, c.Counters, c.IsCommander = 1, 1, nil, false
					bf.Cards = append(bf.Cards, c)
					bf.Count++
					break
				}
			}
		}},
	} {
		pos := issue7652Position(t, "judged-ebcc847c-1763-s2")
		tc.edit(&pos)
		r := Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(heuristic.DefaultConfig()), RunOptions{}).Results[0]
		if r.Label != tc.want {
			t.Errorf("%s: chose %s (%s), want %s", tc.name, r.Label, r.Reason, tc.want)
		}
	}
}
