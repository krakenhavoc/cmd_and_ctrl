// Package lobby owns the non-play surface of cmd_and_ctrl: game
// metadata, invite tokens, and seat claiming. At S04 this is a thin
// in-memory registry layered over the ws.RoomManager: a "game" is
// the combination of a game.Game (the authoritative state), a Room
// (the broadcast wrapper), and a GameMeta (display name, invite
// token, seat claims).
//
// The lobby package is the ONLY place that creates new games and
// routes players into them. The HTTP handlers (see http.go) are a
// thin translation layer — all validation lives here.
package lobby

import (
	"crypto/sha256"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/capacity"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/moderation"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/token"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// Errors returned by Lobby methods. Kept as sentinels so HTTP
// handlers can map them to status codes without string matching.
var (
	ErrGameNotFound  = errors.New("lobby: game not found")
	ErrInvalidInvite = errors.New("lobby: invalid invite token")
	ErrGameFull      = errors.New("lobby: game is full")
	// ErrFormatDecksLoaded refuses a format change at a table where a
	// seat already has a deck: the deck was checked against the format
	// the table had (ADR 0222 §1).
	ErrFormatDecksLoaded = errors.New("lobby: the format cannot change once a seat has a deck; make a new table for another format")
	// ErrCasualDecksLoaded refuses turning the Casual option off at a
	// table where a seat already has a deck: the deck may hold cards
	// only a Casual table accepts (seam S7-32).
	ErrCasualDecksLoaded = errors.New("lobby: Casual cannot be turned off once a seat has a deck; the decks were checked against it")
	// ErrDeckWrongFormat refuses a built-in deck at a table of another
	// format.
	ErrDeckWrongFormat = errors.New("lobby: that deck is built for another format")
	ErrGameStarted     = errors.New("lobby: game already started")
	ErrEmptyName       = errors.New("lobby: name is required")
	ErrSeatTaken       = errors.New("lobby: seat already claimed")
	ErrPlayerNotInGame = errors.New("lobby: player is not in this game")

	// ErrGameArchived is returned by every way into a retired table
	// (#4564, ADR 0211 §4 "Closed means closed"): a seat (join), a
	// spectator, a deck, a bot, a start, a seat-reclaim ticket and a
	// WebSocket upgrade by anyone but an admin. The HTTP layer maps
	// it to 409 with CodeGameClosed. Unarchive first; the state is
	// all still there.
	ErrGameArchived = errors.New("lobby: game is archived")

	// ErrGameNotActiveForSpawn is returned by Spawn when the
	// game has not started (or has ended). Dev-only path.
	ErrGameNotActiveForSpawn = errors.New("lobby: game must be active to spawn cards")

	// ErrNotABot is returned by RemoveBot for a human seat.
	ErrNotABot = errors.New("lobby: seat is not a bot")
	// ErrUnknownBotTier is returned when a bot is added with a tier
	// the host doesn't offer.
	ErrUnknownBotTier = errors.New("lobby: unknown bot tier")

	// ErrInvalidInviteKind is returned by RotateInvite for a kind
	// other than InvitePlayer or InviteSpectator.
	ErrInvalidInviteKind = errors.New("lobby: invalid invite kind")
	// ErrAlreadySeated is returned when a signed-in person claims, or
	// links Discord to, a second seat at a table where they already
	// hold one, and when a guest joins with the session of a seat they
	// hold there (#8870). One person, one seat per table (ADR 0051 sub-PR
	// 4).
	ErrAlreadySeated = errors.New("lobby: you already hold a seat at this table")

	// ErrNameTaken refuses a guest a name already in use at the table
	// (#8845): the board, the log and a report could not tell the two
	// apart. A signed-in person keeps their own name. The text is shown to
	// the person as it is.
	ErrNameTaken = errors.New("That name is already taken at this table. Pick another one.") //nolint:staticcheck // a sentence for the player

	// ErrAgentSignedIn refuses an agent join that carries a signed-in
	// person (ADR 0122 §7, decision 2): an agent seat joins as a guest
	// and never has a user or a Discord identity.
	ErrAgentSignedIn = errors.New("lobby: an agent seat joins as a guest")

	// ErrSeatIsAgent refuses linking Discord to an agent seat (ADR
	// 0122 §7): the seat stays a guest, and its badge stays on it.
	ErrSeatIsAgent = errors.New("lobby: seat is an AI agent's guest seat")
)

// GameMeta is the lobby-facing projection of a game. It holds the
// invite token and the display-level seat list (player names only;
// card data lives on the game.Game). Exposed over JSON by http.go.
type GameMeta struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	CreatedAt   time.Time `json:"created_at"`
	InviteToken string    `json:"invite_token,omitempty"` // omitted from list responses; see PublicSeat
	// SpectatorInvite is a separate token that grants read-only access
	// to a game (cannot claim a seat, cannot send action frames).
	// Issued at Create time alongside the player invite. Stripped
	// from list responses for the same reason as InviteToken — only
	// the admin and seated players see it. Added in S11.
	SpectatorInvite string     `json:"spectator_invite,omitempty"`
	Players         []SeatInfo `json:"players"`
	State           string     `json:"state"` // "lobby" | "active" | "ended"

	// ArchivedAt is set when an operator retires the table: it drops
	// out of the default listing but nothing on disk is removed, so
	// the engine snapshot, the replay JSONL and this metadata all
	// survive and Unarchive puts it back. Nil for a live table.
	//
	// Archiving is deliberately the reversible half of a pair —
	// Delete is the irreversible one, and it takes the replay with
	// it (RoomManager.Delete reaps the snapshot, the replay log and
	// the restore point). See docs/lobby.md.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`

	// HostPlayerID is the seat that hosts the table (ADR 0075 §2.1):
	// it may manage the table alongside the server admin. The zero
	// UUID means no host yet (nobody human has sat down) or none left.
	// It is the room's effective host mirrored here — see host.go and
	// ws/host.go for who hosts and how it passes on.
	HostPlayerID uuid.UUID `json:"host_player_id,omitempty"`

	// HostDiscordID is a named host still waiting to sit down: the
	// Discord user POST /games was told should host (the /c2-invite
	// invoker). Cleared once that identity claims a seat, or by an
	// explicit transfer. Persisted with the meta but never served:
	// copyMeta, which every outbound meta passes through, blanks it.
	HostDiscordID string `json:"host_discord_id,omitempty"`

	// CreatedBy is games.created_by (ADR 0051 decision 2): the
	// users(id) of whoever called POST /games while signed in, or
	// uuid.Nil for an admin-created or file-imported game. Never
	// serialized — the raw UserID is not this table's business to
	// hand any caller. redactMetaFor turns it into the per-viewer
	// IsCreator bit below and every outbound path goes through it.
	// Distinct from HostPlayerID (ADR 0075 §2.1): the creator need
	// not be seated, and a seated host need not be the creator.
	CreatedBy uuid.UUID `json:"-"`

	// Practice marks the tutorial's practice table (ADR 0076 §2.2,
	// practice.go): one human seat and one `random` bot, created by
	// POST /games/practice, never listed and never persisted. The
	// client reads it to know the table it is on is the tutorial's.
	Practice bool `json:"practice,omitempty"`
	// DraftID is the draft this table is a match of (draft_matches.go),
	// "" for any other table. The client offers the way back to it.
	DraftID string `json:"draft_id,omitempty"`
	// IsCreator reports, for THIS response's viewer only, whether
	// they created the game (#1098). Computed by redactMetaFor from
	// CreatedBy and the requesting principal's UserID; never the raw
	// creator identity, so one caller can never learn who created
	// somebody else's table. Omitted (false) for every response that
	// does not go through redactMetaFor.
	IsCreator bool `json:"is_creator,omitempty"`

	// Turn is the turn number of a game in play (ADR 0158 §1 item 4):
	// the game view's turn.number, the number the board shows. Set only
	// by List, and only while the game is active; zero (omitted)
	// otherwise, and during the opening roll, before turn 1 begins. Never persisted: the engine is the authority, and the
	// list reads it fresh each time.
	Turn int `json:"turn,omitempty"`
	// VoiceRoom is whether the host asked for a Discord voice room
	// (ADR 0159 §1). Public: a table list may show which tables have
	// voice. The room's own state rides the game view (§6).
	VoiceRoom bool `json:"voice_room,omitempty"`
	// LFG is whether the host posted the table to the Discord #lfg
	// board (ADR 0161 §1). Public: the post itself is.
	LFG bool `json:"lfg,omitempty"`
	// LFGStatus is the post's state while LFG is on: pending, posted
	// or unavailable (lfg_board.go). Never persisted; the LFG manager
	// reports it.
	LFGStatus string `json:"lfg_status,omitempty"`
	// Results is whether the host opted the table in to a results post
	// in the Discord #game-results channel when its game ends (ADR 0174
	// §1). Public: the table's seats should see that the result of
	// their game will be posted with their names.
	Results bool `json:"results,omitempty"`
	// FriendsJoin and FriendsWatch are the host's "Friends of the
	// players can join" and "Friends of the players can watch" (ADR 0213
	// §8, slice 5, migration 0046), both off by default. Public: they
	// say only who may come in, as the #lfg choice does.
	FriendsJoin  bool `json:"friends_join,omitempty"`
	FriendsWatch bool `json:"friends_watch,omitempty"`
	// Format is the table's format (ADR 0222 §1): "standard", or
	// omitted for Commander, the default. A cache of the engine's
	// table settings, which are the authority (syncFormatLocked).
	Format string `json:"format,omitempty"`
	// TwoHeadedGiant is whether the table plays Two-Headed Giant (#8521,
	// ADR 0248): its seats pair into teams, the first two seats and the
	// last two. A cache of the engine's table settings, like Format.
	TwoHeadedGiant bool `json:"two_headed_giant,omitempty"`
	// Emperor is whether the table plays the Emperor variant (#8523, ADR
	// 0250): six seats in two teams of three, seats 1–3 and 4–6, each
	// with its emperor in the middle. A cache of the engine's table
	// settings, like Format.
	Emperor bool `json:"emperor,omitempty"`
	// Star is whether the table plays the Star variant (#8524, ADR
	// 0252): five seats, each player's enemies the two not beside them.
	// A cache of the engine's table settings, like Format.
	Star bool `json:"star,omitempty"`
	// MaxSeats is how many seats the table has: its format's, or the
	// plan's players at a smaller scheduled table. Omitted at a four-seat
	// table.
	MaxSeats int `json:"max_seats,omitempty"`
	// HeldSeats is how many seats a scheduled table holds for the people
	// who reserved them, and HeldUntil when the last hold runs out, Unix
	// ms (ADR 0215 §3). Public like the plan's open_seats, and never who
	// they are for (§11). Copied from the plan (syncSeatsLocked).
	HeldSeats int   `json:"held_seats,omitempty"`
	HeldUntil int64 `json:"held_until,omitempty"`
	// BestOf is the length of the table's match (ADR 0222 §3): 3, or
	// omitted for a best-of-one and for a table with no match. A cache
	// of the engine's table settings, like Format. Once a best-of-three
	// has started, List also gives each seat its games won
	// (GamePlayer.MatchWins) and the number of the game in play
	// (MatchGame).
	BestOf int `json:"best_of,omitempty"`
	// MatchGame is the number of the game a best-of-three is on, set by
	// List from the engine. Omitted before the match starts and at
	// every other table.
	MatchGame int `json:"match_game,omitempty"`
}

// Archived reports whether the table has been retired from the
// active listing.
func (m GameMeta) Archived() bool { return m.ArchivedAt != nil }

