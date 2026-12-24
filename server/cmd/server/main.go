// Command server is the cmd_and_ctrl game server. As of S04 it exposes:
//
//	GET  /healthz          — liveness probe
//	POST /admin/login      — exchange admin token for an admin session
//	POST /games            — admin-only: create a new game
//	GET  /games            — authenticated: list games
//	GET  /games/{id}       — authenticated: game metadata
//	POST /games/{id}/join  — public (invite-gated): seat a player + mint session
//	POST /games/{id}/start — authenticated: transition lobby → active
//	GET  /me               — authenticated: echo principal
//	GET  /ws               — WebSocket endpoint speaking the v0 protocol
//
// Configuration is via environment variables:
//
//	CMDCTRL_ADDR          — listen address, default ":8080"
//	CMDCTRL_DATA_DIR      — root for crash-recovery snapshots, default "./data"
//	                        set to empty string to disable disk writes entirely
//	CMDCTRL_ADMIN_TOKEN   — shared secret for the admin login flow. REQUIRED.
//	                        Set to a long random string; anyone with this can
//	                        create games and list the whole lobby.
//	CMDCTRL_SESSION_TTL   — session lifetime, Go duration string (e.g. 12h).
//	                        Default 12h.
//	CMDCTRL_IDENTITY_TTL  — lifetime of the identity-only session a Discord
//	                        sign-in mints (ADR 0051 decision 3), Go
//	                        duration. Default 720h (30 days). Seat,
//	                        spectator and admin sessions keep
//	                        CMDCTRL_SESSION_TTL.
//	CMDCTRL_SESSION_KEY   — HMAC-SHA256 key that signs session tokens, at
//	                        least 32 bytes, distinct from the admin token.
//	                        Set: sessions survive a restart. Unset: sessions
//	                        are in memory and die with the process, with a
//	                        warning on every boot. Too short: boot fails.
//	                        Rotating it logs everyone out.
//	CMDCTRL_IDENTITY_KEY  — AES-256-GCM key (same format as the session key:
//	                        a random string of at least 32 bytes, distinct
//	                        from the admin token and the session key) that
//	                        encrypts Discord refresh tokens in the database
//	                        (ADR 0051 decision 5). Unset: sign-in still
//	                        works, the refresh token is discarded and stored
//	                        as NULL, with a warning on every boot. Too short
//	                        or reused: boot fails. Rotating it makes stored
//	                        refresh tokens unreadable; nothing else breaks.
//	                        With the sign-up gate on it is also what lets a
//	                        renewal re-check the role (ADR 0156 §1 item 5).
//	CMDCTRL_DISCORD_COMMUNITY_GUILD_ID / CMDCTRL_DISCORD_PLAYER_ROLE_ID
//	                      — the sign-up gate (ADR 0156 §1): signing in
//	                        needs this role in this server. Both set: on.
//	                        Neither: off. One alone, or a malformed
//	                        snowflake: boot fails.
//	CMDCTRL_DISCORD_INVITE_URL — the community server's invite, served by
//	                        GET /community. Unset hides it; not an https
//	                        URL: boot fails.
//	CMDCTRL_DISCORD_VOICE_CATEGORY_ID — the category in the community
//	                        server that table voice rooms go in (ADR
//	                        0159). Needs CMDCTRL_DISCORD_COMMUNITY_GUILD_ID
//	                        (boot fails without it, or on a malformed id)
//	                        and the bot token (off without it).
//	CMDCTRL_DISCORD_LFG_CHANNEL_ID / CMDCTRL_DISCORD_LFG_ROLE_ID — the
//	                        #lfg board (ADR 0161): the channel hosts post
//	                        tables to, and the role a new post pings
//	                        (optional). The channel needs the community
//	                        guild; the role needs the channel; a malformed
//	                        id fails the boot. Off without the bot token
//	                        or CMDCTRL_PUBLIC_BASE_URL.
//	CMDCTRL_DISCORD_RESULTS_CHANNEL_ID — the results feed (ADR 0174): the
//	                        channel the bot posts a finished game's
//	                        results to, for the tables whose host opted
//	                        in. Needs the community guild (boot fails
//	                        without it, or on a malformed id) and the bot
//	                        token (off without it).
//	CMDCTRL_DISCORD_BUG_FORUM_ID — the bug report mirror (ADR 0196): the
//	                        forum channel each in-app report filed as an
//	                        issue also opens a thread in, closed when
//	                        the issue closes. Unset: nothing is posted.
//	                        A malformed id fails the boot; off without
//	                        the bot token or an issue-tracker credential.
//	CMDCTRL_SHOP_TCGPLAYER / CMDCTRL_SHOP_CARDKINGDOM — shop link
//	                        templates (ADR 0179), served by GET /config:
//	                        an https URL holding {url} once after the
//	                        host, or {url} first plus &name=value pairs.
//	                        Unset: no shop links. Malformed: boot fails.
//	CMDCTRL_SUPPORT_KOFI / CMDCTRL_SUPPORT_PATREON — optional supporter
//	                        links (#3558), served by GET /config: an
//	                        https URL on ko-fi.com / patreon.com (www
//	                        allowed). Unset: the link is not shown.
//	                        Malformed: boot fails.
//	CMDCTRL_SEED_DEMO   — if "1", seed a 4-player demo game at startup.
//	                        Useful for the gamecli dev loop when you want a
//	                        ready-to-go room without going through the lobby.
//
// Persistent database (S34 sub-PR 1, ADR 0051). Opened at
// <CMDCTRL_DATA_DIR>/db/cmdctrl.sqlite, before RestoreFromDisk runs;
// skipped entirely when CMDCTRL_DATA_DIR is empty, same as every other
// disk-backed store below.
//
//	CMDCTRL_DB_BACKUP_INTERVAL — Go duration between VACUUM INTO backup
//	                              sweeps (db/cmdctrl.backup.sqlite,
//	                              beside the live file). Default 1h.
//	                              <= 0 disables the sweep. This is the
//	                              in-process, same-disk copy only — the
//	                              nightly off-node copy to HomeLab is
//	                              the deploy owner's job, not this
//	                              server's.
//
// Bot seats (S31). The `random` and `heuristic` tiers need nothing;
// `assisted` and `strong` need a model endpoint, and report themselves
// UNAVAILABLE in the picker until one is configured — a bot labelled
// `assisted` that is quietly playing the heuristic is the failure the
// tier system exists to prevent.
//
//	CMDCTRL_OPENAI_ENDPOINT    — an OpenAI-compatible /v1/chat/completions
//	                             server: Ollama, LM Studio, llama.cpp's
//	                             server, vLLM. A URL (e.g.
//	                             http://192.168.1.18:11434), or "1" for a
//	                             stock Ollama on this machine. Setting it
//	                             enables the model tiers and takes
//	                             precedence over the Anthropic key.
//	CMDCTRL_OPENAI_API_KEY     — optional; most local servers need none.
//	CMDCTRL_OPENAI_SEND_THINK  — "0" stops the client sending Ollama's
//	                             `think: false`. Only for a server that
//	                             rejects the field: leaving a hybrid-
//	                             thinking model (qwen3, …) on its default
//	                             spends the whole deadline thinking and
//	                             answers nothing.
//	CMDCTRL_ANTHROPIC_API_KEY  — hosted alternative (falls back to
//	                             ANTHROPIC_API_KEY). CMDCTRL_ANTHROPIC_ENDPOINT
//	                             overrides the API URL.
//	CMDCTRL_BOT_MODEL_DAILY_TOKENS / CMDCTRL_BOT_MODEL_MONTHLY_TOKENS
//	                           — caps on HOSTED model spend, in tokens counted
//	                             from the API's usage fields, per UTC day and
//	                             month (#2980). Default 1000000 / 10000000; 0
//	                             turns a cap off. Over a cap the model tiers
//	                             play the heuristic and leave the picker.
//	                             Persisted in the database. Not applied to a
//	                             local endpoint.
//	CMDCTRL_BOT_MODEL          — model id for routine windows. REQUIRED for a
//	                             local endpoint (the served model's name);
//	                             optional for Anthropic, which has defaults.
//	CMDCTRL_BOT_FRONTIER_MODEL — model id for escalated windows. Defaults to
//	                             CMDCTRL_BOT_MODEL: one local model for both
//	                             slots is a supported configuration.
//	CMDCTRL_BOT_MAX_THINK      — Go duration; the model tiers' hard think
//	                             deadline. Default 2s (5s for `strong`) on a
//	                             hosted model, 20s when a local endpoint is
//	                             configured, because a model that overruns
//	                             the deadline plays the heuristic's move.
//	CMDCTRL_BOT_THINK          — "1" lets the model THINK before it answers a
//	                             decision window (an experiment, #2196; off
//	                             by default). Raises the reply budget to
//	                             CMDCTRL_BOT_MAX_TOKENS (default 8000) and,
//	                             unless CMDCTRL_BOT_MAX_THINK says otherwise,
//	                             the deadline to 120s.
//	CMDCTRL_BOT_MAX_TOKENS     — the decision calls' reply budget in tokens.
//	                             Unset keeps 128 routine / 256 frontier, or
//	                             8000 with CMDCTRL_BOT_THINK on.
//	CMDCTRL_BOT_TEMPERATURE    — the decision calls' sampling temperature, 0
//	                             to 2, on a local endpoint. Unset (the
//	                             default) sends none. Ignored, with a
//	                             warning, on the Anthropic transport.
//	CMDCTRL_BOT_CONTEXT_TOKENS — a local model server's context size in
//	                             tokens. Set, a prompt estimated not to fit
//	                             drops the opponents' graveyards, then the
//	                             decklist. Unset or 0 (the default) never
//	                             shrinks one. Ignored, with a warning, on the
//	                             Anthropic transport.
//	CMDCTRL_BOT_IMPROVISE      — "0" / "off" / "false" turns ADR 0033 §8
//	                             improvisation OFF for the model tiers, which
//	                             have it on by default. With it off, a bot
//	                             that casts a card the engine cannot run
//	                             leaves it having done nothing, for a human
//	                             to apply by hand — which is what every tier
//	                             did before #686.
//	CMDCTRL_BOT_DECISION_LOG   — directory for the per-game bot decision log
//	                             (prompt, reply, ranking, fallback per
//	                             window). Empty (the default) is OFF. The
//	                             file aggregates every bot seat's own view of
//	                             one table, so it is operator-only: never
//	                             served, never attached to a bug report.
//	CMDCTRL_BOT_DECISION_LOG_MODE — escalated (default) | all | model.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/accountdelete"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/adminview"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/budget"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/deckprofile"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/bugstore"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/capacity"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"

	// effects/wire.go's init() populates the S14 EffectResolver /
	// ETBEffectHook / IsCatalogCard callbacks on the game package.
	// Without this import the catalog stays cold and every card falls
	// through to manual sandbox resolution. Named since S35: the
	// table spawner needs the token templates (ADR 0075 §2.4), and
	// this is the one place that knows both the catalog and the
	// lobby's config.
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/tokenart"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/catalog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cubes"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/db"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decklibrary"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deckrequests"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/discord"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/draft"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/drafthistory"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/draftpacks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/draftratings"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/github"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/lobby"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/modelkeys"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/playmat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/pods"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/roadmap"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/shoplinks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/social"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/supportlinks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/tablesetups"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/users"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/usersettings"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/appenv"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/envflag"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

