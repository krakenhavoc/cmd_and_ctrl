package protocol

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// view.go holds the wire-format projection of the server's
// authoritative game state. These types are what clients see; they
// are decoupled from the internal game package types so that the
// domain model can evolve without breaking the wire.
//
// The conversion functions (ViewOfGame, viewOfPlayer, etc.) are the
// single place where internal representation maps to the wire. When
// the game package grows new fields, they do NOT automatically show
// up on the wire until this file adds them — which is exactly the
// kind of explicit boundary we want.

// GameView is the complete JSON-serialisable snapshot of a Game.
type GameView struct {
	ID          string       `json:"id"`
	State       string       `json:"state"`
	Seats       []PlayerView `json:"seats"`
	Battlefield ZoneView     `json:"battlefield"`
	Stack       ZoneView     `json:"stack"`
	Exile       ZoneView     `json:"exile"`
	// PhasedOut is the CR 702.26 phased-out permanents (#1199,
	// ADR 0084). A shared, owner-less, public zone beside the other
	// three.
	//
	// They are a SEPARATE ZONE rather than battlefield entries
	// carrying a flag, and that is load-bearing in two directions.
	// stampNoUntap and stampCombatTargets index
	// view.Battlefield.Cards[i] positionally against
	// g.Battlefield.Cards[i], so merging would desynchronise every
	// positional stamp. And internal/aiseat never touches game.Game —
	// its sixteen battlefield walks are over this view — so a zone the
	// bot does not read is a bot that cannot count a phased-out
	// creature as a blocker, with nothing to teach and nothing to
	// forget. The same argument ADR 0084 Decision 1 makes for the
	// engine, one layer up.
	PhasedOut ZoneView `json:"phased_out"`
	Turn      TurnView `json:"turn"`
	// MulligansOpen reflects Game.MulligansOpen — true between Start
	// and the moment all seated players have committed to their
	// opening hand via the keep_hand action. Clients render the
	// keep / mulligan dialog while open. Added in S08.
	MulligansOpen bool `json:"mulligans_open"`
	// Monarch is the player ID currently designated as the monarch,
	// or empty string if no monarch is set. Since #375 the engine
	// moves this itself: CR 725.2's two inherent triggered abilities
	// (the end-step draw, and the transfer to whoever deals combat
	// damage to the monarch) are enforced server-side, so a client
	// that renders this field renders a crown that moves on its own.
	// Added in S10.
	Monarch string `json:"monarch,omitempty"`
	// Initiative is the player ID currently holding the initiative
	// (BG3 mechanic), or empty if unassigned. Same sandbox posture as
	// Monarch. Added in S10.
	Initiative string `json:"initiative,omitempty"`
	// DayNight is the game's day/night designation (CR 731, ADR 0132):
	// "day" or "night", omitted while the game has neither. Public and
	// identical for every viewer — it belongs to the game, not to a
	// seat. The client shows it beside the turn line.
	DayNight string `json:"day_night,omitempty"`
	// Promises is the per-pair "I owe you" token tally as
	// "{from}->{to}" string keys → count. Zero entries are dropped on
	// the wire so the map stays small. Added in S10.
	Promises map[string]int `json:"promises,omitempty"`
	// Vote is the currently open vote (council's dilemma /
	// politics), or nil when no vote is in progress. Added in S10.
	Vote *VoteView `json:"vote,omitempty"`
	// UndoLimit is the per-player per-turn undo budget. Drives the
	// client's "undos remaining" indicator. Added in S11.
	//
	// Kept for wire compatibility since ADR 0075: it mirrors
	// Settings.UndoLimit, and -1 (game.UndoUnlimited) means no budget.
	// No omitempty any more: 0 is a real limit ("no undos") since the
	// Start-time rewrite of 0 to the default was removed, and a client
	// reading an absent key falls back to 1.
	UndoLimit int `json:"undo_limit"`
	// Settings is the table's configuration (ADR 0075 §2.2). Public on
	// purpose — every viewer, spectators included, sees the same
	// object, because undo rules and the spawn switch are things the
	// other players should be able to see. Added in S35 (#1032).
	Settings *TableSettingsView `json:"settings,omitempty"`
	// Voice is the table's Discord voice room (ADR 0159 §6), stamped by
	// the room and reduced per viewer by FilterViewFor. Nil when the
	// feature is off on this server.
	Voice *VoiceView `json:"voice,omitempty"`
	// Rematch is the host's rematch offer on an ended table (#3285, ADR
	// 0164), stamped by the room and reduced per viewer by FilterViewFor.
	// Nil until a rematch is offered.
	Rematch *RematchView `json:"rematch,omitempty"`
	// RematchUnavailable is true when the server no longer keeps the
	// decks a rematch needs (a table restored after a restart, or one that
	// ended long ago), so an offer would only be refused (#9637).
	RematchUnavailable bool `json:"rematch_unavailable,omitempty"`
	// IdleCloseAt is when the server will close this started game for
	// having had no human move (ADR 0211 §6), RFC 3339 UTC, stamped by
	// the room from the lobby's warning. Omitted until the game is
	// warned, and cleared by the next human move. Public and identical
	// for every viewer: the table shows it as a one-line notice.
	IdleCloseAt string `json:"idle_close_at,omitempty"`
	// StackPositions is where each seat dragged the stack panel (#3429,
	// ADR 0176), keyed by seat id, stamped by the room. FilterViewFor
	// keeps only the viewer's own entry; a spectator gets none.
	StackPositions map[string]StackPositionView `json:"stack_positions,omitempty"`
	// StartingSeat is the seat index that took the first turn. Used
	// by the server to enforce the CR 103.8a turn-1 skip-draw rule
	// (two-player games only — CR 103.8c);
	// surfaced on the wire so spectators / reconnects can render
	// "first player" UI affordances. Pre-S13 replays decode as 0,
	// which matches the only seat games started on before this field
	// existed. Added in S13.
	StartingSeat int `json:"starting_seat"`
	// OpeningRoll is the open opening roll (ADR 0121 §3): its rounds of
	// d20s and, once one leader remains, the chooser. Present only
	// while the roll is open; a client ignores StartingSeat meanwhile
	// (it reads 0). Public and identical for every viewer.
	OpeningRoll *OpeningRollView `json:"opening_roll,omitempty"`
	// Planechase is a Planechase table's planar state (CR 901, ADR 0216
	// §9). Absent when the table is not playing Planechase. Public and
	// identical for every viewer: the command zone is public, and the
	// planar deck's cards are on nobody's wire, only its size.
	Planechase *PlanechaseView `json:"planechase,omitempty"`
	// Archenemy is an Archenemy table's scheme state (CR 904, ADR 0231
	// §7). Absent at every other table. Public: the face-up schemes are in
	// the command zone, and the scheme deck's cards are on nobody's wire,
	// only its size.
	Archenemy *ArchenemyView `json:"archenemy,omitempty"`
	// Teams is a Two-Headed Giant table's teams and their shared totals
	// (CR 810, ADR 0248 §6, team_view.go). Absent at a table without
	// teams. Public.
	Teams []TeamView `json:"teams,omitempty"`
	// Match is the table's match (ADR 0222 §3, match_view.go): its
	// score and, between two of its games, the sideboarding window.
	// Absent at a table with no match, which is every Commander table.
	// While match.sideboarding is present, state is "active" (the
	// table is in play), the board is the finished game's, outcome is
	// absent and no game action is legal.
	Match *MatchView `json:"match,omitempty"`
	// NoCommanders is true when no seat brought a commander (ADR 0222
	// slice 1), which is when the client hides its commander UI: the
	// command zone tile, the commander damage grid and the commander
	// damage setting. It reads the cards, not the format, and is
	// omitted at every table with a commander, so a Commander table's
	// view is unchanged.
	NoCommanders bool `json:"no_commanders,omitempty"`
	// StackItems is the announce-time metadata for every item
	// currently on the stack — caster, target list, modes, X,
	// distribution, hold-priority, split-second flags. Indexed in
	// stack order (bottom..top); the corresponding card (for spell
	// items) lives in the existing `stack` ZoneView. The dual
	// representation keeps existing zone plumbing intact while the
	// new cast/resolve UI reads StackItems for its rendering. Empty
	// when the stack is empty. Added in S13.1.
	StackItems []StackItemView `json:"stack_items,omitempty"`
	// PendingTriggers is the APNAP-ordered queue of triggered
	// abilities waiting to hit the stack (CR 603.3b): the active
	// player's first, then each other player's in turn order, the
	// order the drain puts them on the stack, each player's own in
	// the order they triggered (#7990). Drained on next priority-grant
	// boundary. Empty when no triggers are pending. Added in S13.1.
	PendingTriggers []StackItemView `json:"pending_triggers,omitempty"`
	// DelayedTriggers is the queue of CR 603.7 delayed triggered
	// abilities still owed — "at the beginning of the next end step,
	// return that card to the battlefield". Public information: the
	// ability was announced when its source resolved, and the cards
	// it names sit in the shared exile zone, so no per-viewer
	// redaction applies. Empty when nothing is pending. Added in
	// S22.
	DelayedTriggers []DelayedTriggerView `json:"delayed_triggers,omitempty"`
	// SplitSecondActive mirrors `Game.SplitSecondActive` — true
	// while any item with split second is on the stack (CR 702.61).
	// Drives the client's "no responses allowed" UI gating. Added
	// in S13.1.
	SplitSecondActive bool `json:"split_second_active,omitempty"`
	// DamageCantBePrevented lists the live "damage can't be prevented
	// this turn" grants by their source's name (Skullcrack, Stomp; CR
	// 615.12, ADR 0107 §5 decision 5), oldest first — the game banner's
	// line. Public: it changes what every Fog at the table does. Empty
	// on nearly every turn. Battlefield statics ("Damage can't be
	// prevented" on Leyline of Punishment) are not listed; the
	// permanent is on the table for everyone to read.
	DamageCantBePrevented []string `json:"damage_cant_be_prevented,omitempty"`
	// ExileIfCreaturesDie lists the live "if a creature would die this
	// turn, exile it instead" effects over a live set by their source's
	// name (Flaying Tendrils, Malicious Eclipse; ADR 0108 §1 decision 6),
	// oldest first — the game banner's line. Public. One pinned to a
	// single creature is that creature's chip instead
	// (CardView.ExiledIfItDies).
	ExileIfCreaturesDie []string `json:"exile_if_creatures_die,omitempty"`
	// DamageShields lists the live "prevent all damage a source of your
	// choice would deal this turn" shields and their charged siblings
	// (ADR 0108 §7), oldest first, as "<card> (<source>)" with "— N
	// left" on a charged one — the game banner's line. Public: the
	// chosen source is announced as the shield is made. Empty on nearly
	// every turn.
	DamageShields []string `json:"damage_shields,omitempty"`
	// PlayerShields is what the shields that prevent ALL damage, or all
	// combat damage, that would be dealt to a player this turn from any
	// source decide (#7728): the protected player's id ("" for every
	// player, a cast Fog) and whether only combat damage is prevented.
	// DamageShields is the banner's text; this is for a seat that has to
	// know whether the damage pointed at it is already prevented
	// (Selfless Squire). A shield against one source, a charged one or
	// one on permanents is not here. Public, oldest first.
	PlayerShields []PlayerShieldView `json:"player_shields,omitempty"`
	// DamageMultipliers is one line per live "it deals double (triple)
	// that damage instead" effect a resolved spell or ability made (ADR
	// 0108 §3 decision 4), oldest first — the game banner's lines:
	// "Alice's sources deal double damage this turn — Insult". Public.
	// Battlefield statics that say the same (Furnace of Rath) are not
	// listed.
	DamageMultipliers []string `json:"damage_multipliers,omitempty"`
	// DamageRedirections is one line per live "that damage is dealt to
	// <something> instead" effect a resolved spell or ability made (ADR
	// 0108 §9), oldest first — the game banner's lines: "Damage to Alice
	// from Goblin Guide is dealt to Beacon of Destiny instead, the next
	// time — Beacon of Destiny". Public: the source and the destination
	// are announced as the effect is made. Battlefield statics that say
	// the same (Pariah) are not listed.
	DamageRedirections []string `json:"damage_redirections,omitempty"`
	// AttackDirections is one row per live "each player may attack only
	// the nearest opponent in the chosen direction and planeswalkers
	// controlled by that opponent" rule (ADR 0206, #4211): a Pramikon,
	// Sky Rampart that chose, or Teyo, Geometric Tactician's −2 until
	// its controller's next turn. The table shows each as a chip beside
	// the turn line. Public and identical for every viewer; omitted when
	// no such rule is in force, which is nearly always.
	AttackDirections []AttackDirectionView `json:"attack_directions,omitempty"`
	// GraveyardTargetBans is one line per live static that stops cards
	// in graveyards being targeted (ADR 0109 §6, #1885; CR 601.2c),
	// worded for the graveyard viewer's banner: the printed clause and
	// the card that prints it — "Cards in graveyards can't be the targets
	// of spells or abilities. — Ground Seal". It names the clause, not a
	// verdict: Tomik's applies only to land cards and only to his
	// opponents' spells, and its line says so in his words. The legal
	// target sets already leave out every card a restriction refuses.
	// Public and identical for every viewer.
	GraveyardTargetBans []string `json:"graveyard_target_bans,omitempty"`
	// DiscardPending is the cleanup-step pause map (S13.4): keys
	// are player UUID strings, values are the count each player
	// must discard. Drives the client's discard-prompt modal.
	// Empty when nobody owes discard. Added in S13.4.
	DiscardPending map[string]int `json:"discard_pending,omitempty"`
	// PendingChoices is the S14 generic "someone needs to pick"
	// queue. Populated by effect cards that defer a decision
	// (Thoughtseize-style where the caster picks from the
	// target's revealed hand). Each entry has an ID, the chooser,
	// the discarder / source-zone owner, the count, a reason
	// label, and the candidate cards (redacted per viewer so
	// every client sees what its viewer is legally allowed to).
	// Drained by resolve_choice actions. Added in S14 sub-PR 5.
	PendingChoices []PendingChoiceView `json:"pending_choices,omitempty"`
	// TriggerTurns is whose triggered abilities are being announced now
	// and whose wait for them (#7468, CR 101.4b). Only while someone waits.
	TriggerTurns *TriggerTurnsView `json:"trigger_turns,omitempty"`
	// PlayerControls is who is making whose decisions right now (CR
	// 723, ADR 0166): Word of Command's controller while its forced play
	// happens and while the spell it forced resolves. FilterViewFor
	// shows a controller every card the player they control can see
	// (CR 723.4).
	PlayerControls []PlayerControlView `json:"player_controls,omitempty"`
	// ScheduledPlayerControls is every turn-long control still waiting
	// for the controlled player's next turn (ADR 0167 §8): Emrakul, the
	// Promised End's "during that player's next turn". Public, and it
	// grants no visibility; the turn strip and the controlled player's
	// warning read it.
	ScheduledPlayerControls []ScheduledPlayerControlView `json:"scheduled_player_controls,omitempty"`
	// DeclarationControls is every "you choose which creatures attack /
	// block" effect this turn (#4154, Master Warcraft), oldest first.
	// Public: the whole table can see who is choosing.
	DeclarationControls []DeclarationControlView `json:"declaration_controls,omitempty"`
	// AttackHandoff is this combat's attack declaration under one
	// (#4154): who chose the attackers, and whether the active player
	// is choosing their targets. Public.
	AttackHandoff *AttackHandoffView `json:"attack_handoff,omitempty"`
	// LegalMoves is the closed list of things the VIEWER'S OWN seat
	// may do right now, straight out of internal/legal. Empty
	// whenever that seat owes no decision — which is most frames,
	// because the enumerator returns nothing for a seat that holds
	// neither priority nor a pending choice nor a combat
	// declaration.
	//
	// OWN SEAT ONLY, and that is a hard rule rather than a
	// nicety: an opponent's move list names the cards in their hand
	// they could cast, which is the whole of hidden information.
	// The field is therefore never populated by ViewOfGame — it is
	// projected out of the unexported legalBySeat map by
	// FilterViewFor, the same shape the knowers map uses, so the
	// unfiltered view that goes to the crash dump and the replay log
	// carries no seat's moves at all. Added in S31 sub-PR 2.
	LegalMoves []LegalMoveView `json:"legal_moves,omitempty"`
	// LegalMovesTruncated is true when capLegalMoves dropped anything
	// from LegalMoves — the list on this frame is then one move per
	// (source, kind, targets_stack, has_targets, interacts,
	// combat_interacts, combat_defender_only, value_only, answers_now)
	// rather than every move
	// (ADR 0122 §6.1). Absent otherwise. A seat that needs the rest sends a
	// legal_moves_request (docs/protocol.md). OWN SEAT ONLY, projected
	// out of legalTruncatedBySeat exactly as LegalMoves is.
	LegalMovesTruncated bool `json:"legal_moves_truncated,omitempty"`
	// LegalPromptCuts is the enumerator's cut report for the prompts in
	// LegalMoves (ADR 0122 §6.2, #4765): each count cap that left
	// answers to a pending choice, or to the cleanup discard, out of the
	// list, with the choice and, for a prompt a card raised, the card. A
	// card's own cuts ride its LegalActions entry instead, but a frame
	// whose only moves answer a prompt has no digest, so these ride here,
	// on every frame and whatever the 48-move cap did. Absent when no
	// prompt was cut, which is nearly every frame. OWN SEAT ONLY,
	// projected out of legalPromptCutsBySeat exactly as LegalMoves is.
	LegalPromptCuts []LegalCutView `json:"legal_prompt_cuts,omitempty"`
	// LegalActions is a per-card digest of the same enumeration
	// (ADR 0105 §1, #1789): for each card the viewer's seat may do
	// something with, which kinds of move, which ability rows (by
	// ADR 0093 ref), which zones and faces it may be cast from, and
	// whom it may attack or block. Built from the UNCAPPED list,
	// before capLegalMoves degrades it, so it stays exact down to the
	// ability row on a board past legalMovesWireCap. It is what the
	// client's legal-action highlights read.
	//
	// OWN SEAT ONLY, by the same construction as LegalMoves: it is
	// projected out of the unexported legalActionsBySeat map by
	// FilterViewFor, so the unfiltered view, the admin, spectators and
	// every other seat carry none. It reveals nothing LegalMoves does
	// not already hand the same viewer. Absent whenever the seat owes
	// no decision, so a quiet frame costs 0 bytes.
	LegalActions *LegalActionsView `json:"legal_actions,omitempty"`
	// ControlledLegalActions is the same digest for each seat whose
	// turn the viewer is playing (ADR 0167 §7, §9), keyed by that seat's
	// player ID: the moves in LegalMoves whose `player` is that seat.
	// LegalActions keeps the viewer's own moves only. Projected out of
	// controlledLegalActionsBySeat exactly as LegalActions is, so only
	// the controller ever carries it.
	ControlledLegalActions map[string]*LegalActionsView `json:"controlled_legal_actions,omitempty"`
	// legalBySeat is the per-seat enumeration, keyed by player UUID
	// string. Unexported, so encoding/json never writes it: the only
	// way a move list reaches a client is through FilterViewFor
	// picking out that client's own key. Cleared by construction on
	// every filtered copy, which keeps repeated FilterViewFor calls
	// idempotent.
	legalBySeat map[string][]LegalMoveView
	// legalActionsBySeat is the per-seat LegalActions digest, keyed
	// and projected exactly as legalBySeat is.
	legalActionsBySeat map[string]*LegalActionsView
	// legalTruncatedBySeat names the seats whose wire list
	// capLegalMoves degraded, keyed and projected as legalBySeat is.
	legalTruncatedBySeat map[string]bool
	// legalPromptCutsBySeat is LegalPromptCuts per viewer seat, keyed
	// and projected as legalBySeat is.
	legalPromptCutsBySeat map[string][]LegalCutView
	// controlledLegalActionsBySeat is ControlledLegalActions per
	// viewer seat, keyed and projected as legalBySeat is.
	controlledLegalActionsBySeat map[string]map[string]*LegalActionsView
	// Log is the public game log: the last PublicLogMax table-visible
	// events, oldest first. A projection of game.Game.Events, not a
	// stored buffer — see log.go. Every card reference in it goes
	// through the same S13.5 knower redaction as every CardView, in
	// FilterViewFor. Added in S31 sub-PR 0 (ADR 0033 §4).
	Log []LogEvent `json:"log,omitempty"`
	// Reveals is the broadcast reveal window: the cards players have
	// shown the whole table this turn (CR 701.20), oldest first, at
	// most PublicRevealMax of them. The counterpart to the
	// controller-only look-at-cards prompt the scry family rides, and
	// the one field on this view that is identical for every seat —
	// FilterViewFor passes it through untouched, because a reveal one
	// seat could not see would not be a reveal.
	//
	// It carries printed identity and no instance IDs whatsoever, for
	// either the revealed cards or the card that revealed them. See
	// reveal_frame.go for why that is the design rather than an
	// omission. Added in S22.
	Reveals []RevealView `json:"reveals,omitempty"`
	// LoopNotice is the CR 732 loop breaker's flag: set when the
	// engine has seen the same triggered ability resolve
	// game.DefaultLoopThreshold times this turn with no player
	// decision in between, nil otherwise. Its presence is the
	// instruction to every client on the table: stop passing
	// AUTOMATICALLY. Priority still rotates, every pass_priority the
	// server is handed still works, and the loop's trigger is still
	// on the stack — the point is only that a person has to ask for
	// the next iteration. Public, like the stack it describes: a loop
	// is something the whole table can see running. Added for #628
	// (ADR 0055).
	LoopNotice *LoopNoticeView `json:"loop_notice,omitempty"`
	// LoopRecording is a loop a player is demonstrating, has
	// demonstrated, or has proposed (ADR 0193, CR 732.2); absent when
	// there is none. Public, like the loop notice: every seat sees the
	// shortcut being built (CR 732.1a).
	LoopRecording *LoopRecordingView `json:"loop_recording,omitempty"`
	// LoopCycle is a loop the server noticed by itself (ADR 0253,
	// #10139); absent when there is none. Public, like the loop notice.
	LoopCycle *LoopCycleView `json:"loop_cycle,omitempty"`
	// Outcome is the result of an ended game: who won, or a draw, and
	// why (ADR 0057 Decisions 5 and 7). Absent while the game is
	// active and for a table an admin ended with no result. The client
	// reads the winner from here; "the one seat left standing" is
	// only its fallback for a view with no outcome.
	Outcome *OutcomeView `json:"outcome,omitempty"`
}

// LoopNoticeView is the wire shape of game.LoopNotice. Label is the
// repeating ability's stack label, which by catalog convention reads
// "<card> — <what happens>", so a client has the whole banner line
// without resolving Source against the board.
type LoopNoticeView struct {
	Source     string `json:"source,omitempty"`
	Label      string `json:"label"`
	Controller string `json:"controller,omitempty"`
	Count      int    `json:"count"`
	// Mandatory marks CR 732.4's loop: only mandatory actions, and it
	// repeats unchanged. Nobody can be made to break it (CR 732.5), and
	// if every seat passes it round once more the game is a draw
	// (#2506).
	Mandatory bool `json:"mandatory,omitempty"`
}

// viewOfLoopNotice projects the engine's loop notice, or nil.
func viewOfLoopNotice(n *game.LoopNotice) *LoopNoticeView {
	if n == nil {
		return nil
	}
	return &LoopNoticeView{
		Source:     uuidStringOrEmpty(n.Source),
		Label:      n.Label,
		Controller: uuidStringOrEmpty(n.Controller),
		Count:      n.Count,
		Mandatory:  n.Mandatory,
	}
}

// LegalMoveView is one entry of the viewer's legal-move list. It is
// legal.Move verbatim rather than a parallel struct: the
// enumerator's JSON tags ARE the wire contract (ADR 0033 §1 — "the
// same list is what the client consumes"), and a copy here would be
// one more thing to keep in sync for no gain.
type LegalMoveView = legal.Move

// PendingChoiceView is the wire shape of a PendingChoice.
// Serialised per-viewer with Options pre-filtered to the cards
// the viewer is legally allowed to see. Chooser-viewer sees
// revealed cards in full; others see either backs (for
// discard_from_hand targeting an opponent's hand) or the raw
// IDs plus redacted characteristics.
// TurnSkipOrderView is PendingChoiceView.TurnSkipOrder (ADR 0188
// Decision 12).
type TurnSkipOrderView struct {
	// ExtraTurnRef is the extra turn the question is about (an entry of
	// TurnView.ExtraTurns until it is settled).
	ExtraTurnRef int `json:"extra_turn_ref"`
	// SkipSource is the card whose "skip your next turn" answer 0 spends,
	// and SkipSourceName its name as the question was asked.
	SkipSource     string `json:"skip_source,omitempty"`
	SkipSourceName string `json:"skip_source_name,omitempty"`
	// Others names the extra-turn skips that apply, answer 1's effect.
	Others []string `json:"others,omitempty"`
	// Recommended is the recommended answer's index: always 0, "use my
	// skip". Not omitempty: 0 is the value.
	Recommended int `json:"recommended"`
}

type PendingChoiceView struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Chooser string `json:"chooser"`
	// OnBehalfOf is the player who owes the prompt when another player
	// controls them (CR 723.5, ADR 0166): Chooser is then the
	// controller, who answers it. Empty otherwise.
	OnBehalfOf string `json:"on_behalf_of,omitempty"`
	FromPlayer string `json:"from_player"`
	Count      int    `json:"count"`
	Source     string `json:"source,omitempty"`
	Reason     string `json:"reason,omitempty"`
	// BlocksTable is the engine's own answer to "does the table wait for
	// this one?" (Game.ChoicePromptBlocksTable, #8786): while such a
	// prompt is open every pass is refused, so a client greys Pass and
	// says who it is waiting for. A pay_unless asked outside a resolution
	// is the one prompt play goes on around. Public: the prompt and its
	// chooser are on every seat's view already.
	BlocksTable bool `json:"blocks_table,omitempty"`
	// PrivateText marks a prompt whose words name a card in a hidden
	// zone (ADR 0133: an opening-hand action's question names the card
	// in the chooser's hand). The chooser gets source, reason and
	// branch labels; every other viewer gets the prompt, its kind and
	// its chooser — the table has to see who the game is waiting on —
	// with the words replaced by a neutral line.
	PrivateText bool       `json:"private_text,omitempty"`
	Options     []CardView `json:"options,omitempty"`
	// Eligible is, for a discard_from_hand, the instance IDs among
	// Options the chooser may pick (ADR 0116 §7): "you choose a
	// nonland card from it". Options stays the whole revealed hand.
	// Filtered per viewer by the same rule as Options — an ID whose
	// card this viewer did not get is not sent. Absent on a prompt
	// queued before ADR 0116, which means every option.
	Eligible []string `json:"eligible,omitempty"`
	// EligibleLabel names what Eligible holds, the way the card
	// prints it: "nonland card".
	EligibleLabel string `json:"eligible_label,omitempty"`
	// EarlierChoices are the public permanent choices made by prior
	// selectors in an ordered choice run (ADR 0175). The IDs point only
	// at public battlefield objects; names are resolved from each
	// viewer's already-filtered board rather than copied onto this wire
	// payload, so a face-down permanent stays anonymous.
	EarlierChoices []EarlierChoiceView `json:"earlier_choices,omitempty"`
	// PickDestination populates the "revealed_hand_pick" kind (#2115):
	// where the chosen card goes, "discard" or "exile". Exiling it is
	// not a discard.
	PickDestination string `json:"pick_destination,omitempty"`
	// PickFromGraveyard populates the same kind: Options ends with the
	// revealing player's graveyard, every card of which may be chosen
	// ("or a card from their graveyard").
	PickFromGraveyard bool `json:"pick_from_graveyard,omitempty"`
	// ColorOptions populates the S15 "mana_pick" kind: one entry per
	// legal color button the chooser's picker modal should render.
	// Uppercase single-character values ("W", "U", "B", "R", "G",
	// "C"). Absent for non-mana choices. Ordered server-side: the
	// commander's colour identity first, then the rest; only a source
	// whose printed text says "in your commander's color identity"
	// (Command Tower, Arcane Signet) is narrowed to it. Render in the
	// order given. Added in S15 sub-PR 2.
	//
	// A "choose_color" prompt reuses the field, and since #986 it is
	// ordered too — by the prompt's ColorPurpose, through the same
	// legal.OrderColorOptionsLocked the bot seat's move list is built
	// with, so the first button and the first offered move are the
	// same colour. Battlefield counts only, so the order is public and
	// identical for every viewer.
	ColorOptions []string `json:"color_options,omitempty"`

	// ColorAmounts populates a "mana_pick" that adds more than one mana
	// of the picked colour (#742: Gilded Lotus's "three mana of any one
	// color", Nyx Lotus's devotion) — colour letter to amount. A colour
	// missing from the map adds one; absent on every ordinary pick.
	ColorAmounts map[string]int `json:"color_amounts,omitempty"`

	// ColorPurpose populates the "choose_color" kind: what the card
	// asking will DO with the answer — "mana", "benefit", "harm",
	// "filter" or "protect" (game.ColorPurpose). Public information,
	// because it is a reading of the card's own printed text, and
	// carried because CR 105.4 makes all five colours legal so nothing
	// else on the prompt says which one the effect wants. Absent on
	// every other kind. Added by #780.
	ColorPurpose string `json:"color_purpose,omitempty"`

	// ColorMulti marks a "choose_color" prompt that asks for "the color
	// or colors of your choice" (#6146): the answer is a non-empty set of
	// color_options, sent in resolve_choice's `color` as their letters
	// ("WU"). Absent on every other prompt, which takes one letter.
	ColorMulti bool `json:"color_multi,omitempty"`

	// ControlPurpose populates the "entry_controller" kind (ADR 0102):
	// what giving the entering permanent away does to the seat that
	// receives it — "harm" (Captive Audience) or "benefit" (Pendant of
	// Prosperity), game.ControlPurpose — or "tribute" (CR 702.104a,
	// #6251), where nobody is given it and the chosen opponent decides
	// whether to pay its tribute. Public for ColorPurpose's
	// reason: it is a reading of the card's own printed text. The
	// seats themselves ride PickOptions, each with its Player set.
	// Also on an "option_pick" whose options are players ("choose an
	// opponent", #3615): what the rest of the card does to the seat
	// chosen, "harm" (Myrkul's Edict) or "benefit" (Wishclaw
	// Talisman), when the card says; and "attack" on one that asks what
	// a creature put in attacking attacks (#7552), and "defense" on a
	// "secretly choose an opponent" whose card answers that player's
	// attack (#7553; the answer is never on a view). Absent on every
	// other kind.
	ControlPurpose string `json:"control_purpose,omitempty"`

	// AuraPurpose populates the "aura_host" kind (#3309): what the
	// entering Aura does to its host, "benefit" or "harm", from the
	// card's declared Purpose.Aura. Absent when it declares none.
	AuraPurpose string `json:"aura_purpose,omitempty"`

	// TurnSkipOrder populates the "turn_skip_order" kind (ADR 0188
	// Decision 12, CR 616.1): the player who owes "skip your next turn"
	// chooses which skip takes an extra turn another effect would skip
	// too. Answered with `apply`: true uses their own skip (answer 0),
	// false lets the other effect take it (answer 1). Public: the cards
	// are on the battlefield and the debt is on the player's panel.
	// Absent on every other prompt.
	TurnSkipOrder *TurnSkipOrderView `json:"turn_skip_order,omitempty"`

	// EntryKeyword names the entry keyword an "entry_riot",
	// "entry_read_ahead" or "optional_replacement" prompt is asking
	// about — "riot", "unleash" (ADR 0109 §10) or "read ahead" (#2123)
	// — so the client can word the question
	// and a policy can tell unleash's "may" from any other.
	// The entering card rides Source. Absent on every other prompt.
	EntryKeyword string `json:"entry_keyword,omitempty"`

	// TradeFor populates a "trigger_prompt" whose "yes" TRADES the
	// source for the object the trigger is about (ADR 0104): Perplexing
	// Chimera's "you may exchange control of this creature and that
	// spell". The id of that spell, public because it is on the stack.
	// A bot reads it to weigh the trade rather than accept every "you
	// may" it controls. Absent on every other prompt.
	TradeFor string `json:"trade_for,omitempty"`

	// Subject populates a "trigger_prompt" whose question is about one
	// card (game.TriggerOptionalPrompt.ShowSubject, #4877): the creature
	// card Lazav, Dimir Mastermind would become a copy of, so the dialog
	// can show it and several prompts at once can be told apart. An
	// "option_pick" carries it too when the card names the permanent its
	// question is about (game.OptionPickPrompt.Subject, #6715): the
	// creature Liliana of the Dark Realms' −3 pumps or shrinks. It is
	// set only while that card is face up in a public zone (a
	// graveyard, exile, the battlefield or the command zone), so it
	// shows nothing any seat could not already see. Absent on every
	// other prompt, and on one whose card is hidden.
	//
	// #7552: "what does it attack?" (an "option_pick" with purpose
	// "attack", an "entry_attack_target") names the attacker, which is
	// often still in a library or a hand. Its chooser, who has seen that
	// card, is sent it; nobody else is.
	Subject *CardView `json:"subject,omitempty"`

	// privateSubject is an attacker that is not public, held back from
	// the wire. filterPendingChoices makes it the Subject for a chooser
	// who knows the card and drops it for everyone else.
	privateSubject *CardView

	// RetargetItem and RetargetSlot populate a "retarget" prompt (CR
	// 115.7, #1196): the stack item whose target is being changed and
	// which of its targets the prompt asks about (#6764). The item is on
	// the stack, so they show nothing any seat cannot already see. A
	// bot reads them to weigh the new target against the one the item
	// has now. Absent on every other prompt.
	RetargetItem string `json:"retarget_item,omitempty"`
	RetargetSlot int    `json:"retarget_slot,omitempty"`

	// TypeOptions populates the S26 "choose_creature_type" kind: every
	// creature type the engine knows (CR 205.3m), for the picker to
	// filter. Materialised here from game.AllCreatureTypes rather than
	// stored on the PendingChoice, because the legal set is the same
	// for every such prompt and the server can always rebuild it.
	TypeOptions []string `json:"type_options,omitempty"`

	// NameOptions populates the #1210 "choose_card_name" kind: the
	// distinct card names visible in a PUBLIC zone right now — the
	// battlefield, every graveyard, the stack.
	//
	// A SUGGESTION LIST, never a legal set, and that is the whole
	// difference from TypeOptions above. CR 201.2 lets a player name
	// any card name at all, so the client renders this as a filter
	// list beside a free-text box and the server accepts whatever
	// comes back. Public zones only, because this goes to every
	// viewer the prompt reaches and a convenience list is not worth
	// a hidden-information leak.
	NameOptions []string `json:"name_options,omitempty"`
	// CreatureCardName marks a "choose_card_name" prompt whose answer
	// must be the name of a creature card (#6097, Psychic Paper, CR
	// 201.4b-d). The server checks it against the card database and
	// refuses any other name; NameOptions then holds only creature card
	// names, and the chooser may search the rest through
	// GET /games/{id}/creature-names. Absent on every other prompt.
	CreatureCardName bool `json:"creature_card_name,omitempty"`

	// WordVocabulary, WordMin, WordMax and WordExclude populate the S8-35
	// "choose_word" kind (#6479): "artist" (the answer must be an
	// illustrator the card database credits; WordOptions suggests the
	// artists of cards in public zones and the chooser may search the rest
	// through GET /games/{id}/word-options), "set" (S11-04: a Magic set by
	// its label, "War of the Spark (WAR)"; WordOptions suggests the
	// expansion symbols public cards show and the same route searches the
	// rest) or "word" (letters only,
	// WordMin to WordMax letters, 0 meaning no bound). WordExclude are the
	// answers the card rules out. Absent on every other prompt.
	WordVocabulary string   `json:"word_vocabulary,omitempty"`
	WordMin        int      `json:"word_min,omitempty"`
	WordMax        int      `json:"word_max,omitempty"`
	WordExclude    []string `json:"word_exclude,omitempty"`
	WordOptions    []string `json:"word_options,omitempty"`
	// CoveredCard populates a "choose_word" artist prompt that is a guess
	// about a revealed card whose artist credit is covered (Squirrel Farm,
	// S82 gap11 k015, owner answer Q32 (a)): the card as text only, with
	// no image, no artist and no set, so the guesser sees what was
	// revealed and not the credit. Public, like the reveal: every viewer
	// gets it. Absent on every other prompt, and once the card has left
	// the hand.
	CoveredCard *CoveredCardView `json:"covered_card,omitempty"`

	// GuessShown is what a guess prompt shows a chooser who chooses the
	// outcome of their guesses (S82 S11-15, The Fact Checker: "If you
	// would guess a card, instead just choose the outcome you want"): the
	// answer the guess is about, as one sentence. Sent to the chooser
	// alone; absent on every other prompt and for every other viewer.
	GuessShown string `json:"guess_shown,omitempty"`

	// CollectionOptions populates the ADR 0198 "outside_collection" kind:
	// the cards the prompt suggests from the card database, each with
	// no instance_id (none exists yet). A SUGGESTION list: the chooser may
	// search the whole database through the outside-cards route and
	// answer with any card the search returns, by name. ChooseMin /
	// ChooseMax carry the bounds. Sent to the chooser only.
	CollectionOptions []CardView `json:"collection_options,omitempty"`
	// DistinctNames marks an outside-the-game pick whose cards must
	// have different names (#4947: Turtles Forever's outside half,
	// Extrapolate the Impossible's pair), so the picker takes each name
	// once: an "outside_collection" pick from the card database, or
	// (#4962) a "choose_cards" pick over the chooser's sideboard.
	// Derived from the pick's registered rule
	// (game.OutsidePickNamesDiffer, by the prompt's PickThen key, so
	// nothing new is persisted); the server refuses a repeated name
	// either way. Absent on a pick where a name may repeat (Research,
	// Spawnsire of Ulamog: a player may own two copies) and on every
	// other kind. Sent to the chooser only, with the bounds.
	DistinctNames bool `json:"distinct_names,omitempty"`

	// ReplacementOptions populates the S17 "replacement_order" kind:
	// one entry per applicable CR 614 replacement effect the
	// chooser is ordering. The client renders a drag-reorder list
	// with label + source-card context and returns the IDs in the
	// chosen order as an `order []string` payload. Absent for
	// non-replacement choices. Added in S17 sub-PR 2.
	ReplacementOptions []ReplacementOptionView `json:"replacement_options,omitempty"`

	// DamageAssignment populates the S18 "damage_assignment" kind:
	// the attacker's controller assigns combat damage across an
	// ordered blocker list (CR 510.1c). Absent for non-assignment
	// choices. Added in S18 sub-PR 3.
	DamageAssignment *DamageAssignmentView `json:"damage_assignment,omitempty"`

	// DivideShield populates the ADR 0108 §7 "divide_shield" kind: a
	// charged prevention shield the protected player divides among the
	// damage events of one instance (CR 615.7).
	DivideShield *DivideShieldView `json:"divide_shield,omitempty"`

	// TriggerOptions populates the S19 "trigger_order" kind: one
	// entry per pending trigger the chooser is ordering (CR
	// 603.3b), with label + source card for context. The client
	// renders the same reorder list as replacement_order and
	// submits `order []string` of these IDs in RESOLUTION order
	// (first entry resolves first). Added in S19 sub-PR 8.
	TriggerOptions []ReplacementOptionView `json:"trigger_options,omitempty"`
	// TriggerOrderWhy is, on a "trigger_order" prompt, one sentence in
	// the player's terms that says why the game asked rather than
	// ordering the batch itself ("Ajani's Pridemate reacts to life
	// gain."), shown under the heading (#3015). Display text only,
	// built server-side like Reason. Absent when the prompt has no
	// reason, on every other kind, and on a prompt queued before the
	// field existed.
	TriggerOrderWhy string `json:"trigger_order_why,omitempty"`
	// TriggerOrderRemembered is, on a keyed "trigger_order" prompt,
	// whether its chooser has an order remembered for this batch (ADR
	// 0018's eighth amendment, #3016): the "Use this order again"
	// toggle's starting state. Such a prompt is normally answered for
	// the seat, so it is seen only when asked by hand. The chooser's
	// alone, like AutoAnswerKey.
	TriggerOrderRemembered bool `json:"trigger_order_remembered,omitempty"`
	// TriggerOrderSuggested is, on a "trigger_order" prompt, the batch's
	// trigger IDs (TriggerOptions' IDs) in the RESOLUTION order the game
	// suggests (#6689): the order the bot would pick by the same rules
	// (trigger_order_suggest.go), ties kept in the order a batch the game
	// orders itself takes. The client starts the reorder list from it, so
	// one click accepts it. Display only: an answer is validated as any
	// other order. Public, like the options. Absent on every other kind.
	TriggerOrderSuggested []string `json:"trigger_order_suggested,omitempty"`
	// TriggerOrderSuggestedWhy names the rules the suggestion follows
	// ("scry before draws; life gain before life loss"), or is absent
	// when no rule moved a trigger.
	TriggerOrderSuggestedWhy string `json:"trigger_order_suggested_why,omitempty"`
	// ReplacementOrderSuggested is, on a "replacement_order" prompt, every
	// ReplacementOptions ID once, in the order the game suggests applying
	// them (#7556): the best result for the chooser, the player the event
	// affects, worked out on the event's own amount. The client starts the
	// list from it. Display only, and public, like the options. Absent when
	// the game doesn't know every effect or which result is better.
	ReplacementOrderSuggested []string `json:"replacement_order_suggested,omitempty"`
	// ReplacementOrderSuggestedWhy says what that order gets: "least
	// damage: 4 instead of 5". Present whenever the suggestion is.
	ReplacementOrderSuggestedWhy string `json:"replacement_order_suggested_why,omitempty"`

	// PickTarget populates the S20 "pick_target" kind: the legal
	// players / cards a targeted trigger's controller may choose
	// from, computed when the trigger fired. The client enters its
	// board-click targeting flow with this set and answers with
	// resolve_choice {target: {kind, id}}. Added in S20 sub-PR 2.
	PickTarget *LegalTargetsView `json:"pick_target,omitempty"`

	// TriggerDamage is, on a "pick_target" of a trigger that deals "that
	// much damage" to the pick (#9418, Boros Reckoner), how much that is:
	// the damage the triggering event dealt. The damage has been dealt, so
	// every seat has seen it. Absent on every other prompt.
	TriggerDamage int `json:"trigger_damage,omitempty"`

	// NoLegalTarget marks a "trigger_prompt" whose effect has no
	// legal target and will pass without effect if the chooser
	// answers "Yes" (Reclamation Sage with no opponent artifact,
	// Eternal Witness with an empty graveyard, etc.). The client
	// warns the chooser. Absent (false) for prompts with a legal
	// target or no target requirement. Added in S19 follow-up.
	NoLegalTarget bool `json:"no_legal_target,omitempty"`

	// NoGain marks a "trigger_prompt" whose "yes" would leave the
	// chooser no better off as things stand, by its ability's own
	// declaration (ADR 0197 §10, #2731: Arni Brokenbrow's new base power
	// would be no higher than its current one). The client warns; the
	// bot declines. Absent (false) when the ability declares nothing.
	NoGain bool `json:"no_gain,omitempty"`

	// PayCost populates the S19 "pay_unless" kind: the printed cost
	// the chooser is being asked to pay ("{2}"). `{apply: true}`
	// pays, `{apply: false}` declines. Absent for other kinds.
	// Added in S19 sub-PR 6.
	PayCost string `json:"pay_cost,omitempty"`

	// AutoAnswerKey is the key a standing answer to this prompt is
	// filed under (ADR 0127 §2), empty when the prompt cannot take one.
	// AutoAnswerCard and AutoAnswerPrompt are its display copies: the
	// card's name and the question, which the client keeps beside the
	// rule in Settings. AskedByHand says why a prompt that has a rule
	// is asked anyway ("no_mana", "empty_library", "loop", "undone", "controlled").
	// All four are the chooser's alone: FilterViewFor clears them for
	// every other viewer.
	AutoAnswerKey    string `json:"auto_answer_key,omitempty"`
	AutoAnswerCard   string `json:"auto_answer_card,omitempty"`
	AutoAnswerPrompt string `json:"auto_answer_prompt,omitempty"`
	AskedByHand      string `json:"asked_by_hand,omitempty"`
	// PhyrexianSymbols / PhyrexianGranted are the "or 2 life" half of a
	// mana "pay_unless" (ADR 0131 §2): how many symbols of PayCost the
	// CHOOSER could pay with life — a printed {B/P}, or a {B} under
	// K'rrik, Son of Yawgmoth — and how many of those are the grant's.
	// `{apply: true, phyrexian_life: n}` pays n of them with 2 life each
	// and the rest with mana. Both omitted at zero, and for every
	// non-mana payment.
	PhyrexianSymbols int `json:"phyrexian_symbols,omitempty"`
	PhyrexianGranted int `json:"phyrexian_granted,omitempty"`

	// TapCost is the waterbend clause of a "pay_unless" whose payment
	// is a waterbend cost (#1311, "Ward—Waterbend {4}"): the untapped
	// artifacts and creatures the CHOOSER could tap, each paying {1}
	// of PayCost's generic, and Max, how many. The same TapCostView a
	// hand card's convoke / waterbend ships. `{apply: true, tap_ids:
	// [...]}` pays with those taps plus mana for the rest. Absent for
	// every other pay-unless.
	TapCost *TapCostView `json:"tap_cost,omitempty"`

	// PayCards is the non-mana payment of a "pay_unless" (ADR 0108 §5):
	// "Discard a card", "Sacrifice two lands". PayCost carries those
	// words. `{apply: true, card_ids: [...]}` pays with exactly
	// PayCards.Count of PayCards.Options. Options are the chooser's own
	// hand for a discard, so they are sent to the chooser only. Absent
	// for a mana payment.
	PayCards *PayCardsView `json:"pay_cards,omitempty"`

	// PayEnergy is the energy payment of a "pay_unless" (ADR 0129 §3):
	// "you may pay {E}{E}", "sacrifice it unless you pay {E}". PayCost
	// carries the symbols. `{apply: true}` pays when the chooser has
	// that much energy (their seat's `energy`); with less, "Pay" is a
	// decline. A pointer, because paying 0 {E} is a payment too.
	// Absent for every other pay-unless.
	PayEnergy *int `json:"pay_energy,omitempty"`

	// PayLife, PayDamage and PayNothing are the other payments of a
	// "pay_unless" that name nothing (ADR 0150 §3), each answered with
	// `{apply: true}` alone:
	//   - PayLife: pay that much life. With less life than that, or a
	//     life total that can't change, "Pay" is a decline (CR 119.4,
	//     119.8).
	//   - PayDamage: the prompt's source deals that much damage to the
	//     chooser. Always a payment.
	//   - PayNothing: "yes" costs nothing (Distant Memories' "any
	//     opponent may have you put that card into your hand").
	// At most one is present, and none for every other pay-unless.
	PayLife    *int `json:"pay_life,omitempty"`
	PayDamage  *int `json:"pay_damage,omitempty"`
	PayNothing bool `json:"pay_nothing,omitempty"`
	// PayRandomDiscard is a payment that discards that many cards at
	// random from the chooser's hand (#6187, CR 701.9b): the answer is
	// yes or no, and the engine picks the cards. "Yes" is a payment only
	// with that many cards in hand.
	PayRandomDiscard *int `json:"pay_random_discard,omitempty"`

	// PayState is a payment that names nothing and is not mana (#6189):
	// "put three -1/-1 counters on this permanent", "draw a card",
	// "exile the top card of your library". The answer is a plain yes or
	// no; PayCost holds the payment's printed words, and Payable is
	// whether the chooser can make it (CR 118.3) — the client greys
	// "Pay" when it cannot, as it does for a short energy payment.
	// At most one of PayCards / PayEnergy / PayLife / PayDamage /
	// PayNothing / PayState / PayEither is present.
	PayState *PayStateView `json:"pay_state,omitempty"`

	// PayEither is an either payment (ADR 0187 §5): one offer with two
	// or more ways to pay, Worms of the Earth's "sacrifice two lands or
	// have it deal 5 damage to you". Each entry is one branch; the
	// answer names the branch it takes as `pay_option`, its index here,
	// beside `apply: true` and, for a branch that names cards,
	// `card_ids`. PayCost carries the card's words for the whole offer.
	// At most one of PayCards / PayEnergy / PayLife / PayDamage /
	// PayNothing / PayEither is present.
	PayEither []PayOptionView `json:"pay_either,omitempty"`

	// PayAmount populates the "pay_amount" kind (ADR 0129 §3): "you may
	// pay any amount of {E}". The chooser answers `{amount: n}` with
	// min <= n <= max. Absent for other kinds.
	PayAmount *PayAmountView `json:"pay_amount,omitempty"`

	// AcceptLabel / DeclineLabel populate the "confirm" kind: the
	// card's own words for the two branches ("Pay 4 life" / "Put it on
	// top"). Absent means the client renders Yes / No, which is what a
	// prompt that really is a yes/no wants. Added with the chained
	// choice queue (#74).
	AcceptLabel  string `json:"accept_label,omitempty"`
	DeclineLabel string `json:"decline_label,omitempty"`

	// MayCastKeyword names the rule a "may_cast" is asked under —
	// "cascade", "discover", "suspend", "madness" — so the prompt can
	// name it and word what declining does (ADR 0099 §7). A may_cast
	// also carries AcceptLabel / DeclineLabel when the engine named its
	// branches. Absent for an offer that is only its card's text.
	MayCastKeyword string `json:"may_cast_keyword,omitempty"`
	// MustCast marks a resolution_cast prompt whose cast is an
	// instruction: "the player casts it without paying its mana cost if
	// able" (Omen Machine, Wild Evocation; S82 #5458). While a cast is
	// among the legal moves the decline is not; with none, the decline is
	// the only answer. Public, like the prompt's other words.
	MustCast bool `json:"must_cast,omitempty"`
	// MayCastCard is the instance id of the card a "may_cast" offers.
	// The card is in exile face up, so its CardView is already on the
	// wire; this says which one, so the client can show it and, after
	// "Cast it free", start the cast chain on it.
	MayCastCard string `json:"may_cast_card,omitempty"`

	// PlayableFromZone populates the "commander_return" kind (ADR 0115
	// decision 2): whether the commander's owner could cast or play it
	// from the graveyard or exile it is in now (escape, flashback, an
	// adventurer on an adventure, a cast permission), ignoring timing
	// and mana. Computed on every view, never stored. The client says
	// so beside Yes / No, and a bot declines the command zone when it
	// is set.
	//
	// #2390: also set on the "optional_replacement" that is CR 903.9b's
	// commander question when the commander is headed for its owner's
	// HAND, the one destination it can always be cast from (and without
	// the CR 903.8 tax, which only a cast from the command zone pays).
	// Unset when it is headed for a library. Absent on every other kind.
	PlayableFromZone bool `json:"playable_from_zone,omitempty"`

	// Dredge populates an "optional_replacement" that offers a dredge
	// (CR 702.52a, #2127): N, the number of cards the yes mills. The
	// card it returns rides Source, in the chooser's graveyard. A grant
	// that names no card — The Necrobloom's "land cards in your
	// graveyard have dredge 2" — leaves Source empty, and the land is
	// picked after the yes. Computed on every view, never stored. A bot
	// weighs the card and the mill against the draw it replaces (#2390).
	// Absent on every other prompt.
	Dredge int `json:"dredge,omitempty"`

	// RedirectAmount, RedirectFrom and RedirectTo populate an
	// "optional_replacement" that offers a "may" redirection (#2056,
	// Blood of the Martyr's "you may have that damage dealt to you
	// instead"): the damage, the player or permanent it would be dealt
	// to, and the player or permanent the yes deals it to instead. Read
	// off the paused event on every view, never stored. A bot weighs the
	// creature it would save against the life it would pay (#2056).
	// Absent on every other prompt.
	RedirectAmount int    `json:"redirect_amount,omitempty"`
	RedirectFrom   string `json:"redirect_from,omitempty"`
	RedirectTo     string `json:"redirect_to,omitempty"`

	// Devour, DevourDraw and DevourLife populate an "entry_sacrifice"
	// that is CR 702.82a's devour (#2419): N, the +1/+1 counters each
	// creature sacrificed buys the entering creature, and what its own
	// "for each creature it devoured" ability pays per creature (cards
	// drawn, life gained). Computed on every view, never stored. Absent
	// on the fixed-count sacrifice lands that share the kind, and on
	// every other prompt. A bot weighs them against the creatures it
	// would eat.
	Devour     int `json:"devour,omitempty"`
	DevourDraw int `json:"devour_draw,omitempty"`
	DevourLife int `json:"devour_life,omitempty"`
	// DevourX marks devour whose N is the number of creatures devoured
	// (#6267, Thromok the Insatiable): k creatures buy k*k counters, so
	// Devour is absent. Absent on every other prompt.
	DevourX bool `json:"devour_x,omitempty"`

	// LifeCost is mandatory life paid by "pay_unless", or a "confirm" ACCEPT branch
	// (Sylvan Library's 4). Zero for a branch that costs no life.
	// Carried for the same reason legal.MoveCost.Life is (#547): a
	// client — human or bot — holding only this payload would
	// otherwise price "pay 4 life to keep it" like "shuffle your
	// library".
	LifeCost int `json:"life_cost,omitempty"`
	// LifeCostUnpayable marks a mandatory pay-unless life component
	// that the chooser cannot pay, including a life-total lock.
	LifeCostUnpayable bool `json:"life_cost_unpayable,omitempty"`
	// PoisonCost is the poison counters a "confirm" ACCEPT branch gives the
	// chooser (#4613, The Serpent Society's "Ward—Get five poison counters").
	// LifeCost's sibling, carried for the same reason: a client, human or
	// bot, otherwise prices "get five poison counters" like "shuffle". It is
	// always payable, so there is no Unpayable twin; the tenth counter loses
	// the game (CR 704.5c), which a policy reads against the seat's poison.
	PoisonCost int `json:"poison_cost,omitempty"`
	// DeclineEndsLoop marks a "confirm" whose accept would continue a
	// loop the table is already in (#2040, Channel Harm against Channel
	// Harm). A hint, not a rule: both answers stay legal, and declining
	// is how the loop ends. Bots read it; the client may ignore it.
	DeclineEndsLoop bool `json:"decline_ends_loop,omitempty"`
	// AcceptKeepsCard marks a "confirm" whose accept keeps a card in the
	// chooser's hand that the decline puts elsewhere (#6713, Sylvan
	// Library's "pay 4 life to keep it"). A hint: a bot prices the keep
	// by the room left in its hand. The client may ignore it.
	AcceptKeepsCard bool `json:"accept_keeps_card,omitempty"`
	// AcceptShufflesOrderedTop marks a "confirm" whose accept shuffles a
	// library whose top cards the chooser has just put in order (#7410,
	// Ponder's "You may shuffle", Portent's "You may have that player
	// shuffle"). A hint: a bot declines while the order it set beats a
	// random top. The client may ignore it.
	AcceptShufflesOrderedTop bool `json:"accept_shuffles_ordered_top,omitempty"`
	// AcceptDraws is how many cards a "yes" draws for the chooser, on a
	// "you may draw" confirm or trigger_prompt (#6920: Rhystic Study's
	// offer, Solemn Simulacrum's death), or a pay_unless whose payment
	// only draws (#7617: Ghostly Pilferer). A hint: a bot charges the draw
	// an opponent's per-draw punisher. Absent when none is declared.
	AcceptDraws int `json:"accept_draws,omitempty"`
	// AcceptMills is how many cards a "yes" mills from the chooser's own
	// library, on a "you may mill" confirm (#7175: Cemetery Tampering's
	// upkeep). A hint: a bot refuses a mill its library can't spare.
	// Absent when none is declared.
	AcceptMills int `json:"accept_mills,omitempty"`
	// AcceptTaps is the chooser's own permanent a "yes" taps, on another
	// player's "they may tap it" confirm, and DeclineTokens how many
	// creature tokens a "no" gives the player who asks (#7617: Charismatic
	// Conqueror). Hints: a bot weighs the tap against the token. Absent
	// when none is declared.
	AcceptTaps    string `json:"accept_taps,omitempty"`
	DeclineTokens int    `json:"decline_tokens,omitempty"`
	// AcceptCounters is how many +1/+1 counters a "yes" puts on the
	// prompt's source, on a "counters, or else tokens" confirm (#10185:
	// fabricate, whose DeclineTokens is the Servos). A hint: a bot weighs
	// one against the other. Absent when none is declared.
	AcceptCounters int `json:"accept_counters,omitempty"`
	// AcceptSacrifices are the chooser's own permanents that could pay a
	// "yes" that sacrifices AcceptSacrificeCount of them, on a sacrifice
	// ward's "sacrifice …, or it is countered" (#9827: Ulamog's
	// Dreadsire). Which of them goes is the pick after the "yes". Hints: a
	// bot weighs the cheapest against what its countered item would have
	// done. Absent when none is declared.
	AcceptSacrifices     []string `json:"accept_sacrifices,omitempty"`
	AcceptSacrificeCount int      `json:"accept_sacrifice_count,omitempty"`
	// AcceptExilesHand says a "yes" exiles the chooser's whole hand
	// before it draws AcceptDraws cards (#7530: Wheel of Potential,
	// Herigast, Erupting Nullkite). A hint: a bot weighs the hand it
	// gives up against the draw. Absent when none is declared.
	AcceptExilesHand bool `json:"accept_exiles_hand,omitempty"`

	// Coin-call answers and the public progress of a flip chain.
	AllowStop     bool `json:"allow_stop,omitempty"`
	Coins         int  `json:"coins,omitempty"`
	MaxUsefulWins int  `json:"max_useful_wins,omitempty"`
	Wins          int  `json:"wins,omitempty"`

	// ChooseMin / ChooseMax populate the "choose_cards" kind: how few
	// and how many of Options the chooser must pick. Both are sent —
	// including a zero Min, which is why the client reads Max to tell
	// this kind's grid from a fixed-count discard. Added with the
	// chained choice queue (#74).
	ChooseMin int `json:"choose_min,omitempty"`
	ChooseMax int `json:"choose_max,omitempty"`
	// ChooseDestination populates the "choose_cards" kind when the
	// card says where the named cards go (#2680): "battlefield" or
	// "battlefield_tapped" for "put a land card from your hand onto
	// the battlefield [tapped]". Absent on every other choose_cards,
	// where naming a card from the chooser's hand is giving it up.
	// Withheld from a non-chooser with the bounds.
	ChooseDestination string `json:"choose_destination,omitempty"`
	// DeclineDraws is how many cards naming nothing draws for the
	// chooser, on a "choose_cards" (#6764: Kynaios and Tiro of Meletis,
	// Hakbal of the Surging Soul). Absent when the prompt declares none,
	// and withheld from a non-chooser with the bounds.
	DeclineDraws int `json:"decline_draws,omitempty"`

	// ChoosePlayers and ChooseSuggested populate the "proliferate"
	// kind (#2525, CR 701.34a). ChoosePlayers are the seats on offer
	// beside Options (the permanents); a seat is picked by sending its
	// player ID in card_ids, the one payload every card-set pick shares.
	// ChooseSuggested is the engine's beneficial pick — instance IDs and
	// player IDs — which the client pre-selects. A default, never a
	// rule: any subset is a legal answer.
	//
	// #5537's "redistribute_life" (Reverse the Sands) reuses both:
	// ChoosePlayers is every player in the game in seat order, and
	// ChooseSuggested is the engine's recommended answer in the answer's
	// own shape, life_from (the player whose total each of them gets).
	ChoosePlayers   []string `json:"choose_players,omitempty"`
	ChooseSuggested []string `json:"choose_suggested,omitempty"`

	// SearchMax populates the S22 "search_library" kind: how many of
	// Options the searcher may take. Absent for other kinds.
	//
	// SearchMin is the floor (#3053, CR 701.23b/d). Absent, zero, is the
	// common case: a search for a card with a stated quality may find
	// nothing, so the client offers "find nothing" beside "take". Present
	// (>= 1) only for a search the rules make the searcher complete — an
	// unconditional "a card" / "three cards" — where the client must not
	// offer an empty answer and the server would refuse it.
	SearchMax int `json:"search_max,omitempty"`
	SearchMin int `json:"search_min,omitempty"`
	// SearchGraveyard (#3217) lists the instance IDs among Options that
	// are in the searcher's graveyard, on a "search your library and/or
	// graveyard" prompt. Everything else in Options is a library card.
	// Absent for a library-only search. Chooser-only, like Options.
	SearchGraveyard []string `json:"search_graveyard,omitempty"`
	// SearchHand (#3988) lists the instance IDs among Options that are in
	// the searched player's hand, on a "search that player's graveyard,
	// hand, and library" prompt (Kotose, the Silent Spider). Absent for
	// every other search. Chooser-only, like Options.
	SearchHand []string `json:"search_hand,omitempty"`
	// SearchAllZones (#3988) marks a "search that player's graveyard, hand,
	// and library" prompt: every zone is searched, so the library is
	// shuffled whatever is taken. Chooser-only.
	SearchAllZones bool `json:"search_all_zones,omitempty"`
	// SearchZonesPending (#4519) marks the question an and/or search
	// ("search your library and/or graveyard", "search your hand and/or
	// library") asks before it looks: which zones the searcher searches.
	// options[] is withheld (looking through the library is searching it,
	// CR 701.23a), and the answer is {choice_id, search_zones: [...]}, any
	// non-empty subset of "library" and search_other_zone; for
	// "graveyard_and_hand" (#5408, "search your graveyard, hand, and/or
	// library") any non-empty subset of "library", "graveyard" and "hand".
	// The same prompt then reappears with the candidates of the chosen zones, without this
	// flag. The library is shuffled, and the search announced, if and only
	// if "library" was chosen. Chooser-only.
	SearchZonesPending bool `json:"search_zones_pending,omitempty"`
	// SearchOtherZone (#4519) is the zone an and/or search offers beside
	// the library, "graveyard" or "hand", or "graveyard_and_hand" when it
	// offers both (#5408, each then named on its own in search_zones).
	// Present on every such prompt,
	// asked or answered; absent for any other search. Chooser-only.
	SearchOtherZone string `json:"search_other_zone,omitempty"`
	// SearchLibrarySkipped (#4519) marks an and/or search answered with the
	// other zone alone: the library is not searched, so options[] holds
	// none of its cards and it is neither shuffled nor announced.
	// Chooser-only.
	SearchLibrarySkipped bool `json:"search_library_skipped,omitempty"`
	// SearchDest (#7184) is where a search_library prompt puts what it
	// takes: "hand", "battlefield", "library" or "exile". Omitted when the
	// destination depends on the card found (a subtype that goes to the
	// battlefield instead of the hand) or is left to the rest of the
	// effect. SearchEntersTapped marks a battlefield search whose own text
	// puts the card onto the battlefield tapped (Cultivate's first land).
	// Both are printed on the card, so every seat sees them.
	SearchDest         string `json:"search_dest,omitempty"`
	SearchEntersTapped bool   `json:"search_enters_tapped,omitempty"`
	// SearchOptional (#4134) marks a "you may search" prompt on which
	// "don't search" is a legal answer right now: the client offers a
	// "Don't search" button, sent as {choice_id, apply: false}. It is
	// present only while the prompt is undecided: looking at the list is
	// searching (CR 701.23a), so once the searcher has begun there is no
	// decline. Declining is not finding nothing: a declined search never
	// happens, so the library is neither shuffled nor announced. Absent
	// for a mandatory search. Chooser-only.
	SearchOptional bool `json:"search_optional,omitempty"`
	// SearchUndecided (#4134) marks the question an optional search asks
	// before it looks: options[] is withheld, and the answers are
	// {apply: true} (begin the search; the same prompt then reappears with
	// its options, for the Agent's controller under an Opposition Agent)
	// or {apply: false} (don't search). Chooser-only.
	SearchUndecided bool `json:"search_undecided,omitempty"`
	// SearchCastable (#6216) are the cards in the searcher's library they
	// may cast right now because they are searching it ("While you're
	// searching your library, you may cast this card from your library",
	// Panglacial Wurm). Each is cast with a cast_spell naming this prompt
	// as `search_cast`; the search then goes on. Chooser-only.
	SearchCastable []CardView `json:"search_castable,omitempty"`
	// SearchActivatable (S10-17) are the abilities of cards in the
	// searcher's library they may activate right now because they are
	// searching it ("Activate only while searching your library",
	// Panglacial Shinobi's library ninjutsu). Each is activated with an
	// activate_ability naming this prompt as `search_activate`, its
	// `ability_index`, and one of `return_options` as `return_ids` when
	// the cost shuffles or returns a permanent; the search then goes on.
	// Chooser-only.
	SearchActivatable []SearchActivationView `json:"search_activatable,omitempty"`
	// ScryCastable (S9-13) are the cards a scry prompt's chooser sees in
	// their own library and may cast right now for their scrycast cost
	// ("If you see this card while scrying, you may reveal it and cast it
	// by paying {0}", Biting Remark). Each is cast with a cast_spell
	// naming this prompt as `scry_cast`; the scry then goes on without
	// it. Chooser-only.
	ScryCastable []CardView `json:"scry_castable,omitempty"`
	// ExchangesText marks a "copy_target" prompt whose pick is the
	// creature to exchange text boxes with, not the object to copy (ADR
	// 0160 Decision 6, Deadpool, Trading Card). Same answer, same empty
	// decline; only the wording differs.
	ExchangesText bool `json:"exchanges_text,omitempty"`
	// CopyUse says what a "copy_target" pick is for when nothing is
	// entering as a copy: "tokens" (Esix, Fractal Bloom: the creature
	// the tokens being created will copy; the empty answer creates the
	// tokens as they were); "exile_copied" then "exile_other" (The
	// Mimeoplasm's two graveyard cards: the one to copy, then the one
	// whose power becomes counters; both are exiled, and an empty answer
	// to either exiles nothing). Absent for the ordinary
	// enters-as-a-copy pick. Same answer, same empty decline.
	CopyUse string `json:"copy_use,omitempty"`
	// Placement populates the ADR 0088 "put_in_library" kind: which
	// lanes the answer may use — "top" ({top_order} alone), "bottom"
	// ({bottom} alone, top-first) or "top_or_bottom" (both). Absent
	// for other kinds.
	Placement string `json:"placement,omitempty"`
	// TopCount / TopDepth refine a put_in_library's top lane (#1298):
	// TopCount is EXACTLY how many cards the answer's top_order must
	// hold (Cream of the Crop's "put one of those cards on top";
	// absent is any number), and TopDepth is where that lane lands,
	// counted from the top (2 is Temporal Cleansing's "second from the
	// top"; absent is the top). Public, like placement.
	TopCount int `json:"top_count,omitempty"`
	TopDepth int `json:"top_depth,omitempty"`
	// LoopCount / LoopMaxIterations populate the #804 "loop_shortcut"
	// kind (CR 732): how many times the repeating ability has already
	// resolved this turn, and the ceiling the engine will accept on
	// the answer. The client renders a number field between 0 and the
	// max; `reason` carries "<card> — <ability>". Answered with
	// `{choice_id, iterations}`, where 0 means "stop here".
	LoopCount         int `json:"loop_count,omitempty"`
	LoopMaxIterations int `json:"loop_max_iterations,omitempty"`
	// LoopProposal populates the ADR 0193 "loop_proposal" kind (CR
	// 732.2b): the proposal, its steps, and the chooser's own choice
	// points. Answered with the resolve_loop_proposal action. Public.
	LoopProposal *LoopProposalView `json:"loop_proposal,omitempty"`
	// PickOptions populates the #568 "option_pick" kind: one entry
	// per branch of "choose one of the following", in the card's
	// printed order. The client renders a button per option and
	// answers with `{option_index: N}` — the INDEX, not a card list,
	// because an option is a consequence and not always a set of
	// cards. Each option's own Cards ride through the same per-viewer
	// redaction as Options above. Absent for other kinds.
	PickOptions []PickOptionView `json:"pick_options,omitempty"`

	// ModeOptions / ModeIndexes / ModeMin / ModeMax / ModeRepeatable
	// populate the #764 "mode_pick" kind (CR 603.3c): the bullets a
	// modal TRIGGER offers its controller as it goes on the stack,
	// how many to choose, and whether the same one may be chosen
	// more than once (CR 700.2d). Only the choosable bullets are
	// listed — an option whose target clause has no legal target is
	// dropped before the prompt is queued — so mode_indexes carries
	// the ModeSpec index each label belongs to, which is what the
	// answer sends back. Answered with `{choice_id, modes: [i, …]}`.
	ModeOptions    []string `json:"mode_options,omitempty"`
	ModeIndexes    []int    `json:"mode_indexes,omitempty"`
	ModeMin        int      `json:"mode_min,omitempty"`
	ModeMax        int      `json:"mode_max,omitempty"`
	ModeRepeatable bool     `json:"mode_repeatable,omitempty"`
	// ModeUsedOptions / ModeUsedIndexes are the bullets the ability
	// has ALREADY chosen under "choose one that hasn't been chosen
	// [this turn]" (ADR 0097), in printed order, beside the offered
	// list rather than inside it — so `mode_indexes` keeps meaning
	// "what may be answered". The picker shows them greyed out and
	// never sends one. ModeNotChosen is "this_turn" or "ever", which
	// words the note. All three absent for an ordinary modal trigger.
	ModeUsedOptions []string `json:"mode_used_options,omitempty"`
	ModeUsedIndexes []int    `json:"mode_used_indexes,omitempty"`
	ModeNotChosen   string   `json:"mode_not_chosen,omitempty"`
	// ModeBullets is, parallel to ModeOptions, what each offered bullet
	// does (#4674): its declared purpose and, for a targeted bullet, its
	// legal targets as the trigger would be judged right now, with the
	// clause's `harmful` flag. The shape a modal card's `modes.options`
	// entries have. A bot prices a bullet from it before choosing; the
	// browser does not read it. The chooser's alone, as a card's
	// `legal_targets` are the asking seat's (#1172). Absent when the
	// prompt's ability could not be found.
	ModeBullets []ModeOptionView `json:"mode_bullets,omitempty"`
	// ModeChosenFor is, on a mode_pick an opponent answers for an "An
	// opponent chooses one" spell (#5771, CR 700.2e), the player casting
	// it: the spell is theirs and its targets will be, but the mode is
	// the chooser's. The prompt's `reason` names the caster and the spell
	// too. A bot choosing for somebody else's spell prices the bullets
	// the other way round. Absent on every mode_pick a controller answers
	// for their own trigger.
	ModeChosenFor string `json:"mode_chosen_for,omitempty"`
	// ModeSpellName is, beside ModeChosenFor, the name of the spell being
	// cast. Its card is still in the caster's hand while the cast waits,
	// where the chooser cannot see it, but a spell is public from the
	// moment it is cast (CR 601.2a).
	ModeSpellName string `json:"mode_spell_name,omitempty"`
	// TargetModeLabel is, on a modal trigger's pick_target, the oracle
	// bullet of the chosen mode the target is for (#7256). `reason` is
	// only the clause ("target permanent an opponent controls"), which
	// does not say what happens to the pick. Absent for an ability with
	// no modes and for a pick that is not a trigger's target.
	TargetModeLabel string `json:"target_mode_label,omitempty"`
	// TargetModePurpose is, beside TargetModeLabel, the purpose the
	// catalog declares for that bullet (#8029), and TargetModeSlot the
	// prompt's clause within it, which its target entries name. The
	// trigger's row purpose doesn't carry a bullet's: Charming Prince's
	// "exile another target creature you own. Return it ... at the
	// beginning of the next end step" declares its delayed flicker here.
	// Absent when the bullet declares nothing.
	TargetModePurpose *PurposeView `json:"target_mode_purpose,omitempty"`
	TargetModeSlot    int          `json:"target_mode_slot,omitempty"`
	// DoubledBy / DoubledByName identify the public permanent that
	// caused this additional trigger (CR 603.2d). They are
	// present only on trigger_prompt and pick_target choices.
	DoubledBy     string `json:"doubled_by,omitempty"`
	DoubledByName string `json:"doubled_by_name,omitempty"`
	// AboutPlayer is the player this trigger is for, where the ability
	// triggered once for each player of the active team (CR 805.4d,
	// #9448): the instances have one label. Absent otherwise.
	AboutPlayer string `json:"about_player,omitempty"`
	// SharedTargetKey is, on a trigger's pick_target, the trigger's
	// identity as card and ability (game.PendingChoice.SharedTargetKey,
	// #3817): every copy of one card shares it, two abilities do not.
	// The client offers one target for all of a card's waiting triggers
	// over the prompts that share it. Opaque; the chooser's alone, like
	// the auto-answer fields. Absent when the trigger has no catalog
	// identity or its source is face down.
	SharedTargetKey string `json:"shared_target_key,omitempty"`
	// CouncilVote marks an option_pick as one player's BALLOT in a
	// vote (CR 701.38, ADR 0146) and carries the vote so far. Public:
	// every seat sees each vote as it is cast, except in a secret vote
	// (ADR 0180), where each seat sees only its own ballots until the
	// reveal. Absent on every other prompt.
	CouncilVote *CouncilVoteView `json:"council_vote,omitempty"`
	// AnyPlayerOffer marks a pay_unless as one link of an "unless any
	// player pays" offer (ADR 0150 §5) and says whose effect it is and
	// who has been asked. Public: every seat sees who is deciding.
	// Absent on every other prompt.
	AnyPlayerOffer *AnyPlayerOfferView `json:"any_player_offer,omitempty"`
	// Assist marks a pay_amount as an assist helper's prompt (ADR 0150
	// §5): who is casting what. Public. Absent on every other prompt.
	Assist *AssistPromptView `json:"assist,omitempty"`
}

// EarlierChoiceView identifies one prior selector and the permanents
// they chose in an ordered choice run. Card identities are not included;
// consumers resolve IDs against their filtered GameView.
type EarlierChoiceView struct {
	PlayerID string   `json:"player_id"`
	CardIDs  []string `json:"card_ids"`
}

// AnyPlayerOfferView is an any-player offer in progress
// (game.AnyPlayerOffer), as its open link carries it.
type AnyPlayerOfferView struct {
	// Controller is the controller of the effect being paid against
	// ("you" on the card). The prompt's chooser is the player asked now.
	Controller string `json:"controller"`
	// Order is everyone the offer may reach, in the order asked
	// (APNAP from the active player, CR 101.4); Declined those who
	// have said no so far, in order.
	Order    []string `json:"order"`
	Declined []string `json:"declined,omitempty"`
	// Opponents is true for "any opponent may", which skips the
	// controller.
	Opponents bool `json:"opponents,omitempty"`
	// HelpsController is true when paying is what the controller wants
	// (Icy Prison: paying keeps it), so "pay to stop it" reads wrong.
	HelpsController bool `json:"helps_controller,omitempty"`
	// EachLife is the life one object costs on a per-object offer
	// (ADR 0187 §2): the prompt is a choose_cards whose answer is the
	// objects the chooser will pay that much for. Absent otherwise.
	EachLife int `json:"each_life,omitempty"`
}

// CouncilVoteView is a vote in progress (game.CouncilVote), as the open
// ballot carries it.
type CouncilVoteView struct {
	// Controller is the controller of the ability that called the vote
	// ("you" on the card); Voter is the player voting now.
	Controller string `json:"controller"`
	Voter      string `json:"voter"`
	// Options are the vote's choices in printed order, and Tally the
	// votes each has so far (all zero in a secret vote).
	Options []string `json:"options"`
	Tally   []int    `json:"tally"`
	// Ballots are the votes cast so far, in order. In a secret vote,
	// only the viewer's own (FilterViewFor puts them back per seat).
	Ballots []CouncilBallotView `json:"ballots,omitempty"`
	// Secret marks secret council (ADR 0180): the ballots are hidden
	// until every player has voted, then revealed together in the log.
	// Voted lists the players who have cast a ballot so far, which the
	// log says anyway.
	Secret bool     `json:"secret,omitempty"`
	Voted  []string `json:"voted,omitempty"`
	// Choice marks a secret CHOICE rather than a vote (Prisoner's
	// Dilemma, and the #5948 secret choice rounds: a number, a creature
	// pick, a guess): the same hiding, worded as choosing. A round's
	// number is asked on a pay_amount prompt that carries this view, and
	// its ballot is Option -3 with the number in Number.
	Choice bool `json:"choice,omitempty"`
	// Agreement marks a table agreement (S7-28, #6479): "if each player
	// agrees". The options are "Agree" and "Decline", asked openly in
	// turn order; Choice is set with it, since it is not a vote.
	Agreement bool `json:"agreement,omitempty"`
	// secretBallots are a secret vote's ballots, kept off the wire:
	// FilterViewFor copies the viewer's own into Ballots, and nothing
	// else reads them.
	secretBallots []CouncilBallotView
	// Abstain is the label of the "vote for nothing" option of a vote
	// for "up to one" (ADR 0180), which `offered` marks -2. Absent
	// otherwise.
	Abstain string `json:"abstain,omitempty"`
	// SelfBest is a bot hint (ADR 0180): the option naming the voter is
	// the one the voter wants (Círdan the Shipwright).
	SelfBest bool `json:"self_best,omitempty"`
	// Offered maps each of the prompt's pick_options to its index in
	// Options; -1 is the "don't vote again" option of an optional vote,
	// -2 the "vote for nothing" option of a vote for up to one.
	Offered []int `json:"offered"`
	// Zone is where the cards the options name are, when it is not the
	// battlefield ("graveyard", Custodi Squire's vote). Absent for a
	// vote over permanents, words or players.
	Zone string `json:"zone,omitempty"`
	// Optional is true when this ballot is an extra vote the voter may
	// decline (CR 701.38d). VotesLeft counts the votes the voter must
	// still cast, this one included.
	Optional  bool `json:"optional,omitempty"`
	VotesLeft int  `json:"votes_left,omitempty"`
	// ForController and ForOpponents are the card's hints to a bot:
	// how much the vote's controller, and an opponent of theirs, wants
	// each option to win. Absent when the card gives none.
	ForController []int `json:"for_controller,omitempty"`
	ForOpponents  []int `json:"for_opponents,omitempty"`
}

// CouncilBallotView is one vote cast. In a secret choice round
// (#5948) Option is -3 for an answer that is a number, which Number
// carries.
type CouncilBallotView struct {
	Voter  string `json:"voter"`
	Option int    `json:"option"`
	Number int    `json:"number,omitempty"`
}

// CoveredCardView is PendingChoiceView.CoveredCard: a card shown with its
// artist credit covered (game.CoveredCard). It has no image, artist or set
// field by design, so no client can draw the printing it hides.
type CoveredCardView struct {
	Name       string `json:"name"`
	ManaCost   string `json:"mana_cost,omitempty"`
	TypeLine   string `json:"type_line,omitempty"`
	OracleText string `json:"oracle_text,omitempty"`
	// PT is "2/3" for a creature card with numeric printed stats.
	PT string `json:"pt,omitempty"`
}

// PickOptionView is one branch of an "option_pick" prompt (#568):
// the card's own words for it, the cards it is about (a Fact or
// Fiction pile, or nothing at all), and the life it charges.
//
// Cards is projected per viewer exactly like PendingChoiceView.Options
// — see redactChoiceCards. An option over a pool the chooser does not
// own shows that chooser only the cards they are entitled to see,
// which on every printed card of this family means the revealed ones.
type PickOptionView struct {
	Label    string     `json:"label"`
	Cards    []CardView `json:"cards,omitempty"`
	LifeCost int        `json:"life_cost,omitempty"`
	// Player is the seat this option is about, for the prompts whose
	// branches ARE players — "choose a player", "choose an opponent"
	// (#929) and True-Name Nemesis's as-enters sibling (#980).
	// Absent on every other option, which is all of them.
	//
	// Public by CR 400.2: who is seated is not hidden information, so
	// this rides no redaction. The client may render a seat chip with
	// it instead of only the rendered Label — and may do nothing with
	// it, which is what it does today. #994.
	Player string `json:"player,omitempty"`
	// ManaCost is the mana this branch costs the chooser ("{1}",
	// "{B}"), paid by the engine when it is chosen (#2854): Winter's
	// Chill's "may pay {1} or {2}". Absent on a branch that costs no
	// mana. Only options the chooser can pay are listed, so every one
	// on the wire is an answer the engine will take — unless the board
	// moves before the answer, when it is refused and the prompt stays
	// open.
	ManaCost string `json:"mana_cost,omitempty"`
	// Harm is what the branch costs the chooser besides life and mana,
	// in cards (#3140): a villainous choice's two bad options, so a bot
	// can take the lesser. A hint; absent when the card gave none.
	Harm int `json:"harm,omitempty"`
	// Sacrifices and GivesSourceTo are the permanent the branch gives up
	// (#7496, Custody Battle): the card type of the one the chooser
	// sacrifices next ("land"), and the seat that gains control of the
	// prompt's `source`. Hints for a bot; absent on every other option.
	// Neither names a card, and the table sees both in the prompt's words.
	Sacrifices    string `json:"sacrifices,omitempty"`
	GivesSourceTo string `json:"gives_source_to,omitempty"`
	// Dungeon and Room name the dungeon and the room a venture prompt's
	// branch enters, by key (CR 701.49, ADR 0203): Room on "choose the
	// next room", Dungeon alone on "choose a dungeon". Public — a
	// dungeon card is face up. The client may draw the room map with
	// them; a bot prices the room by its key. Absent on every other
	// option.
	Dungeon string `json:"dungeon,omitempty"`
	Room    string `json:"room,omitempty"`
	// Grants is the keyword the branch gives until end of turn and
	// GrantsTo the permanents that gain it, on a "gains your choice of …"
	// prompt (#7554): what a bot prices the branch by. Public, as the
	// permanents are.
	Grants   string   `json:"grants,omitempty"`
	GrantsTo []string `json:"grants_to,omitempty"`
	// GrantsStays: the keyword stays rather than ending with the turn,
	// a keyword counter (CR 122.1b, #7834).
	GrantsStays bool `json:"grants_stays,omitempty"`
	// AbilityRows is, on an "as this enters, choose A or B" prompt whose
	// words gate the permanent's own abilities (the Sieges, #7952, ADR
	// 0245), the abilities it will have with this word and does not have
	// without it, as its own ability_rows would list them. Read off the
	// gates, so a card declares nothing. Public: the permanent is face up
	// on the battlefield and prints them. Absent on every other option,
	// and on a word that only gates keywords or nothing.
	AbilityRows []AbilityRowView `json:"ability_rows,omitempty"`
}

// LegalTargetsView is the wire shape of game.LegalTargets: player
// UUID strings and card instance-ID strings the spell's target slot
// accepts right now. Added in S20 sub-PR 1.
type LegalTargetsView struct {
	// Relation carries the compatible second picks for each earlier pick.
	Relation *TargetRelationView `json:"relation,omitempty"`
	Players  []string            `json:"players,omitempty"`
	Cards    []string            `json:"cards,omitempty"`
	// Min / Max are the clause's target count (S20 sub-PR 5): the
	// client's picker completes on the first click at 1 / 1, and
	// otherwise accumulates picks until the player confirms with at
	// least Min. Max 0 means unbounded.
	Min int `json:"min"`
	Max int `json:"max"`
	// CountFromX marks a clause whose count is the announced X
	// rather than a printed constant — "Exile X target creatures you
	// control". Min / Max are meaningless while X is unknown, so the
	// client substitutes the X it collected in the cost prompts.
	// Added in S22 alongside convoke / waterbend.
	CountFromX bool `json:"count_from_x,omitempty"`
	// UpToX, with CountFromX, makes the announced X a ceiling rather
	// than the exact count: "up to X target cards". The picker lets
	// the player confirm with fewer.
	UpToX bool `json:"up_to_x,omitempty"`
	// CountFromKicks marks a clause whose count is one plus the number
	// of times the spell is kicked (#6150, CR 601.2c): "choose another
	// target for each time this spell was kicked" (Comet Storm). Min /
	// Max are the unkicked count; the client adds the kicks it collected
	// in the cost prompt.
	CountFromKicks bool `json:"count_from_kicks,omitempty"`
	// XFactor multiplies a count_from_x clause's X: "up to twice X target
	// cards" (Erebos's Intervention, #5514) ships 2. Absent is 1.
	XFactor int `json:"x_factor,omitempty"`
	// CountFromCountersRemoved marks a clause whose count is the number of
	// counters the activation's cost removes (#5602, Waxmane Baku's "Remove
	// X ki counters: Tap X target creatures"). Min / Max are meaningless
	// until the client has collected that number.
	CountFromCountersRemoved bool `json:"count_from_counters_removed,omitempty"`
	// MaxByPick, when present, bounds this clause by another clause's pick
	// (#5628): at most MaxByPick.Max[the anchor's pick] targets, zero
	// allowed.
	MaxByPick *TargetMaxByPickView `json:"max_by_pick,omitempty"`
	// CountFromOptionalPayments marks a clause whose count is one plus
	// every payment of the spell's optional costs (#5634, Primitive
	// Justice's "for each additional {1}{R} ... and for each additional
	// {1}{G} you paid, destroy another target artifact"). Min / Max are the
	// unpaid count; the client adds the payments it collected.
	CountFromOptionalPayments bool `json:"count_from_optional_payments,omitempty"`

	// LifeTaxes is the extra life each legal card costs the caster to
	// name, keyed by wire id (CR 601.2f, #3860): Terror of the Peaks'
	// "spells your opponents cast that target this creature cost an
	// additional 3 life to cast". Present only on a SPELL's target
	// clause, only for the cards that carry a tax, and priced by the
	// same CastTargetTaxForEffect the cast gate charges and the move
	// list prices with, so the picker's "3 life" and the refusal
	// cannot disagree. A card whose tax the viewer cannot pay stays in
	// `cards` (it is a legal target, and the picker explains itself) and
	// is also named in `life_taxes_unpayable`, because a player who
	// can't pay can't target it: the move list drops the cast, and the
	// picker greys the card with the reason instead of letting the click
	// be refused.
	LifeTaxes map[string]int `json:"life_taxes,omitempty"`
	// LifeTaxesUnpayable lists the cards in LifeTaxes whose tax the
	// viewer cannot pay right now (CR 119.4), on the viewer's own life
	// total and nothing else: a cast with other life costs may be
	// priced out sooner, and the move list is the last word.
	LifeTaxesUnpayable []string `json:"life_taxes_unpayable,omitempty"`

	// Label is the clause's printed wording — "target creature you
	// control". Absent for a single-clause statement, where the
	// banner reads the card's target_mode as it always has; present
	// on every entry of `clauses`, where the picker has to say which
	// of several questions it is asking. Added by #764.
	Label string `json:"label,omitempty"`

	// Distinct marks a clause whose picks must differ from every
	// EARLIER clause's ("a second target permanent you control"), so
	// the picker can grey what is already taken. Added by #764.
	Distinct bool `json:"distinct,omitempty"`

	// ChosenByOpponent marks a clause of a spell's or ability's own
	// announcement that an opponent chooses ("target creature of an
	// opponent's choice", #2055): the controller's picker skips it and
	// sends no target for it; the server asks the controller which
	// opponent and that opponent for the pick, as a pick_target whose
	// `chosen_for` names the controller. `players` / `cards` are still
	// the superset any opponent could pick from, so the client can tell
	// whether the clause can be filled at all.
	ChosenByOpponent bool `json:"chosen_by_opponent,omitempty"`

	// AtRandom marks a clause whose target the engine draws at random
	// ("any target chosen at random", Goblin Test Pilot, #4051): the
	// controller's picker skips it and sends no target for it (a ref
	// aimed at it is refused); the server draws one from `players` /
	// `cards` as the ability is activated, and logs it. A trigger's
	// random clause never reaches a picker at all.
	AtRandom bool `json:"at_random,omitempty"`

	// ChosenFor is, on a pick_target prompt an opponent answers for
	// such a clause, the controller of the spell or ability it is for
	// (game.PendingChoice.PickTargetFor): the player who is targeting,
	// whose effect this is. Absent on every prompt the controller
	// answers themselves.
	ChosenFor string `json:"chosen_for,omitempty"`

	// Harmful is, on a pick_target prompt, the clause's declared harm
	// (game.PendingChoice.PickTargetHarmful, #4249): what the effect does
	// to the permanent picked is bad for its controller, as The Abyss's
	// destroy is. A bot that must pick one of its own gives up the least
	// valuable. On a cast-path clause view (legal_targets, clauses,
	// #4314) it is the clause's own flag, which a bot reads to price a
	// pick of its own permanent by what losing it costs. Absent otherwise.
	Harmful bool `json:"harmful,omitempty"`

	// Beneficial is the mirror of Harmful (#6572): the clause's effect
	// helps the permanent picked, as Bristly Bill's +1/+1 counter does.
	// On a pick_target prompt it is game.PendingChoice.PickTargetBeneficial;
	// on a cast-path clause view the clause's own flag. A bot gives such a
	// pick to its own permanent. Absent otherwise.
	Beneficial bool `json:"beneficial,omitempty"`

	// Different is the clause's rule over the chosen SET (#1559, CR
	// 601.2c): no two picks may share a key — "that each have a
	// different mana value", "controlled by different players". The
	// picker greys a candidate whose key an earlier pick of THIS
	// clause holds, and says the rule in its banner. Absent for every
	// clause without one, which is nearly all of them.
	Different *TargetDifferenceView `json:"different,omitempty"`

	// Same is the opposite rule (#1807, ADR 0106 §5): every pick must
	// share one key — "from a single graveyard", keyed on the card's
	// owner. The picker greys every candidate whose key differs from
	// the first pick's, and says the rule in its banner. Same wire
	// shape as Different; absent on every clause without one.
	Same *TargetDifferenceView `json:"same,omitempty"`

	// Total is the third set rule (#4616): the picks' values may total
	// no more than `max` — "total mana value 6 or less" (The Super Hero
	// Civil War). `values` is each legal card's value; a card with no
	// entry fits no total. The picker greys a candidate whose value
	// would take the picks past `max`, and says the rule in its banner.
	// Absent on every clause without one.
	Total *TargetTotalView `json:"total,omitempty"`

	// ManaValueAtMostX marks a clause bounded by the announced X —
	// "with mana value X or less" (#1559). Like CountFromX, the
	// server builds this legal set before X is chosen, so it is a
	// superset: the client drops every card whose entry in
	// ManaValues exceeds the X it collected, and a card with no entry
	// (an unreadable cost) meets no bound.
	ManaValueAtMostX bool           `json:"mana_value_at_most_x,omitempty"`
	ManaValues       map[string]int `json:"mana_values,omitempty"`

	// The rest of the X bounds (ADR 0109 §9), on the same superset
	// rule as ManaValueAtMostX. ManaValueEqualsX is "with mana value X"
	// (Lazav), narrowed from ManaValues by an EXACT match.
	// PowerAtMostX and ToughnessAtMostX narrow from Powers and
	// Toughnesses — the candidates' power and toughness as the engine
	// reads them now, layers and counters included. XFromCountersRemoved
	// says the X is not the one collected in the X prompt but the number
	// of counters the activation's cost is removing (Simic Manipulator,
	// Quillmane Baku). A card with no entry in its map meets no bound.
	ManaValueEqualsX bool `json:"mana_value_equals_x,omitempty"`
	PowerAtMostX     bool `json:"power_at_most_x,omitempty"`
	// PowerEqualsX is "with power X" (#6122, Ent-Draught Basin), narrowed
	// from Powers by an EXACT match, as ManaValueEqualsX is from
	// ManaValues.
	PowerEqualsX         bool           `json:"power_equals_x,omitempty"`
	ToughnessAtMostX     bool           `json:"toughness_at_most_x,omitempty"`
	XFromCountersRemoved bool           `json:"x_from_counters_removed,omitempty"`
	Powers               map[string]int `json:"powers,omitempty"`
	Toughnesses          map[string]int `json:"toughnesses,omitempty"`

	// Divide marks a clause whose effect is "divided as you choose
	// among" its picks (#1563, CR 601.2d) — Fury's 4 damage,
	// Shatterskull Smashing's X. The picker asks for a share per pick
	// once the picks are made: each at least 1, summing to the amount,
	// sent as the action's `distribution`. Absent on every clause that
	// divides nothing.
	Divide *DivideView `json:"divide,omitempty"`

	// EachOf is a SACRIFICE clause's set rule (#2526): "Sacrifice a
	// Swamp and a Forest" is min 2 / max 2 over the union in `cards`,
	// and the picks must fill every entry here one-to-one. The picker
	// holds its confirm button until they do, and "Choose for me" fills
	// it with a set that does. Absent on every clause without one.
	EachOf []SacrificeGroupView `json:"each_of,omitempty"`

	// Shares is a craft clause's other set rule (ADR 0137's 2026-10-10
	// amendment, Eye of Ojer Taq's "two that share a card type"): every
	// pick must have at least one key that every other pick also has.
	// A candidate may have several keys (an artifact creature is both),
	// and only keys enough candidates share to pay the count are listed,
	// so a candidate with none listed cannot be part of any payment. The
	// picker greys a candidate that shares no key with the picks so far
	// and holds its confirm button until the picks share one. Absent on
	// every clause without the rule.
	Shares *TargetSharesView `json:"shares,omitempty"`

	// All marks a SACRIFICE clause that takes every permanent listed in
	// `cards` and lets the caster choose none of them (#2097, Soulblast's
	// "sacrifice all creatures you control"): min and max are both the
	// number listed, which may be zero. The client confirms rather than
	// picks, and may send `sacrifice_ids` empty (the server fills it) or
	// exactly these. Absent on every other clause.
	All bool `json:"all,omitempty"`
}

type TargetRelationView struct {
	Slot  int                 `json:"slot"`
	Pairs map[string][]string `json:"pairs"`
}

// TargetMaxByPickView is LegalTargetsView.MaxByPick (#5628): the clause's
// ceiling for each player the anchor clause at Slot could name, by wire
// id. "Up to X target cards …, where X is the number of black permanents
// target opponent controls" (Reap): the picker asks for the anchor first
// and allows at most Max[anchor] picks here, none when that is 0.
type TargetMaxByPickView struct {
	Slot int            `json:"slot"`
	Max  map[string]int `json:"max"`
}

// TargetSharesView is LegalTargetsView.Shares: the rule's printed words
// and each candidate's keys, by wire id.
type TargetSharesView struct {
	Label string              `json:"label"`
	Keys  map[string][]string `json:"keys,omitempty"`
}

// SacrificeGroupView is one entry of LegalTargetsView.EachOf: the
// printed words ("a Swamp") and the candidates that could fill it. A
// candidate that fits two entries (a Swamp Forest) appears in both.
type SacrificeGroupView struct {
	Label string   `json:"label"`
	Cards []string `json:"cards,omitempty"`
}

// DivideView is the wire shape of game.DivideSpec: the amount a clause
// divides. `total` is the fixed amount; with `from_x` the amount is the
// X the client collected instead — or twice X once X reaches
// `double_from_x`, when that is set. A pick_target prompt's amount is
// always fixed (a trigger announces no X). Added by #1563.
//
// #1657: an amount read off the board ("X is the number of lands you
// control", "equal to its power", "2, or X if its madness cost was
// paid") arrives already resolved into these same fields — the server
// reads the rule for the viewer and ships the answer, so the client
// never learns there was a rule. `up_to` is "distribute UP TO that
// many" (Lathiel): the shares may sum to less than the amount, each
// target still at least 1.
//
// #4799: `by_unattach` is an amount read from the Equipment an "Unattach
// an Equipment from <this>" cost names (Captain America's "damage equal
// to that Equipment's mana value"): the amount each candidate in the
// row's `unattach_options` would announce, by wire id. When it is
// present the division is by_unattach[the picked Equipment], and
// `total` (the amount with no pick, 0) is ignored.
type DivideView struct {
	Total       int            `json:"total,omitempty"`
	FromX       bool           `json:"from_x,omitempty"`
	DoubleFromX int            `json:"double_from_x,omitempty"`
	PlusFromX   int            `json:"plus_from_x,omitempty"`
	UpTo        bool           `json:"up_to,omitempty"`
	ByUnattach  map[string]int `json:"by_unattach,omitempty"`
}

// divideView projects a clause's division, or nil for none. The spec
// must already have its amount rule resolved (game.DivideAmountForEffect,
// or a step bound at announce) — an unresolved rule projects as 0.
func divideView(d *game.DivideSpec) *DivideView {
	if d == nil {
		return nil
	}
	return &DivideView{Total: d.Total, FromX: d.FromX, DoubleFromX: d.DoubleFromX, PlusFromX: d.PlusFromX, UpTo: d.UpTo}
}

// TargetDifferenceView is the wire shape of game.TargetDifference: the
// printed rule, completing "those targets must …", and each legal
// card's key. A card with no key (an unreadable cost) is absent and
// collides with nothing. Added by #1559. Since #1807 it is also the
// shape of game.TargetSameness, under `same`, where a card with no
// key fits any group.
type TargetDifferenceView struct {
	Label string            `json:"label"`
	Keys  map[string]string `json:"keys,omitempty"`
}

// TargetTotalView is LegalTargetsView.Total, the wire shape of
// game.TargetTotal (#4616): the printed rule, completing "those targets
// must …", the inclusive ceiling, and each legal card's value by wire
// id. A card with no value (an unreadable cost) is absent, and fits no
// total.
type TargetTotalView struct {
	Label  string         `json:"label"`
	Max    int            `json:"max"`
	Values map[string]int `json:"values,omitempty"`
}

// totalRuleView projects a total rule and its values, by wire id. Nil
// for no rule.
func totalRuleView(r *game.TargetTotal, values map[uuid.UUID]int) *TargetTotalView {
	if r == nil {
		return nil
	}
	v := &TargetTotalView{Label: r.Label, Max: r.Max}
	if len(values) > 0 {
		v.Values = make(map[string]int, len(values))
		for id, n := range values {
			v.Values[id.String()] = n
		}
	}
	return v
}

// setRuleView projects a set rule's label and its keys, by wire id.
func setRuleView(label string, keys map[uuid.UUID]string) *TargetDifferenceView {
	v := &TargetDifferenceView{Label: label}
	if len(keys) > 0 {
		v.Keys = make(map[string]string, len(keys))
		for id, k := range keys {
			v.Keys[id.String()] = k
		}
	}
	return v
}

// clausesView projects every clause of a multi-clause statement,
// each with its own legal set, count and label (#764, ADR 0065 §7).
// Nil for the single-clause statement that is nearly every card —
// `legal_targets` alone says everything there, and every client path
// that predates #764 keeps reading it.

// ModeSpecView / ModeOptionView are the wire shape of game.ModeSpec
// for the owner's hand cards. Added in S20 sub-PR 4.
type ModeSpecView struct {
	Prompt string `json:"prompt"`
	// Min is the lower bound for THIS caster right now, with no
	// optional cost announced: the printed Min, raised while a FORCED
	// conditional count holds (#1655 — "choose both instead" with no
	// "may").
	Min int `json:"min"`
	// Max is the upper bound for THIS caster right now (#1590): the
	// printed Max, raised to RaisedMax while a conditional mode count
	// holds — Jeska's Will's "if you control a commander as you cast
	// this spell, you may choose both instead" stamps 2 for a seat
	// with a commander on the battlefield and 1 for everybody else.
	// Read by game.ModeBoundsForEffect, the same bounds the announce
	// gate enforces, so a picker that offers up to `max` never offers
	// a selection the server refuses. The public projection
	// (publicModeSpec) puts the printed bounds back.
	Max     int              `json:"max"`
	Options []ModeOptionView `json:"options"`
	// Repeatable is CR 700.2d, "you may choose the same mode more
	// than once" (Mystic Confluence). The picker offers a count per
	// option instead of a toggle, and each occurrence is asked for
	// its own targets. Added by #764.
	Repeatable bool `json:"repeatable,omitempty"`
	// CountIsX is "Choose X. You may choose the same mode more than
	// once." (#6125, Doomsday Confluence): the number of modes is the X
	// the cast announces, with no printed ceiling, so `min` / `max` here
	// are 0 and the client asks for X first and then exactly X modes,
	// repeats allowed. Printed text, so public.
	CountIsX bool `json:"count_is_x,omitempty"`
	// IfOptionalPaid is the bounds with the card's optional
	// additional costs announced (#1655) — Inscription of Ruin's
	// "if this spell was kicked, choose any number instead", Depth
	// Defiler-shaped "choose both instead". `min` / `max` above are
	// the bounds with none announced; the picker switches to these
	// when the caster ticked an optional cost, because CR 601.2b
	// announces the two together. Absent when announcing the costs
	// changes nothing, which is every card but these. Per caster, and
	// dropped from the public copy, like `max`.
	IfOptionalPaid *ModeBoundsView `json:"if_optional_paid,omitempty"`
	// NotChosen is the card's "choose one that hasn't been chosen"
	// restriction (ADR 0097): "this_turn", "ever", or absent for an
	// ordinary modal card. Printed text, so public; the options the
	// ability has used are marked `used` on each ModeOptionView.
	NotChosen string `json:"not_chosen,omitempty"`

	// Escalate is CR 702.120a's cost for each mode beyond the first
	// (#2126). Present only on an escalate spell. The label, mana and
	// per-mode counts are the printed clause and public; `max_extra`
	// and `tap_options` are the asking seat's answer and ride only its
	// own frame (publicModeSpec drops them).
	Escalate *EscalateView `json:"escalate,omitempty"`
	// Pawprints is CR 700.2i's budget, "Choose up to five {P} worth of
	// modes" is 5 (#4786): the chosen modes' `pawprints`, a repeat
	// counted again, may not add up to more. Absent for a modal card
	// without pawprints. Printed text, so public.
	Pawprints int `json:"pawprints,omitempty"`
	// ExactTotal is "Choose any number of modes that total exactly 4"
	// (Pick Your Poison, S9-12): `pawprints` is then a total the chosen
	// options' weights must reach exactly, and each option's `pawprints`
	// is the number printed in brackets before it, not a {P} count.
	// Printed text, so public.
	ExactTotal bool `json:"exact_total,omitempty"`
	// ChosenByOpponent is "An opponent chooses one —" (#5771, CR
	// 700.2e): the caster does not choose the mode. The client casts
	// the card with no mode and opens no picker; the server asks the
	// caster which opponent (when more than one could choose) and that
	// opponent a mode_pick, then the caster any targets. Printed text,
	// so public.
	ChosenByOpponent bool `json:"chosen_by_opponent,omitempty"`

	// printedMin / printedMax are the spec's own Min / Max, before any
	// conditional raise, for publicModeSpec: the raise is the asking
	// seat's answer and a bystander's copy shows what the card prints.
	// Server-only.
	printedMin, printedMax int
}

// EscalateView is the wire shape of game.ModeSpec.Escalate (CR
// 702.120a): what each mode beyond the first costs, and how many the
// viewer could pay for right now.
type EscalateView struct {
	// Label is the clause as printed ("Escalate {G}").
	Label string `json:"label"`
	// ManaCost is the mana owed per extra mode, brace notation.
	ManaCost string `json:"mana_cost,omitempty"`
	// DiscardCards is the cards discarded per extra mode. The picked
	// ids ride cast_spell's discard_ids, (modes - 1) times this many.
	DiscardCards int `json:"discard_cards,omitempty"`
	// TapCreatures is the untapped creatures tapped per extra mode. The
	// picked ids ride cast_spell's teamwork_ids.
	TapCreatures int `json:"tap_creatures,omitempty"`
	// TapOptions lists the viewer's untapped creatures that could pay
	// the taps. Per viewer.
	TapOptions []string `json:"tap_options,omitempty"`
	// MaxExtra is the most extra modes the viewer can pay the non-mana
	// half for (EscalatePayableExtraForEffect); the view's `max` is
	// already clamped to 1 + this, so the picker never offers a count
	// the server refuses. Per viewer.
	MaxExtra int `json:"max_extra"`
}

// ModeBoundsView is a mode count's bounds under one announcement
// (#1655).
type ModeBoundsView struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type ModeOptionView struct {
	Label string `json:"label"`
	// Used marks a bullet this object's ability has already chosen
	// under "that hasn't been chosen" (ADR 0097): shown disabled, and
	// refused by the activation gate. Read by the same filter the gate
	// and the enumerator read, so what is greyed and what is refused
	// cannot disagree. Absent for every other bullet.
	Used bool `json:"used,omitempty"`
	// TargetMode / LegalTargets mirror CardView.target_mode /
	// legal_targets for the option's FIRST target clause; both absent
	// for untargeted options.
	//
	// And they mirror their per-viewer scope too (#1172). `modes` is
	// public on a public pile — it is the card's printed text — but
	// `legal_targets` inside it is the ASKING SEAT's answer, for the
	// reason the card's own is: hexproof, shroud, protection and
	// "target opponent" narrow a target set by who is asking. It rides
	// castStamps into one seat's frame and is absent for everybody
	// else, bystanders and spectators included, while `target_mode` —
	// the printed prompt shape — stays public beside `label`.
	TargetMode   string            `json:"target_mode,omitempty"`
	LegalTargets *LegalTargetsView `json:"legal_targets,omitempty"`
	// Clauses is every clause of the option's statement when it has
	// more than one, in printed order. Absent for the one-clause
	// bullet that is nearly every bullet. Added by #764.
	//
	// Per viewer with `legal_targets`, and for the same reason
	// (#1172): each entry is a legal set.
	Clauses []LegalTargetsView `json:"clauses,omitempty"`
	// Cost is CR 702.172a's Spree: this bullet's own additional mana
	// cost, in brace notation, paid only if it is chosen — on top of
	// the card's printed cost and every OTHER chosen bullet's. Empty
	// for an ordinary modal bullet, which is every modal card before
	// S45. Public alongside `label`: it is the printed clause, the
	// same reason `target_mode` is public while `legal_targets` is
	// not. Added by ADR 0065's 2026-09-23 amendment.
	Cost string `json:"cost,omitempty"`
	// Purpose is what this bullet does, as the catalog declares it
	// (ADR 0126 §6): Farewell's "Exile all creatures" is a creature
	// sweep. Public alongside `label`, which says the same in words.
	Purpose *PurposeView `json:"purpose,omitempty"`
	// Pawprints is the bullet's printed {P} count under a pawprint
	// budget (CR 700.2i, #4786): what choosing it once spends of the
	// spec's `pawprints`. Absent for a bullet-point mode. Public.
	Pawprints int `json:"pawprints,omitempty"`
}

// AdditionalCostView is the wire shape of game.AdditionalCost — the
// "As an additional cost to cast this spell, discard a card" clause
// on a card in the viewer's own hand. The client opens its cost
// picker on this before the mode / X / target prompts, because
// that's the order the costs are actually locked in (CR 601.2f
// precedes 601.2h). Added in S21 sub-PR 5.
type AdditionalCostView struct {
	// DiscardCards is how many cards the caster must discard. The
	// picked instance IDs ride back on cast_spell's discard_ids.
	DiscardCards int `json:"discard_cards,omitempty"`
	// DiscardOptions lists the cards in the caster's hand that may pay
	// a discard the clause narrows: "discard a land card" (Magmatic
	// Insight, #5457). min / max are the clause's count. Absent when
	// any card pays (every other discard); present with fewer cards
	// than `min` means the cost cannot be paid right now, which makes
	// the spell uncastable (CR 118.3).
	DiscardOptions *LegalTargetsView `json:"discard_options,omitempty"`
	// DiscardX marks "discard X cards" (Channeled Force, #6145): the
	// count is the announced X, so DemandsX is set too and DiscardCards is
	// absent; the picks on discard_ids number exactly X. DiscardXMax is the
	// largest X the hand pays, absent at 0. A narrowed clause ("discard X
	// land cards") lists its cards on DiscardOptions with min 0 and max
	// that ceiling.
	DiscardX    bool `json:"discard_x,omitempty"`
	DiscardXMax int  `json:"discard_x_max,omitempty"`
	// DiscardAtRandom is how many cards the cost discards at random
	// (Sonic Burst, #5626): the server draws them as the cast is paid (CR
	// 701.9b, 601.2h), so discard_cards is absent and nothing is picked.
	DiscardAtRandom int `json:"discard_at_random,omitempty"`
	// DiscardHand marks "discard your hand" (Kaervek's Spite, #5631): the
	// server discards every other card in hand; nothing is picked.
	DiscardHand bool `json:"discard_hand,omitempty"`
	// SacrificeOptions lists the permanents that may pay a
	// "sacrifice a creature" clause, already filtered to the
	// caster's own board (CR 701.21a). Its min / max are how many
	// the clause sacrifices ("sacrifice two creatures" is 2 / 2,
	// #747), and its cards come in payment order — see
	// sacrificeCostOptions. The picked instance IDs ride back on
	// cast_spell's sacrifice_ids. Absent when the cost has
	// no sacrifice component; present-and-empty means the cost is
	// unpayable, which makes the spell uncastable — unless the
	// count may be zero. ADR 0100 §3: "sacrifice any number of
	// creatures" ships min 0 / max 0, an open count from zero, and
	// "sacrifice X lands" ships count_from_x, the number picked being
	// the x_value the same cast_spell announces.
	SacrificeOptions *LegalTargetsView `json:"sacrifice_options,omitempty"`
	// ExilePermanentLabel / ExilePermanentOptions describe an "exile a
	// creature you control" additional cost (#3402, Soul Exchange): the
	// activated ability's field of the same names, off the same engine
	// walk (game.ExilePermanentsOptionsForEffect). min / max are the
	// clause's count, the cards come in payment order, and the picks ride
	// back on cast_spell as `exile_permanent_ids`. Absent when the cost has
	// no such component; present-and-empty means it cannot be paid right
	// now, which makes the spell uncastable (CR 118.3). Not a target list:
	// a hexproof creature you control is on it (CR 601.2h).
	ExilePermanentLabel   string            `json:"exile_permanent_label,omitempty"`
	ExilePermanentOptions *LegalTargetsView `json:"exile_permanent_options,omitempty"`
	// ReturnLabel / ReturnOptions describe a "return a permanent you
	// control to its owner's hand" additional cost (#5247, Fear of
	// Isolation): the activated ability's fields of the same names, off
	// the same engine walk (game.ReturnToHandOptionsForEffect). min / max
	// are the clause's count, the cards come in payment order, and the
	// picks ride back on cast_spell as `return_ids`. Absent when the cost
	// has no such component; fewer cards than `min` means it cannot be
	// paid right now, which makes the spell uncastable (CR 118.3). Not a
	// target list: a hexproof permanent you control is on it, and so is a
	// tapped one (CR 601.2h).
	ReturnLabel   string            `json:"return_label,omitempty"`
	ReturnOptions *LegalTargetsView `json:"return_options,omitempty"`
	// TapOthersLabel / TapOthersOptions describe a "tap an untapped
	// Vampire you control" additional cost (#3868, New Blood): the
	// activated ability's two fields of the same names, off the same
	// engine walk (game.TapOthersOptionsForEffect). min / max are the
	// clause's count and the cards come in payment order; the picks ride
	// back on cast_spell as `teamwork_ids`, the list escalate's taps use.
	// Absent when the cost has no such component; fewer cards than `min`
	// means it cannot be paid right now, which makes the spell uncastable
	// (CR 118.3). Not a target list: a hexproof Vampire is on it, and so
	// is one that came under the viewer's control this turn (the cost is
	// not the {T} symbol, CR 302.6). "Tap any number of untapped
	// creatures you control" (#3961, Burn at the Stake) ships min 0 and
	// max the number of cards: none is a legal payment.
	TapOthersLabel   string            `json:"tap_others_label,omitempty"`
	TapOthersOptions *LegalTargetsView `json:"tap_others_options,omitempty"`
	// ExileFromHandLabel / ExileFromHandOptions describe a "you may exile
	// any number of blue cards from your hand" additional cost (#3175,
	// March of Swirling Mist): the clause as printed and the caster's hand
	// cards that could pay it (game.HandExileOptionsForEffect), min 0 and
	// max every option — none is always a legal payment, so the cost never
	// makes the spell uncastable. The picks ride back on cast_spell as
	// `exile_from_hand_ids`, and their number is what the card's per-card
	// discount reads.
	ExileFromHandLabel   string            `json:"exile_from_hand_label,omitempty"`
	ExileFromHandOptions *LegalTargetsView `json:"exile_from_hand_options,omitempty"`
	// ExileCostN / Label / Options / Zone describe an "exile six cards
	// from your graveyard" additional cost (#3536, Abhorrent Oculus): the
	// activated ability's four fields of the same names, off the same
	// engine walk (game.ExileCostOptionsForEffect). Options is every card
	// in the caster's graveyard that could pay, in pile order, the spell
	// itself excluded; the picks ride back on cast_spell as `exile_ids`,
	// exactly ExileCostN of them. Absent when the cost has no such
	// component; N present with fewer than N options means it cannot be
	// paid right now, which makes the spell uncastable (CR 118.3). The
	// graveyard is public, so the list is not a private one.
	ExileCostN       int      `json:"exile_cost_n,omitempty"`
	ExileCostLabel   string   `json:"exile_cost_label,omitempty"`
	ExileCostOptions []string `json:"exile_cost_options,omitempty"`
	ExileCostZone    string   `json:"exile_cost_zone,omitempty"`
	// ExileCostX marks "exile X cards from your graveyard" (#1948,
	// Skeletal Scrying, Harvest Pyre): `demands_x` is set too, so the X
	// prompt opens, and the picks on `exile_ids` must number exactly the
	// announced X (ExileCostN is absent). ExileCostXMax is the largest X
	// the graveyard can pay — every option — and is absent at 0 (X = 0
	// is then the only announcement). The server refuses a larger X.
	ExileCostX    bool `json:"exile_cost_x,omitempty"`
	ExileCostXMax int  `json:"exile_cost_x_max,omitempty"`
	// S82 GAP12 (#6479): ExileCostZone "outside" is "exile five ... cards
	// you own ... from outside the game" (Greatest Show in the Multiverse):
	// the options are cards in the caster's own outside-the-game container
	// (PlayerView.sideboard, owner only), so they reach the owner alone.
	// ExileCostSameArtist and ExileCostDistinctNames are the clause's set
	// rule ("with the same artist and different names"): the server refuses
	// a set that breaks it, and a container with no such set leaves the
	// spell uncastable (`payable` false). ExileCostCanName is true when the
	// seat's pool is the card database (ADR 0198), so the cards are named
	// with the outside_cost_name action before the cast.
	ExileCostSameArtist    bool `json:"exile_cost_same_artist,omitempty"`
	ExileCostDistinctNames bool `json:"exile_cost_distinct_names,omitempty"`
	ExileCostCanName       bool `json:"exile_cost_can_name,omitempty"`
	// ExileCostFromTargets marks "collect evidence X, where X is the total
	// mana value of the permanents this spell targets" (#5240, Urgent
	// Necropsy, CR 701.59a): any number of ExileCostOptions (none included)
	// whose total mana value reaches X, and X is only known once the
	// targets are chosen (CR 601.2c before 601.2f), so the client asks for
	// the cards AFTER targeting. ExileCostTargetManaValues is each
	// permanent's mana value as the engine reads it, keyed by instance ID:
	// X is the sum over the distinct permanents picked as targets, and a
	// pick whose cards fall short of it is refused. ExileCostN is absent.
	ExileCostFromTargets      bool           `json:"exile_cost_from_targets,omitempty"`
	ExileCostTargetManaValues map[string]int `json:"exile_cost_target_mana_values,omitempty"`
	// DemandsX marks a "pay X life" clause (Toxic Deluge). The
	// client must open its X prompt for this card even though the
	// printed mana cost has no {X} in it, and the announced X is
	// both the life paid and the number the spell's own text uses.
	// Added in S23.
	DemandsX bool `json:"demands_x,omitempty"`
	// PayLifeX marks the clause whose X is life ("pay X life", Toxic
	// Deluge), which DemandsX alone does not say: blight X, discard X and
	// exile X set that too. PayLifeXMax is the largest X the caster may pay
	// right now (game.PayLifeXCeilingForEffect), absent at 0, so the
	// client's X picker stops where CastSpell does (#8887).
	PayLifeX    bool `json:"pay_life_x,omitempty"`
	PayLifeXMax int  `json:"pay_life_x_max,omitempty"`
	// Label is the clause as printed ("Discard a card"), shown
	// above the picker.
	Label string `json:"label,omitempty"`

	// Branches is an either/or additional cost (ADR 0100 §2): "sacrifice
	// an artifact or discard a card". Each entry is one branch in the
	// same shape as this view — its own discard count, sacrifice
	// options, mana, life and blight — plus its `key` and whether the
	// viewer could pay it right now (`payable`). The caster names the
	// chosen branch's index on cast_spell as `cost_branch`, and pays that
	// branch's cards on the usual lists. A cost with branches carries no
	// components of its own; absent on every other card.
	Branches []AdditionalCostView `json:"branches,omitempty"`
	// Key is a branch's identity ("discard", "mana"). Branches only.
	Key string `json:"key,omitempty"`
	// ManaCost is a branch's mana ("{5}"), in brace notation. It joins
	// the total the auto-tap preview prices once `cost_branch` is sent.
	ManaCost string `json:"mana_cost,omitempty"`
	// PayLife is a branch's fixed "pay N life" (CR 119.4).
	PayLife int `json:"pay_life,omitempty"`
	// Blight is a branch's "blight N" (CR 701.68a), and BlightOptions
	// the viewer's creatures that could take the counters, in the shape
	// OptionalCostView gives an optional blight. The one pick rides
	// cast_spell as `blight_ids`.
	Blight        int               `json:"blight,omitempty"`
	BlightOptions *LegalTargetsView `json:"blight_options,omitempty"`
	// BlightX marks "blight X" (CR 701.68a, Soul Immolation, #2174): the
	// announced X (`demands_x` is set too, so the X prompt opens) is the
	// number of -1/-1 counters, put on the ONE creature named in
	// `blight_ids` out of `blight_options`. BlightXMax is the printed
	// ceiling — the greatest toughness among the viewer's creatures —
	// and is absent at 0 (no creature, so X = 0 is the only
	// announcement). The server refuses a larger X.
	BlightX    bool `json:"blight_x,omitempty"`
	BlightXMax int  `json:"blight_x_max,omitempty"`
	// Reveal marks a branch that reveals a card from the viewer's hand
	// ("reveal an Elf card from your hand") and Behold one that may
	// instead choose a permanent they control (CR 701.20, ADR 0100
	// amendment 2026-10-07). RevealOptions lists the cards that could
	// pay it — hand cards first, then, to behold, permanents — and the
	// one pick rides cast_spell as `reveal_ids`. Present-and-empty means
	// the branch cannot be paid right now.
	Reveal        bool              `json:"reveal,omitempty"`
	Behold        bool              `json:"behold,omitempty"`
	RevealOptions *LegalTargetsView `json:"reveal_options,omitempty"`
	// BeholdExile marks the mandatory "behold a Kithkin and exile it"
	// (#4687, the Lorwyn Eclipsed Champions): `reveal` and `behold` are
	// set too, and the one pick on `reveal_ids` is EXILED with the spell
	// on the stack rather than shown. The permanent the spell becomes
	// returns it to its owner's hand when it leaves.
	BeholdExile bool `json:"behold_exile,omitempty"`
	// Payable marks a branch the viewer could pay right now:
	// game.AdditionalCostBranchPayableLocked, the predicate CastSpell and
	// the bot enumerator ask. Absent means the branch cannot be taken
	// (CR 118.3) — the client shows it disabled. Mana is never asked
	// (CR 601.2g lets the caster tap afterwards). Branches only.
	Payable bool `json:"payable,omitempty"`
	// CounterCostView is "remove any number of +1/+1 counters from among
	// creatures you control" (#6121, Hierophant Bio-Titan): the activated
	// ability's counter block, with the spell being cast as the source the
	// option walk is asked about, the wire names an alternative cost's
	// counters use (#5390), so the client opens the same picker. The picks
	// ride cast_spell's counter_source_ids / counter_counts; none is a
	// legal payment (counter_cost_variable with no counter_cost_n).
	CounterCostView
}

// OptionalCostView is the wire shape of one optional additional cost
// — kicker, multikicker, buyback (CR 601.2b, ADR 0073) — on a card
// the viewer could cast.
//
// Like AlternativeCostView it is an OFFER rather than a demand, and
// unlike it the offers COMPOSE: a cast may claim one alternative cost
// and any number of these, which is why the client renders them as
// toggles beside the alternative-cost radio list rather than as a
// fourth modal in the chain. They are the same question asked at the
// same moment.
//
// `index` is what rides back on cast_spell as an entry in
// `optional_costs`, repeated once per payment for a repeatable one.
// It is a POSITION and not a key, because that is what the engine's
// paid record holds; `key` is here for the client's own labelling.
// SpliceOfferView is one card the caster may splice onto the spell
// being cast (ADR 0202, CR 702.47a).
type SpliceOfferView struct {
	// CardID is the hand card's instance ID — what `splices` names.
	CardID string `json:"card_id"`
	// Name is the card's name.
	Name string `json:"name"`
	// Label is the ability as printed: "Splice onto Arcane {1}{R}".
	Label string `json:"label"`
	// ManaCost is the splice cost, empty when it is not mana.
	ManaCost string `json:"mana_cost"`
	// CostLabel is a splice cost that is not mana as printed, without its
	// full stop ("Sacrifice two Mountains"). The components below are the
	// pickers for it, in the shape and with the meaning the additional
	// cost gives them (#4055, ADR 0202's 2026-10-19 amendment); the picks
	// ride cast_spell in `splice_payments`, entry k paying `splices[k]`,
	// on the field of the same name. Only the component the cost has is
	// present, and the card is offered only when the viewer can pay it.
	CostLabel        string            `json:"cost_label,omitempty"`
	SacrificeLabel   string            `json:"sacrifice_label,omitempty"`
	SacrificeOptions *LegalTargetsView `json:"sacrifice_options,omitempty"`
	ExileCostN       int               `json:"exile_cost_n,omitempty"`
	ExileCostLabel   string            `json:"exile_cost_label,omitempty"`
	ExileCostOptions []string          `json:"exile_cost_options,omitempty"`
	TapOthersLabel   string            `json:"tap_others_label,omitempty"`
	TapOthersOptions *LegalTargetsView `json:"tap_others_options,omitempty"`
	ReturnLabel      string            `json:"return_label,omitempty"`
	ReturnOptions    *LegalTargetsView `json:"return_options,omitempty"`
	// ChoosesOpponent marks "An opponent gains N life": the caster names
	// one of OpponentOptions on `splice_payments[k].opponent`.
	ChoosesOpponent bool     `json:"chooses_opponent,omitempty"`
	OpponentOptions []string `json:"opponent_options,omitempty"`
	// TargetMode, LegalTargets and Clauses are the spliced text's target
	// clause, judged from the spell (CR 702.47c-d). Absent for a text
	// with no target.
	TargetMode   string             `json:"target_mode,omitempty"`
	LegalTargets *LegalTargetsView  `json:"legal_targets,omitempty"`
	Clauses      []LegalTargetsView `json:"clauses,omitempty"`
}

type OptionalCostView struct {
	// Index is the cost's position in the card's OptionalCosts slice
	// — the value the announcement names.
	Index int `json:"index"`
	// Key is "kicker", "multikicker" or "buyback". Not unique: a card
	// with two kicker costs (CR 702.33b, #2153) has two "kicker" offers,
	// told apart by Index and Label.
	Key string `json:"key"`
	// Label is the clause as printed ("Kicker {4}").
	Label string `json:"label,omitempty"`
	// ExclusiveGroup marks the costs of which one announcement pays at
	// most one (S9-12, game.AdditionalCost.ExclusiveGroup): Traverse
	// Valley's "Kicker—Forage" is two offers in the group "forage". The
	// picker unticks the others; the server refuses two. Printed, so
	// public. Absent for every other cost.
	ExclusiveGroup string `json:"exclusive_group,omitempty"`
	// ManaCost is the mana half, in brace notation. Empty for a
	// purely non-mana cost (Constant Mists' "Buyback—Sacrifice a
	// land").
	ManaCost string `json:"mana_cost,omitempty"`
	// MaxTimes is how many times this cost may be paid for one cast:
	// 1 for kicker and buyback, the multikicker cap for multikicker.
	// The client renders a checkbox at 1 and a stepper above it.
	MaxTimes int `json:"max_times,omitempty"`
	// XMin is the floor on the announced X while this cost is paid —
	// Thieving Skydiver's "Kicker {X}. X can't be 0" is 1 (#3232). Absent
	// for a cost with no floor, and meaningful only beside a mana_cost
	// that contains {X}. The server refuses a kicked cast under it; the
	// client's X picker opens at it.
	XMin int `json:"x_min,omitempty"`
	// OpensFlash marks a cost that, when announced, lets the spell be
	// cast as though it had flash (AdditionalCost.AsThoughFlash, CR
	// 601.3c): Quantum Reduction's teamwork, Asinine Antics's "pay {2}
	// more", Molten Exhale's behold (#5207). When the spell is castable
	// now only because of it, a cast that leaves it unticked is refused,
	// so the client can say why and pre-select it.
	OpensFlash bool `json:"opens_flash,omitempty"`
	// Energy is the "pay N {E}" each payment of this cost charges (ADR
	// 0129 §5): Reiterating Bolt's "Replicate—Pay {E}{E}{E}" is 3. For
	// such a cost MaxTimes is capped at the payments the viewer's energy
	// covers (CR 118.3), and EnergyShort is set when it covers none, so
	// the stepper stops where the engine stops accepting the cast.
	Energy      int  `json:"energy,omitempty"`
	EnergyShort bool `json:"energy_short,omitempty"`
	// PayLife is the fixed "pay N life" this cost charges (ADR 0100's
	// 2026-11-20 amendment, #5782): Slaughter's "Buyback—Pay 4 life" is
	// 4, a Defiler's granted "you may pay 2 life" is 2. LifeShort is set
	// when the viewer can't pay it now — a life total below N (CR 119.4)
	// or a rule that stops them paying life — so the client greys the
	// offer the server would refuse.
	PayLife   int  `json:"pay_life,omitempty"`
	LifeShort bool `json:"life_short,omitempty"`
	// DiscardCards and SacrificeOptions are the card-shaped halves,
	// in the same shape and with the same meaning AdditionalCostView
	// gives them — present-and-empty SacrificeOptions means this
	// offer cannot be taken right now.
	DiscardCards     int               `json:"discard_cards,omitempty"`
	SacrificeOptions *LegalTargetsView `json:"sacrifice_options,omitempty"`
	// DiscardOptions lists the hand cards a narrowed discard accepts
	// ("Kicker—{2}{B}, Discard a creature card", Dralnu's Pet, #5615), as
	// AdditionalCostView's does; fewer than min means the offer can't be
	// taken now. DiscardAtRandom is how many cards it discards at random
	// (Flowstone Flood's buyback, #5626), drawn by the server.
	DiscardOptions  *LegalTargetsView `json:"discard_options,omitempty"`
	DiscardAtRandom int               `json:"discard_at_random,omitempty"`

	// ChoosesOpponent marks gift's cost (CR 702.174a, ADR 0089): taking
	// this offer means naming one of OpponentOptions, sent back on
	// cast_spell as `gift_opponent`. OpponentOptions is who may be
	// chosen right now — every other player still in the game. On a
	// gift offer an empty list (which the wire omits) means nobody is
	// left to promise it to and the offer cannot be taken.
	ChoosesOpponent bool     `json:"chooses_opponent,omitempty"`
	OpponentOptions []string `json:"opponent_options,omitempty"`

	// Teamwork is CR 702.194a's number — "tap any number of creatures
	// you control with total power N or more" (#1703). TeamworkOptions
	// is the viewer's untapped creatures that could be tapped for it;
	// present-and-empty means the offer cannot be taken right now,
	// because the whole set does not reach N. The picks ride cast_spell
	// as `teamwork_ids`, and the client sums the cards' `power` exactly
	// as it does for a crew picker.
	Teamwork        int               `json:"teamwork,omitempty"`
	TeamworkOptions *LegalTargetsView `json:"teamwork_options,omitempty"`

	// TapOthersLabel / TapOthersOptions are a replicate cost that taps a
	// permanent (#4092, Psionic Ritual's "Replicate—Tap an untapped
	// Horror you control"): AdditionalCostView's two fields of the same
	// names, off the same engine walk. min / max are what ONE payment
	// taps; paying the offer N times names N times that many on
	// cast_spell's `teamwork_ids`. max_times is capped at the payments
	// the options cover, and an options list shorter than `min` means
	// the offer cannot be taken right now (CR 118.3).
	//
	// A conspire offer (`key` "conspire", CR 702.78a) carries the same two
	// fields for its two creatures, and those picks ride cast_spell's
	// `conspire_ids` instead (#5688): a list apart from `teamwork_ids`,
	// so a spell whose own cost taps permanents there can be conspired
	// too. The options are not narrowed by what the spell's own cost will
	// tap; the cast refuses a permanent named on both lists.
	TapOthersLabel   string            `json:"tap_others_label,omitempty"`
	TapOthersOptions *LegalTargetsView `json:"tap_others_options,omitempty"`

	// ReturnLabel / ReturnOptions are a kicker that returns a permanent
	// (#5358, Chocobo Kick's "Kicker—Return a land you control to its
	// owner's hand"): AdditionalCostView's two fields of the same names,
	// off the same engine walk (game.ReturnToHandOptionsForEffect). min /
	// max are the clause's count; fewer cards than `min` means the offer
	// cannot be taken right now (CR 118.3). Taking it, the caster names
	// the permanent on cast_spell's `return_ids`.
	ReturnLabel   string            `json:"return_label,omitempty"`
	ReturnOptions *LegalTargetsView `json:"return_options,omitempty"`

	// Blight is the N of "you may blight N" (CR 701.68a): put N -1/-1
	// counters on a creature you control. BlightOptions is the
	// viewer's creatures, present-and-empty when they control none (CR
	// 701.68b — they cannot choose to blight). The one pick rides
	// cast_spell as `blight_ids`.
	Blight        int               `json:"blight,omitempty"`
	BlightOptions *LegalTargetsView `json:"blight_options,omitempty"`

	// Reveal / Behold / RevealOptions are a "you may behold a Hero" offer
	// (CR 701.4a, #4642): AdditionalCostView's three fields of the same
	// names, off the same engine walk. RevealOptions is the viewer's
	// cards that could pay it, hand cards first and then permanents;
	// present-and-empty means the offer cannot be taken right now (nothing
	// to behold). Taking it, the caster names exactly one of them on
	// cast_spell as `reveal_ids`.
	Reveal        bool              `json:"reveal,omitempty"`
	Behold        bool              `json:"behold,omitempty"`
	RevealOptions *LegalTargetsView `json:"reveal_options,omitempty"`
	// BeholdTypes marks a behold that chooses its creature type (#5406,
	// CR 601.2b): Celestial Reunion's "choose a creature type and behold
	// two creatures of that type". Each entry is a type the viewer could
	// choose, with the objects that could pay it (hand cards first, then
	// permanents); only types with at least BeholdCount of them are
	// listed, alphabetically. RevealOptions is then every object of
	// every listed type, its min and max BeholdCount; present-and-empty
	// (and BeholdTypes empty) means the offer cannot be taken. Taking it,
	// the caster sends the type as cast_spell's `behold_type` and exactly
	// BeholdCount of that type's cards as `reveal_ids`.
	BeholdCount int                `json:"behold_count,omitempty"`
	BeholdTypes []BeholdTypeOption `json:"behold_types,omitempty"`

	// CollectEvidence is the N of "you may collect evidence N" (CR
	// 701.59a, #5193): exile any number of cards from your graveyard with
	// total mana value N or greater. EvidenceOptions is the viewer's
	// graveyard cards that could be exiled for it, in pile order (min 1,
	// max all of them); present-and-empty when the whole graveyard's total
	// is below N, so the offer cannot be taken (CR 701.59b). Taking it, the
	// caster names cards whose mana values add up to N or more on
	// cast_spell's `exile_ids`; the engine refuses a set that falls short.
	CollectEvidence int               `json:"collect_evidence,omitempty"`
	EvidenceOptions *LegalTargetsView `json:"evidence_options,omitempty"`

	// ExileCostN / ExileCostLabel / ExileCostOptions are a squad cost
	// that exiles cards from the graveyard (#6084, Ruthless Radrat's
	// "Squad—Exile four cards from your graveyard"): AdditionalCostView's
	// three fields of the same names, off the same engine walk. N is what
	// ONE payment exiles; paying the offer k times names k×N of the
	// options on cast_spell's `exile_ids`. max_times is capped at the
	// payments the options cover, and fewer options than N means the
	// offer cannot be taken right now (CR 118.3).
	//
	// A squad cost that discards (Thrill-Kill Disciple's "Squad—{1},
	// Discard a card") carries discard_cards, again per payment: k
	// payments name k×discard_cards hand cards on `discard_ids`, and
	// max_times is capped at what the viewer's hand covers.
	ExileCostN       int      `json:"exile_cost_n,omitempty"`
	ExileCostLabel   string   `json:"exile_cost_label,omitempty"`
	ExileCostOptions []string `json:"exile_cost_options,omitempty"`

	// TapCost is the waterbend clause of a "you may waterbend {N}" offer
	// (CR 701.67, #3999): the TapCostView a hand card's own waterbend
	// ships, sized at the offer's {N}. Taking the offer makes it the
	// cast's tap cost, so the client opens its tap picker from this when
	// the offer is chosen and sends the picks as `tap_ids`. Absent on
	// every other offer.
	TapCost *TapCostView `json:"tap_cost,omitempty"`

	// TargetMode / LegalTargets / Clauses are the target clause the
	// spell has WHEN THIS COST IS PAID — a gift's "if the gift was
	// promised, instead … target …" (CR 702.174m) — in exactly the
	// shape AlternativeCostView gives cleave. All absent when paying
	// the cost leaves the card's own clause alone, which is every
	// kicker and buyback. Per viewer, like every legal set here.
	TargetMode   string             `json:"target_mode,omitempty"`
	LegalTargets *LegalTargetsView  `json:"legal_targets,omitempty"`
	Clauses      []LegalTargetsView `json:"clauses,omitempty"`

	// PaidSetTargets is the target clause for each COMBINATION of
	// several optional costs paid together (S10-15, Cleaver Blow's
	// multicleave, game.PaidSetTargets): `costs` are the offer indices
	// whose payment changes the clause, and `sets[m]` is the clause when
	// exactly the costs whose bit is set in m are paid (bit k is
	// costs[k]). Stamped on the first of those offers only; while it is
	// present no offer carries its own target_mode, and the client picks
	// the entry the ticked offers name. Absent on every other card.
	PaidSetTargets *PaidSetTargetsView `json:"paid_set_targets,omitempty"`
}

// PaidSetTargetsView is OptionalCostView.PaidSetTargets.
type PaidSetTargetsView struct {
	Costs []int                 `json:"costs"`
	Sets  []TargetClauseSetView `json:"sets"`
}

// TargetClauseSetView is one combination's clause: the target mode,
// legal set and clause list, in the shape an offer's own clause has.
type TargetClauseSetView struct {
	TargetMode   string             `json:"target_mode,omitempty"`
	LegalTargets *LegalTargetsView  `json:"legal_targets,omitempty"`
	Clauses      []LegalTargetsView `json:"clauses,omitempty"`
}

// AlternativeCostView is the wire shape of one game.AlternativeCost
// — "you may cast this spell for its overload / evoke / cleave cost"
// — on a card in the viewer's own hand or command zone. Added in
// S22.
//
// Unlike AdditionalCostView this is an OFFER, not a demand: the
// client shows a picker with "pay the printed cost" alongside each
// entry, and a cast that names none is the ordinary case. `key` is
// what rides back on cast_spell as `alternative_cost`.
type AlternativeCostView struct {
	// Key is the stable identifier the cast names to claim this
	// cost.
	Key string `json:"key"`
	// Label is the clause as printed ("Overload {4}{R}").
	Label string `json:"label,omitempty"`
	// CastsFace is the printed face this offer casts, when it is not
	// the face the card shows: disturb's back face (CR 702.146a), and
	// More Than Meets the Eye's (CR 702.162a, ADR 0152 §5). The
	// picker names that face and the bot prices it. Absent for every
	// offer that casts the face as it sits.
	CastsFace int `json:"casts_face,omitempty"`
	// ManaCost is what this cost charges, in brace notation. Empty
	// means free.
	ManaCost string `json:"mana_cost,omitempty"`
	// TargetMode / LegalTargets describe the target clause the spell
	// has WHEN THIS COST IS PAID, already resolved against the
	// alternative cost's rewrite — cleave's wider clause, or the
	// card's own when the cost leaves it alone. Both absent when
	// paying the cost leaves the spell with no targets at all
	// (overload), which is why the client can key off their presence
	// rather than reasoning about the rewrite itself.
	//
	// `legal_targets` is PER VIEWER (#1172), like every other legal
	// set on this surface: the offer itself is a printed price and
	// stays public on a public pile, but the clause it leaves the
	// spell with is resolved against the board for the seat the stamp
	// was built for. `target_mode` is the printed shape of that clause
	// and stays public with the rest of the offer.
	TargetMode   string            `json:"target_mode,omitempty"`
	LegalTargets *LegalTargetsView `json:"legal_targets,omitempty"`
	// Clauses is every clause of that statement when it has more than
	// one (#764), each with its own legal set: awaken's rewrite is the
	// spell's own clause followed by "target land you control" (ADR
	// 0135 §3), and the client walks them in order. Absent for a
	// single-clause statement, where legal_targets is the whole answer.
	// Per viewer, like legal_targets.
	Clauses []LegalTargetsView `json:"clauses,omitempty"`

	// Life is the "pay N life" half of the cost (Force of Will's 1,
	// Snuff Out's 4). Zero — absent — for the costs that charge none.
	// The server enforces the life total; this is for the label.
	Life int `json:"life,omitempty"`

	// OpponentGainsLife is the "have an opponent gain N life" half of
	// the cost (#6256, Invigorate's 3), with OpponentOptions the
	// opponents who could be given it — the ones who can gain life (CR
	// 614.17b). Taking the offer means naming one of them, sent back on
	// cast_spell as `alt_cost_opponent`. An empty list (which the wire
	// omits) beside a non-zero amount means nobody can gain the life
	// and the offer cannot be taken (CR 118.3). Public with the rest of
	// the offer.
	OpponentGainsLife int      `json:"opponent_gains_life,omitempty"`
	OpponentOptions   []string `json:"opponent_options,omitempty"`

	// Energy is the "pay N {E}" half of the cost (ADR 0129 §5): Nissa,
	// Worldsoul Speaker's eight, Primal Prayers' one, Amped Raptor's
	// "equal to its mana value". Absent for the costs that charge none.
	// Like Life, for the label: an offer the caster is short of energy
	// for is not offered at all (CR 118.3).
	Energy int `json:"energy,omitempty"`

	// PayOptions is the set of cards that can pay the cost's
	// card-shaped half: the blue cards in the caster's hand for Force
	// of Will, the Islands they control for Daze. The chosen instance
	// ID rides back on cast_spell as `alt_cost_ids`.
	//
	// Absent when the cost charges no cards, which is every S22
	// keyword. Present-and-empty means the caster has nothing that
	// can pay — the offer is visible but unusable, which is the
	// honest thing to show for a Force of Will held with no other
	// blue card.
	//
	// Like the additional cost's sacrifice_options this is NOT a
	// target list: a cost does not target (CR 601.2h), so hexproof
	// and shroud never narrow it.
	//
	// PER VIEWER all the same (#1172). The list is picked out by "you
	// control" / "your hand" / "your graveyard" predicates, so it
	// answers "what may YOU pay" and is the asking seat's answer even
	// though nothing about targeting narrowed it. #1169 said as much
	// about a hand, where the whole offer list is dropped for a viewer
	// who was merely shown one card; this is the same sentence on a
	// public pile, where the offer stays and the list does not.
	PayOptions *LegalTargetsView `json:"pay_options,omitempty"`

	// PayOrdered marks an offer whose `pay_options` are already in the
	// engine's policy-neutral payment order and whose count is fixed, so
	// the first `min` of them is a sensible default payment: escape's
	// "exile N other cards from your graveyard" (#9889), ordered as
	// delve's options are (dead cards first, cards with a graveyard use
	// last). The picker offers "Choose for me", which fills in those
	// cards and never confirms. Absent for every other offer. Additive.
	PayOrdered bool `json:"pay_ordered,omitempty"`

	// PayDefault is the "Choose for me" set of an offer that exiles any
	// number of graveyard cards up to a floor (#9954): collect evidence N
	// as the price (`collect_evidence`) and Nethergoyf's card-type floor
	// (`card_types_at_least`). It is game.ExileCostCheapestSufficientForEffect's
	// pick over `pay_options`, which ship in delve's payment order (cards
	// the caster can still use from the graveyard last, CR 113.6): the
	// prefix that reaches the mana value N, or a minimal set that reaches
	// N card types. A subset of `pay_options`, filled into the picker and
	// never confirmed. Absent when the graveyard can't reach the floor and
	// for every other offer. Per viewer, like `pay_options`. Additive.
	PayDefault []string `json:"pay_default,omitempty"`

	// SacrificeOptions is the cost's card-shaped half when that half
	// is a SACRIFICE (#1727) — Dread Return's "Flashback—Sacrifice
	// three creatures", Fireblast's two Mountains. The same block, in
	// the same payment order and with the same min / max, that the
	// additional cost's `sacrifice_options` ships (sacrificeCostOptions),
	// so the client opens the one sacrifice picker it already has, with
	// its "Choose for me". The chosen instance IDs still ride back on
	// cast_spell as `alt_cost_ids` — the offer's list, not the
	// additional cost's `sacrifice_ids`.
	//
	// Set INSTEAD of `pay_options`, never beside it: an offer has one
	// card component. Absent for every offer that sacrifices nothing.
	// An offer the caster cannot pay (fewer permanents than the count)
	// is not stamped at all — CastOffersForLocked drops it — so a
	// flashback that cannot be paid is a card that is not castable
	// from the graveyard. Per viewer, like `pay_options` (#1172).
	SacrificeOptions *LegalTargetsView `json:"sacrifice_options,omitempty"`
	// ExilePermanentLabel / ExilePermanentOptions are an offer's second,
	// battlefield component (S9-12): Lunar Hatchling's "Escape—{4}{G}{U},
	// Exile a land you control, Exile five other cards from your
	// graveyard". The additional cost's two fields of the same names, off
	// the same walk (exilePermanentCostOptions): the client opens the same
	// picker after the offer's own, and the picks ride cast_spell as
	// `exile_permanent_ids`. Beside `pay_options`. Absent for every other
	// offer; the options are per viewer, so the public copy drops them.
	ExilePermanentLabel   string            `json:"exile_permanent_label,omitempty"`
	ExilePermanentOptions *LegalTargetsView `json:"exile_permanent_options,omitempty"`

	// Discards marks an offer whose `pay_options` are DISCARDED rather
	// than exiled or returned (ADR 0135 §2): retrace's land card, Snag's
	// Forest card, Foil's two cards. The client words its prompt
	// "Discard …", and a policy prices the discard's payoffs (Mary Read's
	// Treasure for an Island). Absent for every other offer. Public with
	// the rest of the printed offer.
	Discards bool `json:"discards,omitempty"`

	// Behold marks an offer whose `pay_options` are BEHELD (#4689, CR
	// 701.4a): Kindle the Inner Flame's "Behold three Elementals". The
	// options are the matching cards in the caster's hand and the matching
	// permanents they control, min and max both the count; the picks ride
	// `alt_cost_ids`, a hand card is revealed and nothing moves or taps. The
	// client words its prompt "Behold", and a policy charges nothing for
	// them. Absent for every other offer. Public with the rest of the
	// printed offer.
	Behold bool `json:"behold,omitempty"`

	// CollectEvidence is the N of an offer whose price is "collect
	// evidence N" (CR 701.59a; Conspiracy Unraveler's granted "collect
	// evidence 10 rather than pay the mana cost"). `pay_options` are the
	// caster's graveyard cards, the spell excluded, min 1 and max all of
	// them; the picks ride `alt_cost_ids` and are enough once their total
	// mana value is N or more. The engine refuses a set that falls short.
	// The wire name the optional collect evidence offer carries. Absent
	// for every other offer. Public with the rest of the printed offer.
	CollectEvidence int `json:"collect_evidence,omitempty"`

	// CardTypesAtLeast is the floor of an offer whose price exiles "any
	// number of other cards from your graveyard with N or more card types
	// among them" (#6084, Nethergoyf's escape; CR 702.138a). `pay_options`
	// are the caster's graveyard cards, the spell excluded, min 1 and max
	// all of them; the picks ride `alt_cost_ids` and are enough once the
	// distinct card types among them number N or more, each card's types
	// as `pay_card_types` lists them. The engine refuses a set that falls
	// short. Absent for every other offer. Public with the rest of the
	// printed offer.
	CardTypesAtLeast int `json:"card_types_at_least,omitempty"`

	// PayCardTypes is each `pay_options` card's card types (CR 205.2a) as
	// the engine counts them for `card_types_at_least`: its printed types
	// in the graveyard, a modal double-faced card's front face (CR
	// 712.8a). Keyed by instance ID. Absent unless `card_types_at_least`
	// is set. Per viewer, like `pay_options`.
	PayCardTypes map[string][]string `json:"pay_card_types,omitempty"`

	// TapOptions is the cost's card-shaped half when that half TAPS
	// permanents (ADR 0135 §1, #2030): Orim's Cure's "tap an untapped
	// creature you control", Battle Screech's three white creatures,
	// Zahid's artifact. The untapped permanents the caster controls that
	// match the clause, in payment order, with min and max both the
	// count — the block an activated ability's `tap_others_options`
	// ships (tapOthersCostOptions), so the client opens the same tap
	// picker. The picks ride cast_spell as `alt_cost_ids`.
	//
	// Set instead of `pay_options` and `sacrifice_options`, never beside
	// them: an offer has one card component. A cost does not target (CR
	// 601.2h), so hexproof never narrows it, and a creature that arrived
	// this turn is listed (CR 302.6). An offer the board can't pay is not
	// stamped at all (#695). Per viewer, like `pay_options` (#1172).
	TapOptions *LegalTargetsView `json:"tap_options,omitempty"`

	// ReducesByManaValue marks an emerge offer (ADR 0135 §4, CR
	// 702.119a): the permanent picked from `sacrifice_options` reduces
	// the cost by its mana value, so the picker shows each candidate's
	// price (`sacrifice_prices`) and the auto-tap preview is asked with
	// the pick. Absent for every other offer.
	ReducesByManaValue bool `json:"reduces_by_mana_value,omitempty"`

	// SacrificePrices is an emerge offer's price per candidate, keyed by
	// the instance IDs in `sacrifice_options`: the candidate's mana value
	// and the mana the cast pays with it sacrificed ("{1}{U}{U}" for
	// Elder Deep-Fiend over a four-drop), priced by the engine's one
	// pricer — commander tax and the board's cost modifiers included,
	// before convoke or delve. Absent for every other offer. Per viewer,
	// like `sacrifice_options`.
	SacrificePrices map[string]AltCostPriceView `json:"sacrifice_prices,omitempty"`

	// ReducesByPower marks a harmonize offer (#3931, CR 702.180a): the
	// creature picked from `tap_options` (min 0, max 1: tapping none is
	// legal) reduces the cost by its power, so the picker shows each
	// candidate's price (`tap_prices`) and the auto-tap preview is asked
	// with the pick. Absent for every other offer.
	ReducesByPower bool `json:"reduces_by_power,omitempty"`

	// TapPrices is a harmonize offer's price per candidate, keyed by the
	// instance IDs in `tap_options`: the creature's power and the mana
	// the cast pays with it tapped, priced as SacrificePrices is. Absent
	// for every other offer. Per viewer, like `tap_options`.
	TapPrices map[string]AltCostTapPriceView `json:"tap_prices,omitempty"`

	// TurnedUpTargets is, on a face-down offer (morph, megamorph,
	// disguise), the instance IDs the card's own "when this is turned
	// face up" trigger (CR 708.8) could target now (#7585): what a
	// face-up cast gives up. Not a target of the cast. Absent for a card
	// with no such trigger, and for one with nothing to target. Per
	// viewer, like `legal_targets`.
	TurnedUpTargets []string `json:"turned_up_targets,omitempty"`

	// TurnUpCost is, on a face-down offer, the mana that turns the
	// permanent face up later (CR 702.37e, 702.168d): the morph,
	// megamorph or disguise cost printed on the card, in brace notation
	// (#7635). Not part of this cast's price. Absent when the cost is not
	// mana.
	TurnUpCost string `json:"turn_up_cost,omitempty"`

	// CounterCost* are the offer's counter-removal component (#5390):
	// Quilled Greatwurm's "removing six counters from among creatures you
	// control". The fields an activated ability's counter cost ships
	// (CounterCostView), with the same wire names, so the client opens the
	// one counter picker it already has: the count, the printed kind
	// (absent for any kinds), the "from" clause, among, and the options.
	// The payment rides cast_spell as `counter_source_ids` /
	// `counter_counts` / `counter_kind` / `counter_kinds`, never
	// `alt_cost_ids`. All absent for an offer that removes no counters.
	//
	// The count, kind, clause and shape are printed and public with the
	// offer on a pile; `counter_cost_options` and `counter_cost_max` are
	// the viewer's own creatures, per viewer like `pay_options` (#1172).
	CounterCostN        int                     `json:"counter_cost_n,omitempty"`
	CounterCostKind     string                  `json:"counter_cost_kind,omitempty"`
	CounterCostSelf     bool                    `json:"counter_cost_self,omitempty"`
	CounterCostLabel    string                  `json:"counter_cost_label,omitempty"`
	CounterCostAmong    bool                    `json:"counter_cost_among,omitempty"`
	CounterCostVariable bool                    `json:"counter_cost_variable,omitempty"`
	CounterCostMax      int                     `json:"counter_cost_max,omitempty"`
	CounterCostOptions  []CounterCostOptionView `json:"counter_cost_options,omitempty"`

	// PayLabel is the picker's prompt copy for PayOptions,
	// SacrificeOptions or TapOptions ("a blue card", "an Island you
	// control", "three creatures"). Absent when there is nothing to pick.
	PayLabel string `json:"pay_label,omitempty"`

	// XLockedAtZero is CR 107.3b for THIS offer: the card prints an
	// {X} in its mana cost and this cost does not, so claiming it
	// fixes X at 0 and the client must not open its X picker. Absent
	// — the overwhelming majority — means X is announced as usual.
	//
	// Server-computed (game.CastCost.LocksXAtZero) rather than
	// re-derived from `mana_cost` on the client, so the rule has one
	// statement and the picker cannot disagree with the announce
	// gate that would reject what it collected. Added for #831.
	XLockedAtZero bool `json:"x_locked_at_zero,omitempty"`

	// PhyrexianSymbols is CR 107.4's "or 2 life" count for THIS
	// offer's cost, the same field CardView carries for the printed
	// one (#916): claiming the offer replaces the mana cost, so it
	// replaces the ceiling on `phyrexian_life` too. Absent for every
	// offer that prints no Phyrexian symbol, which is all of them
	// today — shipped because the field the client reads must not
	// depend on which cost is being paid.
	PhyrexianSymbols int `json:"phyrexian_symbols,omitempty"`
	// PhyrexianGranted is how many of `phyrexian_symbols` are payable
	// with life only because the viewer controls a life-for-mana
	// grant — K'rrik's "for each {B} in a cost, you may pay 2 life"
	// (ADR 0131) — rather than because the cost prints a Phyrexian
	// symbol. Zero, and omitted, for every viewer without such a
	// permanent. The client uses it to ask about life only when mana
	// falls short and to label the always-available entry.
	PhyrexianGranted int `json:"phyrexian_granted,omitempty"`

	// Purpose is what the spell does when cast for THIS cost, where
	// that differs from the card's own `purpose` (ADR 0126 §6):
	// overload turns Cyclonic Rift into a bounce sweep. Absent for an
	// offer that leaves the effect alone. Public with the rest of the
	// printed offer.
	Purpose *PurposeView `json:"purpose,omitempty"`

	// TimingClosed says the engine will refuse THIS offer right now for
	// timing (CR 307.1) even though its zone and payability both check
	// out — #1686. Every S22 keyword here answers to the card's own
	// printed timing (or a wider per-player grant) the same way the
	// printed cost does, so this stays false for them; a live miracle
	// grant is the first offer with a clock of its own — TimingFlash for
	// its own claim — that can disagree with the printed cost's, and
	// CastPermission.ForClaim is what is asked to find out.
	//
	// The same negative shape CastSurfaceView.PrintedCostTimingClosed
	// and ActivatedAbilityView.TimingClosed use: omitempty keeps it off
	// every offer the engine has no objection to right now, which is
	// every offer that isn't gated on a grant with its own timing. The
	// picker drops an offer this is set on exactly as it drops the
	// printed row when PrintedCostTimingClosed is set.
	TimingClosed bool `json:"timing_closed,omitempty"`

	// OpensFlashRequired is CastSurfaceView.OpensFlashRequired for THIS
	// claim (#5363, CR 601.3c): the engine accepts it right now only
	// with an optional cost marked `opens_flash` announced (Asinine
	// Antics through Omniscience at instant speed). TimingClosed is then
	// false, since the claim can be taken.
	OpensFlashRequired bool `json:"opens_flash_required,omitempty"`

	// XMax is the largest X the viewer may announce while claiming THIS
	// offer, set only for an offer that carries a ceiling of its own
	// (#3225: Silver Scrutiny's "as though it had flash if X is 3 or
	// less", CR 601.3b) and already folded with the card's printed
	// `x_max` — the same number CastSpell refuses above. The X picker
	// reads it for the claimed offer; the card's own `x_max` still
	// bounds the cast for the printed cost. Absent for every other offer.
	XMax *int `json:"x_max,omitempty"`
}

// TapCostView is the wire shape of game.TapPermanentsCost — the
// "tap permanents you control to help pay for this" clause that
// convoke and waterbend share — on a card in the viewer's own hand
// or command zone. Added in S22.
//
// Like an alternative cost this is an OFFER, not a demand: "you MAY
// tap any number", and a cast that taps nothing and pays the whole
// cost with mana is always legal. Unlike one, it does not replace
// anything — it spends against a cost that is still owed. The picked
// instance IDs ride back on cast_spell as `tap_ids`.
type TapCostView struct {
	// Key names the mechanic on the wire ("convoke", "waterbend").
	Key string `json:"key"`
	// Label is the clause as printed ("Convoke", "Waterbend {X}").
	Label string `json:"label,omitempty"`
	// Options are the untapped permanents that may be tapped, already
	// filtered to the viewer's own board. Present-and-empty means
	// there is nothing to tap, which is not an error — the caster
	// pays the whole cost with mana.
	Options *LegalTargetsView `json:"options,omitempty"`
	// ColorClause is convoke's "or one mana of that creature's
	// color". The client shows it in the picker's hint so a player
	// can see why tapping a white creature at a {W} is worth more
	// than tapping a colorless one. Absent for waterbend, where every
	// permanent pays exactly {1}.
	ColorClause bool `json:"color_clause,omitempty"`
	// Untaps marks untap convoke (Shadowmoor Draw Spell, S8-31): the
	// options are the viewer's TAPPED creatures, and each one picked is
	// untapped to pay. Absent for every other tap cost.
	Untaps bool `json:"untaps,omitempty"`
	// Max is how many permanents may be tapped: the mana value of
	// what the cast owes. 0 means "derive it from the announced X" —
	// a waterbend {X} cost, whose size the caster has not chosen yet
	// when this snapshot is built.
	Max int `json:"max,omitempty"`
	// DemandsX marks a keyword cost that carries its own {X}
	// (waterbend {X}) on a card whose PRINTED cost has none.
	// Waterbender's Restoration costs {U}{U} and still needs the X
	// prompt; without this the client would never open it.
	DemandsX bool `json:"demands_x,omitempty"`
}

// PayCardsView is a pay-unless prompt's non-mana payment (ADR 0108 §5):
// what it does, how many cards it takes, and which cards could pay it
// right now.
type PayCardsView struct {
	// Action is "discard", "sacrifice", "exile_graveyard" (ADR 0187
	// §3), "tap" (#1997: tap untapped permanents you control) or
	// "minus_one_counter" (#5746: put a -1/-1 counter on each of the
	// named permanents you control).
	Action string `json:"action"`
	// Count is exactly how many of Options one payment names.
	Count int `json:"count"`
	// Options are the instance IDs that could pay: the chooser's hand
	// for a discard, the permanents of the clause's kind they control
	// for a sacrifice (in the payment order "Choose for me" uses), the
	// untapped ones of the clause's kind they control for a tap, the
	// ones of the clause's kind they control that can have a counter put
	// on them for a minus_one_counter, the
	// chooser's own graveyard for an exile_graveyard. Only a discard's
	// are withheld from the other seats: a sacrifice's and a
	// graveyard's are public. Present-and-empty when there is nothing
	// to pay with.
	Options []string `json:"options"`
	// Picks is "players" when Options are SEAT ids and not cards
	// (#6189: "an opponent gains 1 life", "have an opponent create a
	// token"). Absent for every card payment.
	Picks string `json:"picks,omitempty"`
	// Repeats marks a payment one option may pay more than once
	// (#6189, CR 702.24a: a cumulative upkeep makes each choice
	// separately for each age counter, so one creature may take two
	// counters). Absent for every other payment.
	Repeats bool `json:"repeats,omitempty"`
	// TotalPower is set for a "sacrifice_total_power" payment (#6187,
	// Phyrexian Dreadnought): the answer names any number of Options,
	// at least one, whose Powers add up to TotalPower or more. Count is
	// then 0 and unused.
	TotalPower int `json:"total_power,omitempty"`
	// Powers is each option's power now, keyed by instance ID, for a
	// "sacrifice_total_power" payment. Absent for every other.
	Powers map[string]int `json:"powers,omitempty"`
	// GroupSize is set for a "graveyard_library_bottom" payment (#6121,
	// Jötun Grunt's "two cards from a single graveyard"): the Options are
	// the cards in every graveyard, and the picks from each graveyard must
	// number a multiple of GroupSize. Absent for every other payment.
	GroupSize int `json:"group_size,omitempty"`
}

// PayStateView is a pay-unless payment that names nothing and is not
// mana (#6189): what it does, how much of it, and whether the chooser
// can make it right now.
type PayStateView struct {
	// Action is "counters_on_source", "draw", "exile_library_top" or
	// "land_drop" (S10-15: give up that many land plays this turn).
	Action string `json:"action"`
	// Count is how many counters, cards drawn or cards exiled.
	Count int `json:"count"`
	// Payable is whether the chooser can pay (CR 118.3): a library with
	// the cards, a permanent that can have counters put on it. A draw is
	// always payable.
	Payable bool `json:"payable"`
}

// PayOptionView is one branch of an either payment (ADR 0187 §5).
type PayOptionView struct {
	// Action is the branch's kind: "sacrifice", "discard",
	// "exile_graveyard", "life", "damage", "energy", "nothing" or — #4566,
	// a ward with two ways to pay — "mana", answered with `pay_option`
	// alone and paid from the pool and the auto-tapper like a plain mana
	// pay-unless. Words then reads "pay {2}".
	Action string `json:"action"`
	// Count is how many cards one payment names, or the amount of life,
	// damage or energy.
	Count int `json:"count,omitempty"`
	// Words names the branch as a verb phrase: "sacrifice two lands",
	// "take 5 damage".
	Words string `json:"words"`
	// Payable is whether the chooser can make this branch right now
	// (CR 118.3): enough cards to name, enough life, or a damage branch,
	// which is always payable. An unpayable branch is shown greyed.
	Payable bool `json:"payable"`
	// Options are the instance IDs that could pay a branch that names
	// cards, as PayCardsView.Options are: a discard's go to the chooser
	// only. Absent for a branch that names nothing, and when there are
	// none.
	Options []string `json:"options,omitempty"`
}

// PayAmountView is the wire shape of a "pay_amount" prompt (ADR 0129
// §3): how much energy the chooser may pay, or — since the ADR's
// amendment of 2026-10-09 (#1941) — how much life, or a number that is
// chosen and not paid.
type PayAmountView struct {
	// Min is 0 for "any amount" and 1 for "one or more".
	Min int `json:"min"`
	// Max is the chooser's energy (or life) when the prompt was asked,
	// or the printed ceiling. With no_max it is the engine's overflow
	// guard, which a client need not draw.
	Max int `json:"max"`
	// Goal is the smallest amount that reaches the card's own threshold
	// (Harnessed Lightning: the target's toughness), or 0 for none. The
	// stepper starts there.
	Goal int `json:"goal,omitempty"`
	// Unit says what each counter paid buys: "damage", "counters",
	// "cards", "power", "tax" or "other".
	Unit string `json:"unit"`
	// Resource is what each point costs the chooser: "energy", "life"
	// or "none" (a number chosen and not paid). Absent reads as energy.
	// A payment may be declined with 0; a number that is not paid is
	// min..max alone.
	Resource string `json:"resource,omitempty"`
	// NoMax is a number with no printed ceiling (Volcano Hellion).
	NoMax bool `json:"no_max,omitempty"`
	// Marks are further numbers the card names as meaningful, ascending:
	// the chooser's life total for Volcano Hellion.
	Marks []int `json:"marks,omitempty"`
	// SelfDamage says each point is also dealt to the chooser.
	SelfDamage bool `json:"self_damage,omitempty"`
}

// AssistOfferView is a spell with assist's offer to its caster
// (ADR 0150 §5).
type AssistOfferView struct {
	// Max is the generic part of the total cost for the default
	// announcement out of this zone (commander tax and cost modifiers
	// included): "up to {Max}". The prompt to the helper caps it again
	// at what they can make.
	Max int `json:"max"`
	// Players are the players the caster may ask: every other player
	// still in the game, in seat order.
	Players []string `json:"players"`
}

// AssistPromptView marks a pay_amount as an assist helper's prompt
// (ADR 0150 §5). Public: the caster's dock shows a waiting line from
// it, and every other seat a read-only one.
type AssistPromptView struct {
	// Caster is the player casting the spell; the prompt's chooser is
	// the helper.
	Caster string `json:"caster"`
	// Spell is the card being cast, SpellName its name and ManaCost its
	// total cost as announced ("{3}{B}").
	Spell     string `json:"spell"`
	SpellName string `json:"spell_name"`
	ManaCost  string `json:"mana_cost,omitempty"`
	// Generic is the generic part of the total cost. The prompt's own
	// max is the most the helper can pay, which may be less.
	Generic int `json:"generic"`
}

// DelveView is the wire shape of a card's delve (CR 702.66, ADR 0100
// §4): the graveyard cards the caster may exile, and a hint of how
// many.
type DelveView struct {
	// Options are the cards in the caster's own graveyard that may be
	// exiled, in the server's payment order (lands first, then cards
	// with no graveyard use, then cards that can be cast or have an
	// ability that works from there, oldest first) —
	// the order a bot with no fuel policy pays from, which is what the
	// picker's "Choose for me" button fills from (ADR 0100 owner
	// decision 2). The spell itself is never among them.
	Options *LegalTargetsView `json:"options,omitempty"`
	// Max is the delve budget for the DEFAULT announcement — this
	// zone, no alternative or optional cost, X = 0, nothing tapped —
	// and is a hint only. The picker's real cap is the auto-tap
	// preview's `delve_budget`, priced for the announcement as it
	// stands, because a kicker, an X or a convoke tap all change it.
	Max int `json:"max,omitempty"`
}

// LoyaltyPayView is the wire shape of a loyalty-as-mana grant (S82
// GAP12, #6479): who may pay and how much each has.
type LoyaltyPayView struct {
	// Walkers are the planeswalkers the caster controls with any loyalty,
	// in battlefield order. Their names and art are on the battlefield.
	Walkers []LoyaltyWalkerView `json:"walkers"`
	// Max is the loyalty budget for the DEFAULT announcement (this zone,
	// X = 0, nothing tapped), a hint only; the picker's real cap is the
	// auto-tap preview's `loyalty_budget`, priced for the announcement as
	// it stands.
	Max int `json:"max,omitempty"`
}

// LoyaltyWalkerView is one planeswalker a loyalty payment may name.
type LoyaltyWalkerView struct {
	ID      string `json:"id"`
	Loyalty int    `json:"loyalty"`
}

// DamageAssignmentView is the wire shape of the CR 510.1c
// multi-blocker damage-assignment prompt. The attacker's
// controller orders the blockers and assigns damage across them
// (with at-least-lethal-in-order enforcement); with trample, the
// leftover spills to the defending player. Added in S18 sub-PR 3.
type DamageAssignmentView struct {
	AttackerCardID string   `json:"attacker_card_id"`
	BlockerCardIDs []string `json:"blocker_card_ids"`
	AttackerPower  int      `json:"attacker_power"`
	AllowTrample   bool     `json:"allow_trample,omitempty"`
	// AsThoughUnblocked is Wolverine, Claws Out's "you may have [it] assign
	// its combat damage as though it weren't blocked" (CR 510.1c): besides the
	// division among blocker_card_ids the answer may put the whole
	// attacker_power on what the attacker attacks (every blocker 0 and
	// trample_to_player = attacker_power), with no lethal damage owed to any
	// blocker. blocker_card_ids may be empty. The client shows the player row
	// and never auto-sends the suggested split.
	AsThoughUnblocked bool `json:"as_though_unblocked,omitempty"`
	HasDeathtouch     bool `json:"has_deathtouch,omitempty"`
	// BlockerDivides marks the CR 510.1d prompt (#1706): the card
	// named by attacker_card_id is a BLOCKER that blocks two or more
	// attackers, blocker_card_ids are those attackers, and its
	// controller divides its damage among them as they choose — no
	// order to keep and no trample.
	BlockerDivides bool `json:"blocker_divides,omitempty"`
	// Banding marks a division handed to the OTHER player by banding
	// (ADR 0224): the defending player divides an attacker's damage among
	// their blockers when one of them has banding (CR 702.22j), and the
	// active player divides a blocker's damage among their attackers when
	// it blocks one with banding (CR 702.22k). The chooser is not the
	// controller of attacker_card_id. No trample, and covers_lethal is
	// never set, so the prompt is never sent unasked.
	Banding bool `json:"banding,omitempty"`
	// DefenderAssignsBy names the permanent whose static, rather than
	// banding, hands an attacker's division to the defending player
	// (Defensive Formation, #6192). Set with banding; display only.
	DefenderAssignsBy string `json:"defender_assigns_by,omitempty"`
	// OneCreature marks an unblocked attacker that may assign its combat
	// damage to a creature the defending player controls (Cunning Giant,
	// #6192): blocker_card_ids are those creatures, as_though_unblocked is
	// set, and the answer is all of attacker_power on exactly one of them
	// or all of it as trample_to_player.
	OneCreature bool `json:"one_creature,omitempty"`
	// AmongDefender marks an attacker that may divide its combat damage
	// as its controller chooses among the defending player and any
	// creatures that player controls, blocked or not (Butcher Orgg; S82
	// seam S10-19): blocker_card_ids are those creatures, its blockers
	// first, and trample_to_player is the defending player's share. Any
	// split that adds up to attacker_power is accepted, with no lethal
	// damage owed. usual_target_card_id, when set, is the planeswalker or
	// battle it attacks, listed last in blocker_card_ids: damage on it is
	// the ordinary assignment (all of it when unblocked; for a trampler,
	// lethal on each blocker and the rest on it) and nothing may go to the
	// player or another creature with it.
	AmongDefender     bool   `json:"among_defender,omitempty"`
	UsualTargetCardID string `json:"usual_target_card_id,omitempty"`
	// #2956 (ADR 0147): the canonical split, legal.CanonicalDamageSplit,
	// which the bots answer with. The client pre-fills the prompt with
	// it, and sends it unasked when covers_lethal is set and the
	// player's "Auto-assign combat damage" setting is on. Lethal is
	// what the split counts as lethal for each blocker, indexed like
	// blocker_card_ids. All three are a suggestion:
	// ResolveDamageAssignment still checks whatever the client sends.
	Suggested    *DamageSplitView `json:"suggested,omitempty"`
	Lethal       []int            `json:"lethal,omitempty"`
	CoversLethal bool             `json:"covers_lethal,omitempty"`
}

// DamageSplitView is a damage-assignment answer as the resolve_choice
// payload spells it: per-blocker amounts and the trample overflow
// (#2956).
type DamageSplitView struct {
	Assignments     []DamageShareView `json:"assignments"`
	TrampleToPlayer int               `json:"trample_to_player,omitempty"`
}

// DamageShareView is one blocker's share of a DamageSplitView.
type DamageShareView struct {
	BlockerID string `json:"blocker_id"`
	Amount    int    `json:"amount"`
}

// DivideShieldView is the wire shape of a divide_shield prompt (ADR 0108
// §7 decision 6, CR 615.7): the shield's label, the charge to divide,
// and one entry per damage event it meets. The answer is resolve_choice
// with `distribution: {entry id: share}`, the shares adding up to
// `charge` and none above its entry's `amount`.
type DivideShieldView struct {
	Label   string                  `json:"label,omitempty"`
	Charge  int                     `json:"charge"`
	Entries []DivideShieldEntryView `json:"entries"`
}

// DivideShieldEntryView is one damage event a divided shield meets:
// `source` would deal `amount` to `target` (a player when
// target_is_player).
type DivideShieldEntryView struct {
	ID             string `json:"id"`
	SourceID       string `json:"source_id"`
	SourceName     string `json:"source_name,omitempty"`
	TargetID       string `json:"target_id"`
	TargetName     string `json:"target_name,omitempty"`
	TargetIsPlayer bool   `json:"target_is_player,omitempty"`
	Amount         int    `json:"amount"`
	Combat         bool   `json:"combat,omitempty"`
}

func divideShieldView(p *game.DivideShieldPrompt) *DivideShieldView {
	v := &DivideShieldView{Label: p.Label, Charge: p.Charge, Entries: make([]DivideShieldEntryView, 0, len(p.Entries))}
	for _, en := range p.Entries {
		v.Entries = append(v.Entries, DivideShieldEntryView{
			ID:             en.ID.String(),
			SourceID:       en.Source.String(),
			SourceName:     en.SourceName,
			TargetID:       en.Target.String(),
			TargetName:     en.TargetName,
			TargetIsPlayer: en.TargetIsPlayer,
			Amount:         en.Amount,
			Combat:         en.Combat,
		})
	}
	return v
}

// ReplacementOptionView is one entry in a PendingChoiceView's
// ReplacementOptions slice — the wire shape of one CR 616 order-
// prompt candidate. ID is the server-side ReplacementEffectID
// serialised as a decimal string so JSON round-trips cleanly;
// Label is the prompt copy ("Doubling Season: double counters");
// SourceCardID points at the card hosting the effect (empty for
// engine built-ins like commander-zone). Added in S17 sub-PR 2.
type ReplacementOptionView struct {
	ID           string `json:"id"`
	Label        string `json:"label,omitempty"`
	SourceCardID string `json:"source_card_id,omitempty"`
	// Row is, on a keyed "trigger_order" prompt's option, which of the
	// batch's rows the trigger is (1, 2, … in first-appearance order;
	// ADR 0018's eighth amendment, #3016): copies of one ability share
	// it, so the client can tell an order that keeps them together,
	// the only kind it may remember. Absent on an unkeyed prompt and on
	// every other kind. The chooser's alone, like AutoAnswerKey.
	Row int `json:"row,omitempty"`
	// DoubledBy / DoubledByName are, on a "trigger_order" prompt's option,
	// the public permanent that made this additional trigger (CR 603.2d),
	// as on its StackItemView. Absent on the original and on every other
	// kind (#9103).
	DoubledBy     string `json:"doubled_by,omitempty"`
	DoubledByName string `json:"doubled_by_name,omitempty"`
	// AboutPlayer is the player this trigger is for, where the ability
	// triggered once for each player of the active team (CR 805.4d,
	// #9448): the instances have one label. Absent otherwise.
	AboutPlayer string `json:"about_player,omitempty"`
	// TakesOut is, at a Star table, on a "trigger_order" prompt's option,
	// the players this trigger can by itself take out of the game while
	// the batch resolves: it makes them lose life or draw, and the batch
	// can leave them at 0 life or drawing from an empty library (#9686).
	// The suggestion reads it with each seat's star_enemies, since the
	// first departure that completes a pair ends the game (ADR 0252 §3).
	// Public, like the stack items it is read from. Absent at every other
	// table and on every other kind.
	TakesOut []string `json:"takes_out,omitempty"`

	// hidden marks a row that names a card in a hidden zone (#7555);
	// filterPendingChoices takes its words and card from everyone but the
	// chooser. Never on the wire.
	hidden bool
}

// hiddenReplacementLabel is what another seat reads for a row that names a
// card it may not see yet.
const hiddenReplacementLabel = "An effect of the card that is moving"

// StackItemView is the wire shape of a stack-item's announce-time
// metadata. Mirrors `game.StackItem` with UUIDs serialised as
// strings. See server/internal/game/stack.go for field semantics.
type StackItemView struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Controller string `json:"controller"`
	// DefaultController is the player a stolen spell was put on the
	// stack by — its caster, or for a copy the player who made it
	// (ADR 0104, CR 110.2b). Sent only when it differs from
	// Controller, so the client can say "taken from X" and a bot
	// prompt can say who cast it; empty for every spell nobody took.
	DefaultController string `json:"default_controller,omitempty"`
	Owner             string `json:"owner"`
	SourceCardID      string `json:"source_card_id"`
	Label             string `json:"label,omitempty"`
	// AbilityText is the printed Oracle text of the ability this item
	// is (#3830): a triggered ability's clause, an activated ability's
	// whole "cost: effect" line, as the card prints it ("Whenever another
	// creature you control enters, Purphoros deals 2 damage to each
	// opponent."). Label stays the engine's short name. Empty for a
	// spell, a copy, an item no single clause of its source's own
	// answers (a granted or borrowed ability, a delayed or reflexive
	// trigger, a rule's item), and an item whose source the table cannot
	// see (face down, or in a hand or library nobody else knows).
	AbilityText string `json:"ability_text,omitempty"`
	// FirstResolutionsUpTo is N for a triggered item whose row does one
	// thing "if this is the first [or second …] time this ability has
	// resolved this turn" and another otherwise (Rose Room Treasurer's
	// Treasure, then its "you may pay {X}"), and ResolvedThisTurn is how
	// many times that row of this source object has resolved this turn
	// (Game.ResolvedThisTurn, the count its effect reads). Both are set
	// only on a pending trigger, and only for such a row (#8725): the
	// trigger-order suggestion reads them to tell which branch the item
	// takes. Public: every player saw each resolution.
	FirstResolutionsUpTo int             `json:"first_resolutions_up_to,omitempty"`
	ResolvedThisTurn     int             `json:"resolved_this_turn,omitempty"`
	Targets              []TargetRefView `json:"targets,omitempty"`
	Modes                []int           `json:"modes,omitempty"`
	// ModeLabels is the oracle bullet of each chosen mode, in
	// printed (resolution) order and with repeats — what "modes: 0, 2" used to
	// make the table guess. The caster's hand card is gone by the
	// time the spell is on the stack, so the labels have to travel
	// with the item. Added by #764 (ADR 0065 §7).
	ModeLabels []string `json:"mode_labels,omitempty"`
	// ModePurposes is, on a triggered item, the declared purpose of each
	// chosen mode (#9690): one entry per entry of Modes, null for a mode
	// that declares none, so a target's Mode indexes it. A triggered
	// ability's row does not list its modes, so without this a policy
	// cannot tell Hullbreaker Horror's permanent bounce from its spell
	// one. Absent when no chosen mode declares a purpose, and on a spell or
	// an activation, whose card and row list their modes.
	ModePurposes []*PurposeView `json:"mode_purposes,omitempty"`
	// Spliced names the cards whose text was spliced onto this spell
	// (ADR 0202, CR 702.47a), in the order that text happens. They were
	// revealed as it was cast, so this is public. Their targets are in
	// `targets`, each with `splice` naming its text.
	Spliced      []string       `json:"spliced,omitempty"`
	XValue       int            `json:"x_value,omitempty"`
	Distribution map[string]int `json:"distribution,omitempty"`
	HoldPriority bool           `json:"hold_priority,omitempty"`
	SplitSecond  bool           `json:"split_second,omitempty"`
	// KeywordDivision is an announced division of a sacrificed
	// creature's keyword abilities (S82 GAP12, Some Disassembly
	// Required): each ability's label and the target it goes to. Public,
	// like distribution. Absent on every other item.
	KeywordDivision []KeywordShareView `json:"keyword_division,omitempty"`
	// CantBeCountered is true for a spell that can't be countered:
	// its own printed "this spell can't be countered" (Supreme
	// Verdict, Thrun), the mana that paid for it (Cavern of Souls,
	// Delighted Halfling, Boseiju, #1547), a mark or a turn grant, or
	// a permanent's static (ADR 0106 §4). Since #2014 it is also true
	// for an activated or triggered ability a permanent says can't be
	// countered ("Spells and abilities can't be countered",
	// Spider-Punk). Read from the engine's one gate, so the badge and
	// the counter verbs cannot disagree. Public: it is a fact about an
	// object everyone can see. Added in #1553.
	CantBeCountered bool `json:"cant_be_countered,omitempty"`
	// CountersSpell is, on a triggered item whose row counters the spell
	// whose cast triggered it ("counter that spell": Chalice of the Void,
	// #7855), that spell's stack id. It has no target to say so. Empty
	// on every other item.
	CountersSpell string `json:"counters_spell,omitempty"`
	// CountersItem is, on a triggered item that counters the spell or
	// ability that made a permanent its target (ward, printed, granted or
	// face-down, and Kira's; #9176), that item's stack id. It has no
	// target to say so. A ward's counter waits on a payment, so the item
	// may yet resolve. Empty on every other item, a CountersSpell one
	// included.
	CountersItem string `json:"counters_item,omitempty"`
	// DamageCantBePrevented is true for a spell whose own text says
	// its damage can't be prevented, under its condition as it stands
	// now (Combust; Banefire with X of 5 or more; ADR 0107 §5
	// decision 5). Read from the engine's one gate, like
	// CantBeCountered. Public.
	DamageCantBePrevented bool `json:"damage_cant_be_prevented,omitempty"`
	// AltCost is the key of the alternative cost this spell was cast
	// for — "overload", "evoke", "cleave" — empty for an ordinary
	// cast (S22). Public information the moment it is announced, and
	// load-bearing for the table: an overloaded Cyclonic Rift is a
	// one-sided board wipe and a hard-cast one bounces a single
	// permanent, so a responder needs to see which is on the stack.
	AltCost string `json:"alt_cost,omitempty"`
	// AltCostLabel is that cost's clause as the caster was shown it in
	// the cost picker ("Overload {6}{U}", "Evoke {2}{U}"), so the stack
	// says which cost was paid in the card's words rather than by its
	// wire key (tap99). Absent when AltCost is, and for an item restored
	// from before the field existed: the client shows the key then.
	AltCostLabel string `json:"alt_cost_label,omitempty"`

	// GiftTo is the player a gift was promised to (CR 702.174a/k, ADR
	// 0089) — absent when the spell promised none. Public: the promise
	// is made aloud as the spell is cast, and it is load-bearing for a
	// responder, because a promised Long River's Pull counters any
	// spell and an unpromised one only a creature spell.
	GiftTo string `json:"gift_to,omitempty"`

	// IsCopy marks a CR 707.10 spell copy — Reverberate's output,
	// not a cast card (S30). Public and worth showing: the copy and
	// the spell it came from are two identical-looking entries on
	// the stack, and which one is the copy decides what a responder
	// gets by countering it (countering the copy leaves the
	// original; countering the original leaves the copy, because a
	// copy is independent of its source once created).
	IsCopy bool `json:"is_copy,omitempty"`
	// DoubledBy / DoubledByName identify the public permanent whose
	// effect caused this additional trigger (CR 603.2d).
	DoubledBy     string `json:"doubled_by,omitempty"`
	DoubledByName string `json:"doubled_by_name,omitempty"`
	// AboutPlayer is the player this trigger is for, where the ability
	// triggered once for each player of the active team (CR 805.4d,
	// #9448): the instances have one label. Absent otherwise.
	AboutPlayer string `json:"about_player,omitempty"`
	// EventDamage is the damage a triggered item deals to each target
	// whose clause declares it is the triggering event's amount
	// (DamageIsEventAmount, #10231): the 8 Brash Taunter's "that much
	// damage to target opponent" deals after it fought an 8/8. Public:
	// the event happened in front of the table. Absent on every other
	// item.
	EventDamage int `json:"event_damage,omitempty"`
	// SacrificedPower is, on an activated item, the power the creature
	// its cost sacrificed had as it last existed on the battlefield
	// (CR 608.2h, #10300): the cards a pending Greater Good draws. Public:
	// the sacrifice happened in front of the table. Absent on every other
	// item, and when the creature's power was 0 or less.
	SacrificedPower int `json:"sacrificed_power,omitempty"`

	// ManaSpent / ColorsSpent are what paid for this spell (#761):
	// how many mana, and the distinct COLOURS among them in WUBRG
	// order. Public information — mana is spent face up — and
	// load-bearing for the table: a responder looking at a converge
	// spell on the stack needs to see how wide it converged before
	// deciding whether to answer it.
	//
	// ManaSpentUnknown is PaidCost.OnPaper: the cast went through
	// permissive mode or a strict-mode override with a pool that did
	// not cover the cost, so the engine took only the share the pool
	// could pay (#3844) and has no record of the rest. ManaSpent and
	// ColorsSpent are then that share, a lower bound. The client
	// greys the pill rather than rendering it as the whole payment,
	// which would be a claim nobody made. Absent on an ability item and on a copy
	// (CR 707.10 — nothing was spent to cast a copy, and that zero
	// is real).
	ManaSpent        int      `json:"mana_spent,omitempty"`
	ColorsSpent      []string `json:"colors_spent,omitempty"`
	ManaSpentUnknown bool     `json:"mana_spent_unknown,omitempty"`
}

// DelayedTriggerView is the wire shape of one queued CR 603.7
// delayed triggered ability. Mirrors `game.DelayedTrigger` with
// UUIDs serialised as strings; the Effect closure has no wire form
// (Label is what the client renders). See
// server/internal/game/delayed.go. Added in S22.
type DelayedTriggerView struct {
	ID         string   `json:"id"`
	Controller string   `json:"controller"`
	Source     string   `json:"source,omitempty"`
	Label      string   `json:"label,omitempty"`
	At         string   `json:"at"`
	CreatedSeq int      `json:"created_seq,omitempty"`
	Cards      []string `json:"cards,omitempty"`
	// On is the #663 EVENT condition — "when you next cast an
	// instant or sorcery spell this turn". Present instead of a
	// meaningful `at` for such a trigger, so a client can tell "owed
	// at a step" from "owed on the next matching event" rather than
	// rendering an empty step.
	On []string `json:"on,omitempty"`
	// Returns is "battlefield_tapped" on an earthbend's return: when a
	// card it names dies or is exiled, that card comes back to the
	// battlefield tapped (#7724). Absent on any other
	// delayed trigger.
	Returns string `json:"returns,omitempty"`
	// Removes is what the trigger takes off the battlefield when its step
	// begins (#7865): Echoing Assault's token, a creature put in by Sneak
	// Attack, an unearthed one. Absent on a trigger that removes nothing,
	// waits for an event, or has a condition the engine does not declare.
	Removes *DelayedRemovalView `json:"removes,omitempty"`
}

// DelayedRemovalView is the permanents a delayed trigger will take away and
// how: "sacrifice", "exile" (and not returned by this trigger) or "hand"
// (returned to their owners' hands). Cards are on the battlefield now.
type DelayedRemovalView struct {
	How   string   `json:"how"`
	Cards []string `json:"cards"`
}

// DelayedReturnsTapped is DelayedTriggerView.Returns on an earthbend's
// return.
const DelayedReturnsTapped = "battlefield_tapped"

// TargetRefView is the wire shape of a single announce-time target
// slot. Kind is one of "player", "card", "self", "none"; ID is the
// referenced UUID (zero string for "self" / "none"). See
// server/internal/game/stack.go for the canonical taxonomy.
type TargetRefView struct {
	Kind string `json:"kind"`
	ID   string `json:"id,omitempty"`
	// Slot / Mode name the target CLAUSE this pick answered: the
	// clause index within the clause list, and the index into the
	// item's `modes` whose clause list that is. Both omitted at zero,
	// which is what every single-clause non-modal announcement has
	// always meant. Added by #764 (ADR 0065 §2).
	Slot int `json:"slot,omitempty"`
	Mode int `json:"mode,omitempty"`
	// Splice names the spliced text this pick answers (ADR 0202,
	// CR 702.47d): the 1-based position in the item's `spliced`. Omitted
	// for the spell's own text.
	Splice int `json:"splice,omitempty"`
}

// VoteView is the wire form of game.Vote. Ballots is keyed by voter
// player ID (string UUID) for trivial JSON serialisation.
type VoteView struct {
	ID        string         `json:"id"`
	Topic     string         `json:"topic"`
	Options   []string       `json:"options"`
	Initiator string         `json:"initiator"`
	Ballots   map[string]int `json:"ballots"`
}

// The reasons PlayerView.UndoBlocked carries.
const (
	UndoBlockedNothing  = "nothing"
	UndoBlockedNotYours = "not_yours"
	UndoBlockedGameOver = "game_over"
	// UndoBlockedSecretVote: the action that would be taken back
	// revealed a secret vote (ADR 0180 decision 4).
	UndoBlockedSecretVote = "secret_vote"
	// UndoBlockedPastBot: the most recent action is a bot's, which
	// nobody can take back (ADR 0194 owner decision 1).
	UndoBlockedPastBot = "past_bot"
	// UndoBlockedTooDeep: the most recent action left is older than the
	// last eight, whose snapshots the room keeps (ADR 0194).
	UndoBlockedTooDeep = "too_deep"
)

// PlayerView is the wire representation of a Player. Full-fidelity
// views come out of ViewOfGame; FilterViewFor then zeroes out any
// zones that should be hidden from a specific viewer (opponent hand
// cards, opponent library cards) while preserving the `count` so the
// UI can still render a placeholder stack.
type PlayerView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Seat   int    `json:"seat"`
	Life   int    `json:"life"`
	Poison int    `json:"poison,omitempty"`
	Energy int    `json:"energy,omitempty"`
	// Speed is the player's speed (CR 702.179, ADR 0138): omitted
	// while they have none, then 1 to 4; 4 is max speed (CR 702.178a).
	// Public: every viewer gets the same number.
	Speed int `json:"speed,omitempty"`
	// Team is the player's team at a Two-Headed Giant table (ADR 0248
	// §2): 1 or 2, omitted at a table without teams. Life and Poison
	// above already carry the team's shared totals (CR 810.9a, 810.10a).
	// Public.
	Team int `json:"team,omitempty"`
	// Emperor marks the player as their team's emperor at an Emperor
	// table (CR 809.2, ADR 0250 §8); the team's other players are its
	// generals. Omitted everywhere else. Public.
	Emperor bool `json:"emperor,omitempty"`
	// RangeOfInfluence is the player's range of influence in seats (CR
	// 801.2, 809.3a): 2 for an emperor, 1 for a general, omitted at a
	// table without limited ranges. Public.
	RangeOfInfluence int `json:"range_of_influence,omitempty"`
	// InRange lists, in seat order, the other players within this
	// player's range of influence (CR 801.2, 801.2c: counted over the
	// seats in the game as the turn began), omitted at a table without
	// limited ranges (#8605, ADR 0250 §7). Public.
	InRange []string `json:"in_range,omitempty"`
	// AttackNeighbours lists the opponents this player may attack: those
	// seated immediately next to them (CR 809.3c). Omitted at a table
	// without the rule, and empty for an emperor between two generals.
	// Public.
	AttackNeighbours []string `json:"attack_neighbours,omitempty"`
	// StarEnemies lists this player's two enemies at a Star table, the
	// two players not seated next to them, fixed by the starting seats
	// (ADR 0252 §2): the player wins once both have left. Omitted at
	// every other table. Public.
	StarEnemies []string `json:"star_enemies,omitempty"`
	// Coolness is the player's coolness, a percentage (Rainbow Dash, S82
	// #5458): omitted at 0%. Public: every viewer gets the same number.
	Coolness int `json:"coolness,omitempty"`
	// HeadChef is set while the player is the head chef (S82 seam S9-06,
	// Ms. Bumbleflower: "like the monarch but you create a Food token
	// rather than draw a card"), omitted otherwise. Public. The engine
	// moves it itself, as it does the monarch.
	HeadChef bool `json:"head_chef,omitempty"`
	// Guild is the player's Ravnican guild as its two colour letters in
	// WUBRG order ("WU"), omitted for none (S82 seam S8-13, The Roaming
	// Guild Pack). Public.
	Guild string `json:"guild,omitempty"`
	// Affiliations are the clans, colleges and roles a face-up plane gave
	// the player, omitted for none (S82 seam S8-13: Goldengrave,
	// Strixhaven Rivalry, Showdown of the Supers). Only revealed answers
	// are ever stored, so every viewer gets the same list. Public.
	Affiliations []AffiliationView `json:"affiliations,omitempty"`
	Library      ZoneView          `json:"library"`
	// LibraryAbilities are this seat's library cards that carry an
	// activated ability working from the library (S82 GAP12, #6479):
	// _____'s "Activate anywhere, anytime", and Stroopwafel Cafe's Food
	// ability on the top card. Each card rides with its `zone_abilities`.
	// Owner-only (CR 108.4: the owner activates a card in a library), and
	// in instance-ID order, not library order, so the list says nothing
	// about where in the library a card is. A "while searching" row
	// (library ninjutsu) is offered on its search prompt instead and puts
	// no card here.
	LibraryAbilities []CardView `json:"library_abilities,omitempty"`
	Hand             ZoneView   `json:"hand"`
	Graveyard        ZoneView   `json:"graveyard"`
	Command          ZoneView   `json:"command"`
	// CommanderDamage maps commander card instance ID → total damage
	// that commander has dealt to this player (CR 903.10a). Keyed by
	// COMMANDER, not by opposing player, since S25 (#77) — which is
	// the shape the client's per-commander hover rows were already
	// written against.
	CommanderDamage map[string]int   `json:"commander_damage"`
	LifeHistory     []LifeChangeView `json:"life_history"`
	// LifeLostSinceTurnOf maps a player ID to the life this player has
	// lost since that player's last turn ended
	// (game.Player.LifeLostSinceTurnOf, #7943): every seat's entry for
	// one player covers that player's "this round". The heuristic bot
	// reads its own entry on each opponent to spread its attacks.
	LifeLostSinceTurnOf map[string]int `json:"life_lost_since_turn_of,omitempty"`
	// Eliminated reflects Player.Eliminated. Set when the player
	// concedes (S08); future state-based action work in S13+ may
	// also flip it. An eliminated player still appears in seats[],
	// still spectates, but the UI greys them out and disables their
	// quick-action buttons. Added in S08.
	Eliminated bool `json:"eliminated,omitempty"`
	// LossCause is why an eliminated player left (#4879): the engine's
	// game.LossCause, the same vocabulary as a LogEliminated entry's
	// cause ("life", "empty_draw", "poison", "commander_damage",
	// "effect", "concede", "draw", "team"). Public, like the log line. Empty while the
	// player plays, and for a player restored from a snapshot that
	// predates it. The client draws the decked-out cue and its "Decked"
	// stone for "empty_draw" (CR 704.5b).
	LossCause string `json:"loss_cause,omitempty"`
	// FinalBoard is what an eliminated player had when they left the
	// game (#4912, final_board_view.go): battlefield, hand, graveyard,
	// exile and command zone, never the library. Public and identical
	// for every viewer, the hand included (owner decision, 2026-11-04).
	// Absent while the player plays.
	FinalBoard *FinalBoardView `json:"final_board,omitempty"`
	// HandKept reflects Player.HandKept — true once the player has
	// committed to their opening hand. Drives the per-seat
	// "kept ✓" / "deciding…" indicator during the mulligan window.
	// Added in S08.
	HandKept bool `json:"hand_kept,omitempty"`
	// MulliganTurn is true on the one seat whose turn it is to keep or
	// mulligan (CR 103.5, #2237). At most one seat has it; none does
	// outside the mulligan window or while the opening roll is open.
	MulliganTurn bool `json:"mulligan_turn,omitempty"`
	// MulliganBottom is how many cards this seat puts on the bottom of
	// its library if it keeps now: the London mulligan's cost (CR 103.5,
	// ADR 0168). Zero, and omitted, outside the window and once the
	// seat has kept. Public, like MulligansTaken, which it follows from.
	MulliganBottom int `json:"mulligan_bottom,omitempty"`
	// TriggerOrder reflects Player.TriggerOrder (#1968): "always" or
	// "never", omitted for the default, "when_it_matters". Private to
	// its seat: FilterViewFor clears it for every other viewer. The
	// client compares it with its synced setting and re-sends
	// set_trigger_order_preference when they differ.
	TriggerOrder string `json:"trigger_order,omitempty"`
	// TriggerOrderAlwaysAsk is true when TriggerOrder is "always": the
	// #1530 field, kept for a client from before #1968, which compares
	// only this. Private to its seat like TriggerOrder.
	TriggerOrderAlwaysAsk bool `json:"trigger_order_always_ask,omitempty"`
	// AutoAnswers reflects Player.AutoAnswers (ADR 0127 §3), sorted by
	// key. Private to its seat, like TriggerOrder: the client
	// compares it with its synced setting and sends set_auto_answers
	// when they differ.
	AutoAnswers []AutoAnswerRuleView `json:"auto_answers,omitempty"`
	// MulligansTaken reflects Player.MulligansTaken. Surfaced so the
	// UI can show "mulligans taken: N". Added in S08.
	MulligansTaken int `json:"mulligans_taken,omitempty"`
	// DeckImported reflects Player.DeckImported — true once the
	// player has had a real deck installed via ReplaceDeck (vs. the
	// 1-card placeholder commander handed out at AddPlayer time).
	// Drives the in-game deck-import modal in Game.svelte (S08.5
	// wave 1) — a card-count check is unreliable because the
	// placeholder also produces non-zero library / command counts.
	DeckImported bool `json:"deck_imported,omitempty"`
	// UndosRemaining is the per-turn undo budget left for this seat,
	// refreshed when the cursor enters their untap step. Drives the
	// "undos: N" indicator on the toolbar so the viewer can see at
	// a glance whether their next undo will be allowed. Added in S11.
	UndosRemaining int `json:"undos_remaining,omitempty"`

	// Discord identity (S12.5). Populated when the seat was claimed
	// via OAuth; zero values for manual-name joins. The client
	// builds /avatars/{discord_id}/{discord_avatar_hash}.png to
	// pull the cached portrait, and prefers display_name over name
	// for the seat label.
	DiscordID         string `json:"discord_id,omitempty"`
	DiscordAvatarHash string `json:"discord_avatar_hash,omitempty"`
	DisplayName       string `json:"display_name,omitempty"`
	// GameName is the seat's name as the game reads it this turn, set only
	// while an effect has changed it ("Delete the first letter of target
	// player's name until end of turn", Stet, Draconic Proofreader, S82
	// seam S10-20). The client shows it in place of display_name / name
	// while it is set. Additive.
	GameName string `json:"game_name,omitempty"`
	// PsychicDamage is the psychic damage the seat has been dealt this game
	// (The Countering Runner, S82 seam S10-20): it costs no life, and 20 of
	// it loses the game. Public; absent at zero. Additive.
	PsychicDamage int `json:"psychic_damage,omitempty"`

	// Bot seat (S31 sub-PR 4). IsBot marks a seat driven by an
	// aiseat runner; BotTier is its policy tier and BotDeck the
	// curated deck it was seated with. The client renders a BOT chip
	// and a distinct avatar mark off these, and shows the thinking
	// pulse while such a seat holds priority.
	IsBot   bool   `json:"is_bot,omitempty"`
	BotTier string `json:"bot_tier,omitempty"`
	BotDeck string `json:"bot_deck,omitempty"`

	// Agent seat (ADR 0122 §7). IsAgent marks a seat played by an AI
	// agent through an MCP client, declared by that client when it
	// joined; AgentClient is the client's declared name
	// ("claude-code", "codex", "unknown"). Public and identical for
	// every viewer, like IsBot: being an agent is a fact about the
	// seat. Never cleared once set, and never true on a bot seat.
	IsAgent     bool   `json:"is_agent,omitempty"`
	AgentClient string `json:"agent_client,omitempty"`
	// TurnSkips is how many of this player's next turns they will skip
	// (CR 614.10, ADR 0188 Decision 9, #3559): Magosi, the Waterveil's
	// and Lethal Vapors' "skip your next turn". Omitted at zero. Public
	// and identical for every viewer: the effect that wrote it was.
	TurnSkips int `json:"turn_skips,omitempty"`
	// Timers are this player's real-time timers a card started (S8-20,
	// owner answer Q11 (a)): Noyd, Keeper of the Void's 30 minutes. Each
	// says how much of the table clock is left as the frame was made and
	// whether it is counting down; the client counts down from it
	// locally. Public and identical for every viewer. Omitted when none.
	Timers []WallTimerView `json:"timers,omitempty"`
	// CitysBlessing is the city's blessing (CR 702.131c): a player
	// designation ascend gives, kept for the rest of the game. Public
	// and identical for every viewer, like the monarch. #2696.
	CitysBlessing bool `json:"citys_blessing,omitempty"`
	// EnduringStory is the enduring story (CR 702.195b): a player
	// designation storied gives, kept for the rest of the game. Public
	// and identical for every viewer, like the city's blessing. #4475.
	EnduringStory bool `json:"enduring_story,omitempty"`
	// DraftNotes is what the player noted during the draft their deck
	// was drafted in (CR 905.2b, #6102): "Any player can look at this
	// information at any time during the draft or game." Public,
	// identical for every viewer; absent for a deck that was not
	// drafted or noted nothing.
	DraftNotes []DraftNoteView `json:"draft_notes,omitempty"`
	// Dungeon is the dungeon card this player owns in the command zone,
	// with its rooms and the room their venture marker is in (CR 309.4,
	// ADR 0203). Absent when they own none. Public and identical for
	// every viewer: a dungeon card and its marker are face up.
	Dungeon *DungeonView `json:"dungeon,omitempty"`
	// CompletedDungeons are the names of the dungeons this player has
	// completed (CR 309.7), in order, repeats included. Absent when none.
	CompletedDungeons []string `json:"completed_dungeons,omitempty"`

	// PlaymatURL is the same-origin URL of the playmat the seat's
	// signed-in owner chose (ADR 0128), drawn behind that seat's
	// battlefield. Public and identical for every viewer, like the
	// seat's name. Empty for a guest, a bot, an agent and a person who
	// has none. Not read from the engine: the room stamps it on each
	// capture from what the lobby set (ws/playmat.go), so a change made
	// mid-game reaches the table on the next snapshot.
	PlaymatURL string `json:"playmat_url,omitempty"`
	// PlaymatWash is how strongly the owner darkens that playmat under
	// the cards, in percent (30 to 90), set by the owner and the same
	// for every viewer (ADR 0128 amendment). Present only with
	// PlaymatURL; a client with none in hand uses 58.
	PlaymatWash int `json:"playmat_wash,omitempty"`

	// IsHost marks the table host (ADR 0075 §2.1) — the seat that may
	// change table settings alongside the server admin. Public to
	// every viewer. Not read from the engine: the room stamps it on
	// each capture from the host the lobby designated (ws/host.go).
	IsHost bool `json:"is_host,omitempty"`

	// Presence says the seat's player is not at the table (ADR 0177
	// §1): no connection is bound to the seat, or every one is hidden.
	// Omitted while the seat is present, and always on a bot seat or
	// one that has left the game. Not read from the engine: the hub
	// stamps it on every frame it sends, from its own connections
	// (ws/presence.go), so it is in no snapshot and no undo entry.
	// Public to every viewer.
	Presence *PresenceView `json:"presence,omitempty"`

	// StandIn says a bot is playing this person's seat because they
	// were away (ADR 0177 §4). The seat is still theirs: IsBot stays
	// false. Not read from the engine: the room stamps it from what
	// the lobby recorded. Public to every viewer.
	StandIn *StandInView `json:"stand_in,omitempty"`

	// UndoAutoAnswer is the seq of this seat's automatic answer (its
	// LogAutoAnswer entry) while that answer is the TOP undo entry, so
	// an `undo` from this seat takes it back (ADR 0127 §6, the owner's
	// 2026-10-07 amendment). Absent once any other commit sits on top.
	// The client greys its notice's Undo from exactly this. Not read
	// from the engine: the room stamps it on each capture, like
	// IsHost. Private to its seat: FilterViewFor clears it for every
	// other viewer.
	UndoAutoAnswer uint64 `json:"undo_auto_answer,omitempty"`

	// TriggerOrderMemoryCount is how many trigger orders this seat has
	// remembered this game (ADR 0018's eighth amendment, #3016), for
	// the game menu's "Forget remembered trigger orders (N)". Absent at
	// zero. Private to its seat: FilterViewFor clears it for every
	// other viewer.
	TriggerOrderMemoryCount int `json:"trigger_order_memory_count,omitempty"`

	// UndoBlocked says why an `undo` from this seat would be refused
	// by the undo stack right now, or is empty when the stack would
	// allow it: UndoBlockedNothing (nothing on the stack),
	// UndoBlockedNotYours (the most recent action is another seat's),
	// UndoBlockedGameOver (the game has ended), UndoBlockedSecretVote
	// (it revealed a secret vote, ADR 0180), UndoBlockedPastBot (a bot
	// has acted since) or UndoBlockedTooDeep (past the last eight
	// actions, ADR 0194). It does not cover
	// the per-turn budget, which the client reads from
	// UndosRemaining. The client disables its Undo from this and shows
	// the reason, so the badge never offers an undo the server
	// refuses (#2963). Not read from the engine: the room stamps it on
	// each capture, like UndoAutoAnswer. Private to its seat:
	// FilterViewFor clears it for every other viewer.
	UndoBlocked string `json:"undo_blocked,omitempty"`

	// CommanderCasts is the per-commander cast count from the
	// command zone (S13.1, CR 903.8). Keyed by commander instance
	// UUID string. Drives the "+N tax" indicator next to the
	// commander tile. Sandbox: the engine doesn't enforce the
	// {2}-per-cast surcharge — players track mana themselves.
	// Omitted when empty.
	CommanderCasts map[string]int `json:"commander_casts,omitempty"`

	// Counters is the per-player named counter map (S13.2 — poison,
	// energy, experience, rad, plus homebrew). The legacy `poison`
	// and `energy` int fields above stay populated for backwards
	// compatibility with pre-S13.2 clients. Omitted when empty.
	Counters map[string]int `json:"counters,omitempty"`

	// MaxHandSize is the per-player cleanup-step hand-size cap
	// (S13.4, CR 402.2). DefaultMaxHandSize (7) on every freshly
	// seated player; -1 sentinel disables the cap (Reliquary Tower
	// / Thought Vessel). Surfaced on the wire so clients can
	// render "8 / ∞" or "3 / 2" next to the hand-count badge.
	//
	// This is the EFFECTIVE cap, not the raw Player.MaxHandSize:
	// a controlled permanent with Spec.NoMaxHandSize reports -1
	// here without the underlying field being written. Otherwise the
	// badge would keep saying "10 / 7" for a player the cleanup step
	// is (correctly) never going to prompt (#338). Since ADR 0113 §3
	// (#2074) it is the CR 613.11 timestamp-order fold of every
	// maximum-hand-size static and grant, never below 0, so -1 only
	// ever means no maximum.
	MaxHandSize int `json:"max_hand_size"`

	// LandDropsPerTurn / LandsPlayedThisTurn are the two halves of
	// the land-drop badge (#500, CR 305.2): how many lands this seat
	// may play this turn, and how many it already has. The engine
	// REFUSES a land play past the allowance since #500, so the
	// client needs both numbers to grey the hand's lands out before
	// the player clicks rather than only explain the error after.
	//
	// LandDropsPerTurn is the EFFECTIVE allowance, not the raw
	// Player.LandDropsPerTurn: a controlled Exploration or a
	// one-turn grant is already summed in, exactly as MaxHandSize
	// above reports the effective cap. Normally 1 / 0.
	LandDropsPerTurn    int `json:"land_drops_per_turn"`
	LandsPlayedThisTurn int `json:"lands_played_this_turn"`

	// SpellsCastThisTurn is how many spells this seat has cast this
	// turn (#8334): Game.SpellsCastThisTurn's CastTally.Total, reset at
	// each turn's start. A copy is not cast (CR 707.10), so it is not
	// counted. Storm copies a spell once for each other spell cast before
	// it this turn by any player (CR 702.40a), so a reader sums it over
	// the seats. Public, like the casts the log shows. Omitted at 0.
	SpellsCastThisTurn int `json:"spells_cast_this_turn,omitempty"`

	// ManaPool is the player's current mana pool projection, in
	// insertion order, as runs of one colour (#3041): `{color,
	// count}`, with `color` an uppercase single-character mana letter
	// ("W", "U", "B", "R", "G", "C") and adjacent mana of the same
	// colour folded into one run. Before #3041 it was one letter per
	// mana, so a million floating {G} was a four-megabyte frame.
	// Empty / nil when the pool is empty (CR 106.4 empties at every
	// step boundary, so this is the common case outside a cast).
	// Drives the S15 ManaPoolPips UI. Added in S15 sub-PR 2.
	ManaPool []ManaPoolRun `json:"mana_pool,omitempty"`

	// ManaAbilities are the mana abilities this PLAYER has, bound to no
	// card (#4885): Channel's "until end of turn, any time you could
	// activate a mana ability, you may pay 1 life. If you do, add {C}."
	// The owner activates one with activate_mana_ability carrying
	// `player_ability` set to its `source`. Public, like the spell that
	// granted it. Absent for every seat that has none.
	ManaAbilities []PlayerManaAbilityView `json:"mana_abilities,omitempty"`

	// Emblems are the emblems this player has (CR 114), in creation
	// order. Absent for every seat that has none, which is nearly
	// every seat in nearly every game.
	//
	// Not a ZoneView: a ZoneView carries CardViews, and an emblem has
	// no characteristics at all (CR 114.1), so a CardView of one is a
	// row of empty strings that the hover-zoom, the card-image route
	// and the targeting layer would each have to learn to skip. The
	// label and the text are the whole thing a client needs.
	//
	// PUBLIC and unredacted. An emblem sits face up in the command
	// zone and any player may read it, so FilterViewFor leaves this
	// field alone - the same posture as delayed_triggers and
	// life_history. Added in S40 (#623, ADR 0064).
	Emblems []EmblemView `json:"emblems,omitempty"`

	// Companion is the companion this seat revealed, while it waits
	// outside the game (CR 702.139a, ADR 0172 §5). Absent for a seat
	// with none, and once the companion special action has put it into
	// the hand, where it is an ordinary card.
	//
	// PUBLIC and unredacted, the posture of emblems: a revealed
	// companion stays revealed, so every viewer sees the whole card.
	// Its `special_actions` (the {3} row) are the owner's alone, and
	// FilterViewFor drops them for everyone else, as it does for a
	// hand card someone else can see. Its `card_id` is what the
	// owner's `special_action {kind: "companion"}` names.
	Companion *CardView `json:"companion,omitempty"`

	// Companions lists EVERY companion this seat has waiting outside the
	// game, in order, when there is more than one (S9-05, #6479: The
	// Keeper of Kaldra adds three mid-game). Absent with one or none, so
	// a seat with a single companion carries only `companion`; when it is
	// present its first entry is `companion`. Same posture as
	// `companion`: public, each entry's `special_actions` the owner's
	// alone.
	Companions []CardView `json:"companions,omitempty"`

	// Conspiracies are this seat's conspiracy cards in the command zone
	// (CR 315, #6102, ADR 0227), in the order they were put there. Absent
	// for a seat with none.
	//
	// A face-up one is public. A face-down one (hidden agenda, CR
	// 702.106a) is its owner's alone to look at (CR 315.7): every other
	// viewer gets the redacted card, `face_down` with no name and no
	// `chosen_name`. Once revealed, or at the end of the game (CR
	// 702.106e), everyone sees the card and its `chosen_name`. Its
	// `special_actions` (reveal_agenda) are the owner's.
	Conspiracies []CardView `json:"conspiracies,omitempty"`

	// Vanguard is this seat's vanguard card in the command zone (CR 313,
	// CR 902, ADR 0232 §6), on a Vanguard table only; absent otherwise.
	// Public: it is face up from the start (CR 902.3). Its
	// `zone_abilities` (the abilities it lets its owner activate from the
	// command zone, CR 902.7) are the owner's alone.
	Vanguard *VanguardView `json:"vanguard,omitempty"`

	// Rank is this seat's Rank card in the command zone (S82 seam S7-21),
	// on a table with the Rank cards option only; absent otherwise.
	// Public: it is face up from the start. Its `zone_abilities` (the
	// abilities it lets its owner activate from the command zone) are the
	// owner's alone, as a vanguard's are.
	Rank *CardView `json:"rank,omitempty"`

	// Sideboard is the cards this seat owns outside the game (ADR 0191
	// §7): the deck's sideboard, which only an effect that brings a card
	// in from outside the game can reach. OWNER-ONLY: FilterViewFor
	// keeps it for the seat's own viewer and drops it for every other
	// seat, every spectator and the admin view, the way a library is
	// hidden. A controller of the seat's turn (ADR 0167) does not see it
	// either (CR 723.4). Absent for a seat with none.
	Sideboard []CardView `json:"sideboard,omitempty"`

	// SideboardCount is how many cards this seat owns outside the game.
	// PUBLIC, the way a hand's size is; absent for a seat with none.
	SideboardCount int `json:"sideboard_count,omitempty"`

	// AttractionDeckCount is how many cards are in this seat's
	// Attraction deck (CR 717.2, ADR 0207 §6). PUBLIC, the way a
	// library's size is; the cards are face down and nobody sees them.
	// Absent for a seat with none.
	AttractionDeckCount int `json:"attraction_deck_count,omitempty"`

	// Junkyard is this seat's junkyard (CR 717.6a): its Astrotorium-
	// backed cards the rules put into the command zone, face up. PUBLIC
	// and unredacted, like emblems. Absent for a seat with none.
	Junkyard []CardView `json:"junkyard,omitempty"`

	// ContraptionDeckCount is how many cards are in this seat's
	// Contraption deck (game/contraptions.go). PUBLIC, the way a
	// library's size is; the cards are face down. Absent for a seat with
	// none.
	ContraptionDeckCount int `json:"contraption_deck_count,omitempty"`

	// Scrapheap is this seat's scrapheap: its Contraption cards the rules
	// put into the command zone instead of a graveyard, hand or library,
	// face up. PUBLIC and unredacted, like the junkyard. Absent for a
	// seat with none.
	Scrapheap []CardView `json:"scrapheap,omitempty"`

	// CrankSprocket is the sprocket (1-3) this seat's crank counter is
	// on. PUBLIC. Absent before it has first moved.
	CrankSprocket int `json:"crank_sprocket,omitempty"`

	// StickerSheets are the three sticker sheets this seat plays with
	// (CR 103.2d, ADR 0208 §6). PUBLIC: they "remain revealed" (CR
	// 123.2c). Each sticker says whether it is on an object now, and so
	// can't be put on another (CR 123.3). Absent for a seat with none.
	StickerSheets []StickerSheetView `json:"sticker_sheets,omitempty"`

	// OutsidePlay is the seat's live "you may play a card you own from
	// outside the game this turn" right (Wish, #3955): present while it
	// is held and unspent. OWNER-ONLY, like the sideboard. The card is
	// chosen when the player plays it: with a sideboard its cards carry
	// the cast surface directly; without one `can_name` is true and the
	// `outside_play` action opens the pick over the card database.
	OutsidePlay *OutsidePlayView `json:"outside_play,omitempty"`

	// Keywords are the abilities this PLAYER has right now
	// (CR 702.11d, CR 702.16i) — engine tokens, "hexproof" or
	// "protection from everything". Derived grants from a controlled
	// permanent (Leyline of Sanctity, Aegis of the Gods) first, then
	// the ones granted for a duration (Teferi's Protection, The One
	// Ring). Absent for every seat that has none, which is nearly
	// every seat in nearly every game.
	//
	// EFFECTIVE, like max_hand_size and land_drops_per_turn above:
	// the derived half is not written anywhere on the engine's
	// Player, so this is computed on every projection.
	//
	// PUBLIC and unredacted. Protection and hexproof are facts about
	// the board that every player at the table can see, and the
	// targeting rule they drive is already visible through
	// legal_targets — a viewer who could see the refusal but not its
	// reason is strictly worse off. Same posture as emblems.
	//
	// The client has no badge for this yet (#1197 names the follow-up);
	// the field ships with the rule so the badge is a client-only
	// change when it comes. Added in S40 (#1197, ADR 0072).
	Keywords []string `json:"keywords,omitempty"`

	// LifeTotalLocked is "your life total can't change" on this seat
	// (CR 119.7, CR 119.8) — Platinum Emperion's printed static, or a
	// grant that lasts until this player's next turn (Teferi's
	// Protection, Teferi's Reproach). Absent for every seat that has
	// no lock, which is nearly every seat in nearly every game.
	//
	// EFFECTIVE, like keywords above: the derived half is not written
	// anywhere on the engine's Player, so this is computed on every
	// projection.
	//
	// PUBLIC and unredacted, same posture as keywords and emblems.
	// The lock changes what every player at the table may do — a Bolt
	// that moves no life, a drain that drains nobody, a Phyrexian
	// symbol this seat may not claim — so a viewer who could see the
	// refusal but not its reason is strictly worse off.
	//
	// NOT folded into keywords. That field carries the bare ability
	// TOKENS a seat has, which the client parses "protection from
	// <quality>" out of; a life-total lock is not an ability the
	// player has and would be a badge built on a grammar it does not
	// belong to. See ADR 0085 Decision 7 and game/life_lock.go.
	// Added in S39 (#1200, ADR 0085).
	LifeTotalLocked bool `json:"life_total_locked,omitempty"`

	// CantGainLife is "this player can't gain life" (CR 119.7, ADR 0107
	// §5): a battlefield static (Leyline of Punishment, Erebos), a turn
	// grant (Skullcrack) or the rest of the game (Screaming Nemesis).
	// Effective and public, for LifeTotalLocked's reasons: it changes
	// what every lifelinker and Soul Warden at the table does.
	CantGainLife bool `json:"cant_gain_life,omitempty"`

	// CantPlayLands is the clause that stops this player playing ANY
	// land from their hand right now ("Players can't play lands —
	// Territorial Dispute", "You can't play lands this turn — Turf
	// Wound"), or empty (ADR 0109 §4, CR 101.2). Public, for
	// CantGainLife's reasons: it changes what the whole table may
	// expect of this seat. A ban that names particular lands (City in a
	// Bottle) or a zone other than the hand says nothing here; the land's
	// own `cant_cast` carries those.
	CantPlayLands string `json:"cant_play_lands,omitempty"`

	// CantPlayFromHand is the clause that stops this player playing any
	// card from their hand right now — casting a spell or playing a land
	// out of it ("You can't play cards from your hand — Memory Vessel"),
	// or empty (#2559, ADR 0066 amendment 2026-10-10). Public, for
	// CantPlayLands' reasons. Each card in the hand carries the same
	// clause on its own `cant_cast`; this is the seat's banner. While it
	// is set, `cant_play_lands` carries the same clause too, because
	// the ban refuses every land out of the hand.
	CantPlayFromHand string `json:"cant_play_from_hand,omitempty"`

	// IgnorableEffects are the CR 116.2d special actions this player may
	// take right now: a static ability that bears on them and that they
	// may ignore until end of turn by sacrificing a permanent (Damping
	// Engine, #1986). Each is a button on the seat's own panel that asks
	// which permanent to give up and sends `special_action
	// {kind: "ignore_effect", card_id: source_id, sacrifice_id}`. The
	// seat's own (and the controller's, while they play it), like the
	// companion's row: another seat's frame drops it, since the list of
	// permanents it would pay with is nobody else's to read. Empty for
	// almost every seat in almost every game.
	IgnorableEffects []IgnorableEffectView `json:"ignorable_effects,omitempty"`

	// PayToCancel are the "… unless they pay {N} before that step"
	// payments waiting on this player (#6220, Nafs Asp, Sabertooth
	// Cobra): each a button on the seat's own panel that sends
	// `special_action {kind: "pay_to_cancel", card_id: id, auto_tap: true}`
	// while they have priority. The seat's own (and its controller's),
	// as ignorable_effects is. Empty for almost every seat.
	PayToCancel []PayToCancelView `json:"pay_to_cancel,omitempty"`

	// PayToPrevent are the "you may pay {1} any time you could cast an
	// instant. If you do, prevent the next 1 damage ..." payments this
	// player may make until end of turn (S82, #5458, Guardian Angel): each
	// a button on the seat's own panel that sends `special_action {kind:
	// "pay_to_prevent", card_id: target, strict: true, auto_tap: true}`.
	// The seat's own (and its controller's), as pay_to_cancel is. Empty
	// for almost every seat.
	PayToPrevent []PayToPreventView `json:"pay_to_prevent,omitempty"`

	// Ransoms are the cards this player owns that sit in exile ransomed
	// (S9-12, Frogkin Kidnapper's "Its owner may pay {3} at any time to
	// return it to their hand"): each a button on the seat's own panel
	// that sends `special_action {kind: "ransom", card_id: id, strict:
	// true, auto_tap: true}` while they have priority. The seat's own (and
	// its controller's), as pay_to_cancel is. Empty for almost every seat.
	Ransoms []RansomView `json:"ransoms,omitempty"`

	// HandFromGraveyard are the cards in this player's hand that would
	// still be of use in their graveyard (#7242): a land they could play
	// from there, a card one of their reanimations could return. The
	// seat's own: every other viewer's frame drops it. Empty for almost
	// every seat.
	HandFromGraveyard []HandFromGraveyardView `json:"hand_from_graveyard,omitempty"`

	// HandRevealed names why this player plays with their hand revealed
	// right now ("Telepathy", "Stromgald Spy"), or is empty (ADR 0199,
	// #3953). Public: the cards themselves reach every seat through the
	// hand's projection while it is set, and this is the seat's banner
	// that says why.
	HandRevealed []string `json:"hand_revealed,omitempty"`

	// CantLose lists the causes that can't make this player lose the
	// game right now ("life", "empty_draw", "poison",
	// "commander_damage", "effect") — all five under a Platinum Angel.
	// Concession is never in it: a player can always concede
	// (CR 104.3a). CantWin reports that an effect can't make this
	// player win (an opponent's Platinum Angel). EndGates names the
	// sources, for the seat badge's tooltip and the model prompt.
	//
	// DERIVED from public state (battlefield statics and resolved
	// spells) on every projection, and not redacted. All omitempty:
	// absent for nearly every seat in nearly every game. ADR 0057
	// Decision 7 (#749).
	CantLose []string          `json:"cant_lose,omitempty"`
	CantWin  bool              `json:"cant_win,omitempty"`
	EndGates []GameEndGateView `json:"end_gates,omitempty"`

	// CounterShields is this seat's live "can't be countered" grants
	// and unspent one-use promises, in the order they were made —
	// Veil of Summer's "Spells you control can't be countered this
	// turn", an unused Insist's "The next creature spell you cast this
	// turn can't be countered". ADR 0106 §4 decision 6 (#1806).
	//
	// Read from the seat's stored statics on every projection, so a
	// promise disappears the moment a spell spends it (that spell's
	// stack chip takes over) and every entry disappears at cleanup.
	// PUBLIC and unredacted, like end_gates: each came from a spell or
	// ability every player watched resolve, and it changes what a
	// counterspell will do. The printed statics (Chimil) are not
	// listed here: they are on the battlefield for everyone to read.
	// Omitempty: absent for nearly every seat.
	CounterShields []CounterShieldView `json:"counter_shields,omitempty"`

	// DrawLimit is the per-turn draw limit on this player right now
	// (CR 121.2b, #3927, #4016): Narset, Parter of Veils' "can't draw
	// more than one card each turn", or Maralen of the Mornsong's
	// "can't draw cards" as a limit of zero. Nil when none applies.
	// Derived from the battlefield on every projection; public, since a
	// draw that does nothing and a "you may draw" that is never asked
	// are confusing unless the seat says why.
	DrawLimit *DrawLimitView `json:"draw_limit,omitempty"`
}

// DrawLimitView is a seat's draw limit: Max is how many cards the
// player may draw each turn (0 for "can't draw cards"), Left how many
// more they may draw this turn, and Sources the permanents that impose
// it, by name.
type DrawLimitView struct {
	Max     int      `json:"max"`
	Left    int      `json:"left"`
	Sources []string `json:"sources,omitempty"`
}

// viewOfDrawLimit projects the draw limit reaching p, or nil.
func viewOfDrawLimit(g *game.Game, p *game.Player) *DrawLimitView {
	st, ok := g.DrawLimitStatusLocked(p)
	if !ok {
		return nil
	}
	return &DrawLimitView{Max: st.Max, Left: st.Left, Sources: st.Sources}
}

// CounterShieldView is one "can't be countered" grant or unspent
// promise on a seat. Text is the clause as printed; SourceName names
// the card it came from; NextOnly marks a one-use promise that the
// seat's next matching spell will spend.
type CounterShieldView struct {
	Source     string `json:"source,omitempty"`
	SourceName string `json:"source_name"`
	Text       string `json:"text"`
	NextOnly   bool   `json:"next_only,omitempty"`
}

// GameEndGateView is one "can't lose" / "can't win" gate that applies
// to a seat: where it comes from and what it stops. ThisTurn marks a
// granted gate that ends at cleanup (Angel's Grace). ADR 0057
// Decision 7.
type GameEndGateView struct {
	Source     string   `json:"source,omitempty"`
	SourceName string   `json:"source_name"`
	CantLose   []string `json:"cant_lose,omitempty"`
	CantWin    bool     `json:"cant_win,omitempty"`
	ThisTurn   bool     `json:"this_turn,omitempty"`
}

// OutcomeView is the result of an ended game (ADR 0057 Decisions 5
// and 7). Kind is "win" or "draw"; Winner and WinnerSeat are set for a
// win; Cause is "last_standing", "effect", "all_lost" or
// "mandatory_loop"; Source and SourceName name the object whose effect
// won, for an effect win, and the loop's repeating source for a
// mandatory loop's draw (CR 732.4, #2506).
//
// A winning source is public: every card that wins by effect does so
// from the battlefield, the stack or a public trigger, so no knower
// check applies. The name is resolved from the assembled view's
// public zones, and omitted when the object is not in one.
type OutcomeView struct {
	Kind       string `json:"kind"`
	Winner     string `json:"winner,omitempty"`
	WinnerSeat *int   `json:"winner_seat,omitempty"`
	// Winners and WinnerSeats name every winner of a game several
	// players won at once (S8-16: a team's win, Princess Twilight
	// Sparkle, Team-Up!), in seat order; Winner and WinnerSeat are then absent. Omitted for
	// a game with one winner and for a draw.
	Winners     []string `json:"winners,omitempty"`
	WinnerSeats []int    `json:"winner_seats,omitempty"`
	Cause       string   `json:"cause"`
	Source      string   `json:"source,omitempty"`
	SourceName  string   `json:"source_name,omitempty"`
}

// EmblemView is one emblem on the wire (CR 114). Label is what the
// board calls it ("Elspeth, Sun's Champion emblem") and Text is its
// printed ability, for the chip's hover.
//
// Both are read from the catalog on every projection rather than
// stored on the object, so a wording fix in a card file reaches a
// game that is already in progress.
type EmblemView struct {
	InstanceID string `json:"instance_id"`
	Label      string `json:"label"`
	Text       string `json:"text"`
	// Level is how many times the Ring has tempted the emblem's owner
	// (ADR 0114 §2, §9). Absent on every other emblem. For the Ring,
	// Text is the lines it has gained so far.
	Level int `json:"level,omitempty"`
	// Lines are every line of an emblem whose abilities are gained one
	// by one (the Ring), each with the count it is gained at — so the
	// table can show the lines still to come beside the ones gained
	// (ADR 0114 owner decision 1). Absent on every other emblem.
	Lines []EmblemLineView `json:"lines,omitempty"`
	// ZoneAbilities are the emblem's CR 602 activated abilities (#5868,
	// CR 114.4): Karn, Living Legacy's "Tap an untapped artifact you
	// control: This emblem deals 1 damage to any target." The same rows
	// a card's `zone_abilities` carries, read for the emblem's owner
	// with the emblem in the command zone, and sent as an ordinary
	// `activate_ability` with the emblem's instance_id as `source_card_id`.
	// OWNER ONLY, like a graveyard card's rows (#1055): the target sets
	// are narrowed by who is asking, so FilterViewFor takes them off
	// every other seat's frame (the controller of the owner's whole
	// turn keeps them, ADR 0167 §9). Absent on an emblem with none.
	ZoneAbilities []ActivatedAbilityView `json:"zone_abilities,omitempty"`
}

// emblemsWithoutAbilityRows is `in` with every emblem's ZoneAbilities
// taken off, as a copy, so the owner's frame built from the same view
// keeps its rows (#5868). Returns `in` itself when no emblem has any.
func emblemsWithoutAbilityRows(in []EmblemView) []EmblemView {
	if !slices.ContainsFunc(in, func(e EmblemView) bool { return len(e.ZoneAbilities) > 0 }) {
		return in
	}
	out := make([]EmblemView, len(in))
	for i, e := range in {
		e.ZoneAbilities = nil
		out[i] = e
	}
	return out
}

// EmblemLineView is one line of the Ring: its text, and how many
// temptations it takes (CR 701.54c).
type EmblemLineView struct {
	Text string `json:"text"`
	At   int    `json:"at"`
}

// LifeChangeView is the wire representation of a single life-change
// log entry. Always emitted as part of PlayerView; the Player's
// canonical history is bounded server-side at MaxLifeHistoryEntries
// (S08), so the wire payload stays small without per-snapshot
// pruning here.
//
// Seq is game.LifeChange.Seq: a per-player counter that starts at 1
// and only goes up, so the client can key the life-change popup on
// something that survives the cap. Neither the array index nor At
// can do that job — the log stops growing at the cap, and At is
// RFC3339 SECONDS, so two changes in one second collide (#703).
type LifeChangeView struct {
	Delta    int    `json:"delta"`
	NewTotal int    `json:"new_total"`
	At       string `json:"at"` // RFC3339
	Seq      uint64 `json:"seq"`
}

// ZoneView is the wire representation of a Zone. Count is sent
// explicitly so that future visibility-filtered views (e.g. "opponent
// library count but not contents") have a stable field to populate.
type ZoneView struct {
	Kind  string     `json:"kind"`
	Owner string     `json:"owner,omitempty"`
	Count int        `json:"count"`
	Cards []CardView `json:"cards"`
}

// CardView is the wire representation of a Card. Carries an
// unexported `knowers` map for the S13.5 per-viewer redaction in
// FilterViewFor — encoding/json skips unexported fields so the map
// never reaches the wire. FilterViewFor walks the map per viewer,
// clears it on the output, and stamps `KnownByYou` from the lookup.
type CardView struct {
	InstanceID string `json:"instance_id"`
	Name       string `json:"name"`
	Owner      string `json:"owner"`
	Controller string `json:"controller"`
	ScryfallID string `json:"scryfall_id,omitempty"`
	// IsToken reports whether this object is a token (CR 111,
	// game.Card.IsToken — the printed type line's "Token" supertype,
	// same test as the CR 704.5d state-based action). ADR 0078: a
	// token's `scryfall_id`, when present, is a resolved Scryfall
	// TOKEN PRINTING chosen by the server for its art — not a card
	// this player owns or could look up as a purchasable printing.
	// PUBLIC: everyone at a paper table can see a token is a token
	// (CR 111.8), so this survives the non-knower redaction and the
	// face-down-permanent's public-body carve-out untouched — see
	// face_down_view_test.go's redactedCardKeys.
	IsToken bool `json:"is_token,omitempty"`
	// TokenCopy (#3043) is true for a token that is a COPY of a real
	// card (CR 707.2, Vaultborn Tyrant's token): a token that carries an
	// oracle ID. A hand-written token (Treasure, a Soldier) has none by
	// construction. Such a token shows the copied card's art and frame,
	// so without this the board cannot tell it from the original. Public
	// with is_token; never sent without it.
	TokenCopy bool `json:"token_copy,omitempty"`
	// TypeLine is Scryfall's printed type line ("Legendary Creature
	// — Human Wizard"). Carried so the client can filter "creatures
	// only" UIs (the combat panel) without a Scryfall round-trip.
	// Omitted for placeholder demo cards that have no resolved type.
	// Added in S08.
	TypeLine string `json:"type_line,omitempty"`
	// Colors is the effective color list (W/U/B/R/G), including layer-5
	// changes. Absent means colorless; mana cost is not a color fallback.
	Colors []string `json:"colors,omitempty"`
	// Protection is this permanent's CR 702.16 protections, PARSED
	// server-side (#662). The raw tokens are in Abilities like every
	// other keyword; this is the same list with the quality pulled
	// out, because protection is the only keyword whose ability
	// carries a parameter and the grammar has exactly one owner
	// (game/protection.go).
	//
	// Two consumers and the same reason for both. The client's badge
	// row renders the quality rather than the raw token, and the bot
	// may not import internal/game at all (ADR 0033 §3) — so the
	// engine hands both the parse rather than letting either
	// re-implement it.
	Protection []ProtectionView `json:"protection,omitempty"`
	// Power and Toughness are the parsed printed stats. Zero for
	// non-creatures and for any card with non-numeric printed stats
	// ("*", "1+*"). The client uses Power to label combat-panel
	// creature rows; ResolveCombatDamage uses CurrentPower (base +
	// counter modifiers) on the server side. Both omitempty for
	// non-creatures. Added in S08.
	Power int `json:"power,omitempty"`
	// NegativePower preserves signed power for comparisons such as skulk.
	// Present only below zero; Power retains its combat-damage zero clamp.
	NegativePower int `json:"negative_power,omitempty"`
	Toughness     int `json:"toughness,omitempty"`
	// StartingLoyalty is the loyalty a planeswalker card enters the
	// battlefield with (CR 306.5b), printed like Power (#6595). On a
	// planeswalker only, in every zone: a cast's price reads it from the
	// hand, where the card has no loyalty counters yet. Cleared with the
	// rest of the printed data for a viewer who may not see the card.
	StartingLoyalty int  `json:"starting_loyalty,omitempty"`
	Tapped          bool `json:"tapped,omitempty"`
	// NoUntap describes an untap-step restriction or one-shot marker on
	// this battlefield permanent. Static is hidden for face-down cards;
	// Next is public state and survives the face-down identity redaction.
	NoUntap     *NoUntapView   `json:"no_untap,omitempty"`
	Counters    map[string]int `json:"counters,omitempty"`
	IsCommander bool           `json:"is_commander,omitempty"`

	// UntapsOnOthersTurns (#8010) is set on a battlefield permanent that
	// an untap-step permission untaps during the untap step of every
	// other live player (Endbringer's "during each other player's untap
	// step", Seedborn Muse's permanents): tapping it costs no block on
	// the next player's turn. Public, from the permanents' printed text.
	UntapsOnOthersTurns bool `json:"untaps_on_others_turns,omitempty"`

	// IsCompanion marks a deck's revealed companion (ADR 0172 §3),
	// outside the game or after it has come into the game. Public: the
	// card was revealed to the table. The client's "Companion" badge.
	IsCompanion bool `json:"is_companion,omitempty"`
	// IsSignatureSpell marks an Oathbreaker deck's signature spell
	// (#8522): the client tags it in the command zone. Public like
	// IsCommander, and cleared with it for a viewer who may not see the
	// card.
	IsSignatureSpell bool `json:"is_signature_spell,omitempty"`
	// SignatureFor is a partner Oathbreaker deck's signature spell's own
	// Oathbreaker, by instance ID (#10199, ADR 0249 §8): the one that
	// must be on the battlefield for the spell to be cast. Set only on
	// the spell in its owner's command zone, and only where the engine
	// paired it (Player.SignatureSpellOathbreakers); absent for a deck
	// with one Oathbreaker. Public like IsSignatureSpell.
	SignatureFor string `json:"signature_for,omitempty"`
	// SignatureForName is that Oathbreaker's name, beside SignatureFor,
	// while it sits face up in a public zone (the command zone, the
	// battlefield, a graveyard, exile, the stack), so an opponent's
	// board can say which Oathbreaker the spell waits for after it has
	// left the command zone. Absent otherwise.
	SignatureForName string `json:"signature_for_name,omitempty"`
	// AttractionLights are the numbers lit up on an Attraction (CR
	// 717.1, ADR 0207 §6): a die result that matches one visits it.
	// Printing data, so redacted with the rest of a hidden card's
	// identity. Absent on every other card.
	AttractionLights []int `json:"attraction_lights,omitempty"`
	// Sprocket is the sprocket (1-3) a Contraption was assembled onto
	// (game/contraptions.go). Public on the battlefield, where it is;
	// redacted with the rest of a hidden card's identity. Absent on every
	// other card.
	Sprocket int `json:"sprocket,omitempty"`
	// Stickers are the stickers on this object (CR 123, ADR 0208 §6), in
	// the order they were put on. Public on a public object, redacted
	// with the rest of a hidden card's identity. Absent when it has none.
	Stickers []StickerView `json:"stickers,omitempty"`
	// DamageMarked is the damage currently noted on this creature
	// (S13.1 — feeds the lethal-damage SBA). Cleared by the
	// cleanup-step turn-based action and on zone exit. Only
	// meaningful for creatures on the battlefield; omitted when
	// zero. Added in S13.1.
	DamageMarked int `json:"damage_marked,omitempty"`
	// RegenerationShields is how many regeneration shields (CR 701.19a)
	// this permanent is carrying — the number of times the next
	// destructions this turn will tap it, remove all damage from it and
	// take it out of combat instead of killing it. Public, like the
	// damage above and for the same reason: everyone at the table needs
	// it to decide whether removal is worth casting. Cleared at the
	// cleanup step and on zone exit; omitted when zero. Added in #667.
	RegenerationShields int `json:"regeneration_shields,omitempty"`
	// UmbraArmor is how many Auras attached to this permanent would each
	// replace its destruction with umbra armor (CR 702.89a: "If enchanted
	// permanent would be destroyed, instead remove all damage marked on
	// it and destroy this Aura"), their own or granted (Umbra Mystic).
	// Public, like the Auras. Battlefield only; omitted when zero
	// (#9010).
	UmbraArmor int `json:"umbra_armor,omitempty"`
	// ExiledIfItDies names the effects that would exile this permanent
	// instead if it died now (ADR 0108 §1 decision 6): Lava Coil's "if
	// that creature would die this turn, exile it instead", by source
	// name, oldest first. Public, like the shields above: it changes
	// what killing the creature does. Battlefield only; omitted when
	// empty.
	ExiledIfItDies []string `json:"exiled_if_it_dies,omitempty"`
	// ExiledWith is the instance ID of the permanent this card is "exiled
	// with" (CR 607.2a): Mimic Vat's imprint. On a card in exile that the
	// viewer may look at, whose exiling permanent is still the object that
	// exiled it; omitted otherwise. Added in #7119, on face-down cards in
	// #6665.
	ExiledWith string `json:"exiled_with,omitempty"`
	// CantBeRegenerated is true for a permanent that can't be
	// regenerated this turn (ADR 0108 §2 decision 5, CR 701.19c):
	// Incinerate's or Whippoorwill's mark. Public; battlefield only.
	CantBeRegenerated bool `json:"cant_be_regenerated,omitempty"`
	// DetainedBy names the sources detaining this permanent (#6530,
	// CR 701.35a): until that player's next turn it can't attack or
	// block and its activated abilities can't be activated. The
	// restrictions themselves are in Restrictions; this says why, so the
	// board can show the detain worked. Public; battlefield only;
	// omitted when nothing detains it.
	DetainedBy []string `json:"detained_by,omitempty"`
	// AssignsNoCombatDamage is true for a creature that assigns no combat
	// damage this turn (ADR 0187 §4, CR 510.1a): Carrion Rats' or Carrion
	// Wurm's mark. Public; battlefield only.
	AssignsNoCombatDamage bool `json:"assigns_no_combat_damage,omitempty"`
	// CombatDamageLimit is the most combat damage one source can deal this
	// creature while a standing prevention covers it (#7610, CR 615.1a):
	// 0 under Cho-Manno's or Iroas's "prevent all damage", 1 for another
	// Dinosaur beside Temple Altisaur. Absent when nothing prevents it, or
	// when the prevention depends on the source. Public; battlefield only.
	CombatDamageLimit *int `json:"combat_damage_limit,omitempty"`
	// RiotHaste is true for a permanent whose haste came from its own
	// riot (CR 702.136a, ADR 0109 §10 decision 7): the client labels
	// its haste chip "Riot". Public; battlefield only.
	RiotHaste bool `json:"riot_haste,omitempty"`
	// LandTypeEffects are the resolved effects changing this
	// permanent's land types, oldest first (ADR 0109 §1 decision 7):
	// Tidal Warrior's "becomes an Island until end of turn", Navigator's
	// Compass's "in addition to its other types". The type line shows
	// the result; this says why and for how long. A static type change
	// (Spreading Seas, Blood Moon) is not listed. Public; battlefield
	// only; omitted when empty.
	LandTypeEffects []LandTypeEffectView `json:"land_type_effects,omitempty"`
	// Anthems are this permanent's declared "+N/+N" statics with the
	// creatures each reaches now (#7214, ADR 0242, anthem_view.go):
	// Chief of the Foundry's +1/+1 and the Thopters it pumps. Public on
	// the battlefield; omitted when empty. On a hand card (#8173,
	// stampHandAnthems) the creatures it would reach if its owner cast
	// it now, cleared with the card for a seat that can't see it.
	Anthems []AnthemView `json:"anthems,omitempty"`
	// KeywordGrants are the keywords this permanent's declared statics
	// give other creatures now (#7498, ADR 0242's amendment): Ainok
	// Bond-Kin's first strike on each creature with a +1/+1 counter.
	// Public; battlefield only; omitted when empty.
	KeywordGrants []KeywordGrantView `json:"keyword_grants,omitempty"`
	// CantBeBlockedBy are the "can't be blocked by creatures with power 2
	// or less" rules that bind this creature now, printed, granted or from
	// another permanent (#7550, ADR 0045's amendment of 2026-12-23,
	// blocker_bars_view.go). Only comparisons of power are listed: a rule
	// about anything else (a colour, Walls) is not here. Public;
	// battlefield only; omitted when empty.
	CantBeBlockedBy []BlockerBarView `json:"cant_be_blocked_by,omitempty"`
	// CantBlockAttackers are the blocker-side rules that bind this
	// creature now (#8392, blocker_bars_view.go): the attackers it can't
	// block, as a comparison of their power. Sidar Kondo of Jamuraa's
	// "creatures your opponents control without flying or reach can't
	// block creatures with power 2 or less" is listed on each such
	// creature, Ironclaw Orcs' "can't block creatures with power 2 or
	// greater" on the Orcs. A rule about anything else is not here. Public;
	// battlefield only; omitted when empty.
	CantBlockAttackers []AttackerBarView `json:"cant_block_attackers,omitempty"`
	// FaceDown reflects Card.FaceDown — a card flipped face-down
	// by morph / manifest / mutate-bottom (CR 708). Distinct from
	// KnownByYou: a face-down creature is face-down to everyone
	// visually, but the morph caster (and anyone else who saw it
	// face-up or via reveal) still has KnownByYou=true so their
	// client can hover-reveal the printed characteristics. Added
	// in S13.5.
	FaceDown bool `json:"face_down,omitempty"`
	// FaceDownKind is WHY the card is face down (ADR 0069) — one of
	// "exiled", "foretold", "manifested", "morphed", "disguised",
	// "cloaked", "turned" (an effect, not a keyword, put it face down
	// — #1209, #1270), or absent for a face-up card. PUBLIC: every player
	// can see that a permanent is a morph and that an exiled card is
	// foretold, so it survives the non-knower redaction. The client
	// uses it to label the card back.
	FaceDownKind string `json:"face_down_kind,omitempty"`
	// FaceVisible is whether THIS viewer may look at the face of a
	// face-down object — the controller of a CR 708.5 permanent, the
	// owner of a foretold card (CR 702.143d), the holder of a look
	// grant for a face-down creature someone else controls (#5251,
	// `lookers`), nobody for a plain face-down exile (CR 406.3).
	// Stamped per-viewer by
	// FilterViewFor beside KnownByYou and never trusted from the
	// input; it is exactly `face_down && known_by_you`, on the wire
	// rather than derived client-side because it is the rules
	// permission and one place should own it. The client renders the
	// real face plus a face-down badge when it is true and a card
	// back when it is not. Added by ADR 0069.
	FaceVisible bool `json:"face_visible,omitempty"`
	// FaceUp is the printed card underneath a face-down permanent, on the
	// view of the permanent's CONTROLLER alone (#8172, CR 708.5): what a
	// player sees when they peek at their own morph, disguise, manifest
	// or cloak. Every other viewer, an opponent, a look-grant holder, a
	// spectator, the admin view and a replay, gets nothing: the object
	// is still the public 2/2 for all of them, and `name`, `type_line`
	// and `power`/`toughness` above stay that 2/2 for the controller
	// too. Stamped by stampFaceUpFor and never trusted from the input.
	// Battlefield only; absent on a face-up card.
	FaceUp *FaceUpView `json:"face_up,omitempty"`
	// PhasedOut marks a card in the `phased_out` zone (CR 702.26,
	// #1199, ADR 0084). Always true there and absent everywhere else,
	// so the bit is redundant with the zone it arrived in — carried
	// anyway so that a client rendering phased-out permanents IN PLACE
	// one day has it without another wire change, and so that a card
	// pulled out of the zone into a list still says what it is.
	//
	// PUBLIC, like face_down_kind: everyone at the table can see that
	// a permanent phased out, and everyone needs to, because the board
	// simply stops showing it otherwise. Survives the non-knower
	// redaction.
	PhasedOut bool `json:"phased_out,omitempty"`
	// Dredge is N on a card in a GRAVEYARD that has dredge N of its own
	// (CR 702.52a, #6900): the card returns to its owner's hand in place
	// of a draw. Printed on the card, and a graveyard is public, so every
	// viewer reads it. Zero (omitted) for every other card, every other
	// zone and a dredge another permanent grants. Computed on every view,
	// never stored.
	Dredge int `json:"dredge,omitempty"`
	// KnownByYou reports whether the viewer is currently a knower
	// of this card's identity (S13.5). Computed per-viewer at
	// FilterViewFor time. When false, printed characteristics
	// (name, type_line, scryfall_id, power, toughness, counters)
	// are redacted to their zero values; the instance ID, zone,
	// controller, tapped state, and battlefield position remain
	// visible so the engine state stays observable. Added in S13.5.
	KnownByYou bool `json:"known_by_you,omitempty"`

	// LibraryTop marks the one card an opponent's library zone may carry
	// (keepKnownTopInLibraryZone): the top of that library, which this
	// viewer sees where it sits under CR 401.5's standing visibility
	// ("play with the top card of your library revealed", or a look its
	// cast permission carries). It is that seat's next draw. Set on no
	// other card: not on the viewer's own library, and not on a card a
	// one-shot reveal made known (#9263, ADR 0247 amendment 6). The card
	// is already on the wire; the mark says why, so a reader can tell
	// it from a card a test or a replay put there.
	LibraryTop bool `json:"library_top,omitempty"`

	// KnownBySeats lists the OTHER seats (by player ID, table order)
	// that currently know this hand card (#671, ADR 0028's 2026-10-13
	// amendment). Stamped by FilterViewFor on the viewer's OWN hand
	// cards only and never on anyone else's, because "who has seen my
	// card" is the owner's information and handing it to an opponent
	// would tell them who else has been shown what. Empty when nobody
	// else knows the card.
	KnownBySeats []string `json:"known_by_seats,omitempty"`

	// knowers is the set of player UUID strings that currently
	// know this card. Populated by viewOfCard from
	// game.Card.KnownBy; consumed by FilterViewFor which clears it
	// on the output. Unexported so encoding/json drops it from
	// the wire — the only consumer is the in-process per-viewer
	// projection. Added in S13.5.
	knowers map[string]bool

	// lookers is the seats that may look at this face-down creature
	// through a look grant right now (#5251: Found Footage's static,
	// Lumbering Laundry's until end of turn), stamped per frame by
	// stampFaceDownLooks from game.FaceDownLookGrantsLocked. Apart from
	// knowers on purpose: a grant is a permission to one player, not a
	// reveal to the table, so it makes THAT seat (and a player
	// controlling it, CR 723.4) a knower and never counts toward a
	// spectator's "every seat knows it". Unexported, like knowers, and
	// cleared by redactCardForViewer, so it never reaches the wire, a
	// replay or the log.
	lookers map[string]bool

	// faceUp is FaceUp before the controller check: built by viewOfCard
	// for every face-down permanent and promoted by stampFaceUpFor.
	// Unexported, so neither the unfiltered view, a replay file nor the
	// log ever carries it.
	faceUp *FaceUpView

	// libraryTop marks the card the CR 401.5 standing visibility rule
	// currently applies to — the top of its owner's library, under a
	// "you may look at the top card" or "play with the top card
	// revealed" permanent. Set by stampLibraryTop, read by
	// keepKnownTopInLibraryZone.
	//
	// It exists because being KNOWN and being VISIBLE IN THE ZONE are
	// different facts. A one-shot "reveal the top two cards of your
	// library" makes those cards known to everyone — that is what the
	// reveal frame carries — but it does not make them visible sitting
	// in the library afterwards. Keying the zone projection on
	// KnownByYou alone would have leaked exactly that. Unexported, so
	// encoding/json never puts it on the wire.
	libraryTop bool

	// oracleID is the card's catalog key, kept off the wire (the
	// client keys art on scryfall_id) so the post-projection
	// legal-target stamp can look the TargetSpec up. Added in S20.
	oracleID string

	// castOffers holds the announce-time cast stamps this card carries
	// for a seat whose answer is NOT the public one, keyed by seat
	// UUID string: legal_targets, clauses, modes, additional_cost,
	// optional_costs, tap_cost, alternative_costs,
	// alternative_cost_required, target_cost_notes, phyrexian_symbols,
	// cant_cast, castable_here and the grant behind them.
	//
	// It exists because a legal target set is not a view of the board:
	// hexproof, shroud and "target opponent" all narrow it by who is
	// asking, so seat A's answer is not seat B's to read. The exported
	// fields carry the answer that is PUBLIC — the zone owner's own
	// cast out of their own pile, which is every printed flashback
	// card in every graveyard — and everything else lives here until
	// FilterViewFor promotes ONE seat's entry into those fields and
	// drops the map (applyCastStampsFor).
	//
	// A MAP since #1037, where it was one seat and one set of stamps
	// (`castOffersFor`, #978). A CardView is one struct, so a card two
	// seats may both cast — a Snapcaster flashback under somebody
	// else's Wrexial grant, two impulse grants over one exiled card —
	// could only carry one of the two answers, and the second holder
	// got the public zone and no picker for a cast the engine would
	// accept. The wire shape is unchanged, because the frame is built
	// per viewer already: this is the in-process projection catching
	// up with that.
	//
	// Unexported, so encoding/json never puts it on the wire, and
	// cleared on the way out like `knowers` so repeated FilterViewFor
	// calls stay stable.
	castOffers map[string]castStamps
	// abilityOffers holds a battlefield permanent's ability rows as its
	// CONTROLLER receives them, keyed by seat UUID string (#1369): the
	// same rows the exported ActivatedAbilities / ManaAbilities carry,
	// plus the cost-option lists read out of that player's HAND —
	// `discard_cost_options`, `exile_cost_options`.
	//
	// castOffers' carrier one zone over, and for the same sentence: an
	// option list answers "what may YOU pay", and "the creature cards
	// in your hand" is also a count and a set of instance IDs out of a
	// zone CR 402.3 hides from everybody else. The exported fields
	// carry the public half (publicActivatedAbilityRow,
	// publicManaAbilityRow) and FilterViewFor hands the controller
	// their own rows back (applyAbilityOffersFor).
	//
	// Filed only when a row actually carries a hidden list, which is
	// a handful of permanents in a whole game. Unexported, and cleared
	// on the way out like castOffers.
	abilityOffers map[string]abilityOfferRows
	// BattleX, BattleY are the normalised battlefield position in
	// [0, 1] stamped by the `set_battlefield_position` action.
	//
	// Pointers, and set by viewOfZone for the BATTLEFIELD ZONE ONLY
	// (#29). Absent therefore means exactly one thing — "this card is
	// not on the battlefield" — and never "this card is at the
	// origin". Previously both were plain float64 with omitempty,
	// which dropped the pair whenever it was (0, 0) and so conflated
	// a card stamped at the origin with one that had never been
	// positioned. That origin is not an exotic input:
	// SetBattlefieldPosition CLAMPS rather than rejects, so every
	// negative and NaN coordinate a client sends lands on exactly 0,
	// and x=0 is "first in the row" for the client's within-row sort —
	// the single most useful slot to be able to name.
	//
	// Scoping the emission to the battlefield rather than simply
	// dropping omitempty is what keeps the frame small. Off the
	// battlefield the pair is meaningless by construction (zone exit
	// clears it, see game/zone.go), and those zones are most of the
	// frame: a redacted library card is four keys, so always emitting
	// would have grown the bulk of every broadcast by ~20% to say
	// "(0, 0)" about cards that have no position at all.
	//
	// Note this makes the wire honest, not more expressive. game.Card
	// has no "positioned" flag, so "on the battlefield but never
	// positioned" is not a state the server can distinguish from
	// (0, 0) in the first place — every battlefield card carries the
	// pair and unpositioned ones read (0, 0). Giving that its own
	// representation means adding real state to game.Card, which
	// waits on the within-row reorder UX being designed (#30, #35).
	BattleX *float64 `json:"battle_x,omitempty"`
	BattleY *float64 `json:"battle_y,omitempty"`
	// AttackingTarget is the ID this card is currently declared to
	// attack, or omitted if not declared. Cleared on zone exit and by
	// clear_combat. Added in S08.
	//
	// S27: this is no longer always a player ID. An attacker may be
	// declared against a player, a planeswalker or a battle
	// (CR 508.1d), and the id is a seat id or an instance id
	// accordingly. AttackingTargetKind says which, so the client
	// never has to guess by trying one lookup and falling back to the
	// other.
	AttackingTarget string `json:"attacking_target,omitempty"`
	// AttackingTargetKind is "player", "planeswalker" or "battle" —
	// what AttackingTarget names. Omitted when nothing is declared.
	// Added in S27.
	AttackingTargetKind string `json:"attacking_target_kind,omitempty"`
	// AttackBand is the band this attacker is in (CR 702.22c, ADR 0224):
	// attackers with the same number attack as one band, so blocking
	// one blocks them all (CR 702.22h). Numbered 1, 2, ... in battlefield
	// order of each band's first member, and omitted for an attacker in
	// no band or the only member of its band still in combat. Public:
	// the band is announced to the table (CR 508.1e).
	AttackBand int `json:"attack_band,omitempty"`
	// DefendingPlayer is the seat defending against this attack — the
	// only seat whose creatures may block it (CR 802.4a, #1339): the
	// player attacked, the controller of the planeswalker attacked, or
	// the PROTECTOR of the battle attacked. Computed by the server so
	// the client's block picker never re-derives who defends a battle.
	// Omitted when nothing is declared. An attacker whose planeswalker
	// or battle has left the battlefield keeps the player who was
	// defending it (CR 506.4c "it may be blocked", CR 802.2a; #1364),
	// with attacking_target_kind absent because it attacks nothing.
	DefendingPlayer string `json:"defending_player,omitempty"`
	// ProtectorPlayer is the seat protecting this battle (CR 310.9a),
	// or omitted for every other card type and for a battle whose
	// protector prompt has not been answered yet. Public information:
	// the whole table needs to know who is defending, because it
	// decides who may attack it. Added in S27.
	ProtectorPlayer string `json:"protector_player,omitempty"`
	// Defense is the battle's current defense counter total, lifted
	// out of the counters map for the same reason loyalty is rendered
	// specially: it is the card's life total, not one pip among
	// several. Omitted for non-battles. Added in S27.
	Defense int `json:"defense,omitempty"`
	// BlockingTarget is the attacker instance ID this card is
	// currently declared to block, or omitted if not declared.
	// Cleared on zone exit and by clear_combat. Added in S08.
	BlockingTarget string `json:"blocking_target,omitempty"`
	// BlockingTargets is every attacker this card blocks, in
	// declaration order, when it blocks two or more (#1706 — High
	// Ground, Palace Guard). Omitted for an ordinary blocker, whose one
	// attacker is BlockingTarget; when present its first entry repeats
	// BlockingTarget.
	BlockingTargets []string `json:"blocking_targets,omitempty"`
	// BlockCapacity is how many attackers this creature can block when
	// an effect lets it block more than one ("can block an additional
	// creature each combat"), and BlocksAnyNumber is set instead when
	// it can block any number (#1706, game.BlockCapacity). Both are
	// omitted for the ordinary creature that blocks one. Public: they
	// are read off the effective characteristic, and a face-down
	// creature has no text of its own to leak.
	BlockCapacity   int  `json:"block_capacity,omitempty"`
	BlocksAnyNumber bool `json:"blocks_any_number,omitempty"`
	// AttackCost and BlockCost are the NON-MANA costs this creature's
	// controller must pay to attack or block with it (#6190, CR 508.1h /
	// 509.1d) — Exalted Dragon's "unless you sacrifice a land", Hollow
	// Warrior's "unless you tap an untapped creature you control",
	// Floodtide Serpent's "unless you return an enchantment you control
	// to its owner's hand".
	//
	// AttackCost is priced against a target this creature may attack, so
	// it is present only while it could be declared attacking; BlockCost
	// is priced for the creature alone, so the dock can show the price
	// before a block is staged. Both are absent at every table with no
	// such cost on it.
	AttackCost []CombatCostDemandView `json:"attack_cost,omitempty"`
	BlockCost  []CombatCostDemandView `json:"block_cost,omitempty"`

	// CantBlockAlone marks a creature that "can't block alone" (#5396,
	// game.BlockRule.NotAlone; CR 506.5, 509.1b): it may block only
	// beside another blocker of its controller's, or of their teammate's
	// in Two-Headed Giant (CR 805.10d). Public, read off its
	// abilities; cleared on a face-down permanent.
	CantBlockAlone bool `json:"cant_block_alone,omitempty"`
	// GoadedBy is the player ID whose goad on this creature is the most
	// recent, or empty when it is not goaded. Cleared on zone exit.
	// Added in S10; enforced since #1571 — a goaded creature attacks
	// each combat if able and attacks a player other than the goader if
	// able (CR 701.15b), judged with every other CR 508.1d requirement.
	// Since #1598 a creature may be goaded by several players at once
	// (CR 701.15c): this field keeps its meaning for a client that reads
	// one ID ("is it goaded, and by whom lately"), and Goaders has them
	// all.
	GoadedBy string `json:"goaded_by,omitempty"`
	// Goaders is every player whose goad is on this creature, oldest
	// goad first, each ending as that player's next turn begins
	// (CR 701.15a). Omitted when not goaded; when present its last
	// entry equals GoadedBy. #1598. Since #2733 a goad from a continuous
	// effect (an Aura's "enchanted creature is goaded", Hot Pursuit's)
	// is listed too, ahead of the resolved goads, and lasts as long as
	// that effect does.
	Goaders []string `json:"goaders,omitempty"`
	// MustAttack is true on a creature the active player owes an
	// attack with right now (#1571, CR 508.1d): during
	// declare_attackers, while the declaration could still obey a
	// requirement it does not — Zurgo not yet declared, a goaded
	// creature at home, Grand Melee — and this creature is one of the
	// attacks that would answer it. Under a limit that only lets one
	// of two such creatures attack, both are marked until one does.
	// It clears the moment the active player's pass would be
	// accepted. Public, like the declarations themselves: the
	// requirement's sources are on the board. The server computes it
	// (game.MustAttackForEffect, the enumerator's own answer); the
	// client renders it and never derives a requirement.
	MustAttack bool `json:"must_attack,omitempty"`
	// MustBlock is true on a creature a defending player owes a block
	// with right now (#1597, CR 509.1c): during declare_blockers, while
	// their declaration is pending and could still obey a requirement
	// it does not — Lure, "blocks each combat if able", Grand Melee,
	// "must be blocked if able" — and this creature is one of the
	// blocks the server wants (game.MustBlockForEffect, the same blocks
	// the enumerator offers as the required answer). It clears the
	// moment that defender's pass would be accepted. Public, like the
	// declarations. The client renders it and never derives a
	// requirement.
	MustBlock bool `json:"must_block,omitempty"`
	// BlockRefusals (#3898) lists, on a creature a defending player who
	// is still declaring could put into the declaration, each attacker
	// it could not be declared blocking on its own right now, with the
	// validator's reason token (one of the illegal_block reasons) and
	// its sentence, addressed to the creature's controller. A lone block
	// on a menace attacker reads too_few_blockers, and the attacker's
	// MinBlockers says how many it takes. Pairs the declaration already
	// holds are left out, and so is anything face down. Only during
	// declare_blockers (game.LoneBlockRefusalsForEffect). The client
	// greys those attackers while this creature is selected and shows
	// the sentence; it never derives a block rule.
	BlockRefusals []BlockRefusalView `json:"block_refusals,omitempty"`
	// MinBlockers (#3898) is the fewest creatures that may block this
	// attacker (CR 509.1b): 2 for menace. Only on an attacking creature
	// during declare_blockers, and only when it is 2 or more
	// (game.MinBlockersForEffect).
	MinBlockers int `json:"min_blockers,omitempty"`
	// AttachedTo is the CR 301.5c / CR 303.4 attachment relation for
	// an Equipment or an Aura: the permanent or player this card is
	// attached to. Omitted for the overwhelming majority of cards,
	// which are attached to nothing.
	//
	// One direction only. The reverse list ("what is attached to
	// this creature") is DERIVED on the client by partitioning the
	// battlefield, the same shape PlayerPanel already uses for its
	// type buckets — two wire representations of one relation can
	// disagree, and one cannot.
	//
	// Not redacted: attachment is public battlefield state exactly
	// like attacking_target. Added in S24 (ADR 0036 decision 13).
	AttachedTo *TargetRefView `json:"attached_to,omitempty"`
	// HostLostGrants is set on an attachment whose host lost all
	// abilities after it became attached (CR 613.1f, 613.7): the host
	// doesn't have the abilities this card grants it, a ward among them
	// (#9608, Turn to Frog on a creature wearing Lavaspur Boots). Its
	// power and toughness bonus still applies.
	HostLostGrants bool `json:"host_lost_grants,omitempty"`
	// Auto signals that this card is in the S14 effect catalog —
	// when it resolves (or ETBs), a registered effect fires
	// automatically rather than relying on manual sandbox clicks.
	// Omitted when false so non-catalog cards (the majority) don't
	// carry the field on the wire. Added in S14 sub-PR 3.
	Auto bool `json:"auto,omitempty"`
	// Unimplemented is the honest inverse of Auto, and it is
	// deliberately NOT !Auto. Most cards in a real deck have no
	// catalog Spec and do not need one: printed keywords are
	// enforced for every card in the dump since #317 / #319 / #320,
	// a vanilla creature is complete, a basic land taps off its type
	// line. This bit is set only when the card prints rules the
	// engine will not run — the case behind reports #321, #324,
	// #325, #332 and #333, where five uncatalogued cards resolved
	// into silence and the player had no way to tell that was by
	// design. See game.Unimplemented.
	//
	// Omitted when false. The client surfaces it where a player
	// forms an expectation and nowhere else — the hover/inspect
	// panel and the stack, not as a permanent board badge, which on
	// a real battlefield would be most of the cards on the table.
	Unimplemented bool `json:"unimplemented,omitempty"`
	// OutOfScope is the sentence a player is told about a card C2 has
	// decided not to play (#8353, game.OutOfScope): the Un cards whose
	// mana is a half or infinite. The hover/inspect panel shows it in
	// place of the unimplemented line. Absent for every other card, and
	// cleared with Unimplemented on a redacted or face-down card.
	OutOfScope string `json:"out_of_scope,omitempty"`
	// MayMakeManaUnautomated (#2258, ADR 0118 decision 8) marks a
	// card whose printed text has a mana ability the catalog does not
	// run: Unimplemented and a printed "Add {X}" clause. Smart
	// autopass reads it on the battlefield to hold the main phase
	// for "Cast anyway". Omitted when false; cleared with
	// Unimplemented on a face-down card. See game.MayMakeManaUnautomated.
	MayMakeManaUnautomated bool `json:"may_make_mana_unautomated,omitempty"`
	// DiscardByOpponent (ADR 0153 §5) is on a card in a hand that does
	// something when a spell or ability an opponent controls makes its
	// owner discard it, declared by the card's catalog constructor and
	// never inferred from its text: "battlefield" (it is put onto the
	// battlefield instead of the graveyard), "library" (it goes on top
	// of its owner's library instead; Nephalia Academy declares this for
	// every card in its controller's hand) or "trigger" (the discard
	// triggers an ability of the card). Omitted when the card does
	// nothing of the kind, and cleared with the rest of a hidden card's
	// identity. The bot prices such a discard off it.
	DiscardByOpponent string `json:"discard_by_opponent,omitempty"`
	// CastSurfaceView is the announce surface of the card AS THE FACE
	// IT IS SHOWING. Embedded rather than listed, so `target_mode`,
	// `legal_targets` and the rest keep the names and the JSON keys
	// they have always had while CardFaceView carries the identical
	// block for a face that is NOT up (#992).
	CastSurfaceView
	// ExilePlay is the S21 sub-PR 6 impulse-exile grant. Present
	// only while the card is in exile with a live permission;
	// absent — which is nearly always — the card is inert exile.
	ExilePlay *ExilePlayView `json:"exile_play,omitempty"`
	// ActivatedAbilities are the CR 602 activated abilities this
	// permanent offers, from its controller's point of view (public
	// information, so present on every viewer's copy). Absent off
	// the battlefield and for cards with none. Added in S21 sub-PR 2.
	ActivatedAbilities []ActivatedAbilityView `json:"activated_abilities,omitempty"`
	// ZoneAbilities are the CR 602 activated abilities this card
	// offers from the NON-BATTLEFIELD zone it is sitting in — the
	// hand (cycling and typecycling, CR 702.29a/e), a graveyard
	// (unearth CR 702.84a, scavenge CR 702.97a, embalm CR 702.128a),
	// exile, the command zone. Whatever `ActivatedAbilityShape.Zones`
	// names. Absent for every card that prints none, which is nearly
	// all of them.
	//
	// It was `hand_abilities` through #660, when the hand was the only
	// zone the field existed for; #1221 opened the other three and
	// renamed it rather than adding `graveyard_abilities` beside it.
	// One field is the point: the engine has ONE activation path with
	// a zone dimension (ADR 0062 Decision 1), so the wire has one row
	// list and the client has one reader.
	//
	// A separate field from ActivatedAbilities rather than a reuse,
	// and ADR 0062 Decision 5 says why: the two lists are disjoint by
	// construction, but they are read by different UI (a permanent's
	// menu versus a hand card's popover or the zone browser's row),
	// and a client that has not been taught about this field shows
	// nothing rather than showing a cycling row on a battlefield
	// permanent.
	//
	// UNLIKE ActivatedAbilities, this is NOT public, and since #1221
	// that is enforced rather than inherited. Through #660 it rode
	// the hand's own secrecy — FilterViewFor strips other seats'
	// hands wholesale. A GRAVEYARD is public, so the same trick would
	// have shipped one seat's answer to the whole table: the rows
	// carry `legal_targets` and `clauses`, which hexproof, shroud and
	// "target opponent" narrow BY WHO IS ASKING (#1055). So the list
	// rides castOffers like every other per-seat announce answer and
	// reaches exactly the seat whose card it is.
	//
	// `index` is the ability's index in the card's FULL ability
	// list, so the client sends the same activate_ability payload it
	// sends for a permanent. Added for #660, widened by #1221.
	ZoneAbilities []ActivatedAbilityView `json:"zone_abilities,omitempty"`
	// ZoneManaAbilities are the CR 605 MANA abilities this card offers
	// from the non-battlefield zone it is sitting in (#1228) — a hand
	// or a graveyard (game.supportedManaAbilityZones). The Spirit
	// Guides' "Exile this card from your hand: Add {R}" and
	// Jack-o'-Lantern's "{1}, Exile this card from your graveyard: Add
	// one mana of any color" (#5896) are the printed family.
	//
	// `zone_abilities`' twin, one ability kind over, and separate from
	// it for the reason `mana_abilities` is separate from
	// `activated_abilities`: the two payloads differ
	// (`activate_mana_ability` against `activate_ability`) and a
	// client sends the row it read.
	//
	// Not public, and it rides castOffers for the same reason
	// `zone_abilities` does — an activation row answers "what may YOU
	// announce about this card, from here". A hand is already hidden
	// wholesale; the graveyard (#5896) is a public pile, and this is
	// what keeps one seat's answer from shipping to the table (#1055,
	// #1167).
	//
	// `index` is the ability's index in the card's FULL mana-ability
	// list, so the client sends the same activate_mana_ability payload
	// it sends for a permanent.
	ZoneManaAbilities []ManaAbilityView `json:"zone_mana_abilities,omitempty"`
	// SpecialActions are the CR 116.2 special actions this card
	// offers while it is IN HAND — "Foretell {2}" (CR 702.143a),
	// "Suspend 1—{R}" (CR 702.62a). Each entry is a menu row the
	// client fires directly as a `special_action` action; neither
	// kind's cost needs a choice, so there is no picker between the
	// row and the wire.
	//
	// `available` is the per-kind TIMING answer for right now, from
	// the engine's own table — so the client greys the row instead
	// of re-deriving "is it my turn" and "could I cast this" and
	// getting split second backwards. ADR 0062 Decision 4.
	//
	// Not public, and stripped by the same redaction that strips
	// zone_abilities: "Suspend 4—{U}" names Ancestral Vision.
	//
	// #1391: also on the top card of its owner's LIBRARY when a
	// permanent grants a special action there (Fblthp, Lost on the
	// Range's plot). The owner sees it only while they can see the
	// card, and FilterViewFor drops it from every other seat's frame
	// even when the card is revealed.
	SpecialActions []SpecialActionView `json:"special_actions,omitempty"`
	// SummoningSick reports CR 302.6 sickness: the permanent is a
	// creature, it entered this turn and it has no haste, so it
	// can't attack or pay a {T} cost. Battlefield creatures only —
	// a Treasure, a mana rock or a fetchland that arrived this turn
	// is NOT sick and must not be greyed (#530, and the reports it
	// caused: #365, #368). Added in S21 sub-PR 2 for the
	// activated-ability menu's affordance; the server does the real
	// check.
	SummoningSick bool `json:"summoning_sick,omitempty"`
	// ActivatesAsThoughHaste marks a summoning-sick creature whose
	// controller may still pay its {T} and {Q} costs, under an "as
	// though those creatures had haste" static (Thousand-Year Elixir,
	// #3928, CR 609.4). It can still not attack. The engine's gate
	// (game.ActivationSummoningSickLocked) answers it, for the
	// controller; another seat's "any player may activate" row stays
	// sick. Set only beside summoning_sick.
	ActivatesAsThoughHaste bool `json:"activates_as_though_haste,omitempty"`
	// EchoDue marks a battlefield permanent whose echo will trigger at
	// its controller's next upkeep (ADR 0108 §5 decision 5, CR 702.30a):
	// it came under their control since the beginning of their most
	// recent upkeep. Derived from two counters, never stored. A
	// face-down permanent has no echo (CR 708.2), so it never carries
	// it.
	EchoDue bool `json:"echo_due,omitempty"`
	// LoyaltyActivated reports CR 606.3: this planeswalker has
	// already had a loyalty ability activated this turn, so every
	// entry in ActivatedAbilities carrying a LoyaltyCost is greyed
	// until the turn cursor moves on. Battlefield planeswalkers
	// only. Before S27 this lived only in the server's
	// Game.LoyaltyActivatedThisTurn map, which is why the client's
	// canActivateLoyalty had to guess. Added in S27 (#329, #334).
	// Since ADR 0145 it means "no loyalty activation is LEFT this
	// turn" (Game.LoyaltySpentLocked): a permanent that may activate
	// them twice each turn (Urza, Planeswalker) is greyed after its
	// second, not its first.
	LoyaltyActivated bool `json:"loyalty_activated,omitempty"`
	// ClassLevel is a Class permanent's CR 716.2 level designation —
	// 1 for a Class nobody has levelled, up from there (ADR 0071).
	// Present only for a Class on the battlefield, absent for every
	// other card, so the client can render the badge on presence
	// rather than having to parse the type line.
	//
	// Public: a level is visible to everyone in paper, and it is what
	// says which of the card's printed lines are live. An
	// UNCATALOGUED Class still carries it — the levels are engine
	// state, not catalog state — exactly as an uncatalogued Saga
	// still shows its lore counters.
	ClassLevel int `json:"class_level,omitempty"`
	// StationMax is a permanent's highest CR 721.2 station number
	// (game.HighestStationNumber), present only for a permanent on the
	// battlefield that has one (#7819). With its charge counters it says
	// whether more stationing unlocks anything: Exploration Broodship at
	// 11 charge counters has nothing left above its 8+. Public: it is the
	// card's printed text.
	StationMax int `json:"station_max,omitempty"`
	// Doors is a Room's two CR 709.5c designations (ADR 0103): which
	// doors are unlocked. Present only for a face-up Room on the
	// battlefield, so `false` inside it is meaningful — a locked door —
	// and its absence means "not a Room on the battlefield". Public: a
	// Room's doors are visible to everyone in paper. The doors' names,
	// costs and art ride on `faces`; a fully locked Room has no name
	// (CR 709.5), so `name` is empty and the client labels it from
	// `faces`.
	Doors *RoomDoorsView `json:"doors,omitempty"`
	// Solved is a Case permanent's CR 719.3 solved designation
	// (ADR 0071). Public for the same reason, and absent — not
	// `false` — for every card that is not a solved Case.
	//
	// There is no wire field for "which printed abilities are active":
	// an inactive ACTIVATED ability is already absent from
	// activated_abilities, because the gate lives in the one accessor
	// that list is built from, and an inactive static or trigger has
	// no per-ability representation on the wire to grey out.
	Solved bool `json:"solved,omitempty"`
	// Harnessed is a permanent's CR 701.64 harnessed designation
	// (ADR 0071 amendment, #1321) — the marker that switches its
	// printed "∞ — [ability]" lines on. Public for the same reason
	// Solved is: a harnessed permanent is visible to everyone in
	// paper. Unlike ClassLevel / Solved it is not gated on a subtype
	// probe (there is no "is this an Infinity Stone" reader, and none
	// is needed): any permanent can print "Harness [this permanent]",
	// so the field is set straight off the card, the same way
	// Prepared is below.
	Harnessed bool `json:"harnessed,omitempty"`
	// Monstrous is a permanent's CR 701.37b monstrous designation
	// (ADR 0071 amendment, #1700) — set by the monstrosity keyword
	// action and kept until the permanent leaves the battlefield.
	// Public, like Harnessed, and set straight off the card for the
	// same reason: no card type owns monstrosity.
	Monstrous bool `json:"monstrous,omitempty"`
	// Renowned is a permanent's CR 702.112b renowned designation (ADR
	// 0071 amendment 2026-10-09, #2049) — set when one of its renown
	// triggers resolves and kept until the permanent leaves the
	// battlefield. Public, set straight off the card like Monstrous, and
	// cleared for a viewer who does not know the card, for Monstrous's
	// reason.
	Renowned bool `json:"renowned,omitempty"`
	// Saddled is a Mount's CR 702.171 saddled designation (ADR 0071
	// amendment 2026-10-08, #2695) — set until end of turn and gone when
	// the turn ends or the Mount leaves. Public, set straight off the
	// card like Monstrous: the table can see the Mount is saddled, which
	// is what the attack triggers read.
	Saddled bool `json:"saddled,omitempty"`
	// CrewedBy and SaddledBy are, on a Vehicle or a Mount on the
	// battlefield, the card IDs of the creatures that crewed or saddled
	// it this turn and are still on the battlefield as the same objects
	// (ADR 0186 §6, owner decision 3; CR 702.122c, CR 702.171c), in the
	// order they were tapped. Derived from the turn tally's crew records,
	// not read off the card, and not on disk. Tapping to pay is public,
	// so every viewer and spectator gets them; cleared with Saddled on a
	// face-down permanent. Absent the next turn, because the tally resets.
	CrewedBy  []string `json:"crewed_by,omitempty"`
	SaddledBy []string `json:"saddled_by,omitempty"`
	// Suspected is a permanent's CR 701.60 suspected designation
	// (ADR 0071 amendment 2026-10-08, #2698): it has menace and can't
	// block for as long as it is set. Public, and set straight off the
	// card. Unlike Monstrous it is NOT cleared on a face-down permanent:
	// the designation was given to the object in public and says nothing
	// about the hidden card, and the table needs it to know why the
	// creature cannot block.
	Suspected bool `json:"suspected,omitempty"`
	// PrintingOverride is the artist credit and expansion symbol an effect
	// gave the permanent until end of turn (S82 seam S11-04, Brushstroke
	// Paintermage, Greater Morphling), which every rule that asks about
	// its artist or set reads in place of the printed ones. The card image
	// still shows the printed credit and symbol, so the client draws these
	// beside it. Public: the change and its choice were made in public.
	// Absent when nothing changed them.
	PrintingOverride *PrintingOverrideView `json:"printing_override,omitempty"`
	// PairedWith is the instance ID of the creature a soulbond ability
	// paired this one with (CR 702.95b, #5675), on both creatures of the
	// pair. Public, read off the card, and kept on a face-down
	// permanent: the pair was made in front of the table and says
	// nothing about the hidden card. Absent for an unpaired permanent.
	PairedWith string `json:"paired_with,omitempty"`
	// RingBearer is a permanent's CR 701.54b Ring-bearer designation
	// (ADR 0114 §3, §9): whose Ring-bearer it is, is its controller.
	// Public, and set straight off the card. Unlike Monstrous it is NOT
	// cleared on a face-down permanent: the designation was chosen in
	// public and says nothing about the hidden card.
	RingBearer bool `json:"ring_bearer,omitempty"`
	// Prepared is a permanent's CR 722.3a prepared designation
	// (ADR 0090): while it is set, its controller may cast the copy of
	// its prepare spell that sits in exile — which the wire already
	// shows as an exile card with an `exile_play` stamp. Public, as a
	// level and a solved Case are, and absent rather than `false` for
	// every permanent that is not prepared.
	Prepared bool `json:"prepared,omitempty"`
	// ChosenColor and NamedTribe are the answers a player gave to this
	// permanent's "as this enters, choose a color" (CR 105.4) and "as
	// this enters, choose a creature type" (CR 614.12) instructions —
	// one uppercase colour letter (W/U/B/R/G) and one canonical
	// creature type ("Elf"). Absent when the permanent asks no such
	// question, and absent in the window between it entering and its
	// controller answering.
	//
	// PUBLIC (#781). A choice made as a card enters is announced at
	// the table and hidden from nobody, and CR 607.2d makes it the
	// only way to read the card's OTHER abilities: "creatures you
	// control of the chosen color" names a set nobody can compute
	// without the answer. Before this, an opponent could not tell
	// which creatures a Heraldic Banner was pumping and the
	// controller had to remember what they named.
	//
	// Projected once, here in viewOfCard, straight off the engine
	// fields — there is no per-card special case anywhere above this
	// line and there must not be one. Cleared by the non-knower
	// redaction with the other type-derived bits: a named tribe says
	// "Cavern of Souls" as loudly as loyalty says "planeswalker", and
	// CR 708.2 gives a face-down permanent no such choice to report.
	ChosenColor string `json:"chosen_color,omitempty"`
	NamedTribe  string `json:"named_tribe,omitempty"`
	// ChosenName is the same family's third answer (#1210): the CARD
	// NAME this permanent's "as this enters, choose a card name"
	// instruction was answered with — Pithing Needle, Phyrexian
	// Revoker, Sorcerous Spyglass. Absent when the permanent asks no
	// such question and in the window before it is answered.
	//
	// Public and cleared by the non-knower redaction for exactly the
	// reasons above, and with one more that makes it the loudest of
	// the three: a Needle that did not say what it named would leave
	// the table guessing why an ability is greyed out, and the greyed
	// row's `cant_activate` clause is printed text that says "the
	// chosen name" without saying which.
	ChosenName string `json:"chosen_name,omitempty"`
	// ChosenOption is the family's fifth answer (#1572): the NAMED
	// OPTION this permanent's "as this enters, choose <A> or <B>"
	// instruction was answered with — a Siege's anchor word, "Khans"
	// or "Temur". Absent when the permanent asks no such question and
	// in the window before it is answered.
	//
	// Public and cleared by the non-knower redaction for the reasons
	// above. It is the one of the five that decides which of the
	// permanent's OWN printed abilities exists (ADR 0071's gate), so
	// without it the table cannot tell which half of a Siege is live.
	ChosenOption string `json:"chosen_option,omitempty"`
	// ChosenNumber is the family's sixth answer (#1941): the number
	// chosen as this permanent entered — the life Phyrexian Processor's
	// controller paid, which is the size of every token it makes.
	// Absent at zero, and cleared by the non-knower redaction for the
	// reasons above.
	ChosenNumber int `json:"chosen_number,omitempty"`
	// ChosenPlayerID is the family's player answer (#8217): the seat
	// chosen as this permanent entered (game.Card.ChosenPlayer, CR
	// 614.12) — Sawhorn Nemesis's doubled player, True-Name Nemesis's
	// protection. Public: the choice is made aloud as the permanent
	// enters. Absent when none was chosen, and cleared by the non-knower
	// redaction for the reasons above. Not ActivatedAbilityView's
	// chosen_player, which flags a mana ability's chooser.
	ChosenPlayerID string `json:"chosen_player_id,omitempty"`
	// Notes are what this permanent's abilities have noted for it, in
	// order (game.Card.Notes, #6097): Long List of the Ents' creature
	// types, The Toymaker's Trap's numbers already chosen, the number
	// Duelists' Convocation International wrote down and the digits it
	// crossed out (#5948). Every one is public. Absent when none, and
	// cleared by the non-knower redaction with the chosen values above.
	Notes []string `json:"notes,omitempty"`
	// StoredDice are the dice results stored on this permanent, in order
	// (game.Card.StoredDice, S9-03): Centaur of Attention's five d6,
	// Socketed Sprocketer's installed result. Public (the dice sit on the
	// card). Absent when none, and cleared by the non-knower redaction
	// with the chosen values above.
	StoredDice []int `json:"stored_dice,omitempty"`
	// CommanderColor is the colour this commander's owner chose for it
	// before the game began (CR 903.4b, #5948): one uppercase letter, on
	// The Prismatic Piper, Faceless One and Clara Oswald when they are
	// the commander. PUBLIC: the rule has the choice revealed as the
	// commander goes to the command zone, and it is the card's colour
	// and part of its colour identity in every zone. Absent otherwise,
	// and cleared by the non-knower redaction with the other chosen
	// values (a face-down commander has no such ability, CR 708.2).
	CommanderColor string `json:"commander_color,omitempty"`
	// Intensity is the card's intensity (S82 GAP7 seam S7-14, #6479; an
	// MTG Arena mechanic, game/intensity.go): present on a card that has
	// one ("Starting intensity N", raised by every intensify), absent on
	// every other card. 0 is a real value, hence the pointer. An
	// attribute of the CARD, kept in every zone; cleared by the
	// non-knower redaction like the rest of this family.
	Intensity *int `json:"intensity,omitempty"`
	// ManaCost is the printed casting cost as Scryfall returns it —
	// "{1}{R}", "{W/U}", "{X}{B}{B}", etc. Empty for lands and for
	// placeholder / demo-seed cards. Rendered by the client as a
	// read-only chip on hand-zone cards; S15 sub-PR 3 will parse
	// this into a ParsedCost at cast time for the strict-mode
	// validator. Added in S15 sub-PR 1.
	ManaCost string `json:"mana_cost,omitempty"`

	// ManaAbilities lists the card's activated mana abilities, one
	// entry per tap-or-cost-for-mana slot on the battlefield. The
	// client's right-click menu (ManaAbilityMenu.svelte) reads this
	// to build the activation buttons. Ability indices 0..N-1 match
	// the array ordering and are what activate_mana_ability's
	// payload carries. Empty / absent for non-producers. Added in
	// S15 sub-PR 2.
	ManaAbilities []ManaAbilityView `json:"mana_abilities,omitempty"`

	// GrantsMana is, on a card in its owner's own hand, each mana row its
	// statics would grant once it resolved, and whom it would reach
	// (#9899's cast half, hand_granted_mana.go): Ring of Unity's
	// "{T}: Add {C}{C}" on itself and on each artifact its owner
	// controls. Only a row whose whole cost is {T} and whose output is
	// fixed. Absent everywhere else.
	GrantsMana []GrantedManaView `json:"grants_mana,omitempty"`

	// GrantedAbilities are the abilities OTHER effects gave this
	// permanent (ADR 0093 Decision 8): a layer-6 grant (Cryptolith
	// Rite's "{T}: Add one mana of any color." on every creature you
	// control) and a copy's CR 707.9a grant (Phantasmal Image's
	// sacrifice trigger), each with the text the granting card prints.
	// It is the ONE place a granted TRIGGER reaches the wire — a
	// trigger has no ability row — and the granted mana and activated
	// rows are also marked individually by their `granted_by`.
	//
	// Public on every viewer's copy of a card that viewer can see; like
	// the ability rows it describes, it is cleared for a viewer who
	// cannot (a face-down permanent's non-controllers). Absent — which
	// is nearly always — means nothing granted this permanent anything.
	GrantedAbilities []GrantedAbilityView `json:"granted_abilities,omitempty"`

	// UnautomatedLenders names each object this permanent "has all
	// activated abilities of" that the catalog has no entry for (ADR 0155
	// owner decision 2): it lends nothing, and the menu shows a disabled
	// "<lender>: not automated" line so the player knows to resolve its
	// ability by hand. Absent, which is nearly always, means none. Cleared
	// with the ability rows for a viewer who cannot see the card, and for a
	// lender in a hidden zone.
	UnautomatedLenders []GrantedByView `json:"unautomated_lenders,omitempty"`
	// TextBoxFrom names the object whose text box this permanent has
	// when it is not its own (CR 612.5, ADR 0160): Exchange of Words,
	// Deadpool, Trading Card. Its abilities, keywords and ability rows
	// already are that text's; this is the line that says why. Absent —
	// which is nearly always — means the permanent has its own text.
	// Cleared with the ability rows for a viewer who cannot see them.
	TextBoxFrom string `json:"text_box_from,omitempty"`
	// TextChanges are the words of this object's text that a
	// text-changing effect replaced (CR 612.2, ADR 0160's 2026-10-15
	// amendment): "black → blue", "Swamp → Island", one line per changed
	// word, colours first. Sleight of Mind, Magical Hack, Glamerdye. Its
	// type line and keywords already read the new words; its other rules
	// are closures the printed oracle text describes with the OLD words,
	// so this is the line that says which words now read differently.
	// Absent — nearly always — means none. Cleared with the ability rows
	// for a viewer who cannot see them.
	TextChanges []string `json:"text_changes,omitempty"`

	// AbilityRows are the card's non-keyword triggered, static and
	// activated abilities right now, triggered first, each with a short
	// label (#2219, game.AbilityRowsOf). The art tile draws one chip per
	// kind with a count and lists the labels on hover or focus; the
	// client never reads oracle text for them.
	//
	// Current, not printed: a "loses all abilities" effect empties it,
	// a granted ability is in it (beside granted_abilities' text), a
	// designation gate decides a gated row, and a face-down permanent
	// has none (CR 708.2). Keyword abilities (the keyword chips) and
	// mana abilities (ADR 0105's drop pip) are left out.
	//
	// On the battlefield, the hand, the command zone, the stack and,
	// since #6699, a face-up graveyard card, and (#7411) on a library
	// look's options and (#7331) a surveil's in pending_choices. Public on
	// a card the viewer can see, like the ability rows, and cleared
	// with them for a viewer who cannot. Absent for an uncatalogued
	// card, which keeps its `unimplemented` mark instead.
	AbilityRows []AbilityRowView `json:"ability_rows,omitempty"`

	// Purpose is what the card does, as the catalog declares it (ADR
	// 0126 §6, purpose_view.go): the spell's resolution — Night's
	// Whisper draws two, Wrath of God is a creature sweep — or a
	// permanent's enters effect. Declared by hand on the card file,
	// never derived, and absent when the card declares none. A modal
	// spell declares it per bullet (`modes.options[].purpose`) and an
	// overload on its offer (`alternative_costs[].purpose`) instead.
	//
	// On the hand, the battlefield, the command zone, the stack, exile
	// and, since #6699, every face-up graveyard card, and on the options
	// of a library search (#6634) or look (#7411). Public on a card the
	// viewer can see, and cleared with `ability_rows` for a viewer who
	// cannot, so an opponent's hand card and a face-down object never
	// carry one. The one thing a face-down permanent's controller is
	// sent is `turned_face_up`, what turning it up does (#3762).
	Purpose *PurposeView `json:"purpose,omitempty"`

	// Abilities is the card's effective keyword list — strings like
	// "flying", "first strike", "trample". Layered effects (Lord of
	// Atlantis grants flying to other Merfolk) populate this in
	// S16 sub-PR 4 onward. S18 reads this list to render keyword
	// badges and gate combat behaviour. Empty in S16 sub-PR 1
	// (engine ships, no card declares a static ability yet).
	// Added in S16 sub-PR 1.
	Abilities []string `json:"abilities,omitempty"`

	// TemporaryKeywords are the entries of Abilities a resolved effect
	// gave this permanent until the end of the current turn (#7243):
	// Localized Destruction's indestructible. A keyword the permanent
	// prints is never here. Battlefield only, public like Abilities and
	// cleared with it. Bot data: a creature is priced for what it will
	// still be next turn.
	TemporaryKeywords []string `json:"temporary_keywords,omitempty"`
	// TemporaryPower and TemporaryToughness are how much of Power and
	// Toughness a resolved "gets +P/+T until end of turn" effect gives this
	// permanent until the end of the current turn (#9463,
	// game.TemporaryPTForEffect): Finality's -4/-4 is -4 and -4. Already
	// counted in Power and Toughness. Battlefield only, public like them,
	// and cleared with TemporaryKeywords. Bot data, for the same reason.
	TemporaryPower     int `json:"temporary_power,omitempty"`
	TemporaryToughness int `json:"temporary_toughness,omitempty"`
	// CreatureThisTurnOnly says this permanent, whose printed card is
	// not a creature, is one only until the current turn ends (#7833,
	// game.CreatureOnlyThisTurnForEffect): Bello, Bard of the Brambles'
	// "during your turn" 4/4s, a manland or a Gideon animated until end
	// of turn. An Equipment on it falls off and an Aura that enchants a
	// creature goes to the graveyard then (CR 301.5c, 704.5m-n).
	// Battlefield only, public like Abilities and cleared with it. Bot
	// data: an attachment's host is priced for what it will still be
	// next turn.
	CreatureThisTurnOnly bool `json:"creature_this_turn_only,omitempty"`
	// CastsFromGraveyard says a card a library search offers can be cast
	// from the graveyard by its own text (flashback, escape, "you may cast
	// this card from your graveyard"), so a search into the graveyard can
	// tell Dread Return from Zombify (#7147). Set on search_library options
	// only, which only the searcher is sent.
	CastsFromGraveyard bool `json:"casts_from_graveyard,omitempty"`
	// GraveyardUses counts what a card a library search offers does
	// while in a graveyard beside a cast (#7566, game.CardGraveyardUses):
	// an activated or triggered ability that functions there (unearth,
	// embalm, Bloodghast's return) and dredge. Set on search_library
	// options only, as CastsFromGraveyard is.
	GraveyardUses int `json:"graveyard_uses,omitempty"`
	// LeavesGraveyard: the card's own text takes it out of a graveyard as
	// soon as it is put there (Worldspine Wurm shuffles itself into its
	// owner's library, Kozilek the whole graveyard), so it is no
	// reanimation target and no graveyard use (#7643's audit,
	// game.CardLeavesGraveyard). Set where GraveyardUses is, and on the
	// options of a look into the chooser's library.
	LeavesGraveyard bool `json:"leaves_graveyard,omitempty"`

	// TokenText is a TOKEN's printed ability text, verbatim (ADR
	// 0083) — "When this token dies, you gain 1 life." Empty for
	// every printed card and for a vanilla token.
	//
	// It exists because a token has no printing behind it: there is
	// no scryfall_id for the client to resolve oracle text from (ADR
	// 0078's art is still Proposed), and a Dragon Egg whose
	// dies-trigger the player cannot read is a surprise rather than a
	// play. The emblem's `text` is the same field for the same
	// reason.
	//
	// Newlines separate printed lines, as on the card. It is public —
	// a token's text is public information — and survives the
	// face-down redaction path only insofar as a token is never face
	// down.
	TokenText string `json:"token_text,omitempty"`

	// Restrictions is the S24 restriction set as stable snake_case
	// tokens — "cant_attack", "cant_block", "cant_be_blocked",
	// "cant_activate", "cant_activate_mana", and (#2733)
	// "cant_become_suspected", and (#5673) "cant_crew" (it is left
	// out of every crew cost's crew_options). Empty for the permanent
	// nothing is restricting, which is almost all of them.
	//
	// It is deliberately NOT folded into Abilities. A restriction is
	// not a keyword the permanent has, it is an effect something else
	// has (game/restrictions.go argues that at length), and the
	// client renders the two differently: a keyword gets a badge, a
	// restriction gets a control disabled with a reason.
	//
	// The client reads this INSTEAD of deriving the rule. The server
	// decides who can attack; the wire says so; attackAll and the
	// ability menu render it. A second derivation in TypeScript is
	// the thing #429 spent a PR deleting.
	Restrictions []string `json:"restrictions,omitempty"`

	// CantHaveCounters is true for a permanent that can't have counters
	// put on it (Blossombind's enchanted creature, #4692, CR 101.2). The
	// engine refuses every placement, counter cost and proliferate choice
	// on it; the client shows the chip. Public; battlefield only.
	CantHaveCounters bool `json:"cant_have_counters,omitempty"`

	// ShutsOpponentsInstants is true for a card whose static says "Each
	// opponent can cast spells only any time they could cast a sorcery"
	// (Teferi, Time Raveler; CR 307.1), stamped in every zone: on the
	// battlefield it is why an opponent's instant is off the menu, and on
	// the stack it says what resolving the spell will shut (#10268). A
	// catalog read (game.ShutsOpponentsInstantsOf), public like the
	// card's text.
	ShutsOpponentsInstants bool `json:"shuts_opponents_instants,omitempty"`

	// AttackTargetRestrictions are this creature's CR 508.1c
	// restrictions on WHOM it may attack (ADR 0106 §2, #1794), with
	// the player each names already resolved: Xantcha's "can't attack
	// its owner or planeswalkers its owner controls" arrives as its
	// owner's seat id and planeswalkers: true. The client draws the
	// card's "Can't attack <name>" chip from this (owner decision 3)
	// and never reads the rule itself; which targets an attacker may
	// pick is the legal_actions digest's answer, not this field's.
	//
	// One row per restriction. A row naming the creature's own
	// controller is not sent: no creature can attack its controller
	// anyway (CR 506.2), so it would say nothing.
	AttackTargetRestrictions []AttackTargetRestrictionView `json:"attack_target_restrictions,omitempty"`

	// Layout is Scryfall's printing layout ("modal_dfc",
	// "transform", "adventure", …), omitted for the ordinary
	// single-faced card. The client reads it to decide whether
	// playing this card needs a face prompt at all. Added by
	// ADR 0034.
	//
	// "prototype" is a prototype card (CR 718, #5656): Faces[1] is the
	// same card with the inset's mana cost, power and toughness, a cast
	// of face 1 is the prototyped spell, and ActiveFace is 1 on that
	// spell and on the permanent it becomes.
	Layout string `json:"layout,omitempty"`

	// Faces is every printed face of a multi-face card, front
	// first, and it is PURELY ADDITIVE: Name, TypeLine, ManaCost,
	// Power and Toughness above continue to mean "the ACTIVE
	// face's", which is what keeps the client change small. All
	// twenty-odd client-side type checks — cardTypes.ts,
	// Card.svelte's regexes, timing.ts's cast gate, the mana-source
	// estimator — keep working with zero edits, because they now
	// receive one clean type line instead of a concatenation.
	//
	// What this feeds is the face picker and the hover overlay's
	// back-face panel. Absent for single-faced cards.
	Faces []CardFaceView `json:"faces,omitempty"`

	// Fused is the announce surface of a FUSED cast of this split card
	// — both halves at once, from hand (CR 702.102a, ADR 0103): the
	// combined name and cost, and the two halves' target clauses in
	// order. Present only for a split card with fuse in its owner's
	// hand; the client's face picker offers it as a third choice and
	// sends `fuse: true`. Same per-viewer split as Faces.
	Fused *CardFaceView `json:"fused,omitempty"`

	// ActiveFace indexes Faces. Omitted when zero, which is the
	// front face and every single-faced card.
	ActiveFace int `json:"active_face,omitempty"`

	// MeldedFrom is a MELDED permanent's two cards (CR 712.4a, ADR
	// 0145), carrier first: their names, costs, type lines and art.
	// Everything above already describes the combined back face, which
	// is the permanent; this is what the hover panel shows beside it,
	// and what the two cards will be when it leaves. Absent on every
	// other card.
	MeldedFrom []CardFaceView `json:"melded_from,omitempty"`

	// MergedFrom is a MUTATED permanent's components (CR 702.140c, 730.2;
	// ADR 0223), topmost first: their names, costs, type lines, P/T and
	// art. The fields above already describe the permanent (the topmost
	// component's characteristics plus every component's abilities);
	// this is what the hover panel lists, and what the cards will be
	// when it leaves. Absent on every other card.
	MergedFrom []CardFaceView `json:"merged_from,omitempty"`

	// Underneath is the pile of cards underneath this object (S82 seam
	// S10-12, ADR 0235), bottom first: Mountain Mover's Mountains, the
	// artifact Weaponized Scrap covers. They are in no zone; the hover
	// panel lists them, and they go wherever this card goes. Public, as
	// they were put there. Absent on every other card and on a face-down
	// object.
	Underneath []CardFaceView `json:"underneath,omitempty"`

	// Combined marks a COMBINED creature (S8-18): several cards combined
	// into one (Monster Mash-Up, The Meld Hound), a copy of several
	// creatures at once (It Came from Planet Glurg), or a host an augment
	// card was combined with (S7-09). Its merged_from, when present, are
	// the cards it is made of, each as itself. Absent on every other card.
	Combined bool `json:"combined,omitempty"`

	// MeldsInto is a meld card's combined back face (CR 712.4): the
	// permanent this card and its partner become when they meld, for
	// the hover panel's preview. Absent on every other card and on a
	// melded permanent (whose own face it is).
	MeldsInto *CardFaceView `json:"melds_into,omitempty"`
}

// NoUntapView is the public projection of a permanent's untap-step
// restrictions. A controller-keyed marker is represented by the current
// controller's player ID in Next; duplicate and eliminated players are
// omitted by stampNoUntap.
//
// Static means the permanent does not untap during its controller's
// untap step RIGHT NOW: an UntapStepRestriction applies to it, or
// (#1313) a live "for as long as" hold does. Next lists one-shot
// next-untap-step markers only; a hold is not a "next step" statement.
// LandTypeEffectView is one entry of CardView.LandTypeEffects: "Island
// until end of turn — Tidal Warrior".
type LandTypeEffectView struct {
	// Types are the land types the effect gives ("Island").
	Types []string `json:"types"`
	// InAddition is "in addition to its other types" (CR 205.1b): the
	// land keeps its own. False is CR 305.7's replacement: its old land
	// types and its rules-text abilities are gone.
	InAddition bool `json:"in_addition,omitempty"`
	// LosesAll is "loses all land types" (ADR 0109 §2): Ultima's
	// blight. Types is empty.
	LosesAll bool `json:"loses_all,omitempty"`
	// LosesAbilities is the same effect's "and abilities"; set only
	// with LosesAll.
	LosesAbilities bool `json:"loses_abilities,omitempty"`
	// Gains are the texts of the abilities the same effect gives it
	// ("{T}: Add {C}."); set only with LosesAll.
	Gains []string `json:"gains,omitempty"`
	// Until is the duration in the card's words ("until end of turn",
	// "until Bob's next turn"); absent for an effect with none.
	Until string `json:"until,omitempty"`
	// Source names the card whose effect it is.
	Source string `json:"source,omitempty"`
}

type NoUntapView struct {
	Static bool `json:"static,omitempty"`
	// Never is "can't become untapped" (#4574, CR 614.17): no untap of
	// any kind will work on it, not only the untap step, so the client
	// offers none. Always set together with Static.
	Never bool     `json:"never,omitempty"`
	Next  []string `json:"next,omitempty"`
}

// CastSurfaceView is the announce-time cast surface of ONE CASTABLE
// OBJECT: everything the cast chain asks about before cast_spell goes
// out, for one specific half of one specific card out of one specific
// zone.
//
// It exists because a card can be TWO castable objects (ADR 0034). A
// modal DFC's faces are independently playable (CR 712.11b) and an
// adventure card's are too (CR 715.3), and the two halves have
// different catalog entries, different costs and different target
// clauses — Bonecrusher Giant targets nothing and Stomp deals 2 damage
// to any target. Until #992 the wire carried exactly one of these
// blocks, for the face that happened to be UP, and the client's
// `cardAsFace` had to CLEAR it when the player picked the other half
// because the front's answers are actively wrong attached to the back.
// Clearing it is why a targeted Adventure half reached cast_spell with
// no target picker ever opening.
//
// One type, embedded in both CardView (the face that is up) and
// CardFaceView (every castable face, including that one), so the wire
// key is `legal_targets` in both places and the client reads one
// shape. One writer too: castStamps embeds it, which is what keeps
// "the answer for a face" and "the answer for the card" from being two
// computations that can drift.
//
// The PER-VIEWER / PUBLIC split is ADR 0066's (#1055, #1167) and it
// applies per face exactly as it does per card: `castable_here`,
// `legal_targets` and `clauses` answer "what may YOU announce" and
// ride castStamps into one seat's frame, and everything else is a fact
// about the card in this zone that every viewer may read.
type CastSurfaceView struct {
	// TargetMode tells the client what kind of target to prompt
	// for at cast time. See effects.Spec.TargetMode for the enum.
	// Empty when the card takes no announce-time targets (either
	// not a catalog card, or a catalog card with no targeting
	// prompt — e.g. Pyroclasm, Wrath of God). Added in S14 sub-PR 4.
	TargetMode string `json:"target_mode,omitempty"`
	// LegalTargets is the S20 structured-targeting answer for a card
	// its controller could cast right now: the players and card IDs
	// the card's TargetSpec accepts against the current board. Only
	// present on cards in the viewer's own hand / command zone (an
	// opponent's hand card never carries it). Absent for cards
	// without a TargetSpec — those keep the S13.1 free-form picker
	// keyed off target_mode alone. An empty-but-present entry means
	// "no legal target right now", which the client treats as
	// uncastable. Added in S20 sub-PR 1.
	// CastCreatureTypes marks a spell that names a creature type as it is
	// cast (#6245, CR 601.2c: Selective Snare's "of the creature type of
	// your choice"): one option per type a creature on the battlefield
	// has and that its target clause can find, with that clause's legal
	// cards under it. The client asks for the type before the targets,
	// narrows the picker to that type's cards and sends the type as
	// `chosen_creature_type`. Absent on every other spell.
	CastCreatureTypes []BeholdTypeOption `json:"cast_creature_types,omitempty"`
	// ReductionColors marks a spell a chosen-colour cost reduction applies
	// to (S9-12, Lona, Tracker of the Known's "cost {W}, {U}, {B}, {R},
	// or {G} less"): the colours of its mana cost the caster may take the
	// mana off, in W, U, B, R, G order. The client asks which and sends it
	// as cast_spell's `reduction_color`. Absent when no such reduction
	// applies, or when the cost has fewer than two colours (the server
	// then takes the one colour, which leaves the least to pay). The
	// holder's own answer, so the public copy drops it.
	ReductionColors []string          `json:"reduction_colors,omitempty"`
	LegalTargets    *LegalTargetsView `json:"legal_targets,omitempty"`
	// Clauses is every clause of a MULTI-clause target statement, in
	// printed order, each with its own legal set, count and printed
	// wording — Bite Down's "target creature you control" then
	// "target creature or planeswalker you don't control". Absent for
	// the single-clause card that is nearly every card, where
	// legal_targets alone says everything. The client walks the
	// clauses one prompt at a time. Added by #764 (ADR 0065 §7).
	Clauses []LegalTargetsView `json:"clauses,omitempty"`
	// Modes is the S20 sub-PR 4 modal-spell clause for a card in the
	// viewer's own hand / command zone: the prompt, how many options
	// to pick, and each option's label plus — for targeted options —
	// its target mode and legal set right now. Absent for non-modal
	// cards and stripped from opponents' hands. The client shows a
	// mode picker between the X prompt and targeting.
	//
	// The field is PUBLIC on a public pile — "choose two of three" is
	// printed on the card, and a bystander reads it off a graveyard in
	// paper — but the legal sets INSIDE it are not (#1172). See
	// ModeOptionView.LegalTargets and castStamps.publicIn.
	Modes *ModeSpecView `json:"modes,omitempty"`
	// AdditionalCost is the S21 sub-PR 5 "As an additional cost to
	// cast this spell, …" clause for a card in the viewer's own
	// hand / command zone. Absent for the overwhelming majority of
	// cards, which have none. The client must collect the payment
	// before firing cast_spell — the server rejects a cast that
	// arrives without it.
	AdditionalCost *AdditionalCostView `json:"additional_cost,omitempty"`
	// AlternativeCosts are the S22 "you may cast this spell for its
	// overload / evoke / cleave cost" offers for a card in the
	// viewer's own hand / command zone. Absent for the overwhelming
	// majority of cards. Optional, unlike AdditionalCost: the client
	// offers them alongside "pay the printed cost", and a cast that
	// names none is the ordinary case.
	AlternativeCosts []AlternativeCostView `json:"alternative_costs,omitempty"`
	// AlternativeCostRequired says the PRINTED mana cost is NOT one
	// of the prices this cast may claim out of the zone the card is
	// in right now, so the caster must name one of
	// `alternative_costs` — a Faithless Looting in the graveyard is
	// castable at its flashback cost and at nothing else (CR 702.34a,
	// rule 3 of validateCastPathLocked), and a card a permission
	// PRICES is the same shape (rule 4).
	//
	// Absent — every hand cast, every command-zone cast, and a
	// Gravecrawler whose graveyard permission carries no price —
	// means the printed cost is on the menu as usual.
	//
	// Shipped as a flag rather than as a nil-keyed entry in
	// `alternative_costs` (#1012) because the entry would break every
	// client that walks that list, and because the two questions are
	// genuinely different: the list is what you may pay INSTEAD, this
	// is whether the cost in the corner is still on the table. The
	// engine answers both out of one list — game.CastOffersForLocked,
	// where a nil entry IS the printed cost — so the picker and the
	// bot's move list cannot disagree.
	//
	// Stamped and stripped with `alternative_costs`, which it is only
	// meaningful beside.
	AlternativeCostRequired bool `json:"alternative_cost_required,omitempty"`
	// FlashbackCost is the printed flashback cost (CR 702.34a) of a
	// card in HAND, in the brace notation ManaCost uses, read off the
	// catalog's "flashback" alternative cost (#6639). In hand the cost
	// is no offer (it is claimable only from a graveyard), so
	// AlternativeCosts leaves it out; this says the card can be cast
	// again once it is there, which is what a cast from hand keeps.
	// Printed on the card, so a viewer shown the card reads it too.
	// Empty for every card without flashback, a flashback whose cost
	// is not mana alone (or mana and life, FlashbackLife, #7242), and a
	// card anywhere but a hand.
	FlashbackCost string `json:"flashback_cost,omitempty"`
	// FlashbackLife is the life the same flashback cost pays on top of
	// FlashbackCost's mana (#7242): Deep Analysis's "Flashback—{1}{U},
	// Pay 3 life" carries FlashbackCost "{1}{U}" and FlashbackLife 3.
	// Zero for a flashback that is mana alone, and set only beside
	// FlashbackCost.
	FlashbackLife int `json:"flashback_life,omitempty"`
	// CantBeCountered is true when a cast of this card by the seat reading
	// it could not be countered as the board stands (#9047): its own
	// printed "this spell can't be countered", a permanent's static, or a
	// grant on the seat, "the next spell you cast" included. A condition
	// read off the spell on the stack (Banefire's X) and the mana that pays
	// for it (Cavern of Souls) are not known before the cast and are left
	// out. One seat's answer, so no other viewer reads it. On the stack the
	// item says so itself (StackItemView.CantBeCountered).
	CantBeCountered bool `json:"cant_be_countered,omitempty"`
	// JumpStartCost and RetraceCost are FlashbackCost's siblings for a
	// card in HAND with jump-start (CR 702.133a) or retrace (CR 702.81a),
	// #6639: the mana part of the graveyard cast, which is the card's own
	// mana cost. Both casts also discard a card (jump-start any card,
	// retrace a land card) as a cost, so the card is a cast again once it
	// is in the graveyard, at the price of another card. Empty for every
	// other card, a cost that asks for more than the mana and the discard,
	// and a card anywhere but a hand.
	JumpStartCost string `json:"jump_start_cost,omitempty"`
	RetraceCost   string `json:"retrace_cost,omitempty"`
	// PrintedCostTimingClosed says the printed mana cost IS one of the
	// prices this cast may claim out of this zone (AlternativeCostRequired
	// is false) but the engine will refuse it RIGHT NOW for timing (CR
	// 307.1) — #1686. Deliberately NOT folded into AlternativeCostRequired
	// or into CastOffersForLocked's list: that list and the price it
	// prices are a ZONE-and-payability answer the exile strip's
	// informational `cast_prices` badge reads while a sorcery is between
	// windows (#1389), and must not go empty just because now is not the
	// moment. A live miracle grant is exactly the case that needed a
	// second, timing-aware signal: it opens ITS OWN claim at instant
	// speed and says nothing about the printed one, which stays whatever
	// timing the card prints — drawn on another player's turn, the
	// printed sorcery cast is still on the menu (this stays false only
	// when AlternativeCostRequired is already true) but not choosable
	// until the caster's own main phase.
	//
	// The same NEGATIVE shape ActivatedAbilityView.TimingClosed uses
	// one struct over: omitempty keeps it off every card the engine has
	// no objection to casting at its printed price right now, which is
	// every ordinary hand cast. The cost picker drops the "its mana
	// cost" row when this is set, exactly as it already does when
	// AlternativeCostRequired is — a player has no way to tell "the
	// server refuses this for the zone" from "the server refuses this
	// for the moment", and needs to be shown neither.
	//
	// Public, like AlternativeCostRequired: it is derived from
	// game.CastTimingOpenLocked, which reads whose turn it is, what is
	// on the stack and the battlefield's own grants — all public facts,
	// the same reasoning ActivatedAbilityView.TimingClosed's doc gives.
	PrintedCostTimingClosed bool `json:"printed_cost_timing_closed,omitempty"`
	// OpensFlashRequired says the printed mana cost is one of the prices
	// this cast may claim and the engine accepts it RIGHT NOW only with an
	// optional cost marked `opens_flash` announced (CR 601.3c, #5363):
	// Asinine Antics's "pay {2} more" outside a main phase. The picker
	// pre-selects that cost and says why; a cast that leaves it out is
	// refused for timing. Omitted for every other card and moment.
	// Public, for PrintedCostTimingClosed's reason.
	OpensFlashRequired bool `json:"opens_flash_required,omitempty"`
	// TapCost is the S22 convoke / waterbend clause for a card in the
	// viewer's own hand / command zone: which of your untapped
	// permanents may be tapped to help pay, and how many. Absent for
	// the overwhelming majority of cards. Optional like the
	// alternative costs — tapping nothing is always a legal cast.
	TapCost *TapCostView `json:"tap_cost,omitempty"`
	// Delve is CR 702.66's "you may exile cards from your graveyard to
	// pay generic mana" for a card the viewer could cast (ADR 0100 §4).
	// Absent for every card without delve. Optional like the taps —
	// exiling nothing is always a legal cast.
	Delve *DelveView `json:"delve,omitempty"`
	// LoyaltyPay is a cast permission's "by spending loyalty from
	// planeswalkers you control as though it were mana of any color"
	// (Ashiok, Genderfear; S82 GAP12, #6479) for a card the viewer could
	// cast through it: the planeswalkers they control and the loyalty on
	// each. Absent for every other card. Optional — spending no loyalty is
	// always a legal cast; the picks ride cast_spell as `loyalty_payments`.
	LoyaltyPay *LoyaltyPayView `json:"loyalty_pay,omitempty"`
	// LandingAbilities is the removal a planeswalker card could use the
	// turn it lands (#6715, landing_abilities_view.go). For the seat that
	// may cast it alone, like legal_targets. Bot data.
	LandingAbilities []LandingAbilityView `json:"landing_abilities,omitempty"`
	// PhyrexianSymbols is how many symbols in the cost this card is
	// being offered at carry CR 107.4's "or 2 life" option — {U/P}
	// on Gitaxian Probe, {B/P}{B/P} on Dismember, {G/W/P} on a
	// compleated planeswalker. It is the CEILING on the
	// `phyrexian_life` the client may send with the cast, and the
	// only reason the client knows to offer the stepper at all
	// (#916).
	//
	// Shipped as a COUNT rather than left to the client, for the
	// reason `demands_x` is: a client that re-derived it would be a
	// second parser of the mana-cost syntax, and the two would drift
	// the day a new symbol family is printed — which is exactly what
	// #787 was. It counts the effective cast cost, so a commander
	// tax or a cost modifier cannot change it and does not.
	// `alternative_costs[i].phyrexian_symbols` answers the same
	// question for an offer that replaces the printed cost.
	//
	// Stamped with the other cast clauses on cards in the viewer's
	// own hand, command zone and castable graveyard, and stripped
	// with them. Absent — which is nearly every card — means there
	// is no life half to offer.
	PhyrexianSymbols int `json:"phyrexian_symbols,omitempty"`
	// PhyrexianGranted is how many of `phyrexian_symbols` are payable
	// with life only because the viewer controls a life-for-mana
	// grant — K'rrik's "for each {B} in a cost, you may pay 2 life"
	// (ADR 0131) — rather than because the cost prints a Phyrexian
	// symbol. Zero, and omitted, for every viewer without such a
	// permanent. The client uses it to ask about life only when mana
	// falls short and to label the always-available entry.
	PhyrexianGranted int `json:"phyrexian_granted,omitempty"`
	// TargetCostNotes are the printed clauses of this card's own cost
	// modifiers whose price depends on its targets — Fireball's "This
	// spell costs {1} more to cast for each target beyond the first",
	// strive — for a card in the viewer's own hand / command zone /
	// castable graveyard. The X picker opens before targeting and its
	// readout is priced at one target, so it shows these clauses
	// under the readout instead of a surcharge it cannot know yet
	// (ADR 0048 addendum, open question 2). Absent for nearly every
	// card. Added for #746.
	TargetCostNotes []string `json:"target_cost_notes,omitempty"`
	// PermissionTypes are the card types a cast or play of this face
	// may spend under the per-type permission that opens it (#2167):
	// Muldrotha, the Gravetide's "a permanent spell of each permanent
	// type", Aminatou's Augury's "for each nonland card type". The
	// viewer's own answer, ranked so the type the permission's other
	// cards need least comes first (the picker's default). Two or more
	// entries mean the client asks which one and sends it as
	// cast_spell's `permission_type`; one needs no question. Absent for
	// every cast that spends no such budget, which is nearly all of
	// them.
	PermissionTypes []string `json:"permission_types,omitempty"`
	// CastableHere is the S29 "this card can be cast from the zone
	// you are looking at it in" bit, for the zones where that is not
	// already implied by the surface: the graveyard, a library top
	// and (since #1389) exile. Hand and command-zone cards never carry
	// it — every card in a hand is a cast candidate, and the command
	// zone has its own button.
	//
	// It is the flag the zone browser keys its cast button off, and
	// in exile the one the castable-from-exile strip lights a card
	// by (#1389): "you may cast it NOW", timing included, where
	// `exile_play` only says who holds the grant. The cost
	// to pay rides `alternative_costs`, already filtered to the
	// offers claimable from this zone — so a Faithless Looting in
	// the graveyard carries flashback and nothing else, while the
	// same card in hand carries neither.
	//
	// DERIVED, since #1015, from exactly two things and in exactly
	// one place (castStampsFor): the prices this cast may claim out
	// of this zone (game.CastOffersForLocked) and the ADR 0073 §7
	// cast gate. An empty price list is a real "no" — a card whose
	// only path out of the graveyard is an escape cost the caster
	// cannot pay is not a cast surface, and marking one rendered a
	// button the announce path refused with ErrCastCostRequired.
	//
	// PER VIEWER, and it means "YOU may cast this from here" (#1055).
	// Not "the pile's owner may": it is stamped only on the frame of
	// a seat that may actually make the cast — the pile's owner for a
	// printed flashback or escape, the holder of a CastPermission over
	// the card for a granted one, both of them on their own frames
	// when both are true — and is absent for everybody else,
	// spectators included.
	//
	// It was public until #1055, and that is the surface the S48 #891
	// pass is about: the field's NAME is a statement about the viewer
	// and its VALUE was a statement about somebody else, so both
	// client readers had to pair it with `exile_play` to work out
	// which of the two they were holding. They read the bit alone now.
	//
	// What stays public is the half that is a fact about the CARD IN
	// THIS ZONE rather than about a player — `alternative_costs` and
	// `alternative_cost_required`, `modes`, `additional_cost`,
	// `optional_costs`, `tap_cost`, `target_cost_notes`,
	// `phyrexian_symbols` and `cant_cast` — because a card in a
	// graveyard is a card every player may pick up and read
	// (castStamps.applyPublicTo).
	//
	// Two of those carry per-viewer lists one level down and those go
	// with this bit rather than with their parents (#1172):
	// `modes[i].legal_targets`, `modes[i].clauses` and
	// `alternative_costs[i].legal_targets` / `.pay_options`.
	CastableHere bool `json:"castable_here,omitempty"`
	// ClosesOnPass is true on a HAND card the viewer holds a free-cast
	// grant over that their next pass of priority ends
	// (CastPermission.LapseOnPass == LapseStaysInHand, #3270: Buster
	// Sword, Rishkar's Expertise). The hand-zone twin of
	// `exile_play.closes_on_pass`: a hand grant is not an `exile_play`
	// block, so the client could not see it, and auto-pass could pass the
	// window closed (#3625). PER VIEWER, like `castable_here`: it names
	// a window only the holder has, so it is never public.
	ClosesOnPass bool `json:"closes_on_pass,omitempty"`
	// OptionalCosts are the "you may pay an additional cost" offers
	// this card makes (CR 601.2b, ADR 0073) — kicker, multikicker,
	// buyback. Absent for nearly every card. Stamped alongside
	// `alternative_costs`, because the client asks both questions in
	// one modal.
	OptionalCosts []OptionalCostView `json:"optional_costs,omitempty"`
	// SpliceOffers are the cards in the caster's hand that may be
	// spliced onto this spell as it is cast (CR 702.47a, ADR 0202), each
	// with its splice cost and its text's target clause judged from this
	// spell (CR 702.47c). The pick rides cast_spell as `splices`. Absent
	// for every spell nothing in the hand splices onto. Per viewer, and
	// never public: it names other cards in the hand.
	SpliceOffers []SpliceOfferView `json:"splice_offers,omitempty"`
	// Assist is a spell with assist's offer to this caster (CR
	// 702.132a, ADR 0150 §5): who may be asked to help pay its generic
	// mana and how much generic there is. Read by the cast flow's
	// Assist row, which sends the pick as `assist_player`. Absent for
	// every card without assist. Per viewer: the players and the total
	// are this caster's.
	Assist *AssistOfferView `json:"assist,omitempty"`
	// CantCast is the printed clause that stops this card being cast
	// from the zone it is in right now (CR 101.2, ADR 0073 §7) —
	// "Each player can't cast more than one spell each turn", "Cast
	// this spell only if you control a legendary creature or
	// planeswalker". Absent, which is nearly always, means nothing
	// refuses the cast.
	//
	// The STAMP of the one gate function CastSpell and the bot
	// enumerator both call, so the client can grey the card and say
	// why from server data rather than from a rule it reimplemented.
	// A card carrying it is never castable: the client must not
	// dispatch cast_spell for it, and the server would refuse.
	//
	// Public, like `castable_here`: a Rule of Law on the battlefield
	// is visible to everyone, so the fact that it is stopping a cast
	// is not hidden information. Cleared with the other announce
	// hints on the non-knower redaction.
	CantCast string `json:"cant_cast,omitempty"`
	// CastPrices is what THIS viewer would be charged to cast the card
	// out of EXILE right now, one entry per price the cast may claim,
	// cheapest first (#1389) — and, since #2202, out of the viewer's
	// own COMMAND ZONE, where the price carries the commander tax (CR
	// 903.8) on top of any cost modifier. Each is the total after every CR 601.2f
	// cost modifier, from game.PriceCastForEffect — the pricer the
	// cast path, the auto-tap preview and the bot enumerator already
	// share — so the badge on the client's castable-from-exile strip
	// is the number the auto-tapper will then tap for.
	//
	// In exile, only on the frame of a seat holding a LIVE
	// permission over the card: a warp or foretell grant whose later
	// turn has not come yet has no price, because the engine would
	// not accept the cast at any. PER VIEWER, like `castable_here`: a
	// cost modifier can be scoped to one player ("spells you cast
	// cost {1} less"), so one seat's price is not another's.
	CastPrices []CastPriceView `json:"cast_prices,omitempty"`
	// XMax is the largest X THIS viewer may announce for the spell
	// right now, under its printed "X can't be greater than <count>"
	// — Winter's Chill's snow lands, Open the Way's players (#2581).
	// game.SpellXCeilingForEffect, the number CastSpell refuses above
	// and the bot enumerator searches under, so the client's X picker
	// stops where the server does. Absent for every card that prints
	// no ceiling; present-and-0 means X = 0 is the only announcement.
	//
	// PER VIEWER, like `cast_prices`: "snow lands YOU control" is one
	// seat's count.
	XMax *int `json:"x_max,omitempty"`
	// XValues is every X THIS viewer may announce for a spell whose X its
	// text defines as one opponent's count (#5458, S82, CR 107.3c: Spoils
	// of War's "artifact and/or creature cards in an opponent's
	// graveyard"): game.DefinedXValuesForEffect, the list CastSpell
	// refuses outside. The client's X picker offers these values only.
	// Absent for every other card; PER VIEWER, like `x_max`.
	XValues []int `json:"x_values,omitempty"`
}

// CastPriceView is one price a cast may claim, as the engine will
// charge it (#1389).
type CastPriceView struct {
	// AlternativeCost is the `alternative_costs[i].key` this price
	// claims, and the value the cast sends as `alternative_cost`.
	// Empty for the path that claims none: the printed mana cost, or
	// the flat price a permission charges in its place (airbend's
	// {2}, a plotted card's {0}).
	AlternativeCost string `json:"alternative_cost,omitempty"`
	// Label names the price for a tooltip — the offer's own label
	// ("Foretell"), or empty for the unclaimed path.
	Label string `json:"label,omitempty"`
	// Cost is the mana charged, in Scryfall brace notation, after
	// every cost modifier. Never empty: a cast that charges no mana
	// reads "{0}", so a free cast is a value rather than an absence.
	Cost string `json:"cost"`
	// Life is the life a Bolas's-Citadel-shaped price charges on top
	// (CR 119.4). Absent for every exile price today.
	Life int `json:"life,omitempty"`
	// CommanderTaxLife is the part of Life that is a commander tax paid
	// in life (#6151, Liesa, Shroud of Dusk): 2 per previous cast from
	// the command zone, in place of {2} each. Absent for every other card.
	CommanderTaxLife int `json:"commander_tax_life,omitempty"`
	// Energy is the energy a price charges on top (ADR 0129 §5): Amped
	// Raptor's "an amount of {E} equal to its mana value". Absent for
	// every price that charges none.
	Energy int `json:"energy,omitempty"`
	// Printed is true when this price IS the card's printed mana cost,
	// untouched: no alternative cost, no permission's own price, and
	// no modifier moved it. The client shows no badge for it.
	Printed bool `json:"printed,omitempty"`
}

// CardFaceView is one printed face on the wire (ADR 0034). Enough
// to render a picker row and a hover panel: what it is called, what
// it costs, what it is, and where its art lives.
type CardFaceView struct {
	Name     string `json:"name"`
	TypeLine string `json:"type_line,omitempty"`
	ManaCost string `json:"mana_cost,omitempty"`
	// OracleText is the face's rules text, so the picker can show
	// what each half actually does without a round-trip to
	// GET /cards/{id}.
	OracleText string `json:"oracle_text,omitempty"`
	// Power and Toughness for a creature face. Both omitted when
	// zero, as on CardView.
	Power     int `json:"power,omitempty"`
	Toughness int `json:"toughness,omitempty"`
	// Image is the path to this face's art:
	// "/cards/{scryfall_id}/image?face=N". Built server-side so the
	// client never has to know that the face index is a query
	// parameter, and empty for a card with no Scryfall ID
	// (fixtures, the demo seed).
	Image string `json:"image,omitempty"`
	// ScryfallID is the printing this face's art is drawn from when it is
	// not the card's own scryfall_id: a back face the card took from
	// another card (S82 GAP12, Werewhat). Omitted for every printed face,
	// whose art is the card's scryfall_id at this face's index.
	ScryfallID string `json:"scryfall_id,omitempty"`
	// Purpose is what a cast of THIS face does (ADR 0126), read off the
	// face's own catalog key (#8034): Earth, Heaven // Earth's aftermath
	// half, sweeps the creatures without flying, which CardView.Purpose,
	// the front face's, does not say. Stamped beside the cast surface, on
	// a face the card offers a cast of other than the one that is up, and
	// absent on every other face and on a face whose catalog entry
	// declares nothing.
	Purpose *PurposeView `json:"purpose,omitempty"`

	// CastSurfaceView is the announce surface of a cast of THIS face
	// out of the zone the card is sitting in (#992) — the same field
	// names, the same JSON keys and the same per-viewer split as the
	// block CardView carries for the face that is up.
	//
	// Present only on a face the card actually offers a cast of:
	// game.CastableFaces, narrowed by a grant that names faces
	// (CR 715.4's Adventure permission opens the creature and no
	// other). So it is two blocks for a modal DFC and an adventure
	// card, one for a transform card's front, and nothing at all for
	// the ~33,000 single-faced oracle IDs, which carry no `faces` on
	// the wire to hang it off.
	//
	// The client's face picker swaps this in when the player chooses
	// the half — `cardAsFace` — instead of clearing what the front
	// published, which is what left a targeted Adventure half with no
	// target picker.
	CastSurfaceView

	// castOffers is this FACE's per-viewer answers, keyed by seat,
	// exactly as CardView.castOffers is for the card. Unexported and
	// never serialised: applyCastStampsFor promotes the viewer's own
	// entry into the exported block above and drops the rest, which
	// is what keeps one seat's legal target set off another seat's
	// frame for a face as well as for a card.
	castOffers map[string]castStamps
}

// ManaAbilityView is the wire shape of one activated mana ability
// on a permanent. Mirrors effects.ManaAbility via the
// game.ManaAbilityShape projection, so the client can render the
// button labels without reaching into the catalog directly. Added
// in S15 sub-PR 2.
// ExilePlayView is the impulse-exile grant on a card in exile —
// "exile the top card of that player's library, you may play it
// this turn" (S21 sub-PR 6). Public information: the trigger that
// created it resolved in the open, so every viewer sees who may
// play the card. The client offers the action only to `player`.

// SpecialActionView is one CR 116.2 special action offered on a card
// in the viewer's own hand — a menu row and nothing more. There are
// no targets, no modes and no cost picker, so the client fires the
// `special_action` verb straight from the row. ADR 0062 Decision 4;
// #658 / #659.
type SpecialActionView struct {
	// Kind is the wire kind the action payload carries: "foretell",
	// "suspend".
	Kind string `json:"kind"`
	// Label is the row's text, as the card prints the keyword:
	// "Foretell {2}", "Suspend 1—{R}".
	Label string `json:"label"`
	// Cost is the PRINTED mana cost of TAKING the action, in Scryfall
	// brace notation — always "{2}" for foretell (CR 702.143a), the
	// printed suspend cost for suspend. Empty is a free action —
	// Lotus Bloom suspends for nothing.
	Cost string `json:"cost,omitempty"`
	// ChargedCost is what the engine actually charges for Cost right
	// now, after every CR 601.2f cost modifier on the battlefield
	// (#1319) — Ranar the Ever-Watchful's "The first card you
	// foretell each turn costs {0} to foretell" turns a printed `{2}`
	// into a charged `""`. Rendered from the same ParsedCost
	// SpecialActionManaCostForEffect charges (ParsedCost.String()),
	// so the row and the payment can never disagree the way Cost
	// alone could once a discount applied. EQUAL to Cost when no
	// modifier reaches this action.
	//
	// A POINTER for the reason ActivatedAbilityView.ChargedManaCost
	// is one: a discount that empties the cost out completely renders
	// "", which is a real answer ("this action now costs nothing")
	// that `omitempty` on a plain string would erase, indistinguishable
	// from Cost being empty to begin with. Nil is "not priced" — an
	// unparseable printed string, or a modifier that itself errors —
	// in which case the row falls back to Cost exactly as a
	// pre-#1319 client would. Absent whenever Cost is empty; a cost
	// with no mana component is not made of mana, so there is
	// nothing for this field to price.
	ChargedCost *string `json:"charged_cost,omitempty"`
	// Available is the engine's own per-kind timing answer for this
	// moment: foretell only during its owner's turn (and legal under
	// split second), suspend only when the card could begin to be
	// cast (and not under split second). False means grey the row,
	// never hide the keyword — a player has to be able to see that
	// the card has it.
	Available bool `json:"available,omitempty"`
	// Door is the door an "unlock" row unlocks — "left" or "right"
	// (ADR 0103) — and what the action payload names back. Empty for
	// every other kind.
	Door string `json:"door,omitempty"`
	// Route is which rule a "turn_face_up" row is taken under —
	// "mana_cost", "morph" or "disguise" (ADR 0189 decision 4) — and
	// what the action payload names back. A manifested or cloaked card
	// whose card also prints morph or disguise lists two rows, which
	// can cost the same. Empty for every other kind.
	Route string `json:"route,omitempty"`
	// DemandsX marks a row whose cost has an {X} the player chooses as
	// they take the action (CR 107.3d, #5249): Aurelia's Vindicator's
	// "Turn face up {X}{3}{W}". The client asks for X before it sends
	// the payload, which then carries `x_value`. Absent on every row
	// whose cost has no {X}.
	DemandsX bool `json:"demands_x,omitempty"`
	// XMax is the largest X the viewer can pay for right now, from the
	// floating pool and an auto-tap plan together, priced as the engine
	// charges it (game.SpecialActionXCeilingForEffect). The legal move
	// offers the same X. A pointer, because 0 is a real ceiling ("only
	// X = 0 is payable"); nil beside DemandsX means not even X = 0 is.
	XMax *int `json:"x_max,omitempty"`
	// XMin is the smallest X the row accepts, when it is above 0: 1 for
	// a suspend X's "X can't be 0" (Aeon Chronicler, #5537,
	// game.SpecialActionXFloor). The client's X picker holds X at or
	// above it. Absent on every other row.
	XMin int `json:"x_min,omitempty"`
	// RevealOptions marks a turn_face_up row whose morph cost is
	// "reveal a <colour> card in your hand" (#6249, CR 702.37e): the
	// instance IDs of the viewer's hand cards that may be revealed to pay
	// it. The client asks which one and sends it as `reveal_id`. The row
	// is offered only while this is non-empty; absent on every other row.
	RevealOptions []string `json:"reveal_options,omitempty"`
	// SacrificeOptions marks a turn_face_up row whose morph cost is
	// "sacrifice another creature" (S82, Gift of Doom, CR 702.37e): the
	// creatures the viewer controls, other than this permanent, that may
	// be sacrificed to pay it. The client asks which one and sends it as
	// `sacrifice_id`. The row is offered only while this is non-empty.
	SacrificeOptions []string `json:"sacrifice_options,omitempty"`
	// AttachOptions marks a turn_face_up row whose card says "As this Aura
	// is turned face up, you may attach it to a creature" (S82, Gift of
	// Doom, CR 708.11): the creatures it could be attached to. The client
	// asks, "none" allowed, and sends the pick as `attach_id`. When the
	// row also has SacrificeOptions, the creature sacrificed is not a
	// legal pick. Absent on every other row, and empty when nothing could
	// be enchanted (the Aura is then turned up unattached).
	AttachOptions []string `json:"attach_options,omitempty"`
	// DiscardOptions marks a turn_face_up row whose morph cost is "discard
	// a card" (S82, Gathan Raiders, CR 702.37e): the viewer's hand cards.
	// The client asks which one and sends it as `discard_id`. The row is
	// offered only while this is non-empty.
	DiscardOptions []string `json:"discard_options,omitempty"`
	// ReturnOptions marks a turn_face_up row whose morph cost is "return
	// <N> <subtype>s you control to their owner's hand" (S82, Fathom Seer,
	// CR 702.37e): the permanents that may be returned, ReturnCount of
	// them. The client asks which and sends them as `return_ids`. The row
	// is offered only while there are enough.
	ReturnOptions []string `json:"return_options,omitempty"`
	ReturnCount   int      `json:"return_count,omitempty"`
	// ReturnSacrifices marks a return_options row whose permanents are
	// sacrificed rather than returned to hand: "Morph—Sacrifice two
	// Mountains" (S82 #6479, Skirk Volcanist). The payload is the same
	// `return_ids`.
	ReturnSacrifices bool `json:"return_sacrifices,omitempty"`
	// CopyOptions marks a turn_face_up row whose card says "As this
	// creature ... is turned face up, you may choose another creature on
	// the battlefield. If you do, ... it becomes a copy of that creature"
	// (S82, Vesuvan Shapeshifter, CR 708.11): the creatures it could copy.
	// The client asks, "none" allowed, and sends the pick as `copy_id`.
	// Absent on every other row.
	CopyOptions []string `json:"copy_options,omitempty"`
}

// RoomDoorsView is a Room's unlocked designations (CR 709.5c, ADR
// 0103): true is an unlocked door.
type RoomDoorsView struct {
	Left  bool `json:"left"`
	Right bool `json:"right"`
}

type ExilePlayView struct {
	// Player is the instance ID of the player who may play it —
	// usually not the card's owner.
	Player string `json:"player"`
	// CastOnly marks a grant that permits casting but not playing a
	// land (Ragavan). The client labels the action accordingly.
	CastOnly bool `json:"cast_only,omitempty"`
	// AnyColor marks "you may spend mana as though it were mana of
	// any color" (Breeches).
	AnyColor bool `json:"any_color,omitempty"`
	// AnyType marks the wider "mana of any TYPE can be spent" (Hostage
	// Taker, #1573): colorless mana counts too, so a {C} in the cost is
	// payable with anything. Implies AnyColor, which is set alongside
	// it so a client that reads only the older field still says
	// "any colour".
	AnyType bool `json:"any_type,omitempty"`
	// CostOverride is the mana cost the holder pays INSTEAD of the
	// card's printed one — airbend's "{2} rather than its mana
	// cost". Empty for impulse exile, which charges the printed
	// cost. The card's `mana_cost` field still carries the printed
	// value, so a client that ignores this shows the wrong price.
	CostOverride string `json:"cost_override,omitempty"`
	// NotBeforeSeq is the earliest turn sequence the grant is live on
	// — warp's "you may cast it from exile ON A LATER TURN" (S29).
	// Absent for every grant that is live as soon as it is made,
	// which is all of impulse exile and airbend. The client compares
	// it against `turn.seq` and withholds the button until then;
	// the server rejects an early cast regardless.
	NotBeforeSeq int `json:"not_before_seq,omitempty"`
	// Faces are the printed faces this grant opens, when it names any
	// (S32). Absent — every impulse, airbend, warp and cascade grant
	// — means the grant does not speak about faces and the card's own
	// layout decides, which is what `faces` and `layout` already tell
	// the client.
	//
	// Present means the grant opens THOSE FACES AND NO OTHER. Two
	// grants name one each, in opposite directions: a defeated
	// Siege's "cast it transformed" names the BACK face, where the
	// card in the exile pile is still showing the battle and the
	// thing the button will actually cast is `faces[1]`; and CR
	// 715.4's Adventure grant names the CREATURE face, face 0, which
	// is why this is a list rather than the bare integer it was until
	// #719 — absent and "face 0" are different facts and one integer
	// could not tell them apart.
	//
	// A client that ignores this labels the button with the wrong
	// card name; it does not cast the wrong thing, because the server
	// settles the face from the grant rather than from the request.
	Faces []int `json:"faces,omitempty"`

	// XLockedAtZero is CR 107.3b for a cast taken under this grant:
	// the card prints an {X} in its mana cost and `cost_override`
	// does not, so the only legal X is 0 and the client must not open
	// its X picker. This is what a cascade hit carries. Absent — the
	// overwhelming majority, including every impulse grant that
	// charges the printed cost — means X is announced as usual.
	//
	// Server-computed (game.CastCost.LocksXAtZero), the same field
	// and the same rule an alternative-cost offer carries. Added for
	// #831.
	XLockedAtZero bool `json:"x_locked_at_zero,omitempty"`

	// Until is when the grant ENDS (#2559): "end_of_turn",
	// "end_of_next_turn", "next_turn", "next_end_step", "while_exiled"
	// or "until_another" (game.PermissionWindowLocked). UntilPlayer is
	// the player the window is counted against — "until Ana's next
	// turn" — and is absent for "end_of_turn", "while_exiled" and
	// "until_another", which name no one. Public, like the rest of the
	// grant: Memory Vessel's and Rocco's grants are held by every player
	// over their own cards, and the table reads each other's as well as
	// its own. A client that ignores it says "until end of turn".
	Until       string `json:"until,omitempty"`
	UntilPlayer string `json:"until_player,omitempty"`

	// Condition is the clause a CONDITIONAL grant is live under, as the
	// card prints it: "during a turn you attacked with a token" (#3192,
	// ADR 0066's second 2026-10-13 amendment). ConditionUnmet is true
	// while that clause is false: the card keeps its grant but cannot be
	// played right now, so the client withholds the button. Both absent
	// for an unconditional grant. Public, like the rest of the grant.
	Condition      string `json:"condition,omitempty"`
	ConditionUnmet bool   `json:"condition_unmet,omitempty"`

	// ClosesOnPass is true on a grant its holder's next pass of priority
	// ends (CastPermission.LapseOnPass): the free casts of rebound,
	// suspend, discover and cascade (ADR 0099 section 4). Passing is the
	// decline there, so a client that passes on the holder's behalf
	// (auto-pass) would throw the cast away before the holder has chosen
	// targets (#3490). The client holds auto-pass while a card the viewer
	// may cast now carries it. Absent on every grant that outlasts a pass.
	ClosesOnPass bool `json:"closes_on_pass,omitempty"`
}

// ActivatedAbilityView is one CR 602 activated ability on a
// battlefield permanent, from its controller's point of view. The
// cost flags tell the client what to collect before firing
// activate_ability with `ability_index`: a sacrifice pick from
// SacrificeOptions, a target from LegalTargets. Stamped for the
// controller — an opponent's menu isn't theirs to open — except an
// `any_player` row, which every seat's copy carries stamped for that
// seat (ADR 0106 §1, stampAnyPlayerOffers).
// Added in S21 sub-PR 2.
type ActivatedAbilityView struct {
	Index int    `json:"index"`
	Label string `json:"label,omitempty"`
	// Ref is this row's stable name (ADR 0093 Decision 5): "own:<i>"
	// for the permanent's own ability, "grant:<bundle>:<i>:<n>" for one
	// another effect granted it. activate_ability sends it back beside
	// `ability_index`; the server refuses a ref that no longer names
	// the row at that index (ErrStaleAbilityRef) instead of firing
	// whatever moved there. Always present.
	Ref string `json:"ref"`
	// GrantedBy names the object that granted this ability, for a row
	// another effect gave the permanent (ADR 0093 Decision 8 — "from
	// Cryptolith Rite"). Absent for the permanent's own abilities. The
	// client opens its ability picker on left-click for a permanent
	// with any granted row, and never picks a silent default between
	// two mana abilities.
	GrantedBy *GrantedByView `json:"granted_by,omitempty"`
	// BorrowedFrom names the object a borrowed row was lent by (ADR 0155
	// Decision 10 — Necrotic Ooze's "from Llanowar Elves"). Absent for
	// every row that is not lent, and for a lender the viewer may not
	// see. Its GrantedBy names the borrowing effect's source.
	BorrowedFrom *GrantedByView `json:"borrowed_from,omitempty"`
	// Cost components. TapCost greys the entry when the source is
	// tapped or summoning-sick; ManaCost / LifeCost are advisory
	// (the server does the real check).
	TapCost       bool   `json:"tap_cost,omitempty"`
	SacrificeSelf bool   `json:"sacrifice_self,omitempty"`
	ManaCost      string `json:"mana_cost,omitempty"`
	// ChargedManaCost is what the engine actually charges for
	// ManaCost's mana component right now, after every CR 601.2f cost
	// modifier on the battlefield (#1190) — Boom Scholar's "Exhaust
	// abilities of other permanents you control cost {2} less to
	// activate" turns a printed `{3}{R}` into a charged `{1}{R}`.
	// Rendered from the same ParsedCost AbilityManaCostForEffect
	// charges (ParsedCost.String()), so the row and the payment can
	// never disagree the way ManaCost alone could once a discount
	// applied. EQUAL to ManaCost when no modifier reaches this
	// ability — the client always prefers this field and shows
	// ManaCost as a tooltip only when the two differ.
	//
	// A POINTER for the reason LoyaltyCost below is one: a discount
	// that empties the component out completely renders "", which is
	// a real answer ("this ability now costs nothing") that
	// `omitempty` on a plain string would erase, indistinguishable
	// from the printed cost could not be priced at all. Nil is that
	// second case — an unparseable printed string, or a modifier that
	// itself errors — in which case the row falls back to ManaCost
	// exactly as a pre-#1190 client would. Absent whenever ManaCost
	// is empty; a cost with no mana component is not made of mana, so
	// there is nothing for this field to price.
	ChargedManaCost *string `json:"charged_mana_cost,omitempty"`
	// LifeCost is the life an activation charges the controller right
	// now — the printed "Pay N life" or, since #1594, a computed one
	// (War Room's commander-identity count), priced through
	// game.AbilityLifeCostLocked, the function the engine charges with.
	LifeCost     int  `json:"life_cost,omitempty"`
	SorcerySpeed bool `json:"sorcery_speed,omitempty"`
	// EnergyCost is the printed "Pay N {E}" component (CR 107.14, ADR
	// 0129 §8): the energy counters an activation removes from the
	// activator. Omitted at zero. EnergyCostX marks "Pay X {E}": the
	// announced X is added to EnergyCost, and DemandsX is set, so the
	// client caps its X stepper at the seat's energy. When the
	// controller is short, CantActivate carries the engine's refusal
	// ("Not enough energy (have 2, need 3)").
	EnergyCost  int  `json:"energy_cost,omitempty"`
	EnergyCostX bool `json:"energy_cost_x,omitempty"`
	// LifeCostX marks "Pay X life" (Krumar Initiate, #8887): the announced
	// X is added to LifeCost, and DemandsX is set. LifeXMax is the largest
	// X the activator may pay right now, absent at 0.
	LifeCostX bool `json:"life_cost_x,omitempty"`
	LifeXMax  int  `json:"life_x_max,omitempty"`
	// MillCost is the printed "Mill N cards" component (#3845, CR
	// 701.17a): the cards an activation mills off the top of the
	// activator's library. Omitted at zero. When the library is short
	// (CR 701.17b, CR 118.3), CantActivate carries the engine's refusal
	// and the enumerator offers no move.
	MillCost int `json:"mill_cost,omitempty"`
	// ConditionUnmet is true when the ability carries an activation
	// condition (CR 602.1b — "Activate only if an opponent controls
	// four or more lands", "Activate only during your turn") and that
	// condition is false right now. Absent when there is no condition
	// or it holds. Negative so `omitempty` keeps the common case off
	// the wire. Evaluated once, with the permanent's controller as
	// "you", and sent to every viewer: a condition reads only public
	// information. The client greys the row the way it greys
	// SorcerySpeed; the server refuses the activation with
	// ErrConditionNotMet either way. ADR 0020's #743 addendum.
	ConditionUnmet bool `json:"condition_unmet,omitempty"`
	// Exhausted is true when this is an exhaust ability ("Activate
	// each exhaust ability only once") that this object has already
	// activated, so the engine will refuse it for the rest of the
	// game (#1181). Its own flag rather than ConditionUnmet because
	// the two recover differently and the client says so: a condition
	// may be true again next turn, an exhaust never is until the
	// permanent becomes a new object (CR 400.7 — a flicker, not an
	// untap). The client greys the row the same way; the server
	// refuses with ErrAbilityExhausted either way.
	Exhausted bool `json:"exhausted,omitempty"`
	// PowerUpUsed is true when this is a power-up ability (CR 702.193a,
	// "Activate this ability only once") that this object has already
	// activated (#4527). Its own flag rather than Exhausted, because the
	// keyword is a different rule and the client names it. Like an
	// exhaust, it never recovers until the permanent becomes a new
	// object (CR 400.7). The server refuses with ErrPowerUpUsed either
	// way, and the legal-move enumerator does not offer it.
	PowerUpUsed bool `json:"power_up_used,omitempty"`
	// OnceUsed is true when the ability says "Activate only once"
	// without the exhaust keyword (#5221, CR 602.5b — Possessed Goat,
	// Haunted Screen) and this object has already activated it. Its own
	// flag rather than Exhausted, because the client names the reason
	// and the ability is not an exhaust ability. Only a new object (CR
	// 400.7) clears it. The server refuses with ErrAbilityActivatedOnce
	// either way, and the legal-move enumerator does not offer it.
	OnceUsed bool `json:"once_used,omitempty"`
	// ResolvedThisTurn is how many times this row of this object has
	// resolved this turn (#4980): Game.ResolvedThisTurn for the row's
	// label, the count the card's own effect reads, per object (CR 400.7).
	// Stamped only on a row whose purpose declares resolution_mana
	// (Soulbright Seeker), and absent at zero. An activation still on the
	// stack has not resolved and is not in it. Public: every player saw
	// each resolution.
	ResolvedThisTurn int `json:"resolved_this_turn,omitempty"`
	// BoastBlocked is why a boast ability (CR 702.142a, "Activate only
	// if this creature attacked this turn and only once each turn")
	// cannot be activated right now: "not_attacked" or "used". Absent
	// when the ability is not a boast ability or nothing objects. Two
	// tokens rather than a bool because the halves recover differently
	// and the client says which; the sentence is the client's, the
	// verdict is game.Game.BoastBlockLocked's, which the activation path
	// and the bot enumerator also read (Birgi's raised limit included).
	BoastBlocked string `json:"boast_blocked,omitempty"`
	// CantActivate is the printed clause of a board-wide "can't be
	// activated" static that refuses THIS ability right now (CR
	// 602.5, #1210) — "Activated abilities of creatures can't be
	// activated" (Cursed Totem), "…of sources with the chosen name …
	// unless they're mana abilities" (Pithing Needle). Absent, which
	// is nearly always, means nothing refuses it.
	//
	// The STAMP of the one gate function ActivateCatalogAbility and
	// the bot enumerator both call, so the client greys the row and
	// says why from server data rather than from a rule it
	// reimplemented — `cant_cast`'s shape, one level down, because a
	// restriction on activating is a fact about an ability and not
	// about the card.
	//
	// Distinct from CardView.Restrictions' `cant_activate` token,
	// which is the per-PERMANENT Arrest bit and says nothing about
	// which ability or why. Distinct from ConditionUnmet and
	// Exhausted for the reason those two are distinct from each
	// other: the three recover differently and the client says so —
	// a condition may hold again next turn, an exhaust never does
	// until the object is new, and a restriction ends when somebody
	// kills the artifact.
	CantActivate string `json:"cant_activate,omitempty"`
	// TimingClosed says the engine will refuse this activation RIGHT
	// NOW for timing (CR 602.5d, CR 606.3) — the stamp of
	// game.ActivationTimingOpenLocked, the one read the activation
	// path and the bot enumerator also ask (#1208).
	//
	// It is the row's own verdict, where SorcerySpeed above is only
	// the ability's printed clause. The two differ exactly where a
	// per-player statement speaks: The Wandering Emperor's loyalty
	// rows carry `sorcery_speed` and NOT this on the turn she
	// entered, and a Leonin Shikari's controller's equip rows carry
	// `sorcery_speed` and not this at any time.
	//
	// NEGATIVE, so `omitempty` keeps it off every row the engine has
	// no objection to — which is every instant-speed ability, always.
	// Present on a sorcery-speed or loyalty row whenever the window
	// is shut, which is the common state of such a row and the one
	// the client already greys.
	//
	// Evaluated once with the ability's CONTROLLER as "you" and sent
	// to every viewer, exactly as ConditionUnmet is: whose turn it
	// is, what is on the stack and what the battlefield says are all
	// public.
	TimingClosed bool `json:"timing_closed,omitempty"`
	// LoyaltyCost is the loyalty component of a planeswalker's
	// loyalty ability: +N / 0 / −N (CR 606.4). A POINTER because [0]
	// is a real printed cost and `omitempty` would erase it — the
	// client needs "no loyalty component" and "costs zero loyalty"
	// to stay different, since only the first leaves the ability
	// activatable more than once a turn. Added in S27 (#329, #334).
	LoyaltyCost *int `json:"loyalty_cost,omitempty"`
	// LoyaltyCostX marks a loyalty cost of −X (#1944, ADR 0032's
	// amendment of 2026-10-10): LoyaltyCost is 0, the announced X is
	// removed on top of it, and DemandsX is set, so the client caps its
	// X stepper at the permanent's loyalty (CR 606.6).
	LoyaltyCostX bool `json:"loyalty_cost_x,omitempty"`
	// SacrificeLabel / SacrificeOptions describe a "Sacrifice a
	// creature"-style cost: the clause and the permanents the
	// controller may pay with right now. Absent when the cost has
	// no sacrifice component. SacrificeOptions' min / max are the
	// count ("Sacrifice two artifacts" ships 2 / 2, #747) and its
	// cards come in payment order — see sacrificeCostOptions.
	SacrificeLabel   string            `json:"sacrifice_label,omitempty"`
	SacrificeOptions *LegalTargetsView `json:"sacrifice_options,omitempty"`
	// DivideKeywords marks an ability that distributes the sacrificed
	// creature's keyword abilities among its targets (S82 GAP12, Some
	// Disassembly Required): for each entry of sacrifice_options, the
	// keyword abilities that creature has right now, `{ id, label }`.
	// The activator divides them with the targets (CR 601.2d) and sends
	// `keyword_division` on activate_ability: id → target id, every id
	// to exactly one target, each target at least one. Per viewer, like
	// sacrifice_options. Absent on every other ability.
	DivideKeywords map[string][]KeywordAbilityView `json:"divide_keywords,omitempty"`
	// CrewCost is the crew number of a Vehicle's crew ability
	// (CR 702.122a) — "Crew 3" ships 3. Zero and absent for every
	// ability that is not a crew ability.
	//
	// CrewOptions is the set of creatures that could pay it right
	// now: untapped creatures the controller controls, summoning
	// sickness deliberately NOT filtered out, because tapping to
	// crew is not paying a {T} cost and a creature cast this turn
	// may crew. The client collects a subset whose total power
	// reaches CrewCost and sends them as `crew_ids`; the server
	// re-checks. Each option's power is already on the CardView the
	// client holds, so the running total is computable client-side
	// without a second round trip. Added in S27.
	//
	// A Mount's saddle ability (CR 702.171a, #2695) rides the same two
	// fields, because its cost is crew's — creatures tapped for total
	// power — and the client's picker, the `crew_ids` payload and the
	// engine's validator are one walk. CrewCost then carries the saddle
	// number, Saddle is true so the picker says "Saddle" rather than
	// "Crew", and CrewOptions leaves out the Mount itself ("other"
	// creatures).
	CrewCost    int               `json:"crew_cost,omitempty"`
	CrewOptions *LegalTargetsView `json:"crew_options,omitempty"`
	// CrewPower is what each creature in CrewOptions counts for when it
	// pays this cost (ADR 0186 Decision 6, #2705), keyed by card ID.
	// It differs from the creature's `power` when a rule makes it count
	// differently: "crews Vehicles as though its power were 2 greater"
	// (a Pilot token) or "using its toughness rather than its power".
	// Sent on every crew and saddle ability, for the cost the ability
	// pays: a creature that crews for 3 but saddles for 1 shows 3 on a
	// Vehicle and 1 on a Mount. Absent on every other ability and on a
	// teamwork prompt, which counts plain power. A client that ignores
	// it sums `power` and under-counts such a creature, never
	// over-counts.
	CrewPower map[string]int `json:"crew_power,omitempty"`
	Saddle    bool           `json:"saddle,omitempty"`
	// TapPower is the same cost with no keyword (S82): "Tap any number of
	// untapped creatures you control other than this creature with total
	// power N or greater" (Mossbridge Troll). CrewCost carries N, and
	// CrewOptions leaves out the source, as for Saddle; the picker says
	// "Tap" and counts plain power.
	TapPower bool `json:"tap_power,omitempty"`
	// CounterCostView is the counter half of the cost — embedded, so
	// its fields sit at the top level of the JSON exactly as they did
	// before #789 split them out, and so a mana ability can carry the
	// same ones without a second declaration to keep in step.
	CounterCostView
	// DiscardSelf is cycling's "Discard this card" cost component
	// (CR 702.29a, #660). Advisory: the client renders the cost
	// chip, and there is nothing to collect — the source IS the
	// payment, so no `discard_ids` is sent for it.
	DiscardSelf bool `json:"discard_self,omitempty"`
	// ExileSelf is scavenge's and embalm's "Exile this card from your
	// graveyard" cost component (CR 702.97a / CR 702.128a, #1221).
	// DiscardSelf's sibling one zone over, and advisory for exactly
	// the same reason: the source IS the payment, so there is nothing
	// to collect and nothing on the payload. The keyword's own label
	// spells the clause out, so like `discard_self` this has no
	// renderer of its own today — it is here so a client that wants
	// to mark the row does not have to parse the label for it.
	ExileSelf bool `json:"exile_self,omitempty"`
	// ReturnSelf is the "Return this enchantment to its owner's hand"
	// cost component (#2028): Gossamer Chains, Shigeki, Jukai
	// Visionary. Advisory, like `exile_self`: the source IS the
	// payment, so nothing is collected and nothing rides the payload.
	// It is here so a client or a bot can tell that activating the row
	// returns the permanent without parsing the label.
	ReturnSelf bool `json:"return_self,omitempty"`
	// BottomSelf is the "Put this creature on the bottom of its owner's
	// library" cost component (#2726): Timestream Navigator. Advisory,
	// like `return_self`: the source is the payment, so nothing is
	// collected and nothing rides the payload.
	BottomSelf bool `json:"bottom_self,omitempty"`
	// GraveyardSelf is "put this card into its owner's graveyard" as a
	// cost, from the top of a library (S82 GAP12, owner answer Q34's
	// reading of Stroopwafel Cafe's "Sacrifice this artifact"). Advisory,
	// like `bottom_self`: the source is the payment.
	GraveyardSelf bool `json:"graveyard_self,omitempty"`
	// AnyTime is "Activate anywhere, anytime" (_____) and Q34's window for
	// Stroopwafel Cafe's Food ability (S82 GAP12): the row may be activated
	// without holding priority, so a client offers it whoever has priority.
	// The engine still judges everything else (costs, zone, owner).
	AnyTime bool `json:"any_time,omitempty"`
	// ExileGrantor is a granted row's "Exile <the permanent that grants
	// this>" cost component (#4000): The Dominion Bracelet. Advisory,
	// like `return_self`: the grantor (`granted_by`) is the payment, so
	// nothing is collected and nothing rides the payload.
	ExileGrantor bool `json:"exile_grantor,omitempty"`
	// TapGrantor is a granted row's "Tap <the permanent that grants this>"
	// cost component: Fishing Pole. Advisory, like `exile_grantor`: the
	// grantor (`granted_by`) is the payment, so nothing is collected and
	// nothing rides the payload.
	TapGrantor bool `json:"tap_grantor,omitempty"`
	// SacrificeGrantor is a granted row's "Sacrifice <the permanent that
	// grants this>" cost component: Deconstruction Hammer. Advisory, like
	// `exile_grantor`.
	SacrificeGrantor bool `json:"sacrifice_grantor,omitempty"`
	// Exert is the "Exert this creature" cost component (ADR 0130 §4,
	// CR 701.43a): Steward of Solidarity, Angel of Condemnation. The
	// source won't untap during the activator's next untap step.
	// Always payable (CR 701.43b), so it never greys the row; nothing
	// is chosen, so nothing rides the payload. The client draws an
	// "exert" chip from it, and a bot prices it without parsing the
	// label.
	Exert bool `json:"exert,omitempty"`
	// DiscardCostN / Label / Options describe a "Discard N cards"
	// cost component (#660): Fauna Shaman's "Discard a creature
	// card", Cryptbreaker's "Discard a card". DiscardCostN is the
	// count and its presence marks the component; zero and absent
	// for every ability without one.
	//
	//   - DiscardCostLabel is the clause as printed, without the
	//     verb ("a creature card").
	//   - DiscardCostOptions is what could pay right now: the cards
	//     in the activator's hand that match the clause, in hand
	//     order, with the source excluded (an ability activated from
	//     hand cannot pay for itself). Absent when nothing can pay.
	//
	// The client sends the chosen cards as `discard_ids` and skips
	// its picker entirely when the options number exactly
	// DiscardCostN — a modal with one possible answer is a worse
	// version of no modal.
	DiscardCostN       int      `json:"discard_cost_n,omitempty"`
	DiscardCostLabel   string   `json:"discard_cost_label,omitempty"`
	DiscardCostOptions []string `json:"discard_cost_options,omitempty"`
	// DiscardCostRandom marks the discard component as "at random"
	// (ADR 0109 §7, owner decision 3) — Pyromancy's "Discard a card at
	// random". The activator chooses nothing, so DiscardCostOptions is
	// never stamped beside it and no `discard_ids` is sent: the client
	// shows a confirm naming the cost instead of a picker, and the
	// engine draws the cards as it pays (CR 701.9b, CR 601.2h).
	DiscardCostRandom bool `json:"discard_cost_random,omitempty"`
	// DiscardCostCountFromX marks the "Discard X cards" form (#2527,
	// ADR 0113's 2026-10-07 amendment) — Gix, Yawgmoth Praetor. The
	// count is the X the activator announces, so DiscardCostN is absent
	// and the number of cards picked IS the announcement: the client
	// always opens its picker (zero to as many as DiscardCostOptions
	// lists), sends the picks as `discard_ids` and the count as
	// `x_value`, and skips the X stepper. `demands_x` is set beside it.
	DiscardCostCountFromX bool `json:"discard_cost_count_from_x,omitempty"`
	// DiscardCostManaValueX marks the "Discard a card with mana value X"
	// form (#2190, ADR 0113's 2026-10-07 amendment) — Kozilek, the Great
	// Distortion. `discard_cost_n` is 1 and `demands_x` is set, but X is
	// not asked for: the card picked IS the announcement, so the client
	// sends its mana value as `x_value` (the engine refuses any other)
	// and narrows the ability's target clause by it before targets are
	// chosen (`mana_value_equals_x`).
	DiscardCostManaValueX bool `json:"discard_cost_mana_value_x,omitempty"`
	// DiscardCostDifferentNames marks the "with different names" set rule
	// on a fixed-count discard (#4896) — Ormos, Archive Keeper's "Discard
	// three cards with different names". `discard_cost_options` still lists
	// every card that could be one of the set (a card with no name never
	// is, CR 201.2b); the client's picker greys a card sharing a name with
	// one already picked (both halves of a split card count, CR 709.4),
	// and opens even when the options number exactly `discard_cost_n`,
	// because they may not differ. The engine refuses a `discard_ids` set
	// whose names repeat. Public: it is the printed rule.
	DiscardCostDifferentNames bool `json:"discard_cost_different_names,omitempty"`
	// DiscardCostSameName marks the "with the same name" set rule (#6264,
	// Sphinx of the Chimes): the picked cards must share a name. The
	// server refuses a set that doesn't.
	DiscardCostSameName bool `json:"discard_cost_same_name,omitempty"`
	// RevealCostN / Label / Options describe a "Reveal N <quality> cards
	// from your hand" cost component (#2598, ADR 0020's 2026-10-08
	// amendment) — Martyr of Bones' "Reveal X black cards". RevealCostN
	// is the printed count (absent for the X form); RevealCostLabel is
	// the clause as printed, without the verb ("X black cards").
	// RevealCostOptions is every matching card in the activator's hand,
	// in hand order, the source excluded — private to the activator, the
	// same leak DiscardCostOptions guards. The picks go back as
	// `reveal_ids`.
	//
	// RevealCostCountFromX marks the X form: the count is the X the
	// activator announces, so RevealCostN is absent and the number of
	// cards picked IS the announcement — the client opens its picker
	// (zero to as many as RevealCostOptions lists), sends the picks as
	// `reveal_ids` and their number as `x_value`, and skips the X
	// stepper. `demands_x` is set beside it.
	RevealCostN          int      `json:"reveal_cost_n,omitempty"`
	RevealCostLabel      string   `json:"reveal_cost_label,omitempty"`
	RevealCostOptions    []string `json:"reveal_cost_options,omitempty"`
	RevealCostCountFromX bool     `json:"reveal_cost_count_from_x,omitempty"`
	// RevealHandCost marks "Reveal your hand" as a cost (#3250) —
	// Sasaya, Orochi Ascendant. Nothing is named or counted: the whole
	// hand is shown to the table when the ability is activated, so the
	// client sends no `reveal_ids` and opens no picker. Public: the cost
	// is printed on the card.
	RevealHandCost bool `json:"reveal_hand_cost,omitempty"`
	// TopCostN / Label / Options describe a "Put a card from your hand
	// on top of your library" cost component (ADR 0109 §7, #1902) —
	// Penance, Leashling. TopCostN is the count and marks the
	// component; TopCostOptions is every card in the activator's hand
	// but the source, in hand order (private to the activator, like
	// DiscardCostOptions). The picks go back as `top_ids`, and the
	// client skips its picker when the options number exactly
	// TopCostN.
	TopCostN       int      `json:"top_cost_n,omitempty"`
	TopCostLabel   string   `json:"top_cost_label,omitempty"`
	TopCostOptions []string `json:"top_cost_options,omitempty"`
	// LibraryExileCostN is an "Exile the top N cards of your library"
	// cost component (ADR 0109 §7, #1902) — Seasoned Tactician's four,
	// Arc-Slogger's ten. Nothing to choose; the client confirms it,
	// and a library of fewer cards can't pay it (CR 118.3).
	LibraryExileCostN int `json:"library_exile_cost_n,omitempty"`
	// ExileCostN / Label / Options / Zone describe an "Exile N cards
	// from your graveyard" or "… from your hand" cost component
	// (#1297): Grim Lavamancer's "Exile two cards from your
	// graveyard", Moorland Haunt's "Exile a creature card from your
	// graveyard", Holistic Wisdom's "Exile a card from your hand".
	// The same four fields a mana ability's exile cost ships (#1283),
	// off the same candidate walk, so the client's picker is one
	// component for both ability kinds.
	//
	//   - ExileCostLabel is the clause as printed, without the verb
	//     ("a creature card").
	//   - ExileCostOptions is what could pay right now: the matching
	//     cards in the activator's own hand or graveyard, in pile
	//     order, the source excluded. Absent when nothing can pay.
	//   - ExileCostZone is that pile, "hand" or "graveyard"; "exile"
	//     for a processing cost (#5457) and "stack" for "exile a spell
	//     you control" (#5655), whose options are the activator's own
	//     spells on the stack.
	//
	// NOT the discard triple: an exiled card is not discarded, so the
	// picks ride back as `exile_ids`, never `discard_ids`. The client
	// skips its picker when the options number exactly ExileCostN.
	ExileCostN       int      `json:"exile_cost_n,omitempty"`
	ExileCostLabel   string   `json:"exile_cost_label,omitempty"`
	ExileCostOptions []string `json:"exile_cost_options,omitempty"`
	ExileCostZone    string   `json:"exile_cost_zone,omitempty"`
	// ExileCostAnyNumber marks "Exile any number of <kind> cards from your
	// graveyard with <N> or more <colour> mana symbols among their mana
	// costs" (Baron Helmut Zemo's boast): ExileCostN is absent, the picker
	// takes any number of ExileCostOptions, and the picks are enough once
	// their printed costs hold ExileCostSymbolMin symbols of
	// ExileCostSymbolColor (a colour letter). The engine refuses a pick
	// below the floor; the client only shows the running total.
	ExileCostAnyNumber bool `json:"exile_cost_any_number,omitempty"`
	// ExileCostManaValueX marks "Exile an artifact card with mana value X
	// from your graveyard" beside an {X} (#5458, S82: Osgir, the
	// Reconstructor): ExileCostN is 1 and `demands_x` is set, but X is not
	// asked for. The card picked IS the announcement, so the client sends
	// its mana value as `x_value` (the engine reads it off the card and
	// refuses any other).
	ExileCostManaValueX  bool   `json:"exile_cost_mana_value_x,omitempty"`
	ExileCostSymbolColor string `json:"exile_cost_symbol_color,omitempty"`
	ExileCostSymbolMin   int    `json:"exile_cost_symbol_min,omitempty"`
	// ExileCostManaValueMin is collect evidence N's floor (CR 701.59a,
	// #5193; Forensic Researcher's "{T}, Collect evidence 3"): an
	// exile_cost_any_number pick is enough once the picked cards' total
	// mana value is this or more. The engine refuses a pick below it; the
	// client shows the running total.
	ExileCostManaValueMin int `json:"exile_cost_mana_value_min,omitempty"`
	// ExileCostToLibraryBottom marks "Put N cards from your graveyard on
	// the bottom of your library" (#6121, Battlefield Scrounger): the
	// same graveyard pick on `exile_ids`, but the cards go to the bottom
	// of the library in the order picked (CR 401.4) instead of to exile,
	// so the picker says so. Absent for every other clause.
	ExileCostToLibraryBottom bool `json:"exile_cost_to_library_bottom,omitempty"`
	// ExileCostSingleGraveyard marks "Exile N <kind> cards from a single
	// graveyard" (Night Soil, S82 #5458): ExileCostOptions are cards in ANY
	// player's graveyard (only graveyards holding ExileCostN matches on
	// their own), and the N picked must all share one graveyard, which the
	// engine checks again. ExileCostZone is "graveyard". Absent for every
	// other clause.
	ExileCostSingleGraveyard bool `json:"exile_cost_single_graveyard,omitempty"`
	// ReturnLabel / ReturnOptions describe a "Return a permanent you
	// control to its owner's hand" cost component (#1213) — Quirion
	// Ranger's Forest, Master Transmuter's artifact, Meloku's land.
	// Absent when the cost has no return component.
	//
	// ReturnOptions is a LegalTargetsView whose min and max are both
	// the clause's count, exactly as SacrificeOptions' are, and whose
	// cards are the permanents that could pay right now in payment
	// order — so the client reuses the sacrifice picker and its
	// "Choose for me" button fills with what a bot would have paid.
	// The chosen permanents go back as `return_ids`.
	//
	// It is NOT a target list: returning a permanent to pay a cost
	// does not target it (CR 601.2h), so a hexproof permanent you
	// control is on this list.
	ReturnLabel   string            `json:"return_label,omitempty"`
	ReturnOptions *LegalTargetsView `json:"return_options,omitempty"`
	// ExilePermanentLabel / ExilePermanentOptions describe an "Exile a
	// creature you control" cost component (#1600) — The Soul Stone's
	// harness, Altar of Bhaal, City of Shadows. ReturnLabel /
	// ReturnOptions one destination over: the same LegalTargetsView with
	// min and max the clause's count, the permanents that could pay right
	// now in payment order (game.ExilePermanentsOptionsForEffect), so the
	// client reuses the sacrifice picker with the verb "Exile". The
	// chosen permanents go back as `exile_permanent_ids`. Absent when the
	// cost has no such component; present with too few cards means the
	// cost cannot be paid (CR 118.3).
	//
	// NOT the exile_cost_* fields, which name CARDS in a hand or a
	// graveyard, and NOT a target list: a hexproof creature you control
	// is on it (CR 601.2h).
	ExilePermanentLabel   string            `json:"exile_permanent_label,omitempty"`
	ExilePermanentOptions *LegalTargetsView `json:"exile_permanent_options,omitempty"`
	// ExilePermanentTotalManaValueX marks the "with total mana value X"
	// form (#5401) — Fabrication Foundry's "Exile one or more other
	// artifacts you control with total mana value X". `demands_x` is set
	// beside it, but X is not asked for: the permanents picked ARE the
	// announcement, so the client sends their total mana value as
	// `x_value` (the engine refuses any other) and narrows the ability's
	// target clause by it before targets are chosen
	// (`mana_value_at_most_x`). `exile_permanent_options` is the open
	// count (min 1, max 0). Public: it is the printed rule.
	ExilePermanentTotalManaValueX bool `json:"exile_permanent_total_mana_value_x,omitempty"`
	// UnattachLabel / UnattachOptions describe an "Unattach an Equipment
	// from <this>" cost component (#4799) — Captain America, First
	// Avenger's throw. The same LegalTargetsView the return and exile
	// picks ship: min and max the cost's count (1), and cards the
	// Equipment attached to this permanent right now, whoever controls
	// them (game.UnattachCostOptionsForEffect). The chosen Equipment go
	// back as `unattach_ids`. Absent when the cost has no such
	// component; present with too few cards means the cost cannot be
	// paid (CR 118.3). Not a target list: unattaching to pay a cost does
	// not target (CR 601.2h). A divided clause whose amount is read from
	// the pick carries `divide.by_unattach`.
	UnattachLabel   string            `json:"unattach_label,omitempty"`
	UnattachOptions *LegalTargetsView `json:"unattach_options,omitempty"`
	// Blight / BlightOptions describe a "Blight N" cost component
	// (#4684, CR 701.68a) — Gristle Glutton's "{T}, Blight 1:". Blight
	// is N, the -1/-1 counters the cost puts on; BlightOptions is the
	// creatures the activator controls that could take them right now
	// (game.BlightOptionsForEffect), min and max 1, in the shape a cast's
	// blight ships. The chosen creature goes back as `blight_ids`. Absent
	// when the cost has no blight; present with no cards means it can't
	// be paid (CR 701.68b). Not a target list: a hexproof creature you
	// control is on it.
	Blight        int               `json:"blight,omitempty"`
	BlightOptions *LegalTargetsView `json:"blight_options,omitempty"`
	// BlightX / BlightXMax are "Blight X", "X can't be greater than the
	// greatest toughness among creatures you control" (Blighted
	// Nightmare, S9-12): `demands_x` is set too, so the X prompt opens,
	// and the announced X is the number of -1/-1 counters, put on the
	// one creature named in `blight_ids` out of `blight_options`.
	// BlightXMax is that ceiling for the viewer right now, absent at 0
	// (X = 0 is then the only announcement, which puts nothing and may
	// name no creature). The server refuses a larger X.
	BlightX    bool `json:"blight_x,omitempty"`
	BlightXMax int  `json:"blight_x_max,omitempty"`
	// Waterbend is the CR 701.67 clause of a "Waterbend {N}:" cost
	// (#1310) — Aang, Swift Savior, Katara, Water Tribe's Hope — in
	// the SAME TapCostView shape a hand card's convoke / waterbend
	// ships as `tap_cost`, so the client's one picker serves both.
	// Absent for every ability without the clause.
	//
	//   - Options are the untapped artifacts and creatures the
	//     activator could tap right now, from the walk the engine
	//     validates against (game.WaterbendOptionsForEffect). The
	//     source is among them unless its cost also prints {T}.
	//   - Max is how many may be tapped: the waterbend's generic, capped
	//     by what the priced cost still charges. 0 with DemandsX set
	//     means "size it from the X you are about to announce"
	//     (Katara's "Waterbend {X}").
	//
	// OPTIONAL in both directions: tapping none pays the whole cost
	// with mana. The picks ride activate_ability as `waterbend_ids`.
	Waterbend *TapCostView `json:"waterbend,omitempty"`
	// TapOthersLabel / TapOthersOptions describe a "Tap another
	// untapped creature you control" cost component (#758's
	// TapOthersCost, wired to the wire by #759 for station, CR
	// 702.184a). Absent when the cost has no such component.
	//
	// TapOthersOptions is ReturnOptions one verb over: a
	// LegalTargetsView whose min and max are both the clause's count,
	// whose cards are the untapped permanents that could pay right
	// now, from the same walk the engine validates against
	// (game.TapOthersOptionsForEffect). The client reuses the
	// sacrifice picker with the verb "Tap" and sends the choice as
	// `tap_ids`.
	//
	// NOT a target list and NOT the {T} symbol: a hexproof creature
	// you control is on it (CR 601.2h), and so is one that arrived
	// this turn (CR 302.6). The source is left off when the clause
	// says "another" or when the ability also taps its source
	// (CR 118.3 — it will already be tapped).
	TapOthersLabel   string            `json:"tap_others_label,omitempty"`
	TapOthersOptions *LegalTargetsView `json:"tap_others_options,omitempty"`
	// TapOthersUntap marks the clause as "Untap N TAPPED creatures you
	// control" (#5669, Halo Fountain, game.TapOthersCost.Untap): the
	// same label, options and `tap_ids`, with the cards the TAPPED
	// permanents that could be untapped to pay, and the picker's verb
	// "Untap". A permanent that can't become untapped is left off
	// (CR 614.17b).
	//
	// TapOthersFreesSource is set when the ability also prints {T}, its
	// source is tapped, and the source is among the options: naming it
	// untaps it first and so pays the {T} (CR 601.2h, any order), so
	// the row is not "already tapped".
	TapOthersUntap       bool `json:"tap_others_untap,omitempty"`
	TapOthersFreesSource bool `json:"tap_others_frees_source,omitempty"`
	// CostBranches are the ways to pay an either/or part of the cost
	// (#4566, game.AbilityCost.Either): Bullseye, Death Dealer's
	// "Sacrifice an artifact or discard a nonland card". The client asks
	// which one first, then runs the chosen branch's picker exactly as it
	// would for a row printing that clause alone, and sends the index as
	// `cost_branch`. Absent for every other ability.
	CostBranches []AbilityCostBranchView `json:"cost_branches,omitempty"`
	// DemandsX marks an ability whose mana component contains {X}
	// (Helm of Obedience, Treasure Vault, Soothsaying). The client
	// opens its X picker before the targeting step and sends the
	// answer as `x_value` on the activate_ability payload; the
	// server validates it at announce and locks it onto the stack
	// item (CR 602.2b).
	//
	// Derived from ManaCost rather than declared, so the two can
	// never disagree — but shipped explicitly all the same, because
	// a client that had to re-parse the cost string to find out
	// would be a second parser of the same syntax.
	//
	// MinX is the floor the printed text puts on the announcement
	// ("X can't be 0" ships 1). Absent means the ordinary floor of
	// zero. XSlots is how many {X} tokens the cost carries — 2 for
	// Treasure Vault's "{X}{X}" — so the picker can show what a
	// given X actually costs without parsing.
	DemandsX bool `json:"demands_x,omitempty"`
	MinX     int  `json:"min_x,omitempty"`
	XSlots   int  `json:"x_slots,omitempty"`
	// PhyrexianSymbols is how many symbols in this ability's mana
	// component carry CR 107.4's "or 2 life" option — 1 for Birthing
	// Pod's "{1}{G/P}", 2 for Solphim's "{1}{R/P}{R/P}". The client
	// offers a stepper bounded by it and by the activator's life
	// total, and sends the answer as `phyrexian_life` (#917, #916).
	//
	// Derived from ManaCost rather than declared, exactly as
	// DemandsX is, and shipped explicitly for the same reason: a
	// client that re-parsed the cost string to find out would be a
	// second parser of the same syntax.
	PhyrexianSymbols int `json:"phyrexian_symbols,omitempty"`
	// PhyrexianGranted is how many of `phyrexian_symbols` are payable
	// with life only because the viewer controls a life-for-mana
	// grant — K'rrik's "for each {B} in a cost, you may pay 2 life"
	// (ADR 0131) — rather than because the cost prints a Phyrexian
	// symbol. Zero, and omitted, for every viewer without such a
	// permanent. The client uses it to ask about life only when mana
	// falls short and to label the always-available entry.
	PhyrexianGranted int `json:"phyrexian_granted,omitempty"`
	// TargetMode / LegalTargets mirror the cast-time targeting
	// fields for an ability that targets.
	TargetMode   string            `json:"target_mode,omitempty"`
	LegalTargets *LegalTargetsView `json:"legal_targets,omitempty"`
	// TargetChargedManaCosts is what the engine charges for the mana
	// component if the ability targets each legal target — keyed by
	// the target's ID (a card instance ID or a player ID), valued as
	// ChargedManaCost is (ParsedCost.String(), "" for free). #1296.
	//
	// Present only when the PRICE reads the target — Dragonfire
	// Blade's "Equip {4}. This ability costs {1} less to activate for
	// each color of the creature it targets" — and the ability has one
	// single-pick target clause and no modes, the shape every printed
	// card of that family has. ChargedManaCost stays the price with no
	// target chosen (the printed cost for such a reduction), so a
	// client that ignores this field still shows an honest upper
	// bound; one that reads it shows each candidate's price before the
	// click that commits the activation. Each entry is priced by the
	// same AbilityManaCostForTargetsForEffect the payment charges.
	TargetChargedManaCosts map[string]string `json:"target_charged_mana_costs,omitempty"`
	// Clauses is every clause of the ability's statement when it has
	// more than one; Modes is its CR 700.2 mode clause when it is
	// modal. Both absent for the ordinary ability. Added by #764.
	Clauses []LegalTargetsView `json:"clauses,omitempty"`
	Modes   *ModeSpecView      `json:"modes,omitempty"`
	// AnyPlayer marks the ability's own "Any player may activate this
	// ability" (CR 602.2, ADR 0106 §1 decision 5, #1793): every seat may
	// open this row on the permanent, not only its controller. Absent on
	// every other row.
	//
	// Every viewer's copy of such a row is stamped with THAT viewer as
	// the activator (stampAnyPlayerOffers): the costs, the condition,
	// the timing verdict and the price are the activator's (CR 602.1a,
	// CR 109.5). Whether the row is live for the viewer right now is
	// still the digest's answer (`legal_actions`), never the row's.
	AnyPlayer bool `json:"any_player,omitempty"`
	// OpponentsOnly is "Only your opponents may activate this ability"
	// (Clergy of the Holy Nimbus) and OwnerOnly is "Only this creature's
	// owner may activate this ability" (Personal Incarnation), ADR 0106
	// §1 amendment 2026-10-07, #1947. Absent on every other row. The
	// client reads them with the permanent's controller and owner to say
	// who the row is open to: the controller's own opponents-only row is
	// greyed, and a non-controller sees the rows open to it (they ride
	// the same per-seat copy as any_player rows).
	OpponentsOnly bool `json:"opponents_only,omitempty"`
	OwnerOnly     bool `json:"owner_only,omitempty"`
	// GrantorOnly is a granted row's "Only you may activate this ability"
	// (Martyrdom, ADR 0106 §1 amendment 2026-10-09, #1947) and Activator is
	// the one player who may: the "you" of the effect that granted it,
	// whoever controls the permanent now. The client opens the row to the
	// viewer only when viewer == activator; whether it is live is still the
	// digest's answer.
	GrantorOnly bool   `json:"grantor_only,omitempty"`
	Activator   string `json:"activator,omitempty"`
	// DefendingPlayerOnly is "Only the player this creature is attacking
	// may activate this ability" (Capricopian, #6170). The client opens
	// the row to the viewer only while the permanent's attacking_target is
	// the viewer's seat; whether it is live is still the digest's answer.
	DefendingPlayerOnly bool `json:"defending_player_only,omitempty"`
	// EnchantedControllerOnly is "Only the controller of the enchanted
	// creature may activate this ability" (Merseine; #5458, S82). The
	// row's `activator` names that controller now, as it names a granted
	// row's grantor, so the client opens the row to that seat alone.
	EnchantedControllerOnly bool `json:"enchanted_controller_only,omitempty"`
	// XValues is every X the activator may announce for an {X} the text
	// defines as one opponent's count (#5458, S82, CR 107.3c: Bargaining
	// Table's "X is the number of cards in an opponent's hand"). The
	// client's X picker offers these values only. Absent on every other
	// row.
	XValues []int `json:"x_values,omitempty"`
	// CycleTrigger is the card's own "when you cycle this card" trigger,
	// on the cycling row that sets it off (CR 702.29c, #8753). Bot data.
	CycleTrigger *CycleTriggerView `json:"cycle_trigger,omitempty"`
	// Equip marks a CR 702.6 equip ability (game.ActivatedAbility.Equip,
	// set by effects.EquipAbility and nothing else, #1208). Absent on
	// every other row. Bot data (#2449): an equip that moves an
	// Equipment between two of the seat's own creatures buys only what
	// the new host gains, and the policy cannot tell an equip from any
	// other "target creature you control" row without it. Public with
	// the row; the client does not read it.
	Equip bool `json:"equip,omitempty"`
	// Reconfigure marks either half of a reconfigure ability (#4321).
	// The attach half names a target; the unattach half names none.
	Reconfigure bool `json:"reconfigure,omitempty"`
	// UntapSelf marks a row whose whole effect is untapping its own
	// source (game.ActivatedAbility.UntapSelf, #2500): Basalt and Grim
	// Monolith. Absent on every other row. Bot data: with the source's
	// mana abilities on the same card view it tells a self-untap that
	// nets mana from one that only trades it. Public with the row; the
	// client does not read it.
	UntapSelf bool `json:"untap_self,omitempty"`
	// Purpose is what the row does, as the catalog declares it (ADR
	// 0126 §6, purpose_view.go): a loot's draw and discard, a sweep. On
	// an any-player row it is also what the row buys an activator who
	// does not control the permanent (ADR 0106 §1 decision 8): the cards
	// they draw and the life the permanent's controller loses, and a bot
	// never activates another player's row without one. Absent when the
	// card declares none. Public with the row.
	Purpose *PurposeView `json:"purpose,omitempty"`
	// LevelAdds is, on a Class's "{cost}: Level N" row (CR 716.2a), the
	// declared purposes of the triggered abilities level N turns on
	// (game.ClassLevelPurposesPtr, #7080): Gourmand's Talent's level 2
	// is a life_gain row that makes a 3/3 Raccoon. A gated ability is
	// not one of the permanent's rows until its level is reached, so
	// this is where the bot reads what the activation buys. Absent on
	// every other row and when the level's abilities declare nothing.
	// Public with the row.
	LevelAdds []PurposeView `json:"level_adds,omitempty"`
	// LevelAnthems is, on the same row, each declared anthem level N turns
	// on, with the creatures it would reach now (game.ClassLevelAnthems,
	// #7080): Paladin Class's level 2. Absent when it has none, and off
	// the battlefield. Public with the row.
	LevelAnthems []AnthemView `json:"level_anthems,omitempty"`
}

// CounterCostView describes the counter components of an ability's
// activation cost. ONE view for both ability kinds (#789): an
// activated ability and a mana ability embed it, because they carry
// the same game.CounterRemovalCost and the client renders them with
// the same picker.
//
// CounterCostN is the number removed and its presence marks the
// removal component; zero and absent for every ability without one.
//
//   - CounterCostKind is the printed kind ("loyalty", "charge");
//     empty means "a counter" of ANY kind, and the client asks for
//     the kind as well as the permanent. Empty WITH CounterCostAmong
//     is #943's last shape (Tekuthal): the kind is asked once per
//     permanent, which the option list below already answers —
//     nothing new is projected for it, because a row is a
//     (permanent, kind) pair and always was.
//   - CounterCostSelf is the "from this" form: the counters come off
//     the source, and no permanent is sent.
//   - CounterCostLabel is the "from" clause of the other and among
//     forms ("a planeswalker you control", "artifacts you control");
//     empty for the self form.
//   - CounterCostAmong is "from AMONG …" (#789): the N counters may
//     be split across any number of the listed permanents, and the
//     client sends a count per permanent in `counter_counts`. With
//     an empty CounterCostKind the kinds may differ too, and the
//     client sends `counter_kinds` beside them (#943).
//   - CounterCostVariable is "Remove X counters" / "any number"
//     (#789): the count is announced, CounterCostN is the FLOOR
//     rather than the amount, and CounterCostMax is the most the
//     payer could name right now — so the picker can bound its
//     stepper without a second round trip.
//   - CounterCostOptions is what could pay right now: permanents the
//     controller controls that match the clause (the source alone for
//     the self form) and hold enough counters, each with the kinds
//     that could pay — most counters first. Built from the
//     NON-targeting candidate walk, so a hexproof or shrouded
//     permanent of yours is offered: a cost does not target. Absent
//     when nothing can pay.
//   - CounterCostAdd / CounterCostAddKind are a cost that PUTS
//     counters on the source (Devoted Druid's -1/-1). Nothing is
//     chosen, so there is no option list; CounterAddBlocked is CR
//     118.3 saying the permanent can't have them, which is the one
//     reason such a cost is unpayable.
//
// The client sends the chosen permanents as `counter_source_ids`
// (omitted for the self form), the split as `counter_counts` (only
// for the among and variable forms) and, for the any-kind form, the
// chosen kind as `counter_kind` — or, when an any-kind among payment
// mixes kinds, one kind per permanent as `counter_kinds` (#943).
type CounterCostView struct {
	CounterCostN        int                     `json:"counter_cost_n,omitempty"`
	CounterCostKind     string                  `json:"counter_cost_kind,omitempty"`
	CounterCostSelf     bool                    `json:"counter_cost_self,omitempty"`
	CounterCostLabel    string                  `json:"counter_cost_label,omitempty"`
	CounterCostAmong    bool                    `json:"counter_cost_among,omitempty"`
	CounterCostVariable bool                    `json:"counter_cost_variable,omitempty"`
	CounterCostMax      int                     `json:"counter_cost_max,omitempty"`
	CounterCostOptions  []CounterCostOptionView `json:"counter_cost_options,omitempty"`
	CounterCostAdd      int                     `json:"counter_cost_add,omitempty"`
	CounterCostAddKind  string                  `json:"counter_cost_add_kind,omitempty"`
	CounterAddBlocked   bool                    `json:"counter_add_blocked,omitempty"`
}

// CounterCostOptionView is one permanent that could pay a "remove N
// counters" cost, and the counter kinds on it that could (#625).
type CounterCostOptionView struct {
	CardID string             `json:"card_id"`
	Kinds  []CounterKindCount `json:"kinds"`
}

// CounterKindCount is a counter kind and how many the permanent holds.
type CounterKindCount struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

type ManaAbilityView struct {
	// Index is the 0-based position in the card's ability list;
	// what the activate_mana_ability payload carries.
	Index int `json:"index"`
	// Ref is this row's stable name (ADR 0093 Decision 5): "own:<i>",
	// "land:<colour>" for a CR 305.6 intrinsic land ability, or
	// "grant:<bundle>:<i>:<n>" for a granted one. activate_mana_ability
	// sends it back beside `ability_index`. Always present.
	Ref string `json:"ref"`
	// GrantedBy names the object that granted this mana ability (ADR
	// 0093 Decision 8). Absent for the permanent's own and intrinsic
	// abilities. See ActivatedAbilityView.GrantedBy.
	GrantedBy *GrantedByView `json:"granted_by,omitempty"`
	// BorrowedFrom names the lender of a borrowed mana row (ADR 0155
	// Decision 10). See ActivatedAbilityView.BorrowedFrom.
	BorrowedFrom *GrantedByView `json:"borrowed_from,omitempty"`
	// Label is the human-readable menu entry ("Add {C}{C}",
	// "Add one mana of any color"). Empty falls back to the raw
	// Produced string on the client side.
	Label string `json:"label,omitempty"`
	// AnyPlayer marks the mana ability's own "Any player may activate
	// this ability" (Mana Cache; ADR 0106 §1 amendment 2026-10-16,
	// #1864), as ActivatedAbilityView.AnyPlayer marks a CR 602 row.
	// Every seat that does not control the permanent gets its own copy
	// of the row stamped with that seat as the activator
	// (stampAnyPlayerOffers): its condition, cost options and price.
	AnyPlayer bool `json:"any_player,omitempty"`
	// ChosenPlayer marks "Choose a player. That player adds one mana of
	// any color they choose." (Spectral Searchlight, #6101): the client
	// asks the activator for a player and sends it as
	// activate_mana_ability's `chosen_player`. With the activator chosen
	// the row is an ordinary colour pick (color_options apply); with
	// anyone else no colour is sent, and that player is asked a
	// mana_pick_for_player, or, for a printed output with nothing to
	// pick (Valleymaker's {G}{G}{G}, Victory Chimes' {C}), simply gets
	// the mana.
	ChosenPlayer bool `json:"chosen_player,omitempty"`
	// TapCost reflects the "{T}:" portion of the ability. Drives
	// the client's greying of the menu entry when the source is
	// tapped — or, for a creature source like Birds of Paradise,
	// summoning-sick (CardView.SummoningSick carries that).
	// SacrificeCost is a sacrifice-SELF cost (Treasure, Lotus
	// Petal); both went live in S21 sub-PR 1.
	TapCost       bool `json:"tap_cost,omitempty"`
	SacrificeCost bool `json:"sacrifice_cost,omitempty"`
	// UntapCost is the untap symbol {Q} (CR 107.6; #5458, S82) —
	// Pili-Pala's "{2}, {Q}: Add one mana of any color". The client
	// greys the row while the source is untapped.
	UntapCost bool `json:"untap_cost,omitempty"`
	// ExileSelf is the "Exile this card from your hand" component of
	// a mana ability that functions from a hand (#1228) — the Spirit
	// Guides, and the whole printed family. The same wire name
	// ActivatedAbilityView carries it under (#1221), so a client that
	// renders a cost chip renders one chip for both ability kinds.
	//
	// Advisory, like every other cost flag on this view: the server
	// validates the zone and pays the exile.
	ExileSelf bool `json:"exile_self,omitempty"`
	// SacrificesOther is set when the cost sacrifices another permanent
	// (Ashnod's Altar's "Sacrifice a creature", #6595). Read off the
	// catalog in every zone, so a card in hand says it too; the
	// battlefield's SacrificeLabel and SacrificeOptions below are the
	// legal picks, which need the board.
	SacrificesOther bool `json:"sacrifices_other,omitempty"`
	// SacrificeLabel / SacrificeOptions describe a sacrifice-ANOTHER
	// cost — Ashnod's Altar's "Sacrifice a creature" — exactly as
	// ActivatedAbilityView carries them, so the client reuses one
	// picker for both ability kinds. Absent when the cost has no
	// such component. Stamped by stampActivatedAbilities, which is
	// the pass that has the game handle to compute a legal set.
	SacrificeLabel   string            `json:"sacrifice_label,omitempty"`
	SacrificeOptions *LegalTargetsView `json:"sacrifice_options,omitempty"`
	// TapOthersLabel / TapOthersOptions are the mana-ability half of
	// #758's fixed-count TapOthers component — Springleaf Drum's
	// "Tap an untapped creature you control". Same wire names and
	// option shape as ActivatedAbilityView, so the client reuses the
	// Tap picker and sends the answer as activate_mana_ability.tap_ids.
	TapOthersLabel   string            `json:"tap_others_label,omitempty"`
	TapOthersOptions *LegalTargetsView `json:"tap_others_options,omitempty"`
	// TapOthersUntap marks the clause as the UNTAP form, as it does on
	// ActivatedAbilityView (#6208, game.TapOthersCost.Untap) — Benthic
	// Explorers' "{T}, Untap a tapped land an opponent controls". The
	// cards are then the TAPPED permanents that could be untapped to
	// pay, which for the one printed mana ability are an OPPONENT's, and
	// the picker's verb is "Untap". No TapOthersFreesSource twin: the
	// activator never controls the permanent, so the source is never
	// among the options.
	TapOthersUntap bool `json:"tap_others_untap,omitempty"`
	// ExilePermanentLabel / ExilePermanentOptions are the mana-ability
	// half of #1600's exile-a-permanent component — Food Chain's "Exile
	// a creature you control". Same wire names and option shape as
	// ActivatedAbilityView, so the client reuses the one picker and sends
	// the answer as activate_mana_ability.exile_permanent_ids.
	ExilePermanentLabel   string            `json:"exile_permanent_label,omitempty"`
	ExilePermanentOptions *LegalTargetsView `json:"exile_permanent_options,omitempty"`
	// LifeCost is a "Pay N life" component of the activation cost —
	// Mana Confluence's "{T}, Pay 1 life:". Advisory, exactly like
	// ActivatedAbilityView.LifeCost: the client renders the cost
	// chip, the server does the real CR 119.4 check. A damage RIDER
	// ("This land deals 1 damage to you") is not a cost and does not
	// appear here — it's part of the ability's Label.
	// Added in the S22 mana-ability-rider pass.
	LifeCost int `json:"life_cost,omitempty"`
	// EnergyCost is a "Pay N {E}" component (ADR 0129 §5, §8) — Aether
	// Hub's "{T}, Pay {E}:". Omitted at zero. When the controller is
	// short, CantActivate carries the engine's refusal ("Not enough
	// energy (have 0, need 1)").
	EnergyCost int `json:"energy_cost,omitempty"`
	// Exert is an "Exert this land" / "Exert this creature" component
	// (ADR 0130 §4): Arena of Glory, Oasis Ritualist. Always payable
	// (CR 701.43b). The auto-tapper never pays such a row on its own,
	// so the player activates it from this menu.
	Exert bool `json:"exert,omitempty"`
	// ManaCost is a mana component of the activation cost — the
	// Signet cycle's "{1}, {T}", Cabal Coffers' "{2}, {T}".
	// Advisory, like LifeCost: the client renders the cost chip, and
	// the server does the real check. An activation sent with
	// `auto_tap` (#2215; the client always sends it) pays what the
	// floating pool is missing by tapping the player's other sources;
	// without it the mana has to be floating already.
	// Added in the S32 mana-pipeline pass (#352).
	ManaCost string `json:"mana_cost,omitempty"`
	// PhyrexianSymbols / PhyrexianGranted are ActivatedAbilityView's
	// pair for a mana ability's mana component (ADR 0131 §2): how many
	// of its symbols the VIEWER could pay 2 life for — a printed {B/P},
	// or a {B} under K'rrik, Son of Yawgmoth — and how many of those
	// are the grant's. The client's "Pay life for {B}…" entry sends the
	// answer as `phyrexian_life`. Both omitted at zero. Stamped by
	// stampManaChargedCost, the pass with a game handle.
	PhyrexianSymbols int `json:"phyrexian_symbols,omitempty"`
	PhyrexianGranted int `json:"phyrexian_granted,omitempty"`
	// ChargedManaCost is ActivatedAbilityView.ChargedManaCost for a
	// mana ability (#1191, #1190): CR 605.1a makes a mana ability an
	// activated ability, so Boom Scholar's discount reaches Loot, the
	// Pathfinder's "{G}, {T}" exactly as it reaches a CR 602 ability,
	// and the row says so through the same field name, the same
	// pointer-for-a-real-empty-answer shape, and the same rule: equal
	// to ManaCost absent a modifier, what the client shows in place of
	// ManaCost with ManaCost itself as the tooltip when they differ,
	// and nil (never a bare "") when the printed cost could not be
	// priced at all. Stamped by stampManaChargedCost, the pass with a
	// game handle.
	ChargedManaCost *string `json:"charged_mana_cost,omitempty"`
	// CounterCostView is the counter half of the activation cost —
	// Vivid Creek's charge counter, Ramos's five +1/+1 counters,
	// Mage-Ring Network's "any number of storage counters" (#789).
	// The SAME embedded view an activated ability carries, so the
	// client's picker, its greyed-row reason and its payload builder
	// are each written once.
	CounterCostView
	// DiscardCostN / Label / Options describe a "Discard N cards"
	// cost component on a MANA ability (#1213) — Skirge Familiar's
	// "Discard a card: Add {B}". Exactly the three fields and exactly
	// the wire names ActivatedAbilityView carries them under, so the
	// client's discard picker is one component for both ability
	// kinds, and the chosen cards go back as `discard_ids` either
	// way. Absent for every other mana ability, which is all of them.
	DiscardCostN       int      `json:"discard_cost_n,omitempty"`
	DiscardCostLabel   string   `json:"discard_cost_label,omitempty"`
	DiscardCostOptions []string `json:"discard_cost_options,omitempty"`
	// ExileCostN / Label / Options describe an "Exile N cards from your
	// hand" cost component (#1283) — Cadaverous Bloom's "Exile a card
	// from your hand: Add {B}{B} or {G}{G}". The discard triple's shape
	// under its own names, because it is its own component: an exiled
	// card is not discarded (no discard event, nothing for madness to
	// see). The chosen cards go back as `exile_ids`, and the client
	// skips its picker when the options are exactly ExileCostN.
	// Absent for every other mana ability.
	//
	// ExileCostZone (#1297) is the pile the options are in — "hand" or
	// "graveyard" — so the picker resolves the ids out of the right
	// zone and says where they come from. Stamped with ExileCostN,
	// absent without it.
	ExileCostN       int      `json:"exile_cost_n,omitempty"`
	ExileCostLabel   string   `json:"exile_cost_label,omitempty"`
	ExileCostOptions []string `json:"exile_cost_options,omitempty"`
	ExileCostZone    string   `json:"exile_cost_zone,omitempty"`
	// ExileCostAnyNumber / ExileCostManaValueMin mark collect evidence N
	// as a mana ability's cost (CR 701.59a; Cryptex's "{T}, Collect
	// evidence 3: Add one mana of any color"): ExileCostN is absent, the
	// picker takes any number of ExileCostOptions, and the picks are
	// enough once their total mana value is ExileCostManaValueMin or
	// more. The same wire names ActivatedAbilityView carries for
	// Forensic Researcher's CR 602 row, so the client's picker is one
	// component for both ability kinds. The engine refuses a pick below
	// the floor. Absent for every other mana ability.
	ExileCostAnyNumber    bool `json:"exile_cost_any_number,omitempty"`
	ExileCostManaValueMin int  `json:"exile_cost_mana_value_min,omitempty"`
	// DemandsX marks a mana ability with X in its cost (#6125): Wizard's
	// Rockets' "{X}, {T}, Sacrifice this artifact: Add X mana in any
	// combination of colors", Springjack Pasture's "Sacrifice X Goats".
	// The client asks for X and sends it on activate_mana_ability as
	// `x_value`; for a sacrifice-X clause (`sacrifice_options.count_from_x`)
	// the number of permanents picked is the X. Absent for every other mana
	// ability.
	DemandsX bool `json:"demands_x,omitempty"`
	// RevealCostAnyNumber / Label / Options describe a mana ability's
	// "Reveal any number of <quality> cards from your hand" (#6085,
	// game.ManaAbilityShape.RevealCards) — Rosheen, Roaring Prophet. The
	// label and options carry the wire names ActivatedAbilityView's reveal
	// cost uses; the picker takes any number of the options, none
	// included, and the chosen cards go back on activate_mana_ability as
	// `reveal_ids`. The options are the controller's hand, so they are
	// stamped for the controller only. Absent for every other mana
	// ability.
	RevealCostAnyNumber bool     `json:"reveal_cost_any_number,omitempty"`
	RevealCostLabel     string   `json:"reveal_cost_label,omitempty"`
	RevealCostOptions   []string `json:"reveal_cost_options,omitempty"`
	// CostBranches are the ways to pay an either/or part of a mana
	// ability's cost (#5397, game.ManaAbilityShape.Either): forage,
	// Thornvault Forager's "{T}, Forage: Add two mana in any combination
	// of colors" — exile three cards from your graveyard, or sacrifice a
	// Food. The same wire name and shape ActivatedAbilityView carries,
	// so the client asks which branch first, runs that branch's picker,
	// and sends its index on activate_mana_ability as `cost_branch`.
	// Absent for every other mana ability.
	CostBranches []AbilityCostBranchView `json:"cost_branches,omitempty"`
	// ConditionUnmet is ActivatedAbilityView.ConditionUnmet for a
	// mana ability: true while the ability's "Activate only if …"
	// condition is false — Temple of the False God with four lands,
	// Mox Opal without metalcraft. Absent otherwise. Same closure the
	// engine gates on, evaluated for the controller and stamped by
	// stampActivatedAbilities (the pass with a game handle). Added
	// with #743 on the owner's decision to grey both kinds of row.
	ConditionUnmet bool `json:"condition_unmet,omitempty"`
	// Exhausted is ActivatedAbilityView.Exhausted for a mana ability
	// (#1183): an exhaust ability ("Activate each exhaust ability
	// only once") this object has already activated, so the engine
	// refuses it for the rest of this object's life. Loot, the
	// Pathfinder's "Exhaust — {G}, {T}: Add three mana of any one
	// color" is the one printed card.
	//
	// The SAME key and the same wire name the activated view uses, so
	// the client's row logic is one structural predicate for both
	// ability kinds and its ABILITY_EXHAUSTED string needed no
	// sibling. Absent for every other mana ability, which is all of
	// them.
	//
	// It is also the one greyed-row reason on a mana ability that the
	// AUTO-TAPPER honours: a spent exhaust source is not planned and
	// not counted as producible (CR 106.7), so the row being greyed
	// and the cast being priced agree.
	Exhausted bool `json:"exhausted,omitempty"`
	// AddsNoMana: this ability would add no mana at all right now,
	// so nothing offers it. Two causes. CR 903.4f (#844): its printed
	// text says "any color in your commander's color identity" and the
	// controller has no commander, or one whose colour identity is
	// colourless (Kozilek, Karn) — Command Tower taps for nothing.
	// ADR 0117 §5: its output is computed and computes to nothing now
	// (a power-0 Vivi Ornitier, a Selvala at greatest power 0, an
	// Exotic Orchard with nothing to copy). The client greys the row
	// with a generic reason, the same way it greys ConditionUnmet; the
	// server does not refuse the activation (CR 605.1a: the ability
	// exists, it just does nothing), it simply stops offering it.
	// Absent for every other ability. Stamped by stampManaIdentity,
	// the pass with a game handle.
	AddsNoMana bool `json:"adds_no_mana,omitempty"`
	// ColorOptions is, for each slot of this ability's output that
	// asks for a colour, the colours that pick would offer the
	// controller if the ability were activated now (#1443): one list
	// per PICKING slot, in output order. A painland's "{R|W}" ships
	// [["R","W"]], Birds of Paradise all five with the commander's
	// identity first (#843), Command Tower only the identity's colours
	// (CR 903.4f), a filter land's "{W|U}{W|U}" two lists. Absent for
	// an ability that picks nothing (a Forest, Sol Ring) and for one
	// that adds no mana (AddsNoMana).
	//
	// The SAME list the `mana_pick` prompt would carry, from the same
	// function (game.ManaAbilityColorOptions → manaPickOptions), so a
	// client that draws these at the card and sends the pick back as
	// `activate_mana_ability`'s `color` / `colors` offers exactly what
	// the server accepts, in the server's order. Stamped by
	// stampManaIdentity, the pass with a game handle.
	ColorOptions [][]string `json:"color_options,omitempty"`
	// DifferentColors marks an ability that adds "N mana of different
	// colors" (#2558, Firemind Vessel): its N lists in ColorOptions are
	// one per mana, and the answer must name N DIFFERENT colours — the
	// server refuses a repeated one with ErrIllegalManaColor before
	// anything is paid. A client offers only the answers whose colours
	// all differ. Absent for every other ability. Stamped by
	// stampManaIdentity, beside ColorOptions.
	DifferentColors bool `json:"different_colors,omitempty"`
	// CantActivate is ActivatedAbilityView.CantActivate for a mana
	// ability (#1210): the printed clause of a board-wide "can't be
	// activated" static that refuses this one. Cursed Totem's
	// "activated abilities of creatures can't be activated" does not
	// exempt mana abilities and reaches this row; Pithing Needle's
	// does exempt them and never will. Absent for every other mana
	// ability, which is all of them.
	//
	// The SAME key and the same wire name the activated view uses, so
	// the client's greyed-row logic is one structural predicate for
	// both ability kinds. Stamped by stampManaConditions, the pass
	// with a game handle.
	CantActivate string `json:"cant_activate,omitempty"`
	// Restrictions are the "spend this mana only on …" tags the
	// produced tokens will carry — Ancient Ziggurat, Eldrazi
	// Temple, the coloured half of Delighted Halfling. Present so
	// the client can warn before a player floats mana they cannot
	// spend on what they were about to cast. Purely informational;
	// enforcement is server-side, in the pool solver.
	// Added in the S32 mana-pipeline pass (#352).
	Restrictions []string `json:"restrictions,omitempty"`
	// Produced is the raw production string ("{C}{C}",
	// "{W|U|B|R|G}"). Lets the client render the produced-mana
	// pills alongside the activation button even when Label is
	// empty. EMPTY for a derived or scaled ability (Exotic Orchard,
	// Cabal Coffers), whose output only exists once computed at
	// activation — those carry the description in Label instead.
	Produced string `json:"produced,omitempty"`
	// TriggerAdds is the mana tapping the permanent for this ability now
	// would ALSO add through triggered mana abilities (CR 605.1b), in
	// Produced's grammar: "{B}" for a Swamp under Crypt Ghast, "{G}" for
	// a Forest under Mirari's Wake, "{G}{G}" under two Wild Growths
	// (#4770, ADR 0074's amendment of 2026-10-30, owner decision 2).
	// Produced stays what CR 106.7 says the ability "could produce",
	// which never includes it.
	//
	// The auto-tap planner's own judge answers it, priced through the
	// CR 106.12b window as the planner prices it, so it is what auto-pay
	// counts. Absent when no trigger would fire, for an ability that does
	// not tap, and when the extra mana depends on the colour picked
	// (Mirari's Wake on a dual land) or the picks are past the planner's
	// cap. Describes the board as it is now: a trigger cast later this
	// turn shows in the next view. Stamped by stampManaTriggerAdds, the
	// pass with a game handle.
	TriggerAdds string `json:"trigger_adds,omitempty"`
	// ProducesNow is, for a row whose output is computed (Produced is
	// empty: Gaea's Cradle, Cabal Coffers, the Tron lands), the mana
	// activating it now would add, in Produced's grammar: "{C}{C}{C}"
	// for an Urza's Tower beside a Mine and a Power-Plant, "{C}" without
	// them (#7249). On a library search's option it is what the row
	// would add once the card entered under the searcher's control, and
	// it is sent there only for a row whose computation reads the board
	// alone (the catalog's ProducedReadsBoard, or a row that asks other
	// permanents what they could produce: Reflecting Pool, #7612). Absent for a fixed
	// output, which Produced already says, and for a row that adds
	// nothing now (AddsNoMana). Describes the board as it is now.
	// Stamped by stampManaIdentity, the pass with a game handle.
	ProducesNow string `json:"produces_now,omitempty"`
	// AutoTapSkips marks a row the auto-tapper never plans, whatever the
	// board and the payment (#8121, game.AutoTapNeverPlansRow, the test the
	// tapper itself makes): a rider it cannot read (Hourglass of the Lost's
	// "{T}: Add {W}. Put a time counter on this artifact.") or a cost or an
	// output that asks the player something (Ashnod's Altar, Spectral
	// Searchlight, an exert). The row can still be activated by hand. The
	// cast gate and auto-pay count no mana from it. Absent does not promise
	// a plan: the other fields say what the board rules out now. From the
	// catalog's row alone, in every zone the row is published in.
	AutoTapSkips bool `json:"auto_tap_skips,omitempty"`
}

// TurnView is the wire representation of the turn cursor. PriorityHolder
// is the seat index that currently holds priority within the step
// (S07+); it equals ActiveSeat at every step boundary and rotates on
// pass_priority.
type TurnView struct {
	Seq            int    `json:"seq"`
	Number         int    `json:"number"`
	ActiveSeat     int    `json:"active_seat"`
	PriorityHolder int    `json:"priority_holder"`
	Phase          string `json:"phase"`
	Step           string `json:"step"`
	// Extra marks an extra turn (CR 500.7, ADR 0059 Decision 11).
	// Number stays the round, so the board shows the same "T3" with an
	// "Extra turn" mark rather than a new number (owner decision 1).
	Extra bool `json:"extra,omitempty"`
	// ExtraTurns lists the seat indices of queued extra turns in the
	// order they will be taken, next first. A queued turn of a player
	// who has left is omitted: it will not begin (CR 800.4k). Public
	// information — the spell that queued it was public.
	ExtraTurns []int `json:"extra_turns,omitempty"`
	// NextSeat is the seat index whose turn begins after this one, as far
	// as the records can say (ADR 0188 Decision 9, #3566): the queued
	// extra turns from the top, then normal rotation from the seat whose
	// normal turn this follows, passing a seat that has left and spending
	// each seat's skip charges. A pointer, because seat 0 is a real answer
	// that omitempty would drop. Absent when the game is not in play. It
	// cannot see a replacement skip (Trouble in Pairs, Ugin's Nexus),
	// which is decided as the turn would begin. Public.
	NextSeat *int `json:"next_seat,omitempty"`
	// TurnOrderReversed is true while the game's turn order runs the
	// other way round the table ("reverse the game's turn order", Aeon
	// Engine, #6223). Absent is the default order. Public.
	TurnOrderReversed bool `json:"turn_order_reversed,omitempty"`
	// ActiveTeam is the active team (CR 805.4a, ADR 0248 §6): the team of
	// the active seat at a Two-Headed Giant table, omitted at a table
	// without teams. Public.
	ActiveTeam int `json:"active_team,omitempty"`
	// PassHint is what the viewer's own next pass hands over (#3826):
	// "ends_turn" when it is the viewer's turn and no later step of it
	// grants priority, "your_turn_next" when it is another player's turn,
	// none of its remaining steps grants priority and the next turn is
	// the viewer's. Empty (and omitted) for a routine pass, when the
	// viewer does not hold priority, or when the stack is not empty.
	// Per viewer, stamped by FilterViewFor from the plan and next_seat.
	// It ignores the viewer's own auto-pass and stops, which live on the
	// client. See pass_hint.go.
	PassHint string `json:"pass_hint,omitempty"`
	// BetweenTurns is set while the turn change waits on a
	// "turn_skip_order" question (ADR 0188 Decision 12): the old turn
	// is over, the next has not begun, and the cursor still shows the
	// old turn's step with nobody holding priority. Public.
	BetweenTurns bool `json:"between_turns,omitempty"`
	// PhaseID identifies the phase in progress within this turn (ADR
	// 0059 Decision 11): the template's phases are 1..5, and a phase an
	// effect added (Relentless Assault's combat) gets the next id. Two
	// combats in one turn have two ids.
	PhaseID int `json:"phase_id,omitempty"`
	// PhaseOrdinal is the nth phase of its family this turn: 2 in the
	// second combat, 3 in the third main phase. Precombat and
	// postcombat main are one family (CR 505.1b).
	PhaseOrdinal int `json:"phase_ordinal,omitempty"`
	// Upcoming is the rest of this turn's plan, in order — every step
	// still to come, with the phase it belongs to, including phases and
	// steps effects have added. Empty at cleanup. Public: the turn's
	// structure is public information. `first_strike_damage` is listed
	// in every combat and walked through when no combatant has first or
	// double strike as it would begin (#717). `last_strike_damage`
	// (S8-17) is listed only in a combat that has it: it is added after
	// the regular step as the first combat damage step begins.
	Upcoming []PlannedStepView `json:"upcoming,omitempty"`
	// BlockDecisionSeats lists the seat indices that owe a
	// declare-blockers decision right now — under attack, with at
	// least one creature that could legally block one of the
	// attackers (CR 509.1a / 509.1b). Empty and omitted outside the
	// declare_blockers step.
	//
	// #328: blocking is a turn-based action, not a response, so the
	// client's "does this player have a legal response?" auto-pass
	// predicate could never see it and happily passed the defending
	// player's one chance to block. This field is what the client
	// consults to refuse to auto-pass the window. Public
	// information — attackers and untapped creatures are both on the
	// board — so it survives per-viewer filtering unredacted.
	//
	// #1279: a seat drops out of it once its block declaration is
	// COMPLETE — it passed, sent finish_blocks, or had no legal block
	// as the step began — even while it still has a creature that
	// could block. It lists the defenders still deciding who have
	// something to decide.
	BlockDecisionSeats []int `json:"block_decision_seats,omitempty"`
	// BlockPendingSeats / BlocksDeclaredSeats are where each DEFENDING
	// player's CR 509.1 block declaration stands (#1279, ADR 0045
	// Decision 38): pending — not finished yet — or declared, with or
	// without blocks. A defending seat is in exactly one of the two; a
	// seat nothing is attacking is in neither. Both are empty and
	// omitted outside the declare_blockers step.
	//
	// This is the distinction an empty set of blockers cannot carry:
	// "has not declared yet" and "declared no blocks" look the same on
	// the battlefield. The client's "Done blocking" / "No blocks"
	// control (finish_blocks) shows while the viewer's seat is in
	// BlockPendingSeats. Public information, like BlockDecisionSeats.
	BlockPendingSeats   []int `json:"block_pending_seats,omitempty"`
	BlocksDeclaredSeats []int `json:"blocks_declared_seats,omitempty"`
	// BlockTaxes is the CR 509.1d block tax on each defender still
	// declaring (ADR 0221, #5375) — Archangel of Tithes attacking. One
	// row per pending seat whose blocks would cost anything; omitted
	// at every table with no block tax. Public: the clauses and the
	// staged blocks are on the board. The client shows it on block
	// staging and pays it with finish_blocks' `auto_tap`; it never
	// re-derives the price.
	BlockTaxes []BlockTaxView `json:"block_taxes,omitempty"`
	// AttackTargets is the set of things the ACTIVE player's
	// creatures may be declared against right now (CR 506.2,
	// 508.1d) — the other seated players, the planeswalkers they do
	// not control, and the battles they do not protect. Present only
	// during the declare_attackers step, and only then because that
	// is the only step where it means anything.
	//
	// On the turn cursor rather than on each attacking creature: the
	// set is a property of the ATTACKING PLAYER, not of the creature
	// (summoning sickness, defender and tapped state gate the
	// creature separately), so hanging it off every card would be the
	// same list repeated once per attacker.
	//
	// Public information — every seat and every planeswalker on the
	// board is already visible — so it survives the per-viewer filter
	// unredacted. Added in S27.
	AttackTargets []AttackTargetView `json:"attack_targets,omitempty"`
	// TeamAttackDeclared is set in declare_attackers at a table with shared
	// team turns once the active team's combined attack is declared (CR
	// 805.10b, #9438): neither teammate may change it, and the active seat
	// has priority over it next. Absent at any other table. Public.
	TeamAttackDeclared bool `json:"team_attack_declared,omitempty"`
}

// BlockTaxView is one pending defender's CR 509.1d block tax (ADR
// 0221): what finishing the declaration would charge for the blocks
// staged now, and the clauses that tax this seat's blocks.
type BlockTaxView struct {
	// Seat is the defender's seat index.
	Seat int `json:"seat"`
	// Cost is the price of the blocks staged now, concatenated per
	// blocking creature ("{1}{1}"); "" with nothing taxed staged. What
	// finish_blocks will charge.
	Cost string `json:"cost,omitempty"`
	// Each is what one more blocking creature adds when every one of
	// this seat's creatures would pay the same ("{1}" under Archangel
	// of Tithes); omitted when they differ, and the block moves'
	// MoveCost.Mana is the per-creature answer then.
	Each string `json:"each,omitempty"`
	// Labels are the printed clauses that tax this seat's blocks, one
	// per clause, for the hint.
	Labels []string `json:"labels"`
	// Life is the life the blocks staged now cost (#6191, Heat Wave's
	// "pays 1 life for each blocking creature"); 0 with none.
	Life int `json:"life,omitempty"`
}

// viewOfBlockTaxes is TurnView.BlockTaxes. Caller holds g's lock.
func viewOfBlockTaxes(g *game.Game, pending []int) []BlockTaxView {
	if len(pending) == 0 || game.CatalogBlockTaxes == nil {
		return nil
	}
	var out []BlockTaxView
	for _, idx := range pending {
		if idx < 0 || idx >= len(g.Seats) || g.Seats[idx] == nil {
			continue
		}
		seat := g.Seats[idx].ID
		staged := g.PriceBlockDeclarationForEffect(seat)
		row := BlockTaxView{Seat: idx, Cost: staged.Cost, Life: staged.Life}
		seen := map[string]bool{}
		addLabels := func(lines []game.BlockTaxLine) {
			for _, l := range lines {
				if !seen[l.Label] {
					seen[l.Label] = true
					row.Labels = append(row.Labels, l.Label)
				}
			}
		}
		addLabels(staged.Lines)
		// #6191: a tax that reads the attacker blocked (Hipparion,
		// Heat Wave) shows only against an attacker, so each creature is
		// also priced against every attacking creature for the hint.
		var attackers []uuid.UUID
		for i := range g.Battlefield.Cards {
			if a := &g.Battlefield.Cards[i]; a.AttackingTarget != uuid.Nil {
				attackers = append(attackers, a.InstanceID)
			}
		}
		each, uniform := "", true
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != seat || !c.IsCreature() || (c.Tapped && c.BlockingTarget == uuid.Nil) {
				continue
			}
			price := g.PriceBlockersForEffect([]uuid.UUID{c.InstanceID})
			if each == "" && uniform {
				each = price.Cost
			} else if price.Cost != each {
				uniform = false
			}
			addLabels(price.Lines)
			for _, a := range attackers {
				addLabels(g.PriceBlockAdditionForEffect(seat, []game.BlockDeclaration{{Blocker: c.InstanceID, Attacker: a}}).Lines)
			}
		}
		if len(row.Labels) == 0 {
			continue
		}
		if uniform {
			row.Each = each
		}
		out = append(out, row)
	}
	return out
}

// AttackTargetView is one legal attack target: what it is, and the id
// to send in declare_attacker's `target`. Kind is "player",
// "planeswalker" or "battle"; ID is a seat id for a player and an
// instance id for a permanent. Added in S27.
// CombatCostDemandView is one NON-MANA cost to attack or block as the
// dock needs it (#6190, CR 508.1h / 509.1d): the clause as printed,
// which picker to open, how many permanents it asks for, and the
// candidates that could pay it. The client re-derives none of it
// (ADR 0045 §6) and sends the chosen ids back as `sacrifice_ids`,
// `tap_ids` or `return_ids` on the declaration.
type CombatCostDemandView struct {
	// Kind is "sacrifice", "tap" or "return": which picker to open and
	// which id list to send the answer in.
	Kind string `json:"kind"`

	// Clause is the cost as the card prints it, without the verb — "a
	// land", "two Islands", "an untapped creature you control" — and
	// Source the permanent that charges it.
	Clause string `json:"clause,omitempty"`
	Source string `json:"source,omitempty"`

	// Count is how many permanents must be named, and Candidates the
	// ones on the battlefield that could pay, in battlefield order. A
	// demand with fewer candidates than Count cannot be paid, and the
	// declaration is refused rather than offered.
	Count      int      `json:"count"`
	Candidates []string `json:"candidates,omitempty"`
}

type AttackTargetView struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`

	// Tax is what ONE creature pays to attack this target under
	// CR 508.1h — "{2}" against a seat with Propaganda out, "{2}{2}"
	// against one with Propaganda and Ghostly Prison, "" when
	// attacking it is free. ADR 0080 (#1063).
	//
	// Priced by the engine for the ACTIVE seat, per creature, so the
	// client labels the control without re-deriving a rule — #429's
	// line, the one ADR 0045 §6 repeats: nothing in the client
	// re-derives who can attack, and nothing here re-derives what it
	// costs. A declaration's real price is this once per attacking
	// creature, concatenated.
	//
	// It is a per-target flat rate, which is exactly what every
	// printed card in the family charges. A hypothetical tax that
	// priced one creature differently from another would make this
	// field a lie, and the enumerator's per-move MoveCost.Mana — which
	// IS per creature — is the honest reading for a client that needs
	// one. The field would go then, rather than grow a caveat.
	Tax string `json:"tax,omitempty"`

	// TaxLife is the life ONE creature pays to attack this target
	// (#5869): 2 against a seat under Sivitri, Dragon Master's +1. A
	// declaration of n attackers pays n times as much, after Tax's mana,
	// and only from a life total at least that large (CR 119.4). Absent
	// when attacking it costs no life.
	TaxLife int `json:"tax_life,omitempty"`

	// TaxPhyrexian is how many symbols in ONE creature's `tax` carry
	// CR 107.4f's "or 2 life" option — 1 for Norn's Annex's {W/P}. A
	// declaration of n attackers at this target prints n times as many
	// (the tax is concatenated once per attacker), and the attack dock
	// offers a stepper bounded by that count and by the attacker's life
	// total, sent as `phyrexian_life` on declare_attackers (#4198).
	//
	// Shipped as a count for the reason `phyrexian_symbols` is on a
	// card: a client that read the `tax` string for it would be a
	// second parser of the mana-cost syntax. Counted as the active seat
	// will pay it, so a symbol K'rrik makes payable with life is in it
	// and in TaxPhyrexianGranted.
	TaxPhyrexian int `json:"tax_phyrexian,omitempty"`
	// TaxPhyrexianGranted is how many of `tax_phyrexian` are payable
	// with life only because the active seat controls a life-for-mana
	// grant (ADR 0131), not because the tax prints a Phyrexian symbol.
	// The dock asks about the printed ones up front and the granted
	// ones only once the tax is refused, as a cast does.
	TaxPhyrexianGranted int `json:"tax_phyrexian_granted,omitempty"`

	// AttackLimit is how many MORE creatures may be declared attacking
	// this target this combat under a CR 508.1c count limit — Silent
	// Arbiter's "no more than one creature can attack each combat",
	// Crawlspace's "no more than two creatures can attack you each
	// combat" — after the creatures already attacking. Nil (absent)
	// when no limit counts an attack on this target; 0 is a real
	// answer (the limit is used up). #1533, ADR 0045 Decision 46.
	//
	// The engine's number (game.AttackLimitRoomForEffect), the smallest
	// allowance among every limit that counts this target, so the
	// client's "attack with all" picker caps its selection without
	// re-deriving a rule (ADR 0045 §6). A pointer, not a bare int,
	// because omitempty would otherwise drop the 0.
	AttackLimit *int `json:"attack_limit,omitempty"`
}

// ViewOfGameFor builds a per-viewer wire snapshot. Same shape as
// ViewOfGame, plus per-card S13.5 KnownBy redaction:
//   - Every card in every zone has its KnownByYou flag set per the
//     viewer's KnownBy membership.
//   - Cards the viewer doesn't know have their printed
//     characteristics (name / type_line / scryfall_id / power /
//     toughness / counters / commander flag) zeroed out so the
//     wire doesn't leak identity. The instance ID, zone, owner,
//     controller, tapped state, position, face-down flag, and
//     damage_marked stay intact so the engine state is still
//     observable.
//   - Opponent hand + library are still rendered as backs by the
//     S04 zone-default heuristic (HandHasFilteredContents) — but
//     with KnownBy in place, individual hand cards revealed via
//     Thoughtseize-style effects will surface their characteristics
//     to the knowing viewer once the hand-zone filter is taught
//     to honour KnownBy. For S13.5 sub-PR 1, library + hand
//     redaction stays zone-wide; per-card knowledge of opponent
//     hand cards (the Thoughtseize case) lands as a follow-up.
//
// `viewerID` is the player UUID string; pass empty string for an
// admin / spectator session that sees everything (KnownByYou = true
// on every card). Added in S13.5.
func ViewOfGameFor(g *game.Game, viewerID string) GameView {
	view := ViewOfGame(g)
	return FilterViewFor(view, viewerID)
}

// ViewOfGame builds a wire snapshot from a game.Game. It acquires a
// read lock on the game via ReadSnapshot and reads every field it
// needs in one consistent pass. Safe to call from any goroutine.
func ViewOfGame(g *game.Game) GameView {
	var view GameView
	g.ReadSnapshot(func() { view = viewOfGameLocked(g) })
	return view
}

// ViewOfGameSince is ViewOfGame for a caller that keeps the last view it
// built (#3615): have says it has one, built at write generation gen of
// this same game. When g has not been written since, and its view does
// not read the wall clock (game.ViewTimeDependentLocked), nothing is
// built and built is false: the kept view is still this instant's.
// Otherwise view is a fresh build. cur is the generation view describes.
//
// A kept view is shared by everyone it is handed to, which is safe only
// because a GameView is read-only once built (see StampHostOnLog, which
// copies before it writes, and FilterViewFor, which builds new zones).
func ViewOfGameSince(g *game.Game, gen uint64, have bool) (view GameView, cur uint64, built bool) {
	g.ReadSnapshotGen(func(now uint64) {
		cur = now
		if have && now == gen && !g.ViewTimeDependentLocked() {
			return
		}
		view, built = viewOfGameLocked(g), true
	})
	return view, cur, built
}

// viewOfGameLocked is ViewOfGame's projection. Caller holds g's read lock
// with the layers current (Game.ReadSnapshot).
func viewOfGameLocked(g *game.Game) GameView {
	var view GameView
	func() {
		// #3823: one memo of the seat IDs' strings for every card of
		// the frame, whose owner, controller and knowers are all seats.
		ids := newIDStrings(g.Seats)
		view = GameView{
			ID: g.ID.String(),
			// ADR 0222 §3: a table between two games of a match is in
			// play on the wire, as it is to the lobby; match.sideboarding
			// says where it is.
			State:       string(wireState(g.State)),
			Seats:       viewOfSeats(g, g.Seats, ids),
			Battlefield: viewOfZone(g.Battlefield, ids),
			Stack:       viewOfZone(g.Stack, ids),
			Exile:       viewOfZone(g.Exile, ids),
			PhasedOut:   viewOfZone(g.PhasedOut, ids),
			Turn: TurnView{
				Seq:               g.Turn.Seq,
				Number:            g.Turn.Round,
				ActiveSeat:        g.Turn.ActiveSeat,
				PriorityHolder:    g.Turn.PriorityHolder,
				Phase:             string(g.Turn.Phase),
				Step:              string(g.Turn.Step),
				Extra:             g.Turn.Extra,
				ExtraTurns:        viewOfExtraTurns(g),
				NextSeat:          viewOfNextSeat(g),
				TurnOrderReversed: g.TurnOrderReversedForEffect(),
				ActiveTeam:        activeTeamOf(g),
				BetweenTurns:      g.TurnChangePending,
				PhaseID:           g.Turn.PhaseID,
				PhaseOrdinal:      g.Turn.PhaseOrdinal,
				Upcoming:          viewOfUpcoming(g),
				// #328: who still owes a block declaration. Read
				// surface takes the lock we already hold and the
				// layers ReadSnapshot just refreshed.
				BlockDecisionSeats: g.SeatsOwingBlockDecisionLocked(),
			},
			MulligansOpen:         g.MulligansOpen,
			Monarch:               uuidStringOrEmpty(g.Monarch),
			Initiative:            uuidStringOrEmpty(g.Initiative),
			DayNight:              string(g.DayNight.Designation),
			Promises:              viewOfPromises(g.Promises),
			Vote:                  viewOfVote(g.Vote),
			UndoLimit:             g.Settings.UndoLimit,
			Settings:              viewOfTableSettings(g.Settings),
			StartingSeat:          g.StartingSeat,
			OpeningRoll:           viewOfOpeningRoll(g.OpeningRoll),
			Planechase:            viewOfPlanechase(g, ids),
			Archenemy:             viewOfArchenemy(g),
			Teams:                 viewOfTeams(g),
			Match:                 viewOfMatch(g, ids),
			NoCommanders:          !g.HasCommanderLocked(),
			StackItems:            viewOfStackItemsInStackOrder(g),
			PendingTriggers:       viewOfStackItemSlice(g, pendingTriggersInAPNAPOrder(g)),
			DelayedTriggers:       viewOfDelayedTriggers(g),
			SplitSecondActive:     g.SplitSecondActive,
			DamageCantBePrevented: g.DamageCantBePreventedThisTurnLabels(),
			ExileIfCreaturesDie:   g.ExileIfCreaturesWouldDieThisTurnLabels(),
			DamageShields:         g.DamageShieldLabels(),
			PlayerShields:         viewOfPlayerShields(g.PlayerDamageShields()),
			DamageMultipliers:     g.DamageMultiplierLines(),
			DamageRedirections:    g.DamageRedirectionLines(),
			AttackDirections:      viewOfAttackDirections(g.AttackDirectionsInForceForView()),
			GraveyardTargetBans:   graveyardTargetBanLines(g),
			DiscardPending:        viewOfDiscardPending(g.DiscardPending),
			PendingChoices:        viewOfPendingChoices(g),
			TriggerTurns:          viewOfTriggerTurns(g),
			PlayerControls:        viewOfPlayerControls(g),
			LoopNotice:            viewOfLoopNotice(g.LoopNotice),
			LoopRecording:         viewOfLoopRecording(g),
			LoopCycle:             viewOfLoopCycle(g),
		}
		// #1279: where each defender's block declaration stands.
		view.Turn.BlockPendingSeats, view.Turn.BlocksDeclaredSeats = g.BlockDeclarationSeatsLocked()
		// ADR 0221: the block tax on each defender still declaring.
		view.Turn.BlockTaxes = viewOfBlockTaxes(g, view.Turn.BlockPendingSeats)
		// ADR 0066. Asked ONCE per frame and threaded down, not per
		// seat and not per card: the answer is "nobody may play this"
		// in almost every game, it costs a walk of the battlefield,
		// and a bot's decision loop pays for every frame it builds.
		anyGrant := g.AnyCastPermissionsForEffect()
		stampExiledWith(&view.Exile, g)
		stampLegalTargets(g, view.Seats, anyGrant)
		if anyGrant {
			// #3955: the cards a seat owns outside the game that a
			// permission lets it cast or play.
			stampOutsideCasts(g, view.Seats)
			// Exile has no owner, so no seat's answer is the public
			// one and every holder is filed per seat (uuid.Nil skips
			// nobody).
			stampGrantedPermissions(g, view.Seats, &view.Exile, g.Exile, uuid.Nil, 0)
			for si := range view.Seats {
				id := mustParseSeatID(view.Seats[si].ID)
				seat := g.PlayerByIDForEffect(id)
				if seat == nil {
					continue
				}
				// The pile's OWNER is skipped in both: their own cast
				// out of their own graveyard or library is the public
				// answer stampLegalTargets has already stamped.
				stampGrantedPermissions(g, view.Seats, &view.Seats[si].Graveyard, seat.Graveyard, id, 0)
				// CR 401.5: a library is a cast surface for exactly
				// one card, its top, which is the LAST element.
				stampGrantedPermissions(g, view.Seats, &view.Seats[si].Library, seat.Library,
					id, len(view.Seats[si].Library.Cards)-1)
				// #5922: and a hand, for a standing rule over another
				// seat's (Sen Triplets). The owner's own cast is the
				// ordinary one stampLegalTargets stamped.
				stampGrantedPermissions(g, view.Seats, &view.Seats[si].Hand, seat.Hand, id, 0)
			}
		}
		stampLibraryTop(g, view.Seats)
		stampHandRevealed(view.Seats)
		stampHandCardsRevealed(g, view.Seats)
		stampFaceDownLooks(g, &view.Battlefield)
		stampBattlefieldCasts(g, &view.Battlefield)
		stampDiscardByOpponent(g, view.Seats)
		stampHandLandProducesNow(g, view.Seats)
		stampHandGrantedMana(g, view.Seats)
		stampActivatedAbilities(g, &view.Battlefield)
		stampZoneAbilities(g, view.Seats, &view.Exile)
		stampStackAbilities(g, &view.Stack)
		stampCombatTargets(g, &view)
		stampNoUntap(g, &view.Battlefield)
		stampDeathMarks(g, &view.Battlefield)
		stampHostLostGrants(g, &view.Battlefield)
		stampUmbraArmor(g, &view.Battlefield)
		stampCombatDamageLimits(g, &view.Battlefield)
		stampLandTypeEffects(g, &view.Battlefield)
		stampAnthems(g, &view.Battlefield)
		stampHandAnthems(g, view.Seats)
		stampKeywordGrants(g, &view.Battlefield)
		stampBlockerBars(g, &view.Battlefield)
		stampAttackerBars(g, &view.Battlefield)
		stampDefenderRefusals(g, &view.Battlefield)
		stampCombatCosts(g, &view.Battlefield)
		stampCrewedAndSaddledBy(g, &view.Battlefield)
		// #6689: after every zone's ability rows are stamped, which the
		// suggestion reads.
		stampTriggerOrderSuggestions(&view)
		view.legalBySeat, view.legalActionsBySeat, view.legalTruncatedBySeat, view.controlledLegalActionsBySeat, view.legalPromptCutsBySeat = enumerateLegalMoves(g)
		// ADR 0167 §8: public, the turn-long controls still waiting.
		view.ScheduledPlayerControls = viewOfScheduledPlayerControls(g)
		// #4154: public, who chooses the attackers and blockers.
		view.DeclarationControls = viewOfDeclarationControls(g)
		view.AttackHandoff = viewOfAttackHandoff(g)
		// S31 sub-PR 0: the public log resolves card names and knower
		// sets out of the view that was just assembled, so it must run
		// last — and inside the same read lock, so the log and the
		// board it describes come from one consistent read.
		view.Log = publicLogOf(g, &view)
		// S22: the reveal window resolves printed identity out of the
		// same assembled view, for the same reason and under the same
		// lock. Unlike the log it needs no knower sets — see
		// reveal_frame.go.
		view.Reveals = publicRevealsOf(g, &view)
		// ADR 0057: the result, resolved out of the same assembled
		// view the log names its cards from.
		// ADR 0222 §3: between two games of a match the outcome on the
		// engine is the finished game's, not the table's; it is in
		// match.games, and the table has no outcome yet.
		if g.State != game.StateBetweenGames {
			view.Outcome = viewOfOutcome(g.Outcome, &view)
		}
	}()
	return view
}

// wireState is the state the wire names: a table between two games of
// a match is "active".
func wireState(s game.State) game.State {
	if s == game.StateBetweenGames {
		return game.StateActive
	}
	return s
}

// enumerateLegalMoves runs the legal-move enumerator once per seat
// and returns the result keyed by player UUID string. Runs under the
// read lock ViewOfGame already holds, hence EnumerateLocked.
//
// Every seat, not just the one holding priority, and deliberately so:
// "who owes a decision right now" is a question the enumerator
// already answers — a seat with neither priority nor a pending choice
// nor a combat declaration gets an empty list and costs two map
// lookups to find that out. Re-deriving the predicate here would be
// a second copy of the rule, and the one case it would get wrong is
// the expensive one: a defender declaring blockers holds no priority
// (the active player still does), and blocking is the window a
// client must never be left guessing about (#328).
//
// The second map is ADR 0105's digest of each seat's list. It is
// folded from the UNCAPPED enumeration, before capLegalMoves, which is
// the whole reason it is built here rather than from the wire list:
// one enumeration, two projections of it.
//
// A nil map is fine — FilterViewFor reads it with a comma-less index
// and gets nil back for every seat.
//
// ADR 0122 §6: the enumeration carries its cut report, which the digest
// files under each card (legal_actions.sources[id].truncated), and the
// third map says which seats' wire lists the cap degraded.
//
// ADR 0167 §7: a seat playing another seat's turn is also offered that
// seat's moves, each with `player` set to it. The digest is split the
// same way: the seat's own moves make its legal_actions, and each
// controlled seat's make an entry of the fourth map,
// controlled_legal_actions.
//
// The fifth map is the cut report's prompt cuts (#4765), which the
// digest does not carry: a frame of prompt answers has no digest. Like
// the move list, it covers the prompts of the seats the viewer plays
// for too.
func enumerateLegalMoves(g *game.Game) (map[string][]LegalMoveView, map[string]*LegalActionsView, map[string]bool, map[string]map[string]*LegalActionsView, map[string][]LegalCutView) {
	var out map[string][]LegalMoveView
	var digests map[string]*LegalActionsView
	var truncated map[string]bool
	var controlled map[string]map[string]*LegalActionsView
	var promptCuts map[string][]LegalCutView
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		// #9310: a trigger_order prompt over the cap is enumerated with
		// its first order only, which is the one move of it the cap
		// keeps, and capFoldedLegalMoves caps that seat's list as if
		// the rest were there.
		rep := legal.EnumerateReportViewLocked(g, p.ID, legalMovesWireCap)
		all := rep.Moves
		if len(all) == 0 {
			continue
		}
		own, others := splitMovesByPlayer(all, p.ID)
		if d := digestLegalMoves(own); d != nil {
			fileDigestCuts(d, rep.Cuts)
			if digests == nil {
				digests = make(map[string]*LegalActionsView, len(g.Seats))
			}
			digests[p.ID.String()] = d
		}
		for _, grp := range others {
			d := digestLegalMoves(grp)
			if d == nil {
				continue
			}
			fileDigestCuts(d, rep.Cuts)
			if controlled == nil {
				controlled = make(map[string]map[string]*LegalActionsView)
			}
			if controlled[p.ID.String()] == nil {
				controlled[p.ID.String()] = make(map[string]*LegalActionsView)
			}
			controlled[p.ID.String()][grp[0].Player.String()] = d
		}
		if pc := promptCutViews(rep.Cuts); pc != nil {
			if promptCuts == nil {
				promptCuts = make(map[string][]LegalCutView, len(g.Seats))
			}
			promptCuts[p.ID.String()] = pc
		}
		if out == nil {
			out = make(map[string][]LegalMoveView, len(g.Seats))
		}
		capped, cut := capFoldedLegalMoves(all, rep.Folded)
		out[p.ID.String()] = capped
		if cut {
			if truncated == nil {
				truncated = make(map[string]bool, len(g.Seats))
			}
			truncated[p.ID.String()] = true
		}
	}
	return out, digests, truncated, controlled, promptCuts
}

// splitMovesByPlayer separates seat's own moves from the moves it makes
// for the players it controls (ADR 0166, ADR 0167 §7), grouped by
// player in first-seen order.
func splitMovesByPlayer(moves []LegalMoveView, seat uuid.UUID) (own []LegalMoveView, others [][]LegalMoveView) {
	var at map[uuid.UUID]int
	for _, m := range moves {
		if m.Player == seat || m.Player == uuid.Nil {
			own = append(own, m)
			continue
		}
		if at == nil {
			at = make(map[uuid.UUID]int)
		}
		i, ok := at[m.Player]
		if !ok {
			i = len(others)
			at[m.Player] = i
			others = append(others, nil)
		}
		others[i] = append(others[i], m)
	}
	return own, others
}

// legalMovesWireCap bounds how many moves one seat's list may put on
// the wire before it degrades.
//
// The enumerator's own cap is PER SOURCE (legal.Options
// MaxExpansionPerSource, 12), which bounds one card and not the
// board. A seat with a Lightning Bolt, two sacrifice outlets and a
// modal spell out is four crossed products, and the measured cost of
// a single expanded source on a four-player table is ~5 KB — so
// "capped" without a global bound is not actually capped. This is
// that bound.
//
// 48 lands the worst realistic frame just under the 24 KiB the
// protocol tests budget for the field. The bot is unaffected either
// way: internal/aiseat enumerates in-process at full fidelity and
// never reads this projection.
const legalMovesWireCap = 48

// capLegalMoves degrades an over-long move list instead of truncating
// it, because truncation would be a correctness bug rather than a
// size one: the client's question is "does this card have a move?",
// and dropping the tail would grey out a card that is perfectly
// playable — the exact class of "greyed in the UI, accepted by the
// server" bug this whole sub-PR exists to kill.
//
// So the degraded list keeps the FIRST move of every (source, kind,
// targets_stack, has_targets, interacts, combat_interacts,
// combat_defender_only, value_only, answers_now) tuple and drops only
// the alternatives.
// Every card that had a move still has one; what is lost is the choice between
// its twelve targets, which no client consumes today (targeting is
// driven by CardView.legal_targets, and targeting.ts stays the
// presentation layer for it). TargetsStack rides along in the key
// because it is NOT an alternative target of the same shape: a modal
// card with a counter mode and a burn mode is two different moves
// that happen to share a source and a kind, and keeping only the
// burn one would silently delete the counterspell response smart
// autopass needs to see. HasTargets and Interacts ride along for the
// same reason (#2853): an ability with a targeted mode and an
// untargeted one is two moves, and keeping only the untargeted one
// would tell smart autopass the seat has nothing to answer with.
// CombatInteracts and CombatDefenderOnly ride along for the same reason
// (#2871), and so does ValueOnly (#2877): a modal spell's draw-only
// announcement and its other modes are different answers. AnswersNow
// rides along too (#4734), with absent, false and true kept apart: a
// modal cast's modes can declare different answers, and keeping only
// the one that matches nothing would tell smart autopass the seat has
// nothing to answer with.
// docs/protocol.md states all seven as part of the fields' contract.
//
// The second result says whether anything was dropped, which the view
// carries as legal_moves_truncated (ADR 0122 §6.1): a list over the cap
// whose every move has its own key keeps them all and is not truncated.
//
// ADR 0167 §7: the cap is per player. A seat playing another seat's
// turn carries both seats' moves, and each list is capped on its own,
// so the controller's own moves can never fold the controlled seat's
// away, or the other way round.
func capLegalMoves(moves []LegalMoveView) ([]LegalMoveView, bool) {
	if len(moves) <= legalMovesWireCap {
		return moves, false
	}
	first := moves[0].Player
	mixed := false
	for _, m := range moves {
		if m.Player != first {
			mixed = true
			break
		}
	}
	if !mixed {
		return capOnePlayersMoves(moves)
	}
	lead, others := splitMovesByPlayer(moves, first)
	out := make([]LegalMoveView, 0, len(moves))
	cut := false
	for _, grp := range append([][]LegalMoveView{lead}, others...) {
		capped, c := capOnePlayersMoves(grp)
		out = append(out, capped...)
		cut = cut || c
	}
	return out, cut
}

// capFoldedLegalMoves is capLegalMoves over a view enumeration whose
// trigger_order prompts over the cap offered only their first order
// (legal.EnumerateReportViewLocked, #9310). folded names the players
// that happened for. Each of their lists had more than
// legalMovesWireCap moves before the fold, so the cap ran on it and
// kept, of the prompt's orders, only the first with its key: the first
// order, or an earlier move with the same key. Folding that player's
// list now keeps exactly those moves, and says it cut.
func capFoldedLegalMoves(moves []LegalMoveView, folded []uuid.UUID) ([]LegalMoveView, bool) {
	if len(folded) == 0 || len(moves) == 0 {
		return capLegalMoves(moves)
	}
	lead, others := splitMovesByPlayer(moves, moves[0].Player)
	out := make([]LegalMoveView, 0, min(len(moves), 2*legalMovesWireCap))
	cut := false
	for _, grp := range append([][]LegalMoveView{lead}, others...) {
		var capped []LegalMoveView
		c := true
		if movesOfAny(grp, folded) {
			capped, _ = foldMoves(grp)
		} else {
			capped, c = capOnePlayersMoves(grp)
		}
		out = append(out, capped...)
		cut = cut || c
	}
	return out, cut
}

// movesOfAny reports whether a move of moves is one of players'.
func movesOfAny(moves []LegalMoveView, players []uuid.UUID) bool {
	for _, m := range moves {
		if slices.Contains(players, m.Player) {
			return true
		}
	}
	return false
}

// capOnePlayersMoves is capLegalMoves over one player's moves.
func capOnePlayersMoves(moves []LegalMoveView) ([]LegalMoveView, bool) {
	if len(moves) <= legalMovesWireCap {
		return moves, false
	}
	return foldMoves(moves)
}

// foldMoves is the cap itself: one move per key, the first, and every
// forced play's way.
func foldMoves(moves []LegalMoveView) ([]LegalMoveView, bool) {
	type key struct {
		source       uuid.UUID
		kind         legal.Kind
		targetsStack bool
		hasTargets   bool
		interacts    bool
		combat       bool
		defenderOnly bool
		valueOnly    bool
		answersNow   int8
	}
	seen := make(map[key]bool, len(moves))
	out := make([]LegalMoveView, 0, legalMovesWireCap)
	for _, m := range moves {
		// ADR 0166: a forced play's ways are the whole of the decision
		// its prompt shows, so none of them is an alternative to fold.
		if m.ControlledPlay != "" || m.ResolutionCast != "" {
			out = append(out, m)
			continue
		}
		k := key{m.Source, m.Kind, m.TargetsStack, m.HasTargets, m.Interacts, m.CombatInteracts, m.CombatDefenderOnly, m.ValueOnly, verdictKey(m.AnswersNow)}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, m)
	}
	return out, len(out) < len(moves)
}

// verdictKey is a move's answers_now as a cap key: 0 absent, 1 false,
// 2 true.
func verdictKey(v *bool) int8 {
	switch {
	case v == nil:
		return 0
	case !*v:
		return 1
	}
	return 2
}

// stampLegalTargets walks the PER-SEAT cast surfaces — hand, the
// command zone, the graveyard and the top of the library — and calls
// castStampsFor for each card the seat that owns the zone could
// cast from it. Runs under the read lock ViewOfGame already holds;
// the per-viewer filter strips the fields from opponents' hands.
//
// Which cards are surfaces differs per zone, and that is all this
// function decides. Hand and the command zone are surfaces for every
// card that sits in them, so they are walked unconditionally (S29).
// The graveyard is a surface only for the cards whose own text says
// so (flashback, escape, Gravecrawler) or that a permission opens
// (ADR 0066), so it is gated per card and stamps CastableHere on the
// ones that pass. The library is a surface for exactly one card, its
// top, and only under a permission (S42, CR 401.5).
//
// THE SEAT THIS PASS ASKS ABOUT IS THE SEAT THAT OWNS THE PILE, and
// since #1055 its answer is split rather than published whole. The
// PUBLIC half — the prices claimable out of this zone, the modes, the
// printed clause that refuses the cast — is a fact about a card in a
// public zone and goes on every viewer's copy. The half that answers
// "may YOU cast this" (`castable_here`) and "what may YOU target"
// (`legal_targets`, `clauses`) is filed under the owner's own seat and
// reaches their frame alone, exactly as a foreign holder's does. A
// permission somebody ELSE holds over a card sitting here is stamped
// by stampGrantedPermissions under their seat — including when the
// owner may cast the card too, which is the case a single holder
// could not express.
//
// EXILE IS NOT HERE, and could not be: it is a shared top-level zone
// with no seat to hang a per-seat walk off, so every one of its
// answers is private and stampGrantedPermissions files them all
// (#978). All of them call the same castStampsFor, so the answer
// cannot differ by zone.
func stampLegalTargets(g *game.Game, seats []PlayerView, anyGrant bool) {
	for si := range seats {
		seat := &seats[si]
		caster, err := uuid.Parse(seat.ID)
		if err != nil {
			continue
		}
		live := g.PlayerByIDForEffect(caster)
		zones := []struct {
			view *ZoneView
			kind game.ZoneKind
			live *game.Zone
		}{
			{&seat.Hand, game.ZoneHand, nil},
			{&seat.Command, game.ZoneCommand, nil},
			{&seat.Graveyard, game.ZoneGraveyard, zoneOf(live, game.ZoneGraveyard)},
			// S42 / CR 401.5: the library is a cast surface for its
			// top card when a permission opens it. Walked for every
			// seat and gated per card below, exactly as the graveyard
			// is — the per-viewer filter drops the whole zone for a
			// library the viewer may not see into.
			{&seat.Library, game.ZoneLibrary, zoneOf(live, game.ZoneLibrary)},
		}
		for _, zone := range zones {
			// CR 401.5: a library is a cast surface for exactly one
			// card, the top one, and the top is the LAST element.
			// Walking the rest would be both wrong and the most
			// expensive loop in the view.
			first := 0
			if zone.kind == game.ZoneLibrary {
				if !anyGrant || len(zone.view.Cards) == 0 {
					continue
				}
				first = len(zone.view.Cards) - 1
			}
			for ci := first; ci < len(zone.view.Cards); ci++ {
				c := &zone.view.Cards[ci]
				if zone.kind == game.ZoneGraveyard || zone.kind == game.ZoneLibrary {
					// The card's own text, or a granted permission
					// (ADR 0066) — the same merge the cast path makes,
					// so the client can never render a button
					// CastSpell would refuse.
					//
					// #1012: the gate is the PERMISSION, not the offer it
					// prices. A grant that charges a flat price — Bolas's
					// Citadel's life, an impulse grant that charges the
					// printed cost — synthesises no claimable offer, and
					// reading the offer instead of the permission skipped the
					// card here and left stampGrantedPermissions to paint
					// `castable_here` back on with no clauses behind it. One
					// question, asked once: may this seat cast this card out
					// of this zone.
					//
					// THE ZONE'S OWNER and nobody else: this pass
					// computes the PUBLIC answer, which is the one the
					// pile's owner gets out of their own pile. A
					// permission somebody ELSE holds over a card sitting
					// here is that seat's private answer and is stamped
					// by stampGrantedPermissions, which already walks
					// these piles asking whose permission covers each
					// card (#1022, #1037).
					//
					// Both questions are asked of the ENGINE's card
					// rather than of the projection (#1171). viewOfZone
					// builds a pile card-for-card and in order — the
					// alignment stampGrantedPermissions already relies
					// on — so the live card is the one beside it, and
					// reading it is what lets the gate below ask about
					// a FACE the pile is not showing.
					var live *game.Card
					if zone.live != nil && ci < len(zone.live.Cards) {
						live = &zone.live.Cards[ci]
					}
					var grant *game.CastPermission
					if anyGrant && live != nil {
						grant = grantedCast(g, caster, *live, zone.kind)
					}
					// #1171: EVERY face a cast may choose, through the
					// one predicate the bot enumerator reads
					// (game.CardCastableFromAnyFace). This used to ask
					// `c.oracleID`, which is the BARE oracle ID and so
					// resolves to face 0's catalog entry whatever the
					// card's other halves declare — while
					// legal/cast.go asked every face. A card whose BACK
					// face prints flashback was therefore a legal move
					// for a bot and a card with no announce stamps at
					// all on the wire: no `castable_here`, no price
					// list, no target clause, and no cast button behind
					// a cast CastSpell would have accepted.
					if grant == nil && (live == nil || !g.CardCastableFromAnyFaceLocked(*live, zone.kind)) {
						continue
					}
					// `castable_here` is NOT set here (#1015):
					// castStampsFor derives it from the price list and
					// the cast gate, in the one place both are known.
					//
					// #1055: and it is filed for the OWNER rather than
					// written to the public fields. The owner's answer
					// to "may you cast this" is still computed here and
					// is still the only one this pass knows, but it is
					// a statement about a PLAYER, so it reaches that
					// player's frame alone (applyCastStampsFor). What
					// stays public is the half that is a statement
					// about the CARD IN THIS ZONE — its price list, its
					// modes, the clause refusing the cast — which every
					// player may read off a card in a public zone.
					// #4696: the face the pile shows is stamped under
					// the permission that opens THAT face, which is the
					// one a cast of it would use.
					faceGrant := grant
					if grant != nil && live != nil {
						faceGrant = g.CastPermissionForFaceLocked(caster, *live, zone.kind, "", c.ActiveFace)
					}
					s := castStampsFor(g, caster, c, activeFace(c), zone.kind, faceGrant)
					s.applyPublicTo(c, zone.kind)
					c.stampsFor(caster, s)
					stampCastableFaces(g, caster, c, zone.kind, grant, true)
					continue
				}
				// Hand and the command zone, by the same rule
				// (#1166). They took the pre-#1055 path until now —
				// one call that wrote the ZONE OWNER's whole announce
				// surface, `legal_targets` included, straight into the
				// exported fields — and that was invisible for almost
				// every card, because an opponent's hand is full of
				// cards they are not a knower of and
				// redactCardForViewer clears the lot.
				//
				// It stops being invisible for a REVEALED one. A
				// Thoughtseize or a Telepathy makes the viewer a
				// knower, keepKnownInHandZone keeps the card, and
				// their copy then carried the hand owner's legal
				// target set for a spell only that seat may cast — the
				// #891 shape one zone over from the graveyard #1055
				// fixed. A target set is narrowed by hexproof, shroud,
				// protection and "target opponent", so seat A's list
				// is not seat B's to read, wherever the card is
				// sitting.
				//
				// `castable_here` is not part of this: castStampsFor sets
				// it on a hand card only under a standing rule over
				// ANOTHER seat's hand (#5922), which
				// stampGrantedPermissions files for that holder alone.
				//
				// #1686: the grant is no longer hard-coded nil. A hand
				// card's own printed text never needed a permission
				// before #1665 — CR 601.2 already opens the hand — but a
				// GRANTED hand-zone offer (miracle) is invisible on the
				// wire without one: CastOffersForLocked refuses a
				// RequiresGrant offer under a nil grant
				// (AlternativeCost.RequiresGrant, ErrAltCostNotGranted),
				// so the picker could never even see "Miracle {W}", let
				// alone choose correctly between it and the printed
				// cost. Looked up the same way the graveyard and
				// library branches above do, and gated behind the same
				// `anyGrant` fast negative — a plain hand card's grant
				// is always nil and this costs nothing for it.
				var grant *game.CastPermission
				if anyGrant {
					if live, ok := liveCardForView(g, c); ok {
						grant = grantedCast(g, caster, live, zone.kind)
					}
				}
				s := castStampsFor(g, caster, c, activeFace(c), zone.kind, grant)
				s.applyPublicTo(c, zone.kind)
				c.stampsFor(caster, s)
				// #992: and the halves this hand card is NOT showing.
				// A hand is where an adventure card and a modal DFC
				// are actually cast from, so this is the walk the face
				// picker reads — and it is one extra face for those
				// two layouts and zero for every other card in the
				// game.
				stampCastableFaces(g, caster, c, zone.kind, grant, true)
			}
		}
	}
}

// castHolder is one seat that may cast a card out of the zone it is
// sitting in, and the permission that says so.
type castHolder struct {
	seat  uuid.UUID
	grant *game.CastPermission
}

// castHoldersOf answers "who may cast this card out of this zone",
// and with which permission — EVERY seat that may, not the first
// (#1037).
//
// ADR 0066 makes a CastPermission a statement about an OBJECT — "you
// may cast that card" — and nothing in it says the object has to be in
// the holder's own zone. Wrexial's "you may cast target instant or
// sorcery card from that player's graveyard" and Xanathar's "you may
// play the top card of their library" are the printed shapes. Until
// #1022 the view asked `grantedCast` for the ZONE's owner and no other
// seat, so such a permission reached the wire as nothing at all; until
// #1037 it asked the other seats only until one said yes, so a card
// two seats may both cast carried one of the two answers and the other
// holder got the public zone and no picker.
//
// `skip` is the seat whose answer is already the PUBLIC one — the
// pile's owner for a graveyard or a library, nobody (uuid.Nil) for
// exile, which has no owner to be public on behalf of.
//
// In SEAT ORDER, so the frame is deterministic; nothing depends on the
// order any more, because each holder's answer is filed under their
// own key.
//
// Caller must hold g.mu.
func castHoldersOf(g *game.Game, seats []PlayerView, skip uuid.UUID, card game.Card, kind game.ZoneKind) []castHolder {
	var out []castHolder
	for i := range seats {
		id, err := uuid.Parse(seats[i].ID)
		if err != nil || (skip != uuid.Nil && id == skip) {
			continue
		}
		if grant := grantedCast(g, id, card, kind); grant != nil {
			out = append(out, castHolder{seat: id, grant: grant})
		}
	}
	return out
}

// castStamps is the announce-time cast surface ONE seat is offered on
// ONE card out of ONE zone — every field of a CardView whose value
// depends on WHO is asking, in one value that can be computed for
// several seats and handed to the right one later (#1037).
//
// The field list is the same one stripCastOffersNotFor used to clear
// by hand, in one place now: a stamp added to castStampsFor without a
// field here would be a stamp that never reached the holder, and a
// field here that castStampsFor does not fill is cleared on the way
// in, which is what makes applyTo safe to run over a card that was
// stamped publicly first.
type castStamps struct {
	// CastSurfaceView is THE field list, and it is the wire's own
	// (#992). It used to be spelled out here a second time, which was
	// the drift this type existed to end one level down: a stamp
	// added to castStampsFor without a field here was a stamp that
	// never reached the holder. Embedding the wire block instead
	// means applyTo and applyToFace are each one assignment and
	// neither can forget a field.
	CastSurfaceView

	// ExilePlay is the grant these stamps were computed under, for a
	// card in a zone a permission opens. `exile_play` is PUBLIC —
	// the trigger that created the permission resolved in the open —
	// and stampGrantedPermissions stamps one for everybody; this is
	// the holder's own, which is the one their client must read,
	// because the public one names whichever live permission came
	// first and two seats may hold two.
	ExilePlay *ExilePlayView

	// ZoneAbilities is the seat's CR 602 activation rows for this
	// card in this zone (#1221) — cycling out of a hand, unearth out
	// of a graveyard, whatever ActivatedAbilityShape.Zones names.
	//
	// It rides this per-seat carrier rather than the exported field
	// for the reason `castable_here` and `legal_targets` do, and it
	// is the same sentence one surface over: an ability row answers
	// "what may YOU announce about this card, from here", and its
	// target sets are narrowed by hexproof, shroud and "target
	// opponent" — one seat's list is not another's to read (#1055).
	// Through #660 the field was written publicly and the HAND's own
	// secrecy hid it; a graveyard is public, so the hand's rows moved
	// here with the graveyard's rather than leaving two lifecycles.
	//
	// Never in publicIn's half: a bystander reads the card's printed
	// text off the pile in paper and gets the ability from there.
	// Written by stampZoneAbilities, which merges into whatever
	// castStampsFor already filed for this seat rather than replacing
	// it — the two passes answer different questions about the same
	// card.
	ZoneAbilities []ActivatedAbilityView

	// ZoneManaAbilities is the seat's CR 605 MANA activation rows for
	// this card in this zone (#1228) — a Spirit Guide's "Exile this
	// card from your hand: Add {R}". It rides the per-seat carrier
	// beside ZoneAbilities and for the same sentence: an activation
	// row answers "what may YOU announce about this card, from here".
	//
	// Written by the same pass, through the same merge.
	ZoneManaAbilities []ManaAbilityView
}

// applyTo writes one seat's answer onto the card they will receive.
// Wholesale, including the zero values: these fields have exactly one
// writer per card per zone, so "the holder has no modes" must clear a
// public answer that did.
func (s castStamps) applyTo(c *CardView) {
	c.CastSurfaceView = s.CastSurfaceView
	if s.ExilePlay != nil {
		c.ExilePlay = s.ExilePlay
	}
	// #1221: wholesale, zero value included, for the reason the
	// surface above is — this seat's answer is the whole answer, and
	// "you have no rows here" has to clear anything a public pass
	// wrote. Nothing writes it publicly today; assigning rather than
	// guarding on nil is what keeps that true if something ever does.
	c.ZoneAbilities = s.ZoneAbilities
	// #1228: the mana half, the same way and for the same reason.
	c.ZoneManaAbilities = s.ZoneManaAbilities
}

// applyToFace is applyTo for ONE PRINTED FACE of the card (#992) —
// the same answer written to the same field names, one level down.
//
// No ExilePlay half: a grant is a permission over an OBJECT, not over
// a face of one, so `exile_play` stays on the card where both client
// readers already look for it. The face a grant NAMES is expressed by
// which faces carry a block at all.
func (s castStamps) applyToFace(f *CardFaceView) {
	f.CastSurfaceView = s.CastSurfaceView
}

// applyPublicTo writes the half of one seat's answer that EVERY viewer
// legitimately sees, and leaves the rest to applyCastStampsFor (#1055).
//
// The line is "is this a fact about the card in this zone, or about a
// player". A card in a graveyard or on top of a revealed library is a
// card every player may read in paper, so what it prints — the prices
// claimable out of this zone, the modes it chooses among, its
// additional and optional costs, its convoke clause, its Phyrexian
// symbols, and the printed clause that refuses the cast (a Rule of Law
// on the battlefield is on the battlefield) — is public, and the pile
// owner is simply the seat the view computes it for.
//
// Three fields are not:
//
//   - CastableHere answers "may YOU cast this from here". It has as
//     many answers as there are seats — the owner's printed flashback,
//     a Wrexial holder's grant over the same card, and "no" for
//     everyone else — and shipping one seat's as a public bit is the
//     surface #1055 is about: the name says "castable here" and the
//     value meant "castable here by somebody else", so both client
//     readers had to pair it with `exile_play` to find out which.
//   - LegalTargets and Clauses are the same kind of answer one step
//     further in: hexproof, shroud, protection and "target opponent"
//     all narrow a target set by WHO IS ASKING, so seat A's list is
//     not seat B's to read. applyCastStampsFor has said so about a
//     spectator since #978; this is the same sentence applied to the
//     bystander a public stamp used to reach.
//
// And the same sentence again inside the two public fields that carry
// legal sets of their own — `modes[i]` and `alternative_costs[i]`
// (#1172). The field stays, the lists inside it do not; publicIn
// spells out which is which.
//
// A seat with an answer of its own gets all three back wholesale when
// FilterViewFor promotes their entry.
//
// A HAND's public half is narrower than a graveyard's, and `kind` is
// how this function knows (#1169) — see publicIn.
func (s castStamps) applyPublicTo(c *CardView, kind game.ZoneKind) {
	s.publicIn(kind).applyTo(c)
}

// applyPublicToFace is applyPublicTo one level down (#992): the same
// split, applied to a face's block. A face's legal target set is one
// seat's answer for exactly the reason the card's is, and a face of a
// card in a HAND is as unreadable as the card is (#1169).
func (s castStamps) applyPublicToFace(f *CardFaceView, kind game.ZoneKind) {
	s.publicIn(kind).applyToFace(f)
}

// publicIn is the half of one seat's answer that EVERY viewer of a
// card in `kind` legitimately sees. One place, so the card's split and
// the face's cannot disagree about which fields those are.
//
// THREE FIELDS ARE NEVER PUBLIC, in any zone: `castable_here`,
// `legal_targets` and `clauses` each answer "what may YOU announce"
// (#1055).
//
// A HAND IS NOT A PUBLIC ZONE the way a graveyard is, and that is the
// zone-publicity half (#1169). A revealed card — Thoughtseize,
// Telepathy — is ONE card the viewer has been shown, not a pile they
// may read, and the cost-shaped announce fields are documented as
// "the viewer's own hand". One of them is also a live leak of the
// rest of that hand: an offer with a pitch cost (Force of Will's
// "exile a blue card from your hand") carries `pay_options`, which is
// a list of instance IDs out of the hand the viewer was shown exactly
// one card of.
//
// keepKnownInHandZone used to clear these from a hand-rolled list of
// field names in the per-viewer filter, which is the second list in a
// second place that castStamps exists to end — and being a list of
// what to REMOVE it had gone stale twice over: it never covered
// `optional_costs` (ADR 0073), and since #992 it never covered the
// per-face blocks at all, so a revealed adventure card handed a
// knower its owner's whole per-face price list. handPublicCastSurface
// is an ALLOWLIST instead, so a field added to CastSurfaceView
// tomorrow is private in a hand until somebody says otherwise.
//
// THE SAME LINE RUNS ONE LEVEL DOWN (#1172). `modes` and
// `alternative_costs` stay public on a pile because they are what the
// CARD PRINTS — "choose two of three", "Overload {4}{R}" — and a
// bystander at a paper table reads them off a graveyard card. Each of
// them also carries board-derived lists computed for the seat the
// stamp was built for, and those are one seat's answer for exactly the
// reason the top-level `legal_targets` is: hexproof, shroud,
// protection and "target opponent" narrow a target set by who is
// asking, and "a blue card in YOUR hand" names one seat's cards. So
// the nested per-viewer fields ride the SAME per-seat castStamps /
// castOffers split as the top-level ones — the public projection keeps
// the mode's and the offer's static facts, the asking seat's frame
// gets the lists — and the rule that decides which is which is "does
// this field come off the printed card, or off the board for one
// player".
func (s castStamps) publicIn(kind game.ZoneKind) castStamps {
	s.CastableHere = false
	// #3625: a pass-closed hand grant is the holder's window alone.
	s.ClosesOnPass = false
	// #2167: which types a per-type permission leaves is the holder's
	// answer about their own budget.
	s.PermissionTypes = nil
	s.LegalTargets = nil
	s.CastCreatureTypes = nil
	s.ReductionColors = nil
	s.Clauses = nil
	// #9047: and so is whether that seat's cast can be countered.
	s.CantBeCountered = false
	// #1389: a price is one seat's answer — a cost modifier may be
	// scoped to one player.
	s.CastPrices = nil
	// #2581: and so is an X ceiling read off one seat's board.
	s.XMax = nil
	// #5458: and the X values counted off one seat's opponents.
	s.XValues = nil
	// ADR 0150 §5: and assist's offer, which is "who may YOU ask".
	s.Assist = nil
	// S82 GAP12: and a loyalty grant's walkers, "what may YOU spend".
	s.LoyaltyPay = nil
	// #6715: and what a walker could remove on landing, "whose board".
	s.LandingAbilities = nil
	// ADR 0202: the splice offers name other cards in the hand.
	s.SpliceOffers = nil
	// #1221: an activation row is the same kind of answer as
	// `castable_here` — "what may YOU announce from here" — and it
	// carries legal sets of its own. None of it is public.
	s.ZoneAbilities = nil
	// #1228: and the mana rows beside them. A mana ability names no
	// targets, but the row still answers "what may YOU announce", and
	// the day the graveyard joins supportedManaAbilityZones is the
	// day a public pile would otherwise start shipping it.
	s.ZoneManaAbilities = nil
	s.Modes = publicModeSpec(s.Modes)
	s.AlternativeCosts = publicAlternativeCosts(s.AlternativeCosts)
	if kind == game.ZoneHand {
		s.CastSurfaceView = handPublicCastSurface(s.CastSurfaceView)
	}
	return s
}

// publicModeSpec is the half of a modal card's clause every viewer of
// a public pile may read (#1172): the prompt, how many options to
// pick, whether they repeat, and each option's printed label and
// target-prompt shape. Each option's `legal_targets` and `clauses` are
// left to the per-seat stamp, which is where the same two fields live
// one level up.
//
// It COPIES rather than blanking in place, and that is the whole
// reason it is a function rather than two lines in publicIn. A
// castStamps is passed by value, but `Modes` is a POINTER and
// `Options` a slice header, both shared with the stamp stampsFor files
// for the asking seat — the public projection and that seat's answer
// come from ONE castStampsFor call (stampLegalTargets). Blanking
// through the pointer would take the nested sets off the owner's own
// frame as well as off the bystander's, which is the bug
// applyFaceCastStampsFor copies the face slice to avoid, arriving one
// level further in.
//
// One allocation per modal card per public stamp, and none at all for
// the overwhelming majority of cards, which are not modal.
func publicModeSpec(ms *ModeSpecView) *ModeSpecView {
	if ms == nil {
		return nil
	}
	out := *ms
	// #1590: `max` is the asking seat's answer when a conditional mode
	// count raised it; the public copy shows the printed bound. #1655:
	// and `min`, which a forced count raises too.
	out.Min, out.Max = ms.printedMin, ms.printedMax
	out.IfOptionalPaid = nil
	if ms.Escalate != nil {
		pub := *ms.Escalate
		pub.TapOptions = nil
		pub.MaxExtra = 0
		out.Escalate = &pub
	}
	out.Options = make([]ModeOptionView, len(ms.Options))
	for i, o := range ms.Options {
		o.LegalTargets = nil
		o.Clauses = nil
		out.Options[i] = o
	}
	return &out
}

// publicAlternativeCosts is publicModeSpec for the offer list (#1172):
// every price the cast may claim out of this zone, with each offer's
// printed half — key, label, mana cost, life, the pay clause's copy,
// CR 107.3b's X lock and CR 107.4's Phyrexian count — and without the
// two lists that are one seat's.
//
//   - `legal_targets` is the target clause the spell has WHEN THIS
//     COST IS PAID, resolved against the board through
//     LegalTargetsForEffect. Cleave's wider clause narrowed by
//     hexproof is the asking seat's answer, exactly as the card's own
//     clause is.
//   - `pay_options` is the card-shaped half of the cost: the blue
//     cards in the CASTER's hand for a pitch cost, the Islands THEY
//     control for Daze, the cards in THEIR graveyard for escape. Not
//     a target list — a cost does not target (CR 601.2h) — but a list
//     of instance IDs picked out by "you control" / "your hand" /
//     "your graveyard" predicates, so it answers "what may YOU pay"
//     and belongs on the asking seat's frame. #1169 already said so
//     about a hand, where the whole offer list is dropped; this is
//     the same sentence on a public pile, where it is not.
//
// Copies for the reason publicModeSpec does: the slice header is
// shared with the seat's own stamp.
func publicAlternativeCosts(offers []AlternativeCostView) []AlternativeCostView {
	if len(offers) == 0 {
		return nil
	}
	out := make([]AlternativeCostView, len(offers))
	for i, o := range offers {
		o.LegalTargets = nil
		o.Clauses = nil
		o.PayOptions = nil
		// #6084: each pay option's card types, the same seat's list.
		o.PayCardTypes = nil
		// #9954: the default pick is out of the same seat's options.
		o.PayDefault = nil
		// #1727: "the creatures YOU control", one seat's answer.
		o.SacrificeOptions = nil
		// S9-12: the permanents YOU control that could be exiled.
		o.ExilePermanentOptions = nil
		// ADR 0135 §1: "untapped creatures YOU control", likewise.
		o.TapOptions = nil
		// #5390: the creatures YOU control holding counters, and the
		// most YOU could remove.
		o.CounterCostOptions = nil
		o.CounterCostMax = 0
		// ADR 0135 §4: an emerge price per creature YOU control.
		o.SacrificePrices = nil
		// #3931: and a harmonize price per creature YOU control.
		o.TapPrices = nil
		// #7585: resolved for the asking seat, like legal_targets.
		o.TurnedUpTargets = nil
		// #3225: folded with the card's board-set ceiling, so it is the
		// asking seat's number like the card's own `x_max`.
		o.XMax = nil
		out[i] = o
	}
	return out
}

// handPublicCastSurface is the announce surface of a card in a HAND
// that a viewer who is not its owner may read (#1169).
//
// Written as an allowlist — a fresh block carrying the fields that
// stay, rather than a list of the fields that go — because the
// question a new announce field has to answer is "may somebody who
// was SHOWN this card read it", and the safe default for a field
// nobody has thought about is no. The four that stay are the three
// the line has always kept plus `target_mode`, and they are the ones
// that are not cost-shaped:
//
//   - `target_mode` is the shape of the card's target prompt, which
//     is its printed text — and it is already public on a revealed
//     card's FACES (#992), so clearing it here would have made the
//     card and its faces disagree.
//   - `additional_cost` and `optional_costs` are printed clauses
//     whose pickers read the battlefield, which is public.
//   - `cant_cast` is a Rule of Law on the battlefield, visible to
//     everybody in exactly the same words.
//
// The list of Go field names is pinned by the reflection guard in
// face_down_view_test.go, which fails on a field of CastSurfaceView
// this function has not placed.
func handPublicCastSurface(s CastSurfaceView) CastSurfaceView {
	return CastSurfaceView{
		TargetMode:     s.TargetMode,
		AdditionalCost: handPublicAdditionalCost(s.AdditionalCost),
		OptionalCosts:  s.OptionalCosts,
		CantCast:       s.CantCast,
		// #6639: printed on the card.
		FlashbackCost: s.FlashbackCost,
		FlashbackLife: s.FlashbackLife,
		JumpStartCost: s.JumpStartCost,
		RetraceCost:   s.RetraceCost,
	}
}

// flashbackManaOnly reports that a flashback alternative cost is mana
// and nothing else (#6639): Strike It Rich's {2}{R}, not Dread
// Return's sacrifice or Conflagrate's discard.
func flashbackManaOnly(ac *game.AlternativeCost) bool {
	return ac != nil && ac.ManaCost != "" && ac.XIs == 0 && ac.Life == 0 && ac.Energy == 0 &&
		ac.Sacrifice == nil && ac.DiscardFromHand == nil && ac.ExileFromHand == nil &&
		ac.ReturnToHand == nil && ac.ExileFromGraveyard == nil && ac.ExilePermanents == nil &&
		ac.TapOthers == nil && ac.Behold == nil && ac.CollectEvidence == nil &&
		ac.ExileAnyFromGraveyard == nil && ac.RemoveCounters == nil && !ac.Forage
}

// recastManaAndDiscard reports that a jump-start or retrace alternative
// cost is its mana and one card discarded from hand, and nothing else
// (#6639).
func recastManaAndDiscard(ac *game.AlternativeCost) bool {
	if ac == nil || ac.DiscardFromHand == nil {
		return false
	}
	bare := *ac
	bare.DiscardFromHand = nil
	return flashbackManaOnly(&bare)
}

// handPublicAdditionalCost is the additional cost a viewer shown the card
// may read: the printed clause, without the one picker that reads the
// owner's HAND rather than the battlefield — a hand-exile cost's options
// (#3175) would tell the viewer which of the owner's hidden cards are
// blue. A copy, so the owner's own stamp keeps its list.
func handPublicAdditionalCost(ac *AdditionalCostView) *AdditionalCostView {
	outside := ac != nil && ac.ExileCostZone == string(game.ZoneOutside)
	if ac == nil || (ac.ExileFromHandOptions == nil && !outside) {
		return ac
	}
	out := *ac
	out.ExileFromHandOptions = nil
	if outside {
		// S82 GAP12: the outside-the-game container is the owner's alone.
		out.ExileCostOptions = nil
		out.ExileCostCanName = false
	}
	return &out
}

// stampsFor files one seat's answer on the card for FilterViewFor to
// hand out. Never the exported fields: those are the public answer,
// and a per-viewer answer shipped publicly is the thing #1015 took off
// this surface.
func (c *CardView) stampsFor(seat uuid.UUID, s castStamps) {
	if c.castOffers == nil {
		c.castOffers = make(map[string]castStamps, 1)
	}
	c.castOffers[seat.String()] = s
}

// stampZoneAbilitiesFor files one seat's CR 602 activation rows for
// this card in this zone (#1221), MERGING into whatever answer that
// seat already has rather than replacing it.
//
// Merging is the whole reason this is not a stampsFor call. The two
// passes that write a seat's entry answer different questions about
// one card — stampLegalTargets and stampGrantedPermissions say what
// the seat may CAST out of this pile, this says what it may ACTIVATE
// there — and they run in that order over the same map. A plain
// stampsFor here would hand a flashback card's own announce surface
// back as a zero value the moment the card also printed a graveyard
// ability, which is the #544 failure mode arriving through the view
// instead of the enumerator.
//
// Empty rows file nothing: the overwhelming majority of cards in a
// graveyard print no ability that functions there, and an entry per
// card per seat would be one map allocation per graveyard card per
// frame for an answer that is always nil.
func (c *CardView) stampZoneAbilitiesFor(seat uuid.UUID, rows []ActivatedAbilityView) {
	if len(rows) == 0 {
		return
	}
	if c.castOffers == nil {
		c.castOffers = make(map[string]castStamps, 1)
	}
	key := seat.String()
	s := c.castOffers[key]
	s.ZoneAbilities = rows
	c.castOffers[key] = s
}

// stampZoneManaAbilitiesFor is stampZoneAbilitiesFor for the CR 605
// half (#1228), with the same merge and the same empty-rows
// short-circuit — and the short-circuit matters more here, because
// almost every card in a hand has a mana ability list that is empty
// once the zone predicate has run over it.
func (c *CardView) stampZoneManaAbilitiesFor(seat uuid.UUID, rows []ManaAbilityView) {
	if len(rows) == 0 {
		return
	}
	if c.castOffers == nil {
		c.castOffers = make(map[string]castStamps, 1)
	}
	key := seat.String()
	s := c.castOffers[key]
	s.ZoneManaAbilities = rows
	c.castOffers[key] = s
}

// abilityOfferRows is one seat's copy of a battlefield permanent's two
// ability lists (#1369) — what CardView.abilityOffers files and
// applyAbilityOffersFor promotes. Both lists, wholesale, so the
// promotion is two assignments and cannot forget a field: the
// exported rows and these differ only in the fields the public*Row
// functions below clear.
type abilityOfferRows struct {
	ActivatedAbilities []ActivatedAbilityView
	ManaAbilities      []ManaAbilityView
}

// publicActivatedAbilityRow is the half of a battlefield ability row
// every viewer may read (#1369). THE place the hidden-zone fields of
// ActivatedAbilityView are named; ability_row_privacy_view_test.go
// places every field of the view and fails on one nobody has placed.
//
// The line is "does this field read a zone the viewer cannot see".
// Everything else on the row is either the printed ability (label,
// costs, counts — `discard_cost_n` is the number printed in "Discard
// two cards") or read off the battlefield, which is public. Those
// board-read lists — sacrifice, crew, return, tap-others, counters,
// waterbend — are also only the controller's to pay with, but they
// name nothing an opponent cannot already count on the table.
//
// `private` reports whether anything was cleared, so the caller files
// a per-seat copy only for a row that needs one.
func publicActivatedAbilityRow(v ActivatedAbilityView) (out ActivatedAbilityView, private bool) {
	// "Discard a creature card" (Fauna Shaman): the matching cards in
	// the controller's hand. The count alone is how many creature
	// cards they hold, and the IDs are a handle on specific cards a
	// viewer may have seen in another zone.
	private = len(v.DiscardCostOptions) > 0
	v.DiscardCostOptions = nil
	// ADR 0109 §7: "Put a card from your hand on top of your library"
	// (Penance) lists the controller's whole hand, the same leak.
	private = private || len(v.TopCostOptions) > 0
	v.TopCostOptions = nil
	// #2598: "Reveal X black cards from your hand" (Martyr of Bones)
	// lists the controller's matching hand cards, the same leak.
	private = private || len(v.RevealCostOptions) > 0
	v.RevealCostOptions = nil
	// #1297's "Exile N cards from your hand" (Holistic Wisdom): the
	// same leak one verb over. The graveyard form (Grim Lavamancer,
	// Moorland Haunt) lists cards in a pile every viewer may read and
	// stays public.
	if exileListIsHidden(v.ExileCostZone) {
		private = private || len(v.ExileCostOptions) > 0
		v.ExileCostOptions = nil
	}
	// #4566: an either/or cost's discard branch lists the same hand.
	var branchesPrivate bool
	v.CostBranches, branchesPrivate = publicCostBranches(v.CostBranches)
	private = private || branchesPrivate
	return v, private
}

// publicManaAbilityRow is publicActivatedAbilityRow for a mana
// ability (#1369): Skirge Familiar's "Discard a card", Cadaverous
// Bloom's "Exile a card from your hand".
func publicManaAbilityRow(v ManaAbilityView) (out ManaAbilityView, private bool) {
	private = len(v.DiscardCostOptions) > 0
	v.DiscardCostOptions = nil
	if exileListIsHidden(v.ExileCostZone) {
		private = private || len(v.ExileCostOptions) > 0
		v.ExileCostOptions = nil
	}
	// #6085: "Reveal any number of …" (Rosheen) lists the controller's
	// matching hand cards, the leak a CR 602 reveal cost's list is.
	private = private || len(v.RevealCostOptions) > 0
	v.RevealCostOptions = nil
	// #5397: an either/or cost's branches, cleared as a CR 602 row's are.
	var branchesPrivate bool
	v.CostBranches, branchesPrivate = publicCostBranches(v.CostBranches)
	private = private || branchesPrivate
	return v, private
}

// exileListIsHidden reports whether an exile-cost option list, stamped
// with `exile_cost_zone`, is read out of a zone other viewers cannot
// see (#1369). Written as "anything but the graveyard" rather than "the
// hand", so a clause stamped with no zone, or a zone added tomorrow,
// is private until somebody says otherwise — the direction that does
// not leak.
func exileListIsHidden(zone string) bool {
	return zone != string(game.ZoneGraveyard)
}

// fileAbilityOffers splits a battlefield permanent's ability rows into
// the public half, left on the exported fields, and the controller's
// whole rows, filed under their seat for FilterViewFor to promote
// (#1369).
//
// Runs AFTER every stamp that writes into the rows — the mana stamps
// write through the slice in place — and allocates the public copies
// rather than blanking in place, because the controller's copy IS the
// slice already on the card. Nothing is filed, and nothing allocated,
// for a permanent whose rows carry no hidden list.
func (c *CardView) fileAbilityOffers(controller uuid.UUID) {
	// #3823: ask first, copy after. Almost no row is private, and the
	// public copies below were made for every permanent with a row on
	// every frame, then dropped.
	if !c.hasPrivateAbilityRow() {
		return
	}
	var act []ActivatedAbilityView
	var mana []ManaAbilityView
	private := false
	if len(c.ActivatedAbilities) > 0 {
		act = make([]ActivatedAbilityView, len(c.ActivatedAbilities))
		for i, a := range c.ActivatedAbilities {
			var p bool
			act[i], p = publicActivatedAbilityRow(a)
			private = private || p
		}
	}
	if len(c.ManaAbilities) > 0 {
		mana = make([]ManaAbilityView, len(c.ManaAbilities))
		for i, m := range c.ManaAbilities {
			var p bool
			mana[i], p = publicManaAbilityRow(m)
			private = private || p
		}
	}
	if !private {
		return
	}
	if c.abilityOffers == nil {
		c.abilityOffers = make(map[string]abilityOfferRows, 1)
	}
	c.abilityOffers[controller.String()] = abilityOfferRows{
		ActivatedAbilities: c.ActivatedAbilities,
		ManaAbilities:      c.ManaAbilities,
	}
	c.ActivatedAbilities = act
	c.ManaAbilities = mana
}

// hasPrivateAbilityRow reports whether any of the card's rows carries a
// list fileAbilityOffers must keep from other viewers. It asks the same
// two functions that make the public rows, on a stack copy of each row,
// so the two cannot disagree about what is private.
func (c *CardView) hasPrivateAbilityRow() bool {
	for i := range c.ActivatedAbilities {
		if _, p := publicActivatedAbilityRow(c.ActivatedAbilities[i]); p {
			return true
		}
	}
	for i := range c.ManaAbilities {
		if _, p := publicManaAbilityRow(c.ManaAbilities[i]); p {
			return true
		}
	}
	return false
}

// castFace names the printed half ONE cast surface is computed for
// (#992): its index on the card, the catalog key that half registers
// under (ADR 0034's "<oracle_id>#N") and the mana cost it prints.
//
// It is one parameter rather than three because the three always
// travel together and getting two of them from one face and the third
// from another is the bug it exists to prevent: Stomp's target clause
// priced against Bonecrusher Giant's {2}{R} would count the wrong
// Phyrexian symbols and size the wrong convoke budget.
type castFace struct {
	index    int
	key      string
	manaCost string
	// fused is a FUSED cast of both halves of a split card with fuse
	// (CR 702.102a, ADR 0103): key is game.FusedCatalogKey and
	// manaCost both halves' costs together.
	fused bool
}

// activeFace is the castFace for the half the view is SHOWING — every
// stamp that existed before #992. A pile's cards are front-up (CR
// 712.8a, MoveCard), so for all of them this is face 0 and the key is
// the bare oracle ID, exactly as the pre-#992 call sites passed.
func activeFace(c *CardView) castFace {
	cost := c.ManaCost
	// ADR 0103: a split card in a pile shows its WHOLE card (CR 709.4)
	// — both costs together — but the half a plain cast announces is
	// the one that is up, so its own printed cost is the one to price.
	if c.ActiveFace >= 0 && c.ActiveFace < len(c.Faces) && c.Layout == game.LayoutSplit {
		cost = c.Faces[c.ActiveFace].ManaCost
	}
	return castFace{
		index:    c.ActiveFace,
		key:      game.CatalogKeyForLayoutFace(c.oracleID, c.Layout, c.ActiveFace),
		manaCost: cost,
	}
}

// fusedFace is the castFace for a fused cast of a split card with
// fuse (ADR 0103): both halves at once, under the synthetic key.
func fusedFace(c *CardView) castFace {
	cost := ""
	for _, f := range c.Faces {
		cost += f.ManaCost
	}
	return castFace{key: game.FusedCatalogKey(c.oracleID), manaCost: cost, fused: true}
}

// castFaceOf is activeFace for a face the card is NOT showing, read
// off the projected face list.
func castFaceOf(c *CardView, i int) castFace {
	return castFace{
		index:    i,
		key:      game.CatalogKeyForLayoutFace(c.oracleID, c.Layout, i),
		manaCost: c.Faces[i].ManaCost,
	}
}

// stampCastableFaces files one caster's answer for every face of a
// multi-face card that a cast may actually choose, and returns
// nothing for the ~33,000 single-faced oracle IDs, which carry no
// `faces` on the wire at all (#992).
//
// `public` also writes the half every viewer sees. True for the piles
// stampLegalTargets walks on their OWNER's behalf — a graveyard, a
// library top, a hand, a command zone — and false for a foreign
// holder's stamps, where nothing about the answer is public because
// the seat it was computed for is not the seat the pile belongs to.
//
// The face list is game.CastableFaceGrantsLocked (CastableFacesUnder,
// plus a face a second permission opens, #4696), which is the same answer
// the bot enumerator walks (legal/cast.go): both halves of a modal
// DFC and of an adventure card, the front alone of a transform card,
// and exactly the faces a grant names when one does. A view that
// offered a face the enumerator does not would be a picker row
// CastSpell refuses with ErrInvalidFace.
//
// Caller must hold g.mu.
func stampCastableFaces(g *game.Game, caster uuid.UUID, c *CardView, kind game.ZoneKind, grant *game.CastPermission, public bool) {
	if len(c.Faces) < 2 {
		return
	}
	live, ok := liveCardForView(g, c)
	if !ok {
		return
	}
	// #4696: each face under the permission that opens it, which is the
	// one CastSpell finds for a cast of that face and the one the bot
	// enumerator walks it under (game.CastableFaceGrantsLocked): Vizier
	// of the Menagerie's creature spells beside an "instant and sorcery
	// spells" permission stamp both halves of Bonecrusher Giant, each
	// priced by its own permission.
	for _, fg := range g.CastableFaceGrantsLocked(caster, live, kind, grant) {
		i := fg.Face
		if i < 0 || i >= len(c.Faces) {
			continue
		}
		// ADR 0103, CR 702.127a: no surface for an aftermath half
		// outside a graveyard — the zone forbids its cast.
		if !game.FaceCastableFromZone(live, i, kind) {
			continue
		}
		s := castStampsFor(g, caster, c, castFaceOf(c, i), kind, fg.Permission)
		if public {
			s.applyPublicToFace(&c.Faces[i], kind)
		}
		c.Faces[i].stampsFor(caster, s)
		// #8034: what another face's cast does, from its own catalog key
		// (the face that is up is CardView.Purpose).
		if i != c.ActiveFace && c.Faces[i].Purpose == nil {
			face := live
			face.SetFace(i)
			c.Faces[i].Purpose = viewOfPurpose(game.CardPurposeOfPtr(&face))
		}
	}
	// ADR 0103, CR 702.102a: a split card with fuse in its owner's hand
	// also offers the fused cast of both halves.
	if kind == game.ZoneHand && grant == nil && game.HasFuse(live) && !game.FusedHalvesDeclareExtras(live.OracleID) {
		if c.Fused == nil {
			fused := game.FusedSpell(live)
			c.Fused = &CardFaceView{Name: fused.Name, TypeLine: fused.TypeLine, ManaCost: fused.ManaCost}
		}
		s := castStampsFor(g, caster, c, fusedFace(c), kind, grant)
		if public {
			s.applyPublicToFace(c.Fused, kind)
		}
		c.Fused.stampsFor(caster, s)
	}
}

// stampsFor is CardView.stampsFor for one printed face (#992).
func (f *CardFaceView) stampsFor(seat uuid.UUID, s castStamps) {
	if f.castOffers == nil {
		f.castOffers = make(map[string]castStamps, 1)
	}
	f.castOffers[seat.String()] = s
}

// castStampsFor fills the announce-time clauses ONE card offers ONE
// caster out of ONE zone: the target mode, the modes, the additional
// cost, the tap cost, the X notes, the alternative costs and the legal
// target set. It RETURNS the answer rather than writing it, so the
// same computation serves the public stamp, the zone owner's own and
// each foreign holder's.
//
// The one body, called once per zone (#978). It used to be inlined in
// stampLegalTargets' innermost loop, which walked hand, command, the
// graveyard and the library top — and so an exiled card that a
// CastPermission let its owner cast carried `target_mode` and
// `mana_cost` and nothing else, and the client's cast chain had to
// guess. Exile is a SHARED zone, so it could not simply be added to
// that per-seat loop; stampGrantedPermissions calls this instead, for
// the holder the engine named.
//
// `key` is the catalog key to read the card's clauses off, rather
// than the card's bare oracle ID, because a permission can name a
// FACE (ADR 0034): a defeated Siege's back face is a different entry
// with different modes and a different target clause, and the exile
// pile is showing the front.
//
// `grant` is the CastPermission that opens this zone for this caster,
// or nil. It is NOT a price: since #1012 the price question has one
// answer for the whole engine — game.CastOffersForLocked — and this
// function reads it rather than building a second list. The view used
// to stamp the grant's offer first and let a printed offer for the
// same zone overwrite the WHOLE slice, so a Gravecrawler in the
// graveyard under an Underworld Breach showed only what the card
// prints and the Breach's escape offer was gone from the picker even
// though resolveAlternativeCostLocked would have accepted it.
//
// Caller must hold g.mu.
func castStampsFor(g *game.Game, caster uuid.UUID, c *CardView, f castFace, kind game.ZoneKind, grant *game.CastPermission) castStamps {
	out := castStampsBaseFor(g, caster, c, f, kind, grant)
	// #3860: what each legal target would cost the caster to name, for a
	// board where something charges for it. Asked of the engine's own
	// accessor and only when a tax exists at all, so no board without
	// one pays for the walk.
	// #6206: or because the SPELL charges itself for each target
	// (Phyrexian Purge's "costs 3 life more to cast for each target").
	// Asked by the face's catalog key, so the cheap check still comes
	// before the live-card lookup.
	if g.TargetTaxesExistForEffect() || !game.LifePerTargetForKey(f.key).Empty() {
		if live, ok := liveCardForView(g, c); ok {
			live.SetFace(f.index)
			stampCastTargetTaxes(g, caster, live, &out)
		}
	}
	return out
}

// stampCastTargetTaxes writes the per-target life tax onto every target
// clause a spell's stamps carry: the card's own, its multi-clause
// statement, each mode's, and each alternative or optional cost that
// rewrites the clause. Caller must hold g.mu.
func stampCastTargetTaxes(g *game.Game, caster uuid.UUID, spell game.Card, out *castStamps) {
	seat := g.PlayerByIDForEffect(caster)
	stamp := func(v *LegalTargetsView) {
		if v == nil {
			return
		}
		for _, id := range v.Cards {
			uid, err := uuid.Parse(id)
			if err != nil {
				continue
			}
			tax := g.TargetTaxOnTargetForEffect(caster, spell, uid)
			if tax <= 0 {
				continue
			}
			if v.LifeTaxes == nil {
				v.LifeTaxes = make(map[string]int)
			}
			v.LifeTaxes[id] = tax
			if !g.CanPayLifeToCastOrActivateLocked(seat, tax) {
				v.LifeTaxesUnpayable = append(v.LifeTaxesUnpayable, id)
			}
		}
	}
	stampAll := func(single *LegalTargetsView, clauses []LegalTargetsView) {
		stamp(single)
		for i := range clauses {
			stamp(&clauses[i])
		}
	}
	stampAll(out.LegalTargets, out.Clauses)
	if out.Modes != nil {
		for i := range out.Modes.Options {
			o := &out.Modes.Options[i]
			stampAll(o.LegalTargets, o.Clauses)
		}
	}
	for i := range out.AlternativeCosts {
		a := &out.AlternativeCosts[i]
		stampAll(a.LegalTargets, a.Clauses)
	}
	for i := range out.OptionalCosts {
		o := &out.OptionalCosts[i]
		stampAll(o.LegalTargets, o.Clauses)
	}
	for i := range out.SpliceOffers {
		o := &out.SpliceOffers[i]
		stampAll(o.LegalTargets, o.Clauses)
	}
}

// castStampsBaseFor is castStampsFor before the target-tax pass.
func castStampsBaseFor(g *game.Game, caster uuid.UUID, c *CardView, f castFace, kind game.ZoneKind, grant *game.CastPermission) castStamps {
	key := f.key
	// #662 / #979: the source of a SPELL is the spell itself, so every
	// legal-target stamp below names the card rather than only its
	// caster — a creature with protection from red is off the picker
	// for a red spell and on it for a white one. Built here, once per
	// card, so every zone builds it the same way; a card cast off
	// somebody else's grant is still its own source.
	var out castStamps
	// #3625: a hand card under a pass-closed grant (LapseStaysInHand).
	out.ClosesOnPass = kind == game.ZoneHand && grant != nil && grant.LapseOnPass != ""
	src := castSourceOf(g, caster, c.InstanceID)
	// The engine's own card, faced the way the cast path would face
	// it (ADR 0034): a permission that names a face opens that face
	// and no other, so the gate below and the price list further down
	// both judge the half being cast rather than the one the pile
	// happens to be showing. `f` names that half — its index, its
	// catalog key and its printed cost — which the caller has already
	// resolved.
	//
	// SetFace before grantedFace, and both: #992 prices a face the
	// card is NOT showing, which is the other direction from a grant
	// naming one, and a grant that names a face still wins. SetFace
	// to the face already up is a no-op, so this is the same call the
	// pre-#992 line made for every stamp that has ever existed.
	//
	// A card the lookup cannot find is in no zone at all, which a
	// zone walk cannot produce; it stamps no gate and no offers
	// rather than guessing at either.
	live, haveLive := liveCardForView(g, c)
	if haveLive {
		live.SetFace(f.index)
		live = grantedFace(live, grant)
		if f.fused {
			live = game.FusedSpell(live)
		}
	}
	// S14: the announce-time target kind, read off the catalog entry
	// of the half being cast. Stamped HERE since #992 rather than
	// only in viewOfCard, because viewOfCard knows one face — the one
	// that is up — and a face picker needs the answer for the other.
	out.TargetMode = game.TargetModeFor(key)
	if ms := game.ModeSpecFor(key); ms != nil {
		out.Modes = viewOfCastModeSpec(g, caster, key, src, ms, grant.ExtraModesOrZero())
		castID, _ := uuid.Parse(c.InstanceID)
		stampEscalate(g, caster, castID, out.Modes, ms)
	}
	ac := game.AdditionalCostFor(key)
	xMaxRandomDiscard, hasXMaxRandomDiscard := 0, false
	if haveLive {
		// #6205: with every sacrifice the board imposes on this cast
		// (Drought) folded in, so the picker asks for the Swamps.
		ac, _ = g.ImposedSacrificeCastCostForEffect(caster, live, ac)
	}
	if !ac.Empty() {
		castUUID, _ := uuid.Parse(c.InstanceID)
		out.AdditionalCost = viewOfAdditionalCost(g, caster, castUUID, ac)
		if ac.DiscardX && ac.DiscardAtRandom {
			// S82: "discard X cards at random" (Devastating Dreams) asks
			// for X with nothing to pick, so the X picker's ceiling is the
			// card's own x_max: the hand the engine draws from, the
			// number CastSpell refuses above (CR 118.3).
			xMaxRandomDiscard = g.DiscardXCeilingForEffect(caster, castUUID, ac)
			hasXMaxRandomDiscard = true
		}
		// ADR 0100 §2: an either/or cost ships each branch in the same
		// shape, stamped with whether the viewer could pay it — the
		// predicate CastSpell and the enumerator ask, so a branch shown
		// payable is one the server accepts.
		for i := range ac.Either {
			b := viewOfAdditionalCost(g, caster, castUUID, &ac.Either[i])
			b.Key = ac.Either[i].Key
			b.Payable = haveLive && g.AdditionalCostBranchPayableLocked(caster, live, i)
			out.AdditionalCost.Branches = append(out.AdditionalCost.Branches, *b)
		}
	}
	// ADR 0073: the optional costs this card OFFERS. Stamped next to
	// the mandatory one and read by the same modal the alternative
	// costs open, because CR 601.2b announces all of them together.
	optional := game.OptionalCostsFor(key)
	if haveLive {
		// #3245: a permanent may grant this spell an optional cost
		// (Silverquill's casualty), appended after the card's own.
		optional = g.OptionalCostsForCastLocked(caster, live)
	}
	castUUID, _ := uuid.Parse(c.InstanceID)
	out.OptionalCosts = viewOfOptionalCosts(g, caster, castUUID, src, optional)
	// ADR 0202: the cards in the caster's hand that splice onto this
	// spell, asked of the engine's own offer walk.
	if haveLive {
		out.SpliceOffers = viewOfSpliceOffers(g, caster, src, live)
	}
	// ADR 0150 §5: assist's "choose another player", asked in the same
	// modal as the gift's opponent. The total is the engine's own
	// (AssistGenericLocked), so "up to {N}" is the cap the park uses.
	if haveLive {
		if most, players, ok := g.AssistOfferLocked(caster, live, kind); ok {
			out.Assist = &AssistOfferView{Max: most, Players: cardIDStrings(players)}
			if out.Assist.Players == nil {
				out.Assist.Players = []string{}
			}
		}
	}
	// #2581: the printed X ceiling, read for this caster now — the
	// count CastSpell will read as X is announced (CR 601.2b).
	//
	// #5207, CR 601.3b: and the card's own "as though it had flash if X
	// is N or less" when the printed cast is open only because of it —
	// the bound CastSpell then holds that cast to.
	var flashIf *game.FlashIf
	if haveLive {
		flashIf = g.FlashIfReliedOnLocked(caster, live, kind, grant.ForClaim(nil), nil, false)
	}
	ceiling, ok := flashIf.XCeilingUnder(g.SpellXCeilingForEffect(caster, key))
	// #6085, CR 202.3e: and a ban on mana value (Lavinia, Azorius
	// Renegade), which CastSpell's gate reads with the announced X.
	if haveLive {
		if c, gated := g.CastGateXCeilingForEffect(caster, live, kind); gated && (!ok || c < ceiling) {
			ceiling, ok = c, true
		}
	}
	if hasXMaxRandomDiscard && (!ok || xMaxRandomDiscard < ceiling) {
		ceiling, ok = xMaxRandomDiscard, true
	}
	if ok {
		out.XMax = &ceiling
	}
	// #5458 (S82), CR 107.3c: a spell whose X is one opponent's count
	// (Spoils of War) offers exactly the counts.
	if dx := game.DefinedXFor(key); dx != nil {
		out.XValues = g.DefinedXValuesForEffect(caster, dx)
		if out.XValues == nil {
			out.XValues = []int{}
		}
	}
	// S22: convoke / waterbend. Stamped before the target clause
	// because the caster pays it first, and the count of a "X target
	// creatures" clause depends on what they paid.
	tc := game.TapPermanentsCostFor(key)
	if haveLive {
		// A permanent may grant this spell convoke (Hoarding Broodlord's
		// "spells you cast from exile", Dazzling Theater's creature spells).
		// #3989: a permission priced by waterbending (Hama) owes its own.
		tc = g.TapPermanentsCostForGrantLocked(caster, live, kind, grant)
	}
	if !tc.Empty() {
		out.TapCost = viewOfTapCost(g, caster, f.manaCost, tc)
		// #7734: a plain convoke or improvise is capped by the total cost
		// after the board's modifiers, as CastSpell caps it, priced for
		// the default announcement out of this zone. So a Thalia's {1} is
		// in the picker's cap and a Goblin Electromancer's {1} off is not. A
		// cast that can't be priced without a claim keeps the printed cap.
		if haveLive && !tc.HasChain() && tc.Extra == "" && !tc.InCost {
			if n, ok := g.CastTapBudgetForEffect(caster, live, game.CastSpellParams{FromZone: delveZoneWire(kind), Face: f.index}); ok {
				out.TapCost.Max = n
			}
		}
	}
	// ADR 0100 §4: delve. The options walk is the engine's own
	// (DelveOptionsForEffect) and the hint is CastPrice.DelveBudget for
	// the default announcement out of this zone, so neither is a
	// second answer to "how many may I exile".
	if haveLive && g.DelveForLocked(caster, live) {
		out.Delve = viewOfDelve(g, caster, live, kind, f.index)
	}
	// S82 GAP12: loyalty spent as mana of any colour, read off the
	// permission this cast claims, as the engine's validator reads it.
	if haveLive && grant != nil && grant.LoyaltyAsAnyColor {
		out.LoyaltyPay = viewOfLoyaltyPay(g, caster, live, kind, f.index)
	}
	// #6715: what a planeswalker could remove the turn it lands.
	if haveLive {
		out.LandingAbilities = landingAbilitiesOf(g, src, live)
	}
	// #746: the printed clauses of a per-target price, for the X
	// picker's note.
	out.TargetCostNotes = game.TargetPricedCostClauses(key)
	// #760, ADR 0073 §7: the one cast gate's view stamp. The SAME
	// function CastSpell and the bot enumerator call, so the client
	// can never render a cast button the server would refuse.
	//
	// The zone the card sits in is the zone a cast would come out of,
	// which is what makes Grafdigger's Cage answerable here at all —
	// and, since #978, answerable for exile and the library top as
	// well, because they reach this function too.
	//
	// #1439: a LAND never asks this gate, matching CastSpell — a land
	// play is a special action (CR 305.1), not a cast, and every
	// clause the gate enforces is written about casting. Without this
	// a Rule of Law or Grafdigger's Cage stamped `cant_cast` onto a
	// land, which `castIsForbidden` and friends would then read as
	// "this land can't be played" even though it always could.
	// #1012's price list, read here so the gate below can judge the
	// face the cast would put on the stack (castGateFace). It is
	// stamped further down.
	//
	// #5081: each with the permission a cast claiming it is made under,
	// which is not always `grant` (Green Goblin's granted mayhem beside
	// Muldrotha): the timing and per-type stamps below judge each offer
	// under its own, as CastSpell and the bot enumerator do.
	var offerGrants []game.OfferGrant
	var offers []*game.AlternativeCost
	if haveLive {
		offerGrants = g.CastOfferGrantsForLocked(caster, live, kind, grant)
		for _, og := range offerGrants {
			offers = append(offers, og.Offer)
		}
	}
	gated := castGateFace(live, offers)
	if haveLive && !live.IsLand() {
		out.CantBeCountered = g.CastCantBeCounteredLocked(caster, live) // #9047
	}
	if haveLive && !live.IsLand() {
		if err := g.CastGateLocked(caster, gated, kind, game.CastSpellParams{}); err != nil {
			// A card the gate refuses is not a cast surface, whatever
			// opened the zone — but the bit itself is derived below,
			// once, out of this refusal and the price list together.
			out.CantCast = cantCastReason(err)
		} else if oos, ok := game.OutOfScope(gated.OracleID); ok && oos.CantCast {
			// #8353: CastSpell refuses its cost (ErrUnparseableCost), so
			// the card says why instead of offering a cast.
			out.CantCast = oos.Note
		}
	}
	// ADR 0109 §4: a LAND asks the land-play gate instead (CR 305.1: a
	// play is not a cast), the function castSpellLocked and the
	// enumerator call, and the clause that refuses it rides the same
	// `cant_cast` field, so the client's tooltip says "Players can't play
	// lands — Territorial Dispute" with no new field. castableNow reads
	// the same gate for a land in a graveyard, exile or a library top.
	if haveLive && live.IsLand() {
		if err := g.LandPlayGateLocked(caster, live, kind); err != nil {
			out.CantCast = cantPlayLandReason(err)
		}
	}
	// #916: the ceiling on the cast's `phyrexian_life`. Read off the
	// EFFECTIVE cost — the commander tax is generic and cost
	// modifiers add generic, so the two agree today, and reading the
	// effective one keeps them agreeing if that ever stops being
	// true.
	out.PhyrexianSymbols, out.PhyrexianGranted = lifePayableSymbolsIn(g, caster, f.manaCost)
	spec := game.TargetSpecFor(key)
	// #1012: THE list of CR 118.9 prices this cast may claim out of
	// this zone, from the one function that answers the question for
	// the engine, the bot enumerator and the view. A nil entry is the
	// printed mana cost, present only when a cast that claims nothing
	// would be accepted from here.
	//
	// The view used to answer it twice and get three different
	// answers: AlternativeCostsOfferedFromZone for the printed
	// offers, a wholesale overwrite of the grant's offer, and
	// silence about whether the printed cost was on the menu at all.
	// Stamped before the early-out below, because a card can offer a
	// price without having any target clause of its own. (Read above,
	// before the gate.)
	var faced *game.Card
	if haveLive {
		faced = &live
	}
	out.AlternativeCosts = viewOfAlternativeCosts(g, caster, src, c.InstanceID, f.manaCost, spec, faced, kind, offerGrants)
	if kind == game.ZoneHand && haveLive && game.HasFlashback(live) {
		// #6639: what the graveyard cast will cost once the card is there.
		if ac := game.AlternativeCostByKey(key, "flashback"); flashbackManaOnly(ac) {
			out.FlashbackCost = ac.ManaCost
		} else if ac != nil && ac.Life > 0 {
			// #7242: mana and life, and nothing else (Deep Analysis).
			bare := *ac
			bare.Life = 0
			if flashbackManaOnly(&bare) {
				out.FlashbackCost, out.FlashbackLife = ac.ManaCost, ac.Life
			}
		}
	}
	if kind == game.ZoneHand && haveLive && !live.FaceDown {
		// #6639: jump-start's and retrace's graveyard casts, which add a
		// discard to the mana.
		if ac := game.AlternativeCostByKey(key, game.AltCostKeyJumpStart); recastManaAndDiscard(ac) {
			out.JumpStartCost = ac.ManaCost
		}
		if ac := game.AlternativeCostByKey(key, game.AltCostKeyRetrace); recastManaAndDiscard(ac) {
			out.RetraceCost = ac.ManaCost
		}
	}
	// #1012: and the wire says so when the printed cost is not one of
	// them. `castable_here` is one bit and means "you may cast this
	// from here", never "you may cast this from here for the cost in
	// the corner" — a Faithless Looting in the graveyard is castable
	// at its flashback cost and at no other, and the client had to
	// infer that from the shape of the offer list.
	out.AlternativeCostRequired = len(offers) > 0 && !printedCostAmong(offers)
	// #1686: a second, timing-aware signal beside the zone-and-
	// payability answer above — see PrintedCostTimingClosed's doc for
	// why it is not folded into `offers` itself. Only asked at all when
	// there is at least one alternative cost to disagree with the
	// printed one — the picker never opens over a card with nothing
	// else to offer (afterFace, client-side), so a plain sorcery with
	// no offers gains no stamp here, and the overwhelming majority of
	// cards in every fixture are untouched. The printed claim is asked
	// about only when it is one of the prices at all (skipped when
	// AlternativeCostRequired already refuses it for a different
	// reason); each offer is asked about under the SAME per-claim
	// narrowing (CastPermission.ForClaim) CastSpell applies before its
	// own timing check, so the picker and the announce path cannot
	// disagree.
	//
	// #5363, CR 601.3c: a card with an optional cost that opens the
	// window when announced (`opens_flash`) is asked each claim's timing
	// twice: closed even with that cost announced is `timing_closed`, and
	// open only with it is `opens_flash_required`, so the picker keeps the
	// claim, pre-selects the cost and can say why. Every other card is
	// asked once, as before.
	optionalFlash := haveLive && game.AnyOptionalCostOpensCastWindow(g.OptionalCostsForCastLocked(caster, live))
	claimTiming := func(face game.Card, perm *game.CastPermission, offer *game.AlternativeCost) (closed, needsFlash bool) {
		if g.CastTimingForOfferOpenLocked(caster, face, kind, perm, offer) {
			return false, false
		}
		if optionalFlash && g.CastTimingForCastOpenLocked(caster, face, kind, perm, offer, true) {
			return false, true
		}
		return true, false
	}
	if haveLive && len(out.AlternativeCosts) > 0 {
		if !out.AlternativeCostRequired {
			out.PrintedCostTimingClosed, out.OpensFlashRequired = claimTiming(live, grant.ForClaim(nil), nil)
		}
		for i := range out.AlternativeCosts {
			for _, og := range offerGrants {
				if o := og.Offer; o != nil && o.Key == out.AlternativeCosts[i].Key {
					// ADR 0107 §4: a disturb offer is timed as the back
					// face it casts, as CastSpell times it.
					out.AlternativeCosts[i].TimingClosed, out.AlternativeCosts[i].OpensFlashRequired = claimTiming(o.CastFaceOf(live), og.Permission.ForClaim(o), o)
					break
				}
			}
		}
	} else if optionalFlash && !out.AlternativeCostRequired {
		// #5363: a card with no alternative cost still opens the picker
		// for its optional costs, so the printed claim's half is stamped
		// for it too (printed_cost_timing_closed stays the alternative-
		// cost picker's alone, as #1686 scoped it).
		_, out.OpensFlashRequired = claimTiming(live, grant.ForClaim(nil), nil)
	}
	// #1015: and THE cast-surface bit, derived here because this is
	// the one place that knows both halves of it — the prices this
	// cast may claim, and the ADR 0073 §7 gate. An empty price list
	// is a real answer: a card whose only path out of this zone is an
	// offer the caster cannot pay (an escape card in a graveyard too
	// small to pay for it) is not a cast surface, and marking one was
	// a button the announce path refused with ErrCastCostRequired.
	//
	// Hand and the command zone never carry the bit: every card in
	// them is a cast candidate and an always-true flag would be noise
	// the client had to ignore. Exile carries it since #1389, for the
	// castable-from-exile strip.
	//
	// #1407: in EVERY zone that carries it, a LAND is answered by the
	// land-play rule rather than by the spell rules (castableNow). A
	// land is played, not cast (CR 305.1, CR 116.2a): the land drop
	// is part of its window and no timing statement reaches it.
	//
	// #1195: and the THIRD input, game.CastTimingOpenLocked — the one
	// CR 307.1 read CastSpell and the bot enumerator also call. Until
	// it was added, a flashback SORCERY in a graveyard was marked a
	// cast surface in an opponent's end step and the announce path
	// refused it with ErrSorcerySpeedRequired; a Vedalken Orrery on
	// the board was invisible to this bit in the other direction. The
	// predicate folds the card's own timing, the permission's ADR 0066
	// override, the per-player grants and the per-player restrictions
	// in CR 101.2's order, so the client cannot render a cast button
	// out of a rule it reimplemented.
	// #2167: the types a per-type permission lets this face spend — the
	// engine's own list, the one the enumerator walks. A face with no
	// type left under any price it may claim is no cast surface, whatever
	// else opens it. The list stamped is the printed cast's, or the first
	// price's that has one (a bestow cast, whose Aura spell is an
	// enchantment, may have a type left when the creature does not).
	typesOK := true
	if haveLive {
		typesOK = false
		for _, og := range offerGrants {
			o := og.Offer
			types, ok := g.PermissionTypeOptionsLocked(caster, live, kind, og.Permission, o)
			if !ok {
				continue
			}
			if !typesOK && types[0] != "" {
				out.PermissionTypes = types
			}
			typesOK = true
			if o == nil {
				break
			}
		}
		if len(offers) == 0 {
			typesOK = true
		}
	}
	switch kind {
	case game.ZoneGraveyard, game.ZoneLibrary, game.ZoneOutside, game.ZoneBattlefield:
		// ZoneOutside (#3955): the owner's sideboard card under a cast
		// permission, the one way it is ever a cast surface.
		// ZoneBattlefield (S11-09): a face-down permanent's card cast from
		// the battlefield (spellmorph), stamped for its controller alone
		// (stampBattlefieldCasts).
		out.CastableHere = haveLive && typesOK && castableNow(g, caster, gated, kind, grant, out.CantCast, offerGrants)
		if kind == game.ZoneOutside && haveLive {
			// The sideboard tab's price tag, as the exile strip's.
			out.CastPrices = viewOfCastPrices(g, caster, live, offers, kind)
		}
	case game.ZoneHand:
		// #5922: a card in ANOTHER seat's hand that a standing rule over
		// that hand opens (Sen Triplets). Reached only through
		// stampGrantedPermissions, filed under the holder's seat; the
		// owner's own hand cards never carry the bit, as before.
		if grant.ForeignHandRule() {
			out.CastableHere = haveLive && typesOK && castableNow(g, caster, gated, kind, grant, out.CantCast, offerGrants)
		}
		// tap92 (#9666): the owner's own hand card, priced when a cost
		// modifier moves its printed path off the printed cost (Thalia,
		// Guardian of Thraben, Sphere of Resistance, a Medallion). A
		// counterspell has no cast on offer with an empty stack, so this
		// is the only place its owner's seat can read what it will cost
		// to hold it up. Absent on every other hand card, so the frame
		// is unchanged on a board with no modifier.
		if haveLive && !live.IsLand() && live.Owner == caster && grant == nil {
			if prices := viewOfCastPrices(g, caster, live, offers, kind); handPriceMoved(prices) {
				out.CastPrices = prices
			}
		}
	case game.ZoneExile:
		// #1389: exile joins them, for the castable-from-exile strip.
		// A seat reaches this only through stampGrantedPermissions,
		// which asks the engine for a LIVE permission first, so warp's
		// and foretell's "on a later turn" never gets here early.
		if haveLive {
			out.CastableHere = typesOK && castableNow(g, caster, gated, kind, grant, out.CantCast, offerGrants)
			out.CastPrices = viewOfCastPrices(g, caster, live, offers, kind)
		}
	case game.ZoneCommand:
		// #2202: the command zone gets the price and not the bit. A
		// commander sits in the same strip as the exile cards, and its
		// tag is the commander tax (CR 903.8) plus every cost modifier
		// — the engine's own total, so a Medallion's discount is in it
		// and the client never multiplies a cast count by two. Whether
		// it is castable NOW stays the move list's answer, as it always
		// was for this zone.
		if haveLive {
			out.CastPrices = viewOfCastPrices(g, caster, live, offers, kind)
		}
	}
	// S9-12: a chosen-colour reduction (Lona) on this cast.
	if haveLive {
		out.ReductionColors = g.ChosenReductionColorsForEffect(caster, live, kind)
	}
	if spec == nil {
		// #5458: a spell with no target that names a creature type as it
		// is cast (Caller of the Hunt's additional cost) still asks for it.
		out.CastCreatureTypes = viewOfUntargetedCastCreatureTypes(g, src)
		return out
	}
	// #5207, CR 601.3b: a printed cast open only because of the card's
	// own "as though it had flash if it targets <what>" is announced
	// under that clause, so the picker offers only what CastSpell takes.
	spec = flashIf.TargetSpecUnder(spec)
	out.LegalTargets = viewOfTargetClause(g, src, "", g.LegalTargetsForEffect(src, spec), spec)
	out.Clauses = viewOfClauses(g, src, spec)
	out.CastCreatureTypes = viewOfCastCreatureTypes(g, src, spec)
	return out
}

// viewOfCastCreatureTypes is CastSurfaceView.CastCreatureTypes (#6245):
// for a spell that names a creature type as it is cast, each candidate
// type with the clause's legal cards when the spell has that type
// stamped, as CastSpell stamps it. Nil for every other spell. Caller must
// hold g.mu.
func viewOfCastCreatureTypes(g *game.Game, src game.TargetSource, spec *game.TargetSpec) []BeholdTypeOption {
	if src.Object == nil || spec == nil || !game.ChoosesCreatureTypeAsCast(*src.Object) {
		return nil
	}
	var out []BeholdTypeOption
	for _, t := range g.CastCreatureTypeCandidatesForEffect() {
		typed := *src.Object
		typed.NamedTribe = t
		tsrc := src
		tsrc.Object = &typed
		lt := g.LegalTargetsForEffect(tsrc, spec)
		if len(lt.Cards) == 0 {
			continue
		}
		out = append(out, BeholdTypeOption{Type: t, Cards: cardIDStrings(lt.Cards)})
	}
	return out
}

// viewOfUntargetedCastCreatureTypes is CastSurfaceView.CastCreatureTypes
// for a spell that names a creature type as it is cast and has no target
// clause (#5458, Caller of the Hunt): every type worth offering
// (Game.CastCreatureTypeOptionsForEffect), each with the creatures of that
// type on the battlefield now, which the picker counts. Nil for every
// other spell. Caller must hold g.mu.
func viewOfUntargetedCastCreatureTypes(g *game.Game, src game.TargetSource) []BeholdTypeOption {
	if src.Object == nil || !game.ChoosesCreatureTypeAsCast(*src.Object) {
		return nil
	}
	types := g.CastCreatureTypeOptionsForEffect(*src.Object)
	out := make([]BeholdTypeOption, 0, len(types))
	for _, t := range types {
		cards := []string{}
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.IsCreature() && c.HasSubtype(t) {
				cards = append(cards, c.InstanceID.String())
			}
		}
		out = append(out, BeholdTypeOption{Type: t, Cards: cards})
	}
	return out
}

// castGateFace is the face a cast surface's gate and timing are judged
// by: the card as it sits in its zone, unless every price the cast may
// claim from here casts one other face — a disturb card in its owner's
// graveyard (ADR 0107 §4), whose only cast is its back face (CR
// 712.11a). The spell is then that face (CR 712.8c), so Steel Golem's
// "You can't cast creature spells" refuses Hook-Haunt Drifter and not
// Spectral Binding, as CastSpell does. A mixed list (a disturb offer
// beside a granted escape of the front face) keeps the front face:
// cant_cast is one answer for the card, and the announce path judges
// each claim itself.
func castGateFace(live game.Card, offers []*game.AlternativeCost) game.Card {
	face := 0
	for _, o := range offers {
		if o == nil || o.CastsFace == 0 || (face != 0 && o.CastsFace != face) {
			return live
		}
		face = o.CastsFace
	}
	if face == 0 {
		return live
	}
	return offers[0].CastFaceOf(live)
}

// phyrexianSymbolsIn counts CR 107.4's "or 2 life" symbols in a cost
// string — the ceiling on the `phyrexian_life` an announcement may
// claim (#916). One parse, three readers: a castable card, an
// alternative cost offer and an activated ability, so the client is
// never handed two different answers to the same question.
//
// An unparseable cost counts zero rather than erroring: the cast or
// activation is refused with ErrUnparseableCost long before any
// payment is announced (#289), so there is no life half to offer and
// nothing for the view to say about it.
//
// ADR 0131: counted as `payer` will pay it, so a symbol K'rrik makes
// payable with life is in the total (the ceiling on `phyrexian_life`)
// and in `granted`, the part of it that is not printed. The same
// function the payment marks the symbols with, so the client's ceiling
// is the engine's.
func phyrexianSymbolsIn(g *game.Game, payer uuid.UUID, costStr string) (total, granted int) {
	if costStr == "" {
		return 0, 0
	}
	cost, err := game.ParseCost(costStr)
	if err != nil {
		return 0, 0
	}
	cost = g.LifeGrantedCostForEffect(payer, cost)
	return cost.PhyrexianSymbols(), cost.LifeGrantedSymbols()
}

// lifePayableSymbolsIn is phyrexianSymbolsIn for the cost of a spell or
// of an activated ability that isn't a mana ability: zero while "players
// can't pay life to cast spells or to activate abilities that aren't
// mana abilities" is live (Karn's Sylex, #5660), so the client offers no
// "or 2 life" payment the engine refuses. A mana ability's cost, a tax
// and a pay-unless cost keep phyrexianSymbolsIn.
//
// The world rule is a walk of the battlefield, and the view asks this per
// ability row, so it is asked only for a cost that has a symbol to zero
// (#6753): nearly none do.
func lifePayableSymbolsIn(g *game.Game, payer uuid.UUID, costStr string) (total, granted int) {
	total, granted = phyrexianSymbolsIn(g, payer, costStr)
	if (total > 0 || granted > 0) && g.CantPayLifeToCastOrActivateForEffect() {
		return 0, 0
	}
	return total, granted
}

// castableNow is `castable_here` for a card in a graveyard, on a
// library top or in exile: no cast gate refuses it, a price is
// claimable, and game.CastTimingOpenLocked says the window is open.
//
// A LAND is answered by the land-play rule instead (#1389 for exile,
// #1407 for the graveyard and the library top). Playing a land is a
// special action, not a cast (CR 305.1, CR 116.2a), so the inputs are
// the ones CastSpell's land branch refuses with. Whether the zone is
// open at all is the caller's gate: a graveyard or library card
// reaches castStampsFor only under a permission or its own text, and
// an exiled one only under a live permission.
//
//   - a cast-only grant strands it (Ragavan, Realmwalker) —
//     ErrNoPlayPermission;
//   - CR 305.1's window and a land drop left (CR 305.2), through
//     game.LandPlayOpenForEffect — never CastTimingOpenLocked, whose
//     timing statements (an Orrery, Dosan) are written about casting
//     and must not reach a land. The drop is the half the spell rules
//     missed: a land a Courser opens stayed lit after the turn's land
//     was played, and the button was refused with
//     ErrLandDropUnavailable.
//
// Caller must hold g.mu.
func castableNow(g *game.Game, caster uuid.UUID, card game.Card, kind game.ZoneKind, grant *game.CastPermission, cantCast string, offers []game.OfferGrant) bool {
	// #1474: a card an effect has paused on its way out — a commander
	// Bojuka Bog is exiling while its owner answers CR 903.9 — is
	// neither cast nor played until the answer is in. The same gate
	// CastSpell asks first, and the enumerator agrees because the
	// prompt blocks the table.
	if g.CardExitPausedForEffect(card.InstanceID) {
		return false
	}
	if card.IsLand() {
		if grant != nil && grant.CastOnly {
			return false
		}
		// ADR 0109 §4: "can't" beats "can" — the land-play gate, before
		// the window and the drop.
		if g.LandPlayGateLocked(caster, card, kind) != nil {
			return false
		}
		return g.LandPlayOpenForEffect(caster)
	}
	// ADR 0100 §2, CR 601.2h: "Unpayable costs can't be paid" — a card
	// whose every either/or branch is out of reach is not castable here.
	// True for every card without branches.
	return cantCast == "" && len(offers) > 0 && castTimingOpenForAnyOffer(g, caster, card, kind, grant, offers) &&
		g.AnyAdditionalCostBranchPayableLocked(caster, card)
}

// castTimingOpenForAnyOffer is the timing half of castableNow: the
// window is open for the cast as a whole, or for one of its offers
// that carries its own "as though it had flash" (CR 601.3c, Primal
// Prayers) or sneak's declare-blockers window (CR 702.190a, #4586),
// judged as CastSpell would judge that claim: under the permission that
// claim is made under (game.OfferGrant, #5081).
func castTimingOpenForAnyOffer(g *game.Game, caster uuid.UUID, card game.Card, kind game.ZoneKind, grant *game.CastPermission, offers []game.OfferGrant) bool {
	if g.CastTimingOpenLocked(caster, card, kind, grant) {
		return true
	}
	for _, og := range offers {
		if o := og.Offer; o.OpensOwnCastWindow() && g.CastTimingForOfferOpenLocked(caster, card, kind, og.Permission.ForClaim(o), o) {
			return true
		}
	}
	// CR 601.3c: an optional cost that opens the window (Quantum
	// Reduction's teamwork) makes the card castable here for the caster
	// who announces it; the announce path holds the cast to it.
	if game.AnyOptionalCostOpensCastWindow(payableOpeningCosts(g, caster, card)) {
		for _, og := range offers {
			if g.CastTimingForCastOpenLocked(caster, card, kind, og.Permission.ForClaim(og.Offer), og.Offer, true) {
				return true
			}
		}
	}
	return false
}

// payableOpeningCosts is the card's optional costs that open the
// instant-speed window (AdditionalCost.AsThoughFlash, CR 601.3c) and that
// the caster could announce right now: a teamwork cost the untapped
// creatures cannot reach opens nothing, and neither does a sacrifice
// with nothing to sacrifice (offering, CR 702.48a), as the enumerator,
// which drops the unpayable set, agrees.
func payableOpeningCosts(g *game.Game, caster uuid.UUID, card game.Card) []game.AdditionalCost {
	var out []game.AdditionalCost
	for _, oc := range g.OptionalCostsForCastLocked(caster, card) {
		if !oc.AsThoughFlash || (oc.Teamwork != 0 && !g.TeamworkPayableForEffect(caster, oc.Teamwork)) {
			continue
		}
		// #5657, CR 118.3: nor does an offering with no permanent to
		// sacrifice.
		if oc.Sacrifice != nil && len(g.SacrificeCostCandidatesForEffect(caster, uuid.Nil, oc.Sacrifice)) < game.SacrificeCostCount(oc.Sacrifice) {
			continue
		}
		out = append(out, oc)
	}
	return out
}

// viewOfCastPrices prices every offer a cast out of `kind` may claim —
// exile (#1389) or the command zone (#2202) — through
// game.PriceCastForEffect, the pricer CastSpell's
// payment, the auto-tap preview and the bot enumerator read, so the
// strip's badge cannot name a number the auto-tapper then disagrees
// with. `offers` is castStampsFor's own game.CastOffersForLocked list;
// a nil entry is the path that claims no alternative cost.
//
// Priced with no targets and X = 0, as the auto-tap preview's first
// readout is: a per-target surcharge (strive) reads as its one-target
// price, and an {X} stays in the string.
//
// Cheapest first by mana value, then by life, so the client's badge is
// entry 0. A land has no price (it is played, not cast) and gets nil.
//
// Caller must hold g.mu.
func viewOfCastPrices(g *game.Game, caster uuid.UUID, card game.Card, offers []*game.AlternativeCost, kind game.ZoneKind) []CastPriceView {
	if card.IsLand() {
		// S82 GAP9 (Q24 a): a land commander's play from the command zone
		// costs its commander tax and nothing else, so that is its tag.
		if kind == game.ZoneCommand {
			if tax := g.LandCommanderTaxForEffect(caster, card); tax > 0 {
				return []CastPriceView{{Label: "Commander tax", Cost: fmt.Sprintf("{%d}", tax)}}
			}
		}
		return nil
	}
	type priced struct {
		v  CastPriceView
		mv int
	}
	var rows []priced
	for _, o := range offers {
		params := game.CastSpellParams{FromZone: delveZoneWire(kind), Face: card.ActiveFace}
		var v CastPriceView
		if o != nil {
			params.AlternativeCost = o.Key
			v.AlternativeCost = o.Key
			v.Label = o.Label
			v.Life = o.Life
			v.Energy = o.Energy
		}
		price, err := g.PriceCastForEffect(caster, card, params)
		if err != nil {
			// A price the engine cannot compute is a cast it would
			// refuse; showing a guess would be worse than no badge.
			continue
		}
		// #6151: a commander tax paid in life (Liesa) rides the price's
		// life, as an offer's own life does.
		v.CommanderTaxLife = g.CommanderTaxLifeForEffect(caster, card, params.FromZone)
		v.Life += v.CommanderTaxLife
		v.Cost = price.Total.String()
		if v.Cost == "" {
			v.Cost = "{0}"
		}
		// The printed cost, untouched: the cost string this cast pays
		// is the one in the corner (an airbend {2} on a two-drop is;
		// a granted flashback at "its mana cost" is), no modifier
		// moved it, and no life rides on top.
		//
		// #2202: and no commander tax. Base already carries the tax
		// (CR 903.8 is part of the 601.2f total, before the
		// modifiers), so "Total == Base" alone called a taxed
		// commander's price printed. Asked of the command zone only.
		// A grant's "spend mana as though any colour" widening (#1928)
		// leaves both strings as printed, so it never moves the badge.
		v.Printed = price.Paid == price.Printed && v.Life == 0 && v.Energy == 0 &&
			price.Total.String() == price.Base.String() &&
			(kind != game.ZoneCommand || untaxed(price))
		rows = append(rows, priced{v: v, mv: price.Total.ManaValue()})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].mv != rows[j].mv {
			return rows[i].mv < rows[j].mv
		}
		if rows[i].v.Life != rows[j].v.Life {
			return rows[i].v.Life < rows[j].v.Life
		}
		return rows[i].v.Energy < rows[j].v.Energy
	})
	var out []CastPriceView
	for _, r := range rows {
		out = append(out, r.v)
	}
	return out
}

// handPriceMoved reports whether a hand card's price list is worth
// stamping: its printed path (the entry that claims no alternative cost)
// is there and is not the printed cost.
func handPriceMoved(prices []CastPriceView) bool {
	for _, p := range prices {
		if p.AlternativeCost == "" {
			return !p.Printed
		}
	}
	return false
}

// untaxed reports whether a command-zone price is the cost string the
// cast pays with nothing layered on it, the commander tax being the
// one thing that can be (#2202). Compared as parsed costs so the
// printed string and its canonical rendering agree.
func untaxed(price game.CastPrice) bool {
	paid, err := game.ParseCost(price.Paid)
	if err != nil {
		return false
	}
	return price.Base.String() == paid.String()
}

// ProtectionView is one "protection from <quality>" on a permanent,
// parsed by game.ProtectionQualities so nothing downstream has to
// read the token. #662, CR 702.16.
type ProtectionView struct {
	// Printed is the quality as the CARD prints it — "red",
	// "Demons", "artifacts", "everything". The badge tooltip's text,
	// which is why the engine's token keeps the card's own spelling
	// and plural instead of a canonical singular.
	Printed string `json:"printed"`
	// Kind is which characteristic of a source the quality is
	// compared against: "color", "card_type", "subtype",
	// "everything", "player", "mana_value_at_most" (Value is the
	// bound N, #2181), "ring_bearer" (#2145), "opponents" (#2745),
	// "mana_value_odd", "mana_value_even", "multityped_creatures" or
	// "noncreature_permanents" (#4307), "multicolored" (#4834),
	// "mana_value_at_least" (Value is the bound N), "colored_spells" or "colorless"
	// (a source with no colour, #5650).
	// Stable tokens; see
	// game.ProtectionQualityKind.
	Kind string `json:"kind"`
	// Value is what the rules actually compare — the wire colour
	// ("R"), the lowercase card type ("artifact"), the canonical
	// singular subtype ("Demon"). Empty for "everything", which
	// compares nothing.
	//
	// For "player" (CR 702.16k, #980) it is the chosen seat's id, and
	// the comparison is against the SOURCE'S CONTROLLER rather than
	// against any characteristic of it. An id and not a name: this is
	// the rules value, the same shape CardView.controller carries, and
	// the client resolves seats to names the way it already does.
	// `printed` stays "the chosen player" — the display string never
	// holds a UUID.
	//
	// Empty for a player quality whose permanent has not been answered
	// yet, which reads correctly as "protected from nobody".
	//
	// For "opponents" (#2745) it is the seat that HAS the protection:
	// a source matches when its controller is any other seat.
	Value string `json:"value,omitempty"`
}

// viewOfProtection projects a card's parsed protections. Nil for the
// overwhelming majority of cards, which have none.
func viewOfProtection(c *game.Card) []ProtectionView {
	qs := game.ProtectionQualities(c)
	if len(qs) == 0 {
		return nil
	}
	out := make([]ProtectionView, 0, len(qs))
	for _, q := range qs {
		v := ProtectionView{
			Printed: q.Printed,
			Kind:    q.Kind.String(),
			Value:   q.Value,
		}
		// CR 702.16k: the player quality's rules value is a seat, and
		// it lives on the quality rather than in the token because the
		// token names no seat. ProtectionQualities has already
		// resolved it off the permanent (#980).
		if q.Player != uuid.Nil {
			v.Value = q.Player.String()
		}
		// "Each of your opponents" (#2745): the seat whose opponents
		// these are, so the client compares a source's controller
		// against it the same way.
		if q.Holder != uuid.Nil {
			v.Value = q.Holder.String()
		}
		out = append(out, v)
	}
	return out
}

// BlockRefusalView is one entry of CardView.BlockRefusals (#3898): an
// attacker this creature could not block on its own right now.
type BlockRefusalView struct {
	Attacker string `json:"attacker"`
	// Reason is the illegal_block reason token (game.BlockReason).
	Reason string `json:"reason"`
	// Message is the refusal's sentence, as the illegal_block frame
	// would carry it to the creature's controller.
	Message string `json:"message"`
}

// AttackTargetRestrictionView is one CR 508.1c restriction on whom a
// creature may attack (ADR 0106 §2, #1794), resolved for the client:
// the player it names, and whether it also covers planeswalkers that
// player controls.
type AttackTargetRestrictionView struct {
	// Player is the seat the creature can't attack — its owner, read
	// live off the creature (CR 108.3), so a copy names its own owner;
	// or, on an Unless row, an opponent who controls none of Unless.
	Player string `json:"player"`
	// Planeswalkers adds "or planeswalkers <player> controls".
	Planeswalkers bool `json:"planeswalkers,omitempty"`
	// Source names the permanent whose text imposes it, for the chip's
	// tooltip.
	Source string `json:"source,omitempty"`
	// Unless is set on a "can't attack unless defending player controls
	// <X>" row (ADR 0107 §2, #1879): the X the player controls none of,
	// without an article ("Island", "enchantment or enchanted
	// permanent"). The row names one opponent the creature can't attack
	// right now, and it covers that opponent's planeswalkers and the
	// battles they protect too (CR 508.5), so Planeswalkers is set.
	Unless string `json:"unless,omitempty"`
	// Reason is set on every row a defending-player clause adds (#1879):
	// the clause that player does not meet, in a player's words — "Bob
	// controls no Island", "Bob isn't poisoned", "Alice doesn't control
	// more creatures than Bob". The chip's tooltip reads it after the
	// name. Unless stays for the "controls" rows a client already reads.
	Reason string `json:"reason,omitempty"`
}

// viewOfAttackTargetRestrictions projects c's attack-target
// restrictions. Nil for nearly every card, and for a restriction that
// names the creature's own controller, which CR 506.2 already forbids.
func viewOfAttackTargetRestrictions(c *game.Card, eff game.Characteristic) []AttackTargetRestrictionView {
	if len(eff.AttackTargetRestrictions) == 0 {
		return nil
	}
	var out []AttackTargetRestrictionView
	for _, r := range eff.AttackTargetRestrictions {
		// #3400: a fixed player the creature can't attack, and their
		// planeswalkers (Promise of Loyalty). Not the creature's own
		// controller, whom CR 506.2 already forbids.
		//
		// A restriction with an attacker filter (#4601, Storm, Windrider)
		// needs the board to know whether it binds this creature now, so
		// stampDefenderRefusals adds its row and this one leaves it out.
		if r.NotPlayer != uuid.Nil && r.NotPlayer != c.Controller && len(r.OnlyAttackersMatching) == 0 {
			out = append(out, AttackTargetRestrictionView{
				Player:        r.NotPlayer.String(),
				Planeswalkers: !r.NotPlayerOnly,
				Source:        r.SourceName,
			})
		}
		if c.Owner == uuid.Nil || c.Owner == c.Controller {
			continue
		}
		// Every printed owner row forbids the owner; a planeswalkers-only
		// row has no card behind it and no chip that would say it right.
		// A "defending player controls" row (ADR 0107 §2) needs the
		// board and is stamped by stampDefenderRefusals.
		if !r.NotOwner {
			continue
		}
		out = append(out, AttackTargetRestrictionView{
			Player:        c.Owner.String(),
			Planeswalkers: r.NotOwnersPlaneswalkers,
			Source:        r.SourceName,
		})
	}
	return out
}

// viewOfTargetClause is viewOfLegalTargets for a TARGET clause, with
// the clause's set rule and X bound stamped on (#1559). Cost-payment
// projections keep viewOfLegalTargets: a cost is not targeting and
// carries neither. Caller must hold g.mu.
//
// `altKey` is the alternative cost this clause would be announced
// under ("" for the printed cost): a divided amount read by a rule
// (#1657) is resolved here, for `src`'s controller and that cost, so
// the wire quotes the amount the gate would fix right now — Ureni's
// land count, Avacyn's Judgment's 2 or its madness X.
func viewOfTargetClause(g *game.Game, src game.TargetSource, altKey string, lt game.LegalTargets, spec *game.TargetSpec) *LegalTargetsView {
	v := viewOfLegalTargets(lt, spec)
	// #4128: a clause bound to an opponent who is not at the table is
	// not required, so the picker must not demand a pick for it.
	v.Min = g.ClauseMinForEffect(src.Controller, spec)
	stampTargetSetRule(g, v, lt.Cards, spec)
	stampDivideAmount(g, v, src, altKey, spec)
	return v
}

// stampDivideAmount writes a divided clause's amount onto its view,
// with an amount rule (#1657) read for `src`'s controller and the
// claimed alternative cost. Caller must hold g.mu.
func stampDivideAmount(g *game.Game, v *LegalTargetsView, src game.TargetSource, altKey string, spec *game.TargetSpec) {
	if spec == nil || spec.Divide == nil {
		return
	}
	args := game.DivideAmountArgs{Controller: src.Controller, AltCost: altKey}
	if src.Object != nil {
		args.Source = src.Object.InstanceID
	}
	v.Divide = divideView(g.DivideAmountForEffect(spec.Divide, args))
}

// stampTargetSetRule writes a clause's set rule and X bound onto its
// view, keyed by the legal cards' wire ids. Caller must hold g.mu.
func stampTargetSetRule(g *game.Game, v *LegalTargetsView, cards []uuid.UUID, spec *game.TargetSpec) {
	if spec == nil {
		return
	}
	if d := spec.Different; d != nil {
		v.Different = setRuleView(d.Label, g.TargetDifferenceKeysForEffect(spec, cards))
	}
	if s := spec.Same; s != nil {
		v.Same = setRuleView(s.Label, g.TargetSamenessKeysForEffect(spec, cards))
	}
	// #4616: the total rule, with each legal card's value.
	v.Total = totalRuleView(spec.Total, g.TargetTotalValuesForEffect(spec, cards))
	// #1559, ADR 0109 §9: the X bound and the values the client
	// narrows the superset with.
	stat := game.BoundStatisticForEffect(spec)
	if stat == "" {
		return
	}
	v.ManaValueAtMostX = spec.ManaValueAtMostX
	v.ManaValueEqualsX = spec.ManaValueEqualsX && spec.ManaValueEqualsXPlus == 0
	v.PowerAtMostX = spec.PowerAtMostX
	v.PowerEqualsX = spec.PowerEqualsX
	v.ToughnessAtMostX = spec.ToughnessAtMostX
	v.XFromCountersRemoved = spec.BoundByCountersRemoved
	vals := g.BoundValuesForEffect(spec, cards)
	if len(vals) == 0 {
		return
	}
	wire := make(map[string]int, len(vals))
	for id, n := range vals {
		wire[id.String()] = n
	}
	switch stat {
	case game.BoundStatManaValue:
		v.ManaValues = wire
	case game.BoundStatPower:
		v.Powers = wire
	case game.BoundStatToughness:
		v.Toughnesses = wire
	}
}

func viewOfLegalTargets(lt game.LegalTargets, spec *game.TargetSpec) *LegalTargetsView {
	view := &LegalTargetsView{Min: spec.Min, Max: spec.Max, CountFromX: spec.CountFromX, UpToX: spec.CountFromX && spec.UpToX, CountFromKicks: spec.CountFromKicks, CountFromOptionalPayments: spec.CountFromOptionalPayments, Distinct: spec.Distinct, Divide: divideView(spec.Divide), ChosenByOpponent: spec.ChosenByOpponent, AtRandom: spec.AtRandom, Harmful: spec.Harmful, Beneficial: spec.Beneficial}
	// #5514, #5602: "twice X" and "X, the counters removed".
	if spec.CountFromX && game.XFactorOf(spec) > 1 {
		view.XFactor = game.XFactorOf(spec)
	}
	view.CountFromCountersRemoved = spec.CountFromCountersRemoved
	for _, id := range lt.Players {
		view.Players = append(view.Players, id.String())
	}
	for _, id := range lt.Cards {
		view.Cards = append(view.Cards, id.String())
	}
	return view
}

// viewOfTapCost projects a card's convoke / waterbend clause: the
// untapped permanents the caster may tap and the cap on how many.
//
// The cap is computed from the card's printed cost rather than from
// the cost the cast will actually owe, because the alternative cost
// and the commander tax are not chosen yet when a hand snapshot is
// built. It is an affordance, not the gate — the server re-derives
// the real budget at announce and rejects an over-tap there. #7734: for
// a plain convoke or improvise the caller replaces it with the engine's
// budget for the default announcement (game.CastTapBudgetForEffect).
//
// Caller must hold g.mu.
func viewOfTapCost(g *game.Game, caster uuid.UUID, manaCost string, tc *game.TapPermanentsCost) *TapCostView {
	v := &TapCostView{
		Key:         tc.Key,
		Label:       tc.ChainLabel(),
		ColorClause: tc.ColorClause,
		Untaps:      tc.Untaps,
		DemandsX:    tc.DemandsX(),
	}
	// SpecCandidatesForEffect, not LegalTargetsForEffect: tapping a
	// permanent for convoke or waterbend doesn't target it, so a
	// shrouded creature you control is still a legal tapper. The
	// engine's own check (tap_cost.go) already works this way.
	//
	// A cast that owes more than one tap cost (Hama's waterbend of a
	// convoke spell, #4177) offers the permanents any of them accepts.
	opts := viewOfLegalTargets(g.SpecCandidatesForEffect(caster, tc.Spec), tc.Spec)
	for _, spec := range tc.ChainSpecs()[1:] {
		for _, id := range viewOfLegalTargets(g.SpecCandidatesForEffect(caster, spec), spec).Cards {
			if !slices.Contains(opts.Cards, id) {
				opts.Cards = append(opts.Cards, id)
			}
		}
	}
	opts.Cards = filterToController(g, opts.Cards, caster)
	// S11-06: a permanent that can't become tapped pays no tap cost.
	if !tc.Untaps {
		opts.Cards = slices.DeleteFunc(opts.Cards, func(id string) bool {
			u, err := uuid.Parse(id)
			return err == nil && g.CantBecomeTappedByIDLocked(u)
		})
	}
	opts.Players = nil
	opts.Min, opts.Max, opts.CountFromX = 0, 0, false
	v.Options = opts
	v.Max = game.TapPermanentsBudgetFor(tc, manaCost, 0)
	return v
}

// viewOfDelve projects a card's delve for `caster` casting it out of
// `kind` (ADR 0100 §4). Caller must hold g.mu.
func viewOfDelve(g *game.Game, caster uuid.UUID, live game.Card, kind game.ZoneKind, face int) *DelveView {
	v := &DelveView{Options: &LegalTargetsView{Cards: cardIDStrings(g.DelveOptionsForEffect(caster, live.InstanceID))}}
	if price, err := g.PriceCastForEffect(caster, live, game.CastSpellParams{
		FromZone: delveZoneWire(kind),
		Face:     face,
	}); err == nil {
		v.Max = price.DelveBudget
	}
	return v
}

// viewOfLoyaltyPay lists the planeswalkers a loyalty payment may name.
// Caller must hold g.mu.
func viewOfLoyaltyPay(g *game.Game, caster uuid.UUID, live game.Card, kind game.ZoneKind, face int) *LoyaltyPayView {
	v := &LoyaltyPayView{Walkers: []LoyaltyWalkerView{}}
	for _, w := range g.LoyaltyPayersForEffect(caster) {
		v.Walkers = append(v.Walkers, LoyaltyWalkerView{ID: w.PermanentID.String(), Loyalty: w.Amount})
	}
	if price, err := g.PriceCastForEffect(caster, live, game.CastSpellParams{
		FromZone: delveZoneWire(kind),
		Face:     face,
	}); err == nil {
		v.Max = price.LoyaltyBudget
	}
	return v
}

// delveZoneWire is the cast_spell `from_zone` word for a zone, the
// inverse of the engine's castZoneFromWire: the hand is the empty
// string, which is what every hand cast sends.
func delveZoneWire(kind game.ZoneKind) string {
	switch kind {
	case game.ZoneCommand:
		return "command"
	case game.ZoneGraveyard:
		return "graveyard"
	case game.ZoneExile:
		return "exile"
	case game.ZoneLibrary:
		return "library"
	case game.ZoneOutside:
		return "outside"
	}
	return ""
}

// viewOfWaterbend projects a waterbend clause that is not a spell's —
// an activated ability's (#1310) or a pay-unless prompt's (#1311) —
// as the TapCostView a hand card's clause already uses. The options
// come from game.WaterbendOptionsForEffect, the walk the engine
// validates against, so the picker never offers a permanent the
// server refuses; `exclude` is a permanent another component of the
// same cost already spends.
//
// Caller must hold g.mu.
func viewOfWaterbend(g *game.Game, player, exclude uuid.UUID, wb *game.TapPermanentsCost, budget int) *TapCostView {
	return &TapCostView{
		Key:      wb.Key,
		Label:    wb.Label,
		DemandsX: wb.DemandsX(),
		Max:      budget,
		Options:  &LegalTargetsView{Cards: cardIDStrings(g.WaterbendOptionsForEffect(player, exclude, wb))},
	}
}

// viewOfAlternativeCosts projects a card's "you may cast this for
// its overload / evoke / cleave cost" offers, each already resolved
// against the target clause it would leave the spell with (S22).
// `base` is the card's own clause, or nil when it has none.
//
// Resolving the rewrite here rather than on the client is what lets
// the picker be dumb: an entry with no target_mode casts straight
// away, an entry with one enters targeting on the legal set it
// carries, and neither case needs the client to know what the word
// "overload" means. Caller must hold g.mu.
// `self` is the instance ID of the card the offers belong to, which
// escape needs and nothing else does: "exile five OTHER cards from
// your graveyard" is paid out of the same zone the spell is being
// cast from, so the spell itself is sitting in the candidate list
// until it is filtered out here. The server rejects it anyway (CR
// 601.2a moved it to the stack before the cost is paid), but a
// picker that offers a card the cast will be rejected for choosing
// is a trap rather than an affordance.
//
// `offers` is game.CastOffersForLocked's answer verbatim (#1012), so
// this function no longer decides WHICH offers exist — only how each
// one looks on the wire. The nil entry in that list is the printed
// mana cost, which is not an alternative cost and is projected as
// `alternative_cost_required` instead.
//
// `zone` is where the card sits, the zone a cast of it comes out of: an
// emerge offer's per-candidate price (ADR 0135 §4) is priced for a cast
// from there, commander tax included.
//
// Each entry carries the permission a cast claiming it is made under
// (#5081). #5363: that permission is what decides whether the cast
// claiming the offer is open now only because of the card's own "as
// though it had flash if …" (game.FlashIfReliedOnLocked, CR 601.3b),
// and when it is, the offer's `x_max` and `legal_targets` narrow to the
// permission's condition, as castSpellLocked holds that claim.
func viewOfAlternativeCosts(g *game.Game, caster uuid.UUID, src game.TargetSource, self, printedCost string, base *game.TargetSpec, live *game.Card, zone game.ZoneKind, offers []game.OfferGrant) []AlternativeCostView {
	// A nil result rather than a present-and-empty one: `absent`
	// is what the field means for a card with no offers, and every
	// card in every cast surface reaches this function since #1012.
	var out []AlternativeCostView
	for i := range offers {
		if offers[i].Offer == nil {
			// The printed mana cost. Not an alternative cost, and
			// `alternative_cost_required` is where the wire says
			// whether it is claimable from this zone.
			continue
		}
		ac := *offers[i].Offer
		// #5363, CR 601.3b: the card's own flash permission, when the
		// cast claiming this offer under its own permission is open
		// only because of it. No optional cost is announced yet, so
		// none opens the window here (the card-level stamp's reading).
		var flashIf *game.FlashIf
		if live != nil {
			flashIf = g.FlashIfReliedOnLocked(caster, *live, zone, offers[i].Permission.ForClaim(&ac), &ac, false)
		}
		// ADR 0107 §4, CR 712.8c: a disturb offer casts the BACK
		// face, so the clause and the printed cost the offer is
		// judged against are the back face's — Spectral Binding's
		// "enchant creature", not Binding Geist's empty clause. Every
		// other offer keeps the face being stamped.
		offerBase, offerPrinted := base, printedCost
		if ac.CastsFace != 0 && live != nil {
			cast := ac.CastFaceOf(*live)
			offerBase, offerPrinted = game.TargetSpecFor(game.CatalogKey(cast)), cast.ManaCost
		}
		// S28 asked the offer's Condition here and #695 widened it to
		// the whole of CR 601.2b — "a greyed-out button the server
		// would reject is worse than no button". Neither test lives
		// here any more: CastOffersForLocked applies both, through
		// the same AlternativeCostPayableLocked the announce
		// validator and the bot enumerator read, and a second copy
		// of the filter is exactly the drift #1012 was about.
		v := AlternativeCostView{
			Key: ac.Key, Label: ac.Label, ManaCost: ac.ManaCost,
			CastsFace: ac.CastsFace,
			Life:      ac.Life, Energy: ac.Energy, PayLabel: ac.PayLabel,
			// #6256: "have an opponent gain 3 life" — the amount and
			// who could be given it, the list the announce validator
			// judges the claim against.
			OpponentGainsLife: ac.OpponentGainsLife,
			// CR 107.3b (#831). An offer is a cost; the rule asks
			// only whether the printed {X} survives into it, so the
			// pair of strings IS the whole question here. A grant
			// that charges a FLAT price rather than making an offer —
			// cascade's {0}, airbend's {2} — never reaches this
			// function; `exile_play.x_locked_at_zero` is where the
			// same predicate answers for those.
			// #3175: an offer whose card half includes X (Shining
			// Shoal's "a white card with mana value X") leaves X open.
			XLockedAtZero: game.CastCost{Printed: offerPrinted, Paid: ac.ManaCost, AltIncludesX: ac.PaymentDefinesX()}.LocksXAtZero(),
			// #916: the offer replaces the mana cost, so it replaces
			// the "or 2 life" count the client's stepper is bounded
			// by.
			Purpose: viewOfPurpose(ac.Purpose),
		}
		if _, flashX := flashIf.XCeilingUnder(0, false); (ac.XCeiling > 0 || flashX) && live != nil {
			if ceiling, ok := flashIf.XCeilingUnder(g.SpellXCeilingForOfferEffect(caster, game.CatalogKey(*live), &ac)); ok {
				v.XMax = &ceiling
			}
		}
		if ac.FaceDown != nil && live != nil {
			// #7585: what the flip could hit now.
			v.TurnedUpTargets = cardIDStrings(g.TurnedUpTargetsForEffect(caster, live))
			v.TurnUpCost = ac.FaceDown.FaceUpCost
		}
		v.PhyrexianSymbols, v.PhyrexianGranted = lifePayableSymbolsIn(g, caster, ac.ManaCost)
		// #6256: the opponents who could be given the life, the list the
		// announce validator judges `alt_cost_opponent` against.
		if ac.OpponentGainsLife > 0 {
			v.OpponentOptions = cardIDStrings(g.SpliceOpponentsLocked(caster))
		}
		if spec := flashIf.TargetSpecUnder(game.TargetSpecUnderAlternativeCost(offerBase, &ac)); spec != nil {
			v.TargetMode = spec.Mode
			v.LegalTargets = viewOfTargetClause(g, src, ac.Key, g.LegalTargetsForEffect(src, spec), spec)
			v.Clauses = viewOfClauses(g, src, spec)
		}
		// The card-shaped half. SpecCandidatesForEffect, not
		// LegalTargetsForEffect, for the same reason the additional
		// cost's sacrifice picker uses it: a cost does not target, so
		// the hexproof / shroud gate must not narrow what the client
		// offers.
		if ac.CollectsEvidence() {
			// Collect evidence N as the price: the engine's own walk of
			// the caster's graveyard, the spell excluded (CR 601.2a).
			castID, _ := uuid.Parse(self)
			// #9954: in delve's payment order, as escape's are (#9889), so
			// a card with a graveyard use (CR 113.6) is listed last.
			ids := g.GraveyardCostOrderForEffect(caster, g.AltCostCandidatesLocked(caster, castID, &ac))
			cards := cardIDStrings(ids)
			v.PayOptions = &LegalTargetsView{Min: 1, Max: len(cards), Cards: cards}
			v.CollectEvidence = ac.CollectEvidence.ManaValueAtLeast
			v.PayDefault = floorExilePayDefault(g, caster, ac.CollectEvidence, ids)
		} else if ec := ac.ExileAnyFromGraveyard; ec != nil {
			// #6084: Nethergoyf's "Exile any number of other cards from
			// your graveyard with four or more card types among them" —
			// the same walk, the spell excluded (CR 601.2a), with the
			// floor and each option's card types as the engine reads them
			// (game.CardTypesOf), so the client counts what FloorMet will.
			castID, _ := uuid.Parse(self)
			ids := g.GraveyardCostOrderForEffect(caster, g.AltCostCandidatesLocked(caster, castID, &ac))
			cards := cardIDStrings(ids)
			v.PayOptions = &LegalTargetsView{Min: 1, Max: len(cards), Cards: cards}
			v.CardTypesAtLeast = ec.CardTypesAtLeast
			v.PayCardTypes = altCostPayCardTypes(g, caster, ids)
			v.PayDefault = floorExilePayDefault(g, caster, ec, ids)
		} else if paySpec := ac.ExileFromHand; paySpec != nil {
			cands := g.SpecCandidatesForEffect(caster, paySpec)
			opts := viewOfLegalTargets(cands, paySpec)
			opts.Players = nil
			// CR 601.2a: the spell is on the stack before the cost is
			// paid, so it never pitches itself (a white Shining Shoal is
			// a white card in hand until then).
			opts.Cards = withoutID(opts.Cards, self)
			// #3175: "a white card with mana value X" (Shining Shoal)
			// ships mana_value_equals_x and each card's mana value, so
			// the picked card's value is the X the client announces.
			stampTargetSetRule(g, opts, cands.Cards, paySpec)
			v.PayOptions = opts
		} else if paySpec := ac.DiscardFromHand; paySpec != nil {
			// Retrace's discard (#2528): the caster's own hand, so the
			// picker can offer nothing the spec's land predicate and
			// ownership check would then refuse.
			opts := viewOfLegalTargets(g.SpecCandidatesForEffect(caster, paySpec), paySpec)
			opts.Cards = withoutID(opts.Cards, self)
			opts.Players = nil
			// ADR 0135 §2: a set rule (Foil's "an Island card and
			// another card") ships its entries in the shape the
			// sacrifice picker reads, so the hand picker can hold
			// confirm until the picks fill them all.
			opts.EachOf = costSetGroupsView(g, paySpec, game.ZoneHand, opts.Cards)
			// #5458 (S82): "Discard X cards" (Conflagrate's flashback) —
			// any number of the options, none included, and the number
			// picked is the cast's x_value, as for "exile X cards".
			if ac.CardCountFromX() {
				opts.CountFromX = true
				opts.Min, opts.Max = 0, len(opts.Cards)
			}
			v.PayOptions = opts
			v.Discards = true
		} else if paySpec := ac.ReturnToHand; paySpec != nil {
			opts := viewOfLegalTargets(g.SpecCandidatesForEffect(caster, paySpec), paySpec)
			opts.Cards = filterToController(g, opts.Cards, caster)
			opts.Players = nil
			v.PayOptions = opts
		} else if paySpec := ac.ExileFromGraveyard; paySpec != nil {
			// The spec's own predicate already narrows this to the
			// caster's graveyard; what it cannot know is which card
			// is being cast, hence the `self` filter. Min / Max ride
			// through from the spec, so the client's picker sizes
			// itself to "exile five" without knowing the keyword.
			opts := viewOfLegalTargets(g.SpecCandidatesForEffect(caster, paySpec), paySpec)
			opts.Cards = withoutID(opts.Cards, self)
			opts.Players = nil
			// #9889: in delve's policy-neutral payment order, so a card
			// the caster can still use from the graveyard (flashback,
			// another escape, unearth, Bloodghast; CR 113.6) is listed
			// after the dead ones, and "Choose for me" takes the first N.
			opts.Cards = graveyardCostOrder(g, caster, opts.Cards)
			// #6122: "Exile X cards from your graveyard" (Summons of
			// Saruman's flashback) — any number of the options, none
			// included, and the number picked is the cast's x_value.
			if ac.CardCountFromX() {
				opts.CountFromX = true
				opts.Min, opts.Max = 0, len(opts.Cards)
			} else {
				v.PayOrdered = true
			}
			v.PayOptions = opts
		} else if paySpec := ac.Sacrifice; paySpec != nil {
			// #1727: the additional cost's sacrifice picker, verbatim —
			// the caster's own permanents (CR 701.21a), in payment
			// order, bounded by the clause's count.
			v.SacrificeOptions = sacrificeCostOptions(g, caster, paySpec, uuid.Nil, false)
			if ac.ReducedBySacrificedManaValue && live != nil {
				// ADR 0135 §4: emerge — each candidate's mana value and
				// the price the cast pays with it named, from the pricer
				// the payment is charged with.
				v.ReducesByManaValue = true
				v.SacrificePrices = emergePricesView(g, caster, *live, zone, ac.Key, v.SacrificeOptions)
			}
		} else if rc := ac.Behold; rc != nil {
			// #4689: "behold three Elementals" — the engine's one reveal
			// walk (matching hand cards, then matching permanents the
			// caster controls), min and max both the count, the picks on
			// alt_cost_ids. `behold` tells the picker and a policy that
			// nothing is spent.
			n := ac.CardPaymentCount()
			castID, _ := uuid.Parse(self)
			v.PayOptions = &LegalTargetsView{Min: n, Max: n, Cards: cardIDStrings(g.RevealCostOptionsForEffect(caster, castID, rc))}
			v.Behold = true
		} else if tc := ac.TapOthers; !tc.Empty() {
			// ADR 0135 §1: the ability's tap-others block, with no
			// source — the spell is not on the battlefield.
			v.TapOptions = tapOthersCostOptions(g, caster, uuid.Nil, tc, false)
			if ac.ReducedByTappedPower && live != nil {
				// #3931: harmonize — each candidate's power and the
				// price the cast pays with it tapped, from the pricer
				// the payment is charged with. min 0: tapping none is
				// a legal payment.
				v.ReducesByPower = true
				v.TapPrices = harmonizePricesView(g, caster, *live, zone, ac.Key, v.TapOptions)
			}
		}
		if rc := ac.RemoveCounters; rc != nil {
			// #5390: the activation's counter block, with the spell being
			// cast as the source the option walk is asked about. Not a
			// card component, so it sits beside the chain above, which
			// effects.Register keeps empty for such an offer.
			castID, _ := uuid.Parse(self)
			cv := counterCostView(g, caster, castID, rc, nil)
			v.CounterCostN, v.CounterCostKind, v.CounterCostSelf = cv.CounterCostN, cv.CounterCostKind, cv.CounterCostSelf
			v.CounterCostLabel, v.CounterCostAmong, v.CounterCostVariable = cv.CounterCostLabel, cv.CounterCostAmong, cv.CounterCostVariable
			v.CounterCostMax, v.CounterCostOptions = cv.CounterCostMax, cv.CounterCostOptions
		}
		if ec := ac.ExilePermanents; !ec.Empty() {
			// S9-12: the offer's battlefield half (Lunar Hatchling's
			// "Exile a land you control"), the additional cost's own
			// picker, beside the card component above.
			castID, _ := uuid.Parse(self)
			v.ExilePermanentLabel = ec.Label
			v.ExilePermanentOptions = exilePermanentCostOptions(g, caster, castID, ec)
			if v.ExilePermanentOptions == nil {
				v.ExilePermanentOptions = &LegalTargetsView{Min: ec.Count, Max: ec.Count}
			}
		}
		out = append(out, v)
	}
	return out
}

// printedCostAmong reports whether the printed mana cost is one of
// the prices this cast may claim — the nil entry game.
// CastOffersForLocked puts at the head of its list when a cast that
// claims nothing would be accepted from the zone (#1012).
//
// A named function rather than a loop at the call site because the
// nil-means-printed convention is the one thing a reader of the offer
// list has to know, and it should be spelled out once.
func printedCostAmong(offers []*game.AlternativeCost) bool {
	for _, offer := range offers {
		if offer == nil {
			return true
		}
	}
	return false
}

// viewOfAdditionalCost is the wire shape of ONE mandatory additional
// cost, or of one branch of an either/or cost (ADR 0100 §2) — the same
// components in the same shape, so the client's pickers read a branch
// exactly as they read the card's cost. Caller must hold g.mu.
func viewOfAdditionalCost(g *game.Game, caster, castID uuid.UUID, ac *game.AdditionalCost) *AdditionalCostView {
	out := &AdditionalCostView{
		DiscardCards: ac.DiscardCount(0),
		DemandsX:     ac.PayLifeX || ac.BlightX || ac.DiscardX || (ac.ExileCards != nil && ac.ExileCards.CountFromX) || ac.ChoosesNumber,
		Label:        ac.Label,
		ManaCost:     ac.ManaCost,
		PayLife:      ac.PayLife,
	}
	if ac.PayLifeX {
		// #8887: from the predicate the validator refuses with.
		out.PayLifeX = true
		out.PayLifeXMax = g.PayLifeXCeilingForEffect(caster, ac)
	}
	if ac.DiscardX && ac.DiscardAtRandom {
		// S82: "discard X cards at random" (Devastating Dreams) — X is
		// asked (demands_x) but nothing is picked, so discard_x stays
		// off; the card's x_max carries the hand's ceiling.
	} else if ac.DiscardX {
		// #6145: the same hand walk the validator reads
		// (DiscardXCeilingForEffect).
		out.DiscardX = true
		out.DiscardXMax = g.DiscardXCeilingForEffect(caster, castID, ac)
		if ac.DiscardFiltered() {
			out.DiscardOptions = &LegalTargetsView{
				Max:   out.DiscardXMax,
				Cards: cardIDStrings(g.AdditionalDiscardOptionsForEffect(caster, castID, ac)),
			}
		}
	}
	// #5626, #5631: the engine names these cards; the caster picks none.
	if ac.DiscardAtRandom {
		out.DiscardAtRandom = ac.DiscardCards
	}
	out.DiscardHand = ac.DiscardHand
	if ac.DiscardFiltered() && ac.DiscardCards > 0 {
		out.DiscardOptions = &LegalTargetsView{
			Min:   ac.DiscardCards,
			Max:   ac.DiscardCards,
			Cards: cardIDStrings(g.AdditionalDiscardOptionsForEffect(caster, castID, ac)),
		}
	}
	if ac.Sacrifice != nil {
		// SpecCandidatesForEffect, not LegalTargetsForEffect: an
		// additional sacrifice cost doesn't target, so the hexproof /
		// shroud gate must not narrow the list the client offers. The
		// same list, count and order the abilities ship (#747).
		out.SacrificeOptions = sacrificeCostOptions(g, caster, ac.Sacrifice, uuid.Nil, false)
		if ac.SacrificeAll {
			// #2097: "sacrifice all" — the engine's own set, the one
			// CastSpell will take, as a demand of exactly that many.
			all := g.SacrificeAllCandidatesForEffect(caster, ac.Sacrifice)
			out.SacrificeOptions = &LegalTargetsView{Min: len(all), Max: len(all), All: true, Cards: cardIDStrings(all)}
		}
		if ac.SacrificeHalfRoundedUp && out.SacrificeOptions != nil {
			// #5075: "half the lands you control, rounded up" — the
			// caster's pick, of exactly the number CastSpell demands.
			n := g.SacrificeHalfCountForEffect(caster, ac.Sacrifice)
			out.SacrificeOptions.Min, out.SacrificeOptions.Max = n, n
		}
	}
	if ec := ac.ExilePermanents; !ec.Empty() {
		// #3402: the activation's own walk and view, so the picker offers
		// exactly the permanents the validator accepts (#544).
		out.ExilePermanentLabel = ec.Label
		out.ExilePermanentOptions = exilePermanentCostOptions(g, caster, castID, ec)
		if out.ExilePermanentOptions == nil {
			out.ExilePermanentOptions = &LegalTargetsView{Min: ec.Count, Max: ec.Count}
		}
	}
	if rc := ac.ReturnToHand; !rc.Empty() {
		// #5247: the activation's own walk and view, with the spell as the
		// source — it is on no battlefield, so it is never a pick — so the
		// picker offers exactly the permanents the validator accepts (#544).
		out.ReturnLabel = rc.Label
		out.ReturnOptions = returnCostOptions(g, caster, castID, rc)
	}
	if tc := ac.TapOthers; !tc.Empty() {
		// #3868: the activation's own walk and view, with no source — the
		// spell is not on the battlefield — so the picker offers exactly
		// the permanents the validator accepts (#544).
		out.TapOthersLabel = tc.Label
		out.TapOthersOptions = tapOthersCostOptions(g, caster, castID, tc, false)
	}
	if rc := ac.RemoveCounters; rc != nil {
		// #6121: the activation's counter block, off the walk the
		// validator reads, with the spell as the source.
		out.CounterCostView = counterCostView(g, caster, castID, rc, nil)
	}
	if he := ac.ExileFromHand; he != nil {
		// #3175: the engine's own walk, so the picker offers exactly the
		// cards the validator accepts (#544). Any number, none included.
		opts := g.HandExileOptionsForEffect(caster, castID, he)
		out.ExileFromHandLabel = he.Label
		out.ExileFromHandOptions = &LegalTargetsView{Min: 0, Max: len(opts), Cards: cardIDStrings(opts)}
	}
	if ec := ac.ExileCards; ec != nil && (ec.N > 0 || ec.CountFromX) {
		// #3536: the activation's own walk, so the picker offers exactly
		// the cards the validator accepts (#544).
		out.ExileCostN = ec.N
		out.ExileCostLabel = ec.Label
		out.ExileCostOptions = cardIDStrings(g.ExileCostOptionsForEffect(caster, castID, ec))
		out.ExileCostZone = string(ec.Zone())
		// S82 GAP12: the outside clause's set rule, and whether the
		// caster names its cards from the card database first.
		out.ExileCostSameArtist = ec.SameArtist
		out.ExileCostDistinctNames = ec.DistinctNames
		if ec.FromOutside() {
			out.ExileCostCanName = g.CanNameOutsideCostCardsLocked(caster, castID)
		}
		// #1948: the X form's count is the announced X, capped by the
		// same walk the validator reads (ExileCardsXCeilingForEffect).
		if ec.CountFromX {
			out.ExileCostX = true
			out.ExileCostXMax = g.ExileCardsXCeilingForEffect(caster, castID, ec)
		}
	}
	if ec := ac.ExileCards; ec.IsCollectEvidenceFromTargets() {
		// #5240: the same walk, and the mana values the engine sums for
		// the floor (CollectEvidenceTargetsFloorForEffect), so the client's
		// X is the engine's (#544).
		out.ExileCostLabel = ec.Label
		out.ExileCostOptions = cardIDStrings(g.ExileCostOptionsForEffect(caster, castID, ec))
		out.ExileCostZone = string(ec.Zone())
		out.ExileCostFromTargets = true
		if mvs := g.PermanentManaValuesForEffect(); len(mvs) > 0 {
			out.ExileCostTargetManaValues = make(map[string]int, len(mvs))
			for id, mv := range mvs {
				out.ExileCostTargetManaValues[id.String()] = mv
			}
		}
	}
	if ac.BlightX {
		// #2174: the same creature walk, and the ceiling the validator
		// and the bot enumerator read (BlightXCeilingForEffect).
		out.BlightX = true
		out.BlightXMax = g.BlightXCeilingForEffect(caster)
		out.BlightOptions = &LegalTargetsView{Min: 1, Max: 1, Cards: cardIDStrings(g.BlightOptionsForEffect(caster))}
	}
	if ac.Blight > 0 {
		// The engine's own walk (#1703), as for an optional blight.
		out.Blight = ac.Blight
		out.BlightOptions = &LegalTargetsView{Min: 1, Max: 1, Cards: cardIDStrings(g.BlightOptionsForEffect(caster))}
	}
	if ac.Reveal != nil {
		// The engine's own walk, so the picker offers exactly the cards
		// the validator accepts (#544). The spell itself is excluded.
		out.Reveal = true
		out.Behold = ac.Reveal.Behold
		out.BeholdExile = ac.Reveal.Exile
		out.RevealOptions = &LegalTargetsView{Min: 1, Max: 1, Cards: cardIDStrings(g.RevealCostOptionsForEffect(caster, castID, ac.Reveal))}
	}
	return out
}

// viewOfOptionalCosts projects a card's "you may pay an additional
// cost" offers (CR 601.2b, ADR 0073) for one caster. Nil for nearly
// every card.
//
// Next to viewOfAlternativeCosts because the client asks both
// questions in one modal: an alternative cost REPLACES the mana cost
// and an optional one ADDS to it, so the two compose and CR 601.2b
// announces them together.
//
// The sacrifice pool goes through sacrificeCostOptions, the same
// helper the mandatory cost uses, so a non-mana kicker's picker is
// the picker every other sacrifice cost opens — filtered to the
// caster's own permanents (CR 701.21a), in payment order. A
// present-and-empty list is how the client knows the offer cannot be
// taken right now, exactly as it is for the mandatory cost.
//
// ADR 0089: a gift offer also carries who may receive it, and any
// optional cost that rewrites the target clause carries the rewritten
// clause's legal set — `src` is the spell as its own source (#662),
// exactly as the alternative-cost stamp reads it.
func viewOfOptionalCosts(g *game.Game, caster, castID uuid.UUID, src game.TargetSource, costs []game.AdditionalCost) []OptionalCostView {
	if len(costs) == 0 {
		return nil
	}
	out := make([]OptionalCostView, 0, len(costs))
	for i, oc := range costs {
		v := OptionalCostView{
			Index:          i,
			Key:            oc.Key,
			Label:          oc.Label,
			ExclusiveGroup: oc.ExclusiveGroup,
			ManaCost:       oc.ManaCost,
			MaxTimes:       oc.MaxPayments(),
			XMin:           oc.MinX,
			OpensFlash:     oc.AsThoughFlash,
			DiscardCards:   oc.DiscardCount(0),
		}
		// #5626: "Buyback—Pay 3 life, Discard a card at random" — the
		// server draws the card; nothing is picked.
		if oc.DiscardAtRandom {
			v.DiscardAtRandom = oc.DiscardCards
		}
		// #5615: "Kicker—{2}{B}, Discard a creature card" — the hand cards
		// the clause accepts, the walk the validator reads.
		if oc.DiscardFiltered() && oc.DiscardCards > 0 {
			v.DiscardOptions = &LegalTargetsView{
				Min:   oc.DiscardCards,
				Max:   oc.DiscardCards,
				Cards: cardIDStrings(g.AdditionalDiscardOptionsForEffect(caster, castID, &costs[i])),
			}
		}
		// ADR 0129 §5: an energy cost is paid only as many times as the
		// viewer has the energy for (CR 118.3).
		if oc.Energy > 0 {
			v.Energy = oc.Energy
			affordable := game.PlayerEnergy(g.PlayerByIDForEffect(caster)) / oc.Energy
			if affordable < v.MaxTimes {
				v.MaxTimes = max(affordable, 1)
			}
			v.EnergyShort = affordable == 0
		}
		// #5782: a fixed life payment, offered only while the viewer can
		// pay it (CR 119.4) — the reader CastSpell's validator asks.
		if oc.PayLife > 0 {
			v.PayLife = oc.PayLife
			v.LifeShort = !g.CanPayLifeToCastOrActivateLocked(g.PlayerByIDForEffect(caster), oc.PayLife)
		}
		if oc.Sacrifice != nil {
			v.SacrificeOptions = sacrificeCostOptions(g, caster, oc.Sacrifice, uuid.Nil, false)
		}
		// #1703: the engine's own walks, so the picker offers exactly
		// the creatures the validator accepts (#544).
		if oc.Teamwork > 0 {
			v.Teamwork = oc.Teamwork
			v.TeamworkOptions = &LegalTargetsView{Min: 1, Max: 0}
			if g.TeamworkPayableForEffect(caster, oc.Teamwork) {
				v.TeamworkOptions.Cards = cardIDStrings(g.TeamworkOptionsForEffect(caster))
			}
		}
		// #4092: a replicate cost that taps — each payment taps Count of
		// the options, so the stepper stops at what they cover. #4690:
		// conspire's creatures share a colour with the spell, so the walk
		// is asked with the spell as the cost's source. #5688: its picks
		// ride conspire_ids, which the client reads off the offer's key.
		if tc := oc.TapOthers; !tc.Empty() {
			v.TapOthersLabel = tc.Label
			v.TapOthersOptions = tapOthersCostOptions(g, caster, castID, tc, false)
			if tc.Count > 0 {
				if affordable := len(v.TapOthersOptions.Cards) / tc.Count; affordable < v.MaxTimes {
					v.MaxTimes = max(affordable, 1)
				}
			}
		}
		// #5358: a kicker that returns a permanent — the mandatory slot's
		// walk and view, with the spell as the source (it is on no
		// battlefield, so it is never a pick), so the picker offers exactly
		// the permanents the validator accepts (#544).
		if rc := oc.ReturnToHand; !rc.Empty() {
			v.ReturnLabel = rc.Label
			v.ReturnOptions = returnCostOptions(g, caster, castID, rc)
		}
		if oc.Blight > 0 {
			v.Blight = oc.Blight
			v.BlightOptions = &LegalTargetsView{Min: 1, Max: 1, Cards: cardIDStrings(g.BlightOptionsForEffect(caster))}
		}
		// #4642: "you may behold a Hero" — the engine's own walk, with the
		// spell itself excluded, so the picker offers exactly the cards
		// the validator accepts (#544).
		if oc.Reveal != nil {
			v.Reveal = true
			v.Behold = oc.Reveal.Behold
			if oc.Reveal.ChosenType {
				v.BeholdCount, v.RevealOptions, v.BeholdTypes = viewOfBeholdTypes(g, caster, castID, oc.Reveal)
			} else {
				v.RevealOptions = &LegalTargetsView{Min: 1, Max: 1, Cards: cardIDStrings(g.RevealCostOptionsForEffect(caster, castID, oc.Reveal))}
			}
		}
		// #5193: "you may collect evidence N" — the engine's own walk and
		// gate (ExileCostPayableForEffect), with the spell itself excluded,
		// so the offer is open exactly when the validator can accept it.
		if ec := oc.ExileCards; ec.IsCollectEvidence() {
			v.CollectEvidence = ec.ManaValueAtLeast
			v.EvidenceOptions = &LegalTargetsView{Min: 1}
			if g.ExileCostPayableForEffect(caster, castID, ec) {
				opts := g.ExileCostOptionsForEffect(caster, castID, ec)
				v.EvidenceOptions.Max = len(opts)
				v.EvidenceOptions.Cards = cardIDStrings(opts)
			}
		}
		// #6084: a squad cost that exiles graveyard cards — the walk the
		// validator reads, and each payment exiles N of them, so the
		// stepper stops at what they cover (CR 118.3), as a replicate's
		// taps do.
		if ec := oc.ExileCards; ec != nil && !ec.IsCollectEvidence() && ec.N > 0 {
			opts := g.ExileCostOptionsForEffect(caster, castID, ec)
			v.ExileCostN = ec.N
			v.ExileCostLabel = ec.Label
			v.ExileCostOptions = cardIDStrings(opts)
			if affordable := len(opts) / ec.N; affordable < v.MaxTimes {
				v.MaxTimes = max(affordable, 1)
			}
		}
		// #6084: a repeatable cost that discards (Thrill-Kill Disciple's
		// squad) is paid only as many times as the hand covers.
		if n := oc.DiscardCount(0); n > 0 && v.MaxTimes > 1 && !oc.DiscardAtRandom {
			if affordable := len(g.AdditionalDiscardOptionsForEffect(caster, castID, &costs[i])) / n; affordable < v.MaxTimes {
				v.MaxTimes = max(affordable, 1)
			}
		}
		// #3999: "you may waterbend {N}" — the picker the offer opens.
		if !oc.Waterbend.Empty() {
			v.TapCost = viewOfTapCost(g, caster, oc.ManaCost, oc.Waterbend)
		}
		if oc.ChoosesOpponent {
			v.ChoosesOpponent = true
			// Nobody left to choose serialises as an absent list
			// beside chooses_opponent, which the client greys.
			for _, id := range g.GiftOpponentsLocked(caster) {
				v.OpponentOptions = append(v.OpponentOptions, id.String())
			}
		}
		// #1716: the clause THIS offer's claim produces, asked of the
		// one function announce, the CR 608.2b re-check and the
		// enumerator ask — nil base, so an offer that rewrites nothing
		// stamps nothing and the client keeps the card's own clause.
		// S10-15: a per-combination table is stamped once, whole, on its
		// first cost, and replaces every offer's own clause.
		if table := game.OptionalCostsPaidSetTargets(costs); table != nil {
			if len(table.Costs) > 0 && table.Costs[0] == i {
				v.PaidSetTargets = viewOfPaidSetTargets(g, src, table)
			}
		} else if spec := game.TargetSpecUnderOptionalCosts(nil, costs, []int{i}); spec != nil {
			v.TargetMode = spec.Mode
			v.LegalTargets = viewOfTargetClause(g, src, "", g.LegalTargetsForEffect(src, spec), spec)
			v.Clauses = viewOfClauses(g, src, spec)
		}
		out = append(out, v)
	}
	return out
}

// viewOfPaidSetTargets projects a game.PaidSetTargets table: each
// combination's clause and legal set, asked of the engine's own walk
// (LegalTargetsForEffect), so the clause the client offers for the
// ticked offers is the one announce judges (S10-15).
func viewOfPaidSetTargets(g *game.Game, src game.TargetSource, t *game.PaidSetTargets) *PaidSetTargetsView {
	out := &PaidSetTargetsView{Costs: append([]int(nil), t.Costs...)}
	for _, spec := range t.Specs {
		var set TargetClauseSetView
		if spec != nil {
			set.TargetMode = spec.Mode
			set.LegalTargets = viewOfTargetClause(g, src, "", g.LegalTargetsForEffect(src, spec), spec)
			set.Clauses = viewOfClauses(g, src, spec)
		}
		out.Sets = append(out.Sets, set)
	}
	return out
}

// SearchActivationView is one PendingChoiceView.SearchActivatable row
// (S10-17): the library card, the index activate_ability names, the
// ability's label, and the permanents its cost may shuffle or return.
type SearchActivationView struct {
	Card          CardView `json:"card"`
	AbilityIndex  int      `json:"ability_index"`
	Label         string   `json:"label"`
	ReturnOptions []string `json:"return_options,omitempty"`
}

// BeholdTypeOption is one creature type a behold that chooses its type
// could be paid with (#5406), and the viewer's objects of that type.
type BeholdTypeOption struct {
	Type  string   `json:"type"`
	Cards []string `json:"cards"`
}

// viewOfBeholdTypes is the picker for a behold that chooses its creature
// type (#5406), off the engine's own walk (BeholdTypeOptionsForEffect),
// so the client offers exactly the types and objects the validator
// accepts (#544): the count, every object of every choosable type, and
// the types themselves.
func viewOfBeholdTypes(g *game.Game, caster, castID uuid.UUID, rc *game.RevealCost) (int, *LegalTargetsView, []BeholdTypeOption) {
	n := rc.BeholdCount()
	all := &LegalTargetsView{Min: n, Max: n}
	seen := make(map[uuid.UUID]bool)
	var types []BeholdTypeOption
	for _, o := range g.BeholdTypeOptionsForEffect(caster, castID, rc) {
		types = append(types, BeholdTypeOption{Type: o.Type, Cards: cardIDStrings(o.Cards)})
		for _, id := range o.Cards {
			if !seen[id] {
				seen[id] = true
				all.Cards = append(all.Cards, id.String())
			}
		}
	}
	return n, all, types
}

// stampEscalate fills ModeSpecView.Escalate for an escalate spell and
// clamps the viewer's `max` to the mode count they can pay the
// non-mana half for (CR 702.120a, #2126) — the same arithmetic the
// bot enumerator and CastSpell apply, so no count is offered that is
// refused. Caller must hold g.mu.
func stampEscalate(g *game.Game, caster, castID uuid.UUID, out *ModeSpecView, ms *game.ModeSpec) {
	if out == nil || ms.Escalate == nil {
		return
	}
	e := ms.Escalate
	v := &EscalateView{
		Label:        e.Label,
		ManaCost:     e.ManaCost,
		DiscardCards: e.DiscardCards,
		TapCreatures: e.TapCreatures,
		MaxExtra:     g.EscalatePayableExtraForEffect(caster, castID, ms),
	}
	if e.TapCreatures > 0 {
		v.TapOptions = cardIDStrings(g.TapCreaturesOptionsForEffect(caster))
	}
	out.Escalate = v
	if out.Max > 1+v.MaxExtra {
		out.Max = 1 + v.MaxExtra
	}
}

// viewOfCastModeSpec is viewOfModeSpec for a card the caster could
// cast: the bounds as they stand with no optional cost announced, and
// — for a card whose count reads its own optional costs (#1655,
// Inscription of Ruin's "if this spell was kicked, choose any number
// instead") — the bounds with every offered optional cost announced,
// on `if_optional_paid`, which the picker reads when the caster has
// ticked one. Caller must hold g.mu.
//
// `extra` is the cast's permission's CastPermission.ExtraModes (Your Wish
// Is My Command, S82 #5465), so the picker offers the count the cast path
// accepts.
func viewOfCastModeSpec(g *game.Game, caster uuid.UUID, key string, src game.TargetSource, ms *game.ModeSpec, extra int) *ModeSpecView {
	out := viewOfModeSpec(g, game.ModeCountQuery{Chooser: caster, OracleID: key, ExtraModes: extra}, src, ms, game.ModeAbility{})
	optional := game.OptionalCostsFor(key)
	if len(optional) == 0 || ms.RaiseMaxIf.IsZero() {
		return out
	}
	all := make([]int, len(optional))
	for i := range all {
		all[i] = i
	}
	lo, hi := g.ModeBoundsForEffect(ms, game.ModeCountQuery{Chooser: caster, OracleID: key, OptionalCosts: all, ExtraModes: extra})
	if lo != out.Min || hi != out.Max {
		out.IfOptionalPaid = &ModeBoundsView{Min: lo, Max: hi}
	}
	return out
}

// viewOfModeSpec projects a modal card's options with each targeted
// option's legal set from the caster's point of view, and the mode
// count's bounds as the choice `q` describes would be held to them
// right now (#1590, #1655). `ab` names the ability whose "that hasn't
// been chosen" memory marks options `used` (ADR 0097); a spell passes
// the zero value. Caller must hold g.mu.
func viewOfModeSpec(g *game.Game, q game.ModeCountQuery, src game.TargetSource, ms *game.ModeSpec, ab game.ModeAbility) *ModeSpecView {
	lo, hi := g.ModeBoundsForEffect(ms, q)
	out := &ModeSpecView{
		Prompt:     ms.Prompt,
		Min:        lo,
		Max:        hi,
		printedMin: ms.Min,
		printedMax: ms.Max,
		Repeatable: ms.Repeatable,
		CountIsX:   ms.CountIsX,
		NotChosen:  modeMemoryWire(ms.NotChosen),
		Pawprints:  ms.Pawprints,
		ExactTotal: ms.ExactTotal,
		Options:    make([]ModeOptionView, 0, len(ms.Options)),
		// #5771: the opponent chooses.
		ChosenByOpponent: ms.ChosenByOpponent,
	}
	used := g.ModesChosenForEffect(ms, ab)
	for i, o := range ms.Options {
		ov := viewOfModeOption(g, src, o)
		ov.Used = slices.Contains(used, i)
		out.Options = append(out.Options, ov)
	}
	return out
}

// viewOfModeOption projects one bullet: its label, cost, purpose and,
// when it targets, its legal set from `src`'s point of view. Caller must
// hold g.mu.
func viewOfModeOption(g *game.Game, src game.TargetSource, o game.ModeOption) ModeOptionView {
	ov := ModeOptionView{Label: o.Label, Cost: o.Cost, Purpose: viewOfPurpose(o.Purpose), Pawprints: o.Pawprints}
	if o.Targets != nil {
		ov.TargetMode = o.Targets.Mode
		ov.LegalTargets = viewOfTargetClause(g, src, "", g.LegalTargetsForEffect(src, o.Targets), o.Targets)
		ov.Clauses = viewOfClauses(g, src, o.Targets)
	}
	return ov
}

// viewOfModePickBullets is a mode_pick's `mode_bullets` (#4674): each
// offered bullet, in the prompt's order (`options` is its
// ModeOptionIndex), judged from the trigger's own source. Nil when an
// index is out of the spec's range, so a bullet is never mispaired with
// its label. Caller must hold g.mu.
func viewOfModePickBullets(g *game.Game, src game.TargetSource, ms *game.ModeSpec, options []int) []ModeOptionView {
	if len(options) == 0 {
		return nil
	}
	out := make([]ModeOptionView, 0, len(options))
	for _, i := range options {
		if i < 0 || i >= len(ms.Options) {
			return nil
		}
		out = append(out, viewOfModeOption(g, src, ms.Options[i]))
	}
	return out
}

// viewOfClauses projects a multi-clause statement's clauses, each
// with its own legal set and bounds. Nil for a single-clause
// statement, where `legal_targets` alone is the whole answer and
// every pre-#764 client path keeps working. Caller must hold g.mu.
func viewOfClauses(g *game.Game, src game.TargetSource, spec *game.TargetSpec) []LegalTargetsView {
	if spec.ClauseCount() < 2 {
		return nil
	}
	out := make([]LegalTargetsView, 0, spec.ClauseCount())
	steps := game.AnnouncedClauses(spec, nil, nil)
	for i := 0; i < spec.ClauseCount(); i++ {
		c := spec.Clause(i)
		v := viewOfTargetClause(g, src, "", g.LegalTargetsForAnnouncedClauseForEffect(src, steps, i, nil), c)
		v.Label = c.Label
		if c.Relation != nil {
			pairs := g.TargetRelationPairsForEffect(src, spec, i)
			v.Relation = &TargetRelationView{Slot: c.Relation.Slot, Pairs: make(map[string][]string, len(pairs))}
			for anchor, ids := range pairs {
				wire := make([]string, 0, len(ids))
				for _, id := range ids {
					wire = append(wire, id.String())
				}
				v.Relation.Pairs[anchor.String()] = wire
			}
		}
		// #5628, CR 601.2b: the ceiling each anchor pick would fix.
		if !c.MaxFromPick.IsZero() {
			v.MaxByPick = &TargetMaxByPickView{Slot: c.MaxFromPickSlot, Max: map[string]int{}}
			for _, p := range g.Seats {
				if p != nil {
					v.MaxByPick.Max[p.ID.String()] = g.PickCountForEffect(c.MaxFromPick, src.Controller, p.ID)
				}
			}
		}
		out = append(out, *v)
	}
	return out
}

// stampActivatedAbilities fills CardView.ActivatedAbilities for
// every battlefield permanent, computed from its CONTROLLER's point
// of view (they're the only player who can activate it). A
// permanent's abilities are public information in Magic, so unlike
// hand-card legal targets the rows are not stripped per viewer — the
// client simply doesn't offer the menu on permanents you don't
// control.
//
// Except the fields that read a HIDDEN zone (#1369): "Discard a
// creature card" lists the creature cards in the controller's hand,
// and that list goes to the controller alone through
// CardView.abilityOffers. See publicActivatedAbilityRow.
//
// Runs under the read lock ViewOfGame already holds.
func stampActivatedAbilities(g *game.Game, bf *ZoneView) {
	// #1261: the board-wide "can't be activated" fast negative, taken
	// ONCE for the whole battlefield. It is itself a walk of the
	// battlefield, and asking it per permanent — which is what the
	// per-card stampers below did — made every view quadratic in the
	// size of the board.
	restricted := g.AnyActivationRestrictionsForEffect()
	// #4770: the trigger-mana reader, taken once for the same reason; nil
	// on every board with no triggered mana ability.
	triggerMana, _ := g.TapTriggerManaLocked()
	// #7065 (perf4): and "does any activation cost increase tax a mana
	// ability", asked once for the frame instead of priced per row.
	var manaTax game.ImposedSacrificeGate
	// #10072: the resolved effects the "ends this turn" stamps read,
	// prepared once for the frame instead of per permanent.
	turnFx := g.TurnEffectsLocked()
	for i := range bf.Cards {
		c := &bf.Cards[i]
		// #521: this guard used to be `c.oracleID == ""`, which
		// dropped EVERY token's activated abilities on the way to the
		// client — Food, Clue, Blood and the Lander reached the table
		// with no way to crack them, because they carried their
		// ability on the instance for want of an oracle ID and this
		// line read the want of one as "nothing to project". A token
		// has a catalog key of its own now, so the loop simply looks
		// the engine card up and asks the ability accessor, which
		// answers for a token and a printed card in the same words;
		// a permanent with no abilities at all gets a nil list from
		// it, which is what the wire wants anyway.
		//
		// Treasure escaped the old guard only by accident: its
		// ability is a MANA ability, and viewOfManaAbilities is
		// stamped unconditionally in viewOfCard. The four mana
		// stampers below were skipped for it all the same.
		controller, err := uuid.Parse(c.Controller)
		if err != nil {
			continue
		}
		instanceID, err := uuid.Parse(c.InstanceID)
		if err != nil {
			continue
		}
		card, ok := g.LookupCardPtrForEffect(instanceID)
		if !ok {
			continue
		}
		c.ActivatedAbilities = viewOfActivatedAbilities(g, *card, controller, game.ZoneBattlefield, restricted)
		// ADR 0093 Decision 8: the grantor's name on each granted mana
		// row, and the granted-ability text list.
		stampGrantedAbilities(g, card, c, turnFx)
		// ADR 0082 decision 9: a FACE-DOWN permanent carries its
		// CR 116.2g "turn face up" row, from the same projection the
		// hand's foretell and suspend rows come from and with the
		// same server-computed `available`.
		//
		// The "you" is the CONTROLLER (CR 708.6), and it leaks
		// nothing: the row quotes the morph cost, which names the
		// card, and redactCardForViewer clears special_actions for
		// every non-knower — of which a face-down permanent has all
		// but one (CR 708.5).
		//
		// Every other permanent on the board gets a nil list: the
		// offer is derived from the face-down kind, so
		// SpecialActionsOfferedByCard answers nothing for a face-up
		// permanent, and the declared kinds are hand keywords.
		c.SpecialActions = viewOfSpecialActions(g, *card, controller, game.ZoneBattlefield)
		c.LoyaltyActivated = g.LoyaltySpentLocked(instanceID)
		c.EchoDue = g.EchoDueLocked(card)
		c.ActivatesAsThoughHaste = c.SummoningSick && g.ActivatesAsThoughHasteLocked(card)
		stampManaSacrificeOptions(g, card, controller, c.ManaAbilities)
		stampManaConditions(g, card, controller, c.ManaAbilities, restricted)
		stampManaIdentity(g, card, controller, c.ManaAbilities)
		stampManaCounterCosts(g, card, controller, c.ManaAbilities)
		stampManaChargedCost(g, &manaTax, card, controller, c.ManaAbilities)
		stampManaTriggerAdds(triggerMana, card, controller, c.ManaAbilities)
		// #1369: last, after every stamp above has written into the
		// rows. The option lists read out of the controller's HAND go
		// to the controller alone; every other viewer, spectators
		// included, gets the rows without them.
		c.fileAbilityOffers(controller)
		// ADR 0106 §1 decision 5: and after that, each OTHER seat's copy
		// of an "Any player may activate" row, stamped with that seat as
		// the activator.
		c.stampAnyPlayerOffers(g, *card, controller, restricted)
	}
}

// ActivationSick reports whether CR 302.6 stops this permanent's
// controller paying a {T} or {Q} cost of it: summoning_sick, and no "as
// though those creatures had haste" static lifts it (#3928). Attacking
// reads SummoningSick alone.
func (c CardView) ActivationSick() bool {
	return c.SummoningSick && !c.ActivatesAsThoughHaste
}

// reachesAcross reports whether the row names an activator other than
// the plain controller (any player, only opponents, only the owner).
func (a ActivatedAbilityView) reachesAcross() bool {
	return a.AnyPlayer || a.OpponentsOnly || a.OwnerOnly || a.GrantorOnly || a.DefendingPlayerOnly
}

// stampAnyPlayerOffers files, for every seat that does not control the
// permanent, its own copy of the permanent's "Any player may activate
// this ability" rows (ADR 0106 §1 decision 5, #1793).
//
// Every other field on such a row is computed with an activator in
// mind — the charged price (CR 601.2f via 602.2b), the life the
// activator has to pay, the condition and timing verdicts (CR 109.5:
// "you" is the activator), the sacrifice and discard options out of the
// ACTIVATOR's board and hand (CR 602.1a). The exported row is the
// controller's. A seat that is not the controller gets the same row
// re-stamped with itself, through the per-seat carrier the hidden-zone
// lists already ride (abilityOffers, #1369), so a discard option out of
// that seat's hand reaches that seat alone.
//
// The non-AnyPlayer rows in the seat's copy are the public ones,
// unchanged: they are not that seat's to activate, and the client lists
// only the AnyPlayer rows for a non-controller. Nothing is filed for a
// permanent with no AnyPlayer row, which is nearly every permanent.
//
// Whether the row is live for the seat right now is NOT stamped here:
// that is the digest's answer (legal_actions), from the enumerator.
func (c *CardView) stampAnyPlayerOffers(g *game.Game, card game.Card, controller uuid.UUID, restricted bool) {
	anyRow := false
	for _, a := range c.ActivatedAbilities {
		if a.reachesAcross() {
			anyRow = true
			break
		}
	}
	// #1864: and the CR 605 list's own "Any player may activate this
	// ability" rows (Mana Cache), re-stamped the same way.
	anyMana := false
	for _, m := range c.ManaAbilities {
		if m.AnyPlayer {
			anyMana = true
			break
		}
	}
	// #6204: a land is reachable by a seat under a Piracy permission
	// ("you may tap lands you don't control for mana").
	piracy := func(seat uuid.UUID) bool {
		return card.IsLand() && len(c.ManaAbilities) > 0 && g.MayTapForeignLandsLocked(seat)
	}
	// S11-13: an artifact is reachable by a seat that may activate
	// abilities of its opponents' artifacts as though it controlled them
	// (The Fearsome Flock).
	asThough := func(seat uuid.UUID) bool {
		return (len(c.ActivatedAbilities) > 0 || len(c.ManaAbilities) > 0) && g.ReachesOpponentsArtifactForEffect(seat, card)
	}
	anyPiracy := false
	for _, p := range g.Seats {
		if p != nil && p.ID != controller && (piracy(p.ID) || asThough(p.ID)) {
			anyPiracy = true
			break
		}
	}
	if !anyRow && !anyMana && !anyPiracy {
		return
	}
	for _, p := range g.Seats {
		if p == nil || p.ID == controller {
			continue
		}
		seatPiracy := piracy(p.ID)
		seatAsThough := asThough(p.ID)
		if !anyRow && !anyMana && !seatPiracy && !seatAsThough {
			continue
		}
		rows := c.ActivatedAbilities
		if anyRow || seatAsThough {
			rows = c.anyPlayerActivatedRowsFor(g, card, p.ID, restricted)
		}
		mana := c.ManaAbilities
		if anyMana || seatPiracy || seatAsThough {
			mana = c.anyPlayerManaRowsFor(g, card, p.ID, restricted)
		}
		if c.abilityOffers == nil {
			c.abilityOffers = make(map[string]abilityOfferRows, len(g.Seats))
		}
		c.abilityOffers[p.ID.String()] = abilityOfferRows{
			ActivatedAbilities: rows,
			ManaAbilities:      mana,
		}
	}
}

// anyPlayerActivatedRowsFor is one seat's copy of the permanent's CR 602
// rows: each row that names an activator other than the controller is
// re-stamped with `seat` as the activator, the rest are the exported
// (public) rows.
func (c *CardView) anyPlayerActivatedRowsFor(g *game.Game, card game.Card, seat uuid.UUID, restricted bool) []ActivatedAbilityView {
	mine := viewOfActivatedAbilities(g, card, seat, game.ZoneBattlefield, restricted)
	// S11-13: under The Fearsome Flock's permission every plain row of an
	// opponent's artifact is the seat's too, as though it controlled the
	// artifact (CR 609.4). The seat's copy marks it AnyPlayer, which to the
	// client means "the viewer may activate this row", as Piracy's mana
	// rows do.
	asThough := g.ReachesOpponentsArtifactForEffect(seat, card)
	seatsOwn := func(a ActivatedAbilityView) bool { return a.reachesAcross() || asThough }
	byIndex := make(map[int]ActivatedAbilityView, len(mine))
	for _, a := range mine {
		if seatsOwn(a) {
			if !a.reachesAcross() {
				a.AnyPlayer = true
			}
			byIndex[a.Index] = a
		}
	}
	rows := make([]ActivatedAbilityView, len(c.ActivatedAbilities))
	for i, a := range c.ActivatedAbilities {
		if own, ok := byIndex[a.Index]; ok && seatsOwn(a) {
			// The grantor's name rides the exported row only
			// (stampGrantedAbilities); keep it on this copy too.
			own.GrantedBy = a.GrantedBy
			rows[i] = own
			continue
		}
		rows[i] = a
	}
	return rows
}

// anyPlayerManaRowsFor is anyPlayerActivatedRowsFor for the CR 605 list
// (#1864): each any-player mana row is projected afresh and run through
// the same five stamps the controller's rows get, with `seat` as the
// activator — so its condition ("only during their turn"), its counter
// and sacrifice options and its charged price are that seat's. The
// other rows are the exported (public) ones.
func (c *CardView) anyPlayerManaRowsFor(g *game.Game, card game.Card, seat uuid.UUID, restricted bool) []ManaAbilityView {
	mine := viewOfManaAbilities(&card)
	stampManaSacrificeOptions(g, &card, seat, mine)
	stampManaConditions(g, &card, seat, mine, restricted)
	stampManaIdentity(g, &card, seat, mine)
	stampManaCounterCosts(g, &card, seat, mine)
	stampManaChargedCost(g, nil, &card, seat, mine)
	// #4770: the mana its triggers would add goes to the activator's pool.
	if tm, ok := g.TapTriggerManaLocked(); ok {
		stampManaTriggerAdds(tm, &card, seat, mine)
	}
	// #6204 (ADR 0106 §1 amendment 2026-11-25): under a Piracy permission
	// a land's {T} rows are this seat's too. The seat's copy marks them
	// AnyPlayer, which to the client means "the viewer may activate this
	// row", and shows the "only to cast spells" tag its mana will carry.
	piracy := card.IsLand() && g.MayTapForeignLandsLocked(seat)
	// S11-13: every mana row of an opponent's artifact under The Fearsome
	// Flock's permission, with no restriction on its mana.
	asThough := g.ReachesOpponentsArtifactForEffect(seat, card)
	seatsOwn := func(m ManaAbilityView) bool { return m.AnyPlayer || asThough || (piracy && m.TapCost) }
	byIndex := make(map[int]ManaAbilityView, len(mine))
	for _, m := range mine {
		if seatsOwn(m) {
			if !m.AnyPlayer && asThough {
				m.AnyPlayer = true
			} else if !m.AnyPlayer {
				m.AnyPlayer = true
				m.Restrictions = append(append([]string(nil), m.Restrictions...), game.ManaRestrictCast)
			}
			byIndex[m.Index] = m
		}
	}
	rows := make([]ManaAbilityView, len(c.ManaAbilities))
	for i, m := range c.ManaAbilities {
		if own, ok := byIndex[m.Index]; ok && seatsOwn(m) {
			own.GrantedBy = m.GrantedBy
			own.BorrowedFrom = m.BorrowedFrom
			rows[i] = own
			continue
		}
		rows[i] = m
	}
	return rows
}

// stampZoneAbilities fills CardView.ZoneAbilities for every card in
// every NON-BATTLEFIELD zone an ability can function from (CR 113.6):
// a seat's own hand (cycling and typecycling, CR 702.29), their own
// graveyard (unearth CR 702.84a, scavenge CR 702.97a, embalm
// CR 702.128a), their command zone, and their cards in exile.
// #660 / ADR 0062 Decision 5, widened by #1221.
//
// The view's half of the same walk the legal enumerator makes
// (legal.enumerator.abilityZones) and the activation path accepts, so
// the rows a client can see, the moves a bot is offered and the
// activations the engine allows are one answer computed three times
// from one predicate rather than three answers (#544). The LIBRARY is
// missing from all three for the same reason: it is hidden, and no
// printed ability functions from one.
//
// Mirrors stampActivatedAbilities and is split from viewOfCard for
// the same reason: the cost projections (which cards in hand could
// pay a discard clause, which targets are legal) need a game handle,
// and viewOfCard has one card.
//
// The "you" is the card's OWNER, not a controller: a card outside the
// battlefield and the stack has no controller (CR 108.4), which is
// the same rule ActivateCatalogAbility reads off Card.Owner. For the
// per-seat piles that is the seat; for exile, the one shared pile
// holding every seat's cards, it is read off the card.
//
// The rows go to that seat ALONE, through castOffers (#1055): a
// graveyard is public but an ability row is not, because its target
// sets are narrowed by who is asking. Through #660 they were written
// to the exported field and the hand's own secrecy did the hiding;
// that stops working the moment the pile is one everybody can read.
// SpecialActions stays on the exported field and stays hand-only —
// foretell and suspend are announced out of a hand and nowhere else,
// so the zone redaction that has always hidden them still does.
//
// Runs under the read lock ViewOfGame already holds.
func stampZoneAbilities(g *game.Game, seats []PlayerView, exile *ZoneView) {
	// #1261: once per view, for the reason stampActivatedAbilities
	// gives — every hand, graveyard and exile card with an ability
	// asked it again otherwise.
	restricted := g.AnyActivationRestrictionsForEffect()
	for si := range seats {
		seat := &seats[si]
		owner, err := uuid.Parse(seat.ID)
		if err != nil {
			continue
		}
		for ci := range seat.Hand.Cards {
			c := &seat.Hand.Cards[ci]
			card, ok := liveCardForAbilityRows(g, c)
			if !ok {
				continue
			}
			c.stampZoneAbilitiesFor(owner, viewOfActivatedAbilities(g, *card, owner, game.ZoneHand, restricted))
			// #1228: the CR 605 rows beside the CR 602 ones. The same
			// pass, because it is the same question about the same
			// card — "what may you activate here" — and a second walk
			// of every hand would be a second answer to keep in step.
			c.stampZoneManaAbilitiesFor(owner, viewOfManaAbilitiesFromZone(card, game.ZoneHand))
			c.SpecialActions = viewOfSpecialActions(g, *card, owner, game.ZoneHand)
		}
		stampLibraryTopSpecialActions(g, &seat.Library, owner)
		stampCompanionSpecialActions(g, seat, owner)
		stampConspiracySpecialActions(g, seat, owner)
		stampVanguardAbilities(g, seat, owner)
		stampRankAbilities(g, seat, owner)
		stampZoneAbilitiesInPile(g, &seat.Graveyard, game.ZoneGraveyard, owner, restricted)
		stampZoneAbilitiesInPile(g, &seat.Command, game.ZoneCommand, owner, restricted)
		stampLibraryAbilities(g, seat, owner, restricted)
	}
	// Exile last, and with no seat of its own: it is one shared pile
	// and each card's owner is its "you" (CR 108.4), so the walk reads
	// the owner off the card rather than off the loop.
	stampZoneAbilitiesInPile(g, exile, game.ZoneExile, uuid.Nil, restricted)
}

// stampLibraryAbilities fills PlayerView.LibraryAbilities (S82 GAP12,
// #6479): each card in the seat's library with a CR 602 row that works from
// the library (CR 113.6) and is not a "while searching your library" row,
// projected with those rows stamped for its owner (CR 108.4). The list is
// in instance-ID order, never library order. FilterViewFor keeps it for the
// owner alone. A library with no such card, nearly every library, costs one
// row lookup per catalog card.
//
// Runs under the read lock ViewOfGame already holds.
func stampLibraryAbilities(g *game.Game, seat *PlayerView, owner uuid.UUID, restricted bool) {
	p := g.PlayerByIDForEffect(owner)
	if p == nil || p.Library == nil {
		return
	}
	var out []CardView
	for i := range p.Library.Cards {
		c := p.Library.Cards[i]
		raw, _ := game.ActivatedAbilitiesWithOrigins(c)
		if !libraryActivatable(raw) {
			continue
		}
		rows := viewOfActivatedAbilities(g, c, owner, game.ZoneLibrary, restricted)
		kept := rows[:0:0]
		for _, r := range rows {
			if r.Index >= 0 && r.Index < len(raw) && !raw[r.Index].WhileSearchingLibrary {
				kept = append(kept, r)
			}
		}
		if len(kept) == 0 {
			continue
		}
		cv := viewOfCard(c)
		cv.stampZoneAbilitiesFor(owner, kept)
		out = append(out, cv)
	}
	slices.SortFunc(out, func(a, b CardView) int { return cmp.Compare(a.InstanceID, b.InstanceID) })
	seat.LibraryAbilities = out
}

// libraryActivatable reports whether any of the rows works from a library
// outside a search (stampLibraryAbilities' cheap first test).
func libraryActivatable(rows []game.ActivatedAbilityShape) bool {
	for _, ab := range rows {
		if !ab.WhileSearchingLibrary && game.AbilityFunctionsFromZone(ab, game.ZoneLibrary) {
			return true
		}
	}
	return false
}

// libraryAbilitiesFor is FilterViewFor's projection of a seat's
// LibraryAbilities: nil for every viewer but the owner (and the player
// controlling the owner's whole turn), and for them the cards known and
// their own rows promoted.
func libraryAbilitiesFor(cards []CardView, owner, viewerID string, playingFor []string) []CardView {
	if len(cards) == 0 || viewerID == "" || viewerID == SpectatorViewerID {
		return nil
	}
	if owner != viewerID && !slices.Contains(playingFor, owner) {
		return nil
	}
	z := ZoneView{Kind: string(game.ZoneLibrary), Owner: owner, Count: len(cards), Cards: make([]CardView, len(cards))}
	for i, c := range cards {
		z.Cards[i] = redactCardForViewer(c, true)
	}
	return applyCastStampsFor(z, viewerID, playingFor...).Cards
}

// stampZoneAbilitiesInPile is stampZoneAbilities' per-pile body.
//
// `owner` is the seat every card in the pile belongs to, or uuid.Nil
// for a shared pile whose cards belong to different seats — exile is
// the one such pile, and passing Nil is what makes the walk read
// CardView.Owner instead of assuming one.
//
// Runs under the read lock ViewOfGame already holds.
func stampZoneAbilitiesInPile(g *game.Game, zone *ZoneView, kind game.ZoneKind, owner uuid.UUID, restricted bool) {
	if zone == nil {
		return
	}
	for ci := range zone.Cards {
		c := &zone.Cards[ci]
		you := owner
		if you == uuid.Nil {
			parsed, err := uuid.Parse(c.Owner)
			if err != nil {
				continue
			}
			you = parsed
		}
		card, ok := liveCardForAbilityRows(g, c)
		if !ok {
			continue
		}
		c.stampZoneAbilitiesFor(you, viewOfActivatedAbilities(g, *card, you, kind, restricted))
		// #1228: the CR 605 rows beside the CR 602 ones. Since #5896 a
		// graveyard card can carry one (Jack-o'-Lantern); the zone
		// predicate answers no for every other pile.
		c.stampZoneManaAbilitiesFor(you, viewOfManaAbilitiesFromZone(card, kind))
		// S8-15: a card's own special action declared in the command
		// zone (Commander Suspend), its owner's to take. Public like the
		// zone (CR 400.2): the row names nothing the card does not, and
		// the engine refuses it to anyone but the owner (CR 108.4).
		if kind == game.ZoneCommand {
			c.SpecialActions = viewOfSpecialActions(g, *card, you, kind)
		}
		// S8-25: a graveyard or exile card a cast permission opens may be
		// declared as another card (game/cast_as.go), by its owner.
		if (kind == game.ZoneGraveyard || kind == game.ZoneExile) && g.HasCastAsPermissionLocked(you) {
			c.SpecialActions = viewOfSpecialActions(g, *card, you, kind)
		}
	}
}

// stampStackAbilities fills CardView.ZoneAbilities on the spells on the
// stack whose activated abilities function there (CR 113.6, ADR 0106 §1
// amendment 2026-10-16, #1865): Lightning Storm's "Discard a land card:
// …", which any player may activate.
//
// stampZoneAbilities' rows, one zone over, and per SEAT rather than per
// owner: a spell has a controller (CR 112.2), and an any-player row is
// every seat's to activate, each with its own price, hand and verdicts
// (CR 602.1a, CR 109.5). So every seat game.MayActivate lets activate at
// least one row gets its own copy, stamped with itself as the activator,
// and only the rows it may activate. They ride castOffers, as the hand's
// and the graveyard's do, because a discard option lists the activator's
// HAND; FilterViewFor promotes the viewer's own (applyCastStampsFor).
//
// Runs under the read lock ViewOfGame already holds.
func stampStackAbilities(g *game.Game, stack *ZoneView) {
	if stack == nil || len(stack.Cards) == 0 {
		return
	}
	restricted := false
	restrictedRead := false
	for ci := range stack.Cards {
		c := &stack.Cards[ci]
		card, ok := liveCardForAbilityRows(g, c)
		if !ok || !game.HasStackAbility(*card) {
			continue
		}
		if !restrictedRead {
			restricted, restrictedRead = g.AnyActivationRestrictionsForEffect(), true
		}
		raw, origins := game.ActivatedAbilitiesWithOrigins(*card)
		for _, p := range g.Seats {
			if p == nil {
				continue
			}
			rows := viewOfActivatedAbilities(g, *card, p.ID, game.ZoneStack, restricted)
			mine := rows[:0:0]
			for _, r := range rows {
				if r.Index >= 0 && r.Index < len(raw) && g.MayActivateForEffect(p.ID, *card, game.ZoneStack, raw[r.Index], origins.At(r.Index)) {
					mine = append(mine, r)
				}
			}
			c.stampZoneAbilitiesFor(p.ID, mine)
		}
	}
}

// liveCardForAbilityRows resolves a projected card back to the
// engine's own Card so the ability rows can be computed off it, and
// declines the ones that could not have any.
//
// The empty oracle ID is the fast negative and the correctness one at
// once: a card with no catalog key has no catalog abilities to
// project, and since ADR 0069 an object CR 708.2a has silenced has
// the empty key too — so a face-down card in exile offers no rows
// without this function knowing what face-down means.
func liveCardForAbilityRows(g *game.Game, c *CardView) (*game.Card, bool) {
	if c.oracleID == "" {
		return nil, false
	}
	instanceID, err := uuid.Parse(c.InstanceID)
	if err != nil {
		return nil, false
	}
	return g.LookupCardPtrForEffect(instanceID)
}

// stampLibraryTopSpecialActions puts the special-action rows a GRANT
// offers on the top card of `owner`'s library (#1391: Fblthp, Lost on
// the Range's plot). The top is the last element, as it is for
// stampLibraryTop and the cast-permission stamps.
//
// It does not reveal anything, and it is not what decides who sees
// the rows. The rows sit on the projected card, so the same per-viewer
// redaction that hides the card hides them:
//
//   - the owner sees them only while they can see the card. A grant
//     with no "look at the top card" would leave the owner a
//     non-knower, and redactCardForViewer clears special_actions;
//   - an opponent never gets the card unless it is revealed
//     (keepKnownTopInLibraryZone). When it is revealed, FilterViewFor
//     still drops the rows, because they are the owner's to take.
//
// Found by instance ID rather than through liveCardForAbilityRows,
// because a grant reaches cards that have no catalog entry of their
// own. Fblthp gives plot to any nonland card.
//
// Runs under the read lock ViewOfGame already holds.
func stampLibraryTopSpecialActions(g *game.Game, lib *ZoneView, owner uuid.UUID) {
	if lib == nil || len(lib.Cards) == 0 {
		return
	}
	c := &lib.Cards[len(lib.Cards)-1]
	instanceID, err := uuid.Parse(c.InstanceID)
	if err != nil {
		return
	}
	card, ok := g.LookupCardForEffect(instanceID)
	if !ok {
		return
	}
	c.SpecialActions = viewOfSpecialActions(g, card, owner, game.ZoneLibrary)
}

// stampCompanionSpecialActions puts the companion's {3} row on the
// seat's companion view (ADR 0172 §6). The card is outside the game,
// in no zone the other stampers walk, and the engine answers for
// ZoneOutside. FilterViewFor keeps the row for the owner alone.
//
// Runs under the read lock ViewOfGame already holds.
func stampCompanionSpecialActions(g *game.Game, seat *PlayerView, owner uuid.UUID) {
	if seat.Companion == nil {
		return
	}
	for _, p := range g.Seats {
		if p == nil || p.ID != owner {
			continue
		}
		if card, ok := p.CompanionCard(); ok {
			seat.Companion.SpecialActions = viewOfSpecialActions(g, card, owner, game.ZoneOutside)
		}
		cards := p.CompanionCards()
		for i := range seat.Companions {
			if i < len(cards) && cards[i].InstanceID.String() == seat.Companions[i].InstanceID {
				seat.Companions[i].SpecialActions = viewOfSpecialActions(g, cards[i], owner, game.ZoneOutside)
			}
		}
		return
	}
}

// stampConspiracySpecialActions puts the reveal_agenda row on each of
// the seat's face-down conspiracies (ADR 0227, CR 702.106c). They are in
// the command zone's emblem container, which no other stamper walks.
// FilterViewFor keeps the rows for the owner alone.
//
// Runs under the read lock ViewOfGame already holds.
func stampConspiracySpecialActions(g *game.Game, seat *PlayerView, owner uuid.UUID) {
	if len(seat.Conspiracies) == 0 {
		return
	}
	cards := g.ConspiraciesOf(owner)
	for i := range seat.Conspiracies {
		if i < len(cards) {
			seat.Conspiracies[i].SpecialActions = viewOfSpecialActions(g, cards[i], owner, game.ZoneCommand)
			// ADR 0227's 2026-11-30 amendment: a face-up conspiracy's
			// activated abilities (Sovereign's Realm), activated from the
			// command zone as an emblem's are (#5868, CR 315.5).
			if !cards[i].FaceDown {
				seat.Conspiracies[i].ZoneAbilities = viewOfActivatedAbilities(g, cards[i], owner, game.ZoneCommand, g.AnyActivationRestrictionsForEffect())
			}
		}
	}
}

// stampVanguardAbilities puts the activated abilities of the seat's
// vanguard on its view (ADR 0232 §6, CR 902.7): activated from the
// command zone as an emblem's are (#5868). FilterViewFor keeps them for
// the owner alone.
//
// Runs under the read lock ViewOfGame already holds.
func stampVanguardAbilities(g *game.Game, seat *PlayerView, owner uuid.UUID) {
	if seat.Vanguard == nil {
		return
	}
	if c, ok := g.VanguardOf(owner); ok {
		seat.Vanguard.Card.ZoneAbilities = viewOfActivatedAbilities(g, c, owner, game.ZoneCommand, g.AnyActivationRestrictionsForEffect())
	}
}

// stampRankAbilities puts the activated abilities of the seat's rank on
// its view (S7-21), as stampVanguardAbilities does for a vanguard.
// FilterViewFor keeps them for the owner alone.
//
// Runs under the read lock ViewOfGame already holds.
func stampRankAbilities(g *game.Game, seat *PlayerView, owner uuid.UUID) {
	if seat.Rank == nil {
		return
	}
	if c, ok := g.RankOf(owner); ok {
		restricted := g.AnyActivationRestrictionsForEffect()
		seat.Rank.ZoneAbilities = viewOfActivatedAbilities(g, c, owner, game.ZoneCommand, restricted)
		// S10-04: a seat that may activate another player's rank ability
		// (First Officer (Rank)) gets this rank's rows as its own copy,
		// stamped with it as the activator; FilterViewFor hands that copy
		// to that seat alone.
		for _, p := range g.Seats {
			if p == nil || p.ID == owner || g.OtherRankActivationsForEffect(p.ID) <= 0 {
				continue
			}
			seat.Rank.stampZoneAbilitiesFor(p.ID, viewOfActivatedAbilities(g, c, p.ID, game.ZoneCommand, restricted))
		}
	}
}

// VanguardView is PlayerView.vanguard (ADR 0232 §6): the vanguard card
// and its printed modifiers (CR 313.6, 313.7).
type VanguardView struct {
	Card CardView `json:"card"`
	// HandModifier is added to its owner's starting and maximum hand
	// size of seven (CR 902.5).
	HandModifier int `json:"hand_modifier"`
	// LifeModifier is added to its owner's starting life (CR 902.4).
	LifeModifier int `json:"life_modifier"`
}

// viewOfSpecialActions projects the CR 116.2 special actions a card
// offers, with the engine's own per-kind timing answer stamped on
// each (ADR 0062 Decision 4).
//
// Two callers and two "you": a card in its owner's HAND, where the
// foretell and suspend rows live, and a face-down BATTLEFIELD
// permanent, where the turn-face-up row does and the "you" is its
// controller (CR 708.6, ADR 0082 decision 9). One projection for
// both, off one engine accessor, so a row the client can see is a row
// the engine would accept.
//
// #1391 added a third: the top card of its owner's LIBRARY, where a
// permanent's grant (Fblthp, Lost on the Range) may offer plot. `zone`
// says which of the three this is, and the engine answers for that
// zone (SpecialActionsOfferedLocked).
//
// A kind the engine cannot carry out is not projected at all: the
// client must never show a row the server would refuse.
//
// Runs under the read lock ViewOfGame already holds.
func viewOfSpecialActions(g *game.Game, card game.Card, owner uuid.UUID, zone game.ZoneKind) []SpecialActionView {
	var out []SpecialActionView
	for _, sa := range g.SpecialActionsOfferedLocked(owner, card, zone) {
		if !game.SpecialActionKindBuilt(sa.Kind) {
			continue
		}
		view := SpecialActionView{
			Kind:      string(sa.Kind),
			Label:     sa.Label,
			Cost:      sa.Cost,
			Available: g.SpecialActionOfferTimingOKLocked(owner, card, sa),
			Door:      game.DoorName(sa.Door),
			Route:     string(sa.Route),
		}
		// #1319: the charged price, after every CR 601.2f cost
		// modifier on the battlefield — Ranar the Ever-Watchful's
		// foretell discount. Left nil on a pricing error, exactly as
		// ActivatedAbilityView.ChargedManaCost does, so the client
		// falls back to Cost rather than showing a stale charge.
		// #5844: and a tax on a cost that prints no mana, the engine's
		// payment gate (SpecialActionChargesManaForEffect).
		if g.SpecialActionChargesManaForEffect(owner, card, sa.Kind, sa) {
			if charged, err := g.SpecialActionManaCostForEffect(owner, card, sa.Kind, sa); err == nil {
				s := charged.String()
				view.ChargedCost = &s
			}
		}
		// #5249: a cost with an {X} asks for X, under the ceiling the
		// engine would let the viewer pay (CR 107.3d).
		if game.SpecialActionDemandsX(sa) {
			view.DemandsX = true
			view.XMin = game.SpecialActionXFloor(sa)
			if x, ok := g.SpecialActionXCeilingForEffect(owner, card, sa); ok {
				view.XMax = &x
			}
		}
		// #6249: a reveal morph cost lists the hand cards that pay it.
		for _, id := range g.FaceUpRevealOptionsForEffect(owner, sa) {
			view.RevealOptions = append(view.RevealOptions, id.String())
		}
		// S82: Gift of Doom's sacrifice morph cost lists the creatures
		// that pay it, and its "you may attach it to a creature" the
		// creatures it could be attached to as it turns face up.
		for _, id := range g.FaceUpSacrificeOptionsForEffect(owner, card.InstanceID, sa) {
			view.SacrificeOptions = append(view.SacrificeOptions, id.String())
		}
		if sa.Kind == game.SpecialActionTurnFaceUp {
			for _, id := range g.FaceUpAttachOptionsForEffect(card.InstanceID, uuid.Nil) {
				view.AttachOptions = append(view.AttachOptions, id.String())
			}
		}
		// S82: Gathan Raiders' discard and Fathom Seer's return morph
		// costs list what pays them, and Vesuvan Shapeshifter's "you may
		// choose another creature" what it could copy.
		for _, id := range g.FaceUpDiscardOptionsForEffect(owner, sa) {
			view.DiscardOptions = append(view.DiscardOptions, id.String())
		}
		if sa.ReturnCount > 0 {
			view.ReturnCount = sa.ReturnCount
			view.ReturnSacrifices = sa.ReturnSacrifices
			for _, id := range g.FaceUpReturnOptionsForEffect(owner, card.InstanceID, sa) {
				view.ReturnOptions = append(view.ReturnOptions, id.String())
			}
		}
		if sa.Kind == game.SpecialActionTurnFaceUp {
			for _, id := range g.FaceUpCopyOptionsForEffect(card.InstanceID) {
				view.CopyOptions = append(view.CopyOptions, id.String())
			}
		}
		out = append(out, view)
	}
	return out
}

// stampManaConditions sets ManaAbilityView.ConditionUnmet for every
// mana ability whose activation condition is false right now (#743):
// the closure ActivateManaAbility gates on, with the controller as
// "you". Split from viewOfManaAbilities for the reason the sacrifice
// options are — that projection has no game handle. Caller must hold
// g's read lock.
//
// `restricted` is g.AnyActivationRestrictionsForEffect(), which the
// caller takes ONCE per view (#1261): it walks the battlefield, and
// this runs for every permanent on it.
func stampManaConditions(g *game.Game, card *game.Card, controller uuid.UUID, views []ManaAbilityView, restricted bool) {
	if len(views) == 0 {
		return
	}
	raw := game.ManaAbilitiesOf(card)
	// ADR 0155: a borrower's rows are read by their published index —
	// a lent row that does not function on the battlefield is left out
	// of the views, so views[i] need not be raw[r] — and its once-each-
	// turn lent rows by their origin.
	var origins game.AbilityOrigins
	borrower := game.HasBorrowedAbilities(card)
	if borrower {
		_, origins = game.ManaAbilitiesWithOriginsOf(card)
	}
	for i := range views {
		r := i
		if borrower {
			r = views[i].Index
		}
		if r < 0 || r >= len(raw) {
			continue
		}
		// #1210, CR 602.5: the board-wide gate's reason, from the
		// one function the engine, the enumerator and the auto-tapper
		// all call. Mana: true, and the RESTRICTION decides what that
		// means — Cursed Totem reaches a Birds of Paradise's {G},
		// Pithing Needle never does.
		if restricted {
			views[i].CantActivate = g.CantActivateReasonLocked(controller, *card, game.ZoneBattlefield,
				game.ManaActivationAbilityOf(raw[r]))
		}
		// #3976: a row whose spend restriction is computed (Cavern of
		// Souls' chosen type) carries the list the mint would stamp now,
		// not the empty declared one, so a reader without a game handle
		// (the client's warning, the bot's turn planner) sees it.
		if raw[r].RestrictionsFunc != nil {
			views[i].Restrictions = g.ManaAbilityRestrictionsLocked(controller, card.InstanceID, raw[r])
		}
		// ADR 0129 §8: a controller short of the energy the row costs
		// gets the engine's own refusal, so the row greys and the click
		// and the engine agree.
		if views[i].CantActivate == "" && raw[r].EnergyCost > 0 {
			if short := game.EnergyShortfall(g.PlayerByIDForEffect(controller), raw[r].EnergyCost); short != nil {
				views[i].CantActivate = short.Error()
			}
		}
		// CR 701.59b: a collect evidence cost (Cryptex) whose graveyard
		// falls short of the floor can't be chosen, so the row greys with
		// the CR 602 row's words.
		if ec := raw[r].ExileCards; views[i].CantActivate == "" && ec.IsCollectEvidence() &&
			!g.ExileCostPayableForEffect(controller, card.InstanceID, ec) {
			views[i].CantActivate = "Your graveyard does not hold enough to exile for this cost."
		}
		// #1183: the exhaust flag, stamped beside the condition
		// because the client reads them off the same row and greys
		// with the same code — and separately from it, because the
		// two recover differently (a condition may hold again next
		// turn; an exhaust only if the permanent becomes a new
		// object). The one reader the engine, the enumerator and the
		// auto-tapper all use.
		views[i].Exhausted = g.ManaAbilityExhausted(controller, card.InstanceID, raw[r])
		if borrower && g.BorrowedRowSpentLocked(card.InstanceID, origins.At(r)) {
			views[i].Exhausted = true
		}
		if raw[r].Condition == nil {
			continue
		}
		views[i].ConditionUnmet = !raw[r].Condition(g, controller, card.InstanceID)
	}
}

// stampManaIdentity sets ManaAbilityView.AddsNoMana for every mana
// ability that CR 903.4f leaves with nothing to add (#844): Command
// Tower, Arcane Signet, Commander's Sphere or Path of Ancestry under a
// controller with no commander or a colourless one. Same question the
// engine answers when the ability fires, asked here so the client can
// grey the row instead of letting a player tap a land for no mana.
// Split from viewOfManaAbilities for the reason the conditions are:
// that projection has no game handle. Caller must hold g's read lock.
func stampManaIdentity(g *game.Game, card *game.Card, controller uuid.UUID, views []ManaAbilityView) {
	if len(views) == 0 {
		return
	}
	raw := game.ManaAbilitiesOf(card)
	for i := range views {
		if i >= len(raw) {
			continue
		}
		// #1443: the colour lists a pick would offer, from the same
		// narrowing the prompt uses. Nil for a fixed output and for an
		// ability that adds nothing, whose picking slots all narrowed
		// away. The three answers share one reading of the ability's
		// output (#3615, perf3): ManaAbilityAddsNoMana,
		// ManaAbilityColorOptions and, beside a non-empty list,
		// ManaAbilityAddsDifferentColors.
		// #7249: and a computed output, as the activation would add it
		// now, when the row has no fixed one and adds mana. #10299
		// (perf12): from the same reading as the three answers above.
		var produces string
		views[i].AddsNoMana, views[i].ColorOptions, views[i].DifferentColors, produces =
			game.ManaAbilityIdentityProduces(g, controller, card.InstanceID, raw[i], views[i].Produced)
		if views[i].Produced == "" && !views[i].AddsNoMana {
			views[i].ProducesNow = produces
		}
	}
}

// stampManaIfEntered sets ManaAbilityView.ProducesNow on a card that is
// not on the battlefield (a library search's option, #7249): what each
// row whose computation reads only the board would add if the card
// entered under `controller` now, and ConditionUnmet for a row with an
// activation condition (#7612). Rows that read the source
// itself are left alone, since off the battlefield it has no power,
// counters or chosen colour yet. Caller must hold g's read lock.
func stampManaIfEntered(g *game.Game, card *game.Card, controller uuid.UUID, views []ManaAbilityView) {
	if len(views) == 0 {
		return
	}
	raw := game.ManaAbilitiesOf(card)
	for i := range views {
		r := views[i].Index
		if r < 0 || r >= len(raw) {
			continue
		}
		// #7612: Shrine of the Forsaken Gods' seven lands. The card
		// itself is not counted yet, so the answer errs to "unmet".
		if raw[r].Condition != nil {
			views[i].ConditionUnmet = !raw[r].Condition(g, controller, card.InstanceID)
		}
		// #7612: a Reflecting Pool's row reads other permanents too.
		if !raw[r].ProducedReadsBoard && !raw[r].DerivesFromOtherSources || views[i].Produced != "" {
			continue
		}
		views[i].ProducesNow = game.ManaAbilityProducesLocked(g, controller, card.InstanceID, raw[r])
	}
}

// stampManaChargedCost sets ManaAbilityView.ChargedManaCost for every
// mana ability whose own activation cost has a mana component (#1191,
// #1190): CR 605.1a makes a mana ability an activated ability, so the
// CR 601.2f pass — and the row that shows what it charges — reaches
// the Signet cycle's "{1}, {T}" and Loot, the Pathfinder's exhaust
// "{G}, {T}" exactly as it reaches a CR 602 ability. Split from
// viewOfManaAbilities for the reason the conditions and the identity
// are — that projection has no game handle. Left nil on a pricing
// error, exactly as the activated-ability row does, so the client
// falls back to ManaCost rather than showing a stale charge; a
// discount that empties the component out completely still stamps a
// pointer to "", which is a real answer and not the same as nil (see
// ManaAbilityView.ChargedManaCost). Caller must hold g's read lock.
//
// gate is the projection's once-per-frame "is any mana ability taxed at
// all" answer (#7065, perf4; game.ImposedSacrificeGate); nil asks per row.
func stampManaChargedCost(g *game.Game, gate *game.ImposedSacrificeGate, card *game.Card, controller uuid.UUID, views []ManaAbilityView) {
	if len(views) == 0 {
		return
	}
	raw := game.ManaAbilitiesOf(card)
	for i := range views {
		// #5382: a tap-only row an activation cost increase taxes is
		// stamped too, so the chip shows the {2} the engine charges.
		if i >= len(raw) || !g.ManaAbilityChargesManaWith(gate, controller, *card, raw[i]) {
			continue
		}
		views[i].PhyrexianSymbols, views[i].PhyrexianGranted = phyrexianSymbolsIn(g, controller, raw[i].ManaCost)
		if charged, err := g.ManaAbilityManaCostForEffect(controller, *card, raw[i]); err == nil {
			s := charged.String()
			views[i].ChargedManaCost = &s
		}
	}
}

// stampManaTriggerAdds sets ManaAbilityView.TriggerAdds (#4770): the
// mana a tap for each row would add through triggered mana abilities,
// from the auto-tap planner's judge (game.TapTriggerMana). A nil reader,
// which is every board with no triggered mana ability, stamps nothing.
// A row is read by its published index, as stampManaConditions reads a
// borrower's. Caller must hold g's read lock.
func stampManaTriggerAdds(tm *game.TapTriggerMana, card *game.Card, controller uuid.UUID, views []ManaAbilityView) {
	if tm == nil || len(views) == 0 {
		return
	}
	raw := game.ManaAbilitiesOf(card)
	for i := range views {
		r := views[i].Index
		if r < 0 || r >= len(raw) {
			continue
		}
		views[i].TriggerAdds = tm.AddsLocked(controller, card, &raw[r])
	}
}

// stampManaCounterCosts fills ManaAbilityView's counter half (#789):
// Vivid Creek's charge counter, Ramos's five +1/+1 counters, Mage-Ring
// Network's "any number of storage counters". Split from
// viewOfManaAbilities for the reason the conditions and the identity
// are — that projection has no game handle, and the option list is a
// walk of the battlefield. Caller must hold g's read lock.
func stampManaCounterCosts(g *game.Game, card *game.Card, controller uuid.UUID, views []ManaAbilityView) {
	if len(views) == 0 {
		return
	}
	raw := game.ManaAbilitiesOf(card)
	for i := range views {
		if i >= len(raw) {
			continue
		}
		views[i].CounterCostView = counterCostView(g, controller, card.InstanceID, raw[i].RemoveCounters, raw[i].AddCounter)
	}
}

// stampCombatTargets fills the two S27 combat-target projections that
// need a game handle: the KIND of each attacker's declared target,
// and the declaring player's legal attack-target set.
//
// Split out of viewOfCard for the reason stampActivatedAbilities is:
// classifying an id as a seat, a planeswalker or a battle means
// looking at the rest of the game, and viewOfCard has one card.
//
// Caller must hold g's read lock (ReadSnapshot already does).
func stampCombatTargets(g *game.Game, view *GameView) {
	bands := g.AttackBandNumbersLocked()
	for i := range view.Battlefield.Cards {
		c := &view.Battlefield.Cards[i]
		if c.AttackingTarget == "" {
			continue
		}
		id, err := uuid.Parse(c.AttackingTarget)
		if err != nil {
			continue
		}
		if kind := g.ClassifyAttackTargetForEffect(id); kind != "" {
			c.AttackingTargetKind = string(kind)
		}
		// ADR 0224: the band it attacks in.
		if atk, err := uuid.Parse(c.InstanceID); err == nil && bands != nil {
			c.AttackBand = bands[atk]
		}
		// #1364: the attacker-based read, so an attacker whose
		// planeswalker or battle has left still names the player who
		// may block it (CR 506.4c) — what the verb accepts.
		if atk, err := uuid.Parse(c.InstanceID); err == nil {
			if d := g.DefendingPlayerForAttackerForEffect(atk); d != uuid.Nil {
				c.DefendingPlayer = d.String()
			}
		}
	}
	// #1597: the creatures a defending player owes a block with.
	if g.Turn.Step == game.StepDeclareBlockers {
		stampBlockRefusals(g, view)
		if owed := g.MustBlockForEffect(); len(owed) > 0 {
			for i := range view.Battlefield.Cards {
				c := &view.Battlefield.Cards[i]
				if id, err := uuid.Parse(c.InstanceID); err == nil {
					if _, ok := owed[id]; ok {
						c.MustBlock = true
					}
				}
			}
		}
	}
	if g.Turn.Step != game.StepDeclareAttackers {
		return
	}
	view.Turn.TeamAttackDeclared = g.TeamAttackDeclaredForEffect()
	// #1571: the creatures the active player owes an attack with.
	if owed := g.MustAttackForEffect(); len(owed) > 0 {
		for i := range view.Battlefield.Cards {
			c := &view.Battlefield.Cards[i]
			if id, err := uuid.Parse(c.InstanceID); err == nil && len(owed[id]) > 0 {
				c.MustAttack = true
			}
		}
	}
	if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
		return
	}
	// The player declaring now: under shared team turns, the active seat's
	// teammate once the declaration is theirs (#9339).
	declaring := g.AttackDeclaringPlayerForEffect()
	if declaring == uuid.Nil {
		return
	}
	// ADR 0080: the per-creature attack tax, priced against a
	// REPRESENTATIVE attacker rather than a real one, because the
	// field is about the target and the printed family charges the
	// same for every creature. Any creature the active seat controls
	// answers the question; the first one is used so the answer is
	// stable frame to frame.
	probe := attackTaxProbe(g, declaring)
	for _, t := range g.AttackTargetsForEffect(declaring) {
		row := AttackTargetView{
			Kind: string(t.Kind),
			ID:   t.ID.String(),
		}
		if probe != uuid.Nil {
			price := g.PriceAttackDeclarationForEffect([]game.AttackDeclaration{{
				Attacker: probe,
				Target:   t.ID,
			}})
			row.Tax, row.TaxLife = price.Cost, price.Life
			row.TaxPhyrexian, row.TaxPhyrexianGranted = phyrexianSymbolsIn(g, declaring, row.Tax)
		}
		// #1533: the CR 508.1c room left under any attack limit.
		if room, limited := g.AttackLimitRoomForEffect(t.ID); limited {
			row.AttackLimit = &room
		}
		view.Turn.AttackTargets = append(view.Turn.AttackTargets, row)
	}
}

// attackTaxProbe picks the creature the attack-tax preview is priced
// against: the active seat's first battlefield creature, or uuid.Nil
// when it controls none (in which case there is nothing to declare and
// no price to show).
//
// A probe rather than a per-creature matrix because AttackTargetView
// is a per-TARGET row and every printed attack tax charges the same
// for every creature. The enumerator's MoveCost.Mana is the per-move
// answer for a consumer that needs one.
//
// Caller holds g's read lock.
func attackTaxProbe(g *game.Game, seat uuid.UUID) uuid.UUID {
	if g.Battlefield == nil {
		return uuid.Nil
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == seat && c.IsCreature() {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

// stampBlockRefusals is #3898's two declare-blockers stamps: on each
// creature a pending defender could declare, the attackers it could not
// block alone and why; on each attacker, the fewest creatures that may
// block it when that is more than one.
//
// Caller must hold g's read lock with fresh layers (ReadSnapshot does).
func stampBlockRefusals(g *game.Game, view *GameView) {
	if g.Battlefield == nil {
		return
	}
	refusals := g.LoneBlockRefusalsForEffect()
	for i := range view.Battlefield.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		card := &g.Battlefield.Cards[i]
		c := &view.Battlefield.Cards[i]
		if card.AttackingTarget != uuid.Nil && !card.FaceDown {
			if n := g.MinBlockersForEffect(card); n >= 2 {
				c.MinBlockers = n
			}
		}
		for _, r := range refusals[card.InstanceID] {
			c.BlockRefusals = append(c.BlockRefusals, BlockRefusalView{
				Attacker: r.Attacker.String(),
				Reason:   string(r.Reason),
				Message:  r.Sentence,
			})
		}
	}
}

// stampCombatCosts projects the non-mana costs to attack and to block
// (#6190) onto each battlefield creature: the clause, the count and the
// candidates, so the attack and block docks can prompt for them and send
// the answer with the declaration.
//
// Public, like every other combat fact in the view: the candidates are
// permanents on the battlefield and the clause is printed on a card
// everyone can read.
//
// The attack half is priced against the creature's FIRST legal attack
// target, because every clause in the family ("this creature can't
// attack unless …") is about the attacking creature and charges the same
// whatever it attacks; a creature with no legal target shows none, since
// there is nothing to declare. A tax that priced one target differently
// would make this field a lie, exactly as AttackTargetView.Tax says of
// its own.
//
// Caller holds g's read lock with fresh layers. The view and battlefield
// slices are kept in step by index.
func stampCombatCosts(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	// #10072: a controller's attack targets do not depend on the
	// creature, and each list walks the battlefield, so it is read once
	// per controller for the frame instead of once per creature.
	targetsOf := map[uuid.UUID][]game.AttackTargetRef{}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		card := &g.Battlefield.Cards[i]
		if card.FaceDown || !game.IsCreaturePtr(card) {
			continue
		}
		if demands := g.BlockCostDemandsForEffect(card); len(demands) > 0 {
			view.Cards[i].BlockCost = combatCostDemandViews(demands)
		}
		targets, ok := targetsOf[card.Controller]
		if !ok {
			targets = g.AttackTargetsForEffect(card.Controller)
			targetsOf[card.Controller] = targets
		}
		if len(targets) == 0 {
			continue
		}
		if demands := g.AttackCostDemandsForEffect(card, targets[0].ID); len(demands) > 0 {
			view.Cards[i].AttackCost = combatCostDemandViews(demands)
		}
	}
}

// combatCostDemandViews is the engine's demands on the wire.
func combatCostDemandViews(demands []game.CombatCostDemandView) []CombatCostDemandView {
	out := make([]CombatCostDemandView, 0, len(demands))
	for _, d := range demands {
		row := CombatCostDemandView{
			Kind:   string(d.Kind),
			Clause: d.Clause,
			Source: d.SourceName,
			Count:  d.Count,
		}
		for _, id := range d.Candidates {
			row.Candidates = append(row.Candidates, id.String())
		}
		out = append(out, row)
	}
	return out
}

// stampNoUntap projects the untap-step state that needs the game handle.
// Caller holds g's read lock. The view and battlefield slices are kept in
// the same order by viewOfZone, so this pass can use the card index without
// exposing the internal marker representation.
// stampDefenderRefusals adds the "can't attack unless defending player
// controls <X>" rows to each battlefield creature's
// attack_target_restrictions (ADR 0107 §2 decision 3, #1879): one row per
// opponent who controls none of X right now. They need the rest of the
// board, which viewOfCard does not have, so they are stamped here.
//
// Caller must hold g's read lock with fresh layers (ReadSnapshot does).
func stampDefenderRefusals(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		card := &g.Battlefield.Cards[i]
		if card.FaceDown {
			continue
		}
		for _, r := range g.DefenderRefusalsForEffect(card) {
			view.Cards[i].AttackTargetRestrictions = append(view.Cards[i].AttackTargetRestrictions, AttackTargetRestrictionView{
				Player:        r.Player.String(),
				Planeswalkers: !r.PlayerOnly,
				Source:        r.Restriction.SourceName,
				Unless:        game.PermanentQueriesNoun(r.Restriction.DefenderMustControl),
				Reason:        r.Why,
			})
		}
	}
}

// stampDeathMarks is ADR 0108's two chips: "exiled if it dies this turn"
// and "can't be regenerated this turn", on each battlefield permanent
// that carries one — and ADR 0109 §10's riot haste, the third chip a
// resolved record on the permanent puts there.
func stampDeathMarks(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil || len(g.ScopedEffects) == 0 {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		id := g.Battlefield.Cards[i].InstanceID
		view.Cards[i].ExiledIfItDies = g.ExileIfItWouldDieLabels(id)
		view.Cards[i].CantBeRegenerated = g.PermanentCantBeRegeneratedForEffect(id)
		view.Cards[i].DetainedBy = g.DetainedByForEffect(id)
		view.Cards[i].AssignsNoCombatDamage = g.PermanentAssignsNoCombatDamageForEffect(id)
		view.Cards[i].RiotHaste = g.RiotHasteForEffect(id)
	}
}

// stampHostLostGrants is CardView.HostLostGrants on each attachment whose
// host has lost what it grants (#9608).
func stampHostLostGrants(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	cards := g.Battlefield.Cards
	var lost map[uuid.UUID]*game.Card
	for i := range cards {
		if cards[i].HasLostAllAbilities() {
			if lost == nil {
				lost = map[uuid.UUID]*game.Card{}
			}
			lost[cards[i].InstanceID] = &cards[i]
		}
	}
	if lost == nil {
		return
	}
	for i := range view.Cards {
		if i >= len(cards) {
			break
		}
		if c := &cards[i]; c.AttachedTo.Kind == game.TargetCard {
			view.Cards[i].HostLostGrants = g.GrantLostToAbilityRemovalForEffect(lost[c.AttachedTo.ID], c)
		}
	}
}

// stampUmbraArmor is CardView.UmbraArmor on each battlefield permanent an
// Aura with umbra armor is attached to (#9010).
func stampUmbraArmor(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	enchanted := map[uuid.UUID]bool{}
	for i := range g.Battlefield.Cards {
		if a := &g.Battlefield.Cards[i]; a.AttachedTo.Kind == game.TargetCard && a.HasSubtype("Aura") {
			enchanted[a.AttachedTo.ID] = true
		}
	}
	if len(enchanted) == 0 {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		if id := g.Battlefield.Cards[i].InstanceID; enchanted[id] {
			view.Cards[i].UmbraArmor = g.UmbraArmorAurasForEffect(id)
		}
	}
}

// stampCombatDamageLimits is CardView.CombatDamageLimit on each creature a
// standing prevention covers (#7610).
func stampCombatDamageLimits(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	limits := g.CombatDamageLimitsForEffect()
	if len(limits) == 0 {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		if n, ok := limits[g.Battlefield.Cards[i].InstanceID]; ok {
			view.Cards[i].CombatDamageLimit = &n
		}
	}
}

// stampLandTypeEffects is ADR 0109 §1's chip: the resolved effects
// setting or adding a land type on each battlefield permanent.
func stampLandTypeEffects(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil || len(g.ScopedEffects) == 0 {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		for _, e := range g.LandTypeEffectsForEffect(g.Battlefield.Cards[i].InstanceID) {
			view.Cards[i].LandTypeEffects = append(view.Cards[i].LandTypeEffects, LandTypeEffectView{
				// Never null on the wire: a "loses all land types" entry
				// has no types and says so with loses_all.
				Types:          append([]string{}, e.Types...),
				InAddition:     e.InAddition,
				LosesAll:       e.LosesAll,
				LosesAbilities: e.LosesAbilities,
				Gains:          append([]string(nil), e.Gains...),
				Until:          e.Until,
				Source:         e.Source,
			})
		}
	}
}

// stampCrewedAndSaddledBy sets CardView.CrewedBy / SaddledBy on each
// battlefield permanent from the turn tally's crew records (ADR 0186 §6).
// Asked of the permanent's current object, so a Vehicle that left and came
// back shows nobody. The tally is empty on most frames, which is the
// early return.
func stampCrewedAndSaddledBy(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil || len(g.TurnTally.Crews) == 0 {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		card := &g.Battlefield.Cards[i]
		if card.FaceDown {
			continue
		}
		ref := game.ObjectRef{ID: card.InstanceID, Epoch: card.ObjectEpoch}
		view.Cards[i].CrewedBy = crewIDStrings(g.CreaturesThatCrewedForEffect(ref))
		view.Cards[i].SaddledBy = crewIDStrings(g.CreaturesThatSaddledForEffect(ref))
	}
}

func crewIDStrings(ids []uuid.UUID) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func stampNoUntap(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	// #1261: the board's restrictions gathered once for the whole
	// battlefield, not once per permanent.
	restricted := g.UntapStepRestrictedCheckerLocked()
	cant := g.CantBecomeUntappedCheckerLocked()
	others := g.OtherUntapStepCheckerLocked()
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		card := &g.Battlefield.Cards[i]
		// #8010: untapped on other players' turns too.
		if others(card) {
			view.Cards[i].UntapsOnOthersTurns = true
		}
		// A face-down permanent has no abilities, so its own static
		// restriction reads false — but a hold (#1313) comes from
		// ANOTHER object's resolved ability and applies face-down or
		// not, like a next-step marker.
		never := cant(card)
		static := (!card.FaceDown && restricted(card)) || g.UntapHeldLocked(card) || never
		next := projectedUntapSkipPlayers(g, card)
		if !static && len(next) == 0 {
			continue
		}
		view.Cards[i].NoUntap = &NoUntapView{Static: static, Never: never, Next: next}
	}
}

func projectedUntapSkipPlayers(g *game.Game, card *game.Card) []string {
	if card == nil {
		return nil
	}
	// #3995: a player-wide skip ("lands target player controls don't
	// untap during their next untap step") names no permanent, so it is
	// asked of each one here and shown as the same next-step badge.
	wide := g.PlayerUntapSkipsCoveringLocked(card)
	if len(card.NextUntapSkips) == 0 && len(wide) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{}, len(card.NextUntapSkips))
	players := make([]string, 0, len(card.NextUntapSkips))
	keyed := make([]uuid.UUID, 0, len(card.NextUntapSkips))
	for _, skip := range card.NextUntapSkips {
		if skip.While != nil {
			// A hold is projected as Static by stampNoUntap.
			continue
		}
		playerID := skip.Player
		if playerID == uuid.Nil {
			playerID = card.Controller
		}
		keyed = append(keyed, playerID)
	}
	keyed = append(keyed, wide...)
	for _, playerID := range keyed {
		if playerID == uuid.Nil || !livePlayer(g, playerID) {
			continue
		}
		if _, ok := seen[playerID]; ok {
			continue
		}
		seen[playerID] = struct{}{}
		players = append(players, playerID.String())
	}
	return players
}

func livePlayer(g *game.Game, id uuid.UUID) bool {
	for _, p := range g.Seats {
		if p != nil && p.ID == id {
			return !p.Eliminated
		}
	}
	return false
}

// stampManaSacrificeOptions fills the card-shaped cost clauses on a
// permanent's MANA abilities: the sacrifice clause (Ashnod's Altar,
// Phyrexian Altar), since #1213 the discard clause (Skirge
// Familiar), and since #1283 the exile-a-card clause (Cadaverous Bloom).
//
// Split from viewOfManaAbilities because that runs while building the
// base card view, which has no game handle — computing a legal set
// needs one. Same division the activated abilities already use, and
// the same two lists: sacrificeCostOptions and
// DiscardCostOptionsForEffect.
func stampManaSacrificeOptions(g *game.Game, card *game.Card, controller uuid.UUID, views []ManaAbilityView) {
	if len(views) == 0 {
		return
	}
	raw := game.ManaAbilitiesOf(card)
	for i := range views {
		if i >= len(raw) {
			continue
		}
		// #6205: with every sacrifice the board imposes folded in (a
		// copy: raw is the catalog's slice).
		row, _ := g.ImposedSacrificeManaAbilityForEffect(controller, *card, raw[i])
		if row.SacrificeOther != nil {
			views[i].SacrificeLabel = row.SacrificeOther.Label
			views[i].SacrificeOptions = sacrificeCostOptions(g, controller, row.SacrificeOther, card.InstanceID, row.SacrificeCost)
		}
		if tc := raw[i].TapOthers; !tc.Empty() {
			views[i].TapOthersLabel = tc.Label
			views[i].TapOthersOptions = tapOthersCostOptions(g, controller, card.InstanceID, tc, raw[i].TapCost)
			// #6208: the untap form (Benthic Explorers), so the picker
			// says "Untap" rather than "Tap".
			views[i].TapOthersUntap = game.TapOthersUntaps(tc)
		}
		// #1600: the exile-a-permanent component (Food Chain), off the
		// walk the engine validates against.
		if ec := raw[i].ExilePermanents; !ec.Empty() {
			views[i].ExilePermanentLabel = ec.Label
			views[i].ExilePermanentOptions = exilePermanentCostOptions(g, controller, card.InstanceID, ec)
		}
		// #1213: the same three fields the activated view carries,
		// off the same walk, so the client's picker is one component
		// for both ability kinds.
		if dc := raw[i].DiscardCards; dc != nil && dc.N > 0 {
			views[i].DiscardCostN = dc.N
			views[i].DiscardCostLabel = dc.Label
			views[i].DiscardCostOptions = cardIDStrings(g.DiscardCostOptionsForEffect(controller, card.InstanceID, dc))
		}
		// #1283: the exile-a-card sibling, off its own walk.
		if ec := raw[i].ExileCards; ec != nil && (ec.N > 0 || ec.CountOpponents) {
			views[i].ExileCostN = g.ExileCostCountForEffect(controller, ec)
			views[i].ExileCostLabel = ec.Label
			views[i].ExileCostOptions = cardIDStrings(g.ExileCostOptionsForEffect(controller, card.InstanceID, ec))
			views[i].ExileCostZone = string(ec.Zone())
		}
		// Collect evidence N (Cryptex): the any-number form, off the
		// same walk, with its mana value floor.
		if ec := raw[i].ExileCards; ec.IsCollectEvidence() {
			views[i].ExileCostAnyNumber = true
			views[i].ExileCostManaValueMin = ec.ManaValueAtLeast
			views[i].ExileCostLabel = ec.Label
			views[i].ExileCostZone = string(ec.Zone())
			if g.ExileCostPayableForEffect(controller, card.InstanceID, ec) {
				views[i].ExileCostOptions = cardIDStrings(g.ExileCostOptionsForEffect(controller, card.InstanceID, ec))
			}
		}
		// #6125: X in the cost (Wizard's Rockets, Springjack Pasture).
		views[i].DemandsX = raw[i].DemandsX()
		// #6085: "Reveal any number of …" (Rosheen, Roaring Prophet), off
		// the walk the engine validates against.
		if rc := raw[i].RevealCards; game.RevealCardsAnyNumber(rc) {
			views[i].RevealCostAnyNumber = true
			views[i].RevealCostLabel = rc.Label
			views[i].RevealCostOptions = cardIDStrings(g.RevealCardsOptionsForEffect(controller, card.InstanceID, rc))
		}
		// #5397: an either/or cost (forage, Thornvault Forager), each
		// branch projected through the CR 602 row's projection over the
		// same fold, so the client runs one branch picker for both
		// ability kinds and sends the index as `cost_branch`.
		if raw[i].Branched() {
			views[i].CostBranches = abilityCostBranchViews(g, controller, card.InstanceID,
				game.AbilityCost{Either: raw[i].Either, Forage: raw[i].Forage})
		}
	}
}

// anySubjectView is the view of card id in whatever zone holds it, nil when
// none does. It may be hidden: the caller must not put it on the wire
// unredacted (PendingChoiceView.privateSubject). Caller must hold g's read
// lock.
func anySubjectView(g *game.Game, id uuid.UUID) *CardView {
	if id == uuid.Nil {
		return nil
	}
	z := g.FindCardZoneForEffect(id)
	if z == nil {
		return nil
	}
	for i := range z.Cards {
		if z.Cards[i].InstanceID == id {
			v := viewOfCardPtr(&z.Cards[i])
			return &v
		}
	}
	return nil
}

// publicSubjectView is the view of a prompt's subject card (#4877) when
// every seat may see it: face up in a public zone. A card in a library
// or a hand, a face-down card, or one no zone holds gives nil, and the
// prompt reads as it did before it named a subject. Caller must hold
// g's read lock.
func publicSubjectView(g *game.Game, id uuid.UUID) *CardView {
	if id == uuid.Nil {
		return nil
	}
	z := g.FindCardZoneForEffect(id)
	if z == nil {
		return nil
	}
	switch z.Kind {
	case game.ZoneGraveyard, game.ZoneExile, game.ZoneBattlefield, game.ZoneCommand:
	default:
		return nil
	}
	for i := range z.Cards {
		if z.Cards[i].InstanceID != id {
			continue
		}
		if z.Cards[i].FaceDown {
			return nil
		}
		v := viewOfCardPtr(&z.Cards[i])
		return &v
	}
	return nil
}

// viewOfPendingChoices materialises the PendingChoices queue,
// inlining the candidate cards from the live game state so the
// per-viewer filter can redact them uniformly. Caller must hold
// g's read lock (ReadSnapshot already does).
func viewOfPendingChoices(g *game.Game) []PendingChoiceView {
	if len(g.PendingChoices) == 0 {
		return nil
	}
	out := make([]PendingChoiceView, 0, len(g.PendingChoices))
	for _, c := range g.PendingChoices {
		if c == nil {
			continue
		}
		// #7468: a trigger's announcement is not asked until the players
		// before its controller in turn order have made theirs.
		if g.ChoiceWaitsFor(c) != uuid.Nil {
			continue
		}
		// ADR 0166: the prompt is shown to whoever answers it now.
		answerer := g.ControllerOfPlayerLocked(c.Chooser)
		v := PendingChoiceView{
			ID:            c.ID.String(),
			Kind:          string(c.Kind),
			Chooser:       answerer.String(),
			FromPlayer:    c.FromPlayer.String(),
			Count:         c.Count,
			Source:        uuidStringOrEmpty(c.Source),
			Reason:        c.Reason,
			BlocksTable:   g.ChoicePromptBlocksTable(c),
			NoLegalTarget: c.NoLegalTarget,
			NoGain:        c.NoGain,
			PayCost:       c.PayCost,
			// ADR 0127 §8, filtered to the chooser in FilterViewFor.
			AutoAnswerKey:    c.AutoAnswerKey,
			AutoAnswerCard:   c.AutoAnswerCard,
			AutoAnswerPrompt: c.AutoAnswerPrompt,
			AskedByHand:      string(c.AskedByHand),
			PrivateText:      c.PrivateText(),
			ExchangesText:    c.ExchangesText,
			CopyUse:          c.CopyUse,
		}
		for _, earlier := range c.EarlierPermanentChoicesForEffect() {
			entry := EarlierChoiceView{
				PlayerID: earlier.Seat.String(),
				CardIDs:  make([]string, 0, len(earlier.Cards)),
			}
			for _, cardID := range earlier.Cards {
				entry.CardIDs = append(entry.CardIDs, cardID.String())
			}
			v.EarlierChoices = append(v.EarlierChoices, entry)
		}
		// ADR 0131 §2: the life half of a mana payment.
		if c.Kind == game.PendingChoicePayUnless && c.PayAction() == nil {
			v.PhyrexianSymbols, v.PhyrexianGranted = phyrexianSymbolsIn(g, c.Chooser, c.PayCost)
		}
		// #1311: the waterbend half of a pay-unless, sized against the
		// prompt's own cost — the budget ResolvePayUnlessWithTaps
		// validates against.
		if tc := c.PayTapCost(); !tc.Empty() {
			budget := 0
			if parsed, err := game.ParseCost(c.PayCost); err == nil {
				budget = game.WaterbendBudget(tc, parsed, 0)
			}
			v.TapCost = viewOfWaterbend(g, c.Chooser, uuid.Nil, tc, budget)
		}
		// ADR 0108 §5: the discard or sacrifice half of a pay-unless;
		// ADR 0129 §3: or its energy.
		// ADR 0150 §3: or its life, its damage, or nothing at all.
		if a := c.PayAction(); a != nil && a.Kind == game.PayActionEither {
			// ADR 0187 §5: one entry per branch, in the card's order.
			for i := range a.Either {
				b := a.Either[i]
				opt := PayOptionView{
					Action:  string(b.Kind),
					Count:   b.Count,
					Words:   game.PayActionPhrase(b),
					Payable: g.PayActionCanPayForEffect(c.Chooser, &b),
				}
				if !b.NamesNothing() {
					opt.Options = cardIDStrings(g.PayActionOptionsForEffect(c.Chooser, &b))
				}
				v.PayEither = append(v.PayEither, opt)
			}
		} else if a != nil && a.NamesNothing() {
			n := a.Count
			switch a.Kind {
			case game.PayActionEnergy:
				v.PayEnergy = &n
			case game.PayActionLife:
				v.PayLife = &n
			case game.PayActionDamage:
				v.PayDamage = &n
			case game.PayActionNothing:
				v.PayNothing = true
			case game.PayActionCountersOnSource, game.PayActionDraw, game.PayActionExileLibraryTop, game.PayActionLandDrop:
				// #6189: a payment that names nothing and is not mana.
				v.PayState = &PayStateView{
					Action:  string(a.Kind),
					Count:   a.Count,
					Payable: g.PayActionPayableForEffect(c.Chooser, a),
				}
			case game.PayActionDiscardRandom:
				v.PayRandomDiscard = &n
			}
		} else if a != nil {
			v.PayCards = &PayCardsView{
				Action:  string(a.Kind),
				Count:   a.Count,
				Options: cardIDStrings(g.PayActionOptionsForEffect(c.Chooser, a)),
			}
			if v.PayCards.Options == nil {
				v.PayCards.Options = []string{}
			}
			// #6189: whose ids these are, and whether one may pay twice.
			if a.PicksPlayers {
				v.PayCards.Picks = "players"
			}
			v.PayCards.Repeats = a.Repeats
			if a.Kind == game.PayActionGraveyardToLibraryBottom {
				v.PayCards.GroupSize = a.GroupSize
			}
			if a.Kind == game.PayActionSacrificeTotalPower {
				// #6187: the total and what each option adds to it.
				v.PayCards.TotalPower = a.TotalPower
				v.PayCards.Powers = make(map[string]int, len(v.PayCards.Options))
				for _, id := range g.PayActionOptionsForEffect(c.Chooser, a) {
					v.PayCards.Powers[id.String()] = g.AltTappedPowerForEffect(id)
				}
			}
		}
		if pa := c.PayAmount; pa != nil {
			v.PayAmount = &PayAmountView{
				Min: pa.Min, Max: pa.Max, Goal: pa.Goal, Unit: pa.Unit,
				Resource: pa.ResourceOrEnergy(), NoMax: pa.NoMax,
				Marks: append([]int(nil), pa.Marks...), SelfDamage: pa.SelfDamage,
			}
		}
		if c.Kind == game.PendingChoiceTriggerPrompt || c.Kind == game.PendingChoicePickTarget {
			doubledBy, doubledByName := c.TriggerDoubler()
			if doubledBy != uuid.Nil {
				v.DoubledBy = doubledBy.String()
				v.DoubledByName = doubledByName
			}
			v.AboutPlayer = aboutPlayerView(c.TriggerAboutPlayer())
			if subject := c.TradeSubject(); subject != uuid.Nil {
				v.TradeFor = subject.String()
			}
			v.Subject = publicSubjectView(g, c.Subject())
			// #3817: one target for every copy of the card's trigger.
			v.SharedTargetKey = c.SharedTargetKey()
		}
		if answerer != c.Chooser {
			v.OnBehalfOf = c.Chooser.String()
		}
		// ADR 0166 §4: Word of Command's forced play shows the one card,
		// which its chooser looked at.
		if c.Kind == game.PendingChoiceControlledPlay && len(c.DiscardOptions) == 1 {
			if fromP := g.PlayerByIDForEffect(c.FromPlayer); fromP != nil && fromP.Hand != nil {
				for _, card := range fromP.Hand.Cards {
					if card.InstanceID == c.DiscardOptions[0] {
						v.Options = []CardView{viewOfCard(card)}
					}
				}
			}
			v.Eligible = cardIDStrings(c.DiscardOptions)
		}
		// #2947: a resolution_cast shows the copies still on offer,
		// which sit face up in exile or a graveyard.
		if c.Kind == game.PendingChoiceResolutionCast {
			for _, id := range c.DiscardOptions {
				if card, _, ok := g.ResolutionCastCandidateLocked(c.Chooser, id); ok {
					v.Options = append(v.Options, viewOfCard(card))
					v.Eligible = append(v.Eligible, id.String())
				}
			}
		}
		// For discard_from_hand, inline the source player's hand
		// as Options. Per-viewer redaction in FilterViewFor
		// projects the cards through isKnower — the Thoughtseize
		// caster (chooser) sees face-up because QueueDiscardFromRevealedHand
		// marked them knower; everyone else sees backs.
		if c.Kind == game.PendingChoiceDiscardFromHand {
			fromP := g.PlayerByIDForEffect(c.FromPlayer)
			if fromP != nil && fromP.Hand != nil {
				v.Options = make([]CardView, len(fromP.Hand.Cards))
				for i, card := range fromP.Hand.Cards {
					v.Options[i] = viewOfCard(card)
				}
			}
			// ADR 0116 §7: which of those the card lets you choose.
			if c.DiscardOptions != nil {
				v.Eligible = cardIDStrings(c.DiscardOptions)
				v.EligibleLabel = c.DiscardLabel
			}
		}
		// #2115: the variant pick shows the same revealed hand, then —
		// "or a card from their graveyard" — the graveyard it also
		// offers, which is public. The bounds are public too: the hand
		// was revealed to every seat. choose_min is 0 for "you may
		// choose", and pick_destination says where the card goes.
		if c.Kind == game.PendingChoiceRevealedHandPick {
			if fromP := g.PlayerByIDForEffect(c.FromPlayer); fromP != nil {
				zones := []*game.Zone{fromP.Hand}
				if c.PickFromGraveyard {
					zones = append(zones, fromP.Graveyard)
				}
				for _, z := range zones {
					if z == nil {
						continue
					}
					for _, card := range z.Cards {
						v.Options = append(v.Options, viewOfCard(card))
					}
				}
			}
			v.Eligible = cardIDStrings(c.DiscardOptions)
			v.EligibleLabel = c.DiscardLabel
			v.ChooseMax = c.Count
			v.ChooseMin = c.Count
			if c.PickOptional || c.PickUpTo {
				v.ChooseMin = 0
			}
			v.PickDestination = string(c.PickDestination)
			if v.PickDestination == "" {
				v.PickDestination = string(game.PickDiscard)
			}
			v.PickFromGraveyard = c.PickFromGraveyard
		}
		// PendingChoiceSacrifice — "each player sacrifices a
		// creature". Inline the chooser's own candidate permanents as
		// Options so the picker renders card faces rather than UUIDs.
		// Battlefield cards are public, so no redaction concern.
		if c.Kind == game.PendingChoiceSacrifice && len(c.SacrificeOptions) > 0 {
			v.Options = make([]CardView, 0, len(c.SacrificeOptions))
			for _, id := range c.SacrificeOptions {
				if card, ok := g.LookupCardForEffect(id); ok {
					v.Options = append(v.Options, viewOfCard(card))
				}
			}
		}
		// PendingChoiceCopyTarget — "you may have this enter as a copy
		// of ..." (S16.5; Clone, Sakashima the Impostor, Spark Double).
		// Same shape as the sacrifice picker: the candidate permanents
		// inlined as Options so the picker renders faces and the board
		// can highlight them. Battlefield cards are public, so no
		// redaction concern. #4027: an earlier merge dropped this block,
		// so the picker never received a candidate and the table could
		// not copy anything the client had not already drawn.
		if c.Kind == game.PendingChoiceCopyTarget && len(c.CopyOptions) > 0 {
			v.Options = make([]CardView, 0, len(c.CopyOptions))
			for _, id := range c.CopyOptions {
				if card, ok := g.LookupCardForEffect(id); ok {
					v.Options = append(v.Options, viewOfCard(card))
				}
			}
		}
		// The scry family — scry, surveil, plain "look at the top
		// N, put them back in any order", and ADR 0088's
		// put_in_library — projects the cards, top-first, as Options. All three are "look at", not
		// "reveal": only the chooser was marked a knower, so
		// FilterViewFor redacts these to backs for every other seat
		// and the top of the library stays private. The COUNT is
		// public, which is correct — "scry 2" is a printed number.
		if c.Kind == game.PendingChoicePutInLibrary {
			v.Placement = string(c.LibraryPlacement)
			v.TopCount = c.LibraryTopCount
			if c.LibraryTopDepth > 1 {
				v.TopDepth = c.LibraryTopDepth
			}
		}
		// #5458's graveyard_order ("then reorder your graveyard as you
		// choose", Fossil Find) projects its pile the same way, topmost
		// first. A graveyard is public (CR 404.2), so nothing here is a
		// secret and every seat sees the same cards.
		if c.Kind == game.PendingChoiceGraveyardOrder && len(c.ScryCards) > 0 {
			v.Options = make([]CardView, 0, len(c.ScryCards))
			for _, id := range g.LiveLookedAtCardsLocked(c) {
				if card, ok := g.LookupCardForEffect(id); ok {
					v.Options = append(v.Options, viewOfCard(card))
				}
			}
		}
		// #8910: a card that has left since it was looked at, drawn or
		// moved by hand, is not asked about any more.
		if game.IsLookAtTopKind(c.Kind) && len(c.ScryCards) > 0 {
			live := g.LiveLookedAtCardsLocked(c)
			if v.TopCount > len(live) {
				v.TopCount = len(live)
			}
			v.Options = make([]CardView, 0, len(live))
			for _, id := range live {
				if card, ok := g.LookupCardForEffect(id); ok {
					cv := viewOfCard(card)
					if c.Kind == game.PendingChoiceSurveil {
						// #7331: a surveil also chooses what goes to the
						// graveyard, so each option says what its rows do,
						// as a look's options do (#7411): Reassembling
						// Skeleton returns itself from there.
						cv.AbilityRows = viewOfAbilityRowsPtr(&card)
					}
					v.Options = append(v.Options, cv)
				}
			}
		}
		// S9-13: the cards the scrying player may cast for their
		// scrycast cost (game/scry_cast.go).
		if c.Kind == game.PendingChoiceScry {
			for _, id := range g.ScryCastableLocked(c.Chooser) {
				if card, ok := g.LookupCardForEffect(id); ok {
					v.ScryCastable = append(v.ScryCastable, viewOfCard(card))
				}
			}
		}
		// PendingChoiceSearchLibrary — the matching library cards the
		// searcher may take. Only the chooser was marked a knower, so
		// FilterViewFor redacts these for every other seat — and then
		// drops the list outright for non-choosers, because the
		// COUNT of matches is itself information about a hidden zone
		// that nobody else is entitled to.
		if c.Kind == game.PendingChoiceSearchLibrary {
			v.SearchMax = c.SearchMax
			// #4519: an and/or search that has not said which zones it
			// searches has looked at nothing yet. The floor would count the
			// library's matches (an unconditional search), and the lists
			// name no secret but are the answer's to come.
			zonesPending := c.SearchZonesPending()
			v.SearchOtherZone = c.SearchOtherZone()
			v.SearchLibrarySkipped = c.SearchLibrarySkipped()
			v.SearchDest = c.SearchDest()
			v.SearchEntersTapped = c.SearchEntersTapped()
			if zonesPending {
				v.SearchZonesPending = true
			} else {
				v.SearchMin = c.SearchMin
				for _, id := range c.SearchGraveyardCards {
					v.SearchGraveyard = append(v.SearchGraveyard, id.String())
				}
				for _, id := range c.SearchHandCards {
					v.SearchHand = append(v.SearchHand, id.String())
				}
			}
			v.SearchAllZones = c.SearchesGraveyardHandAndLibrary()
			v.SearchOptional = g.SearchDeclineLegalLocked(c)
			v.SearchUndecided = c.SearchIsUndecided()
			v.Options = make([]CardView, 0, len(c.SearchCards))
			for _, id := range c.SearchCards {
				if v.SearchUndecided || zonesPending {
					// Not searching yet: nothing has been looked at.
					break
				}
				if card, ok := g.LookupCardForEffect(id); ok {
					cv := viewOfCard(card)
					// #6634: what the card does, as a hand card
					// shows it, so a searcher can weigh a land that
					// enters tapped (land_entry) against one that does
					// not. Only the chooser is sent the list.
					cv.Purpose = viewOfPurpose(game.CardPurposeOfPtr(&card))
					cv.CastsFromGraveyard = game.CardCastsFromGraveyard(card)
					// #7566: and what it does there besides.
					cv.GraveyardUses = game.CardGraveyardUses(card)
					cv.LeavesGraveyard = game.CardLeavesGraveyard(card)
					// #7249: what a board-read mana row would add
					// once the card entered (a Tron piece).
					stampManaIfEntered(g, &card, c.Chooser, cv.ManaAbilities)
					v.Options = append(v.Options, cv)
				}
			}
			// #6216: the cards the searcher may cast while searching.
			for _, id := range g.SearchCastableLocked(c.Chooser) {
				if card, ok := g.LookupCardForEffect(id); ok {
					v.SearchCastable = append(v.SearchCastable, viewOfCard(card))
				}
			}
			// S10-17: and the abilities they may activate.
			for _, a := range g.SearchActivatableLocked(c.Chooser) {
				if card, ok := g.LookupCardForEffect(a.CardID); ok {
					v.SearchActivatable = append(v.SearchActivatable, SearchActivationView{
						Card: viewOfCard(card), AbilityIndex: a.Index, Label: a.Label,
						ReturnOptions: cardIDStrings(a.ReturnOptions),
					})
				}
			}
		}
		// PendingChoiceConfirm — the chained-choice two-way prompt.
		// Only the branch labels travel; everything else about the
		// question is already in Reason.
		if c.Kind == game.PendingChoiceCoinCall {
			v.AllowStop = c.CoinAllowStop
			v.Coins = c.CoinCount
			v.MaxUsefulWins = c.CoinMaxUsefulWins
			v.Wins = c.CoinWins
		}
		if c.Kind == game.PendingChoicePayUnless {
			v.LifeCostUnpayable = !g.CanPayLifeLocked(g.PlayerByIDForEffect(c.Chooser), c.LifeCost)
		}
		// ADR 0150 §5: an any-player link may name its answers.
		if c.Kind == game.PendingChoiceConfirm || c.Kind == game.PendingChoicePayUnless {
			v.AcceptLabel = c.AcceptLabel
			v.DeclineLabel = c.DeclineLabel
			v.LifeCost = c.LifeCost
			v.PoisonCost = c.PoisonCost
			v.DeclineEndsLoop = c.DeclineEndsLoop
			v.AcceptKeepsCard = c.AcceptKeepsCard
		}
		// #6920: a "you may draw" says how many it draws.
		if c.Kind == game.PendingChoiceConfirm || c.Kind == game.PendingChoiceTriggerPrompt || c.Kind == game.PendingChoicePayUnless {
			v.AcceptDraws = c.AcceptDraws
		}
		// #7175: a "you may mill" says how many it mills, a confirm's or
		// an optional trigger's (Titania, Nature's Force).
		if c.Kind == game.PendingChoiceConfirm || c.Kind == game.PendingChoiceTriggerPrompt {
			v.AcceptMills = c.AcceptMills
		}
		if c.Kind == game.PendingChoiceConfirm {
			// #7530: a "you may exile your hand and draw" says so.
			v.AcceptExilesHand = c.AcceptExilesHand
			// #7410: a "may shuffle" says it undoes the order just set.
			v.AcceptShufflesOrderedTop = c.AcceptShufflesOrderedTop
			// #7617: and a "they may tap it" what each answer does.
			if c.AcceptTaps != uuid.Nil {
				v.AcceptTaps = c.AcceptTaps.String()
			}
			v.DeclineTokens = c.DeclineTokens
			// #10185: and a fabricate the counters its "yes" puts.
			v.AcceptCounters = c.AcceptCounters
			// #9827: and a sacrifice ward what could pay it.
			for _, id := range c.AcceptSacrifices {
				v.AcceptSacrifices = append(v.AcceptSacrifices, id.String())
			}
			v.AcceptSacrificeCount = c.AcceptSacrificeCount
		}
		// ADR 0115 decision 2: the one computed fact a CR 903.9a
		// question carries. We are inside ViewOfGame's ReadSnapshot,
		// which is what the Locked suffix means.
		if c.Kind == game.PendingChoiceCommanderReturn {
			v.PlayableFromZone = g.PlayableFromZoneLocked(c.Chooser, c.Source)
		}
		// #2390: the facts an optional_replacement's yes turns on, read
		// off its paused event — a dredge's N, and CR 903.9b's commander
		// headed for a hand.
		if c.Kind == game.PendingChoiceOptionalReplacement {
			v.Dredge = c.DredgeOffer()
			v.PlayableFromZone = c.CommanderHeadedFor() == game.ZoneHand
			// #2056: a "may" redirection's damage, recipient and
			// destination.
			if n, from, to := g.DamageRedirectOfferLocked(c); n > 0 {
				v.RedirectAmount, v.RedirectFrom, v.RedirectTo = n, from.String(), to.String()
			}
		}
		if c.Kind == game.PendingChoiceEntrySacrifice {
			v.Devour, v.DevourDraw, v.DevourLife = c.DevourOffer()
			v.DevourX = c.DevourIsX()
		}
		if c.Kind == game.PendingChoiceMayCast {
			v.AcceptLabel = c.AcceptLabel
			v.DeclineLabel = c.DeclineLabel
			v.MayCastKeyword = c.MayCastKeyword
			if c.MayCastCard != uuid.Nil {
				v.MayCastCard = c.MayCastCard.String()
			}
		}
		// #4243: cascade's and discover's cast is a resolution_cast, worded
		// the way their may_cast was: the keyword and the two branches.
		if c.Kind == game.PendingChoiceResolutionCast {
			v.AcceptLabel = c.AcceptLabel
			v.DeclineLabel = c.DeclineLabel
			v.MayCastKeyword = c.MayCastKeyword
			// S82 #5458: "casts it … if able" — no decline while a cast
			// exists.
			v.MustCast = c.MustCast
		}
		// PendingChoiceLoopShortcut — the CR 732 proposal (#804). The
		// count is the N in "has resolved N times this turn" and the
		// max is the ceiling on the client's number field; Reason
		// already carries "<card> — <ability>". Public, like the
		// loop_notice beside it: a loop is something the whole table
		// can see running, and everyone can see whose question it is.
		if c.Kind == game.PendingChoiceLoopShortcut {
			v.LoopCount = c.LoopShortcutCount
			v.LoopMaxIterations = game.MaxLoopShortcutIterations
		}
		// ADR 0193: CR 732.2b's accept-or-shorten question.
		if c.Kind == game.PendingChoiceLoopProposal {
			v.LoopProposal = viewOfLoopProposal(g, c.Chooser)
		}
		// PendingChoiceChooseCards — the chained-choice card-set pick.
		// The candidates are frequently cards in a hand, so they go
		// through the ordinary per-viewer knower redaction in
		// FilterViewFor like every other Options list: the chooser was
		// made a knower by whatever effect queued the prompt, and a
		// seat that is not a knower sees nothing at all rather than a
		// count.
		//
		// #826's untap_choice (CR 502.3, "choose which of these
		// untap") carries the same payload and projects the same way.
		// What it does NOT share is the redaction below: its
		// candidates are tapped permanents on the battlefield, which
		// every seat can already see.
		//
		// #1198's entry_reveal_from_hand (CR 614.1c) carries it too,
		// and IS redacted below with choose_cards: its candidates are
		// cards in the revealer's own hand, and which of them match
		// "an Island or Swamp card" is the hidden information the
		// prompt is about. The other seats learn what was shown after
		// the answer, through the reveal's own log line, which is the
		// order CR 701.20 puts them in.
		//
		// #1214's three resolution-time picks (reveal_pick,
		// their_permanents, own_permanents) carry the same payload and
		// project the same way. What they do NOT share is
		// filterPendingChoices' bound-stripping: a reveal_pick's
		// candidates were REVEALED, and the two permanent picks are
		// battlefield cards, so "choose 2 of these 5" is public for all
		// three and hiding it would be hiding a fact the table watched
		// happen.
		if game.IsCardSetPickKind(c.Kind) {
			v.ChooseMin = c.ChooseMin
			v.ChooseMax = c.ChooseMax
			v.ChooseDestination = string(c.ChooseDestination)
			v.DeclineDraws = c.DeclineDraws
			// #4962: with a sideboard seated, an outside pick "with
			// different names" (Turtles Forever's outside half) is a
			// choose_cards over the sideboard keyed by the same
			// registered pick as the database prompt below, so it says
			// so the same way. False for every other key.
			if c.Kind == game.PendingChoiceChooseCards {
				v.DistinctNames = game.OutsidePickNamesDiffer(c.PickThen)
			}
			v.Options = make([]CardView, 0, len(c.ChooseCards))
			for _, id := range c.ChooseCards {
				card, ok := g.LookupCardForEffect(id)
				if !ok {
					// ADR 0191: a pick over cards outside the game. They
					// are in no zone, and are shown only through the
					// same knower filter every Options list passes.
					card, ok = g.LookupOutsideCardForEffect(id)
				}
				if !ok && c.Kind == game.PendingChoiceChooseSource {
					// #9707: an emblem, or a token that has ceased to exist.
					card, ok = g.DamageSourceObjectLocked(id)
				}
				if ok {
					cv := viewOfCard(card)
					// #7411: a card looked at in a library says what it
					// does, as a hand card does, so the chooser can tell a
					// clean answer from one that gives back a 3/3, or a
					// wipe of its own board. The library zone itself
					// carries neither field. A viewer who does not know the
					// card is not sent them (redactChoiceCards).
					if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneLibrary {
						cv.Purpose = viewOfPurpose(game.CardPurposeOfPtr(&card))
						cv.AbilityRows = viewOfAbilityRowsPtr(&card)
						// #7643's audit: and what it does if the look
						// puts it into the graveyard, as a search's
						// option says (#7566).
						cv.CastsFromGraveyard = game.CardCastsFromGraveyard(card)
						cv.GraveyardUses = game.CardGraveyardUses(card)
						cv.LeavesGraveyard = game.CardLeavesGraveyard(card)
						// #7147: and what it could target now, so a
						// removal can be weighed by what it answers.
						if spec := game.TargetSpecFor(game.CatalogKeyOf(&card)); spec != nil {
							src := castSourceOf(g, c.Chooser, cv.InstanceID)
							cv.LegalTargets = viewOfTargetClause(g, src, "", g.LegalTargetsForEffect(src, spec), spec)
						}
					}
					v.Options = append(v.Options, cv)
				}
			}
		}
		// PendingChoiceProliferate — #2525. The permanents ride Options
		// above (battlefield cards, public); the seats on offer and the
		// engine's suggested answer ride beside them. All of it is
		// public information: counters are on the table. ADR 0170's
		// entry_choose_permanents carries a suggestion the same way
		// (public permanents, no seats).
		// ADR 0187 §2: a per-object any-player offer's choose_cards leg
		// carries the chooser's suggested set the same way (public
		// permanents, no seats).
		// #5537's redistribute_life carries the players in seat order and
		// the engine's suggested life_from the same way; life totals are
		// public (the seats' own views carry them).
		if c.Kind == game.PendingChoiceProliferate || c.Kind == game.PendingChoiceEntryChoosePermanents ||
			c.Kind == game.PendingChoiceRedistributeLife ||
			(c.Kind == game.PendingChoiceChooseCards && c.AnyPlayerOffer != nil) {
			for _, id := range c.ChoosePlayers {
				v.ChoosePlayers = append(v.ChoosePlayers, id.String())
			}
			for _, id := range c.ChooseSuggested {
				v.ChooseSuggested = append(v.ChooseSuggested, id.String())
			}
		}
		// PendingChoiceOptionPick — #568's "choose one of the
		// following", addressed to any seat. The labels are the
		// card's own words; an option's cards (a pile) are inlined so
		// the client renders faces rather than quoting names into a
		// sentence, and they go through the same per-viewer redaction
		// as every other Options list in filterPendingChoices.
		//
		// ADR 0102's entry_controller rides the same projection: its
		// options are seats (Player set), and its purpose goes beside
		// them.
		//
		// So does read ahead's entry_read_ahead (#2123): one option per
		// chapter, option N being chapter N+1. And entry_attack_target
		// (CR 508.4): one option per defender, a player's with Player
		// set and a planeswalker's or battle's with its card inlined.
		// entry_counter_kind (ADR 0170 amendment 2026-12-01) too: one
		// option per counter kind, labelled with the counter's name.
		if (c.Kind == game.PendingChoiceOptionPick || c.Kind == game.PendingChoiceEntryController ||
			c.Kind == game.PendingChoiceEntryReadAhead || c.Kind == game.PendingChoiceEntryAttackTarget ||
			c.Kind == game.PendingChoiceEntryCounterKind) && len(c.PickOptions) > 0 {
			v.PickOptions = make([]PickOptionView, 0, len(c.PickOptions))
			gated := g.AsEntersOptionRows(c)
			for i, opt := range c.PickOptions {
				out := PickOptionView{Label: opt.Label, LifeCost: opt.LifeCost, ManaCost: opt.ManaCost, Harm: opt.Harm, Sacrifices: opt.Sacrifices, Dungeon: opt.Dungeon, Room: opt.Room, Grants: opt.Grants, GrantsStays: opt.GrantsStays}
				if i < len(gated) {
					out.AbilityRows = viewOfAbilityRowList(gated[i])
				}
				if opt.GivesSourceTo != uuid.Nil {
					out.GivesSourceTo = opt.GivesSourceTo.String()
				}
				for _, id := range opt.GrantsTo {
					out.GrantsTo = append(out.GrantsTo, id.String())
				}
				if opt.Player != uuid.Nil {
					out.Player = opt.Player.String()
				}
				for _, id := range opt.Cards {
					if card, ok := g.LookupCardForEffect(id); ok {
						out.Cards = append(out.Cards, viewOfCard(card))
					}
				}
				v.PickOptions = append(v.PickOptions, out)
			}
		}
		if c.CouncilVote != nil {
			v.CouncilVote = viewOfCouncilVote(c.CouncilVote, c.PickOptions)
		}
		if o := c.AnyPlayerOffer; o != nil {
			v.AnyPlayerOffer = &AnyPlayerOfferView{
				Controller: o.Controller.String(),
				Order:      cardIDStrings(o.Order),
				Declined:   cardIDStrings(o.Declined),
				Opponents:  o.Opponents,

				HelpsController: o.HelpsController,
				EachLife:        o.EachLife,
			}
		}
		if a := c.Assist; a != nil {
			v.Assist = &AssistPromptView{
				Caster:    a.Caster.String(),
				Spell:     a.Spell.String(),
				SpellName: a.SpellName,
				ManaCost:  a.ManaCost,
				Generic:   a.Generic,
			}
		}
		if c.Kind == game.PendingChoiceEntryController || c.Kind == game.PendingChoiceOptionPick {
			v.ControlPurpose = string(c.ControlPurpose)
		}
		// #6715: the permanent an option pick asks about (Liliana of the
		// Dark Realms' "+X/+X or -X/-X"), while it is public.
		if c.Kind == game.PendingChoiceOptionPick && c.OptionSubject != uuid.Nil {
			v.Subject = publicSubjectView(g, c.OptionSubject)
		}
		// #7552: what a creature put in attacking attacks is asked
		// about that creature, public or not.
		if c.Kind == game.PendingChoiceEntryAttackTarget ||
			(c.Kind == game.PendingChoiceOptionPick && c.ControlPurpose == game.ControlForAttack) {
			v.Subject = publicSubjectView(g, c.OptionSubject)
			if v.Subject == nil {
				v.privateSubject = anySubjectView(g, c.OptionSubject)
			}
		}
		if c.Kind == game.PendingChoiceAuraHost {
			v.AuraPurpose = string(g.AuraHostPurpose(c))
		}
		// ADR 0109 §10: riot's two answers, and which keyword a riot or
		// unleash question is about.
		if c.Kind == game.PendingChoiceEntryRiot {
			v.AcceptLabel = c.AcceptLabel
			v.DeclineLabel = c.DeclineLabel
		}
		// ADR 0188 Decision 12: the which-skip question's two answers.
		if o := c.TurnSkipOrder; c.Kind == game.PendingChoiceTurnSkipOrder && o != nil {
			v.AcceptLabel = c.AcceptLabel
			v.DeclineLabel = c.DeclineLabel
			v.TurnSkipOrder = &TurnSkipOrderView{
				ExtraTurnRef:   o.ExtraTurnRef,
				SkipSource:     uuidStringOrEmpty(o.SkipSource),
				SkipSourceName: o.SkipName,
				Others:         append([]string(nil), o.Others...),
				Recommended:    0,
			}
		}
		if (c.Kind == game.PendingChoiceEntryRiot || c.Kind == game.PendingChoiceOptionalReplacement ||
			c.Kind == game.PendingChoiceEntryReadAhead) && len(c.ReplacementEffectIDs) == 1 {
			v.EntryKeyword = game.EntryKeywordOfReplacement(c.ReplacementEffectIDs[0])
		}
		// PendingChoiceModePick — #764, CR 603.3c: a modal trigger's
		// bullets, chosen as the ability is put on the stack. Public
		// information the moment it is asked (the card's text is
		// public), so nothing here is redacted; the labels are oracle
		// text and the indexes are what the answer names.
		if c.Kind == game.PendingChoiceModePick {
			v.ModeOptions = append([]string(nil), c.ModeOptionLabel...)
			v.ModeIndexes = append([]int(nil), c.ModeOptionIndex...)
			v.ModeMin = c.ModeMin
			v.ModeMax = c.ModeMax
			v.ModeRepeatable = c.ModeRepeatable
			v.ModeUsedOptions = append([]string(nil), c.ModeUsedLabel...)
			v.ModeUsedIndexes = append([]int(nil), c.ModeUsedIndex...)
			v.ModeNotChosen = modeMemoryWire(c.ModeNotChosen)
			if src, ms, ok := g.ModePickSpecLocked(c); ok {
				v.ModeBullets = viewOfModePickBullets(g, src, ms, c.ModeOptionIndex)
			}
			if c.ModePickFor != uuid.Nil {
				v.ModeChosenFor = c.ModePickFor.String()
				v.ModeSpellName = c.OpponentModeSpellName()
			}
		}
		// PendingChoiceMana carries a color-option list server-
		// filtered against the chooser's commander identity (see
		// ActivateManaAbility). Clone the slice so post-wire
		// mutations on the engine's copy don't leak onto the view.
		// #6101: a mana_pick_for_player carries the same list, asked of
		// the chosen player; from_player is the activator.
		if (c.Kind == game.PendingChoiceMana || c.Kind == game.PendingChoiceManaForPlayer) && len(c.ColorOptions) > 0 {
			v.ColorOptions = append([]string(nil), c.ColorOptions...)
			if len(c.ManaAmounts) > 0 {
				v.ColorAmounts = make(map[string]int, len(c.ManaAmounts))
				for k, n := range c.ManaAmounts {
					v.ColorAmounts[k] = n
				}
			}
		}
		// PendingChoiceColor — #742 "choose a color" (CR 105.4). The
		// legal colours ride in the same field a mana pick uses, so
		// the client's colour buttons render both.
		//
		// #986: ordered by the prompt's own purpose, by the SAME
		// function that orders a bot seat's answers
		// (legal.OrderColorOptionsLocked) — so the button under the
		// cursor and the first move in the bot's list are the same
		// colour, and neither client nor policy needs a ranking rule
		// of its own. The ordering is battlefield counts, which is
		// public, so it is the chooser's order for every viewer. We
		// are already inside ViewOfGame's ReadSnapshot, which is what
		// the Locked suffix means.
		if c.Kind == game.PendingChoiceColor && len(c.ColorOptions) > 0 {
			v.ColorOptions = legal.OrderColorOptionsLocked(g, c.Chooser, c.ColorOptions, c.ColorPurpose)
			v.ColorPurpose = string(c.ColorPurpose)
			v.ColorMulti = c.ColorMulti
		}
		// PendingChoiceCreatureType — S26. The option set is the
		// whole CR 205.3m vocabulary; the clone keeps the engine's
		// package-level slice off the wire path, where a marshaller
		// has no business holding a reference to it.
		if c.Kind == game.PendingChoiceCreatureType {
			v.TypeOptions = make([]string, 0, len(game.AllCreatureTypes))
			// ADR 0160's 2026-10-15 amendment: a type the prompt refuses
			// is not offered ("can't be Wall").
			for _, t := range game.AllCreatureTypes {
				if !slices.Contains(c.ExcludedTypes, t) {
					v.TypeOptions = append(v.TypeOptions, t)
				}
			}
		}
		// PendingChoiceCardName — #1210. There is no vocabulary to
		// send (CR 201.2 admits any card name), so what goes on the
		// wire is a SUGGESTION list rebuilt from the public zones.
		// We are already inside ViewOfGame's ReadSnapshot, which is
		// what the Locked suffix means.
		if c.Kind == game.PendingChoiceCardName {
			v.NameOptions = g.PublicCardNamesLocked()
			// #1997: a prompt that refuses a basic land card's name
			// (Null Chamber) does not suggest one. #6097: one that asks
			// for a creature card name (Psychic Paper) suggests only
			// those, and says so, so the picker can search the card
			// database for the rest (GET /games/{id}/creature-names).
			v.CreatureCardName = c.CreatureCardName
			if c.NotBasicLandName || c.CreatureCardName || c.NonlandCardName || c.OracleCardName {
				kept := v.NameOptions[:0]
				for _, n := range v.NameOptions {
					if game.CardNameChoiceAccepts(c, n) {
						kept = append(kept, n)
					}
				}
				v.NameOptions = kept
			}
			// S82 GAP8 seam S8-03: a closed vocabulary (catalog card
			// names, Killer Cosplay). Its names are the whole legal set,
			// and none is hidden information.
			if len(c.NameVocabulary) > 0 {
				v.NameOptions = append([]string(nil), c.NameVocabulary...)
			}
		}
		// S8-35: "choose an artist" / "choose a word". An artist prompt
		// suggests the artists of the cards in public zones (rebuilt here,
		// as name_options is) that the prompt would take.
		v.GuessShown = c.GuessShown
		if c.Kind == game.PendingChoiceWord {
			v.WordVocabulary = c.WordVocabulary
			v.WordMin, v.WordMax = c.WordMin, c.WordMax
			v.WordExclude = append([]string(nil), c.WordExclude...)
			if c.WordVocabulary == game.WordVocabularyArtist {
				for _, a := range g.PublicArtistsLocked() {
					if _, ok := game.WordChoiceAccepts(c, a); ok {
						v.WordOptions = append(v.WordOptions, a)
					}
				}
			}
			// S82 gap11 k015: the revealed card whose credit is covered,
			// as text only.
			if cc, ok := g.CoveredCardLocked(c); ok {
				v.CoveredCard = &CoveredCardView{
					Name: cc.Name, ManaCost: cc.ManaCost, TypeLine: cc.TypeLine,
					OracleText: cc.OracleText, PT: cc.PT,
				}
			}
			// S11-04: a set prompt suggests the expansion symbols public
			// cards show, as set labels.
			if c.WordVocabulary == game.WordVocabularySet {
				for _, s := range g.PublicSetsLocked() {
					if a, ok := game.WordChoiceAccepts(c, s); ok {
						v.WordOptions = append(v.WordOptions, a)
					}
				}
			}
		}
		// ADR 0198: a pick from the card database as the chooser's
		// collection. The suggestions are plain names on the choice; the
		// cards are rebuilt from the database for the picker.
		if c.Kind == game.PendingChoiceOutsideCollection {
			v.ChooseMin = c.ChooseMin
			v.ChooseMax = c.ChooseMax
			v.ChooseDestination = string(c.ChooseDestination)
			v.DistinctNames = game.OutsidePickNamesDiffer(c.PickThen)
			for _, card := range game.CollectionCardsLocked(c.CollectionSuggestions) {
				cv := viewOfCard(card)
				cv.InstanceID = ""
				v.CollectionOptions = append(v.CollectionOptions, cv)
			}
		}
		// PendingChoiceReplacementOrder — S17 sub-PR 2. Emit the
		// ordered list of replacement-effect IDs with a human-
		// readable label + source-card ID (empty for engine
		// built-ins). The client renders a drag-reorder list and
		// returns the IDs in the chosen order.
		if c.Kind == game.PendingChoiceReplacementOrder && len(c.ReplacementEffectIDs) > 0 {
			v.ReplacementOptions = make([]ReplacementOptionView, 0, len(c.ReplacementEffectIDs))
			for _, id := range c.ReplacementEffectIDs {
				row := g.ReplacementOptionForEffect(c, id)
				opt := ReplacementOptionView{
					ID:     game.ReplacementEffectIDToString(id),
					Label:  row.Label,
					hidden: row.Hidden,
				}
				if row.Card != (uuid.UUID{}) {
					opt.SourceCardID = row.Card.String()
				}
				v.ReplacementOptions = append(v.ReplacementOptions, opt)
			}
			suggested, why := c.ReplacementOrderSuggestion()
			for _, id := range suggested {
				v.ReplacementOrderSuggested = append(v.ReplacementOrderSuggested, game.ReplacementEffectIDToString(id))
			}
			v.ReplacementOrderSuggestedWhy = why
		}
		// PendingChoicePickTarget — S20 sub-PR 2: the frozen legal set.
		// S27: the legend rule asks the same question shape — pick one
		// from a server-computed set — and rides the same projection
		// so the client's existing highlight flow answers it. It is
		// NOT targeting (a state-based action chooses nothing on the
		// stack); the kind is what keeps the two distinguishable on
		// the way back.
		// #1196: the CR 115.7 retarget prompt is a fourth. Same
		// question shape again — pick one from a server-computed set
		// — so it rides the same projection and the client's existing
		// highlight flow answers it; the KIND is what routes the
		// answer to ResolveRetarget rather than to ResolvePickTarget.
		// #3158: CR 303.4f's aura_host is a fifth — what an Aura put
		// onto the battlefield enchants, picked from a server-computed
		// set of cards (a graveyard card included) and players, and
		// routed on the kind to ResolveAuraHost.
		if c.Kind == game.PendingChoicePickTarget || c.Kind == game.PendingChoiceLegendRule ||
			c.Kind == game.PendingChoiceChooseProtector || c.Kind == game.PendingChoiceRetarget ||
			c.Kind == game.PendingChoiceAuraHost {
			pt := &LegalTargetsView{Min: c.PickTargetMin, Max: c.PickTargetMax}
			for _, id := range c.PickTargetPlayers {
				pt.Players = append(pt.Players, id.String())
			}
			for _, id := range c.PickTargetCards {
				pt.Cards = append(pt.Cards, id.String())
			}
			// #1559: a trigger clause's set rule rides its prompt, so
			// the picker greys a colliding candidate here too.
			if d, keys := g.PickTargetSetRuleForEffect(c); d != nil {
				pt.Different = setRuleView(d.Label, keys)
			}
			if s, keys := g.PickTargetSameRuleForEffect(c); s != nil {
				pt.Same = setRuleView(s.Label, keys)
			}
			// #4616: and its total rule, with each candidate's value.
			pt.Total = totalRuleView(g.PickTargetTotalRuleForEffect(c))
			// #1563: a divided trigger clause asks for the shares
			// with the picks.
			pt.Divide = divideView(game.PickTargetDivideForEffect(c))
			// #2055: an opponent picking for someone else's spell or
			// ability.
			if c.PickTargetFor != uuid.Nil {
				pt.ChosenFor = c.PickTargetFor.String()
			}
			pt.Harmful = c.PickTargetHarmful
			pt.Beneficial = c.PickTargetBeneficial
			v.PickTarget = pt
			v.TriggerDamage = game.PickTargetDamageForEffect(c)
			v.TargetModeLabel = game.PickTargetModeLabelForEffect(c)
			if mp, slot := game.PickTargetModePurposeForEffect(c); mp != nil {
				v.TargetModePurpose, v.TargetModeSlot = viewOfPurpose(*mp), slot
			}
		}
		if c.Kind == game.PendingChoiceRetarget && c.RetargetItem != uuid.Nil {
			v.RetargetItem = c.RetargetItem.String()
			v.RetargetSlot = c.RetargetSlot
		}
		// PendingChoiceTriggerOrder — S19 sub-PR 8. Resolve each
		// pending-trigger ID to its label + source so the reorder
		// list reads as card names, not UUIDs.
		if c.Kind == game.PendingChoiceTriggerOrder {
			v.TriggerOrderWhy = c.TriggerOrderWhy
			v.TriggerOrderRemembered = g.TriggerOrderRememberedLocked(c)
		}
		if c.Kind == game.PendingChoiceTriggerOrder && len(c.TriggerOrderIDs) > 0 {
			v.TriggerOptions = make([]ReplacementOptionView, 0, len(c.TriggerOrderIDs))
			rows := g.TriggerOrderRowsLocked(c)
			takesOut := g.TriggerOrderTakesOutLocked(c)
			for i, id := range c.TriggerOrderIDs {
				opt := ReplacementOptionView{ID: id.String()}
				if i < len(rows) {
					opt.Row = rows[i]
				}
				if i < len(takesOut) {
					for _, p := range takesOut[i] {
						opt.TakesOut = append(opt.TakesOut, p.String())
					}
				}
				for _, t := range g.PendingTriggers {
					if t != nil && t.ID == id {
						opt.Label = t.Label
						opt.SourceCardID = t.SourceCardID.String()
						if t.DoubledBy != uuid.Nil {
							opt.DoubledBy = t.DoubledBy.String()
							opt.DoubledByName = t.DoubledByName
						}
						opt.AboutPlayer = aboutPlayerView(t.AboutPlayer())
						break
					}
				}
				v.TriggerOptions = append(v.TriggerOptions, opt)
			}
		}
		// PendingChoiceDamageAssignment — S18 sub-PR 3. Emit the
		// attacker + blocker IDs + attacker power + trample flag so
		// the client can render the per-blocker damage picker.
		if c.Kind == game.PendingChoiceDamageAssignment && c.DamageAssignment != nil {
			frame := c.DamageAssignment
			blockers := make([]string, len(frame.BlockerIDs))
			for i, id := range frame.BlockerIDs {
				blockers[i] = id.String()
			}
			v.DamageAssignment = &DamageAssignmentView{
				AttackerCardID:    frame.AttackerID.String(),
				BlockerCardIDs:    blockers,
				AttackerPower:     frame.AttackerPower,
				AllowTrample:      frame.AllowTrample,
				AsThoughUnblocked: frame.AsThoughUnblocked,
				HasDeathtouch:     frame.HasDeathtouch,
				BlockerDivides:    frame.BlockerDivides,
				Banding:           frame.Banding,
				DefenderAssignsBy: frame.DefenderAssignsBy,
				OneCreature:       frame.OneCreature,
				AmongDefender:     frame.AmongDefender,
			}
			if frame.UsualTarget != uuid.Nil {
				v.DamageAssignment.UsualTargetCardID = frame.UsualTarget.String()
			}
			if split, ok := legal.CanonicalDamageSplit(g, c); ok {
				shares := make([]DamageShareView, len(split.Assignments))
				for i, a := range split.Assignments {
					shares[i] = DamageShareView{BlockerID: a.BlockerID.String(), Amount: a.Amount}
				}
				v.DamageAssignment.Suggested = &DamageSplitView{Assignments: shares, TrampleToPlayer: split.TrampleTo}
				v.DamageAssignment.Lethal = split.Lethal
				v.DamageAssignment.CoversLethal = split.CoversLethal
			}
		}
		// ADR 0108 §7: divide_shield — the shield's charge and the
		// damage events it meets, answered with a distribution.
		if c.Kind == game.PendingChoiceDivideShield && c.DivideShield != nil {
			v.DivideShield = divideShieldView(c.DivideShield)
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// viewOfDiscardPending mirrors Game.DiscardPending to the wire
// shape (string-keyed UUIDs). Returns nil for an empty map so
// json.Marshal's omitempty drops the field.
func viewOfDiscardPending(in map[uuid.UUID]int) map[string]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k.String()] = v
	}
	return out
}

// viewOfStackItemsInStackOrder projects every stack item bottom..top
// in resolution order — the inverse of the LIFO the engine uses
// (CR 608.1): items are sorted by insertion Seq, so an ability
// triggered in response to a spell sits above it. Spell items are
// matched to cards via InstanceID and, for equal Seq (legacy
// zero-Seq snapshots), keep Game.Stack zone order ahead of ability
// items — the pre-Seq behaviour. Returns nil for an empty stack so
// json omitempty drops the field.
func viewOfStackItemsInStackOrder(g *game.Game) []StackItemView {
	// #3613: an item whose resolution is waiting on one of its own
	// prompts has left StackMeta but has not finished resolving, so the
	// table still sees it on the stack, in its place.
	held := g.HeldResolutionItemForView()
	if len(g.StackMeta) == 0 && held == nil {
		return nil
	}
	type entry struct {
		seq  uint64
		view StackItemView
	}
	entries := make([]entry, 0, len(g.StackMeta))
	seen := make(map[uuid.UUID]bool, len(g.StackMeta))
	if g.Stack != nil {
		for _, c := range g.Stack.Cards {
			if item, ok := g.StackMeta[c.InstanceID]; ok && item != nil {
				v := viewOfStackItem(item)
				v.CantBeCountered = g.SpellCantBeCounteredForEffect(item.ID)
				v.SplitSecond = g.SpellHasSplitSecondForEffect(item.ID)
				v.DamageCantBePrevented = g.SpellDamageCantBePreventedForEffect(item.ID)
				entries = append(entries, entry{item.Seq, v})
				seen[item.ID] = true
			}
		}
	}
	// Ability items have no card on Game.Stack; collect them by Seq
	// so the projection is deterministic regardless of map order.
	abilities := make([]*game.StackItem, 0, len(g.StackMeta))
	for id, item := range g.StackMeta {
		if seen[id] || item == nil {
			continue
		}
		abilities = append(abilities, item)
	}
	sort.SliceStable(abilities, func(i, j int) bool { return abilities[i].Seq < abilities[j].Seq })
	cantBeCountered := g.AbilityCantBeCounteredReaderForEffect() // one battlefield read for the stack (trig119)
	for _, item := range abilities {
		v := viewOfStackItem(item)
		v.AbilityText = abilityTextOf(g, item)
		v.CantBeCountered = cantBeCountered(item.ID)       // #2014
		v.SacrificedPower = g.SacrificedPowerForView(item) // #10300
		if id, ok := g.CounteredSpellForEffect(item); ok {
			v.CountersSpell = id.String() // #7855
		} else if id, ok := g.CounteredItemForEffect(item); ok {
			v.CountersItem = id.String() // #9176
		}
		entries = append(entries, entry{item.Seq, v})
	}
	if held != nil && !seen[held.ID] && g.StackMeta[held.ID] == nil {
		v := viewOfStackItem(held)
		v.AbilityText = abilityTextOf(g, held)
		v.SacrificedPower = g.SacrificedPowerForView(held) // #10300
		entries = append(entries, entry{held.Seq, v})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].seq < entries[j].seq })
	if len(entries) == 0 {
		return nil
	}
	out := make([]StackItemView, len(entries))
	for i, e := range entries {
		out[i] = e.view
	}
	return out
}

// aboutPlayerView is the wire form of a trigger's AboutPlayer.
func aboutPlayerView(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

// viewOfStackItemSlice projects a slice of *StackItem (the pending-
// triggers queue) to the wire shape, preserving order. Returns nil
// for an empty input.
func viewOfStackItemSlice(g *game.Game, items []*game.StackItem) []StackItemView {
	if len(items) == 0 {
		return nil
	}
	out := make([]StackItemView, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		v := viewOfStackItem(it)
		v.AbilityText = abilityTextOf(g, it)
		if n, upTo, ok := g.OwnResolutionsBranchLocked(it); ok {
			v.ResolvedThisTurn, v.FirstResolutionsUpTo = n, upTo
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// pendingTriggersInAPNAPOrder is g.PendingTriggers in the order the
// APNAP drain places them (CR 603.3b, drainPendingTriggersAPNAPLocked):
// the active player's first, then each other seat's in turn order
// (reversed turn order included), and within one controller the queue
// order. A controller with no seat sorts last, in queue order. The
// queue itself is in the order things triggered, which interleaves the
// seats (#7990).
func pendingTriggersInAPNAPOrder(g *game.Game) []*game.StackItem {
	items := g.PendingTriggers
	n := len(g.Seats)
	if len(items) < 2 || n == 0 || g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= n {
		return items
	}
	rank := make(map[uuid.UUID]int, n)
	for off := 0; off < n; off++ {
		if s := g.SeatInTurnOrderForEffect(g.Turn.ActiveSeat, off); s >= 0 && s < n && g.Seats[s] != nil {
			rank[g.Seats[s].ID] = off
		}
	}
	rankOf := func(it *game.StackItem) int {
		if it != nil {
			if r, ok := rank[it.Controller]; ok {
				return r
			}
		}
		return n
	}
	out := slices.Clone(items)
	sort.SliceStable(out, func(i, j int) bool { return rankOf(out[i]) < rankOf(out[j]) })
	return out
}

// viewOfDelayedTriggers mirrors the queue of CR 603.7 delayed
// triggered abilities. Nil for an empty queue so json.Marshal's
// omitempty drops the field. Added in S22.
func viewOfDelayedTriggers(g *game.Game) []DelayedTriggerView {
	queue := g.DelayedTriggers
	if len(queue) == 0 {
		return nil
	}
	out := make([]DelayedTriggerView, 0, len(queue))
	for _, dt := range queue {
		if dt == nil {
			continue
		}
		view := DelayedTriggerView{
			ID:         dt.ID.String(),
			Controller: uuidStringOrEmpty(dt.Controller),
			Source:     uuidStringOrEmpty(dt.SourceCardID),
			Label:      dt.Label,
			At:         string(dt.At),
			CreatedSeq: dt.CreatedSeq,
		}
		if dt.ReturnsTapped() {
			view.Returns = DelayedReturnsTapped
		}
		if how, ids := g.RemovalForView(dt); how != "" {
			view.Removes = &DelayedRemovalView{How: string(how)}
			for _, id := range ids {
				view.Removes.Cards = append(view.Removes.Cards, id.String())
			}
		}
		for _, kind := range dt.On {
			view.On = append(view.On, string(kind))
		}
		for _, cardID := range dt.Cards {
			view.Cards = append(view.Cards, cardID.String())
		}
		out = append(out, view)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// viewOfStackItem mirrors a single game.StackItem to its wire shape.
// Distribution and Targets are reallocated; scalar fields are
// stringified UUIDs.
func viewOfStackItem(it *game.StackItem) StackItemView {
	view := StackItemView{
		ID:           it.ID.String(),
		Kind:         string(it.Kind),
		Controller:   it.Controller.String(),
		Owner:        it.Owner.String(),
		SourceCardID: it.SourceCardID.String(),
		Label:        it.Label,
		Modes:        append([]int(nil), it.Modes...),
		ModeLabels:   it.ModeLabels(),
		Spliced:      it.SplicedNames(),
		XValue:       it.XValue,
		HoldPriority: it.HoldPriority,
		SplitSecond:  it.SplitSecond,
		AltCost:      it.AltCost,
		AltCostLabel: it.AltCostLabel,
		IsCopy:       it.IsCopy,
		// #761: what paid for it. Mana is spent face up, so this is
		// public, and a responder to a converge spell needs it.
		ManaSpent:        it.Paid.ManaSpentCount(),
		ColorsSpent:      it.Paid.ColorsSpent(),
		ManaSpentUnknown: !it.Paid.Known(),
	}
	if it.Kind == game.StackItemTriggered {
		view.ModePurposes = modePurposesOf(it)
		view.EventDamage = it.EventDamageForEffect() // #10231
	}
	if it.BaseController != uuid.Nil && it.BaseController != it.Controller {
		view.DefaultController = it.BaseController.String()
	}
	if it.Paid.GiftPromised() {
		view.GiftTo = it.Paid.GiftOpponent.String()
	}
	if it.DoubledBy != uuid.Nil {
		view.DoubledBy = it.DoubledBy.String()
		view.DoubledByName = it.DoubledByName
	}
	view.AboutPlayer = aboutPlayerView(it.AboutPlayer())
	// ADR 0202: the spell's whole target list, a spliced text's included.
	if all := it.AllTargets(); len(all) > 0 {
		view.Targets = make([]TargetRefView, len(all))
		for i, t := range all {
			view.Targets[i] = TargetRefView{
				Kind:   string(t.Kind),
				ID:     uuidStringOrEmpty(t.ID),
				Slot:   t.Slot,
				Mode:   t.Mode,
				Splice: t.Splice,
			}
		}
	}
	if len(it.Distribution) > 0 {
		view.Distribution = make(map[string]int, len(it.Distribution))
		for k, v := range it.Distribution {
			view.Distribution[k.String()] = v
		}
	}
	for _, d := range it.KeywordDivision {
		view.KeywordDivision = append(view.KeywordDivision, KeywordShareView{ID: d.ID, Label: d.Label, Target: d.Target.String()})
	}
	return view
}

// modePurposesOf is StackItemView.ModePurposes; nil when no chosen mode of
// it declares a purpose.
func modePurposesOf(it *game.StackItem) []*PurposeView {
	purposes := it.ModePurposes()
	out := make([]*PurposeView, len(purposes))
	declared := false
	for i, p := range purposes {
		out[i] = viewOfPurpose(p)
		declared = declared || out[i] != nil
	}
	if !declared {
		return nil
	}
	return out
}

// KeywordAbilityView is one keyword ability a creature has, as a keyword
// division offers it (S82 GAP12): `id` is what keyword_division keys on,
// `label` how a player reads it ("flying", "protection from red", "ward").
type KeywordAbilityView struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// KeywordShareView is one entry of an announced keyword division.
type KeywordShareView struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Target string `json:"target"`
}

// divideKeywordOptions is ActivatedAbilityView.DivideKeywords: each
// sacrifice candidate's keyword abilities. Caller must hold g.mu.
func divideKeywordOptions(g *game.Game, candidates []string) map[string][]KeywordAbilityView {
	out := make(map[string][]KeywordAbilityView, len(candidates))
	for _, raw := range candidates {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		list := []KeywordAbilityView{}
		for _, k := range g.KeywordAbilitiesForEffect(id) {
			list = append(list, KeywordAbilityView{ID: k.ID, Label: k.Label})
		}
		out[raw] = list
	}
	return out
}

func viewOfSeats(g *game.Game, seats []*game.Player, ids *idStrings) []PlayerView {
	out := make([]PlayerView, len(seats))
	for i, p := range seats {
		out[i] = viewOfPlayer(g, p, ids)
	}
	return out
}

// viewOfLifeLostSince is Player.LifeLostSinceTurnOf keyed by player ID
// string, leaving out the zero entries; nil when none is left (#7943).
func viewOfLifeLostSince(m map[uuid.UUID]int) map[string]int {
	var out map[string]int
	for k, v := range m {
		if v <= 0 {
			continue
		}
		if out == nil {
			out = make(map[string]int, len(m))
		}
		out[k.String()] = v
	}
	return out
}

func viewOfPlayer(g *game.Game, p *game.Player, ids *idStrings) PlayerView {
	cmdrDamage := make(map[string]int, len(p.CommanderDamage))
	for k, v := range p.CommanderDamage {
		cmdrDamage[k.String()] = v
	}
	var cmdrCasts map[string]int
	if len(p.CommanderCasts) > 0 {
		cmdrCasts = make(map[string]int, len(p.CommanderCasts))
		for k, v := range p.CommanderCasts {
			cmdrCasts[k.String()] = v
		}
	}
	history := make([]LifeChangeView, len(p.LifeHistory))
	for i, c := range p.LifeHistory {
		history[i] = LifeChangeView{
			Delta:    c.Delta,
			NewTotal: c.NewTotal,
			At:       c.At.UTC().Format(time.RFC3339),
			Seq:      c.Seq,
		}
	}
	manaPool := manaPoolRunsOf(p.ManaPool, g.ManaKeptAtStepEndLocked(p.ID))
	// #623 / CR 114. The label and text come from the catalog, so a
	// game restored on a binary whose card file reworded the emblem
	// shows the new wording.
	var emblems []EmblemView
	for _, e := range g.EmblemsForPlayer(p.ID) {
		ev := EmblemView{
			InstanceID: e.InstanceID.String(),
			Label:      e.Label,
			Text:       e.Text,
			Level:      e.Level,
		}
		for _, l := range e.Lines {
			ev.Lines = append(ev.Lines, EmblemLineView{Text: l.Text, At: l.At})
		}
		// #5868: the emblem's activated abilities, as its owner may
		// activate them from the command zone. FilterViewFor keeps them
		// on the owner's frame alone.
		if obj, ok := g.EmblemObjectLocked(e.InstanceID); ok {
			ev.ZoneAbilities = viewOfActivatedAbilities(g, obj, p.ID, game.ZoneCommand, g.AnyActivationRestrictionsForEffect())
		}
		emblems = append(emblems, ev)
	}
	// ADR 0172 §5: the companion waiting outside the game, public.
	var companion *CardView
	if c, ok := p.CompanionCard(); ok {
		cv := viewOfCard(c)
		companion = &cv
	}
	// S9-05: every companion waiting, when there is more than one.
	var companions []CardView
	if all := p.CompanionCards(); len(all) > 1 {
		for _, c := range all {
			companions = append(companions, viewOfCard(c))
		}
	}
	// ADR 0227: the conspiracies in the command zone. FilterViewFor
	// redacts a face-down one for every viewer but its owner.
	var conspiracies []CardView
	for _, c := range g.ConspiraciesOf(p.ID) {
		conspiracies = append(conspiracies, viewOfCard(c))
	}
	// ADR 0232 §6: the vanguard, public.
	var vanguard *VanguardView
	if c, ok := g.VanguardOf(p.ID); ok {
		vanguard = &VanguardView{Card: viewOfCard(c), HandModifier: c.HandModifier, LifeModifier: c.LifeModifier}
	}
	// S7-21: the rank, public.
	var rank *CardView
	if c, ok := g.RankOf(p.ID); ok {
		v := viewOfCard(c)
		rank = &v
	}
	// ADR 0191 §7: the sideboard. FilterViewFor keeps the cards for the
	// owner alone; the count is public.
	var sideboard []CardView
	for _, c := range p.SideboardCards() {
		sideboard = append(sideboard, viewOfCard(c))
	}
	// ADR 0207 §6: the Attraction deck's size and the junkyard, public.
	var junkyard []CardView
	for _, c := range p.JunkyardCards() {
		junkyard = append(junkyard, viewOfCard(c))
	}
	// And the Contraption deck's size and the scrapheap, public.
	var scrapheap []CardView
	for _, c := range p.ScrapheapCards() {
		scrapheap = append(scrapheap, viewOfCard(c))
	}
	pv := PlayerView{
		ID:                    p.ID.String(),
		Name:                  p.Name,
		Seat:                  p.Seat,
		Life:                  p.Life,
		Poison:                p.Poison,
		Energy:                p.Energy,
		Speed:                 p.Speed,
		Team:                  p.Team,
		Emperor:               g.IsEmperorLocked(p),
		RangeOfInfluence:      g.RangeOfInfluenceLocked(p),
		InRange:               g.InRangeIDsLocked(p),
		AttackNeighbours:      g.AttackNeighbourIDsLocked(p),
		StarEnemies:           g.StarEnemyIDsLocked(p),
		Coolness:              p.Coolness,
		HeadChef:              g.HeadChef != uuid.Nil && g.HeadChef == p.ID,
		Guild:                 g.GuildForEffect(p.ID),
		Affiliations:          viewOfAffiliations(g.LivePlaneAffiliationsForEffect(p.ID)),
		Library:               viewOfZone(p.Library, ids),
		Hand:                  viewOfZone(p.Hand, ids),
		Graveyard:             viewOfZone(p.Graveyard, ids),
		Command:               viewOfZone(p.Command, ids),
		CommanderDamage:       cmdrDamage,
		LifeHistory:           history,
		LifeLostSinceTurnOf:   viewOfLifeLostSince(p.LifeLostSinceTurnOf),
		Eliminated:            p.Eliminated,
		LossCause:             string(p.LossCause),
		FinalBoard:            viewOfFinalBoard(p.FinalBoard),
		HandKept:              p.HandKept,
		MulliganTurn:          g.MulliganDeciderLocked() == p.Seat,
		MulliganBottom:        viewOfMulliganBottom(g, p),
		TriggerOrder:          viewOfTriggerOrder(p.TriggerOrder),
		TriggerOrderAlwaysAsk: p.TriggerOrder == game.TriggerOrderAlways,
		AutoAnswers:           viewOfAutoAnswers(p.AutoAnswers),
		MulligansTaken:        p.MulligansTaken,
		DeckImported:          p.DeckImported,
		UndosRemaining:        p.UndosRemaining,
		DiscordID:             p.DiscordID,
		DiscordAvatarHash:     p.DiscordAvatarHash,
		DisplayName:           p.DisplayName,
		GameName:              g.EditedPlayerNameLocked(p),
		PsychicDamage:         p.PsychicDamage,
		IsBot:                 p.IsBot,
		BotTier:               p.BotTier,
		BotDeck:               p.BotDeck,
		IsAgent:               p.Agent,
		AgentClient:           p.AgentClient,
		CitysBlessing:         p.CitysBlessing,
		EnduringStory:         p.EnduringStory,
		DraftNotes:            viewOfDraftNotes(p.Draft),
		Dungeon:               dungeonView(p.Dungeon),
		CompletedDungeons:     completedDungeonNames(p.CompletedDungeons),
		TurnSkips:             g.TurnSkipsForLocked(p.ID),
		Timers:                viewOfWallTimers(g.WallTimersForLocked(p.ID)),
		CommanderCasts:        cmdrCasts,
		Counters:              cloneStringIntMap(p.Counters),
		MaxHandSize:           g.EffectiveMaxHandSizeLocked(p),
		// Locked variants: this builder already runs under the
		// game's read lock (see legal.EnumerateFor's note), and the
		// public accessors would take it a second time.
		LandDropsPerTurn:     g.EffectiveLandDropsLocked(p),
		LandsPlayedThisTurn:  g.LandsPlayedThisTurnFor(p.ID),
		SpellsCastThisTurn:   g.CastTallyFor(p.ID).Total,
		ManaPool:             manaPool,
		ManaAbilities:        viewOfPlayerManaAbilities(g, p.ID),
		Emblems:              emblems,
		Companion:            companion,
		Companions:           companions,
		Conspiracies:         conspiracies,
		Vanguard:             vanguard,
		Rank:                 rank,
		Sideboard:            sideboard,
		SideboardCount:       len(sideboard),
		AttractionDeckCount:  len(p.AttractionDeckCards()),
		Junkyard:             junkyard,
		ContraptionDeckCount: len(p.ContraptionDeckCards()),
		Scrapheap:            scrapheap,
		CrankSprocket:        p.CrankSprocket,
		StickerSheets:        viewOfStickerSheets(g, p),
		Keywords:             g.PlayerAbilitiesForEffect(p),
		LifeTotalLocked:      g.PlayerLifeTotalCantChangeLocked(p),
		CantGainLife:         g.PlayerCantGainLifeLocked(p),
		CantPlayLands:        g.LandPlayBanFor(p.ID),
		CantPlayFromHand:     g.HandPlayBanFor(p.ID),
		IgnorableEffects:     viewOfIgnorableEffects(g, p.ID),
		PayToCancel:          viewOfPayToCancel(g, p.ID),
		PayToPrevent:         viewOfPayToPrevent(g, p.ID),
		Ransoms:              viewOfRansoms(g, p.ID),
		HandFromGraveyard:    viewOfHandFromGraveyard(g, p.ID),
		HandRevealed:         g.HandRevealedLocked(p.ID),
		CantLose:             lossCauseStrings(g.CantLoseCausesForEffect(p)),
		CantWin:              g.CantWinForEffect(p),
		EndGates:             viewOfGameEndGates(g.GameEndGatesForEffect(p)),
		CounterShields:       viewOfCounterShields(g.CounterShieldGrantsForEffect(p)),
		DrawLimit:            viewOfDrawLimit(g, p),
	}
	// #3016: how many trigger orders the seat remembered, for its menu.
	pv.TriggerOrderMemoryCount = g.TriggerOrderMemoryCountLocked(p.ID)
	stampSignatureFor(g, pv.Command.Cards, p.Command, p.SignatureSpellOathbreakers, ids)
	return pv
}

// oathbreakerPublicName is a card's name while it sits face up in a public
// zone, and "" anywhere else (a hand, a library, face down).
func oathbreakerPublicName(g *game.Game, id uuid.UUID) string {
	z := g.FindCardZoneForEffect(id)
	if z == nil {
		return ""
	}
	switch z.Kind {
	case game.ZoneCommand, game.ZoneBattlefield, game.ZoneGraveyard, game.ZoneExile, game.ZoneStack:
	default:
		return ""
	}
	c, ok := g.LookupCardPtrForEffect(id)
	if !ok || c.FaceDown {
		return ""
	}
	return c.Name
}

// stampSignatureFor names each partner signature spell's own Oathbreaker
// on its command-zone card (#10199, ADR 0249 §8), so the board can pair
// the two and say which Oathbreaker each spell waits for. A no-op for a
// player with one Oathbreaker, whose pairing is nil.
// cards is viewOfZone(zone), one view per card in the same order.
func stampSignatureFor(g *game.Game, cards []CardView, zone *game.Zone, pairing map[uuid.UUID]uuid.UUID, ids *idStrings) {
	if len(pairing) == 0 || zone == nil || len(zone.Cards) != len(cards) {
		return
	}
	for i := range zone.Cards {
		if !zone.Cards[i].IsSignatureSpell {
			continue
		}
		if walker, ok := pairing[zone.Cards[i].InstanceID]; ok {
			cards[i].SignatureFor = ids.of(walker)
			cards[i].SignatureForName = oathbreakerPublicName(g, walker)
		}
	}
}

// viewOfCounterShields projects a seat's live "can't be countered"
// grants and promises. Nil for none, so omitempty drops the field.
func viewOfCounterShields(in []game.CounterShieldGrantSource) []CounterShieldView {
	if len(in) == 0 {
		return nil
	}
	out := make([]CounterShieldView, len(in))
	for i, s := range in {
		out[i] = CounterShieldView{
			Source:     uuidStringOrEmpty(s.Source),
			SourceName: s.SourceName,
			Text:       s.Text,
			NextOnly:   s.NextOnly,
		}
	}
	return out
}

// lossCauseStrings projects engine loss causes onto the wire. Nil for
// none, so omitempty drops the field.
func lossCauseStrings(in []game.LossCause) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	for i, c := range in {
		out[i] = string(c)
	}
	return out
}

// viewOfGameEndGates projects the gates that apply to one seat.
func viewOfGameEndGates(in []game.GameEndGateSource) []GameEndGateView {
	if len(in) == 0 {
		return nil
	}
	out := make([]GameEndGateView, len(in))
	for i, gs := range in {
		out[i] = GameEndGateView{
			Source:     uuidStringOrEmpty(gs.Source),
			SourceName: gs.SourceName,
			CantLose:   lossCauseStrings(gs.CantLose),
			CantWin:    gs.CantWin,
			ThisTurn:   gs.ThisTurn,
		}
	}
	return out
}

// viewOfOutcome projects Game.Outcome, resolving the winner's seat
// and the winning source's name out of the assembled view. Nil for an
// active game and for a table ended by End().
func viewOfOutcome(o *game.GameOutcome, v *GameView) *OutcomeView {
	if o == nil {
		return nil
	}
	out := &OutcomeView{
		Kind:   o.Kind,
		Winner: uuidStringOrEmpty(o.Winner),
		Cause:  o.Cause,
		Source: uuidStringOrEmpty(o.Source),
	}
	if out.Winner != "" {
		for i := range v.Seats {
			if v.Seats[i].ID == out.Winner {
				seat := v.Seats[i].Seat
				out.WinnerSeat = &seat
				break
			}
		}
	}
	for _, seat := range o.WinnerSeatList() {
		for i := range v.Seats {
			if v.Seats[i].Seat == seat {
				out.Winners = append(out.Winners, v.Seats[i].ID)
				out.WinnerSeats = append(out.WinnerSeats, seat)
				break
			}
		}
	}
	if out.Source != "" {
		out.SourceName = publicCardName(v, out.Source)
	}
	return out
}

// publicCardName finds a card by instance ID in the view's PUBLIC
// zones — the battlefield, the stack, exile, graveyards and command
// zones — and returns its name, or "" when it is in none of them.
func publicCardName(v *GameView, id string) string {
	zones := []ZoneView{v.Battlefield, v.Stack, v.Exile}
	for _, s := range v.Seats {
		zones = append(zones, s.Graveyard, s.Command)
	}
	for _, z := range zones {
		for _, c := range z.Cards {
			if c.InstanceID == id {
				return c.Name
			}
		}
	}
	return ""
}

// cloneStringIntMap returns nil for an empty input so json.Marshal's
// omitempty drops the field. Otherwise allocates a fresh map so the
// caller doesn't observe future mutations on the engine's copy.
func cloneStringIntMap(in map[string]int) map[string]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// AttackDirectionView is one attack-direction rule in force (ADR 0206,
// #4211).
type AttackDirectionView struct {
	// Direction is "left" (the next player in turn order) or "right"
	// (the previous one).
	Direction string `json:"direction"`
	// Source names what said so: "Pramikon, Sky Rampart".
	Source string `json:"source,omitempty"`
	// Nearest maps a player ID to the opponent that rule lets them
	// attack (the nearest opponent that way). A player with no
	// opponent that way has no entry.
	Nearest map[string]string `json:"nearest,omitempty"`
}

// viewOfAttackDirections projects the rules in force to wire format.
func viewOfAttackDirections(in []game.AttackDirectionInForce) []AttackDirectionView {
	if len(in) == 0 {
		return nil
	}
	out := make([]AttackDirectionView, 0, len(in))
	for _, r := range in {
		v := AttackDirectionView{Direction: string(r.Direction), Source: r.SourceName}
		if len(r.Nearest) > 0 {
			v.Nearest = make(map[string]string, len(r.Nearest))
			for from, to := range r.Nearest {
				v.Nearest[from.String()] = to.String()
			}
		}
		out = append(out, v)
	}
	return out
}

// viewOfPromises projects the per-pair promise map to wire format.
// Keys are encoded as "{from}->{to}" strings; entries with count <= 0
// are dropped so the wire payload stays sparse.
func viewOfPromises(in map[game.PromiseKey]int) map[string]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		if v <= 0 {
			continue
		}
		out[k.From.String()+"->"+k.To.String()] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// viewOfVote projects an open vote to wire format. Returns nil for a
// nil vote so json's omitempty drops the field entirely.
func viewOfVote(v *game.Vote) *VoteView {
	if v == nil {
		return nil
	}
	ballots := make(map[string]int, len(v.Ballots))
	for k, opt := range v.Ballots {
		ballots[k.String()] = opt
	}
	return &VoteView{
		ID:        v.ID.String(),
		Topic:     v.Topic,
		Options:   append([]string(nil), v.Options...),
		Initiator: v.Initiator.String(),
		Ballots:   ballots,
	}
}

// viewOfCouncilVote is the wire form of a ballot's vote so far (ADR
// 0146). `offered` is the prompt's option list, mapped back to the
// vote's own indices.
func viewOfCouncilVote(v *game.CouncilVote, offered []game.ChoiceOption) *CouncilVoteView {
	out := &CouncilVoteView{
		Controller:    v.Controller.String(),
		Voter:         v.Voter.String(),
		Zone:          string(v.Zone),
		Options:       make([]string, len(v.Options)),
		Tally:         make([]int, len(v.Options)),
		Offered:       make([]int, len(offered)),
		Optional:      v.Optional(),
		VotesLeft:     v.VotesLeft,
		ForController: append([]int(nil), v.ForController...),
		ForOpponents:  append([]int(nil), v.ForOpponents...),
		Secret:        v.Secret,
		Choice:        v.Choice,
		Agreement:     v.Agreement,
		Abstain:       v.Abstain,
		SelfBest:      v.SelfBest,
	}
	for i, o := range v.Options {
		out.Options[i] = o.Label
	}
	if v.Secret {
		// ADR 0180: no tally and no ballot in the shared view. Who has
		// voted is public; what they voted for rides an unexported
		// field that FilterViewFor hands back to its own voter only. A
		// vote for nothing is a ballot of -2 there, so the voter sees it.
		seen := map[uuid.UUID]bool{}
		note := func(voter uuid.UUID) {
			if !seen[voter] {
				seen[voter] = true
				out.Voted = append(out.Voted, voter.String())
			}
		}
		for _, b := range v.Ballots {
			note(b.Voter)
			out.secretBallots = append(out.secretBallots, CouncilBallotView{Voter: b.Voter.String(), Option: b.Option, Number: b.Number})
		}
		for _, voter := range v.Abstained {
			note(voter)
			out.secretBallots = append(out.secretBallots, CouncilBallotView{Voter: voter.String(), Option: game.VoteAbstainIndex})
		}
	} else {
		for _, b := range v.Ballots {
			if b.Option >= 0 && b.Option < len(out.Tally) {
				out.Tally[b.Option]++
			}
			out.Ballots = append(out.Ballots, CouncilBallotView{Voter: b.Voter.String(), Option: b.Option})
		}
	}
	for i, o := range offered {
		out.Offered[i] = v.OptionIndex(o)
	}
	return out
}

// uuidStringOrEmpty returns u.String() unless u is the zero UUID, in
// which case it returns "" so json's omitempty drops the field. Used
// for nullable scalar IDs like Game.Monarch / Game.Initiative.
func uuidStringOrEmpty(u uuid.UUID) string {
	if u == uuid.Nil {
		return ""
	}
	return u.String()
}

// stackAlternativeCostPurposes is the key and the declared purpose of
// each alternative cost a spell on the stack offers (#6657), or nil
// when none declares one.
func stackAlternativeCostPurposes(c *game.Card) []AlternativeCostView {
	var out []AlternativeCostView
	for _, ac := range game.AlternativeCostsFor(c.OracleID) {
		pv := viewOfPurpose(ac.Purpose)
		if pv == nil {
			continue
		}
		out = append(out, AlternativeCostView{Key: ac.Key, Label: ac.Label, Purpose: pv})
	}
	return out
}

// stackModePurposes is the public half of a modal spell's clause on the
// stack (#8390): the prompt, the printed bounds and each option's label
// and declared purpose. Nil for a card with no modes, or whose options
// declare no purpose at all, since then there is nothing to read. No
// legal sets and no per-seat bounds: the modes are already chosen, and
// StackItemView.Modes says which.
func stackModePurposes(c *game.Card) *ModeSpecView {
	ms := game.ModeSpecFor(c.OracleID)
	if ms == nil {
		return nil
	}
	out := &ModeSpecView{
		Prompt:     ms.Prompt,
		Min:        ms.Min,
		Max:        ms.Max,
		printedMin: ms.Min,
		printedMax: ms.Max,
		Repeatable: ms.Repeatable,
		CountIsX:   ms.CountIsX,
		Options:    make([]ModeOptionView, 0, len(ms.Options)),
	}
	priced := false
	for _, o := range ms.Options {
		pv := viewOfPurpose(o.Purpose)
		priced = priced || pv != nil
		out.Options = append(out.Options, ModeOptionView{Label: o.Label, Purpose: pv})
	}
	if !priced {
		return nil
	}
	return out
}

func viewOfZone(z *game.Zone, ids *idStrings) ZoneView {
	if z == nil {
		return ZoneView{}
	}
	cards := make([]CardView, len(z.Cards))
	onBattlefield := z.Kind == game.ZoneBattlefield
	phasedOut := z.Kind == game.ZonePhasedOut
	for i := range z.Cards {
		// #2113: by pointer. Card is over a kilobyte and this loop ran
		// a copy of it per card per frame, then handed it on to a
		// dozen by-value helpers that each copied it again.
		c := &z.Cards[i]
		cards[i] = viewOfCardPtrIDs(c, ids)
		// #1199: read off the zone rather than off the card, because
		// the card carries no flag — ADR 0084 keeps phasing as a
		// membership rather than as a bit several subsystems have to
		// agree about, and this is the one place the wire needs it
		// spelled out.
		cards[i].PhasedOut = phasedOut
		if z.Kind == game.ZoneGraveyard {
			// #6900: a graveyard's dredge engines, printed and public.
			cards[i].Dredge = game.DredgeOf(c)
		}
		// #29: the position pair is battlefield-only, and on the
		// battlefield it is ALWAYS sent — including (0, 0), which is
		// both a legitimate stamp (the clamp lands every negative and
		// NaN input there) and the default for a permanent nobody has
		// positioned. Taking the address of the loop-local copy is
		// safe under Go 1.22+ per-iteration scoping, and each CardView
		// gets its own pair rather than aliasing its neighbours'.
		if onBattlefield {
			x, y := c.BattleX, c.BattleY
			cards[i].BattleX, cards[i].BattleY = &x, &y
		}
		// #2219: the art tile's ability chips, on the two zones a tile
		// is drawn in. #6659: and the command zone, where a seat decides
		// to cast its commander as it decides from the hand: without
		// them a bot priced every commander's cast as a bare body.
		// #6696: and the stack, where a seat deciding whether to counter
		// a permanent spell reads what its triggered rows will do on the
		// battlefield (Grave Pact's edict for each death). The stack
		// lane draws no art-tile chips, so the client shows nothing new.
		// #6699: and the graveyard, for every seat: a seat choosing what to
		// return, reanimate or cast from one reads what the card does when
		// it comes back. A face-down card there shows neither.
		command := z.Kind == game.ZoneCommand
		graveyard := z.Kind == game.ZoneGraveyard && !c.FaceDown
		if onBattlefield {
			cards[i].AbilityRows = viewOfBattlefieldAbilityRowsPtr(c)
		} else if z.Kind == game.ZoneHand || command || z.Kind == game.ZoneStack || graveyard {
			cards[i].AbilityRows = viewOfAbilityRowsPtr(c)
		}
		// ADR 0126 §6: what the card does, where a seat decides to
		// cast it (the hand and, #6659, the command zone; #6712, the
		// exile it casts from: Arcane Bombardment's copies, an
		// adventure, an impulse draw), prices it as a permanent (the
		// battlefield) or sees it coming (the stack). A face-down exile
		// loses it to the redaction with the rest of its text.
		// #6699 (#7024): and every graveyard card, whether it casts from
		// there (a flashback Deep Analysis), is cast by a grant (Snapcaster
		// Mage) or is what a Sun Titan returns.
		if onBattlefield || z.Kind == game.ZoneHand || command || z.Kind == game.ZoneStack || z.Kind == game.ZoneExile || graveyard {
			cards[i].Purpose = viewOfPurpose(game.CardPurposeOfPtr(c))
		}
		// #6657: and, on the stack, what each alternative cost's cast
		// does, so a seat can read an overloaded Damn or Cyclonic Rift
		// (StackItemView.AltCost names the one claimed) as the wipe it
		// is. Only the key and the purpose: the cast is already made.
		if z.Kind == game.ZoneStack && cards[i].AlternativeCosts == nil {
			cards[i].AlternativeCosts = stackAlternativeCostPurposes(c)
		}
		// #8390: and each mode's label and purpose, so a seat can read
		// an Austere Command whose StackItemView.Modes chose both
		// creature halves as the wipe it is. Printed text only: the
		// chosen modes are already public on the stack item.
		if z.Kind == game.ZoneStack && cards[i].Modes == nil && !c.FaceDown {
			cards[i].Modes = stackModePurposes(c)
		}
	}
	owner := ""
	if !z.IsShared() {
		owner = z.Owner.String()
	}
	return ZoneView{
		Kind:  string(z.Kind),
		Owner: owner,
		Count: len(z.Cards),
		Cards: cards,
	}
}

// SpectatorViewerID is the viewerID of a spectator: a connection with
// no seat that is not the admin (#1588, ADR 0069's 2026-09-30
// amendment). It is not a UUID, so no seat's ID can equal it and no
// card's knower set can contain it. The empty viewerID stays the
// admin's omniscient debug view.
const SpectatorViewerID = "spectator"

// knownToEverySeat is the spectator's whole notion of "public": every
// seat in the game knows the card. A card in a public zone is marked
// known to every seat as it arrives; a face-down, foretold, hidden or
// privately revealed card is not. A game with no seats knows nothing.
func knownToEverySeat(c CardView, seatIDs []string) bool {
	if len(seatIDs) == 0 {
		return false
	}
	for _, id := range seatIDs {
		if !c.knowers[id] {
			return false
		}
	}
	return true
}

// FilterViewFor returns a copy of v with zones hidden from the given
// viewer zeroed out. The input is not mutated; only the copy's seat
// entries for non-viewer players get new (empty) card slices.
//
// Visibility rules at S04:
//   - Own seat: full fidelity (hand + library cards visible).
//   - Opponent seat: Hand.Cards and Library.Cards replaced with empty
//     slices; the Count field is preserved so the UI can render a
//     hidden stack. Graveyard and Command zones stay visible
//     (graveyard is public in MTG; command is public because
//     commanders are public).
//   - Shared zones (battlefield, stack, exile, phased_out):
//     unchanged but for the per-card redaction every zone gets.
//
// viewerID is the player UUID string. Two other values are not seats:
//   - "" is the ADMIN's omniscient debug view: every card is known, but
//     every hand and library is still hidden wholesale and no seat's
//     move list or cast stamps are promoted.
//   - SpectatorViewerID is a spectator (#1588, ADR 0069's 2026-09-30
//     amendment): public information only. A card is known to a
//     spectator only when EVERY seat knows it, so a face-down, foretold
//     or hidden card, or one revealed to a single seat, reads as it
//     does to a non-knower seat, and every hand stays hidden.
func FilterViewFor(v GameView, viewerID string) GameView {
	// S13.5: build a per-card "is the viewer a knower" closure that
	// every zone projection consults. Empty viewerID = admin → knows
	// everything. SpectatorViewerID knows what every seat knows.
	seatIDs := make([]string, 0, len(v.Seats))
	for _, p := range v.Seats {
		if p.ID != "" {
			seatIDs = append(seatIDs, p.ID)
		}
	}
	// ADR 0166, CR 723.4: a controller sees what the player they
	// control can see.
	var controlled []string
	// ADR 0167 §9: the seats whose whole turn (or one combat phase of
	// it, #3999) the viewer is playing.
	// Their per-seat cast stamps and ability rows reach the viewer as a
	// fallback for any card the viewer has no answer of their own for,
	// so the "Playing as" board can announce the controlled player's
	// spells and abilities with their own targets and prices.
	var playingFor []string
	for _, pc := range v.PlayerControls {
		if pc.Controller == viewerID {
			// #4154: choosing a player's attackers or blockers is not
			// controlling them, and shows nothing they can see.
			if game.ControlUntil(pc.Until) == game.ControlUntilDeclarations {
				continue
			}
			controlled = append(controlled, pc.Controlled)
			if game.ControlUntil(pc.Until).PlaysForThem() {
				playingFor = append(playingFor, pc.Controlled)
			}
		}
	}
	isKnower := func(c CardView) bool {
		switch viewerID {
		case "":
			return true
		case SpectatorViewerID:
			// #5251: never c.lookers. A look grant is one seat's
			// permission, not public information.
			return knownToEverySeat(c, seatIDs)
		}
		if c.knowers[viewerID] || c.lookers[viewerID] {
			return true
		}
		for _, id := range controlled {
			if c.knowers[id] || c.lookers[id] {
				return true
			}
		}
		return false
	}

	seats := make([]PlayerView, len(v.Seats))
	for i, p := range v.Seats {
		out := p
		// #1986: the ignore buttons are the seat's own (or its
		// controller's), as the companion's {3} row is.
		if viewerID != "" && p.ID != viewerID && !slices.Contains(playingFor, p.ID) {
			out.IgnorableEffects = nil
			out.PayToCancel = nil
			out.PayToPrevent = nil
			out.Ransoms = nil
		}
		// #5868: an emblem's ability rows are its owner's (or the
		// controller's of the owner's whole turn), for the reason a
		// graveyard card's are: their targets are narrowed by who asks.
		if p.ID != viewerID && !slices.Contains(playingFor, p.ID) {
			out.Emblems = emblemsWithoutAbilityRows(p.Emblems)
		}
		// #1530, #1968: the trigger-ordering preference is the seat's own.
		if p.ID != viewerID {
			// #7242: it names hand cards by what they are.
			out.HandFromGraveyard = nil
			out.TriggerOrder = ""
			out.TriggerOrderAlwaysAsk = false
			// ADR 0127 §8: and so are its standing answers.
			out.AutoAnswers = nil
			out.UndoAutoAnswer = 0
			out.TriggerOrderMemoryCount = 0
			out.UndoBlocked = ""
		}
		// S13.5: redact every visible card based on KnownBy.
		// Hand + library still get their wholesale-hide (S04
		// zone-default heuristic) for opponents, but the per-card
		// pass below covers all visible zones uniformly.
		//
		// #3615: another seat's library leaves this function holding
		// its top card at most (the block at the end of this loop), so
		// only that card is redacted and stamped. Redacting all of it to
		// keep one was a sixth of a bot game's allocation.
		if p.ID == "" || p.ID != viewerID {
			out.Library = applyCastStampsFor(redactZone(libraryTopOnly(p.Library), isKnower), viewerID, playingFor...)
		} else {
			out.Library = applyCastStampsFor(redactOwnLibrary(p.Library, isKnower), viewerID, playingFor...)
		}
		// S82 GAP12: the owner's library cards with rows of their own.
		out.LibraryAbilities = libraryAbilitiesFor(p.LibraryAbilities, p.ID, viewerID, playingFor)
		// #1166: and the hand, for the reason the graveyard is
		// promoted below. A hand card's announce surface is the HAND
		// OWNER's answer, and a card another seat is a knower of —
		// Thoughtseize, Telepathy, a reveal — reaches that seat's
		// frame with keepKnownInHandZone. Until this line it reached
		// them carrying the owner's `legal_targets`, which hexproof,
		// shroud, protection and "target opponent" all narrow by who
		// is asking.
		// CR 810.5 (ADR 0248 §6): teammates may review each other's
		// hands, so a teammate sees the hand as its owner does. An
		// Archenemy team has no such rule (ADR 0231 slice 2b): its
		// members' hands stay their own.
		handKnower := isKnower
		if v.Archenemy == nil && teammateViewer(v.Seats, viewerID, p) {
			owner := p.ID
			handKnower = func(c CardView) bool { return isKnower(c) || c.knowers[owner] }
		}
		out.Hand = applyCastStampsFor(redactZone(p.Hand, handKnower), viewerID, playingFor...)
		if viewerID != "" && viewerID != SpectatorViewerID && p.ID == viewerID {
			out.Hand = stampKnownBySeats(out.Hand, p.Hand, seatIDs, viewerID)
		}
		// #1022: a graveyard is public, but a cast permission over one
		// of its cards held by ANOTHER seat is that seat's answer, so
		// the stamps it produced come off for everybody else — the
		// pass exile has ridden since #978, now on the one per-seat
		// zone that can carry a foreign holder's stamps.
		out.Graveyard = applyCastStampsFor(redactZone(p.Graveyard, isKnower), viewerID, playingFor...)
		// #1166: the command zone is public and CR 903.4's permission
		// is its owner's alone, so the same split applies — the
		// commander's price list is a fact about the card, and the
		// legal targets of a cast only that seat may make are not.
		out.Command = applyCastStampsFor(redactZone(p.Command, isKnower), viewerID, playingFor...)
		// ADR 0172 §5: the companion is public, and its {3} row is its
		// owner's to take — or the controller's, while they play the
		// owner's whole turn (ADR 0167 §9).
		if p.Companion != nil {
			c := *p.Companion
			if p.ID != viewerID && !slices.Contains(playingFor, p.ID) {
				c.SpecialActions = nil
			}
			c.knowers = nil
			promoteCompanionCastFor(&c, viewerID, playingFor)
			out.Companion = &c
		}
		if len(p.Companions) > 0 {
			cs := make([]CardView, len(p.Companions))
			for i, c := range p.Companions {
				if p.ID != viewerID && !slices.Contains(playingFor, p.ID) {
					c.SpecialActions = nil
				}
				c.knowers = nil
				promoteCompanionCastFor(&c, viewerID, playingFor)
				cs[i] = c
			}
			out.Companions = cs
		}
		// ADR 0227: a face-down conspiracy is its owner's to look at
		// (CR 315.7); its reveal row is the owner's (or the controller's
		// of the owner's whole turn) to take.
		if len(p.Conspiracies) > 0 {
			cs := make([]CardView, len(p.Conspiracies))
			for i, c := range p.Conspiracies {
				cs[i] = redactCardForViewer(c, isKnower(c))
				if p.ID != viewerID && !slices.Contains(playingFor, p.ID) {
					cs[i].SpecialActions = nil
					cs[i].ZoneAbilities = nil
				}
			}
			out.Conspiracies = cs
		}
		// ADR 0232 §6: the vanguard is public; its activations are its
		// owner's (or the controller's of the owner's whole turn).
		if p.Vanguard != nil {
			v := *p.Vanguard
			if p.ID != viewerID && !slices.Contains(playingFor, p.ID) {
				v.Card.ZoneAbilities = nil
				v.Card.SpecialActions = nil
			}
			out.Vanguard = &v
		}
		// S7-21: the rank likewise.
		if p.Rank != nil {
			r := *p.Rank
			if p.ID != viewerID && !slices.Contains(playingFor, p.ID) {
				r.ZoneAbilities = nil
				r.SpecialActions = nil
				// S10-04: the viewer's own copy of the rows, when the
				// viewer may activate another player's rank ability.
				if stamps, ok := offerFor(r.castOffers, viewerID, playingFor); ok {
					r.ZoneAbilities = stamps.ZoneAbilities
				}
			}
			r.castOffers = nil
			out.Rank = &r
		}
		// ADR 0191 §7: the sideboard is its owner's to read and nobody
		// else's: not an opponent, not a spectator, not the admin view,
		// and not the controller of the owner's turn (CR 723.4).
		out.Sideboard = nil
		// #3955: and so is the Wish right (a controller of the seat's
		// turn is offered nothing from outside the game).
		if p.ID != viewerID {
			out.OutsidePlay = nil
		}
		if p.ID == viewerID && len(p.Sideboard) > 0 {
			out.Sideboard = make([]CardView, len(p.Sideboard))
			for i, c := range p.Sideboard {
				out.Sideboard[i] = redactCardForViewer(c, isKnower(c))
				// #3955: the per-face cast stamps of a card the owner
				// may cast from here, resolved to the owner's own.
				applyFaceCastStampsFor(&out.Sideboard[i], viewerID, out.Sideboard[i].KnownByYou, playingFor)
			}
		}
		// Opponent hand: strip only UNREVEALED cards (seated-viewer
		// path — Thoughtseize-style reveals survive via KnownBy);
		// wholesale-hide for spectator / admin (viewerID empty)
		// where the isKnower short-circuit to true would otherwise
		// leak every hand on the wire. Opponent library: always
		// wholesale-hidden — no per-card reveal paths for library
		// identity leak to the opponent client today. Viewer's own
		// hand + library: redactZone already handled visibility.
		if p.ID == "" || p.ID != viewerID {
			if viewerID == "" {
				out.Hand = hideZoneContents(out.Hand)
				// Spectator / admin: isKnower short-circuits to true,
				// so the library has to be hidden wholesale here for
				// the same reason the hand is — otherwise every
				// library's top card would ride out on the wire.
				out.Library = hideZoneContents(out.Library)
			} else {
				out.Hand = keepKnownInHandZone(out.Hand)
				// S42 / CR 401.5. An opponent's library used to be
				// wholesale-hidden, because no path revealed a card in
				// one. "Play with the top card of your library
				// revealed" (Oracle of Mul Daya, Courser of Kruphix)
				// is that path, so the projection keeps the TOP CARD
				// and only when this viewer knows it. Narrow on
				// purpose: a tucked card in the middle of a library
				// that still carries a stale knower is not exposed,
				// because only the last element is even considered.
				out.Library = keepKnownTopInLibraryZone(out.Library)
				// #1391: a revealed top card may carry its OWNER's
				// special-action rows (Fblthp's plot). The card is
				// public, and "Plot {4}{U}" tells nobody anything the
				// mana cost doesn't. But the row, and its `available`,
				// is the owner's to take, so it goes the way a hand
				// card's rows go on a card someone else can see.
				for ci := range out.Library.Cards {
					out.Library.Cards[ci].SpecialActions = nil
				}
			}
		}
		seats[i] = out
	}
	return GameView{
		ID:    v.ID,
		State: v.State,
		Seats: seats,
		// #1369: a permanent is public, but the cost options its
		// ability rows read out of its controller's HAND are not, so
		// they reach the controller's frame alone.
		// ADR 0155 Decision 10: and a borrowed row's lender in a hidden
		// zone reaches the seats that may see it there.
		// S11-09: and a face-down permanent's cast from the battlefield
		// (spellmorph) is its controller's, stamped for them alone
		// (stampBattlefieldCasts).
		Battlefield: stampFaceUpFor(applyLenderKnowersFor(applyAbilityOffersFor(applyCastStampsFor(redactZone(v.Battlefield, isKnower), viewerID, playingFor...), viewerID, playingFor...), viewerID, seatIDs), viewerID, controlled),
		// #1865: a spell's stack abilities (Lightning Storm) are every
		// seat's to activate, each with its own rows (stampStackAbilities).
		Stack: applyCastStampsFor(redactZone(v.Stack, isKnower), viewerID, playingFor...),
		// #978: exile is the one SHARED zone that carries
		// announce-time cast stamps, and they were computed for one
		// seat — the holder of the CastPermission that opened the
		// card. Everyone else gets the card without them.
		Exile: applyCastStampsFor(redactZone(v.Exile, isKnower), viewerID, playingFor...),
		// #1199: shared and public like the battlefield, and redacted
		// the same way — a permanent can phase out face down, and the
		// card under it is no more knowable for having phased.
		PhasedOut:     redactZone(v.PhasedOut, isKnower),
		Turn:          turnViewFor(v, viewerID),
		MulligansOpen: v.MulligansOpen,
		Monarch:       v.Monarch,
		Initiative:    v.Initiative,
		DayNight:      v.DayNight,
		Promises:      v.Promises,
		Vote:          v.Vote,
		UndoLimit:     v.UndoLimit,
		Settings:      v.Settings,
		// ADR 0159 §6: the viewer's own access, and the link only when
		// they may use it.
		Voice:   filterVoiceFor(v.Voice, viewerID),
		Rematch: filterRematchFor(v.Rematch, viewerID),
		// #9637: the same for every seat; the client asks who hosts.
		RematchUnavailable: v.RematchUnavailable,
		// ADR 0211 §6: the closing time is the whole table's.
		IdleCloseAt: v.IdleCloseAt,
		// #3429: only the viewer's own placement of the stack panel.
		StackPositions: filterStackPositionsFor(v.StackPositions, viewerID),
		StartingSeat:   v.StartingSeat,
		// ADR 0121 §3: every die is public the moment it lands.
		OpeningRoll: v.OpeningRoll,
		// ADR 0216 §9: the face-up planar cards are public.
		Planechase: filterPlanechaseFor(v.Planechase, isKnower, viewerID, playingFor...),
		// ADR 0231 §7: the face-up schemes are public.
		Archenemy: filterArchenemyFor(v.Archenemy, isKnower),
		// ADR 0248 §6: the teams and their totals are public.
		Teams: v.Teams,
		// ADR 0222 §3: a pool is its owner's, and so is the choice of
		// who plays first until the window closes.
		Match:                 filterMatchFor(v.Match, viewerID),
		NoCommanders:          v.NoCommanders,
		StackItems:            v.StackItems,
		PendingTriggers:       v.PendingTriggers,
		DelayedTriggers:       v.DelayedTriggers,
		SplitSecondActive:     v.SplitSecondActive,
		DamageCantBePrevented: v.DamageCantBePrevented,
		ExileIfCreaturesDie:   v.ExileIfCreaturesDie,
		DamageShields:         v.DamageShields,
		PlayerShields:         v.PlayerShields,
		DamageMultipliers:     v.DamageMultipliers,
		DamageRedirections:    v.DamageRedirections,
		AttackDirections:      v.AttackDirections,
		GraveyardTargetBans:   v.GraveyardTargetBans,
		DiscardPending:        v.DiscardPending,
		PendingChoices:        filterPendingChoices(v.PendingChoices, isKnower, viewerID),
		TriggerTurns:          v.TriggerTurns,
		LegalMoves:            legalMovesFor(v.legalBySeat, viewerID),
		// ADR 0122 §6.1: the flag for the same list, under the same rule.
		LegalMovesTruncated: legalTruncatedFor(v.legalTruncatedBySeat, viewerID),
		// #4765: the cut report's prompt cuts, under the same rule.
		LegalPromptCuts: legalPromptCutsFor(v.legalPromptCutsBySeat, viewerID),
		// ADR 0105: the digest of the same list, under the same rule.
		LegalActions: legalActionsFor(v.legalActionsBySeat, viewerID),
		// ADR 0167 §7: the digests of the turns the viewer plays, under
		// the same rule.
		ControlledLegalActions: controlledLegalActionsFor(v.controlledLegalActionsBySeat, viewerID),
		// S31 sub-PR 0: the public log rides the same isKnower closure
		// as every zone above it. Not a parallel visibility model —
		// literally the same predicate, applied to the card each entry
		// names.
		Log: autoAnswerKeysFor(redactLogForViewer(v.Log, isKnower), v.Seats, viewerID),
		// S22: the reveal window is the one field here that is NOT
		// projected through isKnower, and the omission is the feature.
		// A reveal is public by construction — every seat saw the same
		// cards at the same moment — so there is no per-viewer answer
		// to give. There is also nothing left to redact: the entries
		// carry printed identity and no instance ID, so the handle
		// that filterPendingChoices has to drop and redactLogForViewer
		// has to reason about does not exist on this type.
		Reveals: v.Reveals,
		// #628: public, and identical for every seat — see the field
		// comment. Nothing in it names a card in a hidden zone.
		LoopNotice: v.LoopNotice,
		// ADR 0193: public, and identical for every seat.
		LoopRecording: v.LoopRecording,
		// ADR 0253: public, and identical for every seat.
		LoopCycle: v.LoopCycle,
		// ADR 0166: public, and identical for every seat: who is making
		// whose decisions. What it lets the controller see is applied
		// through isKnower above.
		PlayerControls: v.PlayerControls,
		// ADR 0167 §8: public, and identical for every seat. It grants
		// no visibility.
		ScheduledPlayerControls: v.ScheduledPlayerControls,
		// #4154: public, and identical for every seat. They grant no
		// visibility.
		DeclarationControls: v.DeclarationControls,
		AttackHandoff:       v.AttackHandoff,
		// ADR 0057: public, and identical for every seat. The source
		// name was resolved from public zones only.
		Outcome: v.Outcome,
	}
}

// legalMovesFor picks the viewer's own move list out of the per-seat
// enumeration and drops every other seat's.
//
// The empty viewerID — admin, replay reader — and SpectatorViewerID
// get nothing, which is the one place this parts company with the rest
// of FilterViewFor's "empty means see everything" convention. A move
// list is not a view of the board, it is a view of what a specific
// player is holding: "cast Lightning Bolt targeting Kess" names a
// card in a hand. There is no seat whose moves an unseated viewer is
// entitled to, so there is nothing to hand back.
func legalMovesFor(bySeat map[string][]LegalMoveView, viewerID string) []LegalMoveView {
	if viewerID == "" || viewerID == SpectatorViewerID || len(bySeat) == 0 {
		return nil
	}
	return bySeat[viewerID]
}

// legalTruncatedFor picks the viewer's own truncation flag under
// legalMovesFor's rule.
func legalTruncatedFor(bySeat map[string]bool, viewerID string) bool {
	if viewerID == "" || viewerID == SpectatorViewerID {
		return false
	}
	return bySeat[viewerID]
}

// hasTriggerRows reports whether any trigger-order option carries a row.
func hasTriggerRows(opts []ReplacementOptionView) bool {
	for _, o := range opts {
		if o.Row != 0 {
			return true
		}
	}
	return false
}

// filterPendingChoices projects each choice's Options through the
// viewer's knower filter. Unknown cards come back redacted (backs)
// so an opponent browsing the wire can't peek at a Thoughtseize-
// revealed hand.
//
// A "search_library" prompt goes further and drops its Options for
// anyone but the chooser. Redaction alone would still ship one card
// back per match, which tells the table how many Islands are left in
// a library mid-fetch — a number CR 400.2 does not entitle them to.
// Spectators and admins (empty viewerID) are held to the same rule
// here rather than being handed the whole match set.
//
// Every OTHER kind takes the same medicine one card at a time: an
// option the viewer does not know is dropped from a non-chooser's
// copy rather than redacted into an anonymous back. Redaction zeroes
// the printed characteristics and keeps the instance ID, which is the
// right trade for a card sitting in a public zone — the ID is already
// on that viewer's wire, so withholding it would be theatre — and the
// wrong one here, because these options come out of HIDDEN zones that
// FilterViewFor strips for exactly this viewer a few lines above.
//
// The concrete leak this closes: scry, surveil and "look at the top
// N" inline the chooser's top library cards as Options, and the zone
// projection had already removed every trace of that library from an
// opponent's frame. Shipping the same cards back as N stable UUIDs
// hands the table a handle on specific cards in a hidden zone that it
// can correlate the moment one of them is cast — the same "the
// instance ID alone is the leak" argument S31 sub-PR 0 settled for
// the public log, pointed the other way. Thoughtseize is the same
// shape: the caster is entitled to the hand it revealed, the two
// seats watching are not.
//
// The chooser always keeps their whole list, known or not. They are
// the one being asked to pick, and a coercive discard that revealed
// nothing is still answered by choosing one of the backs.
func filterPendingChoices(src []PendingChoiceView, isKnower func(CardView) bool, viewerID string) []PendingChoiceView {
	if len(src) == 0 {
		return nil
	}
	out := make([]PendingChoiceView, len(src))
	for i, c := range src {
		out[i] = c
		// #7552: a hidden attacker is shown to its chooser alone, who
		// has seen the card.
		out[i].privateSubject = nil
		if s := c.privateSubject; s != nil && c.Chooser == viewerID && isKnower(*s) {
			known := redactCardForViewer(*s, true)
			out[i].Subject = &known
		}
		// ADR 0180: a secret vote's ballots go back to their own voter
		// and to nobody else — not another seat, not a spectator, not
		// the admin's omniscient view.
		if v := c.CouncilVote; v != nil && v.Secret {
			out[i].CouncilVote = secretCouncilVoteFor(v, viewerID)
		}
		// ADR 0127 §8: the standing-answer fields are the chooser's.
		if c.Chooser != viewerID {
			out[i].AutoAnswerKey = ""
			out[i].AutoAnswerCard = ""
			out[i].AutoAnswerPrompt = ""
			out[i].AskedByHand = ""
			// ADR 0018's eighth amendment: and so are the remembered
			// order and the rows a trigger order is grouped by.
			out[i].TriggerOrderRemembered = false
			if hasTriggerRows(c.TriggerOptions) {
				opts := make([]ReplacementOptionView, len(c.TriggerOptions))
				for j, o := range c.TriggerOptions {
					o.Row = 0
					opts[j] = o
				}
				out[i].TriggerOptions = opts
			}
			// #7555: a card put onto the battlefield from a library or a
			// hand is still there while its order prompt is open, so a row
			// about its own effect is the chooser's to read.
			if slices.ContainsFunc(c.ReplacementOptions, func(o ReplacementOptionView) bool { return o.hidden }) {
				opts := slices.Clone(c.ReplacementOptions)
				for j := range opts {
					if opts[j].hidden {
						opts[j].Label = hiddenReplacementLabel
						opts[j].SourceCardID = ""
					}
				}
				out[i].ReplacementOptions = opts
			}
			// #3817: so is the trigger's card identity, which names the
			// card behind a prompt only its chooser answers.
			out[i].SharedTargetKey = ""
			// #4674: and a mode_pick's bullets, whose legal targets are
			// the chooser's answer (#1172).
			out[i].ModeBullets = nil
			// S11-15: a guess's answer, shown to a chooser who chooses
			// the outcome, is theirs alone (it names a hidden choice).
			out[i].GuessShown = ""
		}
		// ADR 0198: a collection pick is the chooser's. Nothing in it is
		// hidden information (it is the card database), but what a player
		// is shown while deciding is theirs, as a search's candidates are.
		if c.Kind == string(game.PendingChoiceOutsideCollection) && c.Chooser != viewerID {
			out[i].CollectionOptions = nil
			out[i].ChooseMin = 0
			out[i].ChooseMax = 0
			out[i].ChooseDestination = ""
			out[i].DeclineDraws = 0
			out[i].DistinctNames = false
			continue
		}
		// S9-13: what a scrying player may cast is theirs alone.
		if c.Chooser != viewerID {
			out[i].ScryCastable = nil
		}
		if c.Kind == string(game.PendingChoiceSearchLibrary) && c.Chooser != viewerID {
			out[i].Options = nil
			out[i].SearchMax = 0
			out[i].SearchMin = 0
			out[i].SearchGraveyard = nil
			out[i].SearchHand = nil
			out[i].SearchAllZones = false
			out[i].SearchZonesPending = false
			out[i].SearchOtherZone = ""
			out[i].SearchLibrarySkipped = false
			out[i].SearchOptional = false
			out[i].SearchUndecided = false
			out[i].SearchCastable = nil
			out[i].SearchActivatable = nil
			continue
		}
		// ADR 0133: an opening-hand action's question names a card in the
		// chooser's hand. Everyone else is told who the game is waiting on
		// and nothing about what is in that hand.
		if c.PrivateText && c.Chooser != viewerID {
			out[i].Source = ""
			out[i].Reason = "Deciding on an opening-hand action"
			// ADR 0227: a hidden agenda's name is the other private
			// prompt before the game begins.
			if c.Kind == string(game.PendingChoiceCardName) {
				out[i].Reason = "Secretly choosing a hidden agenda name"
				out[i].NameOptions = nil
			}
			// #3801: a may_cast over a card only the chooser has looked
			// at (the top of a library). The card's id is a handle on a
			// hidden-zone card, so it goes too.
			if c.Kind == string(game.PendingChoiceMayCast) {
				out[i].Reason = "Deciding whether to play the card they looked at"
				out[i].MayCastCard = ""
			}
			// #7776: miracle's "you may reveal this card as you draw it"
			// names the card still in their hand.
			if c.Kind == string(game.PendingChoiceTriggerPrompt) {
				out[i].Reason = "Deciding whether to reveal the card they drew"
			}
			out[i].AcceptLabel = ""
			out[i].DeclineLabel = ""
			// #4301: a private choose_cards pick (the London mulligan's
			// bottom pick, ADR 0168) is a pick over the chooser's hand: its
			// candidates and bounds go with its words, as a choose_cards
			// pick's do below. This branch continues before that one, so
			// the cards were reaching every seat.
			if c.Kind == string(game.PendingChoiceChooseCards) {
				out[i].Options = nil
				out[i].ChooseMin = 0
				out[i].ChooseMax = 0
				out[i].ChooseDestination = ""
				out[i].DeclineDraws = 0
				out[i].ChooseSuggested = nil
				out[i].DistinctNames = false
			}
			continue
		}
		// choose_cards candidates are usually cards in a hand. The
		// knower filter below already strips the cards themselves, but
		// the BOUNDS would still say "2 of 3" about a hidden zone, so
		// they go too — a non-chooser learns that a choice is open and
		// who owes it, and nothing about its contents.
		// #1198's entry_reveal_from_hand is the same pool and the
		// same rule: the candidates are the revealer's own hand, and
		// the COUNT of the ones that match the land's clause is
		// itself information about it. Every seat sees that the
		// prompt is open and whose it is; what was actually revealed
		// reaches them afterwards as an EventRevealCards run.
		// ADR 0098's entry_discard_from_hand (Mox Diamond) is the same
		// pool, the same rule. entry_sacrifice is NOT here: its
		// candidates are permanents the whole table can see.
		if (c.Kind == string(game.PendingChoiceChooseCards) ||
			c.Kind == string(game.PendingChoiceEntryRevealFromHand) ||
			c.Kind == string(game.PendingChoiceEntryDiscardFromHand) ||
			// S82 GAP12: Werewhat's graveyard-or-hand exile names cards in
			// the chooser's hand too.
			c.Kind == string(game.PendingChoiceEntryExileFromGraveyardOrHand)) && c.Chooser != viewerID {
			out[i].Options = nil
			out[i].ChooseMin = 0
			out[i].ChooseMax = 0
			out[i].ChooseDestination = ""
			out[i].DeclineDraws = 0
			// ADR 0187 §2: a per-object offer leg's suggested set is
			// the chooser's own answer to make, so it goes with the
			// rest of the pick. The offer and the earlier choices
			// stay: they are the table's public record (CR 101.4b).
			out[i].ChooseSuggested = nil
			// #4962: so does a sideboard pick's "different names".
			out[i].DistinctNames = false
			continue
		}
		// ADR 0108 §5: a pay-unless discard's options are the chooser's
		// hand, as instance IDs — the correlation handle PR #513 is
		// about. Only the chooser gets them; every seat still sees what
		// the payment is and how many cards it takes. A sacrifice's
		// options are public permanents and go to everyone.
		// #6187: so is a hand-to-library payment's.
		if c.PayCards != nil && (c.PayCards.Action == string(game.PayActionDiscard) || c.PayCards.Action == string(game.PayActionHandToLibraryTop)) && c.Chooser != viewerID {
			pc := *c.PayCards
			pc.Options = []string{}
			out[i].PayCards = &pc
		}
		// ADR 0187 §5: the same for a discard branch of an either
		// payment. Copied before it is changed, as PayCards is.
		if len(c.PayEither) > 0 && c.Chooser != viewerID {
			branches := append([]PayOptionView(nil), c.PayEither...)
			for k := range branches {
				if branches[k].Action == string(game.PayActionDiscard) {
					branches[k].Options = nil
				}
			}
			out[i].PayEither = branches
		}
		if len(c.Options) > 0 {
			out[i].Options = redactChoiceCards(c, c.Options, isKnower, viewerID)
		}
		// ADR 0116 §7: Eligible is a list of the same cards' IDs, so it
		// follows Options — an ID whose card the redaction dropped for
		// this viewer is dropped here too.
		if len(c.Eligible) > 0 {
			out[i].Eligible = keepOptionIDs(c.Eligible, out[i].Options)
		}
		// #568: an option's pile rides the SAME pass. A second card
		// list on a prompt that the filter did not know about would
		// be raw identity on every seat's wire, which is the leak PR
		// #513 fixed pointed at a new field.
		if len(c.PickOptions) > 0 {
			opts := make([]PickOptionView, len(c.PickOptions))
			for j, opt := range c.PickOptions {
				opts[j] = opt
				opts[j].Cards = redactChoiceCards(c, opt.Cards, isKnower, viewerID)
			}
			out[i].PickOptions = opts
		}
	}
	return out
}

// secretCouncilVoteFor is a secret vote as `viewerID` may see it (ADR
// 0180): a copy carrying the viewer's own ballots and no one else's.
// The admin ("") and a spectator are no voter, so they get none.
func secretCouncilVoteFor(v *CouncilVoteView, viewerID string) *CouncilVoteView {
	cp := *v
	cp.Ballots = nil
	cp.secretBallots = nil
	if viewerID != "" && viewerID != SpectatorViewerID {
		for _, b := range v.secretBallots {
			if b.Voter == viewerID {
				cp.Ballots = append(cp.Ballots, b)
			}
		}
	}
	return &cp
}

// keepOptionIDs is ids restricted to the instance IDs present in
// options, in ids' order. Never nil when ids is non-empty, so a viewer
// who kept no option gets an empty list rather than "every option".
func keepOptionIDs(ids []string, options []CardView) []string {
	present := make(map[string]bool, len(options))
	for _, o := range options {
		present[o.InstanceID] = true
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if present[id] {
			out = append(out, id)
		}
	}
	return out
}

// redactChoiceCards is THE answer to "which of a prompt's cards may
// this viewer see", and the only place it is answered: every card
// list on a PendingChoiceView — Options and each option's pile —
// goes through it.
//
// Two rules, and the second is what #568 added.
//
//  1. A viewer who is not a knower of a card does not get it. Not a
//     back either: the card is DROPPED, because these lists come out
//     of hidden zones that FilterViewFor strips for this same viewer
//     a few lines up, and shipping N stable instance IDs back hands
//     the table a handle it can correlate the moment one of them is
//     cast. Redaction-to-a-back is the right trade for a card in a
//     public zone and the wrong one here (PR #513).
//
//  2. The CHOOSER keeps their whole list — unknown cards included, as
//     answerable backs — when the pool is their OWN material, or when
//     it is another player's HAND. A hand's SIZE is public (CR 400.2),
//     so handing the chooser N anonymous backs out of one tells them
//     nothing the rest of the table does not already have, and a
//     coercive discard that revealed nothing still has to be
//     answerable by picking one of them (#513's own conclusion, and
//     TestChooserKeepsUnknownOptions).
//
//     A pool that is neither is different, and that difference is
//     #568. Fact or Fiction asks an opponent to separate five cards
//     off the top of your LIBRARY, whose depth and contents nobody
//     else is entitled to; the only thing that lets that opponent look
//     is that the card revealed them first (#549). Cards they were not
//     made a knower of are dropped from their copy too — no backs, so
//     not even the instance IDs, which are the correlation handle PR
//     #513 was about.
//
// Rule 2 is therefore also a contract on the effect: a prompt
// addressed to a seat over another seat's non-hand cards must reveal
// them, or its chooser is handed an empty list. That is the right
// failure — an engine that leaked the library instead would be the
// bug, and the cards a card like this asks about are public by
// construction.
//
// discard_from_hand is named explicitly because its pool IS a hand,
// definitionally: the kind means "pick from FromPlayer's hand", and
// viewOfPendingChoices inlines exactly that zone. Thoughtseize is
// unaffected for a second reason as well — QueueDiscardFromRevealedHand
// reveals the hand to every seat first (ADR 0116, CR 701.20a), so
// nothing is a back to begin with, for the chooser or anyone else.
func redactChoiceCards(c PendingChoiceView, cards []CardView, isKnower func(CardView) bool, viewerID string) []CardView {
	if len(cards) == 0 {
		return nil
	}
	// The pool is the chooser's own when the named seat IS the chooser.
	// A prompt that names no seat carries the zero UUID on the wire, not
	// "" (viewOfPendingChoices formats c.FromPlayer as is), so both
	// spellings mean "no source player" (#4148). That says nothing about
	// whose cards the candidates are, so it is settled card by card
	// below: a sourceless prompt keeps an unknown candidate for its
	// chooser only when the chooser owns it. Nothing in a hidden zone
	// that belongs to another seat is ever kept on the strength of a
	// missing FromPlayer.
	sourceless := noSourceSeat(c.FromPlayer)
	ownPool := c.FromPlayer == c.Chooser
	// #2115: revealed_hand_pick is the same pool, and was revealed the
	// same way; its graveyard candidates are public.
	handPool := c.Kind == string(game.PendingChoiceDiscardFromHand) ||
		c.Kind == string(game.PendingChoiceRevealedHandPick)
	// #4027: a copy_target's candidates are battlefield permanents, a
	// public zone whose cards are already on every viewer's wire (a
	// face-down one as a back). Dropping one the chooser is not a knower
	// of would leave it on the board and off the picker.
	publicPool := c.Kind == string(game.PendingChoiceCopyTarget)
	keepUnknown := c.Chooser == viewerID && (ownPool || handPool || publicPool)
	out := make([]CardView, 0, len(cards))
	for _, card := range cards {
		known := isKnower(card)
		if !known && !keepUnknown && !(sourceless && c.Chooser == viewerID && card.Owner == c.Chooser) {
			continue
		}
		out = append(out, redactCardForViewer(card, known))
	}
	return out
}

// noSourceSeat reports whether a PendingChoiceView.FromPlayer names no
// seat: the empty string, or the zero UUID a prompt with no source
// player formats to (#4148).
func noSourceSeat(s string) bool {
	return s == "" || s == uuid.Nil.String()
}

// redactZone returns a copy of `z` with every card projected through
// redactCardForViewer — known cards keep their characteristics with
// known_by_you=true; unknown cards get redacted characteristics with
// known_by_you=false. Always allocates a fresh non-nil slice so the
// JSON shape stays `[]` (not `null`) regardless of input.
func redactZone(z ZoneView, isKnower func(CardView) bool) ZoneView {
	out := ZoneView{
		Kind:  z.Kind,
		Owner: z.Owner,
		Count: z.Count,
		Cards: make([]CardView, len(z.Cards)),
	}
	for i, c := range z.Cards {
		out.Cards[i] = redactCardForViewer(c, isKnower(c))
	}
	return out
}

// redactOwnLibrary is redactZone for the viewer's own library, whose
// order they may not know (CR 401.2). A card keeps its instance ID
// through a shuffle, so placeholders sent in library order let the owner
// find every card they had already seen (a mulliganed hand, a tucked
// card) by its ID alone.
//
// A card the viewer knows keeps its real position: a scryed top card is
// still the last element. The unknown ones fill the other positions in
// instance-ID order, which says which cards are in the library and not
// where they are.
func redactOwnLibrary(z ZoneView, isKnower func(CardView) bool) ZoneView {
	out := ZoneView{
		Kind:  z.Kind,
		Owner: z.Owner,
		Count: z.Count,
		Cards: make([]CardView, len(z.Cards)),
	}
	// Indices, not cards: a CardView is several kilobytes to swap.
	slots := make([]int, 0, len(z.Cards))
	for i := range z.Cards {
		if isKnower(z.Cards[i]) {
			out.Cards[i] = redactCardForViewer(z.Cards[i], true)
			continue
		}
		slots = append(slots, i)
	}
	byID := slices.Clone(slots)
	slices.SortFunc(byID, func(a, b int) int {
		return cmp.Compare(z.Cards[a].InstanceID, z.Cards[b].InstanceID)
	})
	for n, slot := range slots {
		out.Cards[slot] = redactCardForViewer(z.Cards[byID[n]], false)
	}
	return out
}

// stampKnownBySeats sets KnownBySeats on the owner's own hand cards
// (#671) from the pre-redaction zone's knowers. out and src are
// index-aligned (redactZone preserves order). The owner is left out of
// the list: they know their own card, so listing them says nothing.
func stampKnownBySeats(out, src ZoneView, seatIDs []string, ownerID string) ZoneView {
	for i := range out.Cards {
		if i >= len(src.Cards) {
			break
		}
		var seats []string
		for _, id := range seatIDs {
			if id != ownerID && src.Cards[i].knowers[id] {
				seats = append(seats, id)
			}
		}
		out.Cards[i].KnownBySeats = seats
	}
	return out
}

// applyCastStampsFor promotes the announce-time cast stamps this
// viewer's own seat was offered into the exported fields, and drops
// everybody else's (#978, #1022, #1037).
//
// The exported fields arrive carrying the PUBLIC half of the zone
// owner's answer — the prices a cast out of this pile may claim, the
// modes, the clause that refuses it, all of it printed on a card in a
// public zone (castStamps.applyPublicTo) — and a seat with an answer
// of its own overwrites the lot wholesale. A seat with none keeps the
// public half, which is what a bystander is entitled to see: the card,
// its printed price list, the public `exile_play`, and no cast
// surface.
//
// `castable_here`, `legal_targets` and `clauses` are never in that
// public half (#1055). All three answer "what may YOU announce", the
// first one in its very name, and one seat's answer shipped to the
// whole table is the surface #891 is about. Nor are the legal sets
// nested inside `modes` and `alternative_costs`, whose parents DO stay
// public (#1172) — the promotion below is one assignment of the whole
// CastSurfaceView, so a seat with an answer of its own gets the nested
// lists back with the top-level ones and nobody else gets either.
//
// The empty viewerID — spectator, admin, replay reader — gets nothing
// private, for the reason legalMovesFor gives: a legal target set is
// not a view of the board, it is a view of what one specific player
// may announce, and there is no seat whose answer an unseated viewer
// is entitled to.
//
// Only for a KNOWER. The stamps name the card as loudly as its mana
// cost does — "this spell chooses two of three modes" — and
// redactCardForViewer has just cleared them off a card this viewer
// cannot read; promoting a private set over the top would hand them
// straight back. A holder who cannot see the card has no cast to
// announce anyway: the engine's own predicates (CR 401.5's look, a
// foretold card's owner) are what put them in the map.
//
// The map is cleared on the way out exactly as `knowers` is, so
// repeated FilterViewFor calls stay stable.
//
// `playingFor` are the seats whose whole turn the viewer is playing
// (ADR 0167 §9, CR 723.5): a card the viewer has no answer of their own
// for takes the first of those seats' answers instead, so the
// controller can announce the controlled player's spells with that
// player's targets and prices. The viewer is a knower of every card
// those seats know (CR 723.4), so the knower rule still holds.
func applyCastStampsFor(z ZoneView, viewerID string, playingFor ...string) ZoneView {
	for i := range z.Cards {
		c := &z.Cards[i]
		mine := viewerID != "" && c.KnownByYou
		if c.castOffers != nil {
			stamps, ok := offerFor(c.castOffers, viewerID, playingFor)
			c.castOffers = nil
			if ok && mine {
				stamps.applyTo(c)
			}
		}
		applyFaceCastStampsFor(c, viewerID, mine, playingFor)
	}
	return z
}

// promoteCompanionCastFor hands a companion's Old Companion cast stamp
// (stampCompanionCasts) to the viewer it was filed for, and drops it for
// everyone else (S10-03).
func promoteCompanionCastFor(c *CardView, viewerID string, playingFor []string) {
	if c.castOffers == nil {
		return
	}
	stamps, ok := offerFor(c.castOffers, viewerID, playingFor)
	c.castOffers = nil
	if ok && viewerID != "" {
		stamps.applyTo(c)
	}
}

// offerFor picks a per-seat answer out of `offers`: the viewer's own,
// else the first seat in `playingFor` that has one (ADR 0167 §9).
func offerFor[T any](offers map[string]T, viewerID string, playingFor []string) (T, bool) {
	if v, ok := offers[viewerID]; ok {
		return v, true
	}
	for _, id := range playingFor {
		if v, ok := offers[id]; ok {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// applyAbilityOffersFor hands a battlefield permanent's CONTROLLER
// their own ability rows — the ones carrying the cost options read out
// of their hand — and leaves every other viewer the public rows
// already on the card (#1369).
//
// applyCastStampsFor's rules, one zone over: the empty viewerID
// (spectator, admin, replay reader) gets nothing private, because
// "the creature cards in this hand" is not a view of the board and no
// seat's hand is an unseated viewer's to count; and only a KNOWER is
// promoted, so a face-down permanent whose rows redactCardForViewer
// has just cleared is not handed them back. The controller of a
// face-down permanent is always one (CR 708.5).
//
// Two slice-header assignments on this viewer's copy of the card and
// nothing written through them, so the unfiltered view and every other
// viewer's frame are untouched. The map is cleared on the way out, as
// castOffers is, so repeated FilterViewFor calls stay stable.
//
// `playingFor` is applyCastStampsFor's (ADR 0167 §9): the controller of
// a whole turn gets the controlled player's rows for their permanents.
func applyAbilityOffersFor(z ZoneView, viewerID string, playingFor ...string) ZoneView {
	for i := range z.Cards {
		c := &z.Cards[i]
		if c.abilityOffers == nil {
			continue
		}
		rows, ok := offerFor(c.abilityOffers, viewerID, playingFor)
		c.abilityOffers = nil
		if ok && viewerID != "" && c.KnownByYou {
			c.ActivatedAbilities = rows.ActivatedAbilities
			c.ManaAbilities = rows.ManaAbilities
		}
	}
	return z
}

// applyFaceCastStampsFor is applyCastStampsFor's per-face half (#992):
// the same promotion, over the blocks CardFaceView carries for the
// halves the card is not showing.
//
// It COPIES the face slice before touching it, and that is the whole
// reason this is a function rather than four lines inside the loop
// above. redactCardForViewer copies the CardView by value, so nilling
// the card's own `castOffers` map pointer is local to this viewer's
// frame — but `Faces` is a slice header, and every viewer's copy
// shares one backing array with the unfiltered GameView. Writing one
// seat's answer into it in place would hand that answer to every
// later FilterViewFor call, which is the bug this whole pass is
// about, arriving through the back door.
//
// One allocation per multi-face card per viewer, and none at all for
// a single-faced card or one whose faces carry no stamps.
func applyFaceCastStampsFor(c *CardView, viewerID string, mine bool, playingFor []string) {
	// ADR 0103: the fused block is one more face, promoted the same
	// way off a copy of the pointer.
	if c.Fused != nil && c.Fused.castOffers != nil {
		f := *c.Fused
		stamps, ok := offerFor(f.castOffers, viewerID, playingFor)
		f.castOffers = nil
		if ok && mine {
			stamps.applyToFace(&f)
		}
		c.Fused = &f
	}
	stamped := false
	for i := range c.Faces {
		if c.Faces[i].castOffers != nil {
			stamped = true
			break
		}
	}
	if !stamped {
		return
	}
	faces := make([]CardFaceView, len(c.Faces))
	copy(faces, c.Faces)
	for i := range faces {
		f := &faces[i]
		stamps, ok := offerFor(f.castOffers, viewerID, playingFor)
		f.castOffers = nil
		if ok && mine {
			stamps.applyToFace(f)
		}
	}
	c.Faces = faces
}

// stampExiledWith fills CardView.ExiledWith on the exile zone's cards. A
// face-down card's is cleared for a seat that may not look at it
// (redactCardForViewer). zone.Cards mirrors g.Exile.Cards by index. Caller
// holds g.mu.
func stampExiledWith(zone *ZoneView, g *game.Game) {
	if g.Exile == nil || g.Battlefield == nil || len(zone.Cards) != len(g.Exile.Cards) {
		return
	}
	for i := range g.Exile.Cards {
		c := &g.Exile.Cards[i]
		if c.ExiledWith.ID == uuid.Nil {
			continue
		}
		for j := range g.Battlefield.Cards {
			if b := &g.Battlefield.Cards[j]; b.InstanceID == c.ExiledWith.ID && b.ObjectEpoch == c.ExiledWith.Epoch {
				zone.Cards[i].ExiledWith = c.ExiledWith.ID.String()
				break
			}
		}
	}
}

// redactCardForViewer applies the S13.5 visibility rule to a single
// card. When `known` is true the card keeps every printed
// characteristic; when false, every field derived from the card's
// identity zeroes out — name, type line, costs, faces, abilities,
// catalog flags — so the wire doesn't leak identity.
// face_down_view_test.go pins the survivors as an allowlist. The unexported `knowers` map is always
// cleared on the output so repeated FilterViewFor calls stay
// idempotent.
func redactCardForViewer(c CardView, known bool) CardView {
	out := c
	out.knowers = nil
	out.lookers = nil
	out.KnownByYou = known
	// #8172: promoted afterwards, for the controller alone, never
	// trusted from the input; and nothing to promote for a non-knower.
	out.FaceUp = nil
	if !known {
		out.faceUp = nil
	}
	// #671: stamped afterwards, on the owner's own hand only, never
	// trusted from the input.
	out.KnownBySeats = nil
	// #9263: stamped afterwards by keepKnownTopInLibraryZone, on an
	// opponent's visible library top only, never trusted from the input.
	out.LibraryTop = false
	// `castOffers` deliberately SURVIVES this function, unlike
	// `knowers`: applyCastStampsFor runs immediately after the zone
	// projection and needs the map to hand this viewer their own cast
	// stamps. It reads the `KnownByYou` set just above before it
	// promotes anything, so a non-knower gets the redaction below and
	// keeps it; and it clears the map itself, so nothing unexported
	// leaves FilterViewFor either way.
	// ADR 0069 decision 6: "may this viewer look at the face" is the
	// rules permission, computed here beside known_by_you and never
	// carried in from the input. A face-down object's knowers are set
	// to the CR 406.3a / CR 702.143d / CR 708.5 answer as it enters
	// the state, so being a knower of a face-down card IS being
	// allowed to look at it.
	out.FaceVisible = c.FaceDown && known
	if known {
		return out
	}
	out.Name = ""
	out.TypeLine = ""
	out.Colors = nil
	out.ScryfallID = ""
	out.Power = 0
	out.NegativePower = 0
	out.Toughness = 0
	out.StartingLoyalty = 0
	out.Counters = nil
	out.IsCommander = false
	out.IsCompanion = false
	out.IsSignatureSpell = false
	out.SignatureFor = ""
	out.SignatureForName = ""
	out.AttractionLights = nil
	out.Sprocket = 0
	out.Stickers = nil
	out.ManaCost = ""
	out.Abilities = nil
	// #3898: a block refusal's sentence names the card, and a minimum
	// block count comes from its abilities. Neither is stamped on a
	// face-down permanent; this keeps any other unknown card clear too.
	out.BlockRefusals = nil
	out.MinBlockers = 0
	out.CantBlockAlone = false
	// #6190: a cost to attack or block is the card's own printed clause
	// ("unless you sacrifice a land"), so it names the card as loudly as
	// its ability list does. The stamp pass skips a face-down permanent
	// anyway; this keeps any other unknown card clear too.
	out.AttackCost = nil
	out.BlockCost = nil
	// ADR 0109 §10: "its haste came from riot" says the card has riot,
	// which names it as loudly as the ability list does.
	out.RiotHaste = false
	// #662: the parsed half of Abilities. "Protection from Demons"
	// names a card as loudly as the raw token does, and clearing one
	// without the other would put the leak back.
	out.Protection = nil
	// S22: an alternative cost names the card as loudly as its mana
	// cost does — "Overload {6}{U}" on a face-down card would give
	// away the Cyclonic Rift.
	out.AlternativeCosts = nil
	// #6639: and so does a printed flashback cost.
	out.FlashbackCost = ""
	out.FlashbackLife = 0
	out.CantBeCountered = false // #9047
	out.JumpStartCost = ""
	out.RetraceCost = ""
	// #6900: a printed dredge names the card too.
	out.Dredge = 0
	// #1012: and "this one cannot be cast for the cost in its corner"
	// says the card prints a zone-bound price, which is the same leak
	// one step removed.
	out.AlternativeCostRequired = false
	// #1686: cleared with it, for the same reason — every field of the
	// announce surface goes with a face-down card's identity, whether
	// or not this particular one is timing-shaped rather than
	// cost-shaped.
	out.PrintedCostTimingClosed = false
	out.OpensFlashRequired = false
	// ADR 0073: "Kicker {4}" names the card as loudly as an overload
	// cost does, and CR 708.2 leaves a face-down object with no text
	// to offer it from.
	out.OptionalCosts = nil
	// #978: the rest of the announce-time cast surface, for the same
	// reason. Before the exile pass these only ever landed on a card
	// in a zone this filter drops wholesale, so nothing cleared them;
	// a face-down foretold card in exile is a card in a SHARED zone
	// that carries them, and "this spell chooses two of three modes"
	// names a card.
	out.Modes = nil
	out.AdditionalCost = nil
	out.LegalTargets = nil
	out.CastCreatureTypes = nil
	out.ReductionColors = nil
	out.Clauses = nil
	out.CantCast = ""
	out.TapCost = nil
	// ADR 0100: "delve" names the card as loudly as its mana cost.
	out.Delve = nil
	// S82 GAP12: and so does a loyalty-as-mana grant.
	out.LoyaltyPay = nil
	out.LandingAbilities = nil
	// #9608: a face-down permanent grants nothing to lose (CR 708.2).
	out.HostLostGrants = false
	// ADR 0150: and so does "assist".
	out.Assist = nil
	// ADR 0202: an offer to splice onto it says it is an Arcane spell.
	out.SpliceOffers = nil
	// #916: derived from the mana cost, which is cleared above, so
	// it goes with it — "two Phyrexian symbols" on a face-down card
	// would name Dismember out loud.
	out.PhyrexianSymbols = 0
	out.PhyrexianGranted = 0
	// #746: a quoted cost clause names the card like its mana cost.
	out.TargetCostNotes = nil
	// S29: "castable from where it sits" is only ever set on cards
	// whose text grants an extra cast zone, so it partitions the
	// card the same weak way `unimplemented` does. Cleared with the
	// rest of the cost surface.
	out.CastableHere = false
	out.ExiledWith = "" // #6665: for the seats that may look at it
	out.ClosesOnPass = false
	// #1389: a foretold card's price is its foretell cost, which names
	// the card as loudly as its mana cost does.
	out.CastPrices = nil
	// #2581: a printed X ceiling says the card has {X} and what it
	// counts, which names it as loudly as its text.
	out.XMax = nil
	// #5458: and so does a defined X's value list.
	out.XValues = nil
	// #2167: the types a card could spend are its card types.
	out.PermissionTypes = nil
	// ADR 0073 §7: "Cast this spell only if you control a legendary
	// creature or planeswalker" says the card is a legendary sorcery,
	// which is more than its mana cost gives away. CR 708.2 also
	// leaves a face-down object with no text for such a clause to be
	// printed in.
	out.CantCast = ""
	// Weak evidence of identity, but evidence: it partitions the
	// card into "prints rules we don't run" or not. Cleared for the
	// same reason as the cost fields above rather than because
	// anyone could read much from it.
	out.Unimplemented = false
	out.OutOfScope = ""
	out.MayMakeManaUnautomated = false
	// ADR 0153: "put onto the battlefield when an opponent makes you
	// discard it" names a creature card as loudly as its text does.
	out.DiscardByOpponent = ""
	// ADR 0034: the face list names the card twice over — both
	// halves, their costs and their type lines. A face-down Sea Gate
	// Restoration that still shipped "Sea Gate, Reborn // Land" in
	// its faces array would be the loudest leak on the wire.
	out.Faces = nil
	out.Fused = nil
	out.Layout = ""
	out.ActiveFace = 0
	// ADR 0145: a melded permanent's cards and a meld card's back face
	// name the card as loudly as its faces do.
	out.MeldedFrom = nil
	out.MeldsInto = nil
	out.MergedFrom = nil
	out.Underneath = nil
	out.Combined = false
	// #95: everything below is read off the card's own text or type
	// line — the catalog entry, its abilities, its target prompt — and
	// so names it as surely as the fields above. A face-down Forest
	// that still shipped "Add {G}" in mana_abilities, or a face-down
	// catalog card that still shipped auto=true and target_mode, was
	// the leak: Necropotence's face-down exiles carried both, and so
	// did every card in the owner's own library.
	//
	// What survives is the game state around the card rather than the
	// card: instance id, owner, controller, tapped, damage, combat
	// declarations, goad, attachment and battlefield position.
	out.Auto = false
	out.TargetMode = ""
	out.ManaAbilities = nil
	// #9899: and the mana a hand card's grant would give out names it.
	out.GrantsMana = nil
	out.ActivatedAbilities = nil
	// ADR 0093: the granted-ability list goes with the rows it
	// describes. A grant is decided on the layered object, which for a
	// face-down permanent is the nameless 2/2, so it would rarely name
	// anything — but a grantor's "applies to" is a closure that can read
	// the card underneath, and "rarely" is not the bar this function
	// holds a field to.
	out.GrantedAbilities = nil
	out.TemporaryKeywords = nil
	out.TemporaryPower, out.TemporaryToughness = 0, 0
	out.CreatureThisTurnOnly = false
	out.CastsFromGraveyard = false
	out.GraveyardUses = 0
	out.LeavesGraveyard = false
	out.UnautomatedLenders = nil
	// ADR 0160: and so does where its text box came from.
	out.TextBoxFrom = ""
	out.TextChanges = nil
	// #2219: the tile's ability rows are read off the card's catalog
	// entry exactly as the ability lists above are, and "Draw a card"
	// under a face-down card says which card it is.
	out.AbilityRows = nil
	// ADR 0126 §6: a declared purpose says what the card does, which
	// names it as surely as its ability rows ("draws two, loses two" is
	// Night's Whisper).
	out.Purpose = nil
	// #7214, ADR 0242: a declared anthem is read off the catalog entry
	// as the rows are, and "+1/+1 to other artifact creatures" names a
	// Chief of the Foundry.
	out.Anthems = nil
	// #7498: and so is a declared keyword grant.
	out.KeywordGrants = nil
	// #7550: and a "can't be blocked by" rule, which can be the card's own.
	out.CantBeBlockedBy = nil
	// #8392: and a blocker-side one.
	out.CantBlockAttackers = nil
	// #660: a hand ability quotes the card's text as loudly as its
	// mana cost — "Cycling {3}" on an opponent's face-down hand card
	// would name the Triome. It is also the only ability list on the
	// wire that is not public information in the first place.
	out.ZoneAbilities = nil
	// #1228: and the mana rows beside them. "Exile this card from
	// your hand: Add {R}" names Simian Spirit Guide as surely as
	// "Cycling {3}" names a Triome.
	out.ZoneManaAbilities = nil
	// #658 / #659: "Foretell {1}{U}" and "Suspend 4—{U}" quote the
	// card exactly as a hand ability does, and are hidden for the
	// same reason.
	out.SpecialActions = nil
	out.Restrictions = nil
	out.AttackTargetRestrictions = nil
	// #10268: Teferi, Time Raveler's static names the card.
	out.ShutsOpponentsInstants = false
	out.ExilePlay = nil
	// The hand / command / graveyard stamps are only meaningful to a
	// player who can read the card, and each one quotes it: a mode
	// prompt, an additional-cost label, a target clause's bounds.
	out.LegalTargets = nil
	out.CastCreatureTypes = nil
	// S9-12: the colours of the card's cost a reduction may take off.
	out.ReductionColors = nil
	// #764: the per-clause legal sets name the card as loudly as the
	// single one does — "target creature you control, then target
	// creature or planeswalker you don't control" is the card.
	out.Clauses = nil
	out.Modes = nil
	out.AdditionalCost = nil
	// Type-derived bits. Sickness says "creature without haste",
	// loyalty says "planeswalker", defense and a protector say
	// "battle". Defense is also just the defense counter, and the
	// counters map is already gone.
	out.SummoningSick = false
	out.ActivatesAsThoughHaste = false
	// ADR 0108 §5: "echo due" says the card has echo.
	out.EchoDue = false
	out.LoyaltyActivated = false
	out.Defense = 0
	out.ProtectorPlayer = ""
	// ADR 0071: a level says "Class" and a solved flag says "Case",
	// each as loudly as loyalty says "planeswalker" — and CR 708.2
	// gives a face-down permanent no subtypes at all, so it is
	// neither. Cleared with the rest of the type-derived bits.
	out.ClassLevel = 0
	out.StationMax = 0
	out.Solved = false
	out.Doors = nil
	// ADR 0071 amendment (#1321): a face-down permanent (CR 708.2)
	// prints none of its own abilities, so it cannot have harnessed
	// one on.
	out.Harnessed = false
	// #1700: cleared with the other designations rather than trusted
	// to be false — only a permanent with a monstrosity ability can
	// become monstrous, so the badge would hint at the hidden card.
	out.Monstrous = false
	// #2049: and renowned, for the same reason — only a creature with
	// renown becomes renowned, so the badge would hint at the card.
	out.Renowned = false
	// #2695: cleared with the other designations rather than trusted to
	// be false — a face-down permanent is not a Mount (CR 708.2).
	out.Saddled = false
	out.CrewedBy = nil
	out.SaddledBy = nil
	// ADR 0090: a face-down permanent has no prepare spell (CR 708.2)
	// and cannot be prepared, but the field is cleared with the other
	// designations rather than trusted to be false.
	out.Prepared = false
	// #781: a chosen colour and a named tribe are PUBLIC on a card the
	// viewer can see — that is the whole point of the fields — but
	// they are read off the card's own text, so they name it exactly
	// as loudly as the ability lists above. "Elf" on a face-down
	// permanent is Cavern of Souls or Adaptive Automaton; "G" is
	// Coldsteel Heart. CR 708.2 also leaves a face-down permanent with
	// no such ability to have asked the question, so there is nothing
	// true left to say.
	out.ChosenColor = ""
	// S82 seam S11-04: the changed credit and symbol are facts of the
	// hidden printing (CR 708.2).
	out.PrintingOverride = nil
	out.NamedTribe = ""
	out.ChosenName = ""
	out.ChosenOption = ""
	out.ChosenNumber = 0
	out.ChosenPlayerID = ""
	out.Notes = nil
	out.StoredDice = nil
	out.CommanderColor = ""
	out.Intensity = nil
	// ADR 0083: a token's printed text is public on a token the
	// viewer can see, and a token is always known to every seat
	// (mintTokenLocked adds every seat as a knower), so in practice
	// this line never fires. It is here because the field is read off
	// the object's catalog entry exactly as mana_abilities is, and
	// "when this token dies, you gain 1 life" would name the object
	// as loudly as any of them if a hidden object ever carried one.
	out.TokenText = ""
	return stampFaceDownPublicBody(out, c)
}

// stampFaceDownPublicBody puts the CR 708.2 body back onto a card the
// redaction has just stripped, when that card is a FACE-DOWN PERMANENT
// (ADR 0069 decision 6).
//
// The redaction above clears name, type line, colours and P/T because
// on an ordinary hidden card those fields name it. On a face-down
// permanent they are not the card's — they are the projection the
// engine put in at layer 0, a 2/2 colourless creature with no name
// that identifies nothing and that CR 708.2 makes PUBLIC. Opponents
// have to see the 2/2 to block it, target it and count it.
//
// It re-stamps rather than widening `redactedCardKeys`, so the #646
// zone × viewer table stays exactly as strict as it is for every card
// that is not a face-down permanent, and this one case gets its own
// cells. Everything that names the card — scryfall_id (the art),
// mana_cost, faces, layout, oracle_id, auto, target_mode and the
// ability lists — is still gone, and CatalogKey suppression means most
// of it was never stamped.
//
// The restored fields are taken from `orig` — the view viewOfCard
// built — rather than re-derived, because viewOfCard already read them
// off the layer-0 projection and added the counter deltas the pip
// needs. game.FaceDownBody is consulted only for "is this a CR 708.2
// object", so there is still one definition of the 2/2 for the engine
// and the wire both.
//
// A LISTED body (CR 708.2, #1270) needs nothing here for the same
// reason: the listing is read at layer 0 too, so `orig` already
// carries "Artifact Creature — Cyberman" or "Land — Forest", and a
// listed body is exactly as public as the default one. The kind check
// is still the right gate — a listing only ever rides a permanent
// state (Card.SetFaceDownListed).
// IsFaceDownPermanent reports whether this view is a CR 708.2 object —
// a face-down permanent, which every viewer sees as a 2/2 colourless
// creature with no name (ADR 0069 decision 3), as opposed to a
// face-down card in exile, which has no characteristics at all.
//
// Exported for readers on this side of the wire — the bot's board
// evaluator and prompt renderer — so "is this the public 2/2" has one
// definition there too rather than a re-derivation per reader.
func (c CardView) IsFaceDownPermanent() bool {
	if !c.FaceDown {
		return false
	}
	_, ok := game.FaceDownBody(game.FaceDownKind(c.FaceDownKind))
	return ok
}

func stampFaceDownPublicBody(out, orig CardView) CardView {
	if !out.IsFaceDownPermanent() {
		// A face-down card in EXILE has no characteristics at all
		// (CR 406.3a) and gets nothing back — it is not a permanent,
		// and its real characteristics are exactly what must not
		// reach a non-knower.
		return out
	}
	// Name is "" on the projection, so restoring it is a no-op; it is
	// here to say that the empty name is the OBJECT's name (CR 708.2:
	// no name) and not a redaction.
	out.Name = orig.Name
	out.TypeLine = orig.TypeLine
	out.Colors = orig.Colors
	out.Power = orig.Power
	out.NegativePower = orig.NegativePower
	out.Toughness = orig.Toughness
	// nil today; disguise and cloak's ward is #95's (ADR 0069 §3).
	out.Abilities = orig.Abilities
	// Counters on a face-down permanent are public — they are what
	// makes the restored P/T add up, and a +1/+1 counter on a morph
	// is visible across the table.
	out.Counters = orig.Counters
	// "Creature without haste" is public and combat-relevant: an
	// opponent has to know whether the face-down 2/2 can attack this
	// turn. It says "creature", which is already on the type line.
	out.SummoningSick = orig.SummoningSick
	// And so is whether its controller may still tap it for an
	// ability: the permission comes from a face-up permanent.
	out.ActivatesAsThoughHaste = orig.ActivatesAsThoughHaste
	return out
}

// hideZoneContents returns a copy of z with Cards replaced by an empty
// (but non-nil) slice. Non-nil matters: json.Marshal of a nil []CardView
// is `null`, but every other zone on the wire is `[]`; clients would
// see a shape inconsistency across seats.
func hideZoneContents(z ZoneView) ZoneView {
	return ZoneView{
		Kind:  z.Kind,
		Owner: z.Owner,
		Count: z.Count,
		Cards: []CardView{},
	}
}

// libraryTopOnly is z with its cards cut to the last one, the top of a
// library, which is all keepKnownTopInLibraryZone ever keeps (#3615).
// Count is z's own. The slice is z's, so it is only read.
func libraryTopOnly(z ZoneView) ZoneView {
	if n := len(z.Cards); n > 1 {
		z.Cards = z.Cards[n-1:]
	}
	return z
}

// keepKnownTopInLibraryZone hides an opponent's library except for
// its top card, and even that only when the viewer is a knower of it
// (CR 401.5's "play with the top card of your library revealed").
//
// The narrower sibling of keepKnownInHandZone: that one keeps every
// revealed card in the zone, this one considers only the last element,
// which is the top. Count is preserved either way, so the client still
// renders the right number of backs.
//
// Input z is expected to have been projected through redactZone — we
// key off KnownByYou, which redactZone set.
func keepKnownTopInLibraryZone(z ZoneView) ZoneView {
	out := ZoneView{
		Kind:  z.Kind,
		Owner: z.Owner,
		Count: z.Count,
		Cards: []CardView{},
	}
	if n := len(z.Cards); n > 0 && z.Cards[n-1].libraryTop && z.Cards[n-1].KnownByYou {
		top := z.Cards[n-1]
		top.LibraryTop = true
		out.Cards = append(out.Cards, top)
	}
	return out
}

// keepKnownInHandZone drops cards the viewer isn't a knower of
// from an opponent's hand zone. Revealed cards (Thoughtseize
// reveal; scry-to-hand in future) survive; others are stripped
// from the Cards slice. Count is preserved so the client can
// still fan out the right number of face-down backs for the
// unrevealed remainder.
//
// Input z is expected to have already been projected through
// redactZone — we key off KnownByYou, which redactZone set.
func keepKnownInHandZone(z ZoneView) ZoneView {
	out := ZoneView{
		Kind:  z.Kind,
		Owner: z.Owner,
		Count: z.Count,
		Cards: []CardView{},
	}
	// NO CAST-SURFACE FIELD LIST HERE, and that is the point (#1169).
	// This function drops the cards this viewer is not a knower of and
	// nothing else.
	//
	// It used to clear six announce fields by name — the narrowing
	// that keeps "the viewer's own hand" true for a revealed card,
	// because a hand is not a public zone the way a graveyard is —
	// and that was a second list of cast-surface fields in a second
	// place, which is precisely the drift castStamps was created to
	// end. The narrowing itself was right and is unchanged; it is
	// stamped now rather than un-stamped here, by
	// castStamps.publicIn, which is the one function that knows the
	// field list. A field added to CastSurfaceView tomorrow cannot
	// reach a knower's copy of somebody else's hand card by being
	// forgotten here, because there is nothing here to forget.
	//
	// (`legal_targets` and `clauses` went the same way one issue
	// earlier: since #1166 the hand is routed through
	// applyCastStampsFor like every other cast surface, so the
	// owner's answer to "what may YOU target" reaches the owner's
	// frame alone and is already gone by the time a knower's copy
	// gets here.)
	for _, c := range z.Cards {
		if c.KnownByYou {
			out.Cards = append(out.Cards, c)
		}
	}
	return out
}

// viewOfCard is viewOfCardPtr for a caller holding a card by value: the
// pickers that project a handful of looked-up cards, and the tests.
func viewOfCard(c game.Card) CardView { return viewOfCardPtr(&c) }

// viewOfCardPtr projects one card. It takes a pointer and reads through
// pointer twins (game/card_ptr_reads.go) because Card is over a
// kilobyte: a by-value parameter plus the ten by-value helpers it used
// to call copied it eleven times per card per frame (#2113, ~4.5% of a
// bot table's CPU). Nothing here writes to the card.
func viewOfCardPtr(c *game.Card) CardView { return viewOfCardPtrIDs(c, nil) }

// idStrings memoizes the canonical strings of the few UUIDs that recur
// on every card of a frame: the seats, which are each card's owner,
// its controller and the keys of its knower set (#3823). Formatting
// them afresh was three to six 48-byte allocations per card per frame.
// A string is immutable, so every CardView may share one. A nil memo
// formats every ID, which is what a caller with no frame gets.
type idStrings struct {
	ids  []uuid.UUID
	strs []string
}

// idStringsMax bounds the memo: a linear scan stays cheaper than a map
// for the seats of a table, and an ID that is not a seat (a card whose
// owner left the table, a test fixture) is formatted, not remembered.
const idStringsMax = 8

func newIDStrings(seats []*game.Player) *idStrings {
	m := &idStrings{
		ids:  make([]uuid.UUID, 0, idStringsMax),
		strs: make([]string, 0, idStringsMax),
	}
	for _, p := range seats {
		if p != nil && len(m.ids) < idStringsMax {
			m.ids = append(m.ids, p.ID)
			m.strs = append(m.strs, p.ID.String())
		}
	}
	return m
}

// of returns id.String(), out of the memo when id is a seat.
func (m *idStrings) of(id uuid.UUID) string {
	if m != nil {
		for i, known := range m.ids {
			if known == id {
				return m.strs[i]
			}
		}
	}
	return id.String()
}

// viewOfCardPtrIDs is viewOfCardPtr with the frame's seat-ID memo.
func viewOfCardPtrIDs(c *game.Card, ids *idStrings) CardView {
	var counters map[string]int
	if len(c.Counters) > 0 {
		counters = make(map[string]int, len(c.Counters))
		for k, v := range c.Counters {
			counters[k] = v
		}
	}
	var knowers map[string]bool
	if len(c.KnownBy) > 0 {
		knowers = make(map[string]bool, len(c.KnownBy))
		for k := range c.KnownBy {
			knowers[ids.of(k)] = true
		}
	}
	// S16 sub-PR 1: read post-layer characteristics off Card.Effective()
	// rather than the raw printed fields. Sub-PR 4 makes TypeLine
	// effective-aware too — Mycosynth Lattice's Layer-4 type-add
	// inserts into Effective().Types and the wire string is rebuilt
	// from the layered type fields. Cards with no static type
	// changes (the vast majority) reproduce the printed type-line
	// byte-for-byte via the parser round-trip.
	eff := game.EffectiveOf(c)
	// One read for all three P/T fields below (#1498).
	power, powerForComparison, toughness := game.PowerToughnessFrom(c, eff)
	// Built once: the wire's type line, and the planeswalker test the
	// starting loyalty reads (#7065, perf4).
	typeLine := effectiveTypeLine(c, eff)
	view := CardView{
		InstanceID: c.InstanceID.String(),
		Name:       eff.Name,
		Owner:      ids.of(c.Owner),
		Controller: ids.of(c.Controller),
		ScryfallID: c.ScryfallID,
		IsToken:    game.IsTokenPtr(c),
		TokenCopy:  game.IsTokenPtr(c) && c.OracleID != "",
		TypeLine:   typeLine,
		Colors:     append([]string(nil), eff.Colors...),
		Protection: viewOfProtection(c),
		// S16 sub-PR 1 + hotfix: CardView.power / .toughness is the
		// COMBAT-RELEVANT value — effective P/T from the layer engine
		// PLUS the +1/+1 / -1/-1 counter delta. S13.2's CurrentPower /
		// CurrentToughness helpers encode this math so the SBA loop
		// and combat-damage path use the same value the client pip
		// renders. Prior code sent eff.Power / eff.Toughness only,
		// which missed counter deltas — the on-card P/T pip would
		// stay at printed even after +1/+1 counters landed.
		Power:         power,
		NegativePower: min(0, powerForComparison),
		Toughness:     toughness,
		Tapped:        c.Tapped,
		Counters:      counters,
		// #6595: printed loyalty, on a planeswalker only.
		StartingLoyalty: viewStartingLoyalty(c, typeLine),
		IsCommander:     c.IsCommander,
		IsCompanion:     c.IsCompanion,
		// #8522: an Oathbreaker deck's signature spell.
		IsSignatureSpell: c.IsSignatureSpell,
		// ADR 0207: printed, like the name.
		AttractionLights: append([]int(nil), c.AttractionLights...),
		// The Contraption's sprocket, public where it is.
		Sprocket: c.Sprocket,
		// ADR 0208: what is stuck on it, public like its name.
		Stickers: viewOfStickers(c),
		// BattleX / BattleY are deliberately NOT stamped here: they
		// are battlefield-only, and viewOfCard has no idea which zone
		// it is projecting. viewOfZone fills them in for the
		// battlefield and leaves them nil everywhere else (#29).
		DamageMarked:        c.DamageMarked,
		RegenerationShields: c.RegenerationShields,
		FaceDown:            c.FaceDown,
		FaceDownKind:        string(c.FaceDownKind),
		// #522: a card a restore stripped of abilities is not
		// presented as automated for the rest of the game.
		Auto:                   game.IsAutoCard(game.CatalogKeyOf(c)) && !c.AbilitiesLostOnRestore,
		TextBoxFrom:            c.TextBoxFrom(),
		TextChanges:            c.TextChanges(),
		Unimplemented:          game.UnimplementedOf(c),
		OutOfScope:             outOfScopeNote(c),
		MayMakeManaUnautomated: game.MayMakeManaUnautomatedOf(c),
		// #992: `target_mode` is the one announce field this
		// function stamps, because it is a pure catalog read and
		// every zone wants it — a spell on the stack renders its
		// target clause too. The cast-surface zones overwrite it
		// through castStamps a moment later with the same answer for
		// the same face; the difference is that they can answer for
		// a face the card is NOT showing and this cannot.
		CastSurfaceView: CastSurfaceView{
			TargetMode: game.TargetModeFor(game.CatalogKeyOf(c)),
		},
		oracleID:      c.OracleID,
		ManaCost:      c.CurrentManaCost(),
		ManaAbilities: viewOfManaAbilities(c),
		SummoningSick: game.HasSummoningSickness(c),
		Abilities:     viewOfAbilityBadges(eff),
		Restrictions:  game.RestrictionNames(eff.Restrictions, eff.ExtraRestrictions),
		// #4692: only a battlefield static writes it.
		CantHaveCounters: eff.CantHaveCounters,
		// #10268: the card's "each opponent casts at sorcery speed".
		ShutsOpponentsInstants: game.ShutsOpponentsInstantsOf(c),
		// ADR 0106 §2 (#1794): the owner chip's data, resolved here.
		AttackTargetRestrictions: viewOfAttackTargetRestrictions(c, eff),
		// #781. Straight off the card, with no zone gate and no
		// catalog lookup: both are cleared on every battlefield exit
		// (game/zone.go, game/entry_tail.go), so "non-empty" already
		// means "a permanent on the battlefield whose controller has
		// answered". This is the one place either is projected.
		ChosenColor:  c.ChosenColor,
		NamedTribe:   c.NamedTribe,
		ChosenName:   c.ChosenName,
		ChosenOption: c.ChosenOption,
		ChosenNumber: c.ChosenNumber,
		// #8217: the chosen player, beside the family's other answers.
		ChosenPlayerID: chosenPlayerID(c.ChosenPlayer),
		Notes:          append([]string(nil), c.Notes...),
		StoredDice:     append([]int(nil), c.StoredDice...),
		// CR 903.4b: an attribute of the card, kept in every zone.
		CommanderColor: c.CommanderColor,
		// S7-14: an attribute of the card, kept in every zone.
		Intensity:  viewOfIntensity(c),
		knowers:    knowers,
		Layout:     c.Layout,
		Faces:      viewOfFaces(c),
		MeldedFrom: viewOfMeldedFrom(c),
		MergedFrom: viewOfMergedFrom(c),
		Underneath: viewOfUnderneath(c),
		Combined:   game.IsCombinedPtr(c),
		MeldsInto:  viewOfMeldsInto(c),
		ActiveFace: c.ActiveFace,
		// ADR 0083. A token has no printing behind it, so there is no
		// oracle text for the client to fetch by scryfall_id and a
		// token that prints an ability would otherwise reach the board
		// as a bare name. Derived on every read like the emblem's
		// text, so fixing a token's wording reaches a game already in
		// progress; empty for every printed card and every vanilla
		// token, which is what keeps the field additive.
		TokenText: game.TokenTextOf(c),
	}
	view.faceUp = viewOfFaceUp(c)
	if c.AttackingTarget != uuid.Nil {
		view.AttackingTarget = c.AttackingTarget.String()
	}
	// ADR 0114 §9: the Ring-bearer designation, straight off the card —
	// only a battlefield permanent ever carries it (CR 400.7).
	view.RingBearer = c.RingBearer
	// S27 battles. Both read straight off the card, so they need no
	// game handle and land here rather than in a stamping pass; the
	// attack-target KIND does need one and is stamped in
	// stampCombatTargets.
	if c.ProtectorPlayerID != uuid.Nil {
		view.ProtectorPlayer = c.ProtectorPlayerID.String()
	}
	if game.IsBattlePtr(c) {
		view.Defense = c.Counters[game.CounterDefense]
	}
	// ADR 0071. Both read straight off the card, like the battle pair
	// above. EnteredBattlefieldAt is the battlefield test viewOfCard
	// has — it is stamped on entry and cleared on exit — and it is
	// what keeps a Class in a hand or a graveyard from claiming a
	// level it does not have (CR 400.7 cleared the designation on the
	// way out; this stops the derived "level 1" from showing up in
	// its place).
	//
	// Both are gated on the permanent still BEING what the badge
	// names, because that is what the client renders: a permanent an
	// effect turned into a creature keeps whatever designation it
	// had, but a level badge on it would be describing a card that
	// is not there any more.
	if c.EnteredBattlefieldAt != 0 {
		if game.IsClassPtr(c) {
			view.ClassLevel = game.ClassLevelOf(*c)
		}
		view.StationMax = game.HighestStationNumber(c)
		if game.IsCasePtr(c) {
			view.Solved = c.Solved
		}
		view.Harnessed = c.Harnessed
		view.Monstrous = c.Monstrous
		view.Renowned = c.Renowned
		view.Saddled = c.Saddled
		view.Suspected = c.Suspected
		if o := c.PrintingOverride; o != nil && (o.Artist != "" || o.SetCode != "") {
			view.PrintingOverride = &PrintingOverrideView{Artist: o.Artist, Set: o.SetCode, SetName: o.SetName}
		}
		if c.PairedWith != uuid.Nil {
			view.PairedWith = ids.of(c.PairedWith)
		}
		view.Prepared = c.Prepared
		// ADR 0103: a face-up Room's doors.
		if game.HasSharedTypeLineOf(c) {
			view.Doors = &RoomDoorsView{
				Left:  c.Unlocked.Has(game.DoorLeft),
				Right: c.Unlocked.Has(game.DoorRight),
			}
		}
	}
	if c.BlockingTarget != uuid.Nil {
		view.BlockingTarget = c.BlockingTarget.String()
	}
	if len(c.AlsoBlocking) > 0 {
		for _, id := range c.BlockedAttackers() {
			view.BlockingTargets = append(view.BlockingTargets, id.String())
		}
	}
	if game.IsCreaturePtr(c) {
		view.CantBlockAlone = game.CantBlockAlone(c)
		switch n := game.BlockCapacity(c); {
		case n == 0:
			view.BlocksAnyNumber = true
		case n > 1:
			view.BlockCapacity = n
		}
	}
	// #2733: a continuous goad (an Aura's, Hot Pursuit's) is shown as a
	// goad too. AllGoaders lists those first, so the last entry, which
	// the legacy single field repeats, is the latest marker goader
	// whenever there is one.
	if goaders := game.AllGoadersFrom(c, &eff); len(goaders) > 0 {
		view.GoadedBy = goaders[len(goaders)-1].String()
		view.Goaders = make([]string, len(goaders))
		for i, id := range goaders {
			view.Goaders[i] = id.String()
		}
	}
	if game.IsAttachedPtr(c) {
		id := ""
		if c.AttachedTo.ID != uuid.Nil {
			id = c.AttachedTo.ID.String()
		}
		view.AttachedTo = &TargetRefView{
			Kind: string(c.AttachedTo.Kind),
			ID:   id,
		}
	}
	return view
}

// stampGrantedPermissions fills the public `exile_play` field on every
// card in a zone a granted permission can cover, and files the
// announce-time cast stamps of every seat that may cast one of them.
//
// A stamping pass rather than a line in viewOfCard, because ADR 0066
// moved the permission off the card and onto the player: answering
// "may anyone play this" now needs the game, which viewOfCard does not
// have. The grant itself is public information either way — the
// trigger that created it resolved in the open — so one pass over the
// zone is all it takes, and the per-viewer filter strips the field
// from a card the viewer cannot read.
//
// The STAMPS are not public, and that is the other half of this pass
// (#978, #1022, #1037). A legal target set is narrowed by hexproof and
// by who is asking, so each holder's answer is filed under their own
// seat and FilterViewFor hands out exactly one. Two seats may hold two
// permissions over one card — a Snapcaster flashback under somebody
// else's Wrexial grant, two impulse grants over one exiled card — and
// both now get a picker.
//
// `skip` is the seat whose answer is already the PUBLIC one:
//
//   - a graveyard or a library is a per-seat pile, and its owner's own
//     cast out of it is the same answer for every viewer (a printed
//     flashback cost is public). stampLegalTargets has already stamped
//     it in the exported fields, so this pass files everybody ELSE;
//   - exile has no owner, so nothing about it is public but the grant,
//     and `skip` is uuid.Nil: every holder is filed, including the one
//     the engine names in `exile_play`.
//
// `first` is where to start in the zone. Zero everywhere but a
// LIBRARY, where CR 401.5 makes exactly one card — the top, the last
// element — a cast surface, and walking the rest would be both wrong
// and the most expensive loop in the view.
func stampGrantedPermissions(g *game.Game, seats []PlayerView, zone *ZoneView, live *game.Zone, skip uuid.UUID, first int) {
	if live == nil || len(zone.Cards) != len(live.Cards) {
		// viewOfZone projects a zone card-for-card and in order, so a
		// length mismatch means something moved between the two and
		// the indices no longer line up. Skipping is the safe half of
		// that race: a frame without the stamp, never a stamp on the
		// wrong card.
		return
	}
	if first < 0 {
		// An empty library, whose "top card" index is -1. Nothing to
		// stamp, and the loop below must not start before the slice.
		return
	}
	kind := live.Kind
	for i := first; i < len(zone.Cards); i++ {
		v := &zone.Cards[i]
		card := live.Cards[i]
		perm := g.CastPermissionOnCardForEffect(card, kind)
		if kind == game.ZoneHand && !perm.ForeignHandRule() {
			// #5922: a hand's only foreign holder is a standing rule over
			// it. A hand grant its owner holds (miracle) is the owner's
			// own answer, stamped by stampLegalTargets.
			continue
		}
		if perm == nil {
			// THE fast negative for the per-holder walk below, and it
			// is exact rather than approximate: the only permission
			// that can reach a pile its holder does not own is a
			// STORED one, because a derived standing permission is
			// scoped to its holder's own graveyard or library and
			// carries no ZoneOwner (cast_permission.go). This function
			// answers "is there a stored permission over this card for
			// anyone", so a nil here rules every foreign holder out
			// without deriving a single seat's standing set.
			continue
		}
		v.ExilePlay = exilePlayViewOf(g, card, perm)
		// Each holder's own answer, including their own grant: the
		// public `exile_play` above names whichever live permission
		// came first, and a client whose seat holds the second one
		// must read theirs or it will render the wrong cost and the
		// wrong face (ADR 0034).
		for _, h := range castHoldersOf(g, seats, skip, card, kind) {
			granted := grantedFace(card, h.grant)
			stamps := castStampsFor(g, h.seat, v, castFace{
				index:    granted.ActiveFace,
				key:      game.CatalogKey(granted),
				manaCost: granted.ManaCost,
			}, kind, h.grant)
			stamps.ExilePlay = exilePlayViewOf(g, card, h.grant)
			v.stampsFor(h.seat, stamps)
			// #992: and per face, for the grant that leaves the
			// choice open. An adventure card impulse-exiled by
			// Ragavan is the shape — CastableFacesUnder returns both
			// halves, because the grant names none — and without this
			// the client's picker would open on the pile's front face
			// with the back's announce data missing. Not public: a
			// foreign holder's answer is theirs alone, exactly as the
			// card-level stamps above are.
			stampCastableFaces(g, h.seat, v, kind, h.grant, false)
		}
	}
}

// OutsidePlayView is a seat's Wish right as the wire carries it.
type OutsidePlayView struct {
	// SourceName is the card that granted it ("Wish").
	SourceName string `json:"source_name"`
	// CanName is true when the seat's pool is the card database, so the
	// `outside_play` action is how it names the card to play.
	CanName bool `json:"can_name,omitempty"`
}

// stampOutsideCasts files the cast surface of a seat's cards outside the
// game (#3955, ADR 0198's 2026-10-16 amendment): for each card in the
// seat's sideboard that a live permission lets the seat cast or play, the
// same price list, target clauses and `castable_here` bit a graveyard or
// exile card carries, through the same castStampsFor.
//
// Written straight onto the card rather than filed per seat: the
// sideboard reaches its OWNER alone (FilterViewFor drops it for every
// other viewer, ADR 0191 section 7), so there is no second reader whose
// answer could differ. The seat is always the pile's owner, because a
// permission over a container is the holder's own (grantOutsideCastLocked).
//
// Runs under the read lock ViewOfGame already holds.
func stampOutsideCasts(g *game.Game, seats []PlayerView) {
	for si := range seats {
		seat := &seats[si]
		caster, err := uuid.Parse(seat.ID)
		if err != nil {
			continue
		}
		if right := g.OutsidePlayRightLocked(caster); right != nil {
			seat.OutsidePlay = &OutsidePlayView{
				SourceName: right.SourceName,
				CanName:    g.CanNameOutsideCardLocked(caster),
			}
		}
		for ci := range seat.Sideboard {
			c := &seat.Sideboard[ci]
			live, ok := liveCardForView(g, c)
			if !ok {
				continue
			}
			grant := grantedCast(g, caster, live, game.ZoneOutside)
			if grant == nil {
				continue
			}
			s := castStampsFor(g, caster, c, activeFace(c), game.ZoneOutside, grant)
			s.ExilePlay = exilePlayViewOf(g, live, grant)
			s.applyTo(c)
			stampCastableFaces(g, caster, c, game.ZoneOutside, grant, false)
		}
		stampCompanionCasts(g, caster, seat)
	}
}

// stampCompanionCasts files Old Companion's cast (S10-03,
// game/companion_old.go) on each companion the seat has waiting: the
// owner's answer only, under castOffers, since the companion is public
// and the cast is its owner's to make. FilterViewFor promotes it for the
// owner (or the controller of the owner's turn).
func stampCompanionCasts(g *game.Game, caster uuid.UUID, seat *PlayerView) {
	stamp := func(c *CardView) {
		live, ok := liveCardForView(g, c)
		if !ok {
			return
		}
		grant := grantedCast(g, caster, live, game.ZoneOutside)
		if grant == nil {
			return
		}
		c.stampsFor(caster, castStampsFor(g, caster, c, activeFace(c), game.ZoneOutside, grant))
	}
	if seat.Companion != nil {
		stamp(seat.Companion)
	}
	for i := range seat.Companions {
		stamp(&seat.Companions[i])
	}
}

// exilePlayViewOf projects one permission over one card into the
// `exile_play` wire shape. One constructor, because the field is
// stamped twice now: publicly, for whichever live permission the
// engine names first, and privately for each holder's own (#1037).
func exilePlayViewOf(g *game.Game, card game.Card, perm *game.CastPermission) *ExilePlayView {
	until, untilPlayer := g.PermissionWindowLocked(perm)
	view := &ExilePlayView{
		Player:       perm.Player.String(),
		CastOnly:     perm.CastOnly,
		AnyColor:     perm.AnyColor || perm.AnyType,
		AnyType:      perm.AnyType,
		CostOverride: perm.Cost,
		NotBeforeSeq: perm.NotBeforeSeq,
		Faces:        append([]int(nil), perm.Faces...),
		// CR 107.3b (#831): a cascade hit is granted at {0}, so
		// its printed {X} is not being paid and the only legal
		// announcement is 0. Through CastCostFor rather than a
		// read of the price, because an unpriced permission pays
		// the PRINTED cost and locks nothing. Against the face the
		// permission opens, because that is the cost the cast path
		// will read (ADR 0034).
		XLockedAtZero: game.CastCostFor(grantedFace(card, perm), perm.AlternativeCostFor(card), perm).LocksXAtZero(),
		Until:         until,
		ClosesOnPass:  perm.LapseOnPass != "",
	}
	if untilPlayer != uuid.Nil {
		view.UntilPlayer = untilPlayer.String()
	}
	if label := game.PermissionConditionLabel(perm); label != "" {
		view.Condition = label
		view.ConditionUnmet = g.PermissionConditionUnmetLocked(perm)
	}
	return view
}

// liveCardForView resolves a CardView back to the engine's own Card,
// which the cast gate needs because its predicates read a type line,
// a controller and a zone rather than a projection.
//
// By instance ID through the game's own lookup rather than by index
// into the live zone: a per-viewer projection may be redacted or
// reordered relative to the zone it came from, and an off-by-one here
// would grey the wrong card.
func liveCardForView(g *game.Game, c *CardView) (game.Card, bool) {
	id, err := uuid.Parse(c.InstanceID)
	if err != nil {
		return game.Card{}, false
	}
	if live, ok := g.LookupCardForEffect(id); ok {
		// S11-09 (spellmorph): a face-down permanent whose card its
		// controller may cast from the battlefield is stamped as that
		// card, face up (game.CastFromBattlefieldCandidateLocked). Every
		// caller of this lookup is a cast stamp, and the battlefield's
		// only one is stampBattlefieldCasts, which files the answer for
		// the controller alone.
		if live.FaceDown {
			if up, ok := g.CastFromBattlefieldCandidateLocked(live.Controller, id); ok {
				return up, true
			}
		}
		return live, true
	}
	// #3955: the owner's sideboard card under a cast permission. The
	// lookup is read-only and only the view and the enumerator use it
	// (CR 400.11c is about effects, which cannot reach the container).
	if live, ok := g.LookupOutsideCardForEffect(id); ok {
		return live, true
	}
	// S10-03: a companion waiting outside the game, which Old Companion
	// lets its owner cast.
	return g.LookupCompanionCardForEffect(id)
}

// cantCastReason is the printed clause behind a refused cast, for the
// client's grey-out tooltip. The generic fallback should be
// unreachable — CastGateLocked only ever returns a *CantCastError and
// Register refuses a restriction with no label — but a view that
// rendered an empty tooltip would look like a bug in the client.
func cantCastReason(err error) string {
	var cant *game.CantCastError
	if errors.As(err, &cant) && cant.Reason != "" {
		return cant.Reason
	}
	return "An effect prevents casting this spell."
}

// graveyardTargetBanLines is GameView.graveyard_target_bans: one line
// per live restriction about graveyards (ADR 0109 §6), the printed
// clause and the card that prints it. Nil when there is none, which is
// nearly every frame. Caller holds the read lock with fresh layers.
func graveyardTargetBanLines(g *game.Game) []string {
	var out []string
	for _, b := range g.TargetingBansForZoneForEffect(game.ZoneGraveyard) {
		line := b.Label
		if b.SourceName != "" {
			line += " — " + b.SourceName
		}
		out = append(out, line)
	}
	return out
}

// cantPlayLandReason is the clause behind a refused land play, for the
// client's grey-out tooltip. The fallback should be unreachable —
// LandPlayGateLocked only returns a *CantPlayLandError — but an empty
// tooltip would look like a client bug.
func cantPlayLandReason(err error) string {
	var cant *game.CantPlayLandError
	if errors.As(err, &cant) && cant.Reason != "" {
		return cant.Reason
	}
	return "An effect prevents playing this land."
}

// grantedCast answers "may this viewer cast this card out of this
// zone": the permission, or nil.
//
// It used to answer the PRICE half too, and #1012 took that away —
// game.CastOffersForLocked is the one list of CR 118.9 prices a cast
// may claim, it derives the granted offer from this permission
// itself, and a second caller synthesising one beside it is how the
// view and the enumerator came to disagree.
//
// Straight through game.CastPermissionForLocked, which is the same
// function CastSpell validates with and the same one legal/cast.go's
// enumerator asks. That is the whole point: the client cannot be
// shown a cast the engine would refuse, and it cannot be shown the
// wrong price for one it would allow.
//
// The FACE a permission names (ADR 0034) is applied by the caller and
// by castStampsFor, not here: the permission is found by instance,
// and which half of the card it opens is a question about the price
// and the clauses rather than about whether a cast is allowed.
//
// No second liveness check: CastPermissionForLocked has already asked
// CastPermissionActiveForEffect, which is the one function that reads
// a permission's CR 611.2 duration (#945).
//
// Caller must hold g.mu.
func grantedCast(g *game.Game, caster uuid.UUID, card game.Card, kind game.ZoneKind) *game.CastPermission {
	return g.CastPermissionForLocked(caster, card, kind)
}

// stampDiscardByOpponent files each hand card's `discard_by_opponent`
// (ADR 0153 §5): what an opponent-caused discard does for the card, from
// the card's own catalog declaration or from a permanent its owner
// controls that declares it for the whole hand (Nephalia Academy). Hand
// cards only; FilterViewFor strips every other seat's hand, and clears
// the field on a card the viewer cannot see.
//
// Runs under the read lock ViewOfGame already holds.
func stampDiscardByOpponent(g *game.Game, seats []PlayerView) {
	if game.CatalogDiscardByOpponent == nil {
		return
	}
	for si := range seats {
		seat := &seats[si]
		owner, err := uuid.Parse(seat.ID)
		if err != nil {
			continue
		}
		p := g.PlayerByIDForEffect(owner)
		if p == nil || p.Hand == nil {
			continue
		}
		for ci := range seat.Hand.Cards {
			cv := &seat.Hand.Cards[ci]
			for hi := range p.Hand.Cards {
				if p.Hand.Cards[hi].InstanceID.String() != cv.InstanceID {
					continue
				}
				cv.DiscardByOpponent = string(g.DiscardByOpponentOf(&p.Hand.Cards[hi]))
				break
			}
		}
	}
}

// stampHandLandProducesNow sets ManaAbilityView.ProducesNow on each land
// in a hand (judged84) as stampManaIfEntered sets it on a library
// search's option: what each row whose computation reads only the board
// would add if the land were played now, so Urza's Mine in hand beside an
// Urza's Tower and an Urza's Power-Plant says "{C}{C}". A row's
// activation condition is not stamped here: the hand card is not counted
// yet, and the land drop is what would count it. Hand cards only;
// FilterViewFor strips every other seat's hand, as for
// stampDiscardByOpponent.
//
// Runs under the read lock ViewOfGame already holds.
func stampHandLandProducesNow(g *game.Game, seats []PlayerView) {
	for si := range seats {
		seat := &seats[si]
		owner, err := uuid.Parse(seat.ID)
		if err != nil {
			continue
		}
		p := g.PlayerByIDForEffect(owner)
		if p == nil || p.Hand == nil {
			continue
		}
		for ci := range seat.Hand.Cards {
			cv := &seat.Hand.Cards[ci]
			if len(cv.ManaAbilities) == 0 {
				continue
			}
			for hi := range p.Hand.Cards {
				card := &p.Hand.Cards[hi]
				if card.InstanceID.String() != cv.InstanceID {
					continue
				}
				if card.IsLand() {
					stampManaProducesIfEntered(g, card, owner, cv.ManaAbilities)
				}
				break
			}
		}
	}
}

// stampManaProducesIfEntered is stampManaIfEntered's ProducesNow alone
// (judged84, stampHandLandProducesNow). Caller must hold g's read lock.
func stampManaProducesIfEntered(g *game.Game, card *game.Card, controller uuid.UUID, views []ManaAbilityView) {
	raw := game.ManaAbilitiesOf(card)
	for i := range views {
		r := views[i].Index
		if r < 0 || r >= len(raw) || views[i].Produced != "" || !raw[r].ProducedReadsBoard && !raw[r].DerivesFromOtherSources {
			continue
		}
		views[i].ProducesNow = game.ManaAbilityProducesLocked(g, controller, card.InstanceID, raw[r])
	}
}

// stampLibraryTop applies CR 401.5's visibility to the card currently
// on top of each seat's library: "you may look at the top card of your
// library any time" makes it known to its owner, "play with the top
// card of your library revealed" makes it known to everyone.
//
// It writes into the projected card's `knowers` set rather than into
// game state, for two reasons. The view runs under a READ lock, so it
// may not mutate Card.KnownBy; and the top of a library is a POSITION
// rather than a card, so a stamp that persisted would have to be
// invalidated on every draw, mill, shuffle and scry. Re-deriving it
// per frame is both cheaper and exactly CR 401.6 — a top card that
// stops being revealed and is revealed again is a new object, and
// nothing here remembers the old one.
func stampLibraryTop(g *game.Game, seats []PlayerView) {
	if game.CatalogLibraryTopVisible == nil {
		return
	}
	for si := range seats {
		seat := &seats[si]
		owner, err := uuid.Parse(seat.ID)
		if err != nil || len(seat.Library.Cards) == 0 {
			continue
		}
		knowers, topID := g.LibraryTopKnowersLocked(owner)
		if len(knowers) == 0 {
			continue
		}
		top := &seat.Library.Cards[len(seat.Library.Cards)-1]
		if top.InstanceID != topID.String() {
			continue
		}
		top.libraryTop = true
		if top.knowers == nil {
			top.knowers = make(map[string]bool, len(knowers))
		}
		for _, k := range knowers {
			top.knowers[k.String()] = true
		}
	}
}

// stampFaceDownLooks marks each face-down creature on the battlefield
// with the seats a look grant lets look at it right now (#5251,
// game/face_down_look.go): Found Footage's "you may look at face-down
// creatures your opponents control any time" and Lumbering Laundry's
// until-end-of-turn form.
//
// Into `lookers`, not `knowers`, and not into Card.KnownBy: the view
// runs under a READ lock, the set of creatures a grant covers changes
// without any of them moving, and the grant ends the moment its source
// leaves or the turn's cleanup runs. Re-deriving it per frame is what
// makes the card hidden again the frame after, with nothing to take
// back. FilterViewFor makes a looker a knower for that seat alone.
//
// Runs under the read lock ViewOfGame already holds.
func stampFaceDownLooks(g *game.Game, bf *ZoneView) {
	grants := g.FaceDownLookGrantsLocked()
	if len(grants) == 0 {
		return
	}
	for ci := range bf.Cards {
		cv := &bf.Cards[ci]
		if !cv.FaceDown {
			continue
		}
		id, err := uuid.Parse(cv.InstanceID)
		if err != nil {
			continue
		}
		seats := grants[id]
		if len(seats) == 0 {
			continue
		}
		cv.lookers = make(map[string]bool, len(seats))
		for _, s := range seats {
			cv.lookers[s.String()] = true
		}
	}
}

// stampHandRevealed makes every card in a hand its owner plays with
// revealed (Telepathy, Revelation, Stromgald Spy; ADR 0199) known to
// every seat, the way stampLibraryTop does for a revealed top card and
// for its reasons: the view runs under a read lock, and the set of
// cards is whatever is in the hand NOW, so a card drawn while the
// effect lasts is shown and nothing is remembered once it ends.
//
// Reads the seat's own HandRevealed, which the seat projection has
// already derived, so the battlefield is walked once per seat.
func stampHandRevealed(seats []PlayerView) {
	for si := range seats {
		seat := &seats[si]
		if len(seat.HandRevealed) == 0 || len(seat.Hand.Cards) == 0 {
			continue
		}
		for ci := range seat.Hand.Cards {
			c := &seat.Hand.Cards[ci]
			if c.knowers == nil {
				c.knowers = make(map[string]bool, len(seats))
			}
			for _, other := range seats {
				if other.ID != "" {
					c.knowers[other.ID] = true
				}
			}
		}
	}
}

// stampHandCardsRevealed makes each ONE card a player plays with
// revealed in their hand (Firestorm Phoenix, S82; CR 701.20a,
// game/hand_card_lock.go) known to every seat, as stampHandRevealed does
// for a whole hand and for its reasons: the set is read off the live
// records, so the card is hidden again the moment the record ends or
// the card leaves the hand. The owner's own copy of the card already
// says why it can't be played (`cant_cast`), and its `known_by_seats`
// says who sees it.
//
// Runs under the read lock ViewOfGame already holds.
func stampHandCardsRevealed(g *game.Game, seats []PlayerView) {
	for si := range seats {
		seat := &seats[si]
		if len(seat.Hand.Cards) == 0 {
			continue
		}
		owner, err := uuid.Parse(seat.ID)
		if err != nil {
			continue
		}
		revealed := g.RevealedHandCardsLocked(owner)
		if len(revealed) == 0 {
			continue
		}
		for ci := range seat.Hand.Cards {
			c := &seat.Hand.Cards[ci]
			id, err := uuid.Parse(c.InstanceID)
			if err != nil || !slices.Contains(revealed, id) {
				continue
			}
			if c.knowers == nil {
				c.knowers = make(map[string]bool, len(seats))
			}
			for _, other := range seats {
				if other.ID != "" {
					c.knowers[other.ID] = true
				}
			}
		}
	}
}

// grantedFace materialises the face a permission opens on a copy of
// the card, the way the cast path does before it prices anything
// (ADR 0034). A permission that names no face — every impulse,
// airbend, warp and cascade grant — gets the card back untouched, and
// so does one naming several, which is a choice the caster has not
// made yet.
//
// Through NamedFace rather than a read of the slice, so a grant that
// names face 0 (CR 715.4's Adventure creature) is a real answer here
// and not the "no opinion" a bare integer made of it. SetFace(0) is a
// no-op on a card already showing its front, which is every card in
// exile (CR 712.8a, MoveCard) — the call is what makes the code say
// the rule rather than rely on the coincidence.
func grantedFace(c game.Card, perm *game.CastPermission) game.Card {
	face, ok := perm.NamedFace()
	if !ok {
		return c
	}
	c.SetFace(face)
	return c
}

// effectiveTypeLine renders the wire `type_line` string from the
// post-layer characteristic. Two short paths:
//
//  1. The card has no static type/sub/supertype changes — eff
//     matches the parsed printed type-line — return c.TypeLine
//     verbatim. This preserves the printed string byte-for-byte
//     for the common case (no Mycosynth Lattice in play, no
//     creature-typing aura, etc.) so the wire output is identical
//     to pre-S16 for the ~99% of cards with no static type
//     changes.
//
//  2. Layer 4 has mutated the type fields — rebuild the canonical
//     "Supertypes Types — Subtypes" string from eff. Mycosynth
//     Lattice + a Forest produces "Basic Land Artifact — Forest".
//
// Empty type fields return "" (matches placeholder demo cards
// pre-S16).
//
// Added in S16 sub-PR 4.
func effectiveTypeLine(c *game.Card, eff game.Characteristic) string {
	if len(eff.Types) == 0 && len(eff.Subtypes) == 0 && len(eff.Supertypes) == 0 {
		return c.TypeLine
	}
	// Round-trip parse the printed line; if eff matches printed (no
	// layer mutation), return printed verbatim to avoid drift like
	// double spaces. The parse is the card's cached one (#1498), not a
	// fresh ParseTypeLine per card per view.
	if c.PrintedTypeLineIs(eff.Supertypes, eff.Types, eff.Subtypes) {
		return c.TypeLine
	}
	// Rebuild from eff. Format mirrors Scryfall: supertypes + types
	// joined with spaces; em-dash and subtypes appended only when
	// subtypes exist.
	out := joinSpace(eff.Supertypes)
	if out != "" && len(eff.Types) > 0 {
		out += " "
	}
	out += joinSpace(eff.Types)
	if len(eff.Subtypes) > 0 {
		if out != "" {
			out += " — "
		}
		out += joinSpace(eff.Subtypes)
	}
	return out
}

// joinSpace concatenates ss with single spaces. Empty input → "".
// Cheap; the type-fields slices are usually 1-3 entries.
func joinSpace(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += " "
		}
		out += s
	}
	return out
}

// viewOfManaAbilities projects a card's catalog + synthetic mana
// abilities to wire format. Empty for non-producers (the vast
// majority of cards); populated for Sol Ring / Arcane Signet /
// Birds of Paradise + every basic land (via the synthetic path).
// Cheap — ManaAbilitiesForCard is a single catalog lookup + a
// TypeLine substring scan. Added in S15 sub-PR 2.
// viewOfActivatedAbilities projects a battlefield permanent's
// catalog activated abilities (S21 sub-PR 2). The client renders
// them in the same right-click menu the mana abilities use; the
// cost flags tell it which extra picks to collect before firing
// activate_ability (a sacrifice choice, a target).
// `zone` is where the card is sitting, and abilities that do not
// function there are left out (CR 113.6, #660): a Ketria Triome on
// the battlefield offers no cycling row, and the same card in hand
// offers nothing but one. The index is the ability's index in the
// card's FULL list either way, which is what the engine validates
// against — so a filtered list never renumbers.
//
// `restricted` is g.AnyActivationRestrictionsForEffect(), taken ONCE
// per view by the caller (#1261) — see stampActivatedAbilities.
func viewOfActivatedAbilities(g *game.Game, c game.Card, caster uuid.UUID, zone game.ZoneKind, restricted bool) []ActivatedAbilityView {
	raw, origins := game.ActivatedAbilitiesWithOrigins(c)
	if len(raw) == 0 {
		return nil
	}
	return viewOfActivatedAbilityRows(g, c, raw, origins, caster, zone, restricted)
}

// viewOfActivatedAbilityRows is viewOfActivatedAbilities for a card that
// has rows. It is a function of its own so that the heap copy `&c` below
// costs (the source of each row's target clauses) is paid only by a card
// with an ability to show, not by every card the view walks (#3615).
func viewOfActivatedAbilityRows(g *game.Game, c game.Card, raw []game.ActivatedAbilityShape, origins game.AbilityOrigins, caster uuid.UUID, zone game.ZoneKind, restricted bool) []ActivatedAbilityView {
	// #662: every target clause below is chosen BY this object — the
	// permanent, or since #660 the hand card whose cycling ability
	// this is — so the protection check has the source it needs.
	// S11-06: and it is the activation's announcement, so a "can't commit
	// crimes" bar leaves out what the activation gate would refuse.
	abilitySrc := game.SourceObject(caster, &c).AsAnnouncement()
	// #4475: an equip ability's {0} twin (Kíli the Resourceful,
	// game/equip_cost_alternative.go) is a row of its own after the
	// permanent's rows, with its own index and ref; everything else is
	// read off the mirrored row, whose origin it shares.
	twins := g.EquipTwinsLocked(caster, c, raw, origins)
	rows := raw
	if len(twins) > 0 {
		rows = append(append([]game.ActivatedAbilityShape(nil), raw...), make([]game.ActivatedAbilityShape, len(twins))...)
		for k, tw := range twins {
			rows[len(raw)+k] = tw.Shape
		}
	}
	var out []ActivatedAbilityView
	for k, a := range rows {
		// #6148, CR 606.5: the loyalty cost the controller would pay,
		// combined with every addition on the board (Carth the Lion).
		a.Cost = g.LoyaltyAdjustedCostForEffect(c.Controller, c, a.Cost)
		// #6205: and every sacrifice the board imposes on it (Drought,
		// Brutal Suppression), folded as the activation folds it, so
		// the picker asks for the Swamps too.
		a.Cost, _ = g.ImposedSacrificeAbilityCostForEffect(caster, c, a.Cost)
		i, wireIndex, wireRef := k, k, origins.Ref(k)
		if k >= len(raw) {
			tw := twins[k-len(raw)]
			i, wireIndex, wireRef = tw.Of, tw.Index, tw.Ref
		}
		if !game.AbilityFunctionsFromZone(a, zone) {
			continue
		}
		v := ActivatedAbilityView{
			Index: wireIndex,
			// ADR 0093 Decision 5 / 8: the row's stable ref, and who
			// granted it when another effect did.
			Ref:       wireRef,
			GrantedBy: grantedByView(g, origins.At(i)),
			// ADR 0155 Decision 10: the lender of a borrowed row, and
			// its label with the lender's name read as this card's
			// (CR 201.5b).
			BorrowedFrom:        borrowedFromView(g, origins.At(i)),
			Label:               game.BorrowedLabel(a.Label, origins.At(i), c.Name),
			TapCost:             a.Cost.Tap,
			SacrificeSelf:       a.Cost.SacrificeSelf,
			DiscardSelf:         a.Cost.DiscardSelf,
			ExileSelf:           a.Cost.ExileSelf,
			ReturnSelf:          a.Cost.ReturnSelf,
			BottomSelf:          a.Cost.BottomSelf,
			GraveyardSelf:       a.Cost.GraveyardSelf,
			AnyTime:             a.AnyTime,
			ExileGrantor:        a.Cost.ExileGrantor,
			TapGrantor:          a.Cost.TapGrantor,
			SacrificeGrantor:    a.Cost.SacrificeGrantor,
			Exert:               a.Cost.Exert,
			ManaCost:            a.Cost.Mana,
			LifeCost:            a.Cost.Life,
			SorcerySpeed:        a.SorcerySpeed,
			LoyaltyCost:         a.Cost.Loyalty,
			LoyaltyCostX:        a.Cost.LoyaltyX,
			AnyPlayer:           a.AnyPlayer,
			OpponentsOnly:       a.OpponentsOnly,
			OwnerOnly:           a.OwnerOnly,
			GrantorOnly:         a.GrantorOnly,
			DefendingPlayerOnly: a.DefendingPlayerOnly,
			Equip:               a.Equip,
			Reconfigure:         a.Reconfigure,
			UntapSelf:           a.UntapSelf,
		}
		// ADR 0106 §1 amendment 2026-10-09: the one player a granted
		// "Only you may activate" row is open to.
		if a.GrantorOnly {
			if who := origins.At(i).Activator; who != uuid.Nil {
				v.Activator = who.String()
			}
		}
		// #5458 (S82): "Only the controller of the enchanted creature may
		// activate this ability" (Merseine) — that controller, now.
		v.EnchantedControllerOnly = a.EnchantedControllerOnly
		if a.EnchantedControllerOnly {
			if who := g.EnchantedControllerOf(c); who != uuid.Nil {
				v.Activator = who.String()
			}
		}
		// #5458 (S82), CR 107.3c: an X that is one opponent's count
		// (Bargaining Table), counted for the activator.
		if a.Cost.DefinedX != nil {
			v.XValues = g.DefinedXValuesForEffect(caster, a.Cost.DefinedX)
			if v.XValues == nil {
				v.XValues = []int{}
			}
		}
		// CR 118.6: "Pay enchanted creature's mana cost" with nothing to
		// pay (Merseine).
		if v.CantActivate == "" && g.HostManaCostUnpayableForEffect(c, a) {
			v.CantActivate = "The enchanted creature has no mana cost to pay."
		}
		// ADR 0106 §1 decision 8 and ADR 0126 §6: what the row does,
		// and the bot's reason to reach across.
		v.Purpose = viewOfPurpose(a.Purpose)
		// #8753: the card's own cycle trigger (cycle_trigger_view.go).
		v.CycleTrigger = cycleTriggerView(g, caster, c, a)
		// #7080: what a Class's level-up turns on (level_adds).
		if a.ClassLevelTo > 1 {
			for _, lp := range game.ClassLevelPurposesPtr(&c, a.ClassLevelTo) {
				if pv := viewOfPurpose(lp); pv != nil {
					v.LevelAdds = append(v.LevelAdds, *pv)
				}
			}
			if zone == game.ZoneBattlefield {
				v.LevelAnthems = anthemViews(g.ClassLevelAnthems(&c, a.ClassLevelTo))
			}
		}
		// #1594: a computed life component (War Room's "pay life
		// equal to the number of colors in your commanders' color
		// identity") is priced for the controller now, through the
		// function the engine charges with, so the chip shows what an
		// activation would cost this player at this moment.
		if life, ok := g.AbilityLifeCostLocked(caster, c.InstanceID, a.Cost); ok {
			v.LifeCost = life
			if a.Cost.LifeX {
				v.LifeCostX = true
				v.LifeXMax = max(0, g.LifeXCeilingLocked(g.PlayerByIDForEffect(caster), a.Cost, life, game.MaxAnnouncedX))
			}
		}
		// CR 606.3 is carried by the loyalty component itself, so a
		// catalog entry doesn't have to remember to set SorcerySpeed
		// — but the client greys on this flag, so stamp it.
		if a.Cost.Loyalty != nil {
			v.SorcerySpeed = true
		}
		// #1208, CR 602.5d / CR 606.3: the row's own timing verdict,
		// from the one read ActivateCatalogAbility and internal/legal
		// ask. Not derived from SorcerySpeed above — a per-player
		// statement can open a sorcery-speed row (The Wandering
		// Emperor, Leonin Shikari) or shut an instant-speed one, and
		// the printed clause says neither.
		if !g.ActivationTimingOpenLocked(caster, c, zone, game.ActivationAbilityOf(a)) {
			v.TimingClosed = true
		}
		// #743: the same closure ActivateCatalogAbility gates on,
		// with the controller as "you" — `caster` is the permanent's
		// controller here (stampActivatedAbilities).
		if a.Condition != nil && !a.Condition(g, caster, c.InstanceID) {
			v.ConditionUnmet = true
		}
		// #1181: the same reader ActivateCatalogAbility refuses on and
		// internal/legal drops the move for.
		if g.AbilityExhausted(caster, c.InstanceID, a) {
			v.Exhausted = true
		}
		// CR 702.193a (#4527): a power-up ability already activated,
		// the reader ActivateCatalogAbility and internal/legal share.
		v.PowerUpUsed = g.PowerUpUsed(&c, a)
		// #5221, CR 602.5b: a plain "Activate only once" already spent,
		// the reader ActivateCatalogAbility and internal/legal share.
		v.OnceUsed = g.OnlyOnceSpentFor(caster, c, zone, a)
		// #4980: the resolutions so far of a row that adds mana on one
		// of them, from the tally the card's effect reads.
		if a.Purpose.ResolutionMana != nil {
			v.ResolvedThisTurn = g.ResolvedThisTurn(c.InstanceID, a.Label)
		}
		// ADR 0155 Decision 7: a once-each-turn lent row already used.
		if g.BorrowedRowSpentLocked(c.InstanceID, origins.At(i)) {
			v.Exhausted = true
		}
		// CR 702.142a (#2697): which half of a boast ability's
		// instruction fails, from the one gate the engine and the
		// enumerator read.
		v.BoastBlocked = g.BoastBlockLocked(&c, a).String()
		// #1210, CR 602.5: the board-wide "can't be activated"
		// gate's reason, from the one function the engine and the
		// enumerator call. Behind the fast negative taken once for
		// the whole card, because almost no board restricts anything.
		// The identity is ActivationAbilityOf's, the one the engine and
		// the enumerator build, so a restriction keyed on a keyword bit
		// (power-up, cycling: Stabilizer, #5843) greys the same rows
		// the engine refuses.
		if restricted {
			v.CantActivate = g.CantActivateReasonLocked(caster, c, zone, game.ActivationAbilityOf(a))
		}
		// ADR 0129 §8: the energy component, and the refusal's own text
		// when the controller is short of the printed part (CR 118.3),
		// from the predicate ActivateCatalogAbility refuses with. An X
		// row is short only when even X = 0 cannot be paid.
		v.EnergyCost = a.Cost.Energy
		v.EnergyCostX = a.Cost.EnergyX
		if v.CantActivate == "" && a.Cost.Energy > 0 {
			if short := game.EnergyShortfall(g.PlayerByIDForEffect(caster), a.Cost.Energy); short != nil {
				v.CantActivate = short.Error()
			}
		}
		// S7-12: a "−N" spark cost the controller is short of counters for.
		if v.CantActivate == "" && a.Cost.PlayerCounter != nil {
			if short := game.PlayerCounterShortfall(g.PlayerByIDForEffect(caster), a.Cost.PlayerCounter); short != nil {
				v.CantActivate = short.Error()
			}
		}
		if a.Cost.SacrificeOther != nil {
			v.SacrificeLabel = a.Cost.SacrificeOther.Label
			v.SacrificeOptions = sacrificeCostOptions(g, caster, a.Cost.SacrificeOther, c.InstanceID, a.Cost.SacrificeSelf || a.Cost.ReturnSelf || a.Cost.BottomSelf)
			if a.DividesSacrificedKeywords && v.SacrificeOptions != nil {
				// S82 GAP12: what each candidate would divide.
				v.DivideKeywords = divideKeywordOptions(g, v.SacrificeOptions.Cards)
			}
			if a.Cost.SacrificeAll {
				// #6208: "Sacrifice all lands you control" — the engine's
				// own set, the one ActivateCatalogAbility will take, as a
				// demand of exactly that many, exactly as the cast path's
				// #2097 cost ships it. The client confirms instead of
				// picking, and an empty set is still a payment.
				all := g.SacrificeAllCandidatesForEffect(caster, a.Cost.SacrificeOther)
				v.SacrificeOptions = &LegalTargetsView{Min: len(all), Max: len(all), All: true, Cards: cardIDStrings(all)}
			}
		}
		if a.Cost.Crew > 0 {
			v.CrewCost = a.Cost.Crew
			v.CrewOptions, v.CrewPower = crewOptions(g, caster, uuid.Nil, game.CostPowerCrew)
		}
		if a.Cost.Saddle > 0 {
			v.CrewCost = a.Cost.Saddle
			v.Saddle = true
			v.CrewOptions, v.CrewPower = crewOptions(g, caster, c.InstanceID, game.CostPowerSaddle)
		}
		if a.Cost.TapPower > 0 {
			// S82: Mossbridge Troll's cost rides the crew fields too.
			v.CrewCost = a.Cost.TapPower
			v.TapPower = true
			v.CrewOptions, v.CrewPower = crewOptions(g, caster, c.InstanceID, 0)
		}
		v.CounterCostView = counterCostView(g, caster, game.CounterCostHolder(c.InstanceID, a.Cost.RemoveCounters, origins.At(i)), a.Cost.RemoveCounters, a.Cost.AddCounter)
		if a.Cost.DemandsX() {
			v.DemandsX = true
			v.MinX = a.Cost.FloorX()
			v.XSlots = a.Cost.XSlots()
		}
		// #917 / #916: the "or 2 life" half of the announcement.
		v.PhyrexianSymbols, v.PhyrexianGranted = lifePayableSymbolsIn(g, caster, a.Cost.Mana)
		// #1190: the row shows what AbilityManaCostForEffect actually
		// charges, not the printed string alone — `caster` is the
		// permanent's controller here, the same activator the
		// activation path prices for. Left nil (falls back to
		// ManaCost) on a pricing error rather than guessing; a card
		// with no cost modifier reaching it renders byte-identical to
		// ManaCost, which is nearly every ability in the catalog.
		// #5382: and a row that prints no mana at all is stamped when an
		// activation cost increase (Skyseer's Chariot) charges it some —
		// still nil for every untaxed {T}-only row, so those render
		// exactly as before.
		if g.AbilityChargesManaForEffect(caster, c, zone, a, nil) {
			if charged, err := g.AbilityManaCostForEffect(caster, c, zone, a); err == nil {
				s := charged.String()
				v.ChargedManaCost = &s
			}
		}
		if dc := a.Cost.DiscardCards; dc != nil && (dc.N > 0 || dc.CountFromX) {
			v.DiscardCostN = dc.N
			v.DiscardCostCountFromX = dc.CountFromX
			v.DiscardCostManaValueX = dc.ManaValueX
			v.DiscardCostDifferentNames = dc.DifferentNames
			v.DiscardCostSameName = dc.SameName
			v.DiscardCostLabel = dc.Label
			// ADR 0109 §7: a random clause has nothing to pick, so it
			// stamps the flag and no options.
			v.DiscardCostRandom = dc.Random
			v.DiscardCostOptions = cardIDStrings(g.DiscardCostOptionsForEffect(caster, c.InstanceID, dc))
		}
		// #2598: the reveal component, off the walk the engine validates
		// against (RevealCardsOptionsForEffect).
		if rc := a.Cost.RevealCards; rc != nil {
			v.RevealCostN = rc.N
			v.RevealCostLabel = rc.Label
			v.RevealCostCountFromX = rc.CountFromX
			v.RevealCostOptions = cardIDStrings(g.RevealCardsOptionsForEffect(caster, c.InstanceID, rc))
		}
		v.RevealHandCost = a.Cost.RevealHand
		// ADR 0109 §7 (#1902): the two library components, off the
		// walk the engine validates against.
		if n := a.Cost.PutFromHandOnLibraryTop; n > 0 {
			v.TopCostN = n
			v.TopCostLabel = topCostLabel(n)
			v.TopCostOptions = cardIDStrings(g.PutOnTopCostOptionsForEffect(caster, c.InstanceID, n))
		}
		v.LibraryExileCostN = a.Cost.ExileFromLibraryTop
		// #3845: the mill component, and the refusal's own text when
		// the library is short (CR 701.17b), from the predicate
		// ActivateCatalogAbility refuses with.
		v.MillCost = a.Cost.Mill
		if v.CantActivate == "" && a.Cost.Mill > 0 {
			if short := g.MillCostShortfall(caster, a.Cost.Mill); short != nil {
				v.CantActivate = short.Error()
			}
		}
		// #1297: the exile-N-cards component, off the walk the engine
		// validates against — the mana view's four fields, one ability
		// kind over.
		if ec := a.Cost.ExileCards; ec != nil && (ec.N > 0 || ec.CountOpponents) {
			v.ExileCostN = g.ExileCostCountForEffect(caster, ec)
			v.ExileCostLabel = ec.Label
			v.ExileCostOptions = cardIDStrings(g.ExileCostOptionsForEffect(caster, c.InstanceID, ec))
			v.ExileCostZone = string(ec.Zone())
			v.ExileCostToLibraryBottom = ec.ToLibraryBottom
			v.ExileCostManaValueX = ec.ManaValueX
			v.ExileCostSingleGraveyard = ec.SingleGraveyard
		}
		if ec := a.Cost.ExileCards; ec != nil && ec.AnyNumber {
			v.ExileCostAnyNumber = true
			v.ExileCostLabel = ec.Label
			v.ExileCostOptions = cardIDStrings(g.ExileCostOptionsForEffect(caster, c.InstanceID, ec))
			v.ExileCostZone = string(ec.Zone())
			if st := ec.SymbolTotal; st != nil {
				v.ExileCostSymbolColor = st.Color
				v.ExileCostSymbolMin = st.AtLeast
			}
			v.ExileCostManaValueMin = ec.ManaValueAtLeast
			if v.CantActivate == "" && !g.ExileCostPayableForEffect(caster, c.InstanceID, ec) {
				v.CantActivate = "Your graveyard does not hold enough to exile for this cost."
			}
		}
		// #1213: the return-to-hand component, stamped from the same
		// walk the engine validates against.
		if rc := a.Cost.ReturnToHand; !rc.Empty() {
			v.ReturnLabel = rc.Label
			v.ReturnOptions = returnCostOptions(g, caster, c.InstanceID, rc)
		}
		// #1600: the exile-a-permanent component, the return's sibling,
		// stamped from the same kind of walk.
		if ec := a.Cost.ExilePermanents; !ec.Empty() {
			v.ExilePermanentLabel = ec.Label
			v.ExilePermanentOptions = exilePermanentCostOptions(g, caster, c.InstanceID, ec)
			v.ExilePermanentTotalManaValueX = game.ExileTotalManaValueX(ec)
			// #5401: with nothing to exile no X can be paid (CR 118.3).
			if v.CantActivate == "" && v.ExilePermanentTotalManaValueX && len(v.ExilePermanentOptions.Cards) < ec.Count {
				v.CantActivate = "Nothing you control can be exiled for this cost."
			}
		}
		// #4799: the unattach component, from the walk the engine
		// validates against.
		if n := a.Cost.UnattachEquipment; n > 0 {
			v.UnattachLabel = unattachCostLabel(c)
			v.UnattachOptions = unattachCostOptions(g, c.InstanceID, n)
		}
		// #4684: the blight component, from the walk the engine
		// validates against. The activator is the viewer of this row.
		if n := a.Cost.Blight; n > 0 {
			v.Blight = n
			v.BlightOptions = &LegalTargetsView{Min: 1, Max: 1, Cards: cardIDStrings(g.BlightOptionsForEffect(caster))}
		}
		// S9-12: "Blight X" — the same picker, and the X ceiling.
		if a.Cost.BlightX {
			v.BlightX = true
			v.BlightXMax = g.BlightXCeilingForEffect(caster)
			v.BlightOptions = &LegalTargetsView{Min: 0, Max: 1, Cards: cardIDStrings(g.BlightOptionsForEffect(caster))}
		}
		// #1310: the waterbend clause, sized against the same priced
		// cost the activation path charges. X is not announced yet,
		// so a Waterbend {X} ships Max 0 and DemandsX and the client
		// sizes the picker from the X it collects first.
		if wb := a.Cost.Waterbend; !wb.Empty() {
			budget := 0
			if priced, err := g.AbilityManaCostForEffect(caster, c, zone, a); err == nil {
				budget = game.WaterbendBudget(wb, priced, 0)
			}
			v.Waterbend = viewOfWaterbend(g, caster, game.AbilityWaterbendExclusion(c.InstanceID, a.Cost), wb, budget)
		}
		// #759: the tap-another component, from the same walk.
		if tc := a.Cost.TapOthers; !tc.Empty() {
			v.TapOthersLabel = tc.Label
			v.TapOthersOptions = tapOthersCostOptions(g, caster, c.InstanceID, tc, a.Cost.Tap)
			// #5669: the untap form, and a tapped source it frees.
			v.TapOthersUntap = game.TapOthersUntaps(tc)
			v.TapOthersFreesSource = v.TapOthersUntap && a.Cost.Tap && c.Tapped &&
				slices.Contains(v.TapOthersOptions.Cards, c.InstanceID.String())
		}
		// #4566: each branch of an either/or cost, off the walks the
		// engine validates the folded cost against.
		v.CostBranches = abilityCostBranchViews(g, caster, c.InstanceID, a.Cost)
		if a.Targets != nil {
			v.TargetMode = a.Targets.Mode
			// #662: an activated ability's source is the permanent
			// that has it, so the picker hides a creature with
			// protection from that permanent's colour or type.
			v.LegalTargets = abilityLegalTargets(g, abilitySrc, a.Targets)
			v.Clauses = viewOfClauses(g, abilitySrc, a.Targets)
			// #4799: a division read from the unattach pick, per pick.
			if v.UnattachOptions != nil {
				stampUnattachDivide(g, v.LegalTargets, abilitySrc, a.Targets, v.UnattachOptions.Cards)
				for i := range v.Clauses {
					stampUnattachDivide(g, &v.Clauses[i], abilitySrc, a.Targets.Clause(i), v.UnattachOptions.Cards)
				}
			}
			v.TargetChargedManaCosts = targetChargedManaCosts(g, caster, c, zone, a, v.LegalTargets)
		}
		// #764: a modal activated ability announces its modes with
		// its targets, so the menu needs the same picker a modal
		// spell's hand card gets.
		if a.Modes != nil {
			v.Modes = viewOfModeSpec(g, g.ModeQueryForSourceForEffect(c, caster), abilitySrc, a.Modes, game.ModeAbilityOf(c, a.Label))
		}
		out = append(out, v)
	}
	return out
}

// cardIDStrings renders a list of instance IDs for the wire.
func cardIDStrings(ids []uuid.UUID) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

// crewOptions is the set of creatures that can pay a crew cost right
// now: untapped creatures the activator controls (CR 702.122a).
//
// Not built through abilityLegalTargets, and that is the point: crew
// does not TARGET. Routing it through the targeting machinery would
// apply the CR 702 keyword gate, and a hexproof creature you control
// can crew your Vehicle exactly as a hexproof creature you control
// can be sacrificed to a cost. The same reasoning keeps sacrifice
// costs off targetLegalLocked in the engine.
//
// Summoning-sick creatures are included deliberately — tapping to
// crew is not paying a {T} cost (CR 702.122b). Caller must hold g.mu.
//
// The second result is what each offered creature counts for when it
// pays this cost, keyed by card ID (ADR 0186 Decision 6): the same
// Card.CountedPower the engine's validateCrewCostLocked sums, so the
// client's running total and the server's agree. use is
// game.CostPowerCrew or game.CostPowerSaddle. Nil when nobody is offered.
func crewOptions(g *game.Game, caster, except uuid.UUID, use game.CostPowerUse) (*LegalTargetsView, map[string]int) {
	out := &LegalTargetsView{Min: 1, Max: 0}
	var counted map[string]int
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != caster || !c.IsCreature() || c.Tapped || c.InstanceID == except {
			continue
		}
		// CR 702.122d: a creature that can't crew Vehicles is not
		// offered for a crew cost (Intercessor's Arrest, #5673). A
		// saddle cost still offers it.
		if use == game.CostPowerCrew && !game.CanCrewVehicles(&c) {
			continue
		}
		id := c.InstanceID.String()
		out.Cards = append(out.Cards, id)
		if counted == nil {
			counted = make(map[string]int)
		}
		counted[id] = c.CountedPower(use)
	}
	return out, counted
}

// counterCostOptions projects game.CounterCostOptionsForEffect — the
// one candidate walk the engine validates against and the move
// enumerator expands — so the client's picker, the bots and the
// engine cannot disagree about which permanent pays (#625). NOT
// abilityLegalTargets: that is the targeting walk, and a cost does
// not target (CR 601.2h), so it would hide a shrouded planeswalker
// the engine accepts — the same rule sacrificeCostOptions follows.
// Its own shape rather than sacrificeCostOptions' LegalTargetsView
// because each option carries the counter kinds that could pay.
// Caller must hold g.mu.
// counterCostView projects the counter components of one ability's
// cost. ONE function for both ability kinds (#789), for the same
// reason there is one view struct and one validator: an activated
// ability's charge counter and a mana ability's are the same
// component, and two projections would be two chances to disagree
// about what the client may offer. Caller must hold g.mu.
func counterCostView(g *game.Game, caster, sourceID uuid.UUID, rc *game.CounterRemovalCost, ac *game.CounterAddCost) CounterCostView {
	var v CounterCostView
	// #6085: a removal whose count is the announced X has no picker of
	// its own; the X picker is the payment (game.CounterCountIsX).
	if rc != nil && !game.CounterCountIsX(rc) && (rc.N > 0 || rc.Variable) {
		v.CounterCostN = rc.N
		v.CounterCostKind = rc.Counter
		v.CounterCostSelf = rc.From == nil
		v.CounterCostAmong = rc.Among
		v.CounterCostVariable = rc.Variable
		if rc.From != nil {
			v.CounterCostLabel = rc.From.Label
		}
		v.CounterCostOptions = counterCostOptions(g, caster, sourceID, rc)
		if rc.Variable {
			// The ceiling the picker's stepper needs, from the same
			// walk the engine validates against — so a player can
			// never name a number the server then refuses.
			v.CounterCostMax = g.MaxCounterPaymentForEffect(caster, sourceID, rc)
			if rc.All {
				// All of them: the stepper has nothing to choose.
				v.CounterCostN = v.CounterCostMax
			}
		}
	}
	if ac != nil && ac.N > 0 {
		v.CounterCostAdd = ac.N
		v.CounterCostAddKind = ac.Counter
		// CR 118.3: the only way an add-a-counter cost is unpayable.
		v.CounterAddBlocked = !g.CanPlaceCounterForEffect(caster, sourceID, ac)
	}
	return v
}

func counterCostOptions(g *game.Game, caster, sourceID uuid.UUID, rc *game.CounterRemovalCost) []CounterCostOptionView {
	opts := g.CounterCostOptionsForEffect(caster, sourceID, rc)
	if len(opts) == 0 {
		return nil
	}
	out := make([]CounterCostOptionView, 0, len(opts))
	for _, o := range opts {
		ov := CounterCostOptionView{CardID: o.CardID.String()}
		for _, k := range o.Kinds {
			ov.Kinds = append(ov.Kinds, CounterKindCount{Kind: k.Kind, Count: k.Count})
		}
		out = append(out, ov)
	}
	return out
}

// abilityLegalTargets is the legal set for an ability's TARGET
// clause. It applies the targeting gate (hexproof, shroud), so it is
// only for clauses whose text says "target". A cost clause goes
// through sacrificeCostOptions instead. Caller must hold g.mu.
func abilityLegalTargets(g *game.Game, src game.TargetSource, spec *game.TargetSpec) *LegalTargetsView {
	lt := g.LegalTargetsForEffect(src, spec)
	v := abilityClauseView(lt, spec)
	stampTargetSetRule(g, v, lt.Cards, spec)
	// #1657: the division too. abilityClauseView never carried it, so
	// a single-clause divided ability (Mogg Mob) reached the client
	// with no `divide` and the picker never asked for the split the
	// gate demands for two or more targets.
	stampDivideAmount(g, v, src, "", spec)
	return v
}

// unattachCostLabel is an unattach component's words without the verb:
// "an Equipment from <the source's name>".
func unattachCostLabel(c game.Card) string {
	return "an Equipment from " + c.Name
}

// unattachCostOptions is the Equipment that could pay an
// UnattachEquipment cost of `n` right now (#4799), min and max both n.
// Caller must hold g.mu.
func unattachCostOptions(g *game.Game, sourceID uuid.UUID, n int) *LegalTargetsView {
	return &LegalTargetsView{Min: n, Max: n, Cards: cardIDStrings(g.UnattachCostOptionsForEffect(sourceID))}
}

// stampUnattachDivide writes divide.by_unattach onto a divided clause
// whose amount rule may read the unattach pick (#4799): the amount the
// rule answers for each candidate, read as the gate will read it
// (game.DivideAmountArgs.Unattached). A clause that divides a fixed or
// X amount is left alone. Caller must hold g.mu.
func stampUnattachDivide(g *game.Game, v *LegalTargetsView, src game.TargetSource, spec *game.TargetSpec, candidates []string) {
	if v == nil || v.Divide == nil || spec == nil || spec.Divide == nil || spec.Divide.AmountKey.IsZero() {
		return
	}
	args := game.DivideAmountArgs{Controller: src.Controller}
	if src.Object != nil {
		args.Source = src.Object.InstanceID
	}
	by := make(map[string]int, len(candidates))
	for _, raw := range candidates {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		args.Unattached = []uuid.UUID{id}
		by[raw] = g.DivideAmountForEffect(spec.Divide, args).TotalFor(0)
	}
	if len(by) > 0 {
		v.Divide.ByUnattach = by
	}
}

// targetChargedManaCosts prices an activation of `a` once per legal
// target, for ActivatedAbilityView.TargetChargedManaCosts (#1296). Nil
// unless the price reads the target and the ability is the one shape
// a per-target price describes exactly: a mana cost, one clause, one
// pick, no modes. A target whose price cannot be computed is left out
// rather than guessed, which the client reads as "no price for this
// one" and falls back to charged_mana_cost.
//
// Caller must hold g's read lock.
func targetChargedManaCosts(g *game.Game, caster uuid.UUID, c game.Card, zone game.ZoneKind, a game.ActivatedAbilityShape, legal *LegalTargetsView) map[string]string {
	if legal == nil || a.Modes != nil || a.Targets == nil ||
		a.Targets.ClauseCount() != 1 || legal.Max != 1 || legal.CountFromX {
		return nil
	}
	if !g.AbilityPriceReadsTargetsForEffect(a) {
		return nil
	}
	out := map[string]string{}
	price := func(kind game.TargetRefKind, raw string) {
		id, err := uuid.Parse(raw)
		if err != nil {
			return
		}
		charged, err := g.AbilityManaCostForTargetsForEffect(caster, c, zone, a, []game.TargetRef{{Kind: kind, ID: id}})
		if err != nil {
			return
		}
		out[raw] = charged.String()
	}
	for _, id := range legal.Cards {
		price(game.TargetCard, id)
	}
	for _, id := range legal.Players {
		price(game.TargetPlayer, id)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// castSourceOf is the TargetSource for a card a player is about to
// cast: the card itself, looked up by the wire instance ID the view
// carries. Falls back to the chooser alone when the ID does not
// resolve, which is the same posture every other lookup in this file
// takes for a card that has moved under the projection.
func castSourceOf(g *game.Game, caster uuid.UUID, instanceID string) game.TargetSource {
	id, err := uuid.Parse(instanceID)
	if err != nil {
		return game.SourceChooser(caster)
	}
	// #3823: the live card, not a copy. The copy escaped through the
	// source, a kilobyte on the heap per cast surface per frame, and
	// the target walk only reads it under the lock the view holds.
	c, ok := g.LookupCardPtrForEffect(id)
	if !ok {
		// #3955: a card outside the game is in no indexed zone, and its
		// colours still decide whether a protected creature is a legal
		// target of the spell it would become.
		if oc, found := g.LookupOutsideCardForEffect(id); found {
			return game.SourceCast(caster, &oc)
		}
		return game.SourceChooser(caster)
	}
	// #4869, CR 601.2a: the card being cast is not its own target.
	return game.SourceCast(caster, c)
}

// sacrificeCostOptions is the set of permanents that can pay an
// ability's "sacrifice another" cost, for both activated and mana
// abilities.
//
// It uses SpecCandidatesForEffect, not the targeting gate: paying a
// cost doesn't target (CR 601.2h), so a shrouded creature you control
// can still be sacrificed. The engine validates the payment the same
// way (activated.go). A sacrifice cost can only be paid with
// permanents you control (CR 701.21a), and the spec walk doesn't know
// that, so this filters to the controller. Caller must hold g.mu.
//
// #747: Min / Max are the clause's count (game.SacrificeCostCount) —
// "Sacrifice three Foods" ships 3 / 3 — and the cards come in
// game.SacrificePaymentOrderForEffect's order (tokens first, then
// lower mana value, then the source last, then board order), which is
// the order the legal enumerator takes its payment from. The client's
// "Choose for me" button takes the first N of this list, so it picks
// what a bot would. `sourceID` is the ability's source (uuid.Nil for a
// spell's additional cost); `selfToo` drops the source from the list
// when the cost also sacrifices it, because the engine refuses paying
// one permanent twice.
func sacrificeCostOptions(g *game.Game, controller uuid.UUID, spec *game.TargetSpec, sourceID uuid.UUID, selfToo bool) *LegalTargetsView {
	// #3275: the controller's permanents that can be sacrificed.
	var ids []uuid.UUID
	for _, id := range g.SacrificeCostCandidatesForEffect(controller, sourceID, spec) {
		if (selfToo || spec.ExcludeSource) && id == sourceID {
			continue
		}
		if !g.AttachedToSourceOKForEffect(spec, sourceID, id) {
			continue
		}
		ids = append(ids, id)
	}
	// #1213: the bounds come from the one function the announce path
	// validates against and the enumerator pays from, so the picker
	// cannot enforce a count the engine refuses (#544). A VARIABLE
	// clause ships its real bounds — "one or more" is min 1 with max
	// 0 (LegalTargetsView's "unbounded"), "any number" (a cast's
	// additional cost, ADR 0100 §3) is min 0 with max 0, and
	// "Sacrifice X" ships CountFromX so the client knows the count is
	// the X it is about to announce rather than a number it picks.
	lo, hi := game.SacrificeCostBounds(spec, 0)
	out := &LegalTargetsView{Min: lo, Max: hi, CountFromX: spec != nil && spec.CountFromX}
	ordered := g.SacrificePaymentOrderForEffect(ids, sourceID)
	for _, id := range ordered {
		out.Cards = append(out.Cards, id.String())
	}
	// #2526: a set rule ("a Swamp and a Forest") ships its entries so the
	// picker can hold confirm until the picks fill them all.
	out.EachOf = setGroupsView(g.SacrificeSetGroupsForEffect(sourceID, spec, ordered))
	// #3940: a difference rule ("three artifact tokens with different
	// names") ships each option's key under the target picker's own
	// field, so the cost picker can grey a permanent whose key an earlier
	// pick holds. Every option has a key: one without can't pay (CR
	// 201.2b) and was never listed.
	if spec != nil && spec.Different != nil {
		out.Different = setRuleView(spec.Different.Label, g.TargetDifferenceKeysForEffect(spec, ordered))
	}
	return out
}

// costSetGroupsView is the each_of of a non-sacrifice cost clause with a
// set rule (ADR 0135 §2: a hand discard), over the candidates the view
// already lists, in their order. Nil without a rule.
func costSetGroupsView(g *game.Game, spec *game.TargetSpec, zone game.ZoneKind, cards []string) []SacrificeGroupView {
	if len(game.SacrificeSetKinds(spec)) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(cards))
	for _, s := range cards {
		if id, err := uuid.Parse(s); err == nil {
			ids = append(ids, id)
		}
	}
	return setGroupsView(g.CostSetGroupsForEffect(spec, zone, ids))
}

// setGroupsView is the wire shape of a set rule's groups.
func setGroupsView(groups []game.SacrificeSetGroup) []SacrificeGroupView {
	var out []SacrificeGroupView
	for _, grp := range groups {
		gv := SacrificeGroupView{Label: grp.Label}
		for _, id := range grp.Candidates {
			gv.Cards = append(gv.Cards, id.String())
		}
		out = append(out, gv)
	}
	return out
}

// returnCostOptions is sacrificeCostOptions one verb over (#1213):
// the permanents that could pay a return-to-hand cost right now, in
// the same payment order, with the same min / max convention — so the
// client reuses one picker and its "Choose for me" button fills with
// what the legal enumerator would have paid.
//
// The walk is the engine's own (ReturnToHandOptionsForEffect), so an
// option offered here is one validateReturnToHandCostLocked accepts.
//
// Caller must hold g.mu.
func returnCostOptions(g *game.Game, controller, sourceID uuid.UUID, rc *game.ReturnToHandCost) *LegalTargetsView {
	if rc.Empty() {
		return nil
	}
	ids := g.ReturnToHandOptionsForEffect(controller, sourceID, rc)
	out := &LegalTargetsView{Min: rc.Count, Max: rc.Count}
	// #6122: "return X <permanents>" (Infernal Harvest) — any number of
	// the options, none included, and the number picked is the cast's
	// x_value, as for "sacrifice X" (count_from_x).
	if game.ReturnToHandCountFromX(rc) {
		out = &LegalTargetsView{Min: 0, Max: len(ids), CountFromX: true}
	}
	for _, id := range g.SacrificePaymentOrderForEffect(ids, sourceID) {
		out.Cards = append(out.Cards, id.String())
	}
	return out
}

// exilePermanentCostOptions is returnCostOptions one destination over
// (#1600): the permanents that could pay an exile-a-permanent cost
// right now, in payment order, min and max both the clause's count. The
// walk is the engine's own (ExilePermanentsOptionsForEffect), so an
// option offered here is one validateExilePermanentsCostLocked accepts.
//
// Caller must hold g.mu.
//
// ADR 0137's amendment (#2709) adds craft's variants, each in a shape
// the picker already reads or one beside it: an open count ("one or
// more") is min Count, max 0; "a Dinosaur, a Merfolk, a Pirate, and a
// Vampire" is each_of, the sacrifice set rule's groups (#2526); "two
// that share a card type" is `shares`, every candidate's card types.
func exilePermanentCostOptions(g *game.Game, controller, sourceID uuid.UUID, ec *game.ExilePermanentsCost) *LegalTargetsView {
	if ec.Empty() {
		return nil
	}
	ids := g.SacrificePaymentOrderForEffect(g.ExilePermanentsOptionsForEffect(controller, sourceID, ec), sourceID)
	lo, hi := game.ExilePermanentsCostBounds(ec)
	out := &LegalTargetsView{Min: lo, Max: hi}
	for _, id := range ids {
		out.Cards = append(out.Cards, id.String())
	}
	for _, grp := range g.ExileSubtypeGroupsForEffect(controller, sourceID, ec, ids) {
		out.EachOf = append(out.EachOf, SacrificeGroupView{Label: grp.Label, Cards: cardIDStrings(grp.Candidates)})
	}
	if ec.ShareCardType {
		out.Shares = &TargetSharesView{Label: "share a card type", Keys: map[string][]string{}}
		for _, grp := range g.ExileSharedTypeGroupsForEffect(controller, ec, ids) {
			for _, id := range grp.Candidates {
				out.Shares.Keys[id.String()] = append(out.Shares.Keys[id.String()], grp.CardType)
			}
		}
	}
	return out
}

// tapOthersCostOptions is returnCostOptions for a TapOthers component
// (#759): the untapped permanents that could be tapped to pay it, in
// the same payment order, with min and max both the clause's count.
//
// `alsoTapsSource` is the CR 118.3 rule the engine enforces where the
// {T} symbol and this clause meet on one ability: the source is
// tapped by its own half of the cost and cannot be named for the
// other. Filtering it here keeps the picker from offering a choice
// the server refuses.
func tapOthersCostOptions(g *game.Game, controller, sourceID uuid.UUID, tc *game.TapOthersCost, alsoTapsSource bool) *LegalTargetsView {
	if tc.Empty() {
		return nil
	}
	ids := g.TapOthersOptionsForEffect(controller, sourceID, tc)
	// #5669: the untap form on a cost that also taps its source. The
	// source pays both in either order (CR 601.2h), so it is offered
	// whatever its state, on the engine's own terms.
	if alsoTapsSource && game.TapOthersUntaps(tc) {
		alsoTapsSource = false
		ids = slices.DeleteFunc(ids, func(id uuid.UUID) bool { return id == sourceID })
		if g.UntapOthersSourcePaysForEffect(controller, sourceID, tc) {
			ids = append(ids, sourceID)
		}
	}
	lo, hi := game.TapOthersCostBounds(tc, 0)
	out := &LegalTargetsView{Min: lo, Max: hi, CountFromX: game.TapOthersCountFromX(tc)}
	for _, id := range g.SacrificePaymentOrderForEffect(ids, sourceID) {
		if alsoTapsSource && id == sourceID {
			continue
		}
		out.Cards = append(out.Cards, id.String())
	}
	// #3961: "tap any number" is bounded by what could pay it, min 0.
	if game.TapOthersAnyNumber(tc) {
		out.Max = len(out.Cards)
	}
	return out
}

// abilityClauseView converts a candidate set for one ability clause
// into its wire form.
func abilityClauseView(lt game.LegalTargets, spec *game.TargetSpec) *LegalTargetsView {
	// Min / Max come off the spec, exactly as the cast-time path
	// stamps them (viewOfLegalTargets). Omitting them shipped every
	// ability clause to the client as min 0 / max 0 — "unbounded,
	// confirm with nothing picked" — which is right for no clause
	// the catalog actually declares. Teferi's "up to one target"
	// is the first clause whose Min is genuinely 0, so the
	// difference became visible.
	//
	// The clause marks travel too: a lone clause an opponent chooses
	// (Nova Pentacle, #2055) or the engine draws at random (Goblin Test
	// Pilot, #4051) is one the client's walk skips. Without them the
	// picker opened and the announcement it sent was refused.
	out := &LegalTargetsView{Min: spec.Min, Max: spec.Max, ChosenByOpponent: spec.ChosenByOpponent, AtRandom: spec.AtRandom, Harmful: spec.Harmful, Beneficial: spec.Beneficial}
	for _, id := range lt.Players {
		out.Players = append(out.Players, id.String())
	}
	for _, id := range lt.Cards {
		out.Cards = append(out.Cards, id.String())
	}
	return out
}

// filterToController drops card IDs not controlled by the given
// player. Caller must hold g.mu.
func filterToController(g *game.Game, ids []string, controller uuid.UUID) []string {
	out := ids[:0]
	for _, id := range ids {
		parsed, err := uuid.Parse(id)
		if err != nil {
			continue
		}
		if c, ok := g.LookupCardForEffect(parsed); ok && c.Controller == controller {
			out = append(out, id)
		}
	}
	return out
}

// graveyardCostOrder puts the string IDs of cards in `caster`'s
// graveyard into game.GraveyardCostOrderForEffect's order (#9889). An
// ID that does not parse is left where it was, after the rest.
func graveyardCostOrder(g *game.Game, caster uuid.UUID, ids []string) []string {
	if len(ids) < 2 {
		return ids
	}
	parsed := make([]uuid.UUID, 0, len(ids))
	var rest []string
	for _, s := range ids {
		id, err := uuid.Parse(s)
		if err != nil {
			rest = append(rest, s)
			continue
		}
		parsed = append(parsed, id)
	}
	return append(cardIDStrings(g.GraveyardCostOrderForEffect(caster, parsed)), rest...)
}

// floorExilePayDefault is the picker's "Choose for me" set for such an
// offer (#9954): the engine's cheapest sufficient pick over `ordered`
// (game.ExileCostCheapestSufficientForEffect, the walk the validator's
// FloorMet judges), or nil when the options can't reach the floor.
func floorExilePayDefault(g *game.Game, caster uuid.UUID, ec *game.ExileCost, ordered []uuid.UUID) []string {
	if ec == nil || len(ordered) == 0 {
		return nil
	}
	pick, ok := g.ExileCostCheapestSufficientForEffect(caster, ec, ordered)
	if !ok || len(pick) == 0 {
		return nil
	}
	return cardIDStrings(pick)
}

// withoutID drops one instance ID from a candidate list. Escape's
// "N OTHER cards from your graveyard" is the only caller: every
// other cost component is paid out of a zone the spell being cast
// has already left.
func withoutID(ids []string, drop string) []string {
	if drop == "" {
		return ids
	}
	out := ids[:0]
	for _, id := range ids {
		if id != drop {
			out = append(out, id)
		}
	}
	return out
}

// viewOfMeldedFrom projects a melded permanent's two cards (ADR 0145).
// nil for every other card.
func viewOfMeldedFrom(c *game.Card) []CardFaceView {
	if !game.IsMeldedPtr(c) {
		return nil
	}
	out := make([]CardFaceView, 0, len(c.MeldedFrom))
	for _, part := range c.MeldedFrom {
		v := CardFaceView{
			Name:      part.Name,
			TypeLine:  part.TypeLine,
			ManaCost:  part.ManaCost,
			Power:     part.Power,
			Toughness: part.Toughness,
		}
		if part.ScryfallID != "" {
			v.Image = fmt.Sprintf("/cards/%s/image", part.ScryfallID)
		}
		out = append(out, v)
	}
	return out
}

// viewOfUnderneath projects the cards underneath an object, bottom first
// (S82 seam S10-12, ADR 0235). nil for an object with none.
func viewOfUnderneath(c *game.Card) []CardFaceView {
	if len(c.Underneath) == 0 {
		return nil
	}
	out := make([]CardFaceView, 0, len(c.Underneath))
	for _, part := range c.Underneath {
		v := CardFaceView{
			Name:      part.Name,
			TypeLine:  part.TypeLine,
			ManaCost:  part.ManaCost,
			Power:     part.Power,
			Toughness: part.Toughness,
		}
		if part.ScryfallID != "" {
			v.Image = fmt.Sprintf("/cards/%s/image", part.ScryfallID)
		}
		out = append(out, v)
	}
	return out
}

// viewOfMergedFrom projects a mutated permanent's components, topmost
// first (ADR 0223). nil for every other card.
func viewOfMergedFrom(c *game.Card) []CardFaceView {
	if !game.IsMergedPtr(c) {
		return nil
	}
	out := make([]CardFaceView, 0, len(c.MergedFrom))
	for _, part := range c.MergedFrom {
		// S8-18: a combined permanent's own entry records the combined
		// values; the card it is when the cards separate is its own.
		if part.InstanceID == c.InstanceID && part.Combined && c.PrintedSelf != nil {
			self := *c.PrintedSelf
			part.Name, part.TypeLine, part.ManaCost = self.Name, self.TypeLine, self.ManaCost
			part.Power, part.Toughness, part.ScryfallID = self.Power, self.Toughness, self.ScryfallID
		}
		v := CardFaceView{
			Name:      part.Name,
			TypeLine:  part.TypeLine,
			ManaCost:  part.ManaCost,
			Power:     part.Power,
			Toughness: part.Toughness,
		}
		if part.ScryfallID != "" {
			v.Image = fmt.Sprintf("/cards/%s/image", part.ScryfallID)
		}
		out = append(out, v)
	}
	return out
}

// viewOfMeldsInto projects a meld card's combined back face (ADR
// 0145). nil for every other card, and for a melded permanent.
func viewOfMeldsInto(c *game.Card) *CardFaceView {
	if !game.IsMeldCardPtr(c) || game.IsMeldedPtr(c) {
		return nil
	}
	r := c.Meld.Result
	v := &CardFaceView{
		Name:       r.Name,
		TypeLine:   r.TypeLine,
		OracleText: r.OracleText,
		Power:      r.Power,
		Toughness:  r.Toughness,
	}
	if c.Meld.ResultScryfallID != "" {
		v.Image = fmt.Sprintf("/cards/%s/image", c.Meld.ResultScryfallID)
	}
	return v
}

// viewOfFaces projects a multi-face card's printed faces onto the
// wire. Returns nil for single-faced cards, which is every one of
// the ~33,000 ordinary oracle IDs — the field is omitempty, so their
// CardView is byte-identical to what it was before ADR 0034.
func viewOfFaces(c *game.Card) []CardFaceView {
	if len(c.Faces) < 2 {
		return nil
	}
	out := make([]CardFaceView, 0, len(c.Faces))
	for i, f := range c.Faces {
		v := CardFaceView{
			Name:       f.Name,
			TypeLine:   f.TypeLine,
			ManaCost:   f.ManaCost,
			OracleText: f.OracleText,
			Power:      f.Power,
			Toughness:  f.Toughness,
		}
		if borrowed := game.BorrowedFaceArt(c, i); borrowed != "" {
			// S82 GAP12: a borrowed back face is drawn from the card it
			// was borrowed from, front face (it was in exile, CR 712.8a).
			v.ScryfallID = borrowed
			v.Image = fmt.Sprintf("/cards/%s/image", borrowed)
		} else if c.ScryfallID != "" {
			// CR 718.1 (#5656): a prototype card is one printed image;
			// its inset is a frame on the same side.
			art := i
			if c.Layout == game.LayoutPrototype {
				art = 0
			}
			v.Image = fmt.Sprintf("/cards/%s/image?face=%d", c.ScryfallID, art)
		}
		out = append(out, v)
	}
	return out
}

// viewOfAbilityBadges is the keyword row the client renders: the
// effective ability list, plus `changeling` whenever the permanent is
// every creature type and does not already carry the keyword.
//
// Since #670 "is every creature type" is a layer-4 fact on the
// Characteristic and not a keyword, so a Maskwood Nexus grant no
// longer writes anything into Abilities. The badge is worth keeping —
// a player looking at a Bear that is suddenly a legal Goblin
// Chieftain target deserves to be told why — so the wire PROJECTS it
// from the fact rather than the engine storing it twice.
func viewOfAbilityBadges(eff game.Characteristic) []string {
	if !eff.AllCreatureTypes {
		return eff.Abilities
	}
	for _, a := range eff.Abilities {
		if a == game.KeywordChangeling {
			return eff.Abilities
		}
	}
	return append(append([]string(nil), eff.Abilities...), game.KeywordChangeling)
}

func viewOfManaAbilities(c *game.Card) []ManaAbilityView {
	return viewOfManaAbilitiesFromZone(c, game.ZoneBattlefield)
}

// viewOfManaAbilitiesFromZone is viewOfManaAbilities for a card in a
// named zone (#1228, CR 113.6): the abilities that function THERE and
// no others.
//
// The exported `mana_abilities` field goes through it with the
// BATTLEFIELD, which is what that field has always meant — "what does
// this permanent do" — and what keeps a Simian Spirit Guide's hand
// ability off a public projection of the card. A Forest in hand is
// unaffected: its "{T}: Add {G}" declares nothing and so functions
// from the battlefield, which is where the row it publishes is about.
//
// The INDEX is the ability's index in the card's FULL list either
// way, which is what the engine validates against — so a filtered
// list never renumbers, exactly as viewOfActivatedAbilities' does
// not.
func viewOfManaAbilitiesFromZone(c *game.Card, zone game.ZoneKind) []ManaAbilityView {
	raw, origins := game.ManaAbilitiesWithOriginsOf(c)
	if len(raw) == 0 {
		return nil
	}
	var out []ManaAbilityView
	for i, a := range raw {
		if !game.ManaAbilityFunctionsFromZone(a, zone) {
			continue
		}
		out = append(out, ManaAbilityView{
			Index: i,
			// ADR 0093 Decision 5 / 8. No game handle here, so a
			// granted row carries the grantor's ID alone and the
			// battlefield pass (stampGrantedAbilities) names it.
			Ref:           origins.Ref(i),
			GrantedBy:     grantedByView(nil, origins.At(i)),
			BorrowedFrom:  borrowedFromView(nil, origins.At(i)),
			Label:         game.BorrowedLabel(a.Label, origins.At(i), c.Name),
			TapCost:       a.TapCost,
			UntapCost:     a.UntapCost,
			SacrificeCost: a.SacrificeCost,
			ExileSelf:     a.ExileSelf,
			// #6595: from the catalog, in every zone.
			SacrificesOther: a.SacrificeOther != nil,
			LifeCost:        a.LifeCost,
			EnergyCost:      a.EnergyCost,
			Exert:           a.ExertCost,
			ManaCost:        a.ManaCost,
			Restrictions:    a.Restrictions,
			Produced:        a.Produced,
			AnyPlayer:       a.AnyPlayer,
			ChosenPlayer:    a.ChosenPlayerAdds,
			AutoTapSkips:    game.AutoTapNeverPlansRow(a, origins.At(i)),
		})
	}
	return out
}

// mustParseSeatID parses a seat's UUID string, answering uuid.Nil for
// anything it cannot read. Seat IDs are minted by the engine and are
// always valid; the fallback exists so a projection never panics on a
// hand-built fixture.
func mustParseSeatID(id string) uuid.UUID {
	out, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil
	}
	return out
}

// zoneOf picks one of a player's own zones by kind, nil-safe on both
// the player and the kind. The view's stamping passes index a live
// zone alongside the projected one, and a nil here simply skips the
// stamp rather than reaching for a lookup by ID — which is a scan of
// every zone in the game, per card, per frame.
func zoneOf(p *game.Player, kind game.ZoneKind) *game.Zone {
	if p == nil {
		return nil
	}
	switch kind {
	case game.ZoneGraveyard:
		return p.Graveyard
	case game.ZoneLibrary:
		return p.Library
	case game.ZoneHand:
		return p.Hand
	case game.ZoneCommand:
		return p.Command
	}
	return nil
}

// Presence states (ADR 0177 §1).
const (
	// PresenceOffline: no connection is bound to the seat.
	PresenceOffline = "offline"
	// PresenceHidden: every connection bound to the seat says its tab
	// is hidden (ADR 0162 §2).
	PresenceHidden = "hidden"
)

// PresenceView is PlayerView.Presence.
type PresenceView struct {
	// State is PresenceOffline or PresenceHidden.
	State string `json:"state"`
	// Since is when the seat last stopped being present, RFC 3339. For
	// a seat the server has not seen leave since it started, it is
	// when the server first saw the seat away.
	Since string `json:"since"`
	// Movable is set while the table may move on without the seat
	// (ADR 0177 §2): it has been offline for the table's away time,
	// the table is waiting on it, and nobody has chosen to keep
	// waiting. Who may answer is decided by the server (§3); the
	// client offers the choice to the seats the same rule names.
	Movable bool `json:"movable,omitempty"`
}

// StandInView is PlayerView.StandIn.
type StandInView struct {
	// Tier is the bot tier playing the seat: "heuristic".
	Tier string `json:"tier"`
	// Since is when the bot took the seat, RFC 3339.
	Since string `json:"since"`
}

// TableSettingsView is game.TableSettings on the wire (ADR 0075). The
// keys match game.SettingsPatch's, so a client can send back exactly
// the fields it read.
type TableSettingsView struct {
	// UndoLimit is the per-player per-turn undo budget; -1 is
	// unlimited, 0 is no undos.
	UndoLimit int `json:"undo_limit"`
	// UndoScope is "own" or "host_any".
	UndoScope string `json:"undo_scope"`
	// StartingLife is what each player starts at, or at a Two-Headed
	// Giant table each team: 30 there until the host sets a number (CR
	// 103.4a, #9355). Fixed once the game is active.
	StartingLife int `json:"starting_life"`
	// CommanderDamage is the damage from one commander that loses.
	CommanderDamage int `json:"commander_damage"`
	// BotPace is "fast", "normal" or "slow".
	BotPace string `json:"bot_pace"`
	// AllowSpawn is the production spawn switch.
	AllowSpawn bool `json:"allow_spawn"`
	// FreeMulligans is the table's free-mulligan house rule (#3387):
	// 0 (omitted) is the rules, N gives N free mulligans at any table,
	// -1 makes every mulligan free. Fixed once the game is active.
	FreeMulligans int `json:"free_mulligans,omitempty"`
	// AwayAfter is the away time in minutes (ADR 0177 §7): how long a
	// seat the table waits on must be offline before the table is
	// offered a way on. 0 is never. Changeable at any time.
	AwayAfter int `json:"away_after"`
	// Planechase plays the game with a communal planar deck and the
	// planar die (ADR 0216). Fixed once the game is active.
	Planechase bool `json:"planechase,omitempty"`
	// Vanguard deals each player a vanguard card (ADR 0232). Fixed once
	// the game is active.
	Vanguard bool `json:"vanguard,omitempty"`
	// Ranks deals each player a Rank card (S7-21). Fixed once the game is
	// active.
	Ranks bool `json:"ranks,omitempty"`
	// Archenemy is the Archenemy option (ADR 0231): omitted when off, -1
	// for an archenemy chosen at random as the game starts, or the
	// 1-based seat the host chose. Fixed once the game is active.
	Archenemy int `json:"archenemy,omitempty"`
	// TwoHeadedGiant is the Two-Headed Giant option (CR 810, ADR 0248):
	// omitted when off. Fixed once the game is active.
	TwoHeadedGiant bool `json:"two_headed_giant,omitempty"`
	// Emperor is the Emperor option (CR 809, ADR 0250): omitted when off.
	// Fixed once the game is active.
	Emperor bool `json:"emperor,omitempty"`
	// Star is the Star option (ADR 0252): omitted when off. Fixed once
	// the game is active.
	Star bool `json:"star,omitempty"`
	// Format is the table's format (ADR 0222 §1): "standard", or
	// omitted for Commander, the default, so a Commander table's wire
	// is what it was. Fixed once the game is active.
	Format string `json:"format,omitempty"`
	// BestOf is the length of the table's match (ADR 0222 §3): 3, or
	// omitted for best-of-one and for a table with no match. Fixed once
	// the game is active.
	BestOf int `json:"best_of,omitempty"`
	// Casual is the "Casual: any card" option (seam S7-32): the deck
	// check accepts cards not legal in the table's format. Omitted when
	// off. Fixed once the game is active.
	Casual bool `json:"casual,omitempty"`
}

// PlanechaseView is GameView.planechase (ADR 0216 §9).
type PlanechaseView struct {
	// PlanarController is the planar controller's player ID (CR 901.6),
	// empty until the starting player is known.
	PlanarController string `json:"planar_controller,omitempty"`
	// DeckCount is how many cards are in the communal planar deck,
	// public like a library's size.
	DeckCount int `json:"deck_count"`
	// FaceUp is the face-up plane cards, in the order they were turned
	// up: ordinary CardViews, with the existing layout ("planar") and
	// type_line so a client can lay a plane out landscape. Empty until
	// the hands are kept (CR 901.5).
	FaceUp []CardView `json:"face_up"`
	// DieRolls is how many times the planar die special action has been
	// taken this turn (CR 901.9), and DieCost what the active player
	// would pay to take it now, priced by the CR 601.2f pass: "{0}",
	// "{1}" and so on. Under shared team turns each teammate counts their
	// own rolls (CR 901.12d), so an active player's own frame carries
	// their own cost and any other the active seat's.
	DieRolls int    `json:"die_rolls"`
	DieCost  string `json:"die_cost"`
	// dieCosts is each active player's DieCost by player ID, and under ""
	// what everyone else is shown. Set under shared team turns alone, for
	// filterPlanechaseFor, and never sent.
	dieCosts map[string]string
	// NoPlanarDie is set when the table is not playing Planechase and an
	// effect put a plane face up anyway (S82 seam S10-05: Seek Bolas's
	// Counsel's Pools of Becoming): there is no planar deck and no planar
	// die, so no die button is shown.
	NoPlanarDie bool `json:"no_planar_die,omitempty"`
}

// viewOfPlanechase projects the planar state, nil when the table is not
// playing Planechase.
func viewOfPlanechase(g *game.Game, ids *idStrings) *PlanechaseView {
	if g.Planechase == nil {
		return nil
	}
	face := viewOfZone(g.PlanarFaceUp, ids).Cards
	if face == nil {
		face = []CardView{}
	}
	stampPlanarAbilities(g, face)
	out := &PlanechaseView{
		PlanarController: uuidStringOrEmpty(g.Planechase.Controller),
		DeckCount:        len(g.PlanarDeckCards()),
		FaceUp:           face,
		DieRolls:         g.PlanarDieRollsThisTurnLocked(),
		DieCost:          g.PlanarDieCostLocked(),
		NoPlanarDie:      g.PlanarDieAbsentForEffect(),
	}
	if seat := g.Turn.ActiveSeat; !out.NoPlanarDie && seat >= 0 && seat < len(g.Seats) && g.Seats[seat] != nil {
		if cost, ok := planarDieCostFor(g, g.Seats[seat].ID); ok {
			out.DieCost = cost
		}
		if g.SharesTeamTurns() {
			out.dieCosts = map[string]string{"": out.DieCost}
			for _, p := range g.Seats {
				if p == nil || !g.IsActiveTeamPlayerLocked(p.ID) {
					continue
				}
				if cost, ok := planarDieCostFor(g, p.ID); ok {
					out.dieCosts[p.ID.String()] = cost
				}
			}
		}
	}
	return out
}

// planarDieCostFor is what `player` would pay for the planar die now, as
// die_cost writes it.
func planarDieCostFor(g *game.Game, player uuid.UUID) (string, bool) {
	cost, ok := g.PlanarDieCostForEffect(player)
	if !ok {
		return "", false
	}
	if s := cost.String(); s != "" {
		return s, true
	}
	return "{0}", true
}

// stampPlanarAbilities files each face-up plane's CR 602 activation rows
// (S9-02, CR 311.4 / CR 901.7) for its planar controller alone, on the
// per-seat carrier a graveyard card's rows ride (#1055): the target sets
// are narrowed by who is asking. CR 901.6 makes the planar controller
// the only player who may activate them. Runs under the read lock
// ViewOfGame already holds.
func stampPlanarAbilities(g *game.Game, face []CardView) {
	if g.Planechase == nil || g.Planechase.Controller == uuid.Nil || len(face) == 0 {
		return
	}
	controller := g.Planechase.Controller
	sources := g.FaceUpPlanarActivationSourcesForEffect(controller)
	if len(sources) == 0 {
		return
	}
	restricted := g.AnyActivationRestrictionsForEffect()
	for i := range face {
		for _, src := range sources {
			if face[i].InstanceID != src.InstanceID.String() {
				continue
			}
			face[i].stampZoneAbilitiesFor(controller, viewOfActivatedAbilities(g, src, controller, game.ZoneCommand, restricted))
			// S10-06: and its mana abilities (CR 605.1a, The Food Court),
			// on the carrier a graveyard card's mana rows ride (#5896).
			mana := viewOfManaAbilitiesFromZone(&src, game.ZoneCommand)
			stampManaSacrificeOptions(g, &src, controller, mana)
			stampManaConditions(g, &src, controller, mana, restricted)
			face[i].stampZoneManaAbilitiesFor(controller, mana)
		}
	}
}

// filterPlanechaseFor is the per-viewer copy. The face-up cards are
// known to every seat (turnUpStartingPlaneLocked), so redaction leaves
// them as they are; it runs anyway so a card a seat could not know
// would never be shown to it. A plane's activation rows (S9-02) reach
// only the planar controller, or the seat playing for them (ADR 0167 §9).
func filterPlanechaseFor(v *PlanechaseView, isKnower func(CardView) bool, viewerID string, playingFor ...string) *PlanechaseView {
	if v == nil {
		return nil
	}
	out := *v
	if v.dieCosts != nil {
		cost, ok := v.dieCosts[viewerID]
		if !ok {
			cost = v.dieCosts[""]
		}
		out.DieCost = cost
	}
	out.FaceUp = applyCastStampsFor(redactZone(ZoneView{Cards: v.FaceUp}, isKnower), viewerID, playingFor...).Cards
	return &out
}

// ViewOfTableSettings projects one table's settings for a caller
// outside this package — today the lobby's PATCH
// /games/{id}/settings, which answers with the settings it just wrote
// so the client learns whether its patch landed without waiting for
// the WebSocket broadcast. One projection, so the HTTP answer and the
// `settings` object on the game view can never disagree about a key.
func ViewOfTableSettings(s game.TableSettings) TableSettingsView {
	return *viewOfTableSettings(s)
}

func viewOfTableSettings(s game.TableSettings) *TableSettingsView {
	return &TableSettingsView{
		UndoLimit:       s.UndoLimit,
		UndoScope:       string(s.UndoScope),
		StartingLife:    s.EffectiveStartingLife(),
		CommanderDamage: s.CommanderDamage,
		BotPace:         string(s.BotPace),
		AllowSpawn:      s.AllowSpawn,

		FreeMulligans:  s.EffectiveFreeMulligans(),
		AwayAfter:      s.EffectiveAwayAfter(),
		Planechase:     s.Planechase,
		Vanguard:       s.Vanguard,
		Ranks:          s.Ranks,
		Archenemy:      s.Archenemy,
		TwoHeadedGiant: s.TwoHeadedGiant,
		Emperor:        s.Emperor,
		Star:           s.Star,
		Format:         string(storedFormatOf(s)),
		BestOf:         storedBestOfOf(s),
		Casual:         s.Casual,
	}
}

// storedBestOfOf is the wire's match length: 0 for best-of-one.
func storedBestOfOf(s game.TableSettings) int {
	if n := s.EffectiveBestOf(); n > 1 {
		return n
	}
	return 0
}

// storedFormatOf is the wire's format: empty for Commander.
func storedFormatOf(s game.TableSettings) game.Format {
	if f := s.EffectiveFormat(); f != game.FormatCommander {
		return f
	}
	return ""
}

// modeMemoryWire is the wire spelling of a "that hasn't been chosen"
// restriction (ADR 0097): "this_turn", "ever", "last_combat" (S8-27), or
// "" for none.
func modeMemoryWire(m game.ModeMemory) string {
	switch m {
	case game.ModeMemoryThisTurn:
		return "this_turn"
	case game.ModeMemoryEver:
		return "ever"
	case game.ModeMemoryLastCombat:
		return "last_combat"
	}
	return ""
}

// viewOfExtraTurns is TurnView.ExtraTurns: the queued extra turns'
// seats, next first, without the turns of players who have left.
// Caller holds g's read lock.
func viewOfExtraTurns(g *game.Game) []int {
	var out []int
	for _, et := range g.ExtraTurnsQueuedForEffect() {
		if et.Seat < 0 || et.Seat >= len(g.Seats) || g.Seats[et.Seat] == nil || g.Seats[et.Seat].Eliminated {
			continue
		}
		out = append(out, et.Seat)
	}
	return out
}

// viewOfNextSeat is TurnView.NextSeat. Caller holds g's read lock.
func viewOfNextSeat(g *game.Game) *int {
	seat, ok := g.NextTurnSeatForEffect()
	if !ok {
		return nil
	}
	return &seat
}

// PlannedStepView is one step still to come this turn (TurnView.upcoming).
type PlannedStepView struct {
	Step    string `json:"step"`
	PhaseID int    `json:"phase_id"`
}

// viewOfUpcoming is TurnView.Upcoming: the turn plan's remaining steps.
// Caller holds g's read lock.
func viewOfUpcoming(g *game.Game) []PlannedStepView {
	plan := g.UpcomingStepsForEffect()
	if len(plan) == 0 {
		return nil
	}
	out := make([]PlannedStepView, len(plan))
	for i, p := range plan {
		out[i] = PlannedStepView{Step: string(p.Step), PhaseID: p.PhaseID}
	}
	return out
}

// topCostLabel is a PutFromHandOnLibraryTop component's clause as
// printed, without the verb — "a card from your hand on top of your
// library" (ADR 0109 §7). Every printed clause puts one card; a count
// above one is spelled as a number.
func topCostLabel(n int) string {
	if n == 1 {
		return "a card from your hand on top of your library"
	}
	return fmt.Sprintf("%d cards from your hand on top of your library", n)
}

// AutoAnswerRuleView is one of a seat's standing answers (ADR 0127 §3):
// the key and "always" or "never".
type AutoAnswerRuleView struct {
	Key    string `json:"key"`
	Answer string `json:"answer"`
}

// viewOfAutoAnswers is a seat's rules sorted by key, so two frames of
// the same rules are the same bytes.
func viewOfAutoAnswers(rules map[string]game.AutoAnswer) []AutoAnswerRuleView {
	if len(rules) == 0 {
		return nil
	}
	out := make([]AutoAnswerRuleView, 0, len(rules))
	for k, v := range rules {
		out = append(out, AutoAnswerRuleView{Key: k, Answer: string(v)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// autoAnswerKeysFor clears every LogAutoAnswer entry's key but the
// viewer's own (ADR 0127 §6): the key is what the chooser's notice needs
// for "Ask me next time", and nobody else needs it. The log slice is the
// viewer's own copy (redactLogForViewer allocates it).
func autoAnswerKeysFor(log []LogEvent, seats []PlayerView, viewerID string) []LogEvent {
	mine := NoSeat
	for _, p := range seats {
		if p.ID != "" && p.ID == viewerID {
			mine = p.Seat
		}
	}
	for i := range log {
		if log[i].AutoAnswerKey != "" && (mine == NoSeat || log[i].Seat != mine) {
			log[i].AutoAnswerKey = ""
		}
	}
	return log
}

// AltCostPriceView is one emerge candidate's price (ADR 0135 §4): the
// permanent's mana value, and the cast's mana cost with it sacrificed.
type AltCostPriceView struct {
	ManaValue int    `json:"mana_value"`
	Price     string `json:"price"`
}

// emergePricesView prices an emerge cast once per sacrifice candidate,
// through game.PriceCastForEffect — the pricer CastSpell charges with —
// so the price the picker shows beside a creature is the price the
// payment takes. A candidate the pricer refuses is left out of the map.
// Caller must hold g.mu.
func emergePricesView(g *game.Game, caster uuid.UUID, card game.Card, zone game.ZoneKind, key string, opts *LegalTargetsView) map[string]AltCostPriceView {
	if opts == nil || len(opts.Cards) == 0 {
		return nil
	}
	out := make(map[string]AltCostPriceView, len(opts.Cards))
	for _, raw := range opts.Cards {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		price, err := g.PriceCastForEffect(caster, card, game.CastSpellParams{
			FromZone:        delveZoneWire(zone),
			AlternativeCost: key,
			AltCostIDs:      []uuid.UUID{id},
			Face:            card.ActiveFace,
		})
		if err != nil {
			continue
		}
		out[raw] = AltCostPriceView{ManaValue: g.AltSacrificeManaValueForEffect(id), Price: price.Total.String()}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// AltCostTapPriceView is one harmonize candidate's price (#3931): the
// creature's power, clamped at zero as the reduction reads it, and the
// cast's mana cost with it tapped.
type AltCostTapPriceView struct {
	Power int    `json:"power"`
	Price string `json:"price"`
}

// harmonizePricesView prices a harmonize cast once per tap candidate,
// through game.PriceCastForEffect, as emergePricesView prices an emerge
// cast, so the price beside a creature is the price the payment takes.
// Caller must hold g.mu.
func harmonizePricesView(g *game.Game, caster uuid.UUID, card game.Card, zone game.ZoneKind, key string, opts *LegalTargetsView) map[string]AltCostTapPriceView {
	if opts == nil || len(opts.Cards) == 0 {
		return nil
	}
	out := make(map[string]AltCostTapPriceView, len(opts.Cards))
	for _, raw := range opts.Cards {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		price, err := g.PriceCastForEffect(caster, card, game.CastSpellParams{
			FromZone:        delveZoneWire(zone),
			AlternativeCost: key,
			AltCostIDs:      []uuid.UUID{id},
			Face:            card.ActiveFace,
		})
		if err != nil {
			continue
		}
		out[raw] = AltCostTapPriceView{Power: g.AltTappedPowerForEffect(id), Price: price.Total.String()}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// viewOfMulliganBottom is SeatView.MulliganBottom: the London
// mulligan's cost if the seat keeps now, and zero once it has kept or
// outside the window (ADR 0168). The caller holds g's lock.
func viewOfMulliganBottom(g *game.Game, p *game.Player) int {
	if !g.MulligansOpen || p.HandKept || p.Eliminated {
		return 0
	}
	return g.MulliganBottomCountLocked(p)
}

// viewOfTriggerOrder is a seat's trigger-order mode as PlayerView
// carries it: empty for the default, so a seat that never chose sends
// nothing (#1968).
func viewOfTriggerOrder(m game.TriggerOrderMode) string {
	if m == game.TriggerOrderWhenItMatters {
		return ""
	}
	return m.Wire()
}

// viewOfSpliceOffers is the cards in the caster's hand that splice onto
// `spell` (ADR 0202): the engine's offer walk, each text's clause judged
// from the spell (CR 702.47c).
func viewOfSpliceOffers(g *game.Game, caster uuid.UUID, src game.TargetSource, spell game.Card) []SpliceOfferView {
	offers := g.SpliceOffersLocked(caster, spell, src)
	if len(offers) == 0 {
		return nil
	}
	out := make([]SpliceOfferView, 0, len(offers))
	for _, o := range offers {
		v := SpliceOfferView{
			CardID:   o.CardID.String(),
			Name:     o.Name,
			Label:    o.Ability.Label(),
			ManaCost: o.Ability.ManaCost,
		}
		// #4055: the splice cost that is not mana, off the engine's own
		// walks so the picker offers exactly the objects the validator
		// accepts (#544).
		if c := o.Ability.Cost; !c.Empty() {
			v.CostLabel = c.Label
			if c.Sacrifice != nil {
				v.SacrificeLabel = c.Sacrifice.Label
				v.SacrificeOptions = sacrificeCostOptions(g, caster, c.Sacrifice, uuid.Nil, false)
			}
			if ec := c.ExileCards; ec != nil {
				v.ExileCostN = ec.N
				v.ExileCostLabel = ec.Label
				v.ExileCostOptions = cardIDStrings(g.ExileCostOptionsForEffect(caster, spell.InstanceID, ec))
			}
			if tc := c.TapOthers; !tc.Empty() {
				v.TapOthersLabel = tc.Label
				v.TapOthersOptions = tapOthersCostOptions(g, caster, spell.InstanceID, tc, false)
			}
			if rc := c.ReturnToHand; !rc.Empty() {
				v.ReturnLabel = rc.Label
				v.ReturnOptions = returnCostOptions(g, caster, spell.InstanceID, rc)
			}
			if c.OpponentGainsLife > 0 {
				v.ChoosesOpponent = true
				v.OpponentOptions = cardIDStrings(g.SpliceOpponentsLocked(caster))
			}
		}
		if spec := o.Targets; spec != nil {
			v.TargetMode = spec.Mode
			v.LegalTargets = viewOfTargetClause(g, src, "", g.LegalTargetsForEffect(src, spec), spec)
			v.Clauses = viewOfClauses(g, src, spec)
		}
		out = append(out, v)
	}
	return out
}

// DungeonView is a player's dungeon card on the wire (ADR 0203): the
// card's rooms in printed order, the topmost first, and the room the
// venture marker is in.
type DungeonView struct {
	// ID is the dungeon card's object ID — the source of its room
	// abilities on the stack.
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
	// Room is the key of the room the venture marker is in.
	Room  string            `json:"room"`
	Rooms []DungeonRoomView `json:"rooms"`
}

// DungeonRoomView is one room of a dungeon card.
type DungeonRoomView struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Text string `json:"text"`
	// LeadsTo are the keys of the rooms its arrows point to; empty for
	// the bottommost room.
	LeadsTo []string `json:"leads_to,omitempty"`
}

// dungeonView projects a player's dungeon state, nil for none (or for
// a dungeon this binary does not register, which restore refuses).
func dungeonView(d *game.DungeonState) *DungeonView {
	if d == nil {
		return nil
	}
	def := game.DungeonByKey(d.Key)
	if def == nil {
		return nil
	}
	out := &DungeonView{ID: d.ID.String(), Key: def.Key, Name: def.Name, Room: d.Room}
	out.Rooms = make([]DungeonRoomView, len(def.Rooms))
	for i, r := range def.Rooms {
		out.Rooms[i] = DungeonRoomView{Key: r.Key, Name: r.Name, Text: r.Text, LeadsTo: append([]string(nil), r.LeadsTo...)}
	}
	return out
}

// completedDungeonNames renders completed dungeon keys as names.
func completedDungeonNames(keys []string) []string {
	if len(keys) == 0 {
		return nil
	}
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = dungeonName(k)
	}
	return out
}

// DraftNoteView is one thing a player noted during a draft (CR 905.2b,
// #6102), as every viewer sees it: the card it was noted for and the
// value. A card removed from the draft face down is a note with no name.
type DraftNoteView struct {
	// Card is the name of the card the note was made for.
	Card string `json:"card"`
	// Kind is number, player, name, types, color, removed or guess.
	Kind string `json:"kind"`
	// Number is a noted number; Seat a noted player's draft seat.
	Number int  `json:"number,omitempty"`
	Seat   *int `json:"seat,omitempty"`
	// Name is a noted card name: the name noted, the guess, or the card
	// removed face up.
	Name string `json:"name,omitempty"`
	// Values is the creature types, colours or keywords noted.
	Values []string `json:"values,omitempty"`
	// Right says a guess was right.
	Right bool `json:"right,omitempty"`
}

func viewOfDraftNotes(r *game.DraftRecord) []DraftNoteView {
	if r == nil || len(r.Notes) == 0 {
		return nil
	}
	out := make([]DraftNoteView, 0, len(r.Notes))
	for _, n := range r.Notes {
		v := DraftNoteView{Card: n.Card, Kind: string(n.Kind), Number: n.Number, Right: n.Right}
		if n.Kind == game.DraftNotePlayer {
			seat := n.Seat
			v.Seat = &seat
		}
		if !n.FaceDown {
			v.Name = n.Name
			v.Values = append([]string(nil), n.Values...)
		}
		out = append(out, v)
	}
	return out
}

// altCostPayCardTypes is each candidate's card types as the engine counts
// them for an alternative cost's card-type floor (#6084,
// game.CardTypesOf), keyed by instance ID, out of the caster's graveyard.
// Nil when there is nothing to list. Caller must hold g.mu.
func altCostPayCardTypes(g *game.Game, caster uuid.UUID, ids []uuid.UUID) map[string][]string {
	if len(ids) == 0 {
		return nil
	}
	p := g.PlayerByIDForEffect(caster)
	if p == nil || p.Graveyard == nil {
		return nil
	}
	want := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	out := make(map[string][]string, len(ids))
	for _, c := range p.Graveyard.Cards {
		if want[c.InstanceID] {
			out[c.InstanceID.String()] = game.CardTypesOf(c)
		}
	}
	return out
}

// viewOfIntensity is CardView.Intensity: the card's intensity when it
// has one (S7-14), nil otherwise.
func viewOfIntensity(c *game.Card) *int {
	n, ok := game.IntensityOf(c)
	if !ok {
		return nil
	}
	return &n
}

// ArchenemyView is GameView.archenemy (ADR 0231 §7).
type ArchenemyView struct {
	// Archenemy is the archenemy's player ID (CR 904.2a).
	Archenemy string `json:"archenemy"`
	// DeckCount is how many cards are in the scheme deck, public like a
	// library's size.
	DeckCount int `json:"deck_count"`
	// Schemes is the face-up schemes, in the order they were set in
	// motion: ordinary CardViews with layout "scheme". A non-ongoing one
	// is here only until its "when you set this scheme in motion" ability
	// has left the stack (CR 704.6e).
	Schemes []CardView `json:"schemes"`
}

// viewOfArchenemy projects the scheme state, nil when the table is not
// playing Archenemy.
func viewOfArchenemy(g *game.Game) *ArchenemyView {
	id := g.ArchenemyLocked()
	if id == uuid.Nil {
		return nil
	}
	out := &ArchenemyView{Archenemy: id.String(), Schemes: []CardView{}}
	for _, p := range g.Seats {
		if p != nil && p.ID == id {
			out.DeckCount = len(p.SchemeDeckCards())
		}
	}
	for _, c := range g.SchemesOf(id) {
		out.Schemes = append(out.Schemes, viewOfCard(c))
	}
	return out
}

// filterArchenemyFor is the scheme state for one viewer: the face-up
// schemes are public, so this only redacts what no viewer knows.
func filterArchenemyFor(v *ArchenemyView, isKnower func(CardView) bool) *ArchenemyView {
	if v == nil {
		return nil
	}
	out := *v
	out.Schemes = redactZone(ZoneView{Cards: v.Schemes}, isKnower).Cards
	if out.Schemes == nil {
		out.Schemes = []CardView{}
	}
	return &out
}

// WallTimerView is one real-time timer on the wire (S8-20).
type WallTimerView struct {
	ID string `json:"id"`
	// SourceName is the card that started it, as it was then. Empty when
	// it was not public.
	SourceName  string `json:"source_name,omitempty"`
	LengthMS    int64  `json:"length_ms"`
	RemainingMS int64  `json:"remaining_ms"`
	// Running is true while it counts down: false once it has ended and
	// while the table clock is held (a seat disconnected, the table
	// paused).
	Running bool `json:"running,omitempty"`
	// PromptID is the pending choice this timer bounds (S9-09, a timed
	// prompt: "you have ten seconds to ..."). Absent for a card's own
	// timer.
	PromptID string `json:"prompt_id,omitempty"`
}

// viewOfWallTimers projects a player's timers (S8-20). nil for none.
func viewOfWallTimers(in []game.WallTimerStatus) []WallTimerView {
	if len(in) == 0 {
		return nil
	}
	out := make([]WallTimerView, 0, len(in))
	for _, t := range in {
		v := WallTimerView{
			ID:          t.ID.String(),
			SourceName:  t.SourceName,
			LengthMS:    t.LengthMS,
			RemainingMS: t.RemainingMS,
			Running:     t.Running,
		}
		if t.Prompt != uuid.Nil {
			v.PromptID = t.Prompt.String()
		}
		out = append(out, v)
	}
	return out
}

// AffiliationView is one plane affiliation of a player (S82 seam S8-13):
// its kind ("clan", "college", "super") and value ("Abzan", "Lorehold",
// "Super Hero").
type AffiliationView struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// viewOfAffiliations projects a player's live plane affiliations.
func viewOfAffiliations(in []game.PlaneAffiliation) []AffiliationView {
	if len(in) == 0 {
		return nil
	}
	out := make([]AffiliationView, 0, len(in))
	for _, a := range in {
		out = append(out, AffiliationView{Kind: a.Kind, Value: a.Value})
	}
	return out
}

// PrintingOverrideView is CardView.PrintingOverride (S82 seam S11-04):
// what the permanent's printing shows until end of turn. Artist is the
// illustrator its art is now credited to; Set and SetName are the set
// whose expansion symbol it now shows (Scryfall's lower-case code and the
// set's name). An empty field is unchanged from the printing.
type PrintingOverrideView struct {
	Artist  string `json:"artist,omitempty"`
	Set     string `json:"set,omitempty"`
	SetName string `json:"set_name,omitempty"`
}

// stampBattlefieldCasts files, for its controller alone, the cast of the
// card under each face-down permanent whose card is cast from the
// battlefield (S11-09, spellmorph: game/cast_from_battlefield.go): the
// card's own announce surface (its target clause, its price list with the
// spellmorph cost, castable_here), judged on the card face up. Nothing is
// public: the card is face down to everyone else (CR 708.5), and
// applyCastStampsFor promotes the stamps only for a knower.
//
// Caller must hold g.mu.
func stampBattlefieldCasts(g *game.Game, bf *ZoneView) {
	for i := range bf.Cards {
		cv := &bf.Cards[i]
		if !cv.FaceDown {
			continue
		}
		id, err := uuid.Parse(cv.InstanceID)
		if err != nil {
			continue
		}
		live, ok := g.LookupCardForEffect(id)
		if !ok {
			continue
		}
		up, ok := g.CastFromBattlefieldCandidateLocked(live.Controller, id)
		if !ok {
			continue
		}
		f := castFace{index: 0, key: game.CatalogKey(up), manaCost: up.ManaCost}
		cv.stampsFor(live.Controller, castStampsFor(g, live.Controller, cv, f, game.ZoneBattlefield, nil))
	}
}

// chosenPlayerID is CardView.ChosenPlayerID: the chosen seat's id, or
// empty when none was chosen (#8217).
func chosenPlayerID(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}
