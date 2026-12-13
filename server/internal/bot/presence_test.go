package bot

// Tests for presence.go (ADR 0213 §7, slice 6): what the bot keeps of the
// community server's presences, what it forwards and to whom, with a fake
// server and fake Discord events; and the Presence intent's 4014 fallback.

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/gorilla/websocket"
)

type fakePresenceAPI struct {
	mu       sync.Mutex
	subjects []string
	subErr   error
	putErr   error
	puts     []fakePut
}

type fakePut struct {
	full  bool
	batch []PresenceEntry
}

func (f *fakePresenceAPI) DiscordPresenceSubjects(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.subjects...), f.subErr
}

func (f *fakePresenceAPI) PutDiscordPresence(_ context.Context, full bool, batch []PresenceEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.putErr != nil {
		return f.putErr
	}
	f.puts = append(f.puts, fakePut{full, append([]PresenceEntry(nil), batch...)})
	return nil
}

func (f *fakePresenceAPI) last(t *testing.T) fakePut {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.puts) == 0 {
		t.Fatal("nothing was forwarded")
	}
	return f.puts[len(f.puts)-1]
}

func (f *fakePresenceAPI) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.puts)
}

const community = "100"

func presenceOf(id string, status discordgo.Status, acts ...*discordgo.Activity) *discordgo.Presence {
	return &discordgo.Presence{User: &discordgo.User{ID: id}, Status: status, Activities: acts}
}

func update(guild, id string, status discordgo.Status, acts ...*discordgo.Activity) *discordgo.PresenceUpdate {
	return &discordgo.PresenceUpdate{Presence: *presenceOf(id, status, acts...), GuildID: guild}
}

func TestPresenceForwardsOnlyOptedInMembersAndOnlyPlaying(t *testing.T) {
	ctx := context.Background()
	api := &fakePresenceAPI{subjects: []string{"ana"}}
	tr := NewPresenceTracker(community, api, discardLogger())

	tr.HandleGuildCreate(&discordgo.GuildCreate{Guild: &discordgo.Guild{ID: community, Presences: []*discordgo.Presence{
		presenceOf("ana", discordgo.StatusOnline,
			&discordgo.Activity{Type: discordgo.ActivityTypeCustom, Name: "Custom Status", State: "feeling private"},
			&discordgo.Activity{Type: discordgo.ActivityTypeGame, Name: "  Balatro  "}),
		presenceOf("bob", discordgo.StatusDoNotDisturb, &discordgo.Activity{Type: discordgo.ActivityTypeGame, Name: "Hades"}),
	}}})
	// Another server's guild create is ignored.
	tr.HandleGuildCreate(&discordgo.GuildCreate{Guild: &discordgo.Guild{ID: "999", Presences: []*discordgo.Presence{
		presenceOf("ana", discordgo.StatusIdle),
	}}})

	// Nothing leaves before the subjects are known.
	if err := tr.Flush(ctx, true); err != nil || api.count() != 0 {
		t.Fatalf("a flush before the subjects: %v, %d puts", err, api.count())
	}
	if err := tr.RefreshSubjects(ctx); err != nil {
		t.Fatal(err)
	}
	if err := tr.Flush(ctx, true); err != nil {
		t.Fatal(err)
	}
	got := api.last(t)
	if !got.full || len(got.batch) != 1 || got.batch[0] != (PresenceEntry{DiscordID: "ana", Status: "online", Playing: "Balatro"}) {
		t.Fatalf("the whole set: %+v", got)
	}

	// Listening and Streaming are never forwarded; an update from another
	// server is ignored; a member who has not opted in never leaves.
	tr.HandlePresenceUpdate(update(community, "ana", discordgo.StatusIdle,
		&discordgo.Activity{Type: discordgo.ActivityTypeListening, Name: "Spotify", Details: "a song"},
		&discordgo.Activity{Type: discordgo.ActivityTypeStreaming, Name: "Twitch"}))
	tr.HandlePresenceUpdate(update("999", "ana", discordgo.StatusOnline))
	tr.HandlePresenceUpdate(update(community, "bob", discordgo.StatusOnline))
	if err := tr.Flush(ctx, false); err != nil {
		t.Fatal(err)
	}
	got = api.last(t)
	if got.full || len(got.batch) != 1 || got.batch[0] != (PresenceEntry{DiscordID: "ana", Status: "idle"}) {
		t.Fatalf("the changes: %+v", got)
	}

	// No change: no call.
	n := api.count()
	tr.HandlePresenceUpdate(update(community, "ana", discordgo.StatusIdle))
	if err := tr.Flush(ctx, false); err != nil || api.count() != n {
		t.Fatalf("an unchanged presence was sent again: %v, %d puts", err, api.count())
	}

	// Invisible reads as offline, with no game.
	tr.HandlePresenceUpdate(update(community, "ana", discordgo.StatusInvisible, &discordgo.Activity{Type: discordgo.ActivityTypeGame, Name: "Hades"}))
	_ = tr.Flush(ctx, false)
	if got := api.last(t); got.batch[0] != (PresenceEntry{DiscordID: "ana", Status: "offline"}) {
		t.Fatalf("invisible: %+v", got)
	}
}