const (
	// scryfallPath is the relative location of the bulk dump inside
	// CMDCTRL_DATA_DIR. Matches scripts/scryfall-refresh.sh.
	scryfallSubdir      = "scryfall"
	scryfallDefaultFile = "default-cards.json"
	// scryfallRolesFile is cmd/cardroles' output beside the dump.
	scryfallRolesFile = "card-roles.json"
	// scryfallSetsFile is Scryfall's set list, written beside the dump
	// by scripts/scryfall-refresh.sh; the catalogue's set picker folds
	// subsets into their parent with it (#4790).
	scryfallSetsFile = "sets.json"
	imagesSubdir     = "images"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	// Dev convenience: warn loudly when deck validation is being
	// skipped. Catches the case where the env var leaks into a
	// production deployment — a WARN on every boot is harder to
	// miss than a quiet behaviour change.
	if os.Getenv("CMDCTRL_DEV_SKIP_DECK_VALIDATION") != "" {
		log.Warn("CMDCTRL_DEV_SKIP_DECK_VALIDATION is set; deck validation is BYPASSED. Do not use in production.")
	}
	// Same family: the e2e suite relaxes the lobby rate limiters via
	// this knob (see lobby.Handler). Loud on boot for the same
	// leaked-into-prod reason.
	if envflag.Truthy(os.Getenv("CMDCTRL_DEV_RELAX_RATE_LIMITS")) {
		log.Warn("CMDCTRL_DEV_RELAX_RATE_LIMITS is set; lobby rate limits are EFFECTIVELY DISABLED. Do not use in production.")
	}

	cfg := loadConfig(log)

	// Say which deployment this is on every boot. The dev banner in
	// the client comes from the same value, so a mismatch between the
	// journal and the browser is the first thing to check when
	// "why is this feature missing on dev" comes up.
	if cfg.Env.IsDev() {
		log.Warn("running in DEVELOP environment; dev-only features are exposed. Never point this at production data.",
			"env", cfg.Env.String(), "features", fmt.Sprintf("%+v", cfg.Features))
	} else {
		log.Info("running in production environment", "env", cfg.Env.String())
	}
	// A CMDCTRL_DEV_* line copied into the prod env file does nothing
	// (appenv refuses to enable features outside dev), but it means
	// someone believes it does — surface it rather than let the
	// misconception sit in the file.
	for _, k := range appenv.StrayProdOverrides(cfg.Env) {
		log.Warn("dev feature override set in a production deployment; it has no effect and should be removed", "var", k)
	}

	// Process-lifetime context: canceled on SIGINT/SIGTERM. Created
	// here, rather than just before srv.Shutdown as before S34, so the
	// database's backup loop (below) can share it and stop on the same
	// signal without its own plumbing.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// The persistent database (ADR 0051, S34 sub-PR 1): people, their
	// games and their decks in later sub-PRs; today just the migrated,
	// WAL-mode file and its backup sweep. Opened and migrated BEFORE
	// RestoreFromDisk below, so a migration failure or a too-new schema
	// (ErrSchemaTooNew) stops the boot before anything reads game state
	// — mirroring game.SnapshotSchemaVersion's refuse-loudly posture.
	//
	// Skipped entirely when CMDCTRL_DATA_DIR is empty, same as the card
	// index, avatar cache and bug-report store below: an empty data dir
	// means "no disk persistence at all" for this deployment.
	var database *db.DB
	if cfg.DataDir != "" {
		var err error
		dbStart := time.Now()
		database, err = db.Open(ctx, cfg.DataDir)
		metrics.BootPhase(metrics.BootPhaseDatabase, time.Since(dbStart))
		if err != nil {
			log.Error("database open/migrate failed", "err", err)
			os.Exit(1)
		}
		log.Info("database opened", "path", database.Path())
		go database.RunBackupLoop(ctx, log, cfg.DBBackupInterval)
		if cfg.DBBackupInterval > 0 {
			log.Info("database backup sweep started", "interval", cfg.DBBackupInterval)
		} else {
			log.Warn("CMDCTRL_DB_BACKUP_INTERVAL <= 0; the in-process backup sweep is disabled")
		}
	} else {
		log.Info("CMDCTRL_DATA_DIR is empty; persistent database disabled")
	}

	// Auth + room manager are global singletons for the lifetime of
	// the process. They outlive individual games.
	//
	// Sessions are HMAC-signed when CMDCTRL_SESSION_KEY is set, so a
	// token survives a deploy (ADR 0044 decision 3, #517). Unset falls
	// back to the in-memory store with a loud warning; a key that is
	// set but too short fails the boot. There is no default key.
	authenticator := newAuthenticator(log, cfg)
	// From here a panic on one table is contained to it (ADR 0244).
	// Before the manager reads what the last process left: the busy
	// markers and the boot restore are part of it.
	contain.Enable()
	mgr := ws.NewRoomManager(log, cfg.DataDir)
	// Before the restore pass, so restored rooms get it too (#3823).
	mgr.SetRestorePointInterval(cfg.RestorePointInterval)
	// The restore pass below is the boot's: it compares the tables it
	// brings back with the previous process's shutdown record, and
	// times each one's first frame (ADR 0195 phase 0, #3037).
	mgr.ArmBootMeasurement()
	// With a database, games / seats / invites are rows (ADR 0051
	// decision 4, S34 sub-PR 3) and RestoreFromDisk imports any
	// lobby/*.json the previous binary left. Without one, the lobby
	// keeps its metadata in memory and nothing about a game survives
	// the process — the same as every other artifact under an empty
	// CMDCTRL_DATA_DIR.
	var l *lobby.Lobby
	if database != nil {
		l = lobby.NewLobbyWithStore(mgr, lobby.NewSQLStore(database))
	} else {
		l = lobby.NewLobby(mgr)
	}

	// People (ADR 0051 decisions 2 and 5, S34 sub-PR 2). A Discord
	// sign-in upserts a users + identities row and the session carries
	// the user's id. Without a database there is nowhere to put them,
	// and sign-in mints a session with a zero UserID, as before.
	userStore, sealer := newUserStore(log, database)
	// ADR 0182: a person's own model key for their AI seats, sealed
	// with the same key. Nil (off) without the database or the key.
	modelKeys := newModelKeys(log, database, sealer)
	// Decks (ADR 0051 decision 7, S34 sub-PR 5): a signed-in player's
	// saved decklists. Without a database there is nowhere to put
	// them, and every principal already carries a zero UserID (see
	// newUserStore above), so nothing ever calls this store.
	deckLibrary := newDeckLibraryStore(database)

	// Per-user revocation (ADR 0051 decision 6, S34 sub-PR 7). Every
	// watermark is read once here; from then on the authenticator
	// answers "has this user revoked this session?" from memory, on
	// every HTTP request and WS upgrade, and the only writes go through
	// revocations itself (logout-everywhere, the admin route), which
	// update the cache as they write. Wrapped BEFORE anything takes a
	// reference to authenticator, so the hub's WS authorizer and the
	// lobby routes all see the same checked one. With no database there
	// is nothing to check: sessions carry no UserID, the authenticator
	// is left as it is, and the two revocation routes answer 503.
	revocations := newRevocations(ctx, log, userStore)
	if revocations != nil {
		authenticator = auth.WithRevocation(authenticator, revocations)
	}
	// A seat the host, the creator or an admin removed from a
	// table stops validating (#2785). Same placement rule as above: wrapped
	// before anything takes a reference to authenticator.
	authenticator = auth.WithSeatCheck(authenticator, l)
	// Admin mode (ADR 0112 §2): an allowlisted person is an admin only
	// while they have switched admin mode on, for 12 hours at a time.
	// Loaded once here and written through on every switch. A failed
	// load is logged and the server boots with everyone in player mode:
	// the safe failure is fewer admins. Signing out everywhere ends it.
	adminModes := newAdminModes(ctx, log, userStore)
	revocations.EndAdminModeOnRevoke(adminModes)
	admins := lobby.NewAdmins(cfg.Admins, adminModes)

	hub := ws.NewHub(log)
	hub.SetManager(mgr)
	// ADR 0216 owner answer 3: the Planechase table option is a dev
	// feature until the plane card batches land. One switch, read by
	// the lobby's settings door and the hub's set_table_settings.
	mgr.SetPlanechaseOffered(cfg.Features.Planechase)
	// The capacity caps (ADR 0148): installed on the lobby and the hub
	// BEFORE RestoreFromDisk, which sizes the boot restore against the
	// load cap.
	l.SetCapacity(cfg.Capacity, hub.Count)
	hub.SetMaxConnections(cfg.Capacity.MaxConns)
	hub.SetDeflate(cfg.WSDeflate)
	log.Info("websocket compression", "var", "CMDCTRL_WS_DEFLATE", "on", cfg.WSDeflate)
	log.Info("capacity caps",
		"max_table_load", cfg.Capacity.MaxLoad,
		"weight_table", cfg.Capacity.TableWeight,
		"weight_human_seat", cfg.Capacity.HumanSeatWeight,
		"weight_bot_seat", cfg.Capacity.BotSeatWeight,
		"max_ws_connections", cfg.Capacity.MaxConns)
	// The admin allowlist (ADR 0110 §3) and admin modes (ADR 0112 §2).
	// The same *Admins goes to the WebSocket authorizer and the lobby
	// routes, so the two can never disagree about who is an admin. It
	// needs a database to mean anything: an allowlisted admin is a
	// signed-in session, and with no database no session carries a user.
	switch n := cfg.Admins.Len(); {
	case n == 0:
		log.Info("admin allowlist empty; only the shared admin token is an admin", "var", lobby.AdminUserIDsEnv)
	case database == nil:
		log.Warn("admin allowlist is set but there is no database, so no session carries a user and the allowlist grants nothing",
			"var", lobby.AdminUserIDsEnv, "count", n)
	default:
		log.Info("admin allowlist loaded", "var", lobby.AdminUserIDsEnv, "count", n)
	}
	hub.SetAuthorizer(&lobby.WSAuthorizer{Auth: authenticator, Admins: admins, Log: log, Archived: l.IsArchived})
	// Admin mode lapses 12 hours after it is switched on. HTTP sees the
	// lapse at the next request; this sweep, once a minute, clears the
	// row and closes the person's admin sockets with 4001 so the admin
	// menu goes away at the table too.
	go lobby.RunAdminModeSweeper(ctx, admins, hub, log, lobby.AdminModeSweepInterval)
	// Player reports are kept for lobby.ReportRetention (90 days, stated
	// on the privacy page). The prune also runs when one is filed or the
	// list is read; this sweep keeps the promise on a quiet server.
	go lobby.RunReportSweeper(ctx, l, log, lobby.ReportSweepInterval)
	// Lobby HTTP mutations (join/deck/start) broadcast through the
	// hub so clients already on the game page see them immediately.
	l.SetStateBroadcaster(hub)
	// ADR 0177: who is away, and moving the table on without them.
	l.SetAwayPresence(hub)
	go l.RunAway(ctx)
	// The rematch offer closes when every human it waits on has left the
	// results screen, which only the hub can see (#3285, ADR 0164).
	l.SetSeatPresence(hub)
	// A practice table the lobby reaps on its own (idle, or replaced
	// by the same person's next one) closes its sockets through the
	// hub, as an operator delete does (ADR 0076 §2.2).
	l.SetEvictor(hub)
	// Playmats (ADR 0128): wired BEFORE RestoreFromDisk so a resumed
	// table's seats get their owners' mats back.
	playmats := newPlaymatService(log, cfg.DataDir, database)
	l.SetPlaymats(playmats)
	// Game statistics (ADR 0165): a record for every stored game that
	// ends. No database, no records.
	l.SetGameStats(newGameStatsStore(database))
	// Table voice rooms (ADR 0159): the manager is attached before
	// RestoreFromDisk, so a resumed table's game view carries its voice
	// state again, and started after it, so its boot reconcile sees
	// every restored table.
	var voiceRooms *lobby.VoiceManager
	if cfg.Voice.Enabled() {
		voiceRooms = lobby.NewVoiceManager(cfg.Voice, log)
		l.SetVoiceManager(voiceRooms)
	}
	// The #lfg board (ADR 0161), wired like the voice rooms: attached
	// before RestoreFromDisk so a resumed table's post is adopted, and
	// started after it. A post is a copy of the invite link, so it
	// needs the public origin the invite DM uses.
	var lfgBoard *lobby.LFGManager
	if cfg.LFG.Enabled() && publicBaseURL() != "" {
		lfgBoard = lobby.NewLFGManager(cfg.LFG, publicBaseURL(), log)
		l.SetLFGManager(lfgBoard)
	}
	// The results feed (ADR 0174): one post when an opted-in game ends,
	// made from the statistics goroutine, so there is nothing to start.
	if cfg.Results.Enabled() {
		l.SetResultsFeed(lobby.NewResultsFeed(cfg.Results, log))
	}
	// The state gauges (ADR 0123 §3): restore points, games, players and
	// WebSocket, read from the rooms, the lobby, the hub and the
	// database at scrape time.
	registerGameMetrics(metrics.Registry, log, mgr, l, hub, database, userStore)
	// S31: bot seats. The manager starts a runner per bot seat when a
	// game starts (and when one is restored below) and stops them
	// when the game is deleted or the process exits; runners
	// broadcast their moves through the hub like any other commit.
	// Wired BEFORE RestoreFromDisk so a resumed game with a bot seat
	// gets its runner back rather than hanging on an empty chair.
	//
	// The POLICY factory is injected further down, after the card
	// index has loaded — the model tiers build their prompts from it.
	// That injection also happens before RestoreFromDisk, so a
	// resumed `heuristic` seat comes back as a heuristic seat.
	bots := aiseat.NewManager(hub, log)
	l.SetBotHost(bots)
	if len(cfg.AllowedOrigins) > 0 {
		hub.SetAllowedOrigins(cfg.AllowedOrigins)
		log.Info("ws allowed-origins configured", "hosts", cfg.AllowedOrigins)
	}

	// Card index + image cache. The Scryfall bulk dump is optional
	// at startup: a missing file logs a warning and the /cards*
	// routes serve 404 / 503 until the next scryfall-refresh run.
	// This keeps the server bootable on a fresh deployment before
	// the cron has landed its first dump.
	cardStart := time.Now()
	cardIdx, imgCache := loadCardAssets(log, cfg.DataDir)
	metrics.BootPhase(metrics.BootPhaseCardIndex, time.Since(cardStart))
	// ADR 0212 phase B2: a seat's commanders are resolved against the
	// index, and RestoreFromDisk below reads a restored table's back
	// from its game, so the lobby gets the index before the restore.
	l.SetCardIndex(cardIdx)
	// #3830: the stack shows an ability's printed text, read from the
	// same index.
	if cardIdx != nil {
		oracletext.SetSource(oracletext.FromIndex(cardIdx))
	}

	// The bot policy factory. This is the line that decides which
	// tiers this deployment can seat: aiseat itself can only build
	// `random` (every policy package imports it, so it cannot import
	// them back — see aiseat.PolicyFactory), and aiseat/tiers, which
	// sits above all of them, can build all four. main is the only
	// place above both, which is why the wiring is here.
	//
	// It runs after the card index because a model tier's prompt
	// carries its own decklist with oracle text, and before
	// RestoreFromDisk because a restored bot seat relaunches its
	// runner and must get the policy its tier names.
	var ownKeys tiers.OwnKeyClients
	if modelKeys != nil {
		ownKeys = modelKeys
	}
	botPolicies, botBudget := botFactory(log, cfg, cardIdx, database, ownKeys)
	bots.SetPolicyFactory(botPolicies)
	// The bot watch gauges: a wedged bot seat and the model spend caps.
	registerBotMetrics(metrics.Registry, bots, botBudget)
	// The decision log, when an operator asked for one. Off by
	// default; a failure to open the directory is logged and the
	// server boots without it, because a diagnostic is never worth a
	// refused boot.
	if cfg.BotDecisionLog != "" {
		dl, err := decisionlog.New(decisionlog.Options{
			Dir:  cfg.BotDecisionLog,
			Mode: cfg.BotDecisionLogMode,
			Log:  log,
		})
		if err != nil {
			log.Error("bot decision log could not be started; bots play without one", "err", err)
		} else {
			bots.SetDecisionLogger(dl.DecisionLogger())
			log.Warn("BOT DECISION LOG IS ON: every bot seat's own view of every game is written to disk. Operator-only — it is never served and must never be attached to a bug report.",
				"dir", dl.Dir(), "mode", string(dl.Mode()))
		}
	}

	// Restore games that were live when the previous process exited.
	// This is the read half of persistence — see internal/game/
	// snapshot.go and internal/ws/persist.go.
	//
	// It runs here, before any route is registered, so no client can
	// observe a half-built lobby. It runs after the card assets load
	// because a restored board is projected through the same view
	// path a live one is; the card-effect catalog it also needs is
	// wired by the effects package's init, which has already fired.
	//
	// A game this binary cannot rebuild is abandoned rather than
	// guessed at — the players get the "game not found" they would
	// have got from any restart before this feature existed. Nothing
	// here is fatal: a bad restore point must never stop a boot.
	//
	// NOTE: auth sessions survive a restart only when
	// CMDCTRL_SESSION_KEY is set (auth.HMACAuthenticator). Without it
	// they are in memory and die with the process, and players
	// re-authenticate through their invite link. That link is why
	// lobby metadata is persisted alongside the engine snapshot.
	//
	// The Scryfall lookup is wired first: a restore point written
	// before #683 has no Card.VariableToughness, and restore
	// recomputes it from the printing (game/snapshot_backfill.go).
	// With no index it falls back to the pre-#683 rule.
	game.PrintedVariableToughness = deck.PrintedVariableToughness(cardIdx)
	// ADR 0078: resolve a Scryfall TOKEN PRINTING id for each token as
	// it is created, so the client has art instead of a name-fallback
	// card. Same nil-idx shape as the line above — a server with no
	// Scryfall index at all leaves TokenArtResolver nil, and every
	// token keeps today's text rendering.
	game.TokenArtResolver = tokenart.HookFunc(cardIdx, log)
	// S82 GAP9 (Q25 b): what a token's art shows is its printing's
	// illustration's Tagger tags (cards/art_tags.json). With no index the
	// hook stays nil, and only a token with no printed art is known.
	game.PrintingArtTags = cards.PrintingArtTagsHook(cardIdx)
	// ADR 0198: a player whose deck seated no sideboard takes "a card
	// you own from outside the game" from the card database. With no
	// index the hook stays nil and such a player has nothing outside the
	// game, which is ADR 0191's behaviour.
	// ADR 0216 §2: the same collection is the Planechase communal
	// planar deck's source, a separate reader of the planar rows the
	// pool above excludes. With no index a Planechase table refuses to
	// start (game.ErrNoPlanarCards).
	if cardIdx != nil {
		col := deck.NewCollection(cardIdx)
		game.OutsideCollection = col
		game.PlanarCards = col
		// ADR 0232 §5: and the Vanguard option's vanguards.
		game.VanguardCards = col
		// S7-21: and the Ranks option's Rank cards.
		game.RankCards = col
		// ADR 0231 §3: and an Archenemy table's scheme deck.
		game.SchemeCards = col
		// #6257: Spy Kit's "all names of nonlegendary creature cards"
		// asks the same database which names those are.
		game.NonlegendaryCreatureCardName = col.IsNonlegendaryCreatureCardName
		// S11-14: Omnipresent Impostor's "all card names" asks it too.
		game.CardNameInReference = col.IsCardName
		// #6097: Psychic Paper's "choose a creature card name" is checked
		// against, and searched in, the same database.
		game.CreatureCardNames = col
		// S8-35 (#6479): "choose an artist" is checked against, and
		// searched in, the artists the same database credits, and "the
		// chosen word in its rules text" reads its Oracle text.
		game.Artists = col
		game.OracleRulesText = col.OracleRulesText
		// S11-04 (#6479): "the symbol of your choice" is checked against,
		// and searched in, the sets the same database's printings come from.
		game.Sets = col
		// S11-15 (#6479, Q32 (a)): The Fact Checker's type-line answer is
		// checked against, and searched in, the type lines it prints.
		game.TypeLines = col
		// S8-12: the facts of a card's oracle text (counter kinds named,
		// keywords and ability words, tokens, die rolls, capital letters)
		// and Mise's "choose a nonland card name", from the same database.
		game.OracleTextFacts = col
		// Discord, Lord of Disharmony's random nonland card name is chosen
		// from every nonland card the catalog implements (ADR 0099's
		// 2026-11-30 amendment).
		game.CatalogNonlandCardNames = col.CatalogNonlandCardNames
		// S7-17 (#6479): "conjure a random creature card with mana value
		// X" draws from the same catalog (the owner's answer to Q2).
		game.CatalogCardPool = col
	}
	// Timed and logged unconditionally (#524): the strong hypothesis
	// on #515 is that startup — not this restore pass — dominates the
	// restart window, and that hypothesis needs a number rather than
	// a guess. This is the boot-side half of the pair; the shutdown
	// census logged below, at SIGTERM, is the other half.
	restoreStart := time.Now()
	n := l.RestoreFromDisk(log)
	metrics.BootPhase(metrics.BootPhaseRestore, time.Since(restoreStart))
	log.Info("restore from disk complete", "duration", time.Since(restoreStart).Round(time.Millisecond).String(), "resumed", n)
	// ADR 0211: the idle sweep closes unstarted tables, abandoned games
	// and games left to their bots. After the restore, so every table it
	// may close is resident and has its residency grace.
	metrics.SetIdleAfter(cfg.Capacity.IdleLobbyAfter.Seconds(), cfg.Capacity.IdleGameAfter.Seconds(), cfg.Capacity.IdleBotsAfter.Seconds())
	log.Info("idle cleanup",
		"lobby_table_after", cfg.Capacity.IdleLobbyAfter.String(),
		"game_after", cfg.Capacity.IdleGameAfter.String(),
		"bots_after", cfg.Capacity.IdleBotsAfter.String())
	go l.RunIdle(ctx)
	if voiceRooms != nil {
		voiceRooms.Start(ctx)
	}
	if lfgBoard != nil {
		lfgBoard.Start(ctx)
	}

	// Optional demo game for the gamecli dev path. Creates a game
	// directly (bypassing the lobby's invite flow) so you can dial
	// the ws endpoint with any admin token and a ?game=<demo-id>
	// query param.
	if cfg.SeedDemo {
		g := seedDemoGame(log)
		mgr.Create(g)
		log.Info("seeded demo game", "id", g.ID.String())
	}

	discordCfg := discord.ConfigFromEnv()
	discordCfg.Gate = cfg.Gate
	if discordCfg.Enabled() {
		log.Info("discord oauth enabled", "redirect_uri", discordCfg.RedirectURI)
	} else {
		log.Info("discord oauth disabled — set CMDCTRL_DISCORD_CLIENT_ID/SECRET/REDIRECT_URI to enable")
	}
	// ADR 0156 §1: said once, either way, like the DM invites below.
	switch {
	case !cfg.Gate.Enabled():
		log.Info("sign-up gate off: any Discord account may sign in; set "+
			discord.CommunityGuildEnv+" and "+discord.PlayerRoleEnv+" to require the admitting role",
			"vars", []string{discord.CommunityGuildEnv, discord.PlayerRoleEnv})
	case database == nil:
		log.Warn("sign-up gate on with no user database: sign-in is checked, but nothing can be re-checked at renewal")
	default:
		log.Info("sign-up gate on: signing in needs the admitting role in the community server, re-checked at renewal",
			"scopes", discordCfg.Scopes())
	}
	if cfg.CommunityInviteURL == "" {
		log.Info("community invite unset: the client hides its Discord links", "var", discord.InviteURLEnv)
	}
	// ADR 0159 §7: said once, either way.
	switch {
	case cfg.Voice.Enabled():
		log.Info("table voice rooms on: hosts may give a table a private room in the community server",
			"var", discord.VoiceCategoryEnv)
	case cfg.Voice.MissingToken():
		log.Info("table voice rooms off: "+discord.VoiceCategoryEnv+" is set but "+discord.BotTokenEnv+
			" is not (it is provisioned on production only)", "var", discord.BotTokenEnv)
	default:
		log.Info("table voice rooms off; set "+discord.VoiceCategoryEnv+" to enable", "var", discord.VoiceCategoryEnv)
	}
	// ADR 0174 §6: said once, either way.
	switch {
	case cfg.Results.Enabled():
		log.Info("results feed on: hosts may opt a table in to a results post when its game ends",
			"var", discord.ResultsChannelEnv)
	case cfg.Results.MissingToken():
		log.Info("results feed off: "+discord.ResultsChannelEnv+" is set but "+discord.BotTokenEnv+
			" is not (it is provisioned on production only)", "var", discord.BotTokenEnv)
	default:
		log.Info("results feed off; set "+discord.ResultsChannelEnv+" to enable", "var", discord.ResultsChannelEnv)
	}
	// ADR 0179: said once, either way.
	if len(cfg.Shops) == 0 {
		log.Info("shop links off: no CMDCTRL_SHOP_* template is set, so the client renders none")
	} else {
		ids := make([]string, 0, len(cfg.Shops))
		for _, s := range cfg.Shops {
			ids = append(ids, s.ID)
		}
		log.Info("shop links on outside games", "shops", strings.Join(ids, ","))
	}
	// #3558: said once, either way.
	if cfg.Support == (supportlinks.Links{}) {
		log.Info("support links off: no CMDCTRL_SUPPORT_* link is set, so the funding page shows none")
	} else {
		log.Info("support links on", "kofi", cfg.Support.Kofi != "", "patreon", cfg.Support.Patreon != "")
	}
	// ADR 0161 §7: said once, either way.
	switch {
	case cfg.LFG.Enabled() && publicBaseURL() == "":
		log.Warn("#lfg board off: a post is a copy of the invite link, which needs CMDCTRL_PUBLIC_BASE_URL (or CMDCTRL_CLIENT_BASE_URL)",
			"var", discord.LFGChannelEnv)
	case cfg.LFG.Enabled() && cfg.LFG.RoleID == "":
		log.Info("#lfg board on: hosts may post a table; "+discord.LFGRoleEnv+" is unset, so posts ping nobody",
			"var", discord.LFGChannelEnv)
	case cfg.LFG.Enabled():
		log.Info("#lfg board on: hosts may post a table, and a new post pings the LFG role",
			"var", discord.LFGChannelEnv)
	case cfg.LFG.MissingToken():
		log.Info("#lfg board off: "+discord.LFGChannelEnv+" is set but "+discord.BotTokenEnv+
			" is not (it is provisioned on production only)", "var", discord.BotTokenEnv)
	default:
		log.Info("#lfg board off; set "+discord.LFGChannelEnv+" to enable", "var", discord.LFGChannelEnv)
	}

	// The bot token the server itself uses for direct-message invites
	// (ADR 0051 decision 5, S34 sub-PR 6). Separate from the gateway
	// bot's own copy in /etc/cmd_and_ctrl/bot.env: this one is read
	// from the SERVER's env file, and nothing else on the server reads
	// it. Unset is a supported state and must never fall open — the
	// route answers 503 naming the variable, every other route is
	// unchanged — so it is said once here, at boot, either way.
	discordBot := discord.BotFromEnv(os.Getenv)
	if discordBot.Enabled() {
		log.Info("discord DM invites enabled", "env", discord.BotTokenEnv)
	} else {
		log.Info("discord DM invites disabled — POST /games/{id}/invites/dm returns 503; set "+
			discord.BotTokenEnv+" to enable", "env", discord.BotTokenEnv)
	}

	// Avatar cache lives under the same data dir as the scryfall
	// index and replay dumps. Empty DataDir disables the cache —
	// the /avatars endpoint will then 503 and the client falls
	// back to its initials placeholder.
	var avatarDir string
	if cfg.DataDir != "" {
		avatarDir = filepath.Join(cfg.DataDir, "avatars")
	}
	avatarCache := discord.NewAvatarCache(avatarDir, nil)

	// Bug reporting (in-app "report a bug" button → GitHub issue).
	// No credential = feature off; the client hides the button via
	// GET /bugreport/config. The credential is a GitHub App installed
	// on the one repo with Issues: read and write (#3493), so issues
	// are authored by its bot; or, the older way, a fine-grained PAT
	// with Issues:write (ADR 0017), which files them as its owner. The
	// app wins when both are set.
	//
	// The same client files ADR 0095's deck requests (POST
	// /deck-requests), which also need the database for their rate
	// limit and deduplication. Either missing = that route 503s.
	var (
		bugReporter      lobby.BugReporter
		deckRequestFiler lobby.DeckRequestFiler
	)
	ghRepo := os.Getenv("CMDCTRL_GITHUB_REPO")
	if ghRepo == "" {
		ghRepo = "krakenhavoc/cmd_and_ctrl"
	}
	ghApp, err := githubAppFromEnv(os.Getenv)
	if err != nil {
		// A half-set or broken app config is a mistake to fix, not a
		// reason to quietly file as the PAT's owner instead.
		log.Error("github app config", "err", err)
		os.Exit(1)
	}
	switch ghToken := os.Getenv("CMDCTRL_GITHUB_TOKEN"); {
	case ghApp != nil:
		gh := github.NewAppClient(ghApp, ghRepo)
		bugReporter = gh
		deckRequestFiler = gh
		log.Info("bug reporting and deck requests enabled, as the GitHub App", "repo", ghRepo)
	case ghToken != "":
		gh := github.NewClient(ghToken, ghRepo)
		bugReporter = gh
		deckRequestFiler = gh
		log.Info("bug reporting and deck requests enabled, as the PAT's owner", "repo", ghRepo)
	default:
		log.Info("bug reporting and deck requests disabled — set CMDCTRL_GITHUB_APP_* (or CMDCTRL_GITHUB_TOKEN) to enable")
	}

	// Bug-report artifacts: screenshots and pinned replays, under the
	// same data dir as the scryfall index, avatars, and replay dumps.
	//
	// Attachments additionally need a PUBLIC base URL, because a
	// GitHub issue can only render an image it can fetch — see ADR
	// 0017 §6. There is deliberately no default: a wrong origin
	// produces issues full of broken images, which is worse than a
	// deploy where the modal simply doesn't offer file upload.
	var bugDir string
	if cfg.DataDir != "" {
		bugDir = filepath.Join(cfg.DataDir, "bugreports")
	}
	publicBase := publicBaseURL()
	// The same origin is what a DM invite's link is built against. A
	// bot token with nowhere to point it still cannot send: the route
	// 503s naming this variable rather than DMing a broken link.
	if discordBot.Enabled() && publicBase == "" {
		log.Warn("discord DM invites cannot send — set CMDCTRL_PUBLIC_BASE_URL (or CMDCTRL_CLIENT_BASE_URL) " +
			"so the invite link has an origin; POST /games/{id}/invites/dm returns 503 until then")
	}
	// ADR 0213 §6: presence's heartbeats and, from slice 5, its in-app
	// invites. Made here so the notifier can ask who is on the site.
	sitePresence := lobby.NewPresence()
	notifications, notifier := startNotifier(ctx, log, discordBot, publicBase, database, l, hub, userStore, sitePresence)
	bugStore := bugstore.New(bugDir, publicBase)
	if bugStore.Enabled() {
		if bugStore.AttachmentsEnabled() {
			log.Info("bug report attachments enabled", "dir", bugDir, "public_base_url", publicBase)
		} else {
			log.Info("bug report attachment hosting disabled — set CMDCTRL_PUBLIC_BASE_URL to enable screenshots; replay pinning remains enabled", "dir", bugDir)
		}
		// Enforce retention once at boot as well as after each report,
		// so a server that files nothing for months still reclaims the
		// artifacts of the reports it filed before.
		if n, err := bugStore.Prune(bugstore.DefaultRetention, bugstore.DefaultMaxStoreBytes); err != nil {
			log.Warn("pruning old bug reports failed", "err", err)
		} else if n > 0 {
			log.Info("pruned expired bug reports", "count", n)
		}
	} else if bugReporter != nil {
		log.Info("bug report attachments disabled — needs CMDCTRL_DATA_DIR and CMDCTRL_PUBLIC_BASE_URL; text reports still work")
	}

	// The bug report mirror (ADR 0196): a Discord forum post for each
	// report filed as an issue, closed when the issue closes. It reads
	// issue state through the same client that files them, so it needs
	// one; without it, or without the forum, nothing is posted.
	var bugForum *lobby.BugForum
	switch {
	case cfg.BugForum.Enabled():
		if issues, ok := bugReporter.(lobby.BugIssueReader); ok {
			bugForum = lobby.NewBugForum(cfg.BugForum, issues, log)
			bugForum.Start(ctx)
			log.Info("bug report mirror on: filed reports also open a Discord forum thread", "var", discord.BugForumEnv)
		} else {
			log.Warn("bug report mirror off: "+discord.BugForumEnv+" is set but bug reporting is disabled (no issue-tracker credential)",
				"var", discord.BugForumEnv)
		}
	case cfg.BugForum.MissingToken():
		log.Info("bug report mirror off: "+discord.BugForumEnv+" is set but "+discord.BotTokenEnv+
			" is not (it is provisioned on production only)", "var", discord.BotTokenEnv)
	default:
		log.Info("bug report mirror off; set "+discord.BugForumEnv+" to enable", "var", discord.BugForumEnv)
	}

	// The mod log (ADR 0156's 2026-10-16 amendment, #3325): player
	// reports and admin actions posted to a private channel. Its links
	// into the admin view use the public origin; without one, entries
	// are posted without links.
	var modLog *lobby.ModLog
	switch {
	case cfg.ModLog.Enabled():
		modLog = lobby.NewModLog(cfg.ModLog, publicBase, log)
		log.Info("mod log on: player reports and admin actions are posted to a Discord channel", "var", discord.ModLogChannelEnv)
	case cfg.ModLog.MissingToken():
		log.Info("mod log off: "+discord.ModLogChannelEnv+" is set but "+discord.BotTokenEnv+
			" is not (it is provisioned on production only)", "var", discord.BotTokenEnv)
	default:
		log.Info("mod log off; set "+discord.ModLogChannelEnv+" to enable", "var", discord.ModLogChannelEnv)
	}

	// Friends and blocks (ADR 0213), and pods (ADR 0220), which read
	// friendships and blocks through the same store. Pod invites last
	// 30 days, a link 7 and a dismissal 180; the reads skip what has
	// expired, and this sweep deletes it on a quiet server, as the
	// privacy notice says.
	socialStore := newSocialStore(database)
	podStore := newPodStore(database, socialStore)
	if podStore != nil {
		go pods.RunSweeper(ctx, podStore, log, pods.SweepEvery)
	}

	// Discord Linked Roles (ADR 0163): said once, either way.
	linkedRoles := startLinkedRoles(ctx, log, cfg.LinkedRoles, discordCfg, database, userStore)
	if linkedRoles != nil {
		l.SetLinkedRoles(linkedRoles)
	}

	// One draftable-set list for GET /draft/sets, the draft's own set
	// check and the draft image route (ADR 0222 §4, §5).
	draftSets := draftpacks.NewLister(cardIdx)
	// The draft bots rate cards from this index and the catalog
	// (ADR 0222 §7, #5439).
	draft.UseCards(cardIdx)
	// 17Lands' card ratings, embedded in the binary: the bots draft by
	// them and the draft screens show them, with credit (ADR 0222 §7,
	// #5703). A set with no file uses the in-house rating.
	draftRatings := draftratings.MustLoad()
	draftRatings.Bind(cardIdx)
	draft.UseRatings(draftRatings)
	// A signed-in person's finished drafts (ADR 0222 §9, migration
	// 0038). With no database nothing is kept and the list is empty.
	var draftHistory drafthistory.Store
	if database != nil {
		store := drafthistory.NewSQLStore(database)
		draftHistory = store
		l.SetDraftRecorder(store)
	}
	// A signed-in person's saved cubes (ADR 0222 §8, migration 0039).
	// With no database there are none, and no cube can be drafted.
	var cubeStore cubes.Store
	if database != nil {
		cubeStore = cubes.NewSQLStore(database)
	}
	lobbyCfg := lobby.Config{
		Presence:     sitePresence,
		Lobby:        l,
		DraftSets:    draftSets,
		DraftHub:     hub,
		DraftHistory: draftHistory,
		Cubes:        cubeStore,
		Auth:         authenticator,
		AdminToken:   cfg.AdminToken,
		Admins:       admins,
		SessionTTL:   cfg.SessionTTL,
		IdentityTTL:  cfg.IdentityTTL,
		Env:          cfg.Env,
		Features:     cfg.Features,
		Cards:        cardIdx,
		Tokens:       effects.Tokens(),
		Evictor:      hub,
		Capacity:     cfg.Capacity,
		Discord:      discordCfg,
		DiscordBot:   discordBot,
		// GET /community (ADR 0156 §6).
		CommunityInviteURL: cfg.CommunityInviteURL,
		// GET /config's shop link templates (ADR 0179).
		Shops: cfg.Shops,
		// GET /config's supporter links (#3558).
		Support: cfg.Support,
		// Table voice rooms (ADR 0159).
		DiscordVoice: cfg.Voice,
		// The DM invite's link is built against the same public origin
		// bug-report attachments use, and for the same reason there is
		// no default: a wrong origin produces a DM full of dead links.
		InviteBaseURL:     publicBase,
		DiscordStateStore: discord.NewStateStore(),
		DiscordAvatars:    avatarCache,
		Users:             userStore,
		Revocations:       lobbyRevoker(revocations),
		SessionEvictor:    hub,
		SeatEvictor:       hub,
		SpectatorHub:      hub,
		AdminSockets:      hub,
		LiveSockets:       hub,
		DeckLibrary:       deckLibrary,
		UserSettings:      newUserSettingsStore(database),
		Notifications:     notifications,
		ModelKeys:         modelKeys,
		Playmats:          playmats,
		TableSetups:       newTableSetupStore(database),
		Accounts:          newAccountDeleter(database, cfg.DataDir),
		BugReporter:       bugReporter,
		BugStore:          bugStore,
		BugForum:          bugForum,
		ModLog:            modLog,
		LinkedRoles:       lobbyLinkedRoles(linkedRoles),
		DeckRequestFiler:  deckRequestFiler,
		DeckRequests:      newDeckRequestStore(database),
		AdminViews:        newAdminViewStore(database),
		StatsPrefs:        newStatsPrefsStore(database),
		Social:            socialStore,
		Pods:              podStore,
		AdvancedStats:     newAdvancedStatsStore(database),
		PodStats:          newPodStatsStore(database),
		Log:               log,
		Bots:              bots,
		BotBudget:         botBudget,
		// The four curated archetype decks from S31 sub-PR 5. This
		// replaced aiseat.PlaceholderDecks() — the ninety-nine
		// Mountains stand-in sub-PR 4 shipped while the real decks
		// were still being built. See botdecks.go.
		BotDecks: botDeckCatalog{},
		// Scheduled tables (ADR 0215 slice 2), nil with no database.
		Schedule: newScheduleStore(database),
	}
	// ADR 0213 slice 5: the "Friend requests and invites" DMs ride the
	// notifier, when there is one (never a typed nil in the interface).
	if notifier != nil {
		lobbyCfg.FriendDMs = notifier
	}
	// ADR 0213 slice 6: friends see the Discord status of a member who
	// turned it on, forwarded by the bot. Off unless set to 1; the bot
	// reads the same variable and asks Discord for the Presence intent.
	lobbyCfg.DiscordPresence = strings.TrimSpace(os.Getenv(lobby.DiscordPresenceEnv)) == "1"
	if lobbyCfg.DiscordPresence {
		if database == nil {
			log.Warn("discord status off: " + lobby.DiscordPresenceEnv + " is set, but there is no database to keep the switch in")
		} else {
			log.Info("discord status on: members who turn it on have their Discord status shown to their friends")
		}
	}
	// ADR 0215: the scheduler opens each plan's doors 15 minutes before
	// its start and runs its held seats. After the restore, so its first
	// tick puts the holds back on the restored tables; it needs the
	// Config for the bots and the last setup.
	go l.RunSchedule(ctx, lobbyCfg)
	// Finished replays are compressed in the background (#7511). After the
	// restore, so a table that came back is known to be in play.
	go mgr.CompressReplays(ctx)
	// ADR 0215 §4: each scheduled table mirrored as a Discord Scheduled
	// Event. It needs the plans (a database), the bot token and the
	// public origin the event links to; its boot pass lists the guild's
	// events and ends the bot's orphans.
	switch {
	case cfg.Events.Enabled() && lobbyCfg.Schedule != nil && publicBaseURL() != "":
		evm := lobby.NewScheduledEventManager(cfg.Events, lobbyCfg.Schedule, publicBaseURL(), modLog, log)
		if lobbyCfg.Social != nil {
			evm.SetBlocks(lobbyCfg.Social)
		}
		l.SetScheduledEventManager(evm)
		evm.Start(ctx)
		log.Info("scheduled events on: scheduled tables are mirrored as Discord events", "var", discord.ScheduledEventsEnv)
	case cfg.Events.Enabled():
		log.Info("scheduled events off: they need a database and CMDCTRL_PUBLIC_BASE_URL for the event's link", "var", discord.ScheduledEventsEnv)
	case cfg.Events.MissingToken():
		log.Info("scheduled events off: "+discord.ScheduledEventsEnv+" is set but "+discord.BotTokenEnv+
			" is not (it is provisioned on production only)", "var", discord.BotTokenEnv)
	default:
		log.Info("scheduled events off; set "+discord.ScheduledEventsEnv+"=1 to enable", "var", discord.ScheduledEventsEnv)
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           newPublicHandler(hub, authenticator, cardIdx, imgCache, draftSets, lobby.Handler(lobbyCfg)),
		ReadHeaderTimeout: 5 * time.Second,
		// Reap idle keep-alive connections so abandoned sockets don't
		// pin fds indefinitely. NO WriteTimeout on purpose: it would
		// sever long-lived WebSockets and replay streams mid-flight.
		IdleTimeout: 120 * time.Second,
	}

	metricsSrv := startMetrics(log, cfg.MetricsAddr)

	go func() {
		// Bind first, so "ready" is the instant a connection can be
		// accepted, and say how long the boot took (#3037).
		addr := srv.Addr
		if addr == "" {
			addr = ":http"
		}
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			log.Error("server failed", "err", err)
			stop()
			return
		}
		ready := metrics.BootReady()
		log.Info("server listening", "addr", cfg.Addr, "data_dir", cfg.DataDir,
			"ready_after", ready.Round(time.Millisecond).String())
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Order matters: close the HTTP listener first so no new WebSocket
	// upgrades can slip in after we've taken a snapshot of live clients.
	// ServeWS is a hijacking handler that returns immediately after
	// spawning its pumps, so srv.Shutdown itself completes quickly —
	// it's the act of closing the listener that we need.
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("http shutdown", "err", err)
	}
	if metricsSrv != nil {
		if err := metricsSrv.Shutdown(shutdownCtx); err != nil {
			log.Error("metrics listener shutdown", "err", err)
		}
	}

	// Log what this restart costs each live table, before the hub
	// closes any of them (ADR 0044 decision 1, #524). This is a read
	// of already-held state — no disk writes, no capture — so it
	// cannot make the shutdown grace period any less safe. archived
	// looks the game up in the lobby (a fact ws itself does not know)
	// so an archived table's line says so rather than reading as an
	// abandoned live one.
	//
	// First, write every room's pending restore point (#3823): the
	// rate limit holds the newest clean state back for up to the
	// interval, and a restart must not rewind a table past it. Then the
	// census reads what is really on disk.
	archived := func(id uuid.UUID) bool {
		meta, err := l.Get(id)
		return err == nil && meta.Archived()
	}
	flushes := mgr.FlushRestorePoints()
	ws.LogShutdownCensus(log, mgr.List(), archived)

	hub.Shutdown(shutdownCtx)
	bots.Shutdown()
	// Again, now that no socket or bot can commit: a move that landed
	// between the first flush and the hub closing is written too.
	flushes = flushes.Then(mgr.FlushRestorePoints())
	// What this process leaves for the next boot to compare (#3037): per
	// table, its last commit and whether its restore point was flushed.
	// A process cannot be scraped once it has stopped, so the boot that
	// follows turns this into the cmdctrl_boot_* rewind metrics.
	rec := mgr.NewShutdownRecord(time.Now(), flushes, archived)
	if err := mgr.WriteShutdownRecord(rec); err != nil {
		log.Warn("shutdown record not written; the next boot cannot say how far tables rewound", "err", err)
	} else {
		ws.LogShutdownRecord(log, rec)
	}
	if database != nil {
		if err := database.Close(); err != nil {
			log.Error("database close", "err", err)
		}
	}
	log.Info("server stopped")
}

