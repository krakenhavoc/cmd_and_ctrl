package lobby

// scheduled_http.go is ADR 0215 slice 2 (#3321): scheduled tables with
// site RSVPs, over internal/schedule.
//
//	GET    /scheduled                          signed in: the upcoming plans, yours first
//	POST   /scheduled                          signed in: schedule a table
//	GET    /scheduled/{id}                     anyone with the id: the plan
//	PATCH  /scheduled/{id}                     host: rename, move, resize, re-option
//	DELETE /scheduled/{id}                     host or admin: cancel
//	PUT    /scheduled/{id}/rsvp                signed in: reserve a seat
//	DELETE /scheduled/{id}/rsvp                signed in: leave
//	DELETE /scheduled/{id}/rsvps/{discord_id}  host: remove a reservation
//	POST   /scheduled/{id}/claim               a holder: take your seat
//
// Seats a host saves for friends (slice 9) are in scheduled_friends.go.
//
// WHO. Scheduling, reserving and claiming need a signed-in person (an
// account that passed the gate, ADR 0215 §2). A guest, an agent seat and
// the admin token are credentials, not people, and get 403; an admin may
// still cancel any plan. With no database (c.Schedule nil) every route
// answers 503.
//
// WHO SEES NAMES (§11). GET /scheduled/{id} is public by id, because it
// is the Discord event's link: anyone sees the name, the host's display
// name, the times, the players and the counts. The host and the people
// on the list also see the list, in order, and the table it became; the
// host also sees each person's Discord id, which Remove takes. GET
// /scheduled shows counts only.
//
// TIMES are Unix milliseconds, UTC. The host's IANA zone rides along so
// the client can say "4:30 PM for the host" (§8).

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/capacity"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/discord"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/moderation"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/ratelimit"
)

// The words of the refusals (ADR 0215 §3, §10, §12).
const (
	errScheduleOff         = "scheduled tables are not available on this server"
	errScheduleNeedAccount = "scheduled tables need an account; sign in with Discord"
	errNoSuchPlan          = "no such scheduled table"
	errNotPlanHost         = "only the host can do that"
	errPlanName            = "a table name is 1 to 80 characters on one line"
	errPlanTooSoon         = "The start must be at least 30 minutes from now."
	errPlanTooFar          = "A table can be scheduled at most 30 days ahead."
	errPlanLength          = "the length is 120, 180 or 240 minutes"
	errPlanPlayers         = "a table has 2 to 4 players"
	errPlanZone            = "unknown time zone; send an IANA name such as Europe/London"
	errPlanSetup           = `setup is "last" or nothing`
	errTooManyPlans        = "You have 3 upcoming scheduled tables. Cancel one to schedule another."
	errCalendarFull        = "The calendar is full"
	errPlanRateLimited     = "you're scheduling or moving tables quickly; try again shortly"
	errTooManyMoves        = "This table has been moved 3 times. Cancel it and schedule a new one instead."
	errDoorsOpen           = "The doors have opened: this is a table now, and the table's own controls manage it."
	errPlanClosed          = "This scheduled table is closed."
	errPlanIsHost          = "You're the host: you hold seat 1."
	errPlanRemoved         = "This table can't take your reservation"
	errNotOnPlanList       = "not on this table's list"
	errPlanNoDiscord       = "reserving a seat needs a Discord account linked to yours"
	errStartsAtRequired    = "starts_at is required (Unix milliseconds)"
	errNoDoorsYet          = "the doors haven't opened yet; your seat is held from 15 minutes before the start"
)

// scheduledPerson is one row of a plan's list, for the host and the
// people on it.
type scheduledPerson struct {
	DisplayName string `json:"display_name"`
	State       string `json:"state"`
	Host        bool   `json:"host,omitempty"`
	You         bool   `json:"you,omitempty"`
	HeldUntil   int64  `json:"held_until,omitempty"`
	// DiscordID is the host's only: Remove takes it.
	DiscordID string `json:"discord_id,omitempty"`
	// Source is "discord" for a reservation whose latest action was
	// Interested on the Discord event (ADR 0215 §5), empty otherwise.
	Source string `json:"source,omitempty"`
}

// scheduledYou is the caller's own place on the list. Position counts
// from 1 within the seats (seat, held, seated) or within the waitlist,
// and is 0 for any other state.
type scheduledYou struct {
	State     string `json:"state"`
	Position  int    `json:"position,omitempty"`
	HeldUntil int64  `json:"held_until,omitempty"`
}

