package aiseat

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// SeatSpec is one bot seat to run: which seat, at what tier, with
// which deck. The lobby builds these from its own seat list and hands
// them to StartBots; keeping the type here rather than in lobby is
// what lets aiseat stay the lower layer, imported by the lobby and
// importing nothing of it.
type SeatSpec struct {
	PlayerID uuid.UUID
	Tier     string
	// Deck is the curated-deck ID the seat was added with, empty when
	// the caller pasted a raw decklist instead. It is carried for the
	// model tiers: the static, prompt-cached half of their prompt is
	// this deck's list and plan, and a PolicyFactory resolves the ID
	// to that profile. A seat with no deck ID still plays — the model
	// simply sees the board and the move list without its own
	// decklist in front of it.
	Deck string
	// FirstTurnTo, when set, is the seat this bot hands the first turn
	// to if it wins the opening roll (ADR 0125 §5.2). Only the practice
	// route sets it, to the human's seat, so the tutorial follows the
	// player's own first turn. Nil — every other table — leaves the
	// choice to the tier, as ADR 0121 §4 has it. See first_turn.go.
	FirstTurnTo *int
	// GameID is the table the seat plays at. The Manager fills it in
	// from the room before it asks the factory for a policy; a caller
	// building a SeatSpec leaves it zero.
	GameID uuid.UUID
	// KeyOwner, when set, is the signed-in person whose own model key
	// this seat runs on (ADR 0182): the person who added it. Only a
	// model tier reads it. KeyModel is the model id the seat asks for,
	// empty for the key's own default.
	KeyOwner uuid.UUID
	KeyModel string
}

// Manager owns the runners for every bot seat on the server: one
// StartBots per game (from Lobby.Start, and from the lobby's restore
// path after a deploy) and one StopBots per game (from Lobby.Delete
// and from shutdown). Satisfies lobby.BotHost. Added in S31 sub-PR 4.
//
// A runner does not need stopping when the game ENDS — it watches the
// room and exits on its own the moment the state leaves StateActive,
// which the final commit wakes it for. An admin's undo past the end
// (ADR 0057) brings the game back without them, and the lobby calls
// StartBots again (lobby/reopen.go). StopBots exists for the two
// cases the game never reaches an ending: the game is deleted, and
// the process is going away.
type Manager struct {
	bc  Broadcaster
	log *slog.Logger
	// cfg overrides the per-tier pacing when non-zero. Production
	// leaves it zero and takes ConfigFor(tier); tests set MinThink 0
	// so a whole game runs in milliseconds.
	cfg *Config
	// factory builds the seat policies and is the authority on which
	// tiers this server can play. Nil means builtinFactory: `random`
	// and nothing else. main.go injects aiseat/tiers' factory, which
	// aiseat cannot construct itself without an import cycle — see
	// PolicyFactory.
	factory PolicyFactory

	// decisionLog, when set, opens one decision log per game and
	// installs it as every bot seat's observer. Nil is off, which is
	// the default and what production runs unless an operator asked
	// for it — see aiseat/decisionlog for why.
	decisionLog DecisionLogger

	mu    sync.Mutex
	games map[uuid.UUID]*botGame
	// standIns are the runners playing a person's seat while they are
	// away (ADR 0177 §4), one per seat, each with its own context so
	// one can stop without the table's other bots. Kept apart from
	// games because StartBots replaces that set whole.
	standIns map[standInKey]*botGame
}

type standInKey struct{ game, seat uuid.UUID }

type botGame struct {
	game    uuid.UUID
	cancel  context.CancelFunc
	runners []*Runner
	// dlog is this game's decision log, nil when logging is off. It
	// is closed exactly once: by StopBots, or by the watcher
	// goroutine when every runner has exited on its own (a game that
	// simply ENDS is never stopped — the runners see the state leave
	// StateActive and return), or when a second StartBots replaces
	// this set.
	dlog     GameDecisionLog
	finished sync.Once
}

