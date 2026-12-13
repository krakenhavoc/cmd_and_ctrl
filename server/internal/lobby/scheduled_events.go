package lobby

// scheduled_events.go is ADR 0215 §4 (slice 4 of #3321): each scheduled
// table is mirrored as an EXTERNAL Discord Scheduled Event in the
// community server, so the server's members see it in their event list.
//
// It is the third reconciler after voice (ADR 0159) and #lfg (ADR 0161),
// with their shape. A pass reads what every plan wants of its event and
// compares it with what was last sent; only a difference costs a call.
// The routes and the scheduler's minute tick wake it (scheduleChanged),
// and it runs on its own every eventSweepEvery. Every eventFullEvery,
// and at boot, the pass also lists the guild's events:
//
//   - an event of ours that someone edited in Discord is put back: the
//     site is the source of truth (a call the ADR makes);
//   - an event deleted or cancelled in Discord cancels a plan still
//     waiting for its doors, with a #mod-log line;
//   - an event the bot made that no plan or table claims is cancelled
//     (completed, if it has begun). That covers a restart, a plan swept
//     or deleted with its host's account, and a games row deleted.
//     Events the bot did not make are never touched.
//
// The event id is kept on the plan (scheduled_tables.discord_event_id)
// and copied to its table at doors-open (games.discord_event_id), so a
// game's end completes the event even after the plan is swept.
//
// Failures never touch the plan. A 403 (the bot's role lacks Create
// Events) marks the plan's event unavailable, logged once, and is tried
// again only on the full pass. A 429 waits. Anything transient is tried
// again on the next pass, and shows "unavailable" to the host after
// eventMaxAttempts in a row. Description edits are coalesced to one per
// event per eventEditEvery.
//
// Locking is the #lfg manager's: the worker never holds l.mu across a
// Discord call, and m.mu (the host-facing status) is never held while
// calling into the lobby.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/discord"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

// The ADR's numbers (§4, §5). Constants, not settings.
const (
	// eventEditEvery coalesces an event's edits to one per 30 seconds.
	eventEditEvery = 30 * time.Second
	// eventSweepEvery is how often the worker reads the plans again
	// without being woken.
	eventSweepEvery = 30 * time.Second
	// eventFullEvery is how often a pass lists the guild's events.
	eventFullEvery = 5 * time.Minute
	// eventMaxAttempts is how many transient failures in a row an event
	// tolerates before the host sees "unavailable".
	eventMaxAttempts = 3
	// eventCallTimeout bounds one Discord call.
	eventCallTimeout = 10 * time.Second
	// eventMaxRetryWait caps a 429's wait.
	eventMaxRetryWait = time.Minute
	// eventCreateLead is the least time before the start an event is
	// still made: Discord refuses a start in the past.
	eventCreateLead = time.Minute
)

// The host-facing status of a plan's event (GET /scheduled/{id}).
const (
	EventStatusPending     = "pending"
	EventStatusPosted      = "posted"
	EventStatusUnavailable = "unavailable"
)

// eventsAPI is the Discord half the manager uses: discord.Events, or a
// fake in tests.
type eventsAPI interface {
	Create(ctx context.Context, client *http.Client, s discord.EventSpec) (string, error)
	Modify(ctx context.Context, client *http.Client, id string, s discord.EventSpec, keepStart bool) error
	SetStatus(ctx context.Context, client *http.Client, id string, status discord.EventStatus) error
	Get(ctx context.Context, client *http.Client, id string) (discord.Event, error)
	List(ctx context.Context, client *http.Client) ([]discord.Event, error)
	Users(ctx context.Context, client *http.Client, id, after string) ([]string, error)
	BotUserID(ctx context.Context, client *http.Client) (string, error)
}

// eventPlans is the schedule store's part the manager uses.
type eventPlans interface {
	ForEvents(ctx context.Context) ([]schedule.Listing, error)
	SetEventID(ctx context.Context, id, eventID string) error
	SetGameEventID(ctx context.Context, gameID, eventID string) error
	GameEventIDs(ctx context.Context) (map[string]string, error)
	Cancel(ctx context.Context, now time.Time, id, actor string, admin bool) (schedule.Plan, []schedule.RSVP, error)
	SyncInterested(ctx context.Context, now time.Time, id string, interested []string,
		skip func(string) bool, blocked func(string) bool) (int, int, error)
}