// scheduledView is one plan as GET /scheduled/{id} and every write
// answer it.
type scheduledView struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Host          string           `json:"host"`
	HostZone      string           `json:"host_zone"`
	StartsAt      int64            `json:"starts_at"`
	EndsAt        int64            `json:"ends_at"`
	DoorsOpenAt   int64            `json:"doors_open_at"`
	HeldUntil     int64            `json:"held_until"`
	LengthMinutes int              `json:"length_minutes"`
	Players       int              `json:"players"`
	Status        string           `json:"status"`
	OpenSeats     int              `json:"open_seats"`
	Waitlist      int              `json:"waitlist"`
	Options       schedule.Options `json:"options"`
	// MovedFrom is the start before the plan's last move, Unix
	// milliseconds, until the doors open: only for a caller whose
	// reservation, or whose saved seat, is older than the move (#8877).
	MovedFrom int64 `json:"moved_from,omitempty"`
	IsHost    bool  `json:"is_host,omitempty"`
	// MovesLeft is the host's only.
	MovesLeft *int `json:"moves_left,omitempty"`
	// DiscordEvent is the host's only, and only where the Discord event
	// mirror is on (ADR 0215 §4): "pending" until the event is made,
	// "posted" once it is, "unavailable" when Discord refused it.
	DiscordEvent string `json:"discord_event,omitempty"`
	// GameID is the table the plan became, for the host and the people
	// on the list.
	GameID string            `json:"game_id,omitempty"`
	You    *scheduledYou     `json:"you,omitempty"`
	List   []scheduledPerson `json:"list,omitempty"`
	// Series is the plan's series, absent for a one-off (slice 8).
	Series *scheduledSeries `json:"series,omitempty"`
	// Saved are the seats the host saved for friends who have not
	// answered yet, the host's only (slice 9, scheduled_friends.go).
	Saved []scheduledSaved `json:"saved,omitempty"`
}

// scheduledListResponse is GET /scheduled.
type scheduledListResponse struct {
	Plans              []scheduledView `json:"plans"`
	MaxUpcomingPerHost int             `json:"max_upcoming_per_host"`
	// LastZone is the zone of the caller's most recent plan, "" for none.
	LastZone string `json:"last_zone,omitempty"`
}

// scheduleBody is POST /scheduled.
type scheduleBody struct {
	Name          string `json:"name"`
	StartsAt      int64  `json:"starts_at"`
	LengthMinutes int    `json:"length_minutes,omitempty"`
	Zone          string `json:"zone"`
	Players       int    `json:"players,omitempty"`
	VoiceRoom     bool   `json:"voice_room,omitempty"`
	LFG           bool   `json:"lfg,omitempty"`
	Results       bool   `json:"results,omitempty"`
	Planechase    bool   `json:"planechase,omitempty"`
	Vanguard      bool   `json:"vanguard,omitempty"`
	Ranks         bool   `json:"ranks,omitempty"`
	Casual        bool   `json:"casual,omitempty"`
	Setup         string `json:"setup,omitempty"`
	FillBots      bool   `json:"fill_bots,omitempty"`
	// EveryWeeks repeats the table (slice 8): 1 weekly, 2 every other
	// week, 0 or absent for a one-off.
	EveryWeeks int `json:"every_weeks,omitempty"`
	// Friends saves a seat for each (slice 9): user ids of the host's
	// friends, at most players-1.
	Friends []string `json:"friends,omitempty"`
}

// schedulePatchBody is PATCH /scheduled/{id}: each field present is
// changed, each absent one kept.
type schedulePatchBody struct {
	Name          *string `json:"name,omitempty"`
	StartsAt      *int64  `json:"starts_at,omitempty"`
	LengthMinutes *int    `json:"length_minutes,omitempty"`
	Zone          *string `json:"zone,omitempty"`
	Players       *int    `json:"players,omitempty"`
	VoiceRoom     *bool   `json:"voice_room,omitempty"`
	LFG           *bool   `json:"lfg,omitempty"`
	Results       *bool   `json:"results,omitempty"`
	Planechase    *bool   `json:"planechase,omitempty"`
	Vanguard      *bool   `json:"vanguard,omitempty"`
	Ranks         *bool   `json:"ranks,omitempty"`
	Casual        *bool   `json:"casual,omitempty"`
	Setup         *string `json:"setup,omitempty"`
	FillBots      *bool   `json:"fill_bots,omitempty"`
}