// startMetrics serves metrics.Registry on addr, its own loopback-only
// listener (ADR 0123 §2), and returns the server to shut down. Empty
// addr is off, and returns nil.
//
// loadConfig has already refused a non-loopback address. A bound
// address that turns out not to be loopback (a "localhost" that
// resolves elsewhere) is refused the same way: the boot fails. Any
// other failure to bind (the port is taken) is logged and the game
// serves without metrics, because the game must not depend on its
// monitor; the monitor sees the gap as ServerNotReporting.
func startMetrics(log *slog.Logger, addr string) *http.Server {
	if addr == "" {
		log.Info("metrics listener off; set " + metrics.AddrEnv + " to a loopback address to enable")
		return nil
	}
	ln, err := metrics.Listen(addr)
	if errors.Is(err, metrics.ErrNotLoopback) {
		log.Error("metrics listener refused", "var", metrics.AddrEnv, "err", err)
		os.Exit(1)
	}
	if err != nil {
		log.Error("metrics listener could not bind; serving without metrics", "var", metrics.AddrEnv, "addr", addr, "err", err)
		return nil
	}
	srv := metrics.NewServer(metrics.Registry, log)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("metrics listener failed", "err", err)
		}
	}()
	log.Info("metrics listening", "addr", ln.Addr().String(), "var", metrics.AddrEnv)
	return srv
}

