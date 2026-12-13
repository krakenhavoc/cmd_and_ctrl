package lobby

// friend_link.go is ADR 0213 slice 7 (#3313): adding someone you have not
// played with (owner decision 11a), by a friend link and by /c2-friend in
// the C2 Discord.
//
//	GET    /me/friends/link               whether you have a friend link, and since when
//	POST   /me/friends/link               make one (or a new one): the token, shown once
//	DELETE /me/friends/link               turn it off
//	GET    /friends/add/{token}           signed in: whose link it is
//	POST   /friends/add/{token}           signed in: send its owner a friend request
//	POST   /admin/discord-friend-requests the bot's /c2-friend @user
//
// Either way it is a friend REQUEST, answered as any other (§2): the
// link or the command stands in for "you have shared a table", and for
// nothing else. The other person's "Who can send me friend requests:
// nobody" still refuses it, a block either way still refuses it, and the
// sender's limits still apply. The link's token is shown once and kept
// as its SHA-256 (friend_codes, migration 0048); a new link replaces the
// old one at once.
//
// REFUSALS THAT DO NOT TELL (§3): an unknown, replaced or turned-off
// link, a deleted owner and an owner who blocked you are one 404.

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/social"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/users"
)

const (
	errNoFriendLink  = "no such friend link; it may have been replaced or turned off"
	errOwnFriendLink = "that is your own friend link"
)

// friendLinkResponse is GET, and POST, /me/friends/link. Token and Path
// are only on the POST's answer: the token is never shown again.
type friendLinkResponse struct {
	Link      bool   `json:"link"`
	CreatedAt int64  `json:"created_at,omitempty"`
	Token     string `json:"token,omitempty"`
	// Path is the client's route for the link, to put after the origin.
	Path string `json:"path,omitempty"`
}

// friendLinkPreview is GET /friends/add/{token}.
type friendLinkPreview struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url,omitempty"`
	// State is where you stand with them: "none", "outgoing" (you
	// asked), "incoming" (they asked you) or "friend".
	State string `json:"state"`
}

// discordFriendRequestBody is POST /admin/discord-friend-requests.
type discordFriendRequestBody struct {
	From string `json:"from_discord_id"`
	To   string `json:"to_discord_id"`
}

