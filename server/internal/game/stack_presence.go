package game

import "github.com/google/uuid"

// StackPresence is a read-only picture of the stack for a seat that
// paces its passes by it (ADR 0119 §2): every item's ID, and the top
// item's ID and controller. The bot runner keeps a first-seen time per
// item and holds a pass on another seat's top item until it has been
// on the stack for the table's bot-speed hold.
//
// It is cheaper than a projection on purpose. The runner reads it on
// every commit it is woken for, including the many on which its seat
// has nothing to decide (#1261), so it copies three things and builds
// no view.
type StackPresence struct {
	// Items lists every item on the stack, in no particular order.
	Items []uuid.UUID
	// Top is the item that resolves next (CR 608.1), and TopController
	// the player who controls it now. Both are uuid.Nil on an empty
	// stack.
	Top           uuid.UUID
	TopController uuid.UUID
}

// StackPresenceSnapshot reads the stack under the read lock. The top
// is chosen the way resolveTopOfStackLocked chooses what resolves: the
// last spell card on the stack zone, unless an ability item with a
// higher insertion Seq sits above it.
func (g *Game) StackPresenceSnapshot() StackPresence {
	g.mu.RLock()
	defer g.mu.RUnlock()
	var out StackPresence
	if len(g.StackMeta) == 0 {
		return out
	}
	out.Items = make([]uuid.UUID, 0, len(g.StackMeta))
	for id, item := range g.StackMeta {
		if item != nil {
			out.Items = append(out.Items, id)
		}
	}
	var top *StackItem
	if g.Stack != nil && len(g.Stack.Cards) > 0 {
		top = g.StackMeta[g.Stack.Cards[len(g.Stack.Cards)-1].InstanceID]
	}
	if ab := g.topAbilityLocked(); ab != nil && (top == nil || ab.Seq > top.Seq) {
		top = ab
	}
	if top != nil {
		out.Top = top.ID
		out.TopController = top.Controller
	}
	return out
}

// NothingToWatch reports whether the table has nothing on screen that a
// seat's pass would hurry past: the stack is empty and no attack is under
// way. The bot runner cuts its think time short when it holds (#8944).
//
// The blocks and damage steps always count as an attack, because the
// attackers may have died in the damage people are still watching (ADR
// 0134).
func (g *Game) NothingToWatch() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if len(g.StackMeta) > 0 {
		return false
	}
	switch g.Turn.Step {
	case StepDeclareBlockers, StepFirstStrikeDamage, StepCombatDamage, StepLastStrikeDamage:
		return false
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].AttackingTarget != uuid.Nil {
				return false
			}
		}
	}
	return true
}

// PersonPlaying reports whether a seat still in the game belongs to a
// person rather than a bot. A stand-in plays a person's seat, so it counts
// as one here.
func (g *Game) PersonPlaying() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	for _, p := range g.Seats {
		if p != nil && !p.IsBot && !p.Eliminated {
			return true
		}
	}
	return false
}
