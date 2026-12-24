package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// goaded_return.go is Config.GoadedReturnNeedsTwo (#7939, #3615
// judged62): a goaded return to an opponent is a political card, and
// heads-up it is a gift.
//
// Immortal Obligation returns a creature card from an opponent's
// graveyard to the battlefield under that opponent's control. While it
// has its duty counter it is goaded, can't attack the caster or the
// caster's permanents, and can't block the caster's creatures. With two
// or more opponents left, it has to attack one of the others. With one
// left, it can attack nobody, and the opponent simply has a creature
// back. The card declared only `answers: value`, so it was the flat
// +0.40 on every target. In judged62's `judged-3781c5f8-1535-s0` (deal
// 6262206, seat 0, round 9) the bot cast it heads-up on Emperor Mihail
// II, a Merfolk for the opponent's Hakbal deck.
//
// The card now declares Purpose.ReturnsGoadedToOpponent. With the switch
// on and fewer than two live opponents, the cast is declined
// (goadedReturnDeclined). With two or more it keeps its price.

// goadedReturnDeclined prices a goaded return that only hands the last
// opponent a creature: below passing.
const goadedReturnDeclined = -0.5

// goadedReturnGift reports whether casting c, a goaded return to an
// opponent, would leave the creature nobody to attack.
func (st *state) goadedReturnGift(cfg Config, c *protocol.CardView) bool {
	if !cfg.GoadedReturnNeedsTwo || c == nil || c.Purpose == nil || !c.Purpose.ReturnsGoadedToOpponent || st.view == nil {
		return false
	}
	live := 0
	for _, s := range st.view.Seats {
		if s.ID != st.me && !s.Eliminated && s.Life > 0 {
			live++
		}
	}
	return live < 2
}
