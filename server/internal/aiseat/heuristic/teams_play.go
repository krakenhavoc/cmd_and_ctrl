package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// teams_play.go: the bot plays with its Two-Headed Giant teammate, not
// just beside it (#8521, Config.TeamCoordination, on top of
// Config.TeamAware's teams.go).
//
// TeamAware stopped the bot from harming its teammate. The rest of the
// free-for-all heuristic still read the table as four separate seats,
// and under the shared team turns of CR 805 and the shared life of CR
// 810.4 it is not:
//
//   - The crack-back. Both opponents attack on the same turn, in one
//     combined attack (CR 805.10a, 805.10b), and every point any of
//     their attackers deals comes off the one total the bot shares
//     (CR 810.9). So the crack-back is one pooled swing, always at the
//     bot's team, not a share of each opponent's swing at whichever
//     seat it picks. The defending team blocks together (CR 805.10d),
//     so the teammate's untapped creatures stand at home with the
//     bot's when it decides what to keep back.
//   - The kill. Damage at either opponent comes off their one total,
//     and the teammate's creatures join the team's one attack (CR
//     805.10b). So the all-in check counts the swing at the whole
//     opposing team, the teammate's attackers included, against the
//     shared life, and the attackers already declared are counted at
//     the team, not at one seat.
//   - Poison. A team loses to fifteen poison counters, not ten (CR
//     810.8d), and both teammates' counters are one count (CR 810.10).
//   - Focus. Damage at either opponent is worth the same, so the threat
//     scaling that spreads damage between free-for-all seats does
//     nothing between two teammates. What does differ is commander
//     damage, which is still dealt to one player (CR 903.10a): a
//     commander's attack goes at the opponent it has already hit the
//     most, so it is not split.
//
// Removal on the same threat as the teammate's needs nothing here: a
// spell on the stack that removes a creature makes it doomed, whoever
// cast it (stack_doom.go), and TestTeamRemovalSkipsTheTeammatesTarget
// pins that for a teammate's.
//
// Everything reads protocol.GameView (AGENTS.md §5).

// teamPoisonLethal is CR 810.8d: a team with fifteen or more poison
// counters loses.
const teamPoisonLethal = 15

// teamPlay reports whether the bot plays as a team: Config.TeamCoordination
// at a table where the bot has a teammate.
func (st *state) teamPlay() bool {
	// Every read here is shared turns and shared life, Two-Headed Giant's
	// (CR 805, 810); an Emperor team shares neither (CR 809.7, #8523).
	return st.coordinate && len(st.mates) > 0 && st.sharedTeams
}

// poisonLimit is the poison count that loses the bot: ten (CR 104.3d), or
// fifteen for its team (CR 810.8d).
func (st *state) poisonLimit() int {
	if st.teamPlay() {
		return teamPoisonLethal
	}
	return poisonLethal
}

// mateHome is the teammate's creatures that could block at the bot's side
// before it untaps (CR 805.10d): untapped, not attacking, and not owing an
// attack. Nil unless st.teamPlay().
func (st *state) mateHome() []*protocol.CardView {
	if !st.teamPlay() {
		return nil
	}
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !st.mate(c.Controller) || !isCreature(c) || c.Tapped || c.AttackingTarget != "" {
			continue
		}
		if c.MustAttack && st.isActive(c.Controller) && !hasKeyword(c, "vigilance") {
			continue
		}
		out = append(out, c)
	}
	return out
}

// withMateHome is home with the teammate's blockers (mateHome) added.
func (st *state) withMateHome(home []*protocol.CardView) []*protocol.CardView {
	m := st.mateHome()
	if len(m) == 0 {
		return home
	}
	out := make([]*protocol.CardView, 0, len(home)+len(m))
	out = append(out, home...)
	return append(out, m...)
}

// atTeamOf reports whether an attack aimed at target lands on def's team's
// life: def itself, or under st.teamPlay() def's teammate.
func (st *state) atTeamOf(target, def string) bool {
	if target == "" {
		return false
	}
	return target == def || (st.teamPlay() && st.sameTeam(target, def))
}

// ourAttacker reports whether c attacks for the bot's side: the bot's
// own, or under st.teamPlay() its teammate's.
func (st *state) ourAttacker(c *protocol.CardView) bool {
	return c.Controller == st.me || (st.teamPlay() && st.mate(c.Controller))
}

// teamOpponents reports whether every live opponent is on one team: a
// Two-Headed Giant table, seen from the bot's side.
func (st *state) teamOpponents() bool {
	if !st.teamPlay() || len(st.opps) < 2 {
		return false
	}
	t := st.teams[st.opps[0].ID]
	if t == 0 {
		return false
	}
	for _, o := range st.opps[1:] {
		if st.teams[o.ID] != t {
			return false
		}
	}
	return true
}

// mateSwing is the teammate's creatures that could join the team's attack
// at def's team (CR 805.10b): untapped, not summoning sick, no defender,
// not yet attacking. The teammate is a separate seat, so the bot has no
// move list for them; one that is already attacking is counted by the
// caller as committed. Only a teammate the bot can count on to follow
// (mateJoins, team_race.go): a person may not join an all-in, so a
// person's undeclared creatures are never counted.
func (st *state) mateSwing() []*protocol.CardView {
	if !st.teamPlay() || !st.myTurn || !st.mateJoins() {
		return nil
	}
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !st.mate(c.Controller) || !isCreature(c) || c.Tapped || c.SummoningSick || c.AttackingTarget != "" || hasKeyword(c, "defender") || combatPower(c) <= 0 {
			continue
		}
		out = append(out, c)
	}
	return out
}

// commanderTarget is, for an attack move at a player, the same attack at
// the opposing teammate who has taken the most combat damage from this
// commander (CR 903.10a counts it per player): the index of that move,
// or -1 to keep i. Only a commander is moved, only between two players
// of one opposing team, and only to a move with the same attack tax.
func (st *state) commanderTarget(moves []legal.Move, i int) int {
	if !st.teamPlay() || i < 0 || i >= len(moves) || !plainAttack(moves[i]) {
		return -1
	}
	ap := decode[attackParams](moves[i].Params)
	atk := st.bf[ap.Attacker]
	if atk == nil || !atk.IsCommander || st.evals[ap.Target] == nil {
		return -1
	}
	dmg := func(seat string) int {
		if s := st.seatByID(seat); s != nil {
			return s.CommanderDamage[atk.InstanceID]
		}
		return -1
	}
	best, bestDmg := -1, dmg(ap.Target)
	for j := range moves {
		if j == i || !plainAttack(moves[j]) || moves[j].Kind != moves[i].Kind {
			continue
		}
		bp := decode[attackParams](moves[j].Params)
		if bp.Attacker != ap.Attacker || bp.Target == ap.Target || !st.sameTeam(bp.Target, ap.Target) || st.evals[bp.Target] == nil {
			continue
		}
		if attackTaxValue(moves[j]) != attackTaxValue(moves[i]) {
			continue
		}
		if d := dmg(bp.Target); d > bestDmg {
			best, bestDmg = j, d
		}
	}
	return best
}
