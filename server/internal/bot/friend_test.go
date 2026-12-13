package bot

// Tests for /c2-friend (ADR 0213 slice 7), with a fake server.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

type fakeFriendAPI struct {
	from, to string
	res      FriendRequestResult
	err      error
}

func (f *fakeFriendAPI) DiscordFriendRequest(_ context.Context, from, to string) (FriendRequestResult, error) {
	f.from, f.to = from, to
	return f.res, f.err
}

func friendData(user string) discordgo.ApplicationCommandInteractionData {
	return discordgo.ApplicationCommandInteractionData{Name: CmdFriend, Options: []*discordgo.ApplicationCommandInteractionDataOption{
		{Name: "user", Type: discordgo.ApplicationCommandOptionUser, Value: user},
	}}
}

func TestFriendCommandIsRegistered(t *testing.T) {
	for _, c := range commandDefinitions() {
		if c.Name == CmdFriend {
			if len(c.Options) != 1 || c.Options[0].Type != discordgo.ApplicationCommandOptionUser || !c.Options[0].Required {
				t.Errorf("options: %+v", c.Options)
			}
			return
		}
	}
	t.Fatal("/c2-friend is not registered")
}

func TestRunFriendSendsBothIDsAndSaysWhatHappened(t *testing.T) {
	ctx := context.Background()
	i := inviteDMInteraction("111")
	for outcome, want := range map[string]string{
		"sent":            "Friend request sent to Bob",
		"pending":         "still waiting",
		"friends":         "you're friends now",
		"already_friends": "already friends",
		"no_account_from": "Sign in to CMD & CTRL",
		"no_account_to":   "haven't signed in",
	} {
		api := &fakeFriendAPI{res: FriendRequestResult{Outcome: outcome, DisplayName: "Bob"}}
		got := runFriend(ctx, api, "https://cmd.example", i, friendData("222"))
		if !strings.Contains(got, want) {
			t.Errorf("%s: %q, want it to say %q", outcome, got, want)
		}
		if api.from != "111" || api.to != "222" {
			t.Errorf("%s: sent from %q to %q", outcome, api.from, api.to)
		}
	}
	api := &fakeFriendAPI{res: FriendRequestResult{Outcome: "refused", Reason: "can't send a friend request to that person"}}
	if got := runFriend(ctx, api, "", i, friendData("222")); !strings.Contains(got, "can't send a friend request to that person") {
		t.Errorf("refused: %q", got)
	}
	api = &fakeFriendAPI{err: errors.New("down")}
	if got := runFriend(ctx, api, "", i, friendData("222")); !strings.Contains(got, "couldn't reach") {
		t.Errorf("server down: %q", got)
	}
	// A bot is refused before any call.
	data := friendData("333")
	data.Resolved = &discordgo.ApplicationCommandInteractionDataResolved{Users: map[string]*discordgo.User{"333": {ID: "333", Bot: true}}}
	api = &fakeFriendAPI{}
	if got := runFriend(ctx, api, "", i, data); !strings.Contains(got, "bot") || api.from != "" {
		t.Errorf("a bot: %q, called %v", got, api.from != "")
	}
}

func TestDiscordFriendRequestClient(t *testing.T) {
	var got map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/admin/login":
			_ = json.NewEncoder(w).Encode(map[string]string{"token": "adm"})
		case "/admin/discord-friend-requests":
			if r.Header.Get("Authorization") != "Bearer adm" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewDecoder(r.Body).Decode(&got)
			_ = json.NewEncoder(w).Encode(FriendRequestResult{Outcome: "sent", DisplayName: "Bob"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewServerClient(srv.URL, "token")
	res, err := c.DiscordFriendRequest(context.Background(), "111", "222")
	if err != nil || res.Outcome != "sent" || res.DisplayName != "Bob" {
		t.Fatalf("%+v %v", res, err)
	}
	if got["from_discord_id"] != "111" || got["to_discord_id"] != "222" {
		t.Errorf("the server saw %v", got)
	}
}
