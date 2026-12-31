package lobby

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/accountdelete"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/adminview"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/bugstore"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/capacity"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/catalog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cubes"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deckcoverage"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decklibrary"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deckrequests"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/discord"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/drafthistory"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/draftpacks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/modelkeys"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/moderation"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/playmat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/pods"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/shoplinks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/social"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/supportlinks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/tablesetups"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/users"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/usersettings"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/appenv"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/envflag"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/ratelimit"
)

// sessionTTL is the default lifetime of a session with no user: a
// guest seat, a guest spectator, an admin-token session, a
// reclaim-ticket session. Those cannot be revoked (ADR 0051 decision
// 6), so they stay short: leaked cookies rotate out of risk within a
// day, and a friends' game still doesn't hit "please log in again"
// mid-match.
const sessionTTL = 12 * time.Hour

// identityTTL is the default lifetime of every session that carries a
// user (ADR 0110 §1, widening ADR 0051 decision 3's "long TTL (30 days,
// CMDCTRL_IDENTITY_TTL)" from the identity-only session to all of
// them). It is long because it is the credential a browser keeps
// across games; it is safe to be long because a session with a UserID
// can be revoked (decision 6). A session minted FROM a signed-in
// session inherits that session's expiry instead (issueFor).
const identityTTL = 30 * 24 * time.Hour

// maxDeckBodyBytes caps the payload accepted by POST /games/{id}/decks.
// A 100-card Moxfield JSON export is typically well under 200 KiB; 2 MiB
// is generous headroom and still prohibitive as a DoS primitive.
const maxDeckBodyBytes = 2 * 1024 * 1024

// Config bundles the dependencies Handler needs. Separate from
// Lobby itself so main.go can build the HTTP layer without the
// lobby having to know about auth.
type Config struct {
	Lobby *Lobby
	// LimiterClock replaces the wall clock of every rate limiter built in
	// Register, for tests that must not race the refill (#5888). Nil
	// (production) means time.Now.
	LimiterClock func() time.Time
	// RelaxRateLimits makes every limiter built in Register effectively
	// unlimited, as CMDCTRL_DEV_RELAX_RATE_LIMITS does, for tests that
	// run in parallel and so cannot set the variable (#10342). Either
	// one relaxes them. Never set in production.
	RelaxRateLimits bool
	// DraftSets is the draftable-set list a draft's set is checked
	// against and its packs are drawn from (ADR 0222 §4, §5): the same
	// Lister GET /draft/sets serves. Nil refuses every set.
	DraftSets *draftpacks.Lister
	// DraftHub serves the draft's socket (drafts_http.go): *ws.Hub in
	// production. Nil answers 503 there.
	DraftHub DraftSockets
	// DraftHistory is a signed-in person's finished drafts, behind GET
	// /me/drafts (mydrafts_http.go). Nil lists none.
	DraftHistory drafthistory.Store
	// Cubes is a signed-in person's saved cubes, behind /me/cubes
	// (cubes_http.go) and a cube draft (ADR 0222 §8). Nil lists none
	// and refuses a save and a cube draft.
	Cubes      cubes.Store
	Auth       auth.Authenticator
	AdminToken string // shared admin token; empty disables admin flow
	// Admins is the Discord user-ID allowlist (CMDCTRL_DISCORD_ADMIN_USER_IDS,
	// ADR 0110 §3) and each allowlisted person's admin mode (ADR 0112
	// §2): a signed-in session whose Discord ID is on the list is an
	// admin, exactly like the shared token, while that person has admin
	// mode on (isAdmin, admins.go). Nil is the empty list. main hands
	// the same *Admins to WSAuthorizer.
	Admins *Admins
	// AdminSockets closes a person's WebSockets whose admin bit a switch
	// of admin mode made wrong (ADR 0112 §2 item 5); *ws.Hub. Nil leaves
	// them as they are until they next reconnect.
	AdminSockets AdminModeRebinder
	// LiveSockets is the hub's copy of every live connection, for GET
	// /admin/live (ADR 0124 §5); *ws.Hub. Nil: that route answers 503.
	LiveSockets LiveSocketSource
	// Env is the deployment identity (prod / dev). The zero value is
	// the empty string, which IsDev() reports false for — so a Config
	// built without thinking about it (every existing test) gets
	// production behaviour and no dev surfaces.
	Env appenv.Env
	// Features are the dev-only capabilities this deployment exposes.
	// Always the zero value in production; see package appenv.
	Features appenv.Features
	// SessionTTL is the lifetime of a session with no user: guest
	// seats and spectators, admin-token and reclaim-ticket sessions
	// (CMDCTRL_SESSION_TTL). Zero means sessionTTL, 12 hours.
	SessionTTL time.Duration
	// IdentityTTL is the lifetime of a session with a user that has no
	// source session: a Discord sign-in, in any of its three callback
	// branches (CMDCTRL_IDENTITY_TTL). A user-bearing session minted
	// from another inherits its expiry (ADR 0110 §1, issueFor). Zero
	// means identityTTL, 30 days.
	IdentityTTL time.Duration
	// Now is the clock POST /me/session's half-life test reads (ADR
	// 0110 §1 item 5). Nil means time.Now. Tests set it to move a
	// session past half its life without waiting; the authenticator
	// still stamps every token from its own clock.
	Now       func() time.Time
	AllowAnon bool // allow unauthenticated /games/{id}/join via invite (default: true)
	// Cards is the Scryfall index used by the deck-upload endpoint.
	// When nil, POST /games/{id}/decks returns 503 so a fresh
	// deployment (no Scryfall dump yet) surfaces a clear "run
	// scryfall-refresh.sh" error rather than a cryptic unknown-card
	// list.
	Cards *cards.Index
	// Tokens is the catalog's token templates, for the table spawner
	// (ADR 0075 §2.4). effects.Tokens() satisfies it; main wires it.
	// Nil is supported: POST /games/{id}/spawn still spawns real
	// cards and the token list comes back empty, which is what a
	// deployment or a test that never wired the catalog should see.
	Tokens TokenTemplates
	// Evictor optionally closes any WS clients bound to a game when
	// the game is deleted. When nil, DELETE still drops the game
	// from the lobby + room manager but existing sockets linger
	// until their next action hits "game no longer available".
	Evictor GameEvictor
	// Capacity carries the table-creation rates (capacity.Limits'
	// Account and IP fields, ADR 0148). The load and connection caps
	// are installed on the Lobby itself (Lobby.SetCapacity) because the
	// lobby enforces them; the rates are the handler's. A zero field
	// takes its default, so a Config that never set it creates at the
	// shipped rate.
	Capacity capacity.Limits
	// DeckHTTPClient is the outbound client used by the S06.5 URL-
	// based deck import (`format: "url"`). Nil falls back to a
	// sensible default with a 10 s timeout and the project's User-Agent.
	// Tests inject an httptest.Server-backed client here so the
	// upload path never touches the live Moxfield / Archidekt APIs.
	DeckHTTPClient *http.Client

	// Discord carries the S12.5 OAuth config. When Enabled() is
	// false the /auth/discord/* routes are still registered but
	// return 503, and /auth/discord/config reports enabled: false
	// so the client hides the sign-in button. Unset in tests that
	// don't exercise the OAuth surface.
	Discord discord.Config
	// DiscordStateStore holds in-flight OAuth rounds. Nil falls
	// back to a freshly-constructed store on first use so tests
	// that don't set it still work; production wires a single
	// shared store at boot so concurrent OAuths don't each build
	// their own map.
	DiscordStateStore *discord.StateStore
	// DiscordHTTPClient is injected for tests that stub Discord's
	// token + /users/@me endpoints via httptest. Nil falls back to
	// http.DefaultClient. The DM-invite route shares it; nil there
	// means a client with a short timeout.
	DiscordHTTPClient *http.Client
	// CommunityInviteURL is the C2 Discord server's public invite
	// (CMDCTRL_DISCORD_INVITE_URL, ADR 0156 §1 item 1), served by GET
	// /community. "" hides every Discord placement in the client. The
	// sign-up gate itself is Discord.Gate.
	CommunityInviteURL string
	// Shops is the operator's shop link templates (CMDCTRL_SHOP_*, ADR
	// 0179), checked at boot and served by GET /config. Nil or empty:
	// the client renders no shop link.
	Shops []shoplinks.Shop
	// Support is the optional Ko-fi and Patreon links
	// (CMDCTRL_SUPPORT_*, #3558), checked at boot and served by GET
	// /config. The zero value shows none.
	Support supportlinks.Links
	// DiscordVoice is ADR 0159's table voice rooms. The zero value is
	// off: GET /community says so and the client offers no room.
	DiscordVoice discord.Voice
	// DiscordBot is the server's bot-token credential, for ADR 0051
	// decision 5's direct-message invites (S34 sub-PR 6). The zero
	// value means CMDCTRL_DISCORD_BOT_TOKEN is unset, which is a
	// supported state: POST /games/{id}/invites/dm answers 503 naming
	// the variable and EVERY OTHER ROUTE IS UNCHANGED. It never falls
	// open — an unset token cannot send a DM by another path — and
	// main.go says so once at boot.
	DiscordBot discord.Bot
	// LinkedRoles is ADR 0163's Discord Linked Roles: linking from
	// Discord (GET /auth/discord/linked-role and its callback branch)
	// and emptying the connection when an account is deleted. Nil is
	// off, every environment but production: the route sends the
	// person to a page saying linking is unavailable, and nothing else
	// changes.
	LinkedRoles LinkedRoles
	// InviteBaseURL is the origin an invite link is built against
	// (CMDCTRL_PUBLIC_BASE_URL, falling back to
	// CMDCTRL_CLIENT_BASE_URL — the same pair bug-report attachments
	// use). "" means the DM route has no link to send and answers
	// 503, for the same reason the bug store has no default: a wrong
	// origin produces a DM full of dead links, which is worse than a
	// deployment where the button simply is not offered.
	InviteBaseURL string
	// Users records who signed in (ADR 0051 decision 2, S34 sub-PR 2).
	// The OAuth callback upserts the Discord identity here and stamps
	// the returned user id onto the session as Principal.UserID. Nil
	// behaves as users.NoStore: sign-in works and the session carries
	// a zero UserID, which is what a deployment with no database gets.
	Users users.Store
	// Revocations is ADR 0051 decision 6's per-user revocation: the
	// write side behind POST /logout/everywhere and POST
	// /admin/users/{id}/revoke-sessions. The read side is not here; it
	// is Auth, which main wraps with auth.WithRevocation over the same
	// *users.Revocations. Nil (no database): the admin route answers
	// 503. Logout-everywhere answers 403 first, because with no
	// database no session has a user, and 503 only if one somehow does.
	Revocations SessionRevoker
	// SessionEvictor closes the WebSockets a revoked user still has
	// open. Nil leaves them up until they next reconnect, when the
	// upgrade is refused.
	SessionEvictor UserSessionEvictor
	// SeatEvictor closes the sockets of a seat the host, the creator or
	// an admin removed from a table (#2785; from a started game, an admin only, #3093), with close
	// reason ws.SeatRemovedReason. Nil leaves them up until they next
	// reconnect, when the upgrade is refused.
	SeatEvictor SeatEvictor
	// SpectatorHub lists who is watching a table and closes the sockets
	// of a spectator the host, the creator or an admin removed (#3113),
	// with close reason ws.SeatRemovedReason. Nil: the spectator routes
	// list nobody and refuse a removal with 503.
	SpectatorHub SpectatorHub

	// AdminViews is the admin views' read-only store (ADR 0124 §5),
	// behind GET /admin/users, /admin/users/{id}, /admin/games and
	// /admin/games/{id}. Nil (no database): those four answer 503.
	AdminViews adminview.Store

	// DeckLibrary is a signed-in player's saved decks (ADR 0051
	// decision 7, S34 sub-PR 5). POST /games/{id}/decks saves or
	// updates a row here for a caller with a non-zero
	// Principal.UserID; POST /games/{id}/decks/{deck_id} and
	// GET /me/decks read it back. Nil behaves as
	// decklibrary.NoStore: since Users nil (or unconfigured) already
	// means every principal carries a zero UserID, nothing calls these
	// methods in that deployment shape — this exists so the fallback
	// is total rather than a nil-check the handlers would otherwise
	// need to duplicate.
	DeckLibrary decklibrary.Store

	// UserSettings is a signed-in person's account copy of their
	// per-person settings (ADR 0110 section 4, migration 0008), behind
	// GET and PUT /me/settings. Nil behaves as usersettings.NoStore:
	// with no database no principal carries a UserID, so both routes
	// answer 403 before they reach it.
	UserSettings usersettings.Store

	// Notifications is a signed-in person's Discord DM notification
	// switches (ADR 0162 §5, migration 0022), behind GET and PUT
	// /me/notifications. Nil means the feature is off: both routes
	// answer 503 with "available": false. main sets it only when the
	// bot token, the public origin and the database are all there.
	Notifications notify.Store

	// StatsPrefs is the advanced-stats setting (ADR 0217 §2, migration
	// 0030): each person's switch and the server's default, behind
	// /me/stats/prefs and the admin routes in stats_prefs.go. Nil (no
	// database): everyone follows gamestats.AdvancedDefault and the
	// writes answer 503.
	StatsPrefs gamestats.PrefsStore

	// Social is ADR 0213's friends and personal blocks (migration 0032,
	// slice 3): /me/friends, /me/blocks and /me/social, and the blocks
	// GET /me/tablemates and the DM invite route apply. Nil (no
	// database): those routes answer 503, and the Played with list and
	// the DM route have no friends to add and no blocks to apply.
	Social *social.Store

	// Presence is ADR 0213 slice 4's heartbeats and its shared copy of
	// the hub's sockets (presence.go), all in memory. Handler makes one
	// when it is nil.
	Presence *Presence

	// FriendDMs sends ADR 0213's "Friend requests and invites" DMs (the
	// fourth notification switch, slice 5): the Notifier, when this
	// server sends DM notifications at all. Nil sends none.
	FriendDMs FriendNotifier

	// DiscordPresence is CMDCTRL_DISCORD_PRESENCE=1 (ADR 0213 §7, slice
	// 6): the bot forwards the Discord status of members who turned it
	// on, through the admin routes in discord_presence.go, and friends
	// see it. Off: those routes answer 503, nobody can turn the switch
	// on, and no presence carries a Discord line.
	DiscordPresence bool

	// Pods is ADR 0220's pods (migration 0033, slice 2): /me/pods,
	// /pods/*, /me/pod-invites/* and the two admin routes. Nil (no
	// database): those routes answer 503.
	Pods *pods.Store

	// Schedule is ADR 0215's scheduled tables (migration 0034, slice 2):
	// the /scheduled routes, and the plans Lobby.RunSchedule opens. Nil
	// (no database): those routes answer 503 and nothing is scheduled.
	Schedule *schedule.Store

	// AdvancedStats reads a person's version-2 stats record (ADR 0217
	// slice 5) for GET /me/stats/advanced and GET
	// /me/stats/decks/{deck_id}. Nil (no database): both answer 503 to
	// a person whose advanced stats are on.
	AdvancedStats gamestats.AdvancedStore

	// PodStats reads the seats a pod's stats and leaderboard stand on
	// (ADR 0220 slice 5): GET /pods/{id}/stats and /leaderboard. Nil (no
	// database): both answer 503.
	PodStats gamestats.PodStore

	// ModelKeys is a signed-in person's own model key for the AI seats
	// they add (ADR 0182, migration 0025), behind /me/model-key and the
	// own_key option of POST /games/{id}/seats/bot. Nil means the
	// feature is off: no database, or no CMDCTRL_IDENTITY_KEY to seal
	// keys with (never plaintext).
	ModelKeys *modelkeys.Service

	// Playmats is a signed-in person's saved playmats, up to three
	// (ADR 0128, migrations 0011, 0012 and 0013), behind /me/playmats
	// and GET /playmats/{id}. Nil, or a service with no data directory
	// or no database, reports the feature disabled: GET /me/playmats
	// says so and a write is a 503. With no database no principal
	// carries a UserID, so every /me/playmats route answers 403 before
	// it gets here.
	Playmats *playmat.Service

	// TableSetups is each person's last table setup (ADR 0110 section
	// 5, migration 0008's table_setups): written when a table starts
	// (startGame), read by GET /me/setup, applied by POST
	// /games/{id}/setup and POST /games's "setup". Nil behaves as
	// tablesetups.NoStore: nothing is remembered, and applying one
	// finds none.
	TableSetups tablesetups.Store

	// Accounts is self-serve account deletion (ADR 0149, migration
	// 0015), behind DELETE /me/account. Nil answers 503: with no
	// database no principal carries a UserID, so the route answers 403
	// first and this is only reached by a misconfigured deployment.
	Accounts accountdelete.Store

	// DiscordAvatars is the S12.5 avatar cache. Nil means
	// /avatars/* returns 503; production wires a cache rooted at
	// $CMDCTRL_DATA_DIR/avatars so disk-cached images persist
	// across restarts. The client falls back to an initials
	// placeholder when the endpoint 503s, so an unconfigured
	// deploy still renders a usable board.
	DiscordAvatars *discord.AvatarCache

	// BugReporter files in-app bug reports as GitHub issues
	// (bugreport.go). Nil disables the surface: POST /bugreport
	// returns 503 and GET /bugreport/config reports enabled:false
	// so the client hides the report button. Production wires
	// *github.Client when CMDCTRL_GITHUB_TOKEN is set.
	BugReporter BugReporter

	// BugStore persists the artifacts a report carries: reporter
	// screenshots (served publicly so GitHub's image proxy can render
	// them) and a pinned copy of the game's replay (admin-only). Nil
	// or unconfigured means text-only reports: POST /bugreport still
	// files issues, the attachment routes 503, and
	// /bugreport/config reports attachments:false so the modal hides
	// its file picker. See ADR 0017 §6.
	BugStore *bugstore.Store

	// BugForum mirrors filed reports into a Discord forum channel (ADR
	// 0196). Nil turns the mirror off: nothing is posted anywhere.
	// Production wires it when CMDCTRL_DISCORD_BUG_FORUM_ID and the bot
	// token are set.
	BugForum *BugForum

	// ModLog posts player reports and admin actions to the community
	// server's private #mod-log channel (ADR 0156's 2026-10-16
	// amendment, #3325). Nil turns it off: nothing is posted. Production
	// wires it when CMDCTRL_DISCORD_MOD_LOG_CHANNEL_ID and the bot token
	// are set.
	ModLog *ModLog

	// BugLimits tunes the throttle in front of POST /bugreport (ADR
	// 0017 §10): per-account window, daily cap, dedupe window. The zero
	// value means the defaults; production sets nothing.
	BugLimits BugLimits

	// DeckRequestFiler files and joins ADR 0095's deck-request issues.
	// Nil turns POST /deck-requests off (503 naming
	// CMDCTRL_GITHUB_TOKEN). Production wires the same *github.Client
	// as BugReporter.
	DeckRequestFiler DeckRequestFiler

	// DeckRequests remembers which issue tracks each deck and who
	// asked when (migration 0006). Nil turns POST /deck-requests off:
	// the rate limit and the deduplication both live in it.
	DeckRequests deckrequests.Store

	// FetchDeck fetches a deck link for POST /deck-coverage and POST
	// /deck-requests. Nil means deck.FetchFromURL over DeckHTTPClient;
	// tests inject a fake so nothing reaches the network.
	FetchDeck DeckFetcher

	// Log is used for the handful of non-fatal conditions where
	// swallowing the error silently would cost a later debugging
	// session — a bug-report manifest that failed to write, a replay
	// that couldn't be pinned. Nil disables those warnings; nothing
	// in the request path depends on it.
	Log *slog.Logger

	// Bots is the bot runner host (S31). Nil disables the
	// /games/{id}/seats/bot routes with a 503 — the lobby can seat a
	// bot but nothing would ever play it.
	Bots BotHost

	// BotDecks is the named-deck catalog the bot picker offers — the
	// four curated archetypes (cmd/server's botDeckCatalog) in
	// production.
	// Nil means the picker lists no decks and `deck` is refused; the
	// raw-decklist path still works.
	BotDecks aiseat.DeckSource

	// BotBudget is the hosted-model spend guard (#2980): the admin
	// kill switch and readout (GET and PUT /admin/bot/model) and the
	// note GET /bot/options carries while the model tiers are off. Nil
	// leaves both out.
	BotBudget BotModelBudget
}

// GameEvictor is the subset of *ws.Hub that the lobby needs to close
// connections for a deleted game. Interface rather than concrete type
// so tests can omit it without standing up a hub.
type GameEvictor interface {
	EvictGame(gameID uuid.UUID) int
}

