package discord

// events.go is ADR 0215 §4 (slice 4 of #3321): the REST calls behind a
// scheduled table's Discord Scheduled Event. Creating the event, editing
// it as the plan changes, cancelling or completing it, listing the
// guild's events and reading an event's Interested list.
//
// Same rules as voice.go and lfg.go: the SERVER calls Discord with the
// bot token, the token appears in the Authorization header and nowhere
// else, and Discord's own text is never forwarded.
//
// Every event is EXTERNAL (entity type 3): every member of the server
// can see it, Discord starts and ends it on time by itself, and it needs
// only the Create Events permission on the bot's role (gap 1 and gap 2 of
// the ADR). Nothing here decides WHEN an event is made; that is the
// lobby's schedule manager (lobby/scheduled_events.go).

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ScheduledEventsEnv is ADR 0215's switch: "1" mirrors scheduled tables
// as Discord Scheduled Events in the community server. Read by the
// server (slice 4) and by the bot (slice 5).
const ScheduledEventsEnv = "CMDCTRL_DISCORD_SCHEDULED_EVENTS"

// eventsAuditReason labels the changes in the server's audit log.
const eventsAuditReason = "CMD & CTRL scheduled table"

// Discord's limits an event stays inside.
const (
	maxEventName        = 100
	maxEventDescription = 1000
	maxEventLocation    = 100
	// eventUsersPage is the most users one page of the users endpoint
	// returns.
	eventUsersPage = 100
	// maxEventsBody caps how much of a guild's event list is read: at
	// most 100 events of a few kilobytes each.
	maxEventsBody = 1 << 20
)

// Discord's codes and numbers for events.
const (
	codeUnknownScheduledEvent = 10070
	eventPrivacyGuildOnly     = 2
	eventEntityExternal       = 3
)

// EventStatus is a Discord Scheduled Event's status.
type EventStatus int

const (
	EventScheduled EventStatus = 1
	EventActive    EventStatus = 2
	EventCompleted EventStatus = 3
	EventCanceled  EventStatus = 4
)

// Live reports whether the event can still change: scheduled or active.
func (s EventStatus) Live() bool { return s == EventScheduled || s == EventActive }

// Errors the event calls return, beside voice.go's ErrVoiceRateLimited
// (a *RateLimitError), ErrVoiceUnavailable and ErrBotUnauthorized, which
// mean the same thing here. Text is safe to log.
var (
	// ErrEventsNotConfigured: the feature is off on this deployment.
	ErrEventsNotConfigured = errors.New("discord: scheduled events are off — " + ScheduledEventsEnv + ", " +
		CommunityGuildEnv + " and " + BotTokenEnv + " must all be set")
	// ErrEventsForbidden is Discord's 403: the bot's role lacks Create
	// Events (ADR 0215, the owner's setup).
	ErrEventsForbidden = errors.New("discord: the bot cannot create scheduled events — turn on Create Events for its role in the community server")
	// ErrEventGone is a 404 for the event: someone deleted it on Discord.
	ErrEventGone = errors.New("discord: the scheduled event no longer exists")
	// ErrEventFinished is Discord refusing a change to an event that has
	// completed or been cancelled: its status "can no longer be updated".
	ErrEventFinished = errors.New("discord: the scheduled event has already ended")
	// ErrEventsGuildNotFound is any other 404: the guild id is wrong, or
	// the bot is not in the server.
	ErrEventsGuildNotFound = errors.New("discord: the community server was not found — is the bot in it?")
)

// Events is the scheduled events' configuration. The zero value is
// "off", and every call on it refuses without touching the network.
type Events struct {
	// Token is the bot token (CMDCTRL_DISCORD_BOT_TOKEN).
	Token string
	// GuildID is the community server (CMDCTRL_DISCORD_COMMUNITY_GUILD_ID).
	GuildID string
	// On is the switch (CMDCTRL_DISCORD_SCHEDULED_EVENTS).
	On bool
}

// Enabled reports whether the switch, the guild and the token are set.
func (e Events) Enabled() bool { return e.On && e.Token != "" && e.GuildID != "" }

// MissingToken reports the one supported half-configured state: the
// switch and the guild, but no bot token on this box (it is provisioned
// on production only).
func (e Events) MissingToken() bool { return e.On && e.GuildID != "" && e.Token == "" }