// finish is everything that happens once, when a game's bots are
// done: the spend record, and the decision log's close.
//
// Both belong to the same moment and therefore to the same
// sync.Once. The spend record is #735's measurement — ONE per game,
// read off the runners after every seat has exited, so the numbers
// are final rather than a snapshot of a table still playing — and it
// has to be written into the decision log BEFORE the log is closed,
// which is the whole reason the two are not separate methods anybody
// could call in the wrong order.
//
// Called with no locks held: it logs, and it closes a file.
func (b *botGame) finish(log *slog.Logger) {
	b.finished.Do(func() {
		gs := SpendOfRunners(b.game, b.runners)
		if len(gs.Seats) > 0 {
			// The game's admin summary line. Emitted for every bot
			// table, including the ones that spent nothing: "this
			// table cost nothing" is a measurement too, and a line
			// that only appears when there is a bill is a line
			// nobody can tell from a line that failed to be written.
			log.Info("bot model spend for the game", gs.LogAttrs()...)
		}
		if b.dlog == nil {
			return
		}
		// The decision log's own copy, structured, for a tool. An
		// optional extension rather than a widening of
		// GameDecisionLog — see aiseat.SpendObserver.
		if so, ok := b.dlog.(SpendObserver); ok {
			so.ObserveSpend(gs)
		}
		if err := b.dlog.Close(); err != nil {
			log.Error("closing the bot decision log failed", "err", err)
		}
	})
}

// NewManager builds a Manager that paces each runner by its tier —
// ConfigFor until a policy factory is injected, and the factory's
// RunnerConfig after (a deployment may have raised the think deadline
// for a slow self-hosted model). bc is the hub and may be nil in
// tests.
func NewManager(bc Broadcaster, log *slog.Logger) *Manager {
	if log == nil {
		log = slog.Default()
	}
	return &Manager{bc: bc, log: log, games: make(map[uuid.UUID]*botGame), standIns: make(map[standInKey]*botGame)}
}

// NewManagerWithConfig is NewManager with one pacing for every tier.
// Tests use it to strip MinThink; production should not.
func NewManagerWithConfig(bc Broadcaster, cfg Config, log *slog.Logger) *Manager {
	m := NewManager(bc, log)
	m.cfg = &cfg
	return m
}

// SetPolicyFactory injects the factory that builds seat policies, and
// with it the answer to "which tiers does this server offer". Call it
// once at boot, BEFORE any game starts or is restored: a runner that
// is already running keeps the policy it was built with.
//
// This is a setter rather than a constructor argument because the
// Manager has to exist before the factory does — main.go wires the
// Manager into the lobby before the card index (which the model
// tiers' deck profiles are built from) has finished loading.
func (m *Manager) SetPolicyFactory(f PolicyFactory) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.factory = f
}

// SetDecisionLogger turns the per-game decision log on. Call it once
// at boot, beside SetPolicyFactory: a game already running keeps the
// observer (or the absence of one) its runners were started with.
//
// Nil turns it off. The log is OFF by default and that is deliberate
// — the file aggregates every bot seat's view of one table, so it is
// operator-only. See aiseat/decisionlog.
func (m *Manager) SetDecisionLogger(dl DecisionLogger) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.decisionLog = dl
}

// policyFactory is the injected factory, or the builtin one.
func (m *Manager) policyFactory() PolicyFactory {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.factory == nil {
		return builtinFactory{}
	}
	return m.factory
}

// TierInfo is the picker's view of this server: every declared tier,
// each one marked available or not by the factory that would have to
// build it, with a reason when it cannot.
func (m *Manager) TierInfo() []TierInfo {
	return tiersFor(m.policyFactory())
}

// Tiers lists the policy tiers a bot may be added with. Only the
// available ones — the lobby validates an add request against this,
// and an unavailable tier must be refused rather than downgraded.
func (m *Manager) Tiers() []string {
	var out []string
	for _, t := range m.TierInfo() {
		if t.Available {
			out = append(out, string(t.Tier))
		}
	}
	return out
}

// TierReason explains why a declared tier is not on offer here, for
// the picker to show next to the greyed-out row. Empty for a tier
// that IS available, and for a string that is not a tier at all.
func (m *Manager) TierReason(tier string) string {
	for _, t := range m.TierInfo() {
		if string(t.Tier) == tier {
			return t.Reason
		}
	}
	return ""
}

// configFor is the runner pacing for a tier. The explicit override
// (NewManagerWithConfig, which tests use to strip MinThink) wins;
// otherwise the factory decides, because it is the half that knows
// whether this deployment raised the think deadline for a slow
// self-hosted model. f may be nil.
func (m *Manager) configFor(f PolicyFactory, t Tier) Config {
	if m.cfg != nil {
		return *m.cfg
	}
	if f == nil {
		return ConfigFor(t)
	}
	return f.RunnerConfig(t)
}

