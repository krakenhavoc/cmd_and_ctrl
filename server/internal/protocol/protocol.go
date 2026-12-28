// Package protocol defines the v0 wire format between the game server and
// its clients. Every frame on the WebSocket is one of these structs,
// serialised to JSON. The canonical spec is docs/protocol.md at the repo
// root.
package protocol

import "encoding/json"

// Version is the protocol version this server speaks. Frames with a
// different v field are rejected.
const Version = 0

// SeatRevision is the revision of the MCP seat (cmd/mcpseat) this source
// tree ships, and a server advertises it in the SeatRevisionHeader of every
// response (#3608). A seat built from older source sees a higher number
// than its own and tells its agent to update. Bump it when a seat change
// fixes something an agent would notice (wrong text, extra stops), never
// for a refactor. docs/mcp-seat.md#out-of-date-seats has the rule.
const SeatRevision = 8

// SeatRevisionHeader carries the server's SeatRevision on its responses.
const SeatRevisionHeader = "X-Cmdctrl-Seat-Revision"

// Kind is the discriminator for a frame.
type Kind string

const (
	KindPing     Kind = "ping"
	KindPong     Kind = "pong"
	KindError    Kind = "error"
	KindAction   Kind = "action"
	KindSnapshot Kind = "snapshot"
	KindChat     Kind = "chat"
	// KindLegalMovesRequest (client → server) asks for the bound seat's
	// whole legal-move list, or one card's or one prompt's expanded
	// (ADR 0122 §6.1). Answered with KindLegalMoves, or an error.
	KindLegalMovesRequest Kind = "legal_moves_request"
	// KindLegalMoves (server → client) is the reply, carrying the
	// request's id. See LegalMovesPayload.
	KindLegalMoves Kind = "legal_moves"
	// KindAck (server → client) acknowledges an applied action to the
	// connection that sent it, carrying the action's id (ADR 0122
	// §6.4). It always follows the snapshot of the state it names.
	KindAck Kind = "ack"
	// KindVisibility (client → server) says whether the tab behind the
	// connection is in front (ADR 0162 §2). Sent on visibilitychange
	// and once on connect; never answered. See VisibilityPayload.
	KindVisibility Kind = "visibility"
	// KindSeatUse (server → client) tells one of a seat's several tabs or
	// devices whether it is the one used last, which alone passes by
	// itself (#9317). See SeatUsePayload.
	KindSeatUse Kind = "seat_use"

	// KindDraft (server → client) is a booster draft as one seat may
	// see it, on the draft socket (/draft/{id}/ws, ADR 0222 §5, #5438). Its
	// payload is draft.View. It never travels on a game socket.
	KindDraft Kind = "draft"
	// KindDraftPick (client → server) is a seat's pick on the draft
	// socket: DraftPickPayload.
	KindDraftPick Kind = "draft_pick"
	// KindDraftSelect (client → server) is what a seat has chosen for its
	// pick and not confirmed: DraftSelectPayload (#8792).
	KindDraftSelect Kind = "draft_select"
	// KindDraftChoice (client → server) answers a colour prompt of the
	// draft view's `prompts` (#6102): DraftChoicePayload.
	KindDraftChoice Kind = "draft_choice"
	// KindDraftAction (client → server) turns a face-up card face down to
	// look (#6102): DraftActionPayload.
	KindDraftAction Kind = "draft_action"
	// KindDraftTrade (client → server) answers Deal Broker's trade
	// (#6102): DraftTradePayload.
	KindDraftTrade Kind = "draft_trade"
	// KindDraftDeck (client → server) is a seat's deck for the draft's
	// rounds, on the draft socket: DraftDeckPayload (#5440).
	KindDraftDeck Kind = "draft_deck"
)