// wsRoute is the WebSocket's pattern: counted, but not timed, since its
// duration is a session's length (ADR 0123 §3).
const wsRoute = "GET /ws"

// newPublicHandler is the public mux on :8080, wrapped in the HTTP
// metrics (ADR 0123 §3): every route here and in the lobby, card,
// catalog and roadmap muxes is labelled with its own pattern. /metrics
// is NOT here and must never be: it is served on its own loopback-only
// listener (metrics.NewServer), so no change to these routes or to
// Caddy's @api matcher can expose it.
func newPublicHandler(hub *ws.Hub, authenticator auth.Authenticator, cardIdx *cards.Index, imgCache *cards.ImageCache, draftSets *draftpacks.Lister, lobbyHandler http.Handler) http.Handler {
	mux := metrics.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc(wsRoute, hub.ServeWS)
	// Printing metadata is public card data, like /catalog. The scoped
	// route performs no CDN fetch; the general image proxy keeps auth.
	mux.Handle("GET /cards/{id}/printings", cards.Handler(cardIdx, imgCache))
	mux.Handle("/cards/", auth.Middleware(authenticator)(cards.Handler(cardIdx, imgCache)))
	// The card catalog: a browsable list of every card the engine
	// actually automates, with each entry's declared completeness.
	//
	// Public, as ADR 0042 built it: NOT behind auth.Middleware, unlike
	// /cards/. It was gated for a while because the repo described
	// itself as private, and that gate became a Discord-membership gate
	// on Scryfall data once sign-up needed a role on the C2 server (ADR
	// 0156). Scryfall's guidelines rule that out, so the catalogue is
	// open again (S70, #2985).
	//
	// catalog.Handler's own doc explains why its image route is scoped
	// to registered cards rather than proxying all ~35k Scryfall UUIDs;
	// that scope is what makes the route safe to leave open. /cards/
	// is the general proxy and keeps its session. Both patterns are
	// more specific than "/", so the lobby catch-all below does not
	// shadow them.
	mux.Handle("GET /catalog", catalog.Handler(cardIdx, imgCache))
	mux.Handle("/catalog/", catalog.Handler(cardIdx, imgCache))
	// The engine roadmap: what the engine supports, keyword by keyword
	// and seam by seam (ADR 0092).
	//
	// Deliberately NOT behind auth.Middleware, like /catalog above.
	// ADR 0092 Decision 1: the roadmap carries card NAMES and caveat
	// sentences this repo wrote, and never card art, an image URL, a
	// Scryfall printing ID or oracle text. roadmap's handler tests fail
	// if any of those keys reaches the body. If you want to add one,
	// it belongs on the catalog, not here.
	//
	// Mounted on the bare path (every method) so the handler's own
	// "GET /roadmap" pattern answers a POST with 405 rather than the
	// lobby catch-all below answering it.
	mux.Handle("/roadmap", roadmap.Handler())
	// Which sets can be drafted (ADR 0222 §4, #5437): set names and the
	// names of the cards that keep a set from being drafted, computed
	// from the dump and the catalog. Read-only.
	//
	// Deliberately NOT behind auth.Middleware, like /catalog: it is card
	// data, which never sits behind a sign-in or a Discord gate (PLAN.md
	// §3), and a visitor can draft against bots without signing in (ADR
	// 0222 §9). Mounted on the exact path, every method, so the
	// handler's own "GET /draft/sets" answers a POST with 405.
	mux.Handle("/draft/sets", draftpacks.ListerHandler(draftSets))
	// A set's ten colour pairs, with their gold uncommons and written
	// labels (#5703): public, like the list it hangs from.
	mux.Handle("/draft/sets/", draftpacks.ArchetypesHandler(draftSets))
	// The art of the cards a draft hands out (#5438). Public for the
	// same reason, and scoped like /catalog/image: only the printings
	// a draftable set's packs can contain, so it is not a general
	// image proxy. draftpacks.ImageHandler's doc is the record.
	mux.Handle("/draft/image/", draftpacks.ImageHandler(draftSets, cardIdx, imgCache))
	// Every other /draft route (the draft itself: POST /draft,
	// /draft/{id}/..., and its socket) is the lobby's, below.
	// The lobby: everything not routed above. Its own mux records its
	// own patterns, so a lobby route is labelled as itself, not "/".
	mux.Handle("/", lobbyHandler)
	return advertiseSeatRevision(metrics.InstrumentHTTP(mux, wsRoute))
}

