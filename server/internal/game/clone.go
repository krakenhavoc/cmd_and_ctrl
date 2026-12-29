package game

import (
	"slices"

	"github.com/google/uuid"
)

// clone.go gives Game a deep-copy snapshot used by the undo stack
// and (later) replay machinery. The exported Snapshot already
// returns a shallow copy fine for read-only inspection; Clone goes
// further and gives back an entirely independent *Game whose
// mutation cannot affect the receiver.
//
// Cloned state intentionally drops the rwmutex (a fresh receiver
// owns its own) and COPIES the randomness: the RNG key and the
// per-stream draw counters (rng.go). Undo therefore REWINDS the
// random stream — restoring a clone and re-applying the same action
// draws exactly what the undone action drew, so undo cannot be used
// to reshuffle, re-roll or re-pick (ADR 0054 Decision 4, which
// reversed the old "undo does not rewind" contract).

// Clone returns a deep copy of the game suitable for stashing on the
// undo stack and later replacing the live receiver via *g = *clone.
//
// Concurrency: takes a read lock for the duration of the copy, so
// callers don't have to. The clone itself has its own zero-value
// mutex and is safe to mutate without affecting the original.
func (g *Game) Clone() *Game {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cloneLocked()
}

// cloneForTrialLocked is cloneLocked for a throwaway trial: a clone
// that runs the real executor to answer a question (can this plan fund
// the cost, would this spell destroy that) and is then dropped, its
// events with it (#7282, #3615 perf8).
//
// A clone's log is the original's, capped at its length (#629), so the
// trial's first event copied the whole log: a payment check late in a
// big game copied thousands of events to emit three taps. Here the
// trial is lent the original's spare capacity instead, so its events
// go into slots past the original's length that no reader of the
// original can see (every slice of this log is at most its length: a
// clone or a snapshot is capped, and the log is only ever appended to
// or replaced by a capped slice, RestoreFrom). The original's next
// event overwrites them, as an undone action's events are overwritten.
//
// Only one trial may borrow at a time (trials run under the read lock,
// so two readers can ask at once); the others copy as before. The
// caller must call g.returnTrialLog(lent) once it is done with the
// trial, and must not let the trial, or anything holding its log,
// outlive that. Caller must hold g.mu (read or write).
func (g *Game) cloneForTrialLocked() (trial *Game, lent bool) {
	trial = g.cloneLocked()
	if cap(g.Events) == len(g.Events) || !g.trialLogLent.CompareAndSwap(false, true) {
		return trial, false
	}
	trial.Events = g.Events[:len(g.Events):cap(g.Events)]
	return trial, true
}

// returnTrialLog ends cloneForTrialLocked's loan.
func (g *Game) returnTrialLog(lent bool) {
	if lent {
		g.trialLogLent.Store(false)
	}
}