func (b schedulePatchBody) options() bool {
	return b.VoiceRoom != nil || b.LFG != nil || b.Results != nil || b.Planechase != nil || b.Vanguard != nil || b.Ranks != nil || b.Casual != nil || b.Setup != nil || b.FillBots != nil
}

// scheduleCaller is the signed-in person behind a schedule route, once
// the feature is known to be on.
func scheduleCaller(c Config, r *http.Request) (auth.Principal, error) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return auth.Principal{}, httpError(http.StatusInternalServerError, "missing principal")
	}
	if c.Schedule == nil {
		return auth.Principal{}, httpError(http.StatusServiceUnavailable, errScheduleOff)
	}
	if d := strings.TrimSpace(r.URL.Query().Get("as_discord_id")); d != "" && isServerCredential(p) {
		return actingFor(c, r, d)
	}
	if !isSignedInPerson(p) {
		return auth.Principal{}, httpError(http.StatusForbidden, errScheduleNeedAccount)
	}
	return p, nil
}

// errScheduleBotNoAccount is /c2-schedule's refusal of a member with no
// account, or one the sign-up gate does not admit (ADR 0215 §2, gap 4).
const errScheduleBotNoAccount = "Scheduling needs a CMD & CTRL account: sign in on the site with Discord once."

// actingFor is /c2-schedule (slice 7): the bot's admin session acts as
// the Discord member discordID, who must have an account that passes the
// sign-up gate. Everything after is exactly as if that person had used
// the site: their caps, their rate bucket, their plans.
func actingFor(c Config, r *http.Request, discordID string) (auth.Principal, error) {
	if !isSnowflake(discordID) {
		return auth.Principal{}, httpError(http.StatusBadRequest, "as_discord_id is not a Discord id")
	}
	ctx := r.Context()
	userID, err := c.userStore().UserIDForDiscord(ctx, discordID)
	if err != nil {
		return auth.Principal{}, httpError(http.StatusForbidden, errScheduleBotNoAccount)
	}
	if c.gateApplies(discordID) {
		store, ok := c.userStore().(accessReader)
		if !ok {
			return auth.Principal{}, httpError(http.StatusForbidden, errScheduleBotNoAccount)
		}
		if _, last, aerr := store.AccessCheck(ctx, userID); aerr != nil || last != discord.AccessAdmitted {
			return auth.Principal{}, httpError(http.StatusForbidden, errScheduleBotNoAccount)
		}
	}
	name := ""
	if u, uerr := c.userStore().Get(ctx, userID); uerr == nil {
		name = u.DisplayName
	}
	return auth.Principal{Role: auth.RoleIdentified, UserID: userID, DiscordID: discordID, Name: name}, nil
}