// Error codes for Kind == KindError. Kept deliberately small at v0.
const (
	CodeBadVersion = "bad_version"
	CodeBadJSON    = "bad_json"
	CodeBadRequest = "bad_request"
	CodeInternal   = "internal"
	// CodeInsufficientMana — the S15 strict-mode cost gate rejected
	// a cast_spell because the caster's mana pool can't cover the
	// effective cost. The frame carries the missing-symbols slice
	// in ErrorPayload.Missing and the card_id of the rejected cast
	// in ErrorPayload.CardID; the client's "Override strict mode
	// for this cast" toast re-fires the action with `force_cast:
	// true` to bypass the gate. Added in S15 sub-PR 3.
	CodeInsufficientMana = "insufficient_mana"
	// CodePaperPaymentRequired — a waived payment (strict off with a
	// short pool, or Cast anyway) that the spell, its watchers, or the
	// activated ability READS the mana of (#3855). Nothing was paid.
	// ErrorPayload.PaperPayment carries the shortfall and CardID the
	// card cast or activated; the client asks the player what they
	// paid outside the pool, or whether they cast it without paying
	// its mana cost, and re-sends the action with `paper_payment`.
	CodePaperPaymentRequired = "paper_payment_required"
	// CodeIllegalBlock — a declare_blocker named a pair the engine's
	// block-legality check refuses (CR 509.1b): a "can't block" or
	// "can't be blocked" restriction, flying, or landwalk. The message
	// is a player-facing sentence built server-side; the frame also
	// carries the refusal's token in ErrorPayload.Reason and the
	// blocker in ErrorPayload.CardID. ADR 0045 addendum Decision 8
	// (#705).
	CodeIllegalBlock = "illegal_block"
	// CodeAttackTaxUnpaid — a declare_attacker or declare_attackers
	// was refused because the attacking player cannot pay the
	// CR 508.1h attack tax the declaration owes (Propaganda, Ghostly
	// Prison, Sphere of Safety). The frame carries the whole price in
	// ErrorPayload.Reason — a cost string like "{2}{2}" — and the
	// symbols the pool and the tapper together could not cover in
	// ErrorPayload.Missing.
	//
	// Nothing was declared: no creature is tapped and no attack was
	// announced. The player's move is to attack with fewer creatures
	// or to make more mana; unlike insufficient_mana there is NO
	// override, because a tax waived is the card played as a blank.
	// ADR 0080 (#1063).
	CodeAttackTaxUnpaid = "attack_tax_unpaid"
	// CodeBlockTaxUnpaid — a finish_blocks (or a pending defender's
	// pass_priority) was refused because the defender cannot pay the
	// CR 509.1d block tax their staged blocks owe (Archangel of
	// Tithes). The whole price rides ErrorPayload.Reason ("{1}{1}"),
	// the uncovered symbols ErrorPayload.Missing. Nothing was spent and
	// the declaration is still open with its blocks staged; there is no
	// override. ADR 0221 (#5375).
	CodeBlockTaxUnpaid = "block_tax_unpaid"
	// CodeCombatCostUnpaid — a declare_attacker, declare_attackers or
	// finish_blocks was refused because a NON-MANA cost to attack or
	// block was not paid (#6190, CR 508.1h / 509.1d): Exalted Dragon's
	// "unless you sacrifice a land", Hollow Warrior's "unless you tap
	// an untapped creature you control", Floodtide Serpent's "unless
	// you return an enchantment you control to its owner's hand".
	//
	// ErrorPayload.Reason is the clause as the card prints it ("a
	// land"), so the client can open the right picker and say what it
	// is for; CardID is the creature the clause is about. Nothing was
	// staged, tapped, sacrificed or returned, and there is no override.
	// The permanents are named on the declaration itself, as
	// `sacrifice_ids` / `tap_ids` / `return_ids`.
	CodeCombatCostUnpaid = "combat_cost_unpaid"
	// CodeIllegalAttack — a declare_attacker or declare_attackers was
	// refused because the declaration breaks a CR 508.1c restriction
	// on the whole declaration: today only a count limit (Silent
	// Arbiter's "no more than one creature can attack each combat",
	// Crawlspace's "… can attack you …"), whose ErrorPayload.Reason is
	// AttackRefusalLimit. The message is a server-built sentence
	// addressed to the caller; CardID is a creature from the refused
	// declaration. Nothing was declared, tapped or paid. #1507.
	//
	// #1571 adds CR 508.1d requirements (Reason
	// AttackRefusalRequirement), refused on a declaration AND on the
	// active player's pass_priority / advance_step in
	// declare_attackers, which is the declaration's checkpoint.
	CodeIllegalAttack = "illegal_attack"
	// CodeNoDecision — a legal_moves_request from a seat that owes no
	// decision right now: nothing to list (ADR 0122 §6.1). Ask again
	// after a snapshot that gives the seat a decision.
	CodeNoDecision = "no_decision"
	// CodeRateLimited — a legal_moves_request past the per-connection
	// limit of LegalMovesRequestsPerSecond (ADR 0122 §6.1), or a chat line
	// or an action past its seat's (ws/frame_limits.go). Nothing was done;
	// wait and ask again.
	CodeRateLimited = "rate_limited"
	// CodeStandIn — an action from a seat a bot is playing because its
	// player was away (ADR 0177 §6). Nothing was applied. The player
	// takes the seat back first (POST /games/{id}/seats/me/take-back).
	CodeStandIn = "stand_in"
	// CodeStaleSeq — a pass_priority named the snapshot it was decided
	// on (ActionPayload.IfSeq) and the table has moved since (#8774).
	// Nothing was applied. A newer snapshot is on its way or already
	// here; decide again from it.
	CodeStaleSeq = "stale_seq"
	// CodeUsedElsewhere — a pass_priority with an IfSeq, so one the client
	// made by itself, from a tab or device that is not the one the seat
	// was used on last (#9317). Nothing was applied.
	CodeUsedElsewhere = "used_elsewhere"

	// CodeDraftPickRefused answers a draft_pick the draft would not
	// take: no pick is being made, the seat has already picked, a named
	// card is not in the pack it holds, or the wrong number of cards.
	CodeDraftPickRefused = "draft_pick_refused"
	// CodeDraftDeckRefused answers a draft_deck the draft would not
	// take: the deck fails the limited check, or no deck is being
	// built. The message says which, in words for the player.
	CodeDraftDeckRefused = "draft_deck_refused"
)

