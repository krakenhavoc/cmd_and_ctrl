package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_relief.go is #10143's Config.CrackBackRelief (look29, look31;
// round 11, seed 2929302).
//
// blc-squirreled-away was on 11 against mardu-vampires' three fliers,
// with one flying blocker. The crack-back read lethal whatever the bot
// kept home, so the attack decision kept nothing home (home_worth.go's
// doomedAtHome) and the bot swung with ten creatures and died. Chatterfang's
// "+X/−X" at Falkenrath Noble would have left the swing short of its
// life. Nothing in the bot's own turn asked whether one answer turns a
// lethal crack-back into a survivable one: removal is priced by the body
// it takes (and an amplifier by opponentAmpThreat's one turn of
// damage), the attack by what it keeps home.
//
// With the switch on, in the bot's own main phase, when the crack-back
// at every creature it has home kills it (crackBackRead's killers), each
// answer on offer is read: a sorcery-speed cast or an activation whose
// picks kill or exile an opposing creature (killedPicks,
// takesFromCombat). An instant is left for the attack itself, where
// attackerRemovalSave credits it: crediting it now cast Rapid
// Hybridization in the main phase over a Skullclamp line that kept it
// up (judged-8a0076f9-1085-s3). One that
// leaves fewer killers is credited the drop in the crack-back's cost
// (crackCost before, less after, with the creatures its cost sacrifices
// or taps gone from home) on top of its price, and taken when that beats
// the decision by HeldPickMargin. An answer whose kill the catalog does
// not declare is not seen; Chatterfang's +X/-X is, through its row's
// PumpToughnessIsMinusX (#10157, minus_x_pick.go).

// reliefPicks is the opposing creatures move m removes from the
// crack-back, and the bot's creatures its cost takes from home.
func (p *Policy) reliefPicks(st *state, m legal.Move) (skip, gone map[string]bool) {
	var targets []targetRef
	var entryOf func(targetRef) *protocol.TargetPurposeView
	var source *protocol.CardView
	// removes is whether the move declares it removes (Answers "remove"):
	// a pick with no declared entry counts as a kill only then, so a
	// fate counter (Oblivion Stone) or a tap is not read as one.
	removes := false
	gone = map[string]bool{}
	switch m.Kind {
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		card := st.castCard(cp)
		if card == nil || isPermanentSpell(card) || instantSpeed(card) {
			// An instant waits for the attack itself, where
			// attackerRemovalSave credits it (attacker_save.go).
			return nil, nil
		}
		targets, source = spellTargets(card, cp), card
		removes = card.Purpose != nil && card.Purpose.Declares("remove")
		if p.castWardCountered(st, m, cp, targets) || p.castWardDeclined(st, m, card, targets) {
			return nil, nil // its target's ward counters it
		}
		entryOf = func(t targetRef) *protocol.TargetPurposeView {
			return entryAtX(castEntryFor(card, cp, t), cp.XValue, true)
		}
	case legal.KindActivate:
		cp := decode[activateParams](m.Params)
		src := st.bf[cp.SourceCardID]
		if src == nil || src.Controller != st.me || src.Unimplemented {
			return nil, nil
		}
		row := activatedRow(src, cp.AbilityIndex)
		if row == nil {
			return nil, nil
		}
		if row.TapCost || row.SacrificeSelf {
			gone[src.InstanceID] = true
		}
		for _, ids := range [][]string{cp.SacrificeIDs, cp.TapIDs, cp.CrewIDs} {
			for _, id := range ids {
				gone[id] = true
			}
		}
		targets, source = cp.Targets, src
		removes = row.Purpose != nil && row.Purpose.Declares("remove")
		if p.activateWardCountered(st, m, targets) {
			return nil, nil
		}
		entryOf = func(t targetRef) *protocol.TargetPurposeView {
			return entryAtX(rowEntryFor(src, cp.AbilityIndex, t), cp.XValue, true)
		}
	default:
		return nil, nil
	}
	if len(targets) == 0 {
		return nil, nil
	}
	skip = map[string]bool{}
	for _, t := range p.killedPicks(st, targets, entryOf, source) {
		if entryOf(t) != nil || removes {
			skip[t.ID] = true
		}
	}
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind == "card" && c != nil && c.Controller != st.me && isCreature(c) && takesFromCombat(entryOf(t)) {
			skip[t.ID] = true
		}
	}
	if len(skip) == 0 {
		return nil, nil
	}
	return skip, gone
}

// crackRelief is Config.CrackBackRelief's pick: the answer that turns a
// lethal crack-back into one with fewer killers, at its price plus the
// crack-back cost it takes away, when that beats decision d.
func (p *Policy) crackRelief(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.CrackBackRelief || !st.myTurn || !st.sorcerySpeed || st.myEval == nil || len(st.opps) == 0 ||
		d.Index < 0 || d.Index >= len(moves) || len(st.generalVals) != len(moves) {
		return d, false
	}
	home := homeBlockers(st)
	before := p.crackBackRead(st, home, nil)
	if before.killers == 0 {
		return d, false
	}
	if skip, _ := p.reliefPicks(st, moves[d.Index]); skip != nil {
		return d, false // the decision is an answer already
	}
	base := p.crackCost(st, before.eq, before.killers)
	best, bestVal, bestRelief := -1, st.generalVals[d.Index]+HeldPickMargin, 0.0
	for k := range moves {
		skip, gone := p.reliefPicks(st, moves[k])
		if skip == nil {
			continue
		}
		var kept []*protocol.CardView
		for _, c := range home {
			if !gone[c.InstanceID] {
				kept = append(kept, c)
			}
		}
		after := p.crackBackRead(st, kept, skip)
		if after.killers >= before.killers {
			continue
		}
		relief := base - p.crackCost(st, after.eq, after.killers)
		if v := st.generalVals[k] + relief; relief > 0 && v > bestVal {
			best, bestVal, bestRelief = k, v, relief
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("crack-back relief: %s leaves the swing back short of my life (+%.2f, %.2f of it the crack-back it stops) over %s (#10143)", moves[best].Label, bestVal, bestRelief, moves[d.Index].Label)}, true
}