// scheduleError maps a schedule error onto the route's answer.
func scheduleError(c Config, w http.ResponseWriter, err error, what string) error {
	switch {
	case errors.Is(err, moderation.ErrNameNotAllowed):
		// writeLobbyError answers it 400 with code name_not_allowed.
		return err
	case errors.Is(err, schedule.ErrNotFound):
		return httpError(http.StatusNotFound, errNoSuchPlan)
	case errors.Is(err, schedule.ErrNotHost):
		return httpError(http.StatusForbidden, errNotPlanHost)
	case errors.Is(err, schedule.ErrNameInvalid):
		return httpError(http.StatusBadRequest, errPlanName)
	case errors.Is(err, schedule.ErrTooSoon):
		return httpError(http.StatusBadRequest, errPlanTooSoon)
	case errors.Is(err, schedule.ErrTooFar):
		return httpError(http.StatusBadRequest, errPlanTooFar)
	case errors.Is(err, schedule.ErrBadLength):
		return httpError(http.StatusBadRequest, errPlanLength)
	case errors.Is(err, schedule.ErrBadPlayers):
		return httpError(http.StatusBadRequest, errPlanPlayers)
	case errors.Is(err, schedule.ErrBadZone):
		return httpError(http.StatusBadRequest, errPlanZone)
	case errors.Is(err, schedule.ErrBadSetup):
		return httpError(http.StatusBadRequest, errPlanSetup)
	case errors.Is(err, schedule.ErrTooManyPlans):
		return httpError(http.StatusConflict, errTooManyPlans)
	case errors.Is(err, schedule.ErrCalendarFull):
		return httpError(http.StatusConflict, errCalendarFull)
	case errors.Is(err, schedule.ErrRateLimited):
		w.Header().Set("Retry-After", "30")
		return httpError(http.StatusTooManyRequests, errPlanRateLimited)
	case errors.Is(err, schedule.ErrTooManyMoves):
		return httpError(http.StatusConflict, errTooManyMoves)
	case errors.Is(err, schedule.ErrDoorsOpen):
		return httpError(http.StatusConflict, errDoorsOpen)
	case errors.Is(err, schedule.ErrClosed):
		return httpError(http.StatusConflict, errPlanClosed)
	case errors.Is(err, schedule.ErrIsHost):
		return httpError(http.StatusConflict, errPlanIsHost)
	case errors.Is(err, schedule.ErrRemoved):
		return httpError(http.StatusForbidden, errPlanRemoved)
	case errors.Is(err, schedule.ErrNotOnList):
		return httpError(http.StatusNotFound, errNotOnPlanList)
	case errors.Is(err, schedule.ErrNoDiscord):
		return httpError(http.StatusForbidden, errPlanNoDiscord)
	case errors.Is(err, schedule.ErrBadRepeat):
		return httpError(http.StatusBadRequest, errPlanRepeat)
	case errors.Is(err, schedule.ErrNotSeries):
		return httpError(http.StatusConflict, "this table does not repeat")
	}
	c.logger().Error(what+" failed", "err", err)
	return httpError(http.StatusInternalServerError, "something went wrong; try again")
}

// mineIn is the caller's row on rs, or nil.
func mineIn(rs []schedule.RSVP, p auth.Principal, signedIn bool) *schedule.RSVP {
	if !signedIn {
		return nil
	}
	for i := range rs {
		r := &rs[i]
		if (p.UserID != uuid.Nil && r.UserID == p.UserID.String()) || (p.DiscordID != "" && r.DiscordID == p.DiscordID) {
			return r
		}
	}
	return nil
}

