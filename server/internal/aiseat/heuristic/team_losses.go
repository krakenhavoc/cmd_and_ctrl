package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// team_losses.go is Config.TeamLosses (data119, #8521): at a Two-Headed
// Giant table what a move costs the bot's teammate is a cost to the bot.
//
// CR 810.8a has a team win and lose as one, and CR 810.4 gives it one
// life total. TeamAware (teams.go) taught the target pricing that the
// teammate is not an opponent, but several pricing paths still asked "is
// it the bot's own?" with the controller alone, and read every other
// seat's permanent as an opponent's. In data119's arena games on develop
// 46216f990 (roll-up 121):
//
//   - Lord Windgrace's −11 destroyed the teammate's Tezzeret and Teferi
//     with three of the other team's permanents (seed 1190200). A
//     removal pick of the teammate's permanent was priced at the flat
//     OwnPermanentTarget, a pump's small plus, so it added to the set.
//   - Abrade dealt 3 damage to the teammate's commander, Grumgully, with
//     two of the other team's creatures on offer (seed 1190101):
//     damageCardValue priced the kill as an opponent's.
//   - Reclamation Sage's "you may destroy" said yes at the teammate's
//     Treasure, its only target but its own Ornithopter (seed 1190003).
//   - A death drain picked the teammate as "the opponent closest to
//     dead" (seed 1190106), which moves no life at all under the shared
//     total, and graveyard hate exiled the teammate's graveyard (seeds
//     1190003, 1190005, 1190007).
//   - Fleshbag Marauder's "each player sacrifices a creature" took the
//     teammate's only creature, its commander cast that turn (seed
//     1190004): enterEdictValue charged the bot its own creature and
//     credited the opponents', and left the teammate's out.
//
//   - Bounty Board's counter went on the teammate's commander, whose death
//     then pays the other team (seed 12160203, #8620): a lasting harm
//     (lasting_marks.go) and -1/-1 counters (lasting_shrinks.go,
//     combat_picks.go) read any seat but the bot's as an opponent.
//
// Each of those sites now reads teamLossCard or teamLossSeat beside its
// own-side test. Everything reads the view (AGENTS.md §5). With no teams
// on the wire st.mates is nil, so a free-for-all table is unchanged.

// teamLossCard reports whether permanent c is the bot's teammate's, to be
// priced as the bot's own when a move harms it.
func (p *Policy) teamLossCard(st *state, c *protocol.CardView) bool {
	return p.cfg.TeamLosses && st.mateCard(c)
}

// teamLossSeat reports whether seat id is the bot's teammate, to be priced
// as the bot itself when a move harms it.
func (p *Policy) teamLossSeat(st *state, id string) bool {
	return p.cfg.TeamLosses && st.mate(id)
}

// mateEdictLoss is what an "each player sacrifices" edict e takes from the
// bot's teammates: each gives up its cheapest creature that qualifies, its
// own choice, priced as enterEdictValue prices an opponent's.
func (p *Policy) mateEdictLoss(st *state, e enterEdict) float64 {
	if !p.cfg.TeamLosses || !e.everyone || len(st.mates) == 0 {
		return 0
	}
	var v float64
	for id := range st.mates {
		least, found := 0.0, false
		for _, b := range st.bfCards() {
			if b.Controller != id || !e.takes(b) {
				continue
			}
			x := st.permanentValue(b)
			if isCreature(b) {
				x = st.w.CombatValue(b)
			}
			if !found || x < least {
				least, found = x, true
			}
		}
		if found {
			v += least
		}
	}
	return v
}
