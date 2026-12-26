package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// maze_pick.go is #8255's Config.MazeAimsAtMe: a Maze of Ith row ("Untap
// target attacking creature. Prevent all combat damage that would be dealt
// to and dealt by that creature this turn") spent on an opponent's attacker
// aimed at another player gives the bot nothing.
//
// The row declares `Answers: prevent` (UntapAttackerToAndByRow), and
// moves.go priced its pick as harm, by the attacker's threat, whoever it
// was attacking. Aimed at the bot or one of its planeswalkers, that is the
// price: the damage it stops is the bot's. Aimed at another seat, the Maze
// stops that seat's damage, untaps the attacker to block the bot, and
// stays tapped through the rest of the round, so a later seat's attack at
// the bot gets through. bot124's games spent 4 of 16 Mazes that way:
// Creeping Bloodsucker at a seat on 11 life (seed 12400001, round 8),
// Benthic Anomaly at a seat on 16 (12400302, round 8).
//
// The row now also declares `shields_attacker` (game.Purpose
// ShieldsAttacker), and with the switch on such a pick is declined as an
// empty activation. A pick of the bot's own attacker (Ebony Horse's "attacking creature you
// control") and of an attacker aimed at the bot, its planeswalker or its
// battle keep their price. #7448's PreventShieldsHelpPick reads the "to"
// shield only, so it never matched this row.

// mazeAimedElsewhere reports whether row is a Maze's (it declares
// shields_attacker) and every pick is an opponent's attacker aimed at a
// player other than the bot, or at a permanent the bot doesn't control.
func (st *state) mazeAimedElsewhere(row *protocol.ActivatedAbilityView, targets []targetRef) bool {
	if row == nil || row.Purpose == nil || !row.Purpose.ShieldsAttacker || len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || c.Controller == st.me || c.AttackingTarget == "" || c.AttackingTarget == st.me {
			return false
		}
		if at := st.bf[c.AttackingTarget]; at != nil && at.Controller == st.me {
			return false
		}
	}
	return true
}
