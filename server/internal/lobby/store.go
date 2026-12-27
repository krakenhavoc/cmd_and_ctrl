package lobby

// store.go is the seam between the lobby's in-memory registry and
// wherever the lobby's half of a game is kept between processes.
//
// ADR 0051 decision 4 (S34 sub-PR 3) moved that half out of
// <dumpDir>/lobby/<id>.json and into three tables — games, seats,
// invites — in the server's SQLite database. The Lobby still keeps
// every live game in memory (l.games) and answers every hot read from
// there. The store is written on the mutations that change what a
// restart must recover, and it is read at boot and on an invite
// lookup.
//
// Two implementations:
//
//   - SQLStore, over internal/db. What production runs whenever
//     CMDCTRL_DATA_DIR is set.
//   - memoryStore, the default for NewLobby. It is what "no
//     persistence" means for the lobby: a CMDCTRL_DATA_DIR="" deploy
//     and every test that does not opt in to a database. It keeps the
//     invite table (the lookup path is the same either way) and
//     nothing survives the process.

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// InviteKind names which of a game's two invites a token is.
type InviteKind string

const (
	InvitePlayer    InviteKind = "player"
	InviteSpectator InviteKind = "spectator"
)

// InviteHash is the stored form of an invite token: the SHA-256 of the
// 16 random bytes the token encodes. The plaintext is never stored.
type InviteHash [sha256.Size]byte

// inviteRawLen is how many random bytes an invite token encodes (see
// token.Random(16) in Create).
const inviteRawLen = 16

// strictB64 rejects a non-canonical encoding of the same bytes, so a
// token keeps matching exactly one string — the property the old
// string compare had.
var strictB64 = base64.RawURLEncoding.Strict()

// hashInvite decodes a submitted invite and hashes its bytes. ok is
// false for anything that is not a well-formed invite token; callers
// treat that exactly like an unknown token.
func hashInvite(invite string) (InviteHash, bool) {
	raw, err := strictB64.DecodeString(invite)
	if err != nil || len(raw) != inviteRawLen {
		return InviteHash{}, false
	}
	return sha256.Sum256(raw), true
}

// GameRecord is one games row.
type GameRecord struct {
	ID   uuid.UUID
	Name string
	// CreatedBy is users(id) of the creating user, a foreign key from
	// migration 0003. "" (NULL) for an admin-created game — which, while
	// POST /games stays admin-only, is every game.
	CreatedBy  string
	State      string // lobby | active | ended
	CreatedAt  time.Time
	StartedAt  *time.Time
	EndedAt    *time.Time
	ArchivedAt *time.Time
	WinnerSeat *int
	// Outcome is "win" or "draw" for an ended game with a recorded
	// result (migration 0007, ADR 0057 Decision 7), "" (NULL) when it
	// is unknown: not ended, closed by an admin, or ended before the
	// column existed. It is what tells a draw from an abandoned table,
	// which winner_seat cannot.
	Outcome string
	// HostPlayerID is the table host's seat (ADR 0075 §2.1, migration
	// 0004); uuid.Nil (NULL) when nobody hosts. Mutable.
	HostPlayerID uuid.UUID
	// HostDiscordID is a named host still waiting to claim a seat;
	// "" (NULL) once bound, transferred, or never named. Mutable.
	HostDiscordID string
	// VoiceRoom is whether the host asked for a Discord voice room
	// (ADR 0159 §1, migration 0020). Mutable.
	VoiceRoom bool
	// VoiceChannelID is the table's live voice room, "" (NULL) for none
	// (ADR 0159 §5). Mutable.
	VoiceChannelID string
	// LFG is whether the host opted the table in to the Discord #lfg
	// board (ADR 0161 §1, migration 0021). Mutable.
	LFG bool
	// LFGMessageID is the table's live #lfg post, "" (NULL) for none
	// (ADR 0161 §6). Mutable.
	LFGMessageID string
	// Results is whether the host opted the table in to the Discord
	// results feed (ADR 0174 §1, migration 0024). Mutable.
	Results bool
	// FriendsJoin and FriendsWatch are the host's friends settings (ADR
	// 0213 §8, migration 0046). Mutable.
	FriendsJoin  bool
	FriendsWatch bool
	// LastActiveAt is when the table was last used, as the idle sweep
	// last saw it (ADR 0211 §1, migration 0031); nil (NULL) until the
	// sweep first writes it. Written by SetLastActive, and carried
	// through UpdateGame so a rewrite of the row keeps it.
	LastActiveAt *time.Time
	// ClosedReason is why the server closed the table for being idle
	// (ADR 0211 §4): ClosedIdleLobby, ClosedIdleGame or ClosedIdleBots,
	// "" (NULL) for an open table and an admin's archive. Mutable.
	ClosedReason string
}