// cloneLocked is the unlocked variant. Caller must already hold
// g.mu (read or write).
func (g *Game) cloneLocked() *Game {
	out := &Game{
		ID:                g.ID,
		CreatedAt:         g.CreatedAt,
		State:             g.State,
		Turn:              g.Turn,
		MulligansOpen:     g.MulligansOpen,
		OpeningRoll:       cloneOpeningRoll(g.OpeningRoll),
		PendingDealSeat:   cloneIntPtr(g.PendingDealSeat),
		Planechase:        clonePlanechase(g.Planechase),
		PlanarDeck:        cloneZone(g.PlanarDeck),
		PlanarFaceUp:      cloneZone(g.PlanarFaceUp),
		Monarch:           g.Monarch,
		HeadChef:          g.HeadChef,
		Initiative:        g.Initiative,
		DayNight:          g.DayNight,
		Settings:          g.Settings,
		StartingSeat:      g.StartingSeat,
		SplitSecondActive: g.SplitSecondActive,
		TurnOrderReversed: g.TurnOrderReversed,
		// S8-16: Team-Up!'s rule.
		NeighboursOutWinSource: g.NeighboursOutWinSource,
		// ADR 0057: the result of an ended game (its own pointer, so an
		// undo snapshot never shares it) and the deferred departure of
		// an active player who lost mid-resolution.
		Outcome:               cloneGameOutcome(g.Outcome),
		ActiveSeatLeftPending: g.ActiveSeatLeftPending,
		// ADR 0188 Decision 12: a turn change waiting on its question.
		TurnChangePending: g.TurnChangePending,
		// #2165: CR 724.1's deferred half — the turn an effect ended
		// whose cleanup step has not begun.
		TurnEndPending: g.TurnEndPending,
		// S7-27: the table clock and its timers. An undo restores the
		// timers but keeps the live clock (RestoreFrom).
		wallClock:  g.wallClock,
		WallTimers: cloneWallTimers(g.WallTimers),
		// #3856, CR 727: a restart waiting on its boundary, and the
		// new game's "then" waiting on the mulligans. Own copies.
		RestartPending: cloneGameRestart(g.RestartPending),
		RestartTail:    cloneGameRestart(g.RestartTail),
		// ADR 0222 §3: the match. Its own copy, so undoing the action
		// that ended a game takes the score back with it.
		Match: cloneMatch(g.Match),
		// #2881: the active player's standing end_turn. Its own
		// pointer, so a clone never shares the live order.
		passTurn: clonePassTurnOrder(g.passTurn),
		// #628: both halves of the CR 732 breaker. The threshold is
		// configuration and copies by value; the notice is a per-turn
		// fact an undo must be able to rewind past, so it gets its own
		// pointer rather than sharing the live one.
		LoopThreshold: g.LoopThreshold,
		LoopNotice:    cloneLoopNotice(g.LoopNotice),
		// ADR 0193: the demonstrated loop is plain data and rewinds
		// with an undo (which then discards it, ws.Room.undo).
		LoopRecording: cloneLoopRecording(g.LoopRecording),
		// ADR 0253: the detected loop rewinds with an undo too.
		LoopCycle: cloneLoopCycle(g.LoopCycle),
		// The randomness is copied, not shared: the key by value
		// (an array) and the counters deeply, because randForLocked
		// increments the live map in place. The clone therefore
		// remembers how many draws each stream had taken, and
		// RestoreFrom puts that back — undo rewinds randomness, the
		// same way a snapshot restore resumes it (ADR 0054
		// Decisions 3-4).
		rngKey:            g.rngKey,
		rngCounters:       cloneRNGCounters(g.rngCounters),
		rngTurn:           g.rngTurn,
		sourceOrdinals:    cloneSourceOrdinals(g.sourceOrdinals),
		sourceOrdinalNext: g.sourceOrdinalNext,
		// ADR 0121 §5: copied so a clone is the whole game, but
		// RestoreFrom never puts it back (see there). The ring of
		// recent table rolls is not copied: only the live game
		// re-emits from it.
		tableRollNext: g.tableRollNext,
	}
	if len(g.StackMeta) > 0 {
		out.StackMeta = make(map[uuid.UUID]*StackItem, len(g.StackMeta))
		for k, v := range g.StackMeta {
			out.StackMeta[k] = cloneStackItem(v)
		}
	}
	if len(g.PendingTriggers) > 0 {
		out.PendingTriggers = make([]*StackItem, len(g.PendingTriggers))
		for i, t := range g.PendingTriggers {
			out.PendingTriggers[i] = cloneStackItem(t)
		}
	}
	// S22 delayed triggers. Deep-copied for the same reason
	// PendingTriggers is: an undo that rewinds past the spell which
	// scheduled the return must un-schedule it, and one that rewinds
	// to a point where it was still owed must restore it intact.
	// The Effect func is shared — see cloneDelayedTrigger.
	if len(g.DelayedTriggers) > 0 {
		out.DelayedTriggers = make([]*DelayedTrigger, len(g.DelayedTriggers))
		for i, d := range g.DelayedTriggers {
			out.DelayedTriggers[i] = cloneDelayedTrigger(d)
		}
	}
	// ADR 0059 Decision 10: the extra-turn queue is plain data. An undo
	// past the Time Warp that queued a turn must un-queue it.
	out.ExtraTurns = cloneExtraTurns(g.ExtraTurns)
	// ADR 0248 §3: the team totals are plain data.
	out.Teams = append([]TeamTotals(nil), g.Teams...)
	// ADR 0250 §3: and so is who was in the game as the turn began.
	out.InfluenceSeats = g.InfluenceSeats
	out.NextExtraRef = g.NextExtraRef
	// ADR 0059 Decision 10: the turn plan is plain data too. An undo
	// past a Relentless Assault must take its phases back out.
	out.TurnPlan = clonePlan(g.TurnPlan)
	out.NextPhaseID = g.NextPhaseID
	// ADR 0188 Decision 13 (#5277): an undo past Bumi's trigger takes its
	// waiting rule back out.
	out.PhaseEffects = clonePhaseEffects(g.PhaseEffects)
	out.planAt = g.planAt
	if len(g.LoyaltyActivatedThisTurn) > 0 {
		out.LoyaltyActivatedThisTurn = make(map[uuid.UUID]bool, len(g.LoyaltyActivatedThisTurn))
		for k, v := range g.LoyaltyActivatedThisTurn {
			out.LoyaltyActivatedThisTurn[k] = v
		}
	}
	out.LoyaltyActivatedTwiceThisTurn = copyBoolMap(g.LoyaltyActivatedTwiceThisTurn)
	out.LoyaltyExtraActivationsThisTurn = copyIntMap(g.LoyaltyExtraActivationsThisTurn)
	out.LoyaltyExtraActivationsUsedThisTurn = copyNestedIntMap(g.LoyaltyExtraActivationsUsedThisTurn)
	out.LoyaltyTwiceThisTurn = copyBoolMap(g.LoyaltyTwiceThisTurn)
	out.TapForeignLandsThisTurn = copyBoolMap(g.TapForeignLandsThisTurn)
	out.LoyaltyPermanentTwiceThisTurn = copyBoolMap(g.LoyaltyPermanentTwiceThisTurn)
	out.LoyaltyPermanentExtraThisTurn = copyIntMap(g.LoyaltyPermanentExtraThisTurn)
	out.LoyaltyPermanentExtraUsedThisTurn = copyIntMap(g.LoyaltyPermanentExtraUsedThisTurn)
	if len(g.SpellsCastThisTurn) > 0 {
		out.SpellsCastThisTurn = make(map[uuid.UUID]CastTally, len(g.SpellsCastThisTurn))
		for k, v := range g.SpellsCastThisTurn {
			out.SpellsCastThisTurn[k] = v
		}
	}
	if len(g.ForetoldThisTurn) > 0 {
		out.ForetoldThisTurn = make(map[uuid.UUID]int, len(g.ForetoldThisTurn))
		for k, v := range g.ForetoldThisTurn {
			out.ForetoldThisTurn[k] = v
		}
	}
	out.PilesOrGuessesThisTurn = copyUUIDs(g.PilesOrGuessesThisTurn)
	if len(g.DilemmasFacedThisTurn) > 0 {
		out.DilemmasFacedThisTurn = make(map[uuid.UUID]int, len(g.DilemmasFacedThisTurn))
		for k, v := range g.DilemmasFacedThisTurn {
			out.DilemmasFacedThisTurn[k] = v
		}
	}
	if len(g.LandsPlayedThisTurn) > 0 {
		out.LandsPlayedThisTurn = make(map[uuid.UUID]int, len(g.LandsPlayedThisTurn))
		for k, v := range g.LandsPlayedThisTurn {
			out.LandsPlayedThisTurn[k] = v
		}
	}
	if len(g.ExtraLandDropsThisTurn) > 0 {
		out.ExtraLandDropsThisTurn = make(map[uuid.UUID]int, len(g.ExtraLandDropsThisTurn))
		for k, v := range g.ExtraLandDropsThisTurn {
			out.ExtraLandDropsThisTurn[k] = v
		}
	}
	out.TurnTally = cloneTurnTally(g.TurnTally)
	out.Activations = cloneActivationTally(g.Activations)
	out.OnlyOnceTriggered = copyStringIntMap(g.OnlyOnceTriggered)
	out.AbilityCountsEver = copyStringIntMap(g.AbilityCountsEver)
	if g.DrawnThisStep != nil {
		out.DrawnThisStep = make(map[uuid.UUID]int, len(g.DrawnThisStep))
		for player, n := range g.DrawnThisStep {
			out.DrawnThisStep[player] = n
		}
	}
	if len(g.DrawnThisTurn) > 0 {
		out.DrawnThisTurn = make(map[uuid.UUID][]uuid.UUID, len(g.DrawnThisTurn))
		for k, v := range g.DrawnThisTurn {
			// Fresh backing array per player: the live map is appended
			// to on every draw, and an undo snapshot sharing it would
			// grow as the game it was taken from moved on.
			out.DrawnThisTurn[k] = append([]uuid.UUID(nil), v...)
		}
	}
	if len(g.DiscardPending) > 0 {
		out.DiscardPending = make(map[uuid.UUID]int, len(g.DiscardPending))
		for k, v := range g.DiscardPending {
			out.DiscardPending[k] = v
		}
	}
	out.Battlefield = cloneZone(g.Battlefield)
	out.Stack = cloneZone(g.Stack)
	out.Exile = cloneZone(g.Exile)
	// #1199: the phased-out holding slice. Deep-copied like any other
	// zone, which is what makes an undo across a phase-out or a
	// phase-in exact — the state is a Card value in a slice, not a
	// flag several subsystems have to agree about. See ADR 0084.
	out.PhasedOut = cloneZone(g.PhasedOut)
	out.Seats = make([]*Player, len(g.Seats))
	for i, p := range g.Seats {
		out.Seats[i] = clonePlayer(p)
	}
	if len(g.Promises) > 0 {
		out.Promises = make(map[PromiseKey]int, len(g.Promises))
		for k, v := range g.Promises {
			out.Promises[k] = v
		}
	}
	if g.Vote != nil {
		out.Vote = cloneVote(g.Vote)
	}
	out.PlayerControls = clonePlayerControls(g.PlayerControls)
	out.DeclarationControls = slices.Clone(g.DeclarationControls)
	out.AttackHandoff = cloneAttackHandoff(g.AttackHandoff)
	// PendingChoices: deep-copy pointers.
	if len(g.PendingChoices) > 0 {
		out.PendingChoices = make([]*PendingChoice, len(g.PendingChoices))
		for i, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			cloned := *c
			// S15: ColorOptions is a slice — copy the backing array
			// so post-clone mutations on one don't leak to the other.
			if len(c.ColorOptions) > 0 {
				cloned.ColorOptions = append([]string(nil), c.ColorOptions...)
			}
			// #9827: a sacrifice ward's payers, a hint on the wire.
			if len(c.AcceptSacrifices) > 0 {
				cloned.AcceptSacrifices = append([]uuid.UUID(nil), c.AcceptSacrifices...)
			}
			// S32 mana pipeline (#352): the spend restrictions a
			// PendingChoiceMana will stamp onto the token it mints.
			// New game state, so it needs its own backing array for
			// exactly the reason ColorOptions does — an undo that
			// shared it would let the restored game mutate the live
			// one, and the thing being shared here decides what the
			// mana may legally pay for.
			if len(c.ManaRestrictions) > 0 {
				cloned.ManaRestrictions = append([]string(nil), c.ManaRestrictions...)
			}
			// #1547: the spend riders ride the choice too, and are
			// game state for the same reason.
			cloned.ManaRiders = copyManaRiders(c.ManaRiders)
			// #742: the per-colour amounts of a one-pick-N-mana
			// choice. A map, so it needs its own copy for the same
			// reason the slices do.
			cloned.ManaAmounts = copyManaAmounts(c.ManaAmounts)
			// #2558: the colours a different-colours pick has already
			// named.
			if len(c.ManaChosen) > 0 {
				cloned.ManaChosen = append([]string(nil), c.ManaChosen...)
			}
			// #3939: an activation's settled colours and the picks it
			// still owes.
			if len(c.ManaSettled) > 0 {
				cloned.ManaSettled = append([]string(nil), c.ManaSettled...)
			}
			cloned.ManaPicksLeft = copyManaPickSlots(c.ManaPicksLeft)
			if len(c.TriggerOrderIDs) > 0 {
				cloned.TriggerOrderIDs = append([]uuid.UUID(nil), c.TriggerOrderIDs...)
			}
			if len(c.PickTargetPlayers) > 0 {
				cloned.PickTargetPlayers = append([]uuid.UUID(nil), c.PickTargetPlayers...)
			}
			if len(c.PickTargetCards) > 0 {
				cloned.PickTargetCards = append([]uuid.UUID(nil), c.PickTargetCards...)
			}
			// #764 mode_pick: the offered options and their labels.
			// Own backing arrays for the same reason every other slice
			// here gets one.
			if len(c.ModeOptionIndex) > 0 {
				cloned.ModeOptionIndex = append([]int(nil), c.ModeOptionIndex...)
			}
			if len(c.ModeOptionLabel) > 0 {
				cloned.ModeOptionLabel = append([]string(nil), c.ModeOptionLabel...)
			}
			// ADR 0097: the used half of the offer, for the same reason.
			if len(c.ModeUsedIndex) > 0 {
				cloned.ModeUsedIndex = append([]int(nil), c.ModeUsedIndex...)
			}
			if len(c.ModeUsedLabel) > 0 {
				cloned.ModeUsedLabel = append([]string(nil), c.ModeUsedLabel...)
			}
			// S22 search chooser: the candidate list is a slice, so
			// it needs its own backing array for the same reason
			// every other slice here does — an undo that shared it
			// would let the restored game mutate the live one.
			if len(c.SearchCards) > 0 {
				cloned.SearchCards = append([]uuid.UUID(nil), c.SearchCards...)
			}
			// #3217: and the subset of it that sits in the graveyard.
			if len(c.SearchGraveyardCards) > 0 {
				cloned.SearchGraveyardCards = append([]uuid.UUID(nil), c.SearchGraveyardCards...)
			}
			// #3988: and the subset that sits in the searched hand.
			if len(c.SearchHandCards) > 0 {
				cloned.SearchHandCards = append([]uuid.UUID(nil), c.SearchHandCards...)
			}
			// S10-17: and what a card shuffled in mid-search may be.
			if len(c.SearchAdmitsShuffled) > 0 {
				cloned.SearchAdmitsShuffled = append([]uuid.UUID(nil), c.SearchAdmitsShuffled...)
			}
			// S16.5 copy chooser: same reason again — the candidate
			// list a Clone is choosing from is a slice.
			if len(c.CopyOptions) > 0 {
				cloned.CopyOptions = append([]uuid.UUID(nil), c.CopyOptions...)
			}
			if len(c.ExcludedTypes) > 0 {
				cloned.ExcludedTypes = append([]string(nil), c.ExcludedTypes...)
			}
			// The chained-choice candidate list, for the same reason
			// as every slice above it.
			if len(c.ChooseCards) > 0 {
				cloned.ChooseCards = append([]uuid.UUID(nil), c.ChooseCards...)
			}
			if len(c.ChoosePlayers) > 0 {
				cloned.ChoosePlayers = append([]uuid.UUID(nil), c.ChoosePlayers...)
			}
			if len(c.ChooseSuggested) > 0 {
				cloned.ChooseSuggested = append([]uuid.UUID(nil), c.ChooseSuggested...)
			}
			// #568: the branches of an option pick. A slice of
			// structs each holding a card slice, so the deep copy
			// goes one level further than every other field here —
			// a shallow copy would share the pile arrays with the
			// undo snapshot.
			cloned.PickOptions = cloneChoiceOptions(c.PickOptions)
			cloned.OptionCarry = copyUUIDs(c.OptionCarry)
			// #4264: a keyed pay-unless's non-mana payment, with its
			// own Either list.
			cloned.PayActionClause = copyPayAction(c.PayActionClause)
			cloned.Asked = copyAskedItem(c.Asked)
			cloned.pickTail = copyKeyedTail(c.pickTail)
			cloned.PayTap = copyPayTapSpec(c.PayTap)
			cloned.PayAmount = copyPayAmountPrompt(c.PayAmount)
			cloned.MayPayX = copyMayPayXClause(c.MayPayX)
			cloned.AttackSplit = cloneAttackSplit(c.AttackSplit)
			cloned.nameThen = copyKeyedTail(c.nameThen)
			cloned.sourceShield = cloneSourceShield(c.sourceShield)
			cloned.PickWords = copyStrings(c.PickWords)
			cloned.NameVocabulary = copyStrings(c.NameVocabulary)
			cloned.PickNums = copyInts(c.PickNums)
			cloned.OptionObjects = cloneObjectRefs(c.OptionObjects)
			// ADR 0146: a ballot's vote is mutated as it is cast.
			cloned.CouncilVote = cloneCouncilVote(c.CouncilVote)
			cloned.TurnSkipOrder = cloneTurnSkipOrder(c.TurnSkipOrder)
			cloned.AnyPlayerOffer = cloneAnyPlayerOffer(c.AnyPlayerOffer)
			cloned.ordered = cloneOrderedPicks(c.ordered)
			cloned.Assist = cloneAssistPrompt(c.Assist)
			// #793: the replacement resume frame holds the in-flight
			// ReplacementEvent, and answering the prompt MUTATES it —
			// Doubling Season doubles CounterDelta in place, Rhox
			// Faithmender doubles LifeDelta, and a life change's
			// continuation is consumed as it runs. Sharing that event
			// with the undo snapshot makes an UNDONE answer
			// unrepeatable: the replay doubles an already-doubled
			// value and finds the continuation gone. Giving the
			// snapshot its own copy is what makes "undo the answer,
			// answer again" land where answering once would.
			//
			// The gathered `applicable` list stays shared, like every
			// other server-only frame on a PendingChoice: a resume
			// reads it and never writes it.
			cloned.replacementResume = cloneReplacementResume(c.replacementResume)
			// #1529: the CR 603.3d target walk. Answering a step
			// MUTATES the frame (the cursor advances and the pick is
			// appended), so a frame shared with the undo snapshot came
			// back already answered: the restored prompt read a
			// finished walk, and answering it again dropped the
			// trigger. The snapshot gets its own cursor and picks;
			// the steps, spec and source it only reads stay shared.
			cloned.pickTargetResume = clonePickTargetFrame(c.pickTargetResume)
			if c.RetargetNext != nil {
				cloned.RetargetNext = append([]TargetRef(nil), c.RetargetNext...)
			}
			// #2622: the CR 707.10c copy walk, for the same reason —
			// answering a step advances its cursor and rewrites its
			// target list.
			cloned.copyResume = cloneCopyFrame(c.copyResume)
			out.PendingChoices[i] = &cloned
		}
	}
	// Event log: SHARED, not copied (#629).
	//
	// The log is append-only and 184 bytes an entry, so the deep copy
	// this used to be made every undo snapshot — one per action —
	// cost O(events) in time and memory. A few thousand events is
	// invisible; a long game or a trigger loop makes each action copy
	// megabytes, and the total is quadratic in the length of the
	// game.
	//
	// Sharing is safe because of what a snapshot does with the log:
	// it only ever reads entries that already existed when it was
	// taken, and entries never change after they are appended. The
	// recorded length is the slice header's own len, and RestoreFrom
	// truncating to it is what makes an undo drop exactly the events
	// the undone action emitted.
	//
	// The three-index slice is the safety belt. Capping cap to len
	// means a write through the snapshot — an append by some future
	// caller that decides to mutate a clone — reallocates instead of
	// scribbling into the live game's backing array past its length,
	// and equally that the live game's appends after a RestoreFrom
	// cannot rewrite entries an older snapshot still points at. The
	// cost is one reallocation on the first event emitted after an
	// undo, which is a rounding error against a copy per action.
	//
	// The persisted snapshot in snapshot.go is a different animal and
	// still copies: it serialises to JSON and outlives the process.
	//
	// Listeners are process-lifetime singletons — shallow-copy the
	// slice so the clone dispatches to the same subscribers the
	// original did.
	out.Events = g.Events[:len(g.Events):len(g.Events)]
	out.eventSeq = g.eventSeq
	// #829: the batch counter rewinds with the log, and the
	// once-per-batch marks rewind with it. Carrying one without the
	// other is the whole bug class: the counter alone would let an
	// undone trigger fire twice for one batch, the marks alone would
	// swallow the re-done one.
	out.eventBatch = g.eventBatch
	out.oncePerBatchFired = copyStringUint64Map(g.oncePerBatchFired)
	// #2183: the batch life totals rewind with the batch they name.
	out.batchLifeLost = cloneBatchLifeLossTotals(g.batchLifeLost)
	out.stagedBatchTriggers = g.stagedBatchTriggers
	// ADR 0107 §6: owed follow-ups rewind with the shields they belong
	// to. Copy on write everywhere, so the slice is shared.
	out.preventionFollowUps = g.preventionFollowUps
	// #2040: the parked continuations take the live *Game as an
	// argument, so a clone shares them (copy on write).
	out.followUpParks = g.followUpParks
	// ADR 0108 PR 0: the instance counter rewinds with the records that
	// name its IDs, and the combat step's instance with the batch it is
	// keyed on, so a re-done instance can never reuse an ID an undone
	// record still holds.
	out.damageInstanceSeq = g.damageInstanceSeq
	out.openDamageInstance = g.openDamageInstance
	out.combatDamageInstance = g.combatDamageInstance
	out.combatDamageInstanceBatch = g.combatDamageInstanceBatch
	// ADR 0108 §10: the life totals the instances began with rewind with
	// the counter. Copy on write, so the slice is shared.
	out.damageInstanceLives = g.damageInstanceLives
	// ADR 0108 §7: a division rewinds with the shield it divides. Copy
	// on write, so the slice is shared.
	out.shieldDivisions = g.shieldDivisions
	out.redirectOrders = g.redirectOrders
	out.damageStage = cloneDamageStage(g.damageStage)
	// #830: the block declaration's announcements rewind with the
	// declaration. An undo across a re-point that kept them would
	// swallow the re-done "becomes blocked"; dropping them would
	// announce the same attacker twice.
	out.announcedBlocks = copyUUIDListMap(g.announcedBlocks)
	out.blockedAttackers = copyBoolMap(g.blockedAttackers)
	// #859: the attack declaration's announcements rewind with it for
	// the same reason — an undo across a re-point that kept them
	// would swallow the re-done attack trigger.
	out.announcedAttacks = copyBoolMap(g.announcedAttacks)
	// #1364: the last-known defending players rewind with the attack
	// declarations they describe.
	out.attackDefenders = copyUUIDPairMap(g.attackDefenders)
	// ADR 0224: and the bands those attacks were declared in.
	out.attackBands = copyUUIDPairMap(g.attackBands)
	// #1279: which defenders have completed their block declaration
	// rewinds with the declaration — an undo back past a defender's
	// finish_blocks reopens it, so the attacker they had not blocked
	// is not "unblocked" to ninjutsu until they choose again.
	out.blocksDeclared = copyBoolMap(g.blocksDeclared)
	out.blocksHeld = copyBoolMap(g.blocksHeld)
	// #2021: and whether the declaration as a whole is over, for the
	// same reason.
	out.blockDeclarationClosed = g.blockDeclarationClosed
	out.attacksDeclared = g.attacksDeclared
	out.combatHadAttackers = g.combatHadAttackers
	// #716: and the combat damage steps' participation record rewinds
	// with the combat it belongs to. An undo back into the priority
	// window between the two steps that dropped it would let every
	// first-striker deal its damage a second time in the regular step.
	out.firstStrikeStepParticipants = copyBoolMap(g.firstStrikeStepParticipants)
	// S8-17: and the last-strike record.
	out.lastStrikeStepParticipants = copyBoolMap(g.lastStrikeStepParticipants)
	// #6098: and the record of what had to attack.
	out.hadToAttack = copyBoolMap(g.hadToAttack)
	// #3665: the step's damage held behind its prompts rewinds with
	// them. Copy on write, so it is shared.
	out.heldCombatDamage = g.heldCombatDamage
	if len(g.Listeners) > 0 {
		out.Listeners = make([]Listener, len(g.Listeners))
		copy(out.Listeners, g.Listeners)
	}
	// Replacement registries (S17). Effects are immutable value
	// structs (func fields are process-lifetime) — copying the slice
	// headers into fresh backing arrays is enough; what matters is
	// that an append/clear on the original after the snapshot can't
	// reach the clone and vice versa.
	if len(g.BuiltinReplacements) > 0 {
		out.BuiltinReplacements = make([]ReplacementEffect, len(g.BuiltinReplacements))
		copy(out.BuiltinReplacements, g.BuiltinReplacements)
	}
	// #2461: a test's registered replacements ride along, so a trial
	// run on a clone (planFundsLocked) sees the same CR 614 window the
	// live game would. Empty outside tests.
	if len(g.testReplacements) > 0 {
		out.testReplacements = append([]ReplacementEffect(nil), g.testReplacements...)
	}
	// Scoped effects (ADR 0041 phase 3) — the data twin of the slice
	// above (and, since tier 3b, of the until-end-of-turn block rules
	// too — #750): a record is written once at registration and never
	// mutated (see the immutability contract on the type), so a fresh
	// backing array is enough. What must not be
	// shared is the array itself — the cleanup-step sweeps replace the
	// slice rather than compacting in place precisely so an undo
	// snapshot taken mid-turn still holds the effects that were live
	// when it was taken.
	out.ScopedEffects = cloneScopedEffects(g.ScopedEffects)
	out.scopedEffectSeq = g.scopedEffectSeq
	out.entryOrdinalSeq = g.entryOrdinalSeq
	out.entryOrdinalShared = g.entryOrdinalShared
	// CR 603.10 LKI snapshots (S19). Values are Characteristic copies
	// that are never mutated after being stored, so a per-entry value
	// copy is sufficient. Usually empty — entries live only for the
	// duration of one LTB-emitting mutation.
	if len(g.lastKnownBattlefield) > 0 {
		out.lastKnownBattlefield = make(map[uuid.UUID]Characteristic, len(g.lastKnownBattlefield))
		for k, v := range g.lastKnownBattlefield {
			out.lastKnownBattlefield[k] = v
		}
	}
	if len(g.lastKnownTriggerIdentity) > 0 {
		out.lastKnownTriggerIdentity = make(map[uuid.UUID]triggerIdentityLKI, len(g.lastKnownTriggerIdentity))
		for k, v := range g.lastKnownTriggerIdentity {
			out.lastKnownTriggerIdentity[k] = v
		}
	}
	// #1218: lastKnownCounters' values are themselves maps, so unlike
	// its two siblings above each entry needs its OWN copy — sharing
	// the inner map would let a mutation on the clone (or the undo it
	// is taken for) write through to the live game's snapshot.
	if len(g.lastKnownCounters) > 0 {
		out.lastKnownCounters = make(map[uuid.UUID]map[string]int, len(g.lastKnownCounters))
		for k, v := range g.lastKnownCounters {
			out.lastKnownCounters[k] = copyStringIntMap(v)
		}
	}
	// #1255: an undo across a counterspell rewinds the record with the
	// spell, so a replay that counters it again records it again.
	out.lastKnownStack = cloneLastKnownStack(g.lastKnownStack)
	out.lastKnownAbilities = cloneLastKnownAbilities(g.lastKnownAbilities)
	// #1379: an undo across a removal spell rewinds the record with
	// the permanent it describes.
	out.lastKnownPermanents = cloneLastKnownPermanents(g.lastKnownPermanents)
	// CR 614.5 once-per-event marks for events PAUSED on a CR 616 /
	// "may" replacement prompt (#808). Between actions the map holds an entry
	// only for an event whose prompt is still open, and that entry is
	// part of the prompt's state: an effect that applied on its own
	// before the prompt was queued is marked there, and nowhere else.
	// Answering the prompt deletes the entry when the event settles, so
	// an undo snapshot that did not carry its own copy would replay the
	// answer with the mark gone — and the effect would fire a second
	// time. Deep-copied, because the live pipeline writes the inner
	// sets in place.
	out.outsideEntering = g.outsideEntering
	out.attractionEntering = g.attractionEntering
	if len(g.enteringTokens) > 0 {
		// #762: a token whose entry paused on a replacement prompt is
		// here and nowhere else. An undo across that prompt has to
		// bring it back, exactly as it brings back the once-per-event
		// marks the same paused window is holding.
		out.enteringTokens = append([]Card(nil), g.enteringTokens...)
	}
	// #920: the item currently resolving, for the same reason — a
	// spell copying ITSELF makes the copy from a prompt's answer, and
	// an undo across that prompt has to hand the restored game the
	// same source. The POINTER is shared rather than deep-copied,
	// deliberately: the paused prompt's own resume frame holds that
	// same *StackItem (may_choice.go's contract), so a second copy
	// would be a second item the frame is not writing through. The
	// struct is replaced wholesale at each event batch and never
	// mutated in place, so nothing can diverge.
	out.resolving = g.resolving
	// #1289: an undo across a paused resolution restores it paused.
	// The depth is not copied: it is zero between actions, and a clone
	// taken inside a resolution must not inherit a function it is not
	// running.
	out.resolutionOpen = g.resolutionOpen
	// #2789: the bullets parked behind that paused prompt.
	out.pausedModeWalk = cloneModeWalk(g.pausedModeWalk)
	// #4361 S17: the entries frozen behind that paused prompt's action.
	// Copy on write, so the slice is shared.
	out.frozenEntries = g.frozenEntries
	// #4522: the moves parked behind a token creation. Copy on write, so
	// the slice is shared.
	out.movesAwaitingTokens = g.movesAwaitingTokens
	// #4012: the effect steps parked behind that paused prompt.
	out.pausedStepWalk = cloneStepWalk(g.pausedStepWalk)
	// #4163: what an earlier step handed a later one.
	out.stepRecords = cloneStepRecords(g.stepRecords)
	// #3613: the end of that resolution, parked behind the same prompt.
	out.pausedResolutionTail = cloneResolutionTail(g.pausedResolutionTail)
	if len(g.replacementsAppliedThisEvent) > 0 {
		out.replacementsAppliedThisEvent = make(map[ReplacementEventID]map[ReplacementEffectID]bool, len(g.replacementsAppliedThisEvent))
		for evID, set := range g.replacementsAppliedThisEvent {
			cp := make(map[ReplacementEffectID]bool, len(set))
			for k, v := range set {
				cp[k] = v
			}
			out.replacementsAppliedThisEvent[evID] = cp
		}
	}
	// #3482: the serials those marks and an open prompt's IDs name
	// their source objects by. Copied, since minting inserts.
	out.replacementObjectSerials = cloneReplacementObjectSerials(g.replacementObjectSerials)
	out.nextReplacementObjectSerial = g.nextReplacementObjectSerial
	out.replacementSerialsCompactAt = g.replacementSerialsCompactAt
	// #1019, #1027: the prompted runs in flight — sacrifices and
	// discards alike. Deep in the counter and the per-seat landed
	// lists, shallow in the continuation closure — clonePromptRuns
	// says why, and it is the same split cloneReplacementResume makes.
	out.promptRuns = clonePromptRuns(g.promptRuns)
	// #4253 slice 10c: the tails of draws parked behind a prompt.
	out.parkedDraws = cloneParkedDraws(g.parkedDraws)
	// S16 layer-engine version counters. Atomics can't be struct-
	// copied; mirror via Load/Store so the clone's staleness state
	// matches the original's at capture time.
	out.layerVersion.Store(g.layerVersion.Load())
	out.lastResolvedVersion.Store(g.lastResolvedVersion.Load())
	// #3862: the cards carry their zone layer stamps across (cloneCard
	// copies the pointer, which is never written after its pass), so
	// the flag that says to clear them goes with them.
	out.zoneLayersStamped = g.zoneLayersStamped
	out.libraryTopWatch = append([]libraryTopMark(nil), g.libraryTopWatch...)
	out.calendarHourWatch = g.calendarHourWatch
	return out
}