// discordFriendRequestResponse answers the bot. Outcome is a social
// outcome, or one of "no_account_from", "no_account_to", "self" and
// "refused" (a block either way, the other's setting, or a limit).
type discordFriendRequestResponse struct {
	Outcome     string `json:"outcome"`
	DisplayName string `json:"display_name,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// friendLinkPath is the client's route for a token.
func friendLinkPath(token string) string { return "/#/friends/add/" + token }

// myFriendLink is GET /me/friends/link.
func myFriendLink(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	at, ok, err := c.Social.LinkMade(r.Context(), me.String())
	if err != nil {
		return socialError(c, err, "reading a friend link")
	}
	out := friendLinkResponse{Link: ok}
	if ok {
		out.CreatedAt = at.UnixMilli()
	}
	w.Header().Set("Cache-Control", "no-store")
	return writeJSON(w, http.StatusOK, out)
}

// postMyFriendLink is POST /me/friends/link: a new link, replacing any
// other. The token is in this answer only.
func postMyFriendLink(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	token, at, err := c.Social.MintLink(r.Context(), me.String())
	if err != nil {
		return socialError(c, err, "making a friend link")
	}
	w.Header().Set("Cache-Control", "no-store")
	return writeJSON(w, http.StatusOK, friendLinkResponse{
		Link: true, CreatedAt: at.UnixMilli(), Token: token, Path: friendLinkPath(token),
	})
}

// deleteMyFriendLink is DELETE /me/friends/link.
func deleteMyFriendLink(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	if err := c.Social.ClearLink(r.Context(), me.String()); err != nil {
		return socialError(c, err, "turning off a friend link")
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// friendLinkOwner resolves a token for the caller: 404 for an unknown
// link and for an owner with a block either way, 400 for your own.
func (c Config) friendLinkOwner(ctx context.Context, me uuid.UUID, token string) (uuid.UUID, error) {
	notFound := httpError(http.StatusNotFound, errNoFriendLink)
	owner, err := c.Social.LinkOwner(ctx, strings.TrimSpace(token))
	if errors.Is(err, social.ErrNoLink) {
		return uuid.Nil, notFound
	}
	if err != nil {
		return uuid.Nil, socialError(c, err, "reading a friend link")
	}
	id, err := uuid.Parse(owner)
	if err != nil {
		return uuid.Nil, notFound
	}
	if id == me {
		return uuid.Nil, httpError(http.StatusBadRequest, errOwnFriendLink)
	}
	// A block either way reads as no link, so the blocked person is not
	// told (§3). The blocker sees their own block on #/friends.
	blocked, err := c.Social.Blocked(ctx, me.String(), owner)
	if err != nil {
		return uuid.Nil, socialError(c, err, "checking a friend link's owner")
	}
	if blocked {
		return uuid.Nil, notFound
	}
	return id, nil
}

// previewFriendLink is GET /friends/add/{token}.
func previewFriendLink(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	owner, err := c.friendLinkOwner(r.Context(), me, r.PathValue("token"))
	if err != nil {
		return err
	}
	u, err := c.userStore().Get(r.Context(), owner)
	if err != nil {
		return httpError(http.StatusNotFound, errNoFriendLink)
	}
	rel, err := c.Social.Relations(r.Context(), me.String())
	if err != nil {
		return socialError(c, err, "reading a friend link's owner")
	}
	state := "none"
	switch id := owner.String(); {
	case rel.Friends[id]:
		state = "friend"
	case rel.Incoming[id]:
		state = "incoming"
	case rel.Outgoing[id]:
		state = "outgoing"
	}
	w.Header().Set("Cache-Control", "no-store")
	return writeJSON(w, http.StatusOK, friendLinkPreview{
		UserID: owner.String(), DisplayName: u.DisplayName, AvatarURL: u.AvatarURL, State: state,
	})
}

// addByFriendLink is POST /friends/add/{token}: a friend request to the
// link's owner, answered like POST /me/friends/requests.
func addByFriendLink(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	owner, err := c.friendLinkOwner(r.Context(), me, r.PathValue("token"))
	if err != nil {
		return err
	}
	outcome, err := c.Social.Request(r.Context(), me.String(), owner.String())
	if err != nil {
		return socialError(c, err, "sending a friend request by link")
	}
	if outcome == social.OutcomeSent {
		c.friendDM(owner, notify.SocialRequest, c.displayNameOf(r.Context(), me), "")
	}
	return writeJSON(w, http.StatusOK, friendRequestResponse{
		Outcome: string(outcome), UserID: owner.String(), DisplayName: c.displayNameOf(r.Context(), owner),
	})
}

// adminDiscordFriendRequest is POST /admin/discord-friend-requests: the
// bot's /c2-friend @user, a friend request from the person who ran the
// command to the person they named, both by Discord id. Neither has to
// have shared a table with the other; everything else is a friend
// request's (§2). The answer says what happened in words the bot can
// turn into its ephemeral reply; it never names an account id.
func adminDiscordFriendRequest(c Config, w http.ResponseWriter, r *http.Request) error {
	if c.Social == nil {
		return httpError(http.StatusServiceUnavailable, errFriendsOff)
	}
	var body discordFriendRequestBody
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	from, to := strings.TrimSpace(body.From), strings.TrimSpace(body.To)
	if !isSnowflake(from) || !isSnowflake(to) {
		return httpError(http.StatusBadRequest, "from_discord_id and to_discord_id are Discord ids")
	}
	answer := func(outcome, name, reason string) error {
		return writeJSON(w, http.StatusOK, discordFriendRequestResponse{Outcome: outcome, DisplayName: name, Reason: reason})
	}
	if from == to {
		return answer("self", "", "")
	}
	ctx := r.Context()
	fromID, err := c.userStore().UserIDForDiscord(ctx, from)
	if errors.Is(err, users.ErrNotFound) {
		return answer("no_account_from", "", "")
	}
	if err != nil {
		return socialError(c, err, "finding a /c2-friend sender")
	}
	toID, err := c.userStore().UserIDForDiscord(ctx, to)
	if errors.Is(err, users.ErrNotFound) {
		return answer("no_account_to", "", "")
	}
	if err != nil {
		return socialError(c, err, "finding a /c2-friend target")
	}
	name := c.displayNameOf(ctx, toID)
	outcome, err := c.Social.Request(ctx, fromID.String(), toID.String())
	switch {
	case err == nil:
	case errors.Is(err, social.ErrYouBlocked):
		return answer("refused", name, errYouBlocked)
	case errors.Is(err, social.ErrRefused):
		return answer("refused", name, errRequestRefused)
	case errors.Is(err, social.ErrFriendCap):
		return answer("refused", name, errFriendListFull)
	case errors.Is(err, social.ErrTheirFriendCap):
		return answer("refused", name, errTheirListFull)
	case errors.Is(err, social.ErrTooManyPending):
		return answer("refused", name, errTooManyPending)
	case errors.Is(err, social.ErrRateLimited):
		return answer("refused", name, errTooManyThisHour)
	default:
		return socialError(c, err, "sending a /c2-friend request")
	}
	if outcome == social.OutcomeSent {
		c.friendDM(toID, notify.SocialRequest, c.displayNameOf(ctx, fromID), "")
	}
	return answer(string(outcome), name, "")
}
