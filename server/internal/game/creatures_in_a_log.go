package game

import (
	"slices"

	"github.com/google/uuid"
)

// creatures_in_a_log.go — S82 GAP12 (#6479), ADR 0240, owner answer Q37:
//
//	Log Flume  "Visit — Choose up to four creatures you control. Those
//	            creatures jump in a log until end of turn. (Creatures in a
//	            log together can't be blocked unless they're all blocked.
//	            If a spell or ability you control targets one of them, it
//	            targets all of them.)"
//
// Three pieces, all data:
//
//   - The designation is Game.Logs: each log names its creatures as
//     OBJECTS (CR 400.7: one that leaves the battlefield and comes back is
//     a new object, not in the log) and the player whose visit made it, the
//     "you" of the reminder text. It ends in the cleanup step (CR 514.2).
//
//   - The block rule is checked as a defending player's declaration
//     completes (takeOutPartialLogBlocksLocked), the way "can't block
//     alone" is (#5396): among the creatures of one log, a defending player
//     may block one only if every other one is attacking and blocked by
//     them, ignoring the ones attacking another player (CR 509.1b,
//     CR 802.4b). A creature of the log that is not attacking can't be
//     blocked, so the ones that are can't be either.
//
//   - The target rule is StackItem.LogTargets (jumpLogTargetsLocked):
//     when a spell or ability the log's player controls targets one of its
//     creatures, the other creatures that are legal for the same clause are
//     its targets too, answering the same clause (Slot, Mode). They become
//     targets as the item is put on the stack, so ward, heroic and every
//     "becomes the target" trigger sees each of them, and CR 608.2b counts
//     them: the item resolves while any of them is legal. They are kept
//     beside Targets rather than in it, so a body that reads its targets by
//     position (item.Targets[1] is the second clause) reads exactly what it
//     always read; a body that applies its clause to every ref answering it
//     reads them through effects.Context (ADR 0240 §3). Owner answer Q37: an
//     effect that can apply to many objects hits every creature in the log,
//     and one that can affect only one object (an Aura spell, attaching,
//     gaining control, fighting) applies only to the creature the player
//     picked — which is what a positional read already gives.
//
// No func is reachable from Game through any of it.

// CreatureLog is one log of creatures (Log Flume's "jump in a log").
type CreatureLog struct {
	// Controller is the player whose visit put the creatures in the log:
	// "a spell or ability YOU control".
	Controller uuid.UUID `json:"controller"`
	// Members are the creatures, as the objects they were when they jumped
	// in.
	Members []ObjectRef `json:"members"`
}

// JumpInALogForEffect puts the creatures `ids` in one log until end of turn
// for `controller`. A card that is not a creature on the battlefield is
// left out, and fewer than two creatures make no log (a log of one changes
// nothing). It reports whether a log was made.
//
// Caller must hold g.mu (write).
func (g *Game) JumpInALogForEffect(controller uuid.UUID, ids []uuid.UUID) bool {
	var members []ObjectRef
	for _, id := range ids {
		c := findBattlefieldCard(g, id)
		if c == nil || !c.IsCreature() {
			continue
		}
		ref := ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}
		if !slices.Contains(members, ref) {
			members = append(members, ref)
		}
	}
	if controller == uuid.Nil || len(members) < 2 {
		return false
	}
	g.Logs = append(g.Logs, CreatureLog{Controller: controller, Members: members})
	return true
}

// logMemberLocked is the battlefield creature `ref` names while it is still
// that object, or nil.
//
// Caller must hold g.mu.
func (g *Game) logMemberLocked(ref ObjectRef) *Card {
	c := findBattlefieldCard(g, ref.ID)
	if c == nil || c.ObjectEpoch != ref.Epoch || !c.IsCreature() {
		return nil
	}
	return c
}

// logsWithLocked is every log `id` is in as the object it is now.
//
// Caller must hold g.mu.
func (g *Game) logsWithLocked(id uuid.UUID) []CreatureLog {
	if len(g.Logs) == 0 {
		return nil
	}
	c := findBattlefieldCard(g, id)
	if c == nil {
		return nil
	}
	ref := ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}
	var out []CreatureLog
	for _, l := range g.Logs {
		if slices.Contains(l.Members, ref) {
			out = append(out, l)
		}
	}
	return out
}

// InALogWithForEffect is the other creatures still in a log with `id`, in
// log order with no repeats: the board's "in a log" badge.
//
// Caller must hold g.mu.
func (g *Game) InALogWithForEffect(id uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, l := range g.logsWithLocked(id) {
		for _, m := range l.Members {
			if m.ID == id || slices.Contains(out, m.ID) || g.logMemberLocked(m) == nil {
				continue
			}
			out = append(out, m.ID)
		}
	}
	return out
}

// cloneCreatureLogs deep-copies the logs for an undo clone.
func cloneCreatureLogs(logs []CreatureLog) []CreatureLog {
	if len(logs) == 0 {
		return nil
	}
	out := make([]CreatureLog, len(logs))
	for i, l := range logs {
		out[i] = CreatureLog{Controller: l.Controller, Members: cloneObjectRefs(l.Members)}
	}
	return out
}