func cloneZone(z *Zone) *Zone {
	if z == nil {
		return nil
	}
	cloned := &Zone{Kind: z.Kind, Owner: z.Owner}
	if len(z.Cards) > 0 {
		// ADR 0194 option 1: copy the array once and deepen each card in
		// its slot. Card is about 1.4 KB, and cloneCard's by-value
		// round trip moved each one four more times.
		cloned.Cards = make([]Card, len(z.Cards))
		copy(cloned.Cards, z.Cards)
		for i := range cloned.Cards {
			deepenCard(&cloned.Cards[i])
		}
	}
	return cloned
}

func cloneCard(c Card) Card {
	deepenCard(&c)
	return c
}

// deepenCard gives *out its own copy of everything a value copy of a
// Card would share with the card it was copied from: every slice, map
// and pointer. out holds that value copy on entry.
func deepenCard(out *Card) {
	if len(out.Keywords) > 0 {
		out.Keywords = append([]string(nil), out.Keywords...)
	}
	if len(out.GrantedAbilities) > 0 {
		out.GrantedAbilities = append([]string(nil), out.GrantedAbilities...)
	}
	if len(out.LostKeywords) > 0 {
		out.LostKeywords = append([]string(nil), out.LostKeywords...)
	}
	out.CopyLostAbilities = copyLostAbilities(out.CopyLostAbilities)
	if len(out.PerpetualKeywords) > 0 {
		out.PerpetualKeywords = append([]string(nil), out.PerpetualKeywords...)
	}
	if len(out.Perpetual) > 0 {
		out.Perpetual = append([]PerpetualMod(nil), out.Perpetual...)
	}
	if len(out.ExileGrants) > 0 {
		out.ExileGrants = append([]GrantedAbility(nil), out.ExileGrants...)
	}
	if len(out.ManaAbilities) > 0 {
		out.ManaAbilities = append([]ManaAbilityShape(nil), out.ManaAbilities...)
	}
	if len(out.ActivatedAbilities) > 0 {
		out.ActivatedAbilities = append([]ActivatedAbilityShape(nil), out.ActivatedAbilities...)
	}
	if len(out.Colors) > 0 {
		out.Colors = append([]string(nil), out.Colors...)
	}
	// S82 OLD b814: Soldevi Sentry's shields' players.
	if len(out.RegenerationDrawers) > 0 {
		out.RegenerationDrawers = append([]uuid.UUID(nil), out.RegenerationDrawers...)
	}
	if len(out.AttractionLights) > 0 {
		out.AttractionLights = append([]int(nil), out.AttractionLights...)
	}
	// S82 seam S9-07: the deck-building choices.
	if len(out.DeckChoices) > 0 {
		out.DeckChoices = append([]string(nil), out.DeckChoices...)
	}
	// S82 seam S7-10: the printing's facts, plain values.
	out.Printed = out.Printed.Clone()
	// S82 seam S11-04: the until-end-of-turn printing change.
	out.PrintingOverride = out.PrintingOverride.Clone()
	// ADR 0208: the stickers on the object, plain values.
	if len(out.Stickers) > 0 {
		out.Stickers = append([]PlacedSticker(nil), out.Stickers...)
	}
	if out.StickerSheet != nil {
		sheet := cloneStickerSheet(*out.StickerSheet)
		out.StickerSheet = &sheet
	}
	// #6209: the per-source split of the marked damage.
	if len(out.MarkedBySource) > 0 {
		out.MarkedBySource = append([]SourceMark(nil), out.MarkedBySource...)
	}
	// #1706: a multi-blocker's further attackers.
	if len(out.AlsoBlocking) > 0 {
		out.AlsoBlocking = append([]uuid.UUID(nil), out.AlsoBlocking...)
	}
	// ADR 0034 faces. ActiveFace and Layout are scalars and ride the
	// value copy, but Faces is a slice of structs each holding its
	// own Colors slice — two levels of aliasing, both of which would
	// survive an undo. The face list itself is immutable printed data
	// today (only SetFace reads it), so this is belt-and-braces; a
	// later transform effect that rewrites a face in place would make
	// it load-bearing, and by then the aliasing bug would be silent.
	if faces := out.Faces; len(faces) > 0 {
		out.Faces = make([]Face, len(faces))
		copy(out.Faces, faces)
		for i := range out.Faces {
			if len(faces[i].Colors) > 0 {
				out.Faces[i].Colors = append([]string(nil), faces[i].Colors...)
			}
		}
	}
	// S16.5 copy effects: PrintedSelf is a POINTER, so the value copy
	// aliases it between the live game and every undo snapshot. A
	// Clone that dies after the snapshot would restore its printed
	// values through the shared pointer and the undo would find it
	// already un-cloned.
	out.PrintedSelf = copyPrintedValues(out.PrintedSelf)
	// #1593: the duration-copy baseline is a pointer for the same
	// reason, and an undo that shared it would revert a Cytoshape to
	// whatever the live game's baseline had become.
	out.DurationCopyBase = copyPrintedValues(out.DurationCopyBase)
	// #6233: the full-text baseline, for the same reason.
	out.FullTextBase = copyPrintedValues(out.FullTextBase)
	// S7-07: the card's printed values from before it specialized, for
	// the same reason.
	out.SpecializedFrom = copyPrintedValues(out.SpecializedFrom)
	// S8-25: the cast-as record holds the card's own values, for the
	// same reason; the source's chosen list is a slice.
	out.CastAs = out.CastAs.clone()
	out.CastAsChosen = append([]string(nil), out.CastAsChosen...)
	// #1270: the listed face-down body is a pointer too. Never
	// mutated through, but copied for PrintedSelf's reason — an undo
	// snapshot must not share anything with the live card.
	out.FaceDownListed = out.FaceDownListed.clone()
	// ADR 0097: the "hasn't been chosen" memory is a map of slices,
	// and a value copy would share both levels with the live card.
	out.ModesChosen = copyModesChosen(out.ModesChosen)
	// S82 #5473: each player's planar choice is a map too.
	out.PlanarChoices = copyPlanarChoices(out.PlanarChoices)
	// ADR 0101: the keyword counters' timestamps ride an undo with the
	// counters they order.
	out.CounterStampedAt = copyStringInt64Map(out.CounterStampedAt)
	if counters := out.Counters; len(counters) > 0 {
		out.Counters = make(map[string]int, len(counters))
		for k, v := range counters {
			out.Counters[k] = v
		}
	} else {
		out.Counters = nil
	}
	if len(out.NextUntapSkips) > 0 {
		out.NextUntapSkips = append([]UntapSkip(nil), out.NextUntapSkips...)
	} else {
		out.NextUntapSkips = nil
	}
	// #1598: one entry per goader. A value copy would share the backing
	// array, so a goad added after the snapshot could surface in it.
	out.Goads = cloneGoads(out.Goads)
	// CR 400.7d (#653 / ADR 0073): what the spell that became this
	// permanent was cast for. Its one slice would alias the live
	// record into every undo snapshot under a value copy.
	out.Provenance = out.Provenance.Clone()
	// ADR 0137: the craft link is a slice, aliased by a value copy.
	out.CraftedWith = cloneObjectRefs(out.CraftedWith)
	out.SplitSiblings = cloneObjectRefs(out.SplitSiblings)
	// S82: the game-long damage record is a slice too.
	out.DealtDamageThisGame = cloneObjectRefs(out.DealtDamageThisGame)
	// ADR 0145: the meld print is a pointer and a melded permanent's
	// cards are a slice of whole cards, each with its own maps.
	out.Meld = out.Meld.clone()
	if from := out.MeldedFrom; len(from) > 0 {
		out.MeldedFrom = make([]Card, len(from))
		copy(out.MeldedFrom, from)
		for i := range out.MeldedFrom {
			deepenCard(&out.MeldedFrom[i])
		}
	}
	// ADR 0223: a mutated permanent's components, the same shape.
	if from := out.MergedFrom; len(from) > 0 {
		out.MergedFrom = make([]Card, len(from))
		copy(out.MergedFrom, from)
		for i := range out.MergedFrom {
			deepenCard(&out.MergedFrom[i])
		}
	}
	// S10-12 (ADR 0235): the cards underneath, the same shape.
	if from := out.Underneath; len(from) > 0 {
		out.Underneath = make([]Card, len(from))
		copy(out.Underneath, from)
		for i := range out.Underneath {
			deepenCard(&out.Underneath[i])
		}
	}
	// S13.5 knowledge set: a value copy would alias the live map, so
	// reveals after the snapshot would leak into it and undo couldn't
	// roll knowledge back.
	if known := out.KnownBy; len(known) > 0 {
		out.KnownBy = make(map[uuid.UUID]bool, len(known))
		for k, v := range known {
			out.KnownBy[k] = v
		}
	} else {
		out.KnownBy = nil
	}
}

