package game

import "github.com/google/uuid"

// damage_roll.go — S11-05 (#6479, ADR 0239): a damage replacement whose
// "instead" is a die roll, and the damage event that waits for it.
//
//	Goblin Bowling Team  "If this creature would deal damage to a permanent
//	                      or player, it deals that much damage plus the
//	                      result of a six-sided die roll to that permanent
//	                      or player instead."
//
//	CR 614.1a  "Effects that use the word 'instead' are replacement
//	            effects."
//	CR 706.1   "An effect that instructs a player to roll a die will
//	            specify what kind of die to roll and how many of those
//	            dice to roll."
//
// The die is rolled as the replacement applies, inside the damage event's
// CR 614 window, through the one dice door (RollDiceThenForEffect): a
// replacement of the roll applies, an ignored roll never happened (CR
// 706.6), and "whenever you roll one or more dice" sees the kept result.
//
// A door that asks a question (Squid Fire Knight's sticker) pauses, and
// the damage event waits behind it exactly as an entry waits behind its
// own roll (entry_roll.go): the event is frozen (Game.frozenEntries, the
// slot every "pause for an action, then resume the event" frame uses),
// the roll's keyed tail (engine/damage-roll) thaws it, adds the result and
// re-enters the apply-loop, and the damage is then dealt with the rest of
// its window. A table paused there is a restore point when the damage
// event is data (damageEventIsData): the frozen frame is written with its
// event, and the paused roll rides its own prompt. Nothing about it is a
// func on the Game: the frame names its continuation by key (ADR 0239).
//
// A roll that asks nothing runs its tail at once, inside the offer: the
// tail finds the event still frozen and not yet waiting, leaves the kept
// results on the frozen copy, and the offer takes them back onto the live
// event and goes on, so nothing is paused.
//
// A window that cannot pause (mustSettleNow) still rolls, with
// DiceRoll.Settle: the roll is not a "may", and skipping it would deal
// less damage than the card prints.

// DamageRoll is one printed "it deals that much damage plus the result of
// N d<Sides> instead" clause. Data: the catalog declares it on a
// ReplacementEffect (ReplacementEffect.DamageRoll), whose AppliesTo names
// the damage it replaces. The roll is made by the effect's controller.
type DamageRoll struct {
	// Sides is the kind of die, N how many are rolled. The kept results'
	// total (each with the roll's modifier, CR 706.2) is added to the
	// damage.
	Sides, N int
}

// damageRollTailRef is the roll's continuation: the damage event's ID (N).
// An on-disk identity: never renamed, never reused.
var damageRollTailRef TailRef

func init() {
	damageRollTailRef = RegisterTail("engine/damage-roll", damageRollSettled)
}

// offerDamageRollLocked rolls a damage replacement's dice. Returns true
// when the roll is waiting on a question and the caller must bail with
// errReplacementPending; false when the result is already on the event.
//
// Caller must hold g.mu (write).
func (g *Game) offerDamageRollLocked(ev *ReplacementEvent, chosen activeReplacement) bool {
	g.markReplacementAppliedLocked(ev, chosen.id)
	return g.rollDamageDiceLocked(ev, chosen, ev.mustSettleNow)
}

// rollDamageDiceLocked makes the roll. `settle` is a window that cannot
// pause. The effect is already marked applied.
//
// Caller must hold g.mu (write).
func (g *Game) rollDamageDiceLocked(ev *ReplacementEvent, chosen activeReplacement, settle bool) bool {
	spec := chosen.effect.DamageRoll
	if spec == nil || spec.Sides <= 0 || spec.N <= 0 || ev.Canceled || ev.Kind != RepEventDamage {
		return false
	}
	roller := g.entryChoicePlayerLocked(ev, chosen)
	if roller == uuid.Nil {
		return false
	}
	source := ev.Source
	if chosen.source != nil {
		source = chosen.source.InstanceID
	}
	roll := DiceRoll{
		Player: roller, Source: source, Sides: spec.Sides, N: spec.N,
		Settle: settle || g.chooserGoneLocked(roller),
		Then:   KeyedTail{Ref: damageRollTailRef, Player: roller, Source: source, N: int(ev.ID)},
	}
	g.freezeEntryChoiceLocked(ev, chosen)
	err := entryRollDoor(g, roll)
	f := g.takeFrozenEntryLocked(ev.ID)
	if err != nil {
		g.EmitEvent(Event{Kind: EventEffectError, Source: source, ErrorMsg: err.Error()})
		return false
	}
	if f == nil {
		return false
	}
	if f.ev.entryRolls != nil || roll.Settle {
		addDamageRollResults(ev, f.ev.entryRolls)
		return false
	}
	// The roll asked a question: the damage waits frozen, and the roll's
	// tail resumes it.
	f.ev.entryRollWaits = true
	g.frozenEntries = append(append([]*replacementResumeFrame(nil), g.frozenEntries...), f)
	return true
}

// damageRollSettled is the roll's tail. With the damage waiting, it thaws
// it, adds the result and resumes it; with the offer still running, it
// hands the results back on the frozen copy.
func damageRollSettled(g *Game, o TailOutcome) error {
	id := ReplacementEventID(o.Tail.N)
	frozen := g.takeFrozenEntryLocked(id)
	if frozen == nil {
		return nil
	}
	results := make([]int, 0, len(o.Rolls))
	for _, r := range o.Rolls {
		results = append(results, r+o.RollModifier)
	}
	if !frozen.ev.entryRollWaits {
		// An empty roll (every die ignored) still answers the offer.
		if results == nil {
			results = []int{}
		}
		frozen.ev.entryRolls = results
		g.frozenEntries = append(append([]*replacementResumeFrame(nil), g.frozenEntries...), frozen)
		return nil
	}
	ev, _ := g.thawEntryChoiceLocked(frozen)
	ev.entryRollWaits = false
	addDamageRollResults(ev, results)
	return g.continueEntryAfterChoiceLocked(ev)
}

// addDamageRollResults adds the kept results to the damage. A total below
// zero (a negative modifier) adds nothing: the clause adds a result, it
// never prevents damage.
func addDamageRollResults(ev *ReplacementEvent, results []int) {
	if ev == nil || ev.Canceled {
		return
	}
	total := 0
	for _, r := range results {
		total += r
	}
	if total > 0 {
		ev.DamageAmount += total
	}
}
