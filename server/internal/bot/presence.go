package bot

// presence.go is ADR 0213 §7 (slice 6, #3313): the bot reads the Discord
// status of the members of the CMD & CTRL Discord server and forwards,
// for the members who turned "Show my Discord status" on, their status
// and the name of a game they are Playing to the server.
//
// With CMDCTRL_DISCORD_PRESENCE=1 and CMDCTRL_DISCORD_COMMUNITY_GUILD_ID,
// the bot asks Discord for the privileged Presence intent
// (GUILD_PRESENCES). The owner switches it on once, in the Developer
// Portal: the application, Bot, Privileged Gateway Intents, Presence
// Intent. If it is not on, Discord refuses the connection with close
// code 4014 and OpenGateway connects again without it, logging an ERROR
// that names the switch: everything else keeps working.
//
// The tracker keeps the latest presence of each community-server member
// in memory, from Guild Create (which carries the members who are not
// offline) and Presence Update. It ignores every other server. Every
// PresenceSubjectsEvery it asks the server which Discord ids turned the
// switch on and sends their whole set; every PresenceFlushEvery it sends
// the ones that changed. Members who have not opted in never leave the
// bot process. What leaves is the status and, for a Playing activity
// (type 0) only, its name; never a custom status's text, Listening,
// Streaming, or any details or state. Nothing is logged by person.

