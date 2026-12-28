package game

import (
	"strconv"

	"github.com/google/uuid"
)

// batch_total.go — "that much" and "that many" over simultaneous
// events (#3172 slice cav-d, ADR 0108 amendment 2026-10-13, CR 120.3,
// CR 510.2, CR 603.2c).
//
// The engine opens one EventDealDamage per (source, recipient), one
// EventDiscardCard per card and one EventETB per permanent. A printed
// "whenever ~ is dealt damage, … that much" or "whenever you discard
// one or more cards, … that many" is ONE trigger reading the TOTAL of
// what happened at the same time. Reading the events one at a time
// triggered once per source, so a Dragon blocked by two creatures
// reflected twice, with two target picks, where the printed card
// reflects once for the sum — and a per-instance damage booster
// (Torbran) counted twice.
//
// It is the second reading of AtBatchEnd (life_batch.go): the ability
// is staged when its first matching event arrives and settled once the
// batch is over, and the settled event is the FIRST matching event with
// its Amount rewritten to the total. A card reads
// `item.Trigger.Event.Amount`; the Build it already had is unchanged.
//
// # The two totals
//
//   - BatchTotalDamage: the sum of the damage dealt to the staged
//     event's Target in the staged event's damage instance — the
//     events one combat damage step opened (CR 510.2), or one damage
//     instruction (ADR 0108 owner decision 4). Each damaged object is
//     its own group, so Blasphemous Act is one trigger per creature,
//     and two separate instructions on one creature in the same
//     resolution are two groups, because they are two events.
//   - BatchTotalDamageDealt: the sum of the damage ONE SOURCE dealt, to
//     every recipient together, in the staged event's damage instance.
//     Dealt at different times (a first-strike step and the regular
//     step, two separate damage instructions) is a different group, so
//     it is never summed. With BatchEndCondition.AtLeast it reads
//     "deals N or more damage".
//   - BatchTotalCounters: the counters put on ONE permanent or player in
//     the batch, of every kind and from every source together. The engine
//     emits one event per kind and per damage source, so a proliferated
//     permanent with two kinds, or a player two infect creatures hit in one
//     combat damage step, is several events and one placement. Each
//     permanent and each player is its own group. Two placements one
//     resolution makes on the same permanent in turn count as one, the
//     approximation below: fewer triggers for the same total, never more.
//   - BatchTotalEvents: the number of events the ability matches in
//     the batch. One group for the whole batch, the OncePerBatch unit
//     (CR 603.2c), so two instructions of one resolution count as one
//     occurrence, which is the same approximation every "one or more"
//     card already makes.
//
// Both re-run the ability's own AppliesTo over the logged events, so a
// filter such as "artifacts you control" or "cards you discard" applies
// to the sum exactly as it applied to the first event.
//
// A BatchTotalEvents settle also carries the cards behind the counted
// events: the settled event's CardIDs are each accepted event's CardID, in
// the order the events happened (unless the opening event already names
// CardIDs of its own). "Whenever you discard one or more land cards, you
// may exile one of them" (Goramou the Coral-Taken) reads them. Plain data on
// the event the stack item already persists; additive.
//
// A BatchTotalDamage settle carries the group's ExcessDamage too, summed
// over the same accepted events: each event records only the excess it added
// (excess_damage_tally.go), so the sum is the excess of the whole damage (CR
// 120.10). "Whenever a creature is dealt excess damage" (Aegar, Toralf) is one
// trigger for several sources at once, and "damage equal to the excess" reads
// `item.Trigger.Event.ExcessDamage`.
//
// The total never reports less than the first event's own amount, so a
// log that lost events errs weaker than printed, never stronger. A restore
// point keeps the DamageInstance of every event a staged trigger still has
// to sum (life_batch_snapshot.go, #9634).

// BatchTotal names the sum an AtBatchEnd ability settles with.
type BatchTotal string

const (
	// BatchTotalNone is the life-loss reading of AtBatchEnd.
	BatchTotalNone BatchTotal = ""
	// BatchTotalDamage sums Amount over the EventDealDamage events one
	// damage instance dealt to one object.
	BatchTotalDamage BatchTotal = "damage"
	// BatchTotalDamageDealt sums Amount over the EventDealDamage events
	// ONE SOURCE dealt in one damage instance, across every recipient:
	// "whenever ~ deals 4 or more damage" (Spinneret and Spiderling),
	// where 2 to a blocker and 2 to a player are one 4. One group per
	// (source, damage instance).
	BatchTotalDamageDealt BatchTotal = "damage_dealt"
	// BatchTotalEvents counts the batch's matching events.
	BatchTotalEvents BatchTotal = "events"
	// BatchTotalCounters sums the counters the EventCounterPlaced and
	// EventPlayerCounterPlaced events put on one permanent or player:
	// "whenever you put one or more counters on a permanent or player, ...
	// that much damage" (All Will Be One). One group per permanent or
	// player.
	BatchTotalCounters BatchTotal = "counters"
	// BatchTotalLifeLost is the life the staged event's player lost in
	// the batch, over every source (batchLifeLost): "whenever a player
	// loses life, ... that many" (Hela, Mistress of Darkness). One group
	// per player.
	BatchTotalLifeLost BatchTotal = "life_lost"
)

