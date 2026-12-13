package bot

// scheduled.go is ADR 0215 §5 (slice 5 of #3321): Interested on a
// scheduled table's Discord event reserves a seat. With
// CMDCTRL_DISCORD_SCHEDULED_EVENTS=1 and the community guild set, the bot
// asks for the Guild Scheduled Events intent and forwards, for the
// community server only:
//
//   - GUILD_SCHEDULED_EVENT_USER_ADD and _USER_REMOVE to the server's
//     POST /admin/scheduled-events/{event_id}/rsvps, with the time the
//     bot heard it, which is the RSVP's place in the order;
//   - GUILD_SCHEDULED_EVENT_UPDATE and _DELETE to
//     POST /admin/scheduled-events/{event_id}/discord-change, so a
//     moderator's cancel or delete cancels the plan and any other edit is
//     put back.
//
// The bot decides nothing about the list: the server does. An event no
// scheduled table owns answers 404 and costs one loopback call, with no
// log line. A call the server did not answer (a deploy) is tried three
// times, as ban sync's is; the server's 5-minute REST reconcile catches
// anything that still slips. The bot logs no Discord id.

import (
	"context"
	"errors"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	// scheduledCallTimeout bounds one call to the server.
	scheduledCallTimeout = 10 * time.Second
	// scheduledAttempts is how many times a call the server did not
	// answer is tried.
	scheduledAttempts = 3
)

// HandleScheduledEventUserAdd is the GUILD_SCHEDULED_EVENT_USER_ADD callback.
func (h *Handler) HandleScheduledEventUserAdd(e *discordgo.GuildScheduledEventUserAdd) {
	if e == nil {
		return
	}
	h.forwardInterested(e.GuildID, e.GuildScheduledEventID, e.UserID, true)
}

// HandleScheduledEventUserRemove is the GUILD_SCHEDULED_EVENT_USER_REMOVE callback.
func (h *Handler) HandleScheduledEventUserRemove(e *discordgo.GuildScheduledEventUserRemove) {
	if e == nil {
		return
	}
	h.forwardInterested(e.GuildID, e.GuildScheduledEventID, e.UserID, false)
}

// HandleScheduledEventUpdate is the GUILD_SCHEDULED_EVENT_UPDATE callback.
func (h *Handler) HandleScheduledEventUpdate(e *discordgo.GuildScheduledEventUpdate) {
	if e == nil || e.GuildScheduledEvent == nil {
		return
	}
	h.forwardChange(e.GuildID, e.ID, false, int(e.Status))
}

// HandleScheduledEventDelete is the GUILD_SCHEDULED_EVENT_DELETE callback.
func (h *Handler) HandleScheduledEventDelete(e *discordgo.GuildScheduledEventDelete) {
	if e == nil || e.GuildScheduledEvent == nil {
		return
	}
	h.forwardChange(e.GuildID, e.ID, true, int(e.Status))
}

func (h *Handler) forwardInterested(guildID, eventID, userID string, interested bool) {
	if !h.cfg.ScheduledEventsEnabled() || guildID != h.cfg.CommunityGuildID || eventID == "" || userID == "" {
		return
	}
	at := h.clock()
	h.retryScheduled("interested", func(ctx context.Context) error {
		_, err := h.client.ForwardInterested(ctx, eventID, userID, interested, at)
		return err
	})
}

func (h *Handler) forwardChange(guildID, eventID string, deleted bool, status int) {
	if !h.cfg.ScheduledEventsEnabled() || guildID != h.cfg.CommunityGuildID || eventID == "" {
		return
	}
	h.retryScheduled("event change", func(ctx context.Context) error {
		outcome, err := h.client.ForwardEventChange(ctx, eventID, deleted, status)
		if err == nil && outcome == "cancelled" {
			h.log.Info("scheduled events: a scheduled table was cancelled from Discord")
		}
		return err
	})
}

// retryScheduled runs call, trying again while the server does not
// answer. discordgo runs each handler on its own goroutine, so the waits
// block nothing else.
func (h *Handler) retryScheduled(what string, call func(context.Context) error) {
	for attempt := 1; ; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), scheduledCallTimeout)
		err := call(ctx)
		cancel()
		switch {
		case err == nil, errors.Is(err, ErrScheduledEventNotOurs):
			return
		case !errors.Is(err, ErrServerUnreachable) || attempt >= scheduledAttempts:
			h.log.Warn("scheduled events: the server did not take the "+what+"; its reconcile catches it within 5 minutes",
				"attempt", attempt, "error", err.Error())
			return
		}
		h.pause(time.Duration(attempt) * 2 * time.Second)
	}
}

// clock is the time an event reached the bot, or what a test put in
// Handler.now.
func (h *Handler) clock() time.Time {
	if h.now != nil {
		return h.now()
	}
	return time.Now()
}