func clonePlayer(p *Player) *Player {
	out := &Player{
		ID:                          p.ID,
		Name:                        p.Name,
		Seat:                        p.Seat,
		StartingDeckSize:            p.StartingDeckSize,
		AttemptedEmptyDraw:          p.AttemptedEmptyDraw,
		SeatedCommanders:            cloneSeatedCommanders(p.SeatedCommanders),
		StartingLife:                p.StartingLife,
		TypeEquivalences:            append([]TypeEquivalence(nil), p.TypeEquivalences...),
		DeclinedTokenTreatments:     append([]string(nil), p.DeclinedTokenTreatments...),
		Life:                        p.Life,
		Poison:                      p.Poison,
		Energy:                      p.Energy,
		TurnsBegun:                  p.TurnsBegun,
		ExtraTurnsBegun:             p.ExtraTurnsBegun,
		LifeGainedThisGame:          p.LifeGainedThisGame,
		LifeAsTurnBegan:             p.LifeAsTurnBegan,
		LifeAsTurnBeganSeq:          p.LifeAsTurnBeganSeq,
		UntappedLandsAsTurnBegan:    p.UntappedLandsAsTurnBegan,
		UntappedLandsAsTurnBeganSeq: p.UntappedLandsAsTurnBeganSeq,
		ManaCounterPoolSpent:        p.ManaCounterPoolSpent,
		ManaCounterPoolSpentSeq:     p.ManaCounterPoolSpentSeq,
		UpkeepsBegun:                p.UpkeepsBegun,
		EndStepTurn:                 p.EndStepTurn,
		LastTurnAttacks:             append([]AttackRecord(nil), p.LastTurnAttacks...),
		CombatAttacks:               append([]AttackRecord(nil), p.CombatAttacks...),
		LastCombatAttacks:           append([]AttackRecord(nil), p.LastCombatAttacks...),
		CombatModes:                 copyModesChosen(p.CombatModes),
		LastCombatModes:             copyModesChosen(p.LastCombatModes),
		LastTurnCastOrPut:           p.LastTurnCastOrPut,
		DrewLastTurn:                p.DrewLastTurn,
		LastTurnLandsEntered:        p.LastTurnLandsEntered,
		LastTurnCardsDrawn:          p.LastTurnCardsDrawn,
		CombatDamagedSinceLastTurn:  p.CombatDamagedSinceLastTurn,
		LifeLostSinceTurnOf:         copyIntMap(p.LifeLostSinceTurnOf),
		Eliminated:                  p.Eliminated,
		LossCause:                   p.LossCause,
		FinalBoard:                  cloneFinalBoard(p.FinalBoard),
		DepartedPermanents:          cloneDepartedPermanents(p.DepartedPermanents),
		Removed:                     p.Removed,
		HandKept:                    p.HandKept,
		MulliganDecided:             p.MulliganDecided,
		mulliganBottoming:           p.mulliganBottoming,
		TriggerOrder:                p.TriggerOrder,
		AutoAnswers:                 copyAutoAnswers(p.AutoAnswers),
		MulligansTaken:              p.MulligansTaken,
		DeckImported:                p.DeckImported,
		UndosRemaining:              p.UndosRemaining,
		DiscordID:                   p.DiscordID,
		DiscordAvatarHash:           p.DiscordAvatarHash,
		DisplayName:                 p.DisplayName,
		IsBot:                       p.IsBot,
		BotTier:                     p.BotTier,
		BotDeck:                     p.BotDeck,
		Agent:                       p.Agent,
		AgentClient:                 p.AgentClient,
		LostToSinceLastWin:          copyIntMap(p.LostToSinceLastWin),
		GamesWonOn:                  copyDayIntMap(p.GamesWonOn),
		CitysBlessing:               p.CitysBlessing,
		EnduringStory:               p.EnduringStory,
		TokensAreCards:              p.TokensAreCards,
		HasSideboard:                p.HasSideboard,
		Draft:                       cloneDraftRecord(p.Draft),
		CardPoolOutsideAtStart:      p.CardPoolOutsideAtStart,
		StartingDeckSet:             p.StartingDeckSet,
		OpeningHandStarts:           append([]uuid.UUID(nil), p.OpeningHandStarts...),
		BeginInGraveyardAsked:       p.BeginInGraveyardAsked,
		Dungeon:                     cloneDungeonState(p.Dungeon),
		CompletedDungeons:           append([]string(nil), p.CompletedDungeons...),
		FirstSpellCast:              p.FirstSpellCast,
		NonDeckSpellsCast:           p.NonDeckSpellsCast,
		CrankSprocket:               p.CrankSprocket,
		Archenemy:                   p.Archenemy,
		Team:                        p.Team,
	}
	out.Library = cloneZone(p.Library)
	out.Hand = cloneZone(p.Hand)
	out.Graveyard = cloneZone(p.Graveyard)
	out.Command = cloneZone(p.Command)
	out.Emblems = cloneZone(p.Emblems)
	out.Companion = cloneZone(p.Companion)
	out.Sideboard = cloneZone(p.Sideboard)
	out.AttractionDeck = cloneZone(p.AttractionDeck)
	// ADR 0208: the revealed sticker sheets and the three chosen.
	out.StickerSheetPool = cloneStickerSheets(p.StickerSheetPool)
	out.StickerSheets = cloneStickerSheets(p.StickerSheets)
	out.Junkyard = cloneZone(p.Junkyard)
	out.ContraptionDeck = cloneZone(p.ContraptionDeck)
	out.SchemeDeck = cloneZone(p.SchemeDeck)
	out.SchemesInMotionInstead = append([]int(nil), p.SchemesInMotionInstead...)
	out.Scrapheap = cloneZone(p.Scrapheap)
	// ADR 0018's eighth amendment: game state, cloned with the seat.
	out.TriggerOrderMemory = copyTriggerOrderMemory(p.TriggerOrderMemory)
	if len(p.CommanderDamage) > 0 {
		out.CommanderDamage = make(map[uuid.UUID]int, len(p.CommanderDamage))
		for k, v := range p.CommanderDamage {
			out.CommanderDamage[k] = v
		}
	} else {
		out.CommanderDamage = make(map[uuid.UUID]int)
	}
	if len(p.CommanderCasts) > 0 {
		out.CommanderCasts = make(map[uuid.UUID]int, len(p.CommanderCasts))
		for k, v := range p.CommanderCasts {
			out.CommanderCasts[k] = v
		}
	} else {
		out.CommanderCasts = make(map[uuid.UUID]int)
	}
	out.SignatureSpellOathbreakers = copyUUIDPairMap(p.SignatureSpellOathbreakers)
	if len(p.Counters) > 0 {
		out.Counters = make(map[string]int, len(p.Counters))
		for k, v := range p.Counters {
			out.Counters[k] = v
		}
	}
	out.MaxHandSize = p.MaxHandSize
	out.MaxHandSizeAt = p.MaxHandSizeAt
	out.Speed = p.Speed
	out.Coolness = p.Coolness
	out.Affiliations = p.Affiliations.Clone()
	out.MaxLife = p.MaxLife
	out.BuddyList = append([]string(nil), p.BuddyList...)
	out.Favorites = append([]string(nil), p.Favorites...)
	out.PsychicDamage = p.PsychicDamage
	out.LandDropsPerTurn = p.LandDropsPerTurn
	if len(p.LifeHistory) > 0 {
		out.LifeHistory = make([]LifeChange, len(p.LifeHistory))
		copy(out.LifeHistory, p.LifeHistory)
	}
	// S15: deep-copy ManaPool so undo restores the exact token
	// identity (Source uuid + Restrictions slice) rather than
	// aliasing the originals.
	if len(p.ManaPool) > 0 {
		out.ManaPool = make(ManaPool, len(p.ManaPool))
		for i, t := range p.ManaPool {
			// ManaToken.clone: the restrictions and (#1547) the
			// spend riders, each with its own backing array.
			out.ManaPool[i] = t.clone()
		}
	}
	// ADR 0066: granted cast and play permissions. Deep-copied for the
	// reason the mana pool is — an undo that rewinds past the
	// Snapcaster must take the flashback back, and one that rewinds to
	// a point where the permission was still owed must restore it
	// intact, with its own Cards backing array.
	out.CastPermissions = cloneCastPermissions(p.CastPermissions)
	// #1197: granted player abilities, the same reasoning one more
	// time. A PlayerStatic has no reference-typed field at all, so a
	// fresh backing array IS the whole copy — what must not be shared
	// is the array, because sweepPlayerStaticsLocked replaces the
	// slice rather than compacting it, precisely so an undo snapshot
	// taken mid-turn still holds the grants that were live then.
	out.Statics = clonePlayerStatics(p.Statics)
	return out
}

