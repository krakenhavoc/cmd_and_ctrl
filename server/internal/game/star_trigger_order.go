package game

import "github.com/google/uuid"

// star_trigger_order.go: the trigger-order check at a Star table (ADR
// 0252 §3, trig127).
//
// Elsewhere two items that can each take a different player out of the
// game leave the same table in either order: both players leave, and the
// game goes on or ends the same way after the batch. A Star game ends
// with the first departure that leaves a player with both enemies out
// (starEnemiesOutWinLocked runs after every batch of departures, and the
// state-based actions run between resolutions, CR 704.3), so the batch
// stops where that departure happens. When one player's departure ends
// the game by itself, the item that takes out a different player decides
// who wins by resolving first or after: Hellrider's two attackers, one at
// its controller's last enemy and one at an ally whose departure completes
// another seat's pair. That batch asks.

// starDepartureEndsGameLocked reports whether p's leaving the game, by
// itself, gives another player still in it both enemies out: p is one of
// their enemies and the other has already left. A "can't win the game"
// gate is not read; the batch asks either way.
//
// Caller must hold g.mu.
func (g *Game) starDepartureEndsGameLocked(p uuid.UUID) bool {
	if !g.starInPlayLocked() {
		return false
	}
	for _, w := range g.Seats {
		if w == nil || w.Eliminated || w.ID == p {
			continue
		}
		enemies := g.StarEnemiesLocked(w)
		hit, out := false, 0
		for _, e := range enemies {
			switch {
			case e.ID == p:
				hit = true
			case e.Eliminated:
				out++
			}
		}
		if hit && len(enemies) == 2 && out == 1 {
			return true
		}
	}
	return false
}

// starDepartureOrderLocked reports the elimination reason when, at a Star
// table, one item of the batch can take out a player p whose departure
// ends the game and another item can take out a different player: which
// of them resolves first decides who is still in the game when it ends.
// Two items that are copies of one trigger and lower the same players'
// life give the same game in either order and are passed over.
//
// Caller must hold g.mu.
func (g *Game) starDepartureOrderLocked(items []*StackItem, accs []triggerAccess) (triggerOrderWhy, bool) {
	if !g.starInPlayLocked() || len(accs) < 2 {
		return triggerOrderWhy{}, false
	}
	loss := map[uuid.UUID]int{}
	draws := map[uuid.UUID]int{}
	for i := range accs {
		for p, n := range accs[i].lifeLoss {
			loss[p] += n
		}
		for p, n := range accs[i].draws {
			draws[p] += n
		}
	}
	eliminable := g.batchEliminableLocked(loss, draws)
	if len(eliminable) < 2 {
		return triggerOrderWhy{}, false
	}
	for _, p := range sortedIDs(eliminable) {
		if !g.starDepartureEndsGameLocked(p) {
			continue
		}
		for i := range accs {
			if !g.accessCanEliminateLocked(&accs[i], p) {
				continue
			}
			for j := range accs {
				if j == i || sameLifeLoweredCopies(items[i], items[j], &accs[i], &accs[j]) {
					continue
				}
				for _, q := range sortedIDs(eliminable) {
					if q != p && g.accessCanEliminateLocked(&accs[j], q) {
						return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}, true
					}
				}
			}
		}
	}
	return triggerOrderWhy{}, false
}

// sameLifeLoweredCopies reports two copies of one trigger (same source,
// label and parameters, no targets) whose accesses lower the same players'
// life and draw for the same players: whichever resolves first, the same
// losses come first. Hellrider's triggers for attackers at two different
// players are not: they share a label but damage different players.
func sameLifeLoweredCopies(x, y *StackItem, a, b *triggerAccess) bool {
	if !interchangeableItems(x, y) {
		return false
	}
	if len(a.lifeLoss) != len(b.lifeLoss) || len(a.draws) != len(b.draws) {
		return false
	}
	for p, n := range a.lifeLoss {
		if m, ok := b.lifeLoss[p]; !ok || m != n {
			return false
		}
	}
	for p, n := range a.draws {
		if m, ok := b.draws[p]; !ok || m != n {
			return false
		}
	}
	return true
}

// TriggerOrderTakesOutLocked is, at a Star table, for each item of the
// trigger-order prompt c (in TriggerOrderIDs order), the players that
// item can by itself take out of the game while the batch resolves: it
// makes them lose life or draw, and the batch's losses or draws together
// can leave them at 0 life or drawing from an empty library (CR 704.5a,
// 704.5b). The view reads it with the table's Star enemies to suggest the
// order that wins (#9686): the departure that completes the chooser's own
// pair first, one that completes another player's pair last. nil at any
// other table, or when an item's footprint is not described.
//
// Caller must hold g.mu (the protocol projection runs under it).
func (g *Game) TriggerOrderTakesOutLocked(c *PendingChoice) [][]uuid.UUID {
	if c == nil || c.Kind != PendingChoiceTriggerOrder || !g.starInPlayLocked() || len(c.TriggerOrderIDs) < 2 {
		return nil
	}
	items, ok := g.pendingTriggersByIDLocked(c.TriggerOrderIDs)
	if !ok {
		return nil
	}
	accs := make([]triggerAccess, len(items))
	loss := map[uuid.UUID]int{}
	draws := map[uuid.UUID]int{}
	for i, t := range items {
		a, ok := g.triggerAccessLocked(t)
		if !ok {
			return nil
		}
		accs[i] = a
		for p, n := range a.lifeLoss {
			loss[p] += n
		}
		for p, n := range a.draws {
			draws[p] += n
		}
	}
	eliminable := sortedIDs(g.batchEliminableLocked(loss, draws))
	if len(eliminable) == 0 {
		return nil
	}
	out := make([][]uuid.UUID, len(items))
	found := false
	for i := range accs {
		for _, p := range eliminable {
			if g.accessCanEliminateLocked(&accs[i], p) {
				out[i] = append(out[i], p)
				found = true
			}
		}
	}
	if !found {
		return nil
	}
	return out
}