func msOrZero(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// movedFrom is the view's moved_from for someone who reserved, or was
// saved a seat, at since: 0 when the plan has not moved since.
func movedFrom(p schedule.Plan, since time.Time) int64 {
	from, _ := p.MovedSince(since)
	return msOrZero(from)
}

func seatState(s schedule.State) bool {
	return s == schedule.StateSeat || s == schedule.StateHeld || s == schedule.StateSeated
}

// viewOf builds a plan's view for viewer. names is false for GET
// /scheduled, which carries counts only.
func viewOf(c Config, p schedule.Plan, rs []schedule.RSVP, viewer auth.Principal, signedIn, names bool) scheduledView {
	v := scheduledView{
		ID: p.ID, Name: p.Name, Host: p.HostName, HostZone: p.Zone,
		StartsAt: p.StartsAt.UnixMilli(), EndsAt: p.EndsAt().UnixMilli(),
		DoorsOpenAt: p.DoorsOpenAt().UnixMilli(), HeldUntil: p.GraceEndsAt().UnixMilli(),
		LengthMinutes: p.LengthMinutes, Players: p.Players, Status: string(p.Status), Options: p.Options,
	}
	isHost := signedIn && p.HostUserID == viewer.UserID.String()
	mine := mineIn(rs, viewer, signedIn)
	seated, held, seats := 0, 0, 0
	seatPos, waitPos := 0, 0
	for _, r := range rs {
		switch r.State {
		case schedule.StateSeat:
			seats++
		case schedule.StateHeld:
			held++
		case schedule.StateSeated:
			seated++
		case schedule.StateWaiting:
			v.Waitlist++
		}
		if seatState(r.State) {
			seatPos++
		} else if r.State == schedule.StateWaiting {
			waitPos++
		}
		if mine != nil && r.DiscordID == mine.DiscordID {
			you := &scheduledYou{State: string(r.State), HeldUntil: msOrZero(r.HeldUntil)}
			switch {
			case seatState(r.State):
				you.Position = seatPos
			case r.State == schedule.StateWaiting:
				you.Position = waitPos
			}
			v.You = you
		}
	}
	v.OpenSeats = c.Lobby.planOpenSeats(p, seats, held, seated)
	onList := mine != nil && mine.OnList()
	if onList && !isHost {
		v.MovedFrom = movedFrom(p, mine.At)
	}
	if isHost {
		v.IsHost = true
		left := max(0, schedule.MaxMoves-p.Moves)
		v.MovesLeft = &left
		v.DiscordEvent = c.Lobby.ScheduledEventStatus(p)
	}
	if names && (isHost || onList) {
		v.GameID = p.GameID
		v.List = []scheduledPerson{}
		for _, r := range rs {
			if !r.OnList() && !isHost {
				continue
			}
			row := scheduledPerson{
				DisplayName: r.Name, State: string(r.State), Host: r.Source == schedule.SourceHost,
				You: mine != nil && r.DiscordID == mine.DiscordID, HeldUntil: msOrZero(r.HeldUntil),
			}
			if isHost {
				row.DiscordID = r.DiscordID
			}
			if r.Source == schedule.SourceDiscord {
				row.Source = string(schedule.SourceDiscord)
			}
			v.List = append(v.List, row)
		}
	}
	return v
}

// planOpenSeats is how many of plan p's seats nobody has: none of the
// seats on its list before the doors open (seats counts the host's), and
// neither taken at its table nor held after.
func (l *Lobby) planOpenSeats(p schedule.Plan, seats, held, seated int) int {
	open := 0
	switch p.Status {
	case schedule.StatusScheduled:
		// A seat saved for a friend counts as taken (slice 9).
		open = p.Players - seats - p.Saved
	case schedule.StatusOpen:
		taken := seated
		if id, err := uuid.Parse(p.GameID); err == nil {
			if t := l.scheduleTable(id); t.Live {
				taken = t.Taken
			}
		}
		open = p.Players - taken - held
	}
	return max(0, open)
}

// planCounts is plan p's open seats and its waitlist, as its view and
// its Discord event say them.
func (l *Lobby) planCounts(p schedule.Plan, rs []schedule.RSVP) (open, waiting int) {
	seats, held, seated := 0, 0, 0
	for _, r := range rs {
		switch r.State {
		case schedule.StateSeat:
			seats++
		case schedule.StateHeld:
			held++
		case schedule.StateSeated:
			seated++
		case schedule.StateWaiting:
			waiting++
		}
	}
	return l.planOpenSeats(p, seats, held, seated), waiting
}

// answerPlan reads plan id again and answers it for p.
func answerPlan(c Config, w http.ResponseWriter, r *http.Request, p auth.Principal, id string, status int) error {
	// Every write answers through here: the Discord event follows it.
	c.Lobby.scheduleChanged()
	plan, rs, err := c.Schedule.Get(r.Context(), id)
	if err != nil {
		return scheduleError(c, w, err, "reading a scheduled table")
	}
	w.Header().Set("Cache-Control", "no-store")
	v := viewOf(c, plan, rs, p, true, true)
	v.Series = seriesOf(r.Context(), c, plan, p, true)
	fillSaved(r.Context(), c, &v, plan, p, true)
	return writeJSON(w, status, v)
}

// listScheduled is GET /scheduled.
func listScheduled(c Config, w http.ResponseWriter, r *http.Request) error {
	var p auth.Principal
	if cred, ok := auth.PrincipalFromContext(r.Context()); ok && isServerCredential(cred) &&
		r.URL.Query().Get("as_discord_id") == "" && c.Schedule != nil {
		// /c2-games: the bot lists the upcoming tables, counts only.
		p = auth.Principal{}
	} else {
		var err error
		if p, err = scheduleCaller(c, r); err != nil {
			return err
		}
	}
	all, err := c.Schedule.List(r.Context())
	if err != nil {
		return scheduleError(c, w, err, "listing scheduled tables")
	}
	out := scheduledListResponse{Plans: make([]scheduledView, 0, len(all)), MaxUpcomingPerHost: schedule.MaxUpcomingPerHost}
	var lastMade time.Time
	// Seats saved for the caller (slice 9) read as theirs.
	savedForMe := map[string]time.Time{}
	if p.UserID != uuid.Nil {
		if mine, serr := c.Schedule.SavedAtFor(r.Context(), p.UserID.String()); serr == nil {
			savedForMe = mine
		}
	}
	for _, it := range all {
		v := viewOf(c, it.Plan, it.RSVPs, p, p.UserID != uuid.Nil, false)
		if at, ok := savedForMe[it.Plan.ID]; ok && v.You == nil {
			v.You = &scheduledYou{State: stateSaved}
			v.MovedFrom = movedFrom(it.Plan, at)
		}
		out.Plans = append(out.Plans, v)
		// §2: /c2-schedule's zone defaults to the person's last plan's.
		if p.UserID != uuid.Nil && it.Plan.HostUserID == p.UserID.String() && it.Plan.CreatedAt.After(lastMade) {
			lastMade, out.LastZone = it.Plan.CreatedAt, it.Plan.Zone
		}
	}
	// Your own plans and reservations first (§11), each part by start.
	sort.SliceStable(out.Plans, func(i, j int) bool {
		a := out.Plans[i].IsHost || (out.Plans[i].You != nil && out.Plans[i].You.State != string(schedule.StateRemoved))
		b := out.Plans[j].IsHost || (out.Plans[j].You != nil && out.Plans[j].You.State != string(schedule.StateRemoved))
		return a && !b
	})
	w.Header().Set("Cache-Control", "no-store")
	return writeJSON(w, http.StatusOK, out)
}

// postScheduled is POST /scheduled. A plan is counted against the host's
// three upcoming plans and the server's fifty, and spends the create
// bucket of POST /games once every other check has passed (§12).
func postScheduled(limit *ratelimit.Limiter) lobbyHandler {
	return func(c Config, w http.ResponseWriter, r *http.Request) error {
		p, err := scheduleCaller(c, r)
		if err != nil {
			return err
		}
		var body scheduleBody
		if err := decodeJSON(w, r, &body); err != nil {
			return err
		}
		if body.StartsAt == 0 {
			return httpError(http.StatusBadRequest, errStartsAtRequired)
		}
		if strings.TrimSpace(body.Name) == "" {
			// A blank name is a surprise, as on POST /games (#2630).
			body.Name = SuggestTableName(p.Name)
		}
		friends, err := c.checkSavedFriends(r.Context(), p.UserID, body.Friends)
		if err != nil {
			return err
		}
		key := "user:" + p.UserID.String()
		plan, err := c.Schedule.Create(r.Context(), c.Lobby.scheduleNow(), p.UserID.String(), schedule.Draft{
			Name: body.Name, StartsAt: time.UnixMilli(body.StartsAt), LengthMinutes: body.LengthMinutes,
			Zone: body.Zone, Players: body.Players,
			Options: schedule.Options{
				VoiceRoom: body.VoiceRoom, LFG: body.LFG, Results: body.Results, Planechase: body.Planechase,
				Vanguard: body.Vanguard, Ranks: body.Ranks, Casual: body.Casual,
				Setup: strings.TrimSpace(body.Setup), FillBots: body.FillBots,
			},
			EveryWeeks: body.EveryWeeks,
			Friends:    friends,
		}, func() bool { return limit.Allow(key) })
		if err != nil {
			return savedError(c, w, err, "scheduling a table")
		}
		c.tellSaved(r.Context(), p.UserID, plan, friends)
		c.logger().Info("table scheduled", "plan_id", plan.ID, "user_id", p.UserID.String(),
			"players", plan.Players, "starts_at", plan.StartsAt.Format(time.RFC3339))
		return answerPlan(c, w, r, p, plan.ID, http.StatusCreated)
	}
}

// getScheduled is GET /scheduled/{id}: public by id, so a member with no
// account can open the event's link. A session, when there is one, says
// who is asking.
func getScheduled(c Config, w http.ResponseWriter, r *http.Request) error {
	if c.Schedule == nil {
		return httpError(http.StatusServiceUnavailable, errScheduleOff)
	}
	plan, rs, err := c.Schedule.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		return scheduleError(c, w, err, "reading a scheduled table")
	}
	p, ok := optionalSession(c, r)
	signedIn := ok && isSignedInPerson(p)
	w.Header().Set("Cache-Control", "no-store")
	v := viewOf(c, plan, rs, p, signedIn, true)
	v.Series = seriesOf(r.Context(), c, plan, p, signedIn)
	fillSaved(r.Context(), c, &v, plan, p, signedIn)
	return writeJSON(w, http.StatusOK, v)
}