import (
	"context"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

// PresenceEnv turns Discord status on with "1", in the bot and the
// server alike.
const PresenceEnv = "CMDCTRL_DISCORD_PRESENCE"

const (
	// PresenceFlushEvery is how often the changes are sent (§7: 15 s).
	PresenceFlushEvery = 15 * time.Second
	// PresenceSubjectsEvery is how often the subjects are read again and
	// the whole set sent (§7: 5 minutes).
	PresenceSubjectsEvery = 5 * time.Minute
	// presenceCallTimeout bounds one call to the server.
	presenceCallTimeout = 10 * time.Second
	// maxPlaying is the server's cut, applied here too so nothing longer
	// leaves the bot.
	maxPlaying = 64
)

// PresenceEnabled reports whether the bot reads Discord presence.
func (c Config) PresenceEnabled() bool {
	return c.Presence && c.CommunityGuildID != ""
}

// presenceAPI is the server half: ServerClient, or a test's fake.
type presenceAPI interface {
	DiscordPresenceSubjects(ctx context.Context) ([]string, error)
	PutDiscordPresence(ctx context.Context, full bool, batch []PresenceEntry) error
}

// PresenceTracker is the bot's memory of the community server's
// presences, and what it forwards.
type PresenceTracker struct {
	guild string
	api   presenceAPI
	log   *slog.Logger

	mu       sync.Mutex
	latest   map[string]PresenceEntry
	subjects map[string]bool
	dirty    map[string]bool
	// known is whether the subjects have been read at least once; until
	// then nothing is sent.
	known bool
}

// NewPresenceTracker builds a tracker for the community server.
func NewPresenceTracker(guildID string, api presenceAPI, log *slog.Logger) *PresenceTracker {
	if log == nil {
		log = slog.Default()
	}
	return &PresenceTracker{
		guild: guildID, api: api, log: log,
		latest: map[string]PresenceEntry{}, subjects: map[string]bool{}, dirty: map[string]bool{},
	}
}

// entryOf is what the bot keeps of one presence.
func entryOf(p *discordgo.Presence) (PresenceEntry, bool) {
	if p == nil || p.User == nil || p.User.ID == "" || p.User.Bot {
		return PresenceEntry{}, false
	}
	e := PresenceEntry{DiscordID: p.User.ID, Status: statusOf(p.Status)}
	for _, a := range p.Activities {
		if a != nil && a.Type == discordgo.ActivityTypeGame {
			e.Playing = cutPlaying(a.Name)
			break
		}
	}
	if e.Status == "offline" {
		e.Playing = ""
	}
	return e, true
}

// statusOf maps Discord's status onto the four the server takes. An
// invisible member reads as offline, as Discord shows them.
func statusOf(s discordgo.Status) string {
	switch s {
	case discordgo.StatusOnline:
		return "online"
	case discordgo.StatusIdle:
		return "idle"
	case discordgo.StatusDoNotDisturb:
		return "dnd"
	}
	return "offline"
}

func cutPlaying(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxPlaying {
		s = strings.TrimSpace(string(r[:maxPlaying]))
	}
	return s
}

func (t *PresenceTracker) noteLocked(e PresenceEntry) {
	if old, ok := t.latest[e.DiscordID]; ok && old == e {
		return
	}
	t.latest[e.DiscordID] = e
	if t.subjects[e.DiscordID] {
		t.dirty[e.DiscordID] = true
	}
}

// HandleGuildCreate takes the presences a Guild Create carries, for the
// community server only.
func (t *PresenceTracker) HandleGuildCreate(g *discordgo.GuildCreate) {
	if t == nil || g == nil || g.Guild == nil || g.ID != t.guild {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, p := range g.Presences {
		if e, ok := entryOf(p); ok {
			t.noteLocked(e)
		}
	}
}

// HandlePresenceUpdate takes one Presence Update, for the community
// server only.
func (t *PresenceTracker) HandlePresenceUpdate(u *discordgo.PresenceUpdate) {
	if t == nil || u == nil || u.GuildID != t.guild {
		return
	}
	e, ok := entryOf(&u.Presence)
	if !ok {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.noteLocked(e)
}

// RefreshSubjects reads the opted-in Discord ids from the server. On a
// failure the last list stands.
func (t *PresenceTracker) RefreshSubjects(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, presenceCallTimeout)
	defer cancel()
	ids, err := t.api.DiscordPresenceSubjects(ctx)
	if err != nil {
		return err
	}
	next := make(map[string]bool, len(ids))
	for _, id := range ids {
		next[id] = true
	}
	t.mu.Lock()
	t.subjects, t.known = next, true
	for id := range t.dirty {
		if !next[id] {
			delete(t.dirty, id)
		}
	}
	t.mu.Unlock()
	return nil
}

// batchLocked is what to send: every subject the bot has a presence for
// (full), or the subjects that changed since the last send.
func (t *PresenceTracker) batchLocked(full bool) []PresenceEntry {
	var out []PresenceEntry
	if full {
		for id := range t.subjects {
			if e, ok := t.latest[id]; ok {
				out = append(out, e)
			}
		}
	} else {
		for id := range t.dirty {
			if e, ok := t.latest[id]; ok && t.subjects[id] {
				out = append(out, e)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DiscordID < out[j].DiscordID })
	return out
}

// Flush sends the changes, or the whole set. A changes batch with
// nothing in it is not sent; a whole set always is, so the server drops
// a member who went offline or turned the switch off. Nothing is sent
// before the subjects have been read once.
func (t *PresenceTracker) Flush(ctx context.Context, full bool) error {
	t.mu.Lock()
	if !t.known {
		t.mu.Unlock()
		return nil
	}
	batch := t.batchLocked(full)
	dirty := t.dirty
	t.dirty = map[string]bool{}
	t.mu.Unlock()
	if !full && len(batch) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, presenceCallTimeout)
	defer cancel()
	if err := t.api.PutDiscordPresence(ctx, full, batch); err != nil {
		// Put the changes back for the next try.
		t.mu.Lock()
		for id := range dirty {
			t.dirty[id] = true
		}
		t.mu.Unlock()
		return err
	}
	return nil
}

// Run reads the subjects and sends the whole set at once, then the
// changes every PresenceFlushEvery and the subjects and the whole set
// every PresenceSubjectsEvery, until ctx ends.
func (t *PresenceTracker) Run(ctx context.Context) {
	t.cycle(ctx, true)
	flush := time.NewTicker(PresenceFlushEvery)
	defer flush.Stop()
	full := time.NewTicker(PresenceSubjectsEvery)
	defer full.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-full.C:
			t.cycle(ctx, true)
		case <-flush.C:
			t.cycle(ctx, false)
		}
	}
}

func (t *PresenceTracker) cycle(ctx context.Context, full bool) {
	if full {
		if err := t.RefreshSubjects(ctx); err != nil {
			t.log.Warn("discord status: reading who turned it on failed; keeping the last list", "error", err.Error())
		}
	}
	if err := t.Flush(ctx, full); err != nil {
		t.log.Warn("discord status: forwarding to the server failed; trying again next round", "full", full, "error", err.Error())
	}
}

// Counts is how many members the tracker holds and how many opted in,
// for the log. Never who.
func (t *PresenceTracker) Counts() (members, subjects int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.latest), len(t.subjects)
}