// SeatInfo is the lobby-level view of one seat. As of S05 it
// carries the player-facing deck summary so the lobby UI can render
// a "decks ready: 3/4" indicator without pulling the full deck
// contents.
type SeatInfo struct {
	PlayerID uuid.UUID `json:"player_id"`
	Name     string    `json:"name"`
	Seat     int       `json:"seat"`
	// DeckName, if set, is the parsed deck's display name. Empty
	// when the seat is still using the placeholder deck handed out
	// at join time.
	DeckName string `json:"deck_name,omitempty"`
	// deckLabel is the name made from the list of a deck that has none
	// of its own; DeckName is then empty here, and redactMetaFor fills it
	// in for a viewer who may know the list (deck_label.go).
	deckLabel string
	// DeckPower is the seated library deck's estimated power level on
	// the Commander Bracket scale, 1 to 5 in half steps, or 0 (omitted)
	// when the deck is unrated or did not come from a library (#3671,
	// decks.power_level). Public: the table sees how strong the decks
	// are before it starts.
	DeckPower float64 `json:"deck_power,omitempty"`
	// DeckUploaded reports whether the seat has uploaded a real deck
	// (vs. the placeholder). Start refuses to transition the game
	// until every seat has DeckUploaded == true.
	DeckUploaded bool `json:"deck_uploaded"`

	// CommanderCards is the seated deck's commanders (ADR 0212 phase
	// B2), in the shape GET /me/decks, GET /decks and GET /bot/options
	// give a deck's and resolved by the same code (libraryCommanders):
	// a printing with an image for /cards/{id}/image, never an image
	// URL, and each one's colour identity. ColorIdentity is their union
	// in WUBRG order, as on a saved deck. The lobby card draws them as
	// the seat's art and pips.
	//
	// Unlike deck_name, they are served only to the table's own people
	// (owner decision 3): its seats, its spectators, its creator and
	// the admin. So they are never set on the lobby's own copy of a
	// seat: the lobby keeps them in commanders, below, and only
	// redactMetaFor copies them here, for a viewer who may see them.
	// A path that serializes a seat without it (the invite preview, a
	// join or spectate answer) sends neither field.
	CommanderCards []myDeckCommander `json:"commander_cards,omitempty"`
	ColorIdentity  []string          `json:"color_identity,omitempty"`
	// commanders is the lobby's record of them: set when a deck is
	// seated (SetDeck, a bot, a rematch seat, the practice table) and
	// read again from the restored game after a restart (loadEntry).
	// Nil before a deck is in, with no card index, and for a deck with
	// no commander. Replaced, never mutated, so copies of a SeatInfo
	// may share it.
	commanders *seatCommanders
	// secretCommanders is set when the seat's deck starts the game with a
	// conspiracy that keeps every player's commanders secret until first
	// cast (Command From the Shadows, S82 GAP10 seam S10-03): while any
	// seat has it, each seat's commanders reach its own player alone
	// (withSeatCommanders). Set with commanders, from the same cards.
	secretCommanders bool

	// DiscordID + DiscordAvatarHash are populated for seats claimed
	// via the OAuth flow (S12.5). The client uses DiscordID to build
	// the /avatars/<id>/<hash>.png URL; DiscordAvatarHash is there
	// so the hash is visible to opponents without reading every
	// other player's session. Empty for seats joined via the manual
	// name form. DisplayName carries Discord's global_name (or
	// username fallback) so the lobby and seat label render the
	// friendly name even before the avatar cache populates.
	DiscordID         string `json:"discord_id,omitempty"`
	DiscordAvatarHash string `json:"discord_avatar_hash,omitempty"`
	DisplayName       string `json:"display_name,omitempty"`

	// IsBot / BotTier / BotDeck mark a seat added via POST
	// /games/{id}/seats/bot and driven by an aiseat runner once the
	// game starts. BotDeck is the curated-deck ID it was seated with,
	// empty when the caller supplied a raw decklist instead.
	// Added in S31 sub-PR 4.
	IsBot   bool   `json:"is_bot,omitempty"`
	BotTier string `json:"bot_tier,omitempty"`
	BotDeck string `json:"bot_deck,omitempty"`
	// BotOwnKey marks a bot seat that runs on the model key of the
	// person who added it (ADR 0182). Public, so the table can see
	// whose model a bot is, in the sense of "a player's own", without
	// learning whose: BotKeyOwner (the users.id) and BotKeyModel stay
	// on the server, in seats.bot_key_user_id and bot_key_model.
	BotOwnKey   bool      `json:"bot_own_key,omitempty"`
	BotKeyOwner uuid.UUID `json:"-"`
	BotKeyModel string    `json:"-"`

	// IsAgent / AgentClient mark a seat played by an AI agent through
	// an MCP client (ADR 0122 §7): a guest seat whose join declared
	// `agent`. AgentClient is the client's declared name, normalised
	// by NormalizeAgentClient. Public: the lobby list and the invite
	// preview carry them, exactly as the game view's PlayerView does.
	// Read back from game.Player on restore (loadEntry). The seats row
	// also carries AgentClient since migration 0010 (ADR 0124 §6), for
	// the admin views of a table whose restore point is gone; the
	// engine stays the authority. Never cleared once set.
	IsAgent     bool   `json:"is_agent,omitempty"`
	AgentClient string `json:"agent_client,omitempty"`

	// StandIn is the bot tier playing this person's seat while they
	// are away (ADR 0177 §4), "" while they play it. The seat stays
	// theirs: IsBot stays false, so the reclaim, the statistics and the
	// DMs keep treating it as the person's. StandInSince is when the
	// bot took it. Both ride seats.stand_in / stand_in_since (migration
	// 0026). Public: the table sees the seat is played by a bot.
	StandIn      string     `json:"stand_in,omitempty"`
	StandInSince *time.Time `json:"stand_in_since,omitempty"`

	// IsHost marks the table host (ADR 0075 §2.1). Never true on a bot
	// or agent seat. Mirrors GameMeta.HostPlayerID.
	IsHost bool `json:"is_host,omitempty"`

	// Life is the seat's life total while the game is in play (ADR 0158
	// §1 item 4), set by List alongside GameMeta.Turn. Nil (omitted) in
	// the lobby, once the game has ended, and on every other route.
	// Public at the table: every seat and spectator sees it.
	Life *int `json:"life,omitempty"`

	// MatchWins is the games this seat has won in the table's
	// best-of-three (ADR 0222 §3), set by List once the match has
	// started and kept after it ends. Nil (omitted) at every other
	// table, a best-of-one included.
	MatchWins *int `json:"match_wins,omitempty"`

	// UserID is the users row of the signed-in person holding the seat
	// (seats.user_id, ADR 0051 sub-PR 4), or "" for a guest, a bot,
	// and a Discord seat still waiting for its person to sign in again
	// (seats.pending_discord_id). Server-side only: it is the proof
	// behind "My games" and user seat reclaim, and it never goes on
	// the wire — the other seats have no use for it.
	UserID string `json:"-"`

	// DeckID is the library deck (decks(id), ADR 0051 decision 7, S34
	// sub-PR 5) this seat's cards came from, or "" when they did not:
	// a guest's upload, a signed-in player's ad-hoc paste that wasn't
	// saved (format "url"), or a pre-built catalog deck (which has its
	// own id system — see uploadDeckResponse.DeckID — and is never a
	// decks(id) row). Not exposed over JSON: nothing on the client
	// reads it yet, and seats.deck_id existing as a real foreign key
	// (migration 0005) is the reason it must never be set to anything
	// other than a genuine decks(id) or "".
	DeckID string `json:"-"`
}

// BotHost runs bot seats. Satisfied by *aiseat.Manager; an interface
// rather than the concrete type so lobby tests can record the calls
// without standing up runners. Added in S31 sub-PR 4.
type BotHost interface {
	// Tiers lists the policy tiers a bot may be added with. Only the
	// ones that can actually play: a tier that is declared but not
	// built is refused at add time, never silently downgraded.
	Tiers() []string
	// StartBots launches a runner for each seat on the given room.
	StartBots(room *ws.Room, seats []aiseat.SeatSpec)
	// StopBots cancels every runner on the game, if any.
	StopBots(gameID uuid.UUID)
}

// BotTierReasons is the optional half of BotHost: a host that can say
// WHY a declared tier is not on offer implements it, and the picker
// shows the reason instead of an unexplained grey row ("needs a model
// endpoint" is a thing an operator can act on; a disabled radio
// button is not). Satisfied by *aiseat.Manager.
//
// Optional rather than part of BotHost because the reason is picker
// copy, not a contract: a host that cannot explain itself still
// refuses the tier correctly.
type BotTierReasons interface {
	// TierReason is the one-line explanation for an unavailable tier,
	// and empty for an available one.
	TierReason(tier string) string
}

// Lobby holds the set of games currently known to the server, keyed
// by game ID. Safe for concurrent use.
// StateBroadcaster pushes a captured game view to every WS client
// connected to a game. Satisfied by *ws.Hub; narrow so lobby tests
// can record broadcasts without standing up a hub.
type StateBroadcaster interface {
	BroadcastState(gameID uuid.UUID, seq uint64, view protocol.GameView)
}

