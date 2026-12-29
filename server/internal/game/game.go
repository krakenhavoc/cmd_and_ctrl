package game

import (
	"errors"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// MinPlayers and MaxPlayers bound a legal game. Commander allows up to
// 10 players per the MTG comprehensive rules, but cmd_and_ctrl is
// scoped to 4-player games per PLAN.md §1, and that bound gates the
// table layout work in S05 and the Commander damage grid in S10.
const (
	MinPlayers = 2
	MaxPlayers = 4
)

// MaxTableSeats is the most seats any table has: an Emperor table's, six
// by default (CR 809.1, ADR 0250 §1) and up to EmperorMaxSeats with
// larger teams (CR 809.6, §12). Every other table stays within
// MaxPlayers. A per-seat array is sized by this.
const MaxTableSeats = EmperorMaxSeats

// MaxOpponents is the most opponents a player has at any table: six at an
// Emperor table of three teams of three (CR 809.6), four at a Star table
// (ADR 0252), three elsewhere. A card's static "for each opponent" clause
// list has this many clauses (#9687).
const MaxOpponents = 6

// State is the lifecycle state of a game.
type State string

const (
	// StateLobby is the pre-start state: players are joining, decks
	// are being imported. Only AddPlayer and Start are valid.
	StateLobby State = "lobby"

	// StateActive is an ongoing game. Zone mutations and turn advances
	// are legal; AddPlayer is not.
	StateActive State = "active"

	// StateEnded is a finished game. No mutations are legal; the game
	// is retained for replay or inspection.
	StateEnded State = "ended"
)

// Game is the complete server-side state of one Commander table. A
// Game is safe for concurrent access: every public method takes the
// internal rwmutex. Callers outside this package never touch fields
// directly — the exported methods are the whole surface. Read-only
// consumers (like the protocol view builder) should use ReadSnapshot.
//
// Zero-value Game is not valid; use NewGame.
type Game struct {
	ID        uuid.UUID
	CreatedAt time.Time
	State     State

	// Outcome is the result of an ended game — who won, or a draw, and
	// why (ADR 0057 Decision 5, game_end.go). Nil while the game is
	// active, and nil for a game ended by End() with no result (an
	// abandoned table). Written only by endGameLocked.
	Outcome *GameOutcome

	// ActiveSeatLeftPending is set when the ACTIVE player loses the
	// game by an effect in the middle of a resolution (ADR 0057
	// Decision 3). They leave at once, but the game-over check and the
	// turn rotation wait for the next SBA loss pass, which consumes
	// the flag: beginning the next turn must never run inside a
	// resolving callback (ADR 0059 Decision 6). Plain data, carried by
	// Clone and the snapshot.
	ActiveSeatLeftPending bool

	// TurnChangePending is set while the turn change waits on one
	// question: which skip takes an extra turn (ADR 0188 Decision 12,
	// CR 616.1, turn_skip_order.go). The old turn has closed, the next
	// has not begun, and the cursor stays where the old turn left it
	// with nobody holding priority. Cleared by the answer's resume.
	// Plain data, carried by Clone and the snapshot.
	TurnChangePending bool

	// TurnEndPending is set when an effect ended the turn (CR 724.1,
	// #2165, end_turn.go). The effect has done the parts of the process
	// that may run inside a resolution — the waiting triggers are gone,
	// the stack is exiled and nobody holds priority — and the rest (the
	// CR 724.1c check, the end of combat and the skip to the cleanup
	// step, then that step itself, which can end the turn) waits for the
	// resolution's CR 704.3 boundary, which consumes the flag: a turn
	// must never end inside a resolving callback (ADR 0059 Decision 6).
	// Plain data, carried by Clone and the snapshot.
	TurnEndPending bool

	// wallClock is the table clock and WallTimers the real-time timers
	// cards started (S7-27, wall_clock.go). The clock is live state an
	// undo keeps; the timers are carried by Clone and the snapshot (as
	// running time, so a restore rebases them on a fresh clock).
	wallClock  wallClock
	WallTimers []WallTimer

	// RestartPending is a restart of the game an effect asked for (CR
	// 727, #3856, restart.go): Karn Liberated's −14 has resolved, and
	// the resolution's CR 704.3 boundary ends this game and begins the
	// new one, which consumes it. RestartTail is the new game's half of
	// the effect, "then put those cards onto the battlefield", waiting
	// for the mulligans to end (CR 727.4). Plain data, carried by Clone,
	// RestoreFrom and the snapshot.
	RestartPending *GameRestart
	RestartTail    *GameRestart

	// Match is the table's match (ADR 0222 §3, match.go): its length,
	// its finished games, each seat's pool and the sideboarding window
	// between two games. Nil at a table of a format that plays no
	// matches, which is every Commander table. Plain data, carried by
	// Clone, RestoreFrom and the snapshot.
	Match *Match

	// passTurn is the active player's standing end_turn (#2881,
	// pass_turn.go): priority is passed for them whenever they hold it
	// until their turn ends. Carried by Clone and RestoreFrom so an undo
	// takes it back; not part of a restore point.
	passTurn *passTurnOrder

	// harvestDepth counts the trigger-harvest passes in progress
	// (triggerHarvester.OnEvent). While it is non-zero the battlefield
	// is being walked, so nothing reached from a harvest may move a
	// permanent: a state-based-action sweep run from inside the walk
	// removed a whole departed player's cards under it (#2608). Not
	// part of a snapshot: a clone is only ever taken between passes.
	harvestDepth int
	// teamStepEcho is the step event being emitted once per active
	// player under shared team turns (team_step_events.go, CR 805.4d).
	// Nil outside that synchronous emission, so never part of a
	// snapshot or a clone.
	teamStepEcho *teamStepEcho
	// leavingTogether is the players leaving the game in the departure
	// under way (leave_game.go, staysInGameLocked): they are passed over
	// when one of them hands on a designation, though some of them have
	// not been marked Eliminated yet. Nil outside that synchronous
	// departure, so never part of a snapshot or a clone.
	leavingTogether []uuid.UUID
	// arriving is the permanents of the entry whose AsEntersOthers
	// clauses are running (as_enters_others.go, #3862): on the
	// battlefield, but not there yet for "all other creatures". Nil
	// outside that synchronous call, so never part of a snapshot.
	arriving []uuid.UUID
	// zoneLayersStamped is true while some object off the battlefield
	// may carry a zone layer stamp (Card.zoneLayered, zone_layers.go), so
	// the pass that finds no static over such objects knows to clear
	// them once and is otherwise free. Rebuilt state: a clone copies it,
	// a restore in place sets it (one clearing walk at worst), and a
	// game restored from a file has no stamps.
	zoneLayersStamped bool
	// mixedEntry is the arriving permanent excluded from the simultaneous
	// exit's look-back harvest. Zero outside that synchronous announcement.
	mixedEntry uuid.UUID

	// Seats is the ordered list of players. Index matches Turn.ActiveSeat.
	Seats []*Player

	// Teams is each team's shared totals as of the last sync (ADR 0248
	// §3, team.go), nil at a table without teams. Plain data.
	Teams []TeamTotals
	// InfluenceSeats is the seats in the game as this turn began, at an
	// Emperor table (CR 801.2c, ADR 0250 §3): ranges of influence and
	// "seated immediately next to" are counted around them. Zero at any
	// other table. Plain data.
	InfluenceSeats SeatSet

	// Shared zones. Owner is uuid.Nil.
	//
	// Battlefield holds every permanent the game currently treats as
	// existing. That is NOT quite "every permanent on the
	// battlefield": a phased-out permanent is still on the
	// battlefield by CR 702.26d and is held in PhasedOut below, out of
	// this slice, so that CR 702.26b's "treated as though it does not
	// exist" is true of every walk over it without any walk having to
	// ask. See ADR 0084.
	Battlefield *Zone
	Stack       *Zone
	Exile       *Zone

	// PhasedOut holds the permanents that are phased out (CR 702.26).
	//
	// NOT A ZONE IN THE CR 400 SENSE, despite the type: phasing is not
	// a zone change (CR 702.26d) and these permanents are still on the
	// battlefield as far as the rules are concerned. The Zone type is
	// reused so that cloneZone, snapshotZone / restoreZone and
	// viewOfZone work on it unchanged; findCardZoneLocked deliberately
	// does not look here, and nothing routes a card in or out of it
	// but phaseOutLocked / phaseInLocked in phasing.go.
	//
	// Three readers, and each names the rule it is implementing: the
	// untap step's CR 502.1 turn-based action, the CR 800.4a sweep in
	// leave_game.go, and the wire's `phased_out` zone. Added in S46
	// (#1199, ADR 0084).
	PhasedOut *Zone

	// Turn cursor, meaningful only when State == StateActive.
	Turn Turn

	// MulligansOpen is true between Start and the moment all seated
	// players have called KeepHand. While open, the client is
	// expected to surface a keep / mulligan dialog and gate the
	// "real" game UI behind the player's commitment. Added in S08.
	MulligansOpen bool

	// OpeningRoll is the open opening-roll window (ADR 0121 §1): the
	// rounds of d20s rolled so far and, once one leader is left, the
	// chooser. Non-nil from StartWithOpeningRoll until the chooser
	// chooses who takes the first turn; the hands are dealt then. While
	// it is set only the opening roll's own actions, a concession and
	// the table settings are accepted (actions.Dispatch), and nothing
	// done mints an undo entry. Carried by Clone, RestoreFrom and the
	// snapshot.
	OpeningRoll *OpeningRoll

	// PendingDealSeat is the starting seat of a deal that waits for a
	// hidden agenda's name (CR 702.106a, #6102, ADR 0227): the
	// conspiracies are in the command zone and at least one agenda
	// prompt is unanswered, so no hand has been dealt. Nil at every
	// other time. dealIfAgendasChosenLocked deals once the last name is
	// chosen. Carried by Clone, RestoreFrom and the snapshot.
	PendingDealSeat *int

	// Planechase is the Planechase option's planar controller and die
	// count (CR 901, ADR 0216), nil when the table is not playing
	// Planechase. Every Planechase code path is behind a nil check, so
	// a table without the option runs none of it. Carried by Clone,
	// RestoreFrom and the snapshot.
	Planechase *PlanechaseState

	// PlanarDeck is the communal planar deck (CR 901.15), face down in
	// the command zone (CR 901.4), bottom first and top last; and
	// PlanarFaceUp is the face-up plane cards, in the order they were
	// turned up. Both are of kind ZoneCommand and both are OUTSIDE the
	// card index: no ZoneRef reaches them, so nothing but the
	// Planechase code moves a planar card (ADR 0216 §3, ADR 0207's
	// containers). Nil when the table is not playing Planechase. Read
	// through planarDeckForLocked and planarFaceUpLocked. Every card in
	// both is owned and controlled by the planar controller (CR
	// 901.15b, setPlanarControllerLocked). Carried by Clone,
	// RestoreFrom and the snapshot (inside its `planechase` object).
	PlanarDeck   *Zone
	PlanarFaceUp *Zone

	// Monarch is the player ID currently designated as the monarch
	// (CR 725). uuid.Nil means "no monarch currently". Handed out by
	// the set_monarch action or by a card effect; from #375 onward the
	// engine then enforces the designation's two inherent triggered
	// abilities — the monarch's end-step draw and the transfer to
	// whoever deals combat damage to them — in monarch.go. Added in
	// S10.
	Monarch uuid.UUID

	// HeadChef is the player who is the head chef (S82 seam S9-06, Ms.
	// Bumbleflower, No Longer Kind: "It's like the monarch but you create
	// a Food token rather than draw a card."). uuid.Nil means nobody is.
	// The designation's inherent triggers and its leave-the-game rule
	// mirror the monarch's (head_chef.go).
	HeadChef uuid.UUID

	// Initiative is the player ID who has the initiative (CR 726).
	// uuid.Nil means nobody has taken it yet. Added in S10 as a
	// sandbox marker; since ADR 0203 (#4096) the engine runs the
	// designation's three inherent triggered abilities — the upkeep
	// venture, the combat-damage steal and the venture on taking it —
	// and CR 726.4's hand-on, in initiative.go. Given to a player only
	// by takeInitiativeLocked.
	Initiative uuid.UUID

	// DayNight is the game's day/night designation (CR 731) and the one
	// number its turn-based check reads (ADR 0132, daynight.go). The
	// zero value is the start of every game: neither day nor night.
	// Carried by Clone, RestoreFrom and the snapshot.
	DayNight DayNightState

	// Settings is the table's configuration: the undo budget and
	// scope, starting life, the commander damage threshold, bot pace
	// and the spawn switch (ADR 0075 §2.2, settings.go). NewGame sets
	// DefaultTableSettings; UpdateSettings changes it, in the lobby or
	// mid-game. Carried by Clone and the snapshot, and deliberately
	// NOT rolled back by RestoreFrom — an undo must not be able to
	// undo the setting that limits undos. Replaced the S11 UndoLimit
	// field in S35 (#1032).
	Settings TableSettings

	// StartingSeat is the seat index that took the first turn. Set in
	// Start() to the active seat at game start. Used by the StepDraw
	// auto-action to skip the starting player's turn-1 draw per
	// CR 103.8a — in a two-player game only, because CR 103.8c has
	// nobody skip it in any other multiplayer game.
	// Replays predating S13 default to seat 0 on decode,
	// which matches the only seat games started on before this field
	// existed. Added in S13.
	StartingSeat int

	// TurnOrderReversed is true while the game's turn order runs
	// counter-clockwise ("reverse the game's turn order", #6223). The
	// zero value is the default order (CR 103.1). Read it through
	// SeatInTurnOrderForEffect; see turn_direction.go.
	TurnOrderReversed bool

	// NeighboursOutWinSource is Team-Up!'s "for the rest of the game,
	// each player wins the game if the players to their left and right
	// are eliminated" (S8-16, multi_winner.go): the encountered card's
	// ID, uuid.Nil while the rule is not in force. Plain data.
	NeighboursOutWinSource uuid.UUID

	// StackMeta is the per-stack-item metadata map (S13.1). Keyed by
	// the item's ID — for spells this equals the underlying Card's
	// InstanceID (the card itself lives in Game.Stack); for abilities
	// it's a synthetic UUID minted at activation/announce time. The
	// dual storage (Game.Stack for the spell card slice, StackMeta
	// for everything else) keeps existing zone plumbing untouched
	// while giving cast/resolve code a place to attach announce-time
	// choices (targets, modes, X, distribution, hold-priority,
	// split-second).
	StackMeta map[uuid.UUID]*StackItem

	// PendingTriggers is the APNAP queue of triggered abilities
	// waiting to hit the stack (CR 603.3b). Drained on the next
	// priority-grant boundary in active-player-non-active-player
	// order. Per-controller chosen ordering of multiple triggers
	// from the same player is captured at announce time. Added in
	// S13.1.
	PendingTriggers []*StackItem

	// DelayedTriggers is the queue of CR 603.7 delayed triggered
	// abilities — "at the beginning of the next end step, return
	// that card to the battlefield". Each entry sits dormant until
	// the turn cursor ENTERS the step it names, at which point
	// runStepEntryHooksLocked drains it onto PendingTriggers like
	// any other trigger, so it uses the stack and can be responded
	// to. Unlike TriggeredAbility these are not declared on a
	// catalog Spec and need no source permanent in play: the card
	// that created one is usually already in a graveyard. See
	// delayed.go. Added in S22.
	DelayedTriggers []*DelayedTrigger

	// ExtraTurns is the CR 500.7 extra-turn queue (ADR 0059 Decision 5,
	// extra_turns.go). A STACK: the LAST element is the turn taken
	// next, which is CR 500.7's "most recently created first". Popped
	// by the rotation seam, beginNextTurnLocked.
	ExtraTurns []ExtraTurn

	// NextExtraRef mints ExtraTurn.Ref. Per game and never reused, so a
	// delayed trigger bound to "that turn" can never match a later one.
	NextExtraRef int

	// TurnPlan is the steps still to come in this turn, in order (ADR
	// 0059 Decision 3, turn_plan.go): the template after the current
	// step, plus every phase and step an effect has added. Empty at
	// cleanup. advanceCursorLocked pops its head.
	TurnPlan []PlannedStep

	// NextPhaseID mints PlannedStep.PhaseID for added phases. Per
	// turn: the template's five phases are 1..5, so the first added
	// phase is 6.
	NextPhaseID int

	// PhaseEffects are rules effects waiting for one combat phase of
	// this turn (#5277, ADR 0188 Decision 13, phase_effects.go): built
	// when the card resolved, registered as that combat begins. Bumi,
	// Unleashed's "only land creatures can attack during that combat
	// phase". Copy on write.
	PhaseEffects []PhaseEffect

	// planAt is the cursor position TurnPlan was built or last popped
	// for. A cursor that moved some other way (a test setting
	// Turn.Step, a snapshot from before the plan) no longer matches,
	// and the plan is rebuilt from the template before it is read.
	// Derived: restore sets it from the restored cursor.
	planAt TurnStep

	// SplitSecondActive mirrors "any item on the stack has
	// SplitSecond set" (CR 702.61). While true, cast_spell and
	// activate_ability return ErrSplitSecondActive. Mana abilities
	// and special actions stay legal. Recomputed every time the
	// stack changes (cast, counter, resolve). Added in S13.1.
	SplitSecondActive bool

	// LoyaltyActivatedThisTurn flags planeswalkers whose loyalty
	// abilities have already been activated this turn (CR 606.3).
	// Keyed by the planeswalker's instance ID. Cleared on
	// Turn.advance to a new turn (i.e. when ActiveSeat changes).
	// Added in S13.1.
	LoyaltyActivatedThisTurn map[uuid.UUID]bool

	// LoyaltyActivatedTwiceThisTurn flags the permanents in
	// LoyaltyActivatedThisTurn whose SECOND loyalty activation this turn
	// has been made — only a permanent whose own static lets it activate
	// them twice (Urza, Planeswalker; loyalty_limit.go) ever gets one.
	// Keyed, cleared and forgotten exactly as LoyaltyActivatedThisTurn
	// is. ADR 0145.
	LoyaltyActivatedTwiceThisTurn map[uuid.UUID]bool

	// LoyaltyExtraActivationsThisTurn counts, per PLAYER, the one-turn
	// grants "for each planeswalker you control, you may activate one
	// of its loyalty abilities once this turn as though none of its
	// loyalty abilities have been activated this turn" (The Chain Veil,
	// #4191). Each is one more activation for every planeswalker that
	// player controls, now or later this turn. Flushed at the turn
	// boundary, like ExtraLandDropsThisTurn.
	// ADR 0145 amendment 2026-10-21; loyalty_limit.go.
	LoyaltyExtraActivationsThisTurn map[uuid.UUID]int

	// LoyaltyExtraActivationsUsedThisTurn counts, per permanent and then
	// per player, the grants in LoyaltyExtraActivationsThisTurn that
	// permanent has spent this turn: an activation made once CR 606.3's
	// ordinary limit was used up. Keyed, cleared and forgotten exactly
	// as LoyaltyActivatedThisTurn is.
	LoyaltyExtraActivationsUsedThisTurn map[uuid.UUID]map[uuid.UUID]int

	// LoyaltyTwiceThisTurn is the set of PLAYERS who "may activate the
	// loyalty abilities of planeswalkers you control twice this turn
	// rather than only once" (Urza Assembles the Titans' chapter III,
	// #5665): Oath of Teferi's static as a one-turn effect, so the
	// limit is two, not one more per resolution. Flushed at the turn
	// boundary with the rest. ADR 0145 amendment 2026-11-12;
	// loyalty_limit.go.
	LoyaltyTwiceThisTurn map[uuid.UUID]bool

	// TapForeignLandsThisTurn is the set of PLAYERS who "may tap lands
	// you don't control for mana" until end of turn (Piracy, #6204): the
	// player may activate the {T} mana abilities of another player's
	// lands, and that mana may be spent only to cast spells. Flushed at
	// the turn boundary with the rest. ADR 0106 §1 amendment 2026-11-25;
	// tap_foreign_lands.go.
	TapForeignLandsThisTurn map[uuid.UUID]bool

	// LoyaltyPermanentTwiceThisTurn is the set of PERMANENTS whose
	// controller "may activate loyalty abilities of [it] twice this turn
	// rather than only once" (Kaito, Dancing Shadow, #5479): the same
	// permission as LoyaltyTwiceThisTurn, but one permanent's rather
	// than a player's planeswalkers. Keyed by instance ID, flushed at the
	// turn boundary and forgotten when the object leaves the battlefield.
	LoyaltyPermanentTwiceThisTurn map[uuid.UUID]bool

	// LoyaltyPermanentExtraThisTurn and LoyaltyPermanentExtraUsedThisTurn
	// are "you may activate [this permanent]'s loyalty ability two more
	// times this turn" (Comet, Stellar Pup, #6100): per permanent, the
	// extra activations granted this turn beyond CR 606.3's limit, and how
	// many of them it has spent. Keyed by instance ID, flushed at the turn
	// boundary and forgotten when the object leaves the battlefield.
	// loyalty_limit_more.go.
	LoyaltyPermanentExtraThisTurn     map[uuid.UUID]int
	LoyaltyPermanentExtraUsedThisTurn map[uuid.UUID]int

	// SpellsCastThisTurn tallies, per player, the spells that player
	// has cast this turn (CR 700.7-style "first spell each turn"
	// bookkeeping; also the storm count once storm ships). Bumped
	// in CastSpell before EventCast is emitted, so a "whenever a
	// player casts their first noncreature spell each turn" trigger
	// reads Noncreature == 1 for the spell that just fired the
	// event. Cleared on Turn.advance to a new turn. Keyed by player
	// ID. Added in S19 sub-PR 6.
	SpellsCastThisTurn map[uuid.UUID]CastTally

	// ForetoldThisTurn tallies, per player, how many cards that
	// player has foretold this turn (CR 702.143a's special action,
	// not a cast) — SpellsCastThisTurn's shape, one zone over.
	// Bumped in foretellLocked once the card has actually landed in
	// exile, so a special action refused before payment never counts.
	// Read by SpecialActionManaCostForEffect's cost modifiers —
	// Ranar the Ever-Watchful's "The first card you foretell each
	// turn costs {0} to foretell" (#1319) is FirstForetellEachTurn()
	// asking whether this count is still zero. Cleared on
	// Turn.advance to a new turn, alongside SpellsCastThisTurn.
	ForetoldThisTurn map[uuid.UUID]int

	// DilemmasFacedThisTurn counts, per player, the dilemmas that player
	// has faced this turn (#4973, Star Trek: "for each dilemma you've
	// faced this turn", "if you faced a dilemma this turn"). Bumped by
	// emitFacedDilemmaLocked, the one place EventFacedDilemma is made,
	// so the count and the trigger never disagree. Cleared as a turn
	// begins, alongside ForetoldThisTurn.
	DilemmasFacedThisTurn map[uuid.UUID]int

	// PilesOrGuessesThisTurn lists, once each, the spells and abilities
	// (their stack items) that caused one or more players to guess or to
	// group cards or permanents into a pile this turn (#6175, CR 700.3;
	// The Celestial Toymaker). Written by NotePileOrGuessForEffect, which
	// every pile and guess effect calls; cleared as a turn begins.
	PilesOrGuessesThisTurn []uuid.UUID

	// LandsPlayedThisTurn counts, per player, the lands that player
	// has played this turn via CastSpell's land branch. Cleared on
	// Turn.advance to a new turn. Keyed by player ID. Added in S31
	// sub-PR 1.
	//
	// #500: this is now the ENFORCED side of CR 305.2, not just
	// bookkeeping for the legal-move enumerator. CastSpell refuses a
	// land play once the count reaches the player's allowance —
	// EffectiveLandDropsLocked, see land_drops.go.
	LandsPlayedThisTurn map[uuid.UUID]int

	// ExtraLandDropsThisTurn holds one-turn grants of additional land
	// plays ("you may play an additional land this turn"), per player.
	// Added to the player's base allowance and to any static grant
	// from a controlled permanent; see land_drops.go. Written by
	// GrantAdditionalLandPlayForEffect and cleared on Turn.advance to
	// a new turn with the rest of the per-turn state. Added in #500.
	ExtraLandDropsThisTurn map[uuid.UUID]int

	// DrawnThisTurn records, per player, the card instance IDs that
	// player has DRAWN this turn, in draw order. Appended by
	// actuallyDrawCardLocked — the one place a card crosses from
	// library to hand as a draw — and cleared on Turn.advance to a
	// new turn, alongside the other per-turn tallies above.
	//
	// It is a list of IDs rather than a count because the cards
	// themselves are the thing that gets read: Sylvan Library's "choose
	// two cards in your hand drawn this turn" is a prompt whose
	// candidate set IS this slice, intersected with the hand. A tally
	// could not name a card.
	//
	// Entries are NOT removed when a card leaves hand. A card drawn and
	// then discarded was still drawn this turn, and every reader
	// intersects with the zone it cares about anyway, so pruning here
	// would cost a hook on every zone move to buy nothing.
	DrawnThisTurn map[uuid.UUID][]uuid.UUID
	// DrawnThisStep counts completed draws in the current step (first-draw exceptions).
	DrawnThisStep map[uuid.UUID]int

	// TurnTally counts what has happened this turn — life gained and
	// lost, cards drawn, creatures died, tokens, sacrifices, landfall,
	// attacks, combat damage to players, and per-ability resolution /
	// trigger counts — bumped by turnTallyListener as the events fire
	// and reset on Turn.advance to a new turn. See turn_tally.go
	// (#586).
	TurnTally TurnTally

	// Activations counts what has been ACTIVATED — CR 602.2b's
	// announcement — per (object, printed ability), in two scopes at
	// once: `Ever`, which is never reset and is what exhaust reads,
	// and `Turn`, which is emptied on the turn advance beside
	// TurnTally. Written at the one place a non-mana activation is
	// paid for (ActivateCatalogAbility). See activation_tally.go
	// (#1181).
	Activations ActivationTally

	// OnlyOnceTriggered records the triggered abilities that print
	// "This ability triggers only once" (TriggeredAbility.OnlyOnce) and
	// have triggered, keyed by ObjectTallyKey(source, epoch, Key). Never
	// reset: the limit is for the life of the object, and a new object
	// after a zone change (CR 400.7) reads a key nothing has written.
	// Nil until the first such trigger. See trigger_only_once.go (#5245).
	OnlyOnceTriggered map[string]int

	// AbilityCountsEver is a count an ability keeps for the rest of the
	// game, keyed by AbilityCountKey(card, key): the CARD's instance and
	// the ability's key, with no epoch, so it survives the card leaving
	// and returning (The Keeper of Dark Pacts' "double the amount ... for
	// the rest of the game from this ability (This is true even if this
	// leaves the battlefield and returns.)", S8-32). Never reset. Nil
	// until the first count. See ability_counts_ever.go.
	AbilityCountsEver map[string]int

	// LoopNotice is the CR 732 loop breaker's flag: set when the
	// same triggered ability has resolved LoopThreshold times this
	// turn with no player decision in between, nil otherwise. While
	// it is set, AUTOMATIC passing is suspended — the client's
	// autopass toggle and the bot runner both hold — so the humans
	// get priority back with the loop's trigger still on the stack.
	// Cleared by the next cast, activation, answered prompt or
	// combat declaration. See loop_breaker.go and ADR 0055 (#628).
	LoopNotice *LoopNotice

	// LoopThreshold overrides DefaultLoopThreshold for this game.
	// Zero (the production value) means "use the default". It is a
	// field rather than a package global so a test can trip the
	// breaker in three resolutions without every other test in the
	// tree sharing the setting; set it before Start.
	LoopThreshold int

	// LoopRecording is a loop being demonstrated, ready, or proposed
	// (CR 732.2, ADR 0193); nil when there is none. Plain data, carried
	// by Clone, RestoreFrom and the snapshot. See loop_recording.go.
	LoopRecording *LoopRecording

	// LoopCycle is a loop the server noticed by itself (ADR 0253,
	// #10139): mandatory or optional, and what is being done about it.
	// Nil when there is none. Plain data, carried by Clone, RestoreFrom
	// and the snapshot. See loop_cycle.go.
	LoopCycle *LoopCycle

	// noLoopCycle turns the cycle detector off for one game: a test of
	// ADR 0055's breaker alone sets it, as LoopThreshold lets a test
	// trip the breaker early. Never set in production.
	noLoopCycle bool

	// loopReplaying is true while ws.Room replays an accepted loop
	// proposal, under one hold of the room lock. The CR 732 breaker
	// sits out while it is set (loopSuspectedLocked). Never true
	// between commits, so neither Clone nor RestoreFrom touches it:
	// a replay that rolls back to an iteration's clone keeps it set.
	loopReplaying bool

	// DiscardPending is the cleanup-step pause map (S13.4): keys
	// are player IDs that need to discard, values are the count
	// each player must discard. Set at cleanup-step entry by
	// populateDiscardPendingLocked, for the active player only
	// (CR 514.1), when their hand is over their maximum hand size;
	// cleared per-player by the discard_selection action. The
	// cleanup auto-advance is blocked while this map is non-empty so
	// the cursor pauses for player input. Added in S13.4.
	//
	// It IS cleanup-only (#651). Until then DiscardChoiceForEffect
	// (Mind Rot, looting) wrote here too, and the two obligations do
	// not have the same shape: nothing outside cleanup waits on this
	// map, and populateDiscardPendingLocked RESETS it on cleanup
	// entry, which erased any effect discard still owed. An effect's
	// discard is part of the resolving effect (CR 608.2c) and is now
	// a PendingChoice; this map is the CR 514.1 turn-based action and
	// nothing else.
	DiscardPending map[uuid.UUID]int

	// Promises is the directed per-pair "I owe you" promise-token count
	// keyed by `from→to` pairs. Politics scaffold — players use it as
	// a visual reminder of informal deals ("I owe Alice 2 favours").
	// Set semantics via SetPromise; cleared to zero by setting count=0
	// (the entry stays in the map for rendering simplicity, server
	// trims trailing zeros at view-time). Added in S10.
	Promises map[PromiseKey]int

	// Vote is the currently open council's-dilemma / vote-on-an-issue,
	// or nil when no vote is active. The wire view exposes it as a
	// small object so every player sees the same prompt and tally.
	// Added in S10.
	Vote *Vote

	// PlayerControls is the live player-controlling effects (CR 723,
	// ADR 0166): who makes whose decisions, and for how long. See
	// player_control.go.
	PlayerControls []PlayerControl

	// DeclarationControls is the live "you choose which creatures
	// attack / block" effects (#4154, Master Warcraft), and
	// AttackHandoff the state of this combat's attack declaration under
	// one. See declaration_control.go.
	DeclarationControls []DeclarationControl
	AttackHandoff       *AttackHandoff

	// PendingChoices is the S14 generic "someone needs to pick"
	// queue. Populated by effect cards that defer a decision
	// (Thoughtseize → caster picks from target's revealed hand).
	// Distinct from DiscardPending (S13.4 cleanup-only). Drained
	// by resolve_choice actions. See pending_choice.go.
	PendingChoices []*PendingChoice

	// Events is the append-only per-game event log. Every rules-
	// visible mutation calls EmitEvent, producing one or more
	// entries here in-order. Consumers are S14+ card-effect
	// primitives (sub-PR 3 onwards) and S19's triggered-ability
	// harvester. Clone deep-copies this slice; RestoreFrom replaces
	// it. See events.go for the tagged-struct shape. Added in S14
	// sub-PR 1.
	Events []Event

	// eventSeq is the monotonic counter stamped into Event.Seq on
	// each EmitEvent. Starts at 0; first emitted event has Seq == 1.
	// Survives Clone / RestoreFrom so reconstructed games continue
	// the sequence rather than restarting at 1.
	eventSeq uint64

	// eventLogGen names the history Events holds (#1401): bumped by
	// RestoreFrom, which replaces the log with a shorter one that the
	// next emit regrows under the same Seq values, and by
	// deferResolveLogLineLocked, which edits one event in place
	// (#3613). Never copied — it
	// belongs to this *Game, not to the history — so it only moves
	// forward. See projection_cache.go.
	eventLogGen uint64

	// logProjection is the public log's fold state between views
	// (#1401). Opaque to this package; see projection_cache.go. Not
	// cloned, not restored, not snapshotted: a fresh *Game starts with
	// an empty slot and the first view refolds from event 0.
	logProjection ProjectionCache

	// cardIndex is the instance-ID → zone-and-position hint table
	// every card lookup goes through (#1479, ADR 0094). A HINT: every
	// answer is checked against the live zone before it is returned,
	// so nothing invalidates it — not a move, not RestoreFrom. Not
	// cloned, not snapshotted: a new *Game builds its own on its first
	// lookup. See card_index.go.
	cardIndex cardLocationIndex

	// eventBatch is the monotonic counter stamped into Event.Batch on
	// each EmitEvent: the identity of the run of events the engine is
	// emitting as ONE occurrence (CR 603.2c). It advances at exactly
	// one boundary — beginEventBatchLocked, called when a stack item
	// begins to resolve and when the turn cursor enters a new step.
	// See event_batch.go (#829).
	//
	// oncePerBatchFired records, per TallyKey(source, ability key),
	// the batch a OncePerBatch ability last fired for. That is the
	// whole of the "whenever one or more …" guard: an ability whose
	// key is already recorded against the live batch declines, and
	// anything else fires.
	//
	// The ability key carries a SECOND dimension when the printed
	// clause quantifies over something (#784, CR 603.2c) — "deal
	// combat damage to A PLAYER" is once per player, not once per
	// step — appended by TriggeredAbility.BatchKey. No extra state:
	// the same map, a longer key. See event_batch.go.
	//
	// Both survive Clone / RestoreFrom together, for the reason
	// TurnTally does: an undo that rewound the counter but kept the
	// marks (or the reverse) would either double-fire a trigger or
	// swallow one.
	eventBatch        uint64
	oncePerBatchFired map[string]uint64

	// batchLifeLost and stagedBatchTriggers are life_batch.go (#2183):
	// the life each player lost in the live event batch, and the
	// AtBatchEnd triggers waiting for that batch to settle.
	batchLifeLost       batchLifeLossTotals
	stagedBatchTriggers []stagedBatchTrigger

	// preventionFollowUps are the next-damage shields' CR 615.5
	// additional effects owed for an instance of damage that has not yet
	// settled — one per shield and instance of damage, with the running
	// total (ADR 0107 §6, ADR 0108 PR 0; prevent_next_from_source.go),
	// and CR 615.13's "damage was prevented" announcements owed the same
	// way (#2047, damage_prevented.go). Empty between actions.
	preventionFollowUps []PreventionFollowUp

	// followUpParks is the rest of each damage instruction parked behind
	// a prompt its instance's follow-up asked (#2040,
	// prevention_then_pause.go), oldest first. Data (keyed tails, written
	// as GameSnapshot.FollowUpParks; #4253, #4361 S8). Copy on write.
	followUpParks []followUpPark

	// damageInstanceSeq is the last DamageInstance handed out (ADR 0108
	// PR 0, damage_instance.go). Monotone within a running game and
	// cloned with it. Not serialised: restore sets it to the largest
	// instance a restored record names (Mod.SpentInstance,
	// PreventionFollowUp.Instance), as scopedEffectSeq is set.
	//
	// openDamageInstance is the instance of the DamageInstanceForEffect
	// scope that is running, zero outside one: set and cleared inside one
	// mutation, so it is zero between actions. combatDamageInstance is
	// the instance of the combat damage step that opened event batch
	// combatDamageInstanceBatch (CR 510.2). Neither is captured: see
	// damage_instance.go for what a restore in the middle of a step
	// means.
	damageInstanceSeq         uint64
	openDamageInstance        DamageInstance
	combatDamageInstance      DamageInstance
	combatDamageInstanceBatch uint64

	// damageInstanceLives is every seat's life total as each of the
	// newest damage instances began (ADR 0108 §10, damage_as_though.go):
	// Phyrexian Unlife's "as long as you have 0 or less life" is read
	// against it, once per instance. Cloned with the game and written to
	// the snapshot (#4389), since a paused event carries its instance
	// through a restore. Copy on write.
	damageInstanceLives []damageInstanceLife

	// shieldDivisions are the CR 615.7 divisions protected players have
	// made of charged shields among one damage instance's events (ADR
	// 0108 §7 decision 6, divide_shield.go), spent as those events land
	// and dropped as the instance ends. Plain data, copy on write.
	//
	// damageStage is the open group of one instance's events being
	// collected for such a division: set and cleared inside one
	// mutation, so it is nil between actions.
	shieldDivisions []ShieldDivision
	damageStage     *damageStage

	// redirectOrders is the CR 616 order chosen for redirections per
	// damage instance (redirect_order.go, #2066). Copy on write.
	redirectOrders []redirectOrder

	// announcedBlocks and blockedAttackers are what this combat's
	// block declaration has produced (#830, #715). announcedBlocks
	// maps blocker -> the attacker its EventBlock named;
	// blockedAttackers is the set of attackers that are BLOCKED.
	//
	// blockedAttackers is the CR 509.1h state: "a creature remains
	// blocked even if all the creatures blocking it are removed from
	// combat". It is written in three places —
	// commitBlockDeclarationLocked, the block declaration's lock-in,
	// stampEntryBlockerLocked, a creature put onto the battlefield
	// blocking (put_blocking.go), and BecomeBlockedForEffect, an effect
	// that says an attacker becomes blocked (become_blocked.go, #5839)
	// — and read by both combat damage
	// steps, which never ask the live battlefield whether an attacker
	// is blocked (#715: they used to, so an attacker whose chump
	// blocker died hit the player). The same set is the CR 506.4
	// announcement guard, because an attacker becomes blocked exactly
	// once: an EventBecomesBlocked is emitted only when an attacker is
	// added here (and, for a put-onto-the-battlefield blocker, only if
	// the attacker was unblocked at that time, CR 509.3c).
	//
	// The maps exist because the declaration is announced at LOCK-IN
	// and the sandbox lets the defender keep clicking afterwards: the
	// commit emits events only for what has changed since, so a
	// second blocker added to an already-blocked attacker announces
	// its own block and no second "becomes blocked", and a blocker
	// re-pointed after the lock-in does not re-announce the attacker
	// it left. Both are cleared by clearCombatLocked, which is also
	// what clears BlockingTarget — they are one combat's bookkeeping.
	// removeFromCombatLocked drops one permanent's rows when an
	// effect takes it out of combat (CR 506.4).
	//
	// Carried by Clone / RestoreFrom together for the reason
	// eventBatch and oncePerBatchFired are: an undo that rewound the
	// declaration but kept the announcements would swallow the
	// re-done trigger, and the reverse would double-fire it — and an
	// undo that dropped the blocked state would hand a blocked
	// attacker's damage to the defending player.
	announcedBlocks  map[uuid.UUID][]uuid.UUID
	blockedAttackers map[uuid.UUID]bool

	// announcedAttacks is the same bookkeeping for the ATTACK
	// declaration (#859, attackers.go): the creatures that have had
	// their one EventAttack this combat. Presence, not a pairing,
	// because CR 508.1 declares a creature as an attacker once — a
	// re-point is a correction to a declaration that is already
	// announced, never a second attack. It doubles as the marker for
	// a permanent PUT onto the battlefield attacking (CR 506.3c),
	// which is never announced at all.
	//
	// Cleared by clearCombatLocked, and carried by Clone /
	// RestoreFrom and the persisted snapshot, for the reasons the two
	// block maps above are.
	announcedAttacks map[uuid.UUID]bool

	// attackDefenders is each attacker's DEFENDING PLAYER as it was
	// when its attack was last pointed (#1364, ADR 0045 Decision 35):
	// written by setAttackTargetLocked at the declaration, at an entry
	// "attacking" (CR 506.3c) and at a reselect (CR 508.7), and never
	// rewritten when the planeswalker or battle it attacks leaves.
	//
	// It exists for CR 506.4c's "it may be blocked": once the attacked
	// permanent is gone the live resolution (defendingPlayerForAttack-
	// Locked) has nobody to name, and CR 802.2a says the defending
	// player is still the one it was attacking before the permanent
	// was removed from combat. Read ONLY by the block path through
	// defendingPlayerForAttackerLocked — damage still goes nowhere
	// (CR 510.1b).
	//
	// Cleared with the rest of combat, dropped per object with
	// announcedAttacks, and carried by Clone / RestoreFrom and the
	// persisted snapshot for the same reasons.
	attackDefenders map[uuid.UUID]uuid.UUID

	// attackBands is each banded attacker's BAND (CR 702.22c, ADR 0224,
	// banding.go): attacker instance ID -> the band's key, the instance
	// ID of the band's first member in the declaration. Two attackers
	// are in the same band when their keys are equal. Written once, by
	// the declaration that announces the band (CR 508.1e); a band lasts
	// for the rest of combat (CR 702.22e) and loses a member that leaves
	// combat (CR 702.22f), which every reader enforces by asking only
	// about members still attacking (bandMatesLocked), and which
	// removeFromCombatLocked makes explicit.
	//
	// Cleared with the rest of combat, and carried by Clone /
	// RestoreFrom and the persisted snapshot (GameSnapshot.AttackBands).
	attackBands map[uuid.UUID]uuid.UUID

	// blocksDeclared is the set of DEFENDING PLAYERS whose CR 509.1
	// block declaration is complete this combat (#1279, ADR 0045
	// Decision 38, block_completion.go). Written only by
	// completeBlockDeclarationLocked — at the step's entry for a
	// defender with no legal block, when the defender passes priority
	// or sends finish_blocks, and for everyone still pending as the
	// cursor leaves the step — and it is what tells "this defender has
	// not declared yet" from "this defender declared no blocks", which
	// an empty blockedAttackers cannot.
	//
	// Cleared with the rest of combat, and carried by Clone /
	// RestoreFrom and the persisted snapshot for the reason
	// announcedBlocks is: an undo across the declaration that kept the
	// bit would make an attacker read unblocked to ninjutsu before the
	// defender had chosen, and one that dropped it would reopen a
	// declaration whose triggers have already fired.
	blocksDeclared map[uuid.UUID]bool

	// blocksHeld is the players whose declaration is complete but not
	// announced, because a teammate is still declaring under shared team
	// turns (CR 805.10d, #9085). They move to blocksDeclared when it is
	// announced. Cleared and carried as blocksDeclared is; empty at any
	// other table.
	blocksHeld map[uuid.UUID]bool

	// blockDeclarationClosed is whether this combat's CR 509.1
	// declaration AS A WHOLE is over (#2021, ADR 0045 Decision 74):
	// set the moment every player defending at that moment has
	// completed theirs. blocksDeclared is per seat, so on its own it
	// cannot tell "has not declared yet" from "was not a defending
	// player when the declaration was made" — and a player who becomes
	// one afterwards (an attack reselected onto them, CR 508.7a; a
	// creature put onto the battlefield attacking them, CR 508.4) never
	// declares: the turn-based action happened once, as the step began
	// (CR 509.1, 509.1h). With this set every defending player reads
	// as declared.
	//
	// Cleared with the rest of combat, and carried by Clone /
	// RestoreFrom and the persisted snapshot for blocksDeclared's
	// reason.
	blockDeclarationClosed bool

	// attacksDeclared is the ATTACK side's completion point for CR
	// 508.1d (#1571, attack_requirements.go): true once the active
	// player's declaration this combat has passed its requirement
	// checkpoint — their pass in declare_attackers, or AdvanceStep
	// leaving the step. After it nothing re-judges the declaration, so
	// a creature that arrives, or is goaded, once the declaration is
	// over is never asked to attack late.
	//
	// Cleared with the rest of combat, and carried by Clone /
	// RestoreFrom and the persisted snapshot for blocksDeclared's
	// reason: an undo across the pass that kept it would let the
	// re-made declaration skip its requirements, and one that dropped
	// it would re-judge a declaration whose triggers have already fired.
	attacksDeclared bool

	// combatHadAttackers is whether any creature has been declared as an
	// attacker, or put onto the battlefield attacking, in THIS combat
	// phase (CR 508.8, #2899). It is the one fact the declare blockers
	// and combat damage steps are skipped on: stepExistsLocked answers
	// false for them while it is unset and nothing is attacking.
	//
	// A flag rather than a live scan because the rule is about the
	// declaration: an attacker that dies or is removed from combat in
	// the declare attackers step's own priority window was still
	// declared, so the steps still happen. Set by
	// noteAttackAnnouncedLocked (the one door both a declaration and an
	// entry "attacking" go through), cleared with the rest of combat.
	// Carried by Clone / RestoreFrom and the persisted snapshot for
	// attacksDeclared's reason: an undo across the declaration that
	// dropped it would walk a real combat past its blockers.
	combatHadAttackers bool

	// firstStrikeStepParticipants is THIS combat's CR 510.4 / 702.7c
	// participation record: the attacking and blocking creatures that
	// had first strike or double strike as the FIRST combat damage
	// step began (#716). It is recorded once, at that step's entry,
	// and both damage steps read it instead of re-reading keywords:
	//
	//   - the first-strike step deals damage for exactly this set;
	//   - the regular step deals damage for every combatant NOT in
	//     it, plus the ones that have double strike right now.
	//
	// Re-reading the keywords in the second step is the bug #716
	// reports. Between the two steps there is a real priority window
	// (#717), so a lord granting first strike can die to first-strike
	// damage, or be Murdered in the window: the creature it pumped
	// has already dealt its damage and must not deal it again, and
	// one that GAINS first strike in the window is owed its ordinary
	// damage in the second step rather than a first-strike hit it
	// missed.
	//
	// Empty means the first-strike step did not happen, so every
	// combatant deals damage in the single combat damage step — which
	// is also what the zero value gives a combat that never had one.
	// Cleared by clearCombatLocked alongside the declarations it
	// describes, and carried by Clone / RestoreFrom and the persisted
	// snapshot for the reason announcedBlocks is: the window between
	// the steps is a priority window, so an undo or a restore can land
	// inside it, and a record that was dropped there would let a
	// first-striker hit twice.
	firstStrikeStepParticipants map[uuid.UUID]bool

	// lastStrikeStepParticipants is THIS combat's last-strike record
	// (S8-17, last_strike.go): the attacking and blocking creatures that
	// had last strike or triple strike as the first combat damage step
	// began. Non-empty is what makes StepLastStrikeDamage exist. Cleared
	// with the rest of combat; carried by Clone / RestoreFrom and the
	// persisted snapshot, like firstStrikeStepParticipants.
	lastStrikeStepParticipants map[uuid.UUID]bool

	// hadToAttack is THIS combat's CR 508.1d record (#6098,
	// had_to_attack.go): the active player's creatures that carried an
	// attack requirement as the attack declaration passed its
	// checkpoint. Firkraag, Cunning Instigator's "if that creature had
	// to attack this combat" reads it. Cleared with the rest of combat
	// and carried by Clone / RestoreFrom and the persisted snapshot.
	hadToAttack map[uuid.UUID]bool

	// heldCombatDamage is a combat damage step's damage waiting on its
	// damage-assignment prompts (#3665, CR 510.2): nothing of the step
	// is dealt until the last one is answered. Nil otherwise. Carried
	// by Clone / RestoreFrom; the persisted snapshot drops it and
	// counts it in ContinuationCensus.ChoiceResumeFrames, so a table
	// holding one is not a restore point. See combat_damage_hold.go.
	heldCombatDamage *heldCombatDamage

	// Listeners is the per-game event subscriber list. Populated by
	// RegisterListener; walked by notifyListenersLocked under the
	// write lock. S14 ships the registry infrastructure with zero
	// production listeners; S16 added layerVersionBump; S19 sub-PR 1
	// adds triggerHarvester (the auto-fire dispatcher). Shallow-
	// copied on Clone / RestoreFrom (listeners are process-lifetime
	// singletons). Added in S14 sub-PR 1.
	Listeners []Listener

	// lastKnownBattlefield holds CR 603.10 last-known-information
	// snapshots for cards leaving the battlefield. Populated by
	// snapshotLKILocked just before each battlefield-exit MoveCard;
	// read + cleared by the S19 trigger harvester when EventLTB
	// fires. Empty in steady state — entries live for the duration
	// of one mutation that emits LTB. See triggers.go. Added in S19
	// sub-PR 1.
	lastKnownBattlefield map[uuid.UUID]Characteristic

	// lastKnownTriggerIdentity retains the small part of a leaving card that
	// CR 400.7 cleanup removes before the move-form event is harvested. It is
	// paired with lastKnownBattlefield and cleared at the same boundary.
	lastKnownTriggerIdentity map[uuid.UUID]triggerIdentityLKI

	// lastKnownCounters is lastKnownBattlefield's sibling for a card's
	// COUNTERS (#1218): Characteristic deliberately excludes Counters
	// ("belongs to other engine subsystems"; see characteristic.go),
	// and MoveCard's battlefield-exit cleanup zeroes Card.Counters
	// (zone.go) before an LTB trigger — or a bystander watching the
	// event, The Ozolith's "if it had counters on it" — ever sees it.
	// Populated by snapshotLKILocked from the live counters just
	// before that zeroing; read by LastKnownCountersForEffect; kept
	// on the GAME rather than the card for the same reason the other
	// two are — the departing Card value is about to be overwritten
	// out from under whatever holds a copy of it. Cleared at the same
	// two boundaries lastKnownBattlefield is.
	lastKnownCounters map[uuid.UUID]map[string]int

	// lastKnownStack is CR 608.2h last-known information for spells
	// that left the stack WITHOUT resolving this turn — countered,
	// returned, moved by hand — keyed by the spell's instance ID and
	// holding the card and its stack item as they last stood. Read
	// only by CopyLastKnownSpellForEffect, the copy entry point for
	// effects that name a spell without targeting it (storm). Cleared
	// at the turn boundary. See stack_lki.go (#1255).
	lastKnownStack map[uuid.UUID]lastKnownSpell

	// lastKnownAbilities is CR 608.2h last-known information for the
	// activated and triggered abilities a copy may name after they have
	// left the stack (S82 gap11 k016, roll_cause.go): an ability that was
	// countered ("copy that ability", #9429), one that made a player roll,
	// and a visit ability. Held as each item's on-disk
	// mirror, so it is data and a restore rebuilds it from its catalog
	// row. Keyed by stack item ID; cleared at the turn boundary with
	// lastKnownStack.
	lastKnownAbilities map[uuid.UUID]stackItemSnapshot

	// lastKnownPermanents is CR 608.2h last-known information for
	// permanents that left the battlefield this turn, one entry per
	// departed OBJECT (instance ID + ObjectEpoch). Unlike
	// lastKnownBattlefield it outlives the exit's trigger harvest, so
	// an ability that resolves later can read the power a creature had
	// as it left. Written by battlefieldExitLocked, read by
	// PermanentForEffect, cleared at the turn boundary. See
	// permanent_lki.go (#1379).
	lastKnownPermanents map[uuid.UUID][]PermanentInfo

	// simultaneousExit holds copies of the permanents currently
	// leaving the battlefield as ONE event — a board wipe, or one
	// state-based-action sweep. Non-empty only for the duration of
	// that sweep; the trigger harvester reads it so a watcher that
	// died earlier in the same wipe still sees its neighbours die
	// (CR 700.4 / 603.10). See simultaneous.go. Transient by
	// construction, so Clone / RestoreFrom do not carry it: no
	// snapshot is ever taken mid-sweep. Added in S23.
	simultaneousExit []Card

	// payingAttackCost is set while a cost to attack is paid, when a
	// staged attacker that leaves never attacked (#9439). False between
	// actions, like simultaneousExit.
	payingAttackCost bool

	// phasingOut holds the battlefield characteristics of the
	// permanents phaseOutLocked is announcing as having phased out
	// (#6201), for the look-back harvest of their own "whenever this
	// phases out" (CR 603.10b, harvestPhasedOutSelfLocked). Written and
	// cleared inside that one call, so it is always empty between
	// mutations, and Clone / RestoreFrom do not carry it.
	phasingOut map[uuid.UUID]Characteristic

	// stateTriggerHold counts the open sections that the per-event
	// CR 603.8 state-trigger check skips — combat damage being dealt
	// and a state-based-action sweep, which the rules see as one event
	// and the engine emits in pieces (ADR 0107 §1, state_triggers.go).
	// stateTriggerChecking is the check's re-entrancy guard. Both are
	// zero between actions, so neither is snapshotted or cloned.
	stateTriggerHold     int
	stateTriggerChecking bool

	// lifelinkHold counts the open sections of simultaneous damage, and
	// lifelinkOwed is the lifelink life their sources owe so far, paid
	// as one gain per source when the outermost closes
	// (lifelink_credit.go). Both are empty between actions, so neither is
	// snapshotted or cloned.
	lifelinkHold int
	lifelinkOwed []lifelinkCredit

	// landingEntryCounters is the permanent whose "enters with"
	// counters applyEntryCountersLocked is putting on right now. Those
	// counters land after the move and before EventETB, so the turn
	// tally does not yet say the permanent entered this turn; read
	// ahead's chapter rule (CR 702.155a, read_ahead.go) reads this
	// instead while they land. Defer-cleared, so it is uuid.Nil between
	// actions and is neither snapshotted nor cloned.
	landingEntryCounters uuid.UUID

	// counterPlacerScope is the stack of players an action that is not
	// a resolution has named as the one putting any counters it places:
	// the activator of a mana ability, the player taking a special
	// action (#3942, counter_placer.go). Pushed and popped around one
	// call, so it is empty between actions and is neither snapshotted
	// nor cloned.
	counterPlacerScope []uuid.UUID

	// entryView is the entering card as the CR 614.12 dry run sees it
	// while an entry window that carries an overwrite gathers its
	// replacements (ADR 0210, entry_overwrite.go). Set and cleared
	// around the one call, so it is nil between actions and is neither
	// snapshotted nor cloned.
	entryView *entryOverwriteView

	// enteringTokens holds the tokens whose CR 614 battlefield-entry
	// window is open and which are therefore in NO zone yet: minted,
	// not pushed. A card entering the battlefield sits in the zone it
	// is leaving while its entry replacements are consulted; a token
	// has no such zone (CR 111.1 — it is created on the battlefield),
	// and an entry replacement still has to be able to read it.
	// Urabrask the Hidden asks whether the entering permanent is a
	// creature an opponent controls, and it asks through
	// LookupCardForEffect, which is why that function looks here when
	// no zone holds the card.
	//
	// Non-empty only for the duration of one token's entry — normally
	// a few statements, and across a prompt when that entry pauses on
	// a CR 616 ordering question. Clone copies it so an undo across
	// such a prompt still has the token; the persisted snapshot does
	// not carry it, exactly as it does not carry the once-per-event
	// map the same paused window is holding. See token_create.go.
	enteringTokens []Card

	// outsideEntering is the one card of the container outside the game
	// (Player.Sideboard) the card index may see: the land being PLAYED
	// from there, for the span of its CR 614 entry (#3955, ADR 0198's
	// 2026-10-16 amendment). A card outside the game is in no zone the
	// index reaches (CR 400.11c), and the entry replacements ("enters
	// tapped", a shockland's payment, Kismet) and the entry itself read
	// the entering land through it. uuid.Nil between plays. Clone copies
	// it so an undo across a paused entry still finds the land; the
	// persisted snapshot does not carry it, for enteringTokens' reason.
	outsideEntering uuid.UUID

	// attractionEntering is the one card of an Attraction deck
	// (Player.AttractionDeck) the card index may see: the Attraction
	// being opened, for the span of its entry (CR 701.51b, ADR 0207 §4).
	// The deck is in no zone the index reaches, and the entry batch
	// reads the card through it, as outsideEntering's land is read.
	// uuid.Nil between opens. Clone copies it so an undo across a paused
	// entry still finds the card; the snapshot does not carry it.
	// Assembling a Contraption (contraptions.go) uses the same window for
	// the top card of a Contraption deck (supplementaryDeckZoneLocked).
	attractionEntering uuid.UUID

	// resolving is the stack item whose resolution is in flight, plus
	// the card it was (CR 608.2n last-known information), held for
	// exactly one event batch — see resolving_item.go (#920).
	//
	// resolveTopOfStackLocked removes an item from StackMeta BEFORE it
	// runs, which is right: the item is no longer on the stack and
	// nothing may target it. But CR 707.10 lets a resolving spell
	// create a copy of ITSELF (Chain of Vapor, Chain of Smog), and
	// CopySpellForEffect finds its source through StackMeta, so with
	// the entry already gone the copy leg found nothing. This slot is
	// where it looks instead.
	//
	// Its lifetime is the OCCURRENCE, not the function call: the copy
	// decision is a prompt, so it is answered after the resolution
	// has returned and the spell has already reached the graveyard.
	// beginEventBatchLocked clears it, which makes the terminal
	// boundary exactly the next resolution or the next step — the
	// same boundary #829 already draws, and one no open prompt can be
	// crossed by, because a resolution-time prompt blocks the table.
	//
	// Clone carries it so an undo across that prompt still has the
	// source, and since #4270 so does the persisted snapshot
	// (GameSnapshot.Resolving, plain data). It used to drop it on the
	// premise that a prompt paused inside a resolution always holds a
	// resume frame, so no snapshot was ever a restore point while the
	// slot was set. Keyed prompts (ADR 0127: a pay-unless, a confirm)
	// carry no frame, and a table waiting on one is a restore point
	// whose answer can read the slot; Wandering Archaic's "copy that
	// spell?" reads the spell that had already resolved. A restored slot
	// is cleared by the same beginEventBatchLocked as a live one, because
	// eventBatch restores with it.
	resolving *resolvingItem

	// resolutionOpen says a stack item has begun to resolve and the
	// CR 704.3 boundary after it has not run yet (#1289). Set with the
	// resolving slot, cleared by runStateChecksLocked once no prompt the
	// resolution queued is still open. While it is set, a prompt queued is stamped
	// PendingChoice.midResolution, and an open stamped prompt holds the
	// state-based actions and the trigger drain. See
	// resolution_pause.go.
	//
	// resolutionDepth counts the resolution functions currently on the
	// Go stack. Inside one, the item has not finished resolving
	// whatever it has queued, so the boundary is held there too.
	//
	// Clone and the persisted snapshot carry resolutionOpen; the depth
	// is zero between actions by construction.
	resolutionOpen  bool
	resolutionDepth int

	// carriedCause is the cause a keyed pay-unless's branch runs under
	// (#4279), set for the length of that one call and nil otherwise.
	// Never carried across a Clone or a snapshot: it lives inside one
	// locked call.
	carriedCause *carriedCause

	// putByEntering counts the PutByEnteringPlayerForEffect scopes open
	// on the Go stack (#1997): while above zero, an entry is put by the
	// player it enters under. Zero between actions by construction, like
	// resolutionDepth; an entry that pauses inside the scope carries the
	// answer on its own event.
	putByEntering int

	// pausedModeWalk is the rest of a modal item's chosen bullets,
	// parked behind a prompt an earlier bullet queued (#2789, CR
	// 608.2c). Non-nil only while a resolution is open and paused.
	// Clone and the persisted snapshot carry it. See mode_walk.go.
	pausedModeWalk *modeWalk

	// frozenEntries are the paused entries whose entry choice has been
	// answered with a discard or a sacrifice that is still settling (#4361
	// S17, owner decision D4, entry_card_choice.go): each frame's event
	// and the effect that asked, by event ID, until the action's keyed
	// tail resumes the entry. Copy on write, and a frame is never written
	// after it is frozen. Clone and the persisted snapshot carry them.
	frozenEntries []*replacementResumeFrame

	// movesAwaitingTokens are the replaced moves whose declared token
	// creation is still settling (#4522, move_tokens.go): each is a
	// carrier event holding what is left of the move, its route and the
	// instructions not yet run, by event ID, until the creation's keyed
	// tail takes it back. Copy on write, and a carrier is never written
	// after it is parked. Clone and the persisted snapshot carry them.
	movesAwaitingTokens []*ReplacementEvent

	// pausedStepWalk is the rest of the resolving item's effect steps,
	// parked behind a prompt an earlier step queued (#4012, CR 608.2c).
	// Non-nil only while a resolution is open and paused. Clone and the
	// persisted snapshot carry it. See step_walk.go. Since #4162 it is
	// the top of a chain (stepWalk.outer): a continuation's parked
	// steps above the steps they belong to.
	pausedStepWalk *stepWalk

	// stepRecords is what an earlier step of the resolution handed a
	// later one (#4163, step_record.go): IDs and numbers, keyed by the
	// item and a name the card chose. Plain data, dropped as the
	// resolution closes. Clone and the persisted snapshot carry it.
	stepRecords []stepRecordEntry

	// stepSites says which step sequences other than an item's own
	// Effect may park right now (#4019, step_walk.go): the resolving
	// spell's OnResolve while its catalog hook runs, and the modal
	// bullet the walk is running. Plain data, set and cleared inside
	// one resolution function, so it is zero between actions and
	// neither Clone nor the snapshot carries it.
	stepSites stepSites

	// pausedResolutionTail is the end of a resolution parked behind one
	// of its own prompts (#3613, CR 608.2n): a spell's exit from the
	// stack and the log's "resolved" line. Non-nil only while a
	// resolution is open and paused. Clone and the persisted snapshot
	// carry it. See resolution_tail.go.
	pausedResolutionTail *resolutionTail

	// promptKeys is the transient bookkeeping behind the keys of the
	// prompts a resolution or an answered prompt's branch queues (ADR
	// 0127 §2, auto_answer.go). Reset where each begins, so neither
	// Clone nor the snapshot carries it.
	promptKeys promptKeyState

	// The game's randomness: a secret key plus per-stream draw
	// counters for the current turn (ADR 0054 Decision 2). Every
	// random draw goes through randForLocked in rng.go, which derives
	// a fresh generator from these three; nothing holds a *rand.Rand.
	//
	// rngKey is minted at Start (from crypto/rand, or read from the
	// caller's seeded source) and never changes. The zero key means
	// "not minted yet"; the first draw mints one. It is PERSISTED in
	// the engine snapshot and must never reach a GameView: anyone
	// holding it could predict every future draw.
	//
	// rngCounters counts the draws each stream has taken this turn,
	// and rngTurn is the turn index they belong to
	// (rngTurnIndexLocked). Clone and
	// RestoreFrom carry all three, so undo REWINDS randomness: the
	// same action after an undo gets the same draw (ADR 0054
	// Decision 4).
	//
	// Not concurrency-safe on their own; every read and write goes
	// through a path already holding g.mu in write mode.
	rngKey      [32]byte
	rngCounters map[string]uint64
	rngTurn     int

	// sourceOrdinals makes an object's random-effect stream stable across
	// independently seeded runs. Deck cards use class 0 (seat/index); objects
	// created while playing use class 1 and the monotonically increasing
	// sourceOrdinalNext. See ADR 0054 addendum.
	sourceOrdinals    map[uuid.UUID]uint64
	sourceOrdinalNext uint64

	// tableRollNext counts the table rolls this game has made (ADR
	// 0121 §5, table_roll.go). It is the counter of the `table` stream,
	// which lives outside rngCounters and the turn index, so a table
	// roll moves no card's draw. Per game and never reset. Clone copies
	// it but RestoreFrom does NOT put it back, the way Settings are
	// carried forward: a table roll after an undo is a fresh roll, not
	// a replay of one the table already watched. Persisted.
	tableRollNext uint64

	// simulating marks a throwaway copy that plays a spell's resolution
	// out to read what it would do (land_destruction.go, #6225). It is
	// never set on a live game, never cloned and never persisted; the
	// copy reports no effect error to the server's log or metrics.
	simulating bool
	// tableRolls is the ring of the last tableRollRingMax EventTableRoll
	// events, as last emitted (their current Seq). RestoreFrom does not
	// restore it; it re-emits every one the restored log no longer
	// holds, so an undo of somebody's earlier action does not erase a
	// roll the whole table watched. Not persisted: after a restore
	// there is no undo stack to cross.
	tableRolls []Event
	// openingHands is the practice table's scripted opening hand per
	// seat, by card name (scripted_hand.go, ADR 0076 §2.2 as amended
	// 2026-10-11). Read once, by the deal. Not persisted: only a
	// practice table sets it, and a practice table writes no restore
	// point.
	openingHands map[uuid.UUID][]string

	// layerVersion is the S16 continuous-effect-engine invalidation
	// counter. Bumped by listeners on every event that could change
	// which static abilities are active or what they apply to —
	// battlefield zone changes, control changes, counter changes,
	// step advance. Sub-PR 1 ships the field; sub-PR 2 wires the
	// listener bumps; sub-PR 3 wires actual recompute work.
	// lastResolvedVersion mirrors the most recent version the
	// recompute pass has caught up to; the snapshot path no-ops when
	// they're equal. Both atomic so the staleness CHECK can run
	// under the read lock without racing a listener bump — the
	// recompute itself takes the write lock (see ReadSnapshot).
	// Read via .Load(), bumped via .Add(1) / .Store(). Added in
	// S16 sub-PR 1.
	layerVersion        atomic.Uint64
	lastResolvedVersion atomic.Uint64

	// libraryTopWatch is each library's top card as the last layer pass
	// saw it, recorded only while a static declaring DependsOnLibraryTop
	// is on the battlefield (library_top_watch.go). A cache, never
	// persisted: a restore runs a fresh pass, which re-arms it.
	libraryTopWatch []libraryTopMark

	// calendarHourWatch is the hour (1..12, twelve-hour system) the last layer pass read, recorded
	// only while a static declaring DependsOnCalendarHour is on the battlefield
	// (calendar_hour_watch.go); 0 is no watch. A cache, never persisted.
	calendarHourWatch int

	// recomputeCount instruments the layer engine for the fast-path
	// regression test (exit criterion #10): two consecutive snapshot
	// reads with no events between invoke RecomputeLayersLocked
	// exactly once. Test-only; production callers ignore. Atomic
	// for the same reason as the version counters.
	recomputeCount atomic.Uint64

	// BuiltinReplacements is the S17 replacement-effect registry
	// populated at NewGame. Today: just the commander-zone
	// replacement (refactored from S13.1's inline
	// applyCommanderZoneReplacementLocked). Future built-ins
	// register by appending here before Start. Catalog replacements
	// flow through CatalogReplacements (see effect_hooks.go) and
	// are NOT listed here. See replacements.go +
	// builtin_replacements.go. Added in S17 sub-PR 2.
	BuiltinReplacements []ReplacementEffect

	// ScopedEffects is the CONTINUOUS-EFFECT slot for effects whose
	// lifetime is a duration rather than a battlefield source: Giant
	// Growth's +3/+3, Overrun's mass pump and trample grant, a crewed
	// Vehicle, Act of Treason's theft, Agent of Treachery's (CR 611.2).
	// Each is DATA (ADR 0041 phase 3, #1497): an affected set, a list
	// of operations from a closed vocabulary and a duration, so the
	// snapshot carries it and a game holding one is still a restore
	// point. Adapted into the layer pass by activeStaticAbilitiesLocked
	// and swept by the one duration sweep. See scoped_effects.go and
	// duration.go. Tier 3a retired the closure-bearing ScopedStatics
	// registry it used to sit beside (S32's TurnScopedStatics); tier 3b
	// retired its two turn-scoped twins the same way — replacement
	// effects (TurnScopedReplacements, scoped_replacements.go) and block
	// rules (TurnScopedBlockRules, scoped_block_rules.go) are both
	// ScopedEffect records here now, read by their own non-layer
	// reader.
	ScopedEffects []ScopedEffect

	// scopedEffectMemo is the layer-pass adapter's output for
	// ScopedEffects, reused while the records it was built from are
	// the records still here (#1558). Derived, never persisted, never
	// cloned: see scopedEffectAdapterMemo.
	scopedEffectMemo scopedEffectAdapterMemo

	// scopedEffectSeq is the last ScopedEffect.Seq handed out (tier 3b,
	// ADR 0041 P8): a record a non-layer reader has to name — a
	// replacement effect's ID — takes the next one at registration.
	// Monotone within a running game and cloned with it. Not
	// serialised: restore sets it to the largest Seq the restored
	// records carry, which is all uniqueness needs, because nothing
	// that outlives a restore (no prompt does) holds an older one.
	scopedEffectSeq int64

	// entryOrdinalSeq is the last Card.EntryOrdinal handed out (ADR
	// 0109 §8), and entryOrdinalShared the one a simultaneous entry in
	// progress is handing to every card it puts onto the battlefield
	// (zero when none is). Monotone within a running game and cloned
	// with it. Not serialised: restore sets the counter to the largest
	// ordinal any restored card carries, as it does scopedEffectSeq,
	// and no restore point is ever taken in the middle of an entry, so
	// the shared one is always zero there. See entry_ordinal.go.
	entryOrdinalSeq    int64
	entryOrdinalShared int64

	// testReplacements is the test-only replacement injection slot
	// populated by RegisterReplacementForTest. Unexported so
	// production code has no path to it. Walked after built-ins +
	// catalog in gatherActiveReplacementsLocked. Added in S17
	// sub-PR 2.
	testReplacements []ReplacementEffect

	// replacementsAppliedThisEvent maps ReplacementEvent.ID → set
	// of ReplacementEffectIDs that have already fired for that
	// event (CR 614.5 / 616.1 once-per-event tracking). Scope is
	// per-pipeline-call: pipeline functions defer-clear the entry
	// for ev.ID at their outermost frame so CR 616 prompt pauses
	// don't lose the entry mid-event. See replacements.go.
	// Added in S17 sub-PR 2.
	//
	// So between actions it holds an entry only for an event paused
	// on a prompt, and that entry is part of the prompt's state:
	// Clone deep-copies it and RestoreFrom puts it back, or an undo
	// into the open prompt would replay the answer without the marks
	// and fire an already-applied effect twice (#808).
	replacementsAppliedThisEvent map[ReplacementEventID]map[ReplacementEffectID]bool

	// nextReplacementEventID mints the per-event keys stored in
	// replacementsAppliedThisEvent. Atomic so pipeline functions
	// can mint without promoting the lock (in practice they
	// already hold g.mu, but atomic is defensive). Added in S17
	// sub-PR 2.
	nextReplacementEventID atomic.Uint64

	// replacementObjectSerials is the serial each object that has
	// contributed a catalog or graveyard replacement is named by in a
	// ReplacementEffectID, keyed by instance and CR 400.7 epoch (#3482,
	// replacement_serials.go). An ID outlives a pause, so it may not
	// name a position in a zone that shifts while the prompt is open.
	// nextReplacementObjectSerial is the next one handed out; serials
	// are never reused. replacementSerialsCompactAt is the size at
	// which the next mint first drops the objects that have gone.
	// Clone and RestoreFrom copy all three with the marks above.
	replacementObjectSerials    map[ObjectRef]int
	nextReplacementObjectSerial int
	replacementSerialsCompactAt int

	// promptRuns holds the prompted runs in flight — sacrifices
	// (#1019) and discards (#1027) alike — keyed by the id each of a
	// run's prompts carries on PendingChoice.promptRun
	// (prompt_run.go). One run is one printed instruction; the entry
	// lives from the moment its prompts are queued until the last of
	// them has settled and its continuation has run.
	//
	// ONE registry for both verbs, because the keys are freshly
	// minted uuids and "which prompt is a leg of which run" is one
	// question: a second map would be a second place for a new verb's
	// clone, restore and census wiring to be forgotten.
	//
	// So between actions it holds an entry only for an instruction
	// paused on a prompt, and that entry is part of the prompt's
	// state: Clone deep-copies it and RestoreFrom puts it back, for
	// exactly the reason replacementsAppliedThisEvent above does — an
	// undo into the open prompt would otherwise replay the answer
	// against a counter that had already been decremented and pay out
	// a seat early.
	promptRuns map[uuid.UUID]*promptRun

	// parkedDraws holds the tails of draws a draw-instead body handed to a
	// prompt (draw_done.go, #4253 slice 10c): what the replaced draw still
	// owes, as plain data, by the ID the prompt carries. Cloned by undo,
	// written to a restore point as GameSnapshot.ParkedDraws.
	parkedDraws map[uuid.UUID]*parkedDraw

	// layerPassing is true while a layer pass is running (the real
	// recompute or a dry-run look-ahead), so a reader the pass reaches
	// does not start a second pass inside it (#4909, freshForEffectLocked).
	// Defer-cleared, so it is false between actions.
	layerPassing bool

	// trialLogLent is set while a throwaway trial clone writes its
	// events into this game's spare event-log capacity
	// (cloneForTrialLocked, #7282). Atomic: trials run under the read
	// lock, so two readers may ask at once, and only one may borrow.
	trialLogLent atomic.Bool

	mu gameMutex
}

// gameMutex is the game's RWMutex, recording whether its WRITE lock is
// held (#4909). A caller that holds g.mu in either mode can ask
// writeHeld: readers and the writer exclude each other, so true means
// the caller is the writer. That is what lets an effect-API reader bring
// stale layers current (a recompute is a write) without ever doing so
// under a read lock.
//
// It also counts its write-lock acquisitions (#3615). Every mutation of a
// game takes the write lock, so two reads that see the same count, with
// no write lock between them, read the same state: ReadSnapshotGen hands
// the count to a reader that keeps a projection and wants to know whether
// it is still current.
type gameMutex struct {
	sync.RWMutex
	writer atomic.Bool
	gen    atomic.Uint64
}

func (m *gameMutex) Lock() {
	m.RWMutex.Lock()
	m.gen.Add(1)
	m.writer.Store(true)
}

func (m *gameMutex) Unlock() {
	m.writer.Store(false)
	m.RWMutex.Unlock()
}

// writeHeld reports whether the write lock is held. Meaningful only to a
// caller that holds g.mu in some mode.
func (m *gameMutex) writeHeld() bool { return m.writer.Load() }

// NewGame constructs a game in the lobby state with a fresh ID and
// empty shared zones.
func NewGame() *Game {
	g := &Game{
		ID:          uuid.New(),
		CreatedAt:   time.Now().UTC(),
		State:       StateLobby,
		Battlefield: newZone(ZoneBattlefield, uuid.Nil),
		Stack:       newZone(ZoneStack, uuid.Nil),
		Exile:       newZone(ZoneExile, uuid.Nil),
		PhasedOut:   newZone(ZonePhasedOut, uuid.Nil),
		Settings:    DefaultTableSettings(),
		wallClock:   startWallClock(wallNow()),
	}
	// S16 sub-PR 2: install the layer-engine invalidation listener.
	// Bumps g.layerVersion on the events that change which static
	// abilities are active (battlefield zone moves) or what they
	// apply to (counter changes). See layer_listener.go.
	// #586: the per-turn tally. Registered FIRST so it reads a dying
	// creature's last-known characteristics before the harvester
	// drops them, and so a trigger's AppliesTo asking "already this
	// turn?" during the same event sees the count as it stood before
	// that event. See turn_tally.go.
	g.Listeners = append(g.Listeners, turnTallyListener{})
	g.Listeners = append(g.Listeners, layerVersionBump{})
	// ADR 0132, CR 702.145b: a daybound permanent that enters at night
	// enters transformed. Directly after the layer bump (which stamps
	// the entry) and ahead of the harvester, so the ETB event that
	// follows the zone move is harvested off the face that entered.
	g.Listeners = append(g.Listeners, dayNightListener{})
	// S19 sub-PR 1: install the auto-fire trigger dispatcher. Walks
	// the battlefield (and the LKI map for LTB events) on every
	// emit, queues matching catalog-declared TriggeredAbility
	// entries onto PendingTriggers. See triggers.go.
	g.Listeners = append(g.Listeners, triggerHarvester{})
	// #375: the two inherent triggered abilities of the monarch
	// (CR 725.2) have no source card for the harvester above to find
	// them on, so they ride the listener registry instead. Registered
	// AFTER the harvester so that when a card trigger and a monarch
	// trigger watch the same event, the card's lands on
	// PendingTriggers first — CR 603.3b reorders anything that
	// actually matters. See monarch.go.
	g.Listeners = append(g.Listeners, monarchTriggers{})
	// ADR 0203, CR 726.2: the initiative's three inherent triggered
	// abilities have no source either, so they ride the registry for
	// the monarch's reason and right after it. See initiative.go.
	g.Listeners = append(g.Listeners, initiativeTriggers{})
	// ADR 0216 §5: CR 901.8's planeswalking ability. A table without
	// Planechase returns at the listener's first line.
	g.Listeners = append(g.Listeners, planechaseTriggers{})
	// ADR 0138, CR 702.179d: speed's inherent once-per-turn trigger has
	// no source either, so it rides the registry for the monarch's
	// reason and right after it. See speed.go.
	g.Listeners = append(g.Listeners, speedTriggers{})
	// #2042, CR 728.1: rad counters' inherent trigger has no source
	// either, so it rides the registry for the same reason. See
	// rad_counters.go.
	g.Listeners = append(g.Listeners, radTriggers{})
	// #1729, CR 610.3: an exile "until" an event ends when the event
	// happens, and that is a rule rather than a triggered ability — so
	// it watches the event log on its own, after the monarch's CR 725.4
	// hand-on has moved the crown. See until_return.go.
	g.Listeners = append(g.Listeners, untilReturns{})
	// S17 sub-PR 2: install the CR 903.9 commander-zone built-in
	// replacement. Refactored from S13.1's inline
	// applyCommanderZoneReplacementLocked. See
	// builtin_replacements.go.
	g.BuiltinReplacements = append(g.BuiltinReplacements,
		commanderZoneReplacement,
		regenerationShieldReplacement,
		// #5631, CR 616.1: a shield with a counter rider is its own
		// effect, so its controller picks it or a plain shield.
		regenerationCounterShieldReplacement,
		// ADR 0207, CR 717.6: an Astrotorium-backed card goes to its
		// owner's junkyard instead of a hand, library or graveyard.
		astrotoriumJunkyardReplacement,
		// contraptions.go: a Contraption card goes to its owner's
		// scrapheap instead of a hand, library or graveyard.
		contraptionScrapheapReplacement,
		// #662, CR 702.16e. Order in this slice is not precedence —
		// the protection built-in declares Preemptive, which is what
		// puts it ahead of every other applicable replacement and
		// keeps a charged prevention shield unspent (ADR 0072 §4).
		protectionPreventsDamageReplacement,
		// #1200, CR 119.7 / CR 119.8 (ADR 0085, life_lock.go). Also
		// Preemptive, and for the same reasons one event kind over:
		// there is only one answer once an amount replacement has
		// been applied, and a life PAYMENT cannot pause to be asked.
		// It watches the LIFE event; the damage half of the rule is
		// in applyResolvedDamageToPlayerLocked, because damage does
		// not fire this window (CR 120.3).
		lifeTotalCantChangeReplacement,
		// #3172 (Arlinn, the Pack's Hope): a duration grant of "each
		// creature you control enters with an additional counter".
		playerEntryCountersReplacement,
		// #2000, CR 122.1c. Appended, never inserted: a CR 616 prompt
		// names a built-in by its index here.
		shieldCounterDestroyReplacement,
		shieldCounterPreventsDamageReplacement,
		// #4575, CR 122.1h. Appended, never inserted, for the same reason.
		finalityCounterReplacement,
		// ADR 0249: an Oathbreaker signature spell goes home from
		// anywhere but the stack. Appended, never inserted.
		signatureSpellZoneReplacement,
	)
	return g
}

// AddPlayer seats a new player at the table with the given name and
// starting decklist. The deck is placed into the player's library in
// the order supplied; commanders (Card.IsCommander == true) are routed
// to the command zone instead, and a companion (Card.IsCompanion) to
// Player.Companion, outside the game (ADR 0172 §3), and a sideboard
// card (Card.IsSideboard) to Player.Sideboard, also outside the game
// (ADR 0191 §3). A deck with more than one companion is
// ErrTooManyCompanions, and one with more than MaxSideboardSize
// sideboard cards is ErrSideboardTooLarge.
//
// Returns the newly-seated player. AddPlayer is only valid in the
// lobby state; calling it after Start returns ErrGameNotInLobby.
func (g *Game) AddPlayer(name string, deck []Card) (*Player, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	if len(deck) == 0 {
		return nil, ErrEmptyDeck
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State != StateLobby {
		return nil, ErrGameNotInLobby
	}
	// The format's seat cap (ADR 0222 §1): four in Commander, as it
	// always was, two at a Standard table.
	if len(g.Seats) >= g.Settings.SeatCap() {
		return nil, ErrGameFull
	}

	seat := len(g.Seats)
	p := newPlayer(name, seat)
	p.Life = g.Settings.EffectiveStartingLife()

	if countCompanions(deck) > 1 {
		return nil, ErrTooManyCompanions
	}
	if limit, capped := g.Settings.FormatSpec().SideboardCap(); capped && countSideboard(deck) > limit {
		return nil, ErrSideboardTooLarge
	}

	// Stamp every card with its owner (overwriting whatever the caller
	// set) and route commanders vs. library cards.
	for i, c := range deck {
		c.Owner = p.ID
		c.Controller = p.ID
		g.setDeckSourceOrdinalLocked(c.InstanceID, seat, i)
		seatDeckCard(p, c)
	}
	p.StartingDeckSize = p.Library.Size() + p.Command.Size()

	g.Seats = append(g.Seats, p)
	return p, nil
}

// ReplaceDeck swaps a seated player's library + command zone with
// the supplied deck. Only valid while the game is still in the lobby
// state — once Start runs, deck mutations would let a player top-
// deck arbitrary cards mid-game.
//
// Every supplied card is re-stamped with the owner's ID; callers
// shouldn't pre-populate Owner / Controller. Commanders (IsCommander)
// route to the command zone, everything else to the library in
// supplied order. Shuffle happens on Start.
//
// Returns ErrPlayerNotFound if playerID isn't seated and
// ErrGameNotInLobby if the game has already started.
func (g *Game) ReplaceDeck(playerID uuid.UUID, deck []Card) error {
	if len(deck) == 0 {
		return ErrEmptyDeck
	}
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State != StateLobby {
		return ErrGameNotInLobby
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}

	if countCompanions(deck) > 1 {
		return ErrTooManyCompanions
	}
	if limit, capped := g.Settings.FormatSpec().SideboardCap(); capped && countSideboard(deck) > limit {
		return ErrSideboardTooLarge
	}

	// Reset the zones in-place. Reusing the existing *Zone pointers
	// keeps any external references (logs, snapshots mid-serialise)
	// from dangling. The companion goes with the deck it came in
	// (ADR 0172 §3).
	p.Library.Cards = p.Library.Cards[:0]
	p.Command.Cards = p.Command.Cards[:0]
	p.Companion = nil
	p.Sideboard = nil
	p.HasSideboard = false
	p.AttractionDeck = nil
	p.Junkyard = nil
	p.ContraptionDeck = nil
	p.Scrapheap = nil
	p.CrankSprocket = 0
	p.StickerSheetPool = nil
	p.StickerSheets = nil

	for i, c := range deck {
		c.Owner = p.ID
		c.Controller = p.ID
		g.setDeckSourceOrdinalLocked(c.InstanceID, p.Seat, i)
		seatDeckCard(p, c)
	}
	p.StartingDeckSize = p.Library.Size() + p.Command.Size()
	p.DeckImported = true
	return nil
}

// Start transitions the game from lobby to active with seat 0 as the starting
// player and shuffles each player's library. It is the stable fixture/replay
// entry point retained for callers that already chose a starting seat.
// Production game creation uses StartWithFirstPlayerRoll or
// StartWithOpeningRoll instead.
//
// The RNG argument no longer IS the game's source; it seeds the
// game's secret key (ADR 0054 Decision 2). A caller-supplied source
// gives a key read from it, so a test that starts from a seeded
// *rand.Rand draws the same shuffles on every run — and, unlike
// before, that game is persistable and rewindable like any other.
//
// Pass nil to have the engine mint its key from crypto/rand. That is
// what production does. Start(nil) keeps a key that is already set
// (SetRNGKeyForTest), so a test can fix the key before starting.
//
// Returns ErrNotEnoughPlayers if fewer than MinPlayers are seated,
// and ErrGameAlreadyStarted if the game is not in lobby.
func (g *Game) Start(r *rand.Rand) error {
	if r == nil {
		return g.start(nil, startSeatZero)
	}
	key := rngKeyFrom(r)
	return g.start(&key, startSeatZero)
}

// StartWithFirstPlayerRoll is Start plus the real-table pregame procedure,
// played automatically: every seat rolls a d20, tied leaders reroll, and
// the winner chooses to take turn 1 themselves. It runs on the same
// opening-roll window StartWithOpeningRoll opens (ADR 0121 §1), so for a
// given key it finds the same winner, and deals the same hands, as a table
// that rolls by hand and whose winner goes first. The rolls use the same
// seeded, persisted RNG as card effects and are emitted to the public log.
func (g *Game) StartWithFirstPlayerRoll(r *rand.Rand) error {
	if r == nil {
		return g.start(nil, startAutomaticRoll)
	}
	key := rngKeyFrom(r)
	return g.start(&key, startAutomaticRoll)
}

// StartWithSource is Start on a caller-supplied PCG source. It used
// to exist because only a PCG's position could be persisted; with a
// keyed RNG every source is equivalent, and it is kept so callers do
// not change. The key is read from the source exactly as Start reads
// it from a *rand.Rand.
//
// Pass nil to get the same crypto-minted key Start(nil) mints.
func (g *Game) StartWithSource(src *rand.PCG) error {
	if src == nil {
		return g.start(nil, startSeatZero)
	}
	key := rngKeyFrom(src)
	return g.start(&key, startSeatZero)
}

// startMode is how a game picks its starting player.
type startMode int

const (
	// startSeatZero: seat 0 takes turn 1 and the hands are dealt at
	// once (Start, StartWithSource; the practice table).
	startSeatZero startMode = iota
	// startAutomaticRoll: the opening roll is played out at once and
	// its winner goes first (StartWithFirstPlayerRoll).
	startAutomaticRoll
	// startOpeningRoll: the opening roll opens and waits for the table
	// (StartWithOpeningRoll, ADR 0121).
	startOpeningRoll
)

// start is the shared body. key is the game's RNG key, or nil to keep a key
// already set and otherwise mint one. mode says how the starting player is
// found.
func (g *Game) start(key *[32]byte, mode startMode) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State != StateLobby {
		return ErrGameAlreadyStarted
	}
	if len(g.Seats) < MinPlayers {
		return ErrNotEnoughPlayers
	}
	// ADR 0252 §1: a Star table is five seats, and no other variant.
	if err := g.checkStarStartLocked(); err != nil {
		return err
	}
	// ADR 0250 §1: an Emperor table is two teams of three, and seats
	// the table its own way, so it is asked first.
	if err := g.checkEmperorStartLocked(); err != nil {
		return err
	}
	// ADR 0248 §1: a Two-Headed Giant table is two teams of two.
	if err := g.checkTwoHeadedGiantStartLocked(); err != nil {
		return err
	}
	// ADR 0216 §§1–2: a Planechase table checks its communal planar
	// deck before anything moves, so a refused Start leaves the table
	// as it was.
	var planar []Card
	if g.Settings.Planechase {
		var err error
		if planar, err = planarTemplates(g.playersInGameLocked()); err != nil {
			return err
		}
	}
	// ADR 0232 §2: and a Vanguard table checks it has vanguards to deal.
	var vanguards []Card
	if g.Settings.Vanguard {
		var err error
		if vanguards, err = vanguardTemplates(); err != nil {
			return err
		}
	}
	// S7-21: and a Ranks table its ranks.
	var ranks []Card
	if g.Settings.Ranks {
		var err error
		if ranks, err = rankTemplates(); err != nil {
			return err
		}
	}
	// ADR 0231 §3: and an Archenemy table its schemes, and the seat.
	var schemes []Card
	if g.Settings.Archenemy != 0 {
		var err error
		if schemes, err = schemeTemplates(); err != nil {
			return err
		}
		if v := g.Settings.Archenemy; v > 0 && (v > len(g.Seats) || g.Seats[v-1] == nil) {
			return ErrArchenemySeat
		}
	}

	switch {
	case key != nil:
		g.rngKey = *key
		g.rngCounters = nil
	case g.rngKey == ([32]byte{}):
		g.rngKey = mintRNGKey()
		g.rngCounters = nil
	}
	// No "<= 0 means default" rewrite here any more (ADR 0075 §2.2):
	// NewGame sets the defaults, and a limit of 0 set in the lobby is
	// a table that wants no undos.
	if g.Settings.Planechase {
		g.installPlanarDeckLocked(planar)
	}
	if g.Settings.Vanguard {
		g.dealVanguardsLocked(vanguards, nil)
	}
	if g.Settings.Ranks {
		g.dealRanksLocked(ranks, nil)
	}
	if g.Settings.Archenemy != 0 {
		if err := g.setUpArchenemyLocked(schemes); err != nil {
			return err
		}
	}
	// ADR 0248 §2: the teams sit as the seats do.
	g.assignTeamsLocked()
	// ADR 0222 §3: a format that plays matches has one from here, read
	// from the decks as they were registered.
	g.openMatchLocked()
	g.beginPregameLocked()
	// Step entry hooks (auto-untap, auto-draw, etc.) intentionally do
	// NOT fire at Start — the cursor sits idle on Untap until the
	// mulligan window closes (KeepHand triggers them when MulligansOpen
	// flips false). This keeps the lobby/keep-hand UX from auto-drawing
	// before players have committed to their opening hand.
	// S7-21: "You choose the starting player" (Captain): the rank's owner
	// is the chooser, and nobody rolls.
	if g.openRankChooserLocked(mode == startAutomaticRoll) {
		return nil
	}
	// CR 904.6: the archenemy takes the first turn, so an Archenemy
	// table rolls for nothing (dealAndBeginLocked seats the archenemy).
	if mode == startSeatZero || g.Settings.Archenemy != 0 {
		g.dealAndBeginLocked(0)
		return nil
	}
	// ADR 0121 §1: the roll comes before the shuffle and the deal
	// (CR 103.1, 103.3, 903.7).
	g.openOpeningRollLocked()
	if mode == startAutomaticRoll {
		g.rollOpeningAutomaticallyLocked()
	}
	return nil
}

// beginPregameLocked is the part of the pregame procedure that comes
// before the starting player is known: each player's starting life
// total (CR 103.4) and undo budget, the command zone made public (CR
// 400.2), the game made active and the mulligan window opened. Start
// runs it, and so does a restart (CR 727.1, restart.go), so a new game
// begins the same way however it began. A seat that has left the game
// (only possible on a restart) is not touched.
//
// Caller must hold g.mu (write).
func (g *Game) beginPregameLocked() {
	// S13.5: collect every seated player's ID so command-zone
	// initialisation can mark all knowers in one pass.
	allSeatedIDs := make([]uuid.UUID, 0, len(g.Seats))
	for _, p := range g.Seats {
		if p != nil {
			allSeatedIDs = append(allSeatedIDs, p.ID)
		}
	}
	// S10-03: Command From the Shadows keeps each commander its owner's
	// secret until its first cast (secret_commanders.go).
	secret := g.secretCommandersLocked()
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		p.UndosRemaining = g.Settings.UndoLimit
		// CR 103.4b / 902.4 (ADR 0232): plus a vanguard's life modifier,
		// on top of the archenemy's 60 (CR 904.13b, ADR 0231, owner answer
		// Q4(c)) for the archenemy.
		base := g.Settings.EffectiveStartingLife()
		if p.Archenemy {
			base = ArchenemyStartingLife
		}
		// S10-20: a commander's "your starting life total is N" (The
		// Zonian Brawler) replaces the table's total.
		if n, _ := g.commanderRuleNumbersLocked(p); n > 0 && !p.Archenemy {
			base = n
		}
		// S7-21: a rank that sets the starting life ("You start at 50
		// life") replaces the base, and a vanguard's modifier still
		// applies on top of it.
		// S8-14: a commander's "your starting life total is increased by
		// N" (Theopholos) adds to it too, and the result is the player's
		// own starting life total for the rest of the game.
		p.Life = vanguardStartingLife(p, rankStartingLife(p, base)) + g.commanderPregameLifeLocked(p)
		p.StartingLife = p.Life
		// ADR 0249: an Oathbreaker table's signature spells.
		g.stampSignatureSpellsLocked(p)
		if !secret {
			p.recordSeatedCommanders()
		}
		// S10-02: a new game asks its start-of-game choices afresh.
		p.TypeEquivalences = nil
		p.DeclinedTokenTreatments = nil
		// Command-zone cards are public — every seated player sees
		// them per CR 400.2 — but for a secret commander, its owner's.
		for i := range p.Command.Cards {
			c := &p.Command.Cards[i]
			c.AddKnowersAll(g.commandZoneKnowersLocked(p, c, allSeatedIDs, secret))
		}
	}
	// CR 103.4a, 810.4 (ADR 0248 §3): a team's shared life replaces
	// each member's own starting life.
	g.setUpTeamLifeLocked()
	g.State = StateActive
	g.MulligansOpen = true
}