// cloneCastPermissions deep-copies a player's granted permissions.
// The slice fields are Cards, Faces, PerType and PerTypeUsed, so four
// reallocations per permission are the whole copy; everything else is
// scalar or never written through, which is exactly the property that
// lets the snapshot mirror the type rather than rebuild it.
func cloneCastPermissions(in []CastPermission) []CastPermission {
	if len(in) == 0 {
		return nil
	}
	out := make([]CastPermission, len(in))
	copy(out, in)
	for i := range out {
		if len(in[i].Cards) > 0 {
			out[i].Cards = append([]PermissionCardRef(nil), in[i].Cards...)
		}
		if len(in[i].Faces) > 0 {
			out[i].Faces = append([]int(nil), in[i].Faces...)
		}
		if len(in[i].FixedTargets) > 0 {
			out[i].FixedTargets = append([]uuid.UUID(nil), in[i].FixedTargets...)
		}
		if in[i].Condition != nil {
			cond := *in[i].Condition
			out[i].Condition = &cond
		}
		// #2167: the per-type budget and what it has spent.
		if len(in[i].PerType) > 0 {
			out[i].PerType = append([]string(nil), in[i].PerType...)
		}
		if len(in[i].PerTypeUsed) > 0 {
			out[i].PerTypeUsed = append([]string(nil), in[i].PerTypeUsed...)
		}
		if in[i].FollowUpObject != nil {
			ref := *in[i].FollowUpObject
			out[i].FollowUpObject = &ref
		}
		// #3768: what the permanent the cast produces gains.
		if len(in[i].GainsSubtypes) > 0 {
			out[i].GainsSubtypes = append([]string(nil), in[i].GainsSubtypes...)
		}
		if len(in[i].GainsKeywords) > 0 {
			out[i].GainsKeywords = append([]string(nil), in[i].GainsKeywords...)
		}
		if len(in[i].GainsAbilities) > 0 {
			out[i].GainsAbilities = append([]string(nil), in[i].GainsAbilities...)
		}
	}
	return out
}