type Lobby struct {
	mu    sync.Mutex
	games map[uuid.UUID]*gameEntry
	// drafts is every live booster draft (drafts.go, ADR 0222 §5). A
	// draft is not a game: it is in memory only and has no entry in
	// games.
	drafts map[uuid.UUID]*draftEntry
	// draftWatchers counts the goroutines watching a draft
	// (watchDraft), so CloseDrafts can wait for every one to return.
	draftWatchers sync.WaitGroup
	// draftCreate serialises signed-in people's draft creates, which
	// close the creator's earlier draft (CreateDraft). Taken before mu.
	draftCreate sync.Mutex
	// started is when this lobby began, in the whole milliseconds a
	// session's IssuedAt has. No draft is older (DraftLostInRestart).
	started time.Time
	// draftRecorder keeps a signed-in person's finished drafts
	// (draft_matches.go); nil keeps nothing.
	draftRecorder DraftRecorder
	// draftMatchLimits bounds a draft's match tables
	// (draft_matches.go); the zero value is the defaults.
	draftMatchLimits DraftMatchLimits
	mgr              *ws.RoomManager
	// broadcast, when non-nil, receives the post-mutation view of
	// every HTTP-side game mutation (join / deck upload / start) so
	// clients already on the game page see it without waiting for
	// the next WS action. Set once at boot via SetStateBroadcaster.
	broadcast StateBroadcaster
	// bots, when non-nil, is told to start runners for bot seats on
	// Start and to stop them on Delete. Set once at boot via
	// SetBotHost; nil means bot seats can be added but never play
	// (tests, or a server built without the bot host).
	bots BotHost
	// playmats, when non-nil, answers "what is this account's playmat
	// URL" for the seats a signed-in person holds (playmat.go). Set once
	// at boot via SetPlaymats, before RestoreFromDisk; nil means no seat
	// carries one.
	playmats PlaymatSource
	// personalBlocks, when non-nil, is the block list a table's host
	// keeps people out with (personal_blocks.go, ADR 0213 §3). Set at
	// boot via SetPersonalBlocks, which Handler does from Config.Social.
	personalBlocks PersonalBlocks
	// awayPresence, when non-nil, is the hub's answer to "is this seat at
	// the table" for the away clock (away.go, ADR 0177). Set once at
	// boot via SetAwayPresence; nil offers nothing.
	awayPresence AwayPresence
	// away is the away clock's own state: who chose to keep waiting
	// (away.go). Guarded by its own mutex.
	away awayState
	// sched is the scheduler's lock and clock (schedule.go, ADR 0215).
	sched scheduleState
	// idle is the idle sweep's clock (idle.go, ADR 0211). Guarded by
	// its own mutex, a leaf read under l.mu.
	idle idleState
	// gameStats, when non-nil, keeps each stored game's statistics
	// record (ADR 0165); recordStatsLocked writes it when the game ends.
	// statsWG counts the writes still queued or running (WaitGameStats).
	// statsQueue is the one stats worker's queue (ADR 0217 §1), under
	// its own statsMu, and statsRunning says the worker is up.
	gameStats    gamestats.Store
	statsWG      sync.WaitGroup
	statsMu      sync.Mutex
	statsQueue   []statsJob
	statsRunning bool
	// reclaims holds the outstanding seat-reclaim tickets, keyed by
	// the SHA-256 of the token (never the token). In memory only and
	// deliberately so — see reclaim.go.
	reclaims map[[sha256.Size]byte]reclaimEntry
	// voiceOn is ADR 0159 §7: whether this server offers table voice
	// rooms. Set once at boot by SetVoiceRoomsEnabled, before
	// RestoreFromDisk, so a restored table gets its stamp back.
	voiceOn bool
	// voice is the voice manager (ADR 0159 §4), nil when voice rooms
	// are off. Set once at boot by SetVoiceManager.
	voice *VoiceManager
	// lfg is the #lfg manager (ADR 0161 §5), nil when the board is
	// off. Set once at boot by SetLFGManager.
	lfg *LFGManager
	// schedEvents is ADR 0215 §4's Discord event mirror, nil when it is off.
	schedEvents *ScheduledEventManager
	// results is the results feed (ADR 0174), nil when it is off. Set
	// once at boot by SetResultsFeed.
	results *ResultsFeed
	// linkedRoles queues a Discord Linked Roles push for the accounts
	// of a game that ends (ADR 0163 §5), nil when it is off. Set once
	// at boot by SetLinkedRoles.
	linkedRoles RoleConnectionQueue
	// store is where the lobby's half of a game survives the process:
	// games, seats and invites rows (ADR 0051 decision 4). Also the
	// only place an invite is validated against — see resolveInvite.
	// Fixed at construction.
	store Store
	// evictor closes the sockets on a game the lobby deletes on its
	// own initiative — today only a practice table reaped for being
	// idle or replaced (practice.go). Every operator delete goes
	// through the HTTP layer, which evicts with Config.Evictor. Set
	// once at boot via SetEvictor; nil skips the eviction.
	evictor GameEvictor
	// practiceLimits bounds the practice tables (practice.go). The
	// zero value means the defaults; tests shrink them.
	practiceLimits PracticeLimits
	// createMu serialises CreateCapped (player_tables.go), so two
	// creates by one person cannot both pass the open-table cap. It is
	// taken before l.mu and never while holding it.
	createMu sync.Mutex
	// limits, connCount and reserved are the capacity caps (capacity.go,
	// ADR 0148): the installed limits, the hub's connection count, and
	// the load that in-flight creates hold before their entry is
	// registered. The zero limits are every cap off.
	limits    capacity.Limits
	connCount func() int
	reserved  int
	// presence answers "who is on this game's results screen" for the
	// rematch watcher (rematch.go). Set once at boot via SetSeatPresence.
	presence SeatPresence
	// rematchPoll and rematchGrace are the watcher's clocks; zero is the
	// default. Tests shrink them.
	rematchPoll, rematchGrace time.Duration
	// restoreMu serialises RestoreDeferred (restore_deferred.go), so two
	// admin clicks cannot both rebuild the same deferred table. It is
	// taken before l.mu and never while holding it.
	restoreMu sync.Mutex
	// events is told when a table fills or starts (ADR 0162, notify.go).
	// Set once at boot by SetTableEvents; nil tells nobody.
	events TableEvents
	// cardIndex resolves a seated deck's commanders (seat_commanders.go,
	// ADR 0212 phase B2). Set once at boot by SetCardIndex, before
	// RestoreFromDisk; nil gives no seat any commanders. Atomic because
	// the restore pass reads it without l.mu.
	cardIndex atomic.Pointer[cards.Index]
}

// SetEvictor wires the hub in after construction, for the deletes the
// lobby makes on its own (a practice table reaped or replaced). Same
// shape as SetStateBroadcaster.
func (l *Lobby) SetEvictor(e GameEvictor) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.evictor = e
}

// SetBotHost wires the bot runner host in after construction.
func (l *Lobby) SetBotHost(b BotHost) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.bots = b
}

// SetStateBroadcaster wires the hub in after construction (mirrors
// hub.SetManager — lobby and hub are built in sequence at boot, so
// one of the two references has to land via setter).
func (l *Lobby) SetStateBroadcaster(b StateBroadcaster) {
	l.broadcast = b
}