// Handler returns an http.Handler wired to the v0 lobby REST surface:
//
//	POST /admin/login       — exchange the admin token for a session
//	POST /games             — signed in or the admin token: create a new game (returns invite)
//	GET  /games             — authenticated: list known games
//	GET  /games/{id}        — authenticated: game metadata
//	POST /games/{id}/join   — invite + name → session + player_id
//	GET  /games/{id}/preview?t=<invite> — table name / state / seats for an invite holder
//	POST /games/{id}/start  — authenticated: transition lobby → active (captures the setup)
//	POST /games/{id}/setup  — signed in, host / creator / admin: apply the caller's last setup
//	POST /games/{id}/archive — admin: retire the table from the listing
//	DELETE /games/{id}/archive — admin: put it back
//	GET  /games/{id}/blocks — host / creator / admin: who this table has blocked
//	DELETE /games/{id}/blocks/{block_id} — the same: lift one block
//	GET  /games/{id}/spectators — a seat / host / creator / admin: who is watching
//	DELETE /games/{id}/spectators/{spectator} — host / creator / admin: remove one (?block=true)
//	POST /games/{id}/seats/{player}/reclaim — admin: mint a seat-reclaim link
//	POST /games/{id}/seats/{player}/away — answer the away offer: stand_in, concede or wait (ADR 0177)
//	POST /games/{id}/seats/me/take-back — take your seat back from the bot playing it (ADR 0177)
//	POST /games/{id}/reclaim — redeem one: a session for that seat
//	POST /games/{id}/invites/rotate — admin: revoke + re-mint one invite kind
//	POST /games/{id}/invites/dm — seated / creator / admin: DM a person the game's invite link
//	PUT  /games/{id}/voice  — host / admin: turn the table's Discord voice room on or off (ADR 0159)
//	POST /games/{id}/voice/refresh — a seat: check my server membership again, or reopen an idle room
//	PUT  /games/{id}/lfg    — host / admin: post the table to the Discord #lfg board, or withdraw it (ADR 0161)
//	PUT  /games/{id}/results — host / admin: opt the table in to a results post in Discord when its game ends, or out (ADR 0174)
//	POST /games/practice    — authenticated: open the tutorial's practice table, seated
//	POST /games/{id}/practice/leave — abandon it and restore the caller's session cookie
//	GET  /decks             — authenticated: pre-built decks + their engine coverage
//	POST /games/{id}/decks/{deck_id} — authenticated: seat a library deck without re-pasting
//	GET  /me                — authenticated: principal echo (for client bootstrap)
//	PUT  /me/admin-mode     — allowlisted person: switch admin mode on or off
//	GET  /me/decks          — authenticated: the caller's deck library
//	POST /me/decks          — signed in: save a checked deck (a link or a pasted list) to it
//	POST /me/decks/{id}/update          — owner: preview an update from the deck's link, a new link or a pasted list (#2036)
//	POST /me/decks/{id}/update/confirm  — owner: commit a previewed update, optionally requesting its new missing cards
//	DELETE /me/account      — signed in: delete the caller's own account (ADR 0149)
//	GET  /me/settings       — signed in: the caller's account settings
//	PUT  /me/settings       — signed in: replace them, If-Match: <revision>
//	GET  /me/stats/prefs    — signed in: the caller's advanced-stats setting (ADR 0217)
//	PUT  /me/stats/prefs    — signed in: switch advanced stats on or off
//	GET  /me/stats/advanced — signed in, advanced stats on: the overview (ADR 0217 slice 5)
//	GET  /me/stats/decks/{deck_id} — signed in, advanced stats on: one deck's stats
//	GET  /stats/shared/{token}/decks/{deck_id} — public: one deck page of a shared view (ADR 0217 §6)
//	GET  /me/notifications  — signed in: the caller's Discord DM notification switches (ADR 0162)
//	PUT  /me/notifications  — signed in: change them
//	GET  /me/model-key      — signed in: the caller's own model key for AI seats, never the key itself (ADR 0182)
//	PUT  /me/model-key      — signed in: add or replace it, or change its model and limits
//	DELETE /me/model-key    — signed in: remove it
//	POST /me/model-key/test — signed in: make one small call with it
//	GET  /me/playmats       — signed in: the caller's saved playmats (ADR 0128 §11), up to three, which is active, and the wash
//	PUT  /me/playmats/{slot}        — signed in: upload one into a slot (multipart, part "file")
//	POST /me/playmats/{slot}/link   — signed in: fetch one from an https URL, once, and store it
//	POST /me/playmats/{slot}/fit    — signed in: crop it to the best size, {"x","y"} the crop origin
//	DELETE /me/playmats/{slot}      — signed in: remove one
//	PUT  /me/playmats/active        — signed in: which slot the table shows, {"slot": n | null}
//	PATCH /me/playmats      — signed in: set the wash, {"wash": 30..90}
//	GET  /playmats/{id}     — any session: a stored playmat image
//	GET  /me/tablemates     — signed in: the people you have shared a table with
//	GET  /me/setup          — signed in: the caller's last table setup
//	GET  /me/last-deck      — signed in: the deck the caller last seated
//	POST /me/session        — signed in: reinstall the session cookie, renewing it past half-life (re-checking the sign-up gate, ADR 0156 §1)
//	GET  /community         — public: the C2 Discord invite and whether sign-up is gated (ADR 0156 §6)
//	POST /logout            — revoke the caller's session server-side
//	POST /logout/everywhere — withdraw every session the caller's user holds
//	POST /admin/users/{id}/revoke-sessions — admin: the same, for any user
//	POST /admin/discord-members/{discord_id}/revoke-sessions — admin: ban sync, the same by Discord id when the C2 server drops a member (ADR 0156)
//	POST /admin/scheduled-events/{event_id}/rsvps — admin: the bot forwards an Interested added or removed on a scheduled table's event (ADR 0215 §5)
//	POST /admin/scheduled-events/{event_id}/discord-change — admin: the bot forwards an edit, cancel or delete of our event (ADR 0215 §4)
//	GET  /admin/users       — admin: every account (ADR 0124 §3.1)
//	GET  /admin/users/{id}  — admin: one account, its games, decks and deck requests
//	GET  /admin/games       — admin: tables, newest first, filtered and paginated
//	GET  /admin/games/{id}  — admin: one table
//	GET  /admin/stats       — admin: game statistics overview (ADR 0165 §8)
//	GET  /admin/stats/advanced — admin: the advanced-stats default and every account whose switch is set (ADR 0217)
//	PUT  /admin/stats/advanced-default — admin: store the advanced-stats default
//	PUT  /admin/users/{id}/advanced-stats — admin: switch advanced stats on or off for one person
//
// Routes that mutate state accept JSON bodies; read-only routes use
// query params / path params. All responses are JSON.
func Handler(c Config) http.Handler {
	if c.SessionTTL == 0 {
		c.SessionTTL = sessionTTL
	}
	if c.IdentityTTL == 0 {
		c.IdentityTTL = identityTTL
	}
	if c.Presence == nil {
		c.Presence = NewPresence()
	}
	c.Presence.setSource(c.LiveSockets)
	mux := metrics.NewServeMux()
	// ADR 0215 §9: the schedule store tells the lobby its changes, for
	// the Scheduled games DMs.
	if c.Lobby != nil {
		c.Lobby.watchSchedule(c)
	}

	// ADR 0213 §3: a host's personal block keeps the blocked person out
	// of the host's tables. Wired here because Config.Social is a
	// concrete store that may be nil, and a nil *Store must not become a
	// non-nil interface.
	if c.Lobby != nil && c.Social != nil {
		c.Lobby.SetPersonalBlocks(c.Social)
	}

	// Dev / e2e knob: with CMDCTRL_DEV_RELAX_RATE_LIMITS set (truthy),
	// every limiter constructed here becomes effectively unlimited so
	// test suites can hammer join/login without outwaiting the refill.
	// Same family as CMDCTRL_DEV_SKIP_DECK_VALIDATION; main.go warns
	// at startup when it's active. NEVER set this in production.
	relaxed := c.RelaxRateLimits || envflag.Truthy(os.Getenv("CMDCTRL_DEV_RELAX_RATE_LIMITS"))
	newLimiter := func(rate, burst float64) *ratelimit.Limiter {
		if relaxed {
			return ratelimit.New(1<<20, 1<<20)
		}
		return ratelimit.NewWithClock(rate, burst, c.LimiterClock)
	}

	// Rate-limit the two endpoints that accept untrusted credentials:
	// /admin/login brute-forces the shared admin token, /join
	// brute-forces invite tokens. 1 req/s with a 5-token burst per
	// client IP is lenient for real humans, prohibitive for scripts.
	limit := newLimiter(1, 5)
	// Deck upload has a separate, more permissive bucket: legitimate
	// players may re-upload several times while iterating, but we still
	// want a ceiling on how fast a single IP can stream megabyte-sized
	// Moxfield blobs at the parser.
	deckLimit := newLimiter(2, 10)
	// Avatar fetches: a board render needs at most one request per
	// seat (the response is cached immutable for a day), so a small
	// steady rate caps how fast one session can make us hit Discord's
	// CDN and write to disk. The burst is sized for several boards
	// cold-loading in the same second THROUGH ONE BUCKET: without
	// CMDCTRL_TRUST_FORWARDED, every client behind a reverse proxy
	// keys to the proxy's address, and a 4-player game is up to 4
	// avatars per viewer.
	avatarLimit := newLimiter(5, 40)
	mux.Handle("POST /admin/login", limit.Middleware(handlerFunc(c, adminLogin)))
	mux.Handle("POST /games/{id}/join", limit.Middleware(handlerFunc(c, joinGame)))
	// Bare-code join (the login-page flow): no {id} in the path
	// because the invite token names the table by itself, via
	// Lobby.FindByInvite. Same limiter bucket as the path-scoped
	// join — it is the same credential being guessed, and a
	// code-only endpoint is the easier of the two to script.
	mux.Handle("POST /join", limit.Middleware(handlerFunc(c, joinByCode)))
	mux.Handle("POST /games/{id}/spectate", limit.Middleware(handlerFunc(c, spectateGame)))
	// Invite-page preview: same bucket as join, since the invite in
	// the query string is the credential being brute-forced.
	mux.Handle("GET /games/{id}/preview", limit.Middleware(handlerFunc(c, previewGame)))

	// Discord OAuth (S12.5). All three are unauthenticated — they
	// either run before any session exists or carry their own
	// CSRF protection via the state token. /start and /callback
	// are rate-limited alongside admin-login + join because state
	// generation involves crypto/rand and the upstream calls are
	// the most expensive thing we forward to Discord.
	// GET /config — deployment identity + dev feature flags. Sits
	// alongside the other unauthenticated capability probes
	// (/auth/discord/config, /bugreport/config) and is fetched by the
	// client before login so the env banner renders on the login
	// screen. Constant and secret-free in production.
	mux.Handle("GET /config", handlerFunc(c, clientConfig))
	mux.Handle("GET /auth/discord/config", handlerFunc(c, discordConfig))
	// The community server's invite and whether sign-up is gated (ADR
	// 0156 §6). Public, constant per deploy, and cacheable for five
	// minutes; it carries no ids.
	mux.Handle("GET /community", handlerFunc(c, community))
	mux.Handle("GET /auth/discord/start", limit.Middleware(handlerFunc(c, discordStart)))
	mux.Handle("GET /auth/discord/callback", limit.Middleware(handlerFunc(c, discordCallback)))
	// Linking Discord to a seat already held (S34 sub-PR 4, from S12.5
	// #59). Unlike /start it needs a player session: the seat it links
	// is the session's own. Same bucket as /start.
	mux.Handle("GET /auth/discord/link", limit.Middleware(auth.Middleware(c.Auth, auth.RolePlayer)(handlerFunc(c, discordLink))))
	// Discord Linked Roles' verification URL (ADR 0163 §3): Discord
	// sends a person here to link CMD & CTRL to their profile. No
	// session; it comes back through /callback. Same bucket as /start.
	mux.Handle("GET /auth/discord/linked-role", limit.Middleware(handlerFunc(c, discordLinkedRole)))
	// Discord avatar cache. Session-gated: the board's <img> tags are
	// same-origin, so the httpOnly session cookie rides along without
	// the client attaching a token. Rate-limited because each cold
	// miss costs an outbound CDN fetch plus a disk write — without a
	// ceiling the endpoint is an unmetered write-to-disk-forever
	// primitive for anyone holding a session.
	mux.Handle("GET /avatars/{id}/{hash}", avatarLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, discordAvatar))))
	// Creating a table (ADR 0110 §5 item 4, owner answer 2): any
	// signed-in person, or the shared admin token (the Discord bot's
	// /c2-invite). Session-gated here and authorised in the handler,
	// which refuses a guest and any other session with no user (403).
	// A person is held to MaxOpenTablesPerCreator open tables and one
	// creation per 30 seconds with a burst of 3 (createLimit, keyed
	// per caller and spent only by a create that passed every other
	// check); the shared token is a server credential, not a person,
	// and is held to neither. It rides the deck bucket as well,
	// because applying a setup seats decks.
	//
	// The rate and the burst are the operator's (ADR 0148:
	// CMDCTRL_CREATE_ACCOUNT_BURST / _INTERVAL), defaulting to the
	// 1 per 30 s with a burst of 3 this line has always had. A second
	// bucket, per client IP (CMDCTRL_CREATE_IP_BURST / _INTERVAL), is
	// what bounds a guest, who cannot create a table but does open
	// practice tables, and one machine minting accounts to get round
	// the per-account one. The shared token is exempt from both.
	rates := c.Capacity.WithCreateDefaults()
	createLimit := newLimiter(1/rates.AccountEvery.Seconds(), float64(rates.AccountBurst))
	createIPLimit := newLimiter(1/rates.IPEvery.Seconds(), float64(rates.IPBurst))
	mux.Handle("POST /games", deckLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, createGameWith(createLimit, createIPLimit)))))
	// A suggested table name for the create form's dice button (#2630).
	// The same gate as POST /games; a light route, so it rides its own
	// generous per-caller bucket.
	nameLimit := newLimiter(1, 10)
	mux.Handle("GET /games/name-suggestion", nameLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, nameSuggestion))))
	mux.Handle("DELETE /games/{id}", requireAdmin(c, handlerFunc(c, deleteGame)))
	// Archive / unarchive: the reversible half of DELETE. Admin-only
	// on the same gate, because hiding somebody else's table from the
	// listing is an operator action even though it destroys nothing.
	mux.Handle("POST /games/{id}/archive", requireAdmin(c, handlerFunc(c, archiveGame)))
	mux.Handle("DELETE /games/{id}/archive", requireAdmin(c, handlerFunc(c, unarchiveGame)))
	// Seat reclaim (see reclaim.go). Two halves with deliberately
	// different gates: minting is ADMIN-ONLY — the ticket is a bearer
	// credential for one player's seat, hidden information and all —
	// while redemption is unauthenticated by necessity (the person
	// redeeming has lost their session; the ticket IS the credential)
	// and therefore rides the same brute-force bucket as join and
	// spectate.
	mux.Handle("POST /games/{id}/seats/{player}/reclaim",
		requireAdmin(c, handlerFunc(c, mintSeatReclaim)))
	mux.Handle("POST /games/{id}/reclaim", limit.Middleware(handlerFunc(c, redeemSeatReclaim)))
	// Invite rotation (#1038, ADR 0051 decision 4): revoke a game's
	// current invite of one kind and mint its replacement, so a link
	// lost to a restart (only its hash survives one — see
	// resolveInvite) can be replaced without deleting and recreating
	// the table. Host or admin (#1098) — "host" here means the game's
	// CREATOR (games.created_by), not the seated table host of
	// host.go/ADR 0075; authorised inside the handler with
	// CanRotateInvites, same pattern as /host's CanManageTable below.
	// Session-gated here (any authenticated role) rather than
	// RoleAdmin so a signed-in creator who hasn't claimed a seat can
	// reach the handler at all.
	// Rate-limited in the join/spectate/preview bucket: it mints and
	// revokes the exact credential those routes brute-force, even
	// though the auth gate already keeps a stranger out.
	mux.Handle("POST /games/{id}/invites/rotate",
		limit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, rotateInvite))))
	// Direct-message invites (ADR 0051 decision 5, S34 sub-PR 6): the
	// server DMs a tablemate the game's ORDINARY player invite through
	// Discord's REST API. Session-gated, then authorised in the
	// handler (seated at the table, the game's creator, or admin; and
	// an ordinary caller may name only one of their tablemates).
	//
	// Two buckets, both of which have to allow the request. The IP
	// bucket is the one every other invite-adjacent route rides. The
	// per-CALLER bucket is what decision 5 actually asks for: every
	// accepted call costs two outbound Discord writes and lands an
	// unsolicited DM in somebody's inbox, and an IP bucket is shared
	// by everyone behind one reverse proxy — it would let one tab
	// spend the whole table's allowance. ~1 DM / 10 s with a burst of
	// 3 is generous for inviting three friends at once and useless
	// for anything else.
	dmLimit := newLimiter(1.0/10, 3)
	mux.Handle("POST /games/{id}/invites/dm",
		limit.Middleware(auth.Middleware(c.Auth)(perCallerLimit(dmLimit, handlerFunc(c, inviteDM)))))
	// The Discord bot's /c2-end host check (#1098): "does this Discord
	// user's snowflake match this game's creator", a boolean and
	// nothing else. Admin-only — the bot always calls with its admin
	// session — so it never widens who can learn a game's creator;
	// GET /games/{id} never serves the raw creator identity to
	// anyone, admin included (see redactMetaFor), and this route
	// exists so the bot can ask the one question it actually needs
	// without that identity ever leaving the server.
	mux.Handle("GET /games/{id}/creator",
		requireAdmin(c, handlerFunc(c, gameCreator)))
	mux.Handle("GET /games", auth.Middleware(c.Auth)(handlerFunc(c, listGames)))
	mux.Handle("GET /games/{id}", auth.Middleware(c.Auth)(handlerFunc(c, getGame)))
	mux.Handle("POST /games/{id}/start", auth.Middleware(c.Auth)(handlerFunc(c, startGame)))
	// The rematch (#3285, ADR 0164): the ended table's host offers one, the
	// other humans accept or leave. The caller is a seat at the old table.
	mux.Handle("POST /games/{id}/rematch", auth.Middleware(c.Auth)(handlerFunc(c, offerRematch)))
	mux.Handle("POST /games/{id}/rematch/accept", auth.Middleware(c.Auth)(handlerFunc(c, acceptRematch)))
	mux.Handle("POST /games/{id}/rematch/leave", auth.Middleware(c.Auth)(handlerFunc(c, leaveRematch)))
	// Mints a session, so it draws on the join and spectate bucket.
	mux.Handle("POST /games/{id}/rematch/watch", limit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, watchRematch))))
	// #3429, ADR 0176: where a seat has dragged its stack panel. The caller
	// is the seat; one drag is one write, so the cheap bucket's rate.
	stackPosLimit := newLimiter(2, 10)
	mux.Handle("PUT /games/{id}/stack-position", auth.Middleware(c.Auth)(perCallerLimit(stackPosLimit, handlerFunc(c, putStackPosition))))
	mux.Handle("DELETE /games/{id}/stack-position", auth.Middleware(c.Auth)(perCallerLimit(stackPosLimit, handlerFunc(c, deleteStackPosition))))
	// ADR 0075 §2.1: hand the table to another seat. Host or admin;
	// authorised inside the handler with CanManageTable.
	mux.Handle("POST /games/{id}/host", auth.Middleware(c.Auth)(handlerFunc(c, transferHost)))
	// ADR 0159 §1: the table's Discord voice room, on or off. Host or
	// admin, authorised inside the handler with CanManageTable.
	mux.Handle("PUT /games/{id}/voice", auth.Middleware(c.Auth)(handlerFunc(c, putVoiceRoom)))
	// ADR 0159 §3: a seat that just joined the Discord server, or wants
	// an idle room back. Each one asks Discord about the caller, so it
	// is limited per caller: one every ten seconds, burst of three.
	voiceRefreshLimit := newLimiter(1.0/10, 3)
	mux.Handle("POST /games/{id}/voice/refresh",
		auth.Middleware(c.Auth)(perCallerLimit(voiceRefreshLimit, handlerFunc(c, refreshVoiceRoom))))
	// ADR 0161 §1: the table's #lfg post, on or off. Host or admin,
	// authorised inside the handler with CanManageTable.
	mux.Handle("PUT /games/{id}/lfg", auth.Middleware(c.Auth)(handlerFunc(c, putLFG)))
	// ADR 0174 §1: the table's results post, on or off. Host or admin,
	// authorised inside the handler with CanManageTable.
	mux.Handle("PUT /games/{id}/results", auth.Middleware(c.Auth)(handlerFunc(c, putResults)))
	// ADR 0075 §2.3: change the table's settings. Host or admin,
	// authorised inside the handler with CanManageTable. PATCH
	// because the body is a partial — an absent field is "leave it
	// alone", which is the difference between turning spawning on and
	// resetting the undo limit as a side effect. Accepted in the
	// lobby and on a live game alike; the per-field timing rules
	// (starting life is fixed once the game is active) are the
	// engine's, not the route's.
	mux.Handle("PATCH /games/{id}/settings", auth.Middleware(c.Auth)(handlerFunc(c, updateTableSettings)))
	// #3499: read the table's settings without changing them, so the
	// lobby card can show everyone at the table the rules it will be
	// played under. Anyone at the table (a seat or a spectator), its
	// creator, or an admin: the people the game view already shows
	// them to once the board is open.
	mux.Handle("GET /games/{id}/settings", auth.Middleware(c.Auth)(handlerFunc(c, getTableSettings)))
	// ADR 0075 §2.4: spawning on a LIVE table. Deliberately NOT
	// behind requireDevFeature — this is the production spawner, and
	// its two gates are its own: CanManageTable, and the table's
	// AllowSpawn setting (off by default). Both are checked in the
	// handler, and a refusal says which one fired. The dev route
	// below keeps its dev-only, anyone-at-the-table semantics.
	mux.Handle("POST /games/{id}/spawn", auth.Middleware(c.Auth)(handlerFunc(c, spawnCard)))
	mux.Handle("GET /games/{id}/spawn/tokens", auth.Middleware(c.Auth)(handlerFunc(c, spawnTokens)))
	// The card picker's search. GET /dev/cards is the same read, but
	// it 404s in production, so the production spawner needs its own
	// — scoped to a game so it rides the /games prefix every proxy
	// already carries, and gated like the spawn it feeds.
	mux.Handle("GET /games/{id}/spawn/cards", auth.Middleware(c.Auth)(handlerFunc(c, spawnCardSearch)))
	mux.Handle("GET /games/{id}/replay", auth.Middleware(c.Auth)(handlerFunc(c, downloadReplay)))
	// S15 sub-PR 4 — read-only auto-tap preview. The client polls
	// this just before firing cast_spell with auto_tap=true; the
	// response shape is the planned tap order so the cast modal
	// can show the user which permanents will tap before they
	// confirm. Read-only — no game state mutates.
	mux.Handle("GET /games/{id}/auto-tap-preview", auth.Middleware(c.Auth)(handlerFunc(c, autoTapPreview)))
	// ADR 0198 §3: the card search behind a pick from the card database
	// as the chooser's collection. Answers only the seat that owes the
	// named pick, and only with cards it would accept. Read-only.
	mux.Handle(OutsideCardsRoute, auth.Middleware(c.Auth)(handlerFunc(c, outsideCardSearch)))
	// #6097: the name search behind a "choose a creature card name"
	// prompt (Psychic Paper). Answers only the seat that owes the named
	// prompt. Read-only.
	mux.Handle(CreatureNamesRoute, auth.Middleware(c.Auth)(handlerFunc(c, creatureNameSearch)))
	mux.Handle(WordOptionsRoute, auth.Middleware(c.Auth)(handlerFunc(c, wordOptionSearch)))
	mux.Handle("POST /games/{id}/decks", deckLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, uploadDeck))))
	// Seat a deck already in the caller's library (ADR 0051 decision
	// 7, S34 sub-PR 5) without re-pasting it. Same rate bucket as
	// /decks — it re-parses and re-validates a decklist just like an
	// upload does.
	mux.Handle("POST /games/{id}/decks/{deck_id}", deckLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, seatLibraryDeck))))
	// S31: bot seats. Same deck pipeline (and the same rate bucket —
	// the body is a decklist) as /decks; authorised for admin or any
	// player already seated at the table.
	mux.Handle("POST /games/{id}/seats/bot", deckLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, addBot))))
	mux.Handle("DELETE /games/{id}/seats/bot/{player}", auth.Middleware(c.Auth)(handlerFunc(c, removeBot)))
	// #8521 (ADR 0248): the host, the creator or an admin swaps two
	// seats of an unstarted table; a Two-Headed Giant team is two
	// adjacent seats (seat_swap.go).
	mux.Handle("POST /games/{id}/seats/swap", auth.Middleware(c.Auth)(handlerFunc(c, swapSeats)))
	// #2785: the host, the creator or an admin removes a human or agent
	// seat from an unstarted table; an admin alone from a started game, by
	// conceding it out (#3093, seat_remove.go).
	mux.Handle("DELETE /games/{id}/seats/{player}", auth.Middleware(c.Auth)(handlerFunc(c, removeSeat)))
	// ADR 0177: the table moves on without a player who is gone, and
	// the player takes their seat back from the bot (away.go).
	mux.Handle("POST /games/{id}/seats/{player}/away", auth.Middleware(c.Auth)(handlerFunc(c, answerAwaySeat)))
	mux.Handle("POST /games/{id}/seats/me/take-back", auth.Middleware(c.Auth)(handlerFunc(c, takeBackSeat)))
	// #3113: the block list and the unblock (blocks_http.go), and
	// spectators: who is watching, and removing one (spectators.go).
	mux.Handle("GET /games/{id}/blocks", auth.Middleware(c.Auth)(handlerFunc(c, listBlocks)))
	mux.Handle("DELETE /games/{id}/blocks/{block_id}", auth.Middleware(c.Auth)(handlerFunc(c, unblock)))
	mux.Handle("GET /games/{id}/spectators", auth.Middleware(c.Auth)(handlerFunc(c, listSpectators)))
	mux.Handle("DELETE /games/{id}/spectators/{spectator}", auth.Middleware(c.Auth)(handlerFunc(c, removeSpectator)))
	// #2984: "report player". A seat at the table files it; it goes to
	// the admin Reports list (reports.go). One report per five minutes
	// per reporter, burst of three: a person has a few real complaints
	// in a night, and a flood is the abuse this route must not become.
	reportLimit := newLimiter(1/reportEvery.Seconds(), reportBurst)
	mux.Handle("POST /games/{id}/reports", auth.Middleware(c.Auth)(perCallerLimit(reportLimit, handlerFunc(c, reportPlayer))))
	mux.Handle("GET /admin/reports", requireAdmin(c, handlerFunc(c, adminListReports)))
	mux.Handle("DELETE /admin/reports/{id}", requireAdmin(c, handlerFunc(c, adminDismissReport)))
	// The tutorial's practice table (ADR 0076 §2.2, practice_http.go).
	// Any session may open one: that is what a tutorial is for. It
	// installs two decklists, so it rides the deck bucket, and a
	// per-caller bucket on top keeps one tab from opening tables in a
	// loop (each one replaces the last, but each costs a deck load and
	// a bot runner). Leave carries its own tokens in the body and
	// rides the join bucket, like every other unauthenticated route.
	practiceLimit := newLimiter(1.0/5, 3)
	mux.Handle("POST /games/practice",
		deckLimit.Middleware(auth.Middleware(c.Auth)(perCallerLimit(practiceLimit, createIPGate(createIPLimit, handlerFunc(c, createPractice))))))
	// The guest's practice table (ADR 0156 §2): public, no session. It
	// mints the session it seats, so it sits outside auth.Middleware.
	// Per client IP, 3 per 10 minutes (the limiter honours
	// CMDCTRL_TRUST_FORWARDED and CMDCTRL_DEV_RELAX_RATE_LIMITS like
	// every other); the operator's per-IP creation bucket and the deck
	// bucket apply too, and CreatePractice holds it to ADR 0148's caps.
	guestPracticeLimit := newLimiter(3.0/600, 3)
	mux.Handle("POST /games/practice/guest",
		guestPracticeLimit.Middleware(deckLimit.Middleware(createIPGate(createIPLimit, handlerFunc(c, createGuestPractice)))))
	mux.Handle("POST /games/{id}/practice/leave", limit.Middleware(handlerFunc(c, leavePractice)))
	// Booster drafts (ADR 0222 §5, #5438): public, like the guest's
	// practice table. See drafts_http.go.
	registerDraftRoutes(mux, c, newLimiter, limit, createIPLimit)
	// #505 part 3: admin-only latency/token readout for every bot seat
	// at this table. BotStatsHandler wraps its own
	// auth.Middleware(c.Auth, auth.RoleAdmin) — see botstats.go — so
	// this is the one line that mounts it, matching every other admin
	// route above.
	mux.Handle(BotStatsRoute, BotStatsHandler(c))
	// #2980: the hosted-model spend guard's readout and kill switch.
	mux.Handle("GET /admin/bot/model", requireAdmin(c, handlerFunc(c, botModelStatus)))
	mux.Handle("PUT /admin/bot/model", requireAdmin(c, handlerFunc(c, botModelSwitch)))
	// What the picker needs before it can offer anything: the tier
	// list (including the ones that are declared but not built, so
	// the UI can grey them out) and the curated deck catalog.
	// Session-gated but game-independent — it is the same answer for
	// every table. NOTE: /bot is a new top-level prefix; it is in
	// deploy/Caddyfile's @api matcher, client/vite.config.ts and the
	// service worker's API_PATH, all of which have to agree or this
	// 404s only in production.
	mux.Handle("GET /bot/options", auth.Middleware(c.Auth)(handlerFunc(c, botOptions)))
	// The human deck picker's catalog: the same pre-built decks the
	// bot picker offers, plus each one's engine-coverage profile.
	// Session-gated and game-independent, like /bot/options, and
	// deliberately NOT folded into it — a deployment with no bot host
	// still wants a deck picker. Same top-level-prefix warning as
	// /bot: /decks has to be in deploy/Caddyfile's @api matcher,
	// client/vite.config.ts's proxy and the service worker's
	// API_PATH, or it 404s in production only.
	mux.Handle("GET /decks", auth.Middleware(c.Auth)(handlerFunc(c, prebuiltDecks)))
	mux.Handle("GET /me", auth.Middleware(c.Auth)(handlerFunc(c, me)))
	// Admin mode (ADR 0112 §2 item 3): an allowlisted person switches
	// it on or off; anyone else is a 403. A per-person bucket of one
	// switch every 2 seconds with a burst of 5: a switch closes the
	// person's sockets, so a loop of them would be a reconnect storm.
	adminModeLimit := newLimiter(0.5, 5)
	mux.Handle("PUT /me/admin-mode", auth.Middleware(c.Auth)(perCallerLimit(adminModeLimit, handlerFunc(c, putAdminMode))))
	// "My games" and seat reclaim by user (ADR 0051 decisions 3 and 4,
	// S34 sub-PR 4). Session-gated here; the handlers then require a
	// UserID on it, since the answer is a person's, not a seat's.
	// /me/* is in deploy/Caddyfile's @api matcher; /me in the Vite
	// proxy and the service worker's API_PATH already covers it.
	mux.Handle("GET /me/games", auth.Middleware(c.Auth)(handlerFunc(c, myGames)))
	mux.Handle("GET /me/stats", auth.Middleware(c.Auth)(handlerFunc(c, myStats)))
	// The caller's finished drafts (ADR 0222 §9, mydrafts_http.go).
	mux.Handle("GET /me/drafts", auth.Middleware(c.Auth)(handlerFunc(c, myDrafts)))
	mux.Handle("GET /me/drafts/{id}", auth.Middleware(c.Auth)(handlerFunc(c, myDraft)))
	// The advanced-stats switch (ADR 0217 §2). Writes share a
	// per-person bucket of 1 a second, burst 5, as the notifications.
	statsPrefsLimit := newLimiter(1, 5)
	mux.Handle("GET /me/stats/prefs", auth.Middleware(c.Auth)(handlerFunc(c, myStatsPrefs)))
	mux.Handle("PUT /me/stats/prefs", auth.Middleware(c.Auth)(perCallerLimit(statsPrefsLimit, handlerFunc(c, putMyStatsPrefs))))
	// The advanced-stats read routes (ADR 0217 slice 5): refused while
	// the caller's setting is off. They share a per-person bucket of 2
	// a second, burst 10: a filter change is one read, and each reads
	// the caller's whole record.
	advancedStatsLimit := newLimiter(2, 10)
	mux.Handle("GET /me/stats/advanced", auth.Middleware(c.Auth)(perCallerLimit(advancedStatsLimit, handlerFunc(c, myAdvancedStats))))
	mux.Handle("GET /me/stats/decks/{deck_id}", auth.Middleware(c.Auth)(perCallerLimit(advancedStatsLimit, handlerFunc(c, myAdvancedDeckStats))))
	// The share link (ADR 0217 §6, slice 6): mint (or rotate) and
	// revoke on the setting's bucket. The shared view needs no sign-in
	// (owner answer 6), so it is limited per address, 1 a second with a
	// burst of 10: a viewer changing filters is one read each. /stats is
	// a top-level prefix, so it is in deploy/Caddyfile's @api matcher,
	// the Vite proxy and the service worker's API_PATH; the SPA's own
	// #/stats is a hash route requested as `/`.
	mux.Handle("POST /me/stats/share-link", auth.Middleware(c.Auth)(perCallerLimit(statsPrefsLimit, handlerFunc(c, postMyStatsShareLink))))
	mux.Handle("DELETE /me/stats/share-link", auth.Middleware(c.Auth)(perCallerLimit(statsPrefsLimit, handlerFunc(c, deleteMyStatsShareLink))))
	sharedStatsLimit := newLimiter(1, 10)
	mux.Handle("GET /stats/shared/{token}", sharedStatsLimit.Middleware(handlerFunc(c, sharedStats)))
	// One of the owner's deck pages, read-only (ADR 0217 §6, slice 6
	// part 2), on the same per-address bucket.
	mux.Handle("GET /stats/shared/{token}/decks/{deck_id}", sharedStatsLimit.Middleware(handlerFunc(c, sharedDeckStats)))
	// The cards an ended game's opponents cast, for the shop links
	// after a game (ADR 0179 §7). Under /me/, so already in the proxies.
	mux.Handle("GET /me/games/{id}/cards", auth.Middleware(c.Auth)(handlerFunc(c, myGameCards)))
	// The invite picker's list (ADR 0051 decision 8, S34 sub-PR 6):
	// the people the caller has shared a table with. Same caller rule
	// as the rest of /me/*.
	mux.Handle("GET /me/tablemates", auth.Middleware(c.Auth)(handlerFunc(c, myTablemates)))
	// Friends, blocks and the social settings (ADR 0213 slice 3,
	// friends_http.go). The reads are unlimited like the tablemates
	// list; every write shares one per-person bucket, a click a second
	// with a burst of 10, which a person managing their list never
	// meets. New requests have their own hourly cap in social.Store.
	socialWrite := newLimiter(1, 10)
	socialRoute := func(h func(Config, http.ResponseWriter, *http.Request) error) http.Handler {
		return auth.Middleware(c.Auth)(perCallerLimit(socialWrite, handlerFunc(c, h)))
	}
	mux.Handle("GET /me/friends", auth.Middleware(c.Auth)(handlerFunc(c, myFriends)))
	mux.Handle("POST /me/friends/requests", socialRoute(postFriendRequest))
	mux.Handle("POST /me/friends/requests/{user_id}/accept", socialRoute(acceptFriendRequest))
	mux.Handle("POST /me/friends/requests/{user_id}/ignore", socialRoute(ignoreFriendRequest))
	mux.Handle("DELETE /me/friends/requests/{user_id}", socialRoute(cancelFriendRequest))
	mux.Handle("DELETE /me/friends/{user_id}", socialRoute(removeFriend))
	mux.Handle("POST /me/friends/{user_id}/join", socialRoute(joinFromPresence))
	// ADR 0213 slice 5: in-app invites, asks, and the host's settings.
	// ADR 0213 slice 7: the friend link, and the bot's /c2-friend.
	mux.Handle("GET /me/friends/link", auth.Middleware(c.Auth)(handlerFunc(c, myFriendLink)))
	mux.Handle("POST /me/friends/link", socialRoute(postMyFriendLink))
	mux.Handle("DELETE /me/friends/link", socialRoute(deleteMyFriendLink))
	mux.Handle("GET /friends/add/{token}", socialRoute(previewFriendLink))
	mux.Handle("POST /friends/add/{token}", socialRoute(addByFriendLink))
	mux.Handle("POST /admin/discord-friend-requests", requireAdmin(c, handlerFunc(c, adminDiscordFriendRequest)))
	mux.Handle("POST /me/friends/{user_id}/watch", socialRoute(watchFromPresence))
	mux.Handle("POST /me/friends/{user_id}/ask", socialRoute(askFriendToJoin))
	mux.Handle("POST /me/friends/asks/{user_id}/accept", socialRoute(acceptAsk))
	mux.Handle("POST /me/friends/asks/{user_id}/ignore", socialRoute(ignoreAsk))
	mux.Handle("DELETE /me/friends/invites/{game_id}", socialRoute(declineInvite))
	mux.Handle("POST /games/{id}/invites/friend", socialRoute(inviteFriend))
	mux.Handle("PUT /games/{id}/friends", auth.Middleware(c.Auth)(handlerFunc(c, putFriendsAccess)))
	// ADR 0213 slice 6: the bot's Discord presence forwarding.
	mux.Handle("GET /admin/discord-presence/subjects", requireAdmin(c, handlerFunc(c, adminDiscordPresenceSubjects)))
	mux.Handle("POST /admin/discord-presence", requireAdmin(c, handlerFunc(c, adminPutDiscordPresence)))
	mux.Handle("GET /me/blocks", auth.Middleware(c.Auth)(handlerFunc(c, myBlocks)))
	mux.Handle("GET /me/blocks/{user_id}", auth.Middleware(c.Auth)(handlerFunc(c, myBlock)))
	mux.Handle("PUT /me/blocks/{user_id}", socialRoute(putBlock))
	mux.Handle("DELETE /me/blocks/{user_id}", socialRoute(deleteBlock))
	mux.Handle("GET /me/social", auth.Middleware(c.Auth)(handlerFunc(c, mySocial)))
	mux.Handle("PUT /me/social", socialRoute(putMySocial))
	// Pods (ADR 0220 slice 2, pods_http.go). The writes share a
	// per-person bucket shaped like statsPrefsLimit (1 a second, burst
	// 5) and the reads one like advancedStatsLimit (2 a second, burst
	// 10), ADR 0220 §5. New invites and new pods have their own caps in
	// pods.Store. /pods is a top-level prefix, so it is in
	// deploy/Caddyfile's @api matcher, the Vite proxy and the service
	// worker's API_PATH; the SPA's #/pods is a hash route requested as
	// `/`. /pods/join/{token} and /pods/{id}/link would conflict as
	// patterns, so GET and POST /pods/{id}/{action} dispatch both.
	podWrite := newLimiter(1, 5)
	podReadLimit := newLimiter(2, 10)
	podWriteRoute := func(h func(Config, http.ResponseWriter, *http.Request) error) http.Handler {
		return auth.Middleware(c.Auth)(perCallerLimit(podWrite, handlerFunc(c, h)))
	}
	podReadRoute := func(h func(Config, http.ResponseWriter, *http.Request) error) http.Handler {
		return auth.Middleware(c.Auth)(perCallerLimit(podReadLimit, handlerFunc(c, h)))
	}
	mux.Handle("GET /me/pods", podReadRoute(myPods))
	mux.Handle("POST /pods", podWriteRoute(postPod))
	mux.Handle("GET /pods/{id}", podReadRoute(getPod))
	mux.Handle("PATCH /pods/{id}", podWriteRoute(patchPod))
	mux.Handle("DELETE /pods/{id}", podWriteRoute(deletePod))
	mux.Handle("PUT /pods/{id}/owner", podWriteRoute(putPodOwner))
	mux.Handle("GET /pods/{id}/{action}", podReadRoute(podRead))
	mux.Handle("POST /pods/{id}/{action}", podWriteRoute(podAction))
	mux.Handle("DELETE /pods/{id}/link", podWriteRoute(deletePodLink))
	mux.Handle("DELETE /pods/{id}/invites/{user_id}", podWriteRoute(deletePodInvite))
	mux.Handle("DELETE /pods/{id}/members/{user_id}", podWriteRoute(deletePodMember))
	mux.Handle("POST /me/pod-invites/{pod_id}/accept", podWriteRoute(acceptPodInvite))
	mux.Handle("POST /me/pod-invites/{pod_id}/decline", podWriteRoute(declinePodInvite))
	mux.Handle("POST /me/pod-suggestions/{group_key}/dismiss", podWriteRoute(dismissPodSuggestion))
	mux.Handle("PUT /admin/pods/{id}/name", requireAdmin(c, handlerFunc(c, adminRenamePod)))
	mux.Handle("DELETE /admin/pods/{id}", requireAdmin(c, handlerFunc(c, adminDeletePod)))
	// Scheduled tables (ADR 0215 slice 2, scheduled_http.go). A new plan
	// and a move spend the create bucket POST /games spends (§12), after
	// every other check. The other writes share a per-person bucket
	// shaped like the pods' (1 a second, burst 5), the list a read one
	// (2 a second, burst 10). GET /scheduled/{id} is public by id (it is
	// the Discord event's link), so it is limited per client IP. /scheduled
	// is a top-level prefix, so it is in deploy/Caddyfile's @api matcher,
	// the Vite proxy and the service worker's API_PATH; the SPA's
	// #/scheduled/{id} is a hash route requested as `/`.
	schedWrite := newLimiter(1, 5)
	schedReadLimit := newLimiter(2, 10)
	schedPublic := newLimiter(2, 10)
	schedWriteRoute := func(h lobbyHandler) http.Handler {
		return auth.Middleware(c.Auth)(perCallerLimit(schedWrite, handlerFunc(c, h)))
	}
	mux.Handle("GET /scheduled", auth.Middleware(c.Auth)(perCallerLimit(schedReadLimit, handlerFunc(c, listScheduled))))
	mux.Handle("POST /scheduled", schedWriteRoute(postScheduled(createLimit)))
	mux.Handle("GET /scheduled/{id}", schedPublic.Middleware(handlerFunc(c, getScheduled)))
	mux.Handle("PATCH /scheduled/{id}", schedWriteRoute(patchScheduled(createLimit)))
	mux.Handle("DELETE /scheduled/{id}", schedWriteRoute(deleteScheduled))
	mux.Handle("PUT /scheduled/{id}/rsvp", schedWriteRoute(putScheduledRSVP))
	mux.Handle("DELETE /scheduled/{id}/rsvp", schedWriteRoute(deleteScheduledRSVP))
	mux.Handle("DELETE /scheduled/{id}/rsvps/{discord_id}", schedWriteRoute(removeScheduledRSVP))
	// ADR 0215 §10 (slice 8, scheduled_series.go): series and regulars.
	mux.Handle("PUT /scheduled/{id}/regular", schedWriteRoute(putScheduledRegular))
	mux.Handle("DELETE /scheduled/{id}/regular", schedWriteRoute(deleteScheduledRegular))
	mux.Handle("DELETE /scheduled/{id}/series", schedWriteRoute(deleteScheduledSeries))
	mux.Handle("POST /scheduled/{id}/claim", schedWriteRoute(claimScheduledSeat))
	// ADR 0215 slice 9 (scheduled_friends.go): seats saved for friends.
	mux.Handle("POST /scheduled/{id}/saved", schedWriteRoute(postScheduledSaved))
	mux.Handle("DELETE /scheduled/{id}/saved/{user_id}", schedWriteRoute(deleteScheduledSaved))
	mux.Handle("POST /me/games/{id}/session", auth.Middleware(c.Auth)(handlerFunc(c, myGameSession)))
	// Renewal on use and the saved identity's reinstall (ADR 0110 §1
	// items 5 and 6, session_renew.go). A signed-in person only; the
	// credential is read from the cookie or the bearer, never ?token=,
	// because the route sets the cookie from it. The client calls it at
	// page load, at each session's half-life and when it reinstalls a
	// saved identity, so a per-person bucket of one call every 6
	// seconds with a burst of 10 is far above real use: several tabs
	// loading at once fit in the burst.
	sessionLimit := newLimiter(1.0/6, 10)
	mux.Handle("POST /me/session", sessionRenewRoute(c, perCallerLimit(sessionLimit, handlerFunc(c, renewSession))))
	// The caller's deck library (ADR 0051 decision 7, S34 sub-PR 5).
	// Any authenticated role reaches the handler; it 401s itself for a
	// principal with no UserID (a guest, an admin, or an identified
	// session from a no-database deployment).
	//
	// ADR 0110 section 6 adds the report, rename and delete. Every one
	// is the caller's own library: a deck that is not theirs is a 404,
	// so an id reveals nothing. A caller that is not a signed-in person is a
	// 403 on all four (never 401: authFetch signs the browser out). The
	// reads compute coverage, so all four share a 1/s, burst-5 bucket.
	libraryLimit := newLimiter(1, 5)
	mux.Handle("GET /me/decks", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, myDecks))))
	mux.Handle("GET /me/decks/{id}/printings", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, myDeckPrintings))))
	mux.Handle("PUT /me/decks/{id}/printings", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, putMyDeckPrintings))))
	mux.Handle("GET /me/decks/{id}/coverage", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, myDeckCoverage))))
	mux.Handle("PATCH /me/decks/{id}", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, renameMyDeck))))
	mux.Handle("DELETE /me/decks/{id}", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, deleteMyDeck))))
	// Account settings (ADR 0110 section 4). Same caller rule as the
	// rest of /me/*. The write has a per-person bucket, 1 a second
	// with a burst of 5, which the client's one-second debounce stays
	// inside. The handler spends a token only on a write that passed
	// its checks, so a refused request costs nothing.
	settingsLimit := newLimiter(1, 5)
	mux.Handle("GET /me/settings", auth.Middleware(c.Auth)(handlerFunc(c, mySettings)))
	// Delete my account (ADR 0149, #2983). Any authenticated role
	// reaches the handler, which refuses a session with no user: it acts
	// on the caller's own account and names no one else. A bucket of
	// one try every 10 seconds, burst 3, stops a script guessing the
	// confirmation phrase and costs a person nothing.
	accountDeleteLimit := newLimiter(0.1, 3)
	mux.Handle("DELETE /me/account", auth.Middleware(c.Auth)(perCallerLimit(accountDeleteLimit, handlerFunc(c, deleteMyAccount))))
	mux.Handle("PUT /me/settings", auth.Middleware(c.Auth)(handlerFunc(c, putMySettings(settingsLimit))))
	// Discord DM notifications (ADR 0162 §5). Same caller rule and the
	// same per-person bucket shape as the settings.
	notificationsLimit := newLimiter(1, 5)
	mux.Handle("GET /me/notifications", auth.Middleware(c.Auth)(handlerFunc(c, myNotifications)))
	mux.Handle("PUT /me/notifications", auth.Middleware(c.Auth)(handlerFunc(c, putMyNotifications(notificationsLimit))))
	// ADR 0182: a person's own model key. Writes share one bucket; the
	// test, which is a real request to a provider, has a slower one.
	modelKeyLimit := newLimiter(1, 5)
	modelKeyTestLimit := newLimiter(0.1, 3)
	mux.Handle("GET /me/model-key", auth.Middleware(c.Auth)(handlerFunc(c, myModelKey)))
	mux.Handle("PUT /me/model-key", auth.Middleware(c.Auth)(handlerFunc(c, putMyModelKey(modelKeyLimit))))
	mux.Handle("DELETE /me/model-key", auth.Middleware(c.Auth)(handlerFunc(c, deleteMyModelKey(modelKeyLimit))))
	mux.Handle("POST /me/model-key/test", auth.Middleware(c.Auth)(handlerFunc(c, testMyModelKey(modelKeyTestLimit))))
	// Playmats (ADR 0128, §11: three slots). The writes that decode an
	// image (upload, link, fit) are rate-limited per person (a burst of
	// 5, then one per 6 s) inside auth, and per IP outside it, so a
	// table behind one proxy address cannot spend each other's
	// allowance. The link route also makes an outbound request, which
	// is why it is not looser than upload. Remove shares the per-person
	// bucket. The read and the image route ride the avatar bucket.
	playmatWrite := newLimiter(1.0/6, 5)
	playmatIP := newLimiter(1, 10)
	// Activating a slot and the owner-set wash (ADR 0128 §10) are a
	// pointer and a number, not an image: the settings bucket's rate.
	playmatCheap := newLimiter(1, 5)
	mux.Handle("GET /me/playmats", auth.Middleware(c.Auth)(handlerFunc(c, myPlaymats)))
	mux.Handle("PUT /me/playmats/{slot}", playmatIP.Middleware(auth.Middleware(c.Auth)(perCallerLimit(playmatWrite, handlerFunc(c, putMyPlaymat)))))
	mux.Handle("POST /me/playmats/{slot}/link", playmatIP.Middleware(auth.Middleware(c.Auth)(perCallerLimit(playmatWrite, handlerFunc(c, linkMyPlaymat)))))
	mux.Handle("POST /me/playmats/{slot}/fit", playmatIP.Middleware(auth.Middleware(c.Auth)(perCallerLimit(playmatWrite, handlerFunc(c, fitMyPlaymat)))))
	mux.Handle("DELETE /me/playmats/{slot}", auth.Middleware(c.Auth)(perCallerLimit(playmatWrite, handlerFunc(c, deleteMyPlaymat))))
	// "active" is a literal, so it wins over PUT /me/playmats/{slot}.
	mux.Handle("PUT /me/playmats/active", auth.Middleware(c.Auth)(perCallerLimit(playmatCheap, handlerFunc(c, activateMyPlaymat))))
	mux.Handle("PATCH /me/playmats", auth.Middleware(c.Auth)(perCallerLimit(playmatCheap, handlerFunc(c, patchMyPlaymats))))
	// NOTE: /playmats is a new top-level prefix; it is in
	// deploy/Caddyfile's @api matcher, client/vite.config.ts and the
	// service worker's API_PATH, all of which have to agree or this
	// 404s only in production.
	mux.Handle("GET /playmats/{id}", avatarLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, servePlaymat))))
	// The last setup and the last deck (ADR 0110 section 5). Same
	// caller rule as the rest of /me/*: a signed-in person, else 403.
	// Applying a setup seats bot decks, so it rides the deck bucket,
	// and is authorised in the handler (canApplySetup).
	mux.Handle("GET /me/setup", auth.Middleware(c.Auth)(handlerFunc(c, mySetup)))
	mux.Handle("GET /me/last-deck", auth.Middleware(c.Auth)(handlerFunc(c, myLastDeck)))
	mux.Handle("POST /games/{id}/setup", deckLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, applySetupRoute))))

	// Develop-environment card spawner (ADR 0023). Both routes are
	// wrapped in requireDevFeature: in production they are 404s, and
	// they stay 404s on a dev deployment that has switched the
	// card_spawn feature off. Session-gated but not admin-gated --
	// on a preview box anyone at the table is a tester.
	//
	// The gate is the outermost wrapper on purpose: an unauthenticated
	// probe against production must not be able to tell these apart
	// from any other unrouted path, and auth.Middleware would answer
	// 401 first and confirm the route exists.
	devSpawn := func(h http.Handler) http.Handler {
		return requireDevFeature(c, func(f appenv.Features) bool { return f.CardSpawn }, h)
	}
	mux.Handle("GET /dev/cards", devSpawn(auth.Middleware(c.Auth)(handlerFunc(c, devCardSearch))))
	mux.Handle("POST /games/{id}/dev/spawn", devSpawn(auth.Middleware(c.Auth)(handlerFunc(c, devSpawnCard))))
	// Bug reports (in-app button → GitHub issue). The config probe
	// is unauthenticated and mirrors /auth/discord/config. POST is
	// session-gated (any role — spectators hit bugs too) with its
	// own tight bucket: every accepted report costs an outbound
	// GitHub write, and one stuck retry loop shouldn't be able to
	// wallpaper the tracker. ~1 report / 30 s with a burst of 3.
	bugLimit := newLimiter(1.0/30, 3)
	// Attachment reads get their own, much looser bucket. This route
	// is fetched by GitHub's Camo proxy (once per image, from GitHub's
	// address space) and then by whoever opens the issue, so the tight
	// filing limit would starve legitimate renders. The limit here is
	// only a brake on enumeration attempts, which 404 anyway.
	bugAttachLimit := newLimiter(5, 60)
	// ADR 0095: the deck coverage checker and deck requests.
	//
	// POST /deck-coverage is public and fetches a third-party URL on
	// the caller's behalf, so it is limited per client IP: ~1 check /
	// 10 s with a burst of 3. The bot's admin session rides its own
	// bucket instead, because it calls from loopback for every guild
	// member at once (deckCoverageLimit). A repeat check of one deck
	// is served from a ten-minute cache and fetches nothing.
	//
	// POST /deck-requests needs a session and rides the ordinary IP
	// bucket; its real limit is three asks per requester per 24 h,
	// counted in the database. An admin (ADR 0112 §2: allowlisted and
	// in admin mode) skips both (#2052). The bot's call spends the IP
	// bucket in the handler, once it knows which member it speaks for,
	// and skips it only when that member is an admin
	// (deckRequestIPLimit, deckRequestExempt).
	deckChecks := newDeckCheck()
	deckCoveragePublic := newLimiter(1.0/10, 3)
	deckCoverageAdmin := newLimiter(1, 10)
	mux.Handle("POST /deck-coverage",
		deckCoverageLimit(c, deckCoveragePublic, deckCoverageAdmin, handlerFunc(c, deckChecks.coverage)))
	deckChecks.requestLimit = limit
	mux.Handle("POST /deck-requests",
		deckRequestIPLimit(c, limit, auth.Middleware(c.Auth)(handlerFunc(c, deckChecks.request))))
	// ADR 0112 §3 item 4: saving a checked deck. It rides the
	// /me/decks* bucket like the rest of the library, and a link the
	// check's cache does not hold also spends one token from the public
	// checker's per-IP bucket before it is fetched (deckCheck.fetchLimit),
	// so saving cannot get around the fetch limit.
	deckChecks.fetchLimit = deckCoveragePublic
	mux.Handle("POST /me/decks", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, deckChecks.saveDeck))))
	// #2036: update a saved deck from its link, a new link or a pasted
	// list. A preview first, then a confirm that commits what was
	// previewed. Both ride the /me/decks* bucket, and a link spends a
	// token of the checker's fetch bucket like a save does.
	mux.Handle("POST /me/decks/{id}/update", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, deckChecks.previewUpdate))))
	mux.Handle("POST /me/decks/{id}/update/confirm", libraryLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, deckChecks.confirmUpdate))))
	// ADR 0222 §8, #5441: a signed-in person's saved cubes. Every read
	// runs the cube's check against the catalog, so they share a 1/s,
	// burst-5 bucket of their own; a save from a link spends a token of
	// the checker's fetch bucket like a deck save does. A caller that
	// is not a signed-in person is a 403 on all five.
	cubeLimit := newLimiter(1, 5)
	cubeRoute := func(h lobbyHandler) http.Handler {
		return cubeLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, h)))
	}
	mux.Handle("GET /me/cubes", cubeRoute(myCubes))
	mux.Handle("POST /me/cubes", cubeRoute(deckChecks.createCube))
	mux.Handle("GET /me/cubes/{id}", cubeRoute(myCube))
	mux.Handle("PUT /me/cubes/{id}", cubeRoute(deckChecks.updateCube))
	mux.Handle("DELETE /me/cubes/{id}", cubeRoute(deleteCube))

	mux.Handle("GET /bugreport/config", handlerFunc(c, bugReportConfig))
	bugs := newBugGate(c)
	mux.Handle("POST /bugreport", bugLimit.Middleware(auth.Middleware(c.Auth)(handlerFunc(c, bugs.report))))
	// The kill switch and the queue of reports kept instead of filed (ADR 0017 §10).
	mux.Handle("GET /admin/bugreport", requireAdmin(c, handlerFunc(c, bugs.adminBugReport)))
	mux.Handle("PUT /admin/bugreport/paused", requireAdmin(c, handlerFunc(c, bugs.adminSetBugPaused)))
	// Unauthenticated by necessity — Camo presents no session. The
	// report ID in the path is the capability, and it only ever
	// appears inside a private-repo issue. bugstore enforces the
	// magic-byte allowlist and the inert response headers.
	mux.Handle("GET /bugreport/att/{id}/{name}", bugAttachLimit.Middleware(handlerFunc(c, bugAttachment)))
	// The pinned replay is the raw unfiltered view — admin only, with
	// no game-has-ended relaxation (see bugPinnedReplay).
	mux.Handle("GET /bugreport/{id}/replay", requireAdmin(c, handlerFunc(c, bugPinnedReplay)))
	// The pinned public game log rides the same admin gate as the
	// replay — the contents are public, the artifact is unfiltered.
	mux.Handle("GET /bugreport/{id}/gamelog", requireAdmin(c, handlerFunc(c, bugPinnedGameLog)))
	// Logout does not require an authenticated principal — a client
	// with a stale or revoked token should still be able to clear
	// browser state without a 401 dead-end. We just revoke whatever
	// credential is on the request (if any) and drop the cookie.
	mux.Handle("POST /logout", handlerFunc(c, logout))
	// Per-user revocation (ADR 0051 decision 6, S34 sub-PR 7). Unlike
	// /logout these need a valid session: logout-everywhere acts on
	// the caller's own user, and only an admin may revoke someone
	// else's. /logout/* is its own entry in deploy/Caddyfile's @api
	// matcher, because Caddy's /logout matches that path exactly.
	mux.Handle("POST /logout/everywhere", auth.Middleware(c.Auth)(handlerFunc(c, logoutEverywhere)))
	mux.Handle("POST /admin/users/{id}/revoke-sessions", requireAdmin(c, handlerFunc(c, adminRevokeUserSessions)))
	// Ban sync (ADR 0156, amendment 2026-10-29, #3325, ban_sync.go): the
	// Discord bot reports a ban, a role taken away or a leave on the C2
	// server, by Discord id, and the account's sessions end at once.
	mux.Handle("POST /admin/discord-members/{discord_id}/revoke-sessions", requireAdmin(c, handlerFunc(c, adminBanSync)))
	// Interested on a scheduled table's Discord event (ADR 0215 §5,
	// scheduled_discord.go): the bot forwards each click and each change
	// a moderator makes to our event.
	mux.Handle("POST /admin/scheduled-events/{event_id}/rsvps", requireAdmin(c, handlerFunc(c, adminScheduledRSVP)))
	mux.Handle("POST /admin/scheduled-events/{event_id}/discord-change", requireAdmin(c, handlerFunc(c, adminScheduledDiscordChange)))
	// Moderation for a playmat on a shared table (ADR 0128 section 9).
	mux.Handle("DELETE /admin/users/{id}/playmat", requireAdmin(c, handlerFunc(c, adminRemovePlaymat)))
	mux.Handle("DELETE /admin/users/{id}/playmats/{slot}", requireAdmin(c, handlerFunc(c, adminRemovePlaymatSlot)))
	// A saved deck's estimated power level (#3671, deck_power.go).
	mux.Handle("PUT /admin/decks/{id}/power", requireAdmin(c, handlerFunc(c, adminSetDeckPower)))
	// The admin views (ADR 0124 §2, admin_views.go): read-only, behind
	// requireAdmin like every admin route, so the same-answer census
	// finds each pattern. No rate limit of their own: only admins reach
	// the handlers and every query is bounded. requireAdmin's audit
	// line carries the path, never the query string, so a filter is
	// never logged.
	mux.Handle("GET /admin/users", requireAdmin(c, handlerFunc(c, adminViewAccounts)))
	mux.Handle("GET /admin/users/{id}", requireAdmin(c, handlerFunc(c, adminViewAccount)))
	mux.Handle("GET /admin/games", requireAdmin(c, handlerFunc(c, adminViewGames)))
	mux.Handle("GET /admin/games/{id}", requireAdmin(c, handlerFunc(c, adminViewGame)))
	mux.Handle("GET /admin/stats", requireAdmin(c, handlerFunc(c, adminStats)))
	// The advanced-stats setting's admin side (ADR 0217 owner answer 1).
	mux.Handle("GET /admin/stats/advanced", requireAdmin(c, handlerFunc(c, adminAdvancedStats)))
	mux.Handle("PUT /admin/stats/advanced-default", requireAdmin(c, handlerFunc(c, adminSetAdvancedDefault)))
	mux.Handle("PUT /admin/users/{id}/advanced-stats", requireAdmin(c, handlerFunc(c, adminSetAdvancedStats)))
	// The admin views' Live now (ADR 0124 §3.4): who is connected now,
	// from memory, with names from the database when there is one.
	mux.Handle("GET /admin/live", requireAdmin(c, handlerFunc(c, adminLive)))
	// Brings back the tables the boot left on disk because the load cap
	// was full, as load frees up (ADR 0148, #3103; restore_deferred.go).
	mux.Handle("POST /admin/capacity/restore-deferred", requireAdmin(c, handlerFunc(c, adminRestoreDeferred)))
	// Lets a table back that the boot set aside because it was busy in
	// recent crashes (ADR 0244, #7507; panic.go).
	mux.Handle("POST /admin/games/{id}/release-quarantine", requireAdmin(c, handlerFunc(c, adminReleaseQuarantine)))

	return mux
}

