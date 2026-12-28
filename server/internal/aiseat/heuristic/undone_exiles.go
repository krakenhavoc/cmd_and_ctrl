package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// undone_exiles.go is #9449's Config.CreditUndoneExiles: removing the
// source of an opponent's pending "exile … until this leaves the
// battlefield" saves what it is about to exile.
//
// Seed 13690302, round 4: Bronzebeak Foragers' enters trigger targeted the
// bot's commander Omo, Queen of Vesuva. The bot held Pongify and cast it at
// its own Omo (+3.15, the Ape, since Omo was lost anyway), not at the
// Foragers (−0.16). Once the Foragers has left, its trigger exiles nothing
// (effects.ExileUntil; until_source_gone_first_test.go), so that Pongify
// keeps Omo and the other two picks.
//
// The row says so: Purpose.ExilesUntilLeaves. Oblivion Ring's older wording
// does not declare it, because its exile happens with the Ring gone too,
// and its picks are then exiled for good.
//
// So a cast or an activation that takes such a source off the battlefield
// adds what each of the bot's permanents among the item's targets is worth
// to keep, at the loss net_removal.go charges for one (ownLossValue). A
// teammate's count with Config.TeamLosses. Nothing is added:
//
//   - when the pick leaves the source there: an indestructible one that is
//     only destroyed, damage short of its toughness or from a source it is
//     protected from, one with a shield counter, a regeneration shield or a
//     free save, a tap or a steal;
//   - when the item does nothing anyway: something above it counters it, or
//     the stack already takes its source;
//   - for a permanent something else on the stack takes too, or that the
//     same move gives up.
//
// A plain `remove` is read as a destroy, as stack_doom.go and
// destroy_kept_picks.go read it. The few such spells that leave the
// permanent there (Turn to Frog) are credited wrongly.
//
// Held removal goes for it (holdsRemovalUnless): the exile won't wait for
// the end step.
//
// salvagesDoomed (net_removal.go) then stops reading the bot's commander as
// lost while such a move on offer clears InstantThreshold, as
// salvage_answer.go does for a counter. Its loss is capped at the tax and
// its power, so the Ape would outbid keeping Omo. An ordinary creature
// keeps the comparison of the two prices.

// untilLeavesSource is the permanent whose leaving undoes stack item it, an
// opponent's exile until its source leaves; nil for any other item, and for
// one that something above it counters.
func (st *state) untilLeavesSource(i int) *protocol.CardView {
	it := &st.view.StackItems[i]
	if it.Controller == st.me || st.mate(it.Controller) || len(it.Targets) == 0 {
		return nil
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		return nil
	}
	switch it.Kind {
	case "activated":
		if pv := st.stackItemPurpose(it); pv == nil || !pv.ExilesUntilLeaves {
			return nil
		}
	case "triggered":
		if !triggerExilesUntilLeaves(src, it) {
			return nil
		}
	default:
		return nil
	}
	for j := i + 1; j < len(st.view.StackItems); j++ {
		if c := st.view.StackItems[j].CountersItem; c != "" && c == it.ID {
			return nil
		}
	}
	return src
}

// triggerExilesUntilLeaves reports whether triggered item it comes from a
// row of src that declares ExilesUntilLeaves.
func triggerExilesUntilLeaves(src *protocol.CardView, it *protocol.StackItemView) bool {
	r := triggeredRowOf(src, it)
	return r != nil && r.Purpose != nil && r.Purpose.ExilesUntilLeaves
}

// triggeredRowOf is the row of src triggered item it comes from: the one its
// label names, or src's only triggered row. Nil when neither decides.
func triggeredRowOf(src *protocol.CardView, it *protocol.StackItemView) *protocol.AbilityRowView {
	rows := triggeredRows(src)
	label := strings.ToLower(it.Label)
	for _, r := range rows {
		if r.Label != "" && strings.HasSuffix(label, strings.ToLower(r.Label)) {
			return r
		}
	}
	if len(rows) == 1 {
		return rows[0]
	}
	return nil
}