// StartBots launches a runner per seat on the room. Calling it twice
// for the same game replaces the first set (the old runners are
// cancelled first), so a restore racing a start cannot double-drive a
// seat. A seat whose tier has no policy is logged and skipped rather
// than quietly played at random — the tier was validated when the bot
// was seated, so reaching here means the build changed under a
// persisted game.
func (m *Manager) StartBots(room *ws.Room, seats []SeatSpec) {
	if room == nil || len(seats) == 0 {
		return
	}
	gameID := room.Game.ID

	// Opening the decision log creates a file, so it happens BEFORE
	// the manager lock is taken. Every StartBots and StopBots on the
	// server queues behind that one mutex; a slow, full or unwritable
	// disk must not be able to stall a game starting in another
	// lobby. The log is discarded on the one early return below.
	var glog GameDecisionLog
	m.mu.Lock()
	dl := m.decisionLog
	m.mu.Unlock()
	if dl != nil {
		// One log per GAME, shared by every seat: a decision log is a
		// record of a table, and four per-seat files would have to be
		// merged by hand to read one.
		g, err := dl.OpenGame(gameID)
		if err != nil {
			// A diagnostic that cannot open its file must not stop a
			// game from being played.
			m.log.Error("bot decision log could not be opened; the game plays without one",
				"game", gameID.String(), "err", err)
		} else {
			glog = g
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if old, ok := m.games[gameID]; ok {
		old.cancel()
		for _, r := range old.runners {
			<-r.Done()
		}
		old.finish(m.log)
	}
	factory := m.factory // holding m.mu; see policyFactory
	if factory == nil {
		factory = builtinFactory{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	bg := &botGame{game: gameID, cancel: cancel, dlog: glog}
	for _, seat := range seats {
		tier, ok := LookupTier(seat.Tier)
		if !ok {
			m.log.Error("bot seat has an unknown tier; seat will not act",
				"game", gameID.String(), "seat", seat.PlayerID.String(), "tier", seat.Tier)
			continue
		}
		seat.GameID = gameID
		policy, err := factory.NewPolicy(seat)
		if err != nil {
			m.log.Error("bot seat has no policy; seat will not act",
				"game", gameID.String(), "seat", seat.PlayerID.String(), "tier", seat.Tier, "err", err)
			continue
		}
		rcfg := m.configFor(factory, tier)
		if bg.dlog != nil {
			rcfg.Observer = bg.dlog
		}
		if seat.FirstTurnTo != nil {
			to := *seat.FirstTurnTo
			rcfg.FirstTurnTo = &to
		}
		r := Start(ctx, room, seat.PlayerID, policy, rcfg, m.bc, m.log.With("game", gameID.String()))
		bg.runners = append(bg.runners, r)
		// The policy NAME is logged next to the tier on purpose. A
		// seat labelled "assisted" that is actually running the
		// random policy is invisible from the outside — the seat
		// plays, it just plays badly — so the one place it can be
		// caught is the line that says which policy the tier built.
		m.log.Info("bot seat runner started",
			"game", gameID.String(), "seat", seat.PlayerID.String(),
			"tier", seat.Tier, "deck", seat.Deck, "policy", policy.Name())
	}
	if len(bg.runners) == 0 {
		cancel()
		bg.finish(m.log)
		return
	}
	m.games[gameID] = bg
	// A game that ENDS is never stopped: the runners watch the room,
	// see the state leave StateActive and return on their own. So the
	// normal end-of-game work — #735's spend record, and the decision
	// log's close — happens here rather than in StopBots, which does
	// it too for the game that is deleted or the process that is
	// going away, hence the sync.Once.
	//
	// The watcher used to be started only for a game with a decision
	// log, because closing that file was the only thing it had to do.
	// It now runs for every bot game: a table that simply finishes is
	// the ordinary case, and a spend record only a DELETED game
	// produced would miss almost every game played.
	go func(bg *botGame, log *slog.Logger) {
		for _, r := range bg.runners {
			<-r.Done()
		}
		contain.Do(log, metrics.PanicBot, func() { bg.finish(log) }, "game_id", bg.game)
	}(bg, m.log)
	m.log.Info("bot runners started", "game", gameID.String(), "seats", len(bg.runners))
}

// StartStandIn starts a runner on seat, a person's seat that a bot
// plays while they are away (ADR 0177 §4), beside the table's own bots
// and without touching them. A second call for the same seat replaces
// the first runner. A seat whose tier has no policy is logged and not
// started.
func (m *Manager) StartStandIn(room *ws.Room, seat SeatSpec) {
	if room == nil {
		return
	}
	gameID := room.Game.ID
	k := standInKey{gameID, seat.PlayerID}
	m.StopStandIn(gameID, seat.PlayerID)
	tier, ok := LookupTier(seat.Tier)
	if !ok {
		m.log.Error("stand-in seat has an unknown tier; seat will not act",
			"game", gameID.String(), "seat", seat.PlayerID.String(), "tier", seat.Tier)
		return
	}
	factory := m.policyFactory()
	seat.GameID = gameID
	policy, err := factory.NewPolicy(seat)
	if err != nil {
		m.log.Error("stand-in seat has no policy; seat will not act",
			"game", gameID.String(), "seat", seat.PlayerID.String(), "tier", seat.Tier, "err", err)
		return
	}
	// The old runner is waited for outside the lock, and another call for
	// the seat may start one meanwhile (a hand-over beside a reopened
	// game's restart), so look again: a seat never has two runners.
	m.mu.Lock()
	for m.standIns[k] != nil {
		m.mu.Unlock()
		m.StopStandIn(gameID, seat.PlayerID)
		m.mu.Lock()
	}
	ctx, cancel := context.WithCancel(context.Background())
	bg := &botGame{game: gameID, cancel: cancel}
	r := Start(ctx, room, seat.PlayerID, policy, m.configFor(factory, tier), m.bc, m.log.With("game", gameID.String()))
	bg.runners = []*Runner{r}
	m.standIns[k] = bg
	m.mu.Unlock()
	go func(bg *botGame, log *slog.Logger) {
		<-r.Done()
		contain.Do(log, metrics.PanicBot, func() { bg.finish(log) }, "game_id", bg.game)
	}(bg, m.log)
	m.log.Info("stand-in runner started",
		"game", gameID.String(), "seat", seat.PlayerID.String(), "tier", seat.Tier, "policy", policy.Name())
}

// StopStandIn stops seat's stand-in runner and waits for it to exit.
// The runner checks its context between decisions, never between
// choosing a move and sending it, so it stops at a decision boundary.
// Idempotent.
func (m *Manager) StopStandIn(gameID, seat uuid.UUID) {
	k := standInKey{gameID, seat}
	m.mu.Lock()
	bg, ok := m.standIns[k]
	if ok {
		delete(m.standIns, k)
	}
	m.mu.Unlock()
	if ok {
		bg.cancel()
		for _, r := range bg.runners {
			<-r.Done()
		}
		bg.finish(m.log)
		m.log.Info("stand-in runner stopped", "game", gameID.String(), "seat", seat.String())
	}
}

// stopStandIns stops every stand-in runner on the game.
func (m *Manager) stopStandIns(gameID uuid.UUID) {
	m.mu.Lock()
	var seats []uuid.UUID
	for k := range m.standIns {
		if k.game == gameID {
			seats = append(seats, k.seat)
		}
	}
	m.mu.Unlock()
	for _, s := range seats {
		m.StopStandIn(gameID, s)
	}
}

// StopBots cancels every runner on the game, its stand-ins included,
// and waits for them to exit. Idempotent.
func (m *Manager) StopBots(gameID uuid.UUID) {
	m.stopStandIns(gameID)
	m.mu.Lock()
	bg, ok := m.games[gameID]
	if ok {
		delete(m.games, gameID)
	}
	m.mu.Unlock()
	if ok {
		bg.cancel()
		for _, r := range bg.runners {
			<-r.Done()
		}
		bg.finish(m.log)
		m.log.Info("bot runners stopped", "game", gameID.String())
	}
}

// Runners returns the live runners for a game (tests, admin tools).
func (m *Manager) Runners(gameID uuid.UUID) []*Runner {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*Runner
	if bg, ok := m.games[gameID]; ok {
		out = append(out, bg.runners...)
	}
	for k, bg := range m.standIns {
		if k.game == gameID {
			out = append(out, bg.runners...)
		}
	}
	return out
}

// MaxOwed is the longest any live bot seat has had a legal move to make
// and made none (Runner.OwedFor), zero when none is waiting. It backs
// the cmdctrl_bot_seat_owed_seconds_max gauge: a seat that stays above
// a couple of minutes is wedged. Runners are read under the manager's
// lock and asked outside it.
func (m *Manager) MaxOwed() time.Duration {
	m.mu.Lock()
	var runners []*Runner
	for _, bg := range m.games {
		runners = append(runners, bg.runners...)
	}
	for _, bg := range m.standIns {
		runners = append(runners, bg.runners...)
	}
	m.mu.Unlock()
	now := time.Now()
	var longest time.Duration
	for _, r := range runners {
		longest = max(longest, r.OwedFor(now))
	}
	return longest
}

// Shutdown stops every game's runners.
func (m *Manager) Shutdown() {
	m.mu.Lock()
	ids := make([]uuid.UUID, 0, len(m.games))
	seen := make(map[uuid.UUID]bool)
	for id := range m.games {
		ids = append(ids, id)
		seen[id] = true
	}
	for k := range m.standIns {
		if !seen[k.game] {
			ids = append(ids, k.game)
			seen[k.game] = true
		}
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.StopBots(id)
	}
}
