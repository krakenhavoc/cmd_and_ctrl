package lobby

// friend_invites.go is ADR 0213 §8, slice 5 (#3313): in-app invites,
// asks to join or watch, joining and watching by grant, and the host's
// two friends settings.
//
//	POST   /games/{id}/invites/friend        invite {user_id, kind: "seat"|"watch"}
//	PUT    /games/{id}/friends               the host's {join, watch}
//	POST   /me/friends/{user_id}/watch       watch a friend's table, where its host allows it
//	POST   /me/friends/{user_id}/ask         ask a friend {kind: "seat"|"watch"}
//	POST   /me/friends/asks/{user_id}/accept answer an ask with an in-app invite
//	POST   /me/friends/asks/{user_id}/ignore drop it; the asker is not told
//	DELETE /me/friends/invites/{game_id}     Not now: drop an invite you hold
//
// GET /me/friends carries the invites you hold and the asks sent to you.
// POST /games/{id}/join and POST /games/{id}/spectate take "via":
// "friend" in place of an invite token, and are let in by a grant.
//
// # Who may invite (§8)
//
// The same people who may send a DM invite: someone seated at the table,
// or the person who created it (canInviteDM), here only as a signed-in
// person, since the invite names who sent it. Who may receive: a friend
// or someone you have played with, with no block either way
// (Config.mayReach). A seat invite needs a table in the lobby with an
// empty seat; a watch invite a table in the lobby or in play. Neither is
// ever for a practice table.
//
// # The host's settings
//
// "Friends of the players can join" lets a friend of a seated player
// take an empty seat from that player's presence, and "Friends of the
// players can watch" lets them watch from it. Both are off by default.
// Joining or watching from a presence makes a grant from the seated
// friend, so the join and the watch have one way in.
//
// # Refusals that do not tell (§3)
//
// A person who blocked you, or whom you have not played with and are
// not friends with, reads the same 404. An ask, a join or a watch from a
// presence you may not see reads like one the table does not allow.

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
)

// FriendNotifier sends the "Friend requests and invites" DMs (ADR 0213
// §8, the fourth notification switch). *notify.Notifier satisfies it.
type FriendNotifier interface {
	Friends(user uuid.UUID, kind notify.Social, from, table string)
}

// friendDM queues one, when this server sends them.
func (c Config) friendDM(user uuid.UUID, kind notify.Social, from, table string) {
	if c.FriendDMs != nil {
		c.FriendDMs.Friends(user, kind, from, table)
	}
}

// FriendInvite is an in-app invite you hold, on GET /me/friends.
type FriendInvite struct {
	GameID string    `json:"game_id"`
	Kind   GrantKind `json:"kind"`
	// From is who invited you.
	From FriendEntry `json:"from"`
	// Table is the table, as a presence names it.
	Table *PresenceTable `json:"table"`
	// Since and Expires are Unix milliseconds.
	Since   int64 `json:"since"`
	Expires int64 `json:"expires"`
}

// FriendAsk is an ask to join or watch you, on GET /me/friends.
type FriendAsk struct {
	UserID      string         `json:"user_id"`
	DisplayName string         `json:"display_name"`
	AvatarURL   string         `json:"avatar_url,omitempty"`
	Kind        GrantKind      `json:"kind"`
	Table       *PresenceTable `json:"table"`
	Since       int64          `json:"since"`
}

// friendInviteBody is POST /games/{id}/invites/friend.
type friendInviteBody struct {
	UserID string    `json:"user_id"`
	Kind   GrantKind `json:"kind,omitempty"`
}

// friendInviteResponse answers an invite, and an accepted ask.
type friendInviteResponse struct {
	Sent        bool      `json:"sent"`
	UserID      string    `json:"user_id"`
	DisplayName string    `json:"display_name,omitempty"`
	Kind        GrantKind `json:"kind"`
}