// EventsFromEnv reads ADR 0215's configuration.
//
//   - The switch unset, empty or "0": off, no error.
//   - The switch anything but 1/0 (or true/false, yes/no, on/off): an
//     error naming the variable, and the boot stops.
//   - The switch on without the community guild, or a guild that is not
//     a snowflake: an error naming the variable (VoiceFromEnv's rule).
//   - The switch and the guild, no bot token: an Events whose Enabled()
//     is false and whose MissingToken() is true. main says once that the
//     feature is off and why.
func EventsFromEnv(getenv func(string) string) (Events, error) {
	raw := strings.ToLower(strings.TrimSpace(getenv(ScheduledEventsEnv)))
	switch raw {
	case "", "0", "false", "no", "off":
		return Events{}, nil
	case "1", "true", "yes", "on":
	default:
		return Events{}, fmt.Errorf("%s must be 1 (on), 0 or empty (off)", ScheduledEventsEnv)
	}
	guild := strings.TrimSpace(getenv(CommunityGuildEnv))
	if guild == "" {
		return Events{}, fmt.Errorf("%s is set but %s is not: events are made in the community server, so name it", ScheduledEventsEnv, CommunityGuildEnv)
	}
	if !isSnowflake(guild) {
		return Events{}, fmt.Errorf("%s is not a Discord id (digits only, at most 20)", CommunityGuildEnv)
	}
	return Events{Token: BotFromEnv(getenv).Token, GuildID: guild, On: true}, nil
}

// EventSpec is what an event says: the lobby fills it from a plan.
type EventSpec struct {
	Name        string
	Description string
	// Location is the scheduled table's page.
	Location   string
	Start, End time.Time
}

// Event is one of the guild's events, as Discord holds it.
type Event struct {
	ID          string
	CreatorID   string
	Name        string
	Description string
	Location    string
	Start, End  time.Time
	Status      EventStatus
}

// Matches reports whether e already says what s says, so an edit would
// change nothing. Times compare to the second, as Discord keeps them.
func (e Event) Matches(s EventSpec) bool {
	s = s.clean()
	return e.Name == s.Name && e.Description == s.Description && e.Location == s.Location &&
		e.Start.Truncate(time.Second).Equal(s.Start.Truncate(time.Second)) &&
		e.End.Truncate(time.Second).Equal(s.End.Truncate(time.Second))
}

// clean cuts every field to Discord's limits. A blank name is "Table".
func (s EventSpec) clean() EventSpec {
	s.Name = cutRunes(strings.TrimSpace(s.Name), maxEventName)
	if s.Name == "" {
		s.Name = "Table"
	}
	s.Description = cutRunes(strings.TrimSpace(s.Description), maxEventDescription)
	s.Location = cutRunes(strings.TrimSpace(s.Location), maxEventLocation)
	return s
}

// eventJSON is Discord's event object, the part we read and write.
type eventJSON struct {
	ID                 string            `json:"id,omitempty"`
	CreatorID          string            `json:"creator_id,omitempty"`
	Name               string            `json:"name,omitempty"`
	Description        *string           `json:"description,omitempty"`
	ScheduledStartTime string            `json:"scheduled_start_time,omitempty"`
	ScheduledEndTime   string            `json:"scheduled_end_time,omitempty"`
	PrivacyLevel       int               `json:"privacy_level,omitempty"`
	EntityType         int               `json:"entity_type,omitempty"`
	EntityMetadata     *eventMetadataRaw `json:"entity_metadata,omitempty"`
	Status             int               `json:"status,omitempty"`
}

type eventMetadataRaw struct {
	Location string `json:"location,omitempty"`
}

func (j eventJSON) event() Event {
	e := Event{ID: j.ID, CreatorID: j.CreatorID, Name: j.Name, Status: EventStatus(j.Status)}
	if j.Description != nil {
		e.Description = *j.Description
	}
	if j.EntityMetadata != nil {
		e.Location = j.EntityMetadata.Location
	}
	e.Start, _ = time.Parse(time.RFC3339, j.ScheduledStartTime)
	e.End, _ = time.Parse(time.RFC3339, j.ScheduledEndTime)
	return e
}

func rfc3339(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// body is a create or edit body. keepStart leaves the start out: an
// active event's start cannot move.
func (s EventSpec) body(keepStart bool) eventJSON {
	s = s.clean()
	desc := s.Description
	j := eventJSON{
		Name:             s.Name,
		Description:      &desc,
		ScheduledEndTime: rfc3339(s.End),
		PrivacyLevel:     eventPrivacyGuildOnly,
		EntityType:       eventEntityExternal,
		EntityMetadata:   &eventMetadataRaw{Location: s.Location},
	}
	if !keepStart {
		j.ScheduledStartTime = rfc3339(s.Start)
	}
	return j
}

// Create makes an event and returns its id.
func (e Events) Create(ctx context.Context, client *http.Client, s EventSpec) (string, error) {
	var out eventJSON
	if err := e.call(ctx, client, http.MethodPost, "/guilds/"+e.GuildID+"/scheduled-events", s.body(false), &out, 0); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", errors.New("discord: scheduled event response carried no id")
	}
	return out.ID, nil
}