// advertiseSeatRevision stamps every response with the newest MCP seat
// revision this server expects, so an out-of-date seat can warn its agent
// on join (#3608). It rides a header because the seat already calls the
// join and /me routes and needs no new endpoint.
func advertiseSeatRevision(next http.Handler) http.Handler {
	rev := strconv.Itoa(protocol.SeatRevision)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(protocol.SeatRevisionHeader, rev)
		next.ServeHTTP(w, r)
	})
}

// config is the minimal set of env-derived values main() needs. Kept
// in its own struct so that validation (in loadConfig) is a single
// call site rather than scattered os.Getenv checks.
type config struct {
	Addr       string
	DataDir    string
	AdminToken string
	// Admins is the Discord user-ID allowlist from
	// CMDCTRL_DISCORD_ADMIN_USER_IDS (ADR 0110 §3): a signed-in session
	// whose Discord ID is on it is an admin, like the shared token.
	// Empty is a supported state. A malformed entry fails the boot.
	Admins *lobby.AdminList
	// Gate is ADR 0156 §1's sign-up gate: CMDCTRL_DISCORD_COMMUNITY_GUILD_ID
	// and CMDCTRL_DISCORD_PLAYER_ROLE_ID, both or neither. One without
	// the other, or a malformed snowflake, fails the boot.
	Gate discord.Gate
	// CommunityInviteURL is CMDCTRL_DISCORD_INVITE_URL, served by GET
	// /community. Empty hides the client's Discord placements; a value
	// that is not an https URL fails the boot.
	CommunityInviteURL string
	// Voice is ADR 0159 §7's table voice rooms:
	// CMDCTRL_DISCORD_VOICE_CATEGORY_ID in the community guild, with the
	// bot token. A malformed id, or a category without the guild, fails
	// the boot; no bot token leaves it off.
	Voice discord.Voice
	// LFG is ADR 0161 §7's #lfg board: CMDCTRL_DISCORD_LFG_CHANNEL_ID
	// (and the optional CMDCTRL_DISCORD_LFG_ROLE_ID) in the community
	// guild, with the bot token. A malformed id, the channel without the
	// guild, or the role without the channel fails the boot; no bot
	// token leaves it off.
	LFG discord.LFG
	// Events is ADR 0215 §4's Discord Scheduled Events:
	// CMDCTRL_DISCORD_SCHEDULED_EVENTS=1 in the community guild, with the
	// bot token. The switch without the guild, or anything but 1/0, fails
	// the boot; no bot token leaves it off.
	Events discord.Events
	// Results is ADR 0174 §6's results feed:
	// CMDCTRL_DISCORD_RESULTS_CHANNEL_ID in the community guild, with the
	// bot token. A malformed id, or the channel without the guild, fails
	// the boot; no bot token leaves it off.
	Results discord.Results
	// BugForum is ADR 0196's bug report mirror:
	// CMDCTRL_DISCORD_BUG_FORUM_ID, a forum channel, with the bot token.
	// A malformed id fails the boot; no bot token leaves it off.
	BugForum discord.BugForum
	// ModLog is the mod log (ADR 0156's 2026-10-16 amendment):
	// CMDCTRL_DISCORD_MOD_LOG_CHANNEL_ID, a private channel, with the bot
	// token. A malformed id fails the boot; no bot token leaves it off.
	ModLog discord.ModLog
	// LinkedRoles is ADR 0163's Discord Linked Roles:
	// CMDCTRL_DISCORD_LINKED_ROLES=1 with CMDCTRL_DISCORD_APP_ID and the
	// bot token. A malformed switch or application id fails the boot;
	// a missing id or token leaves it off.
	LinkedRoles discord.LinkedRoles
	// Shops is ADR 0179's shop link templates, one CMDCTRL_SHOP_*
	// variable per retailer. Unset: no shop links. A malformed template
	// fails the boot, naming the variable.
	Shops []shoplinks.Shop
	// Support is #3558's optional Ko-fi and Patreon links. Unset: not
	// shown. A malformed value fails the boot, naming the variable.
	Support supportlinks.Links
	// SessionTTL is the lifetime of a session with no user: guest
	// seats and spectators, admin-token and reclaim-ticket sessions
	// (CMDCTRL_SESSION_TTL). Default 12h.
	SessionTTL time.Duration
	// IdentityTTL is the lifetime of every session that carries a user
	// (CMDCTRL_IDENTITY_TTL, ADR 0051 decision 3 as widened by ADR
	// 0110 §1). Default 720h. A Discord sign-in gets all of it; a
	// session minted from a signed-in one inherits that one's expiry.
	IdentityTTL time.Duration
	SeedDemo    bool
	// AllowedOrigins is the cross-origin hostname allow-list passed to
	// the hub's WebSocket CheckOrigin. Same-origin is always allowed
	// (no config needed). Set CMDCTRL_ALLOWED_ORIGINS to a comma-
	// separated list for LAN clients reaching the server from a
	// different host/port than the one it binds on.
	AllowedOrigins []string
	// BotMaxThink overrides the hard think deadline the model bot
	// tiers get (CMDCTRL_BOT_MAX_THINK). Zero takes ADR 0033 §10's
	// defaults for a hosted model, or a larger one for a self-hosted
	// endpoint — see botFactory.
	BotMaxThink time.Duration
	// BotModel and BotFrontierModel are the model ids the funnel
	// asks for (CMDCTRL_BOT_MODEL / CMDCTRL_BOT_FRONTIER_MODEL).
	// Empty keeps the shipped Anthropic defaults; a local endpoint
	// needs at least BotModel, and the two may name the same model.
	BotModel         string
	BotFrontierModel string
	// BotNoImprovise turns ADR 0033 §8 improvisation off for the
	// model tiers (CMDCTRL_BOT_IMPROVISE=0). Spelled as a negative
	// because the default is on: the zero config is the shipped
	// behaviour.
	BotNoImprovise bool
	// BotThink and BotMaxTokens are the thinking experiment
	// (CMDCTRL_BOT_THINK / CMDCTRL_BOT_MAX_TOKENS, #2196): the model's
	// own thinking on for the decision calls, and their reply budget.
	// Both zero is the shipped behaviour.
	BotThink     bool
	BotMaxTokens int
	// BotTemperature is the decision calls' sampling temperature on a
	// self-hosted model (CMDCTRL_BOT_TEMPERATURE). Nil, the shipped
	// behaviour, sends none.
	BotTemperature *float64
	// BotContextTokens is a self-hosted model server's context size
	// (CMDCTRL_BOT_CONTEXT_TOKENS). 0, the shipped behaviour, never
	// shrinks a prompt.
	BotContextTokens int
	// BotModelLimits are the daily and monthly caps on hosted model
	// spend, in tokens (CMDCTRL_BOT_MODEL_DAILY_TOKENS /
	// CMDCTRL_BOT_MODEL_MONTHLY_TOKENS, #2980). On by default; 0
	// turns a window's cap off. Not applied to a self-hosted model.
	BotModelLimits budget.Limits
	// BotDecisionLog is the directory the per-game bot decision log
	// is written to (CMDCTRL_BOT_DECISION_LOG). Empty is off, which
	// is the default: the file holds every bot seat's view of one
	// table and is operator-only. BotDecisionLogMode is its fullness.
	BotDecisionLog     string
	BotDecisionLogMode decisionlog.Mode
	// DBBackupInterval is how often the persistent database's VACUUM
	// INTO backup sweep runs (CMDCTRL_DB_BACKUP_INTERVAL). Defaults to
	// db.DefaultBackupInterval; <= 0 disables the sweep.
	DBBackupInterval time.Duration
	// RestorePointInterval is how often a room may write its restore
	// point (CMDCTRL_RESTORE_POINT_INTERVAL, #3823). Defaults to
	// ws.DefaultRestorePointInterval; 0 writes on every restorable
	// commit, as before the rate limit.
	RestorePointInterval time.Duration
	// Env is the deployment identity from CMDCTRL_ENV. Unset means
	// production — a forgotten variable fails closed.
	Env appenv.Env
	// Features are the dev-only capabilities this deployment exposes,
	// derived entirely from Env. Always zero in production.
	Features appenv.Features
	// Capacity is the caps and table-creation rates (ADR 0148, #2977):
	// CMDCTRL_MAX_TABLE_LOAD, the three CMDCTRL_LOAD_WEIGHT_* weights,
	// CMDCTRL_MAX_WS_CONNECTIONS and the CMDCTRL_CREATE_* rates. Every
	// one defaults, and a malformed value fails the boot.
	Capacity capacity.Limits
	// WSDeflate offers permessage-deflate on WebSocket connections
	// (CMDCTRL_WS_DEFLATE, ADR 0205). Off by default.
	WSDeflate bool
	// MetricsAddr is where /metrics is served (CMDCTRL_METRICS_ADDR,
	// ADR 0123 §2): its own listener, loopback only. Empty is off.
	MetricsAddr string
}

