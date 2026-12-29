package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_spells.go is #9479's Config.PriceTapSpells: a spell that only taps its
// targets (Pressure Point's "Tap target creature. Draw a card.", Downpour) is
// worth what the tap stops.
//
// Such a card declared `restrict` and nothing about its target, so its pick
// was priced as removal: +8.70 at an opponent's 5/5 before attacks, and still
// +7.39 at the same 5/5 already tapped. tap_entries.go (#7627) reads a target
// entry that says `taps` on a cast too, but no spell said it. The plain ones do
// now.
//
// With the switch on, an opposing pick of such a cast is worth tapStops:
//
//   - on the bot's team's turn, before blocks: the attack it opens
//     (openedAttack), the teammate's attackers included when they have
//     attacked or are sure to (teamSwingState);
//   - on the active side's turn, before attackers: the share of the creature
//     tap_targets.go gives an ability, or what the crack-back at the bot is
//     less without it (crack_back.go) when that is more, so the bot's life
//     counts, up to tapSaveCap of the creature's removal price;
//   - otherwise nothing. Nor is a creature already tapped, one that can't
//     attack or block, or one that a tap of the bot's team on the stack
//     already takes.
//
// A cast costs a card, so it gets no share for a tap that changes no attack
// (freeTapValue). A pick of the teammate's untapped creature costs what tapping
// one of the bot's own costs it (teamTapCost). The rest of the card (a draw, a
// scry, a Clue) is priced by its purpose, once.
//
// The switch ships OFF. In #9479's arena (taps-battle, two seats with the
// price against two without, both seatings) the seats with it won 37 of 96
// games: they stopped tapping tapped creatures, but held the spells where the
// removal price casts them before attacking
// (docs/bot-measurements/9479-a-tap-spell-is-worth-the-attack-it-stops.md).
// `heuristic-with:PriceTapSpells` seats it on in the arena. Off, a cast's tap
// entry is read as none (spellTapEntry) and the pick is priced as removal, as
// before the cards declared it.

// tapSaveCap is the part of a creature's removal price a tap of it can be
// worth, whatever life it saves: a removal stops the later attacks too, so it
// is the better answer to the same creature.
const tapSaveCap = 0.75

// Config.TapSpellsByTurn is the third version (#9479). In the head to head
// the removal price was right where it cast these spells most, on the bot's
// own turn before combat (471 of 477 casts): the tap opens the attack there,
// and the lower attack price held the cards. It was wrong at a creature
// already tapped (102 of the 477) and at a creature that can't block, where
// it stops nothing, and on another player's turn, where it ignored the bot's
// life. So the removal price is kept only for an untapped opposing creature
// that could block, on the bot's turn before blocks (removalPricedTap); every
// other pick is priced as PriceTapSpells prices it.

// spellTapEntry is e, or nil when its pick t is priced as removal: e only
// taps and neither switch is on, or TapSpellsByTurn keeps the removal price
// for t (removalPricedTap).
func (p *Policy) spellTapEntry(st *state, t targetRef, e *protocol.TargetPurposeView) *protocol.TargetPurposeView {
	if e == nil || e.Taps == "" || p.cfg.PriceTapSpells {
		return e
	}
	if !p.cfg.TapSpellsByTurn || p.removalPricedTap(st, t, e) {
		return nil
	}
	return e
}

// removalPricedTap reports whether TapSpellsByTurn keeps the removal price
// for a tap of pick t: an untapped opposing creature, not already the pick of
// the team's own tap on the stack, that could block, on the bot's turn before
// blockers are declared.
func (p *Policy) removalPricedTap(st *state, t targetRef, e *protocol.TargetPurposeView) bool {
	if !st.myTurn || e.Taps != "tap" || t.Kind == "player" {
		return false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat", "declare_attackers":
	default:
		return false
	}
	c := st.bf[t.ID]
	if c == nil || c.Tapped || st.ally(c.Controller) || !isCreature(c) || hasRestriction(c, "cant_block") {
		return false
	}
	return !st.pendingTaps()[c.InstanceID]
}

// tapSpellDelta is what tapStops gives a cast's tapped picks over the
// freeTapValue pricedTargetsGross gave them.
func (p *Policy) tapSpellDelta(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.PriceTapSpells && !p.cfg.TapSpellsByTurn || !p.cfg.PriceTargetPurposes {
		return 0
	}
	var priced, opposing []*protocol.CardView
	var cost float64
	for _, t := range targets {
		e := entryOf(t)
		if t.Kind == "player" || !p.tapsEntry(e) {
			continue
		}
		c, _ := p.tapEntryPick(st, t, e)
		if c == nil {
			continue
		}
		priced = append(priced, c)
		if !st.mateCard(c) {
			opposing = append(opposing, c)
		} else if e.Taps == "tap" && !c.Tapped {
			cost += p.teamTapCost(st, c)
		}
	}
	if len(priced) == 0 {
		return 0
	}
	return p.tapStops(st, opposing) - cost - p.freeTapValue(st, priced)
}

