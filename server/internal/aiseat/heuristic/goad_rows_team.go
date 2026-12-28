package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// goad_rows_team.go is #9601 (data138): goad_rows.go's activated goad read
// at a team table, and in the window where no goad can change a combat.
//
// Config.TeamGoadRows. At a Two-Headed Giant table goadPickValue priced
// the teammate's creature as an opponent's, and counted the teammate as a
// seat the goaded attack turns to. In seed 13581201 turn 10 Laurine, the
// Diversion sacrificed Arcane Signet to goad the teammate's Arixmethes
// 12/12 and Dream-Thief's Bandana to goad its Hydra Omnivore, then two
// Bloods and 2 life for two more goads at the other team, whose attacks
// could only come at the bot's team. With the switch on, at a table where
// the bot has a teammate:
//
//   - the teammate's creature is worth no goad: it never attacks the bot's
//     team (CR 102.3), so the goad turns nothing away (as goadSparesMate
//     does for a trigger's pick, #8731);
//   - the attack turned away counts only seats off the bot's team that the
//     creature's controller can attack. With none, as at 2HG, the goaded
//     attack comes at the bot's shared life (CR 810.9), and the goad keeps
//     its blocker share only when the team holds that attack, the heads-up
//     reading of goad_heads_up.go with the teammate's blockers counted
//     under shared blocks (CR 805.10d).
//
// Config.LateGoadRowsIdle. A goad lasts until the goader's next turn
// (CR 701.15a). Once attackers are declared in the last combat of the
// turn just before the bot's (or its team's), no goaded creature has a
// combat left before it ends: 13581201 turn 6, in the opponents' end step,
// Laurine sacrificed a Blood to goad a Demon that never attacked while
// goaded. With the switch on such a goad is worth nothing. The bot's own
// turn is never that window.

// goadLateWindow reports whether no combat is left before the bot's next
// turn.
func (st *state) goadLateWindow() bool {
	v := st.view
	if v == nil || st.myTurn {
		return false
	}
	switch st.step {
	case "declare_attackers", "declare_blockers", "first_strike_damage", "combat_damage",
		"last_strike_damage", "end_combat", "postcombat_main", "end", "cleanup":
	default:
		return false
	}
	for _, u := range v.Turn.Upcoming {
		if u.Step == "begin_combat" || u.Step == "declare_attackers" {
			return false
		}
	}
	ns := nextTurnSeat(v)
	return ns >= 0 && (v.Seats[ns].ID == st.me || st.shareTeam(v.Seats[ns].ID, st.me))
}

// goadTurnsTo reports whether seat s is one a goaded creature controlled
// by ctl could attack in place of the bot: with teams, a live seat off
// both the bot's team and ctl's.
func (st *state) goadTurnsTo(teams bool, s *protocol.PlayerView, ctl string) bool {
	if s.ID == st.me || s.ID == ctl || s.Eliminated || s.Life <= 0 {
		return false
	}
	return !teams || (!st.ally(s.ID) && !st.sameTeam(s.ID, ctl))
}

// teamHoldsAttack is holdsAttack with the teammate's creatures as
// blockers too, when the team shares its blocks (2HG).
func (st *state) teamHoldsAttack(c *protocol.CardView) bool {
	if st.holdsAttack(c) {
		return true
	}
	if !st.sharedTeams {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		m := &st.view.Battlefield.Cards[i]
		if !st.mateCard(m) || !isCreature(m) || m.Tapped {
			continue
		}
		if st.myTurn && attacksBeforeHome(st.step) && !m.SummoningSick && !hasKeyword(m, "vigilance") && !hasKeyword(m, "defender") && !hasRestriction(m, "cant_attack") {
			continue
		}
		if couldBlock(st, m.Controller, c, m) && (kills(m, c) || !kills(c, m)) {
			return true
		}
	}
	return false
}

// attacksBeforeHome reports whether the active team's attacks are still
// to be declared at step, so a creature that may attack is not home yet.
func attacksBeforeHome(step string) bool {
	switch step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat", "beginning_of_combat":
		return true
	}
	return false
}
