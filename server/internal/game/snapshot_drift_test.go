package game

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// snapshot_drift_test.go is the reason this feature will still be
// correct in six months.
//
// clone.go and snapshot.go are both hand-written deep copies of the
// same domain types. Hand-written copies rot: someone adds a field to
// game.Game or game.Card, the compiler says nothing (a struct literal
// with named fields compiles fine when a field is missing), and the
// new field silently fails to survive an undo or a deploy. That class
// of bug is invisible until a player loses a counter.
//
// So every field on every type the snapshot touches must be
// CLASSIFIED here. Add a field to the domain and this test fails
// until you say what happens to it — carried, rebuilt, or dropped
// with a reason. It is a five-second edit when you know the answer
// and a useful interruption when you do not.
//
// It is deliberately a test and not a linter: it runs on every CI
// build, it names the exact field, and it tells you which file to
// edit.
//
// WHAT THIS FILE DOES NOT DO, and #1005 is the report that it was read
// as doing: it walks field NAMES and never reads a value. A row saying
// `carried` is a promise, and `dropped` is the only disposition this
// file holds to anything — TestDroppedFieldsAreAllCensused makes a
// dropped field name the census counter that accounts for it.
// snapshot_carried_test.go is the other half: it writes a value into
// every `carried` field, runs the real capture → restore, and reads it
// back off the restored game. Neither test is enough alone — one knows
// which fields exist, the other knows what happens to them.

// disposition records what the snapshot does with one field.
type disposition int

const (
	// carried: the snapshot serialises it and restore puts it back.
	carried disposition = iota
	// rebuilt: not serialised, because the restoring BINARY
	// reconstructs it (catalog lookups, process-lifetime singletons,
	// derived caches).
	rebuilt
	// dropped: not serialised and not reconstructable. Every entry
	// here must be counted by ContinuationCensus or be genuinely
	// irrelevant to game state; the reason string says which.
	dropped
)

type fieldPlan map[string]struct {
	how    disposition
	reason string
}

func plan(entries ...any) fieldPlan {
	out := fieldPlan{}
	for i := 0; i < len(entries); i += 3 {
		name := entries[i].(string)
		out[name] = struct {
			how    disposition
			reason string
		}{entries[i+1].(disposition), entries[i+2].(string)}
	}
	return out
}