// LegalMovesRequestsPerSecond is how many legal_moves_request frames
// one connection may send in any one second (ADR 0122 §6.1). The
// requests are answered one at a time on the connection's own read
// goroutine, under the room's lock.
const LegalMovesRequestsPerSecond = 4

// AttackRefusalLimit is the ErrorPayload.Reason of an `illegal_attack`
// frame refused by a CR 508.1c count limit (#1507). A stable token,
// like the illegal_block reasons. AttackRefusalRequirement (#1571) is
// the second.
const AttackRefusalLimit = "attack_limit"

// AttackRefusalRequirement is the ErrorPayload.Reason of an
// `illegal_attack` frame refused by CR 508.1d (#1571): the declaration
// — or the active player's pass that ends it in declare_attackers —
// would leave unobeyed an attack requirement it could obey
// ("attacks each combat if able", goad). CardID is the creature
// carrying the requirement; the message names the requirement.
const AttackRefusalRequirement = "attack_requirement"

// AttackRefusalBand is the ErrorPayload.Reason of an `illegal_attack`
// frame refused because a band in the declaration breaks CR 702.22c-d
// (ADR 0224): two creatures without banding in one band, or a band
// whose creatures attack different things. CardID is a creature in the
// band; the message names the problem.
const AttackRefusalBand = "band"

