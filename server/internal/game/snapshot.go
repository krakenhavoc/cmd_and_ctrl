package game

// snapshot.go gives Game a SERIALISABLE deep copy — the on-disk twin
// of clone.go's in-memory one — so that a game survives the process
// that was hosting it. Deploying new server code should cost the
// table a page refresh, not the game.
//
// Why not reuse the existing dump? Every Apply already writes
// <dumpDir>/games/<id>.json, but that file holds a protocol.GameView:
// a redacted, denormalised projection built for a browser. It cannot
// reconstruct a *Game and was never meant to. This is the domain
// type, written whole.
//
// Why not replay the action log? Replay re-derives state by RUNNING
// THE CODE. The entire point of persisting is to deploy changed code,
// and changed card logic makes a replay diverge from the game the
// players were actually in. Sound for crash recovery on an identical
// binary; useless across the version boundary that motivates this.
// So: state, not derivation.
//
// clone.go is the checklist. Every field cloneLocked copies is a
// field this file must carry, and snapshot_drift_test.go fails the
// build when the domain grows a field neither of them knows about.
//
// ---------------------------------------------------------------
// WHAT DOES NOT SURVIVE, AND WHY
//
// Parts of a live game are Go function pointers, not data:
//
//   - StackItem.Effect — what an ability does when it resolves
//   - StackItem.targetSpec — the clause its targets were legal under
//   - DelayedTrigger.Effect — "at the beginning of the next end step"
//   - PendingChoice's six resume frames — a paused
//     game literally holds the rest of the effect as a continuation
//   - (RETIRED by ADR 0041 phase 3 tier 3b: Gingerbrute's and Fog's
//     block rules and replacements are both ScopedEffect records now)
//   - Card.ManaAbilities / ActivatedAbilities, when an ability
//     closure was stamped onto the INSTANCE and the catalog cannot
//     hand it back. #521 emptied the large and ordinary case of
//     this: a token template's abilities are registered under a
//     synthetic token key (game/token_key.go) and re-derived like a
//     printed card's, so a Treasure on the battlefield no longer
//     holds every restore point in the game open.
//
// Some of those are re-derivable, because the closure was looked up
// from the card catalog by oracle ID in the first place, and the
// catalog is code — it is rebuilt when the new binary starts. Restore
// re-runs those lookups (see rehydrate* below).
//
// The rest are genuinely lost. Making them data-driven is the next
// phase of this work, and the codebase is already drifting that way:
// the S19/S20/S22 resume frames are named structs carrying mostly
// data, with a single Build/Then closure left at the bottom.
//
// Until then Snapshot does not pretend. It takes a CENSUS of every
// continuation it could not represent, and a snapshot with a
// non-empty census is not a restore point. Writers keep the last
// snapshot whose census WAS empty, so a restart rewinds the table to
// its most recent continuation-free state rather than resurrecting it
// wrong. That is the "roll back to a clean boundary" simplification,
// stated in full and enforced by a predicate instead of a comment.

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"
)

// SnapshotSchemaVersion is the on-disk shape of GameSnapshot. Bump it
// whenever a change to the snapshot types would make an older file
// decode into a game that is subtly wrong — a renamed field, a
// changed unit, a semantic shift in an existing field. Adding a field
// that zero-values correctly does NOT need a bump.
//
// Neither does adding a field whose zero value is wrong for older
// files, when restore can tell the field is ABSENT (not merely false)
// and recompute it from printed data the new binary has. That is a
// backfill, and it has to say where its answer comes from and what it
// cannot know. Card.VariableToughness is the one such field; see
// snapshot_backfill.go.
//
// The OTHER direction is also a reason to bump, and it is why v2
// exists (#623, ADR 0064 Decision 7): emblems are additive and
// restore correctly from a v1 file, but a v1 BINARY reading a v2 file
// would restore a game with the emblems silently missing. There is no
// per-field way to say "refuse this file if you don't know what an
// emblem is", so the version is it. checkSchema already refuses a
// file newer than the reader (ErrSchemaTooNew); the bump is what
// makes it fire. The cost is that a pre-emblem binary refuses EVERY
// post-emblem restore point, emblem or not.
//
// v3 is #945: a stored game.CastPermission carried its own window as
// `untilTurn` / `whileInZone`, and now carries ADR 0063's
// `duration` object instead. A v2 file decodes into the zero
// Duration, which reads as "until end of turn, unstamped" — so every
// granted permission in a restored pre-v3 game would lapse at the
// next cleanup step, including the airbend and warp grants that
// should have lasted for as long as the card stayed in exile. That is
// a semantic shift in an existing field, which is exactly what this
// constant is for.
//
// v4 is #1032 (ADR 0075): the table's configuration moved from the
// single `undoLimit` field into the `settings` object. A v3 file has
// no `settings` key, and its zero value is not a table anyone set up:
// StartingLife and CommanderDamage 0, and an UndoLimit of 0 that the
// v3 binary's Start would have rewritten to the default. So a pre-v4
// file is migrated ONCE, by version, in migrateLegacySettings — and a
// v4 file is restored as written, which is what lets a deliberate
// "no undos" survive a restore. The other direction needs the bump
// too: a v3 binary reading a v4 file would drop every setting.
//
// v5 is #521, and it is the EMBLEM shape of the argument rather than
// the Treasure one. The new `tokenKey` on a card is additive and
// zero-values correctly in the direction that usually matters: a v4
// file has no key, restore reads none, and the card comes back
// exactly as a v4 binary would have restored it. What forces the
// bump is the other direction. Before this change a board holding a
// live token was censused and never written as a restore point at
// all, so no file a v4 binary could be handed contained one; after
// it, restore points full of Treasures, Food and Clues are the
// normal output. A v4 binary reading one would drop the key it does
// not know about and restore those tokens as blank artifacts —
// silently, with a Treasure that no longer taps for mana and a Food
// nobody can eat. There is no per-field way to say "refuse this file
// if you do not know what a token key is", so the version is it, and
// the cost is the one v2 accepted: a pre-#521 binary refuses every
// post-#521 restore point, tokens or not, rather than restoring one
// wrong.
//
// v6 is #1199 (ADR 0084), and it is the emblem shape of the argument
// again rather than the Treasure one. The new `phasedOut` holding
// slice zero-values correctly in the direction that usually matters: a
// v5 file has no key, restore reads none, and a game in which nothing
// was phased out comes back exactly as a v5 binary would have restored
// it. What forces the bump is the other direction. A v5 binary handed
// a v6 file would drop the key it does not know about and restore the
// game with somebody's WHOLE BOARD silently gone — Teferi's Protection
// is four permanents on a light board and twenty on a heavy one, and
// none of them would be anywhere. There is no per-field way to say
// "refuse this file if you do not know what phasing is", so the
// version is it, and the cost is the one v2 and v5 accepted.
//
// v7 is #1497 (ADR 0041 phase 3), and it is the emblem shape of the
// argument once more. `scopedEffects` is new and zero-values correctly
// for every older file: a v6 restore point never held a live scoped
// continuous effect, because the census kept every one of them out.
// What forces the bump is the other direction. A v6 binary handed a v7
// file would drop the key it does not know and restore an earthbent
// land as a plain land, an Agent of Treachery's theft as nothing — and
// v7 files hold these routinely, because making them restore points is
// the whole change. v7 also READS the tier-2 keys (`body` and
// `condition` on a delayed trigger, `body` on a stack item) before any
// binary writes them, and refuses a file naming an effect key it
// cannot interpret (ErrUnknownEffectKey) — which is what lets the mod
// vocabulary and, later, the effect bodies grow within v7 without a
// bump each (ADR 0041 P4). The refusal covers every way a newer v7
// vocabulary can appear in a scoped effect, so each is additive within
// v7: a mod KIND, a duration KIND or CONDITION (bare ints on disk,
// checked against DurationKind.Known / DurationCondition.Known), and a
// JSON FIELD on the record, an affected member, a mod or its duration
// (unknownScopedEffectFields, which encoding/json would otherwise drop
// in silence). Anything else about a scoped effect that would change
// what an older v7 file means — a kind whose meaning changes, a field
// repurposed — is a new kind or a bump, never an edit.
//
// THE COMPATIBILITY RULE, and what enforces it (#522, ADR 0044
// decision 7). The paragraphs above are the judgement; these are the
// tests that make somebody exercise it.
//
//   - Within a version, changes are ADDITIVE ONLY: a new key whose zero
//     value is right for every older file AND whose absence a binary
//     from before it can live with (the other direction — v2, v5 and
//     v6 were all bumps for that half alone). Nothing else is.
//   - A key renamed, removed or retyped, a unit changed, or an existing
//     key given a new meaning FORCES A BUMP. So does an additive change
//     that fails either half of the line above.
//   - testdata/snapshot_shape/v<N>.txt records the on-disk shape of this
//     version, every JSON path and its type, derived by reflection.
//     TestSnapshotShapeIsRecorded fails on any difference. An additive
//     one is recorded in the SAME change by re-running with
//     -update-shape; a non-additive one cannot be recorded at all under
//     the old number — -update-shape refuses — so it has to come with a
//     bump, which writes v<N+1>.txt and freezes v<N>.txt.
//   - testdata/snapshots/v<N>/ is a frozen set of restore points written
//     by the binary that introduced version N, and testdata/snapshots/
//     real/ holds scrubbed ones copied off cmd-dev. FIXTURES ARE NEVER
//     EDITED OR REGENERATED; a bump adds a directory
//     (TestWriteSnapshotCorpus) and every older one stays. On every CI
//     run the corpus test in internal/cards/effects restores each
//     fixture strictly and fails if any key or value in it is missing
//     from a fresh capture of the restored game — which is exactly what
//     a rename looks like to yesterday's file. A bump that migrates an
//     old shape lists the migrated paths in that test's
//     corpusMigrations; nothing else excuses a difference.
//   - A card whose catalog entry lost abilities between the writing and
//     the reading binary is not a schema question at all: restore flags
//     it and reports it (abilityShortfallOf), and the corpus fails on it.
//
// docs/snapshots.md has the commands.
//
// Restore REFUSES anything it does not recognise rather than guessing.
// See ErrSchemaTooNew / ErrSchemaUnsupported and ADR 0041 for the
// version-skew policy this implements.
// v8 carries a related retarget walk's uncommitted prefix. A v7 binary
// would drop it and answer the next prompt against the original pair,
// silently restoring different targets. It also carries the completed-draw
// step tally and copiable permanent LKI; older draw tallies are reconstructed
// from the recorded step boundary. A v7 reader cannot interpret these rules.
//
// v9 is #3041, and it is the emblem shape of the argument again. A
// mana token (in a pool, a payment record or a permanent's provenance)
// is now a RUN, with a `count` key for how many identical mana it
// stands for. A v8 file has no key, reads as one mana per token, and
// restores exactly as it did, so no migration is needed. What forces
// the bump is the other direction: a v8 binary handed a v9 file would
// drop the key and restore a pool of a million {G} as one {G}.
const SnapshotSchemaVersion = 9

// settingsSchemaVersion is the first schema that carries
// GameSnapshot.Settings. Older files are migrated from UndoLimit.
const settingsSchemaVersion = 4

// minRestorableSchema is the oldest schema Restore still understands.
// Raise it only when carrying a migration forward stops being worth
// the code; every game written at a lower version becomes
// unrestorable the moment you do, so raise it deliberately.
const minRestorableSchema = 1

var (
	// ErrSchemaTooNew means the file was written by a NEWER server
	// than the one reading it — a rollback, or a mixed-version
	// fleet. Never guess: the new binary may have changed what an
	// existing field means.
	ErrSchemaTooNew = errors.New("game: snapshot schema is newer than this server understands")

	// ErrSchemaUnsupported means the file predates minRestorableSchema
	// and no migration path remains.
	ErrSchemaUnsupported = errors.New("game: snapshot schema is too old to restore")

	// ErrSnapshotNotRestorable is returned by RestoreStrict for a
	// snapshot whose continuation census is non-empty — it holds live
	// Go closures that this build cannot rebuild. See ContinuationCensus.
	ErrSnapshotNotRestorable = errors.New("game: snapshot holds continuations that cannot be rebuilt")

	// ErrUnknownEffectKey means the file names an effect key — a
	// ScopedEffect mod kind, or an ADR 0041 P2 body or condition key —
	// that this binary cannot interpret. Every key a binary writes is
	// one it registered, so this is the rollback case, and the answer
	// is ErrSchemaTooNew's: refuse, keep the file (ADR 0041 P4).
	ErrUnknownEffectKey = errors.New("game: snapshot names an effect this server cannot interpret")
)

// ---------------------------------------------------------------
// The snapshot types
//
// Types that are pure data (Event, Turn, Vote, TargetRef, ManaToken,
// LifeChange, Characteristic, CastTally, DamageAssignmentFrame) are
// embedded by value rather than mirrored. Mirroring them would double
// the drift surface for no benefit, and snapshot_drift_test.go proves
// they stay pure by marshalling them.
//
// Types carrying funcs or unexported fields get an explicit mirror,
// because encoding/json cannot see the one and refuses the other.
// ---------------------------------------------------------------

// GameSnapshot is a complete, serialisable *Game.
type GameSnapshot struct {
	Schema int `json:"schema"`

	// turnSeqPresent distinguishes a current pre-game snapshot (Seq is
	// present and zero) from a pre-ADR-0059 snapshot (Seq is absent).
	// Decode metadata only; not game state and never written.
	turnSeqPresent bool

	// unknownEffectFields lists JSON keys on a scopedEffects record, an
	// affected member, a mod or a duration — or on any delayed trigger's
	// or stack item's params, down through its filter and object — that
	// this binary's types do not have (#1497, #1568 reviews; ADR 0041 P4). encoding/json would drop
	// them silently; checkEffectKeys refuses them instead. Decode
	// metadata only; not game state and never written.
	unknownEffectFields []string

	// TakenAt is when the snapshot was captured, for operator
	// triage ("how stale is the restore point?"). Not game state.
	TakenAt time.Time `json:"takenAt"`

	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	State     State     `json:"state"`

	Seats []playerSnapshot `json:"seats"`

	Battlefield *zoneSnapshot `json:"battlefield"`
	Stack       *zoneSnapshot `json:"stack"`
	Exile       *zoneSnapshot `json:"exile"`

	// PhasedOut is the CR 702.26 holding slice (#1199, ADR 0084). Not
	// a zone in the CR 400 sense — see Game.PhasedOut — but a *Zone in
	// the code, so it snapshots and restores through the same two
	// helpers with no new mirror type and no new census counter:
	// there is nothing in it but plain Cards.
	PhasedOut *zoneSnapshot `json:"phasedOut,omitempty"`

	Turn          Turn `json:"turn"`
	MulligansOpen bool `json:"mulligansOpen"`
	// OpeningRoll is the open opening-roll window (ADR 0121 §1): its
	// rounds, every die with its seat, result and presser, and the
	// chooser. Pure data, additive within v7: absent on every file that
	// is not mid-roll. A binary from before it ignores the key and
	// finds an active game with empty hands and the mulligan open, a
	// table only the host can end (ADR 0121 §1, "Rollback"); a bump
	// would abandon every live game on rollback instead.
	OpeningRoll *OpeningRoll `json:"openingRoll,omitempty"`
	// PendingDealSeat is a deal waiting for a hidden agenda's name (ADR
	// 0227). Additive within the schema: absent on every file that is not
	// mid-agenda.
	PendingDealSeat *int      `json:"pendingDealSeat,omitempty"`
	Monarch         uuid.UUID `json:"monarch"`
	Initiative      uuid.UUID `json:"initiative"`
	// HeadChef is the head chef (S9-06). Additive within the schema:
	// absent on every file written before it and on every game without one.
	HeadChef uuid.UUID `json:"headChef,omitempty"`
	// DayNight is the day/night designation and the previous turn's
	// spell count (CR 731, ADR 0132). Additive within the current
	// schema, like OpeningRoll: absent on every file written before it
	// and on every game that never had a designation, which restores
	// as neither day nor night.
	DayNight *DayNightState `json:"dayNight,omitempty"`
	// Planechase is the Planechase option's state and planar cards
	// (CR 901, ADR 0216 §3): Game.Planechase, Game.PlanarDeck and
	// Game.PlanarFaceUp in one object. Additive within v9: absent on
	// every file written before it and on every table without the
	// option, which restores with no planar state at all.
	Planechase *planechaseSnapshot `json:"planechase,omitempty"`
	// UndoLimit is the pre-v4 home of the undo budget. Read only when
	// migrating an older file (migrateLegacySettings); a v4 capture
	// leaves it zero and it is omitted.
	UndoLimit int `json:"undoLimit,omitempty"`
	// Settings is the table's configuration (ADR 0075). Carried from
	// v4; see settingsSchemaVersion.
	Settings          TableSettings `json:"settings"`
	StartingSeat      int           `json:"startingSeat"`
	SplitSecondActive bool          `json:"splitSecondActive"`
	// TurnOrderReversed is Game.TurnOrderReversed (#6223). omitempty:
	// absent is the default order, so no schema bump.
	TurnOrderReversed bool `json:"turnOrderReversed,omitempty"`
	// NeighboursOutWinSource is Game.NeighboursOutWinSource (S8-16,
	// Team-Up!). omitempty: absent is "not in force", so no schema bump.
	NeighboursOutWinSource uuid.UUID `json:"neighboursOutWinSource,omitempty"`

	// Outcome is the result of an ended game (ADR 0057 Decision 5):
	// nil while active and for a table ended by End(). omitempty, so
	// no schema bump. A restore point is removed once a game ends, so
	// this matters for fixtures and forensics rather than restarts.
	Outcome *GameOutcome `json:"outcome,omitempty"`
	// ActiveSeatLeftPending is ADR 0057 Decision 3's deferred
	// departure of an active player who lost by an effect
	// mid-resolution, consumed by the next SBA loss pass.
	ActiveSeatLeftPending bool `json:"activeSeatLeftPending,omitempty"`
	// TurnChangePending is ADR 0188 Decision 12's turn change waiting on
	// its turn_skip_order question. Additive in v8: an older binary
	// refuses the file anyway, because the open prompt's kind is unknown
	// to it.
	TurnChangePending bool `json:"turnChangePending,omitempty"`
	// TurnEndPending is CR 724.1's deferred half (#2165): an effect
	// ended the turn, the stack is exiled, and the skip to the cleanup
	// step has not happened yet. omitempty, so no schema bump; an older
	// binary that drops it leaves the cursor where the effect found it
	// with nobody on priority until the next AdvanceStep, which is
	// weaker than the card and never stronger.
	TurnEndPending bool `json:"turnEndPending,omitempty"`
	// WallTimers are S7-27's real-time timers, each with its running time
	// so far rather than a clock reading (wall_clock.go). omitempty, so no
	// schema bump; an older binary drops them, and a card that asks after
	// a timer it cannot find treats it as never started.
	WallTimers []wallTimerSnapshot `json:"wallTimers,omitempty"`
	// RestartPending and RestartTail are CR 727's deferred halves
	// (#3856, ADR 0201): a restart waiting on its resolution's boundary,
	// and the new game's "then" waiting on the mulligans. Additive in
	// v9. An older binary that drops the tail begins the first turn
	// without the exempted cards, which stay in exile: weaker than the
	// card, never stronger.
	RestartPending *GameRestart `json:"restartPending,omitempty"`
	RestartTail    *GameRestart `json:"restartTail,omitempty"`
	// Match is Game.Match (ADR 0222 §3, match.go): the table's match.
	// Additive: absent on every Commander table and on every file
	// written before matches, which restore with no match, as they
	// played. A table between two games has State "between_games" and
	// its sideboarding window here, and restores into the window.
	Match *Match `json:"match,omitempty"`

	// StackMeta is a SLICE, not a map: map iteration order is
	// unspecified and the stack is ordered by Seq anyway. Sorted on
	// capture so two snapshots of the same state are byte-identical.
	StackMeta       []stackItemSnapshot      `json:"stackMeta,omitempty"`
	PendingTriggers []stackItemSnapshot      `json:"pendingTriggers,omitempty"`
	DelayedTriggers []delayedTriggerSnapshot `json:"delayedTriggers,omitempty"`

	// ExtraTurns / NextExtraRef are the CR 500.7 extra-turn queue (ADR
	// 0059 Decision 10). Pure data, additive within v7: an older binary
	// drops the queue, which loses the queued turns (weaker, never
	// stronger) until the next deploy.
	ExtraTurns   []ExtraTurn `json:"extraTurns,omitempty"`
	NextExtraRef int         `json:"nextExtraRef,omitempty"`

	// Teams is Game.Teams, each team's shared totals as of the last sync
	// (ADR 0248 §3). Additive within v9: absent means no teams.
	Teams []TeamTotals `json:"teams,omitempty"`

	// InfluenceSeats is Game.InfluenceSeats, the seats in the game as the
	// turn began at an Emperor table (CR 801.2c, ADR 0250 §3). Additive
	// within v9: absent means every seat still in the game, which is what
	// the engine reads before a turn has recorded it.
	InfluenceSeats SeatSet `json:"influenceSeats,omitempty"`

	// TurnPlan / NextPhaseID are the rest of the turn (ADR 0059
	// Decisions 3 and 10). Pure data, additive within v7. A file
	// without them (written before the plan, or by an older binary)
	// restores with the template's tail after the current step, which
	// is the only plan such a game can have had, and with the ordinals
	// and step/phase counts that walk implies
	// (derivePrePlanOrdinalsLocked). An older binary
	// reading a newer file drops them and loses any added phase still
	// to come: weaker, never stronger, until the next deploy.
	TurnPlan    []PlannedStep `json:"turnPlan,omitempty"`
	NextPhaseID int           `json:"nextPhaseId,omitempty"`

	// PhaseEffects are the rules effects waiting for one combat phase of
	// this turn (#5277, ADR 0188 Decision 13). Pure data, additive within
	// v9: their scope and mods are held to the same vocabulary as the live
	// records (checkEffectKeys), so a file naming one this binary cannot
	// read is refused. An older binary reading a newer file drops them,
	// and Bumi's added combat has no restriction (weaker, never stronger)
	// until the next deploy.
	PhaseEffects []PhaseEffect `json:"phaseEffects,omitempty"`

	// ScopedEffects is ADR 0041 phase 3's data-backed continuous
	// effects (scoped_effects.go, #1497): carried verbatim, because a
	// record holds nothing but data. v7.
	ScopedEffects []ScopedEffect `json:"scopedEffects,omitempty"`

	LoyaltyActivatedThisTurn map[uuid.UUID]bool        `json:"loyaltyActivatedThisTurn,omitempty"`
	SpellsCastThisTurn       map[uuid.UUID]CastTally   `json:"spellsCastThisTurn,omitempty"`
	ForetoldThisTurn         map[uuid.UUID]int         `json:"foretoldThisTurn,omitempty"`
	LandsPlayedThisTurn      map[uuid.UUID]int         `json:"landsPlayedThisTurn,omitempty"`
	ExtraLandDropsThisTurn   map[uuid.UUID]int         `json:"extraLandDropsThisTurn,omitempty"`
	DrawnThisStep            map[uuid.UUID]int         `json:"drawnThisStep,omitempty"`
	DrawnThisTurn            map[uuid.UUID][]uuid.UUID `json:"drawnThisTurn,omitempty"`
	TurnTally                TurnTally                 `json:"turnTally"`

	// DilemmasFacedThisTurn is Game.DilemmasFacedThisTurn (#4973).
	// Additive within v9: a file written before it restores with no
	// dilemmas faced this turn.
	DilemmasFacedThisTurn map[uuid.UUID]int `json:"dilemmasFacedThisTurn,omitempty"`

	// PilesOrGuessesThisTurn is Game.PilesOrGuessesThisTurn (#6175).
	// Additive within the version: a file written before it restores
	// with no pile or guess effect this turn.
	PilesOrGuessesThisTurn []uuid.UUID `json:"pilesOrGuessesThisTurn,omitempty"`

	// LoyaltyActivatedTwiceThisTurn is Game's (ADR 0145): the second
	// loyalty activation of a permanent that may make two. Additive.
	LoyaltyActivatedTwiceThisTurn map[uuid.UUID]bool `json:"loyaltyActivatedTwiceThisTurn,omitempty"`

	// LoyaltyExtraActivationsThisTurn and
	// LoyaltyExtraActivationsUsedThisTurn are Game's (#4191, ADR 0145
	// amendment 2026-10-21): The Chain Veil's grants per player, and the
	// grants each permanent has spent per player. Additive.
	LoyaltyExtraActivationsThisTurn     map[uuid.UUID]int               `json:"loyaltyExtraActivationsThisTurn,omitempty"`
	LoyaltyExtraActivationsUsedThisTurn map[uuid.UUID]map[uuid.UUID]int `json:"loyaltyExtraActivationsUsedThisTurn,omitempty"`

	// LoyaltyTwiceThisTurn is Game's (#5665, ADR 0145 amendment
	// 2026-11-12): the players whose planeswalkers may activate loyalty
	// abilities twice this turn. Additive.
	LoyaltyTwiceThisTurn map[uuid.UUID]bool `json:"loyaltyTwiceThisTurn,omitempty"`

	// TapForeignLandsThisTurn is Game's (#6204, ADR 0106 §1 amendment
	// 2026-11-25): the players who may tap lands they don't control for
	// mana this turn. Additive.
	TapForeignLandsThisTurn map[uuid.UUID]bool `json:"tapForeignLandsThisTurn,omitempty"`

	// LoyaltyPermanentTwiceThisTurn is Game's (#5479): the permanents
	// whose loyalty abilities may be activated twice this turn. Additive.
	LoyaltyPermanentTwiceThisTurn map[uuid.UUID]bool `json:"loyaltyPermanentTwiceThisTurn,omitempty"`

	// LoyaltyPermanentExtraThisTurn and LoyaltyPermanentExtraUsedThisTurn
	// are Game's (#6100): a permanent's extra loyalty activations granted
	// and spent this turn. Additive.
	LoyaltyPermanentExtraThisTurn     map[uuid.UUID]int `json:"loyaltyPermanentExtraThisTurn,omitempty"`
	LoyaltyPermanentExtraUsedThisTurn map[uuid.UUID]int `json:"loyaltyPermanentExtraUsedThisTurn,omitempty"`

	// Activations is the per-(object, ability) activation record
	// (#1181). Carried because its game-lifetime half IS game state a
	// player can lose on: a restore that forgot it would hand every
	// exhaust ability on the board back.
	Activations ActivationTally `json:"activations,omitempty"`

	// OnlyOnceTriggered is Game.OnlyOnceTriggered (#5245): the
	// "triggers only once" abilities that have triggered, per object.
	// Additive within v9: a file written before it restores with none
	// spent, which is what such a file's game had.
	OnlyOnceTriggered map[string]int `json:"onlyOnceTriggered,omitempty"`

	// AbilityCountsEver is Game.AbilityCountsEver (S8-32): the counts an
	// ability keeps for the rest of the game, per card. Additive: a file
	// written before it restores with none, which is what its game had.
	AbilityCountsEver map[string]int `json:"abilityCountsEver,omitempty"`

	// LoopNotice / LoopThreshold are the CR 732 loop breaker (#628).
	// Both carried: a restore that dropped the notice would resume a
	// table into a live loop with automatic passing back on, and one
	// that dropped the threshold would silently re-default a game a
	// test had configured.
	LoopNotice    *LoopNotice `json:"loopNotice,omitempty"`
	LoopThreshold int         `json:"loopThreshold,omitempty"`

	// LoopRecording is ADR 0193's demonstrated loop: plain data,
	// embedded by value. Additive within this schema version (#522).
	LoopRecording *LoopRecording `json:"loopRecording,omitempty"`

	// LoopCycle is ADR 0253's detected loop: plain data, additive
	// within this schema version (#522).
	LoopCycle *LoopCycle `json:"loopCycle,omitempty"`

	DiscardPending map[uuid.UUID]int `json:"discardPending,omitempty"`

	// Promises is a slice because its live form is keyed by a
	// STRUCT (PromiseKey), and a JSON object key must be a string.
	Promises []promiseSnapshot `json:"promises,omitempty"`

	Vote *Vote `json:"vote,omitempty"`

	// PlayerControls is ADR 0166's record list. Carried: a restore
	// that dropped it would leave a forced play's prompt answerable by
	// nobody, or the controlled player making their own decisions.
	PlayerControls []PlayerControl `json:"playerControls,omitempty"`

	// DeclarationControls and AttackHandoff are #4154's "you choose
	// which creatures attack / block" effects and this combat's attack
	// declaration under one. Carried: a restore that dropped them would
	// hand the declaration back to the players mid-way. Additive in v9.
	DeclarationControls []DeclarationControl `json:"declarationControls,omitempty"`
	AttackHandoff       *AttackHandoff       `json:"attackHandoff,omitempty"`

	PendingChoices []pendingChoiceSnapshot `json:"pendingChoices,omitempty"`

	Events   []Event `json:"events,omitempty"`
	EventSeq uint64  `json:"eventSeq"`

	// EventBatch is the live Event.Batch counter and OncePerBatchFired
	// the per-ability record of the batch each "whenever one or more …"
	// ability last fired for (#829, event_batch.go). Both restore as
	// zero / empty from a file written before them, which reads as
	// "no batch has fired yet" — the safe direction: the first event
	// after the restore opens a fresh batch and every OncePerBatch
	// ability is free to fire for it. No schema bump.
	EventBatch        uint64            `json:"eventBatch,omitempty"`
	OncePerBatchFired map[string]uint64 `json:"oncePerBatchFired,omitempty"`

	// StagedBatchTriggers and BatchLifeLost are life_batch.go's: the
	// AtBatchEnd triggers waiting for the live batch to settle, and the
	// life lost in it (#9634, life_batch_snapshot.go). Additive within the
	// version: a file from before them restores with neither, as it did.
	StagedBatchTriggers []stagedBatchTriggerSnapshot `json:"stagedBatchTriggers,omitempty"`
	BatchLifeLost       *batchLifeLostSnapshot       `json:"batchLifeLost,omitempty"`

	// PreventionFollowUps is Game.preventionFollowUps (ADR 0107 §6): the
	// CR 615.5 follow-ups owed for an instance of damage a CR 616 prompt
	// paused half way, and the CR 615.13 announcements owed beside them
	// (#2047: `announce`, additive within v9). Empty on nearly every file.
	// A body key this binary does not have is refused
	// (ErrUnknownEffectKey).
	PreventionFollowUps []PreventionFollowUp `json:"preventionFollowUps,omitempty"`

	// FollowUpParks is Game.followUpParks' keyed entries (#4253,
	// damage_keyed.go): the rest of a damage instruction parked behind a
	// prompt its instance's follow-up asked, as a registered tail told
	// the damage's target and amount. A closure park is not written (the
	// census counts it). Additive within v9.
	FollowUpParks []followUpParkSnapshot `json:"followUpParks,omitempty"`

	// ShieldDivisions is Game.shieldDivisions and RedirectOrders is
	// Game.redirectOrders (#4361 S16, divide_shield_keyed.go): the CR 615.7
	// divisions made for a damage instance whose events have not all
	// landed, and the CR 616 order chosen for its redirections. Additive
	// within v9: a file without them restores none, as before.
	ShieldDivisions []ShieldDivision        `json:"shieldDivisions,omitempty"`
	RedirectOrders  []redirectOrderSnapshot `json:"redirectOrders,omitempty"`

	// DamageInstanceLives is Game.damageInstanceLives (#4389,
	// damage_as_though.go): every seat's life total as each of the newest
	// damage instances began, which Phyrexian Unlife reads once per
	// instance. Additive within v9: a file without them restores none,
	// and a lookup that finds no record reads the live total, as before.
	DamageInstanceLives []damageInstanceLifeSnapshot `json:"damageInstanceLives,omitempty"`

	// HeldCombatDamage is Game.heldCombatDamage (#4362,
	// combat_damage_keyed.go): a combat damage step's damage held behind
	// its damage_assignment prompts, every one of which names it in
	// PickThen (HeldCombatDamageKey). Additive within v9.
	HeldCombatDamage *heldCombatDamageSnapshot `json:"heldCombatDamage,omitempty"`

	// ResolutionOpen is Game.resolutionOpen (#1289,
	// resolution_pause.go): a resolution has begun and the CR 704.3
	// boundary after it has not run. Read with each choice's
	// MidResolution. A file written before it restores false, which is
	// the old behaviour (the boundary is not held). No schema bump.
	ResolutionOpen bool `json:"resolutionOpen,omitempty"`

	// PausedModeWalk is Game.pausedModeWalk (#2789, mode_walk.go): a
	// modal item's bullets parked behind a prompt an earlier bullet
	// queued. A file written before it restores nil, which is the old
	// behaviour (the later bullets had already run). No schema bump.
	PausedModeWalk *modeWalkSnapshot `json:"pausedModeWalk,omitempty"`

	// PausedStepWalk is Game.pausedStepWalk (#4012, step_walk.go): the
	// resolving item's effect steps parked behind a prompt an earlier
	// step queued. A file written before it restores nil, which is the
	// old behaviour (the later steps had already run). No schema bump.
	PausedStepWalk *stepWalkSnapshot `json:"pausedStepWalk,omitempty"`

	// StepRecords is Game.stepRecords (#4163, step_record.go): what an
	// earlier step of the open resolution handed a later one. A file
	// written before it restores none, which is the old behaviour (no
	// step read one). No schema bump.
	StepRecords []stepRecordEntry `json:"stepRecords,omitempty"`

	// PausedResolutionTail is Game.pausedResolutionTail (#3613,
	// resolution_tail.go): the end of a resolution parked behind one of
	// its own prompts. A file written before it restores nil, which is
	// the old behaviour (the resolution had already finished). No
	// schema bump.
	PausedResolutionTail *resolutionTailSnapshot `json:"pausedResolutionTail,omitempty"`

	// ReplacementSerials / NextReplacementSerial are
	// Game.replacementObjectSerials and its next serial (#3482): the
	// object serials a catalog or graveyard ReplacementEffectID packs.
	// Written only beside a keyed CR 616 frame (#4253), whose IDs must
	// name the same objects after the restore. Additive within the
	// version.
	ReplacementSerials    []replacementSerialSnapshot `json:"replacementSerials,omitempty"`
	NextReplacementSerial int                         `json:"nextReplacementSerial,omitempty"`

	// EnteringTokens is Game.enteringTokens (#4253 slice 3): the created
	// tokens staged for their battlefield entry, which are in no zone.
	// Written only beside a keyed CR 616 frame, whose token entry needs
	// them. Additive within the version.
	EnteringTokens []cardSnapshot `json:"enteringTokens,omitempty"`

	// AttractionEntering is Game.attractionEntering (#4404): the
	// Attraction an open is putting onto the battlefield, which the card
	// index sees only through it. Written only beside a keyed frame, whose
	// paused open (entryBatchSnapshot.Attraction) needs it. Additive within
	// the version.
	AttractionEntering *uuid.UUID `json:"attractionEntering,omitempty"`

	// FrozenEntries is Game.frozenEntries (#4361 S17, owner decision D4,
	// entry_card_choice.go): an entry whose "as this enters, discard or
	// sacrifice" choice was answered and whose action has paused, with
	// the effect that asked, by ReplacementEffectID. The action's keyed
	// tail names the entry by event ID. A frame that is not data is
	// counted, not written. Additive within v9.
	FrozenEntries []replacementResumeSnapshot `json:"frozenEntries,omitempty"`

	// MovesAwaitingTokens is Game.movesAwaitingTokens (#4522,
	// move_tokens.go): a replaced move whose declared token creation has
	// paused, as a carrier event holding its route and the instructions
	// not yet run. The creation's keyed tail names it by event ID. One
	// that is not data is counted, not written. Additive within v9.
	MovesAwaitingTokens []replacementEventSnapshot `json:"movesAwaitingTokens,omitempty"`

	// PromptRuns is Game.promptRuns (#4290, prompt_run_keyed.go): the
	// multi-seat instructions in flight whose continuation is a
	// registered key, each with its outstanding count, ask order, what
	// each seat has landed, its key, carry and source. A run whose
	// continuation is a closure is counted by the census and not
	// written. A file written before it restores none, which is the old
	// behaviour (no keyed run existed). Additive within the version.
	PromptRuns []promptRunSnapshot `json:"promptRuns,omitempty"`

	// ParkedDraws is Game.parkedDraws (#4253 slice 10c, draw_done.go): the
	// tails of draws a draw-instead body handed to a prompt, by the ID that
	// prompt carries. Plain data, never counted. A file written before it
	// restores none. Additive within the version.
	ParkedDraws []parkedDrawSnapshot `json:"parkedDraws,omitempty"`

	// AnnouncedBlocks / BlockedAttackers are what the block
	// declaration's lock-in produced (#830, #715, blockers.go): which
	// blocker has had its EventBlock announced against which
	// attacker, and which attackers are BLOCKED (CR 509.1h) — the
	// same set that has had its one EventBecomesBlocked (CR 506.4).
	// Both are empty outside a combat with blockers declared, and a
	// file written before them restores as empty — which reads as
	// "nothing announced and nothing blocked yet", so the next
	// lock-in announces the declaration the battlefield already
	// carries. No schema bump.
	//
	// BlockedAttackers keeps the wire key the field was born with
	// (#830 called it announcedBecameBlocked, before #715 gave the
	// same set its rules name): identical contents, identical
	// lifetime, so a file written before the rename restores a
	// mid-combat blocked state rather than losing it.
	AnnouncedBlocks  map[uuid.UUID]uuid.UUID `json:"announcedBlocks,omitempty"`
	BlockedAttackers map[uuid.UUID]bool      `json:"announcedBecameBlocked,omitempty"`
	// AnnouncedAlsoBlocks is the rest of a blocker's announced pairs
	// when it blocks more than one attacker (#1706): AnnouncedBlocks
	// keeps the first, so a file this binary writes is read by an
	// older one as "announced against its first attacker", and an
	// older file — which has no key — restores every blocker with the
	// one pair it could have. Additive, no schema bump.
	AnnouncedAlsoBlocks map[uuid.UUID][]uuid.UUID `json:"announcedAlsoBlocks,omitempty"`

	// AnnouncedAttacks is the attack declaration's half of the same
	// bookkeeping (#859, attackers.go): the creatures that have had
	// their one EventAttack this combat, plus the permanents put onto
	// the battlefield already attacking, which never get one
	// (CR 506.3c). Empty outside combat, and a file written before it
	// restores as empty — which reads as "nothing announced yet", so
	// the next lock-in announces the declaration the battlefield
	// already carries. No schema bump.
	AnnouncedAttacks map[uuid.UUID]bool `json:"announcedAttacks,omitempty"`

	// BlocksDeclared is the set of defending players whose CR 509.1
	// block declaration is complete this combat (#1279,
	// Game.blocksDeclared). Empty outside the declare-blockers step's
	// combat, and a file written before it restores as empty — which
	// reads as "every defender still pending", the conservative
	// direction: the defender is asked again and ninjutsu waits. No
	// schema bump.
	BlocksDeclared map[uuid.UUID]bool `json:"blocksDeclared,omitempty"`

	// BlocksHeld is the players who have declared and whose announcement
	// waits for a teammate (#9085, Game.blocksHeld). Written only at a
	// Two-Headed Giant table with one defender done and the other
	// declaring. They are not in BlocksDeclared, so a binary that drops
	// the key asks them to finish again. A file written before it
	// restores as empty: that binary announced each declaration as it
	// completed. No schema bump.
	BlocksHeld map[uuid.UUID]bool `json:"blocksHeld,omitempty"`

	// BlockDeclarationClosed is whether this combat's CR 509.1
	// declaration as a whole is over (#2021,
	// Game.blockDeclarationClosed): every player defending when it
	// ended had declared, so a player who becomes a defending player
	// afterwards does not declare. False outside the declare-blockers
	// step's combat, and a file written before it restores as false —
	// the shape before #2021, where such a player is asked to declare.
	// No schema bump.
	BlockDeclarationClosed bool `json:"blockDeclarationClosed,omitempty"`

	// AttacksDeclared is whether this combat's attack declaration has
	// passed its CR 508.1d requirement checkpoint (#1571,
	// Game.attacksDeclared). False outside the declare-attackers step's
	// combat, and a file written before it restores as false — the
	// declaration is judged again at the active player's next pass,
	// which can only ask for an attack the requirements already asked
	// for. No schema bump.
	AttacksDeclared bool `json:"attacksDeclared,omitempty"`

	// CombatHadAttackers is whether anything has attacked this combat
	// phase (CR 508.8, #2899, Game.combatHadAttackers) - what keeps the
	// declare blockers and combat damage steps in the turn after every
	// attacker has left. A file written before it restores as false,
	// which is right outside combat and, mid-combat, falls back to the
	// live board (stepExistsLocked reads both). No schema bump.
	CombatHadAttackers bool `json:"combatHadAttackers,omitempty"`

	// AttackDefenders is each attacker's defending player as its
	// attack was last pointed (#1364, Game.attackDefenders) — what
	// lets a creature whose planeswalker or battle has left still be
	// blocked (CR 506.4c). Empty outside combat. A file written
	// before it restores as empty, which is the old behaviour: such
	// an attacker cannot be blocked until combat ends. No schema bump.
	AttackDefenders map[uuid.UUID]uuid.UUID `json:"attackDefenders,omitempty"`

	// AttackBands is Game.attackBands (ADR 0224, CR 702.22): each banded
	// attacker's band key. Empty outside combat and in every combat with
	// no band. A file written before it restores as empty, which is a
	// combat whose attackers were declared without bands, the only kind
	// there was. Additive, no schema bump.
	AttackBands map[uuid.UUID]uuid.UUID `json:"attackBands,omitempty"`

	// FirstStrikeStepParticipants is the CR 510.4 / 702.7c
	// participation record for the combat damage steps (#716): the
	// combatants that had first strike or double strike as the first
	// one began. Empty outside a combat that had a first-strike step,
	// and a file written before it restores as empty — which reads as
	// "there was no first-strike step", so every combatant deals
	// damage in the regular step. That is the right answer for every
	// older file except one paused in the priority window between the
	// two steps, which could not exist before the steps did. No schema
	// bump.
	FirstStrikeStepParticipants map[uuid.UUID]bool `json:"firstStrikeStepParticipants,omitempty"`
	// LastStrikeStepParticipants is Game.lastStrikeStepParticipants
	// (S8-17). omitempty: absent is "no last-strike step this combat",
	// the answer for every file written before it. No schema bump.
	LastStrikeStepParticipants map[uuid.UUID]bool `json:"lastStrikeStepParticipants,omitempty"`

	// HadToAttack is this combat's record of the creatures that had to
	// attack (#6098, CR 508.1d): those carrying an attack requirement as
	// the declaration passed its checkpoint. A file written before it
	// restores as empty, which reads as "nothing had to attack" — only a
	// file paused mid-combat after the declaration differs. Additive, no
	// schema bump.
	HadToAttack map[uuid.UUID]bool `json:"hadToAttack,omitempty"`

	// LastKnownBattlefield is CR 603.10 LKI. Empty in steady state —
	// entries live for the duration of one LTB-emitting mutation —
	// but carried so a round-trip is exact rather than nearly exact.
	LastKnownBattlefield     map[uuid.UUID]Characteristic     `json:"lastKnownBattlefield,omitempty"`
	LastKnownTriggerIdentity map[uuid.UUID]triggerIdentityLKI `json:"lastKnownTriggerIdentity,omitempty"`
	// LastKnownCounters is lastKnownBattlefield's sibling for a card's
	// counters (#1218) — see the field doc on game.go.
	LastKnownCounters map[uuid.UUID]map[string]int `json:"lastKnownCounters,omitempty"`
	// LastKnownPermanents is CR 608.2h LKI for permanents that left the
	// battlefield this turn (#1379) — see permanent_lki.go.
	LastKnownPermanents map[uuid.UUID][]PermanentInfo `json:"lastKnownPermanents,omitempty"`

	// LastKnownStack is CR 608.2h LKI for spells that left the stack
	// this turn without resolving (#1255, stack_lki.go). Carried since
	// ADR 0041 phase 3 tier 4 (#1497, P9): its readers — storm's copies
	// of a countered spell, "copy that spell" — become data in that
	// tier, and a restore that dropped it would make a restored storm
	// miss them. Sorted by card ID. Additive within v7 under P10's
	// second rule: a binary before it drops the key from files it
	// writes itself, so carrying it makes nothing worse for it.
	LastKnownStack []lastKnownSpellSnapshot `json:"lastKnownStack,omitempty"`
	// LastKnownAbilities is Game.lastKnownAbilities (S82 gap11 k016,
	// roll_cause.go), sorted by item ID. Additive within the version: a
	// file without it restores no record, so a restored Goblin
	// Blastronauts, or "copy that ability", copies only what is still on
	// the stack.
	LastKnownAbilities []lastKnownAbilitySnapshot `json:"lastKnownAbilities,omitempty"`

	// Resolving is the stack item whose resolution is in flight, as
	// plain data (#4270, resolving_item.go): the item, the card the
	// stack held for a spell, and the source's object epoch for an
	// ability. Absent when the slot is empty, which is every file
	// written before it. Additive within v9: a binary before it drops
	// the key, which loses the slot's one reader across a restore
	// (a "copy that spell" copies nothing: weaker than printed, never
	// stronger).
	Resolving *resolvingSnapshot `json:"resolving,omitempty"`

	RNG               rngSnapshot          `json:"rng"`
	SourceOrdinals    map[uuid.UUID]uint64 `json:"sourceOrdinals,omitempty"`
	SourceOrdinalNext uint64               `json:"sourceOrdinalNext,omitempty"`
	// TableRollNext is the table-roll counter (ADR 0121 §5): how many
	// table rolls the game has made, so a restored game does not repeat
	// an earlier roll. Additive within v7: a binary from before it has
	// no table rolls and ignores the key. The ring of recent rolls is
	// not carried: after a restore there is no undo stack to cross.
	TableRollNext uint64 `json:"tableRollNext,omitempty"`

	LayerVersion        uint64 `json:"layerVersion"`
	LastResolvedVersion uint64 `json:"lastResolvedVersion"`

	// Continuations records what could not be represented. Empty
	// census == full-fidelity restore point.
	Continuations ContinuationCensus `json:"continuations"`
}

// UnmarshalJSON records whether the embedded Turn carried Seq without
// changing the public snapshot shape. The distinction matters only at
// zero: a current lobby snapshot legitimately has Seq 0, while an old
// active-game snapshot has no Seq key and needs the identity backfill.
func (s *GameSnapshot) UnmarshalJSON(data []byte) error {
	type snapshotAlias GameSnapshot
	if err := json.Unmarshal(data, (*snapshotAlias)(s)); err != nil {
		return err
	}
	var envelope struct {
		Turn map[string]json.RawMessage `json:"turn"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return err
	}
	_, s.turnSeqPresent = envelope.Turn["Seq"]
	if !s.turnSeqPresent {
		_, s.turnSeqPresent = envelope.Turn["seq"]
	}
	fields, err := unknownScopedEffectFields(data, s.Schema)
	if err != nil {
		return err
	}
	durationFields, err := unknownDurationFields(data)
	if err != nil {
		return err
	}
	s.unknownEffectFields = append(fields, durationFields...)
	return nil
}

// playerSnapshot mirrors Player. Player is pure data today; it is
// mirrored anyway because its zones are, and because a mirror is
// where a future unexported field gets handled instead of silently
// dropped.
type playerSnapshot struct {
	ID        uuid.UUID     `json:"id"`
	Name      string        `json:"name"`
	Seat      int           `json:"seat"`
	Life      int           `json:"life"`
	Poison    int           `json:"poison"`
	Energy    int           `json:"energy"`
	Library   *zoneSnapshot `json:"library"`
	Hand      *zoneSnapshot `json:"hand"`
	Graveyard *zoneSnapshot `json:"graveyard"`
	Command   *zoneSnapshot `json:"command"`
	// Emblems is the other half of the command zone (CR 114, #623).
	// Absent from every pre-S40 file, which restores as an empty
	// zone — the right reading, because no game written before
	// emblems existed had one. See SnapshotSchemaVersion for why the
	// schema was bumped anyway.
	Emblems *zoneSnapshot `json:"emblems,omitempty"`
	// Companion is Player.Companion (ADR 0172 §4): the revealed
	// companion still outside the game. Written only while it holds a
	// card. Additive within v8: absent means no companion waiting,
	// which is right for every file written before companions could be
	// seated, and an older binary that drops it loses only the option
	// to take the companion (weaker than printed, owner decision 6).
	Companion *zoneSnapshot `json:"companion,omitempty"`
	// Sideboard is Player.Sideboard (ADR 0191 §4): the cards the deck
	// owns outside the game. Written only while it holds a card.
	// Additive within v8: absent means no sideboard, which is right for
	// every file written before a sideboard could be seated. An older
	// binary drops it, and the player loses the cards an effect could
	// have brought in: weaker than printed, never stronger.
	Sideboard *zoneSnapshot `json:"sideboard,omitempty"`
	// AttractionDeck and Junkyard are Player.AttractionDeck and
	// Player.Junkyard (ADR 0207 §5): the face-down Attraction deck and
	// the face-up junkyard, both in the command zone. Written only
	// while they hold a card. Additive within v9: absent means none,
	// which is right for every file written before Attractions could
	// be seated. An older binary drops them, and the player can open
	// nothing more: weaker than printed, never stronger.
	AttractionDeck *zoneSnapshot `json:"attractionDeck,omitempty"`
	Junkyard       *zoneSnapshot `json:"junkyard,omitempty"`
	// ContraptionDeck, Scrapheap and CrankSprocket are
	// Player.ContraptionDeck, Player.Scrapheap and Player.CrankSprocket
	// (contraptions.go, the ADR 0207 amendment of 2026-12-02). Written
	// only while they hold something. Additive within v9: absent means
	// none, which is right for every file written before Contraptions
	// could be seated. An older binary drops them, and the player can
	// assemble and crank nothing more: weaker than printed, never
	// stronger.
	ContraptionDeck *zoneSnapshot `json:"contraptionDeck,omitempty"`
	Scrapheap       *zoneSnapshot `json:"scrapheap,omitempty"`
	CrankSprocket   int           `json:"crankSprocket,omitempty"`
	// Archenemy and SchemeDeck are Player.Archenemy and Player.SchemeDeck
	// (ADR 0231 §4). Written only for the archenemy. Additive within v9:
	// absent means not the archenemy, which is right for every file
	// written before the option existed. A face-up scheme rides Emblems.
	Archenemy  bool          `json:"archenemy,omitempty"`
	SchemeDeck *zoneSnapshot `json:"schemeDeck,omitempty"`
	// Team is Player.Team (ADR 0248 §2). Additive within v9: absent is no
	// team.
	Team int `json:"team,omitempty"`
	// SchemesInMotionInstead is Player.SchemesInMotionInstead (GAP7 seam
	// S7-23, Plots That Span Centuries). Additive within v9: absent is
	// no pending replacement, right for every file written before it.
	SchemesInMotionInstead []int `json:"schemesInMotionInstead,omitempty"`
	// StickerSheetPool and StickerSheets are Player.StickerSheetPool and
	// Player.StickerSheets (ADR 0208 §2): the sheets the deck revealed
	// and the three chosen, plain data. Additive within v9; absent means
	// none, which is right for every file written before sheets could be
	// seated. An older binary drops them and the player has no stickers
	// to put on anything: weaker than printed, never stronger.
	StickerSheetPool []StickerSheet `json:"stickerSheetPool,omitempty"`
	StickerSheets    []StickerSheet `json:"stickerSheets,omitempty"`
	// HasSideboard is Player.HasSideboard (ADR 0198 §2): the deck seated
	// a sideboard, so it is the pool even once it is empty. Additive
	// within v9. False is omitted, so without the key the cards decide
	// (restoredSideboardPool): a file written before ADR 0198 whose
	// sideboard had been emptied restores as a database pool, the one
	// transitional case, and only for a game in flight across the deploy.
	HasSideboard bool `json:"hasSideboard,omitempty"`
	// Draft is Player.Draft (#6102): the notes a drafted deck brought
	// to the table. Additive within v9; absent for a deck that was not
	// drafted.
	Draft *DraftRecord `json:"draft,omitempty"`
	// CardPoolOutsideAtStart is Player.CardPoolOutsideAtStart (ADR 0227's
	// 2026-11-30 amendment, Worldknit). Additive within v9: a file
	// without the key restores false, which is every file written before
	// it, when no game could read it.
	CardPoolOutsideAtStart bool `json:"cardPoolOutsideAtStart,omitempty"`
	// StartingDeckSet and OpeningHandStarts are Player.StartingDeckSet and
	// Player.OpeningHandStarts (S7-06, #6479). Additive within the
	// version: a file without them is a game begun before the stamp,
	// whose provenance is read from the older marks, or a deal with no
	// card chosen to start in the opening hand.
	StartingDeckSet   bool        `json:"startingDeckSet,omitempty"`
	OpeningHandStarts []uuid.UUID `json:"openingHandStarts,omitempty"`
	// BeginInGraveyardAsked is Player.BeginInGraveyardAsked (S7-12,
	// Buried Ogre). Additive within its version: a file without the key
	// restores false, which is every file written before it.
	BeginInGraveyardAsked bool `json:"beginInGraveyardAsked,omitempty"`
	// CommanderDamage is keyed by commander card instance ID since
	// S25 (#77). A snapshot written before that rekey restores with
	// player-ID keys, which read as damage from commanders that do
	// not exist: harmless (they render nowhere and can never reach
	// 21 again) but not migrated.
	CommanderDamage map[uuid.UUID]int `json:"commanderDamage,omitempty"`
	LifeHistory     []LifeChange      `json:"lifeHistory,omitempty"`
	// TurnsBegun is the seat-turn counter "until your next turn"
	// durations end on (ADR 0063). A file written before S38 restores
	// with 0 for every seat, which is a relative counter reading as
	// "nobody has had a turn yet" — an effect stamped after the
	// restore still ends on that player's next turn, because the
	// stamp is taken from the restored value.
	TurnsBegun int `json:"turnsBegun,omitempty"`
	// ExtraTurnsBegun is Player.ExtraTurnsBegun (#4973). Additive within
	// v9: a file written before it restores with 0, which reads as "has
	// begun no extra turn this game".
	ExtraTurnsBegun int `json:"extraTurnsBegun,omitempty"`
	// LifeGainedThisGame is Player.LifeGainedThisGame (S82 GAP7 f095,
	// #6479). Additive within the version.
	LifeGainedThisGame int `json:"lifeGainedThisGame,omitempty"`
	// LifeAsTurnBegan and LifeAsTurnBeganSeq are Player's (#6164): the
	// life total as the turn began and the turn it was taken on. Additive
	// within v9: a file written before them restores with seq 0, which
	// matches no turn, and the reader falls back to the current life.
	LifeAsTurnBegan    int `json:"lifeAsTurnBegan,omitempty"`
	LifeAsTurnBeganSeq int `json:"lifeAsTurnBeganSeq,omitempty"`
	// UntappedLandsAsTurnBegan and its Seq are Player's (S82 OLD b900,
	// Power Surge). Additive within v9: a file written before them restores
	// with seq 0, which matches no turn, and the reader counts nothing.
	UntappedLandsAsTurnBegan    int `json:"untappedLandsAsTurnBegan,omitempty"`
	UntappedLandsAsTurnBeganSeq int `json:"untappedLandsAsTurnBeganSeq,omitempty"`
	// ManaCounterPoolSpent and its Seq are Player's (S82 GAP12, The
	// Snapstone Wielder's pool). Additive within the version: a file
	// written before them restores with seq 0, a pool untouched this turn.
	ManaCounterPoolSpent    int `json:"manaCounterPoolSpent,omitempty"`
	ManaCounterPoolSpentSeq int `json:"manaCounterPoolSpentSeq,omitempty"`
	// UpkeepsBegun is Player.UpkeepsBegun (ADR 0108 §5): the upkeep
	// counter echo's "since the beginning of your last upkeep" is
	// measured in. Absent from every earlier file, which restores as
	// 0 — no permanent of such a file has an echo stamp to compare.
	UpkeepsBegun int `json:"upkeepsBegun,omitempty"`
	// EndStepTurn is Player.EndStepTurn (#2385): the seat-turn count of
	// the last end step that began. Additive: a file written before it
	// restores with 0, so an "until your next end step" window already
	// open in such a file stays open until its player's next end step
	// begins rather than closing on a turn boundary.
	EndStepTurn int `json:"endStepTurn,omitempty"`
	// LastTurnAttacks is what this player's creatures attacked during
	// the last turn they took (ADR 0108 §6, #1882). Additive: a file
	// written before it restores with none, which reads as "nothing
	// attacked last turn" until the player's next turn ends.
	LastTurnAttacks []AttackRecord `json:"lastTurnAttacks,omitempty"`
	// CombatAttacks and LastCombatAttacks are Player.CombatAttacks and
	// Player.LastCombatAttacks (Territorial Hellkite, #5368). Additive
	// within v9: a file written before them restores with none, which
	// reads as "nothing attacked in the last combat".
	CombatAttacks     []AttackRecord `json:"combatAttacks,omitempty"`
	LastCombatAttacks []AttackRecord `json:"lastCombatAttacks,omitempty"`
	// CombatModes and LastCombatModes are Player.CombatModes and
	// Player.LastCombatModes ("choose one that wasn't chosen during your
	// last combat", S8-27). Additive within the version: a file written
	// before them restores with none, which reads as "nothing chosen
	// during the last combat".
	CombatModes     map[string][]int `json:"combatModes,omitempty"`
	LastCombatModes map[string][]int `json:"lastCombatModes,omitempty"`
	// LastTurnCastOrPut is Player.LastTurnCastOrPut (#1997, Arboria).
	// Additive within v9: a file written before it restores with false,
	// which reads as "did nothing last turn" until the player's next turn
	// ends.
	LastTurnCastOrPut bool `json:"lastTurnCastOrPut,omitempty"`
	// DrewLastTurn is Player.DrewLastTurn (Mine Is the Only Truth).
	// Additive within v9: absent is false, a turn with no draw.
	DrewLastTurn bool `json:"drewLastTurn,omitempty"`
	// LastTurnLandsEntered and LastTurnCardsDrawn are the Player fields
	// (Simic, Value Engine, S8-30). Additive within v9: absent is zero, a
	// last turn with no lands and no draws, until the player's next turn
	// ends.
	LastTurnLandsEntered int `json:"lastTurnLandsEntered,omitempty"`
	LastTurnCardsDrawn   int `json:"lastTurnCardsDrawn,omitempty"`
	// CombatDamagedSinceLastTurn is Player.CombatDamagedSinceLastTurn
	// (#5652, Marchesa, Resolute Monarch). Additive within v9: a file
	// written before it restores with false, which reads as "not dealt
	// combat damage since your last turn" until combat damage is dealt.
	CombatDamagedSinceLastTurn bool `json:"combatDamagedSinceLastTurn,omitempty"`
	// LifeLostSinceTurnOf is Player.LifeLostSinceTurnOf (#7943).
	// Additive within the version: a file written before it restores
	// with none, which reads as "no life lost since anyone's last turn"
	// until a player next loses life.
	LifeLostSinceTurnOf map[uuid.UUID]int `json:"lifeLostSinceTurnOf,omitempty"`
	Eliminated          bool              `json:"eliminated"`
	// LossCause is Player.LossCause (#4879). Additive within v9: a file
	// written before it restores an eliminated player with no cause.
	LossCause string `json:"lossCause,omitempty"`
	// FinalBoard is Player.FinalBoard (#4912): an eliminated player's
	// zones as they left, plain data. Additive within v9: a file written
	// before it restores an eliminated player with no final board.
	FinalBoard *FinalBoard `json:"finalBoard,omitempty"`
	// DepartedPermanents is Player.DepartedPermanents (#6123): what an
	// eliminated player controlled as they left, plain data. Additive
	// within the version: a file written before it restores with none.
	DepartedPermanents []departedPermanentSnapshot `json:"departedPermanents,omitempty"`
	// Removed is Player.Removed (#3093): an admin removed the seat from
	// a started game. Additive: a file written before it restores with
	// false for every seat, which is what none of them were.
	Removed  bool `json:"removed,omitempty"`
	HandKept bool `json:"handKept"`
	// MulliganDecided is Player.MulliganDecided (#2237). Additive: a
	// file written before it restores with false for every seat, which
	// reads as a fresh round of decisions.
	MulliganDecided bool `json:"mulliganDecided,omitempty"`
	// MulliganBottoming is Player.mulliganBottoming (#4301): the seat has
	// kept and its London-mulligan cards are not down yet, so the window
	// stays open for it. Additive.
	MulliganBottoming bool `json:"mulliganBottoming,omitempty"`
	// TriggerOrderAlwaysAsk is #1530's always-ask flag, true when
	// Player.TriggerOrder is "always". Still written beside TriggerOrder
	// so a binary from before #1968, which reads only this key, restores
	// an "always" seat as always; a "never" seat reads there as the
	// default. Additive: a file written before it restores with false.
	TriggerOrderAlwaysAsk bool `json:"triggerOrderAlwaysAsk,omitempty"`
	// TriggerOrder is Player.TriggerOrder (#1968): "always" or "never",
	// omitted for the default. Additive: a file written before it
	// restores from TriggerOrderAlwaysAsk (restoredTriggerOrder).
	TriggerOrder string `json:"triggerOrder,omitempty"`
	// AutoAnswers is Player.AutoAnswers (ADR 0127 §8). Additive: a file
	// written before it restores with none, which asks every prompt;
	// the client's reconcile sends the rules again on the next frame.
	AutoAnswers       map[string]AutoAnswer `json:"autoAnswers,omitempty"`
	MulligansTaken    int                   `json:"mulligansTaken"`
	DeckImported      bool                  `json:"deckImported"`
	UndosRemaining    int                   `json:"undosRemaining"`
	DiscordID         string                `json:"discordId,omitempty"`
	DiscordAvatarHash string                `json:"discordAvatarHash,omitempty"`
	DisplayName       string                `json:"displayName,omitempty"`
	IsBot             bool                  `json:"isBot,omitempty"`
	BotTier           string                `json:"botTier,omitempty"`
	BotDeck           string                `json:"botDeck,omitempty"`
	Agent             bool                  `json:"isAgent,omitempty"`     // ADR 0122 §7, additive in schema 7
	AgentClient       string                `json:"agentClient,omitempty"` // ADR 0122 §7, additive in schema 7
	// LostToSinceLastWin is Player.LostToSinceLastWin (S7-30, Q14).
	// Additive within v9: absent restores as no history, which is what
	// every file written before it was read means.
	LostToSinceLastWin map[uuid.UUID]int `json:"lostToSinceLastWin,omitempty"`
	// GamesWonOn is Player.GamesWonOn (S8-33, Q14). Additive within the
	// version: absent restores as no history.
	GamesWonOn     map[string]int `json:"gamesWonOn,omitempty"`
	CitysBlessing  bool           `json:"citysBlessing,omitempty"`  // CR 702.131c, #2696, additive in schema 7
	EnduringStory  bool           `json:"enduringStory,omitempty"`  // CR 702.195b, #4475, additive in schema 9
	TokensAreCards bool           `json:"tokensAreCards,omitempty"` // Claire D'Loon, S82 GAP7 f177, #6479, additive
	// Dungeon is the player's dungeon card and venture marker (CR
	// 309.4, ADR 0203); CompletedDungeons the dungeons they completed
	// (CR 309.7), by key. Additive within v8: a file without them
	// restores a player in no dungeon who has completed none.
	Dungeon            *DungeonState     `json:"dungeon,omitempty"`
	CompletedDungeons  []string          `json:"completedDungeons,omitempty"`
	AttemptedEmptyDraw bool              `json:"losesAtNextSba"`
	CommanderCasts     map[uuid.UUID]int `json:"commanderCasts,omitempty"`
	// SignatureSpellOathbreakers is Player.SignatureSpellOathbreakers
	// (#8561, partner Oathbreakers). Additive within v9: a file without
	// it restores a player whose signature spells need any Oathbreaker
	// of theirs, the one-Oathbreaker rule.
	SignatureSpellOathbreakers map[uuid.UUID]uuid.UUID `json:"signatureSpellOathbreakers,omitempty"`
	Counters                   map[string]int          `json:"counters,omitempty"`
	MaxHandSize                int                     `json:"maxHandSize"`
	// MaxHandSizeAt is the grant's timestamp (ADR 0113 §3, #2074).
	// Additive within v7: a file without it restores a grant that
	// sorts first.
	MaxHandSizeAt int64 `json:"maxHandSizeAt,omitempty"`
	// Speed is the player's speed (ADR 0138, CR 702.179). Additive
	// within v7: a file without it restores as no speed.
	Speed int `json:"speed,omitempty"`
	// Coolness is Player.Coolness (Rainbow Dash, S82 #5458). Additive
	// within the version: a file without it restores as 0% cool, which
	// is where every player starts.
	Coolness int `json:"coolness,omitempty"`
	// Affiliations is Player.Affiliations (S82 seam S8-13). Additive
	// within the version: a file without it restores as a player with no
	// guild, clan, college or role.
	Affiliations *Affiliations `json:"affiliations,omitempty"`
	// MaxLife is Player.MaxLife (You Compleat Me). Additive within the
	// version: a file without it restores as no maximum.
	MaxLife int `json:"maxLife,omitempty"`
	// BuddyList is Player.BuddyList (Champion of the Hareish, #5465).
	// Additive within the version: a file without it restores as an
	// empty list.
	BuddyList []string `json:"buddyList,omitempty"`
	// Favorites is Player.Favorites (The Keeper of Favorite Cards, S10-20).
	// Additive within the version: a file without it restores as an empty
	// list.
	Favorites []string `json:"favorites,omitempty"`
	// PsychicDamage is Player.PsychicDamage (S10-20). Additive within the
	// version: a file without it restores as none dealt.
	PsychicDamage int `json:"psychicDamage,omitempty"`
	// FirstSpellCast is Player.FirstSpellCast (#4973). Additive within
	// the version: a file without it restores a player who has cast no
	// spell yet.
	FirstSpellCast *ObjectRef `json:"firstSpellCast,omitempty"`
	// NonDeckSpellsCast is Player.NonDeckSpellsCast
	// (S82 GAP7 batch f191, Echogoyfs). Additive within the version: a file
	// without it restores 0, the count of a player who has cast none.
	NonDeckSpellsCast int `json:"nonDeckSpellsCast,omitempty"`
	// LandDropsPerTurn is the player's base land-play allowance
	// (#500). Absent from every pre-#500 snapshot, which would
	// restore as 0 — "may never play a land" — so restorePlayer maps
	// a non-positive value back to DefaultLandDropsPerTurn.
	LandDropsPerTurn int      `json:"landDropsPerTurn,omitempty"`
	ManaPool         ManaPool `json:"manaPool,omitempty"`
	// CastPermissions are the granted cast and play permissions this
	// player holds (ADR 0066). Carried: who may cast what is not
	// derivable from the board, and a restore that dropped them would
	// silently revoke a cascade hit or a Snapcaster'd card that had
	// not been cast yet. Pure data by construction — the type holds no
	// closures, which is what lets it be mirrored rather than
	// rebuilt.
	CastPermissions []CastPermission `json:"castPermissions,omitempty"`
	// Statics are the abilities this PLAYER was granted for a
	// duration — "you gain protection from everything until your next
	// turn" (#1197, CR 702.16i). Carried for the same reason
	// CastPermissions is: not derivable from the board, and pure data
	// by construction, so it is mirrored rather than rebuilt. A file
	// written before #1197 has none, which restores as a player with
	// no granted abilities — the right reading, because no game
	// written before the field existed had one. The DERIVED half
	// (Leyline of Sanctity's "you have hexproof") is not here and
	// needs nothing: it comes back with the battlefield.
	Statics []PlayerStatic `json:"statics,omitempty"`
	// TriggerOrderMemory is Player.TriggerOrderMemory (ADR 0018's eighth
	// amendment, #3016). Additive: a file written before it restores
	// with none, so every batch is asked by hand again.
	TriggerOrderMemory map[string]RememberedTriggerOrder `json:"triggerOrderMemory,omitempty"`

	// StartingDeckSize is Player.StartingDeckSize (Whtz, the Bibliophile).
	// Additive within version 9 (#522): absent in older saves, read as 0.
	StartingDeckSize int `json:"startingDeckSize,omitempty"`
	// SeatedCommanders is Player.SeatedCommanders (#9751), plain data.
	// Additive: a file written before it restores with none, and the seat
	// line is read from the cards in the zones, as it was.
	SeatedCommanders []SeatedCommander `json:"seatedCommanders,omitempty"`

	// StartingLife is Player.StartingLife (S8-14, #6479). Additive within
	// the version (#522): absent in older saves, read as 0, which
	// StartingLifeOf reads as the table's starting total.
	StartingLife int `json:"startingLife,omitempty"`

	// TypeEquivalences is Player.TypeEquivalences (S82 seam S10-02).
	// Additive within the version (#522): absent in older saves, read as
	// none, which every game before the field was.
	TypeEquivalences []TypeEquivalence `json:"typeEquivalences,omitempty"`

	// DeclinedTokenTreatments is Player.DeclinedTokenTreatments (S82
	// GAP12). Additive within the version (#522): absent in older saves,
	// read as none, every treatment on.
	DeclinedTokenTreatments []string `json:"declinedTokenTreatments,omitempty"`
}

type zoneSnapshot struct {
	Kind  ZoneKind       `json:"kind"`
	Owner uuid.UUID      `json:"owner"`
	Cards []cardSnapshot `json:"cards,omitempty"`
}

// cardSnapshot mirrors Card minus two things:
//
//   - `effective`, the layer-engine characteristic cache. Derived
//     state; restore drops it and forces a recompute, exactly as
//     RestoreFrom does after an undo.
//   - the closure halves of ManaAbilities / ActivatedAbilities.
//     Those slices are non-empty only for tokens and token copies
//     (everything else looks its abilities up from the catalog by
//     oracle ID at use time). A token COPY carries the copied card's
//     oracle ID, so its abilities are re-derivable; a true token
//     (Treasure, Food, Clue, Blood) has no oracle ID and is counted
//     in the census instead.
//
// VariableToughness is a *bool so restore can tell a file written
// before #683, which has no such key, from one that says false.
// snapshotCard always sets it, so every file this binary writes
// carries the key; restore backfills it when the key is missing.
type cardSnapshot struct {
	InstanceID uuid.UUID `json:"instanceId"`
	Name       string    `json:"name"`
	ScryfallID string    `json:"scryfallId,omitempty"`
	// TokenArtOnly: carried, not derived — ADR 0078. A restored 0/0
	// Construct token must keep answering ToughnessIsKnown exactly as
	// it did before the restore; recomputing this from the CURRENT
	// resolver state would let a dump refresh between capture and
	// restore change the answer for a token that already existed.
	TokenArtOnly      bool     `json:"tokenArtOnly,omitempty"`
	OracleID          string   `json:"oracleId,omitempty"`
	TokenKey          string   `json:"tokenKey,omitempty"`
	TypeLine          string   `json:"typeLine,omitempty"`
	Power             int      `json:"power"`
	Toughness         int      `json:"toughness"`
	VariableToughness *bool    `json:"variableToughness,omitempty"`
	ManaCost          string   `json:"manaCost,omitempty"`
	ProducedMana      []string `json:"producedMana,omitempty"`
	Colors            []string `json:"colors,omitempty"`
	ColorIdentity     []string `json:"colorIdentity,omitempty"`
	StartingLoyalty   int      `json:"startingLoyalty"`
	// StartingLoyaltyKnown is Card.StartingLoyaltyKnown (#5668). Absent
	// from every earlier file, which restores as "not set by a copy
	// exception".
	StartingLoyaltyKnown bool           `json:"startingLoyaltyKnown,omitempty"`
	Keywords             []string       `json:"keywords,omitempty"`
	GrantedAbilities     []string       `json:"grantedAbilities,omitempty"`
	ColorCDADropped      bool           `json:"colorCDADropped,omitempty"`
	PTCDADropped         bool           `json:"ptCDADropped,omitempty"`
	Layout               string         `json:"layout,omitempty"`
	Faces                []Face         `json:"faces,omitempty"`
	ActiveFace           int            `json:"activeFace,omitempty"`
	PrintedSelf          *PrintedValues `json:"printedSelf,omitempty"`
	// Combined is Card.Combined (S8-18). Absent from every earlier file,
	// which restores as "not combined".
	Combined bool `json:"combined,omitempty"`
	// DurationCopyBase is Card.DurationCopyBase (#1593): the layer-1
	// baseline under a duration copy. Additive; absent means no
	// duration copy applies, which is what every older file says.
	DurationCopyBase *PrintedValues `json:"durationCopyBase,omitempty"`
	// FullTextBase is Card.FullTextBase (#6233): the printed values
	// under a full-text overlay. Additive; absent means none applies.
	FullTextBase *PrintedValues `json:"fullTextBase,omitempty"`
	// SpecializedFrom is Card.SpecializedFrom (S7-07, #6479): the card's
	// own printed values from before it specialized. Additive; absent
	// means the card has not specialized, which is what every older file
	// says.
	SpecializedFrom *PrintedValues `json:"specializedFrom,omitempty"`
	// CastAs is Card.CastAs (S82 GAP8 seam S8-25, #6479): a card cast as
	// though it were another card, with its own values. CastAsChosen and
	// CastAsTurn are a cast-as permission's memory on its source object.
	// Additive; absent means none, which is what every older file says.
	CastAs       *CastAsRecord `json:"castAs,omitempty"`
	CastAsChosen []string      `json:"castAsChosen,omitempty"`
	CastAsTurn   int           `json:"castAsTurn,omitempty"`
	NeedsEffect  bool          `json:"needsEffect"`
	// PrintsManaAbility is Card.PrintsManaAbility (#2258). Additive;
	// absent means false, which is what every older file says.
	PrintsManaAbility bool `json:"printsManaAbility,omitempty"`
	// PrintsTapAbility is Card.PrintsTapAbility (#3860). Additive;
	// absent means false, which is what every older file says.
	PrintsTapAbility bool `json:"printsTapAbility,omitempty"`
	// ManaAbilityText is Card.ManaAbilityText (#3943). Additive; absent
	// means PrintedUnknown, which is what every older file says, and
	// HasPrintedManaAbility then asks the catalog as it always did.
	ManaAbilityText PrintedFact `json:"manaAbilityText,omitempty"`
	// WarpText is Card.WarpText (#5688). Additive; absent means
	// PrintedUnknown, which is what every older file says, and HasWarp
	// then asks the catalog as it always did.
	WarpText PrintedFact `json:"warpText,omitempty"`
	// FlashbackText is Card.FlashbackText (S82). Additive; absent means
	// PrintedUnknown, which is what every older file says, and
	// HasFlashback then asks the catalog.
	FlashbackText PrintedFact `json:"flashbackText,omitempty"`
	// ArtifactTextRef is Card.ArtifactTextRef (S82 GAP7 f147). Additive;
	// absent means PrintedUnknown, which is what every older file says.
	ArtifactTextRef PrintedFact `json:"artifactTextRef,omitempty"`
	// NoAbilitiesText is Card.NoAbilitiesText (#4464). Additive; absent
	// means PrintedUnknown, which is what every older file says.
	NoAbilitiesText PrintedFact `json:"noAbilitiesText,omitempty"`
	// KeywordsOnlyText is Card.KeywordsOnlyText (S82 GAP6). Additive;
	// absent means PrintedUnknown, which is what every older file says.
	KeywordsOnlyText PrintedFact         `json:"keywordsOnlyText,omitempty"`
	Owner            uuid.UUID           `json:"owner"`
	Controller       uuid.UUID           `json:"controller"`
	Tapped           bool                `json:"tapped"`
	NextUntapSkips   []untapSkipSnapshot `json:"nextUntapSkips,omitempty"`
	BattleX          float64             `json:"battleX"`
	BattleY          float64             `json:"battleY"`
	Counters         map[string]int      `json:"counters,omitempty"`
	// Flipped is Card.Flipped (ADR 0151, CR 110.5): the flipped status.
	// Additive within v8; absent means unflipped, which is true of every
	// file written before flip cards could flip.
	Flipped bool `json:"flipped,omitempty"`
	// SleevedTransformed is Card.SleevedTransformed (Plant a Sapling): the
	// card is back face up in every zone. Additive; absent means not.
	SleevedTransformed bool `json:"sleevedTransformed,omitempty"`
	// CounterStampedAt is Card.CounterStampedAt (ADR 0101): the CR
	// 613.7c timestamp of each keyword counter kind. Additive within v7;
	// an older file has none, and an unstamped keyword counter is
	// ordered at its permanent's own timestamp. #3862 adds keys of a
	// second shape, "<kind>>=<n>" (counter_thresholds.go), to the same
	// map: additive, an older binary never asks for them, and an
	// unstamped threshold sorts at the permanent's own timestamp.
	CounterStampedAt map[string]int64 `json:"counterStampedAt,omitempty"`
	IsCommander      bool             `json:"isCommander"`
	// CommanderColor is Card.CommanderColor (CR 903.4b, #5948). Additive
	// within the version; absent means no colour was chosen, which is
	// every card in every file written before the choice existed.
	CommanderColor string `json:"commanderColor,omitempty"`
	// RememberedChoice is Card.RememberedChoice (S82 GAP11 seam S11-10,
	// The Battle of Dragon Brothers). Additive within the version; absent
	// means the card remembers no choice, which is every card in every
	// file written before it existed.
	RememberedChoice string `json:"rememberedChoice,omitempty"`
	// CommanderOf is Card.CommanderOf (S10-03, Barce). Additive within
	// the version; absent or nil means the card is its owner's commander,
	// which is every commander in every file written before it existed.
	CommanderOf uuid.UUID `json:"commanderOf,omitempty"`
	// IsCompanion is Card.IsCompanion (ADR 0172 §4). Additive within
	// v8; absent means not a companion, which is every card in every
	// file written before companions could be seated. An older binary
	// drops it and loses only the badge.
	IsCompanion bool `json:"isCompanion,omitempty"`
	// IsSignatureSpell is Card.IsSignatureSpell (#8522, Oathbreaker).
	// Additive within the version; absent means not a signature spell,
	// which is every card in every file written before Oathbreaker.
	IsSignatureSpell bool `json:"isSignatureSpell,omitempty"`
	// IsSideboard is Card.IsSideboard (ADR 0191 §3). Additive within
	// v8; absent means not a sideboard card. An older binary drops it
	// and loses nothing it read.
	IsSideboard bool `json:"isSideboard,omitempty"`
	// AstrotoriumBack and AttractionLights are Card.AstrotoriumBack and
	// Card.AttractionLights (ADR 0207 §5): printed facts the importer
	// stamps. Additive within v9; absent means an ordinary card with no
	// lights, which every card in an older file is. An older binary
	// drops them: its Attractions are ordinary artifacts that never
	// visit, and a junkyard-bound one goes to its graveyard.
	AstrotoriumBack  bool  `json:"astrotoriumBack,omitempty"`
	AttractionLights []int `json:"attractionLights,omitempty"`
	// DeckChoices is Card.DeckChoices (S82 seam S9-07): the choices made
	// for the card while building the deck. Additive within the version;
	// absent means none, which every card in an older file is. An older
	// binary drops them and the card reads as unchosen.
	DeckChoices []string `json:"deckChoices,omitempty"`
	// Printed is Card.Printed (S82 seam S7-10): the printing's own facts
	// (set, rarity, artist, border, watermark, ...). Additive within v9;
	// absent means none, which every card in an older file and every
	// token is. An older binary drops it and loses nothing it read.
	Printed *PrintedFacts `json:"printed,omitempty"`
	// PrintingOverride is Card.PrintingOverride (S82 seam S11-04): the
	// artist credit and expansion symbol an effect gave the permanent
	// until end of turn. Additive within the version; absent means none,
	// which every card in an older file is.
	PrintingOverride *PrintingOverride `json:"printingOverride,omitempty"`
	// HandModifier and LifeModifier are Card.HandModifier and
	// Card.LifeModifier (S82 seam S7-20, ADR 0232): a vanguard's printed
	// modifiers. Additive within v9; absent means zero, which every card
	// in an older file is.
	HandModifier int `json:"handModifier,omitempty"`
	LifeModifier int `json:"lifeModifier,omitempty"`
	// ContraptionBack and Sprocket are Card.ContraptionBack and
	// Card.Sprocket (contraptions.go). Additive within v9; absent means
	// an ordinary card on no sprocket, which every card in an older file
	// is. An older binary drops them: its Contraptions are ordinary
	// artifacts that are never cranked, and a scrapheap-bound one goes to
	// its graveyard.
	ContraptionBack bool `json:"contraptionBack,omitempty"`
	Sprocket        int  `json:"sprocket,omitempty"`
	// Stickers is Card.Stickers (ADR 0208 §3): the stickers on the
	// object, plain data. Additive within v9; absent means none, which
	// every card in an older file has. An older binary drops them and
	// the object loses what they gave it: weaker than printed, never
	// stronger.
	Stickers []PlacedSticker `json:"stickers,omitempty"`
	// CommanderReturnDue is Card.CommanderReturnDue (ADR 0115 §8): the
	// CR 903.9a check is owed to this commander. Additive within v7;
	// an older file has none, which is what every game before it was.
	CommanderReturnDue bool      `json:"commanderReturnDue,omitempty"`
	AttackingTarget    uuid.UUID `json:"attackingTarget"`
	// ExertOnAttack is Card.ExertOnAttack (ADR 0130 §8): a choice to
	// exert this attacker, staged and not yet paid. A restore point can
	// be written between the verb and the lock-in. Additive within v7;
	// omitted when false.
	ExertOnAttack bool `json:"exertOnAttack,omitempty"`
	// EnlistOnAttack is Card.EnlistOnAttack (#5658, enlist.go): the
	// creature this attacker enlists, staged and not yet paid.
	// Additive within the version; omitted when nil.
	EnlistOnAttack *uuid.UUID `json:"enlistOnAttack,omitempty"`
	BlockingTarget uuid.UUID  `json:"blockingTarget"`
	// AlsoBlocking is Card.AlsoBlocking (#1706): the attackers a
	// multi-blocker blocks after blockingTarget. Omitted for every
	// ordinary blocker, so an older file restores exactly as before.
	AlsoBlocking []uuid.UUID `json:"alsoBlocking,omitempty"`
	// GoadedBy is the pre-#1598 single goader, still written (as
	// Card.LatestGoader) for a binary that predates Goads, and read
	// only when a file has no `goads` key (restoreGoads).
	GoadedBy uuid.UUID `json:"goadedBy"`
	// Goads is every goad on the card with its end (#1598).
	Goads               []goadSnapshot `json:"goads,omitempty"`
	DamageMarked        int            `json:"damageMarked"`
	RegenerationShields int            `json:"regenerationShields,omitempty"`
	// RegenerationCounterShields is the shields that carry Skeleton Scavengers'
	// rider; additive within the version.
	RegenerationCounterShields int `json:"regenerationCounterShields,omitempty"`
	// RegenerationDrawers are Soldevi Sentry's shields' players; additive within the version.
	RegenerationDrawers  []uuid.UUID        `json:"regenerationDrawers,omitempty"`
	FaceDown             bool               `json:"faceDown"`
	FaceDownKind         FaceDownKind       `json:"faceDownKind,omitempty"`
	KnownBy              map[uuid.UUID]bool `json:"knownBy,omitempty"`
	EnteredBattlefieldAt int64              `json:"enteredBattlefieldAt"`
	// EntryOrdinal is Card.EntryOrdinal (ADR 0109 §8): the order of
	// battlefield entries the world rule reads. Absent from every
	// earlier file, which restores it as 0; the world rule orders such
	// permanents by enteredBattlefieldAt (entry_ordinal.go).
	EntryOrdinal int64 `json:"entryOrdinal,omitempty"`
	ObjectEpoch  int   `json:"objectEpoch,omitempty"`
	// TurnOvers is Card.TurnOvers (ADR 0152 §3): how many times the
	// permanent has transformed or converted in place. Absent from every
	// earlier file, which restores it as 0, as it does every stack
	// item's and delayed trigger's SourceTurnOvers, so they still agree.
	TurnOvers int `json:"turnOvers,omitempty"`
	// ControlledSinceUpkeep is Card.ControlledSinceUpkeep (ADR 0108
	// §5): echo's "came under your control since your last upkeep".
	// Absent from every earlier file, which restores as 0.
	ControlledSinceUpkeep int  `json:"controlledSinceUpkeep,omitempty"`
	SummonedThisTurn      bool `json:"summonedThisTurn"`
	// UntappedAsTurnBeganSeq is Card.UntappedAsTurnBeganSeq (S82,
	// Rasputin Dreamweaver): the Turn.Seq of the turn this permanent
	// began untapped. Absent from every earlier file, which restores as
	// 0, "did not start this turn untapped".
	UntappedAsTurnBeganSeq int `json:"untappedAsTurnBeganSeq,omitempty"`
	// PutInGraveyardFrom / PutInGraveyardThisTurn are Card's graveyard
	// arrival record (#3769, Banon): carried, because a restore that
	// dropped them would shut a graveyard permission that reads "put
	// there this turn" for the rest of the turn the game was saved in.
	// Absent from every earlier file, which restores as "arrived
	// nowhere", the state before the record existed.
	PutInGraveyardFrom     ZoneKind `json:"putInGraveyardFrom,omitempty"`
	PutInGraveyardThisTurn bool     `json:"putInGraveyardThisTurn,omitempty"`
	// Surveilled is Card.Surveilled (#5429, Eye of Duskmantle): the
	// arrival was a surveil's graveyard leg. Absent from every earlier
	// file, which restores as "not surveilled".
	Surveilled bool `json:"surveilled,omitempty"`
	// Milled is Card.Milled (Raul, Trouble Shooter): the arrival was a
	// mill's graveyard leg. Absent from every earlier file, which restores
	// as "not milled".
	Milled bool `json:"milled,omitempty"`
	// SuspendGranted is Card.SuspendGranted (#4455): an exiled card an
	// effect gave suspend. Absent from every earlier file, which restores as
	// "has only its printed abilities".
	SuspendGranted bool `json:"suspendGranted,omitempty"`
	// ExileCountdown is Card.ExileCountdown (#5458): a countdown an effect
	// gave an exiled card. Additive within the version; absent restores as
	// "no countdown".
	ExileCountdown           *ExileCountdownSnapshot `json:"exileCountdown,omitempty"`
	MarkedLethalByDeathtouch bool                    `json:"markedLethalByDeathtouch"`
	// MarkedBySource is Card.MarkedBySource (#6209): the per-source split
	// of the marked damage, for "lethal damage dealt by a single source".
	// Additive — a file written before it restores an empty split, which
	// reads as "no single source has marked lethal damage", so a creature
	// with the clause survives a check it might have been destroyed by.
	// Weaker, never stronger.
	MarkedBySource  []SourceMark `json:"markedBySource,omitempty"`
	LostLastCounter bool         `json:"lostLastCounter,omitempty"`
	PrintedPTKnown  bool         `json:"printedPTKnown,omitempty"`
	AttachedTo      TargetRef    `json:"attachedTo,omitempty"`
	AttachedAt      int64        `json:"attachedAt,omitempty"`
	// AttachedEpoch is Card.AttachedEpoch (ADR 0154 decision 3): the
	// CR 400.7 epoch of the host at the attach. Additive within v8 and
	// absent at zero. A file written before #3159 has it only for an
	// off-battlefield host (Animate Dead's graveyard card).
	AttachedEpoch int `json:"attachedEpoch,omitempty"`
	// AttachedPinned is Card.AttachedPinned (#3159): a battlefield host
	// is judged by AttachedEpoch. Additive within v8 and absent when
	// false, which is every link in a file written before it, so those
	// links restore unpinned and keep their old behaviour.
	AttachedPinned bool             `json:"attachedPinned,omitempty"`
	BaseController uuid.UUID        `json:"baseController,omitempty"`
	FaceDownListed *FaceDownListing `json:"faceDownListed,omitempty"`
	FaceTurnedAt   int64            `json:"faceTurnedAt,omitempty"`
	// NamedTribe is the CR 614.12 "as this enters, choose a creature
	// type" answer (S26). Carried rather than rebuilt: the choice was
	// made by a player and nothing in the catalog can re-derive it, so
	// a restore that lost it would leave a Cavern of Souls producing
	// mana for a tribe nobody named.
	NamedTribe string `json:"namedTribe,omitempty"`
	// HauntedID, HauntedEpoch and HauntingEpoch are Card's haunt link
	// (#6083, haunt.go). Additive within the version and absent when
	// there is no link, which is every card in an earlier file.
	HauntedID     *uuid.UUID `json:"hauntedId,omitempty"`
	HauntedEpoch  int        `json:"hauntedEpoch,omitempty"`
	HauntingEpoch int        `json:"hauntingEpoch,omitempty"`
	// ChosenColor is the "as this enters, choose a color" answer
	// (#742). Carried for NamedTribe's reason: a player made it and
	// nothing can re-derive it.
	ChosenColor string `json:"chosenColor,omitempty"`
	// ChosenPlayer is the CR 614.12 "as this enters, choose a player"
	// answer (#980). Carried for NamedTribe's reason and one more: it
	// is the whole of what True-Name Nemesis's protection reads, so a
	// restore that lost it would bring the Nemesis back protected from
	// nobody — a rules change, silently, with nothing in the state to
	// say what went. Old snapshots have no key and their zero uuid
	// reads correctly as "nobody chosen".
	ChosenPlayer uuid.UUID `json:"chosenPlayer,omitempty"`
	// ChosenSecondPlayer is the second answer of "as this enters,
	// choose two players" (#3389). Carried for ChosenPlayer's reason:
	// it is half of what Sower of Discord's trigger reads, so a restore
	// that lost it would silently turn the pair into one player. Old
	// snapshots have no key and read "nobody chosen".
	ChosenSecondPlayer uuid.UUID `json:"chosenSecondPlayer,omitempty"`
	// ChosenName is the CR 614.12 "as this enters, choose a card
	// name" answer (#1210). Carried for ChosenPlayer's reason and one
	// more: it is free text, so there is not even a vocabulary a
	// restore could have re-derived it from — a Pithing Needle that
	// came back with an empty name would silently stop restricting
	// the card it was played to stop.
	ChosenName string `json:"chosenName,omitempty"`
	// ChosenSecondName is the opponent's half of Null Chamber's two
	// names (#1997). Carried for ChosenName's reason. Old snapshots have
	// no key and read "no second name". Additive within v9.
	ChosenSecondName string `json:"chosenSecondName,omitempty"`
	// PlanarChoices is each player's last choice for a face-up planar
	// card (Two Streams Facility, S82 #5473), keyed by player ID. A
	// player's choice, so nothing can rebuild it. Old snapshots have no
	// key and read "nobody has chosen". Additive within v9.
	PlanarChoices map[string]string `json:"planarChoices,omitempty"`
	// ChosenOption is the CR 614.12 "as this enters, choose <A> or
	// <B>" answer (#1572) — a Siege's anchor word. Carried for
	// ChosenPlayer's reason: it is the whole of what decides which of
	// the permanent's two printed abilities exists, so a restore that
	// lost it would bring a Siege back with neither.
	ChosenOption string `json:"chosenOption,omitempty"`
	// SecretChoice and SecretChoiceBy are the word chosen in secret for
	// this permanent and the player who chose it (secret_choice.go, A
	// Killer Among Us). Carried for ChosenPlayer's reason: a player chose
	// it and nothing can rebuild it. Additive within the version.
	SecretChoice   string    `json:"secretChoice,omitempty"`
	SecretChoiceBy uuid.UUID `json:"secretChoiceBy,omitempty"`
	// ChosenNumber is the number chosen as this permanent entered
	// (#1941, CR 614.12a) — the life Phyrexian Processor's controller
	// paid. Carried for ChosenPlayer's reason: a player chose it and
	// nothing can re-derive it. Old snapshots have no key and read zero.
	ChosenNumber int `json:"chosenNumber,omitempty"`
	// ForetoldOnTurnsBegun is Card.ForetoldOnTurnsBegun (S9-15, #6479):
	// the owner's turn count as the card was foretold. Old snapshots
	// have no key and read zero ("never foretold").
	ForetoldOnTurnsBegun int `json:"foretoldOnTurnsBegun,omitempty"`
	// TimesAttacked is how many times this object has attacked this game
	// (Rampaging Ursaguana). Carried because nothing can re-derive it. Old
	// snapshots have no key and read zero.
	TimesAttacked int `json:"timesAttacked,omitempty"`
	// ChosenPermanent is the permanent chosen as this one entered
	// (ADR 0155 §8, #3202) — Scheming Fence's. Carried for
	// ChosenPlayer's reason: a player chose it and nothing can
	// re-derive it. Old snapshots have no key and read "none chosen".
	ChosenPermanent *ObjectRef `json:"chosenPermanent,omitempty"`
	// LinkedPermanent is the permanent a linked ability of this one
	// affected (CR 607.2e) — The Best of Both Worlds' assimilated Borg.
	// Carried for ChosenPermanent's reason: nothing can re-derive it. Old
	// snapshots have no key and read "none".
	LinkedPermanent *ObjectRef `json:"linkedPermanent,omitempty"`
	// ChosenCard is the card an ability of this permanent chose last
	// (ADR 0155's 2026-11-05 amendment) — Koh, the Face Stealer's. Carried
	// for ChosenPermanent's reason: a player chose it and nothing can
	// re-derive it. Old snapshots have no key and read "none chosen".
	ChosenCard *ObjectRef `json:"chosenCard,omitempty"`
	// Notes are the words this permanent's abilities noted for it
	// (#6097): Long List of the Ents' creature types, Day of the Moon's
	// names. Carried for ChosenCard's reason: a player chose them and
	// nothing can re-derive them. Old snapshots have no key and read
	// "nothing noted".
	Notes []string `json:"notes,omitempty"`
	// Hosted are the creatures this Realm hosts (Card.Hosted, S82 GAP6).
	// Carried for Notes' reason. Old snapshots have no key and host none.
	Hosted []ObjectRef `json:"hosted,omitempty"`
	// PlayerNotes are the words this permanent's abilities recorded for
	// players (#6097): Archangel of Strife's war or peace, Diseased
	// Vermin's damaged players. Carried for Notes' reason. Old snapshots
	// have no key and read "nothing recorded".
	PlayerNotes []PlayerNote `json:"playerNotes,omitempty"`
	// StoredDice are the dice results stored on this permanent (S9-03):
	// Centaur of Attention's, Socketed Sprocketer's. Carried for Notes'
	// reason: they were rolled and nothing can re-derive them. Old
	// snapshots have no key and read "none stored".
	StoredDice []int `json:"storedDice,omitempty"`
	// Devoured is CR 702.82b's count of creatures this permanent
	// devoured as it entered. Old snapshots have no key and read zero.
	Devoured int `json:"devoured,omitempty"`
	// DevouredTally is the devoured creatures of the tallied type. Old
	// snapshots have no key and read zero.
	DevouredTally int `json:"devouredTally,omitempty"`
	// TributePaid is CR 702.104a's paid tribute (#6251). Old snapshots
	// have no key and read "not paid", which only a tribute card reads.
	TributePaid bool `json:"tributePaid,omitempty"`
	// Unearthed is S9-14's "it was unearthed" mark (Card.Unearthed). Old
	// snapshots have no key and read "not unearthed".
	Unearthed bool `json:"unearthed,omitempty"`
	// ModesChosen is ADR 0097's "hasn't been chosen" memory with no
	// duration. Carried for ChosenPlayer's reason: a player made the
	// choices and nothing can re-derive them, so a restore that lost
	// it would hand Silent Hallcreeper its used modes back.
	ModesChosen map[string][]int `json:"modesChosen,omitempty"`
	// Provenance is CR 400.7d: what the spell that became this
	// permanent was cast for — the alternative cost (#653) and the
	// optional additional costs (#664, ADR 0073 §5), in one record.
	// Carried, and for a sharper reason than NamedTribe's: the stack
	// item it was copied from is gone by definition, so a restore that
	// dropped it could not rebuild it from anything. A Phlage that
	// escaped would come back having been hard-cast and sacrifice
	// itself on the next trigger, and a kicked Gatekeeper of Malakir
	// would come back unkicked, both silently.
	//
	// Absent in a file written before the field existed, which decodes
	// as the zero record: "not cast, or cast for its mana cost", the
	// answer every permanent gave before #653.
	//
	// No `omitzero`: when the module's floor was below Go 1.24, CI's
	// toolchain — the one that built every fixture in
	// testdata/snapshots and every deployed binary — ignored the
	// option and always wrote the field, while a contributor's newer
	// one omitted it (#1492). The frozen fixtures carry the key, so it
	// is always written; omitzero_tag_guard_test.go holds that.
	Provenance CastProvenance `json:"provenance"`
	// CraftedWith is ADR 0137's CR 702.167c link: the objects the craft
	// ability that put this permanent onto the battlefield exiled as
	// materials. Carried for Provenance's reason: the ability that wrote
	// it is gone, so nothing could rebuild it, and a restored Jadeheart
	// Attendant would gain no life. Additive within the schema; old
	// files have no key and read as "not crafted".
	CraftedWith []ObjectRef `json:"craftedWith,omitempty"`
	// DealtDamageThisGame / DealtDamageThisGameEpoch are Card's game-long
	// damage record (S82, The Fallen). Additive within the schema; an old
	// file has no key and reads as "has dealt damage to nothing".
	DealtDamageThisGame      []ObjectRef `json:"dealtDamageThisGame,omitempty"`
	DealtDamageThisGameEpoch int         `json:"dealtDamageThisGameEpoch,omitempty"`
	// Meld is the card's printed meld data and MeldedFrom a melded
	// permanent's two cards (ADR 0145). Both carried: the print is
	// stamped from the Scryfall record at import and nothing in the
	// engine can rebuild it, and a melded permanent's cards ARE the
	// cards its owner will get back when it leaves. Additive within the
	// schema; an older file has neither key and reads as an ordinary
	// card.
	Meld       *MeldPrint     `json:"meld,omitempty"`
	MeldedFrom []cardSnapshot `json:"meldedFrom,omitempty"`
	// MergedFrom is Card.MergedFrom: a mutated permanent's components,
	// topmost first (ADR 0223).
	MergedFrom []cardSnapshot `json:"mergedFrom,omitempty"`
	// Underneath is Card.Underneath: the cards underneath the object, in
	// no zone (S82 seam S10-12, ADR 0235). Carried: they are cards their
	// owners will get back. Additive within the schema; an older file has
	// no key and reads as an empty pile.
	Underneath []cardSnapshot `json:"underneath,omitempty"`
	// MeldSplitFrom is CR 712.21c's link from the card that carried a
	// melded permanent out of play to the other card it became, carried
	// because a delayed "return it" can outlive a restore. ADR 0145.
	MeldSplitFrom *ObjectRef `json:"meldSplitFrom,omitempty"`
	// SplitSiblings is Card.SplitSiblings: the other cards a melded or
	// merged permanent became, on each of them (#9409). Additive within
	// the schema; a file without it has only the carrier's link above.
	SplitSiblings []ObjectRef `json:"splitSiblings,omitempty"`
	// ClassLevel is the CR 716.2 level designation and Solved the
	// CR 719.3 solved designation (ADR 0071 decision 6). Both carried,
	// for NamedTribe's reason and one more: they are legal zero
	// values, so a restore that dropped them would bring back a
	// level-3 Wizard Class as a level-1 one with two of its three
	// abilities gone, and a solved Case unsolved — silently, with
	// nothing in the state to say anything was lost. Old snapshots
	// have neither key, and their zero values read correctly as
	// "level 1, unsolved", which is why snapshot_backfill.go needs no
	// arm for them.
	ClassLevel int  `json:"classLevel,omitempty"`
	Solved     bool `json:"solved,omitempty"`
	// Harnessed is the CR 701.64 harnessed designation (ADR 0071
	// amendment, #1321), carried for the same reason as ClassLevel /
	// Solved: it is a legal zero value, and an old snapshot with no
	// key decodes as "not harnessed", which is what every game before
	// this amendment was.
	Harnessed bool `json:"harnessed,omitempty"`
	// Monstrous is the CR 701.37b monstrous designation (ADR 0071
	// amendment, #1700), carried for Harnessed's reason: "not
	// monstrous" is a legal zero value, so a restore that dropped it
	// would silently hand a monstrous Polukranos a second
	// "becomes monstrous" trigger.
	Monstrous bool `json:"monstrous,omitempty"`
	// Renowned is the CR 702.112b renowned designation (ADR 0071
	// amendment 2026-10-09, #2049), carried for Monstrous's reason: "not
	// renowned" is a legal zero value, so a restore that dropped it
	// would let a renowned creature's renown trigger a second time.
	// Additive within v7: an older binary ignores the key.
	Renowned bool `json:"renowned,omitempty"`
	// DealtCombatDamage is "has dealt combat damage" (#3172), carried
	// for Renowned's reason: "has not" is a legal zero value, so a
	// restore that dropped it would hand Ruric Thar its hexproof back
	// after it had connected. Additive within v8: an older binary
	// ignores the key.
	DealtCombatDamage bool `json:"dealtCombatDamage,omitempty"`
	// DealtDamage is "has dealt damage", DealtCombatDamage's twin for
	// damage of any kind (Karakyk Guardian). Additive within the
	// version: an older binary ignores the key.
	DealtDamage bool `json:"dealtDamage,omitempty"`
	// Bestowed is CR 702.103b's bestowed status (ADR 0141, #2862): a
	// spell cast bestowed, or the Aura it became. Carried because "not
	// bestowed" is a legal zero value: a restore that dropped it would
	// turn a bestowed Aura into a creature still attached to its host,
	// and a bestowed spell on the stack into a creature spell. Additive
	// within v7: an older binary ignores the key.
	Bestowed bool `json:"bestowed,omitempty"`
	// EnchantSwapped and EnchantReturned are ADR 0154 decision 4's gained
	// clause, "enchant creature put onto the battlefield with this Aura",
	// and the creature it names. Carried for Bestowed's reason: a restore
	// that dropped them would give a resolved Animate Dead its printed
	// graveyard clause back, which its returned creature fails, and bury
	// it. Additive within v8 and absent at zero (a pointer, so a zero ref
	// is omitted); a file without them restores the printed clause, which
	// is every Aura before this change.
	EnchantSwapped  bool       `json:"enchantSwapped,omitempty"`
	EnchantReturned *ObjectRef `json:"enchantReturned,omitempty"`
	// ReturnedAura is the Aura form of a card that returned to the
	// battlefield as an Aura (returned_aura.go, ADR 0154's 2026-10-23
	// amendment). Carried for Bestowed's reason: a restore that dropped it
	// would turn Harold and Bob's Aura back into the 3/3 creature it
	// printed, still attached to a Forest. Additive within the current
	// version: an older binary ignores the key and a file without it
	// restores every card as printed.
	ReturnedAura bool `json:"returnedAura,omitempty"`
	// AuraFormEndBy and AuraFormEndCost are a licid's "you may pay {X} to
	// end this effect" (licid.go, #5781), carried for ReturnedAura's
	// reason: a restore that dropped them would leave the licid an Aura
	// nobody can ever end. Additive: a file without them restores no
	// offer, which is every card before this change.
	AuraFormEndBy   *uuid.UUID `json:"auraFormEndBy,omitempty"`
	AuraFormEndCost string     `json:"auraFormEndCost,omitempty"`
	// Saddled and SaddledBy are the CR 702.171 saddled designation and
	// the creatures that paid for it this turn (ADR 0071 amendment
	// 2026-10-08, #2695), carried for Monstrous's reason: a restore
	// that dropped them mid-turn would un-saddle a Mount that has
	// already been paid for. Additive within v7.
	Saddled   bool        `json:"saddled,omitempty"`
	SaddledBy []ObjectRef `json:"saddledBy,omitempty"`
	// Suspected is the CR 701.60 suspected designation and SuspectedAt
	// the layer-6 timestamp its menace grant is ordered at (ADR 0071
	// amendment, #2698), carried for Monstrous's reason: "not
	// suspected" is a legal zero value, so a restore that dropped it
	// would hand a suspected Barbed Servitor its blocking back, and say
	// nothing about it.
	Suspected   bool  `json:"suspected,omitempty"`
	SuspectedAt int64 `json:"suspectedAt,omitempty"`
	// PairedWith is the creature a soulbond ability paired this one with
	// (CR 702.95b, #5675), carried for Monstrous's reason: "unpaired" is
	// a legal zero value, so a restore that dropped it would take the
	// pair's shared ability away and say nothing about it. Additive.
	PairedWith uuid.UUID `json:"pairedWith,omitempty"`
	// LostKeywords are the printed keywords a copy exception took away
	// (CR 707.9b, #5675), carried for ColorCDADropped's reason: a
	// restore that dropped it would hand a token copy its keyword back.
	// Additive.
	LostKeywords []string `json:"lostKeywords,omitempty"`
	// CopyLostAbilities are the own ability rows a copy exception left
	// out (CR 707.9b, S8-23), carried for LostKeywords's reason. Additive.
	CopyLostAbilities []OwnAbilityRemoval `json:"copyLostAbilities,omitempty"`
	// PerpetualKeywords is Card.PerpetualKeywords and Conjured is
	// Card.Conjured (ADR 0099 amendment 2026-11-24, #5948). Additive:
	// a file without them is a card that was never perpetually changed
	// and came from a deck, which every card before them was.
	PerpetualKeywords []string `json:"perpetualKeywords,omitempty"`
	Conjured          bool     `json:"conjured,omitempty"`
	// NotFromStartingDeck is Card.NotFromStartingDeck (S7-06, #6479).
	// Additive: a file without it is a card from its starting deck, or a
	// card of a game begun before the stamp (Player.StartingDeckSet).
	NotFromStartingDeck bool `json:"notFromStartingDeck,omitempty"`
	// TokenCard is Card.TokenCard (S7-11, #6479). Additive: a file
	// without it holds no token card, which every game before it did.
	TokenCard bool `json:"tokenCard,omitempty"`
	// Perpetual is Card.Perpetual (S7-04, #6479). Additive: a file
	// without it is a card with no perpetual change beyond a keyword,
	// which every card before it was. A kind or a bundle this binary
	// does not know refuses the file (unknownPerpetualSnapshotKeys).
	Perpetual []PerpetualMod `json:"perpetual,omitempty"`
	// RingBearer is the CR 701.54b Ring-bearer designation and
	// RingTemptations the Ring emblem's count of temptations (ADR 0114
	// §8), both carried for Monstrous's reason: each zero value is a
	// legal state, so a restore that dropped them would bring a table
	// back with no Ring-bearers and every Ring at nothing, silently.
	// Additive within v7: an older binary ignores both keys.
	RingBearer      bool `json:"ringBearer,omitempty"`
	RingTemptations int  `json:"ringTemptations,omitempty"`
	// Unlocked is a Room's two CR 709.5c unlocked designations and
	// Fused a fused split spell's mark on the stack (ADR 0103). Both
	// carried: a restore that dropped Unlocked would bring a Room back
	// with its door abilities switched off, a legal-looking state.
	Unlocked DoorMask `json:"unlocked,omitempty"`
	Fused    bool     `json:"fused,omitempty"`
	// Prepared, PrepareCopy and PreparedBy are ADR 0090's CR 722.3
	// state: the designation on the permanent, and the not-a-card
	// marker and permanent link on the copy it keeps in exile. Carried
	// for Solved's reason — all three zero values are legal states, so
	// a restore that dropped them would bring back an unprepared
	// permanent beside a copy nobody may cast, or a copy that is a
	// real card — and old snapshots decode as "not prepared, no copy",
	// which is what every game before ADR 0090 was.
	Prepared    bool `json:"prepared,omitempty"`
	PrepareCopy bool `json:"prepareCopy,omitempty"`
	// CardCopy is a copy of a card made to be cast (CR 707.12, #3258):
	// the not-a-card marker, carried for PrepareCopy's reason. Additive.
	CardCopy bool `json:"cardCopy,omitempty"`
	// NoExtraTurnsFor is Niv-Mizzet's Diary's "It can't cause you to take
	// extra turns" (S10-16). Additive.
	NoExtraTurnsFor uuid.UUID `json:"noExtraTurnsFor,omitempty"`
	// No `omitzero` on PreparedBy or HiddenBy below — see Provenance's
	// comment above (#1492).
	PreparedBy PermissionCardRef `json:"preparedBy"`
	// Ransom is S9-12's ransom on a card in exile (Card.Ransom, Frogkin
	// Kidnapper's "{3}"). Carried: a restore that dropped it would leave
	// the owner unable to pay it. Additive within v9: an older file
	// decodes as "no ransom", every game before it.
	Ransom string `json:"ransom,omitempty"`
	// HiddenBy is ADR 0091's hideaway link: the permanent object that
	// exiled this card face down. Carried because nothing else records
	// it — a restore that dropped it would leave the card unplayable by
	// the land that hid it and unreadable by that land's controller.
	HiddenBy PermissionCardRef `json:"hiddenBy"`
	// ExiledWith is the CR 607.2a link from an exiled card to the
	// permanent object whose replacement exiled it (#2530, Valgavoth,
	// Terror Eater). Carried: a restore that dropped it would leave the
	// card in exile that nobody may play. An older file decodes as the
	// zero ref, "exiled with nothing", which is every game before it.
	ExiledWith PermissionCardRef `json:"exiledWith"`
	// ExiledWithAbility is the ability half of that link (#2651): the
	// catalog row of the ExiledWith object's ability that exiled the
	// card. Additive within v9 (ADR 0066's 2026-10-16 amendment): a file
	// without it restores the object link alone, which is every linked
	// exile before it; a reader by row then finds nothing, as it would
	// have found nothing before. A pointer, so a card no ability linked
	// writes nothing (the #1492 omitzero rule).
	ExiledWithAbility *AbilityRef `json:"exiledWithAbility,omitempty"`
	// ExiledWithTurn is the turn that link was made on (Maralen, Fae
	// Ascendant's "cards exiled with Maralen this turn", #4458).
	// Additive within the version: a file without it restores zero,
	// "not this turn", so a restored game's earlier links grant nothing
	// this-turn clauses read, which is the safe direction.
	ExiledWithTurn int `json:"exiledWithTurn,omitempty"`
	// ExiledByAbilityOf is the player whose ability exiled the card
	// (#5876, Evelyn, the Covetous). Additive within the version: a file
	// without it restores "exiled by nobody's ability", so a restored
	// game's earlier exiles open nothing that reads it, the safe
	// direction. A pointer, so a card no ability exiled writes nothing.
	ExiledByAbilityOf *uuid.UUID `json:"exiledByAbilityOf,omitempty"`
	// EncodedOn and EncodedAt are cipher's link (CR 702.99b, #3867):
	// the creature object a card in exile is encoded on and when. Carried
	// because nothing else records it, and additive within v7: a file
	// without them restores no encoding, which is every game before it.
	// A pointer, so a card that is not encoded writes nothing (the
	// #1492 omitzero rule).
	EncodedOn *PermissionCardRef `json:"encodedOn,omitempty"`
	EncodedAt int64              `json:"encodedAt,omitempty"`
	// CreatedWith is a token's link to the permanent object whose
	// ability created it (#1997, CR 607.1d: Tombstone Stairwell). Carried
	// because nothing else records it, and additive within this version:
	// a file without it restores tokens created with nothing, which is
	// every game before it. A pointer, so an unlinked card writes
	// nothing (the #1492 omitzero rule).
	CreatedWith       *PermissionCardRef `json:"createdWith,omitempty"`
	StartingDefense   int                `json:"startingDefense,omitempty"`
	ProtectorPlayerID uuid.UUID          `json:"protectorPlayerId,omitempty"`

	// The CR 702.26 phased-out status (#1199, ADR 0084). Meaningful
	// only for a card in GameSnapshot.PhasedOut, and carried for
	// ClassLevel's reason: every one of them is a legal zero value, so
	// a restore that dropped them would bring back somebody's phased
	// board under the wrong player's untap step, or bring an Aura back
	// without its host.
	PhasedOutBy     uuid.UUID `json:"phasedOutBy,omitempty"`
	PhaseInLockedBy uuid.UUID `json:"phaseInLockedBy,omitempty"`
	// #5664: "It can't phase in for as long as you control this Saga".
	// Additive; absent on every card no such effect names.
	PhaseInBarredBy    uuid.UUID `json:"phaseInBarredBy,omitempty"`
	PhaseInBarredEpoch int       `json:"phaseInBarredEpoch,omitempty"`
	PhaseInBarredFor   uuid.UUID `json:"phaseInBarredFor,omitempty"`
	// Teferi, Timeless Voyager's "until the end of your next turn, they can't
	// phase in". Additive; absent on every card no such effect names.
	PhaseInBarredThroughPlayer uuid.UUID `json:"phaseInBarredThroughPlayer,omitempty"`
	PhaseInBarredThroughTurn   int       `json:"phaseInBarredThroughTurn,omitempty"`
	// #6095: The Pandorica's "for as long as ~ remains tapped" form of
	// the bar. Additive; absent on every card no such effect names.
	PhaseInBarredWhileTapped bool `json:"phaseInBarredWhileTapped,omitempty"`
	// S82 GAP12: "for as long as ~ remains face up" said by a permanent.
	// Additive; absent on every card no such effect names.
	PhaseInBarredWhileFaceUp bool `json:"phaseInBarredWhileFaceUp,omitempty"`
	PhasedOutIndirect        bool `json:"phasedOutIndirect,omitempty"`
	TapOnPhaseIn             bool `json:"tapOnPhaseIn,omitempty"`

	// S8-07: Unyaro's "phase out until a player planeswalks". Additive;
	// absent on every card no such effect names.
	PhaseInOnPlaneswalk bool `json:"phaseInOnPlaneswalk,omitempty"`
	// S9-03: Ferris Wheel's "phases out until you roll a 3 or less while
	// rolling to visit your Attractions". Additive; absent on every card
	// no such effect names.
	PhaseInOnVisitRollBy     *uuid.UUID `json:"phaseInOnVisitRollBy,omitempty"`
	PhaseInOnVisitRollAtMost int        `json:"phaseInOnVisitRollAtMost,omitempty"`
	// S8-07: Fractured Realities' planes, whose triggers trigger twice.
	// Additive; absent on every other card.
	PlanarTriggersTwice bool `json:"planarTriggersTwice,omitempty"`

	// ManaAbilityCount / ActivatedAbilityCount record that the card
	// HAD intrinsic ability closures, so restore can tell the
	// difference between "none" and "some it must rebuild", and so
	// the census can name the card. Since #522 restore also COMPARES
	// them against what the catalog handed back — see
	// abilityShortfallOf.
	ManaAbilityCount      int `json:"manaAbilityCount,omitempty"`
	ActivatedAbilityCount int `json:"activatedAbilityCount,omitempty"`

	// CatalogAbilities is the catalog entry this card resolved to at
	// capture, measured: how many abilities of each kind the capturing
	// binary's catalog held for it. Present only for a card that HAD an
	// entry (IsAutoCard), and nil for nearly everything in a library.
	// It is the other half of the #522 parity check: the instance
	// counts above exist only for tokens and token copies, because a
	// printed card reads its abilities from the catalog at use time, so
	// without this record a card whose entry vanished between two
	// binaries would come back silently inert.
	//
	// Additive, and no schema bump in either direction: a file written
	// before it has no record and restore checks only the instance
	// counts, which is what the binary before it did; a binary before
	// it reading a newer file drops the key and does the same.
	CatalogAbilities *AbilityCounts `json:"catalogAbilities,omitempty"`

	// AbilitiesLostOnRestore is Card.AbilitiesLostOnRestore. Absent
	// from every file written before #522, which reads as "not
	// flagged" — the answer every card gave before the flag existed.
	// No schema bump: a binary that predates it drops the key and
	// shows the card as automated again, which is cosmetic, not a
	// rules change.
	AbilitiesLostOnRestore bool `json:"abilitiesLostOnRestore,omitempty"`

	// ExileGrants is Card.ExileGrants (ADR 0219, #4973): abilities a
	// resolved effect gave an exiled card. Additive within the version:
	// absent from every earlier file, which restores as "has only its
	// printed abilities", the state before the field existed.
	ExileGrants []ExileGrantSnapshot `json:"exileGrants,omitempty"`
}

// AbilityCounts is how many catalog abilities of each kind a card
// has, by the slot the engine reads them from (#522). It measures a
// catalog ENTRY, not the card: two binaries can disagree about it, and
// restore's parity check is where they are compared.
type AbilityCounts struct {
	Mana         int `json:"mana,omitempty"`
	Activated    int `json:"activated,omitempty"`
	Triggered    int `json:"triggered,omitempty"`
	Static       int `json:"static,omitempty"`
	Replacements int `json:"replacements,omitempty"`
}

// Total is every ability counted.
func (a AbilityCounts) Total() int {
	return a.Mana + a.Activated + a.Triggered + a.Static + a.Replacements
}

// fewerThan reports whether any slot of a is below the same slot of b.
// A slot ABOVE is not a shortfall: a new build adding abilities to a
// card is normal (owner decision on #515).
func (a AbilityCounts) fewerThan(b AbilityCounts) bool {
	return a.Mana < b.Mana || a.Activated < b.Activated ||
		a.Triggered < b.Triggered || a.Static < b.Static ||
		a.Replacements < b.Replacements
}

// catalogAbilityCounts measures the running binary's catalog entry
// for key. It reads through the per-slot hooks rather than the
// CardDef, so a test that stubs one slot is measured the way the
// engine reads it.
func catalogAbilityCounts(key string) AbilityCounts {
	var n AbilityCounts
	if key == "" {
		return n
	}
	if CatalogManaAbilities != nil {
		n.Mana = len(CatalogManaAbilities(key))
	}
	if CatalogActivatedAbilities != nil {
		n.Activated = len(CatalogActivatedAbilities(key))
	}
	if CatalogTriggers != nil {
		n.Triggered = len(CatalogTriggers(key))
	}
	if CatalogStaticAbilities != nil {
		n.Static = len(CatalogStaticAbilities(key))
	}
	// #4236: a card's printed keywords used to be one more static, a
	// self-only layer-6 row. They are the baseline now and no static, but
	// the census still counts the line as one, so a restore point written
	// by a binary on either side of that change compares equal and no
	// card comes back flagged manual.
	if CatalogPrintedKeywords != nil && len(CatalogPrintedKeywords(key)) > 0 {
		n.Static++
	}
	if CatalogReplacements != nil {
		n.Replacements = len(CatalogReplacements(key))
	}
	return n
}

// AbilityShortfall is one card a restore brought back with fewer
// catalog abilities than the restore point recorded (#522). Reported
// by GameSnapshot.AbilityShortfalls and logged at ERROR by the boot
// restore path; the restored card is flagged AbilitiesLostOnRestore.
type AbilityShortfall struct {
	CardID   uuid.UUID
	Name     string
	OracleID string
	TokenKey string
	Zone     ZoneKind
	// Captured is what the file recorded: per slot, the larger of the
	// instance count and the catalog-entry count.
	Captured AbilityCounts
	// Restored is what this binary's catalog hands back for the same
	// key.
	Restored AbilityCounts
	// EntryMissing is the sharpest case: the capturing binary had a
	// catalog entry for the card and this one has none, so a spell
	// with no abilities at all — a Lightning Bolt — is caught too.
	EntryMissing bool
}

// abilityShortfallOf is the #522 parity check for one decoded card:
// did this binary's catalog hand back at least what the restore point
// recorded? It is ONE function because restoreCard (which flags the
// card) and AbilityShortfalls (which reports it) must never disagree
// about which cards were short.
//
// "Recorded" is two measurements. The instance counts
// (ManaAbilityCount / ActivatedAbilityCount) are the closures a token
// or token copy carried, which restore re-derives by key; the
// CatalogAbilities record is the entry a printed card reads at use
// time. Both are compared against the running catalog under
// abilityCatalogKey — the key capture measured under — so the two
// sides ask one question.
func abilityShortfallOf(c *cardSnapshot) (AbilityShortfall, bool) {
	captured := AbilityCounts{Mana: c.ManaAbilityCount, Activated: c.ActivatedAbilityCount}
	hadEntry := c.CatalogAbilities != nil
	if hadEntry {
		rec := *c.CatalogAbilities
		captured.Mana = max(captured.Mana, rec.Mana)
		captured.Activated = max(captured.Activated, rec.Activated)
		captured.Triggered = max(captured.Triggered, rec.Triggered)
		captured.Static = max(captured.Static, rec.Static)
		captured.Replacements = max(captured.Replacements, rec.Replacements)
	}
	if !hadEntry && captured.Total() == 0 {
		return AbilityShortfall{}, false
	}
	key := restoreAbilityKey(c)
	restored := catalogAbilityCounts(key)
	// #2538: a Hierarch's exalted row became its printed keyword, and
	// the keyword's trigger is derived, not a row. A capture from
	// before that counted the row; this one still has the ability.
	restored.Triggered += retiredExaltedRows(key)
	entryMissing := hadEntry && !IsAutoCard(key)
	if !entryMissing && !restored.fewerThan(captured) {
		return AbilityShortfall{}, false
	}
	return AbilityShortfall{
		CardID:       c.InstanceID,
		Name:         c.Name,
		OracleID:     c.OracleID,
		TokenKey:     c.TokenKey,
		Captured:     captured,
		Restored:     restored,
		EntryMissing: entryMissing,
	}, true
}

// AbilityShortfalls lists every card this binary restores with fewer
// catalog abilities than the snapshot recorded (#522), in zone order:
// battlefield, stack, exile, phased out, then each seat's library,
// hand, graveyard, command zone and emblems.
//
// Restore flags each of them AbilitiesLostOnRestore through the same
// check; this is the half the boot path logs. It reads the snapshot
// and the running catalog and nothing else, so it gives the same
// answer before or after Restore.
func (s *GameSnapshot) AbilityShortfalls() []AbilityShortfall {
	var out []AbilityShortfall
	walk := func(z *zoneSnapshot) {
		if z == nil {
			return
		}
		for i := range z.Cards {
			if sf, ok := abilityShortfallOf(&z.Cards[i]); ok {
				sf.Zone = z.Kind
				out = append(out, sf)
			}
		}
	}
	walk(s.Battlefield)
	walk(s.Stack)
	walk(s.Exile)
	walk(s.PhasedOut)
	for i := range s.Seats {
		p := &s.Seats[i]
		walk(p.Library)
		walk(p.Hand)
		walk(p.Graveyard)
		walk(p.Command)
		walk(p.Emblems)
		walk(p.Companion)
		walk(p.Sideboard)
		walk(p.AttractionDeck)
		walk(p.Junkyard)
		walk(p.ContraptionDeck)
		walk(p.Scrapheap)
		walk(p.SchemeDeck)
	}
	if s.Planechase != nil {
		walk(s.Planechase.Deck)
		walk(s.Planechase.FaceUp)
	}
	return out
}

// stackItemSnapshot mirrors StackItem. Effect and targetSpec are both
// func-bearing; see rehydrateStackItem for which ones come back.
type stackItemSnapshot struct {
	ID         uuid.UUID     `json:"id"`
	Kind       StackItemKind `json:"kind"`
	Controller uuid.UUID     `json:"controller"`
	// BaseController is StackItem.BaseController (ADR 0104): the
	// player a stolen spell reverts to. Omitted when zero, which is
	// every item nothing ever took.
	BaseController uuid.UUID  `json:"baseController,omitempty"`
	Owner          uuid.UUID  `json:"owner"`
	SourceCardID   uuid.UUID  `json:"sourceCardId"`
	SourceEpoch    int        `json:"sourceEpoch,omitempty"`
	SourceObject   *ObjectRef `json:"sourceObject,omitempty"` // #1418; nil = unstamped
	// SourceTurnOvers is StackItem.SourceTurnOvers (ADR 0152 §3, CR
	// 701.27f / 701.28e). Absent from earlier files, which restore it
	// as 0 with every card's TurnOvers.
	SourceTurnOvers int `json:"sourceTurnOvers,omitempty"`
	// SourceUntapped is StackItem.SourceUntapped (#4061): the source
	// untapped after the ability was put on the stack. Additive within
	// v9: absent from earlier files, which restore it as false.
	SourceUntapped bool `json:"sourceUntapped,omitempty"`
	// TargetsAreObjects is StackItem.TargetsAreObjects (#10158): Targets
	// are a delayed trigger's objects. Additive within v9: absent from
	// earlier files, which restore it as false.
	TargetsAreObjects bool `json:"targetsAreObjects,omitempty"`
	// GrantedBy is StackItem.GrantedBy (ADR 0109 §2): the object that
	// granted an activated ability. A pointer so it is omitted for every
	// item that has no grantor — nearly all of them — and a binary that
	// predates it refuses only a file that holds a granted ability on the
	// stack (an unknown stack-item key), the rollback case.
	GrantedBy     *uuid.UUID  `json:"grantedBy,omitempty"`
	Label         string      `json:"label,omitempty"`
	DoubledBy     uuid.UUID   `json:"doubledBy,omitempty"`
	DoubledByName string      `json:"doubledByName,omitempty"`
	Targets       []TargetRef `json:"targets,omitempty"`
	// Spliced is StackItem.Spliced (ADR 0202, #1989): the texts spliced
	// onto a spell and their targets, by catalog key. Additive within v9:
	// a file without it spliced nothing, which is every game before it.
	Spliced []SplicedText `json:"spliced,omitempty"`
	Payload []TargetRef   `json:"payload,omitempty"`
	// Trigger is the triggering event (#1223). Carried, and it has
	// to be: a targeted trigger waiting on its CR 603.3d prompt is a
	// restorable snapshot, and a restore that lost the event would
	// resolve Scrap Trawler against a mana value nothing on the
	// restored board remembers — the artifact it is about is in a
	// graveyard, where the characteristics it died with are gone.
	// Plain data, so unlike the Effect beside it there is nothing to
	// census.
	Trigger      *TriggerContext   `json:"trigger,omitempty"`
	Modes        []int             `json:"modes,omitempty"`
	XValue       int               `json:"xValue"`
	Distribution map[uuid.UUID]int `json:"distribution,omitempty"`
	// KeywordDivision is StackItem.KeywordDivision (S82 GAP12). Additive
	// within the schema version and omitted when empty.
	KeywordDivision []DividedKeyword `json:"keywordDivision,omitempty"`
	// TargetChoosers is StackItem.TargetChoosers (#2055): which opponent
	// chose each "of an opponent's choice" clause. Additive within the
	// schema version and omitted when empty, which is every item that
	// has no such clause.
	TargetChoosers []TargetChooser `json:"targetChoosers,omitempty"`
	// TargetObjects is StackItem.TargetObjects: the object each card
	// target was as it was chosen. Additive within the schema version and
	// omitted when empty; without it a target is known by its card alone.
	TargetObjects []ObjectRef `json:"targetObjects,omitempty"`
	// IllegalTargets is StackItem.IllegalTargets: the targets that were
	// illegal as the item began to resolve. Additive within the schema
	// version and omitted when empty.
	IllegalTargets []TargetRef `json:"illegalTargets,omitempty"`
	HoldPriority   bool        `json:"holdPriority"`
	CastFromZone   ZoneKind    `json:"castFromZone,omitempty"`
	CastOrdinal    int         `json:"castOrdinal,omitempty"`
	AltCost        string      `json:"altCost,omitempty"`
	AltCostLabel   string      `json:"altCostLabel,omitempty"`
	Foretold       bool        `json:"foretold,omitempty"`
	// ForetoldOnTurnsBegun is StackItem.ForetoldOnTurnsBegun (S9-15,
	// #6479). Additive within the version; old snapshots read zero.
	ForetoldOnTurnsBegun int `json:"foretoldOnTurnsBegun,omitempty"`

	// ModeChooser is StackItem.ModeChooser (#5771): the opponent who
	// chose an "An opponent chooses one" spell's mode. Additive within
	// the schema version and omitted when unset, which is every other
	// item.
	ModeChooser *uuid.UUID `json:"modeChooser,omitempty"`

	// MutateUnder is StackItem.MutateUnder (ADR 0223).
	MutateUnder bool `json:"mutateUnder,omitempty"`

	// OwnFlashCast (#3156): the spell was cast with its own flash
	// permission when a sorcery couldn't have been. Carried: the timing
	// of the cast cannot be recomputed after a restore.
	OwnFlashCast bool `json:"ownFlashCast,omitempty"`
	// CastValues (#3781): the numbers the spell fixed as it was cast.
	// Carried: the board at cast time cannot be recomputed after a restore.
	CastValues map[string]int `json:"castValues,omitempty"`
	// EntersTapped (#3768): the spell was cast through a permission
	// that makes its permanent enter tapped. Carried: the permission may
	// be spent or gone by the time the spell resolves.
	EntersTapped bool `json:"entersTapped,omitempty"`
	// EntryRolls is StackItem.EntryRolls (#5682). Additive within the
	// schema version and omitted when empty, which is every item but a
	// permanent spell that rolled dice as it began to enter.
	EntryRolls []int `json:"entryRolls,omitempty"`
	// FaceDown is CR 708.4 (#1194): the state the permanent this
	// spell becomes enters in. Carried, and it has to be — a restore
	// that lost it would resolve a morph on the stack into a face-UP
	// creature, revealing the card and giving it every ability
	// CR 708.2a says it does not have.
	FaceDown      FaceDownKind `json:"faceDown,omitempty"`
	AltCostExiles bool         `json:"altCostExiles,omitempty"`
	SplitSecond   bool         `json:"splitSecond"`
	IsCopy        bool         `json:"isCopy,omitempty"`
	Uncopyable    bool         `json:"uncopyable,omitempty"` // #1574
	Cycling       bool         `json:"cycling,omitempty"`    // #6169
	// ExileWithCounter (#3213) is Goliath Daydreamer's mark. Carried: a
	// restore that lost it would send the marked spell to the
	// graveyard as it resolves.
	ExileWithCounter string `json:"exileWithCounter,omitempty"`
	// ExileAndPlot is Lilah's mark: exile the resolving spell and plot it.
	// Carried for the reason ExileWithCounter is.
	ExileAndPlot bool `json:"exileAndPlot,omitempty"`
	// ExileAndReturn is Feather, the Redeemed's mark: exile the resolving
	// spell and return it to its controller's hand at the beginning of the
	// next end step. Carried for the reason ExileWithCounter is.
	ExileAndReturn bool `json:"exileAndReturn,omitempty"`
	// HandInsteadOfGraveyard is Soulfire Grand Master's mark: the resolving
	// spell goes to its owner's hand instead of its graveyard. Carried for the
	// reason ExileAndReturn is.
	HandInsteadOfGraveyard bool `json:"handInsteadOfGraveyard,omitempty"`
	// ExileAndSuspend is Gandalf of the Secret Fire's mark: exile the
	// resolving spell with this many time counters and give it suspend.
	// Carried for the reason ExileWithCounter is.
	ExileAndSuspend int `json:"exileAndSuspend,omitempty"`
	// ExileLinkedTo is Forger's Foundry's mark: exile the resolving spell,
	// linked to this object. Carried for the reason ExileWithCounter is.
	ExileLinkedTo *PermissionCardRef `json:"exileLinkedTo,omitempty"`
	// ExileInsteadOfGraveyard (#3863) is Torrential Gearhulk's and
	// Emet-Selch's "if that spell would be put into your graveyard,
	// exile it instead". Carried: a restore that lost it would let the
	// spell reach the graveyard.
	ExileInsteadOfGraveyard bool `json:"exileInsteadOfGraveyard,omitempty"`
	// BottomInsteadOfGraveyard is Quintorius, Loremaster's "put it on the
	// bottom of its owner's library instead". Carried for the reason
	// ExileInsteadOfGraveyard is.
	BottomInsteadOfGraveyard bool   `json:"bottomInsteadOfGraveyard,omitempty"`
	Seq                      uint64 `json:"seq"`
	Ordered                  bool   `json:"ordered"`
	Commutes                 bool   `json:"commutes,omitempty"` // #1511

	// TargetsAnnouncePending is StackItem.TargetsAnnouncePending
	// (#1539): a queued trigger whose targets are chosen and whose
	// "becomes the target" event the drain still owes. Carried, since a
	// batch held behind its ordering prompt is a restore point, and a
	// restore that lost it would place the trigger without ever
	// triggering the ward it targeted. A binary from before the field
	// refuses the file (an unknown stack-item key), the rollback case.
	TargetsAnnouncePending bool `json:"targetsAnnouncePending,omitempty"`

	// Optional is StackItem.Optional (#2494): the CR 603.5 "you may" an
	// optional trigger asks as it resolves. Carried, since a restore
	// that lost it would resolve the trigger without asking. A binary
	// from before the field refuses the file (an unknown stack-item
	// key), the rollback case.
	Optional *OptionalTrigger `json:"optional,omitempty"`

	// CantBeCountered is StackItem.CantBeCountered (ADR 0106 §4,
	// #1806): the marks that say this spell can't be countered.
	// Carried, because a restore that lost one would let through a
	// Counterspell the table watched Vexing Shusher pay to stop. A
	// binary from before the field refuses the file (an unknown
	// stack-item key), which is the designed rollback case.
	CantBeCountered []CounterShieldMark `json:"cantBeCountered,omitempty"`

	// PromisedCounters is StackItem.PromisedCounters (#1852): the extra
	// "enters with" counters a spent next-spell promise marked on this
	// spell. Carried, because a restore that lost it would put the
	// creature onto the battlefield without the counter Savage Summoning
	// promised. A binary from before the field refuses the file.
	PromisedCounters []PromisedCounter `json:"promisedCounters,omitempty"`

	// HadConvoke is StackItem.HadConvoke (#5647): the spell had convoke
	// as it became cast. Carried for the triggers that ask while the
	// cast event is still being answered. Additive within the schema
	// version.
	HadConvoke bool `json:"hadConvoke,omitempty"`

	// Paid is what the announcement cost (#789 / #761). Carried: a
	// restore that lost it would resolve a converge spell for zero
	// and a "for each counter removed this way" ability for nothing,
	// and neither number is recoverable from the restored board.
	Paid PaidCost `json:"paid,omitempty"`

	// HasEffect / HasTargetSpec / HasModeSpec record the catalog
	// slots so the census can count what restore had to drop.
	HasEffect     bool `json:"hasEffect,omitempty"`
	HasTargetSpec bool `json:"hasTargetSpec,omitempty"`
	HasModeSpec   bool `json:"hasModeSpec,omitempty"`

	// OracleID is the source card's oracle ID, captured so restore
	// can re-derive a SPELL's target spec from the catalog without
	// having to find the card again (it may have moved zones).
	OracleID string `json:"oracleId,omitempty"`

	// Body is ADR 0041 P2's effect-body key (tier 2, #1497): what a
	// fired delayed trigger resolves through. Restore re-derives the
	// item's Effect from it, and refuses a key this binary does not
	// have (ErrUnknownEffectKey). Params is the body's plain data.
	Body   string        `json:"body,omitempty"`
	Params *EffectParams `json:"params,omitempty"` // nil when zero: most items are spells
}

type delayedTriggerSnapshot struct {
	ID                 uuid.UUID  `json:"id"`
	Controller         uuid.UUID  `json:"controller"`
	SourceCardID       uuid.UUID  `json:"sourceCardId"`
	SourceObject       *ObjectRef `json:"sourceObject,omitempty"`    // #1418
	SourceTurnOvers    int        `json:"sourceTurnOvers,omitempty"` // ADR 0152 §3
	Label              string     `json:"label,omitempty"`
	At                 Step       `json:"at"`
	ControllerTurnOnly bool       `json:"controllerTurnOnly"`
	NotBeforeSeq       int        `json:"notBeforeSeq,omitempty"` // Kav Landseeker: "on your next turn"
	TurnOf             *uuid.UUID `json:"turnOf,omitempty"`       // #1538
	// OnExtraTurn is ADR 0059 Decision 8's binding to one extra turn.
	// Additive: an older binary drops it, but every card that binds a
	// trigger also names a body that binary lacks, so it refuses the
	// file (ErrUnknownEffectKey) rather than firing the trigger early.
	OnExtraTurn int `json:"onExtraTurn,omitempty"`
	// OnPhaseID / OnSeq are ADR 0188 Decision 5's binding to one phase
	// of one turn. Additive, and an older binary refuses the file the
	// same way: both cards that bind a trigger name a body it lacks.
	OnPhaseID   int         `json:"onPhaseId,omitempty"`
	OnSeq       int         `json:"onSeq,omitempty"`
	CreatedSeq  int         `json:"createdSeq,omitempty"`
	CreatedTurn int         `json:"createdTurn,omitempty"`
	Cards       []uuid.UUID `json:"cards,omitempty"`
	HasEffect   bool        `json:"hasEffect,omitempty"`
	// #663: the event condition. On and ExpiresAfterTurn are data
	// and come back; the AppliesTo predicate and the Optional prompt
	// are closures and do not, exactly as Effect does not — and the
	// trigger is already counted once in
	// ContinuationCensus.DelayedTriggerEffects, so it is already
	// marked unrestorable and nothing here double-counts it.
	On       []EventKind `json:"on,omitempty"`
	Duration *Duration   `json:"duration,omitempty"`

	// Body, Condition and their params are ADR 0041 P2's data form
	// of what the trigger does and which event fires it (tier 2,
	// #1497). The v7 reader was in place before this writer (PR 1), so
	// no bump: a v7 binary without a key refuses the file
	// (ErrUnknownEffectKey) rather than misreading it.
	Body             string        `json:"body,omitempty"`
	Params           *EffectParams `json:"params,omitempty"` // nil when zero
	Condition        string        `json:"condition,omitempty"`
	CondParams       *EffectParams `json:"condParams,omitempty"` // nil when zero
	OptionalQuestion string        `json:"optionalQuestion,omitempty"`

	// #1729, CR 610.3: an "until" return (until_return.go). Additive:
	// an older binary drops these keys, but every record that sets them
	// names the "until/return-to-battlefield" body, which that binary
	// does not have, so it refuses the file (ErrUnknownEffectKey)
	// rather than restoring the return as a trigger that never fires.
	Until       bool       `json:"until,omitempty"`
	UntilLeaves *ObjectRef `json:"untilLeaves,omitempty"`
	Due         bool       `json:"due,omitempty"`

	// #5877: the follow-up an "until" return carries (Lagrella, the
	// Magpie). Additive: an older binary drops the keys and returns the
	// card without the follow-up (weaker, never stronger); this binary
	// refuses a follow-up body it does not have (ErrUnknownEffectKey).
	UntilThen      string `json:"untilThen,omitempty"`
	UntilThenLabel string `json:"untilThenLabel,omitempty"`

	// #2169, CR 603.7b / 605.1b: a trigger that keeps triggering for its
	// duration, and its triggered-mana twin. Additive: an older binary
	// drops the keys and fires a repeating trigger once (weaker, never
	// stronger) and reads a mana record as a no-op.
	Repeats        bool   `json:"repeats,omitempty"`
	OncePerBatch   bool   `json:"oncePerBatch,omitempty"`
	ThroughCleanup bool   `json:"throughCleanup,omitempty"`
	ManaTapSubtype string `json:"manaTapSubtype,omitempty"`
	ManaAdds       string `json:"manaAdds,omitempty"`

	// #3504: the triggered-mana record fires for its controller's taps
	// only. Additive: an older binary drops the key and fires for every
	// player's tap (stronger than printed for the caster's opponents, so
	// a stale snapshot is the only way to see it).
	ManaTapControllerOnly bool `json:"manaTapControllerOnly,omitempty"`

	// #6141, CR 702.50a: the spell an epic trigger copies. Additive: an
	// older binary drops the key, but the record names the "epic/copy"
	// body, which that binary lacks, so it refuses the file
	// (ErrUnknownEffectKey) rather than firing a copy of nothing.
	CopiesSpell *EpicSpell `json:"copiesSpell,omitempty"`
	// #6221, CR 603.4: "if that card is exiled" (delayed_recast.go).
	// Additive: an older binary drops the key, but the record names the
	// "meddling/delay" body, which that binary lacks, so it refuses the
	// file rather than firing without the gate.
	WhileExiled *ObjectRef `json:"whileExiled,omitempty"`
	// PayToCancel is #6220's "unless they pay {N} before that step".
	// Additive.
	PayToCancel *PayToCancel `json:"payToCancel,omitempty"`
}

// pendingChoiceSnapshot mirrors PendingChoice's DATA. Its seven
// continuation frames are the sharpest edge of this whole file: a
// game sitting on a prompt is a game whose next step is a Go closure.
// The data comes back; the continuation does not, which is precisely
// why a snapshot holding one is not a restore point.
type pendingChoiceSnapshot struct {
	ID                uuid.UUID         `json:"id"`
	Kind              PendingChoiceKind `json:"kind"`
	Chooser           uuid.UUID         `json:"chooser"`
	FromPlayer        uuid.UUID         `json:"fromPlayer"`
	Count             int               `json:"count"`
	Source            uuid.UUID         `json:"source"`
	Reason            string            `json:"reason,omitempty"`
	CoinAllowStop     bool              `json:"coinAllowStop,omitempty"`
	CoinCount         int               `json:"coinCount,omitempty"`
	CoinMaxUsefulWins int               `json:"coinMaxUsefulWins,omitempty"`
	CoinWins          int               `json:"coinWins,omitempty"`
	ColorOptions      []string          `json:"colorOptions,omitempty"`
	ColorPurpose      ColorPurpose      `json:"colorPurpose,omitempty"`
	ColorMulti        bool              `json:"colorMulti,omitempty"`
	ControlPurpose    ControlPurpose    `json:"controlPurpose,omitempty"`
	ManaRestrictions  []string          `json:"manaRestrictions,omitempty"`
	ManaRiders        []ManaSpendRider  `json:"manaRiders,omitempty"`
	ManaSourceKinds   ManaSourceKinds   `json:"manaSourceKinds,omitempty"`
	// S8-19: rainbow mana's source fact, beside ManaSourceKinds. Additive.
	ManaRainbow bool `json:"manaRainbow,omitempty"`
	// S11-08: the pick's mana came from an ability that cost its
	// controller life (Yawgmoth's Day Planner). Additive.
	ManaLifeLoss         bool                   `json:"manaLifeLoss,omitempty"`
	ManaAmounts          map[string]int         `json:"manaAmounts,omitempty"`
	ManaDifferent        int                    `json:"manaDifferent,omitempty"`
	ManaChosen           []string               `json:"manaChosen,omitempty"`
	ManaLabel            string                 `json:"manaLabel,omitempty"`
	ManaSettled          []string               `json:"manaSettled,omitempty"`
	ManaPicksLeft        []ManaPickSlot         `json:"manaPicksLeft,omitempty"`
	ManaAbilityRun       string                 `json:"manaAbilityRun,omitempty"`
	ManaAbilityAmount    int                    `json:"manaAbilityAmount,omitempty"`
	ManaTapped           bool                   `json:"manaTapped,omitempty"`
	ManaRecolorsSource   bool                   `json:"manaRecolorsSource,omitempty"`
	ReplacementEffectIDs []ReplacementEffectID  `json:"replacementEffectIds,omitempty"`
	DamageAssignment     *DamageAssignmentFrame `json:"damageAssignment,omitempty"`
	NoLegalTarget        bool                   `json:"noLegalTarget"`
	PickTargetPlayers    []uuid.UUID            `json:"pickTargetPlayers,omitempty"`
	PickTargetCards      []uuid.UUID            `json:"pickTargetCards,omitempty"`
	PickTargetMin        int                    `json:"pickTargetMin"`
	PickTargetMax        int                    `json:"pickTargetMax"`
	// PickTargetFor and PickTargetHarmful are the pick_target's wire
	// fields (#2055, #4249), carried since a trigger's target walk is
	// written (#4361 S14b). Additive within the version.
	PickTargetFor     uuid.UUID `json:"pickTargetFor,omitempty"`
	PickTargetHarmful bool      `json:"pickTargetHarmful,omitempty"`
	// PickTargetBeneficial is #6572's mirror of PickTargetHarmful.
	// Additive within the version.
	PickTargetBeneficial bool `json:"pickTargetBeneficial,omitempty"`
	// #1196's CR 115.7 retarget prompt. Carried rather than counted
	// as a continuation because it IS the prompt: the item whose
	// targets are being changed, the printed sentence being applied,
	// whether declining is allowed, which slot is being asked, and
	// the card's own header for the rest of the walk. A restored
	// game with these missing would put a question about nothing in
	// front of a seat. RetargetTo (#1743) is a pinned retarget's
	// destination: without it a restored "which target becomes
	// Spellskite" prompt would be answered as a free retarget, moving
	// the chosen slot onto the object the chooser clicked — the
	// target it already had.
	RetargetItem     uuid.UUID      `json:"retargetItem,omitempty"`
	RetargetPolicy   RetargetPolicy `json:"retargetPolicy,omitempty"`
	RetargetOptional bool           `json:"retargetOptional,omitempty"`
	RetargetSlot     int            `json:"retargetSlot,omitempty"`
	RetargetNext     []TargetRef    `json:"retargetNext,omitempty"`
	RetargetReason   string         `json:"retargetReason,omitempty"`
	RetargetTo       TargetRef      `json:"retargetTo,omitempty"`
	// RetargetNewCreature is a retarget whose new target must be a creature
	// (Silver Wyvern), and RetargetNewPlayer one whose new target must be a
	// player (Rebound, #5627); additive within the version.
	RetargetNewCreature bool        `json:"retargetNewCreature,omitempty"`
	RetargetNewPlayer   bool        `json:"retargetNewPlayer,omitempty"`
	ModeOptionIndex     []int       `json:"modeOptionIndex,omitempty"`
	ModeOptionLabel     []string    `json:"modeOptionLabel,omitempty"`
	ModeMin             int         `json:"modeMin,omitempty"`
	ModeMax             int         `json:"modeMax,omitempty"`
	ModeRepeatable      bool        `json:"modeRepeatable,omitempty"`
	ModeFarOut          bool        `json:"modeFarOut,omitempty"`     // S10-10: PendingChoice.ModeFarOut
	ModePrintedMin      int         `json:"modePrintedMin,omitempty"` // S10-10
	ModePrintedMax      int         `json:"modePrintedMax,omitempty"` // S10-10
	ModeUsedIndex       []int       `json:"modeUsedIndex,omitempty"`
	ModeUsedLabel       []string    `json:"modeUsedLabel,omitempty"`
	ModeNotChosen       ModeMemory  `json:"modeNotChosen,omitempty"`
	ModePickFor         *uuid.UUID  `json:"modePickFor,omitempty"` // #5771: PendingChoice.ModePickFor, the caster an opponent's mode_pick is for; absent on every other prompt
	SacrificeOptions    []uuid.UUID `json:"sacrificeOptions,omitempty"`
	// ADR 0116: the revealed-hand pick's legal cards and their label.
	DiscardOptions []uuid.UUID `json:"discardOptions,omitempty"`
	DiscardLabel   string      `json:"discardLabel,omitempty"`
	// CastPile is PendingChoice.CastPile (#4243): a resolution_cast's
	// passed-over cards, bottomed when it is answered. Additive within
	// the version.
	CastPile []uuid.UUID `json:"castPile,omitempty"`
	// #2115: a revealed_hand_pick's variant — where the chosen card
	// goes, whether choosing nothing is an answer, whether the
	// revealing player's graveyard is offered, and the KEY of its
	// continuation (checkEffectKeys refuses one this binary lacks).
	// pickThen is also a keyed option_pick's continuation (#2854).
	PickDestination   PickDestination `json:"pickDestination,omitempty"`
	PickOptional      bool            `json:"pickOptional,omitempty"`
	PickUpTo          bool            `json:"pickUpTo,omitempty"`
	PickFromGraveyard bool            `json:"pickFromGraveyard,omitempty"`
	PickThen          string          `json:"pickThen,omitempty"`
	PickMeasures      []int           `json:"pickMeasures,omitempty"`
	// #6271: each candidate's EachOf filters, as bits. Additive.
	PickSlots []int `json:"pickSlots,omitempty"`
	// #4256: the word a keyed outside-the-game collection pick's filter
	// is handed (its key rides pickThen). Additive within the version.
	PickMatchArg string `json:"pickMatchArg,omitempty"`
	// ChooseLiveZone is PendingChoice's (#4291): the zone a keyed
	// choose_cards pick's candidates are re-checked against.
	ChooseLiveZone ZoneKind `json:"chooseLiveZone,omitempty"`
	// #5458: PendingChoice's ChooseAnyOwner, the any-graveyard widening of
	// that re-check. Additive within the version.
	ChooseAnyOwner bool `json:"chooseAnyOwner,omitempty"`
	// #3516: the source object a PickExile pick links its exiled card to
	// (CR 607.2a). A pointer so a prompt that links nothing writes
	// nothing; additive within the version.
	PickExiledWith *PermissionCardRef `json:"pickExiledWith,omitempty"`
	CopyOptions    []uuid.UUID        `json:"copyOptions,omitempty"`
	ExchangesText  bool               `json:"exchangesText,omitempty"`
	CopyUse        string             `json:"copyUse,omitempty"`
	ExcludedTypes  []string           `json:"excludedTypes,omitempty"`
	// #1997: Null Chamber's second name and its "other than a basic
	// land card name". Additive within v9.
	SecondName       bool `json:"secondName,omitempty"`
	NotBasicLandName bool `json:"notBasicLandName,omitempty"`
	// #6097: Psychic Paper's "a creature card name". Additive within v9.
	CreatureCardName bool `json:"creatureCardName,omitempty"`
	// S8-12: Mise's "a nonland card name". Additive within the version.
	NonlandCardName bool        `json:"nonlandCardName,omitempty"`
	ScryCards       []uuid.UUID `json:"scryCards,omitempty"`
	// S82 GAP12: _____'s "the card name of your choice", a name in the
	// Oracle card reference. Additive within the version.
	OracleCardName bool `json:"oracleCardName,omitempty"`
	// S82 GAP8 seam S8-03: a card-name prompt's closed vocabulary.
	// Additive within the version.
	NameVocabulary []string `json:"nameVocabulary,omitempty"`
	// ADR 0088: which lanes a put_in_library answer may use.
	LibraryPlacement LibraryPlacement `json:"libraryPlacement,omitempty"`
	// #1298: the put_in_library top lane's exact count and depth.
	LibraryTopCount int         `json:"libraryTopCount,omitempty"`
	LibraryTopDepth int         `json:"libraryTopDepth,omitempty"`
	TriggerOrderIDs []uuid.UUID `json:"triggerOrderIds,omitempty"`
	// #3015: the sentence under "Order your triggers".
	TriggerOrderWhy      string      `json:"triggerOrderWhy,omitempty"`
	PayCost              string      `json:"payCost,omitempty"`
	SearchCards          []uuid.UUID `json:"searchCards,omitempty"`
	SearchGraveyardCards []uuid.UUID `json:"searchGraveyardCards,omitempty"`
	SearchHandCards      []uuid.UUID `json:"searchHandCards,omitempty"`
	SearchLibraryBottom  uuid.UUID   `json:"searchLibraryBottom,omitempty"`
	// S10-17: PendingChoice.SearchAdmitsShuffled. Additive.
	SearchAdmitsShuffled []uuid.UUID `json:"searchAdmitsShuffled,omitempty"`
	SearchMax            int         `json:"searchMax"`
	SearchMin            int         `json:"searchMin,omitempty"`
	MayCastCard          uuid.UUID   `json:"mayCastCard,omitempty"`
	MayCastKeyword       string      `json:"mayCastKeyword,omitempty"`
	MustCast             bool        `json:"mustCast,omitempty"`
	AcceptLabel          string      `json:"acceptLabel,omitempty"`
	LifeCost             int         `json:"lifeCost,omitempty"`
	PoisonCost           int         `json:"poisonCost,omitempty"`
	// DeclineEndsLoop is PendingChoice.DeclineEndsLoop (#2040).
	DeclineEndsLoop bool `json:"declineEndsLoop,omitempty"`
	// AcceptKeepsCard is PendingChoice.AcceptKeepsCard (#6713).
	AcceptKeepsCard bool `json:"acceptKeepsCard,omitempty"`
	// AcceptShufflesOrderedTop is PendingChoice.AcceptShufflesOrderedTop
	// (#7410). Additive.
	AcceptShufflesOrderedTop bool `json:"acceptShufflesOrderedTop,omitempty"`
	// AcceptDraws is PendingChoice.AcceptDraws (#6920).
	AcceptDraws int `json:"acceptDraws,omitempty"`
	// AcceptMills is PendingChoice.AcceptMills (#7175).
	AcceptMills int `json:"acceptMills,omitempty"`
	// AcceptTaps and DeclineTokens are PendingChoice's (#7617).
	AcceptTaps    uuid.UUID `json:"acceptTaps,omitempty"`
	DeclineTokens int       `json:"declineTokens,omitempty"`
	// AcceptCounters is PendingChoice.AcceptCounters (#10185).
	AcceptCounters int `json:"acceptCounters,omitempty"`
	// AcceptSacrifices and AcceptSacrificeCount are PendingChoice's (#9827).
	AcceptSacrifices     []uuid.UUID `json:"acceptSacrifices,omitempty"`
	AcceptSacrificeCount int         `json:"acceptSacrificeCount,omitempty"`
	DeclineLabel         string      `json:"declineLabel,omitempty"`
	// AcceptExilesHand is PendingChoice.AcceptExilesHand (#7530).
	AcceptExilesHand bool `json:"acceptExilesHand,omitempty"`
	// Private is PendingChoice.private (ADR 0133, #4298): the prompt names a
	// card in a hidden zone, so the wire strips its words from every viewer
	// but the chooser. Carried since the opening-hand offer is keyed.
	Private bool `json:"private,omitempty"`
	// OwedInStep: the step a pay-or-else prompt has to be answered in
	// (#997). Carried so a restored game gates the same way, cheap
	// and honest even though every prompt that sets it today also
	// holds a continuation and so blocks the restore point.
	OwedInStep TurnStep `json:"owedInStep,omitempty"`
	// GuardsStackItem: the object on the stack whose fate a
	// counter-unless-pays prompt decides (#951). Carried for
	// OwedInStep's reason — a restored game gates the same way —
	// and because the ID is the only route back to what the
	// question was about.
	GuardsStackItem uuid.UUID `json:"guardsStackItem,omitempty"`
	// PayActionClause is PendingChoice's (#4264): a keyed pay-unless's
	// non-mana payment, plain data. A pointer so a mana prompt writes
	// nothing; additive within the version.
	PayActionClause *PayAction `json:"payActionClause,omitempty"`
	// PaySpendPurpose is PendingChoice's (#6189): the mana spend purpose
	// a pay-unless pays under, "cumulative_upkeep" on a cumulative
	// upkeep's prompt and empty on every other. Additive within the
	// version; a file without it restores the zero purpose, which is
	// what every pay-unless but a cumulative upkeep's has.
	PaySpendPurpose ManaSpendPurpose `json:"paySpendPurpose,omitempty"`
	// PayTap is PendingChoice's (#4264): a keyed pay-unless's waterbend
	// clause as its kind and extra cost. Additive within the version.
	PayTap *PayTapSpec `json:"payTap,omitempty"`
	// PayAmount, MayPayX and PickNumber are PendingChoice's (#4289): a
	// keyed MayPayX's "choose X" prompt (its bounds, the clause that asks
	// the next question) and the X a keyed pay-unless's branches are
	// handed. Additive within the version.
	PayAmount  *PayAmountPrompt `json:"payAmount,omitempty"`
	MayPayX    *MayPayXClause   `json:"mayPayX,omitempty"`
	PickNumber int              `json:"pickNumber,omitempty"`
	// PickWords and PickNums are PendingChoice's (#4294): the words and
	// numbers a keyed number prompt's branch is handed. Additive within
	// the version.
	PickWords []string `json:"pickWords,omitempty"`
	PickNums  []int    `json:"pickNums,omitempty"`
	// AttackSplit is PendingChoice's (#4294): a tokens-attacking split's
	// state, the template through the card mirror. A pointer so every other
	// prompt writes nothing; additive within the version.
	AttackSplit *attackSplitSnapshot `json:"attackSplit,omitempty"`
	// Assist is PendingChoice's (#4294): an assist helper's prompt, its
	// parked cast and the spend context as data. A pointer so every other
	// prompt writes nothing; additive within the version.
	Assist *AssistPrompt `json:"assist,omitempty"`
	// OptionObjects is PendingChoice's (#4264): the objects, with their
	// epochs, a keyed pay-unless or any-player prompt's branches are
	// handed. Additive within the version.
	OptionObjects []ObjectRef `json:"optionObjects,omitempty"`
	// Asked is PendingChoice's (#4264): the item that queued a keyed
	// pay-unless or any-player prompt, plain data. A pointer so a prompt
	// that has none writes nothing; additive within the version.
	Asked *AskedItem `json:"asked,omitempty"`
	// OptionalItem / OptionalTradeFor are PendingChoice's (#2494): the
	// resolving item whose CR 603.5 "you may" a trigger_prompt asks, and
	// what a "yes" trades for. Plain data: the item rides the parked
	// resolution tail, so the prompt is a restore point.
	OptionalItem     uuid.UUID `json:"optionalItem,omitempty"`
	OptionalTradeFor uuid.UUID `json:"optionalTradeFor,omitempty"`
	// OptionalSubject is PendingChoice's (#4877): the object the
	// question is about. Additive within the version.
	OptionalSubject uuid.UUID `json:"optionalSubject,omitempty"`
	// NoGain is PendingChoice's (ADR 0197 §10, #2731): the row's "yes
	// would not help" warning, computed as the question was asked.
	NoGain      bool        `json:"noGain,omitempty"`
	ChooseCards []uuid.UUID `json:"chooseCards,omitempty"`
	ChooseMin   int         `json:"chooseMin,omitempty"`
	// ADR 0198: a collection pick's suggested card names. Carried with
	// the prompt they describe, as ChooseCards is, although the prompt's
	// continuation keeps a game with one open from being restorable
	// until it is answered.
	CollectionSuggestions []string `json:"collectionSuggestions,omitempty"`
	// #2525: a proliferate's seats on offer and the engine's suggested
	// answer. Carried for ChooseCards' reason — the prompt is its
	// options — even though the prompt's continuation frame keeps a
	// game with one open from being restorable until it is answered.
	ChoosePlayers   []uuid.UUID `json:"choosePlayers,omitempty"`
	ChooseSuggested []uuid.UUID `json:"chooseSuggested,omitempty"`
	// #2680: where a choose_cards prompt sends what it names. Carried
	// with the options it describes.
	ChooseDestination ChooseDestination `json:"chooseDestination,omitempty"`
	// DeclineDraws is PendingChoice.DeclineDraws (#6764).
	DeclineDraws int `json:"declineDraws,omitempty"`
	// #568: the branches of an option pick. Carried for the reason
	// ChooseCards is — the prompt is the options, and a restored game
	// that forgot them would render a question with no answers.
	PickOptions []ChoiceOption `json:"pickOptions,omitempty"`
	ChooseMax   int            `json:"chooseMax,omitempty"`
	// #2854: the IDs a keyed option pick's continuation is handed
	// (option_pick_keyed.go). Its key rides pickThen.
	OptionCarry []uuid.UUID `json:"optionCarry,omitempty"`
	// #6715: the permanent an option pick's question is about. Additive.
	OptionSubject uuid.UUID `json:"optionSubject,omitempty"`
	// #4279: the cause a keyed pay-unless was queued under (the
	// resolving item's controller and ID). Additive within v7.
	PayCauseController uuid.UUID `json:"payCauseController,omitempty"`
	PayCauseItem       uuid.UUID `json:"payCauseItem,omitempty"`
	// #6099: whether that cause is a triggered ability. Additive.
	PayCauseTriggered bool `json:"payCauseTriggered,omitempty"`
	// ADR 0146: a ballot's vote so far (CR 701.38). Its continuation
	// key is checked like pickThen's.
	CouncilVote *CouncilVote `json:"councilVote,omitempty"`
	// ADR 0188 Decision 12: the which-skip question of a paused turn
	// change. Plain data, so a table waiting on it is a restore point.
	TurnSkipOrder *TurnSkipOrder `json:"turnSkipOrder,omitempty"`
	// ADR 0150: a pay_unless link of an any-player offer. Its branches
	// are closures, so a table waiting on one is not a restore point;
	// the data rides the undo clone like every other field.
	AnyPlayerOffer *AnyPlayerOffer `json:"anyPlayerOffer,omitempty"`
	// #804 CR 732 shortcut: which run the answer's allowance attaches
	// to, how many resolutions had happened when it was asked, and
	// whether this is the turn's second ask.
	LoopShortcutKey    string `json:"loopShortcutKey,omitempty"`
	LoopShortcutCount  int    `json:"loopShortcutCount,omitempty"`
	LoopShortcutRepeat bool   `json:"loopShortcutRepeat,omitempty"`
	// MidResolution is PendingChoice.midResolution (#1289).
	MidResolution bool `json:"midResolution,omitempty"`
	// ADR 0127 §8: the standing-answer key and its display copies, and
	// whether the prompt is asked by hand. Additive: a file written
	// before them restores a prompt with no key, which is asked.
	AutoAnswerKey    string      `json:"autoAnswerKey,omitempty"`
	AutoAnswerCard   string      `json:"autoAnswerCard,omitempty"`
	AutoAnswerPrompt string      `json:"autoAnswerPrompt,omitempty"`
	AskedByHand      AskedByHand `json:"askedByHand,omitempty"`

	// ReplacementResume is a CR 616 prompt's resume frame written as
	// data (#4253, replacement_resume_keyed.go): the paused event, the
	// pending replacement set and the marks. Written only for a frame
	// that holds no closure; its tail key rides PickThen, so a binary
	// from before it refuses the file. Additive within the version.
	ReplacementResume *replacementResumeSnapshot `json:"replacementResume,omitempty"`

	// ScryThen is PendingChoice.scryThen (#4253 slice 3): a scry's or a
	// surveil's keyed "then". Its key also rides PickThen, so a binary
	// from before it, which reads a PickThen it does not know as a
	// revealed-hand pick's, refuses the file instead of restoring the
	// prompt without the rest of its card. Additive within the version.
	ScryThen *keyedTailSnapshot `json:"scryThen,omitempty"`

	// PickTail is PendingChoice.pickTail (#4253 slice 8): a keyed
	// choose_cards pick's registered tail. Unlike ScryThen its key does not
	// ride PickThen, which is the pick's own; the keys it names are checked
	// on restore all the same. Additive within the version.
	PickTail *keyedTailSnapshot `json:"pickTail,omitempty"`
	// NameThen is PendingChoice.nameThen (#4253 slice 10c): a
	// resolution-time card-name prompt's keyed "then". Its key also rides
	// PickThen, so a binary from before it refuses the file instead of
	// restoring the prompt with a name that lands nowhere. Additive within
	// the version. Since the sweep's second pass (#4253) a resolution-time
	// colour or creature-type prompt carries one too (value_then_keyed.go),
	// told the colour or the type as its Word.
	NameThen *keyedTailSnapshot `json:"nameThen,omitempty"`

	// SourceShield is PendingChoice.sourceShield (#4253 slice 10c): a
	// choose_source prompt's shield, redirection or multiplier, as data.
	// Its continuation's key rides PickThen. Additive within the version.
	SourceShield *sourceShieldSnapshot `json:"sourceShield,omitempty"`

	// PromptRun is PendingChoice.promptRun (#4290): the run this prompt
	// is one leg of, by its ID in PromptRuns. Additive: a file without it
	// is a prompt that is no run's leg.
	PromptRun uuid.UUID `json:"promptRun,omitempty"`

	// Ordered is PendingChoice.ordered (#4290, ADR 0175): a keyed ordered
	// collection's state (the seats still to ask, the picks so far, the
	// registered continuation and its data). Additive: a file without it
	// is a prompt that is no collection's turn.
	Ordered *orderedPicks `json:"ordered,omitempty"`

	// LibraryOrder is PendingChoice.libraryOrderKeyed (#4301): a put_in_library
	// prompt's way of moving the cards and its keyed "then". The tail's key
	// also rides PickThen, so a binary from before it refuses the file
	// instead of restoring the prompt without the rest of its card.
	// Additive within the version.
	LibraryOrder *libraryOrderSnapshot `json:"libraryOrder,omitempty"`

	// SearchPrompt is a library-search prompt's frame written as data
	// (#4253 slice 5, search_prompt_keyed.go): the spec's data half, its
	// set rule by key, the undecided flag and a TakeAll search's graveyard
	// finds. Written only for a spec with no closure set rule and no
	// closure continuation. PickThen says SearchPromptKey, so a binary
	// from before it refuses the file. Additive within the version.
	SearchPrompt *searchPromptSnapshot `json:"searchPrompt,omitempty"`
	// DiceRoll is PendingChoice.dice (#4307, dice_roll.go): the paused
	// dice roll a dice/... option pick belongs to. Additive within the
	// version; its keys ride PickThen, so a binary from before it refuses
	// the file.
	DiceRoll *diceRollPauseSnapshot `json:"diceRoll,omitempty"`
	// TriggerFrame is a trigger_prompt's or a mode_pick's trigger frame
	// written as data (#4361 S14a, trigger_frame_keyed.go): the event,
	// the source, its LKI, the doubler and the ability by its catalog
	// row. Written only for an ability with a catalog row (catalogTriggerRowRef).
	// PickThen says TriggerFrameKey, so a binary from before it refuses
	// the file. Additive within the version.
	TriggerFrame *triggerFrameSnapshot `json:"triggerFrame,omitempty"`
	// TriggerExtra is the trigger a choose_cards pick holds for its
	// additional instances (S11-05, trigger_tap_ask.go): a trigger frame
	// as TriggerFrame writes one. Its PickThen is the pick's own key
	// (engine/trigger-tap-extra), which a binary from before it does not
	// register, so that binary refuses the file. Additive within the
	// version.
	TriggerExtra *triggerFrameSnapshot `json:"triggerExtra,omitempty"`
	// TargetWalk is a trigger's CR 603.3d target walk written as data
	// (#4361 S14b, trigger_frame_keyed.go), on its pick_target or on the
	// option pick asking which opponent chooses a step: the five things
	// of TriggerFrame, the modes, the cursor, the picks, the division,
	// the named opponents and the fixed divided amounts. A pick_target's
	// PickThen says TargetWalkKey and an option pick's names its keyed
	// answer, so a binary from before it refuses the file. Additive
	// within the version.
	TargetWalk *targetWalkSnapshot `json:"targetWalk,omitempty"`
	// DivideShield is a divide_shield prompt's payload (#4361 S16,
	// divide_shield_keyed.go): the shield, its entries, the shields after
	// it and the damage it lands, as data. PickThen says
	// DivideShieldLandKey, so a binary from before it refuses the file.
	// Additive within the version.
	DivideShield *divideShieldSnapshot `json:"divideShield,omitempty"`
	// Parked is a cast or activation parked on this prompt before
	// anything was paid, written as data (#4361 S13, owner decision D7,
	// parked_announcement.go): a CR 903.9b question's frame on an
	// optional_replacement, an "of an opponent's choice" frame on the
	// controller's option pick or the opponent's pick_target. PickThen
	// names it (CostCommanderAnnounceKey, OpponentTargetAnnounceKey, or
	// the option pick's own key), so a binary from before it refuses the
	// file. Additive within the version.
	Parked *parkedAnnouncementSnapshot `json:"parked,omitempty"`
	// CopyWalk is a copy's CR 707.10c "choose new targets" walk written
	// as data (#4361 S15, copy_walk_keyed.go): the copied item through
	// the stack-item mirror, the object its targets are judged from, the
	// controller, the steps' identities, the targets and the cursor. Its
	// pick_target's PickThen says CopyWalkKey, so a binary from before it
	// refuses the file. Additive within the version.
	CopyWalk *copyWalkSnapshot `json:"copyWalk,omitempty"`

	// ResumeFrames names the continuation slots that were populated.
	// Diagnostic only — nothing rebuilds them in this schema.
	ResumeFrames []string `json:"resumeFrames,omitempty"`

	// S82 seam S8-35: a choose_word prompt's vocabulary, letter bounds and
	// ruled-out answers. Additive within the version.
	WordVocabulary string   `json:"wordVocabulary,omitempty"`
	WordMin        int      `json:"wordMin,omitempty"`
	WordMax        int      `json:"wordMax,omitempty"`
	WordExclude    []string `json:"wordExclude,omitempty"`

	// S82 S11-15: what a guess prompt shows a chooser who chooses the
	// outcome (The Fact Checker). Additive within the version.
	GuessShown string `json:"guessShown,omitempty"`
	// S82 gap11 k015 (Squirrel Farm): the card an artist prompt reveals
	// with its credit covered. Additive within the version: a file without
	// it restores a prompt that covers nothing, which is every prompt
	// before it. A pointer, so every other prompt writes nothing (the
	// #1492 omitzero rule).
	WordCovered *uuid.UUID `json:"wordCovered,omitempty"`
}

type promiseSnapshot struct {
	From  uuid.UUID `json:"from"`
	To    uuid.UUID `json:"to"`
	Count int       `json:"count"`
}

// rngSnapshot carries the game's randomness (ADR 0054 Decision 3).
//
// Why this is not just a seed: a game that has already shuffled is
// some draws into each stream. Restoring from the key alone would
// re-deal the draws the game has already consumed this turn. What has
// to persist is the key AND how far each stream has got, which is the
// counter map.
//
// Kind discriminates:
//
//	"keyed"    — the only kind this binary writes once a key exists.
//	             Key is the 32-byte secret key, Counters the draws each
//	             stream has taken on turn index Turn. The restored game
//	             continues every stream exactly.
//	"pcg"      — written by binaries before ADR 0054: State held a
//	             *rand.PCG position. Restores with a fresh key.
//	"external" — written before ADR 0054 for a caller-supplied
//	             *rand.Rand whose position was unreadable. Restores
//	             with a fresh key.
//	"none"     — no key yet (game not started, nothing drawn).
//
// A fresh key for the two old kinds loses nothing a player could
// notice: library orders live in the zones, so a new key changes only
// FUTURE draws. No SnapshotSchemaVersion bump: an older binary reading
// "keyed" hits restoreRNG's default branch and degrades to its global
// source until the next deploy, which beats abandoning every live game
// on a rollback (ADR 0041 Decision 5).
//
// The key never leaves the server: it is in this engine snapshot, on
// the server's disk, and never in a GameView, a replay line or a
// crash dump.
type rngSnapshot struct {
	Kind     string            `json:"kind"`
	State    []byte            `json:"state,omitempty"`
	Key      []byte            `json:"key,omitempty"`
	Counters map[string]uint64 `json:"counters,omitempty"`
	Turn     int               `json:"turn,omitempty"`
}

const (
	rngKindNone     = "none"
	rngKindKeyed    = "keyed"
	rngKindPCG      = "pcg"
	rngKindExternal = "external"
)

// ContinuationCensus counts the live Go closures a snapshot could not
// represent. An empty census means the snapshot is a full-fidelity
// restore point; a non-empty one means restoring it would silently
// drop part of the game.
//
// It is a COUNT plus labels rather than a bool because phase 2's
// drain policy and an operator staring at a stuck deploy both want to
// know *what* is holding the game open, and because each counter
// drops to a permanent zero as the corresponding continuation becomes
// data-driven.
type ContinuationCensus struct {
	// StackEffects counted stack items (on the stack, queued, or
	// remembered in lastKnownStack) that restore could not rebuild: an
	// Effect that is a bare closure, or a target or mode clause with
	// neither an oracle ID nor a catalog ability ref behind it. RETIRED
	// by ADR 0041 phase 3 tier 4-final (#1497): every production path
	// names its item's body — a catalog row (catalog/activated,
	// catalog/triggered), a tier-2 body or a reflexive body — and the
	// one kind of item that still cannot (an ability carried on the
	// card instance, or a hand-built item) is folded into
	// IntrinsicAbilityCards. Nothing increments this. The field stays
	// so a census written by an older binary still decodes, and still
	// reads as not restorable.
	StackEffects int `json:"stackEffects,omitempty"`

	// StackTargetSpecs counted items whose CR 608.2b re-check clause is
	// a closure and could not be re-derived from the catalog. RETIRED by
	// ADR 0041 phase 3 tier 4 (#1497, P9): a stack item's clauses are
	// re-derived from its oracle ID (a spell), its catalog ability ref
	// (a stamped ability, tier 4-1) or its own registration (a CR 603.12
	// reflexive trigger's ReflexiveBody, tier 4-0), and an item that is
	// none of those is counted ONCE, in StackEffects. Nothing increments
	// this. The field stays so a census written by an older binary
	// still decodes, and still reads as not restorable.
	StackTargetSpecs int `json:"stackTargetSpecs,omitempty"`

	// DelayedTriggerEffects is queued "at the beginning of the next
	// end step" instructions.
	DelayedTriggerEffects int `json:"delayedTriggerEffects,omitempty"`

	// ChoiceResumeFrames is paused prompts holding a continuation that
	// is not written. Since #4361 no such continuation is a closure (the
	// ratchet's census:ChoiceResumeFrames class has no lines); the
	// counter stays for a pause that is data but not yet written (combat
	// damage, a trigger with no catalog row, a CR 616 event of a gated
	// kind), owner decision D8. See docs/snapshots.md.
	ChoiceResumeFrames int `json:"choiceResumeFrames,omitempty"`

	// ScopedStatics counted floating continuous effects held as
	// closures (Giant Growth's +3/+3, Act of Treason's theft). RETIRED
	// by ADR 0041 phase 3 tier 3a (#1497): every such effect is a
	// ScopedEffect record now, which the snapshot carries, and nothing
	// increments this. The field stays so a census written by an older
	// binary still decodes; the wire key stays `turnScopedStatics`, the
	// name it had before the registry grew the other CR 611.2
	// durations.
	ScopedStatics int `json:"turnScopedStatics,omitempty"`

	// TurnScopedReplacements counted floating until-end-of-turn
	// replacement effects held as closures (Fog, a prevention shield,
	// the Whip's redirect). RETIRED by ADR 0041 phase 3 tier 3b
	// (#1497): each is a ScopedEffect record now, which the snapshot
	// carries, and nothing increments this. The field stays so a
	// census written by an older binary still decodes.
	TurnScopedReplacements int `json:"turnScopedReplacements,omitempty"`

	// TurnScopedBlockRules counted floating until-end-of-turn block
	// rules held as closures (Gingerbrute's "can't block this turn",
	// #750). RETIRED by ADR 0041 phase 3 tier 3b (#1497): each is a
	// ScopedEffect record now, which the snapshot carries, and nothing
	// increments this. The field stays so a census written by an older
	// binary still decodes.
	TurnScopedBlockRules int `json:"turnScopedBlockRules,omitempty"`

	// IntrinsicAbilityCards is cards holding an ability closure on
	// the INSTANCE that the catalog cannot hand back — the ones a
	// restore would bring back with the ability missing.
	//
	// #521 narrowed what that means, and the counter is worth reading
	// twice because the old meaning was wider than it sounded. It
	// used to count every card carrying an instance ability and no
	// oracle ID, which tested whether there was an identity to look
	// up rather than whether anything unserialisable was actually
	// there — so a Treasure, whose ability is four fields of plain
	// data, censused itself and blocked every restore point in the
	// game for as long as it sat on the battlefield. A token template
	// now has a catalog key of its own, so the question asked here is
	// the honest one: CAN the registry return this ability? An
	// instance ability with no entry behind it — a closure stamped
	// onto one object at runtime — still counts, and must: the
	// counter is meant to become accurate, not unreachable.
	//
	// Since ADR 0041 tier 4-final (#1497) it also counts, once each, the
	// stack items (on the stack, queued, or in lastKnownStack) that
	// restore cannot rebuild: an Effect that is a closure with no Body,
	// or a target or mode clause nothing re-derives. In production the
	// only such item is an ability carried on a card instance, which is
	// this counter's own subject — and StackEffects, which used to count
	// them, is retired.
	IntrinsicAbilityCards int `json:"intrinsicAbilityCards,omitempty"`

	// UnpersistableRNG marked a game whose random source belonged to
	// the caller and could not be read back out. Since ADR 0054 every
	// game's randomness is a persistable key, so this binary never sets
	// it; the field stays so a census written by an older binary still
	// decodes (and still reads as not restorable).
	UnpersistableRNG bool `json:"unpersistableRng,omitempty"`

	// Labels names the blockers for an operator. Capped so a
	// pathological board cannot bloat the file.
	Labels []string `json:"labels,omitempty"`
}

const censusLabelCap = 24

// Empty reports whether the snapshot is a full-fidelity restore point.
func (c ContinuationCensus) Empty() bool {
	return c.StackEffects == 0 &&
		c.StackTargetSpecs == 0 &&
		c.DelayedTriggerEffects == 0 &&
		c.ChoiceResumeFrames == 0 &&
		c.ScopedStatics == 0 &&
		c.TurnScopedReplacements == 0 &&
		c.TurnScopedBlockRules == 0 &&
		c.IntrinsicAbilityCards == 0 &&
		!c.UnpersistableRNG
}

// Total is the number of individual continuations counted.
func (c ContinuationCensus) Total() int {
	n := c.StackEffects + c.StackTargetSpecs + c.DelayedTriggerEffects +
		c.ChoiceResumeFrames + c.ScopedStatics +
		c.TurnScopedReplacements + c.TurnScopedBlockRules + c.IntrinsicAbilityCards
	if c.UnpersistableRNG {
		n++
	}
	return n
}

// Kinds returns the counters that are non-zero, keyed by each
// counter's JSON key — the name an operator already reads in a
// restore point's `continuations` (ADR 0041 P7, #1497): the per-kind
// skip tally the shutdown census logs is keyed by these. ScopedStatics
// is therefore "turnScopedStatics", its JSON key since before S38.
func (c ContinuationCensus) Kinds() map[string]int {
	out := map[string]int{}
	for name, n := range map[string]int{
		"stackEffects":           c.StackEffects,
		"stackTargetSpecs":       c.StackTargetSpecs,
		"delayedTriggerEffects":  c.DelayedTriggerEffects,
		"choiceResumeFrames":     c.ChoiceResumeFrames,
		"turnScopedStatics":      c.ScopedStatics,
		"turnScopedReplacements": c.TurnScopedReplacements,
		"turnScopedBlockRules":   c.TurnScopedBlockRules,
		"intrinsicAbilityCards":  c.IntrinsicAbilityCards,
	} {
		if n > 0 {
			out[name] = n
		}
	}
	if c.UnpersistableRNG {
		out["unpersistableRng"] = 1
	}
	return out
}

func (c *ContinuationCensus) note(format string, args ...any) {
	if len(c.Labels) >= censusLabelCap {
		return
	}
	c.Labels = append(c.Labels, fmt.Sprintf(format, args...))
}

// Restorable reports whether this snapshot can be restored at full
// fidelity — i.e. whether it is a usable restore point.
func (s *GameSnapshot) Restorable() bool { return s.Continuations.Empty() }

// ---------------------------------------------------------------
// Capture
// ---------------------------------------------------------------

// CaptureSnapshot captures a serialisable deep copy of the game.
//
// Named CaptureSnapshot rather than Snapshot because Game.Snapshot is
// long since taken by the shallow read-only copy the view layer uses.
// The two are unrelated: that one is a cheap struct copy for
// inspection, this one is the persistence format.
//
// It ALWAYS succeeds: every game has a snapshot, and the question of
// whether that snapshot is faithful is answered by
// GameSnapshot.Restorable rather than by an error. A caller writing
// restore points wants the predicate; a caller writing diagnostics
// wants the file either way.
//
// Concurrency: takes a read lock, like Clone.
func (g *Game) CaptureSnapshot() *GameSnapshot {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.captureSnapshotLocked()
}

// CaptureRestorePoint is CaptureSnapshot for the room's restore-point
// writer (#3823). The one difference is the event log: the snapshot's
// Events is the live log itself, capped at its current length, not a
// copy, and the log's EventLogGeneration is returned with it.
//
// The share is safe because the log is append-only under one
// generation (projection_cache.go): nothing writes an index below the
// capped length while the generation holds, and an append past the cap
// reallocates rather than writing into the shared array. Copying 5,000
// events on every commit was most of the capture's bytes, and the
// writer only reads them, to encode each one once
// (EncodedEventLog). A caller that might write to the snapshot's
// Events uses CaptureSnapshot.
//
// Concurrency: takes a read lock, like CaptureSnapshot.
func (g *Game) CaptureRestorePoint() (*GameSnapshot, uint64) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.captureSnapshotEventsLocked(false), g.eventLogGen
}

// captureSnapshotLocked is the unlocked variant. Caller must hold g.mu.
func (g *Game) captureSnapshotLocked() *GameSnapshot {
	return g.captureSnapshotEventsLocked(true)
}

// captureSnapshotEventsLocked is captureSnapshotLocked with a choice of
// copying the event log (copyEvents) or sharing it capped at its
// length (CaptureRestorePoint). Caller must hold g.mu.
func (g *Game) captureSnapshotEventsLocked(copyEvents bool) *GameSnapshot {
	s := &GameSnapshot{
		Schema:                 SnapshotSchemaVersion,
		TakenAt:                time.Now().UTC(),
		ID:                     g.ID,
		CreatedAt:              g.CreatedAt,
		State:                  g.State,
		Turn:                   g.Turn,
		MulligansOpen:          g.MulligansOpen,
		OpeningRoll:            cloneOpeningRoll(g.OpeningRoll),
		PendingDealSeat:        cloneIntPtr(g.PendingDealSeat),
		Monarch:                g.Monarch,
		HeadChef:               g.HeadChef,
		Initiative:             g.Initiative,
		DayNight:               snapshotDayNight(g.DayNight),
		Settings:               g.Settings,
		StartingSeat:           g.StartingSeat,
		SplitSecondActive:      g.SplitSecondActive,
		TurnOrderReversed:      g.TurnOrderReversed,
		NeighboursOutWinSource: g.NeighboursOutWinSource,
		Outcome:                cloneGameOutcome(g.Outcome),
		EventSeq:               g.eventSeq,
		EventBatch:             g.eventBatch,
		ResolutionOpen:         g.resolutionOpen,
		ActiveSeatLeftPending:  g.ActiveSeatLeftPending,
		TurnChangePending:      g.TurnChangePending,
		TurnEndPending:         g.TurnEndPending,
		WallTimers:             snapshotWallTimers(g.wallClock, g.WallTimers, wallNow()),
		RestartPending:         cloneGameRestart(g.RestartPending),
		RestartTail:            cloneGameRestart(g.RestartTail),
		Match:                  cloneMatch(g.Match),
		turnSeqPresent:         true,
	}
	s.OncePerBatchFired = copyStringUint64Map(g.oncePerBatchFired)
	s.StagedBatchTriggers = snapshotStagedBatchTriggers(g.stagedBatchTriggers, g.Events)
	s.BatchLifeLost = snapshotBatchLifeLost(g.batchLifeLost)
	s.PreventionFollowUps = clonePreventionFollowUps(g.preventionFollowUps)
	s.AnnouncedBlocks, s.AnnouncedAlsoBlocks = splitAnnouncedBlocks(g.announcedBlocks)
	s.BlockedAttackers = copyBoolMap(g.blockedAttackers)
	s.AnnouncedAttacks = copyBoolMap(g.announcedAttacks)
	s.AttackDefenders = copyUUIDPairMap(g.attackDefenders)
	s.AttackBands = copyUUIDPairMap(g.attackBands)
	s.BlocksDeclared = copyBoolMap(g.blocksDeclared)
	s.BlocksHeld = copyBoolMap(g.blocksHeld)
	s.BlockDeclarationClosed = g.blockDeclarationClosed
	s.AttacksDeclared = g.attacksDeclared
	s.CombatHadAttackers = g.combatHadAttackers
	s.FirstStrikeStepParticipants = copyBoolMap(g.firstStrikeStepParticipants)
	s.LastStrikeStepParticipants = copyBoolMap(g.lastStrikeStepParticipants)
	s.HadToAttack = copyBoolMap(g.hadToAttack)
	cen := &s.Continuations

	s.Battlefield = snapshotZone(g.Battlefield, cen)
	s.Stack = snapshotZone(g.Stack, cen)
	s.Exile = snapshotZone(g.Exile, cen)
	s.PhasedOut = snapshotZone(g.PhasedOut, cen)
	s.Planechase = snapshotPlanechase(g, cen)

	s.Seats = make([]playerSnapshot, len(g.Seats))
	for i, p := range g.Seats {
		s.Seats[i] = snapshotPlayer(p, cen)
	}

	// StackMeta: map → Seq-ordered slice. Sorting is what makes two
	// captures of one state byte-identical, which in turn is what
	// lets an operator diff restore points.
	if len(g.StackMeta) > 0 {
		s.StackMeta = make([]stackItemSnapshot, 0, len(g.StackMeta))
		for _, it := range g.StackMeta {
			s.StackMeta = append(s.StackMeta, snapshotStackItem(g, it, cen))
		}
		sort.Slice(s.StackMeta, func(i, j int) bool {
			if s.StackMeta[i].Seq != s.StackMeta[j].Seq {
				return s.StackMeta[i].Seq < s.StackMeta[j].Seq
			}
			// Seq is unique in practice; the ID tiebreak keeps the
			// order total anyway so the sort never depends on map order.
			return s.StackMeta[i].ID.String() < s.StackMeta[j].ID.String()
		})
	}
	if len(g.PendingTriggers) > 0 {
		s.PendingTriggers = make([]stackItemSnapshot, len(g.PendingTriggers))
		for i, it := range g.PendingTriggers {
			s.PendingTriggers[i] = snapshotStackItem(g, it, cen)
		}
	}
	if len(g.DelayedTriggers) > 0 {
		s.DelayedTriggers = make([]delayedTriggerSnapshot, len(g.DelayedTriggers))
		for i, d := range g.DelayedTriggers {
			s.DelayedTriggers[i] = snapshotDelayedTrigger(d, cen)
		}
	}
	s.ExtraTurns = cloneExtraTurns(g.ExtraTurns)
	s.Teams = append([]TeamTotals(nil), g.Teams...)
	s.InfluenceSeats = g.InfluenceSeats
	s.NextExtraRef = g.NextExtraRef
	s.TurnPlan = clonePlan(g.TurnPlan)
	s.NextPhaseID = g.NextPhaseID
	s.PhaseEffects = clonePhaseEffects(g.PhaseEffects)
	// ADR 0041 phase 3 (#1497): data, so carried whole and never
	// counted by the census.
	s.ScopedEffects = deepCopyScopedEffects(g.ScopedEffects)

	s.LoyaltyActivatedThisTurn = copyBoolMap(g.LoyaltyActivatedThisTurn)
	s.LoyaltyActivatedTwiceThisTurn = copyBoolMap(g.LoyaltyActivatedTwiceThisTurn)
	s.LoyaltyExtraActivationsThisTurn = copyIntMap(g.LoyaltyExtraActivationsThisTurn)
	s.LoyaltyExtraActivationsUsedThisTurn = copyNestedIntMap(g.LoyaltyExtraActivationsUsedThisTurn)
	s.LoyaltyTwiceThisTurn = copyBoolMap(g.LoyaltyTwiceThisTurn)
	s.TapForeignLandsThisTurn = copyBoolMap(g.TapForeignLandsThisTurn)
	s.LoyaltyPermanentTwiceThisTurn = copyBoolMap(g.LoyaltyPermanentTwiceThisTurn)
	s.LoyaltyPermanentExtraThisTurn = copyIntMap(g.LoyaltyPermanentExtraThisTurn)
	s.LoyaltyPermanentExtraUsedThisTurn = copyIntMap(g.LoyaltyPermanentExtraUsedThisTurn)
	s.SpellsCastThisTurn = copyTallyMap(g.SpellsCastThisTurn)
	s.ForetoldThisTurn = copyIntMap(g.ForetoldThisTurn)
	s.DilemmasFacedThisTurn = copyIntMap(g.DilemmasFacedThisTurn)
	s.PilesOrGuessesThisTurn = copyUUIDs(g.PilesOrGuessesThisTurn)
	s.LandsPlayedThisTurn = copyIntMap(g.LandsPlayedThisTurn)
	s.ExtraLandDropsThisTurn = copyIntMap(g.ExtraLandDropsThisTurn)
	s.DrawnThisTurn = copyUUIDListMap(g.DrawnThisTurn)
	s.DrawnThisStep = copyIntMap(g.DrawnThisStep)
	s.TurnTally = cloneTurnTally(g.TurnTally)
	s.Activations = cloneActivationTally(g.Activations)
	s.OnlyOnceTriggered = copyStringIntMap(g.OnlyOnceTriggered)
	s.AbilityCountsEver = copyStringIntMap(g.AbilityCountsEver)
	s.LoopNotice = cloneLoopNotice(g.LoopNotice)
	s.LoopThreshold = g.LoopThreshold
	s.LoopRecording = cloneLoopRecording(g.LoopRecording)
	s.LoopCycle = cloneLoopCycle(g.LoopCycle)
	s.DiscardPending = copyIntMap(g.DiscardPending)

	if len(g.Promises) > 0 {
		s.Promises = make([]promiseSnapshot, 0, len(g.Promises))
		for k, v := range g.Promises {
			s.Promises = append(s.Promises, promiseSnapshot{From: k.From, To: k.To, Count: v})
		}
		sort.Slice(s.Promises, func(i, j int) bool {
			if s.Promises[i].From != s.Promises[j].From {
				return s.Promises[i].From.String() < s.Promises[j].From.String()
			}
			return s.Promises[i].To.String() < s.Promises[j].To.String()
		})
	}

	if g.Vote != nil {
		s.Vote = cloneVote(g.Vote)
	}
	s.PlayerControls = clonePlayerControls(g.PlayerControls)
	s.DeclarationControls = slices.Clone(g.DeclarationControls)
	s.AttackHandoff = cloneAttackHandoff(g.AttackHandoff)

	if len(g.PendingChoices) > 0 {
		keyedFrames := false
		s.PendingChoices = make([]pendingChoiceSnapshot, 0, len(g.PendingChoices))
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			key := g.replacementFrameKeyable(c)
			pc := snapshotPendingChoiceFrame(c, cen, key != "")
			if t := snapshotKeyedTail(c.scryThen); t != nil && carriesLookAtThen(c.Kind) {
				// #4253 slice 3: the look-at's keyed "then".
				pc.ScryThen, pc.PickThen = t, t.Key
			}
			if t := snapshotKeyedTail(c.pickTail); t != nil && carriesPickTail(c.Kind) {
				// #4253 slice 8: a keyed choose_cards pick's tail.
				pc.PickTail = t
			}
			pc.SourceShield = snapshotSourceShield(c.sourceShield)
			if t := snapshotKeyedTail(c.nameThen); t != nil && carriesValueThen(c.Kind) {
				// #4253 slice 10c: the card-name prompt's keyed "then"; since
				// the sweep's second pass, a colour or creature-type prompt's too.
				pc.NameThen, pc.PickThen = t, t.Key
			}
			if k := c.libraryOrderKeyed; k != nil && c.Kind == PendingChoicePutInLibrary {
				// #4301: the ordering prompt's keyed "then".
				pc.LibraryOrder = snapshotLibraryOrder(k)
				pc.PickThen = k.then.Ref.key
			}
			if sp := snapshotSearchPrompt(c); sp != nil {
				// #4253 slice 5: the search prompt's frame, as data.
				pc.SearchPrompt, pc.PickThen = sp, searchPromptKey(sp)
			}
			if d := snapshotDivideShield(c.DivideShield); d != nil && c.Kind == PendingChoiceDivideShield {
				// #4361 S16: the divide_shield prompt and its landing step.
				pc.DivideShield, pc.PickThen = d, DivideShieldLandKey
			}
			if d := c.dice; d != nil && c.Kind == PendingChoiceOptionPick {
				// #4307: a paused dice roll.
				pc.DiceRoll = snapshotDiceRollPause(d)
			}
			if c.Kind == PendingChoiceDamageAssignment && g.heldCombatDamage != nil {
				// #4362: a prompt of a held combat damage step, whose
				// held damage is written below.
				pc.PickThen = HeldCombatDamageKey
			}
			if key != "" {
				// #4253: the frame is data; it is written, not counted.
				pc.ReplacementResume = g.snapshotReplacementResume(c.replacementResume, cen)
				pc.PickThen = key
				keyedFrames = true
			}
			s.PendingChoices = append(s.PendingChoices, pc)
		}
		// #4361 S17: the entries frozen behind a discard or a sacrifice
		// one of these prompts is pausing.
		if s.FrozenEntries = g.snapshotFrozenEntriesLocked(cen); len(s.FrozenEntries) > 0 {
			keyedFrames = true
		}
		// #4522: the moves parked behind a token creation one of these
		// prompts is pausing.
		if s.MovesAwaitingTokens = g.snapshotMovesAwaitingTokensLocked(cen); len(s.MovesAwaitingTokens) > 0 {
			keyedFrames = true
		}
		if keyedFrames {
			s.ReplacementSerials, s.NextReplacementSerial = g.snapshotReplacementSerials()
			// #4389: staged tokens are written only here, and none is
			// staged without a frame. A token is staged only by a
			// creation's entry walk (enterCreatedTokensKeyedLocked,
			// enterCreatedTokensTogetherLocked) and leaves the staging
			// area as it lands (landEntryLocked's takeEnteringTokenLocked)
			// or is dropped (dropEnteringTokenLocked: a step that ran, a
			// batch that stopped, an entry replaced away). The walk is
			// synchronous, so a token is still staged after the action
			// only when an entry stopped on errReplacementPending, and
			// every prompt that bail queues holds a replacementResume
			// frame (or, for a discard or sacrifice, a frozen entry): a
			// keyed one sets keyedFrames, and any other is counted above
			// (snapshotPendingChoiceFrame), so that table is no restore
			// point.
			for _, c := range g.enteringTokens {
				s.EnteringTokens = append(s.EnteringTokens, snapshotCard(c, cen))
			}
			// #4404: an Attraction's open is set only by its entry, and
			// a paused one holds a frame like any other entry, keyed or
			// counted.
			s.AttractionEntering = uuidPtrOrNil(g.attractionEntering)
		}
	} else if len(g.frozenEntries) > 0 {
		// #4361 S17: a frozen entry with no prompt open has lost the
		// action that would resume it. Never expected; counted, so a
		// restart rewinds rather than guessing.
		cen.ChoiceResumeFrames++
		cen.note("an entry frozen behind its discard or sacrifice with no prompt open")
	} else if len(g.movesAwaitingTokens) > 0 {
		// #4522: likewise a move parked behind a token creation.
		cen.ChoiceResumeFrames++
		cen.note("a move parked behind its token creation with no prompt open")
	}
	// #3665: a combat damage step's damage held behind its
	// damage-assignment prompts. #4362: written as data, and each open
	// prompt of the step names it (HeldCombatDamageKey). A hold with no
	// prompt open is settled by the next state check and never seen at a
	// capture; one would have no prompt to carry the key an older binary
	// refuses, so it is counted rather than written.
	if g.heldCombatDamage != nil {
		if g.damageAssignmentPendingLocked() {
			s.HeldCombatDamage = snapshotHeldCombatDamage(g.heldCombatDamage)
		} else {
			cen.ChoiceResumeFrames++
			cen.note("combat damage step holds its damage with no damage_assignment prompt open")
		}
	}
	// #2040: the rest of a damage instruction parked behind a prompt
	// its instance's prevention follow-up asked. A closure is not
	// carried, so a restart rewinds to before the damage; #4253: a keyed
	// one (damage_keyed.go) is written. The owed follow-ups themselves
	// are data (PreventionFollowUps).
	s.FollowUpParks = snapshotFollowUpParks(g.followUpParks)
	// #4361 S16: the divisions and redirection orders held for an
	// instance whose damage waits on a prompt.
	s.ShieldDivisions = snapshotShieldDivisions(g.shieldDivisions)
	s.RedirectOrders = snapshotRedirectOrders(g.redirectOrders)
	// #4389: the life totals those instances began with.
	s.DamageInstanceLives = snapshotDamageInstanceLives(g.damageInstanceLives)
	// #2789: a modal item's later bullets parked behind one of those
	// prompts (mode_walk.go).
	s.PausedModeWalk = snapshotModeWalk(g, g.pausedModeWalk, cen)
	// #4012: an effect's later steps parked behind one of them
	// (step_walk.go).
	s.PausedStepWalk = snapshotStepWalk(g, g.pausedStepWalk, cen)
	// #4163: what an earlier step handed a later one, plain data.
	s.StepRecords = cloneStepRecords(g.stepRecords)
	// #3613: the end of the resolution parked behind those prompts.
	s.PausedResolutionTail = snapshotResolutionTail(g, g.pausedResolutionTail, cen)
	// #4290: the prompted runs in flight, every one keyed and written
	// (the closure form is gone, #4361).
	s.PromptRuns = snapshotPromptRuns(g.promptRuns)
	s.ParkedDraws = snapshotParkedDraws(g.parkedDraws)

	switch n := len(g.Events); {
	case n == 0:
	case copyEvents:
		s.Events = make([]Event, n)
		copy(s.Events, g.Events)
	default:
		s.Events = g.Events[:n:n]
	}

	if len(g.lastKnownBattlefield) > 0 {
		s.LastKnownBattlefield = make(map[uuid.UUID]Characteristic, len(g.lastKnownBattlefield))
		for k, v := range g.lastKnownBattlefield {
			s.LastKnownBattlefield[k] = v
		}
	}
	if len(g.lastKnownTriggerIdentity) > 0 {
		s.LastKnownTriggerIdentity = make(map[uuid.UUID]triggerIdentityLKI, len(g.lastKnownTriggerIdentity))
		for k, v := range g.lastKnownTriggerIdentity {
			s.LastKnownTriggerIdentity[k] = v
		}
	}
	if len(g.lastKnownCounters) > 0 {
		s.LastKnownCounters = make(map[uuid.UUID]map[string]int, len(g.lastKnownCounters))
		for k, v := range g.lastKnownCounters {
			s.LastKnownCounters[k] = copyStringIntMap(v)
		}
	}
	s.LastKnownPermanents = cloneLastKnownPermanents(g.lastKnownPermanents)
	s.LastKnownStack = snapshotLastKnownStack(g.lastKnownStack, cen)
	s.LastKnownAbilities = snapshotLastKnownAbilities(g.lastKnownAbilities)
	s.Resolving = snapshotResolving(g, cen)

	// The turn-scoped block-rule registry retired with ADR 0041 tier
	// 3b, alongside its replacement twin: a Gingerbrute is a
	// ScopedEffect record now, carried above. Nothing increments
	// cen.TurnScopedBlockRules any more.
	// BuiltinReplacements and Listeners are deliberately NOT counted:
	// both are process-lifetime singletons installed by NewGame, so
	// the new binary rebuilds them itself. See restoreGame.

	s.RNG = snapshotRNG(g)
	s.SourceOrdinals = cloneSourceOrdinals(g.sourceOrdinals)
	s.SourceOrdinalNext = g.sourceOrdinalNext
	s.TableRollNext = g.tableRollNext
	s.LayerVersion = g.layerVersion.Load()
	s.LastResolvedVersion = g.lastResolvedVersion.Load()
	return s
}

func snapshotRNG(g *Game) rngSnapshot {
	if g.rngKey == ([32]byte{}) {
		return rngSnapshot{Kind: rngKindNone}
	}
	return rngSnapshot{
		Kind:     rngKindKeyed,
		Key:      append([]byte(nil), g.rngKey[:]...),
		Counters: snapshotRNGCounters(g.rngCounters),
		Turn:     g.rngTurn,
	}
}

// snapshotRNGCounters copies the counters, writing an empty map as
// nil so a capture -> JSON -> restore -> capture round trip is exact
// (the JSON field is omitempty).
func snapshotRNGCounters(m map[string]uint64) map[string]uint64 {
	if len(m) == 0 {
		return nil
	}
	return cloneRNGCounters(m)
}

// snapshotCompanionZone is snapshotZone for Player.Companion, which is
// written only while it holds a card (ADR 0172 §4), so a file with no
// companion waiting is byte-for-byte the shape it was before.
// Player.Sideboard rides the same pair (ADR 0191 §4).
func snapshotCompanionZone(z *Zone, cen *ContinuationCensus) *zoneSnapshot {
	if z == nil || len(z.Cards) == 0 {
		return nil
	}
	return snapshotZone(z, cen)
}

// restoredSideboardPool is Player.HasSideboard from a file: the key, or,
// for a file from before the key, a card in the container that the deck
// seated as its sideboard (Card.IsSideboard, saved since the first
// sideboard). The container alone says nothing (#9636): a card minted from
// the collection, or put outside the game by an effect, lies there too.
func restoredSideboardPool(p *playerSnapshot) bool {
	if p.HasSideboard {
		return true
	}
	return p.Sideboard != nil && slices.ContainsFunc(p.Sideboard.Cards, func(c cardSnapshot) bool { return c.IsSideboard })
}

// restoreCompanionZone is restoreZone for Player.Companion: absent
// stays nil, which is "no companion waiting" (ADR 0172 §4).
func restoreCompanionZone(z *zoneSnapshot) *Zone {
	if z == nil {
		return nil
	}
	return restoreZone(z, ZoneOutside)
}

// planechaseSnapshot mirrors a Planechase table's state (ADR 0216 §3):
// PlanechaseState's plain fields and the two planar containers, written
// and read by the attraction deck's pair (snapshotCompanionZone,
// restoreCommandPile). Every field is omitempty, so the object is as
// small as the table's state.
type planechaseSnapshot struct {
	Mode       PlanarDeckMode `json:"mode,omitempty"`
	Controller uuid.UUID      `json:"controller,omitempty"`
	Deck       *zoneSnapshot  `json:"deck,omitempty"`
	FaceUp     *zoneSnapshot  `json:"faceUp,omitempty"`
	DieTurnSeq int            `json:"dieTurnSeq,omitempty"`
	DieRolls   int            `json:"dieRolls,omitempty"`
	// BlankIsChaos is PlanechaseState.BlankIsChaos (ADR 0216 slice 5,
	// Chaotic Aether). omitempty: additive.
	BlankIsChaos bool `json:"blankIsChaos,omitempty"`
	// RolledTurnSeq and Rolled are PlanechaseState's planar die rolls
	// this turn by roller (seam S7-02). omitempty: additive.
	RolledTurnSeq int               `json:"rolledTurnSeq,omitempty"`
	Rolled        []PlanarRollCount `json:"rolled,omitempty"`
	// NoPlanarDie is PlanechaseState.NoPlanarDie (S82 seam S10-05).
	// omitempty: additive; absent is a Planechase table's die.
	NoPlanarDie bool `json:"noPlanarDie,omitempty"`
	// DieRollsBy is PlanechaseState.DieRollsBy (CR 901.12d). omitempty:
	// additive; absent is a table with one active player a turn.
	DieRollsBy []PlanarRollCount `json:"dieRollsBy,omitempty"`
}

// snapshotPlanechase captures the planar state, nil for a table that
// has none (the option off, which is every table but a Planechase one).
func snapshotPlanechase(g *Game, cen *ContinuationCensus) *planechaseSnapshot {
	if g.Planechase == nil && g.PlanarDeck == nil && g.PlanarFaceUp == nil {
		return nil
	}
	out := &planechaseSnapshot{
		Deck:   snapshotCompanionZone(g.PlanarDeck, cen),
		FaceUp: snapshotCompanionZone(g.PlanarFaceUp, cen),
	}
	if ps := g.Planechase; ps != nil {
		out.Mode = ps.Mode
		out.Controller = ps.Controller
		out.DieTurnSeq = ps.DieTurnSeq
		out.DieRolls = ps.DieRolls
		out.BlankIsChaos = ps.BlankIsChaos
		out.RolledTurnSeq = ps.RolledTurnSeq
		out.Rolled = append([]PlanarRollCount(nil), ps.Rolled...)
		out.NoPlanarDie = ps.NoPlanarDie
		out.DieRollsBy = append([]PlanarRollCount(nil), ps.DieRollsBy...)
	}
	return out
}

// restoreInto puts the planar state back on g. A nil snapshot is a
// table without Planechase and leaves all three fields nil. An empty
// container restores as nil and is made again on first use
// (planarDeckForLocked, planarFaceUpLocked).
func (s *planechaseSnapshot) restoreInto(g *Game) {
	if s == nil {
		return
	}
	g.Planechase = &PlanechaseState{
		Mode:         s.Mode,
		Controller:   s.Controller,
		DieTurnSeq:   s.DieTurnSeq,
		DieRolls:     s.DieRolls,
		BlankIsChaos: s.BlankIsChaos,

		RolledTurnSeq: s.RolledTurnSeq,
		Rolled:        append([]PlanarRollCount(nil), s.Rolled...),
		NoPlanarDie:   s.NoPlanarDie,
		DieRollsBy:    append([]PlanarRollCount(nil), s.DieRollsBy...),
	}
	g.PlanarDeck = restoreCommandPile(s.Deck)
	g.PlanarFaceUp = restoreCommandPile(s.FaceUp)
}

// restoreCommandPile is restoreZone for Player.AttractionDeck and
// Player.Junkyard (ADR 0207 §5): absent stays nil, which is "none".
func restoreCommandPile(z *zoneSnapshot) *Zone {
	if z == nil {
		return nil
	}
	return restoreZone(z, ZoneCommand)
}

func snapshotZone(z *Zone, cen *ContinuationCensus) *zoneSnapshot {
	if z == nil {
		return nil
	}
	out := &zoneSnapshot{Kind: z.Kind, Owner: z.Owner}
	if len(z.Cards) > 0 {
		out.Cards = make([]cardSnapshot, len(z.Cards))
		for i, c := range z.Cards {
			out.Cards[i] = snapshotCard(c, cen)
		}
	}
	return out
}

// abilityCatalogKey is the key a card's instance-carried ability
// closures are re-derived under, and it is deliberately ONE function
// so that the census (capture) and the rebuild (restore) can never
// disagree about what is recoverable. A counter that answered a
// different question from the code it guards would be worse than no
// counter at all.
//
// The oracle ID first, the token key second: CR 707.2 again — a token
// COPY carries the copied card's oracle ID and must resolve to that
// card, never to a token entry. The two are never both set on one
// object, so the order only ever settles the empty cases.
//
// Deliberately NOT CatalogKey: this is the key restore will have,
// off a decoded file, before the card is in a zone or a layer cache
// exists. CatalogKey's face suffix and CR 708.2a silence are
// questions about a LIVE object, and asking them here would make the
// census depend on state the restoring binary has not rebuilt yet.
func abilityCatalogKey(oracleID, tokenKey string) string {
	if oracleID != "" {
		return oracleID
	}
	return tokenKey
}

// restoreAbilityKey is abilityCatalogKey for a decoded snapshot card.
func restoreAbilityKey(c *cardSnapshot) string {
	return abilityCatalogKey(c.OracleID, c.TokenKey)
}

// intrinsicAbilitiesLost reports whether the ability closures carried
// on THIS object would be lost by a capture → restore round trip —
// the one question ContinuationCensus.IntrinsicAbilityCards is
// counting.
//
// It asks the registry rather than asking after an oracle ID (#521).
// The old predicate was `has instance abilities && no oracle ID`,
// which counted a Treasure token — four fields of plain data, every
// closure slot on its ManaAbilityShape nil — as an unrestorable
// continuation, and so refused to write a restore point for as long
// as one sat on the battlefield. A token template's abilities are now
// registered under its token key, so the honest question is whether
// the catalog can hand them back.
//
// The COUNT is what it compares, not mere presence, and that is the
// half that keeps the counter reachable: an ability stamped onto one
// instance at runtime, over and above whatever its entry declares,
// has no catalog entry of its own and is still lost. Restore rebuilds
// the catalog's list wholesale, so a card holding more abilities than
// its entry declares comes back with the extra one missing — which
// is exactly what this must keep counting.
func intrinsicAbilitiesLost(c Card) bool {
	mana, activated := len(c.ManaAbilities), len(c.ActivatedAbilities)
	if mana == 0 && activated == 0 {
		return false
	}
	key := abilityCatalogKey(c.OracleID, c.TokenKey)
	if key == "" {
		return true
	}
	if mana > 0 && (CatalogManaAbilities == nil || len(CatalogManaAbilities(key)) < mana) {
		return true
	}
	if activated > 0 && (CatalogActivatedAbilities == nil || len(CatalogActivatedAbilities(key)) < activated) {
		return true
	}
	return false
}

func snapshotCard(c Card, cen *ContinuationCensus) cardSnapshot {
	variableToughness := c.VariableToughness
	out := cardSnapshot{
		InstanceID:                 c.InstanceID,
		Name:                       c.Name,
		ScryfallID:                 c.ScryfallID,
		TokenArtOnly:               c.TokenArtOnly,
		OracleID:                   c.OracleID,
		TokenKey:                   c.TokenKey,
		TypeLine:                   c.TypeLine,
		Power:                      c.Power,
		Toughness:                  c.Toughness,
		VariableToughness:          &variableToughness,
		ManaCost:                   c.ManaCost,
		ProducedMana:               copyStrings(c.ProducedMana),
		Colors:                     copyStrings(c.Colors),
		ColorIdentity:              copyStrings(c.ColorIdentity),
		StartingLoyalty:            c.StartingLoyalty,
		StartingLoyaltyKnown:       c.StartingLoyaltyKnown,
		Combined:                   c.Combined,
		Keywords:                   copyStrings(c.Keywords),
		GrantedAbilities:           copyStrings(c.GrantedAbilities),
		ColorCDADropped:            c.ColorCDADropped,
		PTCDADropped:               c.PTCDADropped,
		Layout:                     c.Layout,
		Faces:                      copyFaces(c.Faces),
		ActiveFace:                 c.ActiveFace,
		PrintedSelf:                copyPrintedValues(c.PrintedSelf),
		DurationCopyBase:           copyPrintedValues(c.DurationCopyBase),
		FullTextBase:               copyPrintedValues(c.FullTextBase),
		SpecializedFrom:            copyPrintedValues(c.SpecializedFrom),
		CastAs:                     c.CastAs.clone(),
		CastAsChosen:               copyStrings(c.CastAsChosen),
		CastAsTurn:                 c.CastAsTurn,
		NeedsEffect:                c.NeedsEffect,
		PrintsManaAbility:          c.PrintsManaAbility,
		PrintsTapAbility:           c.PrintsTapAbility,
		ManaAbilityText:            c.ManaAbilityText,
		NoAbilitiesText:            c.NoAbilitiesText,
		KeywordsOnlyText:           c.KeywordsOnlyText,
		WarpText:                   c.WarpText,
		FlashbackText:              c.FlashbackText,
		ArtifactTextRef:            c.ArtifactTextRef,
		Owner:                      c.Owner,
		Controller:                 c.Controller,
		Tapped:                     c.Tapped,
		Flipped:                    c.Flipped,
		SleevedTransformed:         c.SleevedTransformed,
		NextUntapSkips:             snapshotUntapSkips(c.NextUntapSkips),
		BattleX:                    c.BattleX,
		BattleY:                    c.BattleY,
		Counters:                   copyStringIntMap(c.Counters),
		CounterStampedAt:           copyStringInt64Map(c.CounterStampedAt),
		IsCommander:                c.IsCommander,
		CommanderColor:             c.CommanderColor,
		RememberedChoice:           c.RememberedChoice,
		CommanderOf:                c.CommanderOf,
		IsCompanion:                c.IsCompanion,
		IsSignatureSpell:           c.IsSignatureSpell,
		IsSideboard:                c.IsSideboard,
		AstrotoriumBack:            c.AstrotoriumBack,
		AttractionLights:           append([]int(nil), c.AttractionLights...),
		DeckChoices:                append([]string(nil), c.DeckChoices...),
		Printed:                    c.Printed.Clone(),
		PrintingOverride:           c.PrintingOverride.Clone(),
		HandModifier:               c.HandModifier,
		LifeModifier:               c.LifeModifier,
		ContraptionBack:            c.ContraptionBack,
		Sprocket:                   c.Sprocket,
		Stickers:                   append([]PlacedSticker(nil), c.Stickers...),
		CommanderReturnDue:         c.CommanderReturnDue,
		AttackingTarget:            c.AttackingTarget,
		ExertOnAttack:              c.ExertOnAttack,
		EnlistOnAttack:             uuidPtrOrNil(c.EnlistOnAttack),
		BlockingTarget:             c.BlockingTarget,
		AlsoBlocking:               copyUUIDSlice(c.AlsoBlocking),
		GoadedBy:                   c.LatestGoader(),
		Goads:                      snapshotGoads(c.Goads),
		DamageMarked:               c.DamageMarked,
		RegenerationShields:        c.RegenerationShields,
		RegenerationCounterShields: c.RegenerationCounterShields,
		RegenerationDrawers:        append([]uuid.UUID(nil), c.RegenerationDrawers...),
		FaceDown:                   c.FaceDown,
		FaceDownKind:               c.FaceDownKind,
		FaceDownListed:             c.FaceDownListed.clone(),
		FaceTurnedAt:               c.FaceTurnedAt,
		KnownBy:                    copyBoolMap(c.KnownBy),
		EnteredBattlefieldAt:       c.EnteredBattlefieldAt,
		EntryOrdinal:               c.EntryOrdinal,
		ObjectEpoch:                c.ObjectEpoch,
		TurnOvers:                  c.TurnOvers,
		ControlledSinceUpkeep:      c.ControlledSinceUpkeep,
		SummonedThisTurn:           c.SummonedThisTurn,
		UntappedAsTurnBeganSeq:     c.UntappedAsTurnBeganSeq,
		PutInGraveyardFrom:         c.PutInGraveyardFrom,
		PutInGraveyardThisTurn:     c.PutInGraveyardThisTurn,
		Surveilled:                 c.Surveilled,
		Milled:                     c.Milled,
		SuspendGranted:             c.SuspendGranted,
		ExileCountdown:             exileCountdownToSnapshot(c.ExileCountdown),
		HauntedID:                  uuidPtrOrNil(c.HauntedID),
		HauntedEpoch:               c.HauntedEpoch,
		HauntingEpoch:              c.HauntingEpoch,
		ExileGrants:                exileGrantsToSnapshot(c.ExileGrants),
		MarkedLethalByDeathtouch:   c.MarkedLethalByDeathtouch,
		MarkedBySource:             append([]SourceMark(nil), c.MarkedBySource...),
		LostLastCounter:            c.LostLastCounter,
		PrintedPTKnown:             c.PrintedPTKnown,
		AttachedTo:                 c.AttachedTo,
		AttachedAt:                 c.AttachedAt,
		AttachedEpoch:              c.AttachedEpoch,
		AttachedPinned:             c.AttachedPinned,
		BaseController:             c.BaseController,
		NamedTribe:                 c.NamedTribe,
		Provenance:                 c.Provenance.Clone(),
		CraftedWith:                cloneObjectRefs(c.CraftedWith),
		DealtDamageThisGame:        cloneObjectRefs(c.DealtDamageThisGame),
		DealtDamageThisGameEpoch:   c.DealtDamageThisGameEpoch,
		Meld:                       c.Meld.clone(),
		MeldSplitFrom:              objectRefPtr(c.MeldSplitFrom),
		SplitSiblings:              cloneObjectRefs(c.SplitSiblings),
		ChosenColor:                c.ChosenColor,
		ChosenPlayer:               c.ChosenPlayer,
		ChosenSecondPlayer:         c.ChosenSecondPlayer,
		ChosenName:                 c.ChosenName,
		ChosenSecondName:           c.ChosenSecondName,
		PlanarChoices:              copyPlanarChoices(c.PlanarChoices),
		ChosenOption:               c.ChosenOption,
		SecretChoice:               c.SecretChoice,
		SecretChoiceBy:             c.SecretChoiceBy,
		ChosenNumber:               c.ChosenNumber,
		ForetoldOnTurnsBegun:       c.ForetoldOnTurnsBegun,
		TimesAttacked:              c.TimesAttacked,
		ChosenPermanent:            objectRefPtr(c.ChosenPermanent),
		LinkedPermanent:            objectRefPtr(c.LinkedPermanent),
		ChosenCard:                 objectRefPtr(c.ChosenCard),
		Notes:                      append([]string(nil), c.Notes...),
		Hosted:                     cloneObjectRefs(c.Hosted),
		PlayerNotes:                copyPlayerNotes(c.PlayerNotes),
		StoredDice:                 append([]int(nil), c.StoredDice...),
		Devoured:                   c.Devoured,
		DevouredTally:              c.DevouredTally,
		TributePaid:                c.TributePaid,
		Unearthed:                  c.Unearthed,
		ModesChosen:                copyModesChosen(c.ModesChosen),
		ClassLevel:                 c.ClassLevel,
		Solved:                     c.Solved,
		Harnessed:                  c.Harnessed,
		Monstrous:                  c.Monstrous,
		Renowned:                   c.Renowned,
		DealtCombatDamage:          c.DealtCombatDamage,
		DealtDamage:                c.DealtDamage,
		Bestowed:                   c.Bestowed,
		EnchantSwapped:             c.EnchantSwapped,
		EnchantReturned:            snapshotObjectRefPtr(c.EnchantReturned),
		ReturnedAura:               c.ReturnedAura,
		AuraFormEndBy:              uuidPtrOrNil(c.AuraFormEndBy),
		AuraFormEndCost:            c.AuraFormEndCost,
		Saddled:                    c.Saddled,
		SaddledBy:                  append([]ObjectRef(nil), c.SaddledBy...),
		Suspected:                  c.Suspected,
		SuspectedAt:                c.SuspectedAt,
		PairedWith:                 c.PairedWith,
		LostKeywords:               append([]string(nil), c.LostKeywords...),
		CopyLostAbilities:          copyLostAbilities(c.CopyLostAbilities),
		PerpetualKeywords:          append([]string(nil), c.PerpetualKeywords...),
		Perpetual:                  append([]PerpetualMod(nil), c.Perpetual...),
		Conjured:                   c.Conjured,
		NotFromStartingDeck:        c.NotFromStartingDeck,
		TokenCard:                  c.TokenCard,
		RingBearer:                 c.RingBearer,
		RingTemptations:            c.RingTemptations,
		Unlocked:                   c.Unlocked,
		Fused:                      c.Fused,
		Prepared:                   c.Prepared,
		PrepareCopy:                c.PrepareCopy,
		CardCopy:                   c.CardCopy,
		NoExtraTurnsFor:            c.NoExtraTurnsFor,
		PreparedBy:                 c.PreparedBy,
		Ransom:                     c.Ransom,
		HiddenBy:                   c.HiddenBy,
		ExiledWith:                 c.ExiledWith,
		ExiledWithAbility:          snapshotExiledWithAbility(c.ExiledWithAbility),
		ExiledWithTurn:             c.ExiledWithTurn,
		ExiledByAbilityOf:          uuidPtrOrNil(c.ExiledByAbilityOf),
		EncodedOn:                  snapshotEncodedOn(c.EncodedOn),
		CreatedWith:                snapshotEncodedOn(c.CreatedWith),
		EncodedAt:                  c.EncodedAt,
		PhasedOutBy:                c.PhasedOutBy,
		PhaseInLockedBy:            c.PhaseInLockedBy,
		PhaseInBarredBy:            c.PhaseInBarredBy,
		PhaseInBarredEpoch:         c.PhaseInBarredEpoch,
		PhaseInBarredFor:           c.PhaseInBarredFor,
		PhaseInBarredThroughPlayer: c.PhaseInBarredThroughPlayer,
		PhaseInBarredThroughTurn:   c.PhaseInBarredThroughTurn,
		PhaseInBarredWhileTapped:   c.PhaseInBarredWhileTapped,
		PhaseInBarredWhileFaceUp:   c.PhaseInBarredWhileFaceUp,
		PhaseInOnPlaneswalk:        c.PhaseInOnPlaneswalk,
		PhaseInOnVisitRollBy:       uuidPtrOrNil(c.PhaseInOnVisitRollBy),
		PhaseInOnVisitRollAtMost:   c.PhaseInOnVisitRollAtMost,
		PlanarTriggersTwice:        c.PlanarTriggersTwice,
		PhasedOutIndirect:          c.PhasedOutIndirect,
		TapOnPhaseIn:               c.TapOnPhaseIn,
		StartingDefense:            c.StartingDefense,
		ProtectorPlayerID:          c.ProtectorPlayerID,
		ManaAbilityCount:           len(c.ManaAbilities),
		ActivatedAbilityCount:      len(c.ActivatedAbilities),
		AbilitiesLostOnRestore:     c.AbilitiesLostOnRestore,
	}
	// #522: measure the catalog entry this card resolves to, so the
	// binary that restores the file can tell whether it still has it.
	if key := abilityCatalogKey(c.OracleID, c.TokenKey); IsAutoCard(key) {
		counts := catalogAbilityCounts(key)
		out.CatalogAbilities = &counts
	}
	// Intrinsic ability closures, censused only when the registry
	// cannot give them back (#521). See intrinsicAbilitiesLost.
	if intrinsicAbilitiesLost(c) {
		cen.IntrinsicAbilityCards++
		cen.note("intrinsic abilities the catalog cannot re-derive: %s", labelOr(c.Name, c.InstanceID.String()))
	}
	for i := range c.MeldedFrom {
		out.MeldedFrom = append(out.MeldedFrom, snapshotCard(c.MeldedFrom[i], cen))
	}
	for i := range c.MergedFrom {
		out.MergedFrom = append(out.MergedFrom, snapshotCard(c.MergedFrom[i], cen))
	}
	for i := range c.Underneath {
		out.Underneath = append(out.Underneath, snapshotCard(c.Underneath[i], cen))
	}
	return out
}

func snapshotPlayer(p *Player, cen *ContinuationCensus) playerSnapshot {
	out := playerSnapshot{
		ID:                          p.ID,
		Name:                        p.Name,
		Seat:                        p.Seat,
		StartingDeckSize:            p.StartingDeckSize,
		SeatedCommanders:            cloneSeatedCommanders(p.SeatedCommanders),
		StartingLife:                p.StartingLife,
		TypeEquivalences:            append([]TypeEquivalence(nil), p.TypeEquivalences...),
		DeclinedTokenTreatments:     append([]string(nil), p.DeclinedTokenTreatments...),
		Life:                        p.Life,
		Poison:                      p.Poison,
		Energy:                      p.Energy,
		Library:                     snapshotZone(p.Library, cen),
		Hand:                        snapshotZone(p.Hand, cen),
		Graveyard:                   snapshotZone(p.Graveyard, cen),
		Command:                     snapshotZone(p.Command, cen),
		Emblems:                     snapshotZone(p.Emblems, cen),
		Companion:                   snapshotCompanionZone(p.Companion, cen),
		Sideboard:                   snapshotCompanionZone(p.Sideboard, cen),
		AttractionDeck:              snapshotCompanionZone(p.AttractionDeck, cen),
		Junkyard:                    snapshotCompanionZone(p.Junkyard, cen),
		ContraptionDeck:             snapshotCompanionZone(p.ContraptionDeck, cen),
		Scrapheap:                   snapshotCompanionZone(p.Scrapheap, cen),
		CrankSprocket:               p.CrankSprocket,
		Archenemy:                   p.Archenemy,
		Team:                        p.Team,
		SchemeDeck:                  snapshotCompanionZone(p.SchemeDeck, cen),
		SchemesInMotionInstead:      append([]int(nil), p.SchemesInMotionInstead...),
		StickerSheetPool:            cloneStickerSheets(p.StickerSheetPool),
		StickerSheets:               cloneStickerSheets(p.StickerSheets),
		HasSideboard:                p.HasSideboard,
		Draft:                       cloneDraftRecord(p.Draft),
		CardPoolOutsideAtStart:      p.CardPoolOutsideAtStart,
		StartingDeckSet:             p.StartingDeckSet,
		OpeningHandStarts:           append([]uuid.UUID(nil), p.OpeningHandStarts...),
		BeginInGraveyardAsked:       p.BeginInGraveyardAsked,
		CommanderDamage:             copyIntMap(p.CommanderDamage),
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
		LossCause:                   string(p.LossCause),
		FinalBoard:                  cloneFinalBoard(p.FinalBoard),
		DepartedPermanents:          snapshotDepartedPermanents(p.DepartedPermanents, cen),
		Removed:                     p.Removed,
		HandKept:                    p.HandKept,
		MulliganDecided:             p.MulliganDecided,
		MulliganBottoming:           p.mulliganBottoming,
		TriggerOrderAlwaysAsk:       p.TriggerOrder == TriggerOrderAlways,
		TriggerOrder:                string(p.TriggerOrder),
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
		Dungeon:                     cloneDungeonState(p.Dungeon),
		CompletedDungeons:           append([]string(nil), p.CompletedDungeons...),
		AttemptedEmptyDraw:          p.AttemptedEmptyDraw,
		CommanderCasts:              copyIntMap(p.CommanderCasts),
		SignatureSpellOathbreakers:  copyUUIDPairMap(p.SignatureSpellOathbreakers),
		Counters:                    copyStringIntMap(p.Counters),
		MaxHandSize:                 p.MaxHandSize,
		MaxHandSizeAt:               p.MaxHandSizeAt,
		Speed:                       p.Speed,
		Coolness:                    p.Coolness,
		Affiliations:                p.Affiliations.Clone(),
		MaxLife:                     p.MaxLife,
		BuddyList:                   append([]string(nil), p.BuddyList...),
		Favorites:                   append([]string(nil), p.Favorites...),
		PsychicDamage:               p.PsychicDamage,
		LandDropsPerTurn:            p.LandDropsPerTurn,
	}
	if p.FirstSpellCast.ID != uuid.Nil {
		first := p.FirstSpellCast
		out.FirstSpellCast = &first
	}
	out.NonDeckSpellsCast = p.NonDeckSpellsCast
	// ADR 0018's eighth amendment (#3016): the remembered trigger orders.
	out.TriggerOrderMemory = copyTriggerOrderMemory(p.TriggerOrderMemory)
	if len(p.LifeHistory) > 0 {
		out.LifeHistory = make([]LifeChange, len(p.LifeHistory))
		copy(out.LifeHistory, p.LifeHistory)
	}
	if len(p.ManaPool) > 0 {
		out.ManaPool = make(ManaPool, len(p.ManaPool))
		for i, t := range p.ManaPool {
			out.ManaPool[i] = t.clone()
		}
	}
	out.CastPermissions = cloneCastPermissions(p.CastPermissions)
	out.Statics = clonePlayerStatics(p.Statics)
	return out
}

func snapshotStackItem(g *Game, s *StackItem, cen *ContinuationCensus) stackItemSnapshot {
	if s == nil {
		return stackItemSnapshot{}
	}
	return snapshotStackItemAs(s, oracleIDOfLocked(g, s.SourceCardID), cen)
}

// snapshotStackItemAs is snapshotStackItem with the source's oracle ID
// supplied: a spell in Game.lastKnownStack has left the stack, and the
// card it records is the one to read it from (a countered COPY is in
// no zone at all).
func snapshotStackItemAs(s *StackItem, oracleID string, cen *ContinuationCensus) stackItemSnapshot {
	out := stackItemSnapshot{
		ID:                   s.ID,
		Kind:                 s.Kind,
		Controller:           s.Controller,
		BaseController:       s.BaseController,
		Owner:                s.Owner,
		SourceCardID:         s.SourceCardID,
		SourceEpoch:          s.SourceEpoch,
		SourceObject:         s.SourceObject.stamped(),
		SourceTurnOvers:      s.SourceTurnOvers,
		SourceUntapped:       s.SourceUntapped,
		TargetsAreObjects:    s.TargetsAreObjects,
		GrantedBy:            uuidPtrOrNil(s.GrantedBy),
		Label:                s.Label,
		DoubledBy:            s.DoubledBy,
		DoubledByName:        s.DoubledByName,
		Targets:              copyTargetRefs(s.Targets),
		Spliced:              cloneSplicedTexts(s.Spliced),
		Payload:              copyTargetRefs(s.Payload),
		Trigger:              cloneTriggerContext(s.Trigger),
		Modes:                copyInts(s.Modes),
		XValue:               s.XValue,
		Distribution:         copyIntMap(s.Distribution),
		KeywordDivision:      cloneKeywordDivision(s.KeywordDivision),
		TargetChoosers:       copyTargetChoosers(s.TargetChoosers),
		TargetObjects:        cloneObjectRefs(s.TargetObjects),
		IllegalTargets:       copyTargetRefs(s.IllegalTargets),
		ModeChooser:          uuidPtrOrNil(s.ModeChooser),
		HoldPriority:         s.HoldPriority,
		CastFromZone:         s.CastFromZone,
		CastOrdinal:          s.CastOrdinal,
		AltCost:              s.AltCost,
		AltCostLabel:         s.AltCostLabel,
		MutateUnder:          s.MutateUnder,
		Foretold:             s.Foretold,
		ForetoldOnTurnsBegun: s.ForetoldOnTurnsBegun,
		OwnFlashCast:         s.OwnFlashCast,
		CastValues:           copyStringIntMap(s.CastValues),
		EntersTapped:         s.EntersTapped,
		EntryRolls:           copyInts(s.EntryRolls),
		FaceDown:             s.FaceDown,
		AltCostExiles:        s.AltCostExiles,
		SplitSecond:          s.SplitSecond,
		IsCopy:               s.IsCopy,
		Uncopyable:           s.Uncopyable,
		Cycling:              s.Cycling,
		ExileWithCounter:     s.ExileWithCounter,
		ExileAndPlot:         s.ExileAndPlot,
		ExileAndReturn:       s.ExileAndReturn,
		ExileAndSuspend:      s.ExileAndSuspend,
		ExileLinkedTo:        clonePermissionCardRefPtr(s.ExileLinkedTo),
		Seq:                  s.Seq,
		Ordered:              s.Ordered,
		// #3863
		ExileInsteadOfGraveyard:  s.ExileInsteadOfGraveyard,
		BottomInsteadOfGraveyard: s.BottomInsteadOfGraveyard,
		HandInsteadOfGraveyard:   s.HandInsteadOfGraveyard,
		Commutes:                 s.Commutes,
		Paid:                     clonePaidCost(s.Paid),
		HasEffect:                s.Effect != nil,
		HasTargetSpec:            s.targetSpec != nil,
		HasModeSpec:              s.modeSpec != nil,
		OracleID:                 oracleID,
		Body:                     s.Body,
		Params:                   effectParamsOrNil(s.Params),
	}
	out.CantBeCountered = copyCounterShieldMarks(s.CantBeCountered) // ADR 0106 §4 (#1806)
	out.PromisedCounters = copyPromisedCounters(s.PromisedCounters) // #1852
	out.HadConvoke = s.HadConvoke                                   // #5647
	out.TargetsAnnouncePending = s.TargetsAnnouncePending           // #1539
	out.Optional = cloneOptionalTrigger(s.Optional)                 // #2494
	// ADR 0041 P9 (#1497, tier 4): the census fold. An item is counted
	// ONCE, whatever it holds, because the question is one question —
	// can restore rebuild this item — and it has one of two answers:
	//
	//   - an Effect that is a bare closure cannot be rebuilt;
	//   - a target or mode clause can be rebuilt only when the item
	//     says where it came from: a SPELL by oracle ID, an ABILITY by
	//     its catalog row (Params.Ability, ability_ref.go, tier 4-1),
	//     or a CR 603.12 REFLEXIVE TRIGGER by its own Body registration
	//     (ReflexiveBody/reflexiveTargetSpecFor, tier 4-0).
	//
	// A KEYED item (a fired delayed trigger, ADR 0041 P2; a stamped
	// activated ability, or a reflexive trigger, P9) is data: restore
	// re-derives its Effect. StackTargetSpecs is retired: nothing
	// increments it.
	//
	// Tier 4-final (owner decision, 2026-09-25) retired StackEffects
	// too and folded what is left into IntrinsicAbilityCards: every
	// production path keys its item, and the one that cannot — an
	// ability carried on a card instance (Card.ActivatedAbilities),
	// which activatedAbilityRefFor never stamps — is that counter's own
	// subject. A hand-built item with a closure and no body (a test
	// fixture, a stubbed catalog row) lands here as well, so the census
	// still refuses to call a game holding one restorable.
	switch {
	case s.Effect != nil && s.Body == "":
		cen.IntrinsicAbilityCards++
		cen.note("stack effect: %s", labelOr(s.Label, string(s.Kind)))
	case (s.targetSpec != nil || s.modeSpec != nil) && !stackSpecsRederivable(out):
		cen.IntrinsicAbilityCards++
		cen.note("stack clause: %s", labelOr(s.Label, string(s.Kind)))
	}
	return out
}

// stackSpecsRederivable reports whether restore can rebuild this item's
// target and mode clauses: a spell from the catalog by oracle ID, a
// stamped ability from its catalog row, or a reflexive trigger from its
// own Body's registration (ADR 0041 P9, #1497, tier 4-0).
func stackSpecsRederivable(s stackItemSnapshot) bool {
	if spellSpecRederivable(s) {
		return true
	}
	if _, catalog := catalogBodySlot(s.Body); catalog && s.Params != nil && s.Params.Ability != nil {
		return true
	}
	if s.Body != "" && reflexiveTargetSpecFor(s.Body, s.SourceCardID, effectParamsValue(s.Params)) != nil {
		return true
	}
	if s.Body != "" && reflexiveModeSpecFor(s.Body, s.SourceCardID, effectParamsValue(s.Params)) != nil {
		return true
	}
	return false
}

// spellSpecRederivable reports whether restore can rebuild this
// item's targetSpec from the card catalog.
func spellSpecRederivable(s stackItemSnapshot) bool {
	return s.Kind == StackItemSpell && s.OracleID != "" && CatalogTargetSpec != nil
}

func oracleIDOfLocked(g *Game, cardID uuid.UUID) string {
	if cardID == uuid.Nil {
		return ""
	}
	if c := g.findCardByIDLocked(cardID); c != nil {
		return c.OracleID
	}
	return ""
}

// uuidPtrOrNil is id as a pointer, nil for the zero UUID, so an absent
// optional id is absent from the JSON rather than written as zeros.
func uuidPtrOrNil(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

// uuidOrNil is the inverse of uuidPtrOrNil.
func uuidOrNil(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil
	}
	return *id
}

func snapshotDelayedTrigger(d *DelayedTrigger, cen *ContinuationCensus) delayedTriggerSnapshot {
	if d == nil {
		return delayedTriggerSnapshot{}
	}
	out := delayedTriggerSnapshot{
		ID:                 d.ID,
		Controller:         d.Controller,
		SourceCardID:       d.SourceCardID,
		SourceObject:       d.SourceObject.stamped(),
		SourceTurnOvers:    d.SourceTurnOvers,
		Label:              d.Label,
		At:                 d.At,
		ControllerTurnOnly: d.ControllerTurnOnly,
		NotBeforeSeq:       d.NotBeforeSeq,
		OnExtraTurn:        d.OnExtraTurn,
		OnPhaseID:          d.OnPhaseID,
		OnSeq:              d.OnSeq,
		TurnOf:             uuidPtrOrNil(d.TurnOf),
		CreatedSeq:         d.CreatedSeq,
		HasEffect:          d.Body.key != "",
		Body:               d.Body.key,
		Params:             effectParamsOrNil(d.Params),
		Condition:          d.Condition.key,
		CondParams:         effectParamsOrNil(d.CondParams),
		OptionalQuestion:   d.OptionalQuestion,
		Until:              d.Until,
		UntilLeaves:        d.UntilLeaves.stamped(),
		Due:                d.Due,
		UntilThen:          d.UntilThen.key,
		UntilThenLabel:     d.UntilThenLabel,
		Repeats:            d.Repeats,
		OncePerBatch:       d.OncePerBatch,
		ThroughCleanup:     d.ThroughCleanup,
		ManaTapSubtype:     d.ManaTapSubtype,
		ManaAdds:           d.ManaAdds,

		ManaTapControllerOnly: d.ManaTapControllerOnly,
		CopiesSpell:           cloneEpicSpell(d.CopiesSpell),
		WhileExiled:           d.WhileExiled.stamped(),
		PayToCancel:           clonePayToCancel(d.PayToCancel),
	}
	if d.Duration != nil {
		dur := *d.Duration
		out.Duration = &dur
	}
	if len(d.On) > 0 {
		out.On = append([]EventKind(nil), d.On...)
	}
	if len(d.Cards) > 0 {
		out.Cards = append([]uuid.UUID(nil), d.Cards...)
	}
	// ADR 0041 P2 (#1497): a delayed trigger is data, so this counter
	// is RETIRED — ScheduleDelayedTriggerForEffect refuses a trigger
	// with no Body, and no other path builds one. The only way to meet
	// one here is a hand-built test fixture, and it is still counted,
	// because a trigger with nothing to do cannot be restored exactly.
	if d.Body.key == "" && d.ManaAdds == "" {
		cen.DelayedTriggerEffects++
		cen.note("delayed trigger without a body: %s", labelOr(d.Label, d.ID.String()))
	}
	return out
}

func snapshotPendingChoice(c *PendingChoice, cen *ContinuationCensus) pendingChoiceSnapshot {
	return snapshotPendingChoiceFrame(c, cen, false)
}

// snapshotPendingChoiceFrame is snapshotPendingChoice with the CR 616
// frame already written as data (keyedFrame, #4253), so it is not
// counted.
func snapshotPendingChoiceFrame(c *PendingChoice, cen *ContinuationCensus, keyedFrame bool) pendingChoiceSnapshot {
	out := pendingChoiceSnapshot{
		ID:                    c.ID,
		Kind:                  c.Kind,
		Chooser:               c.Chooser,
		FromPlayer:            c.FromPlayer,
		Count:                 c.Count,
		Source:                c.Source,
		Reason:                c.Reason,
		CoinAllowStop:         c.CoinAllowStop,
		CoinCount:             c.CoinCount,
		CoinMaxUsefulWins:     c.CoinMaxUsefulWins,
		CoinWins:              c.CoinWins,
		ColorOptions:          copyStrings(c.ColorOptions),
		ColorPurpose:          c.ColorPurpose,
		ColorMulti:            c.ColorMulti,
		ControlPurpose:        c.ControlPurpose,
		ManaRestrictions:      copyStrings(c.ManaRestrictions),
		ManaRiders:            copyManaRiders(c.ManaRiders),
		ManaSourceKinds:       c.ManaSourceKinds,
		ManaRainbow:           c.ManaRainbow,
		ManaLifeLoss:          c.ManaLifeLoss,
		ManaAmounts:           copyManaAmounts(c.ManaAmounts),
		ManaDifferent:         c.ManaDifferent,
		ManaChosen:            copyStrings(c.ManaChosen),
		ManaLabel:             c.ManaLabel,
		ManaSettled:           copyStrings(c.ManaSettled),
		ManaPicksLeft:         copyManaPickSlots(c.ManaPicksLeft),
		ManaAbilityRun:        c.ManaAbilityRun,
		ManaAbilityAmount:     c.ManaAbilityAmount,
		ManaTapped:            c.ManaTapped,
		ManaRecolorsSource:    c.ManaRecolorsSource,
		ReplacementEffectIDs:  copyReplacementEffectIDs(c.ReplacementEffectIDs),
		NoLegalTarget:         c.NoLegalTarget,
		PickTargetPlayers:     copyUUIDs(c.PickTargetPlayers),
		PickTargetCards:       copyUUIDs(c.PickTargetCards),
		PickTargetMin:         c.PickTargetMin,
		PickTargetMax:         c.PickTargetMax,
		PickTargetFor:         c.PickTargetFor,
		PickTargetHarmful:     c.PickTargetHarmful,
		PickTargetBeneficial:  c.PickTargetBeneficial,
		RetargetItem:          c.RetargetItem,
		RetargetPolicy:        c.RetargetPolicy,
		RetargetOptional:      c.RetargetOptional,
		RetargetSlot:          c.RetargetSlot,
		RetargetReason:        c.RetargetReason,
		RetargetNext:          append([]TargetRef(nil), c.RetargetNext...),
		RetargetTo:            c.RetargetTo,
		RetargetNewCreature:   c.RetargetNewCreature,
		RetargetNewPlayer:     c.RetargetNewPlayer,
		ModeOptionIndex:       copyInts(c.ModeOptionIndex),
		ModeOptionLabel:       copyStrings(c.ModeOptionLabel),
		ModeMin:               c.ModeMin,
		ModeMax:               c.ModeMax,
		ModeRepeatable:        c.ModeRepeatable,
		ModeFarOut:            c.ModeFarOut,
		ModePrintedMin:        c.ModePrintedMin,
		ModePrintedMax:        c.ModePrintedMax,
		ModeUsedIndex:         copyInts(c.ModeUsedIndex),
		ModeUsedLabel:         copyStrings(c.ModeUsedLabel),
		ModeNotChosen:         c.ModeNotChosen,
		ModePickFor:           uuidPtrOrNil(c.ModePickFor),
		SacrificeOptions:      copyUUIDs(c.SacrificeOptions),
		DiscardOptions:        copyUUIDs(c.DiscardOptions),
		CastPile:              copyUUIDs(c.CastPile),
		DiscardLabel:          c.DiscardLabel,
		PickDestination:       c.PickDestination,
		PickOptional:          c.PickOptional,
		PickUpTo:              c.PickUpTo,
		PickFromGraveyard:     c.PickFromGraveyard,
		PickThen:              c.PickThen,
		PickMatchArg:          c.PickMatchArg,
		ChooseLiveZone:        c.ChooseLiveZone,
		ChooseAnyOwner:        c.ChooseAnyOwner,
		PickMeasures:          copyInts(c.PickMeasures),
		PickSlots:             copyInts(c.PickSlots),
		PickExiledWith:        pickExiledWithSnapshot(c.PickExiledWith),
		CopyOptions:           copyUUIDs(c.CopyOptions),
		ExchangesText:         c.ExchangesText,
		CopyUse:               c.CopyUse,
		ExcludedTypes:         copyStrings(c.ExcludedTypes),
		SecondName:            c.SecondName,
		NotBasicLandName:      c.NotBasicLandName,
		CreatureCardName:      c.CreatureCardName,
		NonlandCardName:       c.NonlandCardName,
		OracleCardName:        c.OracleCardName,
		NameVocabulary:        copyStrings(c.NameVocabulary),
		WordVocabulary:        c.WordVocabulary,
		WordMin:               c.WordMin,
		WordMax:               c.WordMax,
		WordExclude:           copyStrings(c.WordExclude),
		GuessShown:            c.GuessShown,
		WordCovered:           uuidPtrOrNil(c.WordCovered),
		ScryCards:             copyUUIDs(c.ScryCards),
		LibraryPlacement:      c.LibraryPlacement,
		LibraryTopCount:       c.LibraryTopCount,
		LibraryTopDepth:       c.LibraryTopDepth,
		TriggerOrderIDs:       copyUUIDs(c.TriggerOrderIDs),
		TriggerOrderWhy:       c.TriggerOrderWhy,
		PayCost:               c.PayCost,
		SearchCards:           copyUUIDs(c.SearchCards),
		SearchGraveyardCards:  copyUUIDs(c.SearchGraveyardCards),
		SearchHandCards:       copyUUIDs(c.SearchHandCards),
		SearchLibraryBottom:   c.SearchLibraryBottom,
		SearchAdmitsShuffled:  copyUUIDs(c.SearchAdmitsShuffled),
		SearchMax:             c.SearchMax,
		SearchMin:             c.SearchMin,
		MayCastCard:           c.MayCastCard,
		MayCastKeyword:        c.MayCastKeyword,
		MustCast:              c.MustCast,
		AcceptLabel:           c.AcceptLabel,
		DeclineLabel:          c.DeclineLabel,
		LifeCost:              c.LifeCost,
		PoisonCost:            c.PoisonCost,
		DeclineEndsLoop:       c.DeclineEndsLoop,
		AcceptKeepsCard:       c.AcceptKeepsCard,
		AcceptDraws:           c.AcceptDraws,
		AcceptMills:           c.AcceptMills,
		AcceptTaps:            c.AcceptTaps,
		DeclineTokens:         c.DeclineTokens,
		AcceptCounters:        c.AcceptCounters,
		AcceptSacrifices:      copyUUIDs(c.AcceptSacrifices),
		AcceptSacrificeCount:  c.AcceptSacrificeCount,
		AcceptExilesHand:      c.AcceptExilesHand,
		Private:               c.private,
		OwedInStep:            c.OwedInStep,
		GuardsStackItem:       c.GuardsStackItem,
		PayActionClause:       copyPayAction(c.PayActionClause),
		PaySpendPurpose:       c.PaySpendPurpose,
		Asked:                 copyAskedItem(c.Asked),
		PayTap:                copyPayTapSpec(c.PayTap),
		PayAmount:             copyPayAmountPrompt(c.PayAmount),
		MayPayX:               copyMayPayXClause(c.MayPayX),
		PickNumber:            c.PickNumber,
		PickWords:             copyStrings(c.PickWords),
		PickNums:              copyInts(c.PickNums),
		Assist:                cloneAssistPrompt(c.Assist),
		AttackSplit:           snapshotAttackSplit(c.AttackSplit, cen),
		OptionObjects:         cloneObjectRefs(c.OptionObjects),
		OptionalItem:          c.OptionalItem,
		OptionalTradeFor:      c.OptionalTradeFor,
		OptionalSubject:       c.OptionalSubject,
		NoGain:                c.NoGain,
		ChooseCards:           copyUUIDs(c.ChooseCards),
		ChoosePlayers:         copyUUIDs(c.ChoosePlayers),
		ChooseSuggested:       copyUUIDs(c.ChooseSuggested),
		ChooseDestination:     c.ChooseDestination,
		DeclineDraws:          c.DeclineDraws,
		ChooseMin:             c.ChooseMin,
		CollectionSuggestions: copyStrings(c.CollectionSuggestions),
		ChooseMax:             c.ChooseMax,
		PickOptions:           cloneChoiceOptions(c.PickOptions),
		OptionCarry:           copyUUIDs(c.OptionCarry),
		OptionSubject:         c.OptionSubject,
		PayCauseController:    c.PayCauseController,
		PayCauseItem:          c.PayCauseItem,
		PayCauseTriggered:     c.PayCauseTriggered,
		CouncilVote:           cloneCouncilVote(c.CouncilVote),
		TurnSkipOrder:         cloneTurnSkipOrder(c.TurnSkipOrder),
		AnyPlayerOffer:        cloneAnyPlayerOffer(c.AnyPlayerOffer),
		LoopShortcutKey:       c.LoopShortcutKey,
		LoopShortcutCount:     c.LoopShortcutCount,
		LoopShortcutRepeat:    c.LoopShortcutRepeat,
		MidResolution:         c.midResolution,
		AutoAnswerKey:         c.AutoAnswerKey,
		AutoAnswerCard:        c.AutoAnswerCard,
		AutoAnswerPrompt:      c.AutoAnswerPrompt,
		AskedByHand:           c.AskedByHand,
		PromptRun:             c.promptRun,
		Ordered:               cloneOrderedPicks(c.ordered),

		// #7410.
		AcceptShufflesOrderedTop: c.AcceptShufflesOrderedTop,
	}
	// #4361 S14a: a trigger paused in its announcement, written by its
	// catalog row. nil for an ability that cannot be named (owner
	// decision D5): its frame is counted below, as a closure.
	tf := snapshotTriggerFrameOf(c, cen)
	if tf != nil {
		out.TriggerFrame, out.PickThen = tf, tf.marker()
	}
	// S11-05: a trigger waiting on a pick for its extra instances. nil for
	// an ability that cannot be named: counted below, as a closure.
	var te *triggerFrameSnapshot
	if c.triggerExtra != nil {
		te = snapshotTriggerFrame(c.triggerExtra.parts(), cen)
		out.TriggerExtra = te
	}
	// #4361 S14b: a trigger's target walk, likewise. nil for an ability
	// that cannot be named (D5) or whose statement reads the board.
	tw := snapshotTargetWalkOf(c, cen)
	if tw != nil {
		out.TargetWalk = tw
		out.PickThen = targetWalkMarker(c.Kind, tw.Frame.Reflexive != nil)
	}
	// #4361 S13: a parked cast or activation, written as data. A prompt
	// carries at most one of it and (S15) a copy's new-targets walk; the
	// walk is nil when its item cannot be written whole.
	parked, parkedKey := snapshotParkedAnnouncement(c)
	var cw *copyWalkSnapshot
	if parked != nil {
		out.Parked, out.PickThen = parked, parkedKey
	} else if cw = snapshotCopyWalkOf(c, cen); cw != nil {
		out.CopyWalk, out.PickThen = cw, CopyWalkKey
	}
	if c.DamageAssignment != nil {
		// Pure data (see the type), so a value copy with its own
		// slice is a complete copy.
		da := *c.DamageAssignment
		da.BlockerIDs = copyUUIDs(c.DamageAssignment.BlockerIDs)
		da.SourceLKI = copyCharacteristic(c.DamageAssignment.SourceLKI)
		out.DamageAssignment = &da
	}
	// The continuation slots, one by one. Each is a paused effect.
	for name, present := range map[string]bool{
		"replacementResume": c.replacementResume != nil && !keyedFrame,
		// #1397: a parked cost announcement waiting on a commander's
		// owner, and #2055: a parked cast or activation waiting on an
		// opponent's target (or the controller's choice of opponent).
		// Written as data since #4361 S13 (out.Parked); counted only
		// when it could not be (a cast already carrying an assist answer).
		"costCommanderResume":  c.costCommanderResume != nil && parked == nil,
		"opponentTargetResume": c.opponentTargetResume != nil && parked == nil,
		// #4361 S14b: written as data (targetWalk) when it can be named;
		// S15: a copy's walk (copyWalk) when its item can be written.
		"pickTargetResume": c.pickTargetResume != nil && tw == nil,
		"copyResume":       c.copyResume != nil && cw == nil,
		"triggerResume":    c.triggerResume != nil && tf == nil,
		"triggerExtra":     c.triggerExtra != nil && te == nil,
		// #4361 S7b: the card-set pick's closure frame is gone. Every
		// choose_cards pick is keyed, a run's reveal or permanent pick
		// settles from its own fields, and an entry card choice's zone is
		// its kind's.
		// The chained-choice frame. A chain link is a continuation
		// like any other, and an entry missing here would let the
		// server write a restore point that silently drops the rest
		// of the card. See chained_choice.go. (The confirm frame is
		// built from its key when answered; #4361 S16 deleted the
		// last stored one, the divide_shield prompt's.)
		// #742's resolution-time "choose a color".
		// #568's option pick, for the same reason.
		// #4361: the colour, creature-type and number prompts' and the coin
		// call's frames are gone; every one is data. S14b deleted the
		// option pick's last closure frame (optionPickResume).
		"modePickResume": c.modePickResume != nil && tf == nil,
		// #1019's / #1027's prompted run is not counted here since
		// #4290: the link (promptRun) is carried, and the run itself is
		// written on the Game (snapshotPromptRuns); since #4361 no run
		// holds a closure.
	} {
		if present {
			out.ResumeFrames = append(out.ResumeFrames, name)
		}
	}
	sort.Strings(out.ResumeFrames) // map iteration order is not stable
	for _, name := range out.ResumeFrames {
		cen.ChoiceResumeFrames++
		cen.note("pending choice %s holds %s", c.Kind, name)
	}
	return out
}

// ---------------------------------------------------------------
// Restore
// ---------------------------------------------------------------

// Restore rebuilds a *Game from a snapshot.
//
// It performs the schema check and rebuilds everything the snapshot
// carries plus everything the new binary can re-derive (listeners,
// built-in replacements, catalog-owned target specs). It does NOT
// refuse a snapshot whose census is non-empty — that judgement
// belongs to the caller, and a diagnostic tool wants the game even
// when a production restore would not. Use RestoreStrict for the
// restore-point path.
func (s *GameSnapshot) Restore() (*Game, error) {
	if err := s.checkSchema(); err != nil {
		return nil, err
	}
	if err := s.checkEffectKeys(); err != nil {
		return nil, err
	}
	return s.restoreGame(), nil
}

// RestoreStrict is Restore plus the full-fidelity requirement: a
// snapshot holding continuations this build cannot rebuild is
// rejected with ErrSnapshotNotRestorable rather than restored into a
// game that is quietly missing a Fog.
//
// This is the call the boot-time restore path makes.
func (s *GameSnapshot) RestoreStrict() (*Game, error) {
	if err := s.checkSchema(); err != nil {
		return nil, err
	}
	if err := s.checkEffectKeys(); err != nil {
		return nil, err
	}
	if !s.Restorable() {
		return nil, fmt.Errorf("%w: %d continuation(s): %v",
			ErrSnapshotNotRestorable, s.Continuations.Total(), s.Continuations.Labels)
	}
	return s.restoreGame(), nil
}

// migrateLegacySettings builds the settings of a pre-v4 file, which
// knew only an undo limit (#1032). Every other setting takes its
// default, which is what those games were played under.
//
// The undo limit is kept when the v3 binary would have honoured it:
// once a game was active its Start had already rewritten any value
// <= 0 to the default, so an active or ended game's 0 was set on
// purpose with set_undo_limit and survives. A LOBBY game's 0 (or less)
// is the unset field Start was about to rewrite, and becomes the
// default here instead.
func migrateLegacySettings(state State, undoLimit int) TableSettings {
	out := DefaultTableSettings()
	switch {
	case undoLimit > 0:
		out.UndoLimit = undoLimit
	case state != StateLobby:
		out.UndoLimit = 0
	}
	return out
}

// checkSchema implements the version-skew policy: understand it, or
// refuse it. Never guess at a shape you do not recognise.
func (s *GameSnapshot) checkSchema() error {
	switch {
	case s.Schema > SnapshotSchemaVersion:
		return fmt.Errorf("%w: file is v%d, this server reads up to v%d",
			ErrSchemaTooNew, s.Schema, SnapshotSchemaVersion)
	case s.Schema < minRestorableSchema:
		return fmt.Errorf("%w: file is v%d, this server reads from v%d",
			ErrSchemaUnsupported, s.Schema, minRestorableSchema)
	}
	return nil
}

func (s *GameSnapshot) restoreGame() *Game {
	// NewGame, not a bare &Game{}: it installs the layer-version
	// listener, the trigger harvester, and the commander-zone
	// built-in replacement. Those are process-lifetime singletons
	// owned by the BINARY, not the game — which is exactly why they
	// need no serialisation and must not be restored from the file.
	// A new binary with a new listener gets it for free here.
	g := NewGame()

	g.ID = s.ID
	g.CreatedAt = s.CreatedAt
	g.State = s.State
	g.Turn = s.Turn
	legacyTurnIdentity := g.Turn.Seq == 0 && !s.turnSeqPresent
	if legacyTurnIdentity {
		// ADR 0059 deliberately keeps the legacy snapshot key "Number"
		// for Round. Old files have no Seq, so rebuild the monotone turn
		// identity from the RNG index they already used.
		g.Turn.Seq = g.Turn.Round*MaxPlayers + g.Turn.ActiveSeat
		g.Turn.OrderSeat = g.Turn.ActiveSeat
	}
	g.MulligansOpen = s.MulligansOpen
	g.OpeningRoll = cloneOpeningRoll(s.OpeningRoll)
	g.PendingDealSeat = cloneIntPtr(s.PendingDealSeat)
	g.Monarch = s.Monarch
	g.HeadChef = s.HeadChef
	g.Initiative = s.Initiative
	g.DayNight = s.DayNight.valueOrZero()
	g.Settings = s.Settings
	if s.Schema < settingsSchemaVersion {
		g.Settings = migrateLegacySettings(s.State, s.UndoLimit)
	}
	g.StartingSeat = s.StartingSeat
	g.SplitSecondActive = s.SplitSecondActive
	g.TurnOrderReversed = s.TurnOrderReversed
	g.NeighboursOutWinSource = s.NeighboursOutWinSource
	g.Outcome = cloneGameOutcome(s.Outcome)
	g.ActiveSeatLeftPending = s.ActiveSeatLeftPending
	g.TurnChangePending = s.TurnChangePending
	g.TurnEndPending = s.TurnEndPending
	g.WallTimers = restoreWallTimers(g.wallClock, s.WallTimers, wallNow())
	g.RestartPending = cloneGameRestart(s.RestartPending)
	g.RestartTail = cloneGameRestart(s.RestartTail)
	g.Match = cloneMatch(s.Match)
	g.eventSeq = s.EventSeq
	g.eventBatch = s.EventBatch
	g.resolutionOpen = s.ResolutionOpen
	g.pausedModeWalk = restoreModeWalk(s.PausedModeWalk)
	g.pausedStepWalk = restoreStepWalk(s.PausedStepWalk)
	g.stepRecords = cloneStepRecords(s.StepRecords)
	g.pausedResolutionTail = restoreResolutionTail(s.PausedResolutionTail)
	g.promptRuns = restorePromptRuns(s.PromptRuns)
	g.parkedDraws = restoreParkedDraws(s.ParkedDraws)
	g.oncePerBatchFired = copyStringUint64Map(s.OncePerBatchFired)
	g.batchLifeLost = restoreBatchLifeLost(s.BatchLifeLost)
	g.preventionFollowUps = clonePreventionFollowUps(s.PreventionFollowUps)
	g.followUpParks = restoreFollowUpParks(s.FollowUpParks)
	g.shieldDivisions = snapshotShieldDivisions(s.ShieldDivisions)
	g.redirectOrders = restoreRedirectOrders(s.RedirectOrders)
	g.damageInstanceLives = restoreDamageInstanceLives(s.DamageInstanceLives)
	g.heldCombatDamage = restoreHeldCombatDamage(s.HeldCombatDamage)
	g.announcedBlocks = joinAnnouncedBlocks(s.AnnouncedBlocks, s.AnnouncedAlsoBlocks)
	g.blockedAttackers = copyBoolMap(s.BlockedAttackers)
	g.announcedAttacks = copyBoolMap(s.AnnouncedAttacks)
	g.attackDefenders = copyUUIDPairMap(s.AttackDefenders)
	g.attackBands = copyUUIDPairMap(s.AttackBands)
	g.blocksDeclared = copyBoolMap(s.BlocksDeclared)
	g.blocksHeld = copyBoolMap(s.BlocksHeld)
	g.blockDeclarationClosed = s.BlockDeclarationClosed
	g.attacksDeclared = s.AttacksDeclared
	g.combatHadAttackers = s.CombatHadAttackers
	g.firstStrikeStepParticipants = copyBoolMap(s.FirstStrikeStepParticipants)
	g.lastStrikeStepParticipants = copyBoolMap(s.LastStrikeStepParticipants)
	g.hadToAttack = copyBoolMap(s.HadToAttack)

	g.Battlefield = restoreZone(s.Battlefield, ZoneBattlefield)
	g.Stack = restoreZone(s.Stack, ZoneStack)
	g.Exile = restoreZone(s.Exile, ZoneExile)
	g.PhasedOut = restoreZone(s.PhasedOut, ZonePhasedOut)
	s.Planechase.restoreInto(g)

	g.Seats = make([]*Player, len(s.Seats))
	for i := range s.Seats {
		g.Seats[i] = restorePlayer(&s.Seats[i])
	}
	if legacyTurnIdentity {
		for seat, p := range g.Seats {
			if p == nil {
				continue
			}
			p.TurnsBegun = g.Turn.Round
			if seat > g.Turn.ActiveSeat {
				p.TurnsBegun--
			}
			if p.TurnsBegun < 0 {
				p.TurnsBegun = 0
			}
			for i := range p.CastPermissions {
				perm := &p.CastPermissions[i]
				if perm.NotBeforeSeq == 0 && perm.LegacyNotBeforeTurn > g.Turn.Round {
					perm.NotBeforeSeq = perm.LegacyNotBeforeTurn * MaxPlayers
				}
				perm.LegacyNotBeforeTurn = 0
			}
		}
	}
	// #1598: a pre-#1598 goad came back unstamped; it ends as its
	// goader's next turn begins, which needs the restored TurnsBegun.
	g.backfillLegacyGoadsLocked()

	// ADR 0041 P9 / Q3: the sources of stack abilities this binary's
	// catalog no longer has, flagged once every zone is restored.
	var lostSources []uuid.UUID
	if len(s.StackMeta) > 0 {
		g.StackMeta = make(map[uuid.UUID]*StackItem, len(s.StackMeta))
		for i := range s.StackMeta {
			it, ok := restoreStackItem(&s.StackMeta[i])
			if !ok {
				lostSources = append(lostSources, it.SourceCardID)
			}
			g.StackMeta[it.ID] = it
		}
	}
	if len(s.PendingTriggers) > 0 {
		g.PendingTriggers = make([]*StackItem, len(s.PendingTriggers))
		for i := range s.PendingTriggers {
			it, ok := restoreStackItem(&s.PendingTriggers[i])
			if !ok {
				lostSources = append(lostSources, it.SourceCardID)
			}
			g.PendingTriggers[i] = it
		}
	}
	for _, id := range lostSources {
		g.flagAbilitiesLostLocked(id)
	}
	// Tier 4-2: a stamped trigger whose row builds its clause from the
	// trigger context gets it back now that every zone is restored.
	for i := range s.StackMeta {
		g.rederiveTriggerClauseLocked(g.StackMeta[s.StackMeta[i].ID], &s.StackMeta[i])
	}
	for i := range s.PendingTriggers {
		g.rederiveTriggerClauseLocked(g.PendingTriggers[i], &s.PendingTriggers[i])
	}
	// So does the item of a resolution parked behind one of its own
	// prompts (Diluvian Primordial's casts, eng21): the tail holds its
	// own copy, outside StackMeta.
	if g.pausedResolutionTail != nil {
		g.rederiveTriggerClauseLocked(g.pausedResolutionTail.item, &s.PausedResolutionTail.Item)
	}
	g.ScopedEffects = deepCopyScopedEffects(s.ScopedEffects)
	g.scopedEffectSeq = maxScopedEffectSeq(g.ScopedEffects)
	// ADR 0109 §8: the entry-ordinal counter resumes past every
	// restored permanent's ordinal, and an older file's permanents get
	// theirs from their entry stamps.
	g.restoreEntryOrdinalsLocked()
	// ADR 0108 PR 0: the damage-instance counter resumes past every
	// instance a restored record names.
	g.damageInstanceSeq = maxNamedDamageInstance(g.ScopedEffects, g.preventionFollowUps)
	// #4253: and every instance a keyed park names (a keyed damage
	// frame's is taken as the frame is rebuilt).
	g.damageInstanceSeq = max(g.damageInstanceSeq, maxParkedDamageInstance(g.followUpParks))
	// #4361 S16: and every instance a division or a redirection order
	// names (a divide_shield prompt's are taken as it is restored).
	g.damageInstanceSeq = max(g.damageInstanceSeq, maxHeldDivisionInstance(g.shieldDivisions, g.redirectOrders))
	// #4389: and every instance a life record names, so a new instance
	// never takes a number an old record answers for.
	g.damageInstanceSeq = max(g.damageInstanceSeq, maxRecordedLifeInstance(g.damageInstanceLives))
	if len(s.DelayedTriggers) > 0 {
		g.DelayedTriggers = make([]*DelayedTrigger, len(s.DelayedTriggers))
		for i := range s.DelayedTriggers {
			g.DelayedTriggers[i] = restoreDelayedTrigger(&s.DelayedTriggers[i])
			if legacyTurnIdentity && g.DelayedTriggers[i].CreatedSeq == 0 {
				g.DelayedTriggers[i].CreatedSeq = s.DelayedTriggers[i].CreatedTurn * MaxPlayers
			}
		}
	}

	g.ExtraTurns = cloneExtraTurns(s.ExtraTurns)
	g.Teams = append([]TeamTotals(nil), s.Teams...)
	g.InfluenceSeats = s.InfluenceSeats
	g.NextExtraRef = s.NextExtraRef
	g.TurnPlan = clonePlan(s.TurnPlan)
	g.NextPhaseID = s.NextPhaseID
	g.PhaseEffects = clonePhaseEffects(s.PhaseEffects)
	// A file from before the plan names no nextPhaseId at all: every
	// game with a plan has at least the template's 5 (#753).
	prePlan := len(s.TurnPlan) == 0 && s.NextPhaseID == 0 && g.Turn.Step != ""
	if len(g.TurnPlan) > 0 || g.Turn.Step == StepCleanup {
		// A file written with the plan: it describes this cursor.
		g.planAt = g.planCursorLocked()
		if g.Turn.PhaseID == 0 {
			g.Turn.PhaseID = templatePhaseID(g.Turn.Step)
		}
	} else if g.Turn.Step != "" && !s.MulligansOpen {
		// A file from before the plan: no added phase can exist, so
		// the template's tail is exactly the rest of its turn. Not
		// while the mulligan window is open: the live game has no plan
		// there either, and its first pop builds one
		// (ensureTurnPlanLocked), so a restore point taken in the
		// window restores as it was written (eng21).
		g.resetTurnPlanLocked()
	}

	g.LoyaltyActivatedThisTurn = copyBoolMap(s.LoyaltyActivatedThisTurn)
	g.LoyaltyActivatedTwiceThisTurn = copyBoolMap(s.LoyaltyActivatedTwiceThisTurn)
	g.LoyaltyExtraActivationsThisTurn = copyIntMap(s.LoyaltyExtraActivationsThisTurn)
	g.LoyaltyExtraActivationsUsedThisTurn = copyNestedIntMap(s.LoyaltyExtraActivationsUsedThisTurn)
	g.LoyaltyTwiceThisTurn = copyBoolMap(s.LoyaltyTwiceThisTurn)
	g.TapForeignLandsThisTurn = copyBoolMap(s.TapForeignLandsThisTurn)
	g.LoyaltyPermanentTwiceThisTurn = copyBoolMap(s.LoyaltyPermanentTwiceThisTurn)
	g.LoyaltyPermanentExtraThisTurn = copyIntMap(s.LoyaltyPermanentExtraThisTurn)
	g.LoyaltyPermanentExtraUsedThisTurn = copyIntMap(s.LoyaltyPermanentExtraUsedThisTurn)
	g.SpellsCastThisTurn = copyTallyMap(s.SpellsCastThisTurn)
	g.ForetoldThisTurn = copyIntMap(s.ForetoldThisTurn)
	g.DilemmasFacedThisTurn = copyIntMap(s.DilemmasFacedThisTurn)
	g.PilesOrGuessesThisTurn = copyUUIDs(s.PilesOrGuessesThisTurn)
	g.TurnTally = cloneTurnTally(s.TurnTally)
	if prePlan && len(g.TurnTally.StepsBegun) == 0 && len(g.TurnTally.PhasesBegun) == 0 {
		g.derivePrePlanOrdinalsLocked()
	}
	g.Activations = cloneActivationTally(s.Activations)
	g.OnlyOnceTriggered = copyStringIntMap(s.OnlyOnceTriggered)
	g.AbilityCountsEver = copyStringIntMap(s.AbilityCountsEver)
	g.LoopNotice = cloneLoopNotice(s.LoopNotice)
	g.LoopThreshold = s.LoopThreshold
	g.LoopRecording = cloneLoopRecording(s.LoopRecording)
	g.LoopCycle = cloneLoopCycle(s.LoopCycle)
	g.LandsPlayedThisTurn = copyIntMap(s.LandsPlayedThisTurn)
	g.ExtraLandDropsThisTurn = copyIntMap(s.ExtraLandDropsThisTurn)
	g.DrawnThisTurn = copyUUIDListMap(s.DrawnThisTurn)
	g.DrawnThisStep = copyIntMap(s.DrawnThisStep)
	g.DiscardPending = copyIntMap(s.DiscardPending)

	if len(s.Promises) > 0 {
		g.Promises = make(map[PromiseKey]int, len(s.Promises))
		for _, p := range s.Promises {
			g.Promises[PromiseKey{From: p.From, To: p.To}] = p.Count
		}
	}

	if s.Vote != nil {
		g.Vote = cloneVote(s.Vote)
	}
	g.PlayerControls = clonePlayerControls(s.PlayerControls)
	g.DeclarationControls = slices.Clone(s.DeclarationControls)
	g.AttackHandoff = cloneAttackHandoff(s.AttackHandoff)

	if len(s.PendingChoices) > 0 {
		g.PendingChoices = make([]*PendingChoice, len(s.PendingChoices))
		for i := range s.PendingChoices {
			g.PendingChoices[i] = restorePendingChoice(&s.PendingChoices[i])
		}
	}

	if len(s.Events) > 0 {
		g.Events = make([]Event, len(s.Events))
		copy(g.Events, s.Events)
	}
	g.stagedBatchTriggers = restoreStagedBatchTriggers(s.StagedBatchTriggers, g.Events)
	// The damage-instance counter resumes past every instance one of them
	// names too (the other records' are taken above).
	g.damageInstanceSeq = max(g.damageInstanceSeq, maxStagedDamageInstance(g.stagedBatchTriggers))
	g.restoreDrawStepCountLocked()

	if len(s.LastKnownBattlefield) > 0 {
		g.lastKnownBattlefield = make(map[uuid.UUID]Characteristic, len(s.LastKnownBattlefield))
		for k, v := range s.LastKnownBattlefield {
			g.lastKnownBattlefield[k] = v
		}
	}
	if len(s.LastKnownTriggerIdentity) > 0 {
		g.lastKnownTriggerIdentity = make(map[uuid.UUID]triggerIdentityLKI, len(s.LastKnownTriggerIdentity))
		for k, v := range s.LastKnownTriggerIdentity {
			g.lastKnownTriggerIdentity[k] = v
		}
	}
	if len(s.LastKnownCounters) > 0 {
		g.lastKnownCounters = make(map[uuid.UUID]map[string]int, len(s.LastKnownCounters))
		for k, v := range s.LastKnownCounters {
			g.lastKnownCounters[k] = copyStringIntMap(v)
		}
	}
	g.lastKnownPermanents = cloneLastKnownPermanents(s.LastKnownPermanents)
	g.lastKnownStack = restoreLastKnownStack(s.LastKnownStack)
	g.lastKnownAbilities = restoreLastKnownAbilities(s.LastKnownAbilities)
	g.resolving = restoreResolving(s.Resolving)
	if g.resolving != nil {
		// A trigger whose row builds its clause from the trigger context
		// gets it back here too, as a stack item and a queued trigger do
		// above: the slot's item is out of StackMeta (eng20).
		g.rederiveTriggerClauseLocked(g.resolving.item, &s.Resolving.Item)
	}
	// #9635: a spell's clauses are those of the face it was cast as.
	g.respellRestoredItemsLocked(s)

	restoreRNG(g, s.RNG)
	g.sourceOrdinals = cloneSourceOrdinals(s.SourceOrdinals)
	g.sourceOrdinalNext = s.SourceOrdinalNext
	g.tableRollNext = s.TableRollNext

	// Layer-engine counters, handled exactly as RestoreFrom does
	// after an undo and for the same reason: every restored Card
	// dropped its `effective` cache, so the next read must recompute
	// rather than serve a stale one. Bumping layerVersion past
	// lastResolvedVersion is what forces that.
	g.lastResolvedVersion.Store(s.LastResolvedVersion)
	g.layerVersion.Store(s.LayerVersion + 1)

	// #4253: the keyed CR 616 frames, rebuilt last because the gather
	// that finds their effects again reads the whole restored board.
	for i := range s.PendingChoices {
		// #4253 slice 3: a look-at's keyed "then", whose key rode PickThen.
		if t := s.PendingChoices[i].ScryThen; t != nil && carriesLookAtThen(s.PendingChoices[i].Kind) {
			g.PendingChoices[i].scryThen = restoreKeyedTail(t)
			g.PendingChoices[i].PickThen = ""
		}
		if t := s.PendingChoices[i].PickTail; t != nil && carriesPickTail(s.PendingChoices[i].Kind) {
			g.PendingChoices[i].pickTail = restoreKeyedTail(t)
		}
		if sh := s.PendingChoices[i].SourceShield; sh != nil && s.PendingChoices[i].Kind == PendingChoiceChooseSource {
			g.PendingChoices[i].sourceShield = restoreSourceShield(sh)
		}
		if d := s.PendingChoices[i].DivideShield; d != nil && s.PendingChoices[i].Kind == PendingChoiceDivideShield {
			// #4361 S16: the divide_shield prompt and its landing step.
			g.PendingChoices[i].DivideShield = restoreDivideShield(d)
			g.PendingChoices[i].PickThen = ""
			g.damageInstanceSeq = max(g.damageInstanceSeq, maxDivideShieldInstance(d))
		}
		if s.PendingChoices[i].Kind == PendingChoiceDamageAssignment && s.PendingChoices[i].PickThen == HeldCombatDamageKey {
			// #4362: the marker of a held step's prompt; the hold itself
			// is restored with the rest of the game.
			g.PendingChoices[i].PickThen = ""
		}
		if t := s.PendingChoices[i].NameThen; t != nil && carriesValueThen(s.PendingChoices[i].Kind) {
			g.PendingChoices[i].nameThen = restoreKeyedTail(t)
			g.PendingChoices[i].PickThen = ""
		}
		if k := s.PendingChoices[i].LibraryOrder; k != nil && s.PendingChoices[i].Kind == PendingChoicePutInLibrary {
			g.PendingChoices[i].libraryOrderKeyed = restoreLibraryOrder(k)
			g.PendingChoices[i].PickThen = ""
		}
		if sp := s.PendingChoices[i].SearchPrompt; sp != nil && s.PendingChoices[i].Kind == PendingChoiceSearchLibrary {
			// #4253 slice 5: a search prompt's frame, its marker on PickThen.
			g.PendingChoices[i].searchResume = restoreSearchPrompt(sp)
			g.PendingChoices[i].PickThen = ""
		}
		if d := s.PendingChoices[i].DiceRoll; d != nil && s.PendingChoices[i].Kind == PendingChoiceOptionPick {
			// #4307: a paused dice roll.
			g.PendingChoices[i].dice = restoreDiceRollPause(d)
		}
		if f := s.PendingChoices[i].TriggerFrame; f != nil && carriesTriggerFrame(s.PendingChoices[i].Kind) {
			// #4361 S14a: a trigger paused in its announcement.
			g.restoreTriggerFrameLocked(g.PendingChoices[i], f)
		}
		if f := s.PendingChoices[i].TriggerExtra; f != nil && s.PendingChoices[i].Kind == PendingChoiceChooseCards {
			// S11-05: a trigger waiting on a pick for its extra
			// instances. A lost row (Q3) restores the pick with no
			// trigger behind it: it taps nothing and adds nothing.
			if p, ok := f.rebuild(); ok {
				g.PendingChoices[i].triggerExtra = p.triggerResume()
			} else {
				g.flagAbilitiesLostLocked(f.Source.InstanceID)
			}
		}
		if w := s.PendingChoices[i].TargetWalk; w != nil && carriesTargetWalk(s.PendingChoices[i].Kind) {
			// #4361 S14b: a trigger's target walk.
			g.restoreTargetWalkLocked(g.PendingChoices[i], w)
		}
		if pa := s.PendingChoices[i].Parked; pa != nil {
			// #4361 S13: a parked cast or activation.
			restoreParkedAnnouncement(g.PendingChoices[i], pa)
		} else if w := s.PendingChoices[i].CopyWalk; w != nil && s.PendingChoices[i].Kind == PendingChoicePickTarget {
			// #4361 S15: a copy's new-targets walk.
			g.restoreCopyWalkLocked(g.PendingChoices[i], w)
		}
	}
	g.restoreReplacementSerials(s.ReplacementSerials, s.NextReplacementSerial)
	for i := range s.EnteringTokens {
		// #4253 slice 3: before the frames, whose gather reads a staged
		// token's entry off them.
		g.enteringTokens = append(g.enteringTokens, restoreCard(&s.EnteringTokens[i]))
	}
	// #4404: likewise the Attraction an open is putting onto the
	// battlefield, which the gather reads through the card index.
	g.attractionEntering = uuidOrNil(s.AttractionEntering)
	for i := range s.PendingChoices {
		rs := s.PendingChoices[i].ReplacementResume
		if rs == nil || !keyedReplacementFrameKind(s.PendingChoices[i].Kind) {
			continue
		}
		g.PendingChoices[i].PickThen = ""
		g.PendingChoices[i].replacementResume = g.rebuildReplacementResumeLocked(rs)
	}
	for i := range s.FrozenEntries {
		// #4361 S17: after the serials, like the frames.
		g.frozenEntries = append(g.frozenEntries, g.rebuildFrozenEntryLocked(&s.FrozenEntries[i]))
	}
	// #4522: the moves parked behind a token creation.
	g.restoreMovesAwaitingTokensLocked(s.MovesAwaitingTokens)
	return g
}

func restoreRNG(g *Game, s rngSnapshot) {
	switch s.Kind {
	case rngKindKeyed:
		if len(s.Key) == 32 {
			var key [32]byte
			copy(key[:], s.Key)
			if key != ([32]byte{}) {
				g.rngKey = key
				g.rngCounters = cloneRNGCounters(s.Counters)
				g.rngTurn = s.Turn
				return
			}
		}
		// A damaged key is not a reason to hand the table a game
		// that cannot shuffle. Mint a fresh one: the restored game
		// is still fair, it just does not continue the exact
		// streams.
		g.rngKey = mintRNGKey()
		g.rngCounters = nil
	case rngKindPCG, rngKindExternal:
		// A file from before keyed streams. Its PCG position (or the
		// lack of one) cannot seed the keyed derivation, and nothing
		// already decided depends on it: library orders are stored
		// in the zones. A fresh key changes only future draws.
		g.rngKey = mintRNGKey()
		g.rngCounters = nil
	default:
		// Nothing drawn yet; Start (or the first draw) mints the key.
	}
}

func restoreZone(z *zoneSnapshot, fallback ZoneKind) *Zone {
	if z == nil {
		return newZone(fallback, uuid.Nil)
	}
	out := &Zone{Kind: z.Kind, Owner: z.Owner}
	if len(z.Cards) > 0 {
		out.Cards = make([]Card, len(z.Cards))
		for i := range z.Cards {
			out.Cards[i] = restoreCard(&z.Cards[i])
			// The printed-characteristic cache is derived and never
			// snapshotted; build it here, as a zone insertion would
			// (#1498, printed_cache.go).
			out.Cards[i].stampPrinted()
		}
	}
	return out
}

func restoreCard(c *cardSnapshot) Card {
	out := Card{
		InstanceID:                 c.InstanceID,
		Name:                       c.Name,
		ScryfallID:                 c.ScryfallID,
		TokenArtOnly:               c.TokenArtOnly,
		OracleID:                   c.OracleID,
		TokenKey:                   c.TokenKey,
		TypeLine:                   c.TypeLine,
		Power:                      c.Power,
		Toughness:                  c.Toughness,
		ManaCost:                   c.ManaCost,
		ProducedMana:               copyStrings(c.ProducedMana),
		Colors:                     copyStrings(c.Colors),
		ColorIdentity:              copyStrings(c.ColorIdentity),
		StartingLoyalty:            c.StartingLoyalty,
		StartingLoyaltyKnown:       c.StartingLoyaltyKnown,
		Combined:                   c.Combined,
		Keywords:                   copyStrings(c.Keywords),
		GrantedAbilities:           copyStrings(c.GrantedAbilities),
		ColorCDADropped:            c.ColorCDADropped,
		PTCDADropped:               c.PTCDADropped,
		Layout:                     c.Layout,
		Faces:                      copyFaces(c.Faces),
		ActiveFace:                 c.ActiveFace,
		PrintedSelf:                copyPrintedValues(c.PrintedSelf),
		DurationCopyBase:           copyPrintedValues(c.DurationCopyBase),
		FullTextBase:               copyPrintedValues(c.FullTextBase),
		SpecializedFrom:            copyPrintedValues(c.SpecializedFrom),
		CastAs:                     c.CastAs.clone(),
		CastAsChosen:               copyStrings(c.CastAsChosen),
		CastAsTurn:                 c.CastAsTurn,
		NeedsEffect:                c.NeedsEffect,
		PrintsManaAbility:          c.PrintsManaAbility,
		PrintsTapAbility:           c.PrintsTapAbility,
		ManaAbilityText:            c.ManaAbilityText,
		NoAbilitiesText:            c.NoAbilitiesText,
		KeywordsOnlyText:           c.KeywordsOnlyText,
		WarpText:                   c.WarpText,
		FlashbackText:              c.FlashbackText,
		ArtifactTextRef:            c.ArtifactTextRef,
		Owner:                      c.Owner,
		Controller:                 c.Controller,
		Tapped:                     c.Tapped,
		Flipped:                    c.Flipped,
		SleevedTransformed:         c.SleevedTransformed,
		NextUntapSkips:             restoreUntapSkips(c.NextUntapSkips),
		BattleX:                    c.BattleX,
		BattleY:                    c.BattleY,
		Counters:                   copyStringIntMap(c.Counters),
		CounterStampedAt:           copyStringInt64Map(c.CounterStampedAt),
		IsCommander:                c.IsCommander,
		CommanderColor:             c.CommanderColor,
		RememberedChoice:           c.RememberedChoice,
		CommanderOf:                c.CommanderOf,
		IsCompanion:                c.IsCompanion,
		IsSignatureSpell:           c.IsSignatureSpell,
		IsSideboard:                c.IsSideboard,
		AstrotoriumBack:            c.AstrotoriumBack,
		AttractionLights:           append([]int(nil), c.AttractionLights...),
		DeckChoices:                append([]string(nil), c.DeckChoices...),
		Printed:                    c.Printed.Clone(),
		PrintingOverride:           c.PrintingOverride.Clone(),
		HandModifier:               c.HandModifier,
		LifeModifier:               c.LifeModifier,
		ContraptionBack:            c.ContraptionBack,
		Sprocket:                   c.Sprocket,
		Stickers:                   append([]PlacedSticker(nil), c.Stickers...),
		CommanderReturnDue:         c.CommanderReturnDue,
		AttackingTarget:            c.AttackingTarget,
		ExertOnAttack:              c.ExertOnAttack,
		EnlistOnAttack:             uuidOrNil(c.EnlistOnAttack),
		BlockingTarget:             c.BlockingTarget,
		AlsoBlocking:               copyUUIDSlice(c.AlsoBlocking),
		Goads:                      restoreGoads(c.Goads, c.GoadedBy),
		DamageMarked:               c.DamageMarked,
		RegenerationShields:        c.RegenerationShields,
		RegenerationCounterShields: c.RegenerationCounterShields,
		RegenerationDrawers:        append([]uuid.UUID(nil), c.RegenerationDrawers...),
		FaceDown:                   c.FaceDown,
		FaceDownKind:               c.FaceDownKind,
		FaceDownListed:             c.FaceDownListed.clone(),
		FaceTurnedAt:               c.FaceTurnedAt,
		KnownBy:                    copyBoolMap(c.KnownBy),
		EnteredBattlefieldAt:       c.EnteredBattlefieldAt,
		EntryOrdinal:               c.EntryOrdinal,
		ObjectEpoch:                c.ObjectEpoch,
		TurnOvers:                  c.TurnOvers,
		ControlledSinceUpkeep:      c.ControlledSinceUpkeep,
		SummonedThisTurn:           c.SummonedThisTurn,
		UntappedAsTurnBeganSeq:     c.UntappedAsTurnBeganSeq,
		PutInGraveyardFrom:         c.PutInGraveyardFrom,
		PutInGraveyardThisTurn:     c.PutInGraveyardThisTurn,
		Surveilled:                 c.Surveilled,
		Milled:                     c.Milled,
		SuspendGranted:             c.SuspendGranted,
		ExileCountdown:             exileCountdownFromSnapshot(c.ExileCountdown),
		HauntedID:                  uuidOrNil(c.HauntedID),
		HauntedEpoch:               c.HauntedEpoch,
		HauntingEpoch:              c.HauntingEpoch,
		ExileGrants:                exileGrantsFromSnapshot(c.ExileGrants),
		MarkedLethalByDeathtouch:   c.MarkedLethalByDeathtouch,
		MarkedBySource:             append([]SourceMark(nil), c.MarkedBySource...),
		LostLastCounter:            c.LostLastCounter,
		PrintedPTKnown:             c.PrintedPTKnown,
		AttachedTo:                 c.AttachedTo,
		AttachedAt:                 c.AttachedAt,
		AttachedEpoch:              c.AttachedEpoch,
		AttachedPinned:             c.AttachedPinned,
		BaseController:             c.BaseController,
		NamedTribe:                 c.NamedTribe,
		Provenance:                 c.Provenance.Clone(),
		CraftedWith:                cloneObjectRefs(c.CraftedWith),
		DealtDamageThisGame:        cloneObjectRefs(c.DealtDamageThisGame),
		DealtDamageThisGameEpoch:   c.DealtDamageThisGameEpoch,
		Meld:                       c.Meld.clone(),
		MeldSplitFrom:              objectRefValue(c.MeldSplitFrom),
		SplitSiblings:              cloneObjectRefs(c.SplitSiblings),
		ChosenColor:                c.ChosenColor,
		ChosenPlayer:               c.ChosenPlayer,
		ChosenSecondPlayer:         c.ChosenSecondPlayer,
		ChosenName:                 c.ChosenName,
		ChosenSecondName:           c.ChosenSecondName,
		PlanarChoices:              copyPlanarChoices(c.PlanarChoices),
		ChosenOption:               c.ChosenOption,
		SecretChoice:               c.SecretChoice,
		SecretChoiceBy:             c.SecretChoiceBy,
		ChosenNumber:               c.ChosenNumber,
		ForetoldOnTurnsBegun:       c.ForetoldOnTurnsBegun,
		TimesAttacked:              c.TimesAttacked,
		ChosenPermanent:            objectRefValue(c.ChosenPermanent),
		LinkedPermanent:            objectRefValue(c.LinkedPermanent),
		ChosenCard:                 objectRefValue(c.ChosenCard),
		Notes:                      append([]string(nil), c.Notes...),
		Hosted:                     cloneObjectRefs(c.Hosted),
		PlayerNotes:                copyPlayerNotes(c.PlayerNotes),
		StoredDice:                 append([]int(nil), c.StoredDice...),
		Devoured:                   c.Devoured,
		DevouredTally:              c.DevouredTally,
		TributePaid:                c.TributePaid,
		Unearthed:                  c.Unearthed,
		ModesChosen:                copyModesChosen(c.ModesChosen),
		ClassLevel:                 c.ClassLevel,
		Solved:                     c.Solved,
		Harnessed:                  c.Harnessed,
		Monstrous:                  c.Monstrous,
		Renowned:                   c.Renowned,
		DealtCombatDamage:          c.DealtCombatDamage,
		DealtDamage:                c.DealtDamage,
		Bestowed:                   c.Bestowed,
		EnchantSwapped:             c.EnchantSwapped,
		EnchantReturned:            restoreObjectRefPtr(c.EnchantReturned),
		ReturnedAura:               c.ReturnedAura,
		AuraFormEndBy:              uuidOrNil(c.AuraFormEndBy),
		AuraFormEndCost:            c.AuraFormEndCost,
		Saddled:                    c.Saddled,
		SaddledBy:                  append([]ObjectRef(nil), c.SaddledBy...),
		Suspected:                  c.Suspected,
		SuspectedAt:                c.SuspectedAt,
		PairedWith:                 c.PairedWith,
		LostKeywords:               append([]string(nil), c.LostKeywords...),
		CopyLostAbilities:          copyLostAbilities(c.CopyLostAbilities),
		PerpetualKeywords:          append([]string(nil), c.PerpetualKeywords...),
		Perpetual:                  append([]PerpetualMod(nil), c.Perpetual...),
		Conjured:                   c.Conjured,
		NotFromStartingDeck:        c.NotFromStartingDeck,
		TokenCard:                  c.TokenCard,
		RingBearer:                 c.RingBearer,
		RingTemptations:            c.RingTemptations,
		Unlocked:                   c.Unlocked,
		Fused:                      c.Fused,
		Prepared:                   c.Prepared,
		PrepareCopy:                c.PrepareCopy,
		CardCopy:                   c.CardCopy,
		NoExtraTurnsFor:            c.NoExtraTurnsFor,
		PreparedBy:                 c.PreparedBy,
		Ransom:                     c.Ransom,
		HiddenBy:                   c.HiddenBy,
		ExiledWith:                 c.ExiledWith,
		ExiledWithAbility:          restoreExiledWithAbility(c.ExiledWithAbility),
		ExiledWithTurn:             c.ExiledWithTurn,
		ExiledByAbilityOf:          uuidOrNil(c.ExiledByAbilityOf),
		EncodedOn:                  restoreEncodedOn(c.EncodedOn),
		CreatedWith:                restoreEncodedOn(c.CreatedWith),
		EncodedAt:                  c.EncodedAt,
		PhasedOutBy:                c.PhasedOutBy,
		PhaseInLockedBy:            c.PhaseInLockedBy,
		PhaseInBarredBy:            c.PhaseInBarredBy,
		PhaseInBarredEpoch:         c.PhaseInBarredEpoch,
		PhaseInBarredFor:           c.PhaseInBarredFor,
		PhaseInBarredThroughPlayer: c.PhaseInBarredThroughPlayer,
		PhaseInBarredThroughTurn:   c.PhaseInBarredThroughTurn,
		PhaseInBarredWhileTapped:   c.PhaseInBarredWhileTapped,
		PhaseInBarredWhileFaceUp:   c.PhaseInBarredWhileFaceUp,
		PhaseInOnPlaneswalk:        c.PhaseInOnPlaneswalk,
		PhaseInOnVisitRollBy:       uuidOrNil(c.PhaseInOnVisitRollBy),
		PhaseInOnVisitRollAtMost:   c.PhaseInOnVisitRollAtMost,
		PlanarTriggersTwice:        c.PlanarTriggersTwice,
		PhasedOutIndirect:          c.PhasedOutIndirect,
		TapOnPhaseIn:               c.TapOnPhaseIn,
		StartingDefense:            c.StartingDefense,
		ProtectorPlayerID:          c.ProtectorPlayerID,
		AbilitiesLostOnRestore:     c.AbilitiesLostOnRestore,
	}
	// #522: the parity check. A card this binary's catalog hands back
	// fewer abilities for than the file recorded is restored anyway
	// and flagged, for the rest of the game, as not automated. The
	// report half is GameSnapshot.AbilityShortfalls, through the same
	// function.
	if _, short := abilityShortfallOf(c); short {
		out.AbilitiesLostOnRestore = true
	}
	if c.VariableToughness != nil {
		out.VariableToughness = *c.VariableToughness
	} else {
		backfillVariableToughness(&out)
	}
	// Re-derive intrinsic abilities from the catalog. This is the
	// half of the closure problem that DOES have an answer: the
	// closures came out of the catalog by oracle ID, and the catalog
	// is code the new binary already has. A token copy carries the
	// copied card's oracle ID (CR 707.2), so it comes back whole.
	//
	// A TOKEN takes the same route since #521, under the synthetic
	// key its template registered (game/token_key.go) — which is the
	// whole of why a Treasure no longer blocks a restore point.
	//
	// An object with NEITHER identity cannot be looked up;
	// snapshotCard already counted it in the census, so a strict
	// restore never reaches this line with abilities to rebuild.
	if key := restoreAbilityKey(c); key != "" {
		if c.ManaAbilityCount > 0 && CatalogManaAbilities != nil {
			out.ManaAbilities = CatalogManaAbilities(key)
		}
		if c.ActivatedAbilityCount > 0 && CatalogActivatedAbilities != nil {
			out.ActivatedAbilities = CatalogActivatedAbilities(key)
		}
	}
	// ADR 0069: a snapshot written before FaceDownKind existed carries
	// no kind, and a face-down card with no kind has no rule attached
	// — no viewers row, no CR 708.2 answer. The only face-down object
	// that could exist in such a file is a Necropotence exile, so it
	// restores as one and comes back with the visibility it had
	// (nobody may look) rather than as an unclassified flag. No schema
	// bump: this is the field zero-valuing correctly, which
	// SnapshotSchemaVersion's policy says does not need one.
	if out.FaceDown && out.FaceDownKind == FaceDownNone {
		out.FaceDownKind = FaceDownExiled
	}
	// `effective` is intentionally left nil: it is a derived cache,
	// and restoreGame bumps layerVersion so the next read recomputes.
	for i := range c.MeldedFrom {
		out.MeldedFrom = append(out.MeldedFrom, restoreCard(&c.MeldedFrom[i]))
	}
	for i := range c.MergedFrom {
		out.MergedFrom = append(out.MergedFrom, restoreCard(&c.MergedFrom[i]))
	}
	for i := range c.Underneath {
		out.Underneath = append(out.Underneath, restoreCard(&c.Underneath[i]))
	}
	return out
}

func restorePlayer(p *playerSnapshot) *Player {
	out := &Player{
		ID:                          p.ID,
		Name:                        p.Name,
		Seat:                        p.Seat,
		StartingDeckSize:            p.StartingDeckSize,
		SeatedCommanders:            cloneSeatedCommanders(p.SeatedCommanders),
		StartingLife:                p.StartingLife,
		TypeEquivalences:            append([]TypeEquivalence(nil), p.TypeEquivalences...),
		DeclinedTokenTreatments:     append([]string(nil), p.DeclinedTokenTreatments...),
		Life:                        p.Life,
		Poison:                      p.Poison,
		Energy:                      p.Energy,
		Library:                     restoreZone(p.Library, ZoneLibrary),
		Hand:                        restoreZone(p.Hand, ZoneHand),
		Graveyard:                   restoreZone(p.Graveyard, ZoneGraveyard),
		Command:                     restoreZone(p.Command, ZoneCommand),
		Emblems:                     restoreZone(p.Emblems, ZoneCommand),
		Companion:                   restoreCompanionZone(p.Companion),
		Sideboard:                   restoreCompanionZone(p.Sideboard),
		AttractionDeck:              restoreCommandPile(p.AttractionDeck),
		Junkyard:                    restoreCommandPile(p.Junkyard),
		ContraptionDeck:             restoreCommandPile(p.ContraptionDeck),
		Scrapheap:                   restoreCommandPile(p.Scrapheap),
		CrankSprocket:               p.CrankSprocket,
		Archenemy:                   p.Archenemy,
		Team:                        p.Team,
		SchemeDeck:                  restoreCommandPile(p.SchemeDeck),
		SchemesInMotionInstead:      append([]int(nil), p.SchemesInMotionInstead...),
		StickerSheetPool:            cloneStickerSheets(p.StickerSheetPool),
		StickerSheets:               cloneStickerSheets(p.StickerSheets),
		HasSideboard:                restoredSideboardPool(p),
		Draft:                       cloneDraftRecord(p.Draft),
		CardPoolOutsideAtStart:      p.CardPoolOutsideAtStart,
		StartingDeckSet:             p.StartingDeckSet,
		OpeningHandStarts:           append([]uuid.UUID(nil), p.OpeningHandStarts...),
		BeginInGraveyardAsked:       p.BeginInGraveyardAsked,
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
		LossCause:                   LossCause(p.LossCause),
		FinalBoard:                  cloneFinalBoard(p.FinalBoard),
		DepartedPermanents:          restoreDepartedPermanents(p.DepartedPermanents),
		Removed:                     p.Removed,
		HandKept:                    p.HandKept,
		MulliganDecided:             p.MulliganDecided,
		mulliganBottoming:           p.MulliganBottoming,
		TriggerOrder:                restoredTriggerOrder(p.TriggerOrder, p.TriggerOrderAlwaysAsk),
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
		Dungeon:                     cloneDungeonState(p.Dungeon),
		CompletedDungeons:           append([]string(nil), p.CompletedDungeons...),
		AttemptedEmptyDraw:          p.AttemptedEmptyDraw,
		Counters:                    copyStringIntMap(p.Counters),
		MaxHandSize:                 p.MaxHandSize,
		MaxHandSizeAt:               p.MaxHandSizeAt,
		Speed:                       p.Speed,
		Coolness:                    p.Coolness,
		Affiliations:                p.Affiliations.Clone(),
		MaxLife:                     p.MaxLife,
		BuddyList:                   append([]string(nil), p.BuddyList...),
		Favorites:                   append([]string(nil), p.Favorites...),
		PsychicDamage:               p.PsychicDamage,
		LandDropsPerTurn:            p.LandDropsPerTurn,
	}
	// ADR 0018's eighth amendment (#3016): additive, absent restores empty.
	out.TriggerOrderMemory = copyTriggerOrderMemory(p.TriggerOrderMemory)
	if p.FirstSpellCast != nil {
		out.FirstSpellCast = *p.FirstSpellCast
	}
	out.NonDeckSpellsCast = p.NonDeckSpellsCast
	// #500: a snapshot written before the field existed carries no
	// value for it, and restoring 0 would seat a player who may never
	// play a land again. Nothing in the catalog sets an allowance of
	// zero, so a non-positive restored value is an old snapshot and
	// means the default.
	if out.LandDropsPerTurn <= 0 {
		out.LandDropsPerTurn = DefaultLandDropsPerTurn
	}
	// #623: a pre-emblem file carries no emblem zone, so restoreZone
	// hands back one owned by nobody. newPlayer stamps the owner, so
	// stamp it here too and a restored seat is the shape a fresh one
	// is.
	if out.Emblems != nil {
		out.Emblems.Owner = out.ID
	}
	// clonePlayer guarantees these two are non-nil even when empty;
	// match it so a restored game and a cloned one are the same shape.
	out.CommanderDamage = copyIntMap(p.CommanderDamage)
	if out.CommanderDamage == nil {
		out.CommanderDamage = make(map[uuid.UUID]int)
	}
	out.CommanderCasts = copyIntMap(p.CommanderCasts)
	if out.CommanderCasts == nil {
		out.CommanderCasts = make(map[uuid.UUID]int)
	}
	out.SignatureSpellOathbreakers = copyUUIDPairMap(p.SignatureSpellOathbreakers)
	if len(p.LifeHistory) > 0 {
		out.LifeHistory = make([]LifeChange, len(p.LifeHistory))
		copy(out.LifeHistory, p.LifeHistory)
	}
	if len(p.ManaPool) > 0 {
		out.ManaPool = make(ManaPool, len(p.ManaPool))
		for i, t := range p.ManaPool {
			out.ManaPool[i] = t.clone()
		}
	}
	out.CastPermissions = cloneCastPermissions(p.CastPermissions)
	out.Statics = clonePlayerStatics(p.Statics)
	return out
}

// restoreStackItem rebuilds one stack item. It reports false when the
// item was stamped with a catalog row this binary cannot find (ADR 0041
// P9, the owner's Q3): the item is restored as a manual one and the
// caller flags its source.
func restoreStackItem(s *stackItemSnapshot) (*StackItem, bool) {
	out := &StackItem{
		ID:                   s.ID,
		Kind:                 s.Kind,
		Controller:           s.Controller,
		BaseController:       s.BaseController,
		Owner:                s.Owner,
		SourceCardID:         s.SourceCardID,
		SourceEpoch:          s.SourceEpoch,
		SourceObject:         s.SourceObject.value(),
		SourceTurnOvers:      s.SourceTurnOvers,
		SourceUntapped:       s.SourceUntapped,
		TargetsAreObjects:    s.TargetsAreObjects,
		GrantedBy:            uuidOrNil(s.GrantedBy),
		Label:                s.Label,
		DoubledBy:            s.DoubledBy,
		DoubledByName:        s.DoubledByName,
		Targets:              copyTargetRefs(s.Targets),
		Spliced:              cloneSplicedTexts(s.Spliced),
		Payload:              copyTargetRefs(s.Payload),
		Trigger:              cloneTriggerContext(s.Trigger),
		Modes:                copyInts(s.Modes),
		XValue:               s.XValue,
		Distribution:         copyIntMap(s.Distribution),
		KeywordDivision:      cloneKeywordDivision(s.KeywordDivision),
		TargetChoosers:       copyTargetChoosers(s.TargetChoosers),
		TargetObjects:        cloneObjectRefs(s.TargetObjects),
		IllegalTargets:       copyTargetRefs(s.IllegalTargets),
		ModeChooser:          uuidOrNil(s.ModeChooser),
		HoldPriority:         s.HoldPriority,
		CastFromZone:         s.CastFromZone,
		CastOrdinal:          s.CastOrdinal,
		AltCost:              s.AltCost,
		AltCostLabel:         s.AltCostLabel,
		MutateUnder:          s.MutateUnder,
		Foretold:             s.Foretold,
		ForetoldOnTurnsBegun: s.ForetoldOnTurnsBegun,
		OwnFlashCast:         s.OwnFlashCast,
		CastValues:           copyStringIntMap(s.CastValues),
		EntersTapped:         s.EntersTapped,
		EntryRolls:           copyInts(s.EntryRolls),
		FaceDown:             s.FaceDown,
		AltCostExiles:        s.AltCostExiles,
		SplitSecond:          s.SplitSecond,
		IsCopy:               s.IsCopy,
		Uncopyable:           s.Uncopyable,
		Cycling:              s.Cycling,
		ExileWithCounter:     s.ExileWithCounter,
		ExileAndPlot:         s.ExileAndPlot,
		ExileAndReturn:       s.ExileAndReturn,
		ExileAndSuspend:      s.ExileAndSuspend,
		ExileLinkedTo:        clonePermissionCardRefPtr(s.ExileLinkedTo),
		Seq:                  s.Seq,
		Ordered:              s.Ordered,
		// #3863
		ExileInsteadOfGraveyard:  s.ExileInsteadOfGraveyard,
		BottomInsteadOfGraveyard: s.BottomInsteadOfGraveyard,
		HandInsteadOfGraveyard:   s.HandInsteadOfGraveyard,
		Commutes:                 s.Commutes,
		Paid:                     clonePaidCost(s.Paid),
		Body:                     s.Body,
		Params:                   effectParamsValue(s.Params),
		// Effect stays nil unless the item is keyed. A SPELL does not
		// need one — resolution dispatches through EffectResolver by
		// oracle ID — but an ability does, which is why a stack item
		// with an unkeyed Effect is counted in the census and keeps
		// the snapshot from being a restore point.
	}
	out.CantBeCountered = copyCounterShieldMarks(s.CantBeCountered) // ADR 0106 §4 (#1806)
	out.PromisedCounters = copyPromisedCounters(s.PromisedCounters) // #1852
	out.HadConvoke = s.HadConvoke                                   // #5647
	out.TargetsAnnouncePending = s.TargetsAnnouncePending           // #1539
	out.Optional = cloneOptionalTrigger(s.Optional)                 // #2494
	if _, ok := catalogBodySlot(s.Body); ok {
		// A stamped activated or triggered ability (P9): the row gives
		// back the Effect, the target clause and the mode clause
		// together, with the owner's Q2 name check. No row is Q3.
		return out, restoreCatalogAbility(out, s)
	}
	if s.Body != "" {
		out.Effect = bodyEffect(s.Body, out.Params)
	}
	if s.HasTargetSpec && spellSpecRederivable(*s) {
		// The clause the spell was ANNOUNCED under, not the printed
		// one: an alternative cost (cleave) or a paid optional cost
		// (a promised gift, ADR 0089 §3) may have rewritten it, and
		// both are recorded on the item. castTargetSpecForItem is the
		// one function that applies both rewrites, in the order the
		// announce path does.
		out.targetSpec = castTargetSpecForItem(s.OracleID, out)
	} else if s.HasTargetSpec && s.Body != "" {
		// A CR 603.12 reflexive trigger (ADR 0041 P9, #1497, tier 4):
		// the clause was declared alongside the body's registration
		// (ReflexiveBody), keyed the same way, so it is re-derived from
		// there rather than from a catalog row.
		out.targetSpec = stampReflexivePayload(reflexiveTargetSpecFor(s.Body, s.SourceCardID, out.Params), out.Payload)
	}
	if s.HasModeSpec && s.Kind == StackItemSpell && s.OracleID != "" && CatalogModeSpec != nil {
		out.modeSpec = CatalogModeSpec(s.OracleID)
	} else if s.HasModeSpec && s.Body != "" {
		// A modal CR 603.12 reflexive trigger (#4579): its mode clause was
		// declared with the body (ReflexiveModalBody).
		out.modeSpec = reflexiveModeSpecFor(s.Body, s.SourceCardID, out.Params)
	}
	return out, true
}

func restoreDelayedTrigger(d *delayedTriggerSnapshot) *DelayedTrigger {
	out := &DelayedTrigger{
		ID:                 d.ID,
		Controller:         d.Controller,
		SourceCardID:       d.SourceCardID,
		SourceObject:       d.SourceObject.value(),
		SourceTurnOvers:    d.SourceTurnOvers,
		Label:              d.Label,
		At:                 d.At,
		ControllerTurnOnly: d.ControllerTurnOnly,
		NotBeforeSeq:       d.NotBeforeSeq,
		OnExtraTurn:        d.OnExtraTurn,
		OnPhaseID:          d.OnPhaseID,
		OnSeq:              d.OnSeq,
		TurnOf:             uuidOrNil(d.TurnOf),
		CreatedSeq:         d.CreatedSeq,
		// checkEffectKeys has already refused a key this binary has
		// no body or condition for, so these refs are registered ones.
		Body:             BodyRef{key: d.Body},
		Params:           effectParamsValue(d.Params),
		Condition:        ConditionRef{key: d.Condition},
		CondParams:       effectParamsValue(d.CondParams),
		OptionalQuestion: d.OptionalQuestion,
		Until:            d.Until,
		UntilLeaves:      d.UntilLeaves.value(),
		Due:              d.Due,
		UntilThen:        BodyRef{key: d.UntilThen},
		UntilThenLabel:   d.UntilThenLabel,
		Repeats:          d.Repeats,
		OncePerBatch:     d.OncePerBatch,
		ThroughCleanup:   d.ThroughCleanup,
		ManaTapSubtype:   d.ManaTapSubtype,
		ManaAdds:         d.ManaAdds,

		ManaTapControllerOnly: d.ManaTapControllerOnly,
		CopiesSpell:           cloneEpicSpell(d.CopiesSpell),
		WhileExiled:           d.WhileExiled.value(),
		PayToCancel:           clonePayToCancel(d.PayToCancel),
	}
	if d.Duration != nil {
		dur := *d.Duration
		out.Duration = &dur
	}
	if len(d.On) > 0 {
		out.On = append([]EventKind(nil), d.On...)
	}
	if len(d.Cards) > 0 {
		out.Cards = append([]uuid.UUID(nil), d.Cards...)
	}
	return out
}

func restorePendingChoice(c *pendingChoiceSnapshot) *PendingChoice {
	out := &PendingChoice{
		ID:                    c.ID,
		Kind:                  c.Kind,
		Chooser:               c.Chooser,
		FromPlayer:            c.FromPlayer,
		Count:                 c.Count,
		Source:                c.Source,
		Reason:                c.Reason,
		CoinAllowStop:         c.CoinAllowStop,
		CoinCount:             c.CoinCount,
		CoinMaxUsefulWins:     c.CoinMaxUsefulWins,
		CoinWins:              c.CoinWins,
		ColorOptions:          copyStrings(c.ColorOptions),
		ColorPurpose:          c.ColorPurpose,
		ColorMulti:            c.ColorMulti,
		ControlPurpose:        c.ControlPurpose,
		ManaRestrictions:      copyStrings(c.ManaRestrictions),
		ManaRiders:            copyManaRiders(c.ManaRiders),
		ManaSourceKinds:       c.ManaSourceKinds,
		ManaRainbow:           c.ManaRainbow,
		ManaLifeLoss:          c.ManaLifeLoss,
		ManaAmounts:           copyManaAmounts(c.ManaAmounts),
		ManaDifferent:         c.ManaDifferent,
		ManaChosen:            copyStrings(c.ManaChosen),
		ManaLabel:             c.ManaLabel,
		ManaSettled:           copyStrings(c.ManaSettled),
		ManaPicksLeft:         copyManaPickSlots(c.ManaPicksLeft),
		ManaAbilityRun:        c.ManaAbilityRun,
		ManaAbilityAmount:     c.ManaAbilityAmount,
		ManaTapped:            c.ManaTapped,
		ManaRecolorsSource:    c.ManaRecolorsSource,
		ReplacementEffectIDs:  copyReplacementEffectIDs(c.ReplacementEffectIDs),
		NoLegalTarget:         c.NoLegalTarget,
		PickTargetPlayers:     copyUUIDs(c.PickTargetPlayers),
		PickTargetCards:       copyUUIDs(c.PickTargetCards),
		PickTargetMin:         c.PickTargetMin,
		PickTargetMax:         c.PickTargetMax,
		PickTargetFor:         c.PickTargetFor,
		PickTargetHarmful:     c.PickTargetHarmful,
		PickTargetBeneficial:  c.PickTargetBeneficial,
		RetargetItem:          c.RetargetItem,
		RetargetPolicy:        c.RetargetPolicy,
		RetargetOptional:      c.RetargetOptional,
		RetargetSlot:          c.RetargetSlot,
		RetargetReason:        c.RetargetReason,
		RetargetNext:          append([]TargetRef(nil), c.RetargetNext...),
		RetargetTo:            c.RetargetTo,
		RetargetNewCreature:   c.RetargetNewCreature,
		RetargetNewPlayer:     c.RetargetNewPlayer,
		ModeOptionIndex:       copyInts(c.ModeOptionIndex),
		ModeOptionLabel:       copyStrings(c.ModeOptionLabel),
		ModeMin:               c.ModeMin,
		ModeMax:               c.ModeMax,
		ModeRepeatable:        c.ModeRepeatable,
		ModeFarOut:            c.ModeFarOut,
		ModePrintedMin:        c.ModePrintedMin,
		ModePrintedMax:        c.ModePrintedMax,
		ModeUsedIndex:         copyInts(c.ModeUsedIndex),
		ModeUsedLabel:         copyStrings(c.ModeUsedLabel),
		ModeNotChosen:         c.ModeNotChosen,
		ModePickFor:           uuidOrNil(c.ModePickFor),
		SacrificeOptions:      copyUUIDs(c.SacrificeOptions),
		DiscardOptions:        copyUUIDs(c.DiscardOptions),
		CastPile:              copyUUIDs(c.CastPile),
		DiscardLabel:          c.DiscardLabel,
		PickDestination:       c.PickDestination,
		PickOptional:          c.PickOptional,
		PickUpTo:              c.PickUpTo,
		PickFromGraveyard:     c.PickFromGraveyard,
		PickThen:              c.PickThen,
		PickMatchArg:          c.PickMatchArg,
		ChooseLiveZone:        c.ChooseLiveZone,
		ChooseAnyOwner:        c.ChooseAnyOwner,
		PickMeasures:          copyInts(c.PickMeasures),
		PickSlots:             copyInts(c.PickSlots),
		PickExiledWith:        pickExiledWithRestored(c.PickExiledWith),
		CopyOptions:           copyUUIDs(c.CopyOptions),
		ExchangesText:         c.ExchangesText,
		CopyUse:               c.CopyUse,
		ExcludedTypes:         copyStrings(c.ExcludedTypes),
		SecondName:            c.SecondName,
		NotBasicLandName:      c.NotBasicLandName,
		CreatureCardName:      c.CreatureCardName,
		NonlandCardName:       c.NonlandCardName,
		OracleCardName:        c.OracleCardName,
		NameVocabulary:        copyStrings(c.NameVocabulary),
		WordVocabulary:        c.WordVocabulary,
		WordMin:               c.WordMin,
		WordMax:               c.WordMax,
		WordExclude:           copyStrings(c.WordExclude),
		GuessShown:            c.GuessShown,
		WordCovered:           uuidOrNil(c.WordCovered),
		ScryCards:             copyUUIDs(c.ScryCards),
		LibraryPlacement:      c.LibraryPlacement,
		LibraryTopCount:       c.LibraryTopCount,
		LibraryTopDepth:       c.LibraryTopDepth,
		TriggerOrderIDs:       copyUUIDs(c.TriggerOrderIDs),
		TriggerOrderWhy:       c.TriggerOrderWhy,
		PayCost:               c.PayCost,
		SearchCards:           copyUUIDs(c.SearchCards),
		SearchGraveyardCards:  copyUUIDs(c.SearchGraveyardCards),
		SearchHandCards:       copyUUIDs(c.SearchHandCards),
		SearchLibraryBottom:   c.SearchLibraryBottom,
		SearchAdmitsShuffled:  copyUUIDs(c.SearchAdmitsShuffled),
		SearchMax:             c.SearchMax,
		SearchMin:             c.SearchMin,
		MayCastCard:           c.MayCastCard,
		MayCastKeyword:        c.MayCastKeyword,
		MustCast:              c.MustCast,
		AcceptLabel:           c.AcceptLabel,
		DeclineLabel:          c.DeclineLabel,
		LifeCost:              c.LifeCost,
		PoisonCost:            c.PoisonCost,
		DeclineEndsLoop:       c.DeclineEndsLoop,
		AcceptKeepsCard:       c.AcceptKeepsCard,
		AcceptDraws:           c.AcceptDraws,
		AcceptMills:           c.AcceptMills,
		AcceptTaps:            c.AcceptTaps,
		DeclineTokens:         c.DeclineTokens,
		AcceptCounters:        c.AcceptCounters,
		AcceptSacrifices:      copyUUIDs(c.AcceptSacrifices),
		AcceptSacrificeCount:  c.AcceptSacrificeCount,
		AcceptExilesHand:      c.AcceptExilesHand,
		private:               c.Private,
		OwedInStep:            c.OwedInStep,
		GuardsStackItem:       c.GuardsStackItem,
		PayActionClause:       copyPayAction(c.PayActionClause),
		PaySpendPurpose:       c.PaySpendPurpose,
		Asked:                 copyAskedItem(c.Asked),
		PayTap:                copyPayTapSpec(c.PayTap),
		PayAmount:             copyPayAmountPrompt(c.PayAmount),
		MayPayX:               copyMayPayXClause(c.MayPayX),
		PickNumber:            c.PickNumber,
		PickWords:             copyStrings(c.PickWords),
		PickNums:              copyInts(c.PickNums),
		Assist:                cloneAssistPrompt(c.Assist),
		AttackSplit:           restoreAttackSplit(c.AttackSplit),
		OptionObjects:         cloneObjectRefs(c.OptionObjects),
		OptionalItem:          c.OptionalItem,
		OptionalTradeFor:      c.OptionalTradeFor,
		OptionalSubject:       c.OptionalSubject,
		NoGain:                c.NoGain,
		ChooseCards:           copyUUIDs(c.ChooseCards),
		ChoosePlayers:         copyUUIDs(c.ChoosePlayers),
		ChooseSuggested:       copyUUIDs(c.ChooseSuggested),
		ChooseDestination:     c.ChooseDestination,
		DeclineDraws:          c.DeclineDraws,
		ChooseMin:             c.ChooseMin,
		CollectionSuggestions: copyStrings(c.CollectionSuggestions),
		ChooseMax:             c.ChooseMax,
		PickOptions:           cloneChoiceOptions(c.PickOptions),
		OptionCarry:           copyUUIDs(c.OptionCarry),
		OptionSubject:         c.OptionSubject,
		PayCauseController:    c.PayCauseController,
		PayCauseItem:          c.PayCauseItem,
		PayCauseTriggered:     c.PayCauseTriggered,
		CouncilVote:           cloneCouncilVote(c.CouncilVote),
		TurnSkipOrder:         cloneTurnSkipOrder(c.TurnSkipOrder),
		AnyPlayerOffer:        cloneAnyPlayerOffer(c.AnyPlayerOffer),
		LoopShortcutKey:       c.LoopShortcutKey,
		LoopShortcutCount:     c.LoopShortcutCount,
		LoopShortcutRepeat:    c.LoopShortcutRepeat,
		midResolution:         c.MidResolution,
		AutoAnswerKey:         c.AutoAnswerKey,
		AutoAnswerCard:        c.AutoAnswerCard,
		AutoAnswerPrompt:      c.AutoAnswerPrompt,
		AskedByHand:           c.AskedByHand,
		// #4290: the run this prompt is one leg of (PromptRuns).
		promptRun: c.PromptRun,
		ordered:   cloneOrderedPicks(c.Ordered),
		// Every resume frame stays nil. This is the phase-1 line in
		// the sand, and the census is how it is enforced rather than
		// hoped for.

		// #7410.
		AcceptShufflesOrderedTop: c.AcceptShufflesOrderedTop,
	}
	if c.DamageAssignment != nil {
		da := *c.DamageAssignment
		da.BlockerIDs = copyUUIDs(c.DamageAssignment.BlockerIDs)
		da.SourceLKI = copyCharacteristic(c.DamageAssignment.SourceLKI)
		out.DamageAssignment = &da
	}
	return out
}

// ---------------------------------------------------------------
// small helpers
// ---------------------------------------------------------------

func labelOr(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

// copyManaAmounts deep-copies PendingChoice.ManaAmounts (#742).
func copyManaAmounts(in map[string]int) map[string]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	return append([]string(nil), in...)
}

func copyInts(in []int) []int {
	if len(in) == 0 {
		return nil
	}
	return append([]int(nil), in...)
}

func copyUUIDs(in []uuid.UUID) []uuid.UUID {
	if len(in) == 0 {
		return nil
	}
	return append([]uuid.UUID(nil), in...)
}

func copyTargetRefs(in []TargetRef) []TargetRef {
	if len(in) == 0 {
		return nil
	}
	return append([]TargetRef(nil), in...)
}

// copyCharacteristic deep-copies an optional characteristics snapshot
// — the CR 702.16e last-known information a damage-assignment frame
// carries (#662). Value copy plus its own slices, so a restored frame
// shares nothing with the live one.
func copyCharacteristic(in *Characteristic) *Characteristic {
	if in == nil {
		return nil
	}
	out := *in
	out.Types = copyStrings(in.Types)
	out.Subtypes = copyStrings(in.Subtypes)
	out.Supertypes = copyStrings(in.Supertypes)
	out.Colors = copyStrings(in.Colors)
	out.Abilities = copyStrings(in.Abilities)
	out.SourceCounters = copyCounterMap(in.SourceCounters)
	if len(in.GrantedAbilities) > 0 {
		out.GrantedAbilities = append([]GrantedAbility(nil), in.GrantedAbilities...)
	}
	if len(in.BorrowedAbilities) > 0 {
		out.BorrowedAbilities = append([]BorrowedAbility(nil), in.BorrowedAbilities...)
	}
	return &out
}

func copyReplacementEffectIDs(in []ReplacementEffectID) []ReplacementEffectID {
	if len(in) == 0 {
		return nil
	}
	return append([]ReplacementEffectID(nil), in...)
}

func copyIntMap(in map[uuid.UUID]int) map[uuid.UUID]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// copyUUIDListMap deep-copies a per-player list map (DrawnThisTurn),
// giving each player's slice its own backing array so a capture cannot
// be grown by the game it was taken from.
func copyUUIDListMap(in map[uuid.UUID][]uuid.UUID) map[uuid.UUID][]uuid.UUID {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID][]uuid.UUID, len(in))
	for k, v := range in {
		out[k] = append([]uuid.UUID(nil), v...)
	}
	return out
}

// copyUUIDPairMap is copyBoolMap for a card-to-card map —
// Game.announcedBlocks, blocker to the attacker its EventBlock named
// (#830).
func copyUUIDPairMap(in map[uuid.UUID]uuid.UUID) map[uuid.UUID]uuid.UUID {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]uuid.UUID, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// copyNestedIntMap deep-copies a two-level count map, dropping empty
// inner maps (#4191).
func copyNestedIntMap(in map[uuid.UUID]map[uuid.UUID]int) map[uuid.UUID]map[uuid.UUID]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]map[uuid.UUID]int, len(in))
	for k, v := range in {
		if inner := copyIntMap(v); inner != nil {
			out[k] = inner
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func copyBoolMap(in map[uuid.UUID]bool) map[uuid.UUID]bool {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyStringIntMap(in map[string]int) map[string]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// copyStringUint64Map is copyStringIntMap for Game.oncePerBatchFired,
// whose values are batch ids (#829).
func copyStringUint64Map(in map[string]uint64) map[string]uint64 {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]uint64, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyTallyMap(in map[uuid.UUID]CastTally) map[uuid.UUID]CastTally {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]CastTally, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// copyFaces deep-copies a face list. Face is pure printed data
// (strings and ints), so a value copy of each element is enough.
func copyFaces(in []Face) []Face {
	if len(in) == 0 {
		return nil
	}
	return append([]Face(nil), in...)
}

// copyPrintedValues deep-copies a card's stashed pre-copy printed
// values (CR 707 — see copy.go). nil in, nil out: the overwhelming
// majority of cards are not copies of anything.
//
// The value itself is pure data, which is why PrintedValues
// deliberately excludes the closure-bearing ability slices: a mirror
// that could not marshal would fail on the write path, in
// production, for one unlucky game.
func copyPrintedValues(in *PrintedValues) *PrintedValues {
	if in == nil {
		return nil
	}
	out := in.Clone()
	return &out
}

// snapshotObjectRefPtr carries a Card ObjectRef field that is omitted
// at its zero value (Card.EnchantReturned): nil for the zero ref.
func snapshotObjectRefPtr(r ObjectRef) *ObjectRef {
	if r == (ObjectRef{}) {
		return nil
	}
	return &r
}

// restoreObjectRefPtr is snapshotObjectRefPtr's inverse: the zero ref
// for an absent key.
func restoreObjectRefPtr(r *ObjectRef) ObjectRef {
	if r == nil {
		return ObjectRef{}
	}
	return *r
}
