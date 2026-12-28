package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_twice.go is #9182: three plays that were paid for something an
// item already on the stack does anyway. Each has its own switch.
//
//   - Config.StackDoomReadsEachExile. An enters trigger whose source
//     declares enters_exiles_each_opponent (Bronzebeak Foragers, Grasp of
//     Fate) takes its picks, so removal at one of them is worth nothing,
//     as itemDestroys (stack_destroy_rows.go) reads a destroy. The bot
//     aimed a free Path to Exile at the Legion Lieutenant its own
//     Foragers trigger was exiling (seed 9300201, turn 6).
//   - Config.TokenWaitsForSweep. A creature token made under a sweep that
//     will take it is made after the sweep instead. With its own Fumigate
//     on the stack the bot paid {B} and 1 life for a 1/1 (seed 9300201,
//     turn 9).
//   - Config.CopyCountsOriginalSweep. A copy of a sweep is priced on what
//     the original leaves. Reverberate copied an Earth for X=6 and killed
//     nothing the Earth did not (seed 9300102, turn 6).

// itemExilesEach reports whether stack item it is an enters trigger that
// exiles up to one permanent of each opponent, with c among its targets
// (Config.StackDoomReadsEachExile). An exile takes an indestructible
// permanent too.
func (st *state) itemExilesEach(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.stackEachExile || it.Kind != "triggered" ||
		!slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool { return ref.ID == c.InstanceID }) {
		return false
	}
	src := st.bf[it.SourceCardID]
	return src != nil && src.Purpose != nil && src.Purpose.EntersExilesEachOpponent && st.entersRowItem(src, it)
}

// tokenWaitsForSweep reports whether m is an activation that only makes
// creature tokens, all of which a sweep on the stack will take
// (Config.TokenWaitsForSweep). The row is on offer again once the sweep
// has resolved.
//
// Not held: a row that costs another permanent or does anything besides
// the tokens, one of the bot's boards that is paid for deaths, and a token
// the sweep may spare. A row's purpose does not say the token's subtypes,
// so a sweep that spares a subtype holds nothing; nor does a damage or
// -N/-N sweep when the token's size is undeclared or an anthem of the
// bot's may raise it.
func (p *Policy) tokenWaitsForSweep(st *state, m legal.Move) bool {
	if !p.cfg.TokenWaitsForSweep || m.Kind != legal.KindActivate || len(st.view.StackItems) == 0 {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me || !onlyMakesCreatureTokens(row.Purpose) ||
		len(ap.Targets) > 0 || len(ap.SacrificeIDs) > 0 || len(ap.ExilePermanentIDs) > 0 || st.deathPayoffRows(nil) > 0 {
		return false
	}
	body := tokenBody(row.Purpose)
	sized := body != nil && !st.ownAnthem()
	if body == nil {
		body = declaredTokenBody(0, 0, row.Purpose.CreatureTokenKeywords)
	}
	body.TypeLine, body.Controller, body.Owner = "Token Creature", st.me, st.me
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		for _, s := range st.itemSweeps(i) {
			if s.SparesSubtype != "" || s.SparesChosenType || s.ByVote || sweepBelowXFloor(s, it.XValue) ||
				(!sized && (s.How == "damage" || s.How == "minus")) {
				continue
			}
			if st.sweepRemoves(body, s, it.Controller, it.XValue) >= 1 {
				return true
			}
		}
	}
	return false
}

// onlyMakesCreatureTokens reports whether purpose pv makes creature tokens
// and declares nothing else the bot prices.
func onlyMakesCreatureTokens(pv *protocol.PurposeView) bool {
	if pv == nil || pv.CreatureTokens <= 0 || pv.Tokens > pv.CreatureTokens {
		return false
	}
	rest := *pv
	rest.Tokens, rest.CreatureTokens = 0, 0
	return !rest.Priced()
}

