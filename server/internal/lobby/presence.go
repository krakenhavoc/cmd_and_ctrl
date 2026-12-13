package lobby

// presence.go is ADR 0213 slice 4 (#3313): presence on CMD & CTRL.
//
// # Where it comes from (§6)
//
// GET /me/friends?visible=1|0 is the heartbeat: each call records, in
// memory only (internal/presence), that the caller's tab polled and
// whether it was visible. Presence is then worked out per request from
// three sources, each copied under its own lock and released before the
// next is taken, the rule GET /admin/live follows:
//
//  1. the hub's live sockets, copied at most once a second and shared
//     between requests (Presence.sockets);
//  2. the lobby's table metadata (Lobby.presenceTables);
//  3. the heartbeats.
//
// Slice 6 adds a fourth, the Discord status map.
//
// # What it says (§4)
//
// The first row that applies wins:
//
//	in_game   a visible seat socket at a lobby or active table
//	away      seat sockets at such a table, every one hidden
//	watching  a spectator socket with a user (never an admin's)
//	practice  a seat at a practice table, with no table named
//	on_site   a visible beat within 60 s (or any other live socket)
//	idle      a hidden beat within 3 minutes
//	offline   none of the above
//
// A seat counts only through a socket of the person's own session bound
// to a seat the lobby says is theirs, so a stand-in bot playing for
// someone who left is not them being there, and an admin bound to a
// seat, or watching as an admin, reads as on_site.
//
// # Who sees it (§5)
//
// The subject's setting decides: "friends" (the default) shows it to
// their friends, "played_with" to their friends and everyone they have
// shared a table with, "nobody" to nobody. A friend who may not see it
// reads "offline"; a Played with row that may not carries no presence
// at all. Blocks need no rule of their own: a block ends the friendship
// and takes each person out of the other's Played with (§3), so neither
// list ever names the other person, in either direction.
//
// # Join (§8)
//
// A friend at a lobby table posted to #lfg with an empty seat offers
// Join. The presence says only that it can; POST /me/friends/{user_id}/join
// re-checks it all and hands back the table's invite link, which is
// already public in the C2 Discord. Ask to join and Ask to watch answer
// with an in-app invite or spectator grant, which is slice 5's.

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/presence"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/social"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// The states of a presence (§4), the values of PresenceView.State.
const (
	PresenceInGame   = "in_game"
	PresenceAway     = "away"
	PresenceWatching = "watching"
	PresencePractice = "practice"
	PresenceOnSite   = "on_site"
	PresenceIdle     = "idle"
	PresenceOffline  = "offline"
)

// socketCopyEvery is how often the hub's sockets are copied for
// presence: at most once a second, shared by every request (§6).
const socketCopyEvery = time.Second

// Presence is the in-memory state of slice 4: the heartbeats and the
// shared copy of the hub's sockets. Handler makes one; a nil *Presence
// records nothing and sees everyone offline.
type Presence struct {
	Beats *presence.Beats

	// Discord is slice 6's map of forwarded Discord statuses, by
	// Discord id (discord_presence.go).
	Discord *presence.Discord

	// grants is slice 5's in-app invites and asks (friend_grants.go).
	grants *friendGrants

	mu       sync.Mutex
	copiedAt time.Time
	sockets  []ws.LiveSocket
	// src is the hub, for OnSite; Handler sets it.
	src LiveSocketSource
}

// OnSite reports whether user is on CMD & CTRL now: a visible heartbeat
// within presence.VisibleFor, or a visible socket. It is what the
// "Friend requests and invites" DM asks before it is sent (notify.People):
// someone who is here sees the request or invite in the app.
func (p *Presence) OnSite(user uuid.UUID) bool {
	if p == nil || user == uuid.Nil {
		return false
	}
	if p.Beats.Seen(user.String()) == presence.OnSite {
		return true
	}
	p.mu.Lock()
	src := p.src
	p.mu.Unlock()
	for _, s := range p.liveSockets(src, time.Now()) {
		if s.UserID == user && !s.Hidden {
			return true
		}
	}
	return false
}

func (p *Presence) setSource(src LiveSocketSource) {
	if p == nil || src == nil {
		return
	}
	p.mu.Lock()
	p.src = src
	p.mu.Unlock()
}

// NewPresence returns an empty Presence.
func NewPresence() *Presence {
	return &Presence{Beats: presence.New(), Discord: presence.NewDiscord(), grants: newFriendGrants()}
}

// ForgetDiscord drops a Discord status, by Discord id: account deletion
// calls it after its commit (ADR 0213 §10).
func (p *Presence) ForgetDiscord(discordID string) {
	if p == nil || discordID == "" {
		return
	}
	p.Discord.Forget(discordID)
}