// clearLogsLocked ends every log: "until end of turn" (CR 514.2).
//
// Caller must hold g.mu (write).
func (g *Game) clearLogsLocked() {
	g.Logs = nil
}

// jumpLogTargetsLocked stamps item.LogTargets once, as the item is put on
// the stack (ADR 0240 §2): for every creature the item targets in its own
// text that is in a log of the item's controller, each other creature of
// that log that is a legal target for the same clause, answering that
// clause. A creature the item already targets under that clause is not
// added again. A clause whose picks are judged as a set (different or same
// controllers, a total, a relation to another target) adds nothing: its
// rule is about the picks the player made. Nothing is stamped for an item
// with no structured clause list (the sandbox's own reading of a card).
//
// Caller must hold g.mu (write).
func (g *Game) jumpLogTargetsLocked(item *StackItem) {
	if item == nil || len(g.Logs) == 0 || item.LogTargets != nil {
		return
	}
	src := g.stackItemSourceLocked(item)
	var extra []TargetRef
	for _, t := range item.Targets {
		if t.Kind != TargetCard || t.Splice != 0 {
			continue
		}
		clause := g.clauseForRefLocked(item, t)
		if clause == nil || clause.Different != nil || clause.Same != nil || clause.Total != nil || clause.Relation != nil {
			continue
		}
		for _, l := range g.logsWithLocked(t.ID) {
			if l.Controller != item.Controller {
				continue
			}
			for _, m := range l.Members {
				if m.ID == t.ID || g.logMemberLocked(m) == nil {
					continue
				}
				ref := TargetRef{Kind: TargetCard, ID: m.ID, Slot: t.Slot, Mode: t.Mode}
				if targetsUnder(item.Targets, ref) || targetsUnder(extra, ref) {
					continue
				}
				if !g.targetLegalLocked(src, clause, ref) {
					continue
				}
				extra = append(extra, ref)
			}
		}
	}
	if len(extra) > 0 {
		item.LogTargets = extra
	}
}

// targetsUnder reports whether `refs` holds a card ref naming the same card
// under the same clause as `ref`.
func targetsUnder(refs []TargetRef, ref TargetRef) bool {
	for _, r := range refs {
		if r.Kind == ref.Kind && r.ID == ref.ID && r.Slot == ref.Slot && r.Mode == ref.Mode && r.Splice == ref.Splice {
			return true
		}
	}
	return false
}

// TargetsWithLog is the item's targets in its own text followed by the
// creatures that became its targets with them because they are in a log
// (ADR 0240): every object the item targets. A reader asking "does this
// spell target X" (heroic) reads this; a body reading its picks by
// position keeps reading Targets.
func (it *StackItem) TargetsWithLog() []TargetRef {
	if it == nil {
		return nil
	}
	if len(it.LogTargets) == 0 {
		return it.Targets
	}
	return append(slices.Clone(it.Targets), it.LogTargets...)
}

// takeOutPartialLogBlocksLocked is the block rule (ADR 0240 §4): as
// `seat`'s declaration completes, a block it staged on a creature in a log
// is taken back unless every other creature of that log is attacking and
// blocked by `seat`'s creatures too. Creatures of the log attacking another
// player are ignored (CR 802.4b); one that is not attacking can't be
// blocked, so it leaves the others unblockable. Nothing was announced for
// those blocks yet, so nothing anyone saw is taken back.
//
// Caller must hold g.mu (write).
func (g *Game) takeOutPartialLogBlocksLocked(seat uuid.UUID) {
	if len(g.Logs) == 0 || g.Battlefield == nil {
		return
	}
	assign := g.currentBlockAssignmentLocked()
	blockedBySeat := map[uuid.UUID]bool{}
	for blockerID, atks := range assign {
		b := findBattlefieldCard(g, blockerID)
		if b == nil || b.Controller != seat {
			continue
		}
		for _, a := range atks {
			blockedBySeat[a] = true
		}
	}
	if len(blockedBySeat) == 0 {
		return
	}
	drop := map[uuid.UUID]bool{}
	for _, l := range g.Logs {
		var mine []uuid.UUID
		whole := true
		for _, m := range l.Members {
			c := g.logMemberLocked(m)
			if c == nil {
				continue
			}
			if c.AttackingTarget != uuid.Nil && g.defendingPlayerForAttackerLocked(c) != seat {
				continue // CR 802.4b: attacking another player.
			}
			mine = append(mine, c.InstanceID)
			if c.AttackingTarget == uuid.Nil || !blockedBySeat[c.InstanceID] {
				whole = false
			}
		}
		if whole {
			continue
		}
		for _, id := range mine {
			if blockedBySeat[id] {
				drop[id] = true
			}
		}
	}
	if len(drop) == 0 {
		return
	}
	for i := range g.Battlefield.Cards {
		b := &g.Battlefield.Cards[i]
		if b.Controller != seat {
			continue
		}
		atks := b.BlockedAttackers()
		if len(atks) == 0 {
			continue
		}
		kept := slices.DeleteFunc(slices.Clone(atks), func(a uuid.UUID) bool { return drop[a] })
		if len(kept) != len(atks) {
			b.setBlockingSet(kept)
		}
	}
}
