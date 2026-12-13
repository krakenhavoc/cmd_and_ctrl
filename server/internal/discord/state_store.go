package discord

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

// StateEntry binds an in-flight OAuth round-trip to the invite it
// started from. The client hits /auth/discord/start?game=&t=, we
// stamp a fresh state + PKCE verifier, park the (game_id, invite,
// verifier) under that state, then send the user off to Discord.
// When Discord bounces them back to /callback?state=&code=, we
// look up the entry to recover which game/invite the code is for
// and to verify the PKCE hash.
//
// This matters for two reasons: (1) a user who clicks two invite
// links in quick succession shouldn't have the second overwrite
// the first, so each start gets its own state; (2) a forged
// callback without the matching state is rejected, which is the
// CSRF guarantee PKCE + state are for.
//
// GameID / InviteToken are both zero for a round-trip started from
// the login page, where the user signs in BEFORE they have an
// invite. See Unbound.
//
// LinkPlayerID is set, with GameID, for the third shape: an
// already-seated player attaching a Discord identity to the seat they
// hold (GET /auth/discord/link, ADR 0051 sub-PR 4). See Link.
//
// RoleConnection is set, alone, for the fourth shape: a person linking
// CMD & CTRL from Discord's Linked Roles (ADR 0163 §3). It names no game
// and no seat, and the callback mints no session for it. See
// StartRoleConnection.
//
// Prompt is the `prompt` the round-trip's authorize URL was sent with
// (ADR 0110 §2). The callback reads it to decide whether an `error`
// from Discord earns the one consent retry: only a PromptNone round
// does. The zero value is treated as consent, so an entry built
// without one is never retried.
type StateEntry struct {
	GameID       uuid.UUID
	InviteToken  string
	LinkPlayerID uuid.UUID
	// RoleConnection marks a Linked Roles round-trip (ADR 0163 §3).
	RoleConnection bool
	// SchedulePlanID is the scheduled table a sign-in started from (ADR
	// 0215 Q5). Otherwise it is a login-page sign-in; only a refusal by
	// the sign-up gate reads it, to seat a holder as a guest.
	SchedulePlanID string
	Prompt         Prompt
	CodeVerifier   string
	CreatedAt      time.Time
}

// Link reports whether this round-trip was started by a seated player
// to link Discord to their own seat, rather than to claim a new one.
// The callback takes a different branch for it: it touches the seat
// named here and no other, and only for the browser whose session
// cookie still holds that seat.
func (e StateEntry) Link() bool {
	return e.LinkPlayerID != uuid.Nil
}

// Unbound reports whether this round-trip started without an invite
// — the login-page flow. The callback mints an identity-only
// session for these instead of claiming a seat, and the user
// supplies an invite code afterwards.
//
// Both fields are checked, not just one: a half-filled entry would
// mean a caller built a StateEntry by hand with only one of the
// pair, and treating that as "unbound" would silently drop a seat
// claim the user asked for.
func (e StateEntry) Unbound() bool {
	return e.GameID == uuid.Nil && e.InviteToken == "" && e.LinkPlayerID == uuid.Nil && !e.RoleConnection
}

// StateStore is a tiny in-memory TTL map. Sized for at most a
// few dozen in-flight OAuths at once (hobby scale); a real
// service would put this in Redis or similar, but the rest of
// the server keeps state in RAM too and this matches.
//
// 5-minute TTL matches Discord's recommended state lifetime —
// enough time for a user to alt-tab, authorise, and come back,
// short enough that a lost mobile click doesn't clog the map
// forever.
type StateStore struct {
	mu      sync.Mutex
	entries map[string]StateEntry
	ttl     time.Duration
	nowFn   func() time.Time // overridable for tests
}

// NewStateStore returns a store with the conventional 5-minute
// TTL. Callers that want a different TTL (tests, mostly) can
// construct the zero value and set ttl + nowFn before first use.
func NewStateStore() *StateStore {
	return &StateStore{
		entries: make(map[string]StateEntry),
		ttl:     5 * time.Minute,
		nowFn:   time.Now,
	}
}

// ErrStateNotFound is returned by Consume when the state isn't in
// the store — either it's expired, already consumed, or forged.
// The callback handler maps it to a 400 (bad_request) rather than
// a 401 because the client can reasonably retry by re-starting
// the OAuth flow.
var ErrStateNotFound = errors.New("discord: oauth state not found or expired")

// Start mints a state + PKCE verifier, parks them with the caller-
// supplied invite identity, and returns (state, codeChallenge).
// Caller feeds both into the Discord authorize URL: state becomes
// the ?state= param, codeChallenge becomes ?code_challenge=.
//
// Start is a sign-in, so it parks PromptNone (ADR 0110 §2): a repeat
// sign-in skips Discord's screen. StartWithPrompt picks the prompt.
func (s *StateStore) Start(game uuid.UUID, inviteToken string) (state, codeChallenge string, err error) {
	return s.StartWithPrompt(game, inviteToken, PromptNone)
}