// askBody is POST /me/friends/{user_id}/ask.
type askBody struct {
	Kind GrantKind `json:"kind"`
}

// askResponse: "sent", or "pending" when the same ask was already
// waiting.
type askResponse struct {
	Outcome string `json:"outcome"`
}

// grantJoinResponse is POST /me/friends/{user_id}/watch's answer, and
// POST /me/friends/{user_id}/join's when a grant let you in: the table,
// to join or watch with "via": "friend".
type grantJoinResponse struct {
	GameID string `json:"game_id"`
	Via    string `json:"via"`
}

// friendsAccessBody is PUT /games/{id}/friends. A setting left out
// keeps its value; at least one must be named.
type friendsAccessBody struct {
	Join  *bool `json:"join"`
	Watch *bool `json:"watch"`
}

// viaFriend is the "via" of a join or a watch let in by a grant.
const viaFriend = "friend"

const (
	errGrantSignIn       = "sign in with Discord to invite people in the app"
	errGrantNotSeated    = "only someone seated at this table, or the person who created it, may invite to it"
	errGrantNoSeat       = "only a table waiting in the lobby with an empty seat can take an invite to a seat"
	errGrantNotWatchable = "only a table in the lobby or in play can take an invite to watch"
	errGrantSeated       = "that person already sits at this table"
	errGrantTooMany      = "you have a lot of invites and asks waiting; try again later"
	errGrantKind         = "kind is seat or watch"
	errNoSuchAsk         = "no such ask; it may have run out"
	errAskTableGone      = "you're no longer at that table"
	errCannotWatchHere   = "that table can't be watched from here"
	errCannotAskHere     = "you can't ask that from here"
	errFriendsAccessBody = "name a setting: join or watch"
	errFriendsAccessOff  = "a practice table, or one that has ended or is archived, takes no friends settings"
)

// grants is the in-memory store, or nil.
func (c Config) grants() *friendGrants {
	if c.Presence == nil {
		return nil
	}
	return c.Presence.grants
}

// friendTable is one table as presence reads it, without its turn: what
// an invite or an ask needs to check and to show.
func (l *Lobby) friendTable(id uuid.UUID) (presenceTable, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.games[id]
	if !ok {
		return presenceTable{}, false
	}
	l.syncStateLocked(e)
	t := presenceTable{
		ID: id, Name: e.meta.Name, State: e.meta.State, Practice: e.practice, Archived: e.meta.Archived(),
		Seated: len(e.meta.Players), Seats: maxSeatsOfMeta(e.meta),
		owner: make(map[uuid.UUID]string, len(e.meta.Players)),
	}
	for _, s := range e.meta.Players {
		if !s.IsBot && !s.IsAgent {
			t.owner[s.PlayerID] = s.UserID
		}
	}
	t.OpenSeat = t.State == string(game.StateLobby) && !t.Archived && !t.Practice && t.Seated < t.Seats
	t.Watchable = (t.State == string(game.StateLobby) || t.State == string(game.StateActive)) && !t.Archived && !t.Practice
	t.FriendsJoin = t.OpenSeat && e.meta.FriendsJoin
	t.FriendsWatch = t.Watchable && e.meta.FriendsWatch
	return t, true
}

// seats reports whether user holds a seat at t.
func (t presenceTable) seats(user uuid.UUID) bool {
	for _, owner := range t.owner {
		if owner == user.String() {
			return true
		}
	}
	return false
}

// grantOpen reports whether a grant of kind for invitee still means
// something at t.
func (t presenceTable) grantOpen(kind GrantKind, invitee uuid.UUID) bool {
	if kind == GrantSeat {
		return t.OpenSeat && !t.seats(invitee)
	}
	return t.Watchable
}

