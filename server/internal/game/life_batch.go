package game

import (
	"maps"

	"github.com/google/uuid"
)

// life_batch.go — how much life each player lost in ONE event batch
// (#2183, CR 603.2c, CR 120.3a).
//
// "Whenever one or more opponents each lose exactly 1 life" (Ob
// Nixilis, Captive Kingpin) reads a TOTAL: the life one player lost to
// everything that happened at the same time. The engine emits one
// event per source — one EventDealDamage per creature, one
// EventChangeLife per loss — so two creatures dealing 1 combat damage
// each to one opponent are two events of 1 and one loss of 2. Reading
// the events one at a time would trigger on both, stronger than
// printed. OncePerBatch (event_batch.go) collapses WHICH events make a
// trigger, and says nothing about how much they add up to.
//
// # The two halves
//
//   - batchLifeLost is the running total per player for the live
//     batch, written at the three places a life total actually moves
//     (both arms of applyResolvedDamageToPlayerLocked and
//     applyResolvedLifeChangeLocked), so it counts what was LOST —
//     after every CR 614 replacement (a damage doubler changes it),
//     and not what an infect or "life total can't change" player
//     never lost. Life paid as a cost goes through the same pipeline
//     and is a loss (CR 119.4), so it counts.
//   - A TriggeredAbility with AtBatchEnd set is NOT dispatched when its
//     event arrives: the total is still growing. The harvester stages
//     it (stagedBatchTrigger) and settleBatchEndTriggersLocked asks
//     AtBatchEnd once the batch is over, at the priority-grant
//     boundary (runStateChecksLocked) or as the next batch opens —
//     whichever comes first, and always with the batch still live.
//     The boundary emits events of its own (it announces a staged
//     attack or block declaration, a state-based pass ends an "until"
//     effect), so it settles after each of them as well (#9634): a
//     trigger is never still staged when a player gets priority.
//
// A batch is the unit event_batch.go defines: one resolution, one
// combat damage step (first strike and regular are two, CR 510.4), one
// turn-based action. Two separate resolutions are two batches, so two
// Blood Artist drains in a row are two losses of exactly 1, each its
// own occurrence.
//
// Staged triggers and the totals ride Clone / RestoreFrom (undo) and a
// persisted snapshot (#9634, life_batch_snapshot.go). Between two
// actions they are non-empty only while the boundary is held: by a
// resolution, an instance of damage or a prevention follow-up that is
// waiting on one of its own prompts.

// batchLifeLossTotals is the running per-player life lost in the batch
// named by Batch.
type batchLifeLossTotals struct {
	Batch uint64
	Lost  map[uuid.UUID]int
}

// stagedBatchTrigger is a trigger waiting for its batch to finish.
// Data only: the ability is found again by Key on the source, so
// nothing here is a closure and a clone shares the slice safely.
type stagedBatchTrigger struct {
	Event  Event
	Source uuid.UUID
	Key    string
	// Group is the second dimension of the staging key: what the
	// ability's total is taken over (batch_total.go). Empty for the
	// life-loss reading, which asks one question of the whole batch.
	Group string
}

// noteLifeLostLocked records n life lost by player in the live batch.
// n <= 0 is nothing lost. Caller must hold g.mu in write mode.
func (g *Game) noteLifeLostLocked(player uuid.UUID, n int) {
	if n <= 0 || player == uuid.Nil {
		return
	}
	b := g.currentEventBatchLocked()
	if g.batchLifeLost.Batch != b || g.batchLifeLost.Lost == nil {
		g.batchLifeLost = batchLifeLossTotals{Batch: b, Lost: map[uuid.UUID]int{}}
	}
	g.batchLifeLost.Lost[player] += n
	// #2450: the one place every life loss passes after the total has
	// moved, so it is where the loop breaker's progress mark is taken.
	g.noteLoopLifeLowLocked(player)
}

