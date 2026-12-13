package lobby

// scheduled_discord.go is ADR 0215 §5 (slice 5 of #3321): Interested on a
// scheduled table's Discord event is a reservation.
//
// The gateway bot (server/cmd/bot) hears GUILD_SCHEDULED_EVENT_USER_ADD
// and _REMOVE in the community server and forwards each, with the time it
// heard it, to
//
//	POST /admin/scheduled-events/{event_id}/rsvps           {discord_id, interested, at}
//	POST /admin/scheduled-events/{event_id}/discord-change  {deleted, status}
//
// with its admin session, as ban sync does. An event no plan owns answers
// 404, which the bot drops without a log line. The schedule store does
// the list (schedule.DiscordRSVP): one RSVP per person, keyed by Discord
// id, the latest action wins. The event mirror's REST reconcile
// (scheduled_events.go) fills what the gateway missed.
//
// A Leave on the site while the person is still Interested in Discord
// would be undone by that reconcile, which cannot tell a missed click
// from an old one. So a site Leave is remembered here, in memory, until a
// fresh Interested from the gateway: the reconcile skips that person. A
// restart forgets it (a call this slice makes; the ADR amendment says so).

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/discord"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

// scheduledRSVPBody is POST /admin/scheduled-events/{event_id}/rsvps.
type scheduledRSVPBody struct {
	DiscordID  string `json:"discord_id"`
	Interested bool   `json:"interested"`
	// At is when the bot heard it, Unix milliseconds. 0 is now.
	At int64 `json:"at"`
}

// scheduledRSVPResponse is its answer.
type scheduledRSVPResponse struct {
	Outcome schedule.DiscordOutcome `json:"outcome"`
}

// scheduledChangeBody is POST /admin/scheduled-events/{event_id}/discord-change.
type scheduledChangeBody struct {
	// Deleted is GUILD_SCHEDULED_EVENT_DELETE.
	Deleted bool `json:"deleted"`
	// Status is the event's status after a GUILD_SCHEDULED_EVENT_UPDATE.
	Status int `json:"status"`
}

// scheduledChangeResponse is its answer: "cancelled" when the plan was
// cancelled, "put_back" when the mirror will put the event back,
// "ignored" otherwise.
type scheduledChangeResponse struct {
	Outcome string `json:"outcome"`
}

// noteSiteLeave remembers that discordID left plan on the site.
func (l *Lobby) noteSiteLeave(plan, discordID string) {
	if discordID == "" {
		return
	}
	l.sched.mu.Lock()
	defer l.sched.mu.Unlock()
	if l.sched.siteLeft == nil {
		l.sched.siteLeft = map[string]map[string]bool{}
	}
	if l.sched.siteLeft[plan] == nil {
		l.sched.siteLeft[plan] = map[string]bool{}
	}
	l.sched.siteLeft[plan][discordID] = true
}

// clearSiteLeave forgets a site Leave: the person clicked Interested
// again, or reserved again.
func (l *Lobby) clearSiteLeave(plan, discordID string) {
	l.sched.mu.Lock()
	defer l.sched.mu.Unlock()
	delete(l.sched.siteLeft[plan], discordID)
	if len(l.sched.siteLeft[plan]) == 0 {
		delete(l.sched.siteLeft, plan)
	}
}

// leftOnSite reports whether discordID left plan on the site since their
// last Interested.
func (l *Lobby) leftOnSite(plan, discordID string) bool {
	l.sched.mu.Lock()
	defer l.sched.mu.Unlock()
	return l.sched.siteLeft[plan][discordID]
}

// hostBlocks answers whether plan p's host has blocked the account user
// (ADR 0213 §3): such a person is refused silently.
func hostBlocks(ctx context.Context, social blockChecker, p schedule.Plan) func(string) bool {
	return func(user string) bool {
		if social == nil || user == "" || user == p.HostUserID {
			return false
		}
		blocked, err := social.IsBlocking(ctx, p.HostUserID, user)
		return err == nil && blocked
	}
}

// blockChecker is social.Store's part the schedule's Discord intake uses.
type blockChecker interface {
	IsBlocking(ctx context.Context, user, target string) (bool, error)
}

// socialChecker is c.Social as a blockChecker, nil when there is none (a
// nil *social.Store must not become a non-nil interface).
func socialChecker(c Config) blockChecker {
	if c.Social == nil {
		return nil
	}
	return c.Social
}