// cloneStackItem deep-copies a StackItem. Targets / Modes / Distribution
// are reallocated; scalar fields are value-copied. Returns nil for a
// nil input so the caller doesn't have to guard.
func cloneStackItem(s *StackItem) *StackItem {
	if s == nil {
		return nil
	}
	out := &StackItem{
		ID:                   s.ID,
		Kind:                 s.Kind,
		Controller:           s.Controller,
		BaseController:       s.BaseController,
		Owner:                s.Owner,
		SourceCardID:         s.SourceCardID,
		SourceEpoch:          s.SourceEpoch,
		SourceObject:         s.SourceObject,
		SourceTurnOvers:      s.SourceTurnOvers,
		SourceUntapped:       s.SourceUntapped,
		TargetsAreObjects:    s.TargetsAreObjects,
		GrantedBy:            s.GrantedBy,
		Label:                s.Label,
		DoubledBy:            s.DoubledBy,
		DoubledByName:        s.DoubledByName,
		TargetChoosers:       copyTargetChoosers(s.TargetChoosers),
		TargetObjects:        cloneObjectRefs(s.TargetObjects),
		IllegalTargets:       copyTargetRefs(s.IllegalTargets),
		ModeChooser:          s.ModeChooser,
		XValue:               s.XValue,
		HoldPriority:         s.HoldPriority,
		SplitSecond:          s.SplitSecond,
		AltCost:              s.AltCost,
		AltCostLabel:         s.AltCostLabel,
		Foretold:             s.Foretold,
		ForetoldOnTurnsBegun: s.ForetoldOnTurnsBegun,
		OwnFlashCast:         s.OwnFlashCast,
		CastValues:           copyStringIntMap(s.CastValues),
		EntersTapped:         s.EntersTapped,
		EntryRolls:           copyInts(s.EntryRolls),
		FaceDown:             s.FaceDown,
		AltCostExiles:        s.AltCostExiles,
		CastFromZone:         s.CastFromZone,
		CastOrdinal:          s.CastOrdinal,
		IsCopy:               s.IsCopy,
		Uncopyable:           s.Uncopyable,
		Cycling:              s.Cycling,
		ExileWithCounter:     s.ExileWithCounter,
		ExileAndPlot:         s.ExileAndPlot,
		ExileAndReturn:       s.ExileAndReturn,
		ExileAndSuspend:      s.ExileAndSuspend,
		ExileLinkedTo:        clonePermissionCardRefPtr(s.ExileLinkedTo),
		Seq:                  s.Seq,
		// #3863
		ExileInsteadOfGraveyard:  s.ExileInsteadOfGraveyard,
		BottomInsteadOfGraveyard: s.BottomInsteadOfGraveyard,
		HandInsteadOfGraveyard:   s.HandInsteadOfGraveyard,
		// #789 / #761: what the announcement paid. Deep-copied
		// (clonePaidCost reallocates the token slice and each
		// token's Restrictions) because an undo snapshot that
		// aliased the live backing array would let a restore mutate
		// the game it was taken from.
		Paid: clonePaidCost(s.Paid),
		// Effect takes the live *Game at resolve time rather than
		// capturing one, so sharing the func between original and
		// snapshot is safe — an undo that restores this item
		// resolves it against the restored game.
		Effect:     s.Effect,
		Body:       s.Body,
		Params:     cloneEffectParams(s.Params),
		Ordered:    s.Ordered,
		Commutes:   s.Commutes,
		targetSpec: s.targetSpec,
		// #764: catalog data, read-never-written, so the undo clone
		// shares the pointer exactly as it shares targetSpec.
		modeSpec: s.modeSpec,
	}
	if len(s.Targets) > 0 {
		out.Targets = make([]TargetRef, len(s.Targets))
		copy(out.Targets, s.Targets)
	}
	// ADR 0202: the spliced texts and their targets, deep-copied for
	// the reason Targets is.
	out.Spliced = cloneSplicedTexts(s.Spliced)
	// ADR 0106 §4 (#1806): the spell's "can't be countered" marks.
	// Plain values, so a fresh backing array is all the isolation an
	// undo snapshot needs.
	out.CantBeCountered = copyCounterShieldMarks(s.CantBeCountered)
	out.PromisedCounters = copyPromisedCounters(s.PromisedCounters) // #1852
	out.HadConvoke = s.HadConvoke                                   // #5647
	// #1539: a held item's owed "becomes the target" event.
	out.TargetsAnnouncePending = s.TargetsAnnouncePending
	// #2494: the CR 603.5 "you may", plain values.
	out.Optional = cloneOptionalTrigger(s.Optional)
	// #1223: the triggering event, deep-copied for the same reason
	// the payload is — an undo that shared the slices inside it
	// would let the restored game mutate the live one.
	out.Trigger = cloneTriggerContext(s.Trigger)
	// A reflexive trigger's payload (#636): its own backing array for
	// the same reason Targets gets one — an undo that shared it would
	// let the restored game mutate the live one.
	if len(s.Payload) > 0 {
		out.Payload = make([]TargetRef, len(s.Payload))
		copy(out.Payload, s.Payload)
	}
	if len(s.Modes) > 0 {
		out.Modes = make([]int, len(s.Modes))
		copy(out.Modes, s.Modes)
	}
	if len(s.Distribution) > 0 {
		out.Distribution = make(map[uuid.UUID]int, len(s.Distribution))
		for k, v := range s.Distribution {
			out.Distribution[k] = v
		}
	}
	out.KeywordDivision = cloneKeywordDivision(s.KeywordDivision)
	return out
}

// clonePickTargetFrame gives an undo snapshot its own copy of a
// trigger's CR 603.3d target walk (#1529). ResolvePickTargets advances
// `step` and appends to `picked` in place, so those two — and the
// chosen modes, for symmetry — are copied; everything else on the
// frame is read-only once the walk starts and is shared like every
// other server-only continuation on a PendingChoice.
func clonePickTargetFrame(f *pickTargetFrame) *pickTargetFrame {
	if f == nil {
		return nil
	}
	out := *f
	out.picked = append([]TargetRef(nil), f.picked...)
	out.modes = append([]int(nil), f.modes...)
	out.dist = cloneDistributionLocked(f.dist)
	out.choosers = copyTargetChoosers(f.choosers)
	out.rolls = copyStringIntMap(f.rolls)
	return &out
}

// cloneCopyFrame gives an undo snapshot its own cursor and target list
// for a CR 707.10c copy walk; the steps, originals, source and item it
// only reads stay shared.
func cloneCopyFrame(f *copyFrame) *copyFrame {
	if f == nil {
		return nil
	}
	out := *f
	out.next = append([]TargetRef(nil), f.next...)
	return &out
}