// Forget drops what is held about user. Account deletion calls it after
// its commit (ADR 0213 §10).
func (p *Presence) Forget(user string) {
	if p == nil {
		return
	}
	p.Beats.Forget(user)
	if id, err := uuid.Parse(user); err == nil && p.grants != nil {
		p.grants.forget(id)
	}
}

// liveSockets is the hub's sockets, copied at most once per
// socketCopyEvery. The hub's lock is taken only while copying, never
// with p.mu's copy handed out under it.
func (p *Presence) liveSockets(src LiveSocketSource, now time.Time) []ws.LiveSocket {
	if p == nil || src == nil {
		return nil
	}
	p.mu.Lock()
	if age := now.Sub(p.copiedAt); !p.copiedAt.IsZero() && age >= 0 && age < socketCopyEvery {
		out := p.sockets
		p.mu.Unlock()
		return out
	}
	p.mu.Unlock()
	fresh := src.LiveSockets()
	p.mu.Lock()
	p.sockets, p.copiedAt = fresh, now
	p.mu.Unlock()
	return fresh
}

// PresenceView is a presence on the wire: one person, as one viewer
// may see them.
type PresenceView struct {
	// State is one of the Presence* constants.
	State string `json:"state"`
	// Table is the table of in_game, away and watching. Never for
	// practice, on_site, idle or offline.
	Table *PresenceTable `json:"table,omitempty"`
	// Discord is the person's Discord status, a second line shown with
	// any state (§7, slice 6): only where they turned Discord status on,
	// the viewer may see their presence, and the bot has forwarded one
	// that is not offline.
	Discord *DiscordView `json:"discord,omitempty"`
	// Join is whether the viewer may join that table from here: a
	// lobby table posted to #lfg with an empty seat, or, for a friend,
	// one whose host turned on "Friends of the players can join" (§8,
	// slice 5). Only for in_game and away.
	Join bool `json:"join,omitempty"`
	// Watch is whether a friend may watch that table from here: its
	// host turned on "Friends of the players can watch" (slice 5).
	Watch bool `json:"watch,omitempty"`
	// AskJoin and AskWatch are whether a friend may ask to join (a
	// lobby table with an empty seat that Join does not open) or to
	// watch (a table Watch does not open). The answer is an in-app
	// invite or a spectator grant (slice 5).
	AskJoin  bool `json:"ask_join,omitempty"`
	AskWatch bool `json:"ask_watch,omitempty"`
}

// PresenceTable is the table a presence names: what GET /games already
// tells every session about it, and no more.
type PresenceTable struct {
	Name string `json:"name"`
	// State is "lobby" or "active".
	State string `json:"state"`
	// Turn is the turn number of a game in play, omitted before turn 1.
	Turn int `json:"turn,omitempty"`
	// Seated and Seats are the seats taken and the table's seats.
	Seated int `json:"seated"`
	Seats  int `json:"seats"`
}

// presenceTable is one table as presence reads it.
type presenceTable struct {
	ID       uuid.UUID
	Name     string
	State    string
	Practice bool
	Archived bool
	Turn     int
	Seated   int
	Seats    int
	// LFGJoin is a lobby table posted to #lfg whose invite link this
	// process holds.
	LFGJoin bool
	// OpenSeat is a lobby table, not practice or archived, with an
	// empty seat; Watchable is a lobby or active table, not practice or
	// archived. FriendsJoin and FriendsWatch are those with the host's
	// friends setting on (slice 5).
	OpenSeat     bool
	Watchable    bool
	FriendsJoin  bool
	FriendsWatch bool
	// owner is each seat's account, "" for a seat with none.
	owner map[uuid.UUID]string
}

func (t presenceTable) wire() *PresenceTable {
	return &PresenceTable{Name: t.Name, State: t.State, Turn: t.Turn, Seated: t.Seated, Seats: t.Seats}
}

// presenceTables copies what presence needs of every resident table.
// The lobby's lock is let go before any game's is taken, as LiveTables
// does.
func (l *Lobby) presenceTables() map[uuid.UUID]presenceTable {
	l.mu.Lock()
	out := make(map[uuid.UUID]presenceTable, len(l.games))
	var active []*gameEntry
	for id, e := range l.games {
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
		t.LFGJoin = t.State == string(game.StateLobby) && !t.Archived && !t.Practice &&
			e.meta.LFG && e.meta.LFGStatus == LFGStatusPosted && e.meta.InviteToken != "" && t.Seated < t.Seats
		t.OpenSeat = t.State == string(game.StateLobby) && !t.Archived && !t.Practice && t.Seated < t.Seats
		t.Watchable = (t.State == string(game.StateLobby) || t.State == string(game.StateActive)) && !t.Archived && !t.Practice
		t.FriendsJoin = t.OpenSeat && e.meta.FriendsJoin
		t.FriendsWatch = t.Watchable && e.meta.FriendsWatch
		out[id] = t
		if t.State == string(game.StateActive) && e.room != nil && e.room.Game != nil {
			active = append(active, e)
		}
	}
	rooms := make(map[uuid.UUID]*game.Game, len(active))
	for _, e := range active {
		rooms[e.meta.ID] = e.room.Game
	}
	l.mu.Unlock()
	for id, g := range rooms {
		if glance, ok := g.Glance(); ok {
			t := out[id]
			t.Turn = glance.Turn
			out[id] = t
		}
	}
	return out
}