// SetFriendsAccess records the host's friends settings for a table. The
// caller has checked the host. A practice table takes neither, and an
// ended or archived one cannot have one turned on. Setting the value it
// already has is a no-op that still answers the meta.
func (l *Lobby) SetFriendsAccess(id uuid.UUID, join, watch *bool) (GameMeta, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, ErrGameNotFound
	}
	l.syncStateLocked(entry)
	closed := entry.meta.State == string(game.StateEnded) || entry.meta.Archived()
	if entry.practice || (closed && ((join != nil && *join) || (watch != nil && *watch))) {
		return GameMeta{}, errFriendsAccessUnavailable
	}
	changed := false
	if join != nil && entry.meta.FriendsJoin != *join {
		entry.meta.FriendsJoin = *join
		changed = true
	}
	if watch != nil && entry.meta.FriendsWatch != *watch {
		entry.meta.FriendsWatch = *watch
		changed = true
	}
	if changed {
		l.persistGameLocked(entry)
		l.touchLocked(entry) // ADR 0211 §1
	}
	return copyMeta(entry.meta), nil
}

var errFriendsAccessUnavailable = errors.New("lobby: this table takes no friends settings")

// issueGrant makes an in-app invite from inviter to invitee, once the
// table allows it, and sends the DM where the invitee wants one.
func (c Config) issueGrant(ctx context.Context, gameID, inviter, invitee uuid.UUID, kind GrantKind) error {
	g := c.grants()
	if g == nil {
		return httpError(http.StatusServiceUnavailable, errFriendsOff)
	}
	t, ok := c.Lobby.friendTable(gameID)
	if !ok {
		return ErrGameNotFound
	}
	switch {
	case kind == GrantSeat && t.seats(invitee):
		return httpError(http.StatusConflict, errGrantSeated)
	case kind == GrantSeat && !t.OpenSeat:
		return httpError(http.StatusConflict, errGrantNoSeat)
	case kind == GrantWatch && !t.Watchable:
		return httpError(http.StatusConflict, errGrantNotWatchable)
	}
	if err := g.grant(friendGrant{Game: gameID, Invitee: invitee, Inviter: inviter, Kind: kind, At: c.now()}); err != nil {
		return httpError(http.StatusTooManyRequests, errGrantTooMany)
	}
	dm := notify.SocialInviteSeat
	if kind == GrantWatch {
		dm = notify.SocialInviteWatch
	}
	c.friendDM(invitee, dm, c.displayNameOf(ctx, inviter), t.Name)
	c.Lobby.TouchTable(gameID)
	return nil
}

// parseGrantKind reads a body's kind; empty is a seat.
func parseGrantKind(k GrantKind) (GrantKind, error) {
	k = GrantKind(strings.TrimSpace(string(k)))
	if k == "" {
		return GrantSeat, nil
	}
	if !k.Valid() {
		return "", httpError(http.StatusBadRequest, errGrantKind)
	}
	return k, nil
}

// inviteFriend is POST /games/{id}/invites/friend.
//
// Order of refusals: the caller (403 for a session that is not a signed-in
// person), the feature (503 with no database), the table (404), the
// caller at the table (403), the body (400), the person (404, or 403 when
// the caller blocked them), then the table's state (409).
func inviteFriend(c Config, w http.ResponseWriter, r *http.Request) error {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	if !isSignedInPerson(p) {
		return httpError(http.StatusForbidden, errGrantSignIn)
	}
	if c.Social == nil || c.grants() == nil {
		return httpError(http.StatusServiceUnavailable, errFriendsOff)
	}
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	createdBy, err := c.Lobby.CreatedBy(id)
	if err != nil {
		return err
	}
	if !canInviteDM(p, meta, createdBy, false) {
		return httpError(http.StatusForbidden, errGrantNotSeated)
	}
	var body friendInviteBody
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	kind, err := parseGrantKind(body.Kind)
	if err != nil {
		return err
	}
	target, err := uuid.Parse(strings.TrimSpace(body.UserID))
	if err != nil || target == uuid.Nil {
		return httpError(http.StatusBadRequest, errInvalidUserID)
	}
	if target == p.UserID {
		return httpError(http.StatusBadRequest, errCannotTargetSelf)
	}
	reach, mine, err := c.mayReach(r.Context(), p.UserID, target, true)
	if err != nil {
		return socialError(c, err, "checking an in-app invite's person")
	}
	if mine {
		return httpError(http.StatusForbidden, errYouBlocked)
	}
	if !reach {
		return httpError(http.StatusNotFound, errNotATablemate)
	}
	if err := c.issueGrant(r.Context(), id, p.UserID, target, kind); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, friendInviteResponse{
		Sent: true, UserID: target.String(), DisplayName: c.displayNameOf(r.Context(), target), Kind: kind,
	})
}