// group is the staging key's second dimension for an event: one
// staged entry per distinct value, so two damaged creatures are two
// triggers and one creature damaged twice by one step is one.
func (c *BatchEndCondition) group(ev Event) string {
	if c != nil && (c.Total == BatchTotalLifeLost || c.Total == BatchTotalCounters) {
		return ev.Target.String()
	}
	if c != nil && c.Total == BatchTotalDamageDealt {
		return ev.Source.String() + "|" + strconv.FormatUint(uint64(ev.DamageInstance), 10)
	}
	if c == nil || c.Total != BatchTotalDamage {
		return ""
	}
	return ev.Target.String() + "|" + strconv.FormatUint(uint64(ev.DamageInstance), 10)
}

// batchTotalLocked is the settled total for one staged match: the
// events the ability watches, in the staged event's batch (and, for
// damage, on its object and instance), that the ability's AppliesTo
// still accepts. `cards` are the counted events' cards (BatchTotalEvents) and
// `excess` the excess damage among them (BatchTotalDamage).
//
// Caller must hold g.mu.
func (g *Game) batchTotalLocked(src *Card, lki Characteristic, t TriggeredAbility, first Event) (total int, cards []uuid.UUID, excess int) {
	if t.AtBatchEnd.Total == BatchTotalLifeLost {
		// The running per-player total (life_batch.go) already counts
		// what was LOST after every replacement, from every source. A
		// restore point written before #9634 has no such totals, so never
		// report less than the staged event's own loss: weaker than
		// printed, never stronger.
		return max(g.lifeLostInBatchLocked(first.Target), eventLifeLoss(first)), nil, 0
	}
	// Events are appended in batch order, so walk back from the end and
	// stop once the batch is behind us.
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		if ev.Batch < first.Batch {
			break
		}
		// #9634: `first` is the first match since the ability was last
		// asked, so an event before it in the same batch has been counted
		// already ("that many" twice over would be stronger than printed).
		// A threshold still reads the whole batch, and is met once.
		if t.AtBatchEnd.Total == BatchTotalEvents && t.AtBatchEnd.AtLeast == 0 && ev.Seq < first.Seq {
			break
		}
		if ev.Batch != first.Batch || !triggerWatches(t.Watches, ev.Kind) {
			continue
		}
		weight := 1
		if t.AtBatchEnd.Total == BatchTotalDamageDealt {
			if ev.Source == uuid.Nil || ev.Source != first.Source || ev.DamageInstance != first.DamageInstance {
				continue
			}
			weight = ev.Amount
		}
		if t.AtBatchEnd.Total == BatchTotalDamage {
			if ev.Target == uuid.Nil || ev.Target != first.Target || ev.DamageInstance != first.DamageInstance {
				continue
			}
			weight = ev.Amount
		}
		if t.AtBatchEnd.Total == BatchTotalCounters {
			if ev.Target == uuid.Nil || ev.Target != first.Target {
				continue
			}
			weight = g.countersPutByEventLocked(ev)
		}
		if weight <= 0 {
			continue
		}
		if t.AppliesTo != nil && !t.AppliesTo(ev, src, lki, g) {
			continue
		}
		total += weight
		if t.AtBatchEnd.Total == BatchTotalDamage {
			excess += ev.ExcessDamage
		}
		if t.AtBatchEnd.Total == BatchTotalEvents && ev.CardID != uuid.Nil {
			cards = append(cards, ev.CardID)
		}
	}
	// The walk ran newest first; the event order is oldest first.
	for i, j := 0, len(cards)-1; i < j; i, j = i+1, j-1 {
		cards[i], cards[j] = cards[j], cards[i]
	}
	if t.AtBatchEnd.Total == BatchTotalEvents && total < 1 {
		total = 1
	}
	if (t.AtBatchEnd.Total == BatchTotalDamage || t.AtBatchEnd.Total == BatchTotalDamageDealt) && total < first.Amount {
		total = first.Amount
	}
	// A permanent that has already left the battlefield (sacrificed later in
	// the same resolution) may no longer satisfy AppliesTo, and the event
	// that triggered the ability still happened.
	if t.AtBatchEnd.Total == BatchTotalCounters {
		total = max(total, g.countersPutByEventLocked(first))
	}
	return total, cards, max(excess, first.ExcessDamage)
}

// countersPutByEventLocked is how many counters one EventCounterPlaced or
// EventPlayerCounterPlaced put on its target. The first carries the total
// after the change and the second the change itself. Zero for a removal and
// for any other event.
//
// Caller must hold g.mu.
func (g *Game) countersPutByEventLocked(ev Event) int {
	switch ev.Kind {
	case EventCounterPlaced:
		return max(ev.Amount-g.counterCountBeforeLocked(ev), 0)
	case EventPlayerCounterPlaced:
		return max(ev.Amount, 0)
	}
	return 0
}

// eventLifeLoss is the life one EventChangeLife or EventDealDamage cost
// its player: a negative life change, or the damage that was life loss
// (Event.DamageLifeLoss). Zero for anything else.
func eventLifeLoss(ev Event) int {
	switch ev.Kind {
	case EventChangeLife:
		return max(-ev.Amount, 0)
	case EventDealDamage:
		return ev.DamageLifeLoss()
	}
	return 0
}