// lfgJoinInvite is the invite token of a table someone may join from a
// friend's presence (§8): in the lobby, posted to #lfg, with an empty
// seat and its link held. Read again under the lock, so a table that
// filled or started since the presence was worked out is refused.
func (l *Lobby) lfgJoinInvite(id uuid.UUID) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.games[id]
	if !ok || e.practice {
		return "", false
	}
	l.syncStateLocked(e)
	m := e.meta
	if m.State != string(game.StateLobby) || m.Archived() || !m.LFG || m.LFGStatus != LFGStatusPosted ||
		m.InviteToken == "" || len(m.Players) >= maxSeatsOfMeta(m) {
		return "", false
	}
	return m.InviteToken, true
}

// presenceSnapshot is the three sources, copied once per request.
type presenceSnapshot struct {
	byUser map[uuid.UUID][]ws.LiveSocket
	tables map[uuid.UUID]presenceTable
	seen   map[string]presence.Seen
}

// snapshot copies the sources for the people in ids: the sockets, then
// the tables, then the heartbeats, one lock at a time.
func (c Config) presenceSnapshot(ids []string) presenceSnapshot {
	sockets := c.Presence.liveSockets(c.LiveSockets, c.now())
	snap := presenceSnapshot{byUser: map[uuid.UUID][]ws.LiveSocket{}}
	for _, s := range sockets {
		if s.UserID != uuid.Nil {
			snap.byUser[s.UserID] = append(snap.byUser[s.UserID], s)
		}
	}
	if c.Lobby != nil && len(snap.byUser) > 0 {
		snap.tables = c.Lobby.presenceTables()
	}
	if c.Presence != nil {
		snap.seen = c.Presence.Beats.SeenMany(ids)
	} else {
		snap.seen = map[string]presence.Seen{}
	}
	return snap
}

// of is user's presence, and the table it names (uuid.Nil for none).
// It is pure over the snapshot.
func (snap presenceSnapshot) of(user uuid.UUID) (PresenceView, uuid.UUID) {
	type seatAt struct {
		t       presenceTable
		visible bool
	}
	var (
		seats    = map[uuid.UUID]*seatAt{}
		watching *presenceTable
		practice bool
		site     presence.Seen
	)
	switch snap.seen[user.String()] {
	case presence.OnSite:
		site = presence.OnSite
	case presence.Idle:
		site = presence.Idle
	}
	bump := func(s presence.Seen) {
		if s > site {
			site = s
		}
	}
	for _, s := range snap.byUser[user] {
		other := presence.OnSite
		if s.Hidden {
			other = presence.Idle
		}
		t, known := snap.tables[s.GameID]
		switch {
		case !known || t.Archived || s.Admin:
			// An admin at a table, as a seat or watching, is on the
			// site and no more (§4).
			bump(other)
		case s.ReadOnly:
			if t.Practice {
				bump(other)
				continue
			}
			if watching == nil || cmp.Compare(t.Name, watching.Name) < 0 {
				tt := t
				watching = &tt
			}
		case s.PlayerID != uuid.Nil && t.owner[s.PlayerID] == user.String():
			if t.Practice {
				practice = true
				continue
			}
			if t.State != string(game.StateLobby) && t.State != string(game.StateActive) {
				bump(other)
				continue
			}
			at := seats[t.ID]
			if at == nil {
				at = &seatAt{t: t}
				seats[t.ID] = at
			}
			at.visible = at.visible || !s.Hidden
		default:
			bump(other)
		}
	}
	if len(seats) > 0 {
		list := make([]*seatAt, 0, len(seats))
		for _, at := range seats {
			list = append(list, at)
		}
		// A visible seat first, then a game in play, then by name.
		slices.SortFunc(list, func(a, b *seatAt) int {
			rank := func(x *seatAt) int {
				r := 0
				if !x.visible {
					r += 2
				}
				if x.t.State != string(game.StateActive) {
					r++
				}
				return r
			}
			return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.t.Name, b.t.Name), cmp.Compare(a.t.ID.String(), b.t.ID.String()))
		})
		best := list[0]
		state := PresenceInGame
		if !best.visible {
			state = PresenceAway
		}
		return PresenceView{State: state, Table: best.t.wire(), Join: best.t.LFGJoin}, best.t.ID
	}
	if watching != nil {
		return PresenceView{State: PresenceWatching, Table: watching.wire()}, uuid.Nil
	}
	if practice {
		return PresenceView{State: PresencePractice}, uuid.Nil
	}
	switch site {
	case presence.OnSite:
		return PresenceView{State: PresenceOnSite}, uuid.Nil
	case presence.Idle:
		return PresenceView{State: PresenceIdle}, uuid.Nil
	}
	return PresenceView{State: PresenceOffline}, uuid.Nil
}