// Modify edits an event to say s. keepStart leaves the start as it is,
// for an event that has begun. ErrEventGone when it was deleted on
// Discord; ErrEventFinished when it has ended.
func (e Events) Modify(ctx context.Context, client *http.Client, id string, s EventSpec, keepStart bool) error {
	return e.call(ctx, client, http.MethodPatch, "/guilds/"+e.GuildID+"/scheduled-events/"+id, s.body(keepStart), nil, 0)
}

// SetStatus moves an event to status: EventCanceled for a plan that
// will not happen, EventCompleted for a game that has ended. An event
// already ended or gone is success: there is nothing left to change.
func (e Events) SetStatus(ctx context.Context, client *http.Client, id string, status EventStatus) error {
	err := e.call(ctx, client, http.MethodPatch, "/guilds/"+e.GuildID+"/scheduled-events/"+id,
		eventJSON{Status: int(status)}, nil, 0)
	if errors.Is(err, ErrEventGone) || errors.Is(err, ErrEventFinished) {
		return nil
	}
	return err
}

// Get reads one event. ErrEventGone when it was deleted.
func (e Events) Get(ctx context.Context, client *http.Client, id string) (Event, error) {
	var out eventJSON
	if err := e.call(ctx, client, http.MethodGet, "/guilds/"+e.GuildID+"/scheduled-events/"+id, nil, &out, 0); err != nil {
		return Event{}, err
	}
	return out.event(), nil
}

// List reads the guild's events: every one Discord still holds, ours
// and anyone else's. The caller tells them apart by CreatorID.
func (e Events) List(ctx context.Context, client *http.Client) ([]Event, error) {
	var out []eventJSON
	if err := e.call(ctx, client, http.MethodGet, "/guilds/"+e.GuildID+"/scheduled-events", nil, &out, maxEventsBody); err != nil {
		return nil, err
	}
	evs := make([]Event, len(out))
	for i, j := range out {
		evs[i] = j.event()
	}
	return evs, nil
}

// Users reads one page of an event's Interested list: up to 100 user
// ids above after ("" for the first page), in ascending order of id,
// the only order Discord gives (ADR 0215 gap 3).
func (e Events) Users(ctx context.Context, client *http.Client, id, after string) ([]string, error) {
	q := url.Values{"limit": {fmt.Sprint(eventUsersPage)}}
	if after != "" {
		q.Set("after", after)
	}
	var out []struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := e.call(ctx, client, http.MethodGet, "/guilds/"+e.GuildID+"/scheduled-events/"+id+"/users?"+q.Encode(),
		nil, &out, maxEventsBody); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(out))
	for _, u := range out {
		if u.User.ID != "" {
			ids = append(ids, u.User.ID)
		}
	}
	return ids, nil
}

// BotUserID reads the bot's own user id: the creator_id of the events
// it made, which the boot reconcile looks for.
func (e Events) BotUserID(ctx context.Context, client *http.Client) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	if err := e.call(ctx, client, http.MethodGet, "/users/@me", nil, &out, 0); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", errors.New("discord: /users/@me carried no id")
	}
	return out.ID, nil
}

// call sends one request through botREST and gives the voice-worded
// errors an event's meaning. limit 0 is botREST's default cap.
func (e Events) call(ctx context.Context, client *http.Client, method, path string, body, out any, limit int64) error {
	if !e.Enabled() {
		return ErrEventsNotConfigured
	}
	if limit == 0 {
		limit = maxDMBody
	}
	err := botRESTLimit(ctx, client, e.Token, eventsAuditReason, method, path, body, out, nil, limit)
	var (
		nf *notFoundError
		se *restStatusError
	)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrVoiceForbidden):
		return ErrEventsForbidden
	case errors.As(err, &nf) && nf.code == codeUnknownScheduledEvent:
		return ErrEventGone
	case errors.As(err, &nf):
		return fmt.Errorf("%w (code %d)", ErrEventsGuildNotFound, nf.code)
	case errors.As(err, &se) && se.status == http.StatusBadRequest && method == http.MethodPatch:
		// Discord answers 400 to a change of a completed or cancelled
		// event; a body we build is otherwise always valid.
		return fmt.Errorf("%w (code %d)", ErrEventFinished, se.code)
	default:
		return err
	}
}
