package game

import (
	"slices"

	"github.com/google/uuid"
)

// random_target_announce.go — #4051: "target … chosen at random" on an
// ACTIVATED ability (Goblin Test Pilot: "{T}: This creature deals 2
// damage to any target chosen at random").
//
// An activation's targets are announced with it (CR 602.2b, then
// CR 601.2c), and the ruling puts the draw there: "The target is chosen
// at random as part of activating the ability. Players can respond to
// the ability knowing what the target of the ability is." So the
// activator's payload names no target for a random clause (the client's
// walk skips it, the bot's enumerator names none), and the announcement
// draws it: uniformly over the clause's legal set ("all possible legal
// targets (including creatures and players) must have an equal chance
// of being chosen"), through the same keyed "pick" stream the trigger
// walk draws from (drawStepTargetLocked, #1815), so an undo replays it.
// With no legal target the activation is refused, as any required
// clause's is (CR 601.2c).
//
// The draw is carried on the announcement (ActivateAbilityParams.
// randomTargets), as a random discard is (ADR 0109 §7): a run parked on
// a CR 903.9 question and made again aims at the same target rather
// than drawing a new one. It is logged once the ability is on the stack.

// StepChosenAtRandom reports whether a step is a "target … chosen at
// random" clause, which the engine draws and the controller's own
// announcement leaves out (the client's walk and the bot's enumerator
// ask the same question).
func StepChosenAtRandom(s AnnouncedClause) bool {
	return s.Clause.AtRandom
}

// announceRandomTargetsLocked fills an announcement's random clauses.
// `targets` are the refs the payload named, slotted; a ref aimed at a
// random clause is refused (ErrInvalidParam), since no payload may
// choose a random target. `preset` is the draw an earlier run of the
// same announcement made, reused as it is; nil draws afresh. Returns
// the full list in step order (the order validateAnnouncedTargetsLocked
// requires), and the refs drawn, for the announcement to carry.
//
// Caller must hold g.mu.
func (g *Game) announceRandomTargetsLocked(src TargetSource, d RandomDraw, steps []AnnouncedClause, targets, preset []TargetRef) (all, drawn []TargetRef, err error) {
	if !slices.ContainsFunc(steps, StepChosenAtRandom) {
		if len(preset) > 0 {
			return nil, nil, ErrInvalidParam
		}
		return targets, nil, nil
	}
	var unslotted []TargetRef
	for _, t := range targets {
		if t.Kind != TargetPlayer && t.Kind != TargetCard {
			unslotted = append(unslotted, t)
			continue
		}
		if i := stepIndexOf(steps, t.Mode, t.Slot); i < 0 || steps[i].Clause.AtRandom {
			return nil, nil, ErrInvalidParam
		}
	}
	all = make([]TargetRef, 0, len(targets))
	for i, s := range steps {
		if !s.Clause.AtRandom {
			for _, t := range targets {
				if (t.Kind == TargetPlayer || t.Kind == TargetCard) && t.Mode == s.Mode && t.Slot == s.Slot {
					all = append(all, t)
				}
			}
			continue
		}
		// S10-09: an X-counted random clause (CountFromX, its Min and Max
		// already rewritten to the announced X by resolveStepCountsFromX)
		// draws X targets, one after another, each from the legal set the
		// earlier draws left: "Tap any number of random target creatures"
		// with "Pay {R} for each target" (Goblin Polka Band). The same
		// object is never drawn twice for one clause (CR 115.3). Every
		// other random clause is exactly one target (effects.Register).
		var own []TargetRef
		for k := 0; k < randomStepCount(s); k++ {
			ref, ok := presetRandomTarget(preset, s.Mode, s.Slot, k)
			if !ok {
				lt := withoutPicked(g.randomStepLegalLocked(src, steps, i, all), own, true)
				if len(lt.Players) == 0 && len(lt.Cards) == 0 {
					return nil, nil, ErrIllegalTarget
				}
				ref = g.drawStepTargetLocked(d, s, lt)
			}
			own = append(own, ref)
			all = append(all, ref)
			drawn = append(drawn, ref)
		}
	}
	return append(all, unslotted...), drawn, nil
}

// randomStepCount is how many targets a random step draws: its Max, which
// is 1 for every printed random clause and the announced X for an
// X-counted one (0 when X is 0).
func randomStepCount(s AnnouncedClause) int {
	return max(s.Clause.Max, 0)
}

// presetRandomTarget is the earlier run's k-th draw for (mode, slot).
func presetRandomTarget(preset []TargetRef, mode, slot, k int) (TargetRef, bool) {
	for _, r := range preset {
		if r.Mode == mode && r.Slot == slot {
			if k == 0 {
				return r, true
			}
			k--
		}
	}
	return TargetRef{}, false
}

// randomStepLegalLocked is the legal set a random step draws from,
// given the picks made for the earlier steps: the clause's own legal
// set, less what a Distinct clause may not repeat.
//
// Caller must hold g.mu.
func (g *Game) randomStepLegalLocked(src TargetSource, steps []AnnouncedClause, idx int, picked []TargetRef) LegalTargets {
	lt := g.LegalTargetsForAnnouncedClauseForEffect(src, steps, idx, append([]TargetRef(nil), picked...))
	return withoutPicked(lt, picked, steps[idx].Clause.Distinct)
}

// RandomStepFillableForEffect reports whether step idx, a random
// clause, has anything to draw given the picks made so far: the
// question the bot's enumerator asks of a clause nobody picks (#4051),
// the same gate the announcement refuses on. An X-counted clause (S10-09)
// is fillable when it has at least X candidates; at X = 0 it always is.
//
// Caller must hold g.mu.
func (g *Game) RandomStepFillableForEffect(src TargetSource, steps []AnnouncedClause, idx int, picked []TargetRef) bool {
	lt := g.randomStepLegalLocked(src, steps, idx, picked)
	// S10-09: an X-counted random clause needs X distinct candidates
	// (the announcement refuses fewer); every other random clause one.
	return len(lt.Players)+len(lt.Cards) >= randomStepCount(steps[idx])
}

// emitAnnouncedRandomTargetsLocked logs each target an activation's
// announcement drew, once the ability is on the stack.
//
// Caller must hold g.mu.
func (g *Game) emitAnnouncedRandomTargetsLocked(actor, source uuid.UUID, steps []AnnouncedClause, drawn []TargetRef) {
	n := 0
	for _, ref := range drawn {
		if i := stepIndexOf(steps, ref.Mode, ref.Slot); i >= 0 {
			g.emitRandomTargetLocked(actor, source, steps[i], ref)
			n++
		}
	}
	g.emitChoseAtRandomLocked(EventTargetsSelectedAtRandom, actor, source, n)
}
