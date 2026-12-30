package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// plan_treasures.go is Config.PlanEnterTreasures (#7871): the Treasures a
// permanent makes as it enters may pay for the turn plan's next casts.
//
// The plan's mana model leaves one-shot mana out (ADR 0136, "Out of
// scope"), so with six lands it saw Prosperous Innkeeper {1}{G} and
// Twinblade Assassins {3}{B}{G} as seven mana, cast the Assassins and
// stranded the Innkeeper, whose Treasure pays the seventh.
// plan_rock_funds.go's case is the same for a rock, whose mana the model
// does count. A Treasure already on the battlefield is still left out, so
// judged-6057c064-786-s1, whose sixth mana is one, stays a known miss.
//
// The server declares the number (`ability_rows[i].enters_treasures`): only
// Treasures the row is sure to make, and make untapped. The plan's next
// member is cast in a later window, once the trigger has resolved.
//
// As with the lands a spell untaps (plan_land_refunds.go), it only adds
// sets: one payable without the Treasures keeps its order, its holds and
// its Treasures. In a set only they pay for, the members that make them go
// as late as the set can still be paid, and never ahead of a sweep, which
// could take their bodies. A Treasure is one mana of any colour, never {C}
// (treasureMana). None is counted while a permanent makes the bot's
// artifacts enter tapped (Kismet, Root Maze), as such a Treasure pays for
// nothing this turn.

// treasureMana is what one Treasure adds.
var treasureMana = manaSource{units: []manaUnit{manaAnyColor}}

// enterTreasures is the Treasures the cast cp of card makes that can pay
// for a later cast this turn, 0 with the switch off. A cast of another
// face or for an alternative cost may not enter with the row it shows
// (face down, an adventure), so none is counted for it.
func (p *Policy) enterTreasures(st *state, card *protocol.CardView, cp castParams) int {
	if !p.cfg.PlanEnterTreasures || cp.Face != 0 || cp.AlternativeCost != "" || !isPermanentSpell(card) {
		return 0
	}
	n := 0
	for i := range card.AbilityRows {
		n += card.AbilityRows[i].EntersTreasures
	}
	if n > 0 && st.artifactsEnterTapped() {
		return 0
	}
	return n
}

// artifactsEnterTapped reports whether a permanent makes the artifacts the
// bot controls enter tapped.
func (st *state) artifactsEnterTapped() bool {
	for _, c := range st.bfCards() {
		for i := range c.AbilityRows {
			switch c.AbilityRows[i].TapsArtifacts {
			case "all":
				return true
			case "opponents":
				if c.Controller != st.me {
					return true
				}
			}
		}
	}
	return false
}

// treasured is s.feasible for a set the bot's mana pays for only with the
// Treasures its members make: those members, in order, as late among the
// rest as the set is still payable, and behind its last sweep. It returns
// the order that paid.
func (s setSearch) treasured(cands []*planCandidate, order []int, mask uint, scratch []manaUnit) (uint, []int, bool) {
	var makers, rest []int
	first := 0
	funded := cands
	for _, i := range order {
		if mask&(1<<i) == 0 {
			continue
		}
		c := cands[i]
		if c.treasures == 0 {
			rest = append(rest, i)
			if c.sweep {
				first = len(rest)
			}
			continue
		}
		if len(makers) == 0 {
			funded = append([]*planCandidate(nil), cands...)
		}
		makers = append(makers, i)
		with := *c
		with.adds = append([]manaSource(nil), c.adds...)
		for range c.treasures {
			with.adds = append(with.adds, treasureMana)
		}
		funded[i] = &with
	}
	if len(makers) == 0 {
		return 0, nil, false
	}
	for at := len(rest); at >= first; at-- {
		try := append(append(append([]int(nil), rest[:at]...), makers...), rest[at:]...)
		if held, ok := s.feasible(funded, try, mask, scratch); ok {
			return held, try, true
		}
	}
	return 0, nil, false
}