// patchScheduled is PATCH /scheduled/{id}: the host's change before the
// doors open (§10). A new start is a move: at most three, at least 30
// minutes ahead, and it spends the create bucket.
func patchScheduled(limit *ratelimit.Limiter) lobbyHandler {
	return func(c Config, w http.ResponseWriter, r *http.Request) error {
		p, err := scheduleCaller(c, r)
		if err != nil {
			return err
		}
		var body schedulePatchBody
		if err := decodeJSON(w, r, &body); err != nil {
			return err
		}
		id := r.PathValue("id")
		patch := schedule.Patch{Name: body.Name, LengthMinutes: body.LengthMinutes, Zone: body.Zone, Players: body.Players}
		if body.StartsAt != nil {
			at := time.UnixMilli(*body.StartsAt)
			patch.StartsAt = &at
		}
		if body.options() {
			cur, _, gerr := c.Schedule.Get(r.Context(), id)
			if gerr != nil {
				return scheduleError(c, w, gerr, "reading a scheduled table")
			}
			o := cur.Options
			set := func(dst *bool, v *bool) {
				if v != nil {
					*dst = *v
				}
			}
			set(&o.VoiceRoom, body.VoiceRoom)
			set(&o.LFG, body.LFG)
			set(&o.Results, body.Results)
			set(&o.Planechase, body.Planechase)
			set(&o.Vanguard, body.Vanguard)
			set(&o.Ranks, body.Ranks)
			set(&o.Casual, body.Casual)
			set(&o.FillBots, body.FillBots)
			if body.Setup != nil {
				o.Setup = strings.TrimSpace(*body.Setup)
			}
			patch.Options = &o
		}
		key := callerKey(r)
		plan, _, moved, err := c.Schedule.Update(r.Context(), c.Lobby.scheduleNow(), id, p.UserID.String(), patch,
			func() bool { return limit.Allow(key) })
		if err != nil {
			return scheduleError(c, w, err, "changing a scheduled table")
		}
		if moved {
			c.logger().Info("scheduled table moved", "plan_id", plan.ID, "moves", plan.Moves,
				"starts_at", plan.StartsAt.Format(time.RFC3339))
		}
		return answerPlan(c, w, r, p, plan.ID, http.StatusOK)
	}
}

