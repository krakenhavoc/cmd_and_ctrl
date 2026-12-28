package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_sacrifice_confirm.go is Config.WardSacrificeWeighed (#9827,
// judged121): a sacrifice ward's "sacrifice …, or it is countered" is paid
// only when the bot's answer it guards is worth more than the cheapest
// permanent that could pay it.
//
// The confirm carried no cost on its move, so choices.go's confirm arm
// priced the "yes" at the flat 1.0 against the "no" at 0.5, whatever it
// gave up. In seed 12110300 (round 8) copies of Eldrazi Confluence were
// aimed at Ulamog's Dreadsire, a 10/10 with "ward—sacrifice a permanent
// with mana value 1 or greater". Three seats paid eleven wards between
// them, two commanders (Satya, Bello) among them, for +3/-3s and a flicker
// that couldn't kill it. #9788 orders the pick after the "yes"; this is
// whether to say "yes".
//
// The prompt now declares what could pay (AcceptSacrifices, and
// AcceptSacrificeCount of them go). The "yes" is charged the cheapest that
// many of them, priced as an edict's pick (edictPickLoss), and credited
// what the bot's own answer at the ward's source does, as WardPaysForRemoval
// credits a life ward (wardedPickValue). The answer counts only when the
// stack reads it as removing the source: a declared removal, an exile,
// damage enough, or -X/-X enough summed over the bot's items at it. A pump
// or flicker that leaves the permanent where it was buys nothing, and
// neither does an item that doesn't declare it removes. Nor does one the
// rest of the stack doesn't need: in the window's replay on this branch s1
// held four copies of three +3/-3s, so two kill the Dreadsire, and it paid
// all four wards until the stack was read without each of them.
//
// The bot's item may pick more than the ward's source; only the source's
// removal is credited, so a spell with other picks is under-priced here.

// wardSacrificeValue is the price of a sacrifice ward confirm's answer: the
// "yes" when accept, the "no" otherwise. ok is false when the rule does
// not apply.
func (p *Policy) wardSacrificeValue(st *state, ch *protocol.PendingChoiceView, accept bool) (float64, string, bool) {
	if !p.cfg.WardSacrificeWeighed || ch == nil || ch.Kind != choiceConfirm || len(ch.AcceptSacrifices) == 0 ||
		!strings.HasPrefix(ch.Reason, "Ward") {
		return 0, "", false
	}
	if !accept {
		return wardDecline, "ward: let it be countered", true
	}
	n := max(ch.AcceptSacrificeCount, 1)
	if len(ch.AcceptSacrifices) < n {
		return 0, "", false
	}
	lookup := func(id string) *protocol.CardView { return st.bf[id] }
	losses := make([]float64, 0, len(ch.AcceptSacrifices))
	for _, id := range ch.AcceptSacrifices {
		losses = append(losses, p.edictPickLoss(st, []string{id}, lookup))
	}
	slices.Sort(losses)
	var cost float64
	for _, l := range losses[:n] {
		cost += l
	}
	gain := p.wardSacrificeGain(st, st.bf[ch.Source])
	if 1+gain-cost <= wardDecline {
		return 1 + gain - cost, "ward: its answer is worth less than what pays it", true
	}
	return 1 + gain - cost, "ward: pay it, the answer it guards is worth more", true
}

// wardSacrificeGain is what the bot's own answers at src are worth once its
// ward is paid: src's worth as a pick when they remove it, else nothing.
func (p *Policy) wardSacrificeGain(st *state, src *protocol.CardView) float64 {
	if src == nil || src.Controller == st.me || st.mate(src.Controller) {
		return 0
	}
	if !st.myRemovalTargets(src.InstanceID) && !(p.cfg.WardPaysForHarm && st.myHarmTargets(src)) {
		return 0
	}
	if !st.stackRemoves(src, nil) {
		return 0
	}
	// The ward guards one of the bot's items at src, and the wire doesn't
	// say which. When the stack still removes src without any one of them,
	// this payment is not needed. The wards resolve one at a time and a
	// declined item leaves the stack, so the last payments the kill needs
	// are still made: with four copies of three +3/-3s at a 10/10, two are
	// declined and two paid.
	redundant := false
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || !slices.ContainsFunc(it.Targets, func(r protocol.TargetRefView) bool { return r.ID == src.InstanceID }) {
			continue
		}
		if !st.stackRemoves(src, it) {
			return max(p.wardedPickValue(st, src.InstanceID), 0)
		}
		redundant = true
	}
	if redundant {
		return 0
	}
	return max(p.wardedPickValue(st, src.InstanceID), 0)
}

// stackRemoves reports whether the stack, without the item except (nil
// for none), removes c: stack_doom.go's read, or the -X/-X the bot's own
// spells give c, summed.
func (st *state) stackRemoves(c *protocol.CardView, except *protocol.StackItemView) bool {
	skip := ""
	if except != nil {
		skip = except.SourceCardID
	}
	if h, ok := st.stackHarmToBesides(c, true, true, skip); ok {
		if h.exiled || h.removed || isCreature(c) && damageKills(h.source, c, h.damage) {
			return true
		}
	}
	return st.myShrinkKills(c, except)
}

// myShrinkKills reports whether the -X/-X the bot's own spells on the stack
// other than except give c until end of turn, summed, takes its toughness
// to 0.
func (st *state) myShrinkKills(c *protocol.CardView, except *protocol.StackItemView) bool {
	if !isCreature(c) {
		return false
	}
	shrink := 0
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind != "spell" || except != nil && it.ID == except.ID {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID != c.InstanceID {
				continue
			}
			e := castEntryFor(card, castParams{AlternativeCost: it.AltCost, Modes: it.Modes}, targetRef{Slot: ref.Slot, Mode: ref.Mode})
			if e != nil && e.Pump != nil && e.Pump.Toughness < 0 {
				shrink -= e.Pump.Toughness
			}
		}
	}
	return shrink > 0 && shrink >= effectiveToughness(c)
}