// OpeningHandSize is the number of cards each player draws when the
// game starts. The mulligan flow can take a player back to the same
// count for redraws (simplified — no London bottom-N penalty yet).
const OpeningHandSize = 7

// DefaultUndoLimit is the default per-player undo budget refreshed
// each turn (TableSettings.UndoLimit). One is intentionally tight —
// undo is for "I clicked the wrong card", not for re-litigating
// turns. The table can change it through UpdateSettings. Added in S11.
const DefaultUndoLimit = 1

// End transitions the game to the ended state. Idempotent: calling
// End on an already-ended game is a no-op.
//
// An admin closing a table, not a result: Outcome stays nil, and the
// wire has no winner for it (ADR 0057 Decision 5). Every rules-driven
// end goes through endGameLocked instead.
func (g *Game) End() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateEnded {
		// CR 702.143f, CR 708.9, #658. The same sweep endGameLocked
		// runs, on the other door out of an active game — an admin
		// ending the table, and every caller that ends it outright.
		g.revealFaceDownAtGameEndLocked()
		// CR 702.106e (ADR 0227): and every face-down conspiracy.
		g.revealHiddenAgendasLocked(uuid.Nil, "hidden agenda revealed as the game ends")
	}
	if g.State == StateBetweenGames {
		// ADR 0222 §3: a match closed between two games has no result.
		// The outcome on the board is its last game's, and must not
		// read as the table's.
		g.Outcome = nil
		if g.Match != nil {
			g.Match.Between = nil
		}
	}
	g.State = StateEnded
	// ADR 0121 §1: a table ended mid-roll has no roll left to finish.
	g.OpeningRoll = nil
}