// ownAnthem reports whether a permanent of the bot's declares an anthem.
func (st *state) ownAnthem() bool {
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && len(c.Anthems) > 0 {
			return true
		}
	}
	return false
}

// itemSweeps is the sweeps the stack item at index i declares, as
// stackSweepShare reads them: a trigger's, or a spell's for the way it was
// cast. None for a spell that an item above it counters.
func (st *state) itemSweeps(i int) []*protocol.SweepView {
	it := &st.view.StackItems[i]
	if sw := st.triggerSweep(it); sw != nil {
		return []*protocol.SweepView{sw}
	}
	card := st.stack[it.SourceCardID]
	if it.Kind != "spell" || card == nil || st.counteredOnStack(i) {
		return nil
	}
	var out []*protocol.SweepView
	for _, pv := range stackItemPurposes(card, it) {
		if pv.Sweep != nil {
			out = append(out, pv.Sweep)
		}
	}
	return out
}

// sweptBefore is what the original of a copied sweep does to each
// permanent it reaches.
type sweptBefore struct {
	// gone: the original takes it, so the copy can't.
	gone bool
	// hurt is the damage or the -N of an original it lives through. The
	// copy's adds to it: two sweeps for 3 kill a 5/5.
	hurt int
}

// copiedSweepValue is price, run with the bot's sweeps read on the board
// that stack item it leaves (Config.CopyCountsOriginalSweep). It is only
// price when the switch is off, or it declares no sweep, will be
// countered, or picks a player, whom the copy need not pick.
//
// The copy resolves first, but the two together do the same in either
// order, so what the copy adds is what it takes after the original.
func (p *Policy) copiedSweepValue(st *state, it *protocol.StackItemView, price func() float64) float64 {
	if !p.cfg.CopyCountsOriginalSweep || it == nil ||
		slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool { return ref.Kind == "player" }) {
		return price()
	}
	i := slices.IndexFunc(st.view.StackItems, func(o protocol.StackItemView) bool { return o.ID == it.ID })
	if i < 0 {
		return price()
	}
	sweeps := st.itemSweeps(i)
	if len(sweeps) == 0 {
		return price()
	}
	swept := map[string]sweptBefore{}
	for j := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[j]
		var b sweptBefore
		for _, s := range sweeps {
			if s.ByVote || sweepBelowXFloor(s, it.XValue) || (s.SparesSubtype != "" && hasAnySubtypeWord(c, s.SparesSubtype)) ||
				(s.SparesTarget && slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool { return ref.ID == c.InstanceID })) {
				continue
			}
			if s.How != "damage" && s.How != "minus" {
				b.gone = b.gone || st.sweepRemoves(c, s, it.Controller, it.XValue) > 0
				continue
			}
			// Whether it is hit at all: any damage takes a 1-toughness
			// creature of the same kind.
			frail := *c
			frail.Toughness, frail.DamageMarked = 1, 0
			if st.sweepRemoves(&frail, s, it.Controller, it.XValue) <= 0 {
				continue
			}
			n := s.Amount
			if s.AmountIsX {
				n = it.XValue
			}
			if s.How == "damage" {
				n = st.sweepDamageTo(c, n) // #9175 (doubled_pick.go)
			}
			b.hurt += n
		}
		b.gone = b.gone || (b.hurt > 0 && b.hurt >= effectiveToughness(c))
		if b.gone || b.hurt > 0 {
			swept[c.InstanceID] = b
		}
	}
	st.sweptBefore = swept
	defer func() { st.sweptBefore = nil }()
	return price()
}

// afterOriginal is permanent c as the original of the sweep being copied
// leaves it, nil when it takes it. It is c itself outside copiedSweepValue.
func (st *state) afterOriginal(c *protocol.CardView) *protocol.CardView {
	b, ok := st.sweptBefore[c.InstanceID]
	switch {
	case !ok:
		return c
	case b.gone:
		return nil
	}
	left := *c
	left.Toughness -= b.hurt
	return &left
}