// eventState is the manager's own record of one plan's event. Worker
// only.
type eventState struct {
	// sent is the event as last sent or seen; nil when not known, which
	// forces one edit.
	sent *discord.EventSpec
	// gameCopied is set once the id was copied to the plan's table.
	gameCopied bool
	lastEdit   time.Time
	editDue    time.Time
	attempts   int
	// forbidden is a 403: tried again only on the full pass.
	forbidden bool
	// openSynced is set once the Interested list was read at doors-open.
	openSynced bool
}

// ScheduledEventManager mirrors scheduled tables as Discord events.
// Construct it with NewScheduledEventManager, attach it with
// Lobby.SetScheduledEventManager, and Start it after RestoreFromDisk.
type ScheduledEventManager struct {
	api    eventsAPI
	client *http.Client
	log    *slog.Logger
	now    func() time.Time
	// base is the public origin the scheduled table's page is on.
	base   string
	plans  eventPlans
	modLog *ModLog
	lobby  *Lobby
	// interested is whether Interested on the event reserves a seat
	// (slice 5): the description's instructions say so, and the full
	// pass reads each event's Interested list, only then.
	interested bool
	// blocks is the social store, for the host's personal blocks; nil
	// for none.
	blocks blockChecker

	// Worker only.
	states          map[string]*eventState
	botID           string
	lastFull        time.Time
	forbiddenLogged bool

	mu     sync.Mutex
	status map[string]string
	// forceFull makes the next pass list the guild's events (recheck).
	forceFull bool
	kick      chan struct{}
}

// NewScheduledEventManager builds the mirror over the configured event
// calls. base is the public origin; plans is the schedule store; modLog
// may be nil.
func NewScheduledEventManager(e discord.Events, plans *schedule.Store, base string, modLog *ModLog, log *slog.Logger) *ScheduledEventManager {
	m := newScheduledEventManager(e, &http.Client{Timeout: eventCallTimeout}, plans, base, modLog, log, time.Now)
	// The bot reads the same switch and forwards Interested (slice 5).
	m.interested = true
	return m
}

// SetBlocks gives the mirror the social store, so an Interested from
// someone the host has blocked is refused silently (ADR 0213 §3). Call
// before Start.
func (m *ScheduledEventManager) SetBlocks(b blockChecker) { m.blocks = b }

// recheck makes the next pass list the guild's events, and wakes it.
func (m *ScheduledEventManager) recheck() {
	m.mu.Lock()
	m.forceFull = true
	m.mu.Unlock()
	m.wake()
}

func newScheduledEventManager(api eventsAPI, client *http.Client, plans eventPlans, base string, modLog *ModLog,
	log *slog.Logger, now func() time.Time) *ScheduledEventManager {
	if log == nil {
		log = slog.Default()
	}
	return &ScheduledEventManager{
		api: api, client: client, log: log, now: now, base: strings.TrimRight(base, "/"),
		plans: plans, modLog: modLog,
		states: map[string]*eventState{},
		status: map[string]string{},
		kick:   make(chan struct{}, 1),
	}
}

// SetScheduledEventManager attaches the mirror. Call before Start.
func (l *Lobby) SetScheduledEventManager(m *ScheduledEventManager) {
	m.lobby = l
	l.mu.Lock()
	defer l.mu.Unlock()
	l.schedEvents = m
}

// ScheduledEventsEnabled reports whether scheduled tables are mirrored
// as Discord events on this server (GET /community).
func (l *Lobby) ScheduledEventsEnabled() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.schedEvents != nil
}

// scheduleChanged wakes the mirror after a plan changed. Never blocks.
func (l *Lobby) scheduleChanged() {
	l.mu.Lock()
	m := l.schedEvents
	l.mu.Unlock()
	if m != nil {
		m.wake()
	}
}