// gameFields classifies every field on game.Game.
var gameFields = plan(
	"ID", carried, "",
	"CreatedAt", carried, "",
	"State", carried, "",
	// ADR 0057 Decision 5: the result of an ended game. Carried so a
	// fixture or a forensic restore of an ended game still names its
	// winner.
	"Outcome", carried, "",
	// ADR 0057 Decision 3: the active player's deferred departure,
	// waiting on the next SBA loss pass. Carried: a restore between
	// the effect loss and that pass must still move the turn on.
	"ActiveSeatLeftPending", carried, "",
	// ADR 0188 Decision 12: a turn change waiting on its turn_skip_order
	// question. Carried: a restore point taken mid-question restores
	// mid-question.
	"TurnChangePending", carried, "",
	// #2165, CR 724.1: an effect ended the turn and the rest of the
	// process (724.1c onwards) has not run. Carried: a restore between
	// the effect and its boundary must still skip to the cleanup step.
	"TurnEndPending", carried, "",
	// S7-27 (wall_clock.go): the real-time timers are carried, each as its
	// running time so far; the table clock is not, because a restore starts
	// a fresh one and rebases the timers on it.
	"WallTimers", carried, "",
	"wallClock", rebuilt, "NewGame starts a fresh table clock; restoreWallTimers rebases each carried timer on it, so only running time is carried",
	// #3856, CR 727: a restart waiting on its resolution's boundary, and
	// the new game's "then" waiting on its mulligans. Carried: a restore
	// point taken in either gap must still finish the restart.
	"RestartPending", carried, "",
	"RestartTail", carried, "",
	// ADR 0222 §3: the table's match (the score, each seat's pool and
	// the sideboarding window), in the snapshot's `match` object.
	// Carried: a restore in the middle of a match, or of sideboarding,
	// goes on from there.
	"Match", carried, "",
	"Seats", carried, "",
	"Battlefield", carried, "",
	"Stack", carried, "",
	"Exile", carried, "",
	"PhasedOut", carried, "",
	"Turn", carried, "",
	"MulligansOpen", carried, "",
	// ADR 0121 §1: the open opening roll. Plain data; a restored game
	// mid-roll continues where it stopped.
	"OpeningRoll", carried, "",
	// ADR 0227: a deal waiting for a hidden agenda's name. Plain data; a
	// restored game mid-agenda deals once the name is chosen.
	"PendingDealSeat", carried, "",
	// ADR 0216 §3: the Planechase option's planar controller and die
	// count, and the two planar containers, in the snapshot's
	// `planechase` object.
	"Planechase", carried, "",
	"PlanarDeck", carried, "",
	"PlanarFaceUp", carried, "",
	"Monarch", carried, "",
	"HeadChef", carried, "",
	"Initiative", carried, "",
	// ADR 0132: the day/night designation and the previous turn's spell
	// count. Plain data.
	"DayNight", carried, "",
	"Settings", carried, "",
	"StartingSeat", carried, "",
	"TurnOrderReversed", carried, "",
	// S8-16: Team-Up!'s rule, plain data.
	"NeighboursOutWinSource", carried, "",
	"StackMeta", carried, "",
	"PendingTriggers", carried, "",
	"DelayedTriggers", carried, "",
	// ADR 0059 Decision 10: the CR 500.7 extra-turn queue and its ref
	// counter. Plain data.
	"ExtraTurns", carried, "",
	"NextExtraRef", carried, "",
	// ADR 0248 §3: each team's shared totals as of the last sync. Plain
	// data.
	"Teams", carried, "",
	// ADR 0250 §3: who was in the game as the turn began (CR 801.2c).
	// Plain data.
	"InfluenceSeats", carried, "",
	// ADR 0059 Decisions 3 and 10: the rest of the turn and its phase-id
	// counter. Plain data. planAt is derived: it names the cursor the
	// plan describes, and restore stamps it from the restored cursor.
	"TurnPlan", carried, "",
	"NextPhaseID", carried, "",
	// ADR 0188 Decision 13 (#5277): rules effects waiting for one combat
	// phase of this turn. Plain data.
	"PhaseEffects", carried, "",
	"planAt", rebuilt, "derived from the restored cursor: a restored plan describes the cursor it was captured with",
	"SplitSecondActive", carried, "",
	"LoyaltyActivatedThisTurn", carried, "",
	"LoyaltyActivatedTwiceThisTurn", carried, "",
	"LoyaltyExtraActivationsThisTurn", carried, "",
	"LoyaltyExtraActivationsUsedThisTurn", carried, "",
	"LoyaltyTwiceThisTurn", carried, "",
	"TapForeignLandsThisTurn", carried, "",
	"LoyaltyPermanentTwiceThisTurn", carried, "",
	"LoyaltyPermanentExtraThisTurn", carried, "",
	"LoyaltyPermanentExtraUsedThisTurn", carried, "",
	"SpellsCastThisTurn", carried, "",
	"ForetoldThisTurn", carried, "",
	"DilemmasFacedThisTurn", carried, "", // #4973
	"PilesOrGuessesThisTurn", carried, "", // #6175
	"LandsPlayedThisTurn", carried, "",
	"ExtraLandDropsThisTurn", carried, "",
	// Per-turn draw log (Sylvan Library's "cards in your hand drawn
	// this turn"). Carried for the same reason the other per-turn
	// tallies are: a restore mid-turn that forgot it would offer the
	// wrong candidate set, and the cards it names are still in hand.
	"DrawnThisTurn", carried, "",
	"DrawnThisStep", carried, "",
	"TurnTally", carried, "",
	// #1181: what has been ACTIVATED, per (object, printed ability),
	// in both scopes. Carried for a stronger reason than the per-turn
	// tallies: the game-lifetime half never refreshes, so a restore
	// that dropped it would give every exhaust ability on the board a
	// second use.
	"Activations", carried, "",
	// #5245: "This ability triggers only once", per object. Carried
	// for Activations' reason: it never refreshes, so a restore that
	// dropped it would let the ability trigger a second time.
	"OnlyOnceTriggered", carried, "",
	"AbilityCountsEver", carried, "",
	// #628 CR 732 loop breaker. Carried for the same reason the
	// per-turn tallies are: a restore mid-loop that forgot the notice
	// would come back with automatic passing live again, and the
	// threshold is configuration a restore must not silently
	// re-default.
	"LoopNotice", carried, "",
	"LoopThreshold", carried, "",
	// ADR 0193: a restore mid-recording or mid-proposal resumes it.
	"LoopRecording", carried, "",
	"LoopCycle", carried, "",
	"noLoopCycle", dropped, "test-only: a knob that turns the cycle detector off so a test can exercise ADR 0055's breaker alone; never set in production (ADR 0253)",
	"loopReplaying", dropped, "not game state between commits: set and cleared inside one hold of the room lock by ws.Room's loop replay (ADR 0193 §5)",
	"DiscardPending", carried, "",
	"Promises", carried, "",
	"Vote", carried, "",
	"PlayerControls", carried, "",
	"DeclarationControls", carried, "",
	"AttackHandoff", carried, "",
	"PendingChoices", carried, "",
	// The persisted snapshot copies the log; the undo CLONE shares
	// its backing array and records the length, and RestoreFrom
	// truncates to it (#629). Both restore the same log, which is
	// what "carried" means here.
	"Events", carried, "shared with the live log by Clone, copied by the persisted snapshot",
	"eventSeq", carried, "",
	// #1401: the public log's projection cache and the generation it
	// validates against. A restored game is a NEW *Game — zero
	// generation, empty slot — and its first view refolds the carried
	// Events from scratch, so there is nothing to serialise.
	"passTurn", dropped, "restores empty: the active player's standing end_turn (#2881, pass_turn.go); after a restore they hold priority as if they had not pressed it, and press it again. Nothing is passed that they did not pass",
	"harvestDepth", rebuilt, "a pass-local counter: zero between trigger-harvest passes, which is the only time a snapshot is taken; a restored game starts at zero",
	"teamStepEcho", rebuilt, "nil outside the synchronous emission of one step's per-player events under shared team turns (team_step_events.go, CR 805.4d); no snapshot can be taken inside it",
	"leavingTogether", rebuilt, "nil outside one synchronous departure (leave_game.go); no snapshot can be taken inside it",
	"mixedEntry", rebuilt, "zero outside the synchronous announcement of a simultaneous sacrifice and entry; no snapshot can be taken inside that announcement",
	"arriving", rebuilt, "nil outside the synchronous AsEntersOthers clauses of one entry (#3862, as_enters_others.go); no snapshot can be taken inside them",
	"zoneLayersStamped", rebuilt, "says the zone layer step has stamps to clear (#3862); a restored game has no stamps, and a restore in place sets it",
	"eventLogGen", rebuilt, "names this *Game's log history; a restored game is a new receiver and starts a new one",
	"logProjection", rebuilt, "derived cache of the public log; the first view of a restored game refolds Events",
	// #1479: the card-location hint table. Every answer it gives is
	// checked against the live zones, so a restored game's first lookup
	// simply builds a new one.
	"cardIndex", rebuilt, "derived hint table over the zones; the first lookup of a restored game builds it",
	// #829 event batches. Carried for the same reason the per-turn
	// tallies are, and carried TOGETHER: the counter names the batch
	// the marks are recorded against, so a restore that kept one and
	// not the other would either double-fire a "whenever one or more"
	// trigger or swallow it.
	"eventBatch", carried, "",
	"oncePerBatchFired", carried, "",
	// #2183 life_batch.go. Not empty while the priority boundary is held by
	// a prompt; carried since #9634 (life_batch_snapshot.go).
	"batchLifeLost", carried, "",
	"stagedBatchTriggers", carried, "",
	// ADR 0107 §6: owed CR 615.5 follow-ups, plain data.
	"preventionFollowUps", carried, "",
	// ADR 0108 PR 0: the damage instance (damage_instance.go).
	"damageInstanceSeq", rebuilt, "the last DamageInstance handed out; restore sets it to the largest instance a carried record names (Mod.SpentInstance, PreventionFollowUp.Instance)",
	"openDamageInstance", dropped, "not game state: the running DamageInstanceForEffect scope, set and defer-cleared inside one mutation, so it is zero between actions",
	"combatDamageInstance", rebuilt, "a transient stamp (ADR 0108 owner decision 4): the next combat damage event of a restored game takes a new instance; a step restored half dealt gives its rest a new one, and only a source whose damage straddles the restore could tell",
	"combatDamageInstanceBatch", rebuilt, "the event batch combatDamageInstance belongs to; retaken with it",
	// ADR 0108 §10: the life totals each damage instance began with.
	// #4389: written, since a keyed damage frame, a follow-up park or a
	// held division carries its instance through a restore.
	"damageInstanceLives", carried, "",
	// ADR 0108 §7: the divide_shield machinery (divide_shield.go).
	// #4361 S16: written, so a CR 616 prompt over divided or redirected
	// damage, and the next shield's divide_shield prompt, are restore points.
	"shieldDivisions", carried, "",
	"redirectOrders", carried, "",
	"damageStage", dropped, "not game state: an instance's events collected for a division, opened and closed inside one mutation, so it is nil between actions",
	// #1289: a resolution paused on one of its own prompts holds the
	// CR 704.3 boundary. Carried with each choice's midResolution.
	"resolutionOpen", carried, "",
	"pausedModeWalk", carried, "",
	// #4361 S17: an entry frozen behind its discard or sacrifice, as
	// FrozenEntries; one that is not data is counted instead.
	"frozenEntries", carried, "",
	// #4522: a move parked behind its token creation, as
	// MovesAwaitingTokens; one that is not data is counted instead.
	"movesAwaitingTokens", carried, "",
	// #4012: an effect's later steps, parked behind the same prompt.
	"pausedStepWalk", carried, "",
	// #4163: what an earlier step handed a later one.
	"stepRecords", carried, "",
	"stepSites", dropped, "not game state: which step sequences may park, set and cleared around the one call that runs each (#4019, step_walk.go), so it is zero between actions",
	// #3613: the end of that resolution, parked behind the same prompt.
	"pausedResolutionTail", carried, "",
	"resolutionDepth", dropped, "not game state: it counts resolution functions on the Go stack, so it is zero between actions (#1289)",
	"carriedCause", dropped, "not game state: the cause a keyed pay-unless branch runs under, set for that one locked call and nil between actions (#4279)",
	"putByEntering", dropped, "not game state: it counts PutByEnteringPlayerForEffect scopes on the Go stack, so it is zero between actions (#1997)",
	// ADR 0127 §2: the ordinals behind the keys of the prompts one
	// resolution or one answered prompt's branch queues.
	"promptKeys", dropped, "not game state: read only inside one resolution function or one answered prompt's branch, and reset where each begins (ADR 0127 §2)",
	// #830 block-declaration lock-in, and #715's blocked state.
	// Carried for the same reason and in the same pair-wise way: the
	// map of announced pairings names what the blocked marks were
	// recorded for, so a restore that kept one and not the other
	// would either re-announce an attacker that is already blocked or
	// swallow a real block. blockedAttackers is carried for one more
	// reason — a restore that dropped it would hand a blocked
	// attacker's combat damage to the defending player (CR 509.1h).
	"announcedBlocks", carried, "",
	"blockedAttackers", carried, "GameSnapshot.BlockedAttackers",
	// #859 attack-declaration lock-in. Carried for the reason the two
	// above are: a restore that dropped it would announce an attacker
	// that has already attacked, and one that invented it would
	// swallow a declaration the battlefield is still carrying.
	"announcedAttacks", carried, "",
	// #1364: the last-known defending player of each attack. Carried
	// with announcedAttacks: a restore that dropped it would leave an
	// attacker whose planeswalker has left unblockable (CR 506.4c).
	"attackDefenders", carried, "",
	// ADR 0224: the bands the attacks were declared in. Carried with
	// attackDefenders: a restore that dropped it would split a band, so
	// blocking one member would no longer block the rest (CR 702.22h).
	"attackBands", carried, "",
	// #1279: which defenders have completed their block declaration.
	// Carried with the block maps above: a restore that dropped it
	// would re-ask a defender who had already declared, and one that
	// invented it would read an attacker unblocked before the
	// defender chose.
	"blocksDeclared", carried, "",
	// #9085: who has declared and waits for a teammate. A restore that
	// dropped it would ask them to declare again.
	"blocksHeld", carried, "",
	// #2021: whether the declaration as a whole is over. Carried with
	// blocksDeclared: a restore that dropped it would ask a player who
	// became a defending player afterwards to declare.
	"blockDeclarationClosed", carried, "",
	// #1571: the attack declaration's CR 508.1d checkpoint. Carried
	// with blocksDeclared: a restore that dropped it would re-judge a
	// declaration whose triggers have fired, and one that invented it
	// would let a re-made declaration skip its requirements.
	"attacksDeclared", carried, "",
	// #2899 / CR 508.8: whether anything attacked this combat. Carried
	// with attacksDeclared: an undo across the declaration that
	// dropped it would skip the blockers of a combat that had them.
	"combatHadAttackers", carried, "",
	// #716 combat damage step participation. Carried for the reason
	// the three above are, and for one more: the window between the
	// two combat damage steps is a priority window, so an undo or a
	// deploy restore can land inside it. A restore that dropped the
	// record would let every first-striker deal its damage again in
	// the regular step.
	"firstStrikeStepParticipants", carried, "",
	// S8-17: the last-strike record, the same shape.
	"lastStrikeStepParticipants", carried, "",
	"hadToAttack", carried, "#6098: the creatures that carried a CR 508.1d requirement as this combat's attack declaration passed its checkpoint (GameSnapshot.HadToAttack); Clone copies it for undo",
	"followUpParks", carried, "#2040: the rest of a damage instruction parked behind a prompt its prevention follow-up asked, as data (GameSnapshot.FollowUpParks, #4253; the closure park went in #4361 S8); Clone shares it (copy on write) for undo",
	"heldCombatDamage", carried, "#3665: a combat damage step's damage held behind its damage_assignment prompts, as data (GameSnapshot.HeldCombatDamage, #4362); Clone shares it (copy on write) for undo",
	"lastKnownBattlefield", carried, "",
	"lastKnownTriggerIdentity", carried, "",
	"lastKnownCounters", carried, "",
	// #1379: CR 608.2h LKI for permanents that left the battlefield
	// this turn. Carried, unlike lastKnownStack: a restore that lands
	// with an ability on the stack that names a departed permanent must
	// still be able to read how it last existed.
	"lastKnownPermanents", carried, "",
	// #1255: CR 608.2h LKI for spells that left the stack this turn.
	// Its readers are copy effects that name a spell without targeting
	// it — a storm trigger, Thousand-Year Storm, Doublecast's delayed
	// trigger. It was dropped while every one of them was a closure;
	// ADR 0041 phase 3 tier 4 (#1497, P9) makes them data, so it is
	// carried (GameSnapshot.LastKnownStack). Clone copies it for undo.
	"lastKnownStack", carried, "GameSnapshot.LastKnownStack",
	// S82 gap11 k016: CR 608.2h LKI for the abilities Goblin Blastronauts
	// may copy (an ability that made a player roll, a visit ability), and
	// for one that was countered ("copy that ability", #9429).
	"lastKnownAbilities", carried, "GameSnapshot.LastKnownAbilities",
	// ADR 0054: the key and the per-turn stream counters ARE the
	// randomness. Clone copies them (undo rewinds) and rngSnapshot
	// carries them (a restore continues every stream).
	"rngKey", carried, "rngSnapshot.Key",
	"rngCounters", carried, "rngSnapshot.Counters",
	"rngTurn", carried, "rngSnapshot.Turn",
	"sourceOrdinals", carried, "GameSnapshot.SourceOrdinals",
	"sourceOrdinalNext", carried, "GameSnapshot.SourceOrdinalNext",
	// ADR 0121 §5: the table stream's counter, outside the turn
	// counters. Carried so a restored game does not repeat a table
	// roll; RestoreFrom deliberately does not rewind it.
	"tableRollNext", carried, "GameSnapshot.TableRollNext",
	"tableRolls", dropped, "restores empty: the ring an undo re-emits table rolls from (ADR 0121 §5); after a restore there is no undo stack to cross, so an empty ring changes nothing",
	"openingHands", dropped, "restores empty: the practice table's scripted opening hand (ADR 0076 §2.2), read once by the deal; a practice table writes no restore point, and a restore after the deal has nothing left to deal",
	"layerVersion", carried, "advanced by one on restore to force a recompute",
	"lastResolvedVersion", carried, "",
	"libraryTopWatch", rebuilt, "the library tops the last layer pass read while a DependsOnLibraryTop static was in play (ADR 0155 §8); a restored game's first recompute re-arms it",
	"calendarHourWatch", rebuilt, "the hour the last layer pass read while a DependsOnCalendarHour static was in play (calendar_hour_watch.go); a restored game's first recompute re-arms it",

	"Listeners", rebuilt, "process-lifetime singletons installed by NewGame; a new binary's listener set wins",
	"BuiltinReplacements", rebuilt, "registered by NewGame, not per-game state",
	"mu", rebuilt, "a fresh receiver owns its own lock, exactly as Clone does",

	"ScopedEffects", carried, "GameSnapshot.ScopedEffects — ADR 0041 phase 3's data record for a continuous effect with a duration (#1497)",
	"scopedEffectMemo", rebuilt, "the layer-pass adapter's memo over ScopedEffects (#1558); a restored game's first recompute builds it",
	"scopedEffectSeq", rebuilt, "the last ScopedEffect.Seq handed out (ADR 0041 P8); restore sets it to the largest Seq the carried records hold",
	// ADR 0109 §8: the world rule's entry order (entry_ordinal.go).
	"entryOrdinalSeq", rebuilt, "the last Card.EntryOrdinal handed out; restore sets it to the largest ordinal a carried permanent holds",
	"entryOrdinalShared", dropped, "not game state: the ordinal one simultaneous entry is announcing its cards under, set and cleared inside one mutation, so it is zero between actions",
	"testReplacements", dropped, "test-only injection slot; production has no path to it",
	"replacementsAppliedThisEvent", dropped, "non-empty between actions only for an event paused on a replacement prompt; a keyed frame writes its event's entry with it (#4253, replacementResume.applied) and every other frame is counted in ContinuationCensus.ChoiceResumeFrames; Clone deep-copies it for undo (#808)",
	"nextReplacementEventID", dropped, "mints keys for the map above, which restores empty but for a keyed frame's event; restore puts it past every keyed frame's event ID (#4253)",
	"replacementObjectSerials", dropped, "the object serials catalog and graveyard ReplacementEffectIDs pack (#3482); an ID outlives an action only inside a paused replacement event, so the map is written beside a keyed frame (#4253, replacementSerials) and is otherwise counted with its frame in ContinuationCensus.ChoiceResumeFrames, a restored game minting afresh; Clone copies it for undo",
	"nextReplacementObjectSerial", dropped, "mints serials for the map above, which restores empty unless a keyed frame wrote it (#4253, nextReplacementSerial)",
	"replacementSerialsCompactAt", dropped, "the map above's compaction threshold, which restores empty",
	"parkedDraws", carried, "#4253 slice 10c: the tails of draws a draw-instead body handed to a prompt (draw_done.go), as GameSnapshot.ParkedDraws (the drawing player, the draws still owed, the instruction's then by key); plain data, never counted; Clone deep-copies it for undo",
	"promptRuns", carried, "the prompted runs in flight (#1019, #1027, #1214): since #4290 a run whose continuation is a registered key is written as GameSnapshot.PromptRuns (outstanding, ask order, landed per seat, key, carry, numbers, source, asking item) and restored (the closure form is gone since #4361, so every run kept is written); Clone deep-copies it for undo",
	"enteringTokens", dropped, "non-empty between actions only for a created token whose battlefield entry is paused on a replacement prompt, and that prompt's resume frame is counted in ContinuationCensus.ChoiceResumeFrames; Clone copies it for undo (#762)",
	"attractionEntering", dropped, "the one card of an Attraction deck the card index may see, for the span of its open's entry (ADR 0207 §4); non-empty between actions only while that entry is paused on a replacement prompt: since #4404 written only beside a keyed frame (GameSnapshot.AttractionEntering, the open itself on entryBatchSnapshot.Attraction), as enteringTokens is, and otherwise its frame is counted in ContinuationCensus.ChoiceResumeFrames; Clone copies it for undo",
	"outsideEntering", dropped, "the one card of the outside-the-game container the card index may see, for the span of a land's play from there (#3955); non-empty between actions only while that land's entry is paused on a replacement prompt (a shockland's payment), and that prompt's resume frame is counted in ContinuationCensus.ChoiceResumeFrames; Clone copies it for undo",
	// #4270: the CR 707.10 self-copy source (#920) and every other reader
	// of the item whose resolution is in flight. Carried as plain data
	// (GameSnapshot.Resolving): a keyed prompt carries no resume frame,
	// so a table waiting on one is a restore point, and its answer reads
	// the slot (Wandering Archaic's "copy that spell?" reads the cast
	// spell through it). Cleared by the next beginEventBatchLocked, the
	// batch counter being carried too. Clone shares it for undo.
	"resolving", carried, "GameSnapshot.Resolving",
	"recomputeCount", dropped, "test instrumentation for the layer fast-path, not game state",
	"layerPassing", dropped, "not game state: a re-entrancy guard for one layer pass, defer-cleared, so it is false between actions (#4909)",
	"trialLogLent", dropped, "not game state: set while a throwaway trial clone borrows the event log's spare capacity, returned before the read or write that lent it ends (#7282)",
	"simulating", dropped, "not game state: set only on the throwaway copy land_destruction.go resolves a spell on (#6225), never on a live game",
	"simultaneousExit", dropped, "per-sweep scope, defer-cleared; a snapshot is never taken mid-wipe, so it is always empty between mutations",
	"payingAttackCost", rebuilt, "false outside the synchronous payment of a cost to attack (#9439); no snapshot can be taken inside it",
	"phasingOut", dropped, "written and cleared inside one phaseOutLocked call (#6201); always empty between mutations",
	// ADR 0107 §1: the state-trigger check's hold count and re-entrancy
	// guard. Both are defer-cleared inside one mutation.
	"stateTriggerHold", dropped, "not game state: it counts the open sections of one mutation the per-event check skips, defer-cleared, so it is zero between actions",
	"stateTriggerChecking", dropped, "not game state: a re-entrancy guard for one check, defer-cleared, so it is false between actions",
	"lifelinkHold", dropped, "not game state: it counts the open sections of simultaneous damage inside one mutation, defer-cleared, so it is zero between actions",
	"lifelinkOwed", dropped, "not game state: the lifelink life those sections owe, paid as the outermost closes, so it is empty between actions",
	"landingEntryCounters", dropped, "not game state: the permanent whose enters-with counters are landing inside one call, defer-cleared, so it is uuid.Nil between actions (#2123)",
	"counterPlacerScope", dropped, "not game state: the players named as putting counters inside one mana ability or special action, pushed and popped around the call, so it is empty between actions (#3942)",
	"entryView", dropped, "not game state: the entering card as the CR 614.12 dry run sees it while one entry window with an overwrite gathers its replacements, defer-cleared, so it is nil between actions (#4506, ADR 0210)",
)

