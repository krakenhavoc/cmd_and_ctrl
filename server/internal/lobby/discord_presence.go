package lobby

// discord_presence.go is ADR 0213 §7, slice 6 (#3313): a person's
// Discord status, read by the bot and shown to their friends.
//
//	GET  /admin/discord-presence/subjects  the Discord ids that turned Discord status on
//	POST /admin/discord-presence           the bot's batch of statuses
//
// Both are the bot's, with its admin session, as ban sync's route is.
// Both answer 503 unless CMDCTRL_DISCORD_PRESENCE=1 and there is a
// database. The bot asks for the subjects every 5 minutes and forwards
// only those members: everyone else never leaves the bot process. It
// sends the changes every 15 seconds and the whole set ("full": true)
// every 5 minutes.
//
// What is kept: the status (online, idle, dnd or offline) and, for a
// Playing activity only, its name cut to 64 characters; in memory
// (presence.Discord), for at most 15 minutes without a refresh. Never
// written down, never logged by person (the log carries counts) and never
// put in a metric. The server stores a batch entry only for a Discord id
// that turned the switch on, whatever the bot sends.
//
// Who sees it: a friend, or someone the person has played with, exactly
// as §5's presence setting allows. It is a second line beside the C2
// state, and an offline Discord status shows nothing.

import (
	"context"
	"net/http"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/presence"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/social"
)

// DiscordPresenceEnv turns slice 6 on with "1", in both the server and
// the bot.
const DiscordPresenceEnv = "CMDCTRL_DISCORD_PRESENCE"

// maxDiscordPresenceBatch bounds one POST: far more than the community
// server's members who could turn the switch on.
const maxDiscordPresenceBatch = 5000

const errDiscordPresenceOff = "Discord status is not available on this server (" + DiscordPresenceEnv + " is not set)"

// DiscordView is the Discord line of a presence.
type DiscordView struct {
	// Status is online, idle or dnd (offline is not shown).
	Status string `json:"status"`
	// Playing is the name of a game they are Playing on Discord.
	Playing string `json:"playing,omitempty"`
}

// discordSubjectsResponse is GET /admin/discord-presence/subjects.
type discordSubjectsResponse struct {
	DiscordIDs []string `json:"discord_ids"`
}

// discordPresenceEntry is one member in a batch.
type discordPresenceEntry struct {
	DiscordID string `json:"discord_id"`
	Status    string `json:"status"`
	Playing   string `json:"playing,omitempty"`
}

// discordPresenceBody is POST /admin/discord-presence.
type discordPresenceBody struct {
	// Full is the whole set: every member it does not name is dropped.
	Full      bool                   `json:"full"`
	Presences []discordPresenceEntry `json:"presences"`
}

type discordPresenceResponse struct {
	Stored int `json:"stored"`
}

// discordPresenceOn is whether slice 6 runs: the switch, a database for
// the setting, and the map.
func (c Config) discordPresenceOn() bool {
	return c.DiscordPresence && c.Social != nil && c.Presence != nil && c.Presence.Discord != nil
}

// adminDiscordPresenceSubjects is GET /admin/discord-presence/subjects.
func adminDiscordPresenceSubjects(c Config, w http.ResponseWriter, r *http.Request) error {
	if !c.discordPresenceOn() {
		return httpError(http.StatusServiceUnavailable, errDiscordPresenceOff)
	}
	ids, err := c.Social.DiscordSubjects(r.Context())
	if err != nil {
		c.logger().Error("listing Discord status subjects failed", "err", err)
		return httpError(http.StatusInternalServerError, "something went wrong; try again")
	}
	w.Header().Set("Cache-Control", "no-store")
	return writeJSON(w, http.StatusOK, discordSubjectsResponse{DiscordIDs: ids})
}

// adminPutDiscordPresence is POST /admin/discord-presence: the bot's
// batch. Entries for a Discord id that has not turned the switch on, or
// with a status that is not one of the four, are dropped.
func adminPutDiscordPresence(c Config, w http.ResponseWriter, r *http.Request) error {
	if !c.discordPresenceOn() {
		return httpError(http.StatusServiceUnavailable, errDiscordPresenceOff)
	}
	var body discordPresenceBody
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if len(body.Presences) > maxDiscordPresenceBatch {
		return httpError(http.StatusRequestEntityTooLarge, "too many presences in one batch")
	}
	subjects, err := c.Social.DiscordSubjects(r.Context())
	if err != nil {
		c.logger().Error("listing Discord status subjects failed", "err", err)
		return httpError(http.StatusInternalServerError, "something went wrong; try again")
	}
	allowed := make(map[string]bool, len(subjects))
	for _, id := range subjects {
		allowed[id] = true
	}
	batch := make(map[string]presence.DiscordStatus, len(body.Presences))
	for _, p := range body.Presences {
		id := strings.TrimSpace(p.DiscordID)
		if !allowed[id] || !presence.ValidDiscordStatus(p.Status) {
			continue
		}
		batch[id] = presence.DiscordStatus{Status: p.Status, Playing: p.Playing}
	}
	stored := c.Presence.Discord.Put(batch, body.Full)
	// Counts only: never who, never what.
	c.logger().Debug("discord presence batch", "received", len(body.Presences), "stored", stored, "full", body.Full)
	return writeJSON(w, http.StatusOK, discordPresenceResponse{Stored: stored})
}

// fillDiscordLines puts the Discord line on each presence already
// filled in (fillPresence), for the people who turned Discord status on.
// A friend whose presence the caller may not see reads offline with no
// line, as does a Played with row with no presence.
func (c Config) fillDiscordLines(ctx context.Context, out *friendsResponse) error {
	if !c.discordPresenceOn() {
		return nil
	}
	ids := make([]string, 0, len(out.Friends)+len(out.PlayedWith))
	for _, f := range out.Friends {
		if f.Presence != nil {
			ids = append(ids, f.UserID)
		}
	}
	for _, m := range out.PlayedWith {
		if m.Presence != nil {
			ids = append(ids, m.UserID.String())
		}
	}
	if len(ids) == 0 {
		return nil
	}
	subjects, err := c.Social.DiscordStatusOf(ctx, ids)
	if err != nil {
		return err
	}
	if len(subjects) == 0 {
		return nil
	}
	// A friend's presence is hidden ("offline" with no table) when their
	// setting does not show it to the caller; that rule is re-asked here
	// so a hidden presence never gains a Discord line.
	settings, err := c.Social.PresenceSettings(ctx, ids)
	if err != nil {
		return err
	}
	line := func(user string) *DiscordView {
		st, ok := c.Presence.Discord.Get(subjects[user])
		if subjects[user] == "" || !ok || st.Status == presence.DiscordOffline {
			return nil
		}
		return &DiscordView{Status: st.Status, Playing: st.Playing}
	}
	for i := range out.Friends {
		f := &out.Friends[i]
		if f.Presence == nil || !presenceVisible(settings[f.UserID], true, true) {
			continue
		}
		f.Presence.Discord = line(f.UserID)
	}
	for i := range out.PlayedWith {
		m := &out.PlayedWith[i]
		id := m.UserID.String()
		if m.Presence == nil || settings[id] != social.PresencePlayedWith {
			continue
		}
		m.Presence.Discord = line(id)
	}
	return nil
}
