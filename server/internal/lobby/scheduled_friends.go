package lobby

// scheduled_friends.go is ADR 0215 slice 9 (#3321, owner decision 16):
// a host saves seats for friends on a scheduled table, each confirmed by
// an in-app invite (ADR 0213 §8).
//
//	POST   /scheduled                     "friends": [user_id] saves a seat for each at scheduling
//	POST   /scheduled/{id}/saved          host: save a seat for a friend {user_id}
//	DELETE /scheduled/{id}/saved/{user_id} host: take it back
//
// The friend answers with the plan's own routes: PUT /scheduled/{id}/rsvp
// takes the seat (Reserve), DELETE /scheduled/{id}/rsvp declines it
// (Leave). The seats saved for you are on GET /me/friends as
// "scheduled_invites", the drawer's badge, and a saved seat is sent as a
// "Friend requests and invites" DM where the friend wants one.
//
// WHO. Only the host saves seats, and only for a friend with no block
// either way: anyone else, or a blocked person, reads as "no such
// friend", as an in-app invite to a stranger does. A seat can be saved
// only before the doors open and while one is free; the doors opening
// returns every unanswered one to the list.

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

// The words of slice 9's refusals.
const (
	errNotAFriendToSave = "no such friend; you can save a seat for someone on your friends list"
	errTooManyFriends   = "save at most one seat fewer than the players: the host holds seat 1"
	errNoSeatToSave     = "every seat is taken or saved"
	errAlreadyOnList    = "that person is already on this table's list"
	errNotSaved         = "no seat is saved for that person"
	errSavedSeats       = "take back a saved seat before making the table smaller"
	errSavedFriendsOff  = "saving seats for friends needs friends, which this server does not have"
)

// scheduledSaved is a seat the host saved for a friend, on the host's
// view of the plan.
type scheduledSaved struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	// Since is when it was saved, Unix milliseconds.
	Since int64 `json:"since"`
}

// savedBody is POST /scheduled/{id}/saved.
type savedBody struct {
	UserID string `json:"user_id"`
}

// ScheduledInvite is a seat a friend saved for you, on GET /me/friends.
type ScheduledInvite struct {
	ScheduleID string `json:"schedule_id"`
	Name       string `json:"name"`
	StartsAt   int64  `json:"starts_at"`
	HostZone   string `json:"host_zone"`
	Players    int    `json:"players"`
	// From is the host who saved it.
	From FriendEntry `json:"from"`
}

// savedError maps slice 9's store errors; anything else goes to
// scheduleError.
func savedError(c Config, w http.ResponseWriter, err error, what string) error {
	switch {
	case errors.Is(err, schedule.ErrTooManyFriends):
		return httpError(http.StatusBadRequest, errTooManyFriends)
	case errors.Is(err, schedule.ErrNoSeatToSave):
		return httpError(http.StatusConflict, errNoSeatToSave)
	case errors.Is(err, schedule.ErrOnList):
		return httpError(http.StatusConflict, errAlreadyOnList)
	case errors.Is(err, schedule.ErrNotSaved):
		return httpError(http.StatusNotFound, errNotSaved)
	case errors.Is(err, schedule.ErrSavedSeats):
		return httpError(http.StatusConflict, errSavedSeats)
	}
	return scheduleError(c, w, err, what)
}

// mayGetSavedSeat reports whether host may save a seat for target: they
// are friends and neither blocked the other (ADR 0213 §3). blockedByMe
// is the host's own block, which the host is told about.
func (c Config) mayGetSavedSeat(ctx context.Context, host, target uuid.UUID) (ok, blockedByMe bool, err error) {
	if c.Social == nil || target == uuid.Nil || target == host {
		return false, false, nil
	}
	mine, err := c.Social.IsBlocking(ctx, host.String(), target.String())
	if err != nil || mine {
		return false, mine, err
	}
	theirs, err := c.Social.IsBlocking(ctx, target.String(), host.String())
	if err != nil || theirs {
		return false, false, err
	}
	friends, err := c.Social.AreFriends(ctx, host.String(), target.String())
	return friends, false, err
}

// checkSavedFriends parses and checks POST /scheduled's friends, each a
// friend of the host's.
func (c Config) checkSavedFriends(ctx context.Context, host uuid.UUID, ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if c.Social == nil {
		return nil, httpError(http.StatusServiceUnavailable, errSavedFriendsOff)
	}
	out := make([]string, 0, len(ids))
	for _, raw := range ids {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil || id == uuid.Nil {
			return nil, httpError(http.StatusBadRequest, errInvalidUserID)
		}
		if id == host {
			return nil, httpError(http.StatusBadRequest, errCannotTargetSelf)
		}
		ok, mine, err := c.mayGetSavedSeat(ctx, host, id)
		if err != nil {
			return nil, socialError(c, err, "checking a saved seat's friend")
		}
		if mine {
			return nil, httpError(http.StatusForbidden, errYouBlocked)
		}
		if !ok {
			return nil, httpError(http.StatusNotFound, errNotAFriendToSave)
		}
		out = append(out, id.String())
	}
	return out, nil
}

// tellSaved sends each friend a seat was saved for the DM they asked for.
func (c Config) tellSaved(ctx context.Context, host uuid.UUID, plan schedule.Plan, friends []string) {
	if len(friends) == 0 {
		return
	}
	from := c.displayNameOf(ctx, host)
	for _, f := range friends {
		if id, err := uuid.Parse(f); err == nil {
			c.friendDM(id, notify.SocialSavedSeat, from, plan.Name)
		}
	}
}