// createIPGate throttles table-creating routes by client IP with the
// operator's per-IP creation bucket (ADR 0148). POST /games spends the
// same bucket inside its handler, where it can exempt the shared
// token; the practice route has no such caller and takes it here.
func createIPGate(l *ratelimit.Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.AllowRequest(r) {
			metrics.CapacityRefused(metrics.RefuseCreateIP)
			w.Header().Set("Retry-After", "30")
			writeLobbyError(w, ErrCreateIPRateLimited)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// handlerFunc adapts a (Config, w, r) → error closure into an
// http.Handler, centralising error-to-JSON translation so every
// endpoint doesn't repeat the same switch statement.
type lobbyHandler func(c Config, w http.ResponseWriter, r *http.Request) error

// perCallerLimit throttles by WHO is calling rather than by where
// from: the caller's user, or their session's seat when they have no
// user, or their admin role. It must sit INSIDE auth.Middleware,
// which is what puts the principal in the request context.
//
// ratelimit.Limiter.Middleware keys on the client IP, which is the
// right key for a credential being brute-forced and the wrong one for
// a route whose cost is per person: without CMDCTRL_TRUST_FORWARDED
// every caller behind a reverse proxy shares one bucket, so an IP
// bucket would let one tab spend the whole table's allowance. The two
// compose — a request has to satisfy both.
func perCallerLimit(l *ratelimit.Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.Allow(callerKey(r)) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "10")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"too many requests"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// callerKey identifies the principal for perCallerLimit. Every branch
// is prefixed so a user id can never collide with a player id.
func callerKey(r *http.Request) string {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return "anon"
	}
	switch {
	case p.UserID != uuid.Nil:
		return "user:" + p.UserID.String()
	case isServerCredential(p):
		// One bucket for the admin credential, shared by the bot and
		// any operator holding it. That is the point: it is one
		// credential. An allowlisted admin is a person and has a user,
		// so the first case already gave them their own bucket.
		return "admin"
	case p.PlayerID != uuid.Nil:
		return "seat:" + p.PlayerID.String()
	default:
		return "anon"
	}
}

func handlerFunc(c Config, h lobbyHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(c, w, r); err != nil {
			writeLobbyError(w, err)
		}
	})
}

// --- request / response shapes ---

type adminLoginRequest struct {
	Token string `json:"token"`
}

type sessionResponse struct {
	Token     string         `json:"token"`
	ExpiresAt time.Time      `json:"expires_at"`
	Principal auth.Principal `json:"principal"`
	Game      *GameMeta      `json:"game,omitempty"`
	PlayerID  uuid.UUID      `json:"player_id,omitempty"`
}

type createGameRequest struct {
	Name string `json:"name"`
	// HostDiscordID optionally names the table host by Discord user
	// ID (ADR 0075 §2.1). /c2-invite sends the invoking user. Only the
	// shared admin token may name someone; a table a signed-in person
	// creates names its creator, who hosts it once they sit down.
	HostDiscordID string `json:"host_discord_id,omitempty"`
	// Setup, when "last", applies the caller's remembered setup to the
	// new table (ADR 0110 §5 item 2), exactly as POST
	// /games/{id}/setup would. Empty applies nothing.
	Setup string `json:"setup,omitempty"`
	// VoiceRoom asks for a Discord voice room for the table (ADR 0159
	// §1), as PUT /games/{id}/voice would. Ignored when the server
	// offers none: the client only shows the box when it does.
	VoiceRoom bool `json:"voice_room,omitempty"`
	// LFG posts the table to the Discord #lfg board (ADR 0161 §1), as
	// PUT /games/{id}/lfg would. Ignored when the server has no board:
	// the client only shows the box when it does.
	LFG bool `json:"lfg,omitempty"`
	// Results opts the table in to a results post in Discord when its
	// game ends (ADR 0174 §1), as PUT /games/{id}/results would. Ignored
	// when the server has no results channel: the client only shows the
	// box when it does.
	Results bool `json:"results,omitempty"`
	// Planechase makes the table a Planechase table (ADR 0216 §1),
	// applied through the engine's UpdateSettings exactly as PATCH
	// /games/{id}/settings would apply it. The host can still change it
	// there while the table is in the lobby.
	Planechase bool `json:"planechase,omitempty"`
	// Vanguard and Ranks deal each player a vanguard card and a Rank
	// card at random (ADR 0232 and its 2026-12-06 amendment), applied as
	// Planechase is. The two are independent.
	Vanguard bool `json:"vanguard,omitempty"`
	Ranks    bool `json:"ranks,omitempty"`
	// TwoHeadedGiant makes the table a Two-Headed Giant table (#8521,
	// ADR 0248), applied through the engine's UpdateSettings exactly as
	// PATCH /games/{id}/settings with {"two_headed_giant": true} would.
	// A refusal (a format that seats two, or Emperor or Star beside it)
	// deletes the table, as a refused casual does.
	TwoHeadedGiant bool `json:"two_headed_giant,omitempty"`
	// Emperor makes the table an Emperor table (#8523, ADR 0250),
	// applied through the engine's UpdateSettings exactly as PATCH
	// /games/{id}/settings with {"emperor": true} would. A refusal (the
	// option not offered yet) deletes the table, as for Two-Headed Giant.
	Emperor bool `json:"emperor,omitempty"`
	// Star makes the table a Star table (#8524, ADR 0252), applied
	// through the engine's UpdateSettings exactly as PATCH
	// /games/{id}/settings with {"star": true} would. A refusal deletes
	// the table, as for Emperor.
	Star bool `json:"star,omitempty"`
	// Casual turns on the "Casual: any card" option (seam S7-32,
	// #8042), applied through the engine's UpdateSettings exactly as
	// PATCH /games/{id}/settings with {"casual": true} would. A refusal
	// deletes the table, as a refused best_of does.
	Casual bool `json:"casual,omitempty"`
	// Format is the table's format (ADR 0222 §1): "commander" (the
	// default when empty) or "standard". Applied through the engine's
	// UpdateSettings as soon as the creator has sat down, before any bot
	// or other person can, so the seat cap and every seat's starting
	// life are the format's. A format this server does not know is a 400
	// and no table is made.
	Format string `json:"format,omitempty"`
	// BestOf is the length of the table's match (ADR 0222 §3): 1 (the
	// default when 0) or 3, for a format that plays matches. Anything
	// else, or a 3 at a Commander table, is a 400 and no table is made.
	BestOf int `json:"best_of,omitempty"`
}

// createGameResponse is the new table's meta, flattened, plus what
// applying a setup did. The meta's fields stay at the top level, so a
// client that reads POST /games as a GameMeta is unchanged.
type createGameResponse struct {
	GameMeta
	// Setup is present only when the request asked for one.
	Setup *setupResult `json:"setup,omitempty"`
	// Seat is the creator's own seat at the new table (#3494): the
	// session for it, as POST /games/{id}/join would answer. Absent for
	// the admin token, which is not a person, and when seating failed
	// (the table is created anyway; Take a seat is still offered).
	Seat *sessionResponse `json:"seat,omitempty"`
}

// startGameRequest is the optional body of POST /games/{id}/start.
type startGameRequest struct {
	// WithoutHeld confirms a start that drops the seats a scheduled
	// table still holds for people not yet seated (ADR 0215 §3).
	WithoutHeld bool `json:"without_held,omitempty"`
}

// transferHostRequest is the body of POST /games/{id}/host.
type transferHostRequest struct {
	PlayerID uuid.UUID `json:"player_id"`
}

// tableSettingsResponse is the body of PATCH /games/{id}/settings:
// the table's settings AFTER the patch, whole. Wrapped in an object
// rather than returned bare so the route has somewhere to grow (the
// ADR's §2.3 timing notes are a natural second field) without
// breaking a client that already reads `settings`.
type tableSettingsResponse struct {
	Settings protocol.TableSettingsView `json:"settings"`
}

// reclaimRequest is the body of POST /games/{id}/reclaim. Ticket is
// the whole credential; there is deliberately no name field.
type reclaimRequest struct {
	Ticket string `json:"ticket"`
}

type joinRequest struct {
	InviteToken string `json:"invite_token"`
	Name        string `json:"name"`
	// Agent is an AI agent's MCP client declaring itself (ADR 0122
	// §7). Present (even as {}) makes the seat an agent seat, badged
	// for the whole table for the rest of the game. Absent is every
	// other join. Accepted on both join routes.
	Agent *agentJoin `json:"agent,omitempty"`
	// Via is "friend" for a signed-in person taking a seat by an in-app
	// invite (ADR 0213 §8, slice 5): the grant is the credential and
	// invite_token is not read. Empty is every other join. Only on POST
	// /games/{id}/join.
	Via string `json:"via,omitempty"`
}

// agentJoin is the `agent` field of a join body. Client is the MCP
// client's clientInfo.name; the server normalises it
// (NormalizeAgentClient), and an empty one reads "unknown".
type agentJoin struct {
	Client string `json:"client"`
}

// errAgentSignedIn is the 400 for an agent join that carries a
// signed-in session (ADR 0122 §7, decision 2).
var errAgentSignedIn = httpError(http.StatusBadRequest, "an agent seat joins as a guest")

// isSignedInSession reports whether p is a signed-in person's session:
// a Discord sign-in with no seat yet, or a seat or spectator session
// that carries a user. It is the set of sessions a join takes an
// identity from, and the set an agent join refuses.
func isSignedInSession(p auth.Principal) bool {
	return p.Role == auth.RoleIdentified || isSignedInPerson(p)
}

// joinAgent is the agent half of both join routes: a guest seat with
// the badge on it. The caller has already refused a signed-in session.
func joinAgent(c Config, w http.ResponseWriter, r *http.Request, id uuid.UUID, body joinRequest) error {
	meta, playerID, err := c.Lobby.JoinAgent(id, body.InviteToken, body.Name, AgentDecl{Client: body.Agent.Client})
	if err != nil {
		return err
	}
	p := auth.Principal{
		Role:     auth.RolePlayer,
		GameID:   meta.ID,
		PlayerID: playerID,
		Name:     body.Name,
	}
	tok, issued, err := issueFor(r.Context(), c, p, nil)
	if err != nil {
		return err
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)
	meta.InviteToken = ""
	meta.SpectatorInvite = ""
	return writeJSON(w, http.StatusOK, sessionResponse{
		Token:     tok,
		ExpiresAt: issued.ExpiresAt,
		Principal: issued,
		Game:      &meta,
		PlayerID:  playerID,
	})
}

// spectateRequest is the body of POST /games/{id}/spectate. The
// invite token is the per-game spectator invite from GameMeta. Name
// is purely cosmetic (chat author label, future presence indicator).
type spectateRequest struct {
	InviteToken string `json:"invite_token"`
	Name        string `json:"name,omitempty"`
	// Via is "friend" for a signed-in person watching by a spectator
	// grant (ADR 0213 §8, slice 5) in place of the invite.
	Via string `json:"via,omitempty"`
}

type listResponse struct {
	Games []GameMeta `json:"games"`
}

// --- handlers ---

// adminLogin exchanges the shared admin token for a session. This is
// the only way to acquire a RoleAdmin credential — no password file,
// no user accounts.
func adminLogin(c Config, w http.ResponseWriter, r *http.Request) error {
	if c.AdminToken == "" {
		return httpError(http.StatusServiceUnavailable, "admin login disabled")
	}
	var body adminLoginRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if !constantTimeEqual(body.Token, c.AdminToken) {
		return httpError(http.StatusUnauthorized, "invalid admin token")
	}
	p := auth.Principal{Role: auth.RoleAdmin, AdminID: uuid.New(), Name: "admin"}
	tok, issued, err := issueFor(r.Context(), c, p, nil)
	if err != nil {
		return err
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)
	return writeJSON(w, http.StatusOK, sessionResponse{Token: tok, ExpiresAt: issued.ExpiresAt, Principal: issued})
}