// loadConfig pulls the server's env vars, applies defaults, and
// exits (with a user-facing log message) if a required value is
// missing. This runs BEFORE the server does any work so misconfig
// shows up immediately instead of 500-ing the first login attempt.
func loadConfig(log *slog.Logger) config {
	env, err := appenv.Parse(os.Getenv(appenv.EnvVar))
	if err != nil {
		// Fatal rather than defaulting: silently treating an
		// unrecognised value as prod would strip every dev feature off
		// the dev box with no signal but a missing button.
		log.Error("invalid deployment environment", "err", err)
		os.Exit(1)
	}

	c := config{
		Addr:                 envOr("CMDCTRL_ADDR", ":8080"),
		AdminToken:           os.Getenv("CMDCTRL_ADMIN_TOKEN"),
		SeedDemo:             os.Getenv("CMDCTRL_SEED_DEMO") == "1",
		WSDeflate:            envflag.Truthy(os.Getenv("CMDCTRL_WS_DEFLATE")),
		SessionTTL:           12 * time.Hour,
		IdentityTTL:          720 * time.Hour,
		BotDecisionLog:       strings.TrimSpace(os.Getenv("CMDCTRL_BOT_DECISION_LOG")),
		BotModel:             strings.TrimSpace(os.Getenv("CMDCTRL_BOT_MODEL")),
		BotFrontierModel:     strings.TrimSpace(os.Getenv("CMDCTRL_BOT_FRONTIER_MODEL")),
		BotNoImprovise:       isOff(os.Getenv("CMDCTRL_BOT_IMPROVISE")),
		DBBackupInterval:     db.DefaultBackupInterval,
		RestorePointInterval: ws.DefaultRestorePointInterval,
		Env:                  env,
		Features:             appenv.LoadFeatures(env),
	}

	// CMDCTRL_DB_BACKUP_INTERVAL is a misconfiguration worth failing
	// the boot over, same reasoning as CMDCTRL_BOT_MAX_THINK below: a
	// deployment that asked for a backup cadence and silently did not
	// get one is worse than a boot that refuses to start.
	if raw := os.Getenv("CMDCTRL_DB_BACKUP_INTERVAL"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			log.Error("CMDCTRL_DB_BACKUP_INTERVAL invalid", "value", raw, "err", err)
			os.Exit(1)
		}
		c.DBBackupInterval = d
	}

	// CMDCTRL_RESTORE_POINT_INTERVAL (#3823): the same posture. An
	// operator who asked for a shorter crash rewind and silently got
	// the default would learn otherwise from the next crash.
	if raw := os.Getenv("CMDCTRL_RESTORE_POINT_INTERVAL"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d < 0 {
			log.Error("CMDCTRL_RESTORE_POINT_INTERVAL invalid: want a Go duration, 0 or more", "value", raw, "err", err)
			os.Exit(1)
		}
		c.RestorePointInterval = d
	}

	// CMDCTRL_BOT_MAX_THINK is a misconfiguration worth failing the
	// boot over rather than ignoring: a deployment that asked for a
	// longer bot deadline and silently did not get one produces
	// heuristic play labelled `assisted`, which is the one outcome
	// the bot tiers are built to prevent.
	if raw := os.Getenv("CMDCTRL_BOT_MAX_THINK"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			log.Error("CMDCTRL_BOT_MAX_THINK invalid", "value", raw, "err", err)
			os.Exit(1)
		}
		if d <= 0 {
			log.Error("CMDCTRL_BOT_MAX_THINK must be positive", "value", raw)
			os.Exit(1)
		}
		c.BotMaxThink = d
	}

	// Same posture again for the thinking experiment: a run that
	// asked for thinking and silently got the default would report the
	// baseline under the experiment's name.
	lim, lerr := budget.LimitsFromEnv()
	if lerr != nil {
		log.Error("bot model spend caps invalid", "err", lerr)
		os.Exit(1)
	}
	c.BotModelLimits = lim

	think, maxTokens, terr := model.ThinkingFromEnv()
	if terr != nil {
		log.Error("bot thinking config invalid", "err", terr)
		os.Exit(1)
	}
	c.BotThink, c.BotMaxTokens = think, maxTokens

	temp, tmpErr := model.TemperatureFromEnv()
	if tmpErr != nil {
		log.Error("bot temperature invalid", "err", tmpErr)
		os.Exit(1)
	}
	c.BotTemperature = temp

	ctxTokens, ctxErr := model.ContextTokensFromEnv()
	if ctxErr != nil {
		log.Error("bot context size invalid", "err", ctxErr)
		os.Exit(1)
	}
	c.BotContextTokens = ctxTokens

	// The mode only matters when the log is ON, and it fails the boot
	// only then. Same posture as CMDCTRL_BOT_MAX_THINK for a
	// deployment that asked for a log — silently getting a mode it
	// did not ask for means discovering it after a night of games —
	// but a stale CMDCTRL_BOT_DECISION_LOG_MODE left in an env file
	// beside an unset log is refusing to start over a variable that
	// changes nothing. That is a warning, not a dead server.
	rawMode := os.Getenv("CMDCTRL_BOT_DECISION_LOG_MODE")
	mode, merr := decisionlog.ParseMode(rawMode)
	switch {
	case merr == nil:
		c.BotDecisionLogMode = mode
	case c.BotDecisionLog != "":
		log.Error("CMDCTRL_BOT_DECISION_LOG_MODE invalid", "value", rawMode, "err", merr)
		os.Exit(1)
	default:
		log.Warn("CMDCTRL_BOT_DECISION_LOG_MODE is not a mode this build knows, and is being ignored because CMDCTRL_BOT_DECISION_LOG is unset (the bot decision log is off)",
			"value", rawMode, "err", merr)
		c.BotDecisionLogMode = decisionlog.ModeEscalated
	}

	// CMDCTRL_METRICS_ADDR (ADR 0123 §2): a non-loopback address fails
	// the boot. The only reader is the monitoring agent on this host,
	// and a metrics page reachable from outside tells anyone how many
	// tables and players there are.
	if raw := strings.TrimSpace(os.Getenv(metrics.AddrEnv)); raw != "" {
		if err := metrics.CheckAddr(raw); err != nil {
			log.Error("metrics listener refused: "+metrics.AddrEnv+" must be a loopback address such as 127.0.0.1:9464",
				"var", metrics.AddrEnv, "value", raw, "err", err)
			os.Exit(1)
		}
		c.MetricsAddr = raw
	}

	if raw := os.Getenv("CMDCTRL_SESSION_TTL"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			log.Error("CMDCTRL_SESSION_TTL invalid", "value", raw, "err", err)
			os.Exit(1)
		}
		if d <= 0 {
			log.Error("CMDCTRL_SESSION_TTL must be positive", "value", raw)
			os.Exit(1)
		}
		c.SessionTTL = d
	}

	if raw := os.Getenv("CMDCTRL_IDENTITY_TTL"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			log.Error("CMDCTRL_IDENTITY_TTL invalid", "value", raw, "err", err)
			os.Exit(1)
		}
		if d <= 0 {
			log.Error("CMDCTRL_IDENTITY_TTL must be positive", "value", raw)
			os.Exit(1)
		}
		c.IdentityTTL = d
	}

	// CMDCTRL_DATA_DIR: honour an explicit empty string (disables
	// disk writes). Unset → "./data".
	if _, present := os.LookupEnv("CMDCTRL_DATA_DIR"); present {
		c.DataDir = os.Getenv("CMDCTRL_DATA_DIR")
	} else {
		c.DataDir = "./data"
	}

	// A typo in a cap must stop the boot, not leave the server quietly
	// uncapped (ADR 0148).
	capLim, cerr := capacity.FromEnv(os.Getenv)
	if cerr != nil {
		log.Error("capacity config invalid", "err", cerr)
		os.Exit(1)
	}
	c.Capacity = capLim

	if raw := os.Getenv("CMDCTRL_ALLOWED_ORIGINS"); raw != "" {
		for _, s := range strings.Split(raw, ",") {
			if s = strings.TrimSpace(s); s != "" {
				c.AllowedOrigins = append(c.AllowedOrigins, s)
			}
		}
	}

	// CMDCTRL_DISCORD_ADMIN_USER_IDS: the same variable the Discord bot
	// reads for /c2-end (ADR 0110 owner answer 3). A typo fails the boot
	// rather than silently denying someone. The log carries the count
	// and never the IDs.
	admins, aerr := lobby.ParseAdminList(os.Getenv(lobby.AdminUserIDsEnv))
	if aerr != nil {
		log.Error("admin allowlist invalid", "err", aerr)
		os.Exit(1)
	}
	c.Admins = admins

	// The sign-up gate (ADR 0156 §1 item 1). Half a gate would admit
	// everyone or no one without saying which, so it stops the boot.
	gate, gerr := discord.GateFromEnv(os.Getenv)
	if gerr != nil {
		log.Error("sign-up gate config invalid", "err", gerr)
		os.Exit(1)
	}
	c.Gate = gate
	invite, ierr := discord.InviteURLFromEnv(os.Getenv)
	if ierr != nil {
		log.Error("community invite invalid", "err", ierr)
		os.Exit(1)
	}
	c.CommunityInviteURL = invite
	voice, verr := discord.VoiceFromEnv(os.Getenv)
	if verr != nil {
		log.Error("voice room config invalid", "err", verr)
		os.Exit(1)
	}
	c.Voice = voice
	lfgBoard, lerr := discord.LFGFromEnv(os.Getenv)
	if lerr != nil {
		log.Error("#lfg board config invalid", "err", lerr)
		os.Exit(1)
	}
	c.LFG = lfgBoard
	events, everr := discord.EventsFromEnv(os.Getenv)
	if everr != nil {
		log.Error("scheduled events config invalid", "err", everr)
		os.Exit(1)
	}
	c.Events = events
	resultsFeed, rerr := discord.ResultsFromEnv(os.Getenv)
	if rerr != nil {
		log.Error("results feed config invalid", "err", rerr)
		os.Exit(1)
	}
	c.Results = resultsFeed
	bugForum, bferr := discord.BugForumFromEnv(os.Getenv)
	if bferr != nil {
		log.Error("bug report mirror config invalid", "err", bferr)
		os.Exit(1)
	}
	c.BugForum = bugForum
	modLog, mlerr := discord.ModLogFromEnv(os.Getenv)
	if mlerr != nil {
		log.Error("mod log config invalid", "err", mlerr)
		os.Exit(1)
	}
	c.ModLog = modLog
	linkedRoles, lrerr := discord.LinkedRolesFromEnv(os.Getenv)
	if lrerr != nil {
		log.Error("linked roles config invalid", "err", lrerr)
		os.Exit(1)
	}
	c.LinkedRoles = linkedRoles
	// ADR 0179: a typo in a shop template stops the boot rather than
	// serving links that go somewhere unexpected.
	shops, serr := shoplinks.FromEnv(os.Getenv)
	if serr != nil {
		log.Error("shop link config invalid", "err", serr)
		os.Exit(1)
	}
	c.Shops = shops
	// #3558: likewise for a supporter link.
	support, uerr := supportlinks.FromEnv(os.Getenv)
	if uerr != nil {
		log.Error("support link config invalid", "err", uerr)
		os.Exit(1)
	}
	c.Support = support

	if c.AdminToken == "" {
		log.Error("CMDCTRL_ADMIN_TOKEN is required — set it to a long random string before starting the server")
		os.Exit(1)
	}
	if len(c.AdminToken) < 16 {
		log.Error("CMDCTRL_ADMIN_TOKEN is too short — use at least 16 characters")
		os.Exit(1)
	}
	return c
}

