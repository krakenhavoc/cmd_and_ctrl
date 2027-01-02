package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// hexproof_pick_ratio.go widens Config.LethalPickOverHexproof (#10457,
// judged167): a now-or-never pick keeps the card only while the card's
// best held pick is worth at most HexproofWindowRatio times as much.
//
// #10007 (hold_untap_hexproof.go) releases held removal at a tapped
// Dragonlord Ojutai, whose hexproof comes back at its controller's untap,
// and atBestPick leaves the cast there whatever the card's held picks are
// worth. On seed 16760000 (round 6, seq 979) atraxa-superfriends cast
// Assassin's Trophy at azorius-counters' tapped Ojutai (+2.00), a commander
// that goes back to the command zone and hands its owner a basic land,
// while the card's best pick was Evercoat Ursine (+8.98). The window the
// release saves is worth something, but not four and a half times the
// pick.
//
// The bound is three times, not the twice stackRelease uses (#9038):
// judged27's judged-7ee8ed43-1859-s0, reviewed, accepts Path to Exile at a
// tapped Ojutai (+2.40) over High Fae Trickster (+5.92), 2.47 times. So
// does judged167 for Deadly Rollick at Ojutai (+3.52) over Kaervek the
// Merciless (+8.71) on seed 16760001. judged141's Wan Shi Tong, Librarian
// (+21.68 against Ojutai's +6.39, 3.39 times) takes the card even when its
// attack alone isn't lethal.

// HexproofWindowRatio is how many times a now-or-never pick's price the
// card's best held pick must be worth before the card goes at the held
// pick (#10457).
const HexproofWindowRatio = 3.0

// heldPickOutweighsWindow reports whether the card cast by m, priced v,
// has a best held pick worth more than HexproofWindowRatio times v.
func (p *Policy) heldPickOutweighsWindow(st *state, m legal.Move, v float64) bool {
	if !p.cfg.LethalPickOverHexproof || m.Kind != legal.KindCast || v <= 0 {
		return false
	}
	best, ok := st.heldPickBest[decode[castParams](m.Params).InstanceID]
	return ok && best.value > HexproofWindowRatio*v
}