// createGameWith handles POST /games: create a new table and return
// its metadata INCLUDING both invite tokens, which the creator shares.
//
// Who may call it (ADR 0110 §5 item 4, owner answer 2):
//   - the shared admin token (isServerCredential): the Discord bot's
//     /c2-invite and an operator. Uncapped, and it records no creator,
//     because a server credential is not a person;
//   - any signed-in person (isSignedInPerson: an identified, player or
//     spectator session with a user), allowlisted admins included.
//     games.created_by is their user, which makes them the table's
//     creator (rotate its invites, DM tablemates, /c2-end it), and
//     they are named its host, so they host it once they sit down.
//     They are held to MaxOpenTablesPerCreator open lobby tables (a
//     409 naming them) and to limit, 1 per 30 s with a burst of 3 (a
//     429).
//
// Everyone else, a guest seat or spectator with no user, is a 403.
func createGameWith(limit, ipLimit *ratelimit.Limiter) lobbyHandler {
	return func(c Config, w http.ResponseWriter, r *http.Request) error {
		p, ok := auth.PrincipalFromContext(r.Context())
		if !ok {
			return httpError(http.StatusInternalServerError, "missing principal")
		}
		server := isServerCredential(p)
		if !server && !isSignedInPerson(p) {
			return httpError(http.StatusForbidden, "sign in with Discord to create a table")
		}
		if !server && !ipLimit.AllowRequest(r) {
			metrics.CapacityRefused(metrics.RefuseCreateIP)
			w.Header().Set("Retry-After", "30")
			return ErrCreateIPRateLimited
		}
		var body createGameRequest
		if err := decodeJSON(w, r, &body); err != nil {
			return err
		}
		from := strings.TrimSpace(body.Setup)
		if from != "" && from != setupFromLast {
			return httpError(http.StatusBadRequest, fmt.Sprintf("unknown setup %q (want %q)", body.Setup, setupFromLast))
		}

		format := game.Format(strings.ToLower(strings.TrimSpace(body.Format)))
		formatSpec, known := game.LookupFormat(format)
		if !known {
			return httpError(http.StatusBadRequest, fmt.Sprintf("unknown format %q (want %s)", body.Format, formatNames()))
		}
		if formatSpec.DraftOnly {
			return httpError(http.StatusBadRequest, fmt.Sprintf("a %s table is opened by a draft for its matches; start a draft instead", formatSpec.Name))
		}
		// ADR 0222 §3: the match length, checked before a table exists.
		switch {
		case body.BestOf != 0 && body.BestOf != 1 && body.BestOf != 3:
			return httpError(http.StatusBadRequest, fmt.Sprintf("best_of is %d (want 1 or 3)", body.BestOf))
		case body.BestOf == 3 && !formatSpec.Matches:
			return httpError(http.StatusBadRequest, fmt.Sprintf("a %s table does not play matches, so it has no best-of-three", formatSpec.Name))
		}

		if strings.TrimSpace(body.Name) == "" && !server {
			// A blank name is a surprise (#2630); the creator's own name
			// lets some templates be personal. The admin token has no
			// display name, and CreateWith picks a random one.
			body.Name = SuggestTableName(p.Name)
		}

		var (
			meta GameMeta
			err  error
		)
		if server {
			meta, err = c.Lobby.CreateWith(body.Name, p.UserID, body.HostDiscordID)
		} else {
			key := callerKey(r)
			meta, err = c.Lobby.CreateCapped(body.Name, p.UserID, p.DiscordID, MaxOpenTablesPerCreator,
				func() bool { return limit.Allow(key) })
			if errors.Is(err, ErrCreateRateLimited) {
				metrics.CapacityRefused(metrics.RefuseCreateAccount)
				w.Header().Set("Retry-After", "30")
			}
		}
		if err != nil {
			return err
		}
		metrics.GameCreated()
		if server {
			logAdminAction(c.Log, "POST /games", p, "game_id", meta.ID.String())
		} else if c.Log != nil {
			c.Log.Info("table created", "user_id", p.UserID.String(), "game_id", meta.ID.String())
		}

		out := createGameResponse{GameMeta: meta}
		if !server {
			// #3494: almost every host plays, so the creator sits down
			// in seat 1 at once, as themselves, before the last setup's
			// bots and before an #lfg post counts the seats.
			out.Seat = seatCreator(c, w, r, p, meta)
		}
		if formatSpec.Format != game.FormatCommander {
			// ADR 0222 §1. Before the last setup's bots and before an
			// #lfg post counts the seats: the seat cap is the format's,
			// and the creator's seat is reset to its starting life. The
			// actor is the creator's new seat, so the log names them. A
			// table that cannot be given the format it was asked for is
			// not left behind as a Commander table.
			actor := uuid.Nil
			if out.Seat != nil {
				actor = out.Seat.PlayerID
			}
			f := formatSpec.Format
			if _, ferr := c.Lobby.UpdateSettings(meta.ID, actor, game.SettingsPatch{Format: &f}); ferr != nil {
				_ = c.Lobby.Delete(meta.ID)
				return ferr
			}
			out.Format = string(formatSpec.Format)
			if formatSpec.MaxSeats != game.MaxPlayers {
				out.MaxSeats = formatSpec.MaxSeats
			}
		}
		if body.BestOf == 3 {
			// ADR 0222 §3, after the format it depends on.
			actor := uuid.Nil
			if out.Seat != nil {
				actor = out.Seat.PlayerID
			}
			three := 3
			if _, berr := c.Lobby.UpdateSettings(meta.ID, actor, game.SettingsPatch{BestOf: &three}); berr != nil {
				_ = c.Lobby.Delete(meta.ID)
				return berr
			}
			out.BestOf = 3
		}
		if body.Planechase {
			// ADR 0216 §1. The actor is the creator's new seat when
			// they sat down, so the log names them; the admin token
			// names nobody.
			actor := uuid.Nil
			if out.Seat != nil {
				actor = out.Seat.PlayerID
			}
			on := true
			if _, perr := c.Lobby.UpdateSettings(meta.ID, actor, game.SettingsPatch{Planechase: &on}); perr != nil && c.Log != nil {
				c.Log.Warn("planechase on create failed", "game_id", meta.ID.String(), "err", perr)
			}
		}
		if body.Vanguard || body.Ranks {
			// ADR 0232 §1, with Planechase's actor.
			actor := uuid.Nil
			if out.Seat != nil {
				actor = out.Seat.PlayerID
			}
			if _, verr := c.Lobby.UpdateSettings(meta.ID, actor, commandZonePatch(body.Vanguard, body.Ranks)); verr != nil && c.Log != nil {
				c.Log.Warn("vanguard or ranks on create failed", "game_id", meta.ID.String(), "err", verr)
			}
		}
		if body.TwoHeadedGiant {
			actor := uuid.Nil
			if out.Seat != nil {
				actor = out.Seat.PlayerID
			}
			on := true
			if _, terr := c.Lobby.UpdateSettings(meta.ID, actor, game.SettingsPatch{TwoHeadedGiant: &on}); terr != nil {
				_ = c.Lobby.Delete(meta.ID)
				return terr
			}
			out.TwoHeadedGiant = true
		}
		if body.Emperor {
			actor := uuid.Nil
			if out.Seat != nil {
				actor = out.Seat.PlayerID
			}
			on := true
			if _, eerr := c.Lobby.UpdateSettings(meta.ID, actor, game.SettingsPatch{Emperor: &on}); eerr != nil {
				_ = c.Lobby.Delete(meta.ID)
				return eerr
			}
			out.Emperor = true
			out.MaxSeats = game.EmperorSeats
		}
		if body.Star {
			actor := uuid.Nil
			if out.Seat != nil {
				actor = out.Seat.PlayerID
			}
			on := true
			if _, serr := c.Lobby.UpdateSettings(meta.ID, actor, game.SettingsPatch{Star: &on}); serr != nil {
				_ = c.Lobby.Delete(meta.ID)
				return serr
			}
			out.Star = true
			out.MaxSeats = game.StarSeats
		}
		if body.Casual {
			// Seam S7-32 (#8042): before any deck is uploaded, so the
			// option is on for every deck check the table makes.
			actor := uuid.Nil
			if out.Seat != nil {
				actor = out.Seat.PlayerID
			}
			on := true
			if _, cerr := c.Lobby.UpdateSettings(meta.ID, actor, game.SettingsPatch{Casual: &on}); cerr != nil {
				_ = c.Lobby.Delete(meta.ID)
				return cerr
			}
		}
		if body.VoiceRoom {
			// ADR 0159 §1. The creator is the table's manager until a
			// host sits down; a server with voice off ignores the ask.
			if voiced, verr := c.Lobby.SetVoiceRoom(meta.ID, true); verr == nil {
				out.GameMeta = voiced
			} else if !errors.Is(verr, ErrVoiceRoomsOff) {
				c.Log.Warn("voice room on create failed", "game_id", meta.ID.String(), "err", verr)
			}
		}
		if body.LFG {
			// ADR 0161 §1. Asked after the voice room, so the first post
			// already says whether the table has one. A guest-hosted
			// table (the admin token naming no host) is not posted.
			if posted, lerr := c.Lobby.SetLFG(meta.ID, true); lerr == nil {
				out.LFG, out.LFGStatus = posted.LFG, posted.LFGStatus
			} else if !errors.Is(lerr, ErrLFGOff) && c.Log != nil {
				c.Log.Warn("lfg post on create failed", "game_id", meta.ID.String(), "err", lerr)
			}
		}
		if body.Results {
			// ADR 0174 §1. A guest host is fine: the post names seats,
			// not Discord accounts.
			if opted, rerr := c.Lobby.SetResults(meta.ID, true); rerr == nil {
				out.Results = opted.Results
			} else if !errors.Is(rerr, ErrResultsOff) && c.Log != nil {
				c.Log.Warn("results opt-in on create failed", "game_id", meta.ID.String(), "err", rerr)
			}
		}
		if from == setupFromLast {
			res := applyLastSetup(r.Context(), c, p, meta.ID)
			out.Setup = &res
			// Get carries the plaintext invites too, in the process
			// that minted them, so the creator still receives both.
			if fresh, gerr := c.Lobby.Get(meta.ID); gerr == nil {
				out.GameMeta = fresh
			}
		} else if out.Seat != nil {
			// The seat is on the table now; Get still carries both invites.
			if fresh, gerr := c.Lobby.Get(meta.ID); gerr == nil {
				out.Players = fresh.Players
				out.HostPlayerID = fresh.HostPlayerID
			}
		}
		out.GameMeta = redactMetaFor(p, c.isAdmin(p), meta.ID, out.GameMeta)
		return writeJSON(w, http.StatusCreated, out)
	}
}

// seatCreator sits the creator down at the table they just made
// (#3494), exactly as their own invite click would: the seat takes the
// Discord identity and the user from the session, and the seat session
// is minted from it. A failure leaves the table unseated and is only
// logged: the create itself succeeded, and the card still offers Take
// a seat.
func seatCreator(c Config, w http.ResponseWriter, r *http.Request, p auth.Principal, meta GameMeta) *sessionResponse {
	if c.Lobby.ConnectionsFull() {
		return nil
	}
	identity := principalIdentity(p)
	name := ""
	if !identity.Populated() {
		name = p.Name
	}
	seated, playerID, err := c.Lobby.JoinAs(meta.ID, meta.InviteToken, name, identity, p.UserID)
	if err != nil {
		c.logger().Warn("seating the creator failed", "game_id", meta.ID.String(), "err", err)
		return nil
	}
	sp := withIdentity(auth.Principal{
		Role:     auth.RolePlayer,
		UserID:   p.UserID,
		GameID:   seated.ID,
		PlayerID: playerID,
		Name:     name,
	}, identity)
	tok, issued, err := issueFor(r.Context(), c, sp, &p)
	if err != nil {
		c.logger().Warn("a session for the creator's seat failed", "game_id", meta.ID.String(), "err", err)
		return nil
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)
	seated.InviteToken = ""
	seated.SpectatorInvite = ""
	return &sessionResponse{
		Token:     tok,
		ExpiresAt: issued.ExpiresAt,
		Principal: issued,
		Game:      &seated,
		PlayerID:  playerID,
	}
}

// nameSuggestionResponse is the body of GET /games/name-suggestion.
type nameSuggestionResponse struct {
	Name string `json:"name"`
}

// nameSuggestion handles GET /games/name-suggestion (#2630): a fresh
// generated table name, personalised with the caller's display name
// when they are signed in. Whoever may create a table may ask; nothing
// is stored.
func nameSuggestion(c Config, w http.ResponseWriter, r *http.Request) error {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	server := isServerCredential(p)
	if !server && !isSignedInPerson(p) {
		return httpError(http.StatusForbidden, "sign in with Discord to create a table")
	}
	display := ""
	if !server {
		display = p.Name
	}
	return writeJSON(w, http.StatusOK, nameSuggestionResponse{Name: SuggestTableName(display)})
}

// transferHost handles POST /games/{id}/host: hand the table to
// another seat (ADR 0075 §2.1). Host or admin only; the target must
// be a human seat still in this game.
func transferHost(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	var body transferHostRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	if !CanManageTable(p, meta, c.isAdmin(p)) {
		return ErrNotTableManager
	}
	if body.PlayerID == uuid.Nil {
		return httpError(http.StatusBadRequest, "player_id is required")
	}
	meta, err = c.Lobby.TransferHost(id, body.PlayerID)
	if errors.Is(err, ErrPlayerNotInGame) {
		// The CALLER is fine; the target is not a seat here.
		return httpError(http.StatusUnprocessableEntity, "player_id is not a seat in this game")
	}
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, redactMetaFor(p, c.isAdmin(p), id, meta))
}

// updateTableSettings handles PATCH /games/{id}/settings: change the
// table's rules (ADR 0075 §2.3). Host or admin only.
//
// The body IS a game.SettingsPatch — {"undo_limit": 3} changes the
// undo limit and nothing else. Decoding straight into the engine's
// patch type is deliberate: a lobby-side mirror of six pointer fields
// would be six chances for the wire name and the engine's to drift,
// and the wire names are already pinned by the JSON tags the game view
// publishes (protocol.TableSettingsView).
//
// The caller's own seat rides onto the event as the actor, so the log
// names them. An admin session has no seat and passes uuid.Nil, which
// the log renders as "The admin".
func updateTableSettings(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	var patch game.SettingsPatch
	if err := decodeJSON(w, r, &patch); err != nil {
		return err
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	if !CanManageTable(p, meta, c.isAdmin(p)) {
		return ErrNotTableManager
	}
	// An admin session carries no PlayerID, which is exactly the
	// uuid.Nil the engine records for "the server admin". An
	// allowlisted admin seated at a different table is recorded the
	// same way, never as their seat over there (actorIn).
	settings, err := c.Lobby.UpdateSettings(id, actorIn(p, id), patch)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, tableSettingsResponse{
		Settings: protocol.ViewOfTableSettings(settings),
	})
}

// getTableSettings handles GET /games/{id}/settings (#3499): the
// table's rules, read-only. Before it, the lobby's only read was an
// empty PATCH, which inherited the write's host-or-admin gate and left
// everyone else at the table unable to see the rules until the board
// opened.
func getTableSettings(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	if !canReadTableSettings(p, meta, c.isAdmin(p)) {
		return httpError(http.StatusForbidden, "only someone at this table can read its settings")
	}
	settings, err := c.Lobby.Settings(id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, tableSettingsResponse{
		Settings: protocol.ViewOfTableSettings(settings),
	})
}

// canReadTableSettings: an admin, a session bound to this table (a
// seat or a spectator), or the signed-in person who created it.
func canReadTableSettings(p auth.Principal, meta GameMeta, admin bool) bool {
	if admin {
		return true
	}
	if p.GameID == meta.ID && (p.Role == auth.RolePlayer || p.Role == auth.RoleSpectator) {
		return true
	}
	return p.UserID != uuid.Nil && meta.CreatedBy != uuid.Nil && p.UserID == meta.CreatedBy
}

// joinGame is the primary onboarding path: a player clicks an invite
// link, posts their display name + the invite token, and receives a
// session cookie + player ID. The player ID is what they pass to
// /ws?player=<uuid> from then on.
//
// This is the one public endpoint — it doesn't require a pre-
// existing session. The invite token IS the credential.
func joinGame(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	var body joinRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	// A newcomer is turned away with the friendly message at the
	// connection cap, before a seat is claimed that the socket it
	// needs would then be refused (ADR 0148). A seated player coming
	// back does not pass through here.
	if c.Lobby.ConnectionsFull() {
		return capacity.ErrServerFull
	}

	// #8870: a guest who comes back to the invite already has their seat.
	// A second one would leave the first, deck and all, with nobody in it.
	if guestSeatedAt(c, r, id) {
		return ErrAlreadySeated
	}

	// An agent's MCP client (ADR 0122 §7) joins as a guest, never as a
	// signed-in person: a session that would give the seat a user or a
	// Discord identity is refused rather than ignored, so the rule is
	// the server's and not the binary's habit.
	if body.Agent != nil {
		if s, ok := optionalSession(c, r); ok && isSignedInSession(s) {
			return errAgentSignedIn
		}
		return joinAgent(c, w, r, id, body)
	}

	// A signed-in person clicking an invite link sits as themselves
	// (ADR 0051 sub-PR 4): the seat takes the Discord identity and the
	// user from the session, and body.name is ignored, as on POST
	// /join. Anyone else, including a session that no longer
	// validates, joins exactly as before, by name.
	identity, source := signedInIdentity(c, r)
	var userID uuid.UUID
	if source != nil {
		userID = source.UserID
	}
	name := body.Name
	if identity.Populated() {
		name = ""
	}
	var (
		meta     GameMeta
		playerID uuid.UUID
	)
	switch body.Via {
	case "":
		meta, playerID, err = c.Lobby.JoinAs(id, body.InviteToken, name, identity, userID)
	case viaFriend:
		// ADR 0213 §8: an in-app invite is a signed-in person's, and is
		// used up by the seat it buys.
		if _, err := c.seatGrant(id, userID); err != nil {
			return err
		}
		meta, playerID, err = c.Lobby.JoinGranted(id, name, identity, userID)
		if err == nil {
			c.grants().take(id, userID, GrantSeat)
		}
	default:
		return httpError(http.StatusBadRequest, "via is friend, or left out")
	}
	if err != nil {
		return err
	}

	// Mint a RolePlayer session bound to (gameID, playerID). The WS
	// authorizer will cross-check the principal's GameID against the
	// one on the upgrade request — a player session can't be reused
	// to spy on a different game. A signed-in joiner's seat session
	// expires with the session they joined from (ADR 0110 §1).
	p := withIdentity(auth.Principal{
		Role:     auth.RolePlayer,
		UserID:   userID,
		GameID:   meta.ID,
		PlayerID: playerID,
		Name:     body.Name,
	}, identity)
	tok, issued, err := issueFor(r.Context(), c, p, source)
	if err != nil {
		return err
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)

	// Strip both invite tokens from the returned meta — the joiner
	// already has the player invite they used to get here, and the
	// spectator invite is admin-only data that shouldn't leak to a
	// freshly-seated player by default.
	meta.InviteToken = ""
	meta.SpectatorInvite = ""
	return writeJSON(w, http.StatusOK, sessionResponse{
		Token:     tok,
		ExpiresAt: issued.ExpiresAt,
		Principal: issued,
		Game:      &meta,
		PlayerID:  playerID,
	})
}

// joinByCode is the login-page counterpart to joinGame: the caller
// holds an invite code but no game id, which is the shape you get
// when somebody pastes a code out of Discord chat instead of
// clicking a link.
//
// Three callers, told apart by the session attached (if any):
//
//   - A signed-in person: a Discord sign-in from the login page
//     (RoleIdentified), or a seat or spectator session that carries a
//     user (ADR 0110 §1 item 3: a signed-in player who is already at
//     one table pastes the code for the next). The seat takes its name
//     and avatar from the session's Discord identity and `name` in the
//     body is ignored, so the identity on the seat is the one Discord
//     vouched for rather than whatever the body claimed. The new seat
//     session expires with the session it came from.
//   - No session — behaves exactly like the classic join and
//     requires `name`. Manual entry stays first-class: a deploy
//     with Discord unconfigured still has to work.
//   - Any other session — refused with 409: an admin-token session,
//     and a guest's seat or spectator session. A guest has no
//     identity to carry to a second table, and quietly minting them a
//     second seat under a fresh name is worse than an error.
//
// The identity session is deliberately left valid after the swap.
// It is how the same person joins a second table later without
// signing in to Discord again; it cannot do anything on its own
// (the WS authorizer refuses it outright).
func joinByCode(c Config, w http.ResponseWriter, r *http.Request) error {
	var body joinRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	gameID, err := c.Lobby.FindByInvite(body.InviteToken)
	if err != nil {
		return err
	}
	if c.Lobby.ConnectionsFull() {
		return capacity.ErrServerFull
	}

	// ADR 0122 §7, as on POST /games/{id}/join. Checked before the 409
	// below, so a signed-in agent join gets the reason that applies to
	// it. Any other session (a guest seat, the admin token) falls
	// through to that 409 as before.
	if body.Agent != nil {
		if s, ok := optionalSession(c, r); ok {
			if isSignedInSession(s) {
				return errAgentSignedIn
			}
			return httpError(http.StatusConflict,
				"this session already belongs to a table — sign out before joining another")
		}
		return joinAgent(c, w, r, gameID, body)
	}

	// The session is OPTIONAL on this route, so a credential that
	// fails to validate falls through to the manual-name path
	// rather than 401-ing. An identity session that expired while
	// the user was hunting for the code should feel like "type your
	// name", not like being thrown out.
	var (
		identity DiscordIdentity
		source   *auth.Principal
		userID   uuid.UUID
	)
	if p, ok := optionalSession(c, r); ok {
		// An expired or bogus credential is !ok: the caller is
		// anonymous.
		if p.Role != auth.RoleIdentified && !isSignedInPerson(p) {
			return httpError(http.StatusConflict,
				"this session already belongs to a table — sign out before joining another")
		}
		// The seat session is minted from the signed-in session, so
		// it belongs to the same person (ADR 0051 decision 3).
		source = &p
		userID = p.UserID
		identity = principalIdentity(p)
	}

	// An empty name lets JoinWithIdentity fall back to the Discord
	// display name; passing the body's name alongside a verified
	// identity would let a caller relabel a seat Discord vouched for.
	name := body.Name
	if identity.Populated() {
		name = ""
	}
	meta, playerID, err := c.Lobby.JoinAs(gameID, body.InviteToken, name, identity, userID)
	if err != nil {
		return err
	}

	p := withIdentity(auth.Principal{
		Role:     auth.RolePlayer,
		UserID:   userID,
		GameID:   meta.ID,
		PlayerID: playerID,
		Name:     name,
	}, identity)
	tok, issued, err := issueFor(r.Context(), c, p, source)
	if err != nil {
		return err
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)

	// Same scrub as joinGame: the joiner already has the player
	// invite, and the spectator invite is admin-only data.
	meta.InviteToken = ""
	meta.SpectatorInvite = ""
	return writeJSON(w, http.StatusOK, sessionResponse{
		Token:     tok,
		ExpiresAt: issued.ExpiresAt,
		Principal: issued,
		Game:      &meta,
		PlayerID:  playerID,
	})
}

// previewResponse is the body of GET /games/{id}/preview.
type previewResponse struct {
	Game     GameMeta    `json:"game"`
	Invite   PreviewKind `json:"invite"`
	MaxSeats int         `json:"max_seats"`
}

// previewGame lets an invite holder see the table before joining:
// GET /games/{id}/preview?t=<invite>. Unauthenticated — the invite
// is the credential — and rate-limited with join. The meta comes
// back scrubbed (see Lobby.Preview).
func previewGame(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	// The session is optional here: the invite is the credential. A
	// signed-in person's account is what a host's block is matched on
	// (ADR 0213 §3).
	var userID uuid.UUID
	if p, ok := optionalSession(c, r); ok && isSignedInPerson(p) {
		userID = p.UserID
	}
	meta, kind, err := c.Lobby.PreviewAs(id, r.URL.Query().Get("t"), userID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, previewResponse{
		Game:     meta,
		Invite:   kind,
		MaxSeats: maxSeatsOfMeta(meta),
	})
}

// spectateGame is the spectator counterpart to joinGame: a viewer
// posts the per-game spectator invite and receives a RoleSpectator
// session bound to the game (no PlayerID). They can then open
// /ws?game=<id>&token=<tok> with no `?player=` and watch.
//
// No deck or seat is allocated. Spectators may join in any game
// state (lobby / active / ended).
func spectateGame(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	var body spectateRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if c.Lobby.ConnectionsFull() {
		return capacity.ErrServerFull
	}

	// A signed-in person who watches stays signed in (ADR 0110 §1
	// item 2): the spectator session carries their user and Discord
	// identity, so /me/* keeps working, a revocation reaches the
	// socket, and it expires with the session they came from. Their
	// label is the Discord display name, as on a seat; a typed name is
	// for guests. A guest spectator is unchanged.
	identity, source := signedInIdentity(c, r)
	p := auth.Principal{
		Role:   auth.RoleSpectator,
		GameID: id,
		Name:   trimToLimit(body.Name, 40),
		// One id per session (#3113): what lets the table report, remove
		// or block this spectator, who holds no seat.
		SpectatorID: uuid.New(),
	}
	if source != nil {
		p.UserID = source.UserID
		p = withIdentity(p, identity)
	}
	// A table that removed-and-blocked this person (as a seat or as a
	// spectator) does not let them watch either (#3113).
	var meta GameMeta
	switch body.Via {
	case "":
		meta, err = c.Lobby.SpectateAs(id, body.InviteToken, p.UserID, p.DiscordID, p.Name)
	case viaFriend:
		// ADR 0213 §8: a spectator grant, from an in-app invite, an
		// answered ask, or the host's "Friends of the players can watch".
		if _, err := c.watchGrant(id, p.UserID); err != nil {
			return err
		}
		meta, err = c.Lobby.SpectateGranted(id, p.UserID, p.DiscordID, p.Name)
		if err == nil {
			c.grants().take(id, p.UserID, GrantWatch)
		}
	default:
		return httpError(http.StatusBadRequest, "via is friend, or left out")
	}
	if err != nil {
		return err
	}
	tok, issued, err := issueFor(r.Context(), c, p, source)
	if err != nil {
		return err
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)

	// Spectators don't see either invite — neither the player nor
	// the spectator one. They have what they need.
	meta.InviteToken = ""
	meta.SpectatorInvite = ""
	return writeJSON(w, http.StatusOK, sessionResponse{
		Token:     tok,
		ExpiresAt: issued.ExpiresAt,
		Principal: issued,
		Game:      &meta,
	})
}

// listGames returns the active tables. `?archived=1` returns the
// retired ones instead — a separate view rather than a mixed list,
// so the default answer to "what tables are there" never grows
// without bound as old games pile up.
//
// Each entry goes through redactMetaFor so its is_creator bit (#1098)
// is computed for THIS caller — the lobby UI's rotate-invite buttons
// read it straight off the list, the same response the page already
// polls, rather than a second per-game round trip.
func listGames(c Config, w http.ResponseWriter, r *http.Request) error {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	games := c.Lobby.List()
	admin := c.isAdmin(p)
	if envflag.Truthy(r.URL.Query().Get("archived")) {
		games = c.Lobby.ListArchived()
	}
	// #8943: anyone can be a guest with one click (a practice game, a
	// draft), so a session with no account is told about the table it is at
	// and no other.
	if !admin && p.UserID == uuid.Nil {
		games = slices.DeleteFunc(games, func(g GameMeta) bool { return g.ID != p.GameID })
	}
	for i := range games {
		games[i] = redactMetaFor(p, admin, games[i].ID, games[i])
	}
	return writeJSON(w, http.StatusOK, listResponse{Games: games})
}

func getGame(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	// Only the admin and seated players should see the invite token
	// — drop it for anyone else. Require a principal attached by the
	// auth middleware: if it's missing the request slipped past our
	// mux, which is a server bug and should 500 before leaking data.
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	return writeJSON(w, http.StatusOK, redactMetaFor(p, c.isAdmin(p), id, meta))
}

// redactMetaFor strips what principal p may not read off a game's
// meta: the invite tokens for anyone outside the table, and both
// tokens for a spectator, except for an admin and for the game's own
// creator, who keep them. It also turns the raw CreatedBy (#1098)
// into the per-viewer IsCreator bit and clears the raw field, so
// nothing downstream of this ever hands out the creator's identity —
// only "yes/no, that's you". CreatedBy is already `json:"-"` and so
// never reaches the wire on its own, but every GameMeta a handler
// serializes should still pass through here rather than rely on that
// alone.
//
// It is also the one place a seat's commanders reach the wire (ADR 0212
// phase B2, owner decision 3): for the table's own people (its seats,
// its spectators, its creator and the admin) each seat's commander_cards
// and color_identity are filled in, and for anyone else both are left
// off, though deck_name and deck_power stay (seat_commanders.go).
func redactMetaFor(p auth.Principal, admin bool, id uuid.UUID, meta GameMeta) GameMeta {
	meta.IsCreator = p.UserID != uuid.Nil && meta.CreatedBy != uuid.Nil && p.UserID == meta.CreatedBy
	meta.CreatedBy = uuid.Nil
	meta = withSeatCommanders(meta, tablesOwnPeople(p, admin, meta.IsCreator, id, meta))
	meta = withSecretCommanders(meta, p, id)
	meta = withDeckLabels(meta, p, id)
	// The game's creator keeps both invites wherever they are (ADR
	// 0110 §5 item 4): sharing them is what a creator is for, and
	// rotating them (CanRotateInvites) would hand over fresh ones
	// anyway.
	if admin || meta.IsCreator {
		return meta
	}
	if p.GameID != id {
		meta.InviteToken = ""
		meta.SpectatorInvite = ""
	}
	// Spectators specifically never see the player invite (would let
	// them claim a seat) and shouldn't see the spectator one either —
	// their session is already proof they have it. An admin watching
	// a table keeps them: an admin may take any seat anyway (ADR 0110
	// §3 item 5).
	if p.Role == auth.RoleSpectator {
		meta.InviteToken = ""
		meta.SpectatorInvite = ""
	}
	return meta
}

// deleteGame (admin-only) removes a game from the lobby and from the
// underlying RoomManager, and evicts any WebSocket clients currently
// bound to it. Idempotent only in the sense that a second DELETE
// returns 404 rather than an error shape — the game is gone.
func deleteGame(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	// The name, for the mod log, before the table is gone.
	var name string
	if c.ModLog != nil {
		if meta, gerr := c.Lobby.Get(id); gerr == nil {
			name = meta.Name
		}
	}
	if err := c.Lobby.Delete(id); err != nil {
		return err
	}
	if c.Evictor != nil {
		c.Evictor.EvictGame(id)
	}
	if p, ok := auth.PrincipalFromContext(r.Context()); ok {
		c.ModLog.TableDeleted(p, name)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// archiveGame (admin-only) retires a table: it leaves the default
// listing, its bot runners stop, and anyone still connected is
// evicted — but nothing on disk is removed and unarchiveGame puts it
// back exactly as it was. This is the action to reach for when
// clearing out old games; DELETE is the one that cannot be undone.
//
// Evicting is the honest consequence of hiding a live table. It is
// the same close the deleted-game path sends, so a connected client
// renders an ended state rather than redialling a game that is no
// longer listed.
func archiveGame(c Config, w http.ResponseWriter, r *http.Request) error {
	return setGameArchived(c, w, r, true)
}

// unarchiveGame (admin-only) returns a retired table to the active
// listing, relaunching its bot runners if it was mid-game.
func unarchiveGame(c Config, w http.ResponseWriter, r *http.Request) error {
	return setGameArchived(c, w, r, false)
}

func setGameArchived(c Config, w http.ResponseWriter, r *http.Request, archived bool) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	meta, err := c.Lobby.SetArchived(id, archived)
	if err != nil {
		return err
	}
	if archived && c.Evictor != nil {
		c.Evictor.EvictGame(id)
	}
	if p, ok := auth.PrincipalFromContext(r.Context()); ok {
		c.ModLog.TableArchived(p, id, meta.Name, archived)
	}
	// The listing already strips these; an archive response is a
	// listing row, not an ownership grant.
	meta.InviteToken = ""
	meta.SpectatorInvite = ""
	return writeJSON(w, http.StatusOK, meta)
}

// reclaimTicketResponse is the body of POST
// /games/{id}/seats/{player}/reclaim. `ticket` is the secret; every
// other field exists so the host can see what they just minted —
// which seat, for how long, and that it only works once — without
// having to read the docs.
type reclaimTicketResponse struct {
	Ticket     string    `json:"ticket"`
	GameID     uuid.UUID `json:"game_id"`
	PlayerID   uuid.UUID `json:"player_id"`
	Seat       int       `json:"seat"`
	PlayerName string    `json:"player_name"`
	ExpiresAt  time.Time `json:"expires_at"`
	TTLSeconds int       `json:"ttl_seconds"`
	SingleUse  bool      `json:"single_use"`
}

// mintSeatReclaim (admin-only) issues a one-shot, short-lived link
// that puts a disconnected player back in their own seat at a table
// that has already started. See reclaim.go for the security shape;
// the only thing this layer adds is the admin gate.
//
// The ticket is returned in the response body and NOWHERE else: it
// is not logged, not persisted, and not written to the game
// metadata.
func mintSeatReclaim(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	playerID, err := uuid.Parse(r.PathValue("player"))
	if err != nil {
		return httpError(http.StatusBadRequest, "invalid player id")
	}
	ticket, err := c.Lobby.MintReclaim(id, playerID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, reclaimTicketResponse{
		Ticket:     ticket.Token,
		GameID:     ticket.GameID,
		PlayerID:   ticket.PlayerID,
		Seat:       ticket.Seat,
		PlayerName: ticket.PlayerName,
		ExpiresAt:  ticket.ExpiresAt,
		TTLSeconds: int(ReclaimTTL / time.Second),
		SingleUse:  true,
	})
}

// redeemSeatReclaim is the public half: the disconnected player
// follows the link, the client posts the ticket here, and a session
// bound to (gameID, playerID) comes back. Unauthenticated because
// the caller by definition has no session — the ticket is the
// credential — and rate-limited alongside join / spectate for the
// same reason.
//
// No name is accepted: the seat already has one, and letting the
// redeemer supply a label would make reclaim a way to rename another
// player. The seat's Discord identity is copied onto the principal so
// the avatar renders exactly as it did before the disconnect.
//
// The ticket is the whole credential, so the session it mints has no
// user and lives SessionTTL, with one exception (ADR 0110 §1 item 4):
// when the request ALSO carries a valid signed-in session whose user
// owns this seat, the redemption is the same thing as POST
// /me/games/{id}/session, and gets the same session — the user, and
// the expiry of the session it came from. A signed-in session for
// anyone else changes nothing: copying a seat's Discord fields never
// makes the holder that person.
func redeemSeatReclaim(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	var body reclaimRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}

	meta, seat, err := c.Lobby.RedeemReclaim(id, body.Ticket)
	if err != nil {
		return err
	}

	p := auth.Principal{
		Role:              auth.RolePlayer,
		GameID:            meta.ID,
		PlayerID:          seat.PlayerID,
		Name:              seat.Name,
		DiscordID:         seat.DiscordID,
		DiscordGlobalName: seat.DisplayName,
		DiscordAvatarHash: seat.DiscordAvatarHash,
	}
	var source *auth.Principal
	if sp, ok := optionalSession(c, r); ok && isSignedInPerson(sp) && seat.UserID == sp.UserID.String() {
		source = &sp
		p.UserID = sp.UserID
		if sp.DiscordID != "" && sp.DiscordID == seat.DiscordID {
			p.DiscordUsername = sp.DiscordUsername
		}
	}
	tok, issued, err := issueFor(r.Context(), c, p, source)
	if err != nil {
		return err
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)

	// A reclaimed seat gets a session, not the table's secrets: the
	// holder proved they own one seat, not that they are the host.
	meta.InviteToken = ""
	meta.SpectatorInvite = ""
	return writeJSON(w, http.StatusOK, sessionResponse{
		Token:     tok,
		ExpiresAt: issued.ExpiresAt,
		Principal: issued,
		Game:      &meta,
		PlayerID:  seat.PlayerID,
	})
}