// newAuthenticator picks the session store (see auth.NewFromEnv) and
// exits on a misconfigured key rather than booting on a weaker one.
//
// The session key must not be the admin token. The admin token is
// copied into the Discord bot's env file on every deploy (ADR 0004
// §6), so a shared value would let anything that can read that file
// forge a session for any seat.
func newAuthenticator(log *slog.Logger, cfg config) auth.Authenticator {
	if strings.TrimSpace(os.Getenv(auth.SessionKeyEnv)) == cfg.AdminToken {
		log.Error(auth.SessionKeyEnv + " must not equal CMDCTRL_ADMIN_TOKEN; generate a separate random key")
		os.Exit(1)
	}
	a, err := auth.NewFromEnv(os.Getenv, log)
	if err != nil {
		log.Error("session key invalid", "var", auth.SessionKeyEnv, "err", err)
		os.Exit(1)
	}
	if _, ok := a.(*auth.HMACAuthenticator); ok {
		log.Info("sessions are HMAC-signed and survive a restart", "var", auth.SessionKeyEnv)
	}
	return a
}

// newUserStore builds the user store and its refresh-token key, and
// exits on a misconfigured key rather than booting on a weak or
// shared one (users.NewSealerFromEnv). The key is checked whether or
// not there is a database, as the session key is: a bad value in the
// env file is an operator mistake worth hearing about on any boot.
//
// With the key absent the store still works and refresh tokens are
// discarded (ADR 0051 decision 5); NewSealerFromEnv has already
// warned, naming the variable.
func newUserStore(log *slog.Logger, database *db.DB) (users.Store, *users.Sealer) {
	sealer, err := users.NewSealerFromEnv(os.Getenv, log)
	if err != nil {
		log.Error("identity key invalid", "var", users.IdentityKeyEnv, "err", err)
		os.Exit(1)
	}
	if database == nil {
		return users.NoStore{}, nil
	}
	if sealer != nil {
		log.Info("Discord refresh tokens are stored encrypted", "var", users.IdentityKeyEnv)
	}
	return users.NewSQLStore(database, sealer), sealer
}

// newModelKeys builds ADR 0182's own-model-key service: a signed-in
// person's API key for the AI seats they add, sealed under the same key
// as the refresh tokens. It needs the database and the sealing key; with
// either missing the feature is off (nil), and a key is never stored in
// the clear.
func newModelKeys(log *slog.Logger, database *db.DB, sealer *users.Sealer) *modelkeys.Service {
	if database == nil || sealer == nil {
		log.Info("own model keys for AI seats are off: they need the database and a sealing key", "var", users.IdentityKeyEnv)
		return nil
	}
	log.Info("own model keys for AI seats are on; keys are stored encrypted", "var", users.IdentityKeyEnv)
	return modelkeys.New(database, sealer, modelkeys.Options{Log: log})
}

// newRevocations loads the per-user revocation watermarks (ADR 0051
// decision 6) when there is a user database, and exits if they cannot
// be read: booting without them would accept sessions their users have
// revoked. Returns nil with no database.
func newRevocations(ctx context.Context, log *slog.Logger, store users.Store) *users.Revocations {
	sq, ok := store.(*users.SQLStore)
	if !ok {
		log.Info("no user database; per-user session revocation (logout everywhere) is unavailable")
		return nil
	}
	r, err := users.NewRevocations(ctx, sq)
	if err != nil {
		log.Error("session revocation list could not be loaded", "err", err)
		os.Exit(1)
	}
	return r
}

// newAdminModes loads every admin mode (ADR 0112 §2) when there is a
// user database. Unlike newRevocations, a load that fails does not stop
// the boot: it is logged at ERROR and the server starts with nobody in
// admin mode, because the safe failure here is fewer admins. Returns
// nil with no database: there are no users, so no allowlisted admins.
func newAdminModes(ctx context.Context, log *slog.Logger, store users.Store) *users.AdminModes {
	sq, ok := store.(*users.SQLStore)
	if !ok {
		return nil
	}
	m, err := users.NewAdminModes(ctx, sq)
	if err != nil {
		log.Error("admin modes could not be loaded; every allowlisted person is in player mode until they switch admin mode on again", "err", err)
	}
	return m
}

// lobbyRevoker keeps a nil *users.Revocations a nil interface, so the
// lobby's "no database" check (Config.Revocations == nil) sees it.
func lobbyRevoker(r *users.Revocations) lobby.SessionRevoker {
	if r == nil {
		return nil
	}
	return r
}

// newDeckLibraryStore builds the deck-library store (ADR 0051
// decision 7, S34 sub-PR 5). No database means no library — the same
// shape as newUserStore, and the same reason: without a users table
// nothing ever carries a non-zero UserID to own a deck.
func newDeckLibraryStore(database *db.DB) decklibrary.Store {
	if database == nil {
		return decklibrary.NoStore{}
	}
	return decklibrary.NewSQLStore(database)
}

// startNotifier starts ADR 0162's Discord DM notifications when this
// server can send them: the bot token, the public origin the link is
// built against, and the database the switches live in. It returns the
// switches' store for /me/notifications, or nil when the feature is off,
// which the routes answer with 503 and "available": false. Off is said
// once here, at boot, like the DM invites.
func startNotifier(ctx context.Context, log *slog.Logger, bot discord.Bot, publicBase string, database *db.DB,
	l *lobby.Lobby, hub *ws.Hub, recipients notify.Recipients, people notify.People) (notify.Store, *notify.Notifier) {
	switch {
	case !bot.Enabled():
		log.Info("discord DM notifications off: "+discord.BotTokenEnv+" is not set", "env", discord.BotTokenEnv)
		return nil, nil
	case publicBase == "":
		log.Warn("discord DM notifications off: set CMDCTRL_PUBLIC_BASE_URL (or CMDCTRL_CLIENT_BASE_URL) so the link has an origin")
		return nil, nil
	case database == nil:
		log.Info("discord DM notifications off: there is no database to keep the switches in")
		return nil, nil
	}
	store := notify.NewSQLStore(database)
	n := notify.New(notify.Config{
		Tables:     l.NotifyTables(),
		Presence:   hub,
		Store:      store,
		Recipients: recipients,
		Sender:     notify.BotSender{Bot: bot},
		BaseURL:    publicBase,
		Log:        log,
		People:     people,
	})
	l.SetTableEvents(n)
	go n.Run(ctx)
	log.Info("discord DM notifications on: players may opt in under Settings, Notifications")
	return store, n
}

// newUserSettingsStore builds the account settings store (ADR 0110
// section 4, migration 0008). No database means no store, and no
// principal with a UserID to own a copy, so GET and PUT /me/settings
// answer 403 and the client keeps its settings in the browser.
func newUserSettingsStore(database *db.DB) usersettings.Store {
	if database == nil {
		return usersettings.NoStore{}
	}
	return usersettings.NewSQLStore(database)
}

// newPlaymatService builds the playmat feature (ADR 0128, migration
// 0011). It needs both a data directory (the images live under
// <data>/playmats) and a database (the pointer is users.playmat_id);
// without either it is disabled, which the client reads from GET
// /me/playmats and hides its Settings section for.
func newPlaymatService(log *slog.Logger, dataDir string, database *db.DB) *playmat.Service {
	if dataDir == "" || database == nil {
		log.Info("playmats disabled — they need CMDCTRL_DATA_DIR and the user database")
		return playmat.NewService(playmat.NewFileStore(""), nil, nil)
	}
	return playmat.NewService(playmat.NewFileStore(filepath.Join(dataDir, "playmats")), database.DB, playmat.NewFetcher())
}

// newTableSetupStore builds the last-setup store (ADR 0110 section 5,
// migration 0008's table_setups). No database: tablesetups.NoStore,
// which remembers nothing; with no database no session has a user, so
// nothing would ask it anyway.
// newGameStatsStore is the game statistics store (ADR 0165, migration
// 0023), or nil with no database, which leaves recording off.
func newGameStatsStore(database *db.DB) gamestats.Store {
	if database == nil {
		return nil
	}
	return gamestats.NewSQLStore(database)
}

// newAdvancedStatsStore reads a person's version-2 stats record for
// the advanced-stats read routes (ADR 0217 slice 5), or nil with no
// database.
func newAdvancedStatsStore(database *db.DB) gamestats.AdvancedStore {
	if database == nil {
		return nil
	}
	return gamestats.NewSQLStore(database)
}

// newPodStatsStore reads the seats a pod's stats stand on (ADR 0220
// slice 5), or nil with no database.
func newPodStatsStore(database *db.DB) gamestats.PodStore {
	if database == nil {
		return nil
	}
	return gamestats.NewSQLStore(database)
}

// newStatsPrefsStore is the advanced-stats setting (ADR 0217 §2,
// migration 0030), or nil with no database, which leaves everyone on
// gamestats.AdvancedDefault.
func newStatsPrefsStore(database *db.DB) gamestats.PrefsStore {
	if database == nil {
		return nil
	}
	return gamestats.NewSQLPrefsStore(database)
}

// newSocialStore is ADR 0213's friends and blocks (migration 0032), or
// nil with no database, where nobody is signed in to have friends.
func newSocialStore(database *db.DB) *social.Store {
	if database == nil {
		return nil
	}
	return social.NewStore(database)
}

// newPodStore is ADR 0220's pods (migration 0033), or nil with no
// database, where nobody is signed in to be in one.
func newPodStore(database *db.DB, s *social.Store) *pods.Store {
	if database == nil {
		return nil
	}
	return pods.NewStore(database, s)
}

// newScheduleStore is ADR 0215's scheduled tables (migration 0034), or
// nil with no database, where nobody is signed in to schedule one.
func newScheduleStore(database *db.DB) *schedule.Store {
	if database == nil {
		return nil
	}
	return schedule.NewStore(database)
}

func newTableSetupStore(database *db.DB) tablesetups.Store {
	if database == nil {
		return tablesetups.NoStore{}
	}
	return tablesetups.NewSQLStore(database)
}

// newAccountDeleter builds self-serve account deletion (ADR 0149,
// migration 0015). No database returns nil, which keeps it a nil
// interface: with no database no session has a user, so the route
// answers 403 before it would ask.
func newAccountDeleter(database *db.DB, dataDir string) accountdelete.Store {
	if database == nil {
		return nil
	}
	store := accountdelete.NewSQLStore(database)
	// The ledger (#3340) survives a restore of an older database copy;
	// without a data dir there is no backup to restore from.
	if dataDir != "" {
		store.WithLedger(accountdelete.NewLedger(dataDir))
	}
	return store
}

// newDeckRequestStore builds ADR 0095's deck-request store (migration
// 0006). No database returns nil, which the lobby reads as "deck
// requests are off": their rate limit and deduplication live in it.
func newDeckRequestStore(database *db.DB) deckrequests.Store {
	if database == nil {
		return nil
	}
	return deckrequests.NewSQLStore(database)
}

// newAdminViewStore builds the admin views' read-only store (ADR 0124
// §5). No database returns nil, which the lobby reads as "the admin
// views of accounts and games are off" (503).
func newAdminViewStore(database *db.DB) adminview.Store {
	if database == nil {
		return nil
	}
	return adminview.NewSQLStore(database)
}

func envOr(key, dflt string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return dflt
}

// isOff reads a falsey environment value for a setting that is ON by
// default, so an empty variable keeps the default. The vocabulary is
// the one model.NewOpenAIClient already uses for
// CMDCTRL_OPENAI_SEND_THINK; anything else — including "1", "true" and
// a typo — leaves the setting on, which is the safe direction for a
// switch whose off position removes a feature.
func isOff(raw string) bool {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "0", "false", "no", "off":
		return true
	}
	return false
}

// botModelDefaults are the pacing decisions that depend on WHICH
// model transport a deployment configured.
const (
	// localDefaultMaxThink is the think deadline a self-hosted model
	// gets when the deployment did not name one. ADR 0033 §10's 2s
	// was sized for a hosted cheap model; a 7B model on a desktop GPU
	// misses it on most windows, and a model tier that misses its
	// deadline every window is Layer B wearing a stronger name. 20s
	// is slow for a four-player table and honest about what it is.
	localDefaultMaxThink = 20 * time.Second
	// localMinSaneMaxThink is the line under which a self-hosted
	// deployment gets a warning: below this, expect the heuristic.
	localMinSaneMaxThink = 5 * time.Second
)