// lifeLostInBatchLocked is the total life player has lost in the live
// event batch. Caller must hold g.mu.
func (g *Game) lifeLostInBatchLocked(player uuid.UUID) int {
	if g.batchLifeLost.Batch != g.currentEventBatchLocked() {
		return 0
	}
	return g.batchLifeLost.Lost[player]
}

// LifeLostInBatchForEffect is the total life `player` has lost in the
// live event batch — everything lost at the same time as the event a
// trigger is being asked about (CR 603.2c). Meant for a
// TriggeredAbility.AtBatchEnd condition. Caller must hold g.mu (the
// trigger conditions already do).
func (g *Game) LifeLostInBatchForEffect(player uuid.UUID) int {
	return g.lifeLostInBatchLocked(player)
}

func cloneBatchLifeLossTotals(in batchLifeLossTotals) batchLifeLossTotals {
	if len(in.Lost) == 0 {
		return batchLifeLossTotals{Batch: in.Batch}
	}
	return batchLifeLossTotals{Batch: in.Batch, Lost: maps.Clone(in.Lost)}
}

// stageBatchEndTriggerLocked parks a matched AtBatchEnd ability until
// the batch settles. One entry per (source, key, batch): a second
// matching event of the same batch adds nothing, because the question
// is asked once, of the final totals. Caller must hold g.mu.
func (g *Game) stageBatchEndTriggerLocked(ev Event, source uuid.UUID, key, group string) {
	for _, s := range g.stagedBatchTriggers {
		if s.Source == source && s.Key == key && s.Event.Batch == ev.Batch && s.Group == group {
			return
		}
	}
	g.stagedBatchTriggers = append(g.stagedBatchTriggers[:len(g.stagedBatchTriggers):len(g.stagedBatchTriggers)],
		stagedBatchTrigger{Event: ev, Source: source, Key: key, Group: group})
}

// settleBatchEndTriggersLocked asks every staged ability whether its
// batch's totals satisfy it and dispatches the ones that do, through
// the ordinary harvest path (suppressors, OncePerBatch and trigger
// doublers all still apply). Idempotent and cheap when nothing is
// staged. The source must still be on the battlefield: the settle runs
// before the state-based actions sweep, so a creature a combat damage
// step is about to kill is still there to trigger.
//
// Caller must hold g.mu in write mode.
func (g *Game) settleBatchEndTriggersLocked() {
	if len(g.stagedBatchTriggers) == 0 {
		return
	}
	staged := g.stagedBatchTriggers
	g.stagedBatchTriggers = nil
	for _, s := range staged {
		// The source is still on the battlefield, or (#5487) still in a
		// zone its ability declared: a graveyard card's trigger that was
		// staged from there. "You" in a card's ability off the battlefield
		// is its owner (CR 108.4), as the declared-zone walk reads it.
		from := ZoneBattlefield
		if g.Battlefield == nil || !g.Battlefield.Contains(s.Source) {
			z := g.findCardZoneLocked(s.Source)
			if z == nil {
				continue
			}
			from = z.Kind
		}
		source := g.findCardByIDLocked(s.Source)
		if source == nil {
			continue
		}
		src := *source
		origin := triggerOfPermanent
		triggers := triggersOf(&src)
		if from != ZoneBattlefield {
			src.Controller = src.Owner
			origin = triggerOfNonPermanent
			triggers = TriggersForCard(src)
		}
		lki := src.Effective()
		for _, t := range triggers {
			if t.Key != s.Key || t.AtBatchEnd == nil || !TriggerWatchesFromZone(t, from) {
				continue
			}
			if !t.AtBatchEnd.holds(&src, g, s.Event) {
				continue
			}
			ev := s.Event
			if t.AtBatchEnd.Total != BatchTotalNone {
				// batch_total.go: the settled event carries the total.
				total, cards, excess := g.batchTotalLocked(&src, lki, t, s.Event)
				if total <= 0 || total < t.AtBatchEnd.AtLeast {
					continue
				}
				ev.Amount = total
				if t.AtBatchEnd.Total == BatchTotalEvents && t.AtBatchEnd.AtLeast > 0 {
					// #9634, CR 603.2c: "with N or more" is one question
					// about the whole batch. An attacker added to a
					// declaration that was already answered (CR 508.1d
					// keeps it open) does not ask it again.
					t.OncePerBatch = true
				}
				if t.AtBatchEnd.Total == BatchTotalDamage {
					ev.ExcessDamage = excess
				}
				if len(cards) > 0 && len(ev.CardIDs) == 0 {
					ev.CardIDs = cards
				}
			}
			pass := g.newHarvestPassLocked(ev)
			pass.settled = true
			g.harvestMatchLocked(&pass, src, lki, t, origin)
		}
	}
}