// SeatRecord is one seats row.
type SeatRecord struct {
	Seat     int
	PlayerID uuid.UUID
	// UserID is users(id), a foreign key from migration 0003: the
	// signed-in person holding the seat (sub-PR 4). "" for a guest, a
	// bot, or a Discord seat still waiting on PendingDiscordID.
	UserID string
	// GuestName is the seat label (SeatInfo.Name). Every seat carries
	// one until a signed-in seat can take its name from users.
	GuestName string
	BotTier   string // "" for a human seat
	// DeckID is decks(id) — set when the seat's cards came from the
	// player's library (ADR 0051 decision 7, S34 sub-PR 5), "" for a
	// guest's upload, an ad-hoc paste, or a pre-built catalog deck.
	DeckID   string
	DeckName string
	// DeckPower is decks.power_level of DeckID (#3671), read through a
	// join on load and never written: the rating lives on the deck.
	DeckPower float64
	// PendingDiscordID is the snowflake of a seat claimed through
	// Discord, waiting for a users row to link to (ADR 0051,
	// "Migration"). Never set alongside UserID: the next sign-in with
	// this snowflake moves it into UserID (LinkPendingSeats).
	PendingDiscordID string
	// AgentClient is the normalised MCP client name of a seat an AI
	// agent plays (seats.agent_client, migration 0010, ADR 0124 §6),
	// "unknown" for an agent that declared none, and "" (NULL) for
	// every other seat. The engine snapshot stays the authority for a
	// restored table; see loadEntry.
	AgentClient string
	// BotKeyUserID is the users.id whose own model key a bot seat runs
	// on (seats.bot_key_user_id, migration 0025, ADR 0182), and
	// BotKeyModel the model it asks for. Both "" (NULL) for every other
	// seat.
	BotKeyUserID string
	BotKeyModel  string
	// StandIn is the bot tier playing a person's seat while they are
	// away (seats.stand_in, migration 0026, ADR 0177 §4), and
	// StandInSince when it took the seat. "" and nil for every other
	// seat.
	StandIn      string
	StandInSince *time.Time
}

// InviteRecord is one invites row.
type InviteRecord struct {
	Hash      InviteHash
	GameID    uuid.UUID
	Kind      InviteKind
	CreatedBy string
	CreatedAt time.Time
	ExpiresAt *time.Time // nil: never expires (the default)
	RevokedAt *time.Time // nil: live
}

// Usable reports whether the invite may still be redeemed at now.
func (r InviteRecord) Usable(now time.Time) bool {
	if r.RevokedAt != nil {
		return false
	}
	if r.ExpiresAt != nil && !now.Before(*r.ExpiresAt) {
		return false
	}
	return true
}

// ErrStoreNotFound is returned by Store reads for an absent row.
var ErrStoreNotFound = errors.New("lobby store: not found")

