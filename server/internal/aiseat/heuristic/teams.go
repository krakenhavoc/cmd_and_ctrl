package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// teams.go — the bot at a Two-Headed Giant table (ADR 0248, #8521,
// Config.TeamAware).
//
// CR 102.3: "In a multiplayer game between teams, a player's teammates
// are the other players on their team, and the player's opponents are
// all players not on their team." The heuristic was written for
// free-for-all tables, where every other seat is an opponent, and reads
// "not the bot" as "an opponent" in a great many places. This file is
// the team predicate those places consult, read off the wire's
// PlayerView.Team (0 at a table with no teams), and the few seams that
// carry it everywhere at once:
//
//   - st.opps and st.leader (rankOpponents) leave the teammate out, and
//     so does the threat model (AssessTable): every attack plan, race,
//     lethal search and focus works from those lists.
//   - targetsValue and cardTargetValue price the teammate, its
//     permanents and its spells as the bot's own, so removal, damage
//     and counters go at the other team and a pump may go at either of
//     the bot's team.
//   - an attack at the teammate, its planeswalker or a battle it
//     protects is never declared (withoutTeamAttackMoves), whatever the
//     engine offers.
//   - CR 810.4 and 810.9 give a team one shared life total, and CR
//     805.10d lets the defending team block an attacker aimed at either
//     defending player. So an attacker at the teammate costs the bot's
//     own life: atUs is "aimed at a player of the bot's team", and the
//     blocks read it where they read "aimed at the bot".
//
// Everything reads protocol.GameView; nothing imports internal/game
// (AGENTS.md §5).

// matesIn is the set of me's teammates under the team map teams (seat
// ID to team), nil when me has no team or no teammate.
func matesIn(teams map[string]int, me string) map[string]bool {
	t := teams[me]
	if t == 0 {
		return nil
	}
	var out map[string]bool
	for id, tt := range teams {
		if id != me && tt == t {
			if out == nil {
				out = map[string]bool{}
			}
			out[id] = true
		}
	}
	return out
}

// archenemyTeams is an Archenemy table's teams read off the wire
// (GameView.archenemy, ADR 0231, #8582, Config.ArchenemyTeam): the
// archenemy is team 1, alone, and every other seat team 2. Owner
// answer Q4(b) to ADR 0231 makes the archenemy a team member's only
// opponent: the other players play as one team against the archenemy.
// Nil at a table that is not playing Archenemy, or
// one whose wire already carries teams (PlayerView.Team), which win:
// the engine seats an Archenemy table's teams (ADR 0231 slice 2b,
// #10028), so this is the reading for a view without them.
//
// These teams share no life and no turns (ADR 0231 §6 builds neither),
// so st.sharedTeams stays false and only the opponent relation moves:
// the archenemy's opponents never attack, burn or target one another
// with harm, and rank, race and plan against the archenemy alone. The
// engine no longer offers an attack at a teammate (slice 2b);
// withoutTeamAttackMoves still drops one if it ever did.
func archenemyTeams(v *protocol.GameView) map[string]int {
	if v == nil || v.Archenemy == nil || v.Archenemy.Archenemy == "" {
		return nil
	}
	found := false
	for i := range v.Seats {
		if v.Seats[i].Team != 0 {
			return nil
		}
		if v.Seats[i].ID == v.Archenemy.Archenemy {
			found = true
		}
	}
	if !found {
		return nil
	}
	out := make(map[string]int, len(v.Seats))
	for i := range v.Seats {
		if id := v.Seats[i].ID; id == v.Archenemy.Archenemy {
			out[id] = 1
		} else {
			out[id] = 2
		}
	}
	return out
}

// tableTeams is the team map the bot plays by: the wire's
// PlayerView.Team (Two-Headed Giant, with shared life and turns, so
// shared is true; an Archenemy table's, which share nothing), else, with
// archenemy set, an Archenemy table's read off GameView.archenemy
// (archenemyTeams, shared false). Nil at a free-for-all table.
func tableTeams(v *protocol.GameView, archenemy bool) (teams map[string]int, shared bool) {
	if t := seatTeams(v); t != nil {
		// An Archenemy table's wire carries its teams once the engine
		// seats them (ADR 0231 slice 2b, #10028); they share nothing.
		return t, v.Archenemy == nil
	}
	if archenemy {
		return archenemyTeams(v), false
	}
	return nil, false
}

// mate reports whether seat id is the bot's teammate (never the bot
// itself).
func (st *state) mate(id string) bool {
	return id != "" && st.mates[id]
}

// sameTeam reports whether seats a and b are different players of one
// team, read with Config.TeamAware (st.mates is nil without it).
func (st *state) sameTeam(a, b string) bool {
	if st.teams == nil || a == b {
		return false
	}
	ta := st.teams[a]
	return ta != 0 && ta == st.teams[b]
}