// ScheduledEventStatus is plan p's event status for its host, "" when
// the mirror is off or p is past needing one.
func (l *Lobby) ScheduledEventStatus(p schedule.Plan) string {
	l.mu.Lock()
	m := l.schedEvents
	l.mu.Unlock()
	if m == nil {
		return ""
	}
	switch p.Status {
	case schedule.StatusScheduled, schedule.StatusOpen:
	default:
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.status[p.ID]; ok {
		return s
	}
	if p.DiscordEventID != "" {
		return EventStatusPosted
	}
	return EventStatusPending
}

// eventTableOver reports whether table id is gone, archived or ended:
// its event is over.
func (l *Lobby) eventTableOver(id uuid.UUID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.games[id]
	if !ok || e.room == nil {
		return true
	}
	return e.meta.Archived() || e.room.Game.CurrentState() == game.StateEnded
}

func (m *ScheduledEventManager) wake() {
	select {
	case m.kick <- struct{}{}:
	default:
	}
}

func (m *ScheduledEventManager) setStatus(id, s string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s == "" {
		delete(m.status, id)
		return
	}
	m.status[id] = s
}

func (m *ScheduledEventManager) state(id string) *eventState {
	st, ok := m.states[id]
	if !ok {
		st = &eventState{}
		m.states[id] = st
	}
	return st
}

func (m *ScheduledEventManager) call(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, eventCallTimeout)
}

// Start runs the boot pass, which lists the guild's events, and then the
// worker until ctx ends.
func (m *ScheduledEventManager) Start(ctx context.Context) {
	go func() {
		m.Pass(ctx)
		t := time.NewTicker(eventSweepEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-m.kick:
				m.Pass(ctx)
			case <-t.C:
				m.Pass(ctx)
			}
		}
	}()
}

// Pass reconciles every plan's event once; every eventFullEvery (and the
// first time) it lists the guild's events too. Worker only; exported for
// tests.
func (m *ScheduledEventManager) Pass(ctx context.Context) {
	now := m.now()
	m.mu.Lock()
	forced := m.forceFull
	m.forceFull = false
	m.mu.Unlock()
	full := forced || m.lastFull.IsZero() || !now.Before(m.lastFull.Add(eventFullEvery))
	plans, err := m.plans.ForEvents(ctx)
	if err != nil {
		m.log.Error("scheduled events: reading the plans failed", "err", err)
		return
	}
	var guild map[string]discord.Event
	if full {
		guild = m.listGuild(ctx)
		m.lastFull = now
	}
	claimed := map[string]bool{}
	planGames := map[string]bool{}
	seen := map[string]bool{}
	for _, it := range plans {
		seen[it.Plan.ID] = true
		if it.Plan.GameID != "" {
			planGames[it.Plan.GameID] = true
		}
		if ctx.Err() != nil {
			return
		}
		m.reconcilePlan(ctx, it, guild, full, now, claimed)
	}
	for id := range m.states {
		if !seen[id] {
			delete(m.states, id)
			m.setStatus(id, "")
		}
	}
	if games, err := m.plans.GameEventIDs(ctx); err != nil {
		m.log.Error("scheduled events: reading the tables' events failed", "err", err)
		// Without the tables' claims an orphan cannot be told apart.
		guild = nil
	} else {
		for g, ev := range games {
			claimed[ev] = true
			if !planGames[g] {
				m.reconcileTable(ctx, g, ev, guild)
			}
		}
	}
	if guild != nil && m.botID != "" {
		m.cancelOrphans(ctx, guild, claimed)
	}
}

// listGuild lists the guild's events, by id; nil when the list failed.
// It learns the bot's own id the first time.
func (m *ScheduledEventManager) listGuild(ctx context.Context) map[string]discord.Event {
	if m.botID == "" {
		cctx, cancel := m.call(ctx)
		id, err := m.api.BotUserID(cctx, m.client)
		cancel()
		if err != nil {
			m.log.Warn("scheduled events: reading the bot's own id failed; orphaned events wait for the next pass", "err", err)
		}
		m.botID = id
	}
	cctx, cancel := m.call(ctx)
	evs, err := m.api.List(cctx, m.client)
	cancel()
	if err != nil {
		if errors.Is(err, discord.ErrEventsForbidden) {
			m.logForbidden(err)
		} else {
			m.log.Warn("scheduled events: listing the server's events failed", "err", err)
		}
		return nil
	}
	out := make(map[string]discord.Event, len(evs))
	for _, e := range evs {
		out[e.ID] = e
	}
	return out
}

func (m *ScheduledEventManager) logForbidden(err error) {
	if m.forbiddenLogged {
		return
	}
	m.forbiddenLogged = true
	m.log.Warn("scheduled events unavailable: turn on Create Events for the bot's role in the community server",
		"var", discord.ScheduledEventsEnv, "err", err)
}

// eventWant is what a plan wants of its event.
type eventWant int

const (
	wantLive eventWant = iota
	wantCancelled
	wantCompleted
)