// applyLocked routes a game mutation through the room — bumping seq
// and feeding the crash-dump/replay stream. Callers hold l.mu. On
// success it returns a broadcast thunk the caller must run AFTER
// releasing l.mu: the hub fan-out marshals a filtered snapshot per
// connected client, and doing that under the lobby-wide mutex would
// serialize every other game's lobby operations behind it (and
// couple l.mu to the hub's lock for free). The returned error is
// fn's error verbatim (or a capture failure after fn committed,
// which callers surface as-is: rare, and the mutation has already
// happened).
func (l *Lobby) applyLocked(id uuid.UUID, entry *gameEntry, fn func() error) (func(), error) {
	view, seq, err := entry.room.ApplyExternal(func() error {
		if err := fn(); err != nil {
			return err
		}
		// ADR 0159 §6: a seat that just joined or left changes who may
		// use the voice room, and this commit's capture should say so.
		l.restampVoice(entry)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// ADR 0161 §4: a settings change shows on the table's #lfg post.
	l.lfgChangedLocked(entry)
	if l.broadcast == nil {
		return func() {}, nil
	}
	b := l.broadcast
	return func() { b.BroadcastState(id, seq, view) }, nil
}

// gameEntry is the internal record for one game — the lobby-facing
// metadata plus a back-reference to its Room, so that Lobby can
// answer "does this invite token belong to this game" questions
// without walking the RoomManager.
type gameEntry struct {
	meta GameMeta
	room *ws.Room

	// The games-row columns GameMeta does not carry on the wire.
	createdBy  string
	startedAt  *time.Time
	endedAt    *time.Time
	winnerSeat *int
	outcome    string // "win" | "draw" | "" (games.outcome)
	// reopens is the room's Reopens count these three belong to: a higher
	// one means the ending they record was undone (clearEndLocked).
	reopens int64
	// resultsPost is the table's #game-results message, nil before the
	// first job that may post one. Only the stats worker reads or writes
	// what it points at.
	resultsPost *resultsMessage
	// startedKnown is false for a game that was already running when
	// it came into this lobby with no start time on record (imported
	// from lobby/*.json). syncStateLocked will not invent one.
	startedKnown bool
	// endCounted is set once cmdctrl_games_ended_total has counted this
	// table's end (metrics.go), so no second path counts it again.
	endCounted bool

	// watching is set once watchEnd runs for this entry; stop is
	// closed when the entry leaves l.games, which ends the watcher.
	// watchDone is closed once the watcher has ended.
	watching  bool
	stop      chan struct{}
	watchDone chan struct{}

	// practice marks the tutorial's practice table (practice.go, ADR
	// 0076 §2.2): unlisted, never written to the store, reaped when
	// idle. practiceOwner is who it belongs to for the one-per-person
	// rule ("" opts out), and practiceHuman is the one human seat —
	// the only seat allowed to leave it, and the seat the bot hands
	// the first turn to when it wins the opening roll (ADR 0125 §5.2).
	practice      bool
	practiceOwner string
	practiceHuman uuid.UUID

	// draftMatch marks a limited table a draft opened for one of its
	// matches (draft_matches.go, ADR 0222 §6). It is also a practice
	// entry, for everything that means (unlisted, unstored), with no
	// practice owner or human.
	draftMatch *draftMatchRef

	// blocks are the identities this table will not seat again (blocks.go,
	// table_blocks). Guarded by l.mu like meta.
	blocks map[blockKey]blockInfo

	// voiceChannelID is the table's live Discord voice room
	// (games.voice_channel_id, ADR 0159 §5), "" for none. Written by the
	// voice manager; the lobby only persists it.
	voiceChannelID string
	// voiceReport is the voice manager's last word on the room: its
	// status, link and each Discord member's access. nil until it
	// reports. voicePushSeq is the room's sequence number after the
	// push that report caused, so the idle check does not count it as
	// activity.
	voiceReport  *voiceReport
	voicePushSeq uint64

	// lfgMessageID is the table's live #lfg post
	// (games.lfg_message_id, ADR 0161 §6), "" for none. Written by the
	// LFG manager; the lobby only persists it.
	lfgMessageID string

	// rematchDecks is a deep copy of every seat's deck, kept from Start so
	// a rematch (rematch.go) can seat them again; nil once released, and
	// for a table restored from disk. rematch is the host's offer, and
	// rematchTimer drops the decks if none is made.
	rematchDecks map[uuid.UUID][]game.Card
	rematch      *rematchOffer
	// rematchOf is the finished table this one is the rematch of, while
	// this process remembers it (seat_place.go).
	rematchOf    uuid.UUID
	rematchTimer *time.Timer

	// The idle clocks (idle.go, ADR 0211). lastTouched is the newest
	// lobby-side activity (touchLocked); lastActiveStored is
	// games.last_active_at as last written or loaded, nil for none;
	// residentSince is when the table came into this process (a create,
	// a boot restore, a hot restore), which starts the residency grace;
	// botOnlySince is when the sweep first saw the game left to its
	// bots with nobody at the table, zero while it is not;
	// idleWarnedAt and idleCloseAt are the warning before a started game
	// is closed and when it will close, zero until warned; closedReason
	// is games.closed_reason, "" unless the sweep closed the table.
	lastTouched      time.Time
	lastActiveStored *time.Time
	residentSince    time.Time
	botOnlySince     time.Time
	idleWarnedAt     time.Time
	idleCloseAt      time.Time
	closedReason     string

	// sched is the plan a scheduled table was made from (schedule.go,
	// ADR 0215): its start, its seat count and the seats held for the
	// people who reserved them, copied from the plan's list by the
	// scheduler. nil for every other table, and once the plan is gone.
	sched *entrySchedule
}

// NewLobby constructs an empty Lobby backed by mgr and an in-memory
// Store: nothing the lobby knows survives the process. That is the
// no-database configuration (CMDCTRL_DATA_DIR="") and what tests get
// unless they opt in to a database with NewLobbyWithStore.
func NewLobby(mgr *ws.RoomManager) *Lobby {
	return NewLobbyWithStore(mgr, NewMemoryStore())
}

// NewLobbyWithStore constructs an empty Lobby over mgr and store. New
// games go into both: mgr owns the in-process lifetime of the
// game.Game, and the Lobby owns the metadata + invite layer over it,
// persisted through store.
func NewLobbyWithStore(mgr *ws.RoomManager, store Store) *Lobby {
	l := &Lobby{
		games:    make(map[uuid.UUID]*gameEntry),
		mgr:      mgr,
		reclaims: make(map[[sha256.Size]byte]reclaimEntry),
		store:    store,
		started:  time.Now().Truncate(time.Millisecond),
	}
	if mgr != nil {
		mgr.SetPanicCloseHandler(l.dropAfterPanic)
		mgr.SetReopenHandler(l.restartBotsAfterReopen)
	}
	return l
}

// resolveInvite looks a submitted invite up by its hash. It returns
// ErrInvalidInvite for a malformed, unknown, revoked or expired token,
// and for one that belongs to a different game than want (uuid.Nil
// accepts any game). Any other error is the store failing.
//
// This is a primary-key lookup on SHA-256(token bytes). There is no
// comparison against a secret here for a timing side channel to
// measure: the hash is computed from what the caller sent, and the
// index finds it or does not.
func (l *Lobby) resolveInvite(want uuid.UUID, invite string) (InviteRecord, error) {
	h, ok := hashInvite(invite)
	if !ok {
		return InviteRecord{}, ErrInvalidInvite
	}
	ctx, cancel := storeCtx()
	defer cancel()
	rec, err := l.store.Invite(ctx, h)
	if errors.Is(err, ErrStoreNotFound) {
		return InviteRecord{}, ErrInvalidInvite
	}
	if err != nil {
		return InviteRecord{}, err
	}
	if (want != uuid.Nil && rec.GameID != want) || !rec.Usable(time.Now()) {
		return InviteRecord{}, ErrInvalidInvite
	}
	return rec, nil
}

// Create stands up a new game with the given display name, registers
// it with the RoomManager, and returns the resulting metadata
// (including the invite token the creator should share).
//
// The display name is purely cosmetic at S04 — it appears in the
// lobby listing UI.
//
// Create records no creator (games.created_by NULL); it is CreateBy
// with a zero user.
func (l *Lobby) Create(name string) (GameMeta, error) {
	return l.CreateWith(name, uuid.Nil, "")
}

// CreateBy is Create with the creating user recorded (ADR 0051
// decision 2): games.created_by and both invites' created_by are
// createdBy, or NULL when it is uuid.Nil — an admin session, which is
// a server credential and not a person. A non-zero createdBy must be
// a users row: the column is a foreign key, and a user that does not
// exist fails the create.
func (l *Lobby) CreateBy(name string, createdBy uuid.UUID) (GameMeta, error) {
	return l.CreateWith(name, createdBy, "")
}

// CreateWith is the full create: CreateBy plus an optional named host.
// hostDiscordID, when non-empty, is the Discord user who should host
// the table once they claim a seat (ADR 0075 §2.1); until they do,
// the first human seat hosts. It is stored on the games row
// (host_discord_id) and never served.
func (l *Lobby) CreateWith(name string, createdBy uuid.UUID, hostDiscordID string) (GameMeta, error) {
	name = trimToLimit(name, maxTableNameLen)
	if name != "" {
		// #2984: a typed table name goes through the name filter. The
		// generated ones below are written by hand and checked by a test.
		if err := moderation.Name(name); err != nil {
			return GameMeta{}, err
		}
	}
	if name == "" {
		// A blank name is a request for a surprise (#2630): every create
		// path converges here, so the site, the admin token and the
		// Discord bot all get one. A caller that knows the creator's
		// display name fills it in first, for the personal templates.
		name = SuggestTableName("")
	}
	// The cap comes first: a refused create must cost nothing, and a
	// reservation closes the gap between this check and the entry
	// appearing in l.games (capacity.go).
	release, releaseLocked, err := l.reserveLoad(l.Capacity().TableCost(0, 0), metrics.RefuseTableLoad)
	if err != nil {
		return GameMeta{}, err
	}
	defer release()
	invite, err := token.Random(16)
	if err != nil {
		return GameMeta{}, err
	}
	specInvite, err := token.Random(16)
	if err != nil {
		return GameMeta{}, err
	}

	playerHash, _ := hashInvite(invite)
	specHash, _ := hashInvite(specInvite)

	g := game.NewGame()
	room := l.mgr.Create(g)

	meta := GameMeta{
		ID:              g.ID,
		Name:            name,
		CreatedAt:       g.CreatedAt,
		InviteToken:     invite,
		SpectatorInvite: specInvite,
		Players:         []SeatInfo{},
		State:           string(g.State),
		HostDiscordID:   trimToLimit(hostDiscordID, 32),
		CreatedBy:       createdBy,
	}

	// The invites are minted here and nowhere else, and they are
	// validated only against the store, so a failed write is a failed
	// Create: the game would be unjoinable even in this process.
	created := g.CreatedAt.UTC()
	var creator string
	if createdBy != uuid.Nil {
		creator = createdBy.String()
	}
	ctx, cancel := storeCtx()
	err = l.store.CreateGame(ctx, GameRecord{
		ID:            g.ID,
		Name:          name,
		CreatedBy:     creator,
		State:         string(g.State),
		CreatedAt:     created,
		HostDiscordID: meta.HostDiscordID,
	}, []InviteRecord{
		{Hash: playerHash, GameID: g.ID, Kind: InvitePlayer, CreatedBy: creator, CreatedAt: created},
		{Hash: specHash, GameID: g.ID, Kind: InviteSpectator, CreatedBy: creator, CreatedAt: created},
	})
	cancel()
	if err != nil {
		l.mgr.Delete(g.ID)
		return GameMeta{}, err
	}

	// The plaintext tokens stay on this entry for the life of the
	// process, so GET /games/{id} can still show them to the admin and
	// seated players. Only their hashes are persisted.
	entry := &gameEntry{meta: meta, room: room, stop: make(chan struct{}), startedKnown: true, createdBy: creator,
		residentSince: l.idleNow()}
	l.mu.Lock()
	l.games[g.ID] = entry
	// The entry now carries the cost: drop the reservation in the same
	// section, or a concurrent create would see it twice (#3957).
	releaseLocked()
	l.mu.Unlock()

	return copyMeta(meta), nil
}

// RotateInvite replaces a game's invite of the given kind: the
// current invite of that kind is revoked and a new one is minted,
// hashed and stored — atomically, via Store.RotateInvite — and the
// in-memory plaintext on this process's entry is updated so GET
// /games/{id} keeps showing a usable link without a restart.
//
// This is the escape hatch ADR 0051 decision 4 left open. Create's
// plaintext tokens live only in the memory of the process that
// minted them (see the comment there), so a link lost after a
// restart could never be shown again — the game just sat there with
// an invite nobody could read. Rotating needs nothing from the OLD
// token to do this: Store.RotateInvite revokes by (game, kind), not
// by hash, which is exactly what makes it work when the old
// plaintext is gone. The trade is that the old link — wherever it
// was already shared — stops working the moment this returns.
//
// The new plaintext is returned once, like Create's and
// MintReclaim's; it is not retrievable again after this call except
// from this same process's memory, and not at all after this process
// restarts.
//
// Held under l.mu for the whole call, like every other lobby
// mutation, so two concurrent rotations of the same kind serialize
// (the second sees the first's replacement as "current" and revokes
// that one instead), and a Join/Spectate/Preview racing a rotation
// resolves against the invite as it stood strictly before or
// strictly after this call, never a half-updated state.
func (l *Lobby) RotateInvite(id uuid.UUID, kind InviteKind) (string, GameMeta, error) {
	if kind != InvitePlayer && kind != InviteSpectator {
		return "", GameMeta{}, ErrInvalidInviteKind
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return "", GameMeta{}, ErrGameNotFound
	}

	newToken, err := token.Random(16)
	if err != nil {
		return "", GameMeta{}, err
	}
	newHash, _ := hashInvite(newToken)
	now := time.Now().UTC()

	ctx, cancel := storeCtx()
	err = l.store.RotateInvite(ctx, id, kind, InviteRecord{
		Hash: newHash, GameID: id, Kind: kind, CreatedAt: now,
	}, now)
	cancel()
	if err != nil {
		// Mirrors Create: an invite that never reached the store
		// cannot be redeemed at all, even in this process, since
		// resolveInvite always checks the store — so the in-memory
		// plaintext must not be updated on this path.
		return "", GameMeta{}, err
	}

	switch kind {
	case InvitePlayer:
		entry.meta.InviteToken = newToken
	case InviteSpectator:
		entry.meta.SpectatorInvite = newToken
	}
	// ADR 0161 §4: the #lfg post must not keep a link that stopped
	// working.
	l.lfgChangedLocked(entry)
	l.touchLocked(entry) // ADR 0211 §1
	return newToken, copyMeta(entry.meta), nil
}

// Join claims a seat in game `id` on behalf of `playerName`, guarded
// by `invite` (the token from Create). Returns the updated meta and
// the ID of the newly-seated player (which the client uses on /ws).
//
// At S04 Join adds a placeholder 1-card deck: real deck import lands
// in S05 alongside the Scryfall pipeline. The placeholder commander
// is enough to let Game.Start succeed once min-players is reached,
// which is the narrow correctness goal here — "two tabs can see each
// other in the lobby and both land on the game view".
func (l *Lobby) Join(id uuid.UUID, invite, playerName string) (GameMeta, uuid.UUID, error) {
	return l.JoinWithIdentity(id, invite, playerName, DiscordIdentity{})
}

// DiscordIdentity is the optional OAuth-sourced identity passed
// to JoinWithIdentity. Zero value means "no Discord identity" —
// JoinWithIdentity then behaves exactly like the legacy Join.
type DiscordIdentity struct {
	ID         string
	Username   string
	GlobalName string
	AvatarHash string
}

// Populated reports whether the caller has a real Discord identity
// attached. Used by JoinWithIdentity to decide whether to write
// the Discord* fields to the new SeatInfo.
func (d DiscordIdentity) Populated() bool { return d.ID != "" }

// DisplayName picks the friendly seat label: GlobalName when
// non-empty, else Username. Callers should prefer this over
// building the fallback chain inline.
func (d DiscordIdentity) DisplayName() string {
	if d.GlobalName != "" {
		return d.GlobalName
	}
	return d.Username
}

// JoinWithIdentity is the OAuth-aware seat claim. If identity is
// populated (ID non-empty), the seat's Name defaults to the
// Discord display name — an explicit non-empty playerName
// override wins if the caller wants to force a manual label.
// Non-populated identity is indistinguishable from the legacy
// Join path.
func (l *Lobby) JoinWithIdentity(id uuid.UUID, invite, playerName string, identity DiscordIdentity) (GameMeta, uuid.UUID, error) {
	return l.JoinAs(id, invite, playerName, identity, uuid.Nil)
}

// JoinAs is JoinWithIdentity for a signed-in person: userID is the
// users row of the principal claiming the seat, written to
// seats.user_id (ADR 0051 sub-PR 4). uuid.Nil is a guest, exactly
// JoinWithIdentity.
//
// A person holds at most one seat per table. A second claim by the
// same user is ErrAlreadySeated: seat reclaim by user (POST
// /me/games/{id}/session) finds "the seat whose user_id is theirs",
// and two of them would make that a guess.
func (l *Lobby) JoinAs(id uuid.UUID, invite, playerName string, identity DiscordIdentity, userID uuid.UUID) (GameMeta, uuid.UUID, error) {
	return l.join(id, invite, playerName, identity, userID, nil, credInvite)
}

// AgentDecl is an agent client's declaration at join (ADR 0122 §7):
// the `agent` field of the join body. Client is the MCP client's
// clientInfo.name, normalised by NormalizeAgentClient.
type AgentDecl struct {
	Client string
}

// maxAgentClientLen caps AgentClient (ADR 0122 §7: "cut to 32
// characters of [a-z0-9._-]").
const maxAgentClientLen = 32

// NormalizeAgentClient turns a declared MCP client name into the label
// the badge carries: lower case, every character outside [a-z0-9._-]
// replaced by "-", leading and trailing "-" trimmed, cut to 32
// characters. An empty result is "unknown". The server does this
// rather than refusing a name it does not like, because the badge is
// the point: an odd client name must still produce a badged seat.
func NormalizeAgentClient(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(raw) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > maxAgentClientLen {
		out = strings.Trim(out[:maxAgentClientLen], "-")
	}
	if out == "" {
		return "unknown"
	}
	return out
}

// JoinAgent claims a guest seat for an AI agent's MCP client (ADR 0122
// §7). It is JoinAs with no identity and no user, and with the badge
// set on the engine's player inside the join's own apply, so no
// capture ever shows the seat without it. An agent seat never becomes
// the table's host.
//
// Refusing an agent join from a signed-in session is the HTTP layer's
// job (it is the one that sees the session); this function takes no
// identity at all, so it cannot give an agent seat one.
func (l *Lobby) JoinAgent(id uuid.UUID, invite, playerName string, decl AgentDecl) (GameMeta, uuid.UUID, error) {
	decl.Client = NormalizeAgentClient(decl.Client)
	return l.join(id, invite, playerName, DiscordIdentity{}, uuid.Nil, &decl, credInvite)
}

// joinCred is what a seat claim is let in by.
type joinCred int

const (
	// credInvite: the table's player invite, which is checked.
	credInvite joinCred = iota
	// credHold: a scheduled table's held seat taken with no invite (ADR
	// 0215 §3). The hold is the credential, so invite is not read, and a
	// person with no hold is ErrNoHeldSeat.
	credHold
	// credGrant: an in-app invite from a friend (ADR 0213 §8, slice 5).
	// The HTTP layer has checked the grant, which lives outside the
	// lobby (friend_grants.go); invite is not read. A signed-in person
	// only.
	credGrant
)

// join is the one seat claim behind JoinAs, JoinAgent, ClaimHeldSeat and
// JoinGranted. agent is nil for every seat but an agent's. cred says what
// lets the person in.
func (l *Lobby) join(id uuid.UUID, invite, playerName string, identity DiscordIdentity, userID uuid.UUID, agent *AgentDecl, cred joinCred) (GameMeta, uuid.UUID, error) {
	return l.joinHolder(id, invite, playerName, identity, userID, agent, cred, "")
}

// joinHeldGuest is a claim by holder, a Discord id, who sits down as a
// guest with no identity (ADR 0215 Q5): the hold is matched by holder,
// and the seat remembers it for the plan's advance.
func (l *Lobby) joinHeldGuest(id uuid.UUID, playerName, holder string) (GameMeta, uuid.UUID, error) {
	if holder == "" {
		return GameMeta{}, uuid.Nil, ErrNoHeldSeat
	}
	return l.joinHolder(id, "", playerName, DiscordIdentity{}, uuid.Nil, nil, credHold, holder)
}

// joinHolder is join; holder, when set, is the Discord id whose hold a
// guest claim uses (joinHeldGuest).
func (l *Lobby) joinHolder(id uuid.UUID, invite, playerName string, identity DiscordIdentity, userID uuid.UUID, agent *AgentDecl, cred joinCred, holder string) (GameMeta, uuid.UUID, error) {
	claim := cred == credHold
	if cred == credGrant && (agent != nil || userID == uuid.Nil) {
		return GameMeta{}, uuid.Nil, ErrInvalidInvite
	}
	if agent != nil && (identity.Populated() || userID != uuid.Nil) {
		// Decision 2: an agent seat is a guest. The HTTP layer
		// already refuses a signed-in agent join; this keeps the rule
		// true for any other caller.
		return GameMeta{}, uuid.Nil, ErrAgentSignedIn
	}
	// Fall back to the Discord display name when the caller didn't
	// pass an explicit override. This is the path the OAuth
	// callback takes — the user never typed a name.
	identity, err := cleanDiscordIdentity(identity)
	if err != nil {
		return GameMeta{}, uuid.Nil, err
	}
	if strings.TrimSpace(playerName) == "" && identity.Populated() {
		playerName = identity.DisplayName()
	}
	playerName = trimToLimit(playerName, 40)
	if playerName == "" {
		return GameMeta{}, uuid.Nil, ErrEmptyName
	}
	// #2984: the name filter. A refused name is the joiner's to change,
	// so it is told before any seat or lock is taken.
	if err := moderation.Name(playerName); err != nil {
		return GameMeta{}, uuid.Nil, err
	}

	// Registered BEFORE the lock defer so it runs after l.mu is
	// released (deferred calls run LIFO) — see applyLocked.
	var broadcast func()
	defer func() {
		if broadcast != nil {
			broadcast()
		}
	}()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, uuid.Nil, ErrGameNotFound
	}
	// The invite IS the credential for this endpoint. A spectator
	// invite must not seat anyone. A claim's credential is the hold,
	// checked with the seats below.
	holdKey := identity.ID
	if holder != "" {
		holdKey = holder
	}
	if claim {
		if agent != nil || holdIndexLocked(entry, userID, holdKey) < 0 {
			return GameMeta{}, uuid.Nil, ErrNoHeldSeat
		}
	} else if cred == credGrant {
		if entry.practice {
			return GameMeta{}, uuid.Nil, ErrInvalidInvite
		}
	} else if rec, err := l.resolveInvite(id, invite); err != nil {
		return GameMeta{}, uuid.Nil, err
	} else if rec.Kind != InvitePlayer {
		return GameMeta{}, uuid.Nil, ErrInvalidInvite
	}
	// #4564: an archived table is closed (ADR 0211 §4). After the
	// invite, so only someone holding one learns that it was closed.
	if entry.meta.Archived() {
		return GameMeta{}, uuid.Nil, ErrGameArchived
	}
	// #2984: removed-and-blocked from this table. After the invite, which
	// is the credential, so the refusal is only ever seen by someone who
	// holds one.
	if entry.blockedLocked(userID, identity.ID, playerName) {
		return GameMeta{}, uuid.Nil, ErrBlockedFromTable
	}
	if entry.room.Game.CurrentState() != game.StateLobby {
		return GameMeta{}, uuid.Nil, ErrGameStarted
	}
	// ADR 0215 §3: a scheduled table's held seats count as taken for
	// everyone but their holder, and its seat count is the plan's. An
	// agent holds nothing.
	holdUser, holdDiscord := userID, holdKey
	if agent != nil {
		holdUser, holdDiscord = uuid.Nil, ""
	}
	hold, err := seatFreeLocked(entry, holdUser, holdDiscord)
	if err != nil {
		return GameMeta{}, uuid.Nil, err
	}
	if userID != uuid.Nil {
		if _, taken := seatOfUser(entry.meta.Players, userID); taken {
			return GameMeta{}, uuid.Nil, ErrAlreadySeated
		}
	}
	// #8845: under the same lock as the seat, so two guests can't take one
	// name at once. A held seat's guest name is their Discord name, not one
	// they typed or could change here, so it is not refused.
	if userID == uuid.Nil && !identity.Populated() && !claim && entry.nameTakenLocked(playerName) {
		return GameMeta{}, uuid.Nil, ErrNameTaken
	}
	// ADR 0213 §3: the host has blocked this person. After the seat
	// checks, so someone already at the table is not touched, and with
	// the answer a rotated invite gets, so the block is not revealed.
	if blocked, err := l.personalBlockLocked(entry, userID); err != nil {
		return GameMeta{}, uuid.Nil, err
	} else if blocked {
		return GameMeta{}, uuid.Nil, ErrInvalidInvite
	}

	// Placeholder deck: one commander + one filler so the library
	// isn't empty on Start. Real deck import is S05.
	deck := []game.Card{
		game.NewCommander("Placeholder Commander ("+playerName+")", uuid.Nil),
		game.NewCard("Placeholder Filler", uuid.Nil),
	}
	var p *game.Player
	var place int
	bindNamedHost := false
	broadcast, err = l.applyLocked(id, entry, func() error {
		added, addErr := entry.room.Game.AddPlayer(playerName, deck)
		if addErr != nil {
			return addErr
		}
		p = added
		if place, addErr = l.takePlaceLocked(entry, p, anyPlace); addErr != nil {
			return addErr
		}
		if agent != nil {
			// ADR 0122 §7: the badge goes on before the seat is
			// visible to anyone, in the same commit that adds it.
			if setErr := entry.room.Game.SetAgent(p.ID, agent.Client); setErr != nil {
				return setErr
			}
		}
		// ADR 0075 §2.1: the named host takes the table when they sit
		// down; otherwise the first human to join hosts. Set inside
		// the apply so this commit's capture already carries is_host.
		// An agent seat never hosts (ADR 0122 §7).
		switch {
		case agent != nil:
			// Neither: an agent is not a person who can manage the
			// table, so the next human to sit down takes it.
		case identity.Populated() && entry.meta.HostDiscordID != "" && identity.ID == entry.meta.HostDiscordID:
			entry.room.SetHost(p.ID)
			bindNamedHost = true
		case entry.room.HostPlayerID() == uuid.Nil:
			entry.room.SetHost(p.ID)
		}
		if agent == nil {
			// ADR 0128: a signed-in person's playmat, set inside the
			// apply so this commit's capture already carries it.
			l.bindPlaymat(entry.room, p.ID, userID)
		}
		if identity.Populated() {
			// Mirror the identity onto the game.Player so it flows
			// through PlayerView to the client without the snapshot
			// path having to reach into lobby.SeatInfo for every
			// seat render. Inside the room apply so the broadcast
			// already carries the avatar.
			if setErr := entry.room.Game.SetDiscordIdentity(p.ID, identity.ID, identity.AvatarHash, identity.DisplayName()); setErr != nil {
				// Very narrow race: the game switched state between
				// AddPlayer and SetDiscordIdentity. Log-worthy but not
				// fatal — the seat still exists, the client just
				// won't see the avatar until a future link flow.
				_ = setErr
			}
		}
		return nil
	})
	if err != nil {
		// game.AddPlayer returns ErrGameFull / ErrGameNotInLobby if
		// state has drifted out from under the lobby's lock. Map them
		// to lobby-level errors so http.go doesn't need to know about
		// the game package.
		switch err {
		case game.ErrGameFull:
			return GameMeta{}, uuid.Nil, ErrGameFull
		case game.ErrGameNotInLobby:
			return GameMeta{}, uuid.Nil, ErrGameStarted
		}
		return GameMeta{}, uuid.Nil, err
	}

	seat := SeatInfo{
		PlayerID:     p.ID,
		Name:         p.Name,
		Seat:         place,
		DeckUploaded: false,
	}
	if identity.Populated() {
		seat.DiscordID = identity.ID
		seat.DiscordAvatarHash = identity.AvatarHash
		seat.DisplayName = identity.DisplayName()
	}
	if userID != uuid.Nil {
		seat.UserID = userID.String()
	}
	if agent != nil {
		seat.IsAgent = true
		seat.AgentClient = agent.Client
	}
	seatPlayerLocked(entry, seat)
	// ADR 0215 §3: the hold is used up; the next advance marks the
	// person seated on the plan's list.
	takeHoldLocked(entry, hold)
	if holder != "" {
		heldGuestLocked(entry, p.ID, holder)
	}
	l.persistSeatsLocked(entry)
	l.noteFilledLocked(entry, p.ID)
	l.touchLocked(entry) // ADR 0211 §1
	if bindNamedHost {
		entry.meta.HostDiscordID = ""
		l.persistGameLocked(entry)
	}
	l.syncHostLocked(entry)

	// Return a copy so callers can't mutate internal state via the
	// returned meta. (json.Marshal would copy anyway, but defense in
	// depth.)
	return copyMeta(entry.meta), p.ID, nil
}

// JoinGranted is JoinAs for a signed-in person holding an in-app invite
// (ADR 0213 §8): the caller has checked the grant, so no invite is read.
// Every other refusal of a join applies: an archived or started table, a
// full one, the table's own block and the host's personal block.
func (l *Lobby) JoinGranted(id uuid.UUID, playerName string, identity DiscordIdentity, userID uuid.UUID) (GameMeta, uuid.UUID, error) {
	return l.join(id, "", playerName, identity, userID, nil, credGrant)
}

// SpectateGranted is SpectateAs for a signed-in person holding a
// spectator grant, or let in by the host's "Friends of the players can
// watch" (ADR 0213 §8): no invite is read. A practice table is never
// watched this way, and the table's own block still applies.
func (l *Lobby) SpectateGranted(id uuid.UUID, userID uuid.UUID, discordID, name string) (GameMeta, error) {
	if userID == uuid.Nil {
		return GameMeta{}, ErrInvalidInvite
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, ErrGameNotFound
	}
	if entry.practice {
		return GameMeta{}, ErrInvalidInvite
	}
	if entry.meta.Archived() {
		return GameMeta{}, ErrGameArchived
	}
	if entry.blockedLocked(userID, discordID, name) {
		return GameMeta{}, ErrBlockedFromWatching
	}
	return copyMeta(entry.meta), nil
}

// Spectate validates `invite` against the per-game spectator invite
// and returns the game's current metadata. It does not seat the
// caller — spectators are not in entry.meta.Players. Distinct from
// Join in that no player ID is allocated and no deck/library is
// touched; the caller's identity is purely "spectator of this game".
//
// Returns ErrGameNotFound for an unknown ID and ErrInvalidInvite for
// a wrong / empty token. Spectators may join in any game state
// (lobby, active, ended) — there's no analogue to ErrGameStarted /
// ErrGameFull. Added in S11.
func (l *Lobby) Spectate(id uuid.UUID, invite string) (GameMeta, error) {
	return l.SpectateAs(id, invite, uuid.Nil, "", "")
}

// SpectateAs is Spectate for a caller whose identity is known: it also
// refuses (ErrBlockedFromWatching) a person the table has removed and
// blocked (#3113). userID is uuid.Nil for a guest and discordID is ""
// without a Discord identity; name is the label they are watching under,
// which only a guest's block matches on.
func (l *Lobby) SpectateAs(id uuid.UUID, invite string, userID uuid.UUID, discordID, name string) (GameMeta, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, ErrGameNotFound
	}
	// Spectator invites only: a player invite is a different
	// credential and has its own route.
	if rec, err := l.resolveInvite(id, invite); err != nil {
		return GameMeta{}, err
	} else if rec.Kind != InviteSpectator {
		return GameMeta{}, ErrInvalidInvite
	}
	// #4564: an archived table is closed to watchers too.
	if entry.meta.Archived() {
		return GameMeta{}, ErrGameArchived
	}
	if entry.blockedLocked(userID, discordID, name) {
		return GameMeta{}, ErrBlockedFromWatching
	}
	return copyMeta(entry.meta), nil
}