var cardFields = plan(
	"InstanceID", carried, "",
	"Name", carried, "",
	"ScryfallID", carried, "",
	// ADR 0078: whether ScryfallID above is a resolved ART id rather
	// than a printed identity. Must be carried alongside it — a
	// restored 0/0 Construct token has to keep answering
	// ToughnessIsKnown / fromScryfallPrinting exactly as it did before
	// the restore, independent of whatever the token-art resolver
	// would say about a template today.
	"TokenArtOnly", carried, "",
	"OracleID", carried, "",
	// #521: the synthetic catalog key a TOKEN carries instead of an
	// oracle ID. Carried for the same reason GrantedAbilities is — it
	// is a catalog KEY, not a closure, and it is the whole of what
	// makes a token's abilities findable on the other side of a
	// restore. Drop it and a Treasure comes back a blank artifact.
	"TokenKey", carried, "",
	"TypeLine", carried, "",
	"Power", carried, "",
	"Toughness", carried, "",
	"ManaCost", carried, "",
	"ProducedMana", carried, "",
	"Colors", carried, "",
	"ColorIdentity", carried, "",
	"StartingLoyalty", carried, "",
	// #5668: travels with StartingLoyalty. A restore that dropped it
	// would let a copy with starting loyalty 0 enter with the printed
	// number.
	"StartingLoyaltyKnown", carried, "",
	// S8-18: travels with the combined name it says how to read.
	"Combined", carried, "",
	"Keywords", carried, "",
	// Multi-face model (#357). Printed per-face data: which face is
	// up decides TypeLine, ManaCost and P/T, so a restore that lost
	// ActiveFace would resurrect an MDFC on the wrong side.
	"Layout", carried, "",
	"Faces", carried, "",
	"ActiveFace", carried, "",
	"NeedsEffect", carried, "",
	"PrintsManaAbility", carried, "",
	"PrintsTapAbility", carried, "",
	"ManaAbilityText", carried, "",
	"NoAbilitiesText", carried, "",
	"KeywordsOnlyText", carried, "",
	"WarpText", carried, "",
	"FlashbackText", carried, "",
	"ArtifactTextRef", carried, "",
	"Owner", carried, "",
	"Controller", carried, "",
	"Tapped", carried, "",
	// ADR 0151: CR 110.5's flipped status. Carried: a restore that
	// dropped it would leave a flipped flip card unable to say so, and
	// a copy effect reading the copier's status would pick the wrong
	// half (CR 707.3).
	"Flipped", carried, "",
	// Plant a Sapling: the card stays back face up in every zone, and
	// only its back face may be cast. Carried: a restore that dropped it
	// would reset the card to a front face it can no longer show.
	"SleevedTransformed", carried, "",
	"NextUntapSkips", carried, "",
	"BattleX", carried, "",
	"BattleY", carried, "",
	"Counters", carried, "",
	"CounterStampedAt", carried, "",
	"IsCommander", carried, "",
	"CommanderColor", carried, "",
	"RememberedChoice", carried, "",
	"CommanderOf", carried, "",
	// ADR 0172 §4: the companion stamp; the badge reads it.
	"IsCompanion", carried, "",
	// #8522: the Oathbreaker signature-spell stamp; seating and the
	// engine slice read it.
	"IsSignatureSpell", carried, "",
	// ADR 0191 §3: the sideboard stamp; it routes seating only.
	"IsSideboard", carried, "",
	// ADR 0207 §5: printed facts about an Attraction card.
	"AstrotoriumBack", carried, "",
	"AttractionLights", carried, "",
	"DeckChoices", carried, "",
	"Printed", carried, "",
	// S82 seam S11-04: the artist credit and expansion symbol an effect
	// changed until end of turn.
	"PrintingOverride", carried, "",
	"HandModifier", carried, "",
	"LifeModifier", carried, "",
	"ContraptionBack", carried, "",
	"Sprocket", carried, "",
	// ADR 0208: the stickers on the object, plain data.
	"Stickers", carried, "",
	"StickerSheet", dropped, "always empty on a card in a zone: set only on the deck importer's pseudo-card for a sticker sheet, which seatDeckCard turns into Player.StickerSheetPool (ADR 0208 §2)",
	// ADR 0115 §8: CR 903.9a's "put into that zone since the last
	// check" mark. Carried: a restore that dropped it would skip the
	// owner's question.
	"CommanderReturnDue", carried, "",
	"AttackingTarget", carried, "",
	// ADR 0130 §8: a staged exert not yet paid. Carried: a restore
	// point written between the verb and the lock-in must still pay it.
	"ExertOnAttack", carried, "",
	// #5658: a staged enlist not yet paid, carried for the same reason.
	"EnlistOnAttack", carried, "",
	"BlockingTarget", carried, "",
	// #1706: a multi-blocker's further attackers.
	"AlsoBlocking", carried, "",
	"Goads", carried, "",
	"DamageMarked", carried, "",
	// #667 regeneration shields. Carried for the reason DamageMarked
	// is: it is per-turn state on one permanent that nothing can
	// re-derive, and a restore that dropped it would let a creature
	// the table has already paid to protect die to the next Doom
	// Blade. Not a counter, so it is its own field rather than a
	// Counters entry (see Card.RegenerationShields).
	"RegenerationShields", carried, "",
	"RegenerationCounterShields", carried, "",
	"RegenerationDrawers", carried, "",
	"FaceDown", carried, "",
	// ADR 0069: carried — the kind is the rule. A restore that
	// dropped it would bring back a face-down object with no viewers
	// row, no CR 708.2 answer and no catalog suppression. restoreCard
	// reads an ABSENT kind on a face-down card as FaceDownExiled, the
	// only face-down object that could exist before the field did.
	"FaceDownKind", carried, "",
	// #1270 / CR 708.2: the body an effect LISTED for a face-down
	// object. Carried — nothing can re-derive that Yedora's face-down
	// card is a Forest land rather than the default 2/2.
	"FaceDownListed", carried, "",
	// #1271 / CR 613.7f: the face-change timestamp. Carried with
	// EnteredBattlefieldAt, which it competes with for the layer sort.
	"FaceTurnedAt", carried, "",
	"KnownBy", carried, "",
	"EnteredBattlefieldAt", carried, "",
	// ADR 0109 §8: the entry order the world rule reads (CR 704.5k).
	"EntryOrdinal", carried, "",
	// #936 / CR 400.7: the object's serial number, and the epoch half
	// of every per-object tally key. Carried, not rebuilt — nothing
	// can re-derive how many times a card has changed zones, and a
	// restore that zeroed it would silently merge the returning
	// object's "only once each turn" counts with the ones the object
	// before it wrote. Absent in a file written before the field
	// existed, which decodes as zero: the same answer a card that has
	// never moved gives. It is also the CR 400.7 object identity a
	// granted cast permission names (ADR 0066), so a restore that reset
	// it would revive every permission ever granted against the card —
	// the one direction this field must not fail in. Listed once: the
	// row was written twice, and a map keeps the last one.
	"ObjectEpoch", carried, "",
	// ADR 0152 §3: how many times the permanent has transformed or
	// converted in place, CR 701.27f / 701.28e's memory. Carried: a
	// restore that zeroed it would let a "convert it" trigger already on
	// the stack fire after the permanent had turned over.
	"TurnOvers", carried, "",
	// ADR 0108 §5: echo's "came under your control since the beginning
	// of your last upkeep". Carried: a restore that dropped it would
	// charge every echo permanent again, or never.
	"ControlledSinceUpkeep", carried, "",
	"UntappedAsTurnBeganSeq", carried, "",
	"SummonedThisTurn", carried, "",
	// #3769: the graveyard arrival record. Carried: a restore that
	// dropped it would close Banon's permission on the cards it opens.
	"PutInGraveyardFrom", carried, "",
	"PutInGraveyardThisTurn", carried, "",
	// #5429: carried — a restore that dropped it would close Eye of
	// Duskmantle's permission on the cards this turn's surveil opened.
	"Surveilled", carried, "",
	// Raul, Trouble Shooter: carried — a restore that dropped it would close
	// his permission on the cards this turn's mills opened.
	"Milled", carried, "",
	// #4455: carried — a restore that dropped it would leave a card Kang
	// Prime gave suspend counting down with no upkeep trigger and no free cast.
	"SuspendGranted", carried, "",
	// #5458: a countdown an effect gave an exiled card (Uvilda).
	"ExileCountdown", carried, "",
	// #6083: carried — a restore that dropped it would leave a haunting
	// card in exile that no longer triggers when the creature it haunts dies.
	"HauntedID", carried, "",
	"HauntedEpoch", carried, "",
	"HauntingEpoch", carried, "",
	// ADR 0219: carried — no battlefield source rebuilds it, so a restore
	// that dropped it would take Q, Stacking the Deck's ability away.
	"ExileGrants", carried, "",
	"MarkedLethalByDeathtouch", carried, "",
	// #6209: carried — the per-source split of the marked damage is what
	// Ogre Enforcer's "lethal damage dealt by a single source" reads, and
	// nothing rebuilds it from the battlefield (the turn's damage tally
	// is damage DEALT, not marked).
	"MarkedBySource", carried, "",
	"damageInstance", dropped, "restores empty: which damage instance marked the latest damage on this creature (heal_damage.go, #4614). Only Wolverine, Fierce Fighter reads it, to keep damage dealt at the same time; a restore taken inside a damage step gives the rest of the step a new instance anyway (damage_instance.go), so the worst case is a later event of that step healing damage the same step marked before the restore",
	"damageInstanceMarked", dropped, "restores empty: how much of DamageMarked damageInstance wrote; goes with damageInstance",
	// #683: carried — a restore that dropped it would let a 0/0 that
	// lost its last counter survive the next state-based check.
	"LostLastCounter", carried, "",
	// Printed data, carried with Toughness for the same reason
	// VariableToughness is, one sign the other way: a restore that
	// dropped it would leave a living weapon Germ on the battlefield
	// as a 0/0 nothing can kill.
	"PrintedPTKnown", carried, "",
	// #683: printed data, carried with Toughness — a restore that
	// dropped it would let a `*` creature die to the toughness check
	// the first time it lost its last counter. Carried, and backfilled
	// from the printing when a file written before #683 has no key
	// (snapshot_backfill.go); every file this binary writes has it.
	"VariableToughness", carried, "",
	// S24 attachments (ADR 0036). Carried, not rebuilt: which sword
	// is on which creature is not derivable from anything else, and
	// a restore that dropped it would silently un-equip the board.
	"AttachedTo", carried, "",
	"AttachedAt", carried, "",
	// ADR 0154 decision 3: the epoch of an off-battlefield host (Animate
	// Dead's graveyard card), carried for AttachedTo's reason.
	"AttachedEpoch", carried, "",
	// #3159: whether a battlefield host is judged by AttachedEpoch.
	// Carried: a restore that dropped it would let a host that came back
	// as a new object keep its Auras. Absent means unpinned, so a file
	// written before it restores to the old behaviour.
	"AttachedPinned", carried, "",
	// The layer-2 control baseline. Carried rather than rebuilt: a
	// restore that dropped it would re-capture the CURRENT (stolen)
	// controller as the base, and the creature would never go home.
	"BaseController", carried, "",
	// S16.5 copy effects (#159 / #335). Which card a permanent is a
	// copy of is not derivable from anything else on the board, and
	// a restore that lost it would resurrect every clone as the 0/0
	// it is printed as. Pure data by construction — see copy.go on
	// why PrintedValues carries no closures.
	"PrintedSelf", carried, "",
	// #1593: the layer-1 baseline under a duration copy — a Clone's
	// entry copy that a Cytoshape overwrote. Not derivable from the
	// board once the copy has landed, so carried like PrintedSelf.
	"DurationCopyBase", carried, "",
	// #6233: the printed values under a full-text overlay (CR 612.6).
	// Carried for DurationCopyBase's reason.
	"FullTextBase", carried, "",
	// S7-07 (#6479): the card's own printed values from before it
	// specialized. Carried for DurationCopyBase's reason.
	"SpecializedFrom", carried, "",
	// S8-25 (#6479): a card cast as another card keeps its own values
	// here, and a cast-as source its memory. Carried for
	// DurationCopyBase's reason.
	"CastAs", carried, "",
	"CastAsChosen", carried, "",
	"CastAsTurn", carried, "",
	// #665 / CR 707.9a: the ability bundles a copy effect's "except"
	// clause granted. Carried, and carriable at all, because it holds
	// catalog KEYS rather than closures — the abilities themselves
	// are static catalog data the restoring binary already has. A
	// restore that dropped it would leave a Phantasmal Image copy
	// with no sacrifice trigger and no Illusion type.
	"GrantedAbilities", carried, "",
	// #2322 / CR 707.9d: a colour-setting copy exception dropped the
	// copied devoid. Carried: nothing else on the card says so.
	"ColorCDADropped", carried, "",
	"PTCDADropped", carried, "",
	"LostKeywords", carried, "",
	// S8-23 / CR 707.9b: own ability rows a copy exception left out.
	"CopyLostAbilities", carried, "",
	"PerpetualKeywords", carried, "",
	// S7-04 (#6479): the card's other perpetual changes (perpetual.go).
	"Perpetual", carried, "",
	"Conjured", carried, "",
	// S7-06 (#6479): not from its owner's starting deck.
	"NotFromStartingDeck", carried, "",
	// S7-11 (#6479): a token card, carried as snapshotCard.TokenCard.
	"TokenCard", carried, "",
	// S26: the creature type named as the permanent entered. A
	// player's choice, so nothing can rebuild it.
	"NamedTribe", carried, "",
	// #742: the colour named as the permanent entered. A player's
	// choice, so nothing can rebuild it.
	"ChosenColor", carried, "",
	// #980, CR 614.12 / CR 702.16k: the player named as the permanent
	// entered. A player's choice, so nothing can rebuild it — and it
	// is the whole of what True-Name Nemesis's protection reads.
	"ChosenPlayer", carried, "",
	// #3389: the second player of "choose two players". A player's
	// choice, so nothing can rebuild it.
	"ChosenSecondPlayer", carried, "",
	// #1210, CR 614.12: the card NAME named as the permanent entered.
	// A player's choice, so nothing can rebuild it — and unlike the
	// three above there is not even a vocabulary to rebuild it from,
	// because CR 201.2 lets a player name any card name at all.
	"ChosenName", carried, "",
	"ChosenSecondName", carried, "",
	// S82 #5473: each player's last choice for a face-up planar card
	// (Two Streams Facility). A player's choice, so nothing can rebuild it.
	"PlanarChoices", carried, "",
	// #1572, CR 614.12: the named option (a Siege's anchor word)
	// chosen as the permanent entered. A player's choice, so nothing
	// can rebuild it — and it decides which printed ability exists.
	"ChosenOption", carried, "",
	// A Killer Among Us (#4469): the word its controller chose in secret
	// and who chose it. A player's choice, so nothing can rebuild it.
	"SecretChoice", carried, "",
	"SecretChoiceBy", carried, "",
	// #1941, CR 614.12a: the number chosen as the permanent entered
	// (Phyrexian Processor's life paid). A player's choice, so nothing
	// can rebuild it — and it is the size of every token it makes.
	"ChosenNumber", carried, "",
	"ForetoldOnTurnsBegun", carried, "",
	// S82 GAP7 f098: how many times the object has attacked this game
	// (Rampaging Ursaguana). Nothing can rebuild it.
	"TimesAttacked", carried, "",
	// ADR 0155 §8 (#3202): the permanent chosen as it entered (Scheming
	// Fence's). A player's choice, so nothing can rebuild it.
	"ChosenPermanent", carried, "",
	"LinkedPermanent", carried, "",
	// ADR 0155's 2026-11-05 amendment: Koh's last chosen card. A
	// player's choice, so nothing can rebuild it.
	"ChosenCard", carried, "",
	// #6097: the words noted for this permanent (Long List of the Ents'
	// creature types, Day of the Moon's names). Player choices nothing
	// can re-derive.
	"Notes", carried, "",
	"Hosted", carried, "",
	// #6097: the words recorded for a player by this permanent (Archangel
	// of Strife's war or peace). Player choices nothing can re-derive.
	"PlayerNotes", carried, "",
	// S9-03: dice results stored on this permanent (Centaur of
	// Attention, Socketed Sprocketer). Rolled; nothing can re-derive them.
	"StoredDice", carried, "",
	"Devoured", carried, "",
	"DevouredTally", carried, "",
	// #6251, CR 702.104b: whether the chosen opponent paid the tribute.
	"TributePaid", carried, "",
	// S9-14: the unearthed mark, kept from the unearth return to the exile.
	"Unearthed", carried, "",
	// ADR 0097: the "hasn't been chosen" memory with no duration —
	// player choices nothing can re-derive.
	"ModesChosen", carried, "",
	// #653 / #664, CR 400.7d: what the spell that became this
	// permanent was cast for — the alternative cost and the optional
	// additional costs, one record. Carried, and it is the field here
	// with the least room to be anything else: it was copied off a
	// StackItem that no longer exists, so a restore that dropped it
	// could not rebuild it from any other part of the game. A Phlage
	// that escaped would come back hard-cast and sacrifice itself; a
	// kicked Gatekeeper of Malakir would come back unkicked.
	"Provenance", carried, "",
	// ADR 0137: CR 702.167c's craft link, carried for Provenance's
	// reason — the craft ability that wrote it is gone, so nothing could
	// rebuild it, and a restored Jadeheart Attendant would gain no life.
	"CraftedWith", carried, "",
	"DealtDamageThisGame", carried, "",
	"DealtDamageThisGameEpoch", carried, "",
	// ADR 0145: a meld card's printed meld data, stamped at import and
	// rebuildable from nothing, and a melded permanent's two cards,
	// which are what its owner gets back when it leaves.
	"Meld", carried, "",
	"MeldedFrom", carried, "",
	"MergedFrom", carried, "",
	"Underneath", carried, "",
	"MeldSplitFrom", carried, "",
	"SplitSiblings", carried, "",
	// ADR 0071 (#757): the CR 716.2 level and CR 719.3 solved
	// designations. Carried, and the reason is sharper than for the
	// two above — both zero values are LEGAL states ("level 1",
	// "unsolved"), so a restore that dropped them would come back
	// wrong and say nothing about it.
	"ClassLevel", carried, "",
	"Solved", carried, "",
	// ADR 0071 amendment (#1321): the CR 701.64 harnessed designation.
	// Carried for Solved's reason — the zero value ("not harnessed")
	// is a legal state, so a restore that dropped it would come back
	// wrong and say nothing.
	"Harnessed", carried, "",
	// ADR 0071 amendment (#1700): the CR 701.37b monstrous
	// designation, carried for Harnessed's reason.
	"Monstrous", carried, "",
	// ADR 0071 amendment 2026-10-09 (#2049): the CR 702.112b renowned
	// designation, carried for Monstrous's reason.
	"Renowned", carried, "",
	// #3172: "has dealt combat damage", the object history behind Ruric
	// Thar's conditional hexproof, carried for Renowned's reason.
	"DealtCombatDamage", carried, "",
	"DealtDamage", carried, "",
	// ADR 0141 (#2862): CR 702.103b's bestowed status, carried for
	// Monstrous's reason.
	"Bestowed", carried, "",
	// ADR 0154 decision 4: Animate Dead's gained enchant clause and the
	// creature it names, carried for Bestowed's reason.
	"EnchantSwapped", carried, "",
	// ADR 0154 amendment 2026-10-23 (#2809): the Aura form of a card that
	// returned as an Aura, set as the entry lands. Carried: a restore that
	// dropped it would give the Aura its creature back.
	"ReturnedAura", carried, "",
	// #5781: a licid's "you may pay to end this effect", carried for
	// ReturnedAura's reason.
	"AuraFormEndBy", carried, "",
	"AuraFormEndCost", carried, "",
	"EnchantReturned", carried, "",
	// ADR 0071 amendment 2026-10-08 (#2695): the CR 702.171 saddled
	// designation and the creatures that paid for it, carried for
	// Monstrous's reason.
	"Saddled", carried, "",
	"SaddledBy", carried, "",
	// ADR 0071 amendment (#2698): the CR 701.60 suspected designation
	// and the timestamp its layer-6 menace grant is ordered at, carried
	// for Monstrous's reason.
	"Suspected", carried, "",
	"SuspectedAt", carried, "",
	"PairedWith", carried, "",
	// ADR 0114 §8: the CR 701.54b Ring-bearer designation and the Ring
	// emblem's count of temptations, carried for Harnessed's reason.
	"RingBearer", carried, "",
	"RingTemptations", carried, "",
	"Unlocked", carried, "",
	"Fused", carried, "",
	// ADR 0090 (#1328): the CR 722.3a prepared designation, the
	// CR 722.3c copy's not-a-card marker, and the permanent object the
	// copy is kept in exile by. Carried for Solved's reason — every
	// zero value is a legal state, so a restore that dropped them would
	// come back wrong and say nothing.
	"Prepared", carried, "",
	"PrepareCopy", carried, "",
	// #3258: a copy of a card made to be cast (CR 707.12). Carried for
	// PrepareCopy's reason: a restore that dropped it would bring back
	// a real card beside a permission that was meant to expire.
	"CardCopy", carried, "",
	"NoExtraTurnsFor", carried, "",
	"PreparedBy", carried, "",
	"Ransom", carried, "",
	// ADR 0091 (#1331): the hideaway link. Carried — the zero value is
	// a legal state ("not hidden by anything"), so a restore that
	// dropped it would say nothing and leave the card orphaned.
	"HiddenBy", carried, "",
	// #2530: the "exiled with" link, one field over from HiddenBy and
	// for the same reason — the zero value is a legal state.
	"ExiledWith", carried, "",
	// #2651: the ability half of that link (CR 607.2a). The zero ref is
	// a legal state too: a replacement's link, or a file before it.
	"ExiledWithAbility", carried, "",
	// #4458: the turn that link was made on; zero is "not this turn".
	"ExiledWithTurn", carried, "",
	// #5876: whose ability exiled the card; zero is "nobody's ability".
	"ExiledByAbilityOf", carried, "",
	// #3867: cipher's encoding (CR 702.99b) and its layer-6 timestamp.
	// Nothing else records either, and "not encoded" is a legal zero.
	"EncodedOn", carried, "",
	"EncodedAt", carried, "",
	// #1997: a token's link to the object that created it (CR 607.1d,
	// Tombstone Stairwell). Nothing else records it, and "created with
	// nothing" is a legal zero.
	"CreatedWith", carried, "",
	// #1199 / CR 702.26, ADR 0084. All four are the phased-out status
	// and all four are legal zero values, so a restore that dropped
	// them would bring a phased board back under the wrong player's
	// untap step, or an Aura back without its host.
	"PhasedOutBy", carried, "",
	"PhaseInLockedBy", carried, "",
	"PhaseInBarredBy", carried, "",
	"PhaseInBarredEpoch", carried, "",
	"PhaseInBarredFor", carried, "",
	"PhaseInBarredThroughPlayer", carried, "",
	"PhaseInBarredThroughTurn", carried, "",
	// #6095: The Pandorica's "remains tapped" form of the bar.
	"PhaseInBarredWhileTapped", carried, "",
	"PhaseInBarredWhileFaceUp", carried, "",
	"PhasedOutIndirect", carried, "",
	"TapOnPhaseIn", carried, "",
	// S8-07: Unyaro's phase-out until a player planeswalks, and
	// Fractured Realities' planes whose triggers trigger twice.
	"PhaseInOnPlaneswalk", carried, "",
	// S9-03: Ferris Wheel's phase-out until a roll to visit of n or less.
	"PhaseInOnVisitRollBy", carried, "",
	"PhaseInOnVisitRollAtMost", carried, "",
	"PlanarTriggersTwice", carried, "",
	// S27 battles. Both are printed / chosen state with no other
	// source: a restore that lost StartingDefense would re-stamp
	// nothing (the stamp is idempotent and only fires on entry), and
	// one that lost ProtectorPlayerID would leave a battle nobody
	// defends and everybody may attack.
	"StartingDefense", carried, "",
	"ProtectorPlayerID", carried, "",
	// #522: a restore brought this card back with fewer catalog
	// abilities than were captured. Carried, and it has to be: the
	// owner's rule is that nothing but the card leaving the game
	// clears it, and a later restore point is not the card leaving.
	"AbilitiesLostOnRestore", carried, "",

	"ManaAbilities", rebuilt, "closures; re-looked-up from the catalog by oracle ID, or by TokenKey for a token (#521), and censused only when the catalog cannot return them",
	"ActivatedAbilities", rebuilt, "same as ManaAbilities",
	"effective", rebuilt, "layer-engine characteristic cache; restore forces a recompute",
	"TextBox", rebuilt, "ADR 0160: derived from the textBox records in ScopedEffects by materialiseTextBoxesLocked; restore forces a recompute",
	"TextWords", rebuilt, "ADR 0160's 2026-10-15 amendment: derived from the changeText records in ScopedEffects by materialiseTextWordsLocked; restore forces a recompute",
	"wordLens", rebuilt, "ADR 0160's 2026-10-15 amendment: set only on a value copy handed to a target predicate (ThroughTextOf), never on a card in a zone",
	"ptAnywhere", rebuilt, "#4964: set only on a value copy handed to a cast permission lookup (withPTAnywhereLocked), never on a card in a zone",
	"printed", rebuilt, "printed-characteristic cache (#1498); self-validating, rebuilt by restoreZone's stamp or on the next zone insertion",
	"basePower", rebuilt, "the layer pass's power after layer 7b (CR 208.4b, Card.BasePower); derived, rebuilt by the recompute restore forces",
	"modified", rebuilt, "modified.go's printed P/T and ability verdict (Louvaq, S82 S9-20); derived, rebuilt by the recompute restore forces",
	"baseToughness", rebuilt, "the layer pass's toughness after layer 7b (CR 208.4b, Card.BaseToughness); derived, rebuilt by the recompute restore forces",
	"stackColors", rebuilt, "the colour the stack step set on a spell (#6088, spell_colors.go); rebuilt from the ScopedEffect records by the recompute restore forces",
	"stackColored", rebuilt, "whether stackColors is set (#6088); rebuilt with it",
	"stackSubtypes", rebuilt, "the creature types the stack step set on a spell (S8-32, spell_creature_types.go); rebuilt from the ScopedEffect records by the recompute restore forces",
	"stackSubtyped", rebuilt, "whether stackSubtypes is set (S8-32); rebuilt with it",
	"stackGranted", rebuilt, "the keywords the stack step gave a spell (ADR 0107 §3); rebuilt from the ScopedEffect records and battlefield statics by the recompute restore forces",
	"zoneGranted", rebuilt, "the ability bundles a battlefield static gave this card in a hand, graveyard or exile (ADR 0093 amendment 2026-10-13); rebuilt from the battlefield statics by the recompute restore forces",
	"zoneLayered", rebuilt, "the types and colours a battlefield static gave this object off the battlefield (#3862, zone_layers.go); rebuilt from the battlefield statics by the recompute restore forces",
	"abilityKey", rebuilt, "the composite ability key the layer pass stamps on a permanent with a layered grant (#10098, ability_key_stamp.go); derived and checked on every read, rebuilt by the recompute restore forces",
)