// StartWithPrompt is Start with an explicit prompt: PromptConsent for
// "sign in with a different Discord account", whose consent screen
// carries Discord's account switcher.
func (s *StateStore) StartWithPrompt(game uuid.UUID, inviteToken string, prompt Prompt) (state, codeChallenge string, err error) {
	return s.start(StateEntry{GameID: game, InviteToken: inviteToken, Prompt: prompt})
}

// StartScheduled is Start from a scheduled table's page (ADR 0215 Q5): a
// login-page sign-in that remembers the plan, so a member the sign-up
// gate refuses can still take the seat held for them, as a guest.
func (s *StateStore) StartScheduled(plan string, prompt Prompt) (state, codeChallenge string, err error) {
	return s.start(StateEntry{SchedulePlanID: plan, Prompt: prompt})
}

// StartLink is Start for the link flow: it parks the seat a player is
// linking Discord to, and no invite. game and player must both be
// set; a link with no seat would be an unbound sign-in by mistake.
//
// A link always asks for consent (ADR 0110 §2 item 4): it attaches an
// account to a seat, so the person should see which account it is.
func (s *StateStore) StartLink(game, player uuid.UUID) (state, codeChallenge string, err error) {
	if game == uuid.Nil || player == uuid.Nil {
		return "", "", errors.New("discord: a link round-trip needs a game and a player")
	}
	return s.start(StateEntry{GameID: game, LinkPlayerID: player, Prompt: PromptConsent})
}

// StartRoleConnection is Start for the Linked Roles flow (ADR 0163 §3):
// no game, no seat, and always the consent screen, because the grant
// puts the person's numbers on their Discord profile.
func (s *StateStore) StartRoleConnection() (state, codeChallenge string, err error) {
	return s.start(StateEntry{RoleConnection: true, Prompt: PromptConsent})
}

// ErrNoRetry is Retry's refusal: the round-trip was not a PromptNone
// one, so it has had its consent screen already.
var ErrNoRetry = errors.New("discord: only a prompt=none round-trip is retried")

// Retry parks a fresh round-trip for the same flow as entry (the same
// game and invite, the same link, or neither), marked PromptConsent,
// and returns its state and challenge (ADR 0110 §2 item 2). entry is
// the one the callback has just consumed for a PromptNone round that
// Discord answered with an error.
//
// The retry happens at most once per sign-in: the new entry is a
// consent one, and Retry refuses a consent entry (ErrNoRetry), so a
// second error is shown rather than retried. The new entry gets a new
// state AND a new PKCE verifier; nothing of the refused round is
// reused.
func (s *StateStore) Retry(entry StateEntry) (state, codeChallenge string, err error) {
	if entry.Prompt != PromptNone {
		return "", "", ErrNoRetry
	}
	return s.start(StateEntry{
		GameID:         entry.GameID,
		InviteToken:    entry.InviteToken,
		LinkPlayerID:   entry.LinkPlayerID,
		RoleConnection: entry.RoleConnection,
		SchedulePlanID: entry.SchedulePlanID,
		Prompt:         PromptConsent,
	})
}

func (s *StateStore) start(entry StateEntry) (state, codeChallenge string, err error) {
	// Both values are 32 random bytes → base64url. state doubles as
	// the map key; verifier is the PKCE S256 source. Separate
	// randomness so compromising one doesn't compromise the other.
	stateBytes := make([]byte, 32)
	if _, err = rand.Read(stateBytes); err != nil {
		return "", "", err
	}
	verifierBytes := make([]byte, 32)
	if _, err = rand.Read(verifierBytes); err != nil {
		return "", "", err
	}
	state = base64.RawURLEncoding.EncodeToString(stateBytes)
	verifier := base64.RawURLEncoding.EncodeToString(verifierBytes)
	challengeHash := sha256.Sum256([]byte(verifier))
	codeChallenge = base64.RawURLEncoding.EncodeToString(challengeHash[:])

	s.mu.Lock()
	defer s.mu.Unlock()
	s.gcLocked()
	entry.CodeVerifier = verifier
	entry.CreatedAt = s.nowFn()
	s.entries[state] = entry
	return state, codeChallenge, nil
}

// Consume removes and returns the entry for the given state.
// Single-use: a successful lookup deletes the map entry, so a
// replayed callback (e.g. user hitting back and forward) gets
// ErrStateNotFound on the second shot. That's the desired
// behaviour — OAuth codes are also single-use on Discord's side,
// so the second exchange would fail anyway.
func (s *StateStore) Consume(state string) (StateEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gcLocked()
	entry, ok := s.entries[state]
	if !ok {
		return StateEntry{}, ErrStateNotFound
	}
	delete(s.entries, state)
	return entry, nil
}

// gcLocked drops expired entries. Called opportunistically on
// every Start / Consume so the map doesn't grow unbounded if
// users start OAuths and never complete them. Caller holds mu.
func (s *StateStore) gcLocked() {
	cutoff := s.nowFn().Add(-s.ttl)
	for k, e := range s.entries {
		if e.CreatedAt.Before(cutoff) {
			delete(s.entries, k)
		}
	}
}