// want is what plan p wants of its event at now (ADR 0215 §4's table).
func (m *ScheduledEventManager) want(p schedule.Plan, now time.Time) eventWant {
	switch p.Status {
	case schedule.StatusScheduled:
		return wantLive
	case schedule.StatusOpen, schedule.StatusSettled:
		id, err := uuid.Parse(p.GameID)
		if err == nil && !m.lobby.eventTableOver(id) {
			return wantLive
		}
		if now.Before(p.StartsAt) {
			// Archived before the start.
			return wantCancelled
		}
		return wantCompleted
	}
	// Cancelled or missed.
	return wantCancelled
}

// spec is what plan p's event says.
func (m *ScheduledEventManager) spec(p schedule.Plan, rs []schedule.RSVP) discord.EventSpec {
	return discord.EventSpec{
		Name:        p.Name,
		Description: m.description(p, rs),
		Location:    m.pageURL(p.ID),
		Start:       p.StartsAt,
		End:         p.EndsAt(),
	}
}

func (m *ScheduledEventManager) pageURL(id string) string {
	return m.base + "/#/scheduled/" + id
}

// description is the event's text (§4), written by the server with no
// free text from the host.
func (m *ScheduledEventManager) description(p schedule.Plan, rs []schedule.RSVP) string {
	others := max(0, p.Players-1)
	open, waiting := m.lobby.planCounts(p, rs)
	var b strings.Builder
	fmt.Fprintf(&b, "Commander · %d players", p.Players)
	if host := strings.TrimSpace(p.HostName); host != "" {
		fmt.Fprintf(&b, " · hosted by %s", host)
	}
	fmt.Fprintf(&b, "\nSeats: %d of %d open", min(open, others), others)
	if waiting > 0 {
		fmt.Fprintf(&b, " · %d on the waitlist", waiting)
	}
	how := "Reserve a seat at the link below."
	if m.interested {
		how = "Click Interested to reserve a seat."
	}
	seats := fmt.Sprintf("The first %d get seats", others)
	if others == 1 {
		seats = "The first gets the seat"
	}
	fmt.Fprintf(&b, "\n%s %s and the rest join the waitlist in order. Seats are held until %d minutes after the start.",
		how, seats, int(schedule.HoldGrace/time.Minute))
	b.WriteString("\n" + m.pageURL(p.ID))
	return b.String()
}