// Frame is the envelope around every message. Payload is left as raw JSON
// and decoded by whichever handler owns the Kind.
type Frame struct {
	V       int             `json:"v"`
	Kind    Kind            `json:"kind"`
	ID      string          `json:"id"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// VisibilityPayload is the payload of a KindVisibility frame. Visible
// is required: a frame without it is refused, so a client cannot hide
// itself by accident.
//
// Tab names the page behind the connection, for as long as it stays
// open, and IdleMS is how long ago a person last clicked or pressed a key
// in it, absent if never (#9317). With no Tab the connection takes no part
// in choosing which of a seat's devices passes for it.
type VisibilityPayload struct {
	Visible *bool  `json:"visible"`
	Tab     string `json:"tab,omitempty"`
	IdleMS  *int64 `json:"idle_ms,omitempty"`
}

// SeatUsePayload is the payload of a KindSeatUse frame. Here is whether
// this connection's device is the one its seat was used on last. A client
// takes it to be so until told otherwise.
type SeatUsePayload struct {
	Here bool `json:"here"`
}

// PingPayload is the payload body for a Kind == KindPing frame.
type PingPayload struct {
	Msg string `json:"msg,omitempty"`
}

// PongPayload is the payload body for a Kind == KindPong frame.
type PongPayload struct {
	Msg        string `json:"msg,omitempty"`
	ServerTime string `json:"server_time"`
}

// ErrorPayload is the payload body for a Kind == KindError frame.
// Code is one of the well-known protocol.Code* constants and is the
// stable handle clients pattern-match on; Message is human-readable
// debug copy. Some codes carry additional structured detail in the
// optional fields below — the wire stays small for the common case
// (omitempty everywhere) but the client can render richer
// affordances without parsing the message string.
type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Missing populates `code: "insufficient_mana"` (S15 sub-PR 3).
	// Each entry is a brace-formatted symbol the caster's pool
	// can't cover ("{R}", "{1}", "{W/U}"). The client renders an
	// "Override strict mode for this cast" toast that re-fires the
	// action with `force_cast: true`. Omitted for other codes.
	Missing []string `json:"missing,omitempty"`
	// CardID populates the structured-error frames that reference
	// a specific card the user was acting on (insufficient_mana
	// carries the card being cast, illegal_block the blocker). Lets the client correlate the
	// toast with its cast UI without keeping an in-flight map of
	// "what was the last action's instance_id?". Empty for
	// generic errors. Added in S15 sub-PR 3.
	CardID string `json:"card_id,omitempty"`
	// Reason populates `code: "illegal_block"`: the stable snake_case
	// token naming why the block was refused ("cant_block",
	// "cant_be_blocked", "flying", "landwalk"), the value of
	// game.BlockReason. Stable once shipped, like the restriction
	// tokens. CardID carries the refused blocker on the same frame.
	// Omitted for other codes. ADR 0045 addendum Decision 8 (#705).
	//
	// It also populates `code: "attack_tax_unpaid"`, where it is the
	// declaration's whole CR 508.1h price as a cost string ("{2}{2}"
	// for two attackers into Propaganda) rather than a token. One
	// field, two codes, because both answer "why" in the shape their
	// own code documents. ADR 0080 (#1063).
	//
	// And `code: "illegal_attack"`, where it is AttackRefusalLimit
	// ("attack_limit") for a declaration a CR 508.1c count limit
	// refused (#1507), or AttackRefusalRequirement
	// ("attack_requirement") for a declaration or pass that leaves a
	// CR 508.1d requirement unobeyed (#1571).
	Reason string `json:"reason,omitempty"`
	// PaperPayment populates `code: "paper_payment_required"` (#3855):
	// what the pool left unpaid on a waived payment that something
	// reads, one slot per mana. The client opens the paper payment
	// picker, prefilled with each slot's first option, and re-sends
	// the refused cast_spell / activate_ability with `paper_payment`.
	PaperPayment *PaperPaymentPrompt `json:"paper_payment,omitempty"`
}

// PaperPaymentPrompt is the paper_payment_required frame's detail
// (#3855, ADR 0068 amendment 2026-10-15).
type PaperPaymentPrompt struct {
	// Slots is the shortfall, coloured requirements first and then
	// the generic, each with the symbols that may pay it.
	Slots []PaperPaymentSlot `json:"slots"`
	// ArtifactSources asks, per mana, whether an artifact made it
	// (Coin of Mastery reads "mana from an artifact source").
	ArtifactSources bool `json:"artifact_sources,omitempty"`
}

// PaperPaymentSlot is one mana of a shortfall, or, with Count above
// one, a run of that many identical mana named once (#3904): a run
// longer than the engine lists slot by slot. The answer for it is one
// `paper_payment.mana` entry with the same count.
type PaperPaymentSlot struct {
	Symbol  string   `json:"symbol"`
	Options []string `json:"options"`
	Count   int      `json:"count,omitempty"`
	// X marks a slot of the {X} part of the cost (#3941): the mana a
	// "spend only <colours> mana on X" clause restricts. The mana the
	// client declares for it carries `x: true`.
	X bool `json:"x,omitempty"`
}

// ActionPayload is the payload body for a Kind == KindAction frame
// (client → server). It carries a typed action name and an
// action-specific params blob that the server decodes based on Type.
// See the actions package for the full catalog of action types.
type ActionPayload struct {
	Type   string          `json:"type"`
	Player string          `json:"player,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	// IfSeq is the seq of the snapshot a pass_priority was decided on
	// (#8774). When set, the pass is refused with CodeStaleSeq unless the
	// table is still at that seq. Every other action ignores it.
	IfSeq *uint64 `json:"if_seq,omitempty"`
}

