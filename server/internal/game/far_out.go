package game

import "github.com/google/uuid"

// far_out.go — S10-10 (#6479): choose-one spells that perform several
// modes.
//
//	Far Out: "Rather than choose the indicated number of modes for spells
//	and abilities you control, you may choose one or more modes. You
//	can't choose any mode more than once."
//
//	Your Wish Is My Command: "If you cast a modal spell this way, you may
//	choose an additional mode." (CastPermission.ExtraModes)
//
// Two halves.
//
// THE COUNT. A player who controls a permanent with Far Out's rule
// (CardDef.ChooseOneOrMoreModes) chooses the modes of the spells and
// abilities they control either as printed or as one or more DIFFERENT
// modes, up to every bullet. modeBoundsLocked reports the union (so the
// picker, the enumerator and the view offer it), and the validators accept
// a choice that is legal as printed (repeats, a pawprint budget, "Choose X"
// and all) or one that is one or more different modes. A choice an opponent
// makes for the caster's spell (CR 700.2e) is not "you" choosing.
//
// THE RESOLUTION. 126 catalog modal spells resolve their bullets in one
// OnResolve that reads ctx.HasMode, many with a switch that performs a
// single bullet. Chosen more modes than the card was written for, such a
// spell would silently drop all but one. So a spell that resolves with
// more modes than its printed count (or its raised count, "choose both
// instead") and has a bullet with no ModeOption.Effect runs its OnResolve
// once per chosen occurrence instead, in printed order (CR 700.2, 608.2c):
// each pass sees only that mode (StackItem.Modes) and that mode's own
// target group, renumbered as mode 0 (Targets, Distribution,
// TargetChoosers), and parks behind its prompts like any bullet
// (mode_walk.go's walk, modeWalk.passes). A bullet that has its own Effect
// runs it as always. The item is restored after each pass, so whatever an
// OnResolve stamps on it (an exile instead of the graveyard) stays.
// A spell whose text outside its bullets would repeat with each pass walks
// every chosen mode in its own OnResolve and says so
// (ModeSpec.ResolvesEveryMode: Thermal Flux, Bind to Secrecy). A spell
// cast with its printed count resolves as before.

// farOutLocked reports whether the choice `q` describes may use Far Out's
// "one or more modes": the chooser controls a permanent with the rule
// (an ability it has now: one that lost its abilities grants nothing), and
// is choosing for their own spell or ability. Caller must hold g.mu.
func (g *Game) farOutLocked(q ModeCountQuery) bool {
	if q.ChosenByOpponent || q.Chooser == uuid.Nil || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != q.Chooser {
			continue
		}
		if d := catalogDef(catalogAbilityKeyOf(c)); d != nil && d.ChooseOneOrMoreModes {
			return true
		}
	}
	return false
}

// farOutBoundsLocked widens printed bounds [lo, hi] to include "one or
// more modes", up to every bullet, while Far Out applies to `q`. A hi of
// 0 (unbounded) stays unbounded. Caller must hold g.mu.
func (g *Game) farOutBoundsLocked(ms *ModeSpec, q ModeCountQuery, lo, hi int) (int, int) {
	if ms == nil || len(ms.Options) == 0 || !g.farOutLocked(q) {
		return lo, hi
	}
	lo = min(lo, 1)
	if hi > 0 && hi < len(ms.Options) {
		hi = len(ms.Options)
	}
	return lo, hi
}

// farOutChoiceOK is Far Out's own alternative: one or more modes, every
// one a bullet of the spec, none of them twice.
func farOutChoiceOK(ms *ModeSpec, modes []int) bool {
	if ms == nil || len(modes) < 1 || len(modes) > len(ms.Options) {
		return false
	}
	seen := make(map[int]bool, len(modes))
	for _, m := range modes {
		if m < 0 || m >= len(ms.Options) || seen[m] {
			return false
		}
		seen[m] = true
	}
	return true
}

// validateModeChoiceLocked is validateModes under `q`: the bounds
// modeBoundsLocked reports, and with Far Out, a choice legal either as
// printed (without Far Out's widening) or as Far Out's one or more
// different modes. Caller must hold g.mu.
func (g *Game) validateModeChoiceLocked(ms *ModeSpec, q ModeCountQuery, modes []int) error {
	lo, hi := g.modeBoundsLocked(ms, q)
	if !g.farOutLocked(q) {
		return validateModes(ms, lo, hi, modes)
	}
	plain := q
	plain.ChosenByOpponent = true // the bounds without Far Out
	plo, phi := g.modeBoundsLocked(ms, plain)
	if validateModes(ms, plo, phi, modes) == nil || farOutChoiceOK(ms, modes) {
		return nil
	}
	return ErrInvalidParam
}

// ValidateModeChoiceForEffect is validateModeChoiceLocked for the bot's
// enumerator, which offers only the selections the gate accepts (#544).
// Caller must hold g.mu.
func (g *Game) ValidateModeChoiceForEffect(ms *ModeSpec, q ModeCountQuery, modes []int) error {
	return g.validateModeChoiceLocked(ms, q, modes)
}

// modePassesFor reports whether a resolving spell runs its OnResolve once
// per chosen occurrence (the resolution half above): more occurrences than
// its printed or raised count, and a chosen bullet with no Effect of its
// own. Never for a "Choose X", pawprint or up-to-X count, whose OnResolve
// already reads any number of modes.
func modePassesFor(item *StackItem, ms *ModeSpec) bool {
	if item == nil || ms == nil || ms.ResolvesEveryMode || ms.CountIsX || ms.Pawprints != 0 || ms.upToX() || ms.Max <= 0 {
		return false
	}
	if len(item.Modes) <= max(ms.Max, ms.RaisedMax) {
		return false
	}
	for _, opt := range item.Modes {
		if opt >= 0 && opt < len(ms.Options) && ms.Options[opt].Effect == nil {
			return true
		}
	}
	return false
}

// runModePassLocked runs the spell's OnResolve for occurrence `occ` alone:
// the item's modes, targets, division and opponent choosers narrowed to that
// occurrence (renumbered as mode 0) for the pass, then put back. Caller must
// hold g.mu in write mode, inside the resolution.
func (g *Game) runModePassLocked(item *StackItem, key string, occ int) {
	if item == nil || occ < 0 || occ >= len(item.Modes) {
		return
	}
	modes, targets, dist, choosers := item.Modes, item.Targets, item.Distribution, item.TargetChoosers
	logTargets := item.LogTargets
	item.Modes = []int{modes[occ]}
	item.Targets = nil
	// ADR 0240: the log's creatures that came with this mode's picks.
	item.LogTargets = nil
	for _, t := range logTargets {
		if t.Mode == occ {
			t.Mode = 0
			item.LogTargets = append(item.LogTargets, t)
		}
	}
	keep := map[uuid.UUID]bool{}
	for _, t := range targets {
		if t.Mode != occ {
			continue
		}
		t.Mode = 0
		item.Targets = append(item.Targets, t)
		keep[t.ID] = true
	}
	if dist != nil {
		item.Distribution = map[uuid.UUID]int{}
		for id, n := range dist {
			if keep[id] {
				item.Distribution[id] = n
			}
		}
	}
	item.TargetChoosers = nil
	for _, ch := range choosers {
		if ch.Mode == occ {
			ch.Mode = 0
			item.TargetChoosers = append(item.TargetChoosers, ch)
		}
	}
	g.fireEffectResolverLocked(item, key, item.ID)
	item.Modes, item.Targets, item.Distribution, item.TargetChoosers = modes, targets, dist, choosers
}