// deleteScheduled is DELETE /scheduled/{id}: the host, or an admin, who
// can cancel any plan (§12); an admin's cancel of someone else's plan is
// a #mod-log line. After the doors open it is a table, closed as one.
func deleteScheduled(c Config, w http.ResponseWriter, r *http.Request) error {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	if c.Schedule == nil {
		return httpError(http.StatusServiceUnavailable, errScheduleOff)
	}
	admin := c.isAdmin(p)
	if d := strings.TrimSpace(r.URL.Query().Get("as_discord_id")); d != "" && isServerCredential(p) {
		// /c2-schedule cancel: the bot acts as the member, who cancels
		// only their own plans.
		acting, aerr := actingFor(c, r, d)
		if aerr != nil {
			return aerr
		}
		p, admin = acting, false
	}
	if !admin && !isSignedInPerson(p) {
		return httpError(http.StatusForbidden, errScheduleNeedAccount)
	}
	actor := ""
	if p.UserID != uuid.Nil {
		actor = p.UserID.String()
	}
	plan, _, err := c.Schedule.Cancel(r.Context(), c.Lobby.scheduleNow(), r.PathValue("id"), actor, admin)
	if err != nil {
		return scheduleError(c, w, err, "cancelling a scheduled table")
	}
	// One occurrence of a series is cancelled; the series goes on.
	c.Lobby.nextOccurrence(r.Context(), c, plan)
	if plan.HostUserID != actor {
		logAdminAction(c.Log, "DELETE /scheduled/{id}", p, "plan_id", plan.ID)
		if c.ModLog != nil {
			c.ModLog.ScheduledCancelled(p, plan.Name)
		}
	}
	c.logger().Info("scheduled table cancelled", "plan_id", plan.ID)
	return answerPlan(c, w, r, p, plan.ID, http.StatusOK)
}