// rotateInviteRequest is the body of POST /games/{id}/invites/rotate.
type rotateInviteRequest struct {
	Kind string `json:"kind"` // "player" | "spectator"
}

// rotateInviteResponse hands back the freshly-minted plaintext once —
// the same "shown here and nowhere else" rule Create and
// mintSeatReclaim follow. `kind` echoes the request so the client
// doesn't have to remember which button it pressed.
type rotateInviteResponse struct {
	Kind  string `json:"kind"`
	Token string `json:"token"`
}

// rotateInvite (the game's creator or the admin — CanRotateInvites,
// #1098) revokes a game's current invite of one kind and mints its
// replacement in one move: Lobby.RotateInvite. It exists because only
// the process that minted a game can show its invite plaintext (ADR
// 0051 decision 4), so a link lost to a restart could never be
// recovered before this route — the table just sat there with an
// invite nobody could read or reissue. The OLD link of that kind
// stops working the instant this returns; the other kind is
// untouched.
func rotateInvite(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	var body rotateInviteRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	if !CanRotateInvites(p, meta, c.isAdmin(p)) {
		return ErrNotInviteManager
	}
	newToken, _, err := c.Lobby.RotateInvite(id, InviteKind(body.Kind))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, rotateInviteResponse{Kind: body.Kind, Token: newToken})
}

// gameCreatorResponse is the body of GET /games/{id}/creator.
type gameCreatorResponse struct {
	IsCreator bool `json:"is_creator"`
}

// gameCreator (admin-only) answers the Discord bot's /c2-end host
// check (#1098): does the Discord user named by ?discord_id=<snowflake>
// match this game's creator. It never says who the creator actually
// is — only whether ONE named snowflake is a match — so an admin
// caller that guesses wrong learns nothing, and nobody who isn't
// already an admin can call this at all.
//
// A game with no creator (games.created_by NULL: admin-created, or
// restored from a pre-ADR-0051 file import) always answers false, for
// every discord_id — there is nothing to match, so the bot's own
// allowlists stay the only route for those games. An unknown
// discord_id (no linked identities row — including every deployment
// with no user database, users.NoStore) answers false the same way
// rather than erroring, for the same "never fail open, never fail
// closed with a 500" reason the two allowlists already follow.
func gameCreator(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	discordID := strings.TrimSpace(r.URL.Query().Get("discord_id"))
	if discordID == "" {
		return httpError(http.StatusBadRequest, "discord_id is required")
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	if meta.CreatedBy == uuid.Nil {
		return writeJSON(w, http.StatusOK, gameCreatorResponse{})
	}
	userID, err := c.userStore().UserIDForDiscord(r.Context(), discordID)
	if err != nil {
		if errors.Is(err, users.ErrNotFound) {
			return writeJSON(w, http.StatusOK, gameCreatorResponse{})
		}
		return err
	}
	return writeJSON(w, http.StatusOK, gameCreatorResponse{IsCreator: userID == meta.CreatedBy})
}

// autoTapPreview is the S15 sub-PR 4 read-only auto-tap endpoint.
// The client polls it just before firing cast_spell with
// `auto_tap: true` so the cast modal can show which permanents
// will tap before the user confirms. Read-only — no game state
// mutates. Auth: any seated player (or admin / spectator) at this
// game; the caller's own player ID is read from query params and
// validated against their session principal.
//
// #696: the preview PRICES THE ANNOUNCEMENT, not the card. Every
// query param below that the cast payload carries is passed straight
// into game.CastSpellParams and handed to g.PriceCast, the engine's
// one cast pricer — so a flashback, escape, overload, kicked,
// back-face or granted exile cast is previewed at the price CastSpell
// will charge for it. The endpoint used to parse `card.ManaCost` and
// re-apply the commander tax and the cost modifiers itself, which
// knew nothing about any of those and disabled "Auto-tap & cast" on
// casts that would have gone through.
//
// Query params:
//
//	?card=<instance-uuid>     — required. The card the caller plans
//	                            to cast.
//	?from_zone=<zone>         — optional. The zone the cast comes out
//	                            of: "hand" (the default), "command",
//	                            "graveyard", "exile" or "library".
//	                            Must match the cast_spell payload the
//	                            confirm button will send, because the
//	                            zone decides the commander tax, which
//	                            cost modifiers see the cast, and which
//	                            granted permission prices it.
//	?alternative_cost=<key>   — optional. The CR 118.9 cost the cast
//	                            claims ("flashback", "overload",
//	                            "evoke"). Empty means the printed
//	                            cost. A key the card does not offer
//	                            from that zone is a 400, the same
//	                            refusal the cast gets.
//	?optional_costs=<i>,<i>   — optional. Positions in the card's
//	                            optional additional costs (ADR 0073),
//	                            repeated once per payment for a
//	                            multikicker, so the preview prices the
//	                            kicked cast the caster is announcing.
//	?optional_best=1          — optional (#7760). Also answer
//	                            `optional_best`: for each optional
//	                            cost with a mana part, the largest
//	                            number of payments of it the
//	                            auto-tapper can fund with the other
//	                            announced choices held. The cost
//	                            picker's hint; cast branch only.
//	?cost_branch=<i>          — optional (ADR 0100 §2). The branch of
//	                            an either/or additional cost being
//	                            paid; its mana ("pay {5}") joins the
//	                            total. Omitted, the quote carries no
//	                            branch mana.
//	?tap_ids=<uuid>,<uuid>... — optional. Permanents being tapped for
//	                            convoke or waterbend. They pay part of
//	                            the cost, so the plan must not also
//	                            tap them for mana.
//	?sacrifice_ids=<uuid>,...  — optional (#1242). Permanents the
//	?discard_ids=<uuid>,...      cast names to its additional cost's
//	                            sacrifice and discard. They do not
//	                            change the price; the plan must not
//	                            also spend them on mana (a named
//	                            Eldrazi Spawn, a named Spirit Guide).
//	?delve_ids=<uuid>,...     — optional (ADR 0100). Graveyard cards
//	                            exiled to delve. Each pays {1} of the
//	                            generic, so the plan covers the rest.
//	                            The response's `delve_budget` is how
//	                            many the announcement may name.
//	?face=<int>              — optional. The printed face being cast
//	                            (ADR 0034). A modal DFC's back face
//	                            has its own mana cost.
//	?fuse=1                   — optional (tap53). A fused cast of a
//	                            split card with fuse (ADR 0103): both
//	                            halves' costs, as cast_spell's
//	                            `fuse: true` pays them (CR 702.102c).
//	?x=<int>                  — optional. Caller-supplied X value
//	                            for spells with {X} in their cost.
//	                            Defaults to 0.
//	?ability=<int>            — optional. Price the card's CR 602
//	                            activated ability at this index
//	                            instead of its printed cast cost,
//	                            so the X picker an {X} ability opens
//	                            reads the ability's own price
//	                            (Helm of Obedience's "{X}", not the
//	                            "{4}" in the card's corner). Every
//	                            cast-shaped param above is ignored on
//	                            this branch — an ability is not a cast
//	                            (tap_ids, sacrifice_ids and discard_ids
//	                            are read, as the activation's own).
//	                            Priced as ActivateCatalogAbility
//	                            charges it (#1405): board modifiers
//	                            and the ability's own clause.
//	?targets=<kind>:<uuid>,…  — optional, with ?ability= only (#1405).
//	                            The announced targets, kind `card` or
//	                            `player`, so a target-keyed price
//	                            (Dragonfire Blade's "{1} less for each
//	                            color of the creature it targets") is
//	                            previewed at the target's price.
//	                            Omitted, the no-target price.
//	?tap_ids= ?sacrifice_ids= — with ?ability= (#1422), optional.
//	?discard_ids= ?exile_ids=    The permanents and cards the
//	?waterbend_ids=              activation names to its TapOthers,
//	                            sacrifice, discard, exile-cards and
//	                            waterbend components, as the
//	                            activate_ability payload names them.
//	                            The plan never spends them, nor the
//	                            source when the cost taps or
//	                            sacrifices it (the set
//	                            ActivateCatalogAbility excludes);
//	                            each waterbend tap also pays {1}.
//	?exclude=<uuid>,<uuid>... — optional. Comma-separated lock-tap
//	                            permanent IDs the auto-tapper must
//	                            NOT consider; lets the client
//	                            reserve sources for later casts.
//
// Response:
//
//	{
//	  "ok": true,
//	  "plan": ["<uuid>", "<uuid>", ...],
//	  "sources": [      // #1285: plan, described, same order
//	    {"card_id": "<uuid>", "name": "Mountain", "zone": "battlefield", "tap": true},
//	    {"card_id": "<uuid>", "name": "Gold", "zone": "battlefield", "sacrifice": true},
//	    {"card_id": "<uuid>", "name": "Simian Spirit Guide", "zone": "hand", "exile": true}
//	  ],
//	  "missing": null,  // or ["{R}", "{1}"] when ok is false
//	  "cost": "{2}"     // the cost string this cast PAYS
//	}
//
// Errors: 400 on missing/malformed query params; 403 on a
// non-admin caller asking for someone else's preview; 404 when
// the game / card doesn't exist.
func autoTapPreview(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	// The preview is priced for the caller's own seat at this table, so
	// it needs one: there is no admin bypass. The shared token has no
	// seat, and an allowlisted admin's seat is at their own table.
	if p.Role == auth.RoleSpectator || p.PlayerID == uuid.Nil {
		return httpError(http.StatusForbidden, "spectators have no auto-tap preview")
	}
	if p.GameID != id {
		return httpError(http.StatusForbidden, "not a seat in this game")
	}
	cardIDStr := r.URL.Query().Get("card")
	if cardIDStr == "" {
		return httpError(http.StatusBadRequest, "card query param is required")
	}
	cardID, err := uuid.Parse(cardIDStr)
	if err != nil {
		return httpError(http.StatusBadRequest, "card is not a valid UUID")
	}
	xValue := 0
	if xs := r.URL.Query().Get("x"); xs != "" {
		// #3895: bounded as the cast and the activation bound it.
		v, err := strconv.Atoi(xs)
		if err != nil || v < 0 || v > game.MaxAnnouncedX {
			return httpError(http.StatusBadRequest, fmt.Sprintf("x must be an integer from 0 to %d", game.MaxAnnouncedX))
		}
		xValue = v
	}
	// #916: ?phyrexian=<n> is the announce-time claim the cost
	// prompt is collecting — how many of the cost's Phyrexian
	// symbols are being paid with 2 life each (CR 107.4f). The
	// preview plans the MANA HALF ONLY, exactly as the engine's
	// auto-tapper does, so the stepper's readout answers "what will
	// this still cost me in mana" rather than tapping a land for a
	// pip the player just said they would pay with life.
	phyrexian := 0
	if ps := r.URL.Query().Get("phyrexian"); ps != "" {
		v, err := strconv.Atoi(ps)
		if err != nil || v < 0 {
			return httpError(http.StatusBadRequest, "phyrexian must be a non-negative integer")
		}
		phyrexian = v
	}
	// #7578: ?x_best=1 asks for the largest X the auto-tapper can pay
	// for, the X picker's opening number. Asked for once per picker, not
	// on every X change, since it plans the payment once per X.
	wantXBest := false
	if xb := r.URL.Query().Get("x_best"); xb != "" {
		v, err := strconv.ParseBool(xb)
		if err != nil {
			return httpError(http.StatusBadRequest, "x_best must be a boolean")
		}
		wantXBest = v
	}
	// #7760: ?optional_best=1 asks, for each optional additional cost
	// with a mana part, how many times the auto-tapper can pay it with
	// the other announced choices held: the cost picker's hint. Cast
	// branch only; it plans the cast once per count.
	wantOptionalBest := false
	if ob := r.URL.Query().Get("optional_best"); ob != "" {
		v, err := strconv.ParseBool(ob)
		if err != nil {
			return httpError(http.StatusBadRequest, "optional_best must be a boolean")
		}
		wantOptionalBest = v
	}
	locked, err := uuidListParam(r.URL.Query().Get("exclude"), "exclude")
	if err != nil {
		return err
	}
	excluded := make(map[uuid.UUID]bool, len(locked))
	for _, eid := range locked {
		excluded[eid] = true
	}
	g, err := c.Lobby.LookupGame(id)
	if err != nil {
		return httpError(http.StatusNotFound, err.Error())
	}
	if g == nil {
		return httpError(http.StatusNotFound, "game not found")
	}
	// Look the card up via the game's effect-API surface so the
	// preview consumes the same ManaCost the cost validator
	// would. The ParseCost gate already accepts an empty
	// ManaCost as costless, so a not-found-card path returns a
	// clean 404 rather than a misleading "ok with empty plan."
	card, ok := g.LookupCardForEffect(cardID)
	if !ok {
		// #3955: the caller's OWN card outside the game, which the index
		// does not reach (CR 400.11c) and which a Wish play is previewed
		// for. Read-only, and only the caller's own: another seat's
		// container is a 404, as an unknown card is.
		if oc, found := g.LookupOutsideCardForEffect(cardID); found && oc.Owner == p.PlayerID {
			card, ok = oc, true
		}
	}
	if !ok {
		return httpError(http.StatusNotFound, "card not found in game")
	}
	// ?ability=<index> asks about a CR 602 activated ability's mana
	// component instead of the card's printed cost. The X picker
	// opens for an ability exactly as it does for a spell, and
	// without this it would price Helm of Obedience's "{X}" against
	// the {4} printed in the corner — a live readout that is wrong
	// in both directions is worse than none.
	//
	// #1405: priced by g.PriceActivation, which calls the function
	// ActivateCatalogAbility pays (AbilityManaCostForTargetsForEffect)
	// — the board's activation modifiers (#1184, Boom Scholar), the
	// ability's own clause (#1296, the channel lands) and, when the
	// request names them, the target-dependent price (Dragonfire
	// Blade). No commander tax: an ability is not a cast. This branch
	// used to parse the printed cost itself, on the claim that the
	// engine applied no modifier to an ability — untrue since #1184.
	if as := r.URL.Query().Get("ability"); as != "" {
		idx, err := strconv.Atoi(as)
		if err != nil || idx < 0 {
			return httpError(http.StatusBadRequest, "ability must be a non-negative integer")
		}
		// ?targets= is optional. The X and Phyrexian pickers open
		// before targeting (CR 601.2b before 601.2c), so they send
		// none and read the no-target price — for a target-keyed
		// reduction, the printed cost, which is what the activation
		// charges when it names no target.
		targets, err := previewTargetsParam(r.URL.Query().Get("targets"))
		if err != nil {
			return err
		}
		params, err := abilityParamsFromPreviewQuery(r, xValue)
		if err != nil {
			return err
		}
		price, err := g.PriceActivation(p.PlayerID, cardID, idx, targets)
		switch {
		case errors.Is(err, game.ErrCardNotFound):
			return httpError(http.StatusNotFound, "card not found in game")
		case errors.Is(err, game.ErrInvalidParam):
			return httpError(http.StatusNotFound, "ability index out of range")
		case err != nil:
			return httpError(http.StatusBadRequest, "this activation cannot be priced: "+err.Error())
		}
		// #1422: what the activation has already SPENT is not the
		// plan's to spend again — the source itself when the cost
		// taps or sacrifices it, the permanents and cards named to
		// its other components, and the waterbend taps. The same
		// function ActivateCatalogAbility excludes with, so the preview
		// can no longer plan a Castle Vantress's own {T} for the
		// {2}{U}{U} of "{2}{U}{U}, {T}: Scry 2".
		for eid := range game.ActivationAutoTapExclusions(cardID, price.Ability.Cost, params) {
			excluded[eid] = true
		}
		// #1422, CR 701.67a: each waterbend tap pays {1} instead of
		// mana — subtracted after pricing and before the Phyrexian
		// strike, the activation's own order, by the activation's own
		// function.
		total := game.WaterbendReduced(price.Total, xValue, len(params.WaterbendIDs))
		// #7847: the row's own context, as the activation pays under it.
		// ManaSpendForAbilityRow also answers S11-08's "activate abilities
		// that have reminder text" for the row being previewed.
		_, rowOrigins := game.ActivatedAbilitiesWithOrigins(price.Source)
		spend := game.ManaSpendForAbilityRow(price.Source, rowOrigins.At(idx))
		spend.PowerUp = price.Ability.PowerUp
		spend.Equip = price.Ability.Equip
		spend.ClassLevel = price.Ability.ClassLevel
		spend.CostHasX = price.Ability.Cost.XSlots() > 0
		spend.CostHasC = game.CostStringHasColorless(price.Ability.Cost.Mana)
		// #8166: the card cycling or ninjutsu moves is not held.
		spend = spend.WithSourceLeaving(price.Ability, price.Zone)
		cost, phyrexianLife := costAsPaidForPreview(g, p.PlayerID, total, xValue, spend, phyrexian, nil)
		// #8676: the life this activation pays after its mana (its "Pay
		// N life" at this X, and the Phyrexian life claimed) comes off
		// the plan's pain budget, as ActivateCatalogAbility's auto-tap
		// plans it (#7937), so the preview never lists a City of Brass
		// the click then refuses.
		lifeOwed := g.ActivationLifeOwed(p.PlayerID, cardID, price.Ability.Cost, xValue)
		spend = spend.WithLifeOwed(lifeOwed + phyrexianLife)
		// #1212: no source wish for an ability. "If mana from a
		// Treasure was spent to activate this ability" (Forsworn
		// Paladin, Jetmir's Fixer) is real printed text and is
		// declared out of scope there — the record will carry the
		// kinds, nothing reads them off an activation yet, and the
		// catalog declaration is per CARD rather than per ability.
		//
		var xBest *int
		if wantXBest {
			// #8888: the scan takes the waterbend taps off at each X, so it
			// is given the cost before them, which still has its {X}.
			beforeTaps, _ := costAsPaidForPreview(g, p.PlayerID, price.Total, xValue, spend, phyrexian, nil)
			if best, found := g.AutoTapLargestX(p.PlayerID, beforeTaps, spend, excluded, 0, -1, len(params.WaterbendIDs)); found {
				xBest = &best
			}
		}
		// `cost` stays the printed string, as on the cast branch: the
		// modifiers are generic, and plan / missing carry the total.
		return writeAutoTapPreview(g, p.PlayerID, cost, xValue, excluded,
			price.Ability.Cost.Mana, spend, 0, 0, 0, lifeOwed, nil, nil, xBest, nil, w)
	}
	// #696: the whole of the cast's price, from the engine's one
	// pricer. The alternative cost claimed at announce, a granted
	// permission's flat override (airbend's {2}, cascade's {0}), the
	// "spend mana as though any colour" fold, the commander tax, the
	// mana half of the announced optional costs, the board's cost
	// modifiers and the convoke/waterbend subtraction all land in one
	// call, priced for the face and the source zone the cast will
	// actually name.
	//
	// ADR 0048 addendum §15: the modifier pass inside it also applies
	// the card's own self modifiers (affinity, Ghalta). A query with no
	// targets prices with none: a per-target surcharge (Fireball,
	// strive) reads as the one-target price, which is what the X picker
	// shows alongside the printed clause (CardView.target_cost_notes).
	// The cast retry sends the payload's targets and modes (tap50,
	// #8213), so it is priced at the cast its button sends.
	params, err := castParamsFromPreviewQuery(r, xValue)
	if err != nil {
		return err
	}
	// #1242: and what the announcement has already SPENT is not the
	// plan's to spend again — the convoke / waterbend taps, and the
	// cards and permanents named to the additional cost. The same
	// list CastSpell's auto-tap excludes (game.CastAutoTapExclusions),
	// so the preview shows the payment the cast will make: without it
	// a preview could crack the very Eldrazi Spawn the cast offers to
	// Village Rites and read "ok" for a cast the engine then refuses.
	//
	// ADR 0135 §4: a permanent named to a sacrifice cost may still tap
	// for mana first, so the merge keeps that entry's meaning.
	game.MergeAutoTapExclusions(excluded, g.CastAutoTapExclusionsFor(p.PlayerID, card, params))
	price, err := g.PriceCast(p.PlayerID, card, params)
	if err != nil {
		return httpError(http.StatusBadRequest, "this cast cannot be priced: "+err.Error())
	}
	// price.Card, not `card`: the face the cast announces is
	// materialised by the pricer, and the spend context is read off
	// the card type, which a modal DFC's two faces need not share
	// (ADR 0034).
	spend := game.ManaSpendForCastParams(price.Card, params).PaidBy(p.PlayerID)
	cost, phyrexianLife := costAsPaidForPreview(g, p.PlayerID, price.Total, xValue, spend, phyrexian, excluded)
	// #8676: and the life the cast pays besides its mana (a "pay X
	// life", an alternative or optional cost's life, a commander tax
	// paid in life, a target's life tax, the Phyrexian life claimed)
	// comes off the plan's pain budget, as CastSpell's auto-tap plans it
	// (tap71, #8664), read by the function castSpellLocked charges with.
	lifeOwed := g.CastLifeOwed(p.PlayerID, card, params)
	spend = spend.WithLifeOwed(lifeOwed + phyrexianLife)
	// The cost string reported back is the one this cast PAYS, not
	// the one in the card's corner — a flashed-back Think Twice reads
	// "{2}{U}" and an airbent permanent reads "{2}". The commander tax
	// and the cost modifiers are not folded into the string (they are
	// generic and the string is Scryfall notation); `plan` and
	// `missing` are the authority on the total, and they are priced
	// with both.
	// #1212: the spell's own source wish, so the plan this preview
	// hands the client is the plan the engine's own auto-tapper would
	// have made. The preview's plan is what the client actually taps;
	// without this a Hired Hexblade previewed and tapped through the
	// UI would be paid off a Sol Ring and draw nothing, while the
	// same cast with AutoTap set would be paid off the Treasure and
	// draw. Two routes, one answer.
	// ADR 0100 §4: the delve budget for the announcement as it stands
	// — CastPrice.DelveBudget, the one number the validator refuses a
	// longer delve_ids list against — so the client's picker is capped
	// by the server and never works a budget out of a mana string.
	// #2581: the spell's printed X ceiling, read now for this caster —
	// the count CastSpell refuses above — so the picker stops at it.
	var xMax *int
	if ceiling, ok := g.SpellXCeilingForCast(p.PlayerID, card, params); ok {
		xMax = &ceiling
	}
	prefer := game.WantedManaSourcesFor(price.Card)
	var xBest *int
	if wantXBest {
		ceiling := -1
		if xMax != nil {
			ceiling = *xMax
		}
		best, found := 0, false
		if cost.XSlots > 0 {
			best, found = g.AutoTapLargestX(p.PlayerID, cost, spend, excluded, prefer, ceiling, 0)
		} else {
			// #8888: convoke, improvise, waterbend and delve have folded
			// {X} into the generic, so the cast is priced again at each X.
			best, found = g.AutoTapLargestCastX(p.PlayerID, card, params, excluded, phyrexian, ceiling)
		}
		if found {
			xBest = &best
		}
	}
	var optionalBest []optionalBestView
	if wantOptionalBest {
		optionalBest = optionalBestViews(g.AutoTapLargestOptionalPayments(p.PlayerID, card, params, excluded, phyrexian))
	}
	var taps *game.CastTapShape
	if shape, ok := g.CastTapShapeFor(p.PlayerID, price.Card, params); ok {
		taps = &shape
	}
	return writeAutoTapPreview(g, p.PlayerID, cost, xValue, excluded,
		price.Paid, spend, prefer, price.DelveBudget, price.LoyaltyBudget, lifeOwed, taps, xMax, xBest, optionalBest, w)
}

// optionalBestView is one optional cost's entry in the auto-tap
// preview's `optional_best` (#7760): the cost's index in the card's
// optional_costs and the largest number of payments of it the
// auto-tapper can fund.
type optionalBestView struct {
	Index int `json:"index"`
	Best  int `json:"best"`
}

// optionalBestViews is the map game.AutoTapLargestOptionalPayments
// answers, as a list in index order.
func optionalBestViews(best map[int]int) []optionalBestView {
	out := make([]optionalBestView, 0, len(best))
	for i := 0; len(out) < len(best); i++ {
		if n, ok := best[i]; ok {
			out = append(out, optionalBestView{Index: i, Best: n})
		}
	}
	return out
}

// castParamsFromPreviewQuery reads the announce-time half of the cast
// off the preview's query string (#696). Everything here changes the
// PRICE, which is why the endpoint takes it at all: the same values
// the client will put in the cast_spell payload it is previewing.
//
// Malformed input is a 400 rather than a silent default, for the
// reason the endpoint exists — a preview that quietly priced a
// different cast from the one the button will send is worse than no
// preview.
func castParamsFromPreviewQuery(r *http.Request, xValue int) (game.CastSpellParams, error) {
	q := r.URL.Query()
	params := game.CastSpellParams{
		FromZone:        q.Get("from_zone"),
		AlternativeCost: q.Get("alternative_cost"),
		XValue:          xValue,
	}
	if fs := q.Get("face"); fs != "" {
		v, err := strconv.Atoi(fs)
		if err != nil || v < 0 {
			return params, httpError(http.StatusBadRequest, "face must be a non-negative integer")
		}
		params.Face = v
	}
	// tap53 (#8344): a FUSED cast of a split card (CR 702.102a, ADR
	// 0103) pays both halves' costs (CR 702.102c). Without it the
	// preview priced the left half alone and planned a payment one half
	// short of the cast its button sends.
	if fs := q.Get("fuse"); fs != "" {
		v, err := strconv.ParseBool(fs)
		if err != nil {
			return params, httpError(http.StatusBadRequest, "fuse must be a boolean")
		}
		params.Fuse = v
	}
	if os := q.Get("optional_costs"); os != "" {
		for _, raw := range strings.Split(os, ",") {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			v, err := strconv.Atoi(raw)
			if err != nil || v < 0 {
				return params, httpError(http.StatusBadRequest, "optional_costs must be a comma-separated list of non-negative integers")
			}
			params.OptionalCosts = append(params.OptionalCosts, v)
		}
	}
	// tap50 (#8213): the modes and targets the cast announces, for the
	// "Auto-tap & cast" retry, which replays a whole cast_spell payload.
	// Escalate's and Spree's mana is per mode (game.AddModeCostMana),
	// strive's per target, and #7926 taps a targeted mana creature last.
	// The X and Phyrexian pickers open before modes and targeting and
	// send neither, so they still read the no-mode, one-target price.
	if ms := q.Get("modes"); ms != "" {
		for _, raw := range strings.Split(ms, ",") {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			v, err := strconv.Atoi(raw)
			if err != nil || v < 0 {
				return params, httpError(http.StatusBadRequest, "modes must be a comma-separated list of non-negative integers")
			}
			params.Modes = append(params.Modes, v)
		}
	}
	targets, err := previewTargetsParam(q.Get("targets"))
	if err != nil {
		return params, err
	}
	params.Targets = targets
	// ADR 0100 §2: the either/or branch being paid. Its mana joins the
	// total, so Lightning Axe previews at {R} with the discard branch
	// and at {5}{R} with the mana one.
	if cb := q.Get("cost_branch"); cb != "" {
		v, err := strconv.Atoi(cb)
		if err != nil || v < 0 {
			return params, httpError(http.StatusBadRequest, "cost_branch must be a non-negative integer")
		}
		params.CostBranch = &v
	}
	// ADR 0202: the cards revealed to splice onto the spell. Each one's
	// splice cost joins the total at CR 601.2f.
	splices, err := uuidListParam(q.Get("splices"), "splices")
	if err != nil {
		return params, err
	}
	params.Splices = splices
	// #4159: and what those cards' non-mana costs spend. They do not
	// change the price; they change what the auto-tapper may spend on
	// it, as in CastAutoTapExclusions.
	if params.SplicePayments, err = actions.ParseSplicePayments(q.Get("splice_payments")); err != nil {
		return params, httpError(http.StatusBadRequest, err.Error())
	}
	// S82 GAP12 (#6479): the loyalty spent as mana of any colour, which
	// pays part of the price before the auto-tapper plans the rest.
	if params.LoyaltyPayments, err = actions.ParseLoyaltyPayments(q.Get("loyalty_payments")); err != nil {
		return params, httpError(http.StatusBadRequest, err.Error())
	}
	ids, err := uuidListParam(q.Get("tap_ids"), "tap_ids")
	if err != nil {
		return params, err
	}
	params.TapIDs = ids
	// #1242: the additional cost's named payments. They do not change
	// the price; they change what the auto-tapper may spend on it.
	if params.SacrificeIDs, err = uuidListParam(q.Get("sacrifice_ids"), "sacrifice_ids"); err != nil {
		return params, err
	}
	if params.DiscardIDs, err = uuidListParam(q.Get("discard_ids"), "discard_ids"); err != nil {
		return params, err
	}
	// #1703: teamwork's taps and the blighted creature, for the same
	// reason — a creature tapped for teamwork cannot also tap for mana.
	if params.TeamworkIDs, err = uuidListParam(q.Get("teamwork_ids"), "teamwork_ids"); err != nil {
		return params, err
	}
	if params.BlightIDs, err = uuidListParam(q.Get("blight_ids"), "blight_ids"); err != nil {
		return params, err
	}
	// #5688: and the two creatures tapped for conspire.
	if params.ConspireIDs, err = uuidListParam(q.Get("conspire_ids"), "conspire_ids"); err != nil {
		return params, err
	}
	// #3402: and the permanents an exile-a-permanent cost takes.
	if params.ExilePermanentIDs, err = uuidListParam(q.Get("exile_permanent_ids"), "exile_permanent_ids"); err != nil {
		return params, err
	}
	// S9-12: and the colour a chosen-colour reduction takes off (Lona),
	// which changes the price.
	if params.ReductionColor = q.Get("reduction_color"); !game.ValidReductionColor(params.ReductionColor) {
		return params, httpError(http.StatusBadRequest, "reduction_color must be W, U, B, R or G")
	}
	// #5247: and the permanents a return-a-permanent cost returns. A land
	// named there may still tap for mana first (CastAutoTapExclusions).
	if params.ReturnIDs, err = uuidListParam(q.Get("return_ids"), "return_ids"); err != nil {
		return params, err
	}
	// #3175: and the hand cards a hand-exile cost takes. Their count
	// changes the PRICE (March of Swirling Mist's "{2} less for each").
	if params.ExileFromHandIDs, err = uuidListParam(q.Get("exile_from_hand_ids"), "exile_from_hand_ids"); err != nil {
		return params, err
	}
	// ADR 0135 §4: the alternative cost's named payment. An emerge
	// creature changes the PRICE (its mana value comes off), and every
	// payment changes what the auto-tapper may spend: a creature named to
	// a sacrifice may still tap for mana first, nothing else named may.
	if params.AltCostIDs, err = uuidListParam(q.Get("alt_cost_ids"), "alt_cost_ids"); err != nil {
		return params, err
	}
	// ADR 0100: the graveyard cards named to delve. They DO change the
	// price — each pays {1} of the generic — so the preview plans the
	// taps for what is left.
	if params.DelveIDs, err = uuidListParam(q.Get("delve_ids"), "delve_ids"); err != nil {
		return params, err
	}
	return params, nil
}

// abilityParamsFromPreviewQuery reads the ?ability= branch's named
// cost payments off the query string (#1422), under the field names
// the activate_ability payload uses for them. None changes the price
// except waterbend_ids, which pays {1} per tap; all of them change
// what the auto-tapper may spend on the mana half, exactly as they do
// in ActivateCatalogAbility.
func abilityParamsFromPreviewQuery(r *http.Request, xValue int) (game.ActivateAbilityParams, error) {
	q := r.URL.Query()
	params := game.ActivateAbilityParams{XValue: xValue}
	for _, f := range []struct {
		name string
		dst  *[]uuid.UUID
	}{
		{"tap_ids", &params.TapIDs},
		{"sacrifice_ids", &params.SacrificeIDs},
		{"discard_ids", &params.DiscardIDs},
		{"exile_ids", &params.ExileIDs},
		{"waterbend_ids", &params.WaterbendIDs},
	} {
		ids, err := uuidListParam(q.Get(f.name), f.name)
		if err != nil {
			return params, err
		}
		*f.dst = ids
	}
	return params, nil
}

// uuidListParam parses a comma-separated UUID query param, naming
// itself in the 400 so the caller can tell which list was malformed.
func uuidListParam(raw, name string) ([]uuid.UUID, error) {
	if raw == "" {
		return nil, nil
	}
	var out []uuid.UUID
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, httpError(http.StatusBadRequest, name+" must be a comma-separated UUID list")
		}
		out = append(out, id)
	}
	return out, nil
}