var playerFields = plan(
	"ID", carried, "",
	"Name", carried, "",
	"Seat", carried, "",
	"StartingDeckSize", carried, "",
	// #9751: the commanders the deck was seated with, for the lobby.
	"SeatedCommanders", carried, "",
	"StartingLife", carried, "",
	// S10-02: the Convincing General's two equivalent creature types.
	"TypeEquivalences", carried, "",
	"DeclinedTokenTreatments", carried, "",
	"Life", carried, "",
	"Poison", carried, "",
	"Energy", carried, "",
	"Library", carried, "",
	"Hand", carried, "",
	"Graveyard", carried, "",
	"Command", carried, "",
	// #623 / CR 114: the other half of the command zone. Carried, and
	// it has to be — which emblems a player has is not derivable from
	// anything else on the board, and a restore that dropped them
	// would quietly un-ultimate a planeswalker.
	"Emblems", carried, "",
	// ADR 0172 §4: the companion waiting outside the game. Carried:
	// whether a player still has the option is not derivable from the
	// board. Written only while it holds a card.
	"Companion", carried, "",
	// ADR 0191 §4: the cards the deck owns outside the game. Carried,
	// for Companion's reason: nothing else on the board says what an
	// effect could still bring in. Written only while it holds a card.
	"Sideboard", carried, "",
	// ADR 0207 §5: the Attraction deck and the junkyard. Carried: what is
	// left to open, and what the rules have put aside, are on no board.
	// Written only while they hold a card.
	"AttractionDeck", carried, "",
	"Junkyard", carried, "",
	"ContraptionDeck", carried, "",
	"Scrapheap", carried, "",
	"CrankSprocket", carried, "",
	// ADR 0231 §4: the archenemy and the scheme deck. Written only for
	// the archenemy; a face-up scheme rides Emblems.
	"Archenemy", carried, "",
	// ADR 0248 §2: the player's team. Plain data.
	"Team", carried, "",
	"SchemeDeck", carried, "",
	// S7-23: Plots That Span Centuries' pending replacement.
	"SchemesInMotionInstead", carried, "",
	"StickerSheetPool", carried, "",
	"StickerSheets", carried, "",
	"HasSideboard", carried, "",
	// #6102: the notes a drafted deck brought. Carried: nothing on the
	// board says what was noted during the draft.
	"Draft", carried, "",
	"CardPoolOutsideAtStart", carried, "",
	// S7-06 (#6479): the starting deck was set, and the cards chosen to
	// start in the opening hand while the deal waits.
	"StartingDeckSet", carried, "",
	"OpeningHandStarts", carried, "",
	"BeginInGraveyardAsked", carried, "",
	"CommanderDamage", carried, "",
	"LifeHistory", carried, "",
	// The seat-turn counter "until your next turn" durations end on
	// (ADR 0063). Carried: a restore that dropped it would restart
	// every such effect's clock, and a departed seat's skipped turns
	// are not derivable from the board.
	"TurnsBegun", carried, "",
	// #4973: the extra turns this player has begun this game (H.M.S.
	// Bounty). Carried: not derivable from the board.
	"ExtraTurnsBegun", carried, "",
	// S82 GAP7 f095: every point of life this player gained this game
	// (Flourishing Forces). Carried: not derivable from the board.
	"LifeGainedThisGame", carried, "",
	// #6164: each player's life as the turn began (Sengir, the Dark
	// Baron). Carried: the life has moved since.
	"LifeAsTurnBegan", carried, "",
	"LifeAsTurnBeganSeq", carried, "",
	"UntappedLandsAsTurnBegan", carried, "",
	"UntappedLandsAsTurnBeganSeq", carried, "",
	// S82 GAP12: what was spent of The Snapstone Wielder's pool this
	// turn. Carried: not derivable from the board.
	"ManaCounterPoolSpent", carried, "",
	"ManaCounterPoolSpentSeq", carried, "",
	// ADR 0108 §5: the upkeep counter Card.ControlledSinceUpkeep is
	// compared against. Carried, for TurnsBegun's reason.
	"UpkeepsBegun", carried, "",
	"EndStepTurn", carried, "",
	// What the player's creatures attacked during their last turn
	// (ADR 0108 §6): not derivable from the board.
	"LastTurnAttacks", carried, "",
	// #5368: Territorial Hellkite's "didn't attack during your last
	// combat": the current and the previous combat phase's attacks.
	"CombatAttacks", carried, "",
	"LastCombatAttacks", carried, "",
	// S8-27: "choose one that wasn't chosen during your last combat":
	// the modes chosen in the current and the previous combat phase.
	"CombatModes", carried, "",
	"LastCombatModes", carried, "",
	// #1997: Arboria's "cast a spell or put a nontoken permanent onto
	// the battlefield during their last turn".
	"LastTurnCastOrPut", carried, "",
	"DrewLastTurn", carried, "",
	// S8-30: Simic, Value Engine's lands entered and cards drawn during
	// each player's own last turn.
	"LastTurnLandsEntered", carried, "",
	"LastTurnCardsDrawn", carried, "",
	// #5652: Marchesa, Resolute Monarch's "if you haven't been dealt
	// combat damage since your last turn".
	"CombatDamagedSinceLastTurn", carried, "",
	// #7943: the life lost since the player's last turn, for the seat
	// view's life_lost_since_turn_of (the heuristic's SpreadAttacks).
	"LifeLostSinceTurnOf", carried, "",
	"Eliminated", carried, "",
	// #4879: why the player left (a LossCause), for the seat view's
	// loss_cause. Carried, additive within v9.
	"LossCause", carried, "",
	// #4912: what the player had when they left, for the seat view's
	// final_board. Carried, additive within v9.
	"FinalBoard", carried, "",
	// #6123: what the player controlled when they left, for a "when they
	// lose the game, for each artifact and creature they controlled"
	// trigger that resolves after CR 800.4a. Carried, additive.
	"DepartedPermanents", carried, "",
	// #3093: an admin removed the seat from a started game. Carried: the
	// lobby refuses the seat's session on it, and a restart that forgot
	// it would let the removed player straight back in.
	"Removed", carried, "",
	"HandKept", carried, "",
	"MulliganDecided", carried, "",
	"TriggerOrder", carried, "",
	"AutoAnswers", carried, "",
	// #3016: remembered trigger orders, game state (ADR 0018's eighth
	// amendment).
	"TriggerOrderMemory", carried, "",
	"MulligansTaken", carried, "",
	"mulliganBottoming", dropped, "ADR 0168: set only from a keep until the London mulligan's bottom cards are down, while the choose_cards and put_in_library prompts that clear it are open; their continuations are counted in ContinuationCensus.ChoiceResumeFrames, so no restore point is taken with it set",
	"DeckImported", carried, "",
	"UndosRemaining", carried, "",
	"DiscordID", carried, "",
	"DiscordAvatarHash", carried, "",
	"DisplayName", carried, "",
	// S31 bot seats. Carried, not rebuilt: which seat is a bot and
	// at what tier is not derivable from the board, and a restore
	// that dropped it would silently turn a bot into an empty chair
	// nobody is coming back to.
	"IsBot", carried, "",
	"BotTier", carried, "",
	"BotDeck", carried, "",
	"Agent", carried, "",
	"AgentClient", carried, "",
	"LostToSinceLastWin", carried, "",
	"GamesWonOn", carried, "",
	"CitysBlessing", carried, "",
	"EnduringStory", carried, "",
	"TokensAreCards", carried, "",
	// ADR 0203: the venture marker and the completed dungeons.
	"Dungeon", carried, "",
	"CompletedDungeons", carried, "",
	"AttemptedEmptyDraw", carried, "",
	"CommanderCasts", carried, "",
	// #8561: a partner Oathbreaker pair's spell-to-Oathbreaker map.
	"SignatureSpellOathbreakers", carried, "",
	// #4973: the first spell cast this game (First Contact).
	"FirstSpellCast", carried, "",
	// S82 GAP7 f191: spells cast this game not from the starting deck (Echogoyfs).
	"NonDeckSpellsCast", carried, "",
	"Counters", carried, "",
	"MaxHandSize", carried, "",
	// ADR 0113 §3: the grant's timestamp, for CR 613.11's order.
	"MaxHandSizeAt", carried, "",
	// ADR 0138: the player's speed (CR 702.179). Carried: a player
	// keeps it after the permanent that started it has gone.
	"Speed", carried, "",
	// S82 #5458: the player's coolness (Rainbow Dash). Carried: it is a
	// fact of the player, not of any permanent.
	"Coolness", carried, "",
	// S82 seam S8-13: the player's guild and plane affiliations. Carried:
	// facts of the player.
	"Affiliations", carried, "",
	// You Compleat Me's "for the rest of the game, your maximum life
	// total is 10". Carried: a fact of the player for the rest of the game.
	"MaxLife", carried, "",
	// #5465: the player's buddy list (Champion of the Hareish). Carried:
	// a fact of the player for the rest of the game.
	"BuddyList", carried, "",
	"Favorites", carried, "",
	"PsychicDamage", carried, "",
	"LandDropsPerTurn", carried, "",
	"ManaPool", carried, "",
	// ADR 0066 granted cast and play permissions. Carried, not
	// rebuilt: who may cast what is not derivable from the board, and
	// a restore that dropped them would silently revoke a cascade hit
	// or a Snapcaster'd card nobody had cast yet. STANDING permissions
	// (Underworld Breach, Bolas's Citadel) are not in this slice at
	// all — they are re-derived from the battlefield on every query.
	"CastPermissions", carried, "",
	// #1197 granted player abilities ("you gain protection from
	// everything until your next turn"). Carried for the same reason
	// and by the same mechanism as the line above: plain data with no
	// closure, so PlayerSnapshot holds the engine type directly. The
	// DERIVED half — Leyline of Sanctity's "you have hexproof" — is
	// not in this slice at all and needs nothing, because it comes
	// back with the battlefield.
	"Statics", carried, "",
)