// BatchEndCondition is what an AtBatchEnd ability asks of the settled
// batch. One reading so far, the one #2183 needs.
type BatchEndCondition struct {
	// OpponentLostExactly, when positive: at least one opponent of the
	// source's controller lost exactly this much life in the batch.
	// Eliminated seats do not count.
	OpponentLostExactly int

	// Total, when set, makes the ability a "that much" / "that many"
	// reading over the simultaneous events instead of a life question:
	// it is dispatched once per group with the settled event's Amount
	// rewritten to the total. See batch_total.go.
	Total BatchTotal

	// AtLeast, when positive, dispatches the ability only if the settled
	// Total reaches it: "deals 4 or more damage", "attack with two or
	// more Spiders". Read with Total only.
	AtLeast int

	// AttackersInclude is "if a <A> and a <B> attacked this combat"
	// (Fearless Swashbuckler: "Whenever you attack, if a Pirate and a Vehicle
	// attacked this combat", #4464): the ability is dispatched only if, among
	// the creatures declared as attackers in the staged event's batch, each
	// named subtype is carried by at least one, which may be one creature
	// carrying them all. The engine emits one EventAttack per attacker, so only
	// the settled batch is the whole declaration (CR 508.1, 603.4). Plain data:
	// subtypes read through the layers (Card.HasSubtypeWord). Read alone, with
	// no Total.
	AttackersInclude []string
}

func (c *BatchEndCondition) holds(source *Card, g *Game, first Event) bool {
	if len(c.AttackersInclude) > 0 {
		return g.attackersIncludeLocked(source, first, c.AttackersInclude)
	}
	if c.Total != BatchTotalNone {
		return true // batchTotalLocked decides, with the totals in hand
	}
	if c.OpponentLostExactly > 0 {
		for _, seat := range g.Seats {
			if seat == nil || seat.Eliminated || !g.IsOpponent(source.Controller, seat.ID) {
				continue
			}
			if g.lifeLostInBatchLocked(seat.ID) == c.OpponentLostExactly {
				return true
			}
		}
		return false
	}
	return false
}

// attackersIncludeLocked reports whether the creatures `source`'s controller
// declared as attackers in `first`'s batch carry every subtype in `want`
// (BatchEndCondition.AttackersInclude). Events are appended in batch order, so
// the walk runs back from the end and stops once the batch is behind it. A
// creature that has already left the battlefield is read where it is now.
//
// Caller must hold g.mu.
func (g *Game) attackersIncludeLocked(source *Card, first Event, want []string) bool {
	have := make(map[string]bool, len(want))
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		if ev.Batch < first.Batch {
			break
		}
		if ev.Kind != EventAttack || ev.Batch != first.Batch || ev.Actor != source.Controller {
			continue
		}
		c := g.findCardByIDLocked(ev.CardID)
		if c == nil || !c.IsCreature() {
			continue
		}
		for _, sub := range want {
			if c.HasSubtypeWord(sub) {
				have[sub] = true
			}
		}
	}
	for _, sub := range want {
		if !have[sub] {
			return false
		}
	}
	return true
}