// cloneReplacementResume gives an undo snapshot its own copy of the
// in-flight ReplacementEvent a paused CR 614 pipeline is sitting on.
//
// Only the EVENT is copied. The gathered `applicable` list is shared:
// a resume reads it to decide what to fire and never writes it. Its
// entries' `source` pointers point into the LIVE battlefield the gather
// walked, not into the snapshot's copy of it — harmless, because the
// resume only ever reads through them — which is the same shallow
// sharing every other server-only resume frame on a PendingChoice
// already has.
//
// The event's once-per-event marks (CR 614.5) are not on the frame:
// they live in Game.replacementsAppliedThisEvent, which cloneLocked
// deep-copies and RestoreFrom puts back, so a replayed answer skips
// exactly the effects the first answer skipped (#808).
//
// What the resume writes is the event's scalar payload — the counter
// delta, the life delta, Canceled — and the lifeTail and counterTail
// POINTERS, which a continuation clears on the event as it runs. Both
// live in the struct this copies, so the snapshot keeps the values the
// prompt was queued with. #793, #1282.
//
// The damageTail and the zoneRoute are the exceptions, and it is why
// they each get a copy of their own (#807, #853). Their continuations
// are cleared THROUGH the pointer — runDamageTailLocked and
// runRouteTailLocked nil `then` on the tail rather than the tail on the
// event, because the REST of what they carry (the CR 120.3 target
// kind, the deathtouch / lifelink / commander snapshot; the
// destination, the to-the-bottom instruction, the discard flag) is
// what applyResolvedDamageLocked and executeZoneRouteLocked are still
// reading when it runs. Sharing the struct would let the live game's
// run consume the snapshot's continuation, so undoing the answer to a
// CR 903.9 prompt and answering it again would move the card and skip
// the rest of the discard.
func cloneReplacementResume(f *replacementResumeFrame) *replacementResumeFrame {
	if f == nil {
		return nil
	}
	out := *f
	if f.ev != nil {
		ev := *f.ev
		if len(f.ev.EntersWithCounters) > 0 {
			ev.EntersWithCounters = make(map[string]int, len(f.ev.EntersWithCounters))
			for k, v := range f.ev.EntersWithCounters {
				ev.EntersWithCounters[k] = v
			}
		}
		if f.ev.damageTail != nil {
			t := *f.ev.damageTail
			ev.damageTail = &t
		}
		if f.ev.tokenTail != nil {
			// #762, the same reason as the two below: the token tail is
			// cleared THROUGH the pointer as it runs, so sharing it
			// would let the live game's run consume the snapshot's
			// continuation and an undone-then-redone answer would make
			// the tokens and skip the rest of the card.
			t := *f.ev.tokenTail
			ev.tokenTail = &t
		}
		if len(f.ev.TokenGroups) > 0 {
			// The settled creation itself — how many of which kinds —
			// is what the resume is holding. Its own slice, so a
			// doubler applied on the live game cannot reach back into
			// the snapshot's copy of the event.
			ev.TokenGroups = append([]TokenGroup(nil), f.ev.TokenGroups...)
		}
		if len(f.ev.drawPending) > 0 {
			ev.drawPending = append([]pendingDraw(nil), f.ev.drawPending...)
			for i := range ev.drawPending {
				ev.drawPending[i].applied = append([]ReplacementEffectID(nil), f.ev.drawPending[i].applied...)
				ev.drawPending[i].after = copyDrawAfterRuns(f.ev.drawPending[i].after)
			}
		}
		// S82 (draw_modified.go): the riders and the history a modified
		// draw inherits, each its own slice.
		ev.drawAfter = copyDrawAfterRuns(f.ev.drawAfter)
		if len(f.ev.drawInstead.applied) > 0 {
			ev.drawInstead.applied = append([]ReplacementEffectID(nil), f.ev.drawInstead.applied...)
		}
		if f.ev.keywordAction != nil {
			// #976, the same reason as the token tail above: the
			// keyword action's continuation is cleared THROUGH the
			// pointer when the action is abandoned, and the REST of
			// what the struct carries — the proliferate's chosen
			// lists, the prompt kind a settled scry queues — is what
			// applyResolvedKeywordActionLocked is still reading. Its
			// own copy, with its own slices, so a live run cannot
			// consume the snapshot's continuation or scribble into the
			// choice an undone answer would replay.
			t := *f.ev.keywordAction
			t.cards = append([]uuid.UUID(nil), f.ev.keywordAction.cards...)
			t.players = append([]uuid.UUID(nil), f.ev.keywordAction.players...)
			// #1236: the amass token template is a Card, and a Card
			// carries slices (Colors, Keywords) the minting path
			// appends to. cloneCard for the same reason the two
			// slices above get their own backing arrays.
			t.armyToken = cloneCard(f.ev.keywordAction.armyToken)
			ev.keywordAction = &t
		}
		if f.ev.mill != nil {
			// #569, the same reason as the two above: the mill's
			// continuation is cleared THROUGH the pointer as it runs,
			// and the REST of what the tail carries — the destination —
			// is what applyResolvedMillLocked is still reading. Its own
			// copy, so a live run cannot consume the snapshot's
			// continuation and an undone-then-redone answer mills the
			// same cards and reports the same list.
			t := *f.ev.mill
			ev.mill = &t
		}
		ev.zoneRoute = cloneZoneRoute(f.ev.zoneRoute)
		if f.ev.counterInstead != nil {
			// #4056: a replaced counter's answer, copied so an undone
			// answer to the ordering prompt cannot see a later change.
			t := *f.ev.counterInstead
			ev.counterInstead = &t
		}
		if len(f.ev.lifeAfterMove) > 0 {
			// ADR 0178: the life instructions a replacement declared on
			// this move. Its own backing array, so an instruction the
			// live game declares later cannot reach the snapshot's event.
			ev.lifeAfterMove = append([]lifeInstruction(nil), f.ev.lifeAfterMove...)
		}
		if len(f.ev.extraTurnsAfterMove) > 0 {
			// ADR 0188: the extra turns a replacement declared on this
			// move, copied for the reason the life instructions are.
			ev.extraTurnsAfterMove = append([]extraTurnInstruction(nil), f.ev.extraTurnsAfterMove...)
		}
		if len(f.ev.handLocksAfterMove) > 0 {
			// S82: the hand locks a replacement declared on this move,
			// copied for the same reason.
			ev.handLocksAfterMove = append([]handLockInstruction(nil), f.ev.handLocksAfterMove...)
		}
		if len(f.ev.reflexiveAfterMove) > 0 {
			// #4517: the reflexive triggers a replacement declared on
			// this move, copied for the same reason.
			ev.reflexiveAfterMove = append([]reflexiveMoveInstruction(nil), f.ev.reflexiveAfterMove...)
		}
		if len(f.ev.sacrificeAfterEntry) > 0 {
			// Land Equilibrium: the sacrifices a replacement declared on
			// this entry, copied for the same reason.
			ev.sacrificeAfterEntry = append([]entrySacrificeInstruction(nil), f.ev.sacrificeAfterEntry...)
		}
		if len(f.ev.tokensAfterMove) > 0 {
			// #4522: the token creations a replacement declared on this
			// move, copied for the same reason.
			ev.tokensAfterMove = cloneTokenMoveInstructions(f.ev.tokensAfterMove)
		}
		// #478: and the ENTRY tail, for exactly the reason the route
		// gets a copy. runEntryTailLocked nils `then` on the tail rather
		// than the tail on the event, because the rest of what it
		// carries (the CR 400.7 new-object flag) is what
		// executeEntryToBattlefieldLocked is still reading when it runs.
		// Sharing the struct would let the live game's run consume the
		// snapshot's continuation, so undoing the answer to a fetched
		// permanent's entry prompt and answering it again would push the
		// card and skip the library shuffle.
		if f.ev.entryTail != nil {
			tail := *f.ev.entryTail
			// #1322: and the simultaneous entry the tail may be one
			// card of. The batch's cursor moves and its settled events
			// accumulate as the resume walks it, so a shared batch
			// would let the live game's answer walk the snapshot's
			// batch on, and an undone-then-redone answer would skip
			// the rest of the entry.
			tail.batch = cloneEntryBatch(f.ev.entryTail.batch)
			tail.keyed = copyKeyedTail(f.ev.entryTail.keyed)
			ev.entryTail = &tail
		}
		out.ev = &ev
	}
	return &out
}

// cloneZoneRoute gives an undo snapshot its own copy of a paused
// route: its continuation is cleared through the pointer as it runs,
// and the simultaneous entry and exit it carries are consumed on the
// live game.
func cloneZoneRoute(src *zoneRoute) *zoneRoute {
	if src == nil {
		return nil
	}
	r := *src
	if r.simultaneousEntry != nil {
		entry := *r.simultaneousEntry
		r.simultaneousEntry = &entry
	}
	if len(src.simultaneousExit) > 0 {
		r.simultaneousExit = append([]Card(nil), src.simultaneousExit...)
	}
	return &r
}

func cloneVote(v *Vote) *Vote {
	out := &Vote{
		ID:        v.ID,
		Topic:     v.Topic,
		Initiator: v.Initiator,
	}
	if len(v.Options) > 0 {
		out.Options = make([]string, len(v.Options))
		copy(out.Options, v.Options)
	}
	if len(v.Ballots) > 0 {
		out.Ballots = make(map[uuid.UUID]int, len(v.Ballots))
		for k, val := range v.Ballots {
			out.Ballots[k] = val
		}
	} else {
		out.Ballots = make(map[uuid.UUID]int)
	}
	return out
}

// RestoreForUndo is RestoreFrom for an undo: every seat keeps the undos
// it has left now (#8911). The clone holds the count from before the
// undone action, and so from before any undo taken since, so restoring it
// handed each undo back and a limit above 1 never ran out.
//
// Only an undo wants this. A rolled-back bundle and a contained panic go
// back to a state that never moved on, and a restart or the next game of
// a match starts a fresh count: those are RestoreFrom.
//
// Caller MUST hold g.mu (write).
func (g *Game) RestoreForUndo(src *Game) {
	left := make(map[uuid.UUID]int, len(g.Seats))
	for _, p := range g.Seats {
		if p != nil {
			left[p.ID] = p.UndosRemaining
		}
	}
	g.RestoreFrom(src)
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		if n, ok := left[p.ID]; ok {
			p.UndosRemaining = n
		}
	}
}