// ChatPayload is the payload body for a Kind == KindChat frame in
// either direction. Client → server: only Text is honoured; the server
// re-stamps AuthorID, AuthorName, and Timestamp from the connection's
// principal before broadcasting. Server → client: all four fields are
// authoritative.
//
// Chat frames bypass Room.Apply: they don't mutate game state, don't
// bump the snapshot seq, and don't appear in crash-recovery dumps.
// Reconnecting clients see an empty chat history; persistent chat
// arrives with the S11 replay log.
type ChatPayload struct {
	AuthorID   string `json:"author_id,omitempty"`
	AuthorName string `json:"author_name"`
	Text       string `json:"text"`
	Timestamp  string `json:"timestamp"`
	// Kind classifies the line so a client can render or suppress it
	// without parsing the text. Empty means ChatKindSay — every
	// human-typed message, and the only value handleChat ever
	// stamps. The bot kinds are server-originated (S31 sub-PR 8); a
	// client that tries to send one has it overwritten, because
	// handleChat re-stamps every authoritative field.
	Kind string `json:"kind,omitempty"`
	// Reason carries the deciding policy's Decision.Reason on a bot
	// line. Split out of Text rather than appended to it, because
	// the two halves have different rules: the announcement is
	// mandatory disclosure and every client must show it, while the
	// reasoning is a debug surface behind the "show bot reasoning"
	// setting.
	Reason string `json:"reason,omitempty"`
}

// Chat kinds. ChatKindSay is the zero value and covers everything a
// human types. The two bot kinds exist so a client can treat
// disclosure and debug narration differently — ADR 0033 §8.
const (
	// ChatKindSay is an ordinary message from a seat or a spectator.
	ChatKindSay = "say"
	// ChatKindBotImprovisation is a bot disclosing that it applied an
	// effect by hand because the catalog could not execute it.
	// Clients MUST show these: an unannounced improvisation is a bot
	// cheating.
	ChatKindBotImprovisation = "bot_improvisation"
	// ChatKindBotReasoning is a bot narrating why it chose a move.
	// Hidden unless the viewer turns on "show bot reasoning". It can
	// disclose cards in the bot's OWN hand — which is a disadvantage
	// the bot accepts, not an information leak: a policy never sees
	// another seat's hidden state, so it has none to spill.
	ChatKindBotReasoning = "bot_reasoning"
	// ChatKindBotNotice is a bot telling the table something about the
	// seat itself rather than a move: an own-key seat falling back to
	// the heuristic (ADR 0182). Clients show it with no setting, the
	// way they show an improvisation, but a viewer may dismiss it.
	ChatKindBotNotice = "bot_notice"
)

// MaxChatTextLen caps the text size of a single chat message. Messages
// exceeding this length are rejected with a bad_request error.
const MaxChatTextLen = 1000

