package game

import "github.com/google/uuid"

// ability_copy_retargeted.go — "copy that ability for each other creature
// you control that ability could target. Each copy targets a different one
// of those creatures" (Agrus Kos, Eternal Soldier, #6094): the ability twin
// of spell_copy_retargeted.go (Precursor Golem, Mirrorwing Dragon, Zada).
//
// Nobody chooses the copies' targets: every target of the original that is
// the object `from` is the object `to` in the copy, and every other target
// is kept (CR 707.10: a copy copies the choices made for the original). A
// copy is made only for a `to` the ability could target: the whole new list
// must pass the announce gate, judged for the copy's controller and from the
// ability's source as a copy's targets are judged (copyTargetSourceLocked,
// ADR 0072 §2), so a creature with hexproof from that player or protection
// from the source's colour is skipped.
//
// A clause that targets the ability (Radiant Performer) copies it only while
// it is on the stack; "copy that ability" (Agrus Kos) copies one countered in
// response as it last existed there (CR 608.2h, #9429). They are the two
// entries CopyAbilityForEffect and CopyLastKnownAbilityForEffect are. One that
// can't be copied (Gogo) makes no copy.

// retargetedAbilityCopyLocked builds the target list of a copy of `item`,
// reporting false when it can't be copied, nothing of it is `from`, or the
// new list is not legal. Caller must hold g.mu.
func (g *Game) retargetedAbilityCopyLocked(item *StackItem, controller, from, to uuid.UUID) ([]TargetRef, bool) {
	if item.Kind == StackItemSpell || item.Uncopyable {
		return nil, false
	}
	next := make([]TargetRef, len(item.Targets))
	moved := false
	for i, t := range item.Targets {
		if (t.Kind == TargetCard || t.Kind == TargetPlayer) && t.ID == from {
			// #6159, CR 707.10d: `to` may be a player where `from` is a
			// permanent, or the other way round (Radiant Performer).
			t.Kind, t.ID = g.retargetKindLocked(to), to
			moved = true
		}
		next[i] = t
	}
	if !moved {
		return nil, false
	}
	cf := &copyFrame{src: g.abilitySourceCardLocked(item), item: *item, controller: controller}
	if err := g.validateAnnouncedTargetsWithLocked(g.copyTargetSourceLocked(cf), g.itemAnnouncedClauses(item), next, nil, item.Targets); err != nil {
		return nil, false
	}
	return next, true
}

// AbilityCouldTargetInsteadForEffect reports whether a copy of the ability
// `itemID`, controlled by `controller`, could have every target that is
// `from` be `to` instead: Agrus Kos's "each other creature you control that
// ability could target". Caller must hold g.mu.
func (g *Game) AbilityCouldTargetInsteadForEffect(itemID, controller, from, to uuid.UUID) bool {
	item, ok := g.stackAbilityLocked(itemID)
	if !ok {
		return false
	}
	_, ok = g.retargetedAbilityCopyLocked(item, controller, from, to)
	return ok
}

// CopyAbilityRetargetedEachForEffect puts a copy of the ability `itemID` on
// the stack under `controller` for each `to` it could target instead of
// `from`, in the order given, each copy's every target that is `from` being
// that `to`. Nothing is asked. It reports how many copies it made. Like
// every ability copy, a copy is created, not activated or triggered (CR
// 707.10a), and the objects it targets become targets (CR 115.3).
//
// Caller must hold g.mu.
func (g *Game) CopyAbilityRetargetedEachForEffect(itemID, controller, from uuid.UUID, tos []uuid.UUID) int {
	item, ok := g.stackAbilityLocked(itemID)
	if !ok {
		return 0
	}
	return g.copyAbilityRetargetedEachLocked(item, controller, from, tos)
}

// CopyLastKnownAbilityRetargetedEachForEffect is the same for an effect that
// does not target the ability: one that has left the stack is copied as it
// last existed there (CR 608.2h).
//
// Caller must hold g.mu.
func (g *Game) CopyLastKnownAbilityRetargetedEachForEffect(itemID, controller, from uuid.UUID, tos []uuid.UUID) int {
	item, ok := g.stackOrLastKnownAbilityLocked(itemID)
	if !ok {
		return 0
	}
	return g.copyAbilityRetargetedEachLocked(item, controller, from, tos)
}

// copyAbilityRetargetedEachLocked is the body both entries share. Caller must
// hold g.mu.
func (g *Game) copyAbilityRetargetedEachLocked(item *StackItem, controller, from uuid.UUID, tos []uuid.UUID) int {
	made := 0
	for _, to := range tos {
		next, ok := g.retargetedAbilityCopyLocked(item, controller, from, to)
		if !ok {
			continue
		}
		// #9430: a division stays as it was, and travels with its slot
		// (CR 707.10, CR 115.7f). On a copy: the original keeps its own.
		moved := *item
		moved.Distribution = remapDistributionLocked(item.Distribution, item.Targets, next)
		moved.KeywordDivision = remapKeywordDivisionLocked(item.KeywordDivision, item.Targets, next)
		g.createAbilityCopyLocked(&moved, controller, next)
		made++
	}
	return made
}
