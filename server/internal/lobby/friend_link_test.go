package lobby

// Tests for friend_link.go (ADR 0213 slice 7 of #3313): the friend link
// and the bot's /c2-friend route.

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
)

func TestFriendLinkLetsAStrangerAsk(t *testing.T) {
	dms := &fakeFriendDMs{}
	s := newPresenceStackWith(t, func(c *Config) { c.FriendDMs = dms })
	dave := dmTarget(t, s.userStack, "d-dave", "Dave")
	daveTok := identityToken(t, s.auth, dave.ID, "d-dave", "Dave")

	var link friendLinkResponse
	_ = json.Unmarshal([]byte(s.must(t, "GET", "/me/friends/link", s.aliceTok, nil, http.StatusOK)), &link)
	if link.Link || link.Token != "" {
		t.Fatalf("a link before one was made: %+v", link)
	}
	_ = json.Unmarshal([]byte(s.must(t, "POST", "/me/friends/link", s.aliceTok, nil, http.StatusOK)), &link)
	if !link.Link || link.Token == "" || !strings.HasSuffix(link.Path, link.Token) {
		t.Fatalf("POST link: %+v", link)
	}
	// The token is shown once.
	raw := s.must(t, "GET", "/me/friends/link", s.aliceTok, nil, http.StatusOK)
	if strings.Contains(raw, link.Token) || !strings.Contains(raw, `"link":true`) {
		t.Fatalf("GET link shows the token or no link: %s", raw)
	}

	// Dave has never shared a table with Alice: the request route refuses
	// him, the link lets him ask.
	if code, _ := s.call(t, "POST", "/me/friends/requests", daveTok, map[string]string{"user_id": s.alice.ID.String()}); code != http.StatusNotFound {
		t.Fatalf("a stranger asking by id: %d, want 404", code)
	}
	var prev friendLinkPreview
	_ = json.Unmarshal([]byte(s.must(t, "GET", "/friends/add/"+link.Token, daveTok, nil, http.StatusOK)), &prev)
	if prev.UserID != s.alice.ID.String() || prev.DisplayName != "Alice" || prev.State != "none" {
		t.Fatalf("preview: %+v", prev)
	}
	var out friendRequestResponse
	_ = json.Unmarshal([]byte(s.must(t, "POST", "/friends/add/"+link.Token, daveTok, nil, http.StatusOK)), &out)
	if out.Outcome != "sent" {
		t.Fatalf("add by link: %+v", out)
	}
	if got := dms.all(); len(got) == 0 || got[len(got)-1].to != s.alice.ID || got[len(got)-1].kind != notify.SocialRequest {
		t.Errorf("no DM queued for the link's owner: %+v", got)
	}
	_ = json.Unmarshal([]byte(s.must(t, "GET", "/friends/add/"+link.Token, daveTok, nil, http.StatusOK)), &prev)
	if prev.State != "outgoing" {
		t.Errorf("after asking: %+v", prev)
	}
	if got := s.poll(t, s.aliceTok, ""); len(got.Incoming) != 1 || got.Incoming[0].UserID != dave.ID.String() {
		t.Fatalf("Alice's incoming: %+v", got.Incoming)
	}

	// Your own link is not for you; a new link ends the old one.
	if code, _ := s.call(t, "POST", "/friends/add/"+link.Token, s.aliceTok, nil); code != http.StatusBadRequest {
		t.Errorf("adding yourself: %d, want 400", code)
	}
	old := link.Token
	_ = json.Unmarshal([]byte(s.must(t, "POST", "/me/friends/link", s.aliceTok, nil, http.StatusOK)), &link)
	if code, _ := s.call(t, "GET", "/friends/add/"+old, s.carolTok, nil); code != http.StatusNotFound {
		t.Errorf("a replaced link: %d, want 404", code)
	}
	// A block reads as no link; turning it off ends it.
	s.must(t, "PUT", "/me/blocks/"+s.carol.ID.String(), s.aliceTok, nil, http.StatusOK)
	if code, _ := s.call(t, "POST", "/friends/add/"+link.Token, s.carolTok, nil); code != http.StatusNotFound {
		t.Errorf("a link whose owner blocked you: %d, want 404", code)
	}
	s.must(t, "DELETE", "/me/friends/link", s.aliceTok, nil, http.StatusNoContent)
	if code, _ := s.call(t, "GET", "/friends/add/"+link.Token, daveTok, nil); code != http.StatusNotFound {
		t.Errorf("a turned-off link: %d, want 404", code)
	}
	// "Nobody" still refuses a request by link.
	_ = json.Unmarshal([]byte(s.must(t, "POST", "/me/friends/link", s.bobTok, nil, http.StatusOK)), &link)
	s.must(t, "PUT", "/me/social", s.bobTok, map[string]string{"requests": "nobody"}, http.StatusOK)
	if code, _ := s.call(t, "POST", "/friends/add/"+link.Token, daveTok, nil); code != http.StatusForbidden {
		t.Errorf("a link whose owner takes no requests: %d, want 403", code)
	}
}