// previewTargetsParam parses the activation preview's ?targets= list
// (#1405): comma-separated `<kind>:<uuid>` entries, kind `card` or
// `player` — the two kinds a target-reading cost can look at. A
// TargetRef's Slot and Mode are not carried: no cost modifier reads
// them, and the preview asks only for the price.
func previewTargetsParam(raw string) ([]game.TargetRef, error) {
	if raw == "" {
		return nil, nil
	}
	const malformed = "targets must be a comma-separated list of card:<uuid> or player:<uuid>"
	var out []game.TargetRef
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		kind, idStr, ok := strings.Cut(entry, ":")
		ref := game.TargetRef{Kind: game.TargetRefKind(kind)}
		if !ok || (ref.Kind != game.TargetCard && ref.Kind != game.TargetPlayer) {
			return nil, httpError(http.StatusBadRequest, malformed)
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			return nil, httpError(http.StatusBadRequest, malformed)
		}
		ref.ID = id
		out = append(out, ref)
	}
	return out, nil
}

// costAsPaidForPreview is the cost the preview plans: with the cost's
// own "spend only <colour> mana" clause folded for the previewed X and
// widened under the player's "spend mana as though it were mana of any
// color" grant (#1600, game.CostAsPaidBy — the reading every engine
// payment makes before its Phyrexian strike), then with the Phyrexian
// symbols the caller says they are paying with life removed, so the
// preview plans only the mana the announcement still owes (#916). The
// second result is the life those symbols cost, which the plan's pain
// budget leaves out (#8676).
//
// game.PhyrexianLifePlanOnBoardForEffect is the SAME strike the cast's
// auto-tap makes, reading the same pool and board (tap86, #9283), so the
// preview and the payment pick the same symbols. It clamps rather than rejects: the preview is advisory,
// and an over-claim is the announce gate's refusal to make
// (strikePhyrexianLifeLocked, CR 601.2b / CR 119.4), not a reason to
// answer a read-only question with a 400.
func costAsPaidForPreview(
	g *game.Game,
	playerID uuid.UUID,
	cost game.ParsedCost,
	xValue int,
	spend game.ManaSpendContext,
	claimed int,
	excluded map[uuid.UUID]bool,
) (game.ParsedCost, int) {
	// #2575: with the plan's exclusions, which a "no more than one mana
	// of each color" clause chooses its colours around.
	cost = g.CostAsPaidByExcluding(playerID, spend, cost, xValue, excluded)
	if claimed <= 0 {
		return cost, 0
	}
	if have := cost.PhyrexianSymbols(); claimed > have {
		claimed = have
	}
	seat := g.PlayerByIDForEffect(playerID)
	if seat == nil {
		return cost, 0
	}
	// tap86 (#9283): the strike the cast's auto-tap makes.
	return g.PhyrexianLifePlanOnBoardForEffect(playerID, cost, xValue, spend, claimed, excluded)
}

// writeAutoTapPreview renders the auto-tap preview body for an
// already-resolved cost. Shared by the cast branch and the
// activated-ability branch so the two can never disagree about the
// response shape.
func writeAutoTapPreview(
	g *game.Game,
	playerID uuid.UUID,
	cost game.ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	costStr string,
	spend game.ManaSpendContext,
	prefer game.ManaSourceKinds,
	delveBudget int,
	loyaltyBudget int,
	lifeOwed int,
	taps *game.CastTapShape,
	xMax *int,
	xBest *int,
	optionalBest []optionalBestView,
	w http.ResponseWriter,
) error {
	// ADR 0118 §1: the plan for what the floating pool is missing, the
	// same plan the auto-tapped payment makes. An empty plan with ok is
	// a pool that covers the cost on its own.
	plan, ok := g.AutoTapPlanToppingUp(playerID, cost, xValue, spend, excluded, prefer)
	// #1285: `sources` describes each planned source — where it is and
	// what paying with it costs — beside the bare `plan` ID list, which
	// is unchanged for every reader that only wanted the IDs. A plan
	// entry stopped meaning "an untapped permanent" twice over: #1228
	// can plan a Spirit Guide out of the HAND, and #1242 can crack a
	// Gold or an Eldrazi Spawn without tapping it. A client that looked
	// the IDs up on the battlefield showed the first as nothing at all.
	type source struct {
		CardID     string `json:"card_id"`
		Name       string `json:"name,omitempty"`
		Zone       string `json:"zone,omitempty"`
		Tap        bool   `json:"tap,omitempty"`
		Sacrifice  bool   `json:"sacrifice,omitempty"`
		ExileCards bool   `json:"exile,omitempty"`
		// #1621: a costless once-each-turn ability (Vivi Ornitier's
		// {0}) — nothing tapped, sacrificed or exiled, only this
		// turn's one use spent.
		OncePerTurn bool `json:"once_per_turn,omitempty"`
		// #2392: life the payment pays as part of the cost (Mana
		// Confluence), and damage its rider deals the player after the
		// mana (a painland's coloured half, Ancient Tomb), City of Brass's
		// tap trigger included, and a toll another permanent takes (tap96).
		Life   int `json:"life,omitempty"`
		Damage int `json:"damage,omitempty"`
		// ADR 0129 §5: energy the payment pays as part of the cost
		// (Aether Hub's "Pay {E}"), listed before the player confirms.
		Energy int `json:"energy,omitempty"`
	}
	type response struct {
		OK      bool     `json:"ok"`
		Plan    []string `json:"plan,omitempty"`
		Sources []source `json:"sources,omitempty"`
		Missing []string `json:"missing,omitempty"`
		Cost    string   `json:"cost"`
		// DelveBudget is how many graveyard cards the announcement may
		// exile to delve (ADR 0100 §4). Absent for a card with no delve
		// and on the ability branch.
		DelveBudget int `json:"delve_budget,omitempty"`
		// LoyaltyBudget is the most loyalty the announcement may spend
		// as mana of any colour (S82 GAP12, Ashiok, Genderfear). Absent
		// for a cast whose permission grants none and on the ability
		// branch.
		LoyaltyBudget int `json:"loyalty_budget,omitempty"`
		// LifeOwed is the life the announcement pays besides its mana and
		// its Phyrexian symbols (#9403): what the Phyrexian picker leaves
		// out of the life it may claim (CR 119.4).
		LifeOwed int `json:"life_owed,omitempty"`
		// Taps is what the permanents tapped for convoke or improvise may
		// pay of this announcement (#9407), whatever tap_ids it names.
		// Absent for every other cast and on the ability branch.
		Taps *game.CastTapShape `json:"taps,omitempty"`
		// XMax is the spell's printed "X can't be greater than
		// <count>", read now for the caster (#2581) — the largest X
		// the cast may announce. Absent for a card with no ceiling and
		// on the ability branch; present-and-0 means only X = 0.
		XMax *int `json:"x_max,omitempty"`
		// XBest is the largest X the auto-tapper can pay for from the
		// pool and the untapped sources, under XMax (#7578): the X
		// picker's opening number. Only when the request asks
		// (?x_best=1) and the cost has {X}, one a tapping keyword or
		// delve has folded into the generic included (#8888); absent
		// when even X = 0 cannot be paid.
		XBest *int `json:"x_best,omitempty"`
		// OptionalBest is, for each optional additional cost with a
		// mana part, the largest number of payments of it the
		// auto-tapper can fund with the other announced choices held
		// (#7760): the cost picker's hint. Only when the request asks
		// (?optional_best=1) on the cast branch; a cost is left out
		// when the cast can't be funded even without it.
		OptionalBest []optionalBestView `json:"optional_best,omitempty"`
	}
	body := response{OK: ok, Cost: costStr, DelveBudget: delveBudget, LoyaltyBudget: loyaltyBudget, LifeOwed: lifeOwed, Taps: taps, XMax: xMax, XBest: xBest, OptionalBest: optionalBest}
	if ok {
		body.Plan = make([]string, len(plan))
		body.Sources = make([]source, len(plan))
		for i, e := range plan {
			body.Plan[i] = e.CardID.String()
			body.Sources[i] = source{
				CardID:      e.CardID.String(),
				Name:        e.Name,
				Zone:        string(e.Zone),
				Tap:         e.Taps,
				Sacrifice:   e.Sacrifices,
				ExileCards:  e.Exiles,
				OncePerTurn: e.OncePerTurn,
				Life:        e.Life,
				Damage:      e.Damage,
				Energy:      e.Energy,
			}
		}
	} else {
		// On miss, surface the unpaid symbols so the client UI can
		// reuse the same "missing {R}{R}" copy the strict-mode
		// override toast renders.
		seat := g.PlayerByIDForEffect(playerID)
		if seat != nil {
			// #352: the breakdown is computed under the same spend
			// context the cast will pay under, so a pool of Ancient
			// Ziggurat mana does not report "missing nothing" for a
			// spell it cannot legally fund.
			body.Missing = seat.ManaPool.MissingFor(cost, xValue, spend)
		}
	}
	return writeJSON(w, http.StatusOK, body)
}

// downloadReplay streams the per-game JSONL replay log back to the
// caller. Each line is one protocol.SnapshotPayload (the same shape
// the WS layer broadcasts), in the order Apply produced them. A
// downstream consumer can deserialize line-by-line to reconstruct
// the full game timeline.
//
// The replay log on disk holds the UNFILTERED view — every seat's
// hand and full library order, for every snapshot. Access is
// therefore governed on two independent axes, WHEN and WHAT:
//
// WHEN. The log is live hidden information for as long as the game
// runs. Admins may download at any time; players and spectators
// bound to this game only once the game has ended (by then every
// snapshot is post-game history, not an in-progress scouting feed).
//
// WHAT. "The game is over" is not the same as "everyone may now read
// everyone's hidden information." Admins get the log verbatim — bug
// triage and the pinned bug-report replay need full fidelity. Every
// other caller gets it streamed through protocol.FilterReplayViewFor
// for their own seat: the filter ws.Hub puts every snapshot through
// before it broadcasts it, and stricter where the file doesn't say what
// is hidden (#7948). An unfiltered replay was the one way to
// obtain state the socket had deliberately withheld. After this, a
// replay can never show a viewer more than they legitimately saw at
// the table — and the WHEN gate above becomes defence in depth
// rather than the only thing standing between a seated player and
// the whole pod's hidden information.
//
// WHERE. The table need not be in memory: storedReplay applies the same
// rules to its rows, and refuses whatever they cannot vouch for (#9027).
func downloadReplay(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	admin := c.isAdmin(p)
	room := c.Lobby.RoomOf(id)
	if room == nil {
		// Not in memory: the same rules, read from the rows (#9027).
		viewerID, path, err := c.Lobby.storedReplay(id, p, admin)
		if err != nil {
			return err
		}
		return serveReplay(c, w, r, id, p, admin, viewerID, path)
	}
	viewerID := replayViewerID(p)
	if !admin && p.GameID != id {
		// A signed-in person whose session is bound elsewhere may still
		// download a game they sat at, seen from their own seat: the
		// Tables page's History offers Replay on every finished game
		// (ADR 0158 §1 item 3), as the seat's own session always could.
		meta, err := c.Lobby.Get(id)
		if err != nil {
			return httpError(http.StatusForbidden, "not a seat in this game")
		}
		seat, ok := seatOfUser(meta.Players, p.UserID)
		if !ok || seat.IsBot {
			return httpError(http.StatusForbidden, "not a seat in this game")
		}
		viewerID = seat.PlayerID.String()
	}
	if !admin && room.Game.CurrentState() != game.StateEnded {
		return httpError(http.StatusForbidden, "replay is available once the game has ended")
	}
	return serveReplay(c, w, r, id, p, admin, viewerID, room.ReplayPath())
}

// serveReplay answers a replay request that has been allowed: the file at
// path, verbatim for an admin and filtered for viewerID for anyone else. A
// HEAD gets the same status and no body, without reading the file through:
// the client asks one first, so it can say why a download won't come.
func serveReplay(c Config, w http.ResponseWriter, r *http.Request, id uuid.UUID, p auth.Principal, admin bool, viewerID, path string) error {
	if path == "" {
		return httpError(http.StatusServiceUnavailable, "replay log disabled (no dump dir)")
	}
	// Surface the file's existence cleanly: a brand-new game with no
	// Apply yet has no replay file. Returning 204 keeps the contract
	// "the route exists; there's just nothing to stream" without
	// 404-confusing the client.
	f, err := replayfile.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
		return httpError(http.StatusInternalServerError, "open replay: "+err.Error())
	}
	// ServeContent does NOT close its ReadSeeker, and it completes
	// before this handler returns — defer is the whole cleanup story.
	defer func() { _ = f.Close() }()
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set(
		"Content-Disposition",
		`attachment; filename="`+id.String()+`.jsonl"`,
	)
	if r.Method == http.MethodHead {
		return nil
	}
	if admin {
		logAdminAction(c.Log, "replay download", p, "game_id", id.String())
		// Verbatim. ServeContent is a zero-copy sendfile path and
		// brings Range support plus a Content-Length along with it —
		// worth keeping on the one path that doesn't transform.
		if plain := f.Plain(); plain != nil {
			http.ServeContent(w, r, id.String()+".jsonl", f.ModTime, plain)
			return nil
		}
		// A finished table's replay is stored compressed (#7511) and
		// sent as the JSONL it holds.
		w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
		if _, err := io.Copy(w, f); err != nil {
			logReplayWarning(c, "replay stream ended early", err, 0)
		}
		return nil
	}
	streamFilteredReplay(c, w, f, viewerID)
	return nil
}

// replayViewerID converts a principal into the viewerID string
// protocol.FilterViewFor expects. A seated player is their own UUID;
// anyone else is a spectator and gets protocol.SpectatorViewerID,
// public information only (#1588). The admin never reaches here: the
// admin's replay is streamed verbatim. The uuid.Nil coercion matters —
// Nil stringifies to the all-zero UUID, which matches no seat. Mirrors
// ws.viewerIDForFilter, which is unexported in that package.
func replayViewerID(p auth.Principal) string {
	if p.Role != auth.RolePlayer || p.PlayerID == uuid.Nil {
		return protocol.SpectatorViewerID
	}
	return p.PlayerID.String()
}

// streamFilteredReplay copies the JSONL replay from src to w, passing
// each snapshot's GameView through FilterReplayViewFor for the given viewer
// and preserving line order and Seq numbers.
//
// Decoding with json.Decoder rather than bufio.Scanner is deliberate:
// one record is an entire GameView and routinely exceeds Scanner's
// 64 KiB default token size, which would truncate the replay
// mid-stream and report no error at all. Encoder.Encode appends the
// newline, so the output is JSONL by construction.
//
// Errors after the first byte cannot become an HTTP status — the
// header is already committed — so a torn tail (a partial append from
// a crash) ends the stream cleanly, leaving the client a shorter but
// well-formed JSONL document rather than a corrupt one.
func streamFilteredReplay(c Config, w http.ResponseWriter, src io.Reader, viewerID string) {
	dec := json.NewDecoder(src)
	enc := json.NewEncoder(w)
	for n := 0; ; n++ {
		var payload protocol.SnapshotPayload
		if err := dec.Decode(&payload); err != nil {
			if !errors.Is(err, io.EOF) {
				logReplayWarning(c, "replay stream ended early", err, n)
			}
			return
		}
		payload.Game = protocol.FilterReplayViewFor(payload.Game, viewerID)
		if err := enc.Encode(payload); err != nil {
			// Client hung up mid-download. Nothing to report.
			return
		}
	}
}

func logReplayWarning(c Config, what string, err error, line int) {
	if c.Log == nil {
		return
	}
	c.Log.Warn("replay: "+what, "err", err, "line", line)
}

func startGame(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	// Require that the caller be either an admin or a seated player
	// in this game. Anyone else with a stray session cookie shouldn't
	// be able to yank a game to "active", and a spectator's session
	// carries this game's ID too.
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	if !c.isAdmin(p) && (p.GameID != id || p.Role != auth.RolePlayer || p.PlayerID == uuid.Nil) {
		return httpError(http.StatusForbidden, "not a seat in this game")
	}
	// ADR 0215 §3: {"without_held": true} is the host's confirm to start
	// a scheduled table without the people whose seats are still held.
	// The body is optional; a start with none is the plain one.
	var body startGameRequest
	if r.Body != nil && r.ContentLength != 0 {
		raw, rerr := io.ReadAll(io.LimitReader(r.Body, 1<<10))
		if rerr != nil {
			return httpError(http.StatusBadRequest, "unreadable body")
		}
		if strings.TrimSpace(string(raw)) != "" {
			if jerr := json.Unmarshal(raw, &body); jerr != nil {
				return httpError(http.StatusBadRequest, "invalid body: "+jerr.Error())
			}
		}
	}
	before, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	start := c.Lobby.Start
	if body.WithoutHeld {
		start = c.Lobby.StartWithoutHeld
	}
	meta, err := start(id)
	if err != nil {
		return err
	}
	// ADR 0110 §5 item 1: the layout is final when the table starts,
	// so that is when its owner's setup is remembered. Only on the
	// transition: a repeated start of a running table is a no-op.
	if before.State == string(game.StateLobby) && meta.State != string(game.StateLobby) {
		captureSetup(r.Context(), c, p, meta)
	}
	return writeJSON(w, http.StatusOK, meta)
}

// uploadDeckRequest is the request shape for POST /games/{id}/decks.
// Exactly one of Deck (a pre-built deck ID) and Source (a decklist)
// must be set; Format is optional and only narrows how Source is
// parsed when the caller can't match the file extension to a format
// string. The server echoes back a parsed + validated summary on
// success.
type uploadDeckRequest struct {
	// Format is one of "text", "moxfield", or empty (auto-detect
	// from the first non-whitespace byte: '{' → moxfield, else text).
	Format string `json:"format,omitempty"`
	// Source is the raw decklist payload. For "text" format, the
	// plain-text decklist. For "moxfield", the JSON export bytes.
	Source string `json:"source"`
	// Deck is a pre-built deck ID from GET /decks — the path for a
	// player who wants to play rather than to bring a list. Exactly
	// one of Deck and Source may be set.
	//
	// It is a field on THIS request and not a route of its own
	// because the deck it names is installed by the same
	// ParseText → Resolve → Validate → SetDeck pipeline a pasted
	// list is: internal/decks hands over decklist TEXT, not resolved
	// cards, precisely so there is one legality path in the server
	// and a pre-built deck cannot be legal by a rule an uploaded one
	// is not held to. POST /games/{id}/seats/bot has taken the same
	// shape since S31 for the same reason.
	Deck string `json:"deck,omitempty"`
	// PlayerID is the seat this deck is for. A RolePlayer caller can
	// only set their own deck — we cross-check against the principal
	// below.
	PlayerID uuid.UUID `json:"player_id"`
}

// uploadDeckResponse describes the accepted deck. Mirrors the lobby
// seat update the caller will see via GET /games/{id}, but returned
// inline so the client doesn't have to refetch.
type uploadDeckResponse struct {
	Game      GameMeta `json:"game"`
	DeckName  string   `json:"deck_name"`
	CardCount int      `json:"card_count"`
	// DeckID echoes the pre-built deck that was installed on
	// POST /games/{id}/decks (empty for an uploaded list), or the
	// library deck id on POST /games/{id}/decks/{deck_id} — see
	// seatLibraryDeck. The client uses it to confirm the seat is
	// holding the deck the player picked rather than guessing from the
	// name.
	DeckID     string   `json:"deck_id,omitempty"`
	Commanders []string `json:"commanders"`
	// Companion names the deck's companion (ADR 0172 §3), which seats
	// outside the game rather than in the library. Empty for none.
	Companion string `json:"companion,omitempty"`
	// Sideboard is how many sideboard cards the deck seats outside the
	// game (ADR 0191 §3): not part of CardCount, read only by effects
	// that bring a card in from outside the game. Zero for none.
	Sideboard int `json:"sideboard,omitempty"`
	// Attractions is how many cards the deck seats in its Attraction
	// deck (ADR 0207 §2): not part of CardCount. Zero for none, and for
	// an Attraction deck that breaks CR 717.2a (a warning says so).
	Attractions int `json:"attractions,omitempty"`
	// StickerSheets is how many sticker sheets the deck seats (ADR 0208
	// §2): not cards and not part of CardCount. Zero for none, and for a
	// pool that breaks CR 123.2a (a warning says so).
	StickerSheets int `json:"sticker_sheets,omitempty"`
	// Warnings is a non-fatal violation list (e.g. sideboard ignored).
	// The accepted deck is already installed when warnings is
	// non-empty; treat it as advisory.
	Warnings []deck.Violation `json:"warnings,omitempty"`
	// Unimplemented names the accepted deck's cards that print rules
	// the engine will not carry out — see game.Unimplemented. Not a
	// violation and not a warning: the deck is legal and the game
	// will run, those cards just behave as manual sandbox cards and
	// the player moves the pieces themselves.
	//
	// Deck upload is the best moment there is to say so. It is a
	// single honest sentence about a hundred cards, read once,
	// before anyone has formed an expectation — as against the
	// alternative, which is what actually happened on 2026-09-10:
	// five separate bug reports (#321, #324, #325, #332, #333) from
	// five separate mid-game surprises.
	//
	// Distinct names in decklist order, deduped — a deck with four
	// Lightning Bolts wants to hear about Lightning Bolt once.
	Unimplemented []string `json:"unimplemented,omitempty"`
	// LibraryNote is a player sentence when the deck was seated but
	// could not be saved to the library: today only the 200-deck cap
	// (decklibrary.ErrLibraryFull, ADR 0110 section 6).
	LibraryNote string `json:"library_note,omitempty"`
	// Cards is the seated commanders and mainboard, one entry per
	// distinct card in decklist order (#3615). Whoever installed the deck
	// sent it or picked it, so it tells them nothing new; the MCP seat
	// reads it, since an agent that took a pre-built deck by id has no
	// other way to learn what is in it.
	Cards []seatedDeckCard `json:"cards,omitempty"`
}

// seatedDeckCard is one distinct card of an installed deck.
type seatedDeckCard struct {
	Name       string `json:"name"`
	Count      int    `json:"count"`
	ScryfallID string `json:"scryfall_id"`
	TypeLine   string `json:"type_line,omitempty"`
	ManaCost   string `json:"mana_cost,omitempty"`
	Commander  bool   `json:"commander,omitempty"`
}

// seatedDeckCards folds a deck's cards by name, commanders apart.
func seatedDeckCards(cards []game.Card) []seatedDeckCard {
	type key struct {
		name      string
		commander bool
	}
	at := map[key]int{}
	var out []seatedDeckCard
	for i := range cards {
		c := &cards[i]
		k := key{c.Name, c.IsCommander}
		if j, ok := at[k]; ok {
			out[j].Count++
			continue
		}
		at[k] = len(out)
		out = append(out, seatedDeckCard{Name: c.Name, Count: 1, ScryfallID: c.ScryfallID,
			TypeLine: c.TypeLine, ManaCost: c.ManaCost, Commander: c.IsCommander})
	}
	return out
}

// detectDeckFormat guesses a decklist's format from its first non-
// whitespace bytes, for a caller that left Format empty. URLs are
// detected first since they're unambiguous ("http://" or "https://"
// prefix); JSON next (leading `{`); everything else is plain text.
//
// Shared by resolveDeckSource, so parsing agrees with its own
// default, and by uploadDeck, which needs to know the format that was
// actually used to decide whether — and as what — a signed-in
// player's paste is worth saving to their deck library (ADR 0051
// decision 7, S34 sub-PR 5).
func detectDeckFormat(source string) string {
	trimmed := strings.TrimLeft(source, " \t\r\n")
	switch {
	case strings.HasPrefix(trimmed, "http://"), strings.HasPrefix(trimmed, "https://"):
		return "url"
	case strings.HasPrefix(trimmed, "{"):
		return "moxfield"
	default:
		return "text"
	}
}

// readDeckSource is a pasted deck's format, and the deck to read: the paste
// as it is, or the one deck link in it (deck.LinkIn).
func readDeckSource(source string) (format, text string, err error) {
	format = detectDeckFormat(source)
	if format == "moxfield" {
		return format, source, nil
	}
	link, ok, err := deck.LinkIn(source)
	if err != nil {
		return "", "", httpError(http.StatusBadRequest, manyLinksMessage)
	}
	if ok {
		return "url", link, nil
	}
	return format, source, nil
}

// refusalSummary heads the list of what is wrong with a deck.
func refusalSummary(n int) string {
	if n == 1 {
		return "This deck can't be played here yet. One thing to fix:"
	}
	return fmt.Sprintf("This deck can't be played here yet. %d things to fix:", n)
}

// resolveDeckSource is the shared parse → resolve → validate pipeline
// behind POST /games/{id}/decks and POST /games/{id}/seats/bot. It
// returns the installed-ready list and any non-fatal warnings. When
// `written` is true the handler has already answered the request (a
// 422 with the violation list) and the caller must return nil.
//
// table is the table the deck is for: the deck is checked against its
// format's rules (ADR 0222 §2), Commander's when empty, and a Casual
// table (seam S7-32) accepts any card.
func resolveDeckSource(ctx context.Context, c Config, w http.ResponseWriter, table deck.Table, format, source string) (list *deck.List, warnings []deck.Violation, written bool, err error) {
	if format == "" {
		if format, source, err = readDeckSource(source); err != nil {
			return nil, nil, false, err
		}
	}

	var (
		deckName string
		entries  []deck.Entry
		perr     error
	)
	switch format {
	case "text":
		entries, perr = deck.ParseText(source)
	case "moxfield":
		deckName, entries, perr = deck.ParseMoxfield([]byte(source))
	case "url":
		client := c.DeckHTTPClient
		if client == nil {
			client = deck.DefaultClient()
		}
		deckName, entries, perr = deck.FetchFromURL(ctx, client, strings.TrimSpace(source))
		if perr != nil {
			// Fetcher failures (unknown host, private deck, upstream
			// down, etc.) surface via FetchViolation as typed 422
			// entries so the client renders them the same way it
			// renders validation violations.
			//
			// The summary is the same player sentence /deck-coverage
			// shows (a Moxfield link says to export and paste the
			// list, with hint "paste_list"), and the status stays 422
			// with the violations shape: the client reads .violations
			// on 422, and Cloudflare passes a 422 body through (#1644).
			if v, ok := deck.FetchViolation(strings.TrimSpace(source), perr); ok {
				var fe *deckFetchError
				if errors.As(newDeckFetchError(strings.TrimSpace(source), perr), &fe) {
					body := map[string]any{"error": fe.msg, "code": v.Code, "violations": []deck.Violation{fe.violation}}
					if fe.hint != "" {
						body["hint"] = fe.hint
					}
					return nil, nil, true, writeJSON(w, http.StatusUnprocessableEntity, body)
				}
				return nil, nil, true, writeDeckViolations(w, perr.Error(), []deck.Violation{v}, nil)
			}
			// Anything else falls into the parse-failure path below
			// by leaving perr set.
		}
	default:
		return nil, nil, false, httpError(http.StatusBadRequest, fmt.Sprintf("unknown deck format %q", format))
	}
	if perr != nil {
		return nil, nil, false, httpError(http.StatusBadRequest, perr.Error())
	}

	// ADR 0222 §2: a constructed list's unheaded last block is its
	// sideboard, not the commander a Commander export puts there.
	entries = deck.EntriesFor(table.Format, entries)
	if format == "text" && !holdsCard(entries) {
		return nil, nil, false, httpError(http.StatusBadRequest, noCardsMessage)
	}

	list, err = deck.Resolve(c.Cards, deckName, entries)
	if err != nil {
		// Resolve failures that carry a per-card Violation list are
		// surfaced with the same 422 `{"error", "violations"}` shape
		// the validator uses, so the client has one schema to handle.
		var uce *deck.UnknownCardError
		if errors.As(err, &uce) {
			return nil, nil, true, writeDeckViolations(w, uce.Summary(), uce.Violations(), nil)
		}
		return nil, nil, false, httpError(http.StatusBadRequest, err.Error())
	}

	// Validate. Sideboard-only warnings are treated as non-fatal —
	// we strip them from the violation list and pass the rest
	// through. Everything else means the deck cannot be installed.
	//
	// Dev bypass (S14): when CMDCTRL_DEV_SKIP_DECK_VALIDATION is set
	// to a non-empty value, skip validation entirely. Intended for
	// manual-testing the card-effect catalog with a small throwaway
	// deck (~5 cards + commander) — a full 100-card deck is
	// tedious when all you want to do is cast Lightning Bolt. The
	// env var is read per-request so flipping it on/off on a live
	// server doesn't require a restart. Any non-empty value counts
	// as "on" — defer to shell truthiness. NEVER set this in
	// production.
	var fatal []deck.Violation
	if os.Getenv("CMDCTRL_DEV_SKIP_DECK_VALIDATION") != "" {
		warnings = append(warnings, deck.Violation{
			Code:    "dev_skip_validation",
			Message: "CMDCTRL_DEV_SKIP_DECK_VALIDATION is set; deck validation was bypassed",
		})
	} else if verr := deck.ValidateAt(list, table); verr != nil {
		var ve *deck.ValidationError
		if errors.As(verr, &ve) {
			for _, v := range ve.Violations {
				// The non-fatal classes: the deck imports and plays,
				// with something declared. ADR 0034 added the second
				// — a transform or split card is imported as its
				// front half rather than refused, and the banner
				// says so. Rejecting a whole deck over a card that
				// is merely cosmetically simplified is the wrong
				// trade; saying nothing is what produced #265.
				//
				// ADR 0172 adds the third: a lone sideboard card read
				// as the companion is said, not refused.
				//
				// ADR 0191 adds the fourth: a sideboard over the cap is
				// said and not seated, never a reason to refuse a deck.
				if v.Code == deck.CodeSideboardUnsupported ||
					v.Code == deck.CodeSideboardTooLarge ||
					v.Code == deck.CodeAttractionDeckIllegal ||
					// ADR 0208 §2: so is a sticker sheet pool that
					// breaks CR 123.2a.
					v.Code == deck.CodeStickerSheetsIllegal ||
					v.Code == deck.CodeUnsupportedLayout ||
					v.Code == deck.CodeCompanionFromSideboard {
					warnings = append(warnings, v)
					continue
				}
				fatal = append(fatal, v)
			}
			if len(fatal) > 0 {
				return nil, nil, true, writeDeckViolations(w, refusalSummary(len(fatal)), fatal, warnings)
			}
		} else {
			return nil, nil, false, verr
		}
	}

	return list, warnings, false, nil
}