// RestoreFrom replaces this game's state with src while keeping the
// receiver's mutex untouched. Used by the room's undo stack: src is
// always a previously-captured Clone() that no other goroutine
// references, so a straight field copy is safe and the caller does
// not need to lock src.
//
// The receiver's mu is intentionally NOT touched — it stays bound to
// this *Game so existing hub / handler references continue to lock
// the same mutex they did before the restore.
//
// Caller MUST hold g.mu (write).
func (g *Game) RestoreFrom(src *Game) {
	g.ID = src.ID
	g.CreatedAt = src.CreatedAt
	g.State = src.State
	// #1530, #1968: a seat's trigger-ordering preference is a setting, not a
	// play. It is set without an undo entry, so the snapshot predates
	// it; carry the live value across the restore (by player ID) so an
	// undo of some earlier action cannot flip it back.
	// ADR 0127 §8: so are its standing answers, by the same rule.
	live := make(map[uuid.UUID]TriggerOrderMode, len(g.Seats))
	liveAnswers := make(map[uuid.UUID]map[string]AutoAnswer, len(g.Seats))
	for _, p := range g.Seats {
		if p != nil {
			live[p.ID] = p.TriggerOrder
			liveAnswers[p.ID] = p.AutoAnswers
		}
	}
	g.Seats = src.Seats
	for _, p := range g.Seats {
		if p != nil {
			p.TriggerOrder = live[p.ID]
			p.AutoAnswers = copyAutoAnswers(liveAnswers[p.ID])
		}
	}
	g.Battlefield = src.Battlefield
	g.Stack = src.Stack
	g.Exile = src.Exile
	g.PhasedOut = src.PhasedOut
	g.Turn = src.Turn
	g.MulligansOpen = src.MulligansOpen
	g.OpeningRoll = src.OpeningRoll
	g.PendingDealSeat = src.PendingDealSeat
	g.Planechase = src.Planechase
	g.PlanarDeck = src.PlanarDeck
	g.PlanarFaceUp = src.PlanarFaceUp
	g.Monarch = src.Monarch
	g.HeadChef = src.HeadChef
	g.Initiative = src.Initiative
	g.DayNight = src.DayNight
	// Settings are NOT restored (ADR 0075 §2.3): the live value is
	// carried forward, so an undo cannot roll back a settings change —
	// least of all the undo limit it is spending against (the count of
	// undos left is RestoreForUndo's). A snapshot
	// restore is a different path (restoreGame) and does restore them.
	g.StartingSeat = src.StartingSeat
	g.SplitSecondActive = src.SplitSecondActive
	g.TurnOrderReversed = src.TurnOrderReversed
	g.NeighboursOutWinSource = src.NeighboursOutWinSource
	g.Outcome = src.Outcome
	g.ActiveSeatLeftPending = src.ActiveSeatLeftPending
	g.TurnChangePending = src.TurnChangePending
	g.TurnEndPending = src.TurnEndPending
	// S7-27: the timers come back with the undo; the table clock does
	// not, because an undo does not give real time back (wall_clock.go).
	g.WallTimers = cloneWallTimers(src.WallTimers)
	g.RestartPending = src.RestartPending
	g.RestartTail = src.RestartTail
	g.Match = src.Match
	g.passTurn = clonePassTurnOrder(src.passTurn)
	g.StackMeta = src.StackMeta
	g.PendingTriggers = src.PendingTriggers
	g.DelayedTriggers = src.DelayedTriggers
	g.ExtraTurns = src.ExtraTurns
	g.Teams = src.Teams
	g.InfluenceSeats = src.InfluenceSeats
	g.NextExtraRef = src.NextExtraRef
	g.TurnPlan = src.TurnPlan
	g.NextPhaseID = src.NextPhaseID
	g.PhaseEffects = src.PhaseEffects
	g.planAt = src.planAt
	g.LoyaltyActivatedThisTurn = src.LoyaltyActivatedThisTurn
	g.LoyaltyActivatedTwiceThisTurn = src.LoyaltyActivatedTwiceThisTurn
	g.LoyaltyExtraActivationsThisTurn = src.LoyaltyExtraActivationsThisTurn
	g.LoyaltyExtraActivationsUsedThisTurn = src.LoyaltyExtraActivationsUsedThisTurn
	g.LoyaltyTwiceThisTurn = src.LoyaltyTwiceThisTurn
	g.TapForeignLandsThisTurn = src.TapForeignLandsThisTurn
	g.LoyaltyPermanentTwiceThisTurn = src.LoyaltyPermanentTwiceThisTurn
	g.LoyaltyPermanentExtraThisTurn = src.LoyaltyPermanentExtraThisTurn
	g.LoyaltyPermanentExtraUsedThisTurn = src.LoyaltyPermanentExtraUsedThisTurn
	g.SpellsCastThisTurn = src.SpellsCastThisTurn
	g.ForetoldThisTurn = src.ForetoldThisTurn
	g.DilemmasFacedThisTurn = src.DilemmasFacedThisTurn
	g.PilesOrGuessesThisTurn = src.PilesOrGuessesThisTurn
	g.LandsPlayedThisTurn = src.LandsPlayedThisTurn
	g.ExtraLandDropsThisTurn = src.ExtraLandDropsThisTurn
	g.DrawnThisTurn = src.DrawnThisTurn
	g.DrawnThisStep = src.DrawnThisStep
	g.TurnTally = src.TurnTally
	// #1181: the activation record rewinds with the rest of the
	// per-turn state. An undo that kept an exhaust spent would take
	// the ability away for the whole game on the strength of an
	// activation that no longer happened.
	g.Activations = src.Activations
	// #5245: and so does the "triggers only once" record, for the same
	// reason: an undo past the trigger must give the ability back.
	g.OnlyOnceTriggered = src.OnlyOnceTriggered
	// S8-32: and the game-long ability counts, for the same reason.
	g.AbilityCountsEver = src.AbilityCountsEver
	// #628's loop breaker, missed by this list when it landed: the
	// clone carries the notice (cloneLocked, above) and the persisted
	// snapshot carries it, but the undo path did not put it back, so
	// an undo across the moment the breaker fired left the live notice
	// exactly as it was — stale in one direction or absent in the
	// other. #804 makes that visible rather than merely wrong: the
	// CR 732 prompt rewinds with PendingChoices, and a prompt without
	// the notice it is asking about is a question about nothing.
	g.LoopNotice = src.LoopNotice
	g.LoopThreshold = src.LoopThreshold
	g.LoopRecording = cloneLoopRecording(src.LoopRecording)
	g.LoopCycle = cloneLoopCycle(src.LoopCycle)
	g.DiscardPending = src.DiscardPending
	g.Promises = src.Promises
	g.Vote = src.Vote
	g.PlayerControls = src.PlayerControls
	g.DeclarationControls = src.DeclarationControls
	g.AttackHandoff = src.AttackHandoff
	// The event log is TRUNCATED to the snapshot's length, not
	// copied back into place: src.Events is the same backing array
	// this game has been appending to, capped at the length it had
	// when the snapshot was taken (#629, see cloneLocked). Assigning
	// it drops exactly the events the undone action emitted, and
	// eventSeq rewinds with it so the next event carries the Seq the
	// undone one did. TurnTally.FirstEvent is an index into this log
	// and comes from the same snapshot, so it cannot point past the
	// restored end.
	g.Events = src.Events
	g.eventSeq = src.eventSeq
	// #1401: the log is now a different HISTORY, not a longer one —
	// the next emit regrows it under the Seq values the undone events
	// carried. Anything that folded the old log (the public log's
	// projection cache) must see that, and a length or Seq check
	// cannot. See projection_cache.go.
	g.eventLogGen++
	// #829: batch identity rewinds with the log it is stamped into,
	// and the once-per-batch marks rewind with the counter — see
	// cloneLocked.
	g.eventBatch = src.eventBatch
	g.oncePerBatchFired = src.oncePerBatchFired
	g.batchLifeLost = cloneBatchLifeLossTotals(src.batchLifeLost)
	g.stagedBatchTriggers = src.stagedBatchTriggers
	g.preventionFollowUps = src.preventionFollowUps
	g.followUpParks = src.followUpParks
	g.damageInstanceSeq = src.damageInstanceSeq
	g.openDamageInstance = src.openDamageInstance
	g.combatDamageInstance = src.combatDamageInstance
	g.combatDamageInstanceBatch = src.combatDamageInstanceBatch
	g.damageInstanceLives = src.damageInstanceLives
	g.shieldDivisions = src.shieldDivisions
	g.redirectOrders = src.redirectOrders
	g.damageStage = cloneDamageStage(src.damageStage)
	// #830 / #859: see cloneLocked — the announcements rewind with
	// the declarations they describe.
	g.announcedBlocks = src.announcedBlocks
	g.blockedAttackers = src.blockedAttackers
	g.announcedAttacks = src.announcedAttacks
	g.attackDefenders = src.attackDefenders
	g.attackBands = src.attackBands
	g.blocksDeclared = src.blocksDeclared
	g.blocksHeld = src.blocksHeld
	g.blockDeclarationClosed = src.blockDeclarationClosed
	g.attacksDeclared = src.attacksDeclared
	g.combatHadAttackers = src.combatHadAttackers
	g.firstStrikeStepParticipants = src.firstStrikeStepParticipants
	g.lastStrikeStepParticipants = src.lastStrikeStepParticipants
	g.hadToAttack = src.hadToAttack
	g.heldCombatDamage = src.heldCombatDamage
	g.Listeners = src.Listeners
	g.PendingChoices = src.PendingChoices
	g.BuiltinReplacements = src.BuiltinReplacements
	g.ScopedEffects = src.ScopedEffects
	g.scopedEffectSeq = src.scopedEffectSeq
	g.entryOrdinalSeq = src.entryOrdinalSeq
	g.entryOrdinalShared = src.entryOrdinalShared
	g.lastKnownBattlefield = src.lastKnownBattlefield
	g.lastKnownTriggerIdentity = src.lastKnownTriggerIdentity
	g.lastKnownCounters = src.lastKnownCounters
	// Copied, not shared: rememberLeavingSpellLocked inserts into the
	// live map, and an undo snapshot may be restored more than once.
	g.lastKnownStack = cloneLastKnownStack(src.lastKnownStack)
	g.lastKnownAbilities = cloneLastKnownAbilities(src.lastKnownAbilities)
	g.lastKnownPermanents = cloneLastKnownPermanents(src.lastKnownPermanents)
	// #808: the paused events' once-per-event marks rewind with the
	// prompts that own them — see cloneLocked.
	g.replacementsAppliedThisEvent = src.replacementsAppliedThisEvent
	// #3482: the object serials those marks name, copied rather than
	// shared because minting inserts and src may be restored again.
	g.replacementObjectSerials = cloneReplacementObjectSerials(src.replacementObjectSerials)
	g.nextReplacementObjectSerial = src.nextReplacementObjectSerial
	g.replacementSerialsCompactAt = src.replacementSerialsCompactAt
	// #1019, #1027: a half-answered prompted run rewinds with the
	// prompts still owing it — see cloneLocked.
	g.promptRuns = src.promptRuns
	g.parkedDraws = src.parkedDraws
	g.enteringTokens = src.enteringTokens
	g.outsideEntering = src.outsideEntering
	g.attractionEntering = src.attractionEntering
	// #920: the resolving item rewinds with the prompt that is reading
	// it — see cloneLocked.
	g.resolving = src.resolving
	g.resolutionOpen = src.resolutionOpen
	g.pausedModeWalk = src.pausedModeWalk
	g.frozenEntries = src.frozenEntries
	g.movesAwaitingTokens = src.movesAwaitingTokens
	g.pausedStepWalk = src.pausedStepWalk
	g.stepRecords = src.stepRecords
	g.pausedResolutionTail = src.pausedResolutionTail
	// The randomness rewinds with everything else: the key, the
	// per-stream draw counters and the turn they belong to (ADR 0054
	// Decision 4). Adopted like the other fields — src is consumed.
	g.rngKey = src.rngKey
	g.rngCounters = src.rngCounters
	g.rngTurn = src.rngTurn
	g.sourceOrdinals = src.sourceOrdinals
	g.sourceOrdinalNext = src.sourceOrdinalNext
	// S16 layer-engine counters: adopt the snapshot's values via
	// Store/Load (atomics can't be field-copied), then bump
	// layerVersion past lastResolvedVersion so the next snapshot
	// path runs a full recompute against the restored battlefield —
	// the restored cards' `effective` caches were computed for the
	// snapshot-time state and must not be served as-is.
	g.lastResolvedVersion.Store(src.lastResolvedVersion.Load())
	g.layerVersion.Store(src.layerVersion.Load() + 1)
	// #3862: the adopted cards may carry zone layer stamps; the forced
	// recompute re-derives or clears them.
	g.zoneLayersStamped = true
	// ADR 0121 §5: a table roll is not part of the game, so an undo
	// takes none back. tableRollNext is NOT restored (carried forward,
	// like Settings): a roll after the undo is a fresh one, not a replay
	// of one the table watched. And the rolls whose lines the
	// truncation above just cut off the log are emitted again, last of
	// all, after the restored history.
	g.reemitTableRollsLocked()
}

func cloneSourceOrdinals(in map[uuid.UUID]uint64) map[uuid.UUID]uint64 {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]uint64, len(in))
	for id, ordinal := range in {
		out[id] = ordinal
	}
	return out
}

// cloneGameOutcome copies a game's outcome into its own pointer. Nil
// stays nil (an active game, or one ended by End()).
func cloneGameOutcome(in *GameOutcome) *GameOutcome {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

// clonePermissionCardRefPtr copies an optional object link, so a cloned stack
// item shares no pointer with its source.
func clonePermissionCardRefPtr(p *PermissionCardRef) *PermissionCardRef {
	if p == nil {
		return nil
	}
	c := *p
	return &c
}