// PreviewKind says which invite unlocked a Preview.
type PreviewKind string

const (
	PreviewPlayer    PreviewKind = "player"
	PreviewSpectator PreviewKind = "spectator"
)

// Preview is what an invite link may show BEFORE the holder joins:
// the table's name, state and seats, so the invite page can present
// the pod instead of a bare name field. Either invite (player or
// spectator) unlocks it; the invite is the credential, resolved by
// hash like Join / Spectate. The returned meta is scrubbed
// for an unauthenticated reader: both invite tokens, every seat's
// player ID and Discord identity are blanked (the avatar endpoint
// needs a session anyway); names, display names and deck names
// stay. Added Sept 2026 for the redesigned join page.
func (l *Lobby) Preview(id uuid.UUID, invite string) (GameMeta, PreviewKind, error) {
	return l.PreviewAs(id, invite, uuid.Nil)
}

// PreviewAs is Preview for a caller whose account is known (the preview
// route reads the session if there is one). A player invite shown to
// someone the table's host has blocked answers ErrInvalidInvite, as the
// join does (personal_blocks.go); a spectator invite is not affected.
func (l *Lobby) PreviewAs(id uuid.UUID, invite string, userID uuid.UUID) (GameMeta, PreviewKind, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, "", ErrGameNotFound
	}
	l.syncHostLocked(entry)
	rec, err := l.resolveInvite(id, invite)
	if err != nil {
		return GameMeta{}, "", err
	}
	var kind PreviewKind
	switch rec.Kind {
	case InvitePlayer:
		kind = PreviewPlayer
		// Someone already seated still sees their own table's page.
		if _, seated := seatOfUser(entry.meta.Players, userID); !seated {
			if blocked, err := l.personalBlockLocked(entry, userID); err != nil {
				return GameMeta{}, "", err
			} else if blocked {
				return GameMeta{}, "", ErrInvalidInvite
			}
		}
	case InviteSpectator:
		kind = PreviewSpectator
	default:
		return GameMeta{}, "", ErrInvalidInvite
	}
	m := copyMeta(entry.meta)
	m.State = string(entry.room.Game.CurrentState())
	m.InviteToken = ""
	m.SpectatorInvite = ""
	m.HostPlayerID = uuid.Nil
	for i := range m.Players {
		m.Players[i].PlayerID = uuid.Nil
		m.Players[i].DiscordID = ""
		m.Players[i].DiscordAvatarHash = ""
	}
	return m, kind, nil
}