// scopedEffectFields classifies ADR 0041 phase 3's data record
// (#1497). Every field is carried: the record exists precisely so that
// nothing about a continuous effect from a resolution has to be
// dropped.
var scopedEffectFields = plan(
	"Affected", carried, "",
	// #1571: a live-rule affected set ("creatures your opponents
	// control") instead of Affected.
	"Scope", carried, "",
	"Mods", carried, "",
	"Source", carried, "",
	"SourceName", carried, "",
	"Controller", carried, "",
	"Timestamp", carried, "",
	"Duration", carried, "",
	"Label", carried, "",
	// ADR 0041 P8 (tier 3b): the name a replacement effect's ID is
	// minted from, carried so a restored record keeps it.
	"Seq", carried, "",
)

var zoneFields = plan(
	"Kind", carried, "",
	"Owner", carried, "",
	"Cards", carried, "",
)

var stackItemFields = plan(
	// A fired delayed trigger's data twin of Effect (#1497): restore
	// re-derives Effect from Body through the running binary.
	"Body", carried, "",
	"Params", carried, "",
	"ID", carried, "",
	"Kind", carried, "",
	"Controller", carried, "",
	// ADR 0104: the player a stolen spell reverts to (CR 110.2b).
	// Carried: nothing on the restored board says who put a stolen
	// spell on the stack.
	"BaseController", carried, "",
	"Owner", carried, "",
	"SourceCardID", carried, "",
	// CR 400.7 (#812): which OBJECT an ability's source was at
	// announce, so "attach this permanent" can refuse a source that
	// left — or that left and came back as a new object. Carried,
	// and it has to be: the epoch is a reading of a card that has
	// since moved, so nothing in the restored board could recompute
	// it, and a restore that lost it would let a bounced-and-replayed
	// Equipment be equipped by the old ability.
	"SourceEpoch", carried, "",
	// #1418: the same reading for EVERY ability item, triggers
	// included — the object "this" names. Carried for SourceEpoch's
	// reason: it is a reading of a card that has since moved.
	"SourceObject", carried, "",
	// ADR 0152 §3: the source's Card.TurnOvers when the ability went on
	// the stack (CR 701.27f / 701.28e). Plain data.
	"SourceTurnOvers", carried, "",
	// #4061 (ADR 0109's amendment of 2026-10-19): the source untapped
	// after the ability went on the stack, which is what "for as long as
	// this remains tapped" reads at resolution. Plain data, additive in
	// v9; a restore that lost it would let a Preacher untapped and
	// tapped again in response keep the creature.
	"SourceUntapped", carried, "",
	// #10158: Targets are a delayed trigger's objects, not targets (CR
	// 603.7c). Additive in v9; an older file restores false and keeps the
	// CR 608.2b re-check it had.
	"TargetsAreObjects", carried, "",
	// ADR 0109 §2: the object that granted an activated ability, so a
	// restored Teferi's Talent −12 still makes the Talent's emblem.
	// Carried: the grant may be gone from the restored board.
	"GrantedBy", carried, "",
	"Label", carried, "",
	"DoubledBy", carried, "",
	"DoubledByName", carried, "",
	"Targets", carried, "",
	// ADR 0202 (#1989): the texts spliced onto a spell and their
	// targets. Nothing else records which cards were spliced.
	"Spliced", carried, "",
	// #636 reflexive triggers: a pending trigger's payload is what
	// the resolution that created it told it (the cards revealed,
	// the creature sacrificed). Carried, and it has to be — the
	// Effect reads its whole input from here, so a restore that lost
	// it would resolve the trigger against nothing.
	"Payload", carried, "",
	// #1223: the triggering event (the damage amount, the object
	// that left with its CR 603.10 characteristics). Carried, and it
	// has to be — a trigger paused on its CR 603.3d target prompt is
	// a restore point, and the event is unrecoverable from the
	// restored board: the object it describes has already moved, and
	// the last-known-information map it was read from is cleared as
	// the harvest ends.
	"Trigger", carried, "",
	"Modes", carried, "",
	"XValue", carried, "",
	"Distribution", carried, "",
	"KeywordDivision", carried, "",
	// #2055: which opponent chose each "of an opponent's choice" clause.
	"TargetChoosers", carried, "",
	// The object each card target was as it was chosen.
	"TargetObjects", carried, "",
	// The targets that were illegal as the ability began to resolve.
	"IllegalTargets", carried, "",
	// #5771: the opponent who chose an "An opponent chooses one" mode.
	"ModeChooser", carried, "",
	"HoldPriority", carried, "",
	"CastFromZone", carried, "",
	// CR 601.2i: which spell this was this turn (Codespell Cleric).
	"CastOrdinal", carried, "",
	"AltCost", carried, "",
	// tap99: the claimed offer's clause, for the stack chip.
	"AltCostLabel", carried, "",
	"MutateUnder", carried, "",
	// CR 702.143c (#658). Carried: a restore that lost it would make
	// "if this spell was foretold" false for a spell already on the
	// stack, and the fact cannot be recomputed — the card turned face
	// up as it was cast, so the object it was read from is gone.
	"Foretold", carried, "",
	"ForetoldOnTurnsBegun", carried, "",
	// #3156. Carried: whether a spell was cast with its own flash at a
	// time a sorcery couldn't have been is known only at announce.
	"OwnFlashCast", carried, "",
	"CastValues", carried, "",
	// #3768. Carried: the permission that said "that artifact enters
	// tapped" may be spent or gone by the time the spell resolves.
	"EntersTapped", carried, "",
	// #5682: the dice a permanent spell rolled as it began to enter.
	"EntryRolls", carried, "",
	// CR 708.4 (#1194, ADR 0082). Carried: a restore that lost it
	// would resolve a morph on the stack into a face-UP creature,
	// revealing the card to the table and handing it back every
	// ability CR 708.2a says it does not have.
	"FaceDown", carried, "",
	// CR 702.34a / CR 400.7g (ADR 0066). Carried for the reason
	// IsCopy is: a restore that lost it would route a flashed-back
	// spell to a graveyard instead of exile, and a card Snapcaster
	// gave flashback to could then be flashed back again forever.
	"AltCostExiles", carried, "",
	"ExileWithCounter", carried, "",
	"ExileAndPlot", carried, "",
	"ExileAndReturn", carried, "",
	"HandInsteadOfGraveyard", carried, "",
	"ExileAndSuspend", carried, "",
	"ExileLinkedTo", carried, "",
	"ExileInsteadOfGraveyard", carried, "",
	"BottomInsteadOfGraveyard", carried, "",
	"SplitSecond", carried, "",
	// S30 spell copies (#95). Carried, and it has to be: a restore
	// that lost the flag would route a resolving copy to a graveyard
	// as though it were a card, putting a phantom Twincast in
	// somebody's yard where Tarmogoyf can count it.
	"IsCopy", carried, "",
	// #1574: "this ability can't be copied". Carried: a restore that
	// lost it would let a copy effect copy Gogo's activation.
	"Uncopyable", carried, "",
	"Cycling", carried, "#6169: stamped at activation from ActivatedAbilityShape.Cycling; StackItem.Cycling",
	// ADR 0106 §4 (#1806): "this spell can't be countered" marks.
	// Carried: a restore that lost one would let a Counterspell through.
	"CantBeCountered", carried, "",
	// #1852: extra "enters with" counters a spent next-spell promise
	// marked on the spell. Carried: a restore that lost it would drop
	// the counter Savage Summoning promised.
	"PromisedCounters", carried, "",
	// #5647: the spell had convoke as it became cast. Carried: the
	// promise that gave it is spent, so nothing could rebuild it.
	"HadConvoke", carried, "",
	"Seq", carried, "",
	"Ordered", carried, "",
	// #1511: which pending triggers may skip the CR 603.3b prompt.
	// Carried for Ordered's reason — it is a fact about a pending
	// item that the restored drain reads.
	"Commutes", carried, "",
	// #1539: a held trigger's owed "becomes the target" event.
	// Carried for Ordered's reason — the restored drain emits it.
	"TargetsAnnouncePending", carried, "",
	// #2494: an optional trigger's CR 603.5 "you may", asked as the
	// item resolves. Carried: a restore that lost it would resolve the
	// trigger without asking.
	"Optional", carried, "",
	// #789 / #761: what the announcement paid — the counters
	// removed, the life, and the mana tokens that left the pool.
	// Carried, and it has to be: the counters are off the board and
	// the Treasure that made the mana may be in a graveyard by the
	// time the item resolves, so a restore that lost the record
	// would resolve Painful Truths for zero cards and a "for each
	// counter removed this way" ability for nothing.
	"Paid", carried, "",

	"targetSpec", rebuilt, "a spell's spec is re-derived from the catalog by oracle ID, a stamped ability's from its catalog row (ADR 0041 P9); an item that is neither is counted in ContinuationCensus.IntrinsicAbilityCards (ADR 0041 tier 4-final)",
	// #764: the ModeSpec an item was announced under, so the CR
	// 608.2b re-check can find the clause of the mode occurrence a
	// TargetRef names. Same disposition as targetSpec and for the
	// same reason: catalog data, keyed by oracle ID for a spell and by
	// its ability ref for a stamped ability (ADR 0041 P9, #1497); an
	// item that has neither is counted once, in IntrinsicAbilityCards
	// (tier 4-final retired StackEffects).
	"modeSpec", rebuilt, "a spell's mode spec is re-derived from the catalog by oracle ID, a stamped ability's from its catalog row; an item that is neither is counted in ContinuationCensus.IntrinsicAbilityCards",
	"Effect", dropped, "a closure; re-derived from Body (a catalog row, a tier-2 body or a reflexive body) — one with no Body is counted in ContinuationCensus.IntrinsicAbilityCards (spells need none — they dispatch via EffectResolver)",
)