// undoneExiles is what a move keeps on the battlefield by taking the
// sources that leaves names off it. spent are the permanents the move
// itself gives up.
func (p *Policy) undoneExiles(st *state, leaves func(src *protocol.CardView) bool, spent []string) float64 {
	if !p.cfg.CreditUndoneExiles || st.view == nil {
		return 0
	}
	var v float64
	var seen []string
	for i := range st.view.StackItems {
		src := st.untilLeavesSource(i)
		if src == nil || !leaves(src) || st.doomedOnStack(src, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack) {
			continue
		}
		for _, ref := range st.view.StackItems[i].Targets {
			c := st.bf[ref.ID]
			if c == nil || slices.Contains(seen, ref.ID) || slices.Contains(spent, ref.ID) ||
				!(c.Controller == st.me && !st.passesAway(c) || p.teamLossCard(st, c)) || p.takenBesides(st, c, src.InstanceID) {
				continue
			}
			seen = append(seen, ref.ID)
			v += p.ownLossValue(st, c) * st.sweepLeaves(p.cfg, c) * st.sweepLeaves(p.cfg, src)
		}
	}
	return v
}

// takenBesides reports whether the stack takes c by an item whose source is
// not src.
func (p *Policy) takenBesides(st *state, c *protocol.CardView, src string) bool {
	if h, ok := st.stackHarmToBesides(c, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack, src); ok &&
		(h.exiled || h.removed || isCreature(c) && damageKills(h.source, c, h.damage)) {
		return true
	}
	for i := range st.view.StackItems {
		if targetsID(&st.view.StackItems[i], c.InstanceID) {
			if o := st.untilLeavesSource(i); o != nil && o.InstanceID != src {
				return true
			}
		}
	}
	return false
}

// ownLossValue is what losing permanent c costs its controller, the bot or
// its teammate: its value, and for a commander its owner casts again no
// more than the tax and a turn of it.
func (p *Policy) ownLossValue(st *state, c *protocol.CardView) float64 {
	loss := st.permanentValue(untappedLoss(p.cfg, c))
	if c.IsCommander && c.Owner == c.Controller {
		loss = min(loss, 2*st.w.CommanderTax+p.cfg.DamageToOpponent*float64(max(c.Power, 0)))
	}
	return loss
}

// takesOff reports whether a pick of opposing permanent c takes it off the
// battlefield: e is its declared entry, removes that its statement declares
// it removes, and sure that it does so by an exile or a bounce.
func (p *Policy) takesOff(st *state, c, source *protocol.CardView, e *protocol.TargetPurposeView, removes, sure bool) bool {
	saved := func() bool {
		_, free := p.freeSaveCost(st, c, true)
		return free || killShielded(c)
	}
	if e != nil {
		switch {
		case e.Exiles || e.Flickers || e.FlickersLater:
			return true
		case e.Damage > 0 && !e.DamageIsX:
			return isCreature(c) && damageKills(source, c, st.pickDamageTo(c, e.Damage)) && !saved()
		case e.Pump != nil && e.Pump.Toughness < 0:
			return isCreature(c) && effectiveToughness(c)+e.Pump.Toughness <= 0
		case e.PhasesOut || e.Taps != "" || e.Threatens || e.Animates:
			return false
		}
	}
	if !removes || !plainPick(e) {
		return false
	}
	return sure || !hasKeyword(c, "indestructible") && !saved()
}

// castUndoneExiles is undoneExiles for a cast.
func (p *Policy) castUndoneExiles(st *state, card *protocol.CardView, cp castParams, targets []targetRef) float64 {
	if !p.cfg.CreditUndoneExiles || card == nil || isPermanentSpell(card) || len(st.view.StackItems) == 0 {
		return 0
	}
	spent := slices.Clone(cp.SacrificeIDs)
	for _, t := range targets {
		if t.Kind == "card" && p.castRemovesOwn(st, card, cp, t) {
			spent = append(spent, t.ID)
		}
	}
	return p.undoneExiles(st, func(src *protocol.CardView) bool {
		return slices.ContainsFunc(targets, func(t targetRef) bool {
			return t.Kind == "card" && t.ID == src.InstanceID && p.castTakesOff(st, card, cp, t, src)
		})
	}, spent)
}

