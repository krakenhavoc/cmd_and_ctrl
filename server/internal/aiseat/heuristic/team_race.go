package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// team_race.go: the two-turn race (race.go) and the attrition horizon
// (attrition.go) with the bot's Two-Headed Giant teammate (#8521,
// Config.TeamRace, on top of Config.TeamCoordination's teams_play.go).
//
// Both planners were written for one bot against one defender. Under
// shared team turns that is not the fight:
//
//   - NOW. The active team attacks in one combined attack (CR 805.10b),
//     and every point that gets through at either opponent comes off
//     their one total (CR 810.9). So the attackers the teammate has
//     already declared, and the bot's own attackers already declared at
//     the defender's teammate, are part of the swing the race weighs,
//     against one pool of the defending team's blockers (CR 805.10d).
//     They are declared, so their damage is as sure as the bot's own.
//   - NEXT. On the team's next turn the teammate attacks again. That is
//     only sure for a teammate the bot can count on to play the same
//     plan: another bot (PlayerView.IsBot, or a bot standing in for an
//     away player). A person may hold back, so their creatures are never
//     banked for a later turn, and their creatures that have not
//     attacked yet are never counted in the swing (mateJoins).
//   - The defender's side. Both opponents block together on NEXT too, so
//     the creatures NEXT runs into are the whole defending team's, not
//     the one seat's. A swing that kills the defender kills its teammate
//     (CR 810.8a), so neither cracks back. The attrition search drops
//     the shared life of both, and weighs the bot's team's creatures
//     against theirs for its edge.
//   - Home. The teammate's creatures that stay untapped block the
//     crack-back with the bot's (CR 805.10d), as the crack-back check
//     already counts them (teams_play.go).
//
// Everything reads protocol.GameView (AGENTS.md §5).

// teamRacing reports whether the race and attrition planners count the
// bot's team: Config.TeamRace while st.teamPlay().
func (st *state) teamRacing() bool {
	return st.teamRace && st.teamPlay()
}

// mateJoins reports whether the bot may count on its teammate to join a
// plan it has not declared yet: every teammate is a bot, or a bot is
// standing in for them (ADR 0177 §4). A person is never assumed to
// follow. Only under st.teamPlay().
func (st *state) mateJoins() bool {
	if !st.teamPlay() {
		return false
	}
	for id := range st.mates {
		s := st.seatByID(id)
		if s == nil || s.Eliminated || !(s.IsBot || s.StandIn != nil) {
			return false
		}
	}
	return true
}

// ourSide reports whether c is the bot's creature or, under
// st.teamRacing(), its teammate's.
func (st *state) ourSide(c *protocol.CardView) bool {
	return c.Controller == st.me || (st.teamRacing() && st.mate(c.Controller))
}

// laterSwing reports whether c attacks for the bot's team on a later
// turn, as the planners bank it: the bot's own, or the teammate's when
// mateJoins.
func (st *state) laterSwing(c *protocol.CardView) bool {
	return c.Controller == st.me || (st.teamRacing() && st.mate(c.Controller) && st.mateJoins())
}

// theirSide reports whether c is def's or, under st.teamRacing(), def's
// teammate's.
func (st *state) theirSide(c *protocol.CardView, def string) bool {
	return c.Controller == def || (st.teamRacing() && st.sameTeam(c.Controller, def))
}

// raceCommitted reports whether c is already part of the swing at def:
// the bot's attacker at def, or under st.teamRacing() any attacker of the
// bot's team at def's team (CR 805.10b, 810.9).
func (st *state) raceCommitted(c *protocol.CardView, def string) bool {
	if c.AttackingTarget == "" || !isCreature(c) {
		return false
	}
	if c.Controller == st.me && c.AttackingTarget == def {
		return true
	}
	return st.ourSide(c) && st.atTeamOf(c.AttackingTarget, def)
}

// fallsWith reports whether seat o is out when the swing at def kills
// def: o is def, or under st.teamRacing() def's teammate (CR 810.8a).
func (st *state) fallsWith(o, def string) bool {
	return o == def || (st.teamRacing() && st.sameTeam(o, def))
}