// adminScheduledRSVP is POST /admin/scheduled-events/{event_id}/rsvps.
func adminScheduledRSVP(c Config, w http.ResponseWriter, r *http.Request) error {
	if c.Schedule == nil {
		return httpError(http.StatusServiceUnavailable, errScheduleOff)
	}
	var body scheduledRSVPBody
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	body.DiscordID = strings.TrimSpace(body.DiscordID)
	if !isSnowflake(body.DiscordID) {
		return httpError(http.StatusBadRequest, "discord_id is not a Discord id")
	}
	ctx := r.Context()
	plan, _, err := c.Schedule.PlanByEvent(ctx, strings.TrimSpace(r.PathValue("event_id")))
	if errors.Is(err, schedule.ErrNotFound) {
		// Not ours: an event someone else made. Nothing logged.
		return httpError(http.StatusNotFound, errNoSuchPlan)
	}
	if err != nil {
		return scheduleError(c, w, err, "reading a scheduled table by its event")
	}
	now := c.Lobby.scheduleNow()
	at := now
	if body.At > 0 {
		at = time.UnixMilli(body.At)
	}
	if body.Interested {
		c.Lobby.clearSiteLeave(plan.ID, body.DiscordID)
	}
	after, _, out, err := c.Schedule.DiscordRSVP(ctx, now, plan.ID, body.DiscordID, body.Interested, at,
		hostBlocks(ctx, socialChecker(c), plan))
	if err != nil {
		return scheduleError(c, w, err, "recording an Interested")
	}
	if out == schedule.DiscordReserved || out == schedule.DiscordLeft {
		// Logs carry plan ids and counts, never a Discord id (privacy).
		c.logger().Info("scheduled table: Interested in Discord", "plan_id", plan.ID, "outcome", string(out))
		if after.Status == schedule.StatusOpen {
			c.Lobby.advancePlanNow(context.WithoutCancel(ctx), c, plan.ID)
		}
		c.Lobby.scheduleChanged()
	}
	return writeJSON(w, http.StatusOK, scheduledRSVPResponse{Outcome: out})
}

// adminScheduledDiscordChange is POST /admin/scheduled-events/{event_id}/discord-change:
// a moderator edited, cancelled or deleted our event in Discord (§4). A
// delete or a cancel cancels a plan still waiting for its doors, with a
// #mod-log line; any other edit is put back by the mirror's next pass.
func adminScheduledDiscordChange(c Config, w http.ResponseWriter, r *http.Request) error {
	if c.Schedule == nil {
		return httpError(http.StatusServiceUnavailable, errScheduleOff)
	}
	var body scheduledChangeBody
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	ctx := r.Context()
	plan, _, err := c.Schedule.PlanByEvent(ctx, strings.TrimSpace(r.PathValue("event_id")))
	if errors.Is(err, schedule.ErrNotFound) {
		return httpError(http.StatusNotFound, errNoSuchPlan)
	}
	if err != nil {
		return scheduleError(c, w, err, "reading a scheduled table by its event")
	}
	ended := body.Deleted || discord.EventStatus(body.Status) == discord.EventCanceled
	if !ended {
		c.Lobby.scheduleRecheck()
		return writeJSON(w, http.StatusOK, scheduledChangeResponse{Outcome: "put_back"})
	}
	now := c.Lobby.scheduleNow()
	if err := c.Schedule.SetEventID(ctx, plan.ID, ""); err != nil {
		c.logger().Error("clearing a cancelled event failed", "plan_id", plan.ID, "err", err)
	}
	if plan.Status != schedule.StatusScheduled || !now.Before(plan.StartsAt) {
		return writeJSON(w, http.StatusOK, scheduledChangeResponse{Outcome: "ignored"})
	}
	if _, _, err := c.Schedule.Cancel(ctx, now, plan.ID, "", true); err != nil {
		if errors.Is(err, schedule.ErrClosed) || errors.Is(err, schedule.ErrDoorsOpen) {
			return writeJSON(w, http.StatusOK, scheduledChangeResponse{Outcome: "ignored"})
		}
		return scheduleError(c, w, err, "cancelling a scheduled table from Discord")
	}
	c.logger().Info("scheduled table cancelled in Discord", "plan_id", plan.ID)
	c.Lobby.nextOccurrence(ctx, c, plan)
	if c.ModLog != nil {
		c.ModLog.ScheduledCancelledInDiscord(plan.Name)
	}
	c.Lobby.scheduleChanged()
	return writeJSON(w, http.StatusOK, scheduledChangeResponse{Outcome: "cancelled"})
}