// seatTeams is every seat's team off the wire, nil at a table with none.
func seatTeams(v *protocol.GameView) map[string]int {
	var out map[string]int
	if v == nil {
		return nil
	}
	for i := range v.Seats {
		if s := &v.Seats[i]; s.Team != 0 {
			if out == nil {
				out = map[string]int{}
			}
			out[s.ID] = s.Team
		}
	}
	return out
}

// ally reports whether seat id is the bot or its teammate.
func (st *state) ally(id string) bool {
	return id != "" && (id == st.me || st.mates[id])
}

// atUs reports whether an attack aimed at target takes the bot's life:
// it is aimed at the bot, or, under a team's shared life total (CR
// 810.4, 810.9), at its teammate. A planeswalker's or battle's ID is
// neither. An Archenemy team shares no life (st.sharedTeams false).
func (st *state) atUs(target string) bool {
	return target != "" && (target == st.me || (st.sharedTeams && st.mates[target]))
}

// shareTeam reports whether seats a and b are different players of one
// team that shares its turns and its blocks (Two-Headed Giant, CR 805.4,
// 805.10d). An Archenemy team shares neither.
func (st *state) shareTeam(a, b string) bool {
	return st.sharedTeams && st.sameTeam(a, b)
}

// mateCard reports whether permanent c is controlled by the bot's
// teammate. The bot's own permanents are countsAsMine's question.
func (st *state) mateCard(c *protocol.CardView) bool {
	return c != nil && st.mate(c.Controller)
}

// teamAttackTarget reports whether an attack aimed at target lands on
// the bot's own team: a teammate, a permanent a teammate controls (a
// planeswalker), or a battle a teammate protects.
func (st *state) teamAttackTarget(target string) bool {
	if len(st.mates) == 0 || target == "" {
		return false
	}
	if st.ally(target) {
		return true
	}
	if c := st.bf[target]; c != nil {
		// A battle sides with its protector (CR 310.9a), who need not
		// control it.
		if c.ProtectorPlayer != "" {
			return st.ally(c.ProtectorPlayer)
		}
		return st.ally(c.Controller)
	}
	return false
}

// withoutTeamAttackMoves is in without the attacks aimed at the bot's own
// team (teamAttackTarget), and the map from the kept moves' indices back
// to in.Moves' (nil when nothing was dropped). CR 805.10a has each
// team's creatures attack the other team, so a Two-Headed Giant engine
// offers none; this is the bot's own guarantee that it never swings at
// its teammate, whatever a view or an older server offers. It reads the
// view alone, before any state is built.
func withoutTeamAttackMoves(in aiseat.Input, archenemy bool) (aiseat.Input, []int) {
	me := in.Seat.String()
	teams, _ := tableTeams(&in.View, archenemy)
	mates := matesIn(teams, me)
	if len(mates) == 0 {
		return in, nil
	}
	st := &state{me: me, mates: mates, bf: map[string]*protocol.CardView{}}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		st.bf[c.InstanceID] = c
	}
	kept := make([]legal.Move, 0, len(in.Moves))
	idx := make([]int, 0, len(in.Moves))
	for i := range in.Moves {
		if in.Moves[i].Kind == legal.KindAttack && st.teamAttackTarget(decode[attackParams](in.Moves[i].Params).Target) {
			continue
		}
		kept = append(kept, in.Moves[i])
		idx = append(idx, i)
	}
	if len(kept) == len(in.Moves) || len(kept) == 0 {
		return in, nil
	}
	in.Moves = kept
	return in, idx
}

// withTeammates is evals with each of mates' entries copied and marked
// Teammate, so ScoreEval counts it with the bot (the map and the other
// entries are shared with the caller's, as Evaluate made them).
func withTeammates(evals map[string]*SeatEval, mates map[string]bool) map[string]*SeatEval {
	out := make(map[string]*SeatEval, len(evals))
	for id, e := range evals {
		if e != nil && mates[id] {
			cp := *e
			cp.Teammate = true
			e = &cp
		}
		out[id] = e
	}
	return out
}

// isActive reports whether seat id is an active player: the active seat,
// or under shared team turns (CR 805.4, 805.4a) any player of the active
// team. A team table's wire names the team's primary seat active.
func (st *state) isActive(id string) bool {
	v := st.view
	if v == nil || id == "" {
		return false
	}
	as := v.Turn.ActiveSeat
	if as < 0 || as >= len(v.Seats) {
		return false
	}
	return v.Seats[as].ID == id || st.shareTeam(v.Seats[as].ID, id)
}