var delayedTriggerFields = plan(
	"ID", carried, "",
	"Controller", carried, "",
	"SourceCardID", carried, "",
	"SourceObject", carried, "", // #1418, CR 603.7d
	// ADR 0152 §3: CR 701.28e's reference point for a delayed trigger
	// is its creation. Plain data.
	"SourceTurnOvers", carried, "",
	"Label", carried, "",
	"At", carried, "",
	"ControllerTurnOnly", carried, "",
	// ADR 0059 Decision 8: the binding to one extra turn.
	"OnExtraTurn", carried, "",
	// ADR 0188 Decision 5: the binding to one phase of one turn.
	"OnPhaseID", carried, "",
	"OnSeq", carried, "",
	"TurnOf", carried, "",
	"CreatedSeq", carried, "",
	// "On your next turn" (Kav Landseeker): AfterThisTurn is the input
	// half, turned into NotBeforeSeq and cleared as the trigger is
	// scheduled, so it is never stored; NotBeforeSeq is plain data.
	"AfterThisTurn", rebuilt, "input only: ScheduleDelayedTriggerForEffect stamps NotBeforeSeq from it and clears it before the trigger is stored",
	"NotBeforeSeq", carried, "",
	"Cards", carried, "",
	// #663's event condition. The data half comes back so a restored
	// game still knows WHAT was owed and until when.
	"On", carried, "",
	"Duration", carried, "",

	// ADR 0041 phase 3, tier 2 (#1497): what the trigger does and
	// which event fires it are registered KEYS plus plain params, so the
	// whole trigger is carried. ContinuationCensus.DelayedTriggerEffects
	// is retired for every real path.
	"Body", carried, "",
	"Params", carried, "",
	"Condition", carried, "",
	"CondParams", carried, "",
	"OptionalQuestion", carried, "",
	// #1729, CR 610.3: an "until" return is a record in this queue.
	"Until", carried, "",
	"UntilLeaves", carried, "",
	"Due", carried, "",
	"UntilThen", carried, "",
	"UntilThenLabel", carried, "",
	"Repeats", carried, "", // #2169, CR 603.7b
	"OncePerBatch", carried, "", // #3172, CR 603.2c
	"ThroughCleanup", carried, "", // #4462, Stolen Uniform: kept past the cleanup sweep
	"ManaTapSubtype", carried, "", // #2169, CR 605.1b
	"ManaAdds", carried, "",
	"ManaTapControllerOnly", carried, "", // #3504, CR 605.1b
	"CopiesSpell", carried, "", // #6141, CR 702.50a: epic's spell record
	"WhileExiled", carried, "", // #6221, CR 603.4: "if that card is exiled" (delayed_recast.go)
	"PayToCancel", carried, "", // #6220: "unless they pay {N} before that step"
)

