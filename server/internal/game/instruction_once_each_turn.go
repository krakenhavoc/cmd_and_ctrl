package game

import "github.com/google/uuid"

// instruction_once_each_turn.go: "Do this only once each turn." on a
// triggered ability (CR 603.2h): the ability "triggers only if its source's
// controller has not yet taken the indicated action that turn".
//
// So the record is of the ACTION, never of the trigger, and it names three
// things: the instruction (label), the object whose ability it is, and the
// player who did it.
//
//   - The object is the one the ability came from (StackItem.SourceObject),
//     not whatever the card is now. Of two instances on the stack, the first
//     to act leaves the other nothing to do, and that stays so if the source
//     left, came back or stopped existing in between (CR 113.7a); and what an
//     old object's instance does is not the action of the new object the card
//     has become (CR 400.7).
//   - The player is the ability's controller. One who gains control of the
//     source later in the turn has not taken the action, so it triggers for
//     them.
//
// The record is a cell of TurnTally.Resolved, so it empties with the turn, is
// copied by an undo and is written by a snapshot, with nothing of its own to
// carry.

// instructionLabel is the tally label of `label` done by `player`.
func instructionLabel(label string, player uuid.UUID) string {
	return label + " by " + player.String()
}

// itemSourceRefLocked is the object `item`'s ability came from. A source
// nothing can name any more is its card at number zero, one key for every
// instance.
func (g *Game) itemSourceRefLocked(item *StackItem) ObjectRef {
	if ref, ok := g.SourceObjectForEffect(item); ok {
		return ref
	}
	return ObjectRef{ID: item.SourceCardID}
}

// InstructionDoneThisTurnBySource reports whether `source`'s controller has
// already carried out its once-each-turn instruction `label` this turn: what
// the trigger's condition asks, of the card the harvest hands it. Caller must
// hold g.mu.
func (g *Game) InstructionDoneThisTurnBySource(source *Card, label string) bool {
	if source == nil {
		return false
	}
	return g.TurnTally.Resolved[ObjectTallyKey(source.InstanceID, source.ObjectEpoch, instructionLabel(label, source.Controller))] > 0
}

// InstructionDoneThisTurn reports whether an instance of `item`'s ability has
// already carried out its once-each-turn instruction `label` this turn: what
// the ability asks as it resolves. Caller must hold g.mu.
func (g *Game) InstructionDoneThisTurn(item *StackItem, label string) bool {
	if item == nil {
		return false
	}
	ref := g.itemSourceRefLocked(item)
	return g.TurnTally.Resolved[ObjectTallyKey(ref.ID, ref.Epoch, instructionLabel(label, item.Controller))] > 0
}

// NoteInstructionDoneThisTurn records that `item`'s ability has carried out
// its once-each-turn instruction `label`. Call it when the action is taken,
// not when the ability resolves: a "no" takes no action. `label` is one of the
// card's own, distinct from the stack label. Caller must hold g.mu.
func (g *Game) NoteInstructionDoneThisTurn(item *StackItem, label string) {
	if item == nil {
		return
	}
	if g.TurnTally.Resolved == nil {
		g.TurnTally.Resolved = map[string]int{}
	}
	ref := g.itemSourceRefLocked(item)
	g.TurnTally.Resolved[ObjectTallyKey(ref.ID, ref.Epoch, instructionLabel(label, item.Controller))]++
}

// ResolvingAbilityOfForEffect is a copy of the ability item in the middle of
// resolving, when it is an ability of the card `source`: a follow-up that is
// handed only its source (a cast made during the resolution) reads the object
// and the controller off it. With no such item it is a stand-in for an ability
// of the card as it is now, controlled by `controller`. Caller must hold g.mu.
func (g *Game) ResolvingAbilityOfForEffect(source, controller uuid.UUID) *StackItem {
	if r := g.resolving; r != nil && !r.hasCard && r.item != nil && r.item.SourceCardID == source {
		return NewAskedItem(r.item).StackItem()
	}
	return &StackItem{Kind: StackItemTriggered, SourceCardID: source, Controller: controller}
}