// companionName is the list's companion, or "" (ADR 0172 §3).
func companionName(list *deck.List) string {
	if list == nil || list.Companion == nil {
		return ""
	}
	return list.Companion.Name
}

// uploadDeck handles POST /games/{id}/decks. Accepts either plain-
// text or Moxfield JSON, resolves each card against the Scryfall
// index, validates the result against Commander rules, and — on
// success — replaces the seat's library + command zone on the
// authoritative game.
//
// Authorization:
//   - An admin (isAdmin: the shared token or an allowlisted person)
//     may set any seat's deck (useful for debugging and for the rare
//     "uploaded the wrong file" case).
//   - Anyone else must be a RolePlayer session setting their OWN deck
//     (p.PlayerID must equal body.PlayerID and p.GameID must match the
//     path id). Before ADR 0110 the check ran only for RolePlayer, so
//     a spectator or an unseated sign-in fell through to "any seat".
//
// On validation failure the endpoint returns 422 with the full
// violation list so the client can highlight every offending card
// at once.
func uploadDeck(c Config, w http.ResponseWriter, r *http.Request) error {
	if c.Cards == nil || c.Cards.Count() == 0 {
		return httpError(http.StatusServiceUnavailable, "card index not loaded; run scripts/scryfall-refresh.sh")
	}
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}

	// Cap the request body before decoding so a hostile client can't
	// stream megabytes at the parser. 2 MiB is roughly 10x the size of
	// a generous Moxfield JSON export.
	if r.Body == nil {
		return httpError(http.StatusBadRequest, "missing body")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxDeckBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var body uploadDeckRequest
	if err := dec.Decode(&body); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return httpError(http.StatusRequestEntityTooLarge, fmt.Sprintf("deck source exceeds %d-byte limit", maxDeckBodyBytes))
		}
		return httpError(http.StatusBadRequest, fmt.Sprintf("invalid body: %s", err.Error()))
	}
	format, source, deckID, err := uploadDeckChoice(body)
	if err != nil {
		return err
	}
	if body.PlayerID == uuid.Nil {
		return httpError(http.StatusBadRequest, "player_id is required")
	}

	// Role enforcement: everyone but an admin must be the seat itself.
	if !c.isAdmin(p) {
		if p.Role != auth.RolePlayer || p.GameID != id {
			return httpError(http.StatusForbidden, "session is not for this game")
		}
		if p.PlayerID != body.PlayerID {
			return httpError(http.StatusForbidden, "players may only upload their own deck")
		}
	}

	table, err := c.Lobby.DeckTable(id)
	if err != nil {
		return err
	}
	if deckID != "" {
		if err := prebuiltFitsTable(deckID, table.Format); err != nil {
			return err
		}
	}
	list, warnings, written, err := resolveDeckSource(r.Context(), c, w, table, format, source)
	if written || err != nil {
		return err
	}
	// A pre-built deck's decklist TEXT carries no name — plain-text
	// format has nowhere to put one, which is why an uploaded .txt is
	// nameless too. The deck has a name, though, and the seat is about
	// to be labelled with whatever goes in here: without this the
	// lobby shows "deck ready" where it could say "Deep Roots".
	if deckID != "" && list.Name == "" {
		list.Name = prebuiltDeckName(deckID)
	}

	gameCards := list.ToGameCards()
	setDeck, deckName := c.Lobby.SetDeck, list.Name
	if deckName == "" {
		setDeck, deckName = c.Lobby.SetUnnamedDeck, fallbackDeckName(list, table.Format)
	}
	meta, err := setDeck(id, body.PlayerID, deckName, gameCards)
	if err != nil {
		return err
	}

	commanders := make([]string, 0, len(list.Commanders))
	for _, cc := range list.Commanders {
		commanders = append(commanders, cc.Name)
	}

	// Save to the caller's deck library (ADR 0051 decision 7, S34
	// sub-PR 5) — see saveToLibrary for exactly when this does
	// something and the seats.deck_id it leaves behind.
	libraryDeckID, savedBeside, libraryErr := saveToLibrary(r.Context(), c, p, id, body.PlayerID, table.Format, deckID, format, source, list, commanders)
	libraryNote := ""
	if errors.Is(libraryErr, decklibrary.ErrLibraryFull) {
		libraryNote = fmt.Sprintf("Your deck library is full (%d decks), so this deck was seated but not saved. Delete one on the Decks page to make room.", decklibrary.MaxDecks)
	}
	if savedBeside != "" {
		libraryNote = fmt.Sprintf("You already have a different deck by that name, so this one was saved as %q.", savedBeside)
	}
	if serr := c.Lobby.SetSeatDeckID(id, body.PlayerID, libraryDeckID, libraryDeckPower(r.Context(), c, libraryDeckID)); serr != nil {
		logDeckLibraryWarning(c, "set seat deck_id failed", serr, "game_id", id, "player_id", body.PlayerID)
	}
	switch {
	case deckID != "":
		recordLastDeck(r.Context(), c, p, id, body.PlayerID, users.LastDeck{Kind: users.LastDeckPrebuilt, ID: deckID})
	case libraryDeckID != "":
		recordLastDeck(r.Context(), c, p, id, body.PlayerID, users.LastDeck{Kind: users.LastDeckLibrary, ID: libraryDeckID})
	}

	// Through redactMetaFor like GET /games, so the seat sees its own
	// commanders the moment it is seated (ADR 0212 phase B2): the page
	// draws the tile from this answer before it lists the tables again.
	return writeJSON(w, http.StatusOK, uploadDeckResponse{
		Game:          redactMetaFor(p, c.isAdmin(p), id, meta),
		DeckName:      list.Name,
		CardCount:     len(list.Commanders) + len(list.Mainboard),
		DeckID:        deckID,
		Commanders:    commanders,
		Companion:     companionName(list),
		Sideboard:     len(list.SeatedSideboard()),
		Attractions:   len(list.SeatedAttractions()),
		StickerSheets: len(list.SeatedStickerSheets()),
		Warnings:      warnings,
		Unimplemented: game.UnimplementedNames(gameCards),
		LibraryNote:   libraryNote,
		// ToGameCards seats these first; the companion, sideboard and
		// the rest follow.
		Cards: seatedDeckCards(gameCards[:len(list.Commanders)+len(list.Mainboard)]),
	})
}

// saveToLibrary creates or updates the caller's deck-library row for
// this upload (ADR 0051 decision 7, S34 sub-PR 5), and returns the
// library deck id the seat should now be linked to — "" when nothing
// was saved.
//
// Only four things gate a save, all deliberate:
//
//   - deckID must be "" — a pre-built catalog pick (uploadDeckRequest.
//     Deck) has its own id system and is never a library row; the
//     "source" it hands resolveDeckSource is the catalog's TEXT, not
//     anything the player pasted.
//   - p.UserID must be non-zero — guests have nowhere to own a row.
//   - the seat (gameID, playerID) must be the caller's own — the guard
//     recordLastDeck has (ADR 0112 §3 item 8). An admin setting someone
//     else's deck seats it and saves nothing: it is not their deck. The
//     person whose seat it is can save it from the decks page.
//   - resolvedFormat must be "moxfield", "text" or "url". A "url"
//     request is saved as the list the fetcher returned, rendered as
//     text, with the link beside it in decks.source_url (ADR 0110 owner
//     decision 7), so re-seating it re-parses the stored list and never
//     calls the network. A link that does not parse as a deck link is
//     not saved.
//
// A save failure is logged and does not fail the request: SetDeck has
// already installed the deck on the seat by the time this runs, and
// telling the player their upload failed when it didn't would be
// worse than a library row they can save again by re-uploading. The
// error is returned so the caller can say so when it is the cap.
//
// A deck seated here never replaces a different saved one (#8953; the
// rule is on decklibrary.Store.SaveBeside and in docs/lobby.md): the same
// list or link updates the deck it came from, and anything else is a new
// deck, numbered when its name is taken. savedBeside is a new deck's
// numbered name, for the player to be told, and "" otherwise. A
// plain-text paste carries no name of its own (deck.ParseText has
// nowhere to put one), so an empty list.Name falls back to the first
// commander's name rather than saving a blank row every time.
//
// table is the format of the table the deck was seated at, which is the
// format it passed the check of, and what the saved deck records (ADR
// 0222 §2). The same deck seated at a table of another format takes that
// table's.
func saveToLibrary(ctx context.Context, c Config, p auth.Principal, gameID, playerID uuid.UUID, table game.Format, deckID, format, source string, list *deck.List, commanders []string) (savedID, savedBeside string, err error) {
	if deckID != "" || p.UserID == uuid.Nil || c.DeckLibrary == nil {
		return "", "", nil
	}
	if p.GameID != gameID || p.PlayerID != playerID {
		return "", "", nil
	}
	resolvedFormat := format
	if resolvedFormat == "" {
		if resolvedFormat, source, err = readDeckSource(source); err != nil {
			return "", "", err
		}
	}
	name := list.Name
	if name == "" {
		name = libraryFallbackName(list)
		if !table.Spec().CommanderExpected {
			name = constructedFallbackName(list)
		}
	}
	cardCount := len(list.Commanders) + len(list.Mainboard)
	var (
		saved   decklibrary.Deck
		created bool
	)
	switch resolvedFormat {
	case "text", "moxfield":
		saved, created, err = c.DeckLibrary.SaveBeside(ctx, p.UserID, name, resolvedFormat, source, "", commanders, cardCount)
	case "url":
		ref, perr := deck.ParseDeckURL(strings.TrimSpace(source))
		if perr != nil {
			return "", "", nil
		}
		saved, created, err = c.DeckLibrary.SaveBeside(ctx, p.UserID, name, "text", list.Text(), ref.URL(), commanders, cardCount)
	default:
		return "", "", nil
	}
	if err != nil {
		logDeckLibraryWarning(c, "save deck to library failed", err, "user_id", p.UserID)
		return "", "", err
	}
	if want := table.Spec().Format; libraryDeckFormat(saved) != want {
		if _, ferr := c.DeckLibrary.SetFormat(ctx, p.UserID, saved.ID, string(want)); ferr != nil {
			logDeckLibraryWarning(c, "recording a saved deck's format failed", ferr, "user_id", p.UserID)
		}
	}
	if created && saved.Name != name {
		savedBeside = saved.Name
	}
	return saved.ID.String(), savedBeside, nil
}

// libraryDeckPower is the power level of the library deck an upload
// just saved (#3671), or 0 when there is none or it is unrated. A save
// that changed the list has already cleared it.
func libraryDeckPower(ctx context.Context, c Config, deckID string) float64 {
	id, err := uuid.Parse(deckID)
	if err != nil || c.DeckLibrary == nil {
		return 0
	}
	d, err := c.DeckLibrary.Get(ctx, id)
	if err != nil {
		return 0
	}
	return d.PowerLevel
}

// libraryFallbackName names a deck being saved to the library when
// its parsed List carries no name — every plain-text paste, since
// that format has nowhere to put one (deck.ParseText). The commander
// is a more useful label than a blank row; a "Partner with" pair
// (#2142) is both names joined by " / ", as the deck subtitle and a
// deck request's title already write them. Two different
// decks on the same commander and no other name get the same one, so
// the second is saved with a number after it (SaveBeside).
func libraryFallbackName(list *deck.List) string {
	if len(list.Commanders) > 0 {
		names := make([]string, 0, len(list.Commanders))
		for _, c := range list.Commanders {
			names = append(names, c.Name)
		}
		return strings.Join(names, " / ")
	}
	return "Untitled deck"
}

// constructedFallbackName names a pasted deck of a format with no
// commander (ADR 0222 §2): after its first card that is not a basic
// land, so two different pasted decks are not both "Untitled deck".
func constructedFallbackName(list *deck.List) string {
	for _, c := range list.Mainboard {
		if !game.IsBasicLandTypeLine(c.TypeLine) {
			name, _, _ := strings.Cut(c.Name, " // ")
			return name + " deck"
		}
	}
	return "Untitled deck"
}

// logDeckLibraryWarning logs a non-fatal deck-library failure (see
// saveToLibrary). Mirrors logReplayWarning: c.Log is nil in tests that
// don't wire one, and a swallowed warning there is fine — nothing in
// the request path depends on it.
func logDeckLibraryWarning(c Config, what string, err error, args ...any) {
	if c.Log == nil {
		return
	}
	c.Log.Warn("decklibrary: "+what, append([]any{"err", err}, args...)...)
}

// seatLibraryDeck handles POST /games/{id}/decks/{deck_id}: seat a
// deck already saved to the caller's library (ADR 0051 decision 7,
// S34 sub-PR 5), without re-pasting it.
//
// Only a RolePlayer session already seated in this game may call it,
// and only for their own seat — there is no player_id in the body,
// unlike POST /games/{id}/decks, because a RolePlayer session names
// exactly one seat and there is nothing to disambiguate. RoleAdmin is
// refused outright rather than allowed "any seat" the way it is on
// the paste-upload route: the authorization that matters here is deck
// ownership (below), and an admin session never owns a deck — it has
// no UserID (ADR 0051 decision 2) — so admin access to this route
// could never do anything but 403 one step later anyway.
//
// The stored source_text is re-parsed through the same
// parse → resolve → validate pipeline an upload takes
// (resolveDeckSource), against the catalog THIS server has loaded
// right now — never the catalog at save time — so a card that
// stopped resolving (a rename, a ban, a dump that dropped it) surfaces
// as the same 422 violation list an upload would give, rather than
// installing something that silently changed.
func seatLibraryDeck(c Config, w http.ResponseWriter, r *http.Request) error {
	if c.Cards == nil || c.Cards.Count() == 0 {
		return httpError(http.StatusServiceUnavailable, "card index not loaded; run scripts/scryfall-refresh.sh")
	}
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	deckID, err := uuid.Parse(r.PathValue("deck_id"))
	if err != nil {
		return httpError(http.StatusBadRequest, "invalid deck id")
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	if p.Role != auth.RolePlayer || p.GameID != id {
		return httpError(http.StatusForbidden, "not a seat in this game")
	}
	if c.DeckLibrary == nil {
		return httpError(http.StatusServiceUnavailable, "deck library not configured")
	}

	saved, err := c.DeckLibrary.Get(r.Context(), deckID)
	if errors.Is(err, decklibrary.ErrNotFound) {
		return httpError(http.StatusNotFound, "deck not found")
	}
	if err != nil {
		return err
	}
	if saved.OwnerID != p.UserID {
		return httpError(http.StatusForbidden, "not your deck")
	}

	table, err := c.Lobby.DeckTable(id)
	if err != nil {
		return err
	}
	// ADR 0222 §2: a saved deck is offered at tables of its format.
	if f := libraryDeckFormat(saved); f != table.Format {
		return wrongFormatError(saved.Name, f, table.Format)
	}
	list, warnings, written, err := resolveDeckSource(r.Context(), c, w, table, saved.SourceFormat, saved.SourceText)
	if written || err != nil {
		return err
	}
	// The library's display name is authoritative, regardless of
	// whether the re-parse recovers one of its own — a plain-text
	// source never carries one (deck.ParseText), which would otherwise
	// re-label a renamed library deck back to blank on every reseat.
	list.Name = saved.Name

	gameCards := list.ToGameCards()
	meta, err := c.Lobby.SetDeck(id, p.PlayerID, list.Name, gameCards)
	if err != nil {
		return err
	}
	if serr := c.Lobby.SetSeatDeckID(id, p.PlayerID, saved.ID.String(), saved.PowerLevel); serr != nil {
		logDeckLibraryWarning(c, "set seat deck_id failed", serr, "game_id", id, "player_id", p.PlayerID)
	}
	recordLastDeck(r.Context(), c, p, id, p.PlayerID, users.LastDeck{Kind: users.LastDeckLibrary, ID: saved.ID.String()})

	commanders := make([]string, 0, len(list.Commanders))
	for _, cc := range list.Commanders {
		commanders = append(commanders, cc.Name)
	}
	// Through redactMetaFor like GET /games, so the seat sees its own
	// commanders the moment it is seated (ADR 0212 phase B2): the page
	// draws the tile from this answer before it lists the tables again.
	return writeJSON(w, http.StatusOK, uploadDeckResponse{
		Game:          redactMetaFor(p, c.isAdmin(p), id, meta),
		DeckName:      list.Name,
		CardCount:     len(list.Commanders) + len(list.Mainboard),
		DeckID:        saved.ID.String(),
		Commanders:    commanders,
		Companion:     companionName(list),
		Sideboard:     len(list.SeatedSideboard()),
		Attractions:   len(list.SeatedAttractions()),
		StickerSheets: len(list.SeatedStickerSheets()),
		Warnings:      warnings,
		Unimplemented: game.UnimplementedNames(gameCards),
	})
}

// myDeckCoverageInfo is a saved deck's coverage on read (ADR 0110
// section 6): the five ADR 0095 bucket counts by distinct card, the
// names the index could not resolve, and "N of M play as printed".
// It is computed per request and never stored.
type myDeckCoverageInfo struct {
	Counts  map[deckcoverage.Bucket]int `json:"counts"`
	Unknown int                         `json:"unknown"`
	// AsPrinted counts automated plus no_effect cards; Resolved is
	// every distinct card the report bucketed.
	AsPrinted int `json:"as_printed"`
	Resolved  int `json:"resolved"`
	// The copies form (#2220): the same buckets weighted by copies,
	// the copies the index could not resolve, and "N of DeckSize" where
	// DeckSize is every copy including those. The headline reads these.
	Copies          map[deckcoverage.Bucket]int `json:"copies"`
	UnknownCopies   int                         `json:"unknown_copies"`
	AsPrintedCopies int                         `json:"as_printed_copies"`
	DeckSize        int                         `json:"deck_size"`
}

// myDeckInfo is one entry in GET /me/decks.
type myDeckInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Format is the format the deck was built for (ADR 0222 §2):
	// "standard", or omitted for Commander.
	Format     string    `json:"format,omitempty"`
	Commanders []string  `json:"commanders"`
	CardCount  int       `json:"card_count"`
	UpdatedAt  time.Time `json:"updated_at"`
	// SourceURL is the link the deck was imported from, absent for a
	// pasted or uploaded one.
	SourceURL string `json:"source_url,omitempty"`
	// Coverage is absent when this server has no card index or the
	// stored list no longer parses.
	Coverage *myDeckCoverageInfo `json:"coverage,omitempty"`
	// CommanderCards is each commander resolved against the card index
	// (ADR 0158 §2): the printing whose art crop leads the deck's card
	// on the Decks page, and its colour identity. Present on GET and
	// POST /me/decks, in the order of Commanders; omitted when there
	// is no card index or no commander.
	CommanderCards []myDeckCommander `json:"commander_cards,omitempty"`
	// ColorIdentity is the union of the resolved commanders' colour
	// identities, in WUBRG order. Empty for a colourless deck and for
	// one whose commanders did not resolve; CommanderCards says which.
	ColorIdentity []string `json:"color_identity,omitempty"`
}

// myDeckCommander is one commander on a GET /me/decks entry.
type myDeckCommander struct {
	Name string `json:"name"`
	// ScryfallID is a printing with an image, for /cards/{id}/image.
	// Empty when the name did not resolve or no printing has one.
	ScryfallID string `json:"scryfall_id,omitempty"`
	// ColorIdentity is the commander's WUBRG letters: [] for a
	// colourless one, null when the name did not resolve, so the page
	// can tell colourless (steel) from unknown (neutral).
	ColorIdentity []string `json:"color_identity"`
}

// myDecksResponse is the body of GET /me/decks.
type myDecksResponse struct {
	Decks []myDeckInfo `json:"decks"`
}

// libraryOwner returns the caller's UserID for a library route. A
// session that is not a signed-in person is a 403, never a 401 (#1154,
// ADR 0110 section 1): authFetch reads a 401 as an expired session and
// signs the browser out.
func libraryOwner(r *http.Request) (uuid.UUID, error) {
	p, err := signedInUser(r)
	if err != nil {
		return uuid.Nil, err
	}
	return p.UserID, nil
}

// libraryStore is the configured store, or NoStore.
func (c Config) libraryStore() decklibrary.Store {
	if c.DeckLibrary == nil {
		return decklibrary.NoStore{}
	}
	return c.DeckLibrary
}

// libraryDeckEntries re-parses a saved deck's stored source, the same
// parse a seat takes (ADR 0051 decision 7). The library's own name is
// the deck's name, so a Moxfield export's embedded one is not returned.
func libraryDeckEntries(d decklibrary.Deck) ([]deck.Entry, error) {
	switch d.SourceFormat {
	case "text":
		return deck.ParseText(d.SourceText)
	case "moxfield":
		_, e, err := deck.ParseMoxfield([]byte(d.SourceText))
		return e, err
	}
	return nil, fmt.Errorf("unknown source format %q", d.SourceFormat)
}

// libraryDeckReport builds one saved deck's full coverage report with
// the verdicts the caller already built.
func libraryDeckReport(c Config, d decklibrary.Deck, verdicts map[string]catalog.Entry) (*deckcoverage.Report, error) {
	entries, err := libraryDeckEntries(d)
	if err != nil {
		return nil, err
	}
	source := "text"
	if d.SourceURL != "" {
		if ref, rerr := deck.ParseDeckURL(d.SourceURL); rerr == nil {
			source = ref.Source
		}
	}
	return deckcoverage.BuildWith(c.Cards, deckcoverage.Deck{
		Name: d.Name, Source: source, SourceURL: d.SourceURL, Entries: entries,
		// ADR 0222 §2: a saved deck is checked against the format it
		// was built for.
		Format: libraryDeckFormat(d),
	}, verdicts)
}

// myDecks handles GET /me/decks: the caller's saved decks (ADR 0051
// decision 7, S34 sub-PR 5), newest updated first, each with its
// coverage computed now (ADR 0110 section 6).
//
// 403 for any principal that is not a signed-in person — a guest's
// RolePlayer session, an admin session, or an identified session
// minted by a deployment with no database. A missing credential is
// still auth.Middleware's own 401. There is nothing partial to show: a
// UserID-less principal owns no decks by construction
// (decklibrary.Store.Upsert requires one).
func myDecks(c Config, w http.ResponseWriter, r *http.Request) error {
	owner, err := libraryOwner(r)
	if err != nil {
		return err
	}
	decks, err := c.libraryStore().List(r.Context(), owner)
	if err != nil {
		return err
	}
	// One catalog.Build for the whole request, shared by every deck.
	var verdicts map[string]catalog.Entry
	if c.Cards != nil && len(decks) > 0 {
		verdicts, _ = deckcoverage.Verdicts(c.Cards)
	}
	out := make([]myDeckInfo, 0, len(decks))
	for _, d := range decks {
		out = append(out, libraryDeckInfo(c, d, verdicts))
	}
	return writeJSON(w, http.StatusOK, myDecksResponse{Decks: out})
}

// libraryDeckInfo is one GET /me/decks entry: the deck, with its
// coverage when verdicts is not nil and the stored list still parses.
// POST /me/decks answers with the same entry.
func libraryDeckInfo(c Config, d decklibrary.Deck, verdicts map[string]catalog.Entry) myDeckInfo {
	info := myDeckInfo{
		ID:         d.ID.String(),
		Name:       d.Name,
		Format:     wireFormat(libraryDeckFormat(d)),
		Commanders: nonNil(d.Commanders),
		CardCount:  d.CardCount,
		UpdatedAt:  d.UpdatedAt,
		SourceURL:  d.SourceURL,
	}
	info.CommanderCards, info.ColorIdentity = libraryCommanders(c.Cards, d.Commanders, libraryCommanderPrintings(c.Cards, d))
	if verdicts != nil {
		if rep, rerr := libraryDeckReport(c, d, verdicts); rerr == nil {
			info.Coverage = coverageInfoOf(rep)
		}
	}
	return info
}

// coverageInfoOf is a report's library summary: the headline numbers a
// deck's card shows, and an update's preview shows for the new list.
func coverageInfoOf(rep *deckcoverage.Report) *myDeckCoverageInfo {
	n, m := rep.AsPrinted()
	nc, size := rep.AsPrintedCopies()
	return &myDeckCoverageInfo{
		Counts: rep.Counts, Unknown: len(rep.Unknown), AsPrinted: n, Resolved: m,
		Copies: rep.Copies, UnknownCopies: rep.UnknownCopies, AsPrintedCopies: nc, DeckSize: size,
	}
}

// ownedLibraryDeck loads {id} from the path and returns it only when
// the caller owns it; anything else is a 404, so an id reveals nothing.
func ownedLibraryDeck(c Config, r *http.Request, owner uuid.UUID) (decklibrary.Deck, error) {
	return ownedLibraryDeckByID(r.Context(), c, owner, r.PathValue("id"))
}

// ownedLibraryDeckByID is ownedLibraryDeck for an id that did not come
// from the path (POST /deck-requests' deck_id).
func ownedLibraryDeckByID(ctx context.Context, c Config, owner uuid.UUID, rawID string) (decklibrary.Deck, error) {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return decklibrary.Deck{}, httpError(http.StatusNotFound, "deck not found")
	}
	d, err := c.libraryStore().Get(ctx, id)
	if errors.Is(err, decklibrary.ErrNotFound) || (err == nil && d.OwnerID != owner) {
		return decklibrary.Deck{}, httpError(http.StatusNotFound, "deck not found")
	}
	return d, err
}

// myDeckCoverage handles GET /me/decks/{id}/coverage: the full ADR 0095
// report for one saved deck, so the library can offer "Request these
// cards" through POST /deck-requests.
func myDeckCoverage(c Config, w http.ResponseWriter, r *http.Request) error {
	owner, err := libraryOwner(r)
	if err != nil {
		return err
	}
	d, err := ownedLibraryDeck(c, r, owner)
	if err != nil {
		return err
	}
	if c.Cards == nil {
		return httpError(http.StatusServiceUnavailable, "the card index is not loaded on this server")
	}
	verdicts, err := deckcoverage.Verdicts(c.Cards)
	if err != nil {
		return httpError(http.StatusServiceUnavailable, "the card index is not loaded on this server")
	}
	rep, err := libraryDeckReport(c, d, verdicts)
	if err != nil {
		return httpError(http.StatusUnprocessableEntity, "that saved deck could not be read: "+err.Error())
	}
	return writeJSON(w, http.StatusOK, rep)
}

// maxDeckNameLen bounds a renamed deck's name.
const maxDeckNameLen = 100

// renameMyDeck handles PATCH /me/decks/{id} with {"name"}: 409 when the
// caller already has another deck by that name (the upsert rule keys on
// the name), 404 for a deck that is not theirs.
func renameMyDeck(c Config, w http.ResponseWriter, r *http.Request) error {
	owner, err := libraryOwner(r)
	if err != nil {
		return err
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		return httpError(http.StatusBadRequest, "invalid JSON body")
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return httpError(http.StatusBadRequest, "a deck needs a name")
	}
	if utf8.RuneCountInString(name) > maxDeckNameLen {
		return httpError(http.StatusBadRequest, fmt.Sprintf("a deck name is at most %d characters", maxDeckNameLen))
	}
	d, err := ownedLibraryDeck(c, r, owner)
	if err != nil {
		return err
	}
	renamed, err := c.libraryStore().Rename(r.Context(), owner, d.ID, name)
	switch {
	case errors.Is(err, decklibrary.ErrNotFound):
		return httpError(http.StatusNotFound, "deck not found")
	case errors.Is(err, decklibrary.ErrNameTaken):
		return httpError(http.StatusConflict, "you already have a deck with that name")
	case err != nil:
		return err
	}
	return writeJSON(w, http.StatusOK, myDeckInfo{
		ID: renamed.ID.String(), Name: renamed.Name, Commanders: nonNil(renamed.Commanders),
		CardCount: renamed.CardCount, UpdatedAt: renamed.UpdatedAt, SourceURL: renamed.SourceURL,
	})
}

// libraryCommanderPrintings reads the printing a saved deck's source
// names for each commander (ADR 0192 §3), keyed by lower-cased name.
// The library row stores commander names only, so the printing is read
// back off the stored list; one that no longer parses names no
// printing and the Decks page falls back to the default art.
func libraryCommanderPrintings(idx *cards.Index, d decklibrary.Deck) map[string]deck.Entry {
	entries, err := libraryDeckEntries(d)
	if err != nil {
		return nil
	}
	out := map[string]deck.Entry{}
	for _, e := range entries {
		if !e.IsCommander {
			continue
		}
		out[strings.ToLower(strings.TrimSpace(e.Name))] = e
		// The row stores the card's printed name, which can differ from
		// the name a list used (a double-faced commander's front face).
		if idx != nil {
			if card, ok := e.Find(idx); ok {
				out[strings.ToLower(strings.TrimSpace(card.Name))] = e
			}
		}
	}
	return out
}

// libraryCommanders resolves a saved deck's commander names against
// idx for the Decks page's art and aura (ADR 0158 §2). The index's
// name lookup already prefers a playable printing; when that printing
// carries no image, the oracle's representative printing is tried
// before giving up, so the client gets an id it can always draw or no
// id at all, never one that 404s. A name that does not resolve keeps
// its row, with no id and no colours. printings, when it holds an
// entry for a commander, names the printing the deck chose (ADR 0192
// §3) and wins over the default whenever the index has it.
func libraryCommanders(idx *cards.Index, names []string, printings map[string]deck.Entry) ([]myDeckCommander, []string) {
	if idx == nil || len(names) == 0 {
		return nil, nil
	}
	out := make([]myDeckCommander, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			continue
		}
		cmd := myDeckCommander{Name: name}
		if card, ok := idx.FindByName(name); ok {
			hint, has := printings[strings.ToLower(strings.TrimSpace(name))]
			if !has {
				hint, has = printings[strings.ToLower(strings.TrimSpace(card.Name))]
			}
			if has {
				if p, found := idx.FindPrintingOf(card, hint.PrintingID, hint.SetCode, hint.CollectorNo); found {
					card = p
				}
			}
			cmd.ColorIdentity = nonNil(card.ColorIdentity)
			for _, l := range card.ColorIdentity {
				seen[l] = true
			}
			if !cardHasImage(card) {
				if alt, ok := idx.FindByOracleID(card.OracleID); ok && cardHasImage(alt) {
					card = alt
				}
			}
			if cardHasImage(card) {
				cmd.ScryfallID = card.ID.String()
			}
		}
		out = append(out, cmd)
	}
	var identity []string
	for _, l := range []string{"W", "U", "B", "R", "G"} {
		if seen[l] {
			identity = append(identity, l)
		}
	}
	return out, identity
}