// tapStops is what tapping picks, opposing creatures, stops now.
func (p *Policy) tapStops(st *state, picks []*protocol.CardView) float64 {
	pending := st.pendingTaps()
	var up []*protocol.CardView
	for _, c := range picks {
		if !c.Tapped && !st.ally(c.Controller) && !pending[c.InstanceID] {
			up = append(up, c)
		}
	}
	if st.myTurn {
		if len(up) == 0 {
			return 0
		}
		ns := st.teamSwingState(p, pending)
		for i, c := range up {
			up[i] = ns.bf[c.InstanceID]
		}
		return p.openedAttack(ns, up, true)
	}
	var share float64
	skip := map[string]bool{}
	for _, c := range up {
		if st.tapStopsAttack(c) && !hasRestriction(c, "cant_attack") {
			skip[c.InstanceID] = true
			share += tapAttackShare * st.w.CreatureValue(c) * p.cfg.RemovalConfidence
		}
	}
	if len(skip) == 0 {
		return 0
	}
	home := homeBlockers(st)
	with, killsWith := p.crackBackKept(st, home, pending)
	for id := range pending {
		skip[id] = true
	}
	without, killsWithout := p.crackBackKept(st, home, skip)
	saved := p.crackCost(st, with, killsWith) - p.crackCost(st, without, killsWithout)
	return max(share, min(saved, share*tapSaveCap/tapAttackShare))
}

// teamSwingState is st with the attack the bot's team makes this turn read as
// the bot's own: the teammate's creatures that have attacked, and the others
// when the bot may count on them (mateJoins). pending is out of the way of it,
// tapped. It is st itself when neither changes anything.
func (st *state) teamSwingState(p *Policy, pending map[string]bool) *state {
	team := st.teamPlay()
	if !team && len(pending) == 0 {
		return st
	}
	joins := st.mateJoins()
	cards := copyCards(st)
	for i := range cards {
		c := &cards[i]
		if pending[c.InstanceID] {
			c.Tapped = true
		}
		if team && st.mateCard(c) && isCreature(c) && (joins || c.AttackingTarget != "") {
			c.Controller = st.me
		}
	}
	return p.forecastState(st, cards)
}

// teamTapCost is what tapping c, an untapped creature of the bot's team, costs
// the team: the attack it gives up and the block (tapCreatureCost). A person's
// creature is charged its attack as the bot's own is.
func (p *Policy) teamTapCost(st *state, c *protocol.CardView) float64 {
	if c.Controller == st.me {
		return p.tapCreatureCost(st, c)
	}
	ns := st.asMine(p, c.InstanceID)
	return p.tapCreatureCost(ns, ns.bf[c.InstanceID])
}

// asMine is st with the teammate's permanent id under the bot's control, and
// with it the teammate's items on the stack: its own trigger that targets the
// permanent is not an opponent's.
func (st *state) asMine(p *Policy, id string) *state {
	cards := copyCards(st)
	for i := range cards {
		if cards[i].InstanceID == id {
			cards[i].Controller = st.me
		}
	}
	ns := p.forecastState(st, cards)
	ns.view.StackItems = slices.Clone(st.view.StackItems)
	for i := range ns.view.StackItems {
		if it := &ns.view.StackItems[i]; st.ally(it.Controller) {
			it.Controller = st.me
		}
	}
	return ns
}

// pendingTaps is the permanents a tap of the bot's team on the stack is
// already aimed at: a spell's, or an activated row's, that only taps, or
// returns what it exiles tapped (tapped_flicker.go).
func (st *state) pendingTaps() map[string]bool {
	var out map[string]bool
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if !st.ally(it.Controller) {
			continue
		}
		for _, ref := range it.Targets {
			taps := false
			switch it.Kind {
			case "spell":
				cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
				e := castEntryFor(st.stack[it.SourceCardID], cp, targetRef{Slot: ref.Slot, Mode: ref.Mode})
				taps = e != nil && e.Taps == "tap"
			case "activated":
				_, row := st.stackItemRow(it)
				taps = row != nil && (tapOnlyLabel(row.Label) || flickersTapped(row))
			}
			if taps {
				if out == nil {
					out = map[string]bool{}
				}
				out[ref.ID] = true
			}
		}
	}
	return out
}