var pendingChoiceFields = plan(
	"ID", carried, "",
	"Kind", carried, "",
	"Chooser", carried, "",
	"FromPlayer", carried, "",
	"Count", carried, "",
	"Source", carried, "",
	"Reason", carried, "",
	"CoinAllowStop", carried, "",
	"CoinCount", carried, "",
	"CoinMaxUsefulWins", carried, "",
	"CoinWins", carried, "",
	"ColorOptions", carried, "",
	"ColorPurpose", carried, "",
	// #6146: "the color or colors of your choice" answers a set.
	"ColorMulti", carried, "",
	// ADR 0102: an entry_controller prompt's purpose, carried beside
	// ColorPurpose for the same reason.
	"ControlPurpose", carried, "",
	// Added by the mana pipeline (#352/#356). A restricted mana token
	// is game state that survives undo — clone.go deep-copies it at
	// clone.go:135 — so the snapshot must carry it too, or a restored
	// game would let the player spend restricted mana on anything.
	"ManaRestrictions", carried, "",
	"ManaSourceKinds", carried, "",
	// #1547: the spend riders the pick's token will carry (Cavern of
	// Souls' "that spell can't be countered"). Without it a restored
	// pick mints mana that does nothing when it is spent.
	"ManaRiders", carried, "",
	// #742: how many tokens each colour of a one-pick-N-mana choice
	// mints (Gilded Lotus). Without it a restored pick adds one.
	"ManaAmounts", carried, "",
	"ManaDifferent", carried, "",
	"ManaChosen", carried, "",
	"ManaLabel", carried, "",
	"ManaSettled", carried, "",
	"ManaPicksLeft", carried, "",
	// #5644: the pick is a mana ability's output, and how much of that
	// ability's mana is already counted. A restored pick that lost them
	// would never announce EventManaAbilityResolved.
	"ManaAbilityRun", carried, "",
	"ManaAbilityAmount", carried, "",
	// #763: whether answering this pick is "a permanent was tapped for
	// mana" (CR 106.12a), which is what fires the triggered mana
	// abilities. A restored Birds pick that lost it would put the mana
	// in the pool and skip Wild Growth's {G}.
	"ManaTapped", carried, "",
	// The "becomes that color" rider of the pick's ability (Foraging
	// Wickermaw): a restored pick that lost it would leave the source
	// its old colour.
	"ManaRecolorsSource", carried, "",
	"ReplacementEffectIDs", carried, "",
	"DamageAssignment", carried, "",
	// #4289: a keyed MayPayX's "choose X" holds no frame, so its bounds are
	// written; since #4361 no pay_amount holds one.
	"DivideShield", carried, "#4361 S16: with the shields after it and the damage it lands (pendingChoiceSnapshot.DivideShield)",
	"PayAmount", carried, "",
	"MayPayX", carried, "",
	"PickNumber", carried, "",
	// #4294: a keyed number prompt's words, numbers and tokens-attacking
	// split. A pay_amount with one holds no frame either.
	"PickWords", carried, "",
	"PickNums", carried, "",
	"AttackSplit", carried, "",
	"NoLegalTarget", carried, "",
	// #2494: the resolving item a resolution-time "you may" asks about,
	// and what a "yes" trades for. Carried: the item rides the parked
	// tail, so the open question is a restore point.
	"OptionalItem", carried, "",
	"OptionalTradeFor", carried, "",
	"OptionalSubject", carried, "",
	// #2731: the row's "yes would not help" warning, computed as the
	// question was asked. Carried with the question it qualifies.
	"NoGain", carried, "",
	"PickTargetPlayers", carried, "",
	"PickTargetCards", carried, "",
	"PickTargetMin", carried, "",
	"PickTargetMax", carried, "",
	// #1196's CR 115.7 retarget prompt. Carried, and that is the
	// point of building it out of data: the prompt is a question
	// about an object already on the stack, so unlike every other
	// prompt in this family it holds no continuation and a game
	// paused on one is a restorable snapshot.
	"RetargetItem", carried, "",
	"RetargetPolicy", carried, "",
	"RetargetOptional", carried, "",
	"RetargetSlot", carried, "",
	"RetargetReason", carried, "",
	"RetargetNext", carried, "clone copies the uncommitted target prefix",
	// #1743: a pinned retarget's destination, which is what makes the
	// answer "which slot" rather than "where to".
	"RetargetTo", carried, "",
	"RetargetNewCreature", carried, "",
	"RetargetNewPlayer", carried, "",
	// #764 mode_pick. Carried for the same reason ChooseCards is:
	// the offered options ARE the prompt, and a restored game that
	// forgot them would put a question with no answers in front of a
	// seat. The bounds travel with them because the answer is
	// validated against them.
	"ModeOptionIndex", carried, "",
	"ModeOptionLabel", carried, "",
	"ModeMin", carried, "",
	"ModeMax", carried, "",
	"ModeRepeatable", carried, "",
	// S10-10: Far Out's widened prompt and the count without it.
	"ModeFarOut", carried, "",
	"ModePrintedMin", carried, "",
	"ModePrintedMax", carried, "",
	// ADR 0097: the used half of the offer and which restriction it
	// is — shown greyed by the picker, so carried with the offer.
	"ModeUsedIndex", carried, "",
	"ModeUsedLabel", carried, "",
	"ModeNotChosen", carried, "",
	// #5771: the caster an opponent's mode_pick is for.
	"ModePickFor", carried, "",
	"SacrificeOptions", carried, "",
	// ADR 0116: the revealed-hand pick's legal cards. Carried for the
	// same reason SacrificeOptions is — a restored game that forgot
	// them would let the chooser take a land with Thoughtseize.
	"DiscardOptions", carried, "",
	"CastPile", carried, "",
	"DiscardLabel", carried, "",
	// #2115: a revealed_hand_pick's variant. Carried for the same
	// reason: a restored pick that forgot them would discard what it
	// should exile, refuse "choose nothing", hide the graveyard, or
	// drop the rest of the card. PickThen is a key, not a closure.
	"PickDestination", carried, "",
	"PickOptional", carried, "",
	"PickUpTo", carried, "",
	"PickFromGraveyard", carried, "",
	"PickThen", carried, "",
	// Talara's Bane's toughness, read as the pick was raised: without
	// it a restored pick would gain nothing.
	"PickMeasures", carried, "",
	"PickSlots", carried, "",
	// #3516: the source object a PickExile pick links its exiled card to
	// (Null Summoner): a restored pick that forgot it would exile the
	// card unlinked, and no standing permission could ever name it.
	"PickExiledWith", carried, "",
	"CopyOptions", carried, "",
	// ADR 0160: a copy_target prompt that exchanges text boxes. Carried
	// with CopyOptions; only the wording reads it.
	"ExchangesText", carried, "",
	"CopyUse", carried, "",
	// ADR 0160's 2026-10-15 amendment: the creature types a
	// choose_creature_type prompt refuses.
	"ExcludedTypes", carried, "",
	// #1997: Null Chamber's second card name and its basic-land bar.
	"SecondName", carried, "",
	"NotBasicLandName", carried, "",
	// #6097: Psychic Paper's "a creature card name".
	"CreatureCardName", carried, "",
	"NonlandCardName", carried, "",
	"OracleCardName", carried, "",
	"ManaRainbow", carried, "",
	"ManaLifeLoss", carried, "",
	// S82 GAP8 seam S8-03: a card-name prompt's closed vocabulary.
	"NameVocabulary", carried, "",
	"WordVocabulary", carried, "",
	"WordMin", carried, "",
	"WordMax", carried, "",
	"WordExclude", carried, "",
	"GuessShown", carried, "",
	"WordCovered", carried, "",
	"ScryCards", carried, "",
	"LibraryPlacement", carried, "",
	"LibraryTopCount", carried, "",
	"LibraryTopDepth", carried, "",
	"TriggerOrderIDs", carried, "",
	// #3015: the sentence under "Order your triggers". A restored
	// prompt reads as the live one did.
	"TriggerOrderWhy", carried, "",
	"PayCost", carried, "",
	// #997: the step a pay-or-else prompt has to be answered in
	// (Stasis, Pact of Negation, cumulative upkeep). Carried so a
	// restored game gates exactly as the live one did; clone.go gets
	// it from the value copy every PendingChoice starts from.
	"OwedInStep", carried, "",
	// #951: the object on the stack a counter-unless-pays prompt is
	// about. Carried for the same reason — the gate re-reads it, so a
	// restored game that forgot it would let the guarded spell resolve
	// for free, which is the bug the field exists to stop.
	"GuardsStackItem", carried, "",
	"SearchCards", carried, "",
	"SearchGraveyardCards", carried, "",
	"SearchHandCards", carried, "",
	// S9-13: the bottom card as the search began, which a reverse
	// miracle (Sunimret) reads for as long as the search is open.
	"SearchLibraryBottom", carried, "",
	// S10-17: the permanents a card shuffled in mid-search may be, judged
	// as the search opened; read for as long as it is open.
	"SearchAdmitsShuffled", carried, "",
	"SearchMax", carried, "",
	"SearchMin", carried, "",
	// S28 cascade: which card the "you may cast it without paying
	// its mana cost" prompt is offering. Carried for the same reason
	// SacrificeOptions is — the prompt is meaningless without it, and
	// a restored game that forgot it would render an offer about
	// nothing.
	"MayCastCard", carried, "",
	// ADR 0099: the rule the may_cast is asked under, so a restored
	// prompt words itself the same way.
	"MayCastKeyword", carried, "",
	// S82 #5458: "casts it … if able" — a restored prompt still refuses
	// the decline while a cast exists.
	"MustCast", carried, "",
	// The chained-choice prompts (chained_choice.go). The labels are
	// the card's own words for the two branches and the candidate set
	// / bounds are what the enumerator reads to offer legal answers —
	// all of it is the prompt, and a restored game that forgot any of
	// it would render a question nobody can answer.
	"AcceptLabel", carried, "",
	"LifeCost", carried, "",
	"PoisonCost", carried, "",
	"DeclineEndsLoop", carried, "",
	"AcceptKeepsCard", carried, "",
	"AcceptShufflesOrderedTop", carried, "",
	"AcceptDraws", carried, "",
	"AcceptMills", carried, "",
	"AcceptTaps", carried, "",
	"DeclineTokens", carried, "",
	"AcceptCounters", carried, "",
	"AcceptSacrifices", carried, "",
	"AcceptSacrificeCount", carried, "",
	"AcceptExilesHand", carried, "",
	"DeclineDraws", carried, "",
	"DeclineLabel", carried, "",
	"ChooseCards", carried, "",
	"ChooseMin", carried, "",
	"CollectionSuggestions", carried, "",
	// #4256: a keyed collection pick's filter word; its key rides
	// PickThen.
	"PickMatchArg", carried, "",
	// #4291: a keyed choose_cards pick's live-zone re-check.
	"ChooseLiveZone", carried, "",
	// #5458: its any-owner widening (Dermotaxi's "from a graveyard").
	"ChooseAnyOwner", carried, "",
	// #4264: a keyed pay-unless's non-mana payment.
	"PayActionClause", carried, "",
	// #6189: the mana spend purpose a cumulative upkeep's prompt pays
	// under, so Snowfall's upkeep-only mana still funds it after a
	// restore.
	"PaySpendPurpose", carried, "",
	// #4264: the item that queued a keyed pay-unless or any-player
	// prompt, as the data a branch reads off it.
	"Asked", carried, "",
	// #4264: a keyed pay-unless's waterbend clause, as its kind and extra.
	"PayTap", carried, "",
	// #4264: the objects, with their epochs, a keyed pay-unless or
	// any-player prompt's branches are handed.
	"OptionObjects", carried, "",
	"ChooseMax", carried, "",
	"ChoosePlayers", carried, "",
	"ChooseSuggested", carried, "",
	// #2680: where a choose_cards prompt sends what it names — the
	// bot prices a put onto the battlefield by it, so a restored
	// prompt that forgot it would be priced as a discard.
	"ChooseDestination", carried, "",
	// #568's option pick: the branches of "choose one of the
	// following", carried for the same reason ChooseCards is — the
	// options ARE the prompt, and a restored game that forgot them
	// would put a question with no answers in front of a seat.
	"PickOptions", carried, "",
	// #2854: the IDs a keyed option pick's continuation is handed
	// (its key is PickThen). Carried because they are half the
	// continuation: a restored prompt that forgot them would answer
	// about nothing.
	"OptionCarry", carried, "",
	// #6715: the permanent the option pick asks about, projected as the
	// prompt's subject.
	"OptionSubject", carried, "",
	"PayCauseController", carried, "",
	"PayCauseItem", carried, "",
	"PayCauseTriggered", carried, "",
	// ADR 0146: a ballot's vote so far. Carried because it is the
	// vote: a restored ballot that forgot it would be an option pick
	// whose answer counts for nothing.
	"CouncilVote", carried, "",
	// ADR 0188 Decision 12: the which-skip question's plain data.
	"TurnSkipOrder", carried, "",
	"AnyPlayerOffer", carried, "",
	// ADR 0150 §4, #4294: an assist helper's prompt, with the cast it
	// re-runs as data.
	"Assist", carried, "",
	// #804's CR 732 shortcut prompt. Carried for the reason
	// LoopNotice is: the key is the only way back to the run the
	// answer is about, and a restored game that forgot it would put a
	// question about nothing in front of the loop's controller — or,
	// worse, take an answer and attach the allowance to no run at all,
	// which is a table that starts spinning again.
	"LoopShortcutKey", carried, "",
	"LoopShortcutCount", carried, "",
	"LoopShortcutRepeat", carried, "",

	"replacementResume", dropped, "continuation frame: written as data when its event holds no closure (#4253, pendingChoices[].replacementResume, replacement_resume_keyed.go), otherwise counted in ContinuationCensus.ChoiceResumeFrames",
	"costCommanderResume", carried, "a parked cost announcement (#1397), as Parked (#4361 S13, parked_announcement.go; its marker rides PickThen)",
	"opponentTargetResume", carried, "#2055: a parked cast or activation waiting on an opponent's target, as Parked (#4361 S13, parked_announcement.go; a pick_target's marker rides PickThen, an option pick's key is its own)",
	// #4361 S14b: carried since a trigger's target walk is written.
	"PickTargetFor", carried, "",
	"PickTargetHarmful", carried, "",
	"PickTargetBeneficial", carried, "",
	"modePickResume", dropped, "continuation frame: written as data with its ability as a catalog row ref (#4361 S14a, pendingChoices[].triggerFrame, trigger_frame_keyed.go); a trigger with no catalog row is counted in ContinuationCensus.ChoiceResumeFrames",
	"pickTargetResume", dropped, "continuation frame: written as data with its ability as a catalog row ref and the walk's answers and fixed amounts (#4361 S14b, pendingChoices[].targetWalk, trigger_frame_keyed.go); a trigger with no catalog row, or whose TargetsFrom reads the board, is counted in ContinuationCensus.ChoiceResumeFrames",
	"copyResume", dropped, "continuation frame: written as data with its item through the stack-item mirror and its steps listed again from the item (#4361 S15, pendingChoices[].copyWalk, copy_walk_keyed.go); an item the mirror cannot write whole is counted in ContinuationCensus.ChoiceResumeFrames",
	"triggerResume", dropped, "continuation frame: written as data with its ability as a catalog row ref (#4361 S14a, pendingChoices[].triggerFrame, trigger_frame_keyed.go); a trigger with no catalog row is counted in ContinuationCensus.ChoiceResumeFrames",
	"triggerExtra", dropped, "continuation frame: written as data with its ability as a catalog row ref (S11-05, pendingChoices[].triggerExtra, trigger_tap_ask.go); a trigger with no catalog row is counted in ContinuationCensus.ChoiceResumeFrames",
	"searchResume", carried, "#4253 slice 5: a library search's frame, as SearchPrompt (its marker rides PickThen); data only since #4361 S4, so never counted",
	"pickTail", carried, "#4253 slice 8: a keyed choose_cards pick's tail, as PickTail",
	"scryThen", carried, "#4253 slice 3: a look-at's keyed then, as ScryThen (its key rides PickThen)",
	"nameThen", carried, "#4253 slice 10c: a resolution-time card-name prompt's keyed then, as NameThen (its key rides PickThen)",
	"sourceShield", carried, "#4253 slice 10c: a choose_source prompt's shield, redirection or multiplier, as SourceShield (its continuation's key rides PickThen)",
	"libraryOrderKeyed", carried, "#4301: an ordering prompt's keyed then, as LibraryOrder (its key rides PickThen)",
	"dice", carried, "#4307: a paused dice roll, as DiceRoll (its prompt's key rides PickThen)",
	"midResolution", carried, "",
	"AutoAnswerKey", carried, "",
	"AutoAnswerCard", carried, "",
	"AutoAnswerPrompt", carried, "",
	"AskedByHand", carried, "",
	"private", carried, "ADR 0133, #4298: an opening-hand offer is keyed, so it is written to a restore point and must stay private to its chooser after it; as Private",
	"promptRun", carried, "the id of the prompted run this prompt is one leg of — a sacrifice (#1019), a discard (#1027) or one of the three resolution-time picks (#1214); written as pendingChoices[].promptRun since #4290, so a leg of a keyed run settles the restored run",
	"ordered", carried, "a keyed ordered collection's state (ADR 0175, #4290): the seats still to ask, the picks so far and the registered continuation with its data; written as pendingChoices[].ordered, so a table waiting on a seat of the collection is a restore point",
)