// AdvanceStep is the sandbox's skip-ahead: "pass priority until this
// step ends." With an empty stack that is one step of the cursor, the
// way it always was. With something ON the stack it is the passes the
// rules require first — CR 117.4, a step or phase ends only once every
// player has passed in succession with an empty stack — so whatever
// the step owed resolves INSIDE the step instead of after the next
// one's turn-based actions (#914). After the cleanup step the cursor
// wraps to the next seat's untap step, the turn sequence increments,
// and the round increments on a rotation.
// Returns the Turn the call ends on.
//
// Side effects on step transitions:
//   - Entering first_strike_damage: the first-strike damage pass
//     runs (CR 510.4). The step exists only when a combatant has
//     first or double strike as it would begin; otherwise the cursor
//     walks through it without entering it.
//   - Entering combat_damage: ResolveCombatDamage runs (S08 —
//     auto-applies unblocked attacker damage to defending players'
//     life totals). Combat declarations (AttackingTarget /
//     BlockingTarget) are intentionally left in place.
//   - LEAVING end_combat: clearCombatLocked wipes the combat
//     declarations (CR 511.3 — creatures are removed from combat as
//     that step ENDS, #785). Everything that happens in the end of
//     combat step, "at end of combat" triggers included, still sees
//     the attackers and blockers; the client's combat arrows come
//     down when the cursor reaches postcombat_main.
//
// Returns ErrGameNotActive if the game is not in the active state,
// and a *ChoicePendingError while a blocking prompt is open (#730).
// A prompt raised by a resolution the drive itself caused is NOT an
// error: the drive stops there with the cursor where it is, so the
// table sees the prompt against the board that raised it.
func (g *Game) AdvanceStep() (Turn, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return Turn{}, ErrGameNotActive
	}
	// ADR 0188 Decision 12: between turns there is no step to advance
	// from; the which-skip question is answered first.
	if g.TurnChangePending {
		return g.Turn, ErrTurnChangePending
	}
	// #1686: the sandbox's own doc for this function calls it "pass
	// priority until this step ends" — which is exactly what a live
	// miracle grant treats as the decline (CR 702.94a, miracle.go).
	// PassPriority closes the window for whoever it moves priority
	// away from; this skip-ahead moves priority away from every seat
	// it walks past without giving this specific caller a chance to
	// name which ones, so it closes the window for every seat with the
	// SAME call PassPriority makes. A no-op for every seat holding no
	// grant, which is every seat on every advance that isn't following
	// a miracle reveal — closeMiracleWindowLocked already documents
	// that cost as free. Without this, a miracle grant survived a
	// manual advance and stayed open until the turn's cleanup swept it,
	// long after the paper decline it stands in for.
	//
	// ADR 0099 §4: the same call closes a discover's or a cascade's
	// pass-closed free cast, and for the same reason. A lapse that
	// raised a trigger or a prompt is left for the drive below, which
	// resolves what went on the stack and halts on a prompt.
	lapsed := false
	for _, seat := range g.Seats {
		if seat != nil && g.closePassWindowsLocked(seat.ID) {
			lapsed = true
		}
	}
	if lapsed {
		g.runStateChecksLocked()
	}
	// #1571 / CR 508.1d: leaving declare_attackers ends the attack
	// declaration, so it runs the same requirement checkpoint as the
	// active player's pass. The sandbox's skip-ahead is not a way to
	// wave off Zurgo or a goad: refused while a free addition would
	// still obey a requirement, with the requirement named.
	if g.Turn.Step == StepDeclareAttackers {
		// #4154: nor does it skip a declaration another player is
		// still choosing (declaration_control.go).
		if g.attackHandoffOpenLocked() {
			return g.Turn, ErrAttackDeclarationOpen
		}
		if err := g.attackCheckpointLocked(); err != nil {
			return g.Turn, err
		}
	}
	// #1597 / CR 509.1c: leaving declare_blockers completes every
	// pending declaration (completion point 4), so each one is judged
	// first. The skip-ahead does not wave off Lure or Grand Melee.
	if g.Turn.Step == StepDeclareBlockers {
		for _, seat := range g.defendingSeatsAPNAPLocked() {
			if err := g.blockCheckpointLocked(seat); err != nil {
				return g.Turn, err
			}
		}
	}
	// #830 / CR 509.2a, and #859 / CR 508.2: leaving a step completes
	// whatever turn-based action was staged in it. A combat
	// declaration still staged here — attackers or blockers — is
	// locked in BEFORE the cursor moves, so its triggers are
	// harvested inside the declaring step and off the final
	// assignment. Placed above the prompt gate on purpose: an
	// optional declaration trigger (Grazilaxx's "you may return it",
	// Legion Loyalty's myriad) queues its yes/no here, and the gate
	// then holds the cursor until it is answered rather than walking
	// the table past it. No-op whenever nothing is staged.
	//
	// #1279: and every defender still declaring blockers completes
	// here, as whatever they have staged — AdvanceStep is the cursor
	// leaving the step (completion point 4, block_completion.go).
	blocksCompleted := g.completeAllBlockDeclarationsLocked()
	if blocksCompleted || g.blockDeclarationPendingLocked() || g.attackDeclarationPendingLocked() {
		g.runStateChecksLocked()
	}
	// #730: an unanswered prompt gates the table. Checked before the
	// cursor moves, so a choice queued by THIS advance's step-entry
	// hooks (a CR 616 ordering pause, say) is not mistaken for one
	// the table walked past. See choice_gate.go.
	if c := g.blockingChoiceLocked(); c != nil {
		return g.Turn, choicePendingErrorLocked(c)
	}
	// #914 / CR 117.4: a step does not end while the stack has
	// anything on it. Drive the table's passes until it is empty —
	// each resolution followed by SBAs, the trigger drain and another
	// priority round, exactly as ordinary play does it — and only
	// then move the cursor.
	switch g.driveStepToEndLocked() {
	case driveStepEnded:
		// The last pass wrapped with an empty stack and ended the
		// step itself, and began the next one exactly as below.
		return g.Turn, nil
	case driveHalted:
		// A prompt, a loop notice or the game ending stopped the
		// drive. The cursor stays in the step that still owes
		// something; no error, because the resolutions that got this
		// far are real and the caller must see them.
		return g.Turn, nil
	}
	g.advanceCursorLocked()
	// CR 117.5 / 704.3: SBAs fire whenever a player would get
	// priority. AdvanceStep lands on a priority-granting step (Untap
	// and Cleanup auto-advance through their hooks), so this is such
	// a boundary — run the SBA + APNAP-trigger-drain loop to catch
	// 0-life losses, lethal damage, 0-loyalty planeswalkers, etc.
	// that accumulated during the prior step without a priority pass.
	g.beginStepLocked()
	return g.Turn, nil
}