// postScheduledSaved is POST /scheduled/{id}/saved: the host saves a
// seat for a friend.
func postScheduledSaved(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	var body savedBody
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	id := r.PathValue("id")
	plan, _, err := c.Schedule.Get(r.Context(), id)
	if err != nil {
		return scheduleError(c, w, err, "reading a scheduled table")
	}
	if plan.HostUserID != p.UserID.String() {
		return httpError(http.StatusForbidden, errNotPlanHost)
	}
	friends, err := c.checkSavedFriends(r.Context(), p.UserID, []string{body.UserID})
	if err != nil {
		return err
	}
	before, err := c.Schedule.SavedOn(r.Context(), id)
	if err != nil {
		return scheduleError(c, w, err, "reading saved seats")
	}
	plan, _, err = c.Schedule.Save(r.Context(), c.Lobby.scheduleNow(), id, p.UserID.String(), friends[0])
	if err != nil {
		return savedError(c, w, err, "saving a seat")
	}
	fresh := true
	for _, s := range before {
		if s.UserID == friends[0] {
			fresh = false
		}
	}
	if fresh {
		c.tellSaved(r.Context(), p.UserID, plan, friends)
		c.logger().Info("seat saved for a friend", "plan_id", plan.ID, "saved", plan.Saved)
	}
	return answerPlan(c, w, r, p, plan.ID, http.StatusOK)
}

// deleteScheduledSaved is DELETE /scheduled/{id}/saved/{user_id}: the
// host takes a saved seat back. The friend is not told.
func deleteScheduledSaved(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	target, err := uuid.Parse(strings.TrimSpace(r.PathValue("user_id")))
	if err != nil {
		return httpError(http.StatusBadRequest, errInvalidUserID)
	}
	plan, _, err := c.Schedule.Unsave(r.Context(), c.Lobby.scheduleNow(), r.PathValue("id"), p.UserID.String(), target.String())
	if err != nil {
		return savedError(c, w, err, "taking back a saved seat")
	}
	return answerPlan(c, w, r, p, plan.ID, http.StatusOK)
}

// fillSaved puts slice 9 on a plan's view: the seats saved, for the
// host, and "saved" as the state of a friend a seat is saved for, with
// the start before a move made since it was saved.
func fillSaved(ctx context.Context, c Config, v *scheduledView, plan schedule.Plan, viewer auth.Principal, signedIn bool) {
	if !signedIn || plan.Saved == 0 || plan.Status != schedule.StatusScheduled {
		return
	}
	saved, err := c.Schedule.SavedOn(ctx, plan.ID)
	if err != nil {
		c.logger().Warn("reading saved seats failed", "plan_id", plan.ID, "err", err)
		return
	}
	me := viewer.UserID.String()
	if v.IsHost {
		v.Saved = make([]scheduledSaved, 0, len(saved))
		for _, s := range saved {
			v.Saved = append(v.Saved, scheduledSaved{UserID: s.UserID, DisplayName: s.Name, Since: s.At.UnixMilli()})
		}
		return
	}
	for _, s := range saved {
		if s.UserID == me && v.You == nil {
			v.You = &scheduledYou{State: stateSaved}
			v.MovedFrom = movedFrom(plan, s.At)
		}
	}
}

// stateSaved is the caller's state on a plan that saved them a seat they
// have not answered: not a row on the list, so not a schedule.State.
const stateSaved = "saved"

// fillScheduledInvites puts the seats saved for the caller on GET
// /me/friends. A host the caller blocked, or who blocked them, is left
// off (a block drops the seat too).
func (c Config) fillScheduledInvites(ctx context.Context, me uuid.UUID, out *friendsResponse) error {
	out.ScheduledInvites = []ScheduledInvite{}
	if c.Schedule == nil {
		return nil
	}
	plans, err := c.Schedule.SavedFor(ctx, me.String())
	if err != nil || len(plans) == 0 {
		return err
	}
	blocked, err := c.Social.BlockedWith(ctx, me.String())
	if err != nil {
		return err
	}
	for _, it := range plans {
		p := it.Plan
		if blocked[p.HostUserID] {
			continue
		}
		from := FriendEntry{UserID: p.HostUserID, DisplayName: p.HostName}
		if hid, err := uuid.Parse(p.HostUserID); err == nil {
			if u, err := c.userStore().Get(ctx, hid); err == nil {
				from.DisplayName, from.AvatarURL = u.DisplayName, u.AvatarURL
			}
		}
		out.ScheduledInvites = append(out.ScheduledInvites, ScheduledInvite{
			ScheduleID: p.ID, Name: p.Name, StartsAt: p.StartsAt.UnixMilli(), HostZone: p.Zone,
			Players: p.Players, From: from,
		})
	}
	return nil
}

// dropSavedBetween is a block's or an unfriend's part: every seat either
// person saved for the other goes back to its list.
func (c Config) dropSavedBetween(ctx context.Context, a, b uuid.UUID) {
	if c.Schedule == nil {
		return
	}
	changed, err := c.Schedule.DropSavedBetween(ctx, c.Lobby.scheduleNow(), a.String(), b.String())
	if err != nil {
		c.logger().Error("dropping saved seats failed", "err", err)
	}
	if len(changed) > 0 {
		c.Lobby.scheduleChanged()
	}
}
