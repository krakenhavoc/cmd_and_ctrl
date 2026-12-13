package bot

// Tests for scheduled.go (ADR 0215 §5): which gateway events the bot
// forwards, the intent it asks for, and the calls it makes. What a click
// does to a list is the server's, tested in lobby/scheduled_discord_test.go.

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
)

type schedCall struct {
	Path string
	Body map[string]any
}

type schedServer struct {
	mu     sync.Mutex
	calls  []schedCall
	status int
}

func newSchedServer(t *testing.T, status int) (*schedServer, *httptest.Server) {
	t.Helper()
	f := &schedServer{status: status}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /admin/login", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"token": "bot-session"})
	})
	mux.HandleFunc("POST /admin/scheduled-events/{event_id}/{what}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer bot-session" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.calls = append(f.calls, schedCall{Path: r.URL.Path, Body: body})
		status := f.status
		f.mu.Unlock()
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"outcome": "reserved"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *schedServer) got() []schedCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]schedCall(nil), f.calls...)
}

func schedConfig() Config {
	return Config{GuildIDs: []string{syncGuild}, CommunityGuildID: syncGuild, ScheduledEvents: true}
}

func TestScheduledEventsIntentOnlyWhenOn(t *testing.T) {
	on := schedConfig()
	if on.Intents()&discordgo.IntentGuildScheduledEvents == 0 {
		t.Error("on: the Guild Scheduled Events intent is not asked for")
	}
	off := schedConfig()
	off.ScheduledEvents = false
	if off.Intents()&discordgo.IntentGuildScheduledEvents != 0 {
		t.Error("off: the intent is asked for")
	}
	noGuild := schedConfig()
	noGuild.CommunityGuildID = ""
	if noGuild.ScheduledEventsEnabled() {
		t.Error("enabled without the community guild")
	}
	if on.Intents()&discordgo.IntentGuildMembers != 0 {
		t.Error("scheduled events asked for a privileged intent")
	}
}

func TestScheduledEventsForwardInterestedFromTheCommunityServer(t *testing.T) {
	f, srv := newSchedServer(t, http.StatusOK)
	var logs bytes.Buffer
	h := NewHandler(schedConfig(), NewServerClient(srv.URL, "admin"), slog.New(slog.NewTextHandler(&logs, nil)))
	at := time.Date(2026, 12, 13, 19, 0, 0, 0, time.UTC)
	h.now = func() time.Time { return at }

	h.HandleScheduledEventUserAdd(&discordgo.GuildScheduledEventUserAdd{GuildID: syncGuild, GuildScheduledEventID: "77", UserID: memberID})
	h.HandleScheduledEventUserRemove(&discordgo.GuildScheduledEventUserRemove{GuildID: syncGuild, GuildScheduledEventID: "77", UserID: memberID})
	// Another server's event: not forwarded.
	h.HandleScheduledEventUserAdd(&discordgo.GuildScheduledEventUserAdd{GuildID: otherGuild, GuildScheduledEventID: "78", UserID: memberID})
	h.HandleScheduledEventDelete(&discordgo.GuildScheduledEventDelete{GuildScheduledEvent: &discordgo.GuildScheduledEvent{
		ID: "77", GuildID: syncGuild, Status: discordgo.GuildScheduledEventStatusCanceled}})

	got := f.got()
	if len(got) != 3 {
		t.Fatalf("calls = %+v, want 3", got)
	}
	if got[0].Path != "/admin/scheduled-events/77/rsvps" || got[0].Body["discord_id"] != memberID ||
		got[0].Body["interested"] != true || got[0].Body["at"] != float64(at.UnixMilli()) {
		t.Errorf("add = %+v", got[0])
	}
	if got[1].Body["interested"] != false {
		t.Errorf("remove = %+v", got[1])
	}
	if got[2].Path != "/admin/scheduled-events/77/discord-change" || got[2].Body["deleted"] != true {
		t.Errorf("delete = %+v", got[2])
	}
	if strings.Contains(logs.String(), memberID) {
		t.Errorf("a Discord id reached the log: %s", logs.String())
	}

	off := schedConfig()
	off.ScheduledEvents = false
	h2 := NewHandler(off, NewServerClient(srv.URL, "admin"), slog.New(slog.NewTextHandler(&logs, nil)))
	h2.HandleScheduledEventUserAdd(&discordgo.GuildScheduledEventUserAdd{GuildID: syncGuild, GuildScheduledEventID: "77", UserID: memberID})
	if n := len(f.got()); n != 3 {
		t.Errorf("off still forwarded: %d calls", n)
	}
}

func TestScheduledEventsNotOursIsQuiet(t *testing.T) {
	_, srv := newSchedServer(t, http.StatusNotFound)
	var logs bytes.Buffer
	h := NewHandler(schedConfig(), NewServerClient(srv.URL, "admin"), slog.New(slog.NewTextHandler(&logs, nil)))
	var waits int
	h.sleep = func(time.Duration) { waits++ }
	h.HandleScheduledEventUserAdd(&discordgo.GuildScheduledEventUserAdd{GuildID: syncGuild, GuildScheduledEventID: "5", UserID: memberID})
	if logs.Len() != 0 || waits != 0 {
		t.Errorf("a 404 was logged or retried: waits %d, logs %s", waits, logs.String())
	}
}

func TestScheduledEventsRetryWhileTheServerIsDown(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	base := srv.URL
	srv.Close()
	var logs bytes.Buffer
	h := NewHandler(schedConfig(), NewServerClient(base, "admin"), slog.New(slog.NewTextHandler(&logs, nil)))
	var waits int
	h.sleep = func(time.Duration) { waits++ }
	h.HandleScheduledEventUserAdd(&discordgo.GuildScheduledEventUserAdd{GuildID: syncGuild, GuildScheduledEventID: "5", UserID: memberID})
	if waits != scheduledAttempts-1 {
		t.Errorf("waited %d times, want %d", waits, scheduledAttempts-1)
	}
	if !strings.Contains(logs.String(), "reconcile") {
		t.Errorf("giving up was not logged: %s", logs.String())
	}
}

func TestScheduledEventsValidate(t *testing.T) {
	c := Config{BotToken: "x", AppID: "1", GuildIDs: []string{syncGuild}, AdminToken: "a", ScheduledEvents: true,
		ServerBaseURL: "http://127.0.0.1:8080", ClientBaseURL: "https://cmd.example"}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), CommunityGuildEnv) {
		t.Errorf("Validate = %v, want one naming %s", err, CommunityGuildEnv)
	}
}
