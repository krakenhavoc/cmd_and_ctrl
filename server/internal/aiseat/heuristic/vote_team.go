package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// vote_team.go is #9966's Config.VoteSparesTeammate: a player ballot
// (Mob Verdict, effects.VoteForPlayers) at a team table.
//
// A ballot's hints say what its controller wants (ForController) and
// what an opponent of the controller wants (ForOpponents). voteValue
// read ForOpponents for every seat but the controller, which is right at
// a free-for-all table, where every other seat is an opponent of the
// controller. At a Two-Headed Giant or Emperor table it is wrong twice:
//
//   - The controller's teammate is not its opponent (CR 102.3), so it
//     wants what the controller wants. It now reads ForController.
//   - Mob Verdict's ForOpponents rates every opponent of the caster
//     alike ("a vote on another opponent rather than on the caster"),
//     and the voter's own teammate is one of them. At judged128's seed
//     12810203, turn 6, both seats of the caster's opposing team voted
//     for each other, and the third vote's 6 damage killed Gonti, Canny
//     Acquisitor (5/5). An option naming the bot's teammate on a ballot
//     the other team controls is now the bot's last choice.
//
// Both read the team predicate in teams.go, so neither does anything
// without TeamAware or at a table with no teams.

// voteForControllerSide reports whether the bot is the teammate of
// ballot v's controller, so it reads the controller's hints.
func (st *state) voteForControllerSide(cfg Config, v *protocol.CouncilVoteView) bool {
	return cfg.VoteSparesTeammate && v != nil && v.Controller != st.me && st.sameTeam(v.Controller, st.me)
}

// voteNamesOurTeammate reports whether option i of player ballot ch
// names the bot's teammate while the ballot's controller is on the
// other team.
func (st *state) voteNamesOurTeammate(cfg Config, ch *protocol.PendingChoiceView, i int, v *protocol.CouncilVoteView) bool {
	if !cfg.VoteSparesTeammate || ch == nil || v == nil || i < 0 || i >= len(ch.PickOptions) {
		return false
	}
	if v.Controller == st.me || st.sameTeam(v.Controller, st.me) {
		return false
	}
	return st.mate(ch.PickOptions[i].Player)
}
