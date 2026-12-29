package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// mv_animate_team.go is data158's Config.ManaValueAnimateTeamAsOwn
// (#10039): at a team table the teammate's artifact is the bot's own for
// Karn, the Great Creator's +1 (mv_animate.go and its own-pick switches,
// mv_animate_own.go and mv_animate_tapped.go).
//
// Those files sorted picks by `Controller == st.me`, so a teammate's
// artifact went down the opponent's path. Its mana value 0 pick was kept
// at the ordinary price, which cardTargetValue sets at the flat
// OwnPermanentTarget for a teammate's permanent, and its pick of mana
// value 1 or more was charged as a body handed to an opponent. At
// Two-Headed Giant the +1 went at the teammate's Clue (seed 15821207,
// turn 7) and the teammate's tapped Darkmoss Bridge (15820902, turn 9) at
// +1.10, over no pick at +0.70, and each died as a 0/0 (CR 704.5f). Now a
// teammate's pick is priced as the bot's own: a 0 is a permanent lost and
// a tapped one is a body exposed, both below no pick. With no teams on the
// wire st.mates is empty, so a free-for-all table is unchanged.

// animateOwnSide reports whether permanent c is on the bot's side for the
// mana value animate pricing: its own, or with the switch a teammate's.
func (st *state) animateOwnSide(c *protocol.CardView) bool {
	return c.Controller == st.me || (st.animateMatesAsOwn && st.mateCard(c))
}