// FindByInvite resolves a bare player-invite token to the game it
// belongs to. This is what lets the login page accept a short code
// instead of a full link: somebody typing a code out of a Discord
// message has no game id to put in the path.
//
// It is a primary-key lookup on the token's hash (ADR 0051 decision
// 4), not a scan, so it takes the same time whichever table the code
// belongs to.
//
// Player invites only. A spectator code resolving here would let a
// read-only link start a seat-claiming flow, which is precisely the
// distinction the two tokens exist to draw.
//
// Archived tables are skipped: they are retired from the listing,
// and a stale code in an old chat message should read as expired
// rather than quietly reopen one. So is a game whose row outlived its
// room (it did not come back from a restart).
func (l *Lobby) FindByInvite(invite string) (uuid.UUID, error) {
	rec, err := l.resolveInvite(uuid.Nil, invite)
	if err != nil {
		return uuid.Nil, err
	}
	if rec.Kind != InvitePlayer {
		return uuid.Nil, ErrInvalidInvite
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.games[rec.GameID]
	if !ok || entry.meta.Archived() {
		return uuid.Nil, ErrInvalidInvite
	}
	return rec.GameID, nil
}

// ErrDeckNotUploaded is returned by Start when one or more seats
// haven't uploaded a real deck yet. The HTTP handler maps this to
// 409 so the lobby UI can show which seats are blocking the start.
var ErrDeckNotUploaded = errors.New("lobby: not every seat has uploaded a deck")

// SetDeck replaces a seated player's library + command zone with
// `cards` (a slice produced by deck.List.ToGameCards). Only valid
// while the game is still in the lobby state. playerID must match
// the seat being modified — callers enforce "you can only set your
// own deck" at the HTTP layer.
//
// Marks the seat's DeckUploaded flag so Start can refuse to
// transition until every seat has a real deck.
func (l *Lobby) SetDeck(gameID, playerID uuid.UUID, deckName string, cards []game.Card) (GameMeta, error) {
	return l.setDeck(gameID, playerID, deckName, "", cards)
}

func (l *Lobby) setDeck(gameID, playerID uuid.UUID, deckName, deckLabel string, cards []game.Card) (GameMeta, error) {
	// Registered before the lock defer so it runs after l.mu is
	// released — see applyLocked.
	var broadcast func()
	defer func() {
		if broadcast != nil {
			broadcast()
		}
	}()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[gameID]
	if !ok {
		return GameMeta{}, ErrGameNotFound
	}
	if entry.meta.Archived() {
		return GameMeta{}, ErrGameArchived
	}
	if entry.room.Game.CurrentState() != game.StateLobby {
		return GameMeta{}, ErrGameStarted
	}
	// Confirm the player is seated in this game.
	var seat *SeatInfo
	for i := range entry.meta.Players {
		if entry.meta.Players[i].PlayerID == playerID {
			seat = &entry.meta.Players[i]
			break
		}
	}
	if seat == nil {
		return GameMeta{}, ErrPlayerNotInGame
	}

	var err error
	if broadcast, err = l.applyLocked(gameID, entry, func() error {
		return entry.room.Game.ReplaceDeck(playerID, cards)
	}); err != nil {
		switch err {
		case game.ErrGameNotInLobby:
			return GameMeta{}, ErrGameStarted
		case game.ErrPlayerNotFound:
			return GameMeta{}, ErrPlayerNotInGame
		}
		return GameMeta{}, err
	}

	seat.DeckName, seat.deckLabel = deckName, deckLabel
	seat.DeckUploaded = true
	// ADR 0212 phase B2: the new deck's commanders replace the old
	// deck's, or clear them when this one has none the index knows.
	seat.commanders = l.commandersOf(cards)
	seat.secretCommanders = game.CardsMakeCommandersSecret(cards)
	l.persistSeatsLocked(entry)
	l.touchLocked(entry) // ADR 0211 §1
	return copyMeta(entry.meta), nil
}

// SetSeatDeckID records which library deck (ADR 0051 decision 7, S34
// sub-PR 5) a seat's cards came from, and that deck's power level
// (#3671, 0 when unrated), alongside the deck contents SetDeck
// installs. Callers pass "" and 0 to clear them — an ad-hoc paste, a
// guest's upload, or a switch to a pre-built catalog deck has no
// library row behind it, and a stale id left over from a seat's
// previous deck would be worse than none.
//
// Deliberately separate from SetDeck rather than a parameter on it:
// SetDeck mutates the engine (ReplaceDeck) and is shared with every
// deck-install caller; a library id is purely lobby bookkeeping that
// only the HTTP layer's two deck-library routes know about.
func (l *Lobby) SetSeatDeckID(gameID, playerID uuid.UUID, deckID string, power float64) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[gameID]
	if !ok {
		return ErrGameNotFound
	}
	if entry.meta.Archived() {
		return ErrGameArchived
	}
	for i := range entry.meta.Players {
		if entry.meta.Players[i].PlayerID == playerID {
			entry.meta.Players[i].DeckID = deckID
			entry.meta.Players[i].DeckPower = power
			l.persistSeatsLocked(entry)
			l.touchLocked(entry)
			return nil
		}
	}
	return ErrPlayerNotInGame
}

// ForgetLibraryDeck clears deckID from every seat's in-memory record.
// The database row is already NULL (decklibrary.Store.Delete does it in
// its transaction); without this, the next persistSeatsLocked would
// write the deleted id back into seats.deck_id.
func (l *Lobby) ForgetLibraryDeck(deckID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, entry := range l.games {
		for i := range entry.meta.Players {
			if entry.meta.Players[i].DeckID == deckID {
				entry.meta.Players[i].DeckID = ""
				entry.meta.Players[i].DeckPower = 0
			}
		}
	}
}

// TablesUsingDeck is how many tables that have not ended hold deckID on
// a seat. Updating a saved deck does not touch them (a seat keeps the
// snapshot it was seated with); the update's preview says how many
// there are so the player knows the new list waits for the next game.
func (l *Lobby) TablesUsingDeck(deckID string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, entry := range l.games {
		if entry.meta.State == "ended" {
			continue
		}
		for _, p := range entry.meta.Players {
			if p.DeckID == deckID {
				n++
				break
			}
		}
	}
	return n
}

// SetLibraryDeckPower updates the power level shown on every seat
// holding deckID after an admin rates it (#3671), so a table already
// seated with the deck shows the new rating on its next listing.
func (l *Lobby) SetLibraryDeckPower(deckID string, power float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, entry := range l.games {
		for i := range entry.meta.Players {
			if entry.meta.Players[i].DeckID == deckID {
				entry.meta.Players[i].DeckPower = power
			}
		}
	}
}

