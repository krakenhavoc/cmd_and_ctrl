// Command cmd_and_ctrl-bot is the S12.5 Discord slash-command bot.
// It runs as a second systemd unit next to the game server and
// exposes /c2-invite + /c2-games + /c2-end + /c2-deck-check +
// /c2-deck-req against an allow-listed set of guilds, answers
// access requests in #account-requests with Approve and Decline
// buttons (ADR 0156's 2026-10-16 amendment), and, with ban sync on,
// ends a person's sessions when the community server bans them,
// takes the player role away or sees them leave (its 2026-10-29
// amendment). Every command
// works by calling back into the game server's admin HTTP API over
// loopback — the bot never mutates game state directly.
//
// Configuration is via environment variables. See
// server/internal/bot/config.go for the full list; all CMDCTRL_*
// names live there.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/bot"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	cfg := bot.ConfigFromEnv()

	// Empty bot token is the canonical "feature off" signal. A
	// dev stack without a Discord app should still start this
	// binary in a smoke-test context and have it exit cleanly.
	if cfg.Disabled() {
		log.Info("bot disabled (CMDCTRL_DISCORD_BOT_TOKEN unset); exiting")
		return
	}

	if err := cfg.Validate(); err != nil {
		log.Error("bot config invalid", "error", err.Error())
		os.Exit(1)
	}

	log.Info("bot config loaded", "config", cfg.Redacted())

	session, err := discordgo.New("Bot " + cfg.BotToken)
	if err != nil {
		log.Error("discordgo.New", "error", err.Error())
		os.Exit(1)
	}

	// Each feature asks only for the intents it needs (bot.Config.Intents):
	// a privileged intent asked for and not switched on in the Developer
	// Portal makes Discord refuse the connection (4014).
	session.Identify.Intents = cfg.Intents()

	client := bot.NewServerClient(cfg.ServerBaseURL, cfg.AdminToken)
	handler := bot.NewHandler(cfg, client, log)

	// Wire the interaction handler before Open — discordgo's
	// AddHandler is goroutine-safe but adding after Open risks
	// dropping events during the race window.
	session.AddHandler(handler.Dispatch)
	if len(cfg.CardChannelIDs) > 0 {
		session.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) { handler.HandleMessage(s, m) })
	}
	if cfg.AccessRequestsEnabled() {
		session.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) { handler.HandleAccessRequestMessage(s, m) })
		log.Info("access requests on: a member without the player role who posts in the channel gets Approve and Decline buttons",
			"channel", cfg.AccessRequestChannelID)
	}
	// Ban sync (ADR 0156's 2026-10-29 amendment, #3325): a ban, the
	// player role taken away, or a leave in the community server ends
	// that person's sessions at once.
	if cfg.BanSyncEnabled() {
		session.AddHandler(func(_ *discordgo.Session, e *discordgo.GuildBanAdd) { handler.HandleBan(e) })
		session.AddHandler(func(_ *discordgo.Session, e *discordgo.GuildMemberUpdate) { handler.HandleMemberUpdate(e) })
		session.AddHandler(func(_ *discordgo.Session, e *discordgo.GuildMemberRemove) { handler.HandleMemberRemove(e) })
		log.Info("ban sync on: a ban, the player role taken away or a leave in the community server ends that person's sessions",
			"guild", cfg.CommunityGuildID)
	}

	// Scheduled tables (ADR 0215 §5, #3321): Interested on our events in
	// the community server reserves a seat, and a moderator's edit,
	// cancel or delete of one goes to the server.
	if cfg.ScheduledEventsEnabled() {
		session.AddHandler(func(_ *discordgo.Session, e *discordgo.GuildScheduledEventUserAdd) {
			handler.HandleScheduledEventUserAdd(e)
		})
		session.AddHandler(func(_ *discordgo.Session, e *discordgo.GuildScheduledEventUserRemove) {
			handler.HandleScheduledEventUserRemove(e)
		})
		session.AddHandler(func(_ *discordgo.Session, e *discordgo.GuildScheduledEventUpdate) {
			handler.HandleScheduledEventUpdate(e)
		})
		session.AddHandler(func(_ *discordgo.Session, e *discordgo.GuildScheduledEventDelete) {
			handler.HandleScheduledEventDelete(e)
		})
		log.Info("scheduled events on: Interested on a scheduled table's event in the community server reserves a seat",
			"guild", cfg.CommunityGuildID)
	}

	// Discord status (ADR 0213 §7, slice 6): the community server's
	// presences, of which only the members who turned it on are forwarded
	// to the server. Off unless CMDCTRL_DISCORD_PRESENCE=1; it needs the
	// Presence intent switched on in the Developer Portal.
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	if cfg.PresenceEnabled() {
		tracker := bot.NewPresenceTracker(cfg.CommunityGuildID, client, log)
		session.AddHandler(func(_ *discordgo.Session, g *discordgo.GuildCreate) { tracker.HandleGuildCreate(g) })
		session.AddHandler(func(_ *discordgo.Session, u *discordgo.PresenceUpdate) { tracker.HandlePresenceUpdate(u) })
		go tracker.Run(ctx)
		log.Info("discord status on: the community server's presences are read, and those of members who turned it on are forwarded",
			"guild", cfg.CommunityGuildID)
	}

	// Guild allow-list enforcement happens in two places:
	//  1. On Ready, register commands on every guild in the
	//     allow-list. Commands on non-listed guilds don't exist,
	//     period.
	//  2. On GuildCreate (bot added to a guild mid-run), register
	//     only if the new guild is on the allow-list. Non-listed
	//     guilds are logged and skipped — we do NOT auto-leave
	//     because an operator might be mid-setup and have not
	//     yet updated CMDCTRL_DISCORD_GUILD_IDS.
	session.AddHandler(func(s *discordgo.Session, _ *discordgo.Ready) {
		log.Info("discord session ready", "username", s.State.User.Username)
		bot.RegisterCommands(s, cfg.AppID, cfg.GuildIDs, log)
	})
	session.AddHandler(func(s *discordgo.Session, g *discordgo.GuildCreate) {
		if !cfg.GuildAllowed(g.ID) {
			log.Warn("bot is in a non-allowed guild; skipping registration", "guild", g.ID, "name", g.Name)
			return
		}
		bot.RegisterCommands(s, cfg.AppID, []string{g.ID}, log)
	})

	// OpenGateway retries without the Server Members and Presence intents
	// when Discord refuses them (4014), so an intent not yet switched on in
	// the Developer Portal costs ban sync its member events, or Discord
	// status its presences, not the bot.
	if err := bot.OpenGateway(session, log); err != nil {
		log.Error("discord session open", "error", err.Error())
		os.Exit(1)
	}
	log.Info("bot running; Ctrl-C or SIGTERM to stop")

	// Block until a shutdown signal arrives. systemd sends
	// SIGTERM on `systemctl stop`; a dev loop uses SIGINT.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	stop()
	log.Info("shutdown signal; closing discord session")
	if err := session.Close(); err != nil {
		log.Warn("discord session close", "error", err.Error())
	}
}
