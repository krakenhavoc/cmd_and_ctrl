package game

import "github.com/google/uuid"

// entry_roll.go — "as this permanent enters, roll <dice>" for ANY entry,
// and "you choose which one counter it enters with" (S8-05, #6479).
//
//	Jumbo Imp            "As this creature enters, roll a six-sided die.
//	                      This creature enters with a number of +1/+1
//	                      counters on it equal to the result."
//	Elvish Impersonators "As this creature enters, roll a six-sided die
//	                      twice. Its base power becomes the first result
//	                      and its base toughness becomes the second
//	                      result."
//	Dungeon Master       loyalty "1d4+1"
//
//	CR 614.1c   "Effects that read '[This permanent] enters with . . . ,'
//	             'As [this permanent] enters . . . ,' ... are replacement
//	             effects."
//	CR 614.12a  "If a replacement effect that modifies how a permanent
//	             enters the battlefield requires a choice, that choice is
//	             made before the permanent enters the battlefield."
//
// dice_cost.go's entry roll (EntryCountersFromCast.RollXSides) rolls X
// dice, X being the resolving spell's, so it rolls only for a cast. These
// clauses print a fixed number of dice, so they roll however the permanent
// enters: cast, reanimated, flickered, put onto the battlefield. The roll
// is therefore made INSIDE the entry's CR 614 window, by the replacement
// itself (ReplacementEffect.EntryRoll, data on the card's declaration).
//
// The roll goes through the one dice door (RollDiceThenForEffect), so a
// replacement of the roll applies, an ignored roll never happened (CR
// 706.6) and "whenever you roll one or more dice" sees the kept results. A
// door that asks a question (Squid Fire Knight's sticker, Ichor Elixir)
// pauses, and the entry waits behind it in the frozen-entry slot an entry
// card choice's discard uses (Game.frozenEntries): the roll's keyed tail
// (engine/entry-roll) thaws it, writes the results onto the event and
// re-enters the apply-loop. A table paused there is a restore point: the
// frozen entry is written with its event (ReplacementEvent.entryRollWaits)
// and the paused roll rides its own prompt.
//
// A roll that asks nothing runs its tail at once, inside the offer: the
// tail finds the entry still frozen and not yet waiting, leaves the kept
// results on the frozen copy (entryRolls), and the offer takes them back
// onto the live event and goes on, so nothing is paused.
//
// An entry that cannot pause (no resume, a window that must settle now, a
// roller who has left) still rolls, with DiceRoll.Settle: nobody is asked,
// and each "ignore one" ignores the die it added. A roll is not a "may":
// skipping it would leave Elvish Impersonators a 0/0, an outcome the card
// never prints.

// EntryRoll is one printed "as this permanent enters, roll N d<Sides>"
// clause and what its results do. Data: the catalog declares it on a
// ReplacementEffect (ReplacementEffect.EntryRoll), whose AppliesTo names
// the entry.
type EntryRoll struct {
	// Sides is the kind of die, N how many are rolled.
	Sides, N int
	// Counters, when set, is the kind of counter the permanent enters
	// with, as many as the kept results' total plus Plus: "+1/+1",
	// "funk", "loyalty".
	Counters string
	// Plus is added to that total: Dungeon Master's "1d4+1".
	Plus int
	// BasePT makes the first kept result its base power and the second
	// its base toughness (CR 613.4b): Elvish Impersonators.
	BasePT bool
}

// entryRollTailRef is the roll's continuation: the entry's event ID (N).
// An on-disk identity: never renamed, never reused.
// Assigned in init: the tail reaches the apply-loop, which reaches it.
var entryRollTailRef TailRef

// entryRollDoor is RollDiceThenForEffect, reached through a variable set
// in init: the apply-loop calling the dice door directly would close a
// package initialization cycle through every tail registered at package
// level (amassCreatedTail and its kin).
var entryRollDoor func(g *Game, r DiceRoll) error

func init() {
	entryRollTailRef = RegisterTail("engine/entry-roll", entryRollSettledAny)
	entryRollDoor = (*Game).RollDiceThenForEffect
}

// offerEntryRollLocked rolls an entry's own dice. Returns true when the
// roll is waiting on a question and the caller must bail with
// errReplacementPending; false when the results are already on the event.
//
// Caller must hold g.mu (write).
func (g *Game) offerEntryRollLocked(ev *ReplacementEvent, chosen activeReplacement) bool {
	g.markReplacementAppliedLocked(ev, chosen.id)
	settle := ev.mustSettleNow || !g.optionalReplacementResumableLocked(ev)
	return g.rollEntryDiceAnyLocked(ev, chosen, settle)
}