// Start transitions the game from lobby to active. Fails if fewer
// than game.MinPlayers are seated, or if any seat still holds the
// placeholder deck from join time (S05 adds ErrDeckNotUploaded so
// the client can point at the blocking seat). No-op on an already-
// started game (returns the current meta + nil).
//
// Admins and any seated player can call Start — seat-claim
// and start-button ownership is deferred until there's a reason to
// differentiate them.
//
// A scheduled table with seats still held is *SeatsHeldError (ADR 0215
// §3): the host confirms, and StartWithoutHeld drops the holds.
func (l *Lobby) Start(id uuid.UUID) (GameMeta, error) {
	return l.start(id, false)
}

// StartWithoutHeld is Start after the host confirmed starting without
// the people whose seats are still held: the unclaimed holds are dropped
// (ADR 0215 §3), and the plan's next advance marks them lapsed.
func (l *Lobby) StartWithoutHeld(id uuid.UUID) (GameMeta, error) {
	return l.start(id, true)
}

func (l *Lobby) start(id uuid.UUID, dropHolds bool) (GameMeta, error) {
	// S7-30: the people's game history, read before l.mu is taken.
	history := l.priorGamesFor(id)
	// S8-33: and the games each person has won today.
	won := l.gamesWonTodayFor(id)
	// Registered before the lock defer so it runs after l.mu is
	// released — see applyLocked.
	var broadcast func()
	defer func() {
		if broadcast != nil {
			broadcast()
		}
	}()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, ErrGameNotFound
	}
	// #4564: before the already-running no-op, so a closed game is
	// never reported as started.
	if entry.meta.Archived() {
		return GameMeta{}, ErrGameArchived
	}
	if entry.room.Game.CurrentState() == game.StateActive {
		return copyMeta(entry.meta), nil
	}
	// Require every seat to have a real deck before we let them
	// untap step 1. The placeholder deck from Join is enough to
	// satisfy game.Start's "library not empty" invariant but produces
	// a farcical game; refusing here gives the UI a chance to surface
	// the specific seats blocking the start.
	for _, seat := range entry.meta.Players {
		if !seat.DeckUploaded {
			return GameMeta{}, ErrDeckNotUploaded
		}
	}
	// ADR 0215 §3: the host confirms starting without the people whose
	// seats are still held.
	if held := heldLocked(entry); held > 0 && !dropHolds {
		return GameMeta{}, &SeatsHeldError{Held: held}
	}
	var err error
	l.keepRematchDecksLocked(entry)
	// ADR 0121 §1: the table rolls for the first turn itself. Each seat
	// presses Roll (a bot rolls on its own clock), the high roll chooses
	// who goes first, and only then are libraries shuffled and hands
	// dealt. The practice table rolls the same way (ADR 0125 §5.2,
	// practice.go).
	if broadcast, err = l.applyLocked(id, entry, func() error {
		stampPriorGames(entry.room.Game, history)
		stampGamesWon(entry.room.Game, won)
		return entry.room.Game.StartWithOpeningRoll(nil)
	}); err != nil {
		// Most likely ErrNotEnoughPlayers — surface as-is; the HTTP
		// handler turns it into 409.
		return GameMeta{}, err
	}
	if entry.sched != nil {
		entry.sched.holds = nil
		syncSeatsLocked(entry)
	}
	l.syncStateLocked(entry)
	l.startWatchLocked(entry)
	l.noteStartedLocked(entry)
	// ADR 0211 §1: starting moves the table onto the game clock, which
	// starts here.
	l.touchLocked(entry)
	// Chained onto the broadcast thunk so it runs after l.mu is
	// released: StartBots spawns goroutines that begin committing to
	// the room immediately, and holding the lobby-wide mutex across
	// that would serialize every other game's lobby traffic behind
	// this table's first bot decision.
	if start := l.botStartLocked(entry); start != nil {
		prev := broadcast
		broadcast = func() {
			if prev != nil {
				prev()
			}
			start()
		}
	}
	return copyMeta(entry.meta), nil
}

// botStartLocked returns a thunk that launches this game's bot
// runners, or nil when there are none to launch. Callers hold l.mu
// and must run the thunk after releasing it.
func (l *Lobby) botStartLocked(entry *gameEntry) func() {
	if l.bots == nil || entry == nil {
		return nil
	}
	// ADR 0125 §5.2: at the practice table, a bot that wins the opening
	// roll hands the first turn to the human, so the tutorial follows
	// the player's own first turn. No other table sets it.
	var firstTurnTo *int
	if entry.practice {
		for _, seat := range entry.meta.Players {
			if seat.PlayerID == entry.practiceHuman {
				s := seat.Seat
				firstTurnTo = &s
			}
		}
	}
	var seats []aiseat.SeatSpec
	for _, seat := range entry.meta.Players {
		if seat.IsBot {
			// BotDeck travels with the seat: the model tiers build the
			// static half of their prompt from the curated deck's
			// list, and the seat is the only place that records which
			// deck was picked. Empty for a bot seated with a pasted
			// decklist, which is a thinner prompt and not an error.
			seats = append(seats, aiseat.SeatSpec{
				PlayerID:    seat.PlayerID,
				Tier:        seat.BotTier,
				Deck:        seat.BotDeck,
				FirstTurnTo: firstTurnTo,
				// ADR 0182: the person whose own key the seat runs on,
				// set only by the person themselves at add time.
				KeyOwner: seat.BotKeyOwner,
				KeyModel: seat.BotKeyModel,
			})
		}
	}
	if len(seats) == 0 {
		return nil
	}
	bots, room := l.bots, entry.room
	return func() { bots.StartBots(room, seats) }
}

// AddBot seats a bot at an unstarted table with a ready deck. The
// seat counts toward MaxPlayers exactly like a human, and arrives
// DeckUploaded so Start's gate is satisfied without special-casing.
// Bots have no invite: the caller is authorised at the HTTP layer
// (admin, or a player already seated at this table). The runner
// itself is started by Start, through the BotHost. Added in S31
// sub-PR 4.
func (l *Lobby) AddBot(id uuid.UUID, name, tier, deckID, deckName string, cards []game.Card) (GameMeta, uuid.UUID, error) {
	return l.addBot(id, name, tier, deckID, deckName, cards, uuid.Nil, "", anyPlace)
}

// AddBotOnKey is AddBot for a seat that runs on keyOwner's own model
// key (ADR 0182), asking for modelID ("" for the key's default). The
// HTTP layer passes the CALLER's own user id and nobody else's: that is
// the whole of "only the key owner's own seats use it".
func (l *Lobby) AddBotOnKey(id uuid.UUID, name, tier, deckID, deckName string, cards []game.Card, keyOwner uuid.UUID, modelID string) (GameMeta, uuid.UUID, error) {
	if keyOwner == uuid.Nil {
		return GameMeta{}, uuid.Nil, errors.New("lobby: an own-key bot needs its key owner")
	}
	return l.addBot(id, name, tier, deckID, deckName, cards, keyOwner, modelID, anyPlace)
}

// addBot is AddBot and AddBotOnKey; want is the place a rematch's bot had
// at the old table, anyPlace for any other bot (seat_place.go).
func (l *Lobby) addBot(id uuid.UUID, name, tier, deckID, deckName string, cards []game.Card, keyOwner uuid.UUID, modelID string, want int) (GameMeta, uuid.UUID, error) {
	name = trimToLimit(name, 40)
	if name == "" {
		return GameMeta{}, uuid.Nil, ErrEmptyName
	}
	if len(cards) == 0 {
		return GameMeta{}, uuid.Nil, ErrDeckNotUploaded
	}
	var broadcast func()
	defer func() {
		if broadcast != nil {
			broadcast()
		}
	}()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, uuid.Nil, ErrGameNotFound
	}
	if entry.meta.Archived() {
		return GameMeta{}, uuid.Nil, ErrGameArchived
	}
	if entry.room.Game.CurrentState() != game.StateLobby {
		return GameMeta{}, uuid.Nil, ErrGameStarted
	}
	// ADR 0215 §3: a bot never takes a held seat.
	if _, err := seatFreeLocked(entry, uuid.Nil, ""); err != nil {
		return GameMeta{}, uuid.Nil, err
	}
	// A bot is the expensive seat (capacity.go): refuse it when the
	// load has no room, before the engine is touched.
	if err := l.botSeatFitsLocked(); err != nil {
		return GameMeta{}, uuid.Nil, err
	}
	name = freeBotName(entry.meta.Players, name)
	var p *game.Player
	var place int
	var err error
	broadcast, err = l.applyLocked(id, entry, func() error {
		added, addErr := entry.room.Game.AddPlayer(name, cards)
		if addErr != nil {
			return addErr
		}
		p = added
		if place, addErr = l.takePlaceLocked(entry, p, want); addErr != nil {
			return addErr
		}
		if err := entry.room.Game.SetBot(p.ID, tier, deckID); err != nil {
			return err
		}
		// AddPlayer installs the deck but not the "real deck" flag;
		// ReplaceDeck sets DeckImported so the client's deck-ready
		// indicators agree with SeatInfo.DeckUploaded below.
		return entry.room.Game.ReplaceDeck(p.ID, cards)
	})
	if err != nil {
		switch err {
		case game.ErrGameFull:
			return GameMeta{}, uuid.Nil, ErrGameFull
		case game.ErrGameNotInLobby:
			return GameMeta{}, uuid.Nil, ErrGameStarted
		}
		return GameMeta{}, uuid.Nil, err
	}
	seatPlayerLocked(entry, SeatInfo{
		PlayerID:     p.ID,
		Name:         p.Name,
		Seat:         place,
		DeckName:     deckName,
		DeckUploaded: true,
		IsBot:        true,
		BotTier:      tier,
		BotDeck:      deckID,
		BotOwnKey:    keyOwner != uuid.Nil,
		BotKeyOwner:  keyOwner,
		BotKeyModel:  modelID,
		commanders:   l.commandersOf(cards),
	})
	l.persistSeatsLocked(entry)
	l.noteFilledLocked(entry, uuid.Nil)
	l.touchLocked(entry) // ADR 0211 §1
	if keyOwner != uuid.Nil {
		metrics.OwnKeySeatAdded()
	}
	return copyMeta(entry.meta), p.ID, nil
}

// RemoveBot unseats a bot from an unstarted table. Only bot seats can
// be removed this way — a human leaves by not showing up. Added in
// S31 sub-PR 4.
func (l *Lobby) RemoveBot(id, playerID uuid.UUID) (GameMeta, error) {
	var broadcast func()
	defer func() {
		if broadcast != nil {
			broadcast()
		}
	}()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, ErrGameNotFound
	}
	if entry.room.Game.CurrentState() != game.StateLobby {
		return GameMeta{}, ErrGameStarted
	}
	idx := -1
	for i, seat := range entry.meta.Players {
		if seat.PlayerID == playerID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return GameMeta{}, ErrPlayerNotInGame
	}
	if !entry.meta.Players[idx].IsBot {
		return GameMeta{}, ErrNotABot
	}
	var err error
	if broadcast, err = l.applyLocked(id, entry, func() error {
		return entry.room.Game.RemovePlayer(playerID)
	}); err != nil {
		if err == game.ErrGameNotInLobby {
			return GameMeta{}, ErrGameStarted
		}
		return GameMeta{}, err
	}
	unseatPlayerLocked(entry, idx)
	l.persistSeatsLocked(entry)
	l.touchLocked(entry) // ADR 0211 §1
	return copyMeta(entry.meta), nil
}

// Get returns the full metadata for game id, or ErrGameNotFound.
// Includes the invite token — call this only from paths that have
// authenticated the caller.
func (l *Lobby) Get(id uuid.UUID) (GameMeta, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, ErrGameNotFound
	}
	l.syncHostLocked(entry)
	// Live-state read — see the note in List.
	l.syncStateLocked(entry)
	return copyMeta(entry.meta), nil
}

