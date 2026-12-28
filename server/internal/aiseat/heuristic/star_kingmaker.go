package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// star_kingmaker.go is Config.StarKingmakerSeat (ADR 0252 §6, bot263): at
// a Star table the bot does not finish a player whose departure wins the
// game for somebody else.
//
// A Star player wins once both of their enemies have left the game, and
// the game ends there for everyone else (ADR 0252 §3). So a departure can
// end the bot's game in another player's win. In Star seed 26300000
// (mono-green-stompy, boros-voltron, dsc-death-toll, mkc-blame-game,
// lcc-blood-rites, round 6) seat 2 was out. Seat 4's enemies are 1 and 2,
// so seat 4 needed only seat 1 gone. Seat 0 (enemies 2 and 3, seat 3 on
// 40) went all in at its ally on seat 1, at 21, for the kill: seat 1 left,
// seat 4 won, and seat 0 lost a game it was one enemy from winning.
//
// The same holds for an enemy: an enemy who is also an ally's last enemy
// ends the game in that ally's win unless it is the bot's last enemy too
// (a shared win, ADR 0252 §3, which the bot takes).
//
// With the switch on, such a seat is kept alive as goad_buffer.go's buffer
// is: the attack planner neither pushes nor adds margin at it, and a modal
// bullet that deals damage to each opponent is charged LethalBonus when it
// would kill it. It also declares no attack at it at all (bufferSafeMoves):
// a goad buffer only has to stay alive this turn, but every point of damage
// at a kingmaker brings the bot's loss nearer, and a two-turn race planner
// would otherwise still aim the swing there. The lethal-line search
// (lethal_search.go) leaves it out of the seats it tries to kill with
// spells. In Star seed 26300006 (round 6) seat 4 burned its enemy on seat
// 2 out with Prisoner's Dilemma and Spectacular Showdown while its other
// enemy was on 33: seat 3 was out, so seat 0 won. A seat whose departure wins
// the bot the game is never a kingmaker.

// starKingmakers is the players still in the game whose departure ends it
// in another player's win and not the bot's, or nil.
func (p *Policy) starKingmakers(st *state) map[string]bool {
	if !p.cfg.StarKingmakerSeat || st.view == nil {
		return nil
	}
	var out map[string]bool
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.Life <= 0 {
			continue
		}
		if starHandsWin(st.view, st.me, o.ID) {
			if out == nil {
				out = map[string]bool{}
			}
			out[o.ID] = true
		}
	}
	return out
}

// starHandsWin reports whether x's departure from a Star table wins the
// game for a player other than me while me does not win with them. False
// at any other table.
func starHandsWin(v *protocol.GameView, me, x string) bool {
	mi := seatIndex(v, me)
	if mi < 0 || len(v.Seats[mi].StarEnemies) == 0 {
		return false
	}
	gone := map[string]bool{x: true}
	for i := range v.Seats {
		if s := &v.Seats[i]; s.Eliminated || s.Life <= 0 {
			gone[s.ID] = true
		}
	}
	allGone := func(ids []string) bool {
		if len(ids) == 0 {
			return false
		}
		for _, id := range ids {
			if !gone[id] {
				return false
			}
		}
		return true
	}
	if allGone(v.Seats[mi].StarEnemies) {
		return false
	}
	for i := range v.Seats {
		s := &v.Seats[i]
		if s.ID == me || gone[s.ID] {
			continue
		}
		if allGone(s.StarEnemies) {
			return true
		}
	}
	return false
}

// starSpared is the Star players the bot plans no kill at: the
// kingmakers and, under Config.StarSparesAllies, its allies of
// convenience (star.go's StarAllyWeight, an ally whose own enemies are
// both still in). Taking out such an ally wins the bot nothing, and it
// leaves one of the bot's enemies (the ally's own enemy) a departure from
// winning. In Star seed 26300001 (round 5) seat 1 raced its ally on seat
// 0, at 39, with 22 power while its enemy on seat 3 was on 21. An ally one
// departure from winning (StarRacingAllyWeight) is not spared. Nil when
// there are none.
func (p *Policy) starSpared(st *state) map[string]bool {
	k := p.starKingmakers(st)
	if !p.cfg.StarSparesAllies {
		return k
	}
	for _, o := range st.opps {
		if starAllyOfConvenience(o) && !o.Eliminated && o.Life > 0 {
			if k == nil {
				k = map[string]bool{}
			}
			k[o.ID] = true
		}
	}
	return k
}

// keepAlive is the seats the bot must not finish this turn: goad_buffer.go's
// buffers and the Star players it spares. Nil when there are none.
func (p *Policy) keepAlive(st *state) map[string]bool {
	g, k := p.goadBuffers(st), p.starSpared(st)
	if len(k) == 0 {
		return g
	}
	if len(g) == 0 {
		return k
	}
	out := make(map[string]bool, len(g)+len(k))
	for s := range g {
		out[s] = true
	}
	for s := range k {
		out[s] = true
	}
	return out
}