// driveResult says how the CR 117.4 drive in AdvanceStep ended.
type driveResult int

const (
	// driveCursorMayMove: nothing is on the stack in the step the
	// call started in, so the cursor moves the way it always has.
	// Also the answer when the step grants no priority at all
	// (untap, cleanup) and there is therefore nothing to drive —
	// the cursor still moves, so a stray stack item cannot wedge a
	// step that no pass_priority could unstick either.
	driveCursorMayMove driveResult = iota
	// driveStepEnded: the passes emptied the stack and the wrap ended
	// the step on its own. The cursor has already moved.
	driveStepEnded
	// driveHalted: a blocking prompt, a CR 732 loop notice, or the
	// game ending stopped the drive with the step still owing
	// something. The cursor has not moved.
	driveHalted
)

// maxAdvanceStepPasses bounds the CR 117.4 drive. One resolution
// costs up to one pass per seat, so this is ~256 resolutions at a
// four-player table — far past anything a step legitimately owes, and
// past the CR 732 loop breaker's own threshold, which stops the drive
// long before this does. Hitting it halts the drive with the cursor
// where it stands; the caller clicks again.
const maxAdvanceStepPasses = 1024

// driveStepToEndLocked passes priority around the table for the
// caller until the step's stack is empty — CR 117.4's "all players
// pass in succession with the stack empty", which is what the sandbox
// skip-ahead has to mean if it is not to walk past what the step owes
// (#914).
//
// It reuses PassPriority's body rather than resolving anything
// itself: one priority engine, so the drive resolves, runs SBAs,
// drains triggers and hands priority back in exactly the order a
// table of humans clicking "next" would.
//
// It stops on the three things that stop automatic passing anywhere
// else in the engine: a prompt addressed to somebody (#730 /
// ADR 0018 §6), a CR 732 loop notice (ADR 0055 — checked AFTER a
// pass, so a standing notice still lets one manual nudge through the
// way the client's "next" button does), and the game ending under a
// resolution.
//
// Caller must hold g.mu.
func (g *Game) driveStepToEndLocked() driveResult {
	start := g.Turn
	for i := 0; i < maxAdvanceStepPasses; i++ {
		// A resolution that queued a prompt stops the drive here
		// rather than inside passPriorityLocked, so the halt is a
		// state the caller can broadcast rather than an error over a
		// board that has already changed. Ahead of the stack check
		// because the LAST resolution of the drive is the one most
		// likely to ask a question: an empty stack with a prompt
		// standing on it is still a cursor #730 must not move.
		if g.blockingChoiceLocked() != nil {
			return driveHalted
		}
		if !g.stackHasItemsLocked() {
			return driveCursorMayMove
		}
		if err := g.passPriorityLocked(); err != nil {
			if errors.Is(err, ErrNoPriority) {
				return driveCursorMayMove
			}
			return driveHalted
		}
		if g.Turn.Step != start.Step ||
			g.Turn.Seq != start.Seq ||
			g.Turn.ActiveSeat != start.ActiveSeat {
			return driveStepEnded
		}
		if g.LoopNotice != nil {
			return driveHalted
		}
	}
	return driveHalted
}

