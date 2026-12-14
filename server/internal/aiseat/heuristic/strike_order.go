package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// strike_order.go reads a one-blocker exchange the way combat damage
// is dealt (#3615, Config.AttackStrikeOrder).
//
// attackValue asked kills(b, atk) and kills(atk, b) of every blocker
// the defender could put in front of an attacker, and kills reads one
// creature's power against the other's toughness as though both dealt
// damage at once. Combat damage comes in two steps (CR 510.4): a first
// striker that destroys its blocker is never dealt that blocker's
// damage, a double striker deals its power twice (CR 702.4b), and an
// attacker a first-striking blocker destroys deals nothing. So a 2/2
// first striker into a 2/2 was priced as a trade it wins outright, a
// 3/3 double striker into a 4/4 as a loss it wins, and a 2/2 into a
// 1/1 first striker with deathtouch as a kill it never gets.
//
// The block code already reads exchanges this way (gangKills, losses);
// this asks the attack side the same two questions of a group of one.

// soloExchange reports, for blocker b alone in front of atk, whether b
// destroys atk and whether atk destroys b. With strikeOrder off it is
// the old simultaneous read.
func (st *state) soloExchange(atk, b *protocol.CardView, strikeOrder bool) (blockerKills, attackerKills bool) {
	if !strikeOrder {
		return kills(b, atk), kills(atk, b)
	}
	one := []*protocol.CardView{b}
	return gangKills(atk, one), len(st.losses(atk, one)) > 0
}