// castTakesOff is takesOff for pick t of a cast.
func (p *Policy) castTakesOff(st *state, card *protocol.CardView, cp castParams, t targetRef, src *protocol.CardView) bool {
	if card.Purpose != nil && card.Purpose.Steals {
		return false
	}
	pv := castStatementPurpose(card, cp, t)
	bounces := pv != nil && pv.RemovesByBounce
	if qualifiesOnly(pv) && p.cfg.BareModesRemove {
		pv = bareModeCardPurpose(card, cp, t)
	}
	e := entryAtX(castEntryFor(card, cp, t), cp.XValue, p.cfg.PriceXPumps)
	return p.takesOff(st, src, card, e, bounces || removesOwn(pv), bounces || castRemovesByExile(card, cp))
}

// rowUndoneExiles is undoneExiles for an activation. `remove` alone is a
// tap or a steal as often as not on a row, so the row must say how
// (activated_removal_doom.go).
func (p *Policy) rowUndoneExiles(st *state, src *protocol.CardView, ap activateParams) float64 {
	if !p.cfg.CreditUndoneExiles || src == nil || len(st.view.StackItems) == 0 {
		return 0
	}
	return p.undoneExiles(st, func(c *protocol.CardView) bool {
		return slices.ContainsFunc(ap.Targets, func(t targetRef) bool {
			if t.Kind != "card" || t.ID != c.InstanceID {
				return false
			}
			pv := rowPickPurpose(rowAt(src, ap.AbilityIndex), ap, t)
			sure := pv != nil && (pv.RemovesByExile || pv.RemovesByBounce)
			e := entryAtX(rowEntryFor(src, ap.AbilityIndex, t), ap.XValue, p.cfg.PriceXPumps)
			return p.takesOff(st, c, src, e, sure || pv != nil && pv.DestroysTarget, sure)
		})
	}, ap.SacrificeIDs)
}

// undoesExile reports whether cast m keeps a permanent of the bot's this
// way, so a hold has no window to wait for.
func (p *Policy) undoesExile(st *state, m legal.Move) bool {
	if !p.cfg.CreditUndoneExiles || m.Kind != legal.KindCast || len(st.view.StackItems) == 0 {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	return p.castUndoneExiles(st, card, cp, spellTargets(card, cp)) > 0
}

// undoOnOffer reports whether a move in this window undoes stack item it,
// which exiles until its source leaves, for more than InstantThreshold.
func (p *Policy) undoOnOffer(st *state, it *protocol.StackItemView) bool {
	if !p.cfg.CreditUndoneExiles {
		return false
	}
	i := slices.IndexFunc(st.view.StackItems, func(o protocol.StackItemView) bool { return o.ID == it.ID })
	if i < 0 {
		return false
	}
	src := st.untilLeavesSource(i)
	if src == nil {
		return false
	}
	for _, m := range st.landChoices {
		var worth float64
		switch m.Kind {
		case legal.KindCast:
			cp := decode[castParams](m.Params)
			card := st.castCard(cp)
			targets := spellTargets(card, cp)
			if len(targets) != 1 || targets[0].ID != src.InstanceID {
				continue
			}
			if worth = p.castUndoneExiles(st, card, cp, targets); worth > 0 {
				worth -= p.removalReturnsValue(st, targets, func(t targetRef) *protocol.TargetPurposeView { return castEntryFor(card, cp, t) })
			}
		case legal.KindActivate:
			ap := decode[activateParams](m.Params)
			if len(ap.Targets) != 1 || ap.Targets[0].ID != src.InstanceID {
				continue
			}
			worth = p.rowUndoneExiles(st, st.bf[ap.SourceCardID], ap)
		default:
			continue
		}
		if worth != 0 && worth+st.cardTargetValue(p.cfg, src.InstanceID) > p.cfg.InstantThreshold {
			return true
		}
	}
	return false
}
