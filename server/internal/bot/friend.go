package bot

// /c2-friend @user (ADR 0213 slice 7, #3313; owner decision 11a): send a
// CMD & CTRL friend request to someone in the C2 Discord whom you have
// not played with. A thin client of the server's POST
// /admin/discord-friend-requests, called with the bot's admin session and
// both Discord ids: the person who ran the command and the person they
// named. The server does everything a friend request does (blocks, the
// other's "Who can send me friend requests", the limits) and answers what
// happened; the bot turns that into an ephemeral reply. Nothing is posted
// in the channel, and nobody is pinged.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/bwmarrin/discordgo"
)

// CmdFriend is the slash command's name.
const CmdFriend = "c2-friend"

// FriendRequestResult mirrors the route's 200 body.
type FriendRequestResult struct {
	Outcome     string `json:"outcome"`
	DisplayName string `json:"display_name"`
	Reason      string `json:"reason"`
}

// friendRequester is the server half: ServerClient, or a test's fake.
type friendRequester interface {
	DiscordFriendRequest(ctx context.Context, fromDiscordID, toDiscordID string) (FriendRequestResult, error)
}

// DiscordFriendRequest calls POST /admin/discord-friend-requests.
func (c *ServerClient) DiscordFriendRequest(ctx context.Context, fromDiscordID, toDiscordID string) (FriendRequestResult, error) {
	body, err := json.Marshal(map[string]string{"from_discord_id": fromDiscordID, "to_discord_id": toDiscordID})
	if err != nil {
		return FriendRequestResult{}, err
	}
	resp, err := c.doAuthorized(ctx, func(token string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/admin/discord-friend-requests", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrServerUnreachable, err)
		}
		return resp, nil
	})
	if err != nil {
		return FriendRequestResult{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusUnauthorized {
		return FriendRequestResult{}, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return FriendRequestResult{}, statusErr(resp)
	}
	var out FriendRequestResult
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return FriendRequestResult{}, fmt.Errorf("decode friend request: %w", err)
	}
	return out, nil
}

// friendCommand is /c2-friend's definition.
func friendCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        CmdFriend,
		Description: "Send a CMD & CTRL friend request to someone here.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        "user",
				Description: "Who to send the friend request to.",
				Type:        discordgo.ApplicationCommandOptionUser,
				Required:    true,
			},
		},
	}
}

// handleFriend runs /c2-friend: deferred and ephemeral.
func (h *Handler) handleFriend(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) {
	_ = s.InteractionRespond(i.Interaction, deferredEphemeralResponse())
	h.editEphemeral(s, i, runFriend(ctx, h.client, h.cfg.ClientBaseURL, i, data), nil)
}

// runFriend is the whole command minus the Discord plumbing: the
// ephemeral text to show.
func runFriend(ctx context.Context, api friendRequester, clientBase string, i *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) string {
	target := userOptionID(data.Options, "user")
	if target == "" {
		return "Pick someone to send the friend request to."
	}
	if data.Resolved != nil && data.Resolved.Users[target] != nil && data.Resolved.Users[target].Bot {
		return "That is a bot; it can't be your friend on CMD & CTRL. Pick a person."
	}
	from := invokerID(i)
	if from == "" {
		return "I couldn't tell who you are. Try again from the server."
	}
	res, err := api.DiscordFriendRequest(ctx, from, target)
	if err != nil {
		return "I couldn't reach CMD & CTRL just now. Try again in a minute."
	}
	name := res.DisplayName
	if name == "" {
		name = "them"
	}
	switch res.Outcome {
	case "sent":
		return fmt.Sprintf("Friend request sent to %s. They'll see it in their friends list on CMD & CTRL.", name)
	case "pending":
		return fmt.Sprintf("Your friend request to %s is still waiting for an answer.", name)
	case "friends":
		return fmt.Sprintf("%s had already asked you, so you're friends now.", name)
	case "already_friends":
		return fmt.Sprintf("You and %s are already friends.", name)
	case "self":
		return "That's you."
	case "no_account_from":
		return fmt.Sprintf("Sign in to CMD & CTRL with Discord first (%s), then try again.", clientBase)
	case "no_account_to":
		return "They haven't signed in to CMD & CTRL yet. Send them the site instead, or your friend link from your Friends page."
	case "refused":
		if res.Reason != "" {
			return "Couldn't send that: " + res.Reason + "."
		}
	}
	return "Couldn't send that friend request."
}
