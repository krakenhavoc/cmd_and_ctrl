package lobby

// scheduled_series.go is ADR 0215 §10's recurring games (slice 8 of
// #3321), over schedule/series.go:
//
//	PUT    /scheduled/{id}/regular  signed in: "Every week" on a series (and reserve this one)
//	DELETE /scheduled/{id}/regular  signed in: withdraw it
//	DELETE /scheduled/{id}/series   host: end the series, cancelling its upcoming occurrence
//
// The next occurrence is made when the current one opens, is cancelled on
// its own, or is missed (nextOccurrence).

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

const errPlanRepeat = "a table repeats every week, every other week, or not at all"

// scheduledSeries is a plan's series, in its view.
type scheduledSeries struct {
	EveryWeeks int `json:"every_weeks"`
	// Regular is whether the caller has a standing RSVP.
	Regular bool `json:"regular,omitempty"`
	// Regulars is how many standing RSVPs the series has: the host's only.
	Regulars *int `json:"regulars,omitempty"`
}

// seriesOf is plan p's series for viewer, nil for a one-off.
func seriesOf(ctx context.Context, c Config, p schedule.Plan, viewer auth.Principal, signedIn bool) *scheduledSeries {
	if p.SeriesID == "" || c.Schedule == nil {
		return nil
	}
	sr, err := c.Schedule.GetSeries(ctx, p.SeriesID)
	if err != nil {
		return nil
	}
	out := &scheduledSeries{EveryWeeks: sr.EveryWeeks}
	if signedIn && viewer.UserID != uuid.Nil {
		out.Regular, _ = c.Schedule.IsRegular(ctx, sr.ID, viewer.UserID.String())
		if p.HostUserID == viewer.UserID.String() {
			if n, nerr := c.Schedule.Regulars(ctx, sr.ID); nerr == nil {
				out.Regulars = &n
			}
		}
	}
	return out
}

// nextOccurrence makes the occurrence after p in its series, if p has
// one and the series goes on.
func (l *Lobby) nextOccurrence(ctx context.Context, c Config, p schedule.Plan) {
	if c.Schedule == nil || p.SeriesID == "" {
		return
	}
	next, made, err := c.Schedule.NextOccurrence(ctx, l.scheduleNow(), p)
	if err != nil {
		c.logger().Error("making a series' next occurrence failed", "plan_id", p.ID, "err", err)
		return
	}
	if made {
		c.logger().Info("series: next occurrence scheduled", "plan_id", next.ID, "starts_at", next.StartsAt.Format(time.RFC3339))
		l.scheduleChanged()
	}
}

// putScheduledRegular is PUT /scheduled/{id}/regular: Every week. It also
// reserves this occurrence, as Reserve does.
func putScheduledRegular(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	now := c.Lobby.scheduleNow()
	if err := c.Schedule.SetRegular(r.Context(), now, id, p.UserID.String(), true); err != nil {
		return scheduleError(c, w, err, "standing reservation")
	}
	plan, _, err := c.Schedule.Get(r.Context(), id)
	if err != nil {
		return scheduleError(c, w, err, "reading a scheduled table")
	}
	if plan.Status == schedule.StatusScheduled || plan.Status == schedule.StatusOpen {
		if _, _, rerr := c.Schedule.Reserve(r.Context(), now, id, p.UserID.String()); rerr != nil && rerr != schedule.ErrRemoved {
			return scheduleError(c, w, rerr, "reserving a seat")
		}
		c.Lobby.clearSiteLeave(id, p.DiscordID)
		if plan.Status == schedule.StatusOpen {
			c.Lobby.advancePlanNow(r.Context(), c, id)
		}
	}
	return answerPlan(c, w, r, p, id, http.StatusOK)
}

// deleteScheduledRegular is DELETE /scheduled/{id}/regular. This
// occurrence's place is kept; Leave takes it.
func deleteScheduledRegular(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := c.Schedule.SetRegular(r.Context(), c.Lobby.scheduleNow(), id, p.UserID.String(), false); err != nil {
		return scheduleError(c, w, err, "withdrawing a standing reservation")
	}
	return answerPlan(c, w, r, p, id, http.StatusOK)
}

// deleteScheduledSeries is DELETE /scheduled/{id}/series: the host ends
// the series. Its upcoming occurrence is cancelled.
func deleteScheduledSeries(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	cancelled, err := c.Schedule.EndSeries(r.Context(), c.Lobby.scheduleNow(), id, p.UserID.String())
	if err != nil {
		return scheduleError(c, w, err, "ending a series")
	}
	c.logger().Info("series ended", "plan_id", id, "cancelled", cancelled)
	return answerPlan(c, w, r, p, id, http.StatusOK)
}