// rollEntryDiceAnyLocked makes the roll. `settle` is a window that cannot
// pause. The effect is already marked applied.
//
// Caller must hold g.mu (write).
func (g *Game) rollEntryDiceAnyLocked(ev *ReplacementEvent, chosen activeReplacement, settle bool) bool {
	spec := chosen.effect.EntryRoll
	if spec == nil || spec.Sides <= 0 || spec.N <= 0 || ev.Canceled {
		return false
	}
	roller := g.entryChoicePlayerLocked(ev, chosen)
	if roller == uuid.Nil {
		return false
	}
	// #8097: the roll's stream is keyed by its source's ordinal
	// (randForLocked). A created token is given one only when its
	// creation is announced, after the entry's replacements, so give it
	// its ordinal here: keyed by the token's fresh random ID, two games
	// from one seed rolled it differently and an undo re-rolled it. A
	// card that already has an ordinal keeps it (noteCreatedSourceLocked
	// is idempotent).
	g.noteCreatedSourceLocked(ev.CardID)
	roll := DiceRoll{
		Player: roller, Source: ev.CardID, Sides: spec.Sides, N: spec.N,
		Settle: settle || g.chooserGoneLocked(roller),
		Then:   KeyedTail{Ref: entryRollTailRef, Player: roller, Source: ev.CardID, N: int(ev.ID)},
	}
	g.freezeEntryChoiceLocked(ev, chosen)
	err := entryRollDoor(g, roll)
	f := g.takeFrozenEntryLocked(ev.ID)
	if err != nil {
		g.EmitEvent(Event{Kind: EventEffectError, Source: ev.CardID, ErrorMsg: err.Error()})
		return false
	}
	if f == nil {
		return false
	}
	if f.ev.entryRolls != nil || roll.Settle {
		applyEntryRollResults(ev, spec, f.ev.entryRolls)
		return false
	}
	// The roll asked a question: the entry waits frozen, and the roll's
	// tail resumes it.
	f.ev.entryRollWaits = true
	g.frozenEntries = append(append([]*replacementResumeFrame(nil), g.frozenEntries...), f)
	return true
}

// entryRollSettledAny is the roll's tail. With the entry waiting, it thaws
// it, writes the results and resumes it; with the offer still running, it
// hands the results back on the frozen copy.
func entryRollSettledAny(g *Game, o TailOutcome) error {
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
		frozen.ev.entryRolls = results
		g.frozenEntries = append(append([]*replacementResumeFrame(nil), g.frozenEntries...), frozen)
		return nil
	}
	ev, chosen := g.thawEntryChoiceLocked(frozen)
	ev.entryRollWaits = false
	applyEntryRollResults(ev, chosen.effect.EntryRoll, results)
	return g.continueEntryAfterChoiceLocked(ev)
}

// applyEntryRollResults writes the kept results onto the entry.
func applyEntryRollResults(ev *ReplacementEvent, spec *EntryRoll, results []int) {
	if spec == nil || ev == nil {
		return
	}
	if spec.Counters != "" {
		total := spec.Plus
		for _, r := range results {
			total += r
		}
		if total > 0 {
			ev.AddCounterAtETB(spec.Counters, total)
		}
	}
	if spec.BasePT && len(results) >= 2 {
		ev.EntersWithBasePT = true
		ev.EntersBasePower, ev.EntersBaseToughness = results[0], results[1]
	}
}

// settleEntryRollOrKindLocked settles an entry roll or an entry counter
// choice in a window that cannot ask: the dice are rolled with nobody
// asked, and the first counter kind is taken. The effect is already
// marked applied.
//
// Caller must hold g.mu (write).
func (g *Game) settleEntryRollOrKindLocked(ev *ReplacementEvent, a activeReplacement) {
	if ev.Canceled {
		return
	}
	if a.effect.EntryRoll != nil {
		g.rollEntryDiceAnyLocked(ev, a, true)
		return
	}
	if kinds := a.effect.EntryCounterKinds; len(kinds) > 0 {
		g.settleEntryCountersByDefaultLocked(ev, kinds, 1)
	}
}
