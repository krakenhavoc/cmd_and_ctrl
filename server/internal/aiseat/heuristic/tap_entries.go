package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_entries.go is #7627's Config.PriceTapEntries: a pick a clause only
// taps (TargetPurpose.Taps) is worth what the tap stops.
//
// tap_targets.go reads "tap target creature" from an ability's text, and
// most triggers don't say it that way: Gustcloak Cavalier's "you may tap
// target creature" took a Sludge Monster that was already tapped, at
// +12.65, over the one creature that could still block
// (judged-560c3b2e-1817-s2), and Merrow Reejerey's "tap or untap target
// permanent" a creature of a player the bot was not attacking, at +14.57
// (judged-c55f4351-1442-s0). A noncreature artifact was priced as
// destroyed: Laser Screwdriver tapped a Darksteel Citadel over surveilling
// (judged-bb466bb7-751-s2). A pick is now priced
//
//   - an opposing creature: tapPicksValue, the blocker or the attacker the
//     tap stops, together with the move's other tapped picks;
//   - any other opposing permanent, at nothing. What a tapped land or
//     rock keeps its controller from casting is not read;
//   - the bot's own: a tapped one OwnPermanentTarget when the clause may
//     untap it, an untapped one nothing then, and minus as much when the
//     clause can only tap it.
//
// When a trigger's tap changes no attack the planner would make, its pick
// is still not a coin flip: one that could block the player the bot is
// attacking, or before attacks the opponent lowest on life, gets a small
// share of its worth (freeTapValue). A paid tap does not. Once attackers
// are declared, the share goes only to a pick that could block one of them
// (Config.FreeTapNeedsBlock): a ground creature can't block the flyer.
//
// A mode that only taps is worth its best pick, so Retreat to Coralhelm
// scries when no tap does anything. An activated row that declares it and
// stops nothing is not worth its cost.

// tapsEntry reports whether e declares that its clause only taps the pick.
func (p *Policy) tapsEntry(e *protocol.TargetPurposeView) bool {
	return p.cfg.PriceTapEntries && e != nil && e.Taps != ""
}

// tapEntryPick prices a pick of an entry that only taps. creature is the
// opposing creature to price with tapPicksValue, nil when v is the whole
// price. With Config.TapsSpareTeammate a teammate's permanent is priced
// as the bot's own (#10134): at Emperor, seed 16720303 turn 7, the
// emperor's Laser Screwdriver ("{1}, {T}: Tap target artifact.",
// declared as a tap) tapped its teammate's Giggling Skitterspike in that
// teammate's upkeep at +1.51. The row isn't tap-only text, so tapsOwn
// (#10044) never saw it.
func (p *Policy) tapEntryPick(st *state, t targetRef, e *protocol.TargetPurposeView) (creature *protocol.CardView, v float64) {
	c := st.bf[t.ID]
	switch {
	case t.Kind == "player" || c == nil:
		return nil, 0
	case c.Controller != st.me && !st.tapsMateCard(c):
		if isCreature(c) {
			return c, 0
		}
		return nil, 0
	case e.Taps == "tap_or_untap":
		if c.Tapped {
			return nil, p.cfg.OwnPermanentTarget
		}
		return nil, 0
	case c.Tapped:
		return nil, 0
	}
	return nil, -p.cfg.OwnPermanentTarget
}

// freeTapShare is the share of a creature's worth a trigger's tap of it is
// given for the block it could have made.
const freeTapShare = 0.1

// freeTapValue is tapPicksValue for a tap that costs nothing.
func (p *Policy) freeTapValue(st *state, picks []*protocol.CardView) float64 {
	v := p.tapPicksValue(st, picks)
	if len(picks) == 0 || !st.myTurn {
		return v
	}
	facing := map[string]bool{}
	switch st.step {
	case "precombat_main", "begin_combat":
		var low *SeatEval
		for _, o := range st.opps {
			if !o.Eliminated && (low == nil || o.Life < low.Life) {
				low = o
			}
		}
		if low != nil {
			facing[low.ID] = true
		}
	case "declare_attackers":
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && c.AttackingTarget != "" {
				facing[c.AttackingTarget] = true
			}
		}
	}
	for _, c := range picks {
		if facing[c.Controller] && !c.Tapped && !hasRestriction(c, "cant_block") &&
			(!p.cfg.FreeTapNeedsBlock || st.step != "declare_attackers" || st.blocksOurAttacker(c)) {
			v += freeTapShare * st.w.CreatureValue(c)
		}
	}
	return v
}

// blocksOurAttacker reports whether c could block one of the bot's
// creatures attacking its controller (Config.FreeTapNeedsBlock).
func (st *state) blocksOurAttacker(c *protocol.CardView) bool {
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller == st.me && a.AttackingTarget == c.Controller && couldBlock(st, c.Controller, a, c) {
			return true
		}
	}
	return false
}

// onlyTapsPurpose is pv's entry when every target it declares is only
// tapped, nil otherwise.
func (p *Policy) onlyTapsPurpose(pv *protocol.PurposeView) *protocol.TargetPurposeView {
	if pv == nil || pv.Targets == nil || len(*pv.Targets) == 0 {
		return nil
	}
	for i := range *pv.Targets {
		if !p.tapsEntry(&(*pv.Targets)[i]) {
			return nil
		}
	}
	return &(*pv.Targets)[0]
}

// tapClausePicks is bestClausePicks for a clause that only taps: its best
// pick, or the best it must make. ok is false for every other bullet.
func (p *Policy) tapClausePicks(st *state, b *protocol.ModeOptionView, c *protocol.LegalTargetsView) (float64, bool) {
	e := p.onlyTapsPurpose(b.Purpose)
	if e == nil {
		return 0, false
	}
	best, found := 0.0, c.Min == 0
	for _, id := range c.Cards {
		creature, v := p.tapEntryPick(st, targetRef{Kind: "card", ID: id}, e)
		if creature != nil {
			v = p.tapPicksValue(st, []*protocol.CardView{creature})
		}
		if !found || v > best {
			best, found = v, true
		}
	}
	return best, true
}

// tapRowValue is what an activated row that declares it only taps is worth
// with these picks. ok is false for every other row, and for one whose text
// already says so ("Tap target creature"), which tap_targets.go prices.
func (p *Policy) tapRowValue(st *state, row *protocol.ActivatedAbilityView, targets []targetRef) (float64, bool) {
	if row == nil || len(targets) == 0 || tapOnlyLabel(row.Label) {
		return 0, false
	}
	e := p.onlyTapsPurpose(row.Purpose)
	if e == nil {
		return 0, false
	}
	var creatures []*protocol.CardView
	var v float64
	for _, t := range targets {
		c, own := p.tapEntryPick(st, t, e)
		if c != nil {
			creatures = append(creatures, c)
		}
		v += own
	}
	return v + p.tapPicksValue(st, creatures), true
}

// triggerTaps reports whether the trigger a pick_target answers declares
// that it only taps, which is then read before its text.
func (p *Policy) triggerTaps(st *state, ch *protocol.PendingChoiceView) bool {
	src := st.bf[ch.Source]
	return src != nil && src.Controller == st.me && p.onlyTapsPurpose(triggerRowTargets(src, ch.SharedTargetKey)) != nil
}