// driftPlans is every domain type the snapshot touches, paired with the
// plan that classifies its fields.
//
// ONE list, because three tests walk it: the drift guard below, the
// dropped-field census check under it, and the `carried` enforcement in
// snapshot_carried_test.go. A domain type added to one list and not the
// others is exactly the drift this file exists to stop — and the third
// of those tests fails until a new type has a probe, so a plan cannot
// arrive with nothing checking its promises.
var driftPlans = []struct {
	sample any
	plan   fieldPlan
}{
	{Game{}, gameFields},
	{Card{}, cardFields},
	{Player{}, playerFields},
	{Zone{}, zoneFields},
	{StackItem{}, stackItemFields},
	{DelayedTrigger{}, delayedTriggerFields},
	{PendingChoice{}, pendingChoiceFields},
	{ScopedEffect{}, scopedEffectFields},
}

// driftPlanName is the type name a plan is keyed and reported under.
func driftPlanName(sample any) string { return reflect.TypeOf(sample).Name() }

// TestSnapshotCoversEveryDomainField is the drift guard.
func TestSnapshotCoversEveryDomainField(t *testing.T) {
	for _, tc := range driftPlans {
		rt := reflect.TypeOf(tc.sample)
		t.Run(rt.Name(), func(t *testing.T) {
			live := map[string]bool{}
			for i := 0; i < rt.NumField(); i++ {
				name := rt.Field(i).Name
				live[name] = true
				if _, ok := tc.plan[name]; !ok {
					t.Errorf(`%s.%s is not classified.

A field was added to the domain type and the snapshot does not know
about it, so it will NOT survive a deploy. Decide which it is and add
it to %sFields in snapshot_drift_test.go:

  carried  — add it to the mirror in snapshot.go (capture AND restore)
  rebuilt  — the restoring binary reconstructs it; say how
  dropped  — it cannot be carried; make sure ContinuationCensus
             counts it, or say why it is not game state

Consider whether clone.go needs it too — an undo has the same
problem.`, rt.Name(), name, strings.ToLower(rt.Name()[:1])+rt.Name()[1:])
				}
			}
			// A plan entry with no matching field is stale — the
			// field was renamed or removed.
			var stale []string
			for name := range tc.plan {
				if !live[name] {
					stale = append(stale, name)
				}
			}
			sort.Strings(stale)
			for _, name := range stale {
				t.Errorf("%sFields lists %q, which no longer exists on %s — remove it",
					strings.ToLower(rt.Name()[:1])+rt.Name()[1:], name, rt.Name())
			}
		})
	}
}

// TestDroppedFieldsAreAllCensused ties the `dropped` disposition to
// something enforceable: every dropped field's reason must name the
// census counter that accounts for it, or explicitly say it is not
// game state. Without this the `dropped` bucket would be a place to
// quietly lose things.
func TestDroppedFieldsAreAllCensused(t *testing.T) {
	all := map[string]fieldPlan{}
	for _, tc := range driftPlans {
		all[driftPlanName(tc.sample)] = tc.plan
	}
	censusFields := map[string]bool{}
	ct := reflect.TypeOf(ContinuationCensus{})
	for i := 0; i < ct.NumField(); i++ {
		censusFields[ct.Field(i).Name] = true
	}

	for typeName, p := range all {
		for field, d := range p {
			if d.how != dropped {
				continue
			}
			if d.reason == "" {
				t.Errorf("%s.%s is dropped with no reason", typeName, field)
				continue
			}
			// Either it names a census counter, or it declares
			// itself not-game-state.
			named := false
			for c := range censusFields {
				if strings.Contains(d.reason, "ContinuationCensus."+c) {
					named = true
					break
				}
			}
			notState := strings.Contains(d.reason, "not game state") ||
				strings.Contains(d.reason, "test-only") ||
				strings.Contains(d.reason, "always empty") ||
				strings.Contains(d.reason, "restores empty")
			if !named && !notState {
				t.Errorf(`%s.%s is dropped but its reason neither names a
ContinuationCensus counter nor declares the field to be outside game
state. reason = %q

A dropped field that nothing counts is state the server loses without
telling anyone.`, typeName, field, d.reason)
			}
		}
	}
}

// TestEmbeddedDomainTypesStayPureData guards the types snapshot.go
// embeds BY VALUE instead of mirroring (Event, Turn, Vote, ...). That
// shortcut is only safe while they hold no funcs and no unexported
// fields; encoding/json refuses the first and silently skips the
// second. Marshalling each one catches a func immediately, and the
// reflection walk catches an unexported field.
func TestEmbeddedDomainTypesStayPureData(t *testing.T) {
	samples := []any{
		Event{}, Turn{}, Vote{}, TargetRef{}, ManaToken{},
		LifeChange{}, Characteristic{}, CastTally{},
		// ADR 0155: Characteristic.BorrowedAbilities, carried with the
		// rest of the last-known characteristic beside GrantedAbilities.
		// Each entry names a catalog row; a closure (the borrow's
		// Lenders) or an unexported field here would vanish on restore.
		GrantedAbility{}, BorrowedAbility{},
		// Event.CombatStep and DamageAssignmentFrame.CombatStep (#187)
		// are carried through these two with no plan entry; their zero
		// value "" is right for a file written before them, so no
		// schema bump (combat_step_snapshot_test.go).
		DamageAssignmentFrame{}, ManaPool{},
		// ADR 0193: the snapshot embeds the demonstrated loop by value.
		LoopRecording{}, LoopStep{}, LoopSignature{}, LoopTotals{}, LoopProposal{},
		// Player.CastPermissions is one of these: PlayerSnapshot holds
		// []CastPermission by value, so the type's fields never reach
		// playerFields and a func or an unexported field added to it
		// would vanish across a restart with nothing complaining.
		// Listed from S32, when the permission started carrying a face
		// and stopped being a type nobody ever extends; ADR 0066 made
		// the guard load-bearing, because the whole reason a granted
		// permission is a struct of flags rather than a predicate is
		// that it has to survive this check.
		CastPermission{},
		// ADR 0121 §1: the opening roll is embedded by value.
		OpeningRoll{}, OpeningRollRound{}, OpeningRollDie{},
		// ADR 0222 §3: the match's finished games and its sideboarding
		// window are embedded by value.
		Match{}, MatchDeck{}, MatchGame{}, MatchBetween{},
	}
	for _, s := range samples {
		rt := reflect.TypeOf(s)
		t.Run(rt.Name(), func(t *testing.T) {
			if _, err := json.Marshal(s); err != nil {
				t.Fatalf(`%s is embedded by value in GameSnapshot but no
longer marshals: %v

Either remove the func field, or give the type an explicit mirror in
snapshot.go the way StackItem and PendingChoice have.`, rt.Name(), err)
			}
			if rt.Kind() != reflect.Struct {
				return
			}
			for i := 0; i < rt.NumField(); i++ {
				f := rt.Field(i)
				if f.PkgPath != "" {
					t.Errorf(`%s.%s is unexported, but %s is embedded by value
in GameSnapshot — encoding/json will skip the field and it will vanish
across a restart. Give %s an explicit mirror in snapshot.go.`,
						rt.Name(), f.Name, rt.Name(), rt.Name())
				}
			}
		})
	}
}

// TestSnapshotMirrorsHaveNoFuncs proves the snapshot types themselves
// are serialisable all the way down — a func reaching a mirror struct
// would make json.Marshal fail at runtime, in production, on the
// write path, for one unlucky game.
func TestSnapshotMirrorsHaveNoFuncs(t *testing.T) {
	var walk func(rt reflect.Type, path string, seen map[reflect.Type]bool)
	walk = func(rt reflect.Type, path string, seen map[reflect.Type]bool) {
		if seen[rt] {
			return
		}
		seen[rt] = true
		switch rt.Kind() {
		case reflect.Func, reflect.Chan, reflect.UnsafePointer:
			t.Errorf("%s is a %s — GameSnapshot must be serialisable all the way down", path, rt.Kind())
		case reflect.Pointer, reflect.Slice, reflect.Array:
			walk(rt.Elem(), path+"[]", seen)
		case reflect.Map:
			walk(rt.Key(), path+"{key}", seen)
			walk(rt.Elem(), path+"{}", seen)
		case reflect.Struct:
			for i := 0; i < rt.NumField(); i++ {
				f := rt.Field(i)
				if f.PkgPath != "" && rt != reflect.TypeOf(GameSnapshot{}) {
					// Unexported fields inside embedded stdlib types
					// (time.Time) are fine — they marshal via
					// MarshalJSON. Only flag our own.
					if !strings.HasPrefix(rt.PkgPath(), "github.com/krakenhavoc") {
						continue
					}
				}
				walk(f.Type, fmt.Sprintf("%s.%s", path, f.Name), seen)
			}
		}
	}
	// time.Time and uuid.UUID marshal via interfaces; skip their
	// internals.
	seen := map[reflect.Type]bool{}
	walk(reflect.TypeOf(GameSnapshot{}), "GameSnapshot", seen)

	// And prove it for real, not just structurally.
	if _, err := json.Marshal(GameSnapshot{}); err != nil {
		t.Errorf("zero GameSnapshot does not marshal: %v", err)
	}
}