// putFriendsAccess is PUT /games/{id}/friends: the host (or an admin)
// turns "Friends of the players can join" and "can watch" on or off. It
// answers the table's meta, like PUT /games/{id}/lfg.
func putFriendsAccess(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	var body friendsAccessBody
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if body.Join == nil && body.Watch == nil {
		return httpError(http.StatusBadRequest, errFriendsAccessBody)
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	admin := c.isAdmin(p)
	if !CanManageTable(p, meta, admin) {
		return ErrNotTableManager
	}
	meta, err = c.Lobby.SetFriendsAccess(id, body.Join, body.Watch)
	if errors.Is(err, errFriendsAccessUnavailable) {
		return httpError(http.StatusConflict, errFriendsAccessOff)
	}
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, redactMetaFor(p, admin, id, meta))
}

// friendPresence is a friend's presence as the caller may see it, with
// what a friend may do about it, and the table it names. ok is false for
// someone who is not the caller's friend, or whose presence the caller
// may not see; every refusal built on it reads the same.
func (c Config) friendPresence(ctx context.Context, me, target uuid.UUID) (PresenceView, uuid.UUID, bool, error) {
	friend, err := c.Social.AreFriends(ctx, me.String(), target.String())
	if err != nil || !friend {
		return PresenceView{}, uuid.Nil, false, err
	}
	see, err := c.maySeePresence(ctx, me, target)
	if err != nil || !see {
		return PresenceView{}, uuid.Nil, false, err
	}
	snap := c.presenceSnapshot([]string{target.String()})
	view, at := snap.of(target)
	snap.friendOffers(&view, at)
	return view, at, at != uuid.Nil, nil
}

// joinFromFriendsSetting is the half of POST /me/friends/{user_id}/join
// for a table whose host lets friends of the players in: a seat grant
// from the friend, and the table to join with "via": "friend".
func (c Config) joinFromFriendsSetting(ctx context.Context, w http.ResponseWriter, me, target uuid.UUID) (bool, error) {
	view, at, ok, err := c.friendPresence(ctx, me, target)
	if err != nil || !ok || !view.Join {
		return false, err
	}
	t, found := c.Lobby.friendTable(at)
	if !found || !t.FriendsJoin || t.seats(me) {
		return false, nil
	}
	if err := c.grants().grant(friendGrant{Game: at, Invitee: me, Inviter: target, Kind: GrantSeat, At: c.now()}); err != nil {
		return false, httpError(http.StatusTooManyRequests, errGrantTooMany)
	}
	w.Header().Set("Cache-Control", "no-store")
	return true, writeJSON(w, http.StatusOK, grantJoinResponse{GameID: at.String(), Via: viaFriend})
}