// CreatedBy returns games.created_by for a live game: the users(id)
// of the person who created it, or "" for an admin-created game (an
// admin session is a server credential, not a person — decision 2).
// ErrGameNotFound when the table is not live in this process.
//
// It exists for the DM-invite route's "seated in, or the creator of,
// the game" rule (ADR 0051 decision 5). GameMeta deliberately does
// not carry the creator: it is the lobby's own bookkeeping and has
// never been on the wire.
func (l *Lobby) CreatedBy(id uuid.UUID) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.games[id]
	if !ok {
		return "", ErrGameNotFound
	}
	return entry.createdBy, nil
}

// LookupGame returns the live *game.Game pointer for id, or
// ErrGameNotFound. Distinct from Get (which returns a copy of the
// metadata) — the read-only HTTP endpoints that need to consult
// the game state directly (S15 auto-tap preview) call this. The
// returned Game pointer is shared with the WS hub; callers must
// honour Game.mu (read methods take the lock internally).
func (l *Lobby) LookupGame(id uuid.UUID) (*game.Game, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.games[id]
	if !ok {
		return nil, ErrGameNotFound
	}
	return entry.room.Game, nil
}

// List returns metadata for every ACTIVE game, sorted oldest-first.
// Archived tables are excluded — that is what archiving is for; see
// ListArchived for the other half.
//
// Invite tokens are STRIPPED from the list responses — listing
// doesn't imply ownership, and we don't want a rando-with-the-admin-
// password to be able to read the invite tokens of every game.
func (l *Lobby) List() []GameMeta { return l.list(false) }

// ListArchived is List's mirror: only the retired tables. Separate
// method rather than a bool parameter so the default call site —
// every existing caller, including the Discord bot's /c2-games —
// keeps meaning "the tables you can actually play at".
func (l *Lobby) ListArchived() []GameMeta { return l.list(true) }

// IsArchived reports whether the table id is resident and archived.
// The WebSocket authorizer asks it so a session for a closed table
// cannot reconnect (#4564, ADR 0211 §4). An unknown id is false: the
// hub refuses that one itself, as not found.
func (l *Lobby) IsArchived(id uuid.UUID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.games[id]
	return ok && entry.meta.Archived()
}

func (l *Lobby) list(archived bool) []GameMeta {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]GameMeta, 0, len(l.games))
	for _, e := range l.games {
		if e.meta.Archived() != archived {
			continue
		}
		// A practice table is one person's tutorial, not a table
		// anyone else can sit at (ADR 0076 §2.2): it is never listed,
		// to the admin included. GET /games/{id} still answers for it.
		if e.practice {
			continue
		}
		// A game that ended via WS (concede → StateEnded) would
		// otherwise report "active" here until watchEnd catches up.
		// Read the live state so the lobby UI can gate ended-only
		// affordances (replay download); a transition seen here is
		// also written to the games row.
		l.syncStateLocked(e)
		l.syncHostLocked(e)
		m := copyMeta(e.meta)
		m.InviteToken = ""
		m.SpectatorInvite = ""
		glanceAt(e, &m)
		out = append(out, m)
	}
	// Deterministic ordering by creation time helps the lobby UI
	// render without flicker.
	sortMetaByCreatedAt(out)
	return out
}

// SetArchived retires a table from the active listing, or puts it
// back. Nothing on disk is touched: the engine snapshot, the replay
// log and the lobby metadata all stay exactly where they were, and
// the room stays registered with the RoomManager, so unarchiving is
// a pure metadata flip and a restart brings the table back archived.
//
// Archiving a game that is still running stops its bot runners. It
// has to: a runner is a goroutine committing moves to a room nobody
// can see any more, and leaving it going is the orphan-goroutine
// version of leaving the lights on. Unarchiving an active table
// relaunches them through the same path Start and RestoreFromDisk
// use, so the seat is not permanently empty.
//
// Connected WebSocket clients are NOT evicted here — the lobby has
// no hub reference. The HTTP layer calls the evictor after this
// returns, exactly as it does for Delete.
func (l *Lobby) SetArchived(id uuid.UUID, archived bool) (GameMeta, error) {
	// StopBots waits for each runner to finish the move it is in the
	// middle of; StartBots spawns goroutines that immediately begin
	// committing to the room. Both run after l.mu is released, for
	// the reasons Delete and Start already document.
	var after func()
	defer func() {
		if after != nil {
			after()
		}
	}()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		// A row the restore pass never brought back (#2987).
		return l.setArchivedUnresidentLocked(id, archived)
	}
	switch {
	case archived && !entry.meta.Archived():
		after = l.archiveLocked(entry, time.Now().UTC())
	case !archived && entry.meta.Archived():
		entry.meta.ArchivedAt = nil
		// ADR 0211 §4: unarchiving clears an idle close's reason, and
		// gives the table a fresh clock, or the sweep would close it
		// again on its next tick.
		entry.closedReason = ""
		l.resetIdleLocked(entry)
		l.touchLocked(entry)
		if entry.room.Game.CurrentState() == game.StateActive {
			bots, standIns := l.botStartLocked(entry), l.standInStartLocked(entry)
			after = func() {
				if bots != nil {
					bots()
				}
				if standIns != nil {
					standIns()
				}
			}
		}
	}
	l.syncStateLocked(entry)
	l.persistGameLocked(entry)
	return copyMeta(entry.meta), nil
}

// archiveLocked is the archive half of SetArchived, shared with the
// idle sweep's close (idle.go, ADR 0211 §4): the end is counted for a
// running table, archived_at is stamped at, reclaim tickets are dropped,
// and the returned thunk stops the bots. The caller syncs and persists
// the row, holds l.mu, and runs the thunk after releasing it.
func (l *Lobby) archiveLocked(entry *gameEntry, at time.Time) func() {
	id := entry.meta.ID
	// Archiving a running table closes it (ADR 0123 §3).
	l.recordClosedLocked(entry)
	entry.meta.ArchivedAt = &at
	// A link minted moments before the archive must not outlive
	// it — RedeemReclaim would refuse anyway, but not holding the
	// ticket at all is the cheaper guarantee.
	l.dropReclaimsLocked(id)
	if bots := l.bots; bots != nil {
		return func() { bots.StopBots(id) }
	}
	return nil
}

// Delete removes the game from both the lobby registry and the
// underlying RoomManager. Returns ErrGameNotFound if the ID isn't
// known. The room manager's Delete does not evict connected WS
// clients; callers that need that should call hub-level eviction
// after this returns.
func (l *Lobby) Delete(id uuid.UUID) error {
	// StopBots waits for each runner to finish the move it is in the
	// middle of — up to one think plus the block grace. Doing that
	// under l.mu would stall every other game's lobby traffic, so it
	// runs on the way out, like the broadcast thunks do.
	var stopBots BotHost
	defer func() {
		if stopBots != nil {
			stopBots.StopBots(id)
		}
	}()
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.games[id]
	if !ok {
		// A row the restore pass never brought back (#2987).
		return l.deleteUnresidentLocked(id)
	}
	// Deleting a running table closes it (ADR 0123 §3). One already
	// archived was counted then, and a practice table never is.
	l.recordClosedLocked(entry)
	l.dropEntryLocked(id)
	l.mgr.Delete(id)
	// Any reclaim link minted for this table dies with it.
	l.dropReclaimsLocked(id)
	stopBots = l.bots
	if entry.practice {
		// A practice table never had rows or a legacy file.
		return nil
	}
	// Drop the rows too — the game, its seats and its invites — or
	// the next boot would pair the operator's deleted game with
	// metadata again, and its invite links would still resolve. The
	// room manager has already reaped the files; the ADR 0041 file,
	// if the importer left one, goes as well.
	ctx, cancel := storeCtx()
	if err := l.store.DeleteGame(ctx, id); err != nil {
		slog.Default().Warn("deleting lobby rows failed", "game_id", id, "err", err)
	}
	cancel()
	l.removeLegacyMeta(id)
	return nil
}

// RoomOf returns the Room for a given game ID, or nil if no such
// game exists. Used by HTTP handlers that need to check the game's
// state directly (e.g. the WS authorizer checking seat ownership).
func (l *Lobby) RoomOf(id uuid.UUID) *ws.Room {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e, ok := l.games[id]; ok {
		return e.room
	}
	return nil
}

// --- helpers ---

func copyMeta(m GameMeta) GameMeta {
	out := m
	// `append([]T(nil), empty...)` is a Go gotcha: appending zero
	// elements to a nil slice returns nil, which JSON-marshals as
	// `"players":null` instead of the `"players":[]` the docs promise.
	// The client relies on Players being a real array — indexing
	// `g.players.length` on null throws mid-render, which Svelte 5
	// catches silently and bails on the enclosing subtree. Use an
	// explicit non-nil empty slice to hold the invariant.
	out.Players = append(make([]SeatInfo, 0, len(m.Players)), m.Players...)
	// ArchivedAt is a pointer, so the struct copy above aliases the
	// lobby's own value. Copy the pointee for the same reason the
	// slice is copied.
	if m.ArchivedAt != nil {
		at := *m.ArchivedAt
		out.ArchivedAt = &at
	}
	// A pending named host is a Discord ID for somebody who may not
	// be at the table yet; nobody reading the meta needs it.
	out.HostDiscordID = ""
	return out
}

// glanceAt adds the turn and the life totals of a game in play to its
// listed meta m (ADR 0158 §1 item 4). It reads the game under the
// game's own read lock while the caller holds l.mu, the order the lobby
// always takes them in (syncStateLocked does the same). A game in the
// lobby or ended gets neither field. m is the caller's copy: the
// players slice is copyMeta's, so nothing here touches the lobby's meta.
func glanceAt(e *gameEntry, m *GameMeta) {
	if e.room == nil || e.room.Game == nil {
		return
	}
	// ADR 0222 §3: the score of a best-of-three, in play or over.
	if match := e.room.Game.MatchSnapshot(); match != nil && match.BestOf > 1 {
		m.BestOf = match.BestOf
		m.MatchGame = match.GameNumber()
		for i := range m.Players {
			wins := match.Wins(m.Players[i].PlayerID)
			m.Players[i].MatchWins = &wins
		}
	}
	glance, ok := e.room.Game.Glance()
	if !ok {
		return
	}
	m.Turn = glance.Turn
	for i := range m.Players {
		if life, seated := glance.Life[m.Players[i].PlayerID]; seated {
			m.Players[i].Life = &life
		}
	}
}

func sortMetaByCreatedAt(s []GameMeta) {
	// Tiny insertion sort; at ≤dozens of games this is fine.
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j].CreatedAt.Before(s[j-1].CreatedAt); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// trimToLimit trims whitespace and enforces a maximum length. If the
// input exceeds the limit, it is truncated (not rejected) — the
// lobby is a trust-the-friends environment where a malformed name is
// almost always a typo, not an attack.
func trimToLimit(s string, limit int) string {
	// Minimal whitespace trim; avoid pulling in strings package just
	// for TrimSpace on a hot path. (Negligible perf difference, but
	// smaller import set.)
	start, end := 0, len(s)
	for start < end && isSpace(s[start]) {
		start++
	}
	for end > start && isSpace(s[end-1]) {
		end--
	}
	s = s[start:end]
	if len(s) > limit {
		s = s[:limit]
	}
	return s
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}

// parseUUIDOrNil parses s as a UUID, or returns uuid.Nil for an empty
// or unparseable string. Used for GameRecord.CreatedBy and its kin,
// where "" already means Nil by convention (CreateWith writes it that
// way) and a row that somehow holds garbage should read as "no
// creator" rather than fail the load.
func parseUUIDOrNil(s string) uuid.UUID {
	if s == "" {
		return uuid.Nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil
	}
	return id
}