// SnapshotPayload is the payload body for a Kind == KindSnapshot
// frame (server → client). It carries a full authoritative view of
// the game state. The server emits a snapshot on initial connect and
// after every successful action.
//
// S03 deliberately broadcasts full snapshots rather than incremental
// deltas. Bandwidth is not a concern at four clients; diff-based
// delta frames can be added later without a protocol version bump.
type SnapshotPayload struct {
	// Seq is a per-game sequence number, incremented before each
	// broadcast, monotonically increasing WITHIN one Generation
	// (#523, ADR 0044 decision 5). Clients use it to detect dropped
	// or out-of-order frames — but only against another frame of the
	// same Generation; a lower Seq under a NEW Generation is not a
	// dropped frame, it is a deliberate rewind (see Generation below)
	// and must be accepted.
	Seq uint64 `json:"seq"`
	// Generation is this room's restore generation: 0 for a room
	// that has never been rebuilt from disk, and bumped by one every
	// time the server restarts and restores it from its last written
	// restore point. Because a restore point is only ever written
	// from a state with no live continuations (see
	// internal/game/snapshot.go), a restart can rewind Seq to an
	// earlier value than a connected client already rendered — the
	// game ran on through states the restart cannot rebuild exactly.
	// A client that tracks Generation can tell that apart from an
	// out-of-order delivery: same Generation, Seq must not decrease;
	// a Generation change means "discard what you were tracking and
	// render this frame regardless of its Seq". See docs/protocol.md.
	Generation uint64 `json:"generation"`
	// RestoredSeq is the seq this Generation began at: the restore
	// point's own. It is on the first frame a connection gets, and
	// omitted at generation 0. A returning client that had rendered a
	// higher one lost actions to the restart, even when the table has
	// since been played past the seq it held.
	RestoredSeq uint64   `json:"restored_seq,omitempty"`
	Game        GameView `json:"game"`
	// Annotation tags the replay line this payload produced with an
	// out-of-band note about what caused it. Set only on the replay /
	// crash-dump path (ws.Room.captureLocked); the WebSocket snapshot
	// frame is built separately and never carries one, so no client
	// ever sees this field.
	//
	// Its whole job is greppability. The replay log is a stream of
	// full snapshots, so "what happened here" normally has to be
	// diffed back out of two consecutive lines; an annotation says it
	// outright, and `grep bot_improvisation replays/*.jsonl` finds
	// every bot improvisation in a game that went wrong. Added in S31
	// sub-PR 8 (ADR 0033 §8).
	Annotation *ReplayAnnotation `json:"annotation,omitempty"`
}

// Replay annotation tags. These are grep handles — keep them stable.
const (
	// ReplayTagBotImprovisation marks the single commit in which a
	// bot applied a bundle of sandbox verbs by hand because the
	// catalog could not execute the effect its line needed.
	ReplayTagBotImprovisation = "bot_improvisation"
)

// ReplayAnnotation is the note attached to one replay line.
//
// Everything in it is public information — it repeats what the table
// was told in chat — so it is safe inside an artifact a player can
// download. Nothing here may carry hidden state.
type ReplayAnnotation struct {
	// Tag is the grep handle, one of the ReplayTag* constants.
	Tag string `json:"tag"`
	// Seat is the acting seat's player ID, when there is one.
	Seat string `json:"seat,omitempty"`
	// SeatName is that seat's display name, so a replay reads
	// without cross-referencing IDs.
	SeatName string `json:"seat_name,omitempty"`
	// Card names the card the improvisation was played for.
	Card string `json:"card,omitempty"`
	// Effect is the intended effect, in the words the table was given.
	Effect string `json:"effect,omitempty"`
	// Text is the exact chat line that was broadcast, verbatim, so
	// the replay records what the table was actually told rather
	// than a reconstruction of it.
	Text string `json:"text,omitempty"`
	// Reason is the policy's Decision.Reason. Always recorded here;
	// shown in chat only to players who asked for it.
	Reason string `json:"reason,omitempty"`
	// Steps are the wire action types the bundle applied, in order.
	Steps []string `json:"steps,omitempty"`
}

// LegalMovesRequestPayload is the payload of a legal_moves_request
// (ADR 0122 §6.1). Both fields are optional. Empty asks for the bound
// seat's whole list, uncapped by the wire. Source names one card — an
// instance ID — and Choice one prompt — a pending choice's ID, or
// "cleanup_discard" for the cleanup-step discard — whose moves come
// back with every count cap raised to legal.ExpandCeiling. There is no
// field naming a seat: the answer is always for the seat the
// connection is bound to.
type LegalMovesRequestPayload struct {
	Source string `json:"source,omitempty"`
	Choice string `json:"choice,omitempty"`
}