// advanceCursorLocked moves the step cursor forward by one — the
// single seam every step transition goes through. Past cleanup it
// hands over to beginNextTurnLocked (rotation.go), which skips seats
// that have left the game (CR 800.4a / 800.4k) and runs the
// turn-began hook so the per-turn caches clear.
//
// Both halves fix bugs the S31 bot fuzzer found on its first run:
// Turn.advance rotated into eliminated seats, handing priority to a
// player who could not act (humans had been escaping with
// advance_step), and the cleanup hook's wrap never reset the per-turn
// caches, so SpellsCastThisTurn / LoyaltyActivatedThisTurn survived
// every ordinary turn change. Caller must hold g.mu.
func (g *Game) advanceCursorLocked() {
	// ADR 0108 amendment 2026-10-07 (#2027): "until end of combat"
	// effects expire as the combat phase ends (CR 511.3, 724.2d). The
	// kind is a pure read of the cursor, so it only needs a sweep once
	// the cursor has moved; any step of a combat phase can be the last
	// one this call leaves (a phase an effect ended walks through here
	// step by step), so every move out of one sweeps.
	//
	// #6229: and "until the end of your next upkeep" (Halfdane) as the
	// cursor leaves an upkeep step, for the same reason.
	if PhaseOf(g.Turn.Step) == PhaseCombat || g.Turn.Step == StepUpkeep {
		defer g.ClearExpiredScopedStaticsLocked()
	}
	// CR 511.3: "as soon as the end of combat step ends, all
	// creatures, battles and planeswalkers are removed from combat."
	// This is where that step ends — the one seam every step
	// transition goes through — so this is where combat is cleared
	// (#785). It used to happen on ENTRY to end_combat, which took
	// every attacker and blocker out of combat for the whole of the
	// step the rules keep them in: Aetherize, Settle the Wreckage and
	// Aetherspouts cast there found nothing, Desert had no legal
	// target in the only step it can be activated, and "activate only
	// if you control an attacking creature" was false there. The "at
	// end of combat" triggers are unaffected: CR 511.2 fires them as
	// the step BEGINS, from the step-entry hook's announcement, with
	// the creatures still in combat.
	//
	// The manual ClearCombat verb, PassTurn and the eliminated-seat
	// rotation keep their own calls — a turn that ends early never
	// reaches this seam.
	if g.Turn.Step == StepEndCombat {
		g.clearCombatLocked()
		// S7-12: aggressive's additional combat phase after the first
		// (aggressive.go), planned before the cursor leaves it.
		g.addAggressiveCombatLocked()
	}
	// #829: entering a step is one of the two points where play moves
	// on, so the events this step emits are a new occurrence — first
	// strike damage and regular damage are two batches, as in paper.
	// See event_batch.go.
	g.beginEventBatchLocked()
	// ADR 0059 Decision 3: the next step is the head of the turn plan,
	// which is the template plus every phase and step an effect added.
	// An empty plan is the end of the turn.
	leaving := g.Turn.PhaseID
	wasCombat := PhaseOf(g.Turn.Step) == PhaseCombat
	if g.popTurnPlanLocked() {
		// #3999: a combat-phase player control ends as the cursor
		// leaves the combat phase instance it was for — into the next
		// phase, or into an additional combat phase straight after.
		if wasCombat && (PhaseOf(g.Turn.Step) != PhaseCombat || g.Turn.PhaseID != leaving) {
			g.endCombatControlsLocked()
			// #4154: and a "this combat" declaration control (Odric,
			// Melee) with it, and a delayed trigger whose stated
			// duration is this combat (Melee's, CR 603.7b, 511.3).
			g.endDeclarationControlsLocked(false)
			g.clearEndOfCombatDelayedTriggersLocked()
		}
		return
	}
	// The sandbox's advance_step can walk past a hand-size discard nobody
	// answered. The turn ends all the same, so its effects end (CR 514.2).
	if len(g.DiscardPending) > 0 {
		g.sweepTurnEndLocked()
	}
	g.beginNextTurnLocked()
}