// Store persists the lobby's half of a game. Implementations are safe
// for concurrent use.
type Store interface {
	// CreateGame inserts a game and its invites atomically.
	CreateGame(ctx context.Context, g GameRecord, invites []InviteRecord) error
	// UpdateGame rewrites a game's mutable columns: name, state,
	// started_at, ended_at, archived_at, winner_seat, outcome, host_player_id,
	// host_discord_id.
	UpdateGame(ctx context.Context, g GameRecord) error
	// SetLastActive writes games.last_active_at alone (ADR 0211 §1):
	// the idle sweep's write, which must not touch the columns other
	// paths own. ErrStoreNotFound if there is no such game.
	SetLastActive(ctx context.Context, id uuid.UUID, at time.Time) error
	// ReplaceSeats makes seats the game's complete seat list.
	ReplaceSeats(ctx context.Context, gameID uuid.UUID, seats []SeatRecord) error
	// DeleteGame removes a game with its seats and invites. Deleting
	// an absent game is not an error.
	DeleteGame(ctx context.Context, id uuid.UUID) error
	// LoadGame reads one game and its seats, ordered by seat.
	// ErrStoreNotFound if there is no such game.
	LoadGame(ctx context.Context, id uuid.UUID) (GameRecord, []SeatRecord, error)
	// GameIDs lists every stored game.
	GameIDs(ctx context.Context) ([]uuid.UUID, error)
	// Invite looks an invite up by its hash. ErrStoreNotFound if
	// there is none. It does not judge expiry or revocation; the
	// caller does, with InviteRecord.Usable.
	Invite(ctx context.Context, hash InviteHash) (InviteRecord, error)
	// RevokeInvite stamps revoked_at on one invite. ErrStoreNotFound
	// if there is none.
	RevokeInvite(ctx context.Context, hash InviteHash, at time.Time) error
	// RotateInvite replaces every still-live invite of kind for gameID
	// with newInvite, atomically: the old one(s) are revoked and the
	// new one is inserted in one transaction, so a mid-rotation
	// failure never leaves a game with no live invite of that kind.
	// There is normally at most one live invite per (game, kind), but
	// this revokes by (game, kind) rather than by hash on purpose —
	// see Lobby.RotateInvite for why a hash isn't always available to
	// the caller. newInvite.GameID and newInvite.Kind must agree with
	// gameID and kind. ErrStoreNotFound if the game does not exist.
	RotateInvite(ctx context.Context, gameID uuid.UUID, kind InviteKind, newInvite InviteRecord, at time.Time) error
	// Durable reports whether what is written survives the process.
	// RestoreFromDisk refuses to pair engine restore points with a
	// store that cannot have their metadata.
	Durable() bool

	// LinkPendingSeats links every seat waiting on discordID
	// (seats.pending_discord_id) to userID and clears the pending id,
	// in one transaction (ADR 0051 "Migration" step 3). Idempotent: a
	// second call finds nothing left to link. Returns how many seats
	// it linked.
	LinkPendingSeats(ctx context.Context, discordID, userID string) (int, error)
	// SeatsOfUser lists every seat whose user_id is userID, with its
	// game and the other seats at that table, newest game first
	// (ADR 0051 decision 4, "My games"). Ended and archived games are
	// included.
	SeatsOfUser(ctx context.Context, userID string) ([]UserSeatRecord, error)
	// Tablemates lists the people userID has shared a table with —
	// ADR 0051 decision 8's self-join of seats — most recently shared
	// table first. The caller is excluded, and so is every seat with
	// no user (a guest, a bot, a Discord seat still pending) and every
	// deleted account. See tablemates.go.
	Tablemates(ctx context.Context, userID string) ([]TablemateRecord, error)

	// AddBlock records that a table will not seat an identity again
	// (migration 0016, #2984). Idempotent. Blocks leave with their game.
	AddBlock(ctx context.Context, gameID uuid.UUID, b BlockRecord) error
	// Blocks lists a table's blocks, oldest first.
	Blocks(ctx context.Context, gameID uuid.UUID) ([]BlockRecord, error)
	// DeleteBlockEntry removes every row of one removal's entry (the
	// unblock, #3113) and returns how many it removed.
	DeleteBlockEntry(ctx context.Context, gameID uuid.UUID, entryID string) (int, error)
	// AddReport stores a player report (migration 0016, #2984).
	AddReport(ctx context.Context, r ReportRecord) error
	// Reports lists every stored report, newest first.
	Reports(ctx context.Context) ([]ReportRecord, error)
	// DeleteReport removes one report. ErrStoreNotFound if absent.
	DeleteReport(ctx context.Context, id uuid.UUID) error
	// PruneReports removes reports filed before `before`, then the oldest
	// beyond the newest `keep`. It returns how many it removed.
	PruneReports(ctx context.Context, before time.Time, keep int) (int, error)
}

// UserSeatRecord is one row of "My games": a seat a user holds, the
// game it is in, and who else sat there.
type UserSeatRecord struct {
	Game   GameRecord
	Seat   int
	Others []OtherSeatRecord // ordered by seat
	// WinnerSeats is every winning seat, lowest first, of a game the
	// games row calls a win with no one winner: several players won it
	// at once. Read from the game's statistics record, so nil without
	// one.
	WinnerSeats []int
}

// OtherSeatRecord is another seat at a UserSeatRecord's table.
type OtherSeatRecord struct {
	Seat int
	// Name is the seat's label: the linked user's current display
	// name when the seat has one, else the name stored on the seat.
	Name string
	Bot  bool
	// UserID is the seat's account, "" for a guest or a bot. It never
	// leaves the server: GET /me/games turns it into MySeat.Friend.
	UserID string
}

