package game

import "github.com/google/uuid"

// auto_answer_only_target.go — a triggered ability's target that has one
// legal choice is not asked for (#7492, ADR 0127's 2026-12-23 amendment).
//
// A player chooses a triggered ability's targets as it is put on the
// stack (CR 603.3d). When the clause needs a target and one object is
// legal, there is nothing to choose, so the room makes the pick through
// ADR 0127's machinery: a commit of its own, a free undo that asks the
// prompt by hand, and a log line marked "(automatic)".

// autoAnswerOnlyTarget is the rule such a prompt is answered with: the one
// legal target. Like autoAnswerCantPay it is read from the board, not
// filed under a key, so it is never Valid.
const autoAnswerOnlyTarget AutoAnswer = "only_target"

// AutoAnswerCallTarget is Event.Call for that answer. Event.Target is the
// object or player picked.
const AutoAnswerCallTarget = "target"

// onlyTargetLocked is the one legal answer to c, and whether the room
// gives it: c asks a human seat still in the game, and controlled by no
// one else, for the target of their own triggered ability; the ability
// has one target clause, which needs one target and divides nothing; and
// one object is legal for it, both as the prompt offers it and on the
// board now. Everything else is asked:
//
//   - an "up to" clause, and one that needs two or more;
//   - a divided amount;
//   - a pick made for another player's ability, a copy's new targets, and
//     a parked cast's or activation's target;
//   - any clause of an ability with more than one. An earlier target can
//     change what a later clause may name, so the player walks them all;
//   - a target in a hand or a library, which the pick would announce;
//   - while a prompt that announces no trigger is open. The ability isn't
//     being put on the stack until that is answered (CR 603.3), and what
//     is legal may have changed by then. The prompt is not marked, so it
//     is looked at again after the next commit;
//   - while the loop notice is up (ADR 0127 §7), and after an undo.
//
// A prompt that waits for an earlier player (#7468) never gets here:
// autoAnswerRuleLocked leaves it alone. Caller must hold g.mu in write
// mode.
func (g *Game) onlyTargetLocked(c *PendingChoice) (TargetRef, bool) {
	if c == nil || c.Kind != PendingChoicePickTarget || c.AskedByHand != "" || g.LoopNotice != nil ||
		c.PickTargetFor != uuid.Nil || c.copyResume != nil || c.opponentTargetResume != nil {
		return TargetRef{}, false
	}
	p := g.playerByIDLocked(c.Chooser)
	if p == nil || p.Eliminated || p.IsBot || g.ControllerOfPlayerLocked(p.ID) != p.ID {
		return TargetRef{}, false
	}
	f := c.pickTargetResume
	if f == nil || len(f.steps) != 1 || f.source.Controller != p.ID || !f.ability.builds() {
		return TargetRef{}, false
	}
	clause := f.currentClause()
	if clause == nil || clause.Min != 1 || clause.Divide != nil {
		return TargetRef{}, false
	}
	pick, ok := onlyTargetOf(LegalTargets{Players: c.PickTargetPlayers, Cards: c.PickTargetCards})
	if !ok {
		return TargetRef{}, false
	}
	for _, o := range g.PendingChoices {
		if o == nil {
			continue
		}
		if _, announces := o.triggerAnnouncer(); !announces {
			return TargetRef{}, false
		}
	}
	// The offered set is as old as the last state check. Read it again, and
	// put the pick to the gate a clicked answer passes.
	g.layersCurrentForTargetsLocked()
	src, steps := SourceObject(f.source.Controller, &f.source).WithTrigger(f.tc), f.boundSteps()
	if now, ok := onlyTargetOf(g.LegalTargetsForAnnouncedClauseForEffect(src, steps, 0, nil)); !ok || now != pick {
		return TargetRef{}, false
	}
	if pick.Kind == TargetCard {
		if z := g.findCardZoneLocked(pick.ID); z != nil && (z.Kind == ZoneHand || z.Kind == ZoneLibrary) {
			return TargetRef{}, false
		}
	}
	stamped := pick
	stamped.Mode, stamped.Slot = f.steps[0].Mode, f.steps[0].Slot
	if g.validateAnnouncedTargetsWithLocked(src, steps, []TargetRef{stamped}, nil) != nil {
		return TargetRef{}, false
	}
	return pick, true
}

// onlyTargetOf is lt's one member, and whether it has exactly one.
func onlyTargetOf(lt LegalTargets) (TargetRef, bool) {
	switch {
	case len(lt.Players) == 1 && len(lt.Cards) == 0:
		return TargetRef{Kind: TargetPlayer, ID: lt.Players[0]}, true
	case len(lt.Players) == 0 && len(lt.Cards) == 1:
		return TargetRef{Kind: TargetCard, ID: lt.Cards[0]}, true
	}
	return TargetRef{}, false
}