// CardsDrawnThisTurnFor returns the instance IDs playerID has drawn
// this turn, in draw order, filtered to the cards still in that
// player's hand.
//
// The filter is the part that matters: "cards in your hand drawn this
// turn" (Sylvan Library) is the printed wording, and a card drawn and
// then discarded is no longer eligible. Returns a fresh slice, so a
// caller can hold it across a prompt without aliasing engine state.
//
// Caller must hold g.mu.
func (g *Game) CardsDrawnThisTurnFor(playerID uuid.UUID) []uuid.UUID {
	if len(g.DrawnThisTurn) == 0 {
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Hand == nil {
		return nil
	}
	var out []uuid.UUID
	for _, id := range g.DrawnThisTurn[playerID] {
		if p.Hand.Contains(id) {
			out = append(out, id)
		}
	}
	return out
}

// LandsPlayedThisTurnFor returns how many lands p has played this
// turn (zero when none). Read-only helper for the legal-move
// enumerator. Caller must hold g.mu.
func (g *Game) LandsPlayedThisTurnFor(playerID uuid.UUID) int {
	if g.LandsPlayedThisTurn == nil {
		return 0
	}
	return g.LandsPlayedThisTurn[playerID]
}

// CastTally is one player's per-turn spell count. Total counts every
// spell; Noncreature counts those without the creature type (per the
// card's printed type line at cast time). Added in S19 sub-PR 6.
type CastTally struct {
	Total       int
	Noncreature int
	// InstantSorceryColors is the colours of the instant and sorcery
	// spells the player cast this turn, as a set of colour letters in
	// WUBRG order ("UR"): Refraction Trap's "if an opponent cast a red
	// instant or sorcery spell this turn" (ADR 0108 §9). Read as each
	// spell became cast, off the spell on the stack (CR 601.2i), so a
	// spell cast face down is colourless. Read through
	// CastInstantOrSorceryOfColor.
	InstantSorceryColors string `json:"instantSorceryColors,omitempty"`
	// Colors is the colours of EVERY spell the player cast this turn, as
	// colour letters in WUBRG order, read off the spell as it became cast
	// (CR 601.2i) like InstantSorceryColors: First Family's "colors among
	// spells you've cast this turn" (#4455). Additive within the snapshot
	// version.
	Colors string `json:"colors,omitempty"`
	// ColorSpells holds one colour letter for every colour of every spell the
	// player cast this turn (a two-colour spell adds two letters), read as each
	// spell became cast like Colors: "RRW" is two red spells and a white one.
	// Hotheaded Giant's "unless you've cast another red spell this turn" counts
	// them, which the Colors set cannot. A string rather than a map so a clone
	// of the tally shares nothing. Read through SpellsCastOfColor. Additive
	// within the snapshot version.
	ColorSpells string `json:"colorSpells,omitempty"`
	// CardTypes is the card types (CR 205.2a) of EVERY spell the player
	// cast this turn, as a set of type names in alphabetical order joined
	// by spaces ("Artifact Creature Instant"), read off the spell as it
	// became cast (CR 601.2i) like Colors: April O'Neil, Hacktivist's
	// "card type among spells you've cast this turn" (#4677). So an MDFC
	// cast as its back face, or one half of a split card (CR 709.3b),
	// adds that face's types only; kindred is a card type of its own (CR
	// 205.2a, 308.1); a copy is not cast (CR 707.10) and a land played is
	// never a spell (CR 305.1), so neither adds anything. Read through
	// CardTypesCast. Additive within the snapshot version.
	CardTypes string `json:"cardTypes,omitempty"`
	// NoncreatureCardTypes is CardTypes over the noncreature spells only
	// (a spell that is a creature as it became cast, CR 601.2i, adds
	// nothing): Hurkyl, Master Wizard's "each card type among noncreature
	// spells you've cast this turn". Read through NoncreatureCardTypesCast.
	// Additive within the snapshot version.
	NoncreatureCardTypes string `json:"noncreatureCardTypes,omitempty"`
	// Kicked counts the kicked spells the player cast this turn (CR 702.33a),
	// read as each spell became cast: Vine Gecko's "the first kicked spell you
	// cast each turn costs {1} less to cast" prices a spell while Kicked is
	// still 0 (a cost is determined, CR 601.2f, before the spell is counted
	// here). Additive within the snapshot version.
	Kicked int `json:"kicked,omitempty"`
	// Artifact counts the artifact spells the player cast this turn,
	// read as each spell became cast, off the spell on the stack
	// (CR 601.2i), like InstantSorceryColors. Artificer Class's "the
	// first artifact spell you cast each turn costs {1} less" prices a
	// spell while Artifact is still 0: a cost is determined (CR 601.2f)
	// before the spell is counted here.
	Artifact int `json:"artifact,omitempty"`
	// Enchantment counts the enchantment spells the player cast this turn,
	// read as each spell became cast like Artifact (CR 601.2i): Psemilla,
	// Meletian Poet's "whenever you cast your first enchantment spell each
	// turn" reads 1 on the cast event, which is bumped before it. Additive
	// within the snapshot version.
	Enchantment int `json:"enchantment,omitempty"`
	// LegendaryCreature counts the legendary creature spells the player
	// cast this turn, read as each spell became cast like Artifact:
	// Serah Farron's "the first legendary creature spell you cast each
	// turn costs {2} less" prices a spell while it is still 0 (a cost is
	// determined, CR 601.2f, before the spell is counted here). Additive
	// within the snapshot version.
	LegendaryCreature int `json:"legendaryCreature,omitempty"`
	// ManaValue is the total mana value of the spells the player cast
	// this turn (CR 202.3), read as each spell became cast, off the
	// spell on the stack (CR 601.2i): an X spell counts the X it was
	// cast with (CR 202.3e) and a spell cast face down counts 0 (CR
	// 708.4). Call Forth the Tempest's "the total mana value of other
	// spells you've cast this turn" subtracts its own (#2743).
	ManaValue int `json:"manaValue,omitempty"`
	// MaxManaValue is the highest mana value among the spells the player
	// cast this turn, read as each spell became cast like ManaValue (CR
	// 202.3, 601.2i). Rhino, Barreling Brute's "if you've cast a spell
	// with mana value 4 or greater this turn" is MaxManaValue >= 4.
	// Additive within the snapshot version.
	MaxManaValue int `json:"maxManaValue,omitempty"`
	// InstantSorcery counts the instant and sorcery spells the player cast
	// this turn, read as each spell became cast like Artifact (#3258).
	// Arcane Bombardment's "whenever you cast your first instant or
	// sorcery spell each turn" is InstantSorcery == 1 once the tally is
	// bumped, which is before EventCast.
	InstantSorcery int `json:"instantSorcery,omitempty"`
	// Instants, Sorceries and OtterSpellsExceptAlania count the instant
	// spells, the sorcery spells and the Otter spells other than Alania,
	// Divergent Storm that the player cast this turn, read as each spell
	// became cast like InstantSorcery: Alania's "if it's the first instant
	// spell, the first sorcery spell, or the first Otter spell other than
	// Alania you've cast this turn" reads Instants == 1 on an instant
	// spell, and so on, because the tally is bumped before EventCast.
	// Additive within the snapshot version.
	// NonPhyrexian counts the spells the player cast this turn that are
	// not Phyrexian, read as each spell became cast like InstantSorcery
	// (CR 601.2i): Phyrexian Censor's "can't cast more than one
	// non-Phyrexian spell each turn" refuses a non-Phyrexian spell once
	// this is 1. Additive within the snapshot version.
	NonPhyrexian            int `json:"nonPhyrexian,omitempty"`
	Instants                int `json:"instants,omitempty"`
	Sorceries               int `json:"sorceries,omitempty"`
	OtterSpellsExceptAlania int `json:"otterSpellsExceptAlania,omitempty"`
	// DragonSpells counts the Dragon spells the player cast this turn, read
	// as each spell became cast like Instants (CR 601.2i): Acolyte of
	// Bahamut's "the first Dragon spell you cast each turn costs {2} less"
	// prices a spell while this is still 0, because a cost is determined
	// (CR 601.2f) before the spell is counted. Additive within the snapshot
	// version.
	DragonSpells int `json:"dragonSpells,omitempty"`
	// TargetingCreature counts the spells the player cast this turn that
	// target a creature on the battlefield, read from the targets the spell
	// was announced with (CR 601.2c) as it became cast like DragonSpells:
	// Head of the Class's "the first spell you cast during each of your
	// turns that targets a creature costs {W}{B} less" prices a spell
	// while this is still 0. Additive within the snapshot version.
	TargetingCreature int `json:"targetingCreature,omitempty"`
	// MerfolkSpells counts the Merfolk spells the player cast this turn, read
	// as each spell became cast like DragonSpells: Current Curriculum's "the
	// first Merfolk spell you cast each turn has convoke" is decided while
	// this is still 0, because the spell's costs are determined (CR 601.2f)
	// before it is counted. Additive within the snapshot version.
	MerfolkSpells int `json:"merfolkSpells,omitempty"`
	// OmenSpells counts the Omen spells (CR 720) the player cast this turn,
	// read as each spell became cast like MerfolkSpells: Dragonsoul
	// Prodigy's "your first Omen spell each turn" is the one cast while this
	// is 1. Additive within the snapshot version.
	OmenSpells int `json:"omenSpells,omitempty"`
	// FaceDownCreatureSpells counts the creature spells the player cast face
	// down this turn (CR 708.4), read as each spell became cast like
	// DragonSpells: Kadena, Slinking Sorcerer's "the first face-down
	// creature spell you cast each turn costs {3} less" prices a spell
	// while this is still 0. Additive within the snapshot version.
	FaceDownCreatureSpells int `json:"faceDownCreatureSpells,omitempty"`
	// InstantSorceryVillain counts the spells the player cast this turn that
	// are an instant, a sorcery or a Villain (Lady Loki, Agent of Chaos's
	// "your first instant, sorcery, or Villain spell each turn"), read as
	// each spell became cast like InstantSorcery: a spell of two of the
	// three counts once. Additive within the snapshot version.
	InstantSorceryVillain int `json:"instantSorceryVillain,omitempty"`
	// XSpells counts the spells the player cast this turn with {X} in
	// their mana cost (CR 107.3), read off the spell as it became cast
	// like InstantSorcery: Lattice Library's "your first spell with {X}
	// in its mana cost each turn" is XSpells == 1 once the tally is
	// bumped, which is before EventCast. The mana cost, not a cost paid
	// instead of it. Additive within the snapshot version.
	XSpells int `json:"xSpells,omitempty"`
	// InstantSorceryMaxManaValue is the greatest mana value among the
	// instant and sorcery spells the player cast this turn (CR 202.3),
	// read as each spell became cast like MaxManaValue (an X spell counts
	// the X it was cast with, CR 202.3e): Rootha, Mastering the Moment's
	// "the greatest mana value among instant and sorcery spells you've
	// cast this turn". Zero when none was cast, which the creation of the
	// token guards separately. Additive within the snapshot version.
	InstantSorceryMaxManaValue int `json:"instantSorceryMaxManaValue,omitempty"`
	// ManaSpent is the total mana the player spent to cast spells this
	// turn (#3172), counted as each spell became cast off its payment
	// record, so a cost reduction, X and every additional cost's mana all
	// count and a free or waived payment counts 0. ManaSpentLast is the
	// share of it that the MOST RECENT spell paid. Together they answer
	// expend's "as you spend your Nth total mana to cast spells during a
	// turn" (an ability word of Bloomburrow, with no rule of its own
	// beyond the trigger text): the Nth mana was spent by this spell
	// exactly when ManaSpent >= N and ManaSpent-ManaSpentLast < N. Read
	// through CastTally.Expended.
	ManaSpent     int `json:"manaSpent,omitempty"`
	ManaSpentLast int `json:"manaSpentLast,omitempty"`
	// FlyingCreatureSubtypes records the creature spells with flying the
	// player cast this turn, read off each spell as it became cast (CR
	// 601.2i) like CardTypes: one entry a spell, separated by ";", each
	// its subtypes joined by "," ("*" for a spell with every creature
	// type, CR 702.73a). Momo, Friendly Flier's "the first non-Lemur
	// creature spell with flying you cast during each of your turns"
	// prices a spell while no entry lacks the subtype (#5075). Read
	// through CastFlyingCreatureSpellWithout. Additive within the
	// snapshot version.
	FlyingCreatureSubtypes string `json:"flyingCreatureSubtypes,omitempty"`
	// CreatureSubtypes is FlyingCreatureSubtypes over every creature spell
	// the player cast this turn, in the same form: Torgal, A Fine Hound's
	// "your first Human creature spell each turn". Read through
	// CreatureSpellsCastOfSubtype. Additive within the snapshot version.
	CreatureSubtypes string `json:"creatureSubtypes,omitempty"`
	// Outlaw, Historic and NonlegendaryArtifact count the outlaw spells
	// (an Assassin, Mercenary, Pirate, Rogue or Warlock), the historic
	// spells (an artifact, a legendary or a Saga, CR 700.6) and the
	// artifact spells that are not legendary the player cast this turn,
	// read as each spell became cast like Artifact (CR 601.2i): Discreet
	// Retreat, Peri Brown, Ashad, the Lone Cyberman. Additive within the
	// snapshot version.
	Outlaw               int `json:"outlaw,omitempty"`
	Historic             int `json:"historic,omitempty"`
	NonlegendaryArtifact int `json:"nonlegendaryArtifact,omitempty"`
	// NotFromHand counts the spells the player cast this turn from
	// anywhere but their hand (#5235): a graveyard, exile, the command
	// zone, the top of a library, outside the game. The zone is the one
	// the card was in as the cast was proposed, before CR 601.2a moved it
	// to the stack. Outlaws of Thunder Junction's "if you haven't cast a
	// spell from your hand this turn" reads Total minus this, through
	// CastTally.FromHand. A copy of a spell isn't cast (CR 707.10) and
	// playing a land is a special action, not a cast (CR 305.1), so
	// neither adds anything.
	//
	// It counts the casts NOT from the hand, rather than the casts from
	// it, so that a file written before it existed reads every spell of
	// that turn as cast from the hand: the condition is then off for the
	// rest of the turn (weaker, never stronger). Additive within the
	// snapshot version.
	NotFromHand int `json:"notFromHand,omitempty"`
	// FromExile counts the spells the player cast this turn from exile,
	// read like NotFromHand off the zone the card was in as the cast was
	// proposed: Wild-Magic Sorcerer's "the first spell you cast from exile
	// each turn" is FromExile == 1 once the tally is bumped, which is before
	// EventCast. A copy of a spell is not cast (CR 707.10). Additive within
	// the snapshot version.
	FromExile int `json:"fromExile,omitempty"`
	// InstantSorceryFromGraveyard counts the instant and sorcery spells the
	// player cast this turn from their graveyard, read like FromExile off
	// the zone the card was in as the cast was proposed and off the spell as
	// it is on the stack (CR 601.2i): Sevinne, the Chronoclasm's "your first
	// instant or sorcery spell from your graveyard each turn" is
	// InstantSorceryFromGraveyard == 1 once the tally is bumped, which is
	// before EventCast. A copy is not cast (CR 707.10). Additive within the
	// snapshot version.
	InstantSorceryFromGraveyard int `json:"instantSorceryFromGraveyard,omitempty"`
}

// FromHand is how many of the player's spells this turn were cast from
// their hand (NotFromHand): "if you haven't cast a spell from your hand
// this turn" is FromHand() == 0.
func (t CastTally) FromHand() int {
	return max(t.Total-t.NotFromHand, 0)
}

// CastFlyingCreatureSpellWithout reports whether the player cast a
// creature spell with flying this turn that did not have the creature
// type `subtype` as it became cast (FlyingCreatureSubtypes).
func (t CastTally) CastFlyingCreatureSpellWithout(subtype string) bool {
	if t.FlyingCreatureSubtypes == "" {
		return false
	}
	for _, entry := range strings.Split(t.FlyingCreatureSubtypes, ";") {
		if entry == "*" && IsCreatureType(subtype) {
			continue
		}
		has := false
		for _, sub := range strings.Split(entry, ",") {
			if sub != "" && strings.EqualFold(sub, subtype) {
				has = true
				break
			}
		}
		if !has {
			return true
		}
	}
	return false
}

// withFlyingCreatureSpell records one creature spell with flying and the
// characteristics it had as it became cast.
func (t CastTally) withFlyingCreatureSpell(ch *Characteristic) CastTally {
	t.FlyingCreatureSubtypes = appendSpellSubtypes(t.FlyingCreatureSubtypes, ch)
	return t
}

// withCreatureSpell records one creature spell and the subtypes it had as
// it became cast.
func (t CastTally) withCreatureSpell(ch *Characteristic) CastTally {
	t.CreatureSubtypes = appendSpellSubtypes(t.CreatureSubtypes, ch)
	return t
}

// appendSpellSubtypes adds one spell's entry to a list of the
// FlyingCreatureSubtypes form.
func appendSpellSubtypes(list string, ch *Characteristic) string {
	entry := strings.Join(ch.Subtypes, ",")
	if ch.AllCreatureTypes {
		entry = "*"
	}
	if list != "" {
		list += ";"
	}
	return list + entry
}

// CreatureSpellsCastOfSubtype is how many creature spells with the creature
// type `sub` the player cast this turn, as each was when it became cast.
func (t CastTally) CreatureSpellsCastOfSubtype(sub string) int {
	n := 0
	for _, entry := range strings.Split(t.CreatureSubtypes, ";") {
		if entry == "*" && IsCreatureType(sub) {
			n++
			continue
		}
		for _, have := range strings.Split(entry, ",") {
			if have != "" && strings.EqualFold(have, sub) {
				n++
				break
			}
		}
	}
	return n
}

// Expended reports whether the spell just cast spent the player's Nth
// total mana on spells this turn (expend N, #3172): the running total
// reached N with this spell and had not reached it before.
func (t CastTally) Expended(n int) bool {
	return n > 0 && t.ManaSpent >= n && t.ManaSpent-t.ManaSpentLast < n
}

// CastInstantOrSorceryOfColor reports whether the tally includes an
// instant or sorcery spell of the colour `letter` ("R").
func (t CastTally) CastInstantOrSorceryOfColor(letter string) bool {
	return letter != "" && strings.Contains(t.InstantSorceryColors, letter)
}

// withInstantSorceryColors adds a cast instant or sorcery spell's
// colours to the set, kept in WUBRG order.
func (t CastTally) withInstantSorceryColors(colors []string) CastTally {
	t.InstantSorceryColors = unionColorLetters(t.InstantSorceryColors, colors)
	return t
}

// withSpellColors adds a cast spell's colours to Colors.
func (t CastTally) withSpellColors(colors []string) CastTally {
	t.Colors = unionColorLetters(t.Colors, colors)
	for _, c := range colors {
		if len(c) == 1 {
			t.ColorSpells += c
		}
	}
	return t
}

// SpellsCastOfColor is how many spells of the colour letter the player cast
// this turn, a spell of several colours counting once for each of them.
func (t CastTally) SpellsCastOfColor(letter string) int {
	return strings.Count(t.ColorSpells, letter)
}

// cardTypes205Sorted is CR 205.2a's card types in alphabetical order,
// the order CastTally.CardTypes keeps them in.
var cardTypes205Sorted = slices.Sorted(maps.Keys(cardTypes205))

// withSpellCardTypes adds a cast spell's card types to CardTypes,
// skipping any word that is not a CR 205.2a card type.
func (t CastTally) withSpellCardTypes(types []string) CastTally {
	t.CardTypes = mergeCardTypes(t.CardTypes, types)
	return t
}

// withNoncreatureSpellCardTypes adds a cast NONCREATURE spell's card types
// to NoncreatureCardTypes (Hurkyl, Master Wizard).
func (t CastTally) withNoncreatureSpellCardTypes(types []string) CastTally {
	t.NoncreatureCardTypes = mergeCardTypes(t.NoncreatureCardTypes, types)
	return t
}

// mergeCardTypes is the CR 205.2a card types in `have` (a space-joined
// set) and `types`, alphabetical and space-joined, skipping any word that
// is not a card type.
func mergeCardTypes(have string, types []string) string {
	haveTypes := strings.Fields(have)
	var out []string
	for _, ct := range cardTypes205Sorted {
		if slices.Contains(haveTypes, ct) || slices.ContainsFunc(types, func(s string) bool { return strings.EqualFold(s, ct) }) {
			out = append(out, ct)
		}
	}
	return strings.Join(out, " ")
}

// NoncreatureCardTypesCast is the distinct card types among the
// NONCREATURE spells the player cast this turn, in alphabetical order: an
// artifact creature spell adds nothing (it is a creature spell), an
// artifact enchantment spell adds two.
func (t CastTally) NoncreatureCardTypesCast() []string {
	return strings.Fields(t.NoncreatureCardTypes)
}

// CardTypesCast is the distinct card types among the spells the player
// cast this turn, in alphabetical order: an artifact creature spell
// adds two, a second creature spell adds none. April O'Neil,
// Hacktivist's "for each card type among spells you've cast this turn"
// is its length.
func (t CastTally) CardTypesCast() []string {
	return strings.Fields(t.CardTypes)
}

// unionColorLetters is the set of colour letters in `have` and `colors`,
// in WUBRG order.
func unionColorLetters(have string, colors []string) string {
	var b strings.Builder
	for _, l := range []string{"W", "U", "B", "R", "G"} {
		if strings.Contains(have, l) || slices.Contains(colors, l) {
			b.WriteString(l)
		}
	}
	return b.String()
}

// SpellColorsCast is the distinct colours of the spells the player cast
// this turn, as colour letters in WUBRG order ("UR"); a colourless spell
// adds none. First Family's "colors among spells you've cast this turn".
func (t CastTally) SpellColorsCast() []string {
	out := make([]string, 0, len(t.Colors))
	for _, r := range t.Colors {
		out = append(out, string(r))
	}
	return out
}

// CastTallyFor returns p's tally for the current turn (zero value
// when they haven't cast anything). Read-only helper for triggered
// abilities' AppliesTo predicates. Caller must hold g.mu.
func (g *Game) CastTallyFor(playerID uuid.UUID) CastTally {
	if g.SpellsCastThisTurn == nil {
		return CastTally{}
	}
	return g.SpellsCastThisTurn[playerID]
}

// ForetoldCountThisTurn returns how many cards p has foretold this
// turn (zero when they haven't foretold anything) — CastTallyFor's
// shape, one zone over. Read by SpecialAction cost modifiers deciding
// whether "the first card you foretell each turn" still applies.
// Caller must hold g.mu.
func (g *Game) ForetoldCountThisTurn(playerID uuid.UUID) int {
	if g.ForetoldThisTurn == nil {
		return 0
	}
	return g.ForetoldThisTurn[playerID]
}

// DilemmasFacedThisTurnFor returns how many dilemmas `playerID` has
// faced this turn (Game.DilemmasFacedThisTurn); zero when none.
// Caller must hold g.mu.
func (g *Game) DilemmasFacedThisTurnFor(playerID uuid.UUID) int {
	if g.DilemmasFacedThisTurn == nil {
		return 0
	}
	return g.DilemmasFacedThisTurn[playerID]
}

// stepExistsLocked reports whether the step the cursor has landed on
// is one THIS turn actually has. A step that does not exist is walked
// through by runStepEntryHooksLocked without being entered: nothing
// announces, no turn-based action runs, and no player receives
// priority in it.
//
// Three steps can answer false:
//
//   - StepDeclareBlockers, StepFirstStrikeDamage and StepCombatDamage
//     when nothing attacked this combat (CR 508.8, #2899): "if no
//     creatures are declared as attackers or put onto the battlefield
//     attacking, skip the declare blockers step and the combat damage
//     step." The record is combatHadAttackers, set by the one door both
//     a declaration and an entry "attacking" pass through; a creature
//     currently attacking counts too, so a board staged by hand (and a
//     declaration not yet announced) reads as an attack. The end of
//     combat step is NOT skipped: the rule names two steps. Because the
//     check is on entry, an attacker that leaves combat in the declare
//     attackers step's own priority window does not bring the skip back - it
//     was declared, so the steps still happen.
//   - StepFirstStrikeDamage otherwise. CR 506.1 / 510.4: a combat phase
//     has TWO combat damage steps, the first of them for first strike,
//     only "if at least one attacking or blocking creature has first
//     strike or double strike as the combat damage step begins". The
//     cursor is at that moment right now, so the check is the live
//     board - which is also why it is a predicate here rather than a
//     flag set when blockers were declared: a creature can gain or lose
//     first strike during the declare-blockers step's own priority
//     window.
//
// Every other step in turnSequence always exists.
//
// Caller must hold g.mu.
func (g *Game) stepExistsLocked(s Step) bool {
	switch s {
	case StepDeclareBlockers, StepCombatDamage:
		return g.combatHasAttackersLocked()
	case StepFirstStrikeDamage:
		return g.combatHasAttackersLocked() && len(g.firstStrikeStepParticipantSetLocked()) > 0
	case StepLastStrikeDamage:
		// S8-17: recorded as the first combat damage step began.
		return g.combatHasAttackersLocked() && len(g.lastStrikeStepParticipants) > 0
	}
	return true
}

// combatHasAttackersLocked is CR 508.8's question: has any creature
// been declared as an attacker, or put onto the battlefield attacking,
// in this combat phase? The recorded fact (combatHadAttackers) or a
// creature attacking right now - the second covers an attack declared
// but not yet announced, and a battlefield whose AttackingTarget was
// written without going through a declaration.
//
// Caller must hold g.mu.
func (g *Game) combatHasAttackersLocked() bool {
	if g.combatHadAttackers {
		return true
	}
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].AttackingTarget != uuid.Nil {
			return true
		}
	}
	return false
}

