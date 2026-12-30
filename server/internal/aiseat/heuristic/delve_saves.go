package heuristic

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// delve_saves.go is Config.DelveSavesMana (#7318): the bot pays for a
// delve spell with graveyard cards it cannot use when the mana that saves
// has a use this turn.
//
// Every graveyard card a payment exiles costs Config.FuelIdle, for a use
// the policy cannot see, and the mana it saves is worth nothing to the
// price. So Treasure Cruise was cast for {7}{U} (+0.10) with thirteen dead
// cards in the graveyard, over delving seven (−1.75), and the bot later
// discarded a Signet it could have cast (judged-078ef0df-2808-s0).
//
// The enumerator offers a delve spell twice: with the fewest cards the mana
// needs, and with as many as the cost takes (ADR 0100). When the decision
// makes the first, this makes the second instead if
//
//   - nothing the bot can see of its own uses its graveyard (usesGraveyard),
//     and none of the extra cards can be cast from there; and
//   - the bot can spend more on the rest of its hand after the cheaper
//     payment than after the dearer one (handSpend): casts on offer now, and
//     instants it holds up.
//
// It chooses between two payments of a cast already decided. It never makes
// the bot cast a delve spell it would not have cast.

// graveyardUseRe finds a row that reads or spends cards in the bot's
// graveyard. "Put into a graveyard from the battlefield" is not one.
var graveyardUseRe = regexp.MustCompile(`(?:from|in) (?:your|a|any|all|each player's) graveyards?`)

// delveSaves moves decision d from a delve spell's dearer payment to its
// fuller delve, and the plan member at d's move with it.
func (p *Policy) delveSaves(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, []aiseat.PlanMember) {
	if !p.cfg.DelveSavesMana || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, plan
	}
	m := moves[d.Index]
	cp := decode[castParams](m.Params)
	card := st.castSource(cp.InstanceID)
	if card == nil || m.Cost == nil {
		return d, plan
	}
	best := -1
	for i := range moves {
		n := moves[i]
		if i == d.Index || n.Kind != legal.KindCast || n.Cost == nil ||
			manaValue(n.Cost.Mana, 0) >= manaValue(m.Cost.Mana, 0) || !sameCastBesidesDelve(m, n) {
			continue
		}
		if best < 0 || manaValue(n.Cost.Mana, 0) < manaValue(moves[best].Cost.Mana, 0) {
			best = i
		}
	}
	if best < 0 || st.usesGraveyard(card) {
		return d, plan
	}
	for _, id := range decode[castParams](moves[best].Params).DelveIDs {
		if slices.Contains(cp.DelveIDs, id) {
			continue
		}
		if c := st.graveyard[id]; c == nil || castableFromHere(c) {
			return d, plan
		}
	}
	open := st.openManaOf(st.me)
	wants := p.handWants(st, moves, cp.InstanceID)
	before := mostSpent(wants, open-manaValue(m.Cost.Mana, 0))
	after := mostSpent(wants, open-manaValue(moves[best].Cost.Mana, 0))
	if after <= before {
		return d, plan
	}
	for k := range plan {
		if plan[k].Index == d.Index {
			plan[k].Index, plan[k].Label = best, moves[best].Label
		}
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s; delved, %d more mana for the hand", d.Reason, after-before)}, plan
}

// sameCastBesidesDelve reports whether two casts are one announcement paid
// two ways: every parameter agrees but the delve and the sources the
// auto-tapper leaves alone.
func sameCastBesidesDelve(a, b legal.Move) bool {
	var pa, pb map[string]json.RawMessage
	if json.Unmarshal(a.Params, &pa) != nil || json.Unmarshal(b.Params, &pb) != nil {
		return false
	}
	for _, k := range []string{"delve_ids", "locked_sources"} {
		delete(pa, k)
		delete(pb, k)
	}
	return maps.EqualFunc(pa, pb, func(x, y json.RawMessage) bool { return string(x) == string(y) })
}

// usesGraveyard reports whether anything the bot can see of its own, the
// spell being cast aside, wants cards in its graveyard: a row that reads
// it, a card castable from it, another delve spell, or a card in hand that
// targets a card there.
func (st *state) usesGraveyard(cast *protocol.CardView) bool {
	uses := func(c *protocol.CardView) bool {
		if c.InstanceID == cast.InstanceID {
			return false
		}
		if c.Delve != nil {
			return true
		}
		if c.LegalTargets != nil && slices.ContainsFunc(c.LegalTargets.Cards, func(id string) bool { return st.graveyard[id] != nil }) {
			return true
		}
		for i := range c.AbilityRows {
			if graveyardUseRe.MatchString(strings.ToLower(c.AbilityRows[i].Label)) {
				return true
			}
		}
		return false
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me && uses(c) {
			return true
		}
	}
	for _, c := range st.mine {
		if uses(c) {
			return true
		}
	}
	return slices.ContainsFunc(st.myGraveyardCards(), func(c *protocol.CardView) bool { return castableFromHere(c) || uses(c) })
}

// handWants is the mana cost of each other card the bot could spend mana
// on this turn cycle: its cheapest cast on offer that is worth making, or
// that is a mana rock (idleRock casts one with spare mana), and an instant
// in hand, held up.
func (p *Policy) handWants(st *state, moves []legal.Move, except string) []int {
	costs := map[string]int{}
	for i := range moves {
		if moves[i].Kind != legal.KindCast || moves[i].Cost == nil {
			continue
		}
		id := decode[castParams](moves[i].Params).InstanceID
		c := st.mine[id]
		if id == except || c == nil {
			continue
		}
		worth := i < len(st.generalVals) && st.generalVals[i] > p.cfg.LeftoverThreshold
		if !worth && !p.isIdleRock(st, moves[i]) {
			continue
		}
		n := manaValue(moves[i].Cost.Mana, 0)
		if old, ok := costs[id]; !ok || n < old {
			costs[id] = n
		}
	}
	for _, c := range st.seatHand() {
		if _, ok := costs[c.InstanceID]; !ok && c.InstanceID != except && isType(&c, "instant") {
			costs[c.InstanceID] = manaValue(c.ManaCost, 0)
		}
	}
	return slices.Collect(maps.Values(costs))
}

// mostSpent is the most mana of at most budget that some of costs take.
func mostSpent(costs []int, budget int) int {
	if budget <= 0 {
		return 0
	}
	can := make([]bool, budget+1)
	can[0] = true
	for _, c := range costs {
		for b := budget; c > 0 && b >= c; b-- {
			can[b] = can[b] || can[b-c]
		}
	}
	for b := budget; ; b-- {
		if can[b] {
			return b
		}
	}
}
