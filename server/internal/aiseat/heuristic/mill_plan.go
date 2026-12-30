package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mill_plan.go is #7613's Config.MillNeedsPlan: mana spent on an
// opponent's library buys nothing without a plan to finish it.
//
// "Target player mills three cards" (Nephalia Drownyard) was priced as
// harm to the opponent the bot fears most, +2.30 on top of a hand of
// castable spells. Three cards off an 83-card library change nothing: the
// cards are random, so the opponent's next draw is as good as before, and
// a graveyard is often a resource. In judged-f7132d57-1226-s2 the milled
// Forest gave the opponent a 4/2. judged-ed701d2a-1511-s1 and
// judged-14c6820c-1537-s3 tapped out for the same row.
//
// A row that declares it only mills its target player
// (PurposeView.TargetMills) keeps its price at an opponent when:
//
//   - the bot shows a mill plan: a card of its own that declares one
//     (PurposeView.MillPlan: Bruvac, Hedron Crab, Consuming Aberration),
//     or millPlanSources cards with such a row, in play, in hand, in the
//     command zone or in its graveyard;
//   - or the bot's repeatable mills and the opponent's own draws empty
//     that library within millPlanTurns turns, which covers the mill that
//     finishes it (an empty library loses at the next draw, CR 704.5b).
//
// A mill that costs no mana (Codex Shredder's tap) and a mill of the bot's
// own library are left alone.

const (
	// millPlanSources is how many of the bot's cards with a mill row are a
	// plan by themselves.
	millPlanSources = 2
	// millPlanTurns is how many turns away an empty library may be for the
	// bot to pay for a mill.
	millPlanTurns = 8
)

// idleMill reports that activation m spends mana to mill an opponent
// while the bot has no use for it.
func (p *Policy) idleMill(st *state, m legal.Move, row *protocol.ActivatedAbilityView, targets []targetRef) bool {
	if !p.cfg.MillNeedsPlan || row == nil || row.Purpose == nil || row.Purpose.TargetMills <= 0 || st.seat == nil ||
		len(targets) != 1 || targets[0].Kind != "player" || targets[0].ID == st.me || st.moveManaCost(m) <= 0 {
		return false
	}
	return !st.showsMillPlan() && !st.millFinishes(targets[0].ID, row.Purpose.TargetMills)
}

// millFinishes reports whether a mill of n now, with the bot's repeatable
// mill rows and the opponent's draw each turn after it, empties opponent
// id's library within millPlanTurns turns.
func (st *state) millFinishes(id string, n int) bool {
	library := 0
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == id {
			library = s.Library.Count
		}
	}
	perTurn := 1
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			perTurn += repeatableMills(c)
		}
	}
	return library > 0 && library-n <= millPlanTurns*perTurn
}

// repeatableMills is the most cards one activation of a row of c mills
// from its target player, over the rows that keep c.
func repeatableMills(c *protocol.CardView) int {
	most := 0
	for i := range c.ActivatedAbilities {
		if r := &c.ActivatedAbilities[i]; r.Purpose != nil && !r.SacrificeSelf {
			most = max(most, r.Purpose.TargetMills)
		}
	}
	return most
}

// showsMillPlan reports whether the bot's own cards want opponents milled.
func (st *state) showsMillPlan() bool {
	sources := 0
	wants := func(c *protocol.CardView) bool {
		if c.Purpose != nil && c.Purpose.MillPlan {
			return true
		}
		for i := range c.AbilityRows {
			if r := &c.AbilityRows[i]; r.Purpose != nil && r.Purpose.TargetMills > 0 {
				sources++
				break
			}
		}
		return sources >= millPlanSources
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me && wants(c) {
			return true
		}
	}
	for _, zone := range [][]protocol.CardView{st.seat.Hand.Cards, st.seat.Command.Cards, st.seat.Graveyard.Cards} {
		for i := range zone {
			if wants(&zone[i]) {
				return true
			}
		}
	}
	return false
}