// runStepEntryHooksLocked dispatches the per-step side effects that
// fire on entering certain steps. Called from every code path that
// changes Turn.Step (AdvanceStep, PassPriority's wrap-and-advance
// branch, KeepHand when the mulligan window closes) so the auto-
// resolve / auto-clear hooks fire regardless of which mutation
// produced the step transition.
//
// S13 introduced auto turn-based actions on StepUntap, StepDraw, and
// StepCleanup. Untap and Cleanup do not grant priority, so after
// firing their action the hook recurses through g.Turn.advance to
// drive the cursor on to the next priority-granting step. A single
// client-visible step advance from StepEnd therefore walks End →
// Cleanup → next seat's Untap → next seat's Upkeep inside one write
// lock.
//
// Side effects by step:
//   - StepUntap (S13): the CR 502 turn-based action — untap the
//     permanents the active seat controls (plus any an
//     UntapStepPermission adds) and clear their summoning sickness;
//     refresh their per-turn undo budget; auto-advance because Untap
//     grants no priority.
//   - StepDraw (S13): draw 1 for the active seat, except when the
//     starting player would draw on turn 1 of a TWO-player game
//     (CR 103.8a skip; CR 103.8c has no one skip at a larger table).
//   - StepCombatDamage: auto-resolve unblocked attacker damage.
//   - StepEnd (S22): emit EventBeginEndStep so "at the beginning of
//     your end step" triggers fire. The delayed-trigger drain that
//     runs just before the switch covers "at the beginning of the
//     next end step" for the same boundary.
//   - StepEndCombat: nothing. The step has no turn-based action
//     (CR 511.1), and the removal from combat happens as it ENDS
//     (CR 511.3), from advanceCursorLocked — not here (#785).
//   - StepCleanup (S13): the CR 514.1 hand-size discard pauses the
//     cursor here (S13.4); then cleanup.go's one exit runs the
//     CR 514.2 sweep and either ends the turn (CR 514.3) or gives the active
//     player priority in this step and comes back for a second
//     cleanup step (CR 514.3a, #661).
//
// Caller must hold g.mu.
func (g *Game) runStepEntryHooksLocked() {
	// ADR 0188 Decision 12: a turn change waiting on the which-skip
	// question has begun no turn, so there is no step to enter. Every
	// caller of beginNextTurnLocked checks its paused result; this is
	// the backstop for the ones that reach here through
	// advanceCursorLocked.
	if g.TurnChangePending {
		return
	}
	// The step entry reads the layered board before anything else:
	// the skip-step replacement window below, the untap step's set
	// (CatalogAbilityKey on an UntapStepPermission source, the
	// layer-2 Controller) and every trigger the step announcement
	// harvests. The previous step can leave the cache stale with no
	// priority boundary in between — cleanup's "until end of turn"
	// sweep and the turn wrap both bump the layer version and then
	// recurse straight into the next seat's untap and upkeep, and the
	// untap step's own untaps bump it again on the way into upkeep.
	// Fast-path no-op when nothing changed.
	g.RecomputeLayersIfStaleLocked()
	// #717 / CR 506.1: not every turn has every step. A step this
	// turn does not have never begins — no announcement, no turn-based
	// action, no priority — so the cursor walks straight through it,
	// which is the same move a step CANCELLED by a replacement makes
	// below (CR 500.11). Checked before the replacement window because
	// a step that does not exist is not a step anything can replace.
	if !g.stepExistsLocked(g.Turn.Step) {
		g.advanceCursorLocked()
		g.runStepEntryHooksLocked()
		return
	}
	// ADR 0188 Decision 3a: "skip the untap step of that turn" (Savor the
	// Moment) names one step of one extra turn. It is spent here, after
	// the step is known to exist and before the CR 614 window opens, and
	// the cursor walks past the step exactly as a cancelled one does
	// (CR 500.11), so nothing in it happens: no phasing, no day/night
	// check, no untap.
	if g.spendSkippedStepLocked() {
		g.advanceCursorLocked()
		g.runStepEntryHooksLocked()
		return
	}
	// S79 (#5075, CR 500.11): a combat phase of a turn whose combat
	// phases are skipped never begins, an added one included, so the
	// cursor walks past each of its steps (skip_combat_phases.go).
	if PhaseOf(g.Turn.Step) == PhaseCombat && g.combatPhasesSkippedThisTurnLocked() {
		g.advanceCursorLocked()
		g.runStepEntryHooksLocked()
		return
	}
	// #6226 (CR 500.11): "skips each instance of the chosen step or
	// phase this turn" (Fatespinner): a draw step, main phase or combat
	// phase of that turn never begins (skip_this_turn.go).
	if g.stepSkippedThisTurnLocked() {
		g.advanceCursorLocked()
		g.runStepEntryHooksLocked()
		return
	}
	// #5838 (CR 500.11, 614.10a): "skips their next combat phase" is
	// spent by the first combat phase of the player's that would begin
	// and is not skipped above; the rest of that phase leaves the plan
	// and the cursor walks on (skip_next_combat_phase.go).
	if g.spendNextCombatSkipLocked() {
		g.advanceCursorLocked()
		g.runStepEntryHooksLocked()
		return
	}
	// S17 sub-PR 2: step-transition replacement hook. Stasis
	// cancels StepUntap; Necropotence's "skip your draw step"
	// cancels StepDraw. A cancelled step is a SKIPPED step
	// (CR 500.11): advance past it and recurse through this hook so
	// the cursor lands on the next step's entry.
	//
	// #710: the window can PAUSE. Two skip-step effects under one
	// controller (Necropotence + Yawgmoth's Bargain; Stasis plus any
	// second untap skip) are two applicable replacements on one
	// event, and CR 616 asks the affected player to order them. This
	// used to fall straight through to the step body, so the prompt
	// was queued and the draw happened anyway — the opposite of what
	// both cards say. The rest of the step entry now lives in
	// finishStepEntryLocked, which the resume in
	// applyResolvedReplacementEventLocked calls with the settled
	// answer. (Two pure cancels no longer prompt at all — see
	// ReplacementEffect.PureCancel — but the pause has to be correct
	// for the mixed case regardless.)
	stepEv := &ReplacementEvent{
		Kind:               RepEventStepTransition,
		StepTransitionStep: g.Turn.Step,
		StepTransitionSeat: g.Turn.ActiveSeat,
	}
	out, err := g.applyReplacementsLocked(stepEv)
	if errors.Is(err, errReplacementPending) {
		// A CR 616 ordering (or "may") prompt is queued.
		// The step does NOT begin: nothing below runs, nothing
		// announces, and the tracking-map entry stays alive for the
		// resume, which clears it.
		return
	}
	defer g.clearReplacementEventLocked(stepEv.ID)
	// Canceled events come back as (nil, nil) from
	// applyReplacementsLocked — check err==nil + out==nil as
	// the cancel signal, plus the belt-and-braces out.Canceled
	// for any intermediate path that returns the event.
	g.finishStepEntryLocked(err == nil && (out == nil || out.Canceled))
}