// memoryStore is the no-database Store. See the file comment.
type memoryStore struct {
	mu      sync.Mutex
	games   map[uuid.UUID]GameRecord
	seats   map[uuid.UUID][]SeatRecord
	invites map[InviteHash]InviteRecord
	blocks  map[uuid.UUID][]BlockRecord
	reports []ReportRecord
}

// NewMemoryStore returns a Store that keeps everything in process
// memory. It is the store NewLobby uses.
func NewMemoryStore() Store {
	return &memoryStore{
		games:   make(map[uuid.UUID]GameRecord),
		seats:   make(map[uuid.UUID][]SeatRecord),
		invites: make(map[InviteHash]InviteRecord),
		blocks:  make(map[uuid.UUID][]BlockRecord),
	}
}

func (s *memoryStore) Durable() bool { return false }

func (s *memoryStore) CreateGame(_ context.Context, g GameRecord, invites []InviteRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.games[g.ID]; ok {
		return errors.New("lobby store: game already exists")
	}
	for _, inv := range invites {
		if _, ok := s.invites[inv.Hash]; ok {
			return errors.New("lobby store: invite already exists")
		}
	}
	s.games[g.ID] = g
	for _, inv := range invites {
		s.invites[inv.Hash] = inv
	}
	return nil
}

func (s *memoryStore) UpdateGame(_ context.Context, g GameRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.games[g.ID]
	if !ok {
		return ErrStoreNotFound
	}
	// created_by and created_at are immutable, as in SQLStore.
	g.CreatedBy, g.CreatedAt = cur.CreatedBy, cur.CreatedAt
	// A nil last_active_at keeps the stored one, as in SQLStore: only
	// the idle sweep moves it.
	if g.LastActiveAt == nil {
		g.LastActiveAt = cur.LastActiveAt
	}
	s.games[g.ID] = g
	return nil
}

func (s *memoryStore) SetLastActive(_ context.Context, id uuid.UUID, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.games[id]
	if !ok {
		return ErrStoreNotFound
	}
	at = at.UTC()
	cur.LastActiveAt = &at
	s.games[id] = cur
	return nil
}

func (s *memoryStore) ReplaceSeats(_ context.Context, gameID uuid.UUID, seats []SeatRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.games[gameID]; !ok {
		return ErrStoreNotFound
	}
	s.seats[gameID] = append([]SeatRecord(nil), seats...)
	return nil
}

func (s *memoryStore) DeleteGame(_ context.Context, id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.games, id)
	delete(s.seats, id)
	delete(s.blocks, id)
	for h, inv := range s.invites {
		if inv.GameID == id {
			delete(s.invites, h)
		}
	}
	return nil
}

func (s *memoryStore) LoadGame(_ context.Context, id uuid.UUID) (GameRecord, []SeatRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.games[id]
	if !ok {
		return GameRecord{}, nil, ErrStoreNotFound
	}
	seats := append([]SeatRecord(nil), s.seats[id]...)
	sort.Slice(seats, func(i, j int) bool { return seats[i].Seat < seats[j].Seat })
	return g, seats, nil
}

func (s *memoryStore) GameIDs(_ context.Context) ([]uuid.UUID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]uuid.UUID, 0, len(s.games))
	for id := range s.games {
		out = append(out, id)
	}
	return out, nil
}

func (s *memoryStore) Invite(_ context.Context, hash InviteHash) (InviteRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inv, ok := s.invites[hash]
	if !ok {
		return InviteRecord{}, ErrStoreNotFound
	}
	return inv, nil
}

func (s *memoryStore) RevokeInvite(_ context.Context, hash InviteHash, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	inv, ok := s.invites[hash]
	if !ok {
		return ErrStoreNotFound
	}
	at = at.UTC()
	inv.RevokedAt = &at
	s.invites[hash] = inv
	return nil
}

func (s *memoryStore) RotateInvite(_ context.Context, gameID uuid.UUID, kind InviteKind, newInvite InviteRecord, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.games[gameID]; !ok {
		return ErrStoreNotFound
	}
	if _, ok := s.invites[newInvite.Hash]; ok {
		return errors.New("lobby store: invite already exists")
	}
	at = at.UTC()
	for h, inv := range s.invites {
		if inv.GameID == gameID && inv.Kind == kind && inv.RevokedAt == nil {
			inv.RevokedAt = &at
			s.invites[h] = inv
		}
	}
	s.invites[newInvite.Hash] = newInvite
	return nil
}