// reconcilePlan closes the gap between what plan it wants and its event.
func (m *ScheduledEventManager) reconcilePlan(ctx context.Context, it schedule.Listing, guild map[string]discord.Event,
	full bool, now time.Time, claimed map[string]bool) {
	p := it.Plan
	st := m.state(p.ID)
	ev := p.DiscordEventID
	want := m.want(p, now)
	if want != wantLive {
		if ev == "" {
			m.setStatus(p.ID, "")
			return
		}
		claimed[ev] = true
		status := discord.EventCompleted
		if want == wantCancelled {
			status = discord.EventCanceled
		}
		cctx, cancel := m.call(ctx)
		err := m.api.SetStatus(cctx, m.client, ev, status)
		cancel()
		if err != nil {
			m.failed(p.ID, st, "end", err)
			return
		}
		m.forget(ctx, p)
		m.setStatus(p.ID, "")
		return
	}

	spec := m.spec(p, it.RSVPs)
	if ev == "" {
		if p.Status != schedule.StatusScheduled || !now.Add(eventCreateLead).Before(p.StartsAt) {
			// Too late to announce: the doors have opened, or are about
			// to. The table is a table; its #lfg post is its announcement.
			m.setStatus(p.ID, "")
			return
		}
		if st.forbidden && !full {
			return
		}
		cctx, cancel := m.call(ctx)
		id, err := m.api.Create(cctx, m.client, spec)
		cancel()
		if err != nil {
			m.failed(p.ID, st, "create", err)
			return
		}
		claimed[id] = true
		if err := m.plans.SetEventID(ctx, p.ID, id); err != nil {
			// The event is an orphan now; the next full pass cancels it,
			// and the pass after makes it again.
			m.log.Error("scheduled events: recording a plan's event failed", "plan_id", p.ID, "err", err)
			return
		}
		st.sent, st.lastEdit, st.attempts, st.forbidden = &spec, now, 0, false
		m.setStatus(p.ID, EventStatusPosted)
		m.log.Info("scheduled event created", "plan_id", p.ID)
		return
	}
	claimed[ev] = true

	// The event moves to the table at doors-open (§4).
	if p.GameID != "" && !st.gameCopied {
		if err := m.plans.SetGameEventID(ctx, p.GameID, ev); err != nil {
			m.log.Error("scheduled events: copying the event to its table failed", "plan_id", p.ID, "err", err)
		} else {
			st.gameCopied = true
		}
	}

	if guild != nil {
		actual, ok := guild[ev]
		if !ok || !actual.Status.Live() {
			m.endedInDiscord(ctx, p, ev, actual, ok, now)
			return
		}
		if m.interested && (p.Status == schedule.StatusScheduled || !st.openSynced) {
			// §5: every 5 minutes for an upcoming event, and once at
			// doors-open. The counts may change, so the spec is read again.
			if m.syncInterested(ctx, p, ev, now) {
				st.openSynced = p.Status == schedule.StatusOpen
				if fresh := m.refetch(ctx, p.ID); fresh != nil {
					spec = m.spec(fresh.Plan, fresh.RSVPs)
				}
			}
		}
		if actual.Matches(spec) {
			st.sent = &spec
		} else {
			// Edited in Discord, or never seen: put it back.
			st.sent = nil
		}
	}
	if st.sent != nil && *st.sent == spec {
		st.attempts = 0
		m.setStatus(p.ID, EventStatusPosted)
		return
	}
	if st.forbidden && !full {
		return
	}
	if wait := st.lastEdit.Add(eventEditEvery).Sub(now); wait > 0 {
		if st.editDue.IsZero() || !st.editDue.After(now) {
			st.editDue = now.Add(wait)
			time.AfterFunc(wait, m.wake)
		}
		return
	}
	keepStart := !now.Before(p.StartsAt)
	cctx, cancel := m.call(ctx)
	err := m.api.Modify(cctx, m.client, ev, spec, keepStart)
	cancel()
	switch {
	case errors.Is(err, discord.ErrEventGone):
		m.endedInDiscord(ctx, p, ev, discord.Event{}, false, now)
		return
	case errors.Is(err, discord.ErrEventFinished):
		m.forget(ctx, p)
		m.setStatus(p.ID, "")
		return
	case err != nil:
		m.failed(p.ID, st, "edit", err)
		return
	}
	st.sent, st.lastEdit, st.editDue, st.attempts, st.forbidden = &spec, now, time.Time{}, 0, false
	m.setStatus(p.ID, EventStatusPosted)
}

// syncInterested reads event ev's Interested list, page by page, and
// reconciles plan p's list with it. It answers whether it read the list.
func (m *ScheduledEventManager) syncInterested(ctx context.Context, p schedule.Plan, ev string, now time.Time) bool {
	var ids []string
	after := ""
	for {
		cctx, cancel := m.call(ctx)
		page, err := m.api.Users(cctx, m.client, ev, after)
		cancel()
		if err != nil {
			m.log.Warn("scheduled events: reading an event's Interested list failed", "plan_id", p.ID, "err", err)
			return false
		}
		ids = append(ids, page...)
		if len(page) < 100 {
			break
		}
		after = page[len(page)-1]
	}
	blocked := hostBlocks(ctx, m.blocks, p)
	skip := func(d string) bool { return m.lobby.leftOnSite(p.ID, d) }
	added, left, err := m.plans.SyncInterested(ctx, now, p.ID, ids, skip, blocked)
	if err != nil {
		m.log.Error("scheduled events: reconciling the Interested list failed", "plan_id", p.ID, "err", err)
		return false
	}
	if added+left > 0 {
		m.log.Info("scheduled events: Interested reconciled", "plan_id", p.ID, "added", added, "left", left)
	}
	return true
}

// refetch reads plan id and its list again, nil when it is gone.
func (m *ScheduledEventManager) refetch(ctx context.Context, id string) *schedule.Listing {
	all, err := m.plans.ForEvents(ctx)
	if err != nil {
		return nil
	}
	for i := range all {
		if all[i].Plan.ID == id {
			return &all[i]
		}
	}
	return nil
}