// dropScheduledMember is ban sync's part (§5): a member banned from the
// community server, or who left it, loses every reservation. A lost
// player role does not: Q5 lets a member without it hold a seat.
func dropScheduledMember(ctx context.Context, c Config, discordID string, why MemberRemoval) {
	if c.Schedule == nil || why == MemberRoleRemoved {
		return
	}
	open, err := c.Schedule.DropMember(ctx, c.Lobby.scheduleNow(), discordID)
	if err != nil {
		c.logger().Error("ban sync: dropping scheduled reservations failed", "reason", why, "err", err)
		return
	}
	for _, id := range open {
		c.Lobby.advancePlanNow(context.WithoutCancel(ctx), c, id)
	}
	c.Lobby.scheduleChanged()
}

// scheduleRecheck asks the mirror to list the guild's events on its next
// pass, which puts back an edit made in Discord.
func (l *Lobby) scheduleRecheck() {
	l.mu.Lock()
	m := l.schedEvents
	l.mu.Unlock()
	if m != nil {
		m.recheck()
	}
}

// heldGuestLocked records that the guest seat playerID at e is the hold
// of discordID, who took it through the Discord sign-in without an
// account (Q5). The seat carries no identity, so the advance reads this
// to count them seated. In memory: a restart forgets it, and the hold
// lapses as if they had not come, while the seat stays theirs. Callers
// hold l.mu.
func heldGuestLocked(e *gameEntry, playerID uuid.UUID, discordID string) {
	if e.sched == nil {
		return
	}
	if e.sched.guests == nil {
		e.sched.guests = map[uuid.UUID]string{}
	}
	e.sched.guests[playerID] = discordID
}

// ClaimHeldSeatAsGuest is Q5: a member without the player role, who holds
// a seat at a scheduled table through Interested, signed in with Discord
// and was refused an account. They take their held seat as a guest named
// after their Discord display name, with no account and no identity, as
// the invite flow seats them.
func (l *Lobby) ClaimHeldSeatAsGuest(id uuid.UUID, name, discordID string) (GameMeta, uuid.UUID, error) {
	return l.joinHeldGuest(id, name, discordID)
}

// claimAsGuestPrincipal is the session a guest claim answers.
func claimAsGuestPrincipal(meta GameMeta, playerID uuid.UUID, name string) auth.Principal {
	return auth.Principal{Role: auth.RolePlayer, GameID: meta.ID, PlayerID: playerID, Name: name}
}

// seatRefusedHolder is the sign-up gate's refusal of a sign-in started
// from scheduled table plan (Q5). When the person holds a seat at its
// open table, they take it as a guest named after their Discord display
// name, with no account, and land at the table: done is true. Otherwise
// done is false, and the gate's usual refusal follows.
func seatRefusedHolder(c Config, w http.ResponseWriter, r *http.Request, plan string, user discord.User) (bool, error) {
	if c.Schedule == nil {
		return false, nil
	}
	p, _, err := c.Schedule.Get(r.Context(), plan)
	if err != nil || p.Status != schedule.StatusOpen {
		return false, nil
	}
	gameID, err := uuid.Parse(p.GameID)
	if err != nil {
		return false, nil
	}
	if c.Lobby.ConnectionsFull() {
		return false, nil
	}
	name := user.DisplayName()
	meta, playerID, err := c.Lobby.ClaimHeldSeatAsGuest(gameID, name, user.ID)
	if errors.Is(err, ErrNoHeldSeat) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	c.Lobby.advancePlanNow(context.WithoutCancel(r.Context()), c, p.ID)
	tok, issued, err := issueFor(r.Context(), c, claimAsGuestPrincipal(meta, playerID, name), nil)
	if err != nil {
		return true, err
	}
	setSessionCookie(c, w, tok, issued.ExpiresAt)
	frag := url.Values{}
	frag.Set("token", tok)
	frag.Set("game", meta.ID.String())
	frag.Set("player_id", playerID.String())
	frag.Set("expires_at", issued.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z07:00"))
	frag.Set("name", name)
	http.Redirect(w, r, "/#/oauth-complete?"+frag.Encode(), http.StatusFound)
	c.logger().Info("scheduled table: a held seat taken as a guest", "plan_id", p.ID)
	return true, nil
}