// putScheduledRSVP is PUT /scheduled/{id}/rsvp: Reserve a seat (§3). A
// person the host removed, or has blocked (ADR 0213 §3), is refused with
// the one answer that says neither.
func putScheduledRSVP(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	plan, _, err := c.Schedule.Get(r.Context(), id)
	if err != nil {
		return scheduleError(c, w, err, "reading a scheduled table")
	}
	me := p.UserID.String()
	if c.Social != nil && plan.HostUserID != me {
		blocked, berr := c.Social.IsBlocking(r.Context(), plan.HostUserID, me)
		if berr != nil {
			return scheduleError(c, w, berr, "checking a host's blocks")
		}
		if blocked {
			return httpError(http.StatusForbidden, errPlanRemoved)
		}
	}
	plan, _, err = c.Schedule.Reserve(r.Context(), c.Lobby.scheduleNow(), id, me)
	if err != nil {
		return scheduleError(c, w, err, "reserving a seat")
	}
	c.Lobby.clearSiteLeave(plan.ID, p.DiscordID)
	if plan.Status == schedule.StatusOpen {
		// A free seat at the open table can be held for them at once.
		c.Lobby.advancePlanNow(r.Context(), c, plan.ID)
	}
	return answerPlan(c, w, r, p, plan.ID, http.StatusOK)
}

// deleteScheduledRSVP is DELETE /scheduled/{id}/rsvp: Leave. After the
// doors open, a hold released this way passes down the waitlist at once.
func deleteScheduledRSVP(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	plan, _, gone, err := c.Schedule.Leave(r.Context(), c.Lobby.scheduleNow(), r.PathValue("id"), p.UserID.String())
	if err != nil {
		return scheduleError(c, w, err, "leaving a scheduled table")
	}
	// The Interested reconcile must not put them back (scheduled_discord.go).
	c.Lobby.noteSiteLeave(plan.ID, gone.DiscordID)
	if plan.Status == schedule.StatusOpen {
		c.Lobby.advancePlanNow(r.Context(), c, plan.ID)
	}
	return answerPlan(c, w, r, p, plan.ID, http.StatusOK)
}

// removeScheduledRSVP is DELETE /scheduled/{id}/rsvps/{discord_id}: the
// host removes a reservation from this occurrence (§3). That person
// cannot reserve it again.
func removeScheduledRSVP(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	plan, _, _, err := c.Schedule.Remove(r.Context(), c.Lobby.scheduleNow(), r.PathValue("id"), p.UserID.String(),
		strings.TrimSpace(r.PathValue("discord_id")))
	if err != nil {
		return scheduleError(c, w, err, "removing a reservation")
	}
	if plan.Status == schedule.StatusOpen {
		c.Lobby.advancePlanNow(r.Context(), c, plan.ID)
	}
	return answerPlan(c, w, r, p, plan.ID, http.StatusOK)
}

// claimScheduledSeat is POST /scheduled/{id}/claim: Take your seat (§3).
// The seat held for the caller is theirs with no invite token; the
// answer is the seat's session, as POST /games/{id}/join's is.
func claimScheduledSeat(c Config, w http.ResponseWriter, r *http.Request) error {
	p, err := scheduleCaller(c, r)
	if err != nil {
		return err
	}
	plan, _, err := c.Schedule.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		return scheduleError(c, w, err, "reading a scheduled table")
	}
	switch plan.Status {
	case schedule.StatusScheduled:
		return httpError(http.StatusConflict, errNoDoorsYet)
	case schedule.StatusCancelled, schedule.StatusMissed:
		return httpError(http.StatusConflict, errPlanClosed)
	}
	gameID, err := uuid.Parse(plan.GameID)
	if err != nil {
		return httpError(http.StatusConflict, errPlanClosed)
	}
	// As a join: a newcomer is turned away at the connection cap before
	// a seat is taken that its socket would then be refused (ADR 0148).
	if c.Lobby.ConnectionsFull() {
		return capacity.ErrServerFull
	}
	identity := principalIdentity(p)
	name := ""
	if !identity.Populated() {
		name = p.Name
	}
	meta, playerID, err := c.Lobby.ClaimHeldSeat(gameID, name, identity, p.UserID)
	if err != nil {
		return err
	}
	c.Lobby.advancePlanNow(context.WithoutCancel(r.Context()), c, plan.ID)
	sp := withIdentity(auth.Principal{
		Role:     auth.RolePlayer,
		UserID:   p.UserID,
		GameID:   meta.ID,
		PlayerID: playerID,
		Name:     name,
	}, identity)
	tok, issued, err := issueFor(r.Context(), c, sp, &p)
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
		PlayerID:  playerID,
	})
}