// endedInDiscord is plan p's event gone from the guild's list, or no
// longer live in it. A plan still waiting for its doors is cancelled:
// a moderator deleted or cancelled its event (§4). Any other plan just
// lets go of the event, which Discord ended on time.
func (m *ScheduledEventManager) endedInDiscord(ctx context.Context, p schedule.Plan, ev string, actual discord.Event,
	listed bool, now time.Time) {
	if !listed {
		// Not in the list: make sure before acting on it.
		cctx, cancel := m.call(ctx)
		got, err := m.api.Get(cctx, m.client, ev)
		cancel()
		switch {
		case errors.Is(err, discord.ErrEventGone):
		case err != nil:
			m.log.Warn("scheduled events: checking a missing event failed", "plan_id", p.ID, "err", err)
			return
		case got.Status.Live():
			return
		default:
			actual = got
		}
	}
	m.forget(ctx, p)
	m.setStatus(p.ID, "")
	if p.Status != schedule.StatusScheduled || !now.Before(p.StartsAt) || actual.Status == discord.EventCompleted {
		return
	}
	if _, _, err := m.plans.Cancel(ctx, now, p.ID, "", true); err != nil {
		m.log.Error("scheduled events: cancelling a plan whose event was deleted in Discord failed", "plan_id", p.ID, "err", err)
		return
	}
	m.log.Info("scheduled table cancelled in Discord", "plan_id", p.ID)
	m.modLog.ScheduledCancelledInDiscord(p.Name)
}

// forget clears plan p's event id, and its table's.
func (m *ScheduledEventManager) forget(ctx context.Context, p schedule.Plan) {
	if err := m.plans.SetEventID(ctx, p.ID, ""); err != nil {
		m.log.Error("scheduled events: clearing a plan's event failed", "plan_id", p.ID, "err", err)
	}
	if p.GameID != "" {
		if err := m.plans.SetGameEventID(ctx, p.GameID, ""); err != nil {
			m.log.Error("scheduled events: clearing a table's event failed", "game_id", p.GameID, "err", err)
		}
	}
	delete(m.states, p.ID)
}

// reconcileTable keeps the event of a table whose plan is swept: it is
// completed when the game ends, and let go once Discord ended it.
func (m *ScheduledEventManager) reconcileTable(ctx context.Context, gameID, ev string, guild map[string]discord.Event) {
	id, err := uuid.Parse(gameID)
	over := err != nil || m.lobby.eventTableOver(id)
	if guild != nil {
		if actual, ok := guild[ev]; !ok || !actual.Status.Live() {
			over = true
		}
	}
	if !over {
		return
	}
	cctx, cancel := m.call(ctx)
	err = m.api.SetStatus(cctx, m.client, ev, discord.EventCompleted)
	cancel()
	if err != nil {
		m.log.Warn("scheduled events: completing a table's event failed", "game_id", gameID, "err", err)
		return
	}
	if err := m.plans.SetGameEventID(ctx, gameID, ""); err != nil {
		m.log.Error("scheduled events: clearing a table's event failed", "game_id", gameID, "err", err)
	}
}

// cancelOrphans ends every live event the bot made that nothing claims.
func (m *ScheduledEventManager) cancelOrphans(ctx context.Context, guild map[string]discord.Event, claimed map[string]bool) {
	for id, e := range guild {
		if e.CreatorID != m.botID || !e.Status.Live() || claimed[id] {
			continue
		}
		status := discord.EventCanceled
		if e.Status == discord.EventActive {
			status = discord.EventCompleted
		}
		cctx, cancel := m.call(ctx)
		err := m.api.SetStatus(cctx, m.client, id, status)
		cancel()
		if err != nil {
			m.log.Warn("scheduled events: ending an orphaned event failed; it is tried again on the next full pass", "err", err)
			continue
		}
		m.log.Info("scheduled events: ended an event no plan or table claims", "event_status", int(status))
	}
}

// failed records a failed call. The plan is never affected.
func (m *ScheduledEventManager) failed(planID string, st *eventState, step string, err error) {
	if errors.Is(err, discord.ErrEventsForbidden) {
		st.forbidden = true
		m.logForbidden(err)
		m.setStatus(planID, EventStatusUnavailable)
		return
	}
	st.attempts++
	var rl *discord.RateLimitError
	if errors.As(err, &rl) {
		time.AfterFunc(min(rl.RetryAfter, eventMaxRetryWait), m.wake)
	}
	if discord.Transient(err) && st.attempts < eventMaxAttempts {
		m.log.Info("scheduled event call failed; trying again", "plan_id", planID, "step", step, "err", err)
		return
	}
	m.log.Warn("scheduled event unavailable", "plan_id", planID, "step", step, "attempts", st.attempts, "err", err)
	m.setStatus(planID, EventStatusUnavailable)
}