func TestDiscordFriendRequestRoute(t *testing.T) {
	s := newPresenceStack(t)
	admin := adminToken(t, s.srv)
	dave := dmTarget(t, s.userStack, "444444444444444444", "Dave")
	eve := dmTarget(t, s.userStack, "555555555555555555", "Eve")
	eveTok := identityToken(t, s.auth, eve.ID, "555555555555555555", "Eve")
	if code, _ := s.call(t, "POST", "/admin/discord-friend-requests", s.aliceTok,
		map[string]string{"from_discord_id": "444444444444444444", "to_discord_id": "555555555555555555"}); code != http.StatusForbidden {
		t.Errorf("a person calling the bot's route: %d, want 403", code)
	}
	ask := func(from, to string) discordFriendRequestResponse {
		var out discordFriendRequestResponse
		_ = json.Unmarshal([]byte(s.must(t, "POST", "/admin/discord-friend-requests", admin,
			map[string]string{"from_discord_id": from, "to_discord_id": to}, http.StatusOK)), &out)
		return out
	}
	if got := ask("444444444444444444", "555555555555555555"); got.Outcome != "sent" || got.DisplayName != "Eve" {
		t.Fatalf("a request between strangers: %+v", got)
	}
	if got := ask("444444444444444444", "555555555555555555"); got.Outcome != "pending" {
		t.Errorf("again: %+v", got)
	}
	if got := ask("555555555555555555", "444444444444444444"); got.Outcome != "friends" {
		t.Errorf("asking back: %+v", got)
	}
	if got := ask("999999999999999999", "555555555555555555"); got.Outcome != "no_account_from" {
		t.Errorf("no account: %+v", got)
	}
	if got := ask("444444444444444444", "999999999999999999"); got.Outcome != "no_account_to" {
		t.Errorf("no account for the target: %+v", got)
	}
	if got := ask("444444444444444444", "444444444444444444"); got.Outcome != "self" {
		t.Errorf("yourself: %+v", got)
	}
	if code, _ := s.call(t, "POST", "/admin/discord-friend-requests", admin,
		map[string]string{"from_discord_id": "x", "to_discord_id": "555555555555555555"}); code != http.StatusBadRequest {
		t.Errorf("a malformed id: %d, want 400", code)
	}
	// Eve blocks Dave: his request reads as refused.
	s.must(t, "DELETE", "/me/friends/"+dave.ID.String(), eveTok, nil, http.StatusNoContent)
	s.must(t, "PUT", "/me/blocks/"+dave.ID.String(), eveTok, nil, http.StatusOK)
	if got := ask("444444444444444444", "555555555555555555"); got.Outcome != "refused" {
		t.Errorf("a request to someone who blocked you: %+v", got)
	}
}