// watchFromPresence is POST /me/friends/{user_id}/watch: where a
// friend's table lets friends of the players watch, a spectator grant
// from that friend, and the table to watch with "via": "friend".
func watchFromPresence(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	target, err := pathUserID(r, me)
	if err != nil {
		return err
	}
	refuse := httpError(http.StatusConflict, errCannotWatchHere)
	view, at, ok, err := c.friendPresence(r.Context(), me, target)
	if err != nil {
		return socialError(c, err, "checking a presence")
	}
	if !ok || !view.Watch {
		return refuse
	}
	if t, found := c.Lobby.friendTable(at); !found || !t.FriendsWatch {
		return refuse
	}
	if err := c.grants().grant(friendGrant{Game: at, Invitee: me, Inviter: target, Kind: GrantWatch, At: c.now()}); err != nil {
		return httpError(http.StatusTooManyRequests, errGrantTooMany)
	}
	w.Header().Set("Cache-Control", "no-store")
	return writeJSON(w, http.StatusOK, grantJoinResponse{GameID: at.String(), Via: viaFriend})
}

// askFriendToJoin is POST /me/friends/{user_id}/ask: ask a friend at a
// table to let you join (kind "seat") or watch ("watch"). Held AskTTL in
// memory; the friend answers from their drawer.
func askFriendToJoin(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	target, err := pathUserID(r, me)
	if err != nil {
		return err
	}
	var body askBody
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if body.Kind == "" {
		return httpError(http.StatusBadRequest, errGrantKind)
	}
	kind, err := parseGrantKind(body.Kind)
	if err != nil {
		return err
	}
	g := c.grants()
	if g == nil {
		return httpError(http.StatusServiceUnavailable, errFriendsOff)
	}
	refuse := httpError(http.StatusConflict, errCannotAskHere)
	view, at, ok, err := c.friendPresence(r.Context(), me, target)
	if err != nil {
		return socialError(c, err, "checking a presence")
	}
	if !ok || (kind == GrantSeat && !view.AskJoin) || (kind == GrantWatch && !view.AskWatch) {
		return refuse
	}
	t, found := c.Lobby.friendTable(at)
	if !found || t.seats(me) {
		return refuse
	}
	renewed, err := g.ask(friendAsk{From: me, To: target, Game: at, Kind: kind, At: c.now()})
	if err != nil {
		return httpError(http.StatusTooManyRequests, errGrantTooMany)
	}
	if renewed {
		return writeJSON(w, http.StatusOK, askResponse{Outcome: "pending"})
	}
	dm := notify.SocialAskJoin
	if kind == GrantWatch {
		dm = notify.SocialAskWatch
	}
	c.friendDM(target, dm, c.displayNameOf(r.Context(), me), t.Name)
	return writeJSON(w, http.StatusOK, askResponse{Outcome: "sent"})
}

// acceptAsk is POST /me/friends/asks/{user_id}/accept: answer an ask
// with an in-app invite (a seat, or watching) to the table you are at.
func acceptAsk(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	from, err := pathUserID(r, me)
	if err != nil {
		return err
	}
	g := c.grants()
	if g == nil {
		return httpError(http.StatusServiceUnavailable, errFriendsOff)
	}
	a, ok := g.takeAsk(from, me, c.now())
	if !ok {
		return httpError(http.StatusNotFound, errNoSuchAsk)
	}
	reach, mine, err := c.mayReach(r.Context(), me, from, true)
	if err != nil {
		return socialError(c, err, "checking an ask's person")
	}
	if mine {
		return httpError(http.StatusForbidden, errYouBlocked)
	}
	if !reach {
		return httpError(http.StatusNotFound, errNoSuchAsk)
	}
	t, found := c.Lobby.friendTable(a.Game)
	if !found || !t.seats(me) {
		return httpError(http.StatusConflict, errAskTableGone)
	}
	if err := c.issueGrant(r.Context(), a.Game, me, from, a.Kind); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, friendInviteResponse{
		Sent: true, UserID: from.String(), DisplayName: c.displayNameOf(r.Context(), from), Kind: a.Kind,
	})
}

