package lobby

// mygames_http.go is the HTTP half of mygames.go: GET /me/games, POST
// /me/games/{id}/session, and the helper the join routes use to seat a
// signed-in person as themselves. ADR 0051 sub-PR 4.

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// myGamesResponse is the body of GET /me/games.
type myGamesResponse struct {
	Games []MyGame `json:"games"`
}

// signedInUser returns the principal on the request if it is a person:
// an identity, player or spectator session that carries a UserID
// (isSignedInPerson; the spectator is ADR 0110 §1 item 2, so /me/*
// keeps working while a signed-in person watches a table). Admin
// sessions are a server credential, guest sessions are nobody in
// particular, and a deployment with no database has no users, so
// every one of those is refused.
//
// The refusal is 403, not 401 (#1154). The caller IS authenticated —
// the credential is valid and unexpired — it is simply not a person,
// and no amount of re-authenticating as an admin would change that.
// 401 is a lie the client acts on: authFetch reads any 401 as an
// expired session and clears it, so an admin who merely LOOKED at a
// page that fetches /me/tablemates was thrown back to the login
// screen mid-session.
func signedInUser(r *http.Request) (auth.Principal, error) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return auth.Principal{}, httpError(http.StatusInternalServerError, "missing principal")
	}
	if !isSignedInPerson(p) {
		return auth.Principal{}, httpError(http.StatusForbidden, "this session is not signed in as a person; sign in with Discord to see your games, decks and tablemates")
	}
	return p, nil
}

// myGames is GET /me/games: every seat the caller's user holds, newest
// game first, ended and archived included. It never carries an invite
// token; the way back into an open table is Rejoin, which needs the
// caller's own session.
func myGames(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := signedInUser(r)
	if err != nil {
		return err
	}
	games, err := c.Lobby.MyGames(p.UserID)
	if err != nil {
		c.logger().Error("listing a user's games failed", "err", err)
		return httpError(http.StatusInternalServerError, "could not load your games; try again")
	}
	// ADR 0213 §9: History's With friends is "a current friend was at
	// the table", so each other seat says whether it is one. A failure
	// costs the marks, not the list.
	if c.Social != nil {
		rel, err := c.Social.Relations(r.Context(), p.UserID.String())
		if err != nil {
			c.logger().Warn("reading a user's friends for their games failed", "err", err)
		} else {
			for i := range games {
				for j := range games[i].Others {
					o := &games[i].Others[j]
					o.Friend = o.userID != "" && rel.Friends[o.userID]
				}
			}
		}
	}
	return writeJSON(w, http.StatusOK, myGamesResponse{Games: games})
}

// myStats is GET /me/stats: the caller's own game statistics (ADR 0165
// §7). Only seats whose user_id is the caller's are read.
func myStats(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := signedInUser(r)
	if err != nil {
		return err
	}
	stats, err := c.Lobby.UserStats(p.UserID)
	if err != nil {
		c.logger().Error("reading a user's game statistics failed", "err", err)
		return httpError(http.StatusInternalServerError, "could not load your statistics; try again")
	}
	// Whether advanced stats are on for the caller (ADR 0217 §2). A
	// failure to read the setting reads as off: basic stats still show.
	advanced := false
	if prefs, def, err := c.advancedStatsFor(r.Context(), p.UserID); err != nil {
		c.logger().Warn("reading a user's stats setting failed", "err", err)
	} else {
		advanced = prefs.Effective(def.Advanced)
	}
	metrics.StatsPageLoaded()
	return writeJSON(w, http.StatusOK, myStatsResponse{UserStats: stats, Advanced: advanced})
}

// myStatsResponse is GET /me/stats' body: ADR 0165's record and
// whether advanced stats are on for the caller (ADR 0217 §2).
type myStatsResponse struct {
	gamestats.UserStats
	Advanced bool `json:"advanced"`
}