// cardHasImage reports whether the image route can serve card: an
// image on the card itself or on any face.
func cardHasImage(c cards.Card) bool {
	if len(c.ImageURIs) > 0 {
		return true
	}
	for _, f := range c.CardFaces {
		if len(f.ImageURIs) > 0 {
			return true
		}
	}
	return false
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// deleteMyDeck handles DELETE /me/decks/{id}. The store nulls
// seats.deck_id in the same transaction; this also clears the lobby's
// in-memory copy so a later seat write does not put the dead id back.
func deleteMyDeck(c Config, w http.ResponseWriter, r *http.Request) error {
	owner, err := libraryOwner(r)
	if err != nil {
		return err
	}
	d, err := ownedLibraryDeck(c, r, owner)
	if err != nil {
		return err
	}
	if err := c.libraryStore().Delete(r.Context(), owner, d.ID); err != nil {
		if errors.Is(err, decklibrary.ErrNotFound) {
			return httpError(http.StatusNotFound, "deck not found")
		}
		return err
	}
	c.Lobby.ForgetLibraryDeck(d.ID.String())
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// addBotRequest is the request shape for POST /games/{id}/seats/bot.
// The deck travels exactly as it does for /decks — a decklist
// (text, Moxfield JSON or a URL) — and goes through the same parse,
// resolve and validate pipeline, so a bot cannot be seated with a
// deck a human couldn't upload.
type addBotRequest struct {
	// Tier is the policy tier; must be one GET /bot/options reports
	// as available on THIS server — which depends on how it is
	// configured, since the model tiers need a model endpoint. An
	// unavailable tier is a 422 rather than a silent downgrade.
	Tier string `json:"tier"`
	// Deck is a curated-deck ID from GET /bot/options. This is the
	// player-facing path: pick a tier and a deck and press add.
	Deck string `json:"deck,omitempty"`
	// Name is the seat's display name. Defaults to "Bot N".
	Name string `json:"name,omitempty"`
	// Format / Source are a raw decklist, exactly as for
	// uploadDeckRequest — the escape hatch for the test harness and
	// for trying a list that is not in the catalog. Exactly one of
	// Deck or Source must be set.
	Format string `json:"format,omitempty"`
	Source string `json:"source,omitempty"`
	// OwnKey runs the seat on the caller's own model key (ADR 0182):
	// signed in, a key saved in Settings › AI opponents, and a model
	// tier. The server's own model need not be configured. Model, when
	// set, is the model id the seat asks for instead of the key's.
	OwnKey bool   `json:"own_key,omitempty"`
	Model  string `json:"model,omitempty"`
}

// addBotResponse is the accepted seat.
type addBotResponse struct {
	Game     GameMeta         `json:"game"`
	PlayerID uuid.UUID        `json:"player_id"`
	DeckName string           `json:"deck_name"`
	Warnings []deck.Violation `json:"warnings,omitempty"`
	// Unimplemented is the same disclosure uploadDeckResponse carries,
	// for the same reason — see its doc comment. It was missing here,
	// which made the bot path the one place a deck could be installed
	// without anyone being told which of its cards the engine will not
	// carry out.
	//
	// Always empty for a curated deck: decks_test.go fails the build
	// if a card in one stops resolving to a registered Spec. It is the
	// `source` escape hatch that needs it, and that is exactly the
	// path issue #89 filed under "catalog-gap tolerance" — a deck with
	// an unrecognised card must not crash the bot, and the seat that
	// took it should say so rather than let the bot spend mana on
	// blanks in silence.
	Unimplemented []string `json:"unimplemented,omitempty"`
}

// botDeckSource turns the request's deck choice into a (format,
// source, deckID) triple for resolveDeckSource. Exactly one of
// `deck` and `source` may be set.
func botDeckSource(c Config, body addBotRequest) (format, source, deckID string, err error) {
	named := strings.TrimSpace(body.Deck)
	raw := strings.TrimSpace(body.Source)
	switch {
	case named != "" && raw != "":
		return "", "", "", httpError(http.StatusBadRequest, "send either deck or source, not both")
	case named != "":
		if c.BotDecks == nil {
			return "", "", "", httpError(http.StatusServiceUnavailable, "no bot deck catalog is configured on this server")
		}
		info, list, ok := c.BotDecks.Decklist(named)
		if !ok {
			return "", "", "", httpError(http.StatusUnprocessableEntity, fmt.Sprintf("unknown bot deck %q", named))
		}
		return "text", list, info.ID, nil
	case raw != "":
		return body.Format, body.Source, "", nil
	default:
		return "", "", "", httpError(http.StatusBadRequest, "deck or source is required")
	}
}

// botSeatAuthorised is the shared gate for the bot-seat routes:
// admin, or a player SEATED at this table. Anyone at the table may
// add or remove a bot while it is unstarted — ADR 0033 §9 is explicit
// that this is not admin-only, because the request was "add a bot to
// any unstarted table".
//
// A spectator's session also carries this GameID, so the seated check
// is `RolePlayer` with a real PlayerID and not merely a matching
// GameID. Adding a bot mutates the table; watching does not earn it.
// Mirrors the gate on autoTapPreview.
func botSeatAuthorised(c Config, r *http.Request, id uuid.UUID) error {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	if c.isAdmin(p) {
		return nil
	}
	if p.GameID != id {
		return httpError(http.StatusForbidden, "not a seat in this game")
	}
	if p.Role != auth.RolePlayer || p.PlayerID == uuid.Nil {
		return httpError(http.StatusForbidden, "only a seated player may change bot seats")
	}
	return nil
}

// botOptionsResponse is what the Add-bot picker renders from.
type botOptionsResponse struct {
	// Tiers is every declared tier, available or not, in picker
	// order. An unavailable tier is listed with available:false so
	// the UI can say what is coming instead of pretending the
	// difficulty slider has one notch.
	Tiers []aiseat.TierInfo `json:"tiers"`
	// Decks is the curated catalog. Empty when no deck source is
	// configured — the picker then falls back to pasting a decklist.
	Decks []botDeckOption `json:"decks"`
	// Enabled is false when this server has no bot host at all, in
	// which case the client hides the Add-bot control rather than
	// offering a button that 503s.
	Enabled bool `json:"enabled"`
	// ModelNote is set while the model tiers are off because a spend
	// cap is used up or an admin switched model calls off (#2980):
	// one sentence saying so and, for a cap, when it resets. Each
	// model tier's own reason carries the same text. Omitted
	// otherwise.
	ModelNote string `json:"model_note,omitempty"`
	// OwnKey is set when the caller can run a model bot on their own
	// model key (ADR 0182): signed in, a key saved, and the feature on.
	// The model tiers are then playable on the key even where Tiers
	// says the server has no model of its own.
	OwnKey *ownKeyOption `json:"own_key,omitempty"`
}

// botDeckOption is one deck of GET /bot/options: the aiseat.DeckInfo
// the bot host's catalog gives, plus the commander resolved against the
// card index (ADR 0212 phase B1). The bot seat's tile and the Add bot
// picker's grid draw it as a saved deck's commander is drawn. The
// commander lives here and not on aiseat.DeckInfo because resolving it
// needs the card index, which a DeckSource does not hold.
type botDeckOption struct {
	aiseat.DeckInfo
	// CommanderCards is built by the same code as a pre-built deck's on
	// GET /decks and a saved deck's on GET /me/decks. Omitted with no
	// card index or no commander.
	CommanderCards []myDeckCommander `json:"commander_cards,omitempty"`
}

// botOptions handles GET /bot/options. Added in S31 sub-PR 4.
//
// Session-gated, like GET /decks: the printing ids in commander_cards
// are drawn through /cards/{id}/image, which is session-gated too, so
// a visitor with no session gets neither (ADR 0092 decision 1).
func botOptions(c Config, w http.ResponseWriter, r *http.Request) error {
	out := botOptionsResponse{Tiers: aiseat.Tiers(), Decks: []botDeckOption{}, Enabled: c.Bots != nil}
	if c.Bots != nil {
		// The host is the authority on what can actually play, so
		// reconcile the declared catalog against it rather than
		// trusting the table twice.
		offered := make(map[string]bool, len(c.Bots.Tiers()))
		for _, t := range c.Bots.Tiers() {
			offered[t] = true
		}
		// …and on why, when it can say. Availability alone tells a
		// player the tier is off; the reason tells whoever runs the
		// server how to turn it on.
		reasons, _ := c.Bots.(BotTierReasons)
		for i := range out.Tiers {
			out.Tiers[i].Available = offered[string(out.Tiers[i].Tier)]
			out.Tiers[i].Reason = ""
			if !out.Tiers[i].Available && reasons != nil {
				out.Tiers[i].Reason = reasons.TierReason(string(out.Tiers[i].Tier))
			}
		}
	} else {
		for i := range out.Tiers {
			out.Tiers[i].Available = false
			out.Tiers[i].Reason = "this server has no bot host configured"
		}
	}
	if c.BotDecks != nil {
		for _, d := range c.BotDecks.List() {
			out.Decks = append(out.Decks, botDeckOption{
				DeckInfo:       d,
				CommanderCards: catalogCommanderCards(c.Cards, d.Commander),
			})
		}
	}
	if c.BotBudget != nil {
		out.ModelNote = c.BotBudget.Status().Note
	}
	if c.Bots != nil {
		out.OwnKey = ownKeyOptionFor(c, r)
	}
	return writeJSON(w, http.StatusOK, out)
}

// addBot handles POST /games/{id}/seats/bot. Added in S31 sub-PR 4.
func addBot(c Config, w http.ResponseWriter, r *http.Request) error {
	if c.Bots == nil {
		return httpError(http.StatusServiceUnavailable, "bot seats are not enabled on this server")
	}
	if c.Cards == nil || c.Cards.Count() == 0 {
		return httpError(http.StatusServiceUnavailable, "card index not loaded; run scripts/scryfall-refresh.sh")
	}
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	if err := botSeatAuthorised(c, r, id); err != nil {
		return err
	}
	if r.Body == nil {
		return httpError(http.StatusBadRequest, "missing body")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxDeckBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var body addBotRequest
	if err := dec.Decode(&body); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return httpError(http.StatusRequestEntityTooLarge, fmt.Sprintf("deck source exceeds %d-byte limit", maxDeckBodyBytes))
		}
		return httpError(http.StatusBadRequest, fmt.Sprintf("invalid body: %s", err.Error()))
	}
	format, source, deckID, err := botDeckSource(c, body)
	if err != nil {
		return err
	}
	table, err := c.Lobby.DeckTable(id)
	if err != nil {
		return err
	}
	if deckID != "" {
		if err := botDeckFitsTable(c, deckID, table.Format); err != nil {
			return err
		}
	}
	tier := strings.ToLower(strings.TrimSpace(body.Tier))
	var own ownKeySeat
	if body.OwnKey {
		if own, err = ownKeyForSeat(c, r, tier, body.Model); err != nil {
			return err
		}
	} else {
		if strings.TrimSpace(body.Model) != "" {
			return httpError(http.StatusBadRequest, "model is only for a seat on your own key (own_key)")
		}
		known := false
		for _, t := range c.Bots.Tiers() {
			if t == tier {
				known = true
				break
			}
		}
		if !known {
			return fmt.Errorf("%w: %q (available: %s)", ErrUnknownBotTier, body.Tier, strings.Join(c.Bots.Tiers(), ", "))
		}
	}

	list, warnings, written, err := resolveDeckSource(r.Context(), c, w, table, format, source)
	if written || err != nil {
		return err
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		meta, gerr := c.Lobby.Get(id)
		if gerr != nil {
			return gerr
		}
		bots := 0
		for _, s := range meta.Players {
			if s.IsBot {
				bots++
			}
		}
		name = fmt.Sprintf("Bot %d", bots+1)
	}
	gameCards := list.ToGameCards()
	var (
		meta     GameMeta
		playerID uuid.UUID
	)
	if body.OwnKey {
		meta, playerID, err = c.Lobby.AddBotOnKey(id, name, tier, deckID, list.Name, gameCards, own.owner, own.model)
	} else {
		meta, playerID, err = c.Lobby.AddBot(id, name, tier, deckID, list.Name, gameCards)
	}
	if err != nil {
		return err
	}
	// Through redactMetaFor, as a seated deck's answer is: the bot's
	// commanders for the table's own people (ADR 0212 phase B2).
	p, _ := auth.PrincipalFromContext(r.Context())
	return writeJSON(w, http.StatusCreated, addBotResponse{
		Game:          redactMetaFor(p, c.isAdmin(p), id, meta),
		PlayerID:      playerID,
		DeckName:      list.Name,
		Warnings:      warnings,
		Unimplemented: game.UnimplementedNames(gameCards),
	})
}

// removeBot handles DELETE /games/{id}/seats/bot/{player}. Added in
// S31 sub-PR 4.
func removeBot(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	if err := botSeatAuthorised(c, r, id); err != nil {
		return err
	}
	playerID, err := uuid.Parse(r.PathValue("player"))
	if err != nil {
		return httpError(http.StatusBadRequest, "invalid player id")
	}
	meta, err := c.Lobby.RemoveBot(id, playerID)
	if err != nil {
		return err
	}
	p, _ := auth.PrincipalFromContext(r.Context())
	return writeJSON(w, http.StatusOK, redactMetaFor(p, c.isAdmin(p), id, meta))
}

// logout asks the authenticator to revoke the caller's credential and
// clears the session cookie. Unauthenticated — we want a client with
// an already-expired token to be able to reach this endpoint to flush
// its cookie without hitting a 401 first. Always returns 204 so the
// client can safely treat the response as idempotent.
//
// The revoke is only as strong as the authenticator. In production
// that is auth.HMACAuthenticator, whose Revoke is advisory (ADR 0044
// decision 3): the token stays valid until it expires, and logout
// ends the session by clearing the cookie here and the client's
// stored copy. TestLogoutWithStatelessSessions pins that. For a
// session with a user, POST /logout/everywhere (revocation.go) is the
// stronger version, and does kill every copy.
func logout(c Config, w http.ResponseWriter, r *http.Request) error {
	if cred := auth.CredentialFromRequest(r); cred != "" {
		// Ignore Revoke errors: the stateless authenticator always
		// returns nil, a stateful one may return "unknown token"
		// which we treat as already-revoked. Either way the client
		// just wants its cookie cleared.
		_ = c.Auth.Revoke(r.Context(), cred)
	}
	clearSessionCookie(c, w)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func me(c Config, w http.ResponseWriter, r *http.Request) error {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	mode := c.adminModeOf(p)
	return writeJSON(w, http.StatusOK, meResponse{
		Principal:       p,
		Admin:           mode.Admin,
		AdminAllowed:    isAllowlisted(c.Admins, p),
		AdminMode:       mode.AdminMode,
		AdminModeEndsAt: mode.AdminModeEndsAt,
	})
}

// meResponse is GET /me: the principal, flattened as it always was,
// plus whether it is an admin right now (ADR 0110 §3 item 4). Admin is
// computed per request and is not part of the token, so the client
// learns it here and nowhere else. The allowlist itself is never
// served.
//
// ADR 0112 §2 item 9 adds the mode. Admin stays the effective answer,
// so every client control that reads it follows the mode. AdminAllowed
// is whether this person may switch admin mode on (on the allowlist;
// persons only, never the shared token). AdminMode is whether it is on,
// and AdminModeEndsAt is when it lapses, in Unix milliseconds, present
// only while it is on.
type meResponse struct {
	auth.Principal
	Admin           bool  `json:"admin"`
	AdminAllowed    bool  `json:"admin_allowed"`
	AdminMode       bool  `json:"admin_mode"`
	AdminModeEndsAt int64 `json:"admin_mode_ends_at,omitempty"`
}

// --- helpers ---

func gameIDFromPath(r *http.Request) (uuid.UUID, error) {
	raw := r.PathValue("id")
	if raw == "" {
		return uuid.Nil, httpError(http.StatusBadRequest, "missing game id")
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, httpError(http.StatusBadRequest, "invalid game id")
	}
	return id, nil
}

// maxJSONBodyBytes caps the request bodies decodeJSON accepts. The
// shapes routed through it (login, create, join, spectate) are a few
// hundred bytes; 64 KiB is generous headroom while denying a hostile
// client an unbounded stream at the decoder. Deck upload has its own
// larger maxDeckBodyBytes limit.
const maxJSONBodyBytes = 64 << 10

// decodeJSON enforces Content-Type: application/json when a body is
// present and rejects unknown fields so typos in request shapes
// surface early. Returns a 400-bearing error (413 when the body
// exceeds maxJSONBodyBytes).
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return httpError(http.StatusBadRequest, "missing body")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return httpError(http.StatusRequestEntityTooLarge, fmt.Sprintf("body exceeds %d-byte limit", maxJSONBodyBytes))
		}
		return httpError(http.StatusBadRequest, fmt.Sprintf("invalid body: %s", err.Error()))
	}
	return nil
}

// decodeJSONString decodes a JSON document already held in memory —
// the `report` part of a multipart bug report. Same strictness as
// decodeJSON (unknown fields rejected) minus the Content-Type and
// body-size concerns, which the multipart parser has already handled.
func decodeJSONString(raw string, dst any) error {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

// writeDeckViolations is the canonical 422 body for deck-upload
// failures: a human-readable summary, the list of fatal violations,
// and any non-fatal warnings (e.g. sideboard contents). All three
// failure modes — unknown card, unsupported mechanic, validation —
// share this schema so the client has one shape to render.
func writeDeckViolations(w http.ResponseWriter, summary string, fatal, warnings []deck.Violation) error {
	body := map[string]any{
		"error":      summary,
		"violations": fatal,
	}
	if len(warnings) > 0 {
		body["warnings"] = warnings
	}
	return writeJSON(w, http.StatusUnprocessableEntity, body)
}

// secureCookies decides the session cookie's Secure attribute.
// CMDCTRL_SECURE_COOKIES, when set non-blank, is an explicit
// truthy/falsy override. Unset, the default follows the deployment's
// own TLS signal: the Discord OAuth redirect URI is configured with
// the public origin, so an https:// prefix there means the server is
// reachable over TLS and the cookie should be Secure. Local http dev
// (no redirect URI, or an http:// one) keeps Secure off so the
// cookie still flows. Read per request, matching the other CMDCTRL
// runtime knobs.
func secureCookies(c Config) bool {
	if v, ok := os.LookupEnv("CMDCTRL_SECURE_COOKIES"); ok && strings.TrimSpace(v) != "" {
		return envflag.Truthy(v)
	}
	return strings.HasPrefix(strings.ToLower(c.Discord.RedirectURI), "https://")
}

// setSessionCookie stamps the browser session cookie that transports
// the credential on subsequent HTTP and same-origin WS requests.
// HttpOnly prevents JS access; SameSite=Lax lets the invite-link
// flow work (top-level navigation). Secure is env-driven via
// secureCookies — prod (HTTPS since S12) gets it by default through
// the https redirect-URI heuristic.
func setSessionCookie(c Config, w http.ResponseWriter, tok string, exp time.Time) {
	ck := &http.Cookie{
		Name:     auth.SessionCookie,
		Value:    tok,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	// Secure unless local plain-http dev (secureCookies).
	if !secureCookies(c) {
		ck.Secure = false
	}
	http.SetCookie(w, ck)
}

// clearSessionCookie emits a Set-Cookie that evicts the browser's
// current session cookie. MaxAge=-1 tells browsers to drop it
// immediately; Expires in the past covers older clients that ignore
// MaxAge. Secure mirrors setSessionCookie so the eviction targets
// the same cookie variant the login flow set.
func clearSessionCookie(c Config, w http.ResponseWriter) {
	ck := &http.Cookie{
		Name:     auth.SessionCookie,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	// Secure unless local plain-http dev (secureCookies).
	if !secureCookies(c) {
		ck.Secure = false
	}
	http.SetCookie(w, ck)
}

// httpStatusError is a lobby-local wrapper that carries an HTTP
// status alongside the message, so writeLobbyError can map sentinels
// to the right code.
type httpStatusError struct {
	code int
	msg  string
}

func (e *httpStatusError) Error() string { return e.msg }

func httpError(code int, msg string) error {
	return &httpStatusError{code: code, msg: msg}
}

// refusalText is an error as its reader sees it: the text without the
// package name a sentinel starts with ("lobby: game is full"). The client
// shows it to a person as it stands.
func refusalText(err error) string {
	msg := err.Error()
	for _, pkg := range []string{"lobby: ", "game: "} {
		if rest, ok := strings.CutPrefix(msg, pkg); ok {
			return rest
		}
	}
	return msg
}

// writeLobbyError translates a handler error into an HTTP status +
// JSON body. Sentinels from the lobby / game / auth packages get
// specific status codes; everything else falls through to 500.
func writeLobbyError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := refusalText(err)

	var (
		se       *httpStatusError
		reserved *SeatsReservedError
		held     *SeatsHeldError
	)
	switch {
	case errors.As(err, &se):
		status = se.code
	case errors.As(err, &reserved):
		// ADR 0215 §3: 409 with a stable code, and when the holds run
		// out, for the client to show in the viewer's zone.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": msg, "code": CodeSeatsReserved,
			"reserved_until": reserved.Until.UnixMilli()})
		return
	case errors.As(err, &held):
		// ADR 0215 §3: the start's confirm. The client asks the host and
		// sends the start again with without_held.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": msg, "code": CodeSeatsHeld, "held": held.Held})
		return
	case errors.Is(err, ErrNoHeldSeat):
		status = http.StatusConflict
	case errors.Is(err, ErrGameNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrDraftNotFound):
		status = http.StatusNotFound
		msg = "draft not found"
	case errors.Is(err, ErrInvalidInvite), errors.Is(err, ErrInvalidReclaim):
		status = http.StatusUnauthorized
	case errors.Is(err, ErrGameFull),
		errors.Is(err, ErrGameStarted),
		errors.Is(err, ErrGameNotInProgress),
		errors.Is(err, ErrSeatTaken),
		errors.Is(err, ErrAlreadySeated),
		errors.Is(err, ErrDeckNotUploaded),
		errors.Is(err, game.ErrNotEnoughPlayers),
		// ADR 0248: a Two-Headed Giant table starts with exactly four
		// seats (CR 810.1) and without Archenemy.
		errors.Is(err, game.ErrTwoHeadedGiantSeats),
		errors.Is(err, game.ErrTwoHeadedGiantArchenemy),
		// ADR 0250: an Emperor table starts with exactly six seats (CR
		// 809.1) and no other seating variant.
		errors.Is(err, game.ErrEmperorSeats),
		errors.Is(err, game.ErrEmperorVariant),
		// ADR 0252: a Star table starts with exactly five seats and no
		// other seating variant.
		errors.Is(err, game.ErrStarSeats),
		errors.Is(err, game.ErrStarVariant),
		// ADR 0216 §2: a Planechase table whose communal planar deck
		// the server cannot build does not start.
		errors.Is(err, game.ErrNoPlanarCards),
		errors.Is(err, game.ErrPlanarDeckTooSmall),
		errors.Is(err, game.ErrPlanarDeckIllegal),
		// ADR 0232 §2: a Vanguard table with no vanguard to deal.
		errors.Is(err, game.ErrNoVanguardCards),
		// S7-21: a Ranks table with no rank to deal.
		errors.Is(err, game.ErrNoRankCards),
		errors.Is(err, game.ErrGameAlreadyStarted),
		errors.Is(err, game.ErrGameNotInLobby):
		status = http.StatusConflict
	case errors.Is(err, ErrPlayerNotInGame):
		status = http.StatusForbidden
	case errors.Is(err, ErrBlockedFromTable), errors.Is(err, ErrBlockedFromWatching):
		// 403 with the stable code the join page matches (#2984).
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg, "code": CodeBlockedFromTable})
		return
	case errors.Is(err, moderation.ErrNameNotAllowed), errors.Is(err, ErrDiscordNameNotAllowed):
		// A name is a request body the caller can fix: 400, like an
		// empty one, with a code the forms match (#2984).
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg, "code": CodeNameNotAllowed})
		return
	case errors.Is(err, ErrNameTaken):
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg, "code": CodeNameTaken})
		return
	case errors.Is(err, ErrNotTableManager), errors.Is(err, ErrNotInviteManager), errors.Is(err, ErrNotSeatManager),
		errors.Is(err, ErrNotSeatArranger):
		status = http.StatusForbidden
	case errors.Is(err, ErrHostIneligible), errors.Is(err, ErrCannotRemoveHost), errors.Is(err, ErrSeatIsBotRoute),
		errors.Is(err, ErrSwapNotSeated),
		errors.Is(err, ErrReportSelf), errors.Is(err, ErrReportTarget):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, ErrReportReasonEmpty):
		status = http.StatusBadRequest
	case errors.Is(err, ErrSpectatorNotWatching), errors.Is(err, ErrBlockNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrNoSpectatorHub):
		status = http.StatusServiceUnavailable
	// ADR 0075 §2.3, the two halves of a refused settings patch. A
	// value outside its range is a malformed request (400); a
	// starting-life change after Start is a well-formed request the
	// game's state cannot satisfy (422), which is the documented
	// rejection and the one a client is expected to pre-empt by
	// disabling the control.
	case errors.Is(err, game.ErrInvalidSetting),
		errors.Is(err, game.ErrArchenemyNotOffered), errors.Is(err, game.ErrBestOfFormat),
		errors.Is(err, game.ErrTwoHeadedGiantNotOffered), errors.Is(err, game.ErrTwoHeadedGiantFormat),
		errors.Is(err, game.ErrEmperorNotOffered), errors.Is(err, game.ErrEmperorFormat),
		errors.Is(err, game.ErrStarNotOffered), errors.Is(err, game.ErrStarFormat),
		errors.Is(err, game.ErrEmperorLayoutNotOffered), errors.Is(err, game.ErrEmperorLayout), errors.Is(err, game.ErrEmperorLayoutCasual):
		status = http.StatusBadRequest
	case errors.Is(err, game.ErrStartingLifeLocked), errors.Is(err, game.ErrFreeMulliganLocked),
		errors.Is(err, game.ErrPlanechaseLocked), errors.Is(err, game.ErrVanguardLocked), errors.Is(err, game.ErrRanksLocked), errors.Is(err, game.ErrArchenemyLocked),
		errors.Is(err, game.ErrTwoHeadedGiantLocked), errors.Is(err, game.ErrEmperorLocked),
		errors.Is(err, game.ErrStarLocked),
		// ADR 0222 §1: a format change the table's state refuses.
		errors.Is(err, game.ErrFormatLocked), errors.Is(err, game.ErrFormatSeats),
		errors.Is(err, game.ErrBestOfLocked),
		errors.Is(err, ErrFormatDecksLoaded), errors.Is(err, ErrDeckWrongFormat),
		// Seam S7-32.
		errors.Is(err, game.ErrCasualLocked), errors.Is(err, ErrCasualDecksLoaded):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, ErrGameNotActiveForSpawn):
		status = http.StatusConflict
	case errors.Is(err, ErrNotABot), errors.Is(err, ErrUnknownBotTier), errors.Is(err, ErrSeatIsBot), errors.Is(err, ErrSeatIsAgent):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, ErrAgentSignedIn):
		status = http.StatusBadRequest
	case errors.Is(err, ErrGameArchived):
		// 409 with the stable code a client matches to say the table
		// was closed (#4564, ADR 0211 §4).
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg, "code": CodeGameClosed})
		return
	case errors.Is(err, ErrTooManyOpenTables):
		status = http.StatusConflict
	case errors.Is(err, ErrRematchNotHost), errors.Is(err, ErrRematchNotAsked):
		status = http.StatusForbidden
	case errors.Is(err, ErrNoRematch):
		status = http.StatusNotFound
	case errors.Is(err, ErrStackPositionNotSeated):
		status = http.StatusForbidden
	case errors.Is(err, ErrBadStackPosition):
		status = http.StatusBadRequest
	case errors.Is(err, ErrStackPositionEnded):
		status = http.StatusConflict
	case errors.Is(err, ErrRematchNotEnded), errors.Is(err, ErrRematchUnavailable), errors.Is(err, ErrRematchOffered),
		errors.Is(err, ErrRematchClosed), errors.Is(err, ErrRematchAccepted):
		status = http.StatusConflict
	case errors.Is(err, ErrCreateRateLimited), errors.Is(err, ErrCreateIPRateLimited):
		status = http.StatusTooManyRequests
	case errors.Is(err, capacity.ErrServerFull):
		// ADR 0148: a stable code the client matches, and a Retry-After
		// so a polite client does not make a full server fuller.
		w.Header().Set("Retry-After", strconv.Itoa(capacity.RetryAfterSeconds))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": capacity.Message, "code": capacity.CodeServerFull})
		return
	case errors.Is(err, ErrTooManyReclaims):
		status = http.StatusTooManyRequests
	case errors.Is(err, ErrEmptyName), errors.Is(err, ErrInvalidInviteKind):
		status = http.StatusBadRequest
	case errors.Is(err, auth.ErrInvalidCredential),
		errors.Is(err, auth.ErrExpiredCredential),
		errors.Is(err, auth.ErrRevokedCredential),
		errors.Is(err, auth.ErrSeatRemoved),
		errors.Is(err, auth.ErrUnknownPrincipal):
		status = http.StatusUnauthorized
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// constantTimeEqual compares two strings in constant time via the
// stdlib primitive (a length mismatch still short-circuits inside
// ConstantTimeCompare — that length signal is fine for admin-token
// comparison).
func constantTimeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// compile-time assertion we haven't dropped context-awareness from
// critical methods.
var _ = context.Background

// formatNames lists the formats this server knows, for an error.
func formatNames() string {
	var names []string
	for _, f := range game.Formats() {
		if f.DraftOnly {
			continue
		}
		names = append(names, string(f.Format))
	}
	return strings.Join(names, ", ")
}

// maxSeatsOfMeta is the seat cap a meta reports: its format's, or the
// global four when it names none.
func maxSeatsOfMeta(m GameMeta) int {
	if m.MaxSeats > 0 {
		return m.MaxSeats
	}
	return game.MaxPlayers
}

// wrongFormatError refuses a named deck at a table of another format
// (ADR 0222 §2), before the deck check would refuse it card by card.
func wrongFormatError(name string, deckFormat, table game.Format) error {
	return fmt.Errorf("%w: %s is a %s deck, and this is a %s table",
		ErrDeckWrongFormat, name, deckFormat.Spec().Name, table.Spec().Name)
}

// botDeckFitsTable is prebuiltFitsTable for the bot deck catalog, whose
// rows name their format as text ("" is Commander).
func botDeckFitsTable(c Config, deckID string, table game.Format) error {
	if c.BotDecks == nil {
		return nil
	}
	info, _, ok := c.BotDecks.Decklist(deckID)
	if !ok {
		return nil
	}
	if f := game.Format(info.Format).Spec().Format; f != table.Spec().Format {
		return wrongFormatError(info.Name, f, table)
	}
	return nil
}

// libraryDeckFormat is the format a saved deck was built for (ADR 0222
// §2). A deck saved before formats existed, and a stored name this
// build does not know, is a Commander deck.
func libraryDeckFormat(d decklibrary.Deck) game.Format {
	return game.Format(d.Format).Spec().Format
}

// wireFormat is a format as the lobby's JSON carries it: omitted for
// Commander, so a Commander table, deck and setup read as they did.
func wireFormat(f game.Format) string {
	if f = f.Spec().Format; f != game.FormatCommander {
		return string(f)
	}
	return ""
}