// finishStepEntryLocked is the second half of a step entry: what
// happens once the CR 614 replacement window over the transition has
// settled. `canceled` is the window's verdict — true means the step
// is skipped (CR 500.11), so the cursor advances past it and the next
// step's entry hook runs instead of this step's turn-based action.
//
// Split out of runStepEntryHooksLocked in #710 for the same reason
// applyResolvedDamageLocked was split out of the damage entry points
// in #694: the CR 616 resume has to finish the transition with
// exactly the code the unpaused path runs, and the only way to
// guarantee that is for there to be one copy of it. Everything below
// the cancel branch is verbatim what ran inline before.
//
// Caller must hold g.mu.
func (g *Game) finishStepEntryLocked(canceled bool) {
	// Also reached from a CR 616 prompt's resume, which is not a path
	// through runStepEntryHooksLocked's recompute.
	g.RecomputeLayersIfStaleLocked()
	if canceled {
		// Step canceled — advance past and recurse so the
		// cursor hits the next step's entry hook.
		g.advanceCursorLocked()
		g.runStepEntryHooksLocked()
		return
	}
	// CR 106.4: every player's mana pool empties at the end of each
	// step / phase. We model this by clearing pools at the START of
	// the next step's entry — equivalent net effect, and centralised
	// here so every step transition (including the auto-advance
	// recursion through Untap → Upkeep and Cleanup → next-Untap)
	// triggers the clear. Cheap to call on already-empty pools.
	g.emptyAllManaPoolsLocked()
	// The mulligan window holds the cursor at Untap and KeepHand
	// re-runs this hook once per keep, so until the window closes the
	// step has not really begun: nothing below announces, fires or
	// untaps. (The per-step cases used to carry this guard each; #588
	// hoisted it so EventStepBegan is emitted exactly once per step
	// that begins and the harvester can trust it.)
	if g.MulligansOpen && (g.Turn.Step == StepUntap || g.Turn.Step == StepUpkeep) {
		return
	}
	// #6144 (CR 614.10a): "you skip your next untap/draw step" is spent
	// by the first such step of the player's that exists and that the
	// window above let through; the cursor walks past it as past any
	// skipped step (CR 500.11), so it never begins (skip_next_step.go).
	if g.spendNextStepSkipLocked() {
		g.advanceCursorLocked()
		g.runStepEntryHooksLocked()
		return
	}
	// ADR 0059 Decision 8: the step has really begun, so it counts —
	// Turn.StepOrdinal, and Turn.PhaseOrdinal when it opens a phase.
	opensPhase := g.noteStepBegunLocked()
	// #3999: a combat-phase player control waiting for this phase
	// begins with it, before the step is announced, so the phase's
	// triggers and choices are already the controller's. Only the
	// phase's first step that really begins opens it, so a record made
	// mid-combat waits for the next combat phase.
	if opensPhase && PhaseOf(g.Turn.Step) == PhaseCombat {
		g.beginCombatControlsLocked()
		// #5277, ADR 0188 Decision 13: a rules effect bound to this
		// combat phase ("only land creatures can attack during that
		// combat phase") begins with it, before anything is announced.
		g.registerPhaseEffectsLocked()
	}
	g.DrawnThisStep = nil
	// S31 sub-PR 0: announce the step for the public game log, and
	// since #588 for the trigger harvester too. Placed after the
	// skip-step replacement window so a cancelled step never
	// announces, and before the per-step turn-based actions so the
	// entries they produce read as happening INSIDE this step.
	if g.Turn.ActiveSeat >= 0 && g.Turn.ActiveSeat < len(g.Seats) && g.Seats[g.Turn.ActiveSeat] != nil {
		g.EmitEvent(Event{
			Kind:   EventStepBegan,
			Actor:  g.Seats[g.Turn.ActiveSeat].ID,
			Amount: g.Turn.Seq,
			Round:  g.Turn.Round,
			Label:  string(g.Turn.Step),
			Step:   g.Turn.Step,
		})
		if g.Turn.Step == StepBeginCombat {
			g.emitTeammatesBeginCombatLocked()
		}
	}
	// S22: CR 603.7 delayed triggered abilities fire on ENTRY to the
	// step they name. Draining here — before the per-step turn-based
	// actions below — is what makes "the NEXT end step" work without
	// any created-this-step bookkeeping: an ability scheduled during
	// an end step is queued after this hook has already run for that
	// step, so it waits for the following one. See delayed.go.
	g.fireDelayedTriggersLocked(g.Turn.Step)
	switch g.Turn.Step {
	case StepDeclareAttackers:
		// #4154: a declaration another player chooses, over an active
		// player with nothing that could attack, is over as it begins.
		g.beginChosenAttackDeclarationLocked()
	case StepDeclareBlockers:
		// #1279 / CR 509.1: the declaration is taken as the step
		// begins. A defending player with no legal block has nothing
		// to decide, so their declaration — none — is complete now,
		// and nothing that waits on it (ninjutsu, "attacks and isn't
		// blocked", the bot's block grace) waits for a pass that means
		// nothing. A defender with a block to make stays pending; see
		// block_completion.go for how they finish. #1501: and while
		// one is, nobody has priority — it is parked until the last
		// declaration completes.
		g.beginBlockDeclarationLocked()
	case StepPrecombatMain:
		// S27 / CR 714.3: "after your draw step, put a lore counter
		// on each Saga you control" is a turn-based action performed
		// as the precombat main phase begins. Precombat main grants
		// priority, so there is no auto-advance — the chapter
		// triggers this queues are drained onto the stack by the
		// caller's drainPendingTriggersAPNAPLocked / runStateChecks,
		// which is the same boundary every other turn-based action
		// uses.
		g.advanceSagasForActiveSeatLocked()
		// ADR 0207, CR 717.4 / 703.4g: immediately after the lore
		// counters, a player who controls an Attraction rolls to visit
		// their Attractions. Same turn-based-action boundary: the visit
		// triggers it fires are drained onto the stack with the
		// chapters'.
		g.rollToVisitForActiveSeatLocked()
		// contraptions.go: then the active player's crank counter moves
		// to their next sprocket and they may crank the Contraptions on
		// it. The same turn-based-action boundary; the crank triggers
		// are drained onto the stack with the visits'.
		g.crankContraptionsForActiveSeatLocked()
		// CR 904.9 (ADR 0231 §5): immediately after the precombat main
		// phase begins, an active archenemy sets the top scheme of their
		// scheme deck in motion. Its "when you set this scheme in motion"
		// trigger is drained with the rest.
		g.setSchemeInMotionForActiveSeatLocked()
		// S30: announce the precombat main phase so "at the beginning
		// of your precombat main phase" triggers auto-fire through
		// the harvester. Same shape as the upkeep and end-step
		// announcements, and it follows the Saga advance for the same
		// reason CR 714.3 puts that first: the turn-based action
		// happens as the phase begins, and the triggers that watch
		// the phase go on the stack above whatever it queued.
		// CR 805.4d: one event per active player (team_step_events.go).
		g.emitStepEventForActiveTeamLocked(EventBeginPrecombatMain)
	case StepEnd:
		// S22: announce the end step so "at the beginning of your
		// end step" triggers auto-fire through the harvester. The
		// end step grants priority, so no auto-advance.
		//
		// #2373: "until your next end step" ends as that step BEGINS,
		// so the duration sweeps run before the event — a scoped
		// effect cannot still apply to the triggers this step puts on
		// the stack.
		g.ClearExpiredScopedStaticsLocked()
		g.sweepCastPermissionsLocked(false)
		// Bedtime story (Night of the Flying Merfolk): "Put a lore
		// counter on it at the beginning of your end step rather than
		// your main phase." The precombat main phase's turn-based
		// action, moved here, ahead of the step's triggers as CR 714.3c
		// is ahead of the phase's.
		g.advanceBedtimeStorySagasForActiveSeatLocked()
		// CR 805.4d (ADR 0248 §7): under shared team turns it is each
		// active player's end step, one event each.
		g.emitStepEventForActiveTeamLocked(EventBeginEndStep)
	case StepUpkeep:
		// S19 sub-PR 5: announce the upkeep so "at the beginning of
		// your upkeep" triggers auto-fire through the harvester.
		// Upkeep grants priority, so no auto-advance — just emit and
		// fall through.
		if g.Turn.ActiveSeat >= 0 && g.Turn.ActiveSeat < len(g.Seats) {
			// ADR 0108 §5: the upkeep is counted as it begins, BEFORE
			// the event the "at the beginning of your upkeep" triggers
			// watch, so echo's intervening if reads this upkeep as the
			// current one (CR 702.30a, CR 603.4).
			// CR 805.4 (ADR 0248 §7): under shared team turns it is
			// each active player's upkeep, so each one's count rises.
			for _, id := range g.activeTeamPlayersLocked() {
				if p := g.playerByIDLocked(id); p != nil {
					p.UpkeepsBegun++
				}
			}
			// #5737: "until your next upkeep" ends as this step begins,
			// so the sweep runs on the count just raised and before the
			// event: the upkeep's triggers are checked against a board
			// the effect has already left (CR 503.1a).
			g.ClearExpiredScopedStaticsLocked()
			// CR 805.4d: one event per active player (team_step_events.go).
			g.emitStepEventForActiveTeamLocked(EventBeginUpkeep)
		}
	case StepUntap:
		if g.Turn.ActiveSeat >= 0 && g.Turn.ActiveSeat < len(g.Seats) {
			// CR 502.1-502.3, in untap.go: the active seat's
			// permanents untap, plus
			// whatever an UntapStepPermission (Seedborn Muse)
			// adds. Each untap emits EventUntapCard, so the
			// harvester sees "whenever a permanent becomes
			// untapped" here — the triggers it queues wait on
			// PendingTriggers and go on the stack at the next
			// priority boundary, which is the upkeep, exactly as
			// CR 502.4 requires of a step that grants none.
			//
			// #826: the step can PAUSE. CR 502.3's "the active
			// player determines which permanents they control will
			// untap" is a real decision under a Winter Orb cap or
			// a "you may choose not to untap" clause, and the
			// prompt stops the step halfway with nothing untapped
			// and the cursor unmoved. Its continuation calls
			// exitUntapStepLocked, which is what this case would
			// have called. See untap_choice.go (ADR 0070).
			if g.performUntapStepLocked(g.Turn.ActiveSeat) {
				return
			}
		}
		// Untap grants no priority; recurse into the next step.
		g.exitUntapStepLocked()
	case StepDraw:
		if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
			return
		}
		// CR 103.8a: in a two-player game the player who takes the
		// first turn skips their draw step on turn 1. CR 103.8c: in
		// every other multiplayer game nobody skips it, so a 3- or
		// 4-player table's starting seat draws like everyone else.
		// Subsequent turns are normal.
		// CR 103.8b, 810.6 (ADR 0248 §7): in Two-Headed Giant the team
		// that plays first skips it (skipsFirstDrawLocked).
		if g.skipsFirstDrawLocked() {
			return
		}
		// Best-effort: an empty library on auto-draw is not a hard
		// error here (losing from drawing from an empty library is a
		// SBA that lands in S13.1). The drawCardLocked helper surfaces
		// ErrZoneEmpty, which we swallow so the cursor keeps moving —
		// the losing player will be caught by the SBA once it exists.
		activeSeatID := g.Seats[g.Turn.ActiveSeat].ID
		// CR 805.4b, 805.6a (ADR 0248 §7): each player on the active
		// team draws, the active seat first.
		for _, drawer := range g.teamDrawStepDrawersLocked() {
			_ = g.drawCardLocked(drawer)
		}
		// #1315 / CR 504.1 widened: "you draw a card during each
		// opponent's draw step" (Teferi, Who Slows the Sunset's
		// emblem) is part of the SAME turn-based action as the active
		// player's own draw — no stack, no priority window in
		// between — so it runs here, before the trigger-eligible
		// announcement below. This is untap.go's Seedborn Muse
		// widening one turn-based action over; see draw_step.go.
		for _, extra := range g.activeDrawStepPermissionsLocked(activeSeatID) {
			drawer := extra.permission.Drawer(g, extra.source)
			n := extra.permission.N
			if n <= 0 {
				n = 1
			}
			for i := 0; i < n; i++ {
				_ = g.drawCardLocked(drawer)
			}
		}
		// S22: announce the draw step so "at the beginning of each
		// player's draw step" triggers auto-fire (Howling Mine).
		// AFTER the draw, per CR 504.1/504.2 — the turn-based draw
		// does not use the stack and goes first; the trigger goes on
		// the stack when priority arrives, which is next.
		// CR 805.4d: one event per active player (team_step_events.go).
		g.emitStepEventForActiveTeamLocked(EventBeginDrawStep)
	case StepFirstStrikeDamage:
		// CR 510.4: the first combat damage step's turn-based action.
		// It grants priority like any other step, so there is no
		// auto-advance — the triggers this damage causes go on the
		// stack at the boundary resolveFirstStrikeCombatDamageLocked
		// runs, and the active player gets to respond before the
		// second step's damage is dealt (CR 510.3).
		g.resolveFirstStrikeCombatDamageLocked()
	case StepCombatDamage:
		g.resolveCombatDamageLocked()
	case StepLastStrikeDamage:
		// S8-17: the last-strike step's turn-based action; it grants
		// priority like the other combat damage steps.
		g.resolveLastStrikeCombatDamageLocked()
	case StepCleanup:
		// CR 402.2: build the discard-pending map for any player
		// over their per-player MaxHandSize. The cursor pauses at
		// cleanup until every entry is drained via discard_selection
		// (S13.4 — the interactive discard pathway).
		g.populateDiscardPendingLocked()
		// CR 514.2: marked damage is removed and "until end of turn"
		// and "this turn" effects end, second: once nobody owes a
		// discard, so the exit below runs the sweep. The sweep is its
		// own function (rotation.go) because a turn that ends early —
		// its active player left the game, or the sandbox pass_turn
		// verb — ends through the same code (ADR 0059 Decision 6, #766).
		//
		// CR 514.3 / 514.3a: the turn ends here — unless a state-based
		// action fired or a trigger is waiting, in which case the
		// active player gets priority in this step and another cleanup
		// step follows. The cursor also sits here, with
		// PriorityHolder=NoPriority, while any player owes a discard;
		// DiscardSelection calls the same exit once the pending map
		// drains. One exit, one decision — see cleanup.go (#661).
		g.exitCleanupStepLocked()
	}
}

// startingPlayerCountLocked reports how many players the game began
// with — the number CR 103.8 keys the turn-1 skip-draw rule off.
//
// Eliminated players deliberately still count. The rule is about the
// game's player count at the start ("a two-player game", CR 103.8a vs
// "all other multiplayer games", CR 103.8c), not about who is still
// alive when the draw step arrives; a concession on turn 1 does not
// retroactively turn a three-player game into a two-player one. Seats
// are only ever added or removed in StateLobby (RemovePlayer refuses
// once the game is active, and a player leaves an active game by
// conceding), so the live seat count still is the count at Start.
//
// Caller must hold g.mu.
func (g *Game) startingPlayerCountLocked() int {
	n := 0
	for _, p := range g.Seats {
		if p != nil {
			n++
		}
	}
	return n
}

// populateDiscardPendingLocked records an over-max discard count
// for the ACTIVE player only when their hand exceeds their
// MaxHandSize. Per CR 514.1 — cleanup-step discard is a turn-based
// action performed only by the active player, not the whole table.
// Eliminated player or NoMaxHandSize (-1) skips the check.
// Caller must hold g.mu.
func (g *Game) populateDiscardPendingLocked() {
	g.DiscardPending = nil
	if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
		return
	}
	p := g.Seats[g.Turn.ActiveSeat]
	if p == nil || p.Eliminated {
		return
	}
	if over := g.cleanupDiscardOwedLocked(p); over > 0 {
		g.DiscardPending = map[uuid.UUID]int{p.ID: over}
	}
	// CR 805.4 (ADR 0248 §7): each player on the active team is an
	// active player, and discards to their own maximum (CR 514.1).
	for _, q := range g.activeTeammatesLocked() {
		if qover := g.cleanupDiscardOwedLocked(q); qover > 0 {
			if g.DiscardPending == nil {
				g.DiscardPending = map[uuid.UUID]int{}
			}
			g.DiscardPending[q.ID] = qover
		}
	}
}

// CurrentState returns the game's lifecycle state under the read
// lock. Out-of-package pre-checks (lobby join / start / replay
// gating) must use this instead of reading State directly — WS
// actions mutate State under the write lock (e.g. a concede flips it
// to StateEnded), so an unlocked read races.
func (g *Game) CurrentState() State {
	g.mu.RLock()
	defer g.mu.RUnlock()
	// ADR 0222 §3: a table between two games of a match is in play to
	// everything outside the engine: its lobby row stays active, its
	// bot runners stay up, and it ends once, when the match does.
	// SideboardingOpen tells the two apart.
	if g.State == StateBetweenGames {
		return StateActive
	}
	return g.State
}

// WinnerSeat returns the seat of the winner of an ended game, read
// from Game.Outcome (ADR 0057 Decision 5) — which is what makes an
// effect win, where several seats are still standing, name the right
// player. ok is false while the game is not over, for a draw, and for
// an ended game with no single survivor. Read by the lobby to fill
// games.winner_seat (ADR 0051 decision 4).
//
// A game ended with no Outcome — End(), or a snapshot written before
// the engine recorded one — falls back to the one seat left standing,
// which is how the winner was derived before ADR 0057.
func (g *Game) WinnerSeat() (seat int, ok bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.State != StateEnded {
		return 0, false
	}
	// ADR 0222 §3: a finished best-of-three's winner is the match's,
	// who need not have won its last game.
	if kind, winner, ok := g.matchResultLocked(); ok {
		if p := g.playerByIDLocked(winner); kind == OutcomeWin && p != nil {
			return p.Seat, true
		}
		return 0, false
	}
	if g.Outcome != nil {
		if g.Outcome.Kind != OutcomeWin {
			return 0, false
		}
		if p := g.playerByIDLocked(g.Outcome.Winner); p != nil {
			return p.Seat, true
		}
		return 0, false
	}
	found := -1
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if found >= 0 {
			return 0, false
		}
		found = p.Seat
	}
	if found < 0 {
		return 0, false
	}
	return found, true
}

// TableGlance is what the lobby's table list shows of a game in play
// (ADR 0158 §1 item 4): the turn number and each seat's life total.
// Both are public at the table, so nothing here is filtered.
type TableGlance struct {
	// Turn is the game view's turn.number (Turn.Round): the number the
	// board shows, which every seat has reached.
	Turn int
	// Life is each seated player's life total, by player ID.
	Life map[uuid.UUID]int
}

// Glance reads TableGlance under the game's read lock. ok is false
// unless the game is active: a game in the lobby or ended has no turn
// worth showing. The caller may hold the lobby's lock (the lobby always
// takes its own lock before a game's, never the other way round).
func (g *Game) Glance() (TableGlance, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.State != StateActive {
		return TableGlance{}, false
	}
	out := TableGlance{Turn: g.Turn.Round, Life: make(map[uuid.UUID]int, len(g.Seats))}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		out.Life[p.ID] = p.Life
	}
	return out, true
}

// ActivePlayer returns the player whose turn it currently is, or nil
// if the game has not yet started.
func (g *Game) ActivePlayer() *Player {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.State != StateActive || len(g.Seats) == 0 {
		return nil
	}
	return g.Seats[g.Turn.ActiveSeat]
}

// PlayerByID looks up a seated player by ID. Returns nil if no player
// with that ID is seated.
func (g *Game) PlayerByID(id uuid.UUID) *Player {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.playerByIDLocked(id)
}

// PlayerNameByID returns the Name of the seat with this ID, read under
// the game's read lock, and false when no seat has it. Unlike reading
// Name off PlayerByID's pointer, it cannot race a write to the seat
// (AnonymisePlayer) or an undo's RestoreFrom (#10107).
func (g *Game) PlayerNameByID(id uuid.UUID) (string, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	p := g.playerByIDLocked(id)
	if p == nil {
		return "", false
	}
	return p.Name, true
}

// ControllerOfCard returns the current controller of the card with the
// given instance ID, scanning every zone (battlefield, stack, exile,
// and each player's library / hand / graveyard / command). The second
// return is false when no zone holds the card.
//
// This exists so the actions package can authorize card-instance-
// scoped actions (tap, move_card, add_counter, etc.) by caller without
// reaching into Game internals or holding a write lock — it takes its
// own read lock and the result is a value copy.
func (g *Game) ControllerOfCard(instanceID uuid.UUID) (uuid.UUID, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.ControllerOfCardForEffect(instanceID)
}

// ControllerOfCardForEffect is ControllerOfCard for a caller that
// already holds g.mu (the legal enumerator, #6716).
//
// Only a permanent and a spell have a controller; of any other card the
// answer is its owner (CR 108.4, CR 108.4a). Card.Controller off the
// battlefield still names whoever controlled the permanent it was.
func (g *Game) ControllerOfCardForEffect(instanceID uuid.UUID) (uuid.UUID, bool) {
	z, pos := g.locateCardLocked(instanceID)
	if z == nil {
		return uuid.Nil, false
	}
	c := &z.Cards[pos]
	switch z.Kind {
	case ZoneHand, ZoneLibrary, ZoneGraveyard, ZoneExile, ZoneCommand:
		if c.Owner != uuid.Nil {
			return c.Owner, true
		}
	}
	return c.Controller, true
}

// playerByIDLocked is the unlocked variant of PlayerByID. The caller
// must already hold g.mu (read or write).
func (g *Game) playerByIDLocked(id uuid.UUID) *Player {
	for _, p := range g.Seats {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// WithWriteLock runs fn while holding the game's write lock. Used
// by callers (e.g. the room's Undo path) that need to perform a
// multi-field state replacement atomically without exposing every
// individual mutator. The callback may freely mutate exported fields
// of g; no other Apply / Snapshot can interleave.
func (g *Game) WithWriteLock(fn func()) {
	g.mu.Lock()
	defer g.mu.Unlock()
	fn()
}

// ReadSnapshot runs fn while holding a read lock on the game. The
// callback gets to read any exported field of g consistently — no
// other mutations can interleave. Callers MUST NOT mutate the game
// inside fn; use the exported mutation methods (which take a write
// lock) for that.
//
// S16: ReadSnapshot opportunistically resolves any stale layer-
// system recompute before invoking fn so the projection sees the
// current effective characteristics. The fast path — two atomic
// loads under the read lock — is what almost every broadcast hits,
// because every layer-version bump happens under the WRITE lock and
// most mutators recompute before they release it.
//
// When the cache IS stale the recompute cannot run here, because a
// recompute is a write: it reassigns Card.effective on every
// battlefield card, and since the S24 layer-2 control change it also
// writes Card.Controller (plus the CR 302.6 / 506.4 consequences) on
// any permanent whose controller just moved. A sync.RWMutex read
// lock is shared, so doing that under it races every other read-lock
// holder — `Game.AutoTapForCostExcluding` from the lobby's /autotap
// handler and `Game.ControllerOfCard` from the actions package both
// read Card.Controller off the battlefield on their own goroutines.
// So we drop the read lock, retake it in write mode for the
// recompute alone, and then re-enter read mode.
//
// The loop re-checks rather than assuming: a mutation can land in
// the gap between releasing the write lock and retaking the read
// lock, and fn() must see fresh layers. Each extra iteration costs
// one intervening mutation, so it terminates for the same reason the
// engine makes progress at all.
//
// This exists so that the protocol package can build a wire-format
// view of the game without the game package depending on the protocol
// package (which would be a circular import, since protocol views are
// built from game types).
func (g *Game) ReadSnapshot(fn func()) {
	g.rlockFresh()
	defer g.mu.RUnlock()
	fn()
}

// ReadSnapshotGen is ReadSnapshot for a reader that keeps what it reads
// (#3615): fn is also handed the game's write generation, a count that
// changes whenever anything may have written the game (every write lock
// bumps it, the layer refresh above included). The same generation on
// two reads of the same *Game means the same state, so a projection
// built at one is the projection of the other — except for a clause
// that reads the wall clock itself, which ViewTimeDependentLocked names.
func (g *Game) ReadSnapshotGen(fn func(gen uint64)) {
	g.rlockFresh()
	defer g.mu.RUnlock()
	fn(g.mu.gen.Load())
}

// ReadGenLocked is the game's write generation for a caller holding
// g's READ lock, with ok true (#3615, perf3). While a read lock is held
// no writer can run, so the generation names the state the caller is
// reading: two read-locked readers that see the same generation read
// the same state, as ReadSnapshotGen's readers do. Under the WRITE lock
// ok is false: the writer may still change the state without the
// generation moving, so nothing may be kept by it.
//
// Caller must hold g.mu (read or write).
func (g *Game) ReadGenLocked() (gen uint64, ok bool) {
	if g.mu.writeHeld() {
		return 0, false
	}
	return g.mu.gen.Load(), true
}

// ViewTimeDependentLocked reports whether a projection of g depends on
// the wall clock as well as on g's state: a running real-time timer
// (S8-20) shows the time it has left. A reader keeping a projection by
// ReadSnapshotGen's generation rebuilds it while this is true.
//
// Caller must hold g.mu.
func (g *Game) ViewTimeDependentLocked() bool {
	return len(g.WallTimers) > 0
}

// rlockFresh takes the read lock with the layers, the library-top watch
// and the calendar hour current: ReadSnapshot's loop, above. The caller
// unlocks. A panic in here (a layer pass runs card code) leaves no lock
// held (#7507): one that did would hang every later reader of this
// table, and the lobby with it, which is worse than the panic.
func (g *Game) rlockFresh() {
	g.mu.RLock()
	held := true
	defer func() {
		if held {
			g.mu.RUnlock()
		}
	}()
	for g.staleUnderReadLock() {
		held = false
		g.mu.RUnlock()
		g.recomputeLayersIfStale()
		g.mu.RLock()
		held = true
	}
	held = false // the caller's to release now
}

func (g *Game) staleUnderReadLock() bool {
	return g.layerVersion.Load() != g.lastResolvedVersion.Load() || g.libraryTopMovedLocked() || g.calendarHourMovedLocked()
}

func (g *Game) recomputeLayersIfStale() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.RecomputeLayersIfStaleLocked()
}

// Snapshot returns a shallow copy of the top-level game state suitable
// for logging or diffing. Slices and maps are aliased, so a Snapshot
// is a read-only view and must not be mutated. For wire-format
// snapshots, use protocol.ViewOfGame instead.
func (g *Game) Snapshot() Game {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return Game{
		ID:          g.ID,
		CreatedAt:   g.CreatedAt,
		State:       g.State,
		Seats:       g.Seats,
		Battlefield: g.Battlefield,
		Stack:       g.Stack,
		Exile:       g.Exile,
		Turn:        g.Turn,
	}
}
