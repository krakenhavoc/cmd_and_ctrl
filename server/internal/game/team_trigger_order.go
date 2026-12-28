package game

import "github.com/google/uuid"

// team_trigger_order.go is CR 805.7 under shared team turns (ADR 0248
// §7):
//
//	805.7  If multiple triggered abilities have triggered since the last
//	       time a team received priority, the members of the active team
//	       put all triggered abilities any of them controls on the stack
//	       in any order they choose, then the members of each nonactive
//	       team in turn order do the same.
//
// The drain (drainPendingTriggersAPNAPLocked) orders and places one
// triggerOrderGroup at a time. At a free-for-all or Emperor table a group
// is one seat's batch, which is the drain CR 101.4 and 603.3b describe.
// Under shared team turns it is one team's batch: both teammates'
// triggers in one ordering, asked of the team's primary player (CR 805.2),
// so the team can put its players' triggers on the stack interleaved.
// Each item keeps its own controller; only who orders them changes.

// triggerOrderGroup is one batch the drain orders and places together.
type triggerOrderGroup struct {
	// orderer is the seat asked for the order: the seat itself, or the
	// team's primary player while they are in the game.
	orderer int
	// seats are the group's seats, in drain order.
	seats []int
	// items are the group's pending triggers, in placement order.
	items []*StackItem
}

// triggerOrderGroupsLocked splits the drain's per-seat batches into the
// groups it orders and places, in placement order (triggerDrainSeatsLocked,
// which keeps each team's seats together). A seat with no trigger is in no
// group, and a team none of whose players has one forms none.
//
// A team's items are its seats' batches one after the other, primary
// seat first, until an ordering answer has placed some of them: the
// answer rebuilds PendingTriggers with the team's chosen order as one
// block (applyTriggerOrderLocked), so the queue's own order is then the
// team's order.
//
// Caller must hold g.mu.
func (g *Game) triggerOrderGroupsLocked(bySeat map[int][]*StackItem) []triggerOrderGroup {
	order := g.triggerDrainSeatsLocked()
	var out []triggerOrderGroup
	if !g.sharedTeamLocked() {
		for _, s := range order {
			if len(bySeat[s]) > 0 {
				out = append(out, triggerOrderGroup{orderer: s, seats: []int{s}, items: bySeat[s]})
			}
		}
		return out
	}
	for i := 0; i < len(order); {
		team := g.Seats[order[i]].Team
		j := i + 1
		for team != 0 && j < len(order) && g.Seats[order[j]].Team == team {
			j++
		}
		seats := order[i:j]
		i = j
		var (
			items      []*StackItem
			withItems  int
			anyOrdered bool
		)
		in := make(map[int]bool, len(seats))
		for _, s := range seats {
			in[s] = true
			if len(bySeat[s]) > 0 {
				withItems++
			}
			for _, t := range bySeat[s] {
				items = append(items, t)
				anyOrdered = anyOrdered || t.Ordered
			}
		}
		if len(items) == 0 {
			continue
		}
		if withItems > 1 && anyOrdered {
			items = g.pendingTriggersOfSeatsLocked(in)
		}
		out = append(out, triggerOrderGroup{
			orderer: g.teamTriggerOrdererLocked(seats, bySeat),
			seats:   append([]int(nil), seats...),
			items:   items,
		})
	}
	return out
}

// pendingTriggersOfSeatsLocked is PendingTriggers, in queue order, kept
// to the items whose controller sits in one of seats.
//
// Caller must hold g.mu.
func (g *Game) pendingTriggersOfSeatsLocked(seats map[int]bool) []*StackItem {
	ids := make(map[uuid.UUID]bool, len(seats))
	for s := range seats {
		ids[g.Seats[s].ID] = true
	}
	var out []*StackItem
	for _, t := range g.PendingTriggers {
		if t != nil && ids[t.Controller] {
			out = append(out, t)
		}
	}
	return out
}

// teamTriggerOrdererLocked is the seat that orders a team's triggers.
// When only one of the team's players has a trigger it is that player, as
// at any other table (#8931): the team chooses the order (CR 805.7), and
// the player whose abilities they all are is the one who knows them. A
// batch both players have triggers in goes to the team's primary player
// (CR 805.2) while they are in the game, else the first seat of the team
// that has a trigger. The drain has already dropped every trigger of a
// player who has left (CR 800.4a).
//
// Caller must hold g.mu.
func (g *Game) teamTriggerOrdererLocked(seats []int, bySeat map[int][]*StackItem) int {
	only, with := -1, 0
	for _, s := range seats {
		if len(bySeat[s]) > 0 {
			only = s
			with++
		}
	}
	if with == 1 {
		return only
	}
	primary := g.PrimaryPlayerLocked(g.Seats[seats[0]].Team)
	for _, s := range seats {
		if p := g.Seats[s]; p.ID == primary && !p.Eliminated {
			return s
		}
	}
	for _, s := range seats {
		if len(bySeat[s]) > 0 {
			return s
		}
	}
	return seats[0]
}

// groupHasTriggerOrderPromptLocked reports whether any seat of grp
// already has a trigger-order prompt waiting, so the drain does not ask
// the team again while one of its players is still answering.
//
// Caller must hold g.mu.
func (g *Game) groupHasTriggerOrderPromptLocked(grp triggerOrderGroup) bool {
	for _, s := range grp.seats {
		if g.hasTriggerOrderPromptLocked(g.Seats[s].ID) {
			return true
		}
	}
	return false
}