// LegalMovesPayload is the reply to a legal_moves_request, carrying
// the request's id (ADR 0122 §6.1).
//
// Seq and Generation name the state the moves describe: they are the
// seq and generation of the last snapshot, read under the same room
// lock as the moves. A client discards a reply that is not the window
// it is deciding in and asks again after the next snapshot.
//
// Moves is the seat's enumeration with no wire cap — the list
// legal_moves is the capped projection of — or the one card's or
// prompt's moves expanded. Never null. Truncated is the enumerator's
// own cut report for what is listed: each count cap that still left
// moves out.
type LegalMovesPayload struct {
	Seq        uint64          `json:"seq"`
	Generation uint64          `json:"generation"`
	Moves      []LegalMoveView `json:"moves"`
	Truncated  []LegalCutView  `json:"truncated,omitempty"`
}

// AckPayload is the payload of an ack (ADR 0122 §6.4): the seq and
// generation of the state the acknowledged action produced. On the
// connection that sent the action the ack always arrives after that
// state's snapshot, though snapshots of later actions may arrive
// between the two.
type AckPayload struct {
	Seq        uint64 `json:"seq"`
	Generation uint64 `json:"generation"`
}

// DraftDeckPayload is the payload of a draft_deck frame: the deck a
// seat built from its card pool. Main names the pool cards it plays by
// their draft ID, and Basics how many of each basic land it adds
// ("Forest": 9). Every pool card it leaves out is its sideboard (CR
// 100.4b).
type DraftDeckPayload struct {
	Main   []string       `json:"main"`
	Basics map[string]int `json:"basics,omitempty"`
}

// DraftTradePayload is the payload of a draft_trade frame: the trade
// answered, and a card of the seat's pool (the reveal, or an offer), the
// seat whose offer the drafter accepts, or decline.
type DraftTradePayload struct {
	Trade   int    `json:"trade"`
	Card    string `json:"card,omitempty"`
	Seat    int    `json:"seat,omitempty"`
	Decline bool   `json:"decline,omitempty"`
}

// DraftActionPayload is the payload of a draft_action frame: the face-up
// card, and the seat (Illusionary Informant) or pack target (Whispergear
// Sneak) it looks at.
type DraftActionPayload struct {
	Card string `json:"card"`
	Seat int    `json:"seat,omitempty"`
	Pack string `json:"pack,omitempty"`
}

// DraftChoicePayload is the payload of a draft_choice frame: the prompt
// answered and the colour chosen (W, U, B, R or G).
type DraftChoicePayload struct {
	Prompt int    `json:"prompt"`
	Color  string `json:"color"`
}

// DraftSelectPayload is the payload of a draft_select frame: the cards
// chosen so far for the pick at Round and Pick, replacing any sent
// before. Empty clears the choice. It is never answered: one that is out
// of date is dropped.
type DraftSelectPayload struct {
	Round int      `json:"round"`
	Pick  int      `json:"pick"`
	Cards []string `json:"cards"`
}

// DraftPickPayload is the payload of a draft_pick frame: the cards the
// seat takes from the pack it holds, by their draft card IDs. Exactly
// as many as the pick takes (one, or two in pick two).
type DraftPickPayload struct {
	Cards []string `json:"cards"`
	// Use names face-up cards of the seat's pile it uses as it drafts
	// (CR 905.2c, #6102): each is one of the view's `actions`, used on
	// the first card of the pick it fits. Absent for a plain pick.
	Use []string `json:"use,omitempty"`
	// AddPack adds a booster pack to the draft after drafting a Lore
	// Seeker (the view's `add_pack`). Random is a pick by a seat that
	// must draft at random (the view's `random`): Cards is then empty.
	AddPack bool `json:"add_pack,omitempty"`
	Random  bool `json:"random,omitempty"`
	// Guess is Spire Phantasm's guess: a card ID of the pack the pick
	// leaves (the view's `guess`).
	Guess string `json:"guess,omitempty"`
}