func TestPresenceKeepsChangesWhenTheServerFails(t *testing.T) {
	ctx := context.Background()
	api := &fakePresenceAPI{subjects: []string{"ana"}}
	tr := NewPresenceTracker(community, api, discardLogger())
	_ = tr.RefreshSubjects(ctx)
	tr.HandlePresenceUpdate(update(community, "ana", discordgo.StatusOnline))
	api.putErr = ErrServerUnreachable
	if err := tr.Flush(ctx, false); !errors.Is(err, ErrServerUnreachable) {
		t.Fatalf("flush with the server down: %v", err)
	}
	api.putErr = nil
	if err := tr.Flush(ctx, false); err != nil {
		t.Fatal(err)
	}
	if got := api.last(t); len(got.batch) != 1 || got.batch[0].DiscordID != "ana" {
		t.Fatalf("the change was lost to the failure: %+v", got)
	}
	// Turning the switch off removes the member from the next whole set.
	api.subjects = nil
	_ = tr.RefreshSubjects(ctx)
	_ = tr.Flush(ctx, true)
	if got := api.last(t); !got.full || len(got.batch) != 0 {
		t.Fatalf("the whole set after an opt-out: %+v", got)
	}
}

func TestPresenceCutsTheGameName(t *testing.T) {
	e, ok := entryOf(presenceOf("ana", discordgo.StatusOnline, &discordgo.Activity{Type: discordgo.ActivityTypeGame, Name: strings.Repeat("é", 80)}))
	if !ok || len([]rune(e.Playing)) != maxPlaying {
		t.Fatalf("playing %q (%d runes)", e.Playing, len([]rune(e.Playing)))
	}
	if _, ok := entryOf(&discordgo.Presence{User: &discordgo.User{ID: "b", Bot: true}, Status: discordgo.StatusOnline}); ok {
		t.Error("a bot's presence was kept")
	}
}

func TestPresenceIntentIsAskedOnlyWhenOn(t *testing.T) {
	c := Config{}
	if c.Intents()&discordgo.IntentGuildPresences != 0 {
		t.Error("Presence asked for with Discord status off")
	}
	c.Presence = true
	if c.Intents()&discordgo.IntentGuildPresences != 0 {
		t.Error("Presence asked for with no community server")
	}
	c.CommunityGuildID = community
	if c.Intents()&discordgo.IntentGuildPresences == 0 {
		t.Error("Presence not asked for with Discord status on")
	}
	for _, v := range []string{"", "0", "true", "yes"} {
		t.Setenv(PresenceEnv, v)
		if ConfigFromEnv().Presence {
			t.Errorf("%s=%q turned Discord status on; only 1 does", PresenceEnv, v)
		}
	}
	t.Setenv(PresenceEnv, "1")
	if !ConfigFromEnv().Presence {
		t.Errorf("%s=1 did not turn Discord status on", PresenceEnv)
	}
}

func TestOpenGatewayDropsPresenceOn4014(t *testing.T) {
	refused := &websocket.CloseError{Code: 4014, Text: "Disallowed intent(s)."}
	both := discordgo.IntentsGuilds | discordgo.IntentGuildModeration | discordgo.IntentGuildMembers | discordgo.IntentGuildPresences

	t.Run("only Presence is off: Server Members stays", func(t *testing.T) {
		intents := both
		var logs bytes.Buffer
		err := openWithIntentFallback(func() error {
			if intents&discordgo.IntentGuildPresences != 0 {
				return refused
			}
			return nil
		}, &intents, slog.New(slog.NewTextHandler(&logs, nil)))
		if err != nil {
			t.Fatal(err)
		}
		if intents&discordgo.IntentGuildPresences != 0 || intents&discordgo.IntentGuildMembers == 0 {
			t.Errorf("intents %b: Presence must go and Server Members stay", intents)
		}
		if !strings.Contains(logs.String(), "level=ERROR") || !strings.Contains(logs.String(), "Presence Intent") ||
			strings.Contains(logs.String(), "Server Members Intent") {
			t.Errorf("the error line: %s", logs.String())
		}
	})

	t.Run("only Server Members is off: Presence stays", func(t *testing.T) {
		intents := both
		err := openWithIntentFallback(func() error {
			if intents&discordgo.IntentGuildMembers != 0 {
				return refused
			}
			return nil
		}, &intents, discardLogger())
		if err != nil || intents&discordgo.IntentGuildPresences == 0 || intents&discordgo.IntentGuildMembers != 0 {
			t.Errorf("err %v, intents %b", err, intents)
		}
	})

	t.Run("both are off: both go", func(t *testing.T) {
		intents := both
		calls := 0
		err := openWithIntentFallback(func() error {
			calls++
			if intents&(discordgo.IntentGuildMembers|discordgo.IntentGuildPresences) != 0 {
				return refused
			}
			return nil
		}, &intents, discardLogger())
		if err != nil || calls != 4 || intents&discordgo.IntentGuildModeration == 0 {
			t.Errorf("err %v after %d opens, intents %b", err, calls, intents)
		}
	})
}