// ignoreAsk is POST /me/friends/asks/{user_id}/ignore. Silent, and
// idempotent.
func ignoreAsk(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	from, err := pathUserID(r, me)
	if err != nil {
		return err
	}
	if g := c.grants(); g != nil {
		g.takeAsk(from, me, c.now())
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// declineInvite is DELETE /me/friends/invites/{game_id}: Not now. The
// person who invited you is not told. Idempotent.
func declineInvite(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(strings.TrimSpace(r.PathValue("game_id")))
	if err != nil {
		return httpError(http.StatusBadRequest, "invalid game_id")
	}
	if g := c.grants(); g != nil {
		g.dropInvites(id, me)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// fillInvites puts the caller's live invites and the asks sent to them
// on GET /me/friends. An invite whose table has started, filled or gone
// is left off (and runs out on its own), as is anything from a person
// with a block between you.
func (c Config) fillInvites(ctx context.Context, me uuid.UUID, out *friendsResponse) error {
	out.Invites = []FriendInvite{}
	out.Asks = []FriendAsk{}
	g := c.grants()
	if g == nil {
		return nil
	}
	now := c.now()
	invites := g.invitesFor(me, now)
	asks := g.asksTo(me, now)
	if len(invites) == 0 && len(asks) == 0 {
		return nil
	}
	blocked, err := c.Social.BlockedWith(ctx, me.String())
	if err != nil {
		return err
	}
	tables := map[uuid.UUID]*presenceTable{}
	tableOf := func(id uuid.UUID) *presenceTable {
		if t, ok := tables[id]; ok {
			return t
		}
		var tp *presenceTable
		if t, ok := c.Lobby.friendTable(id); ok {
			tp = &t
		}
		tables[id] = tp
		return tp
	}
	for _, inv := range invites {
		t := tableOf(inv.Game)
		if t == nil || blocked[inv.Inviter.String()] || !t.grantOpen(inv.Kind, me) {
			continue
		}
		u, err := c.userStore().Get(ctx, inv.Inviter)
		if err != nil {
			continue
		}
		out.Invites = append(out.Invites, FriendInvite{
			GameID: inv.Game.String(), Kind: inv.Kind,
			From:  FriendEntry{UserID: inv.Inviter.String(), DisplayName: u.DisplayName, AvatarURL: u.AvatarURL, Since: inv.At.UnixMilli()},
			Table: t.wire(), Since: inv.At.UnixMilli(), Expires: inv.At.Add(GrantTTL).UnixMilli(),
		})
	}
	for _, a := range asks {
		t := tableOf(a.Game)
		if t == nil || blocked[a.From.String()] || !t.seats(me) || !t.grantOpen(a.Kind, a.From) {
			continue
		}
		u, err := c.userStore().Get(ctx, a.From)
		if err != nil {
			continue
		}
		out.Asks = append(out.Asks, FriendAsk{
			UserID: a.From.String(), DisplayName: u.DisplayName, AvatarURL: u.AvatarURL,
			Kind: a.Kind, Table: t.wire(), Since: a.At.UnixMilli(),
		})
	}
	return nil
}

// seatGrant is the grant half of POST /games/{id}/join with "via":
// "friend": the seat invite this signed-in person holds at the table. A
// missing one is ErrInvalidInvite, the answer a wrong invite gets.
func (c Config) seatGrant(id, user uuid.UUID) (friendGrant, error) {
	g := c.grants()
	if g == nil || user == uuid.Nil {
		return friendGrant{}, ErrInvalidInvite
	}
	gr, ok := g.lookup(id, user, GrantSeat, c.now())
	if !ok {
		return friendGrant{}, ErrInvalidInvite
	}
	return gr, nil
}

// watchGrant is the same for POST /games/{id}/spectate.
func (c Config) watchGrant(id, user uuid.UUID) (friendGrant, error) {
	g := c.grants()
	if g == nil || user == uuid.Nil {
		return friendGrant{}, ErrInvalidInvite
	}
	gr, ok := g.lookup(id, user, GrantWatch, c.now())
	if !ok {
		return friendGrant{}, ErrInvalidInvite
	}
	return gr, nil
}