// myGameCards is GET /me/games/{id}/cards: the commanders and cards the
// caller's opponents cast in a game that has ended, for the shop links
// after a game (ADR 0179 §7). Only a person who held a seat there, and
// never while the game runs; no opponent is named.
func myGameCards(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := signedInUser(r)
	if err != nil {
		return err
	}
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	cards, err := c.Lobby.GameCards(p.UserID, id)
	if err != nil {
		var se *httpStatusError
		if !errors.Is(err, ErrPlayerNotInGame) && !errors.As(err, &se) {
			c.logger().Error("reading a game's cards failed", "err", err)
			return httpError(http.StatusInternalServerError, "could not load the cards; try again")
		}
		return err
	}
	return writeJSON(w, http.StatusOK, cards)
}

// adminStats is GET /admin/stats: every game's statistics for an
// operator (ADR 0165 §8). Read-only, behind requireAdmin.
func adminStats(c Config, w http.ResponseWriter, _ *http.Request) error {
	ov, err := c.Lobby.StatsOverview()
	if err != nil {
		c.logger().Error("reading the game statistics overview failed", "err", err)
		return httpError(http.StatusInternalServerError, "could not load the statistics; try again")
	}
	return writeJSON(w, http.StatusOK, ov)
}

// myGameSession is POST /me/games/{id}/session: seat reclaim by user
// (ADR 0051 decision 3). A signed-in person gets a fresh player session
// for the seat whose user_id is theirs, at any live table, without the
// invite link or an admin-minted ticket. The ticket route stays the
// backstop for guests, who have no identity to prove.
//
// No body. The response is the same sessionResponse /join returns,
// with both invite tokens stripped: the caller proved they hold one
// seat, not that they host the table.
func myGameSession(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := signedInUser(r)
	if err != nil {
		return err
	}
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	meta, seat, err := c.Lobby.ReclaimByUser(id, p.UserID)
	if err != nil {
		return err
	}
	np := auth.Principal{
		Role:              auth.RolePlayer,
		UserID:            p.UserID,
		GameID:            meta.ID,
		PlayerID:          seat.PlayerID,
		Name:              seatLabel(seat),
		DiscordID:         seat.DiscordID,
		DiscordGlobalName: seat.DisplayName,
		DiscordAvatarHash: seat.DiscordAvatarHash,
	}
	// The username is not on the seat; carry it over when the caller's
	// session is the same Discord account.
	if p.DiscordID != "" && p.DiscordID == seat.DiscordID {
		np.DiscordUsername = p.DiscordUsername
	}
	tok, issued, err := issueFor(r.Context(), c, np, &p)
	if err != nil {
		return err
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)
	meta.InviteToken = ""
	meta.SpectatorInvite = ""
	return writeJSON(w, http.StatusOK, sessionResponse{
		Token:     tok,
		ExpiresAt: issued.ExpiresAt,
		Principal: issued,
		Game:      &meta,
		PlayerID:  seat.PlayerID,
	})
}

// signedInIdentity reads an OPTIONAL session off a join, spectate or
// code-join request and returns the Discord identity to seat and the
// session it came from, if it belongs to a signed-in person: an
// identity session, or a player or spectator session from a Discord
// sign-in (the same person at their next table, ADR 0110 §1 items 2
// and 3). Anything else, including a credential that does not
// validate, is (zero, nil), and the join goes ahead by name exactly as
// before.
//
// The source is returned so the new session can inherit its expiry
// (issueFor). Its UserID is the user to seat; it is zero for an
// identity session on a deployment with no database, which still
// seats the Discord identity, as it always has.
func signedInIdentity(c Config, r *http.Request) (DiscordIdentity, *auth.Principal) {
	p, ok := optionalSession(c, r)
	if !ok || p.DiscordID == "" {
		return DiscordIdentity{}, nil
	}
	if p.Role != auth.RoleIdentified && !isSignedInPerson(p) {
		return DiscordIdentity{}, nil
	}
	return principalIdentity(p), &p
}

// guestSeatedAt reports whether the request's session is a guest's seat
// at table id (#8870). A guest has no user for JoinAs to know them by, so
// the seat session itself is what says they are already sitting there. A
// signed-in person is JoinAs's to refuse. A request with no session, or
// another table's, is a new person: two browsers in one household each
// get a seat.
func guestSeatedAt(c Config, r *http.Request, id uuid.UUID) bool {
	p, ok := optionalSession(c, r)
	return ok && p.Role == auth.RolePlayer && p.GameID == id &&
		!isSignedInSession(p) && c.Lobby.HoldsSeat(id, p.PlayerID)
}