// botTemperature is the sampling temperature the model tiers send: the
// configured one on a self-hosted model, and none on Anthropic's. The
// shipped frontier model there answers 400 to the field, and a 400 on
// every escalated window is a seat playing the heuristic under a model
// tier's name.
func botTemperature(log *slog.Logger, t *float64, local bool) *float64 {
	switch {
	case t == nil:
		return nil
	case !local:
		log.Warn("CMDCTRL_BOT_TEMPERATURE is ignored with the Anthropic transport, whose newer models refuse the field; it applies to a self-hosted CMDCTRL_OPENAI_ENDPOINT model")
		return nil
	}
	log.Info("bot temperature set (CMDCTRL_BOT_TEMPERATURE); its effect on play has not been measured", "temperature", *t)
	return t
}

// botContextTokens is the context size the prompt guard works to: the
// configured one on a self-hosted model, and none on Anthropic's, whose
// context no bot prompt comes near.
func botContextTokens(log *slog.Logger, n int, local bool) int {
	switch {
	case n <= 0:
		return 0
	case !local:
		log.Warn("CMDCTRL_BOT_CONTEXT_TOKENS is ignored with the Anthropic transport; it applies to a self-hosted CMDCTRL_OPENAI_ENDPOINT model")
		return 0
	}
	log.Info("bot prompt guard on (CMDCTRL_BOT_CONTEXT_TOKENS): a prompt estimated not to fit drops the opponents' graveyards, then the decklist; its effect on play has not been measured",
		"context_tokens", n)
	return n
}

// botFactory builds the policy factory for the bot seats, and logs
// what this deployment can therefore offer.
//
// Transport selection, in order:
//
//   - CMDCTRL_OPENAI_ENDPOINT — an OpenAI-compatible /v1/chat/
//     completions server. This is the local-LLM path (Ollama, LM
//     Studio, llama.cpp's server, vLLM) and it wins when set,
//     because naming a specific endpoint is a more deliberate act
//     than leaving an API key in the environment.
//   - CMDCTRL_ANTHROPIC_API_KEY (or ANTHROPIC_API_KEY) — the hosted
//     path.
//   - neither — `random` and `heuristic` only. Not a broken server:
//     a smaller one, which says so in the picker.
func botFactory(log *slog.Logger, cfg config, idx *cards.Index, database *db.DB, ownKeys tiers.OwnKeyClients) (*tiers.Factory, lobby.BotModelBudget) {
	var client model.Client
	local := false
	switch oc, ac := model.NewOpenAIClient(), model.NewAnthropicClient(); {
	case oc != nil:
		client, local = oc, true
		log.Info("bot model transport: OpenAI-compatible (local LLM)",
			"endpoint", oc.URL(), "authenticated", oc.APIKey != "", "thinking_suppressed", !oc.OmitThink && !cfg.BotThink)
	case ac != nil:
		client = ac
		log.Info("bot model transport: Anthropic")
	default:
		log.Info("bot model tiers disabled — set CMDCTRL_OPENAI_ENDPOINT (a local LLM) or CMDCTRL_ANTHROPIC_API_KEY to enable `assisted` and `strong`")
	}

	maxThink := cfg.BotMaxThink
	switch {
	case cfg.BotThink && client != nil && maxThink == 0:
		maxThink = model.DefaultThinkingMaxThink
		log.Info("bot think deadline raised for the thinking experiment (CMDCTRL_BOT_THINK); set CMDCTRL_BOT_MAX_THINK to choose your own",
			"max_think", maxThink)
	case local && maxThink == 0:
		maxThink = localDefaultMaxThink
		log.Info("bot think deadline raised for the local model transport; set CMDCTRL_BOT_MAX_THINK to choose your own",
			"max_think", maxThink)
	}
	if cfg.BotThink && client != nil {
		// Said once and loudly, because a thinking bot is a SLOW bot:
		// a window can take minutes, and a table that did not expect
		// that will think the bot has hung.
		budget := cfg.BotMaxTokens
		if budget <= 0 {
			budget = model.DefaultThinkingMaxTokens
		}
		log.Warn("bot THINKING is on (CMDCTRL_BOT_THINK): the model tiers think before every decision they are asked; expect windows that take a minute or more. This is an experiment, not a table setting.",
			"max_tokens", budget, "max_think", maxThink)
		if !local {
			log.Warn("CMDCTRL_BOT_THINK with the Anthropic transport sends thinking {type: adaptive}, which not every model accepts; it was measured only against a local OpenAI-compatible endpoint")
		}
	}
	var temperature *float64
	var contextTokens int
	if client != nil {
		temperature = botTemperature(log, cfg.BotTemperature, local)
		contextTokens = botContextTokens(log, cfg.BotContextTokens, local)
	}
	// The silent-downgrade warning. A local model that cannot answer
	// inside the deadline falls back to the heuristic on EVERY
	// window, which looks from the table exactly like an `assisted`
	// bot playing badly. Say it once at boot rather than leave it to
	// be inferred from a per-window WARN.
	if local && maxThink > 0 && maxThink < localMinSaneMaxThink {
		log.Warn("CMDCTRL_BOT_MAX_THINK is short for a self-hosted model; windows that overrun it play the HEURISTIC's move under the model tier's name. Watch for 'bot model call TIMED OUT' lines.",
			"max_think", maxThink)
	}

	// The spend guard (#2980). Only when there is a transport to
	// guard. A self-hosted model has no bill, so it gets no caps, but
	// it keeps the kill switch and the readout.
	var guard *budget.Budget
	if client != nil {
		lim := cfg.BotModelLimits
		if local {
			lim = budget.Limits{}
		}
		var store budget.Store
		if database != nil {
			store = budget.NewSQLStore(database)
		}
		weights, werr := budget.WeightsFromEnv()
		if werr != nil {
			log.Error("bot model prices invalid", "err", werr)
			os.Exit(1)
		}
		guard = budget.New(lim, store, budget.WithLogger(log), budget.WithWeights(weights))
		client = guard.Wrap(client)
		st := guard.Status()
		switch {
		case local:
			log.Info("bot model spend caps: none (self-hosted model); the admin kill switch is available", "state", string(st.State))
		case store == nil:
			log.Warn("bot model spend caps are on but not persisted (no CMDCTRL_DATA_DIR): a restart resets today's count",
				"daily_limit", lim.DailyTokens, "monthly_limit", lim.MonthlyTokens, "table_limit", lim.TableLimit())
		default:
			log.Info("bot model spend caps on",
				"daily_limit", lim.DailyTokens, "monthly_limit", lim.MonthlyTokens, "table_limit", lim.TableLimit(),
				"day_tokens", st.DailyTokens, "month_tokens", st.MonthlyTokens, "state", string(st.State))
		}
	}

	models := tiers.Models{Routine: cfg.BotModel, Frontier: cfg.BotFrontierModel}
	if local && models.Routine == "" {
		log.Warn("no bot model id configured; set CMDCTRL_BOT_MODEL to the id your endpoint serves (e.g. the name you `ollama pull`ed). Until then the Anthropic defaults are sent and the endpoint will answer 404.")
	}
	if models.SingleModel() {
		// Not a misconfiguration — see tiers.Models. Logged so that
		// an operator reading the metrics knows why the escalation
		// rate no longer changes which model answered.
		log.Info("bot funnel is single-model: routine and frontier windows go to the same model; escalation still buys the wider candidate list",
			"model", models.Routine)
	}

	// ADR 0033 §8, amended for #686. Worth a boot line either way: on
	// is a bot that will occasionally change the board with a model's
	// judgement rather than the engine's, and off is a table that
	// will see uncatalogued cards do nothing at all.
	if cfg.BotNoImprovise {
		log.Info("bot improvisation is OFF (CMDCTRL_BOT_IMPROVISE); a bot that casts a card the engine cannot run will leave it having done nothing, for a human to apply by hand")
	} else if client != nil {
		log.Info("bot improvisation is on for the model tiers: an uncatalogued spell a bot casts is applied by hand, announced in chat, and undoable by any player for free. Set CMDCTRL_BOT_IMPROVISE=0 to turn it off.")
	}

	var gate tiers.ModelGate
	var scoper tiers.TableScoper
	if guard != nil {
		gate, scoper = guard, guard
	}
	f := tiers.NewFactory(tiers.FactoryOptions{
		OwnKeys:     ownKeys,
		Client:      client,
		Gate:        gate,
		Tables:      scoper,
		Models:      models,
		MaxThink:    maxThink,
		NoImprovise: cfg.BotNoImprovise,
		Think:       cfg.BotThink,
		MaxTokens:   cfg.BotMaxTokens,
		Temperature: temperature,

		ContextTokens: contextTokens,

		DeckProfile: func(deckID string) (model.DeckProfile, bool) {
			return deckprofile.Build(idx, deckID)
		},
	})

	var available []string
	for _, t := range aiseat.Tiers() {
		if st := f.TierStatus(t.Tier); st.Available {
			available = append(available, string(t.Tier))
		}
	}
	log.Info("bot tiers available", "tiers", available, "decks", len(decks.IDs()))
	if guard == nil {
		return f, nil
	}
	return f, guard
}

// loadCardAssets boots the card index and image cache from the data
// dir. A missing bulk dump is logged as a warning, not a fatal: the
// server stays usable for lobby-only operations and starts serving
// card images as soon as the next scryfall-refresh writes the file.
//
// Empty DataDir (disk persistence fully disabled) returns a nil
// index and cache; the /cards routes handle that with 404 / 503.
func loadCardAssets(log *slog.Logger, dataDir string) (*cards.Index, *cards.ImageCache) {
	if dataDir == "" {
		log.Warn("CMDCTRL_DATA_DIR is empty; card index and image cache disabled")
		return nil, nil
	}
	idx := cards.NewIndex()
	dumpPath := filepath.Join(dataDir, scryfallSubdir, scryfallDefaultFile)
	if n, err := idx.Load(dumpPath); err != nil {
		if os.IsNotExist(err) {
			log.Warn("scryfall dump not found; run scripts/scryfall-refresh.sh", "path", dumpPath)
		} else {
			log.Error("scryfall dump load failed", "path", dumpPath, "err", err)
		}
	} else {
		log.Info("scryfall index loaded", "cards", n, "path", dumpPath)
	}
	// Scryfall's set list for the catalogue's set picker (#4790). A
	// missing file is normal until the next scryfall-refresh: the picker
	// then lists every set as its own entry, as before.
	setsPath := filepath.Join(dataDir, scryfallSubdir, scryfallSetsFile)
	if n, err := idx.LoadSets(setsPath); err != nil {
		if os.IsNotExist(err) {
			log.Warn("scryfall sets list not found; run scripts/scryfall-refresh.sh", "path", setsPath)
		} else {
			log.Error("scryfall sets list load failed", "path", setsPath, "err", err)
		}
	} else {
		log.Info("scryfall sets list loaded", "sets", n, "path", setsPath)
	}
	// Card roles for the advanced stats (ADR 0217 §7), written weekly by
	// cmd/cardroles. A missing file is normal until its first run: roles
	// then fall back to the catalog Purpose and card types.
	rolesPath := filepath.Join(dataDir, scryfallSubdir, scryfallRolesFile)
	if n, err := idx.LoadRoles(rolesPath); err != nil {
		if os.IsNotExist(err) {
			log.Warn("card roles not found; run cmd/cardroles", "path", rolesPath)
		} else {
			log.Error("card roles load failed", "path", rolesPath, "err", err)
		}
	} else {
		log.Info("card roles loaded", "cards", n, "path", rolesPath)
	}

	cache, err := cards.NewImageCache(filepath.Join(dataDir, imagesSubdir))
	if err != nil {
		log.Error("image cache init failed", "err", err)
		return idx, nil
	}
	return idx, cache
}

// seedDemoGame builds a 4-player Commander game in the active state,
// each seat with a 99-card filler library plus a placeholder
// commander. This exists so the gamecli dev path has a target
// without going through the lobby flow — turned on via
// CMDCTRL_SEED_DEMO=1.
func seedDemoGame(log *slog.Logger) *game.Game {
	g := game.NewGame()
	names := []string{"Alice", "Bob", "Carol", "Dave"}
	for i, name := range names {
		deck := make([]game.Card, 0, 100)
		deck = append(deck, game.NewCommander(fmt.Sprintf("Demo Commander %d", i+1), uuid.Nil))
		for j := range 99 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %03d", j+1), uuid.Nil))
		}
		p, err := g.AddPlayer(name, deck)
		if err != nil {
			log.Error("seedDemoGame AddPlayer failed", "name", name, "err", err)
			os.Exit(1)
		}
		log.Info("demo player seated", "name", name, "seat", p.Seat, "id", p.ID.String())
	}
	if err := g.StartWithFirstPlayerRoll(nil); err != nil {
		log.Error("seedDemoGame Start failed", "err", err)
		os.Exit(1)
	}
	return g
}

// publicBaseURL is the origin links to this deployment are built
// against: bug-report attachments, DM invites and #lfg posts.
// CMDCTRL_PUBLIC_BASE_URL, else CMDCTRL_CLIENT_BASE_URL, else "".
func publicBaseURL() string {
	if base := os.Getenv("CMDCTRL_PUBLIC_BASE_URL"); base != "" {
		return base
	}
	return os.Getenv("CMDCTRL_CLIENT_BASE_URL")
}
