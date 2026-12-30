package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shrink_picks.go is #6699's Config.PriceShrinkPicks: a Harmful pick of
// the bot's own creature whose label puts -1/-1 counters on it (Plague
// Belcher's "put two -1/-1 counters on target creature you control") is
// priced by what the counters cost it, not by the whole creature.
//
// A Harmful pick of its own permanent was priced at what losing it costs
// (opponentsChoiceValue), so the counters went on the cheapest creature:
// Blood Artist, which two counters kill, over Gray Merchant of Asphodel,
// a 2/4 that has already drained and lives on as a 0/2 (round-9 judged
// window judged-33345d1b-1516-s2). A creature the counters kill still
// costs its whole worth; one that survives costs the power and toughness
// it loses.

// shrinkLabel matches a trigger that puts n -1/-1 counters on a creature
// its controller picks.
var shrinkLabel = regexp.MustCompile(`put (a|an|one|two|three|four|\d+) -1/-1 counters? on target creature you control`)

// shrinkPickValue prices a Harmful pick_target whose label puts -1/-1
// counters on the bot's own creature. ok is false for any other prompt.
func (p *Policy) shrinkPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceShrinkPicks || ch == nil || ch.PickTarget == nil {
		return 0, false
	}
	m := shrinkLabel.FindStringSubmatch(strings.ToLower(sharedKeyLabel(ch.SharedTargetKey)))
	if m == nil {
		return 0, false
	}
	n, ok := map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4}[m[1]]
	if !ok {
		for _, r := range m[1] {
			n = n*10 + int(r-'0')
		}
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !isCreature(c) {
			return 0, false
		}
		if c.Controller != st.me {
			// An opponent's creature is not this clause's; keep the
			// ordinary price.
			return 0, false
		}
		v -= p.shrinkLoss(st, c, n)
	}
	return v - p.fodderAfterShrink(st, targets, n), true
}

// fodderAfterShrink is Config.ShrinkTheFodder (#6699): what the creature
// the bot sacrifices next costs it once the counters are on. With an
// outlet on the battlefield, or a spell in hand it can pay for that
// sacrifices a creature (Altar's Reap), its cheapest creature is about to
// go, and counters on a creature that is leaving cost nothing. Two on the
// Gray Merchant that has already drained and then the Merchant to Altar's
// Reap costs one Merchant; two on Plague Belcher and then Blood Artist
// costs both (judged-33345d1b-1516-s2). Zero with no sacrifice in reach.
func (p *Policy) fodderAfterShrink(st *state, targets []targetRef, n int) float64 {
	if !p.cfg.ShrinkTheFodder || !st.sacrificeInReach() {
		return 0
	}
	picked := map[string]bool{}
	for _, t := range targets {
		picked[t.ID] = true
	}
	best, found := 0.0, false
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		v := st.permanentValue(c) + p.engineYieldValue(st, c)
		if picked[c.InstanceID] {
			left := c.Toughness - n
			if left <= 0 || (!hasKeyword(c, "indestructible") && c.DamageMarked >= left) {
				continue // the counters already took it
			}
			v = max(v-p.shrinkLoss(st, c, n), 0)
		}
		if !found || v < best {
			best, found = v, true
		}
	}
	return best
}

// sacrificeInReach reports whether the bot can sacrifice a creature this
// turn: an outlet on its battlefield, or a spell in hand whose additional
// cost sacrifices one and whose mana is open.
func (st *state) sacrificeInReach() bool {
	for _, b := range st.bfCards() {
		if b.Controller == st.me && hasSacrificeOutlet(b) {
			return true
		}
	}
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if h.AdditionalCost != nil && h.AdditionalCost.SacrificeOptions != nil && h.Purpose.Declares("sac_outlet") &&
			manaValue(h.ManaCost, 0) <= st.openManaOf(st.me) {
			return true
		}
	}
	return false
}

// shrinkLoss is what n -1/-1 counters cost the bot on its creature c: its
// whole worth, its declared engine included (engine_yield.go: Blood
// Artist's drain on every death), when they kill it (toughness 0 or less,
// CR 704.5f, or the damage already marked becoming lethal, CR 704.5g),
// else the worth of the power and toughness they take.
func (p *Policy) shrinkLoss(st *state, c *protocol.CardView, n int) float64 {
	left := c.Toughness - n
	if left <= 0 || (!hasKeyword(c, "indestructible") && c.DamageMarked >= left) {
		// #7615: less what its death pays (shrink_credit.go).
		return p.shrinkKillLoss(st, c, st.permanentValue(c)+p.engineYieldValue(st, c))
	}
	shrunk := *c
	shrunk.Power = max(c.Power-n, 0)
	shrunk.Toughness = c.Toughness - n
	return max(st.w.CreatureValue(c)-st.w.CreatureValue(&shrunk), 0)
}