// friendOffers adds to a friend's view what a friend may do about the
// table it names (§8, slice 5): Join where the host lets friends in,
// Watch where the host lets friends watch, and Ask to join or Ask to
// watch where neither does. Only a seat counts: a friend who is
// watching offers nothing, since the host's settings are for "friends
// of the players".
func (snap presenceSnapshot) friendOffers(view *PresenceView, gameID uuid.UUID) {
	if gameID == uuid.Nil || (view.State != PresenceInGame && view.State != PresenceAway) {
		return
	}
	t, ok := snap.tables[gameID]
	if !ok {
		return
	}
	view.Join = view.Join || t.FriendsJoin
	view.Watch = t.FriendsWatch
	view.AskJoin = t.OpenSeat && !view.Join
	view.AskWatch = t.Watchable && !view.Watch
}

// presenceVisible is §5's rule: may a viewer who is (friend, tablemate)
// to a person with this setting see their presence?
func presenceVisible(setting social.Presence, friend, tablemate bool) bool {
	switch setting {
	case social.PresenceFriends:
		return friend
	case social.PresencePlayedWith:
		return friend || tablemate
	}
	return false
}

// parseVisible reads ?visible=: a heartbeat when present.
func parseVisible(r *http.Request) (beat, visible bool, err error) {
	vals, ok := r.URL.Query()["visible"]
	if !ok || len(vals) == 0 {
		return false, false, nil
	}
	switch vals[0] {
	case "1", "true":
		return true, true, nil
	case "0", "false":
		return true, false, nil
	}
	return false, false, httpError(http.StatusBadRequest, "visible is 1 or 0")
}

// joinFromPresenceResponse is POST /me/friends/{user_id}/join's body.
type joinFromPresenceResponse struct {
	GameID      string `json:"game_id"`
	InviteToken string `json:"invite_token"`
}

const errCannotJoinFromHere = "that table can't be joined from here"

// joinFromPresence is POST /me/friends/{user_id}/join: the link to the
// #lfg table a person you may see is at (§8). Every refusal reads the
// same, so it says nothing about the person's setting or a block.
func joinFromPresence(c Config, w http.ResponseWriter, r *http.Request) error {
	me, err := socialCaller(c, r)
	if err != nil {
		return err
	}
	target, err := pathUserID(r, me)
	if err != nil {
		return err
	}
	refuse := httpError(http.StatusConflict, errCannotJoinFromHere)
	ok, err := c.maySeePresence(r.Context(), me, target)
	if err != nil {
		return socialError(c, err, "checking a presence")
	}
	if !ok {
		return refuse
	}
	view, gameID := c.presenceSnapshot([]string{target.String()}).of(target)
	token, ok := "", false
	if view.Join && gameID != uuid.Nil {
		token, ok = c.Lobby.lfgJoinInvite(gameID)
	}
	if !ok {
		// Slice 5: a table whose host lets friends of the players in
		// answers with a seat grant instead of a link.
		if c.grants() != nil {
			if done, err := c.joinFromFriendsSetting(r.Context(), w, me, target); err != nil || done {
				return err
			}
		}
		return refuse
	}
	w.Header().Set("Cache-Control", "no-store")
	return writeJSON(w, http.StatusOK, joinFromPresenceResponse{GameID: gameID.String(), InviteToken: token})
}

// maySeePresence is §5 for one pair, with blocks applied either way.
func (c Config) maySeePresence(ctx context.Context, me, target uuid.UUID) (bool, error) {
	blocked, err := c.Social.Blocked(ctx, me.String(), target.String())
	if err != nil || blocked {
		return false, err
	}
	settings, err := c.Social.PresenceSettings(ctx, []string{target.String()})
	if err != nil {
		return false, err
	}
	setting := settings[target.String()]
	if setting == social.PresenceNobody {
		return false, nil
	}
	friend, err := c.Social.AreFriends(ctx, me.String(), target.String())
	if err != nil {
		return false, err
	}
	mate := false
	if !friend && setting == social.PresencePlayedWith {
		if mate, err = c.Lobby.IsTablemate(me, target); err != nil {
			return false, err
		}
	}
	return presenceVisible(setting, friend, mate), nil
}
