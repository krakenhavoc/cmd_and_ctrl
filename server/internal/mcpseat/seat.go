package mcpseat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Config is how the owner set the seat up. None of it is reachable from a
// tool: the model cannot widen the origin list or the absorbed rules.
type Config struct {
	// Origins is the --allow-origin list. Nil means DefaultOrigins.
	Origins *OriginAllowlist
	// Absorb is the Layer A rules answered without the model (§4). Nil
	// means DefaultAbsorb.
	Absorb map[string]bool
	// StateDir holds the saved sessions. Empty means DefaultStateDir.
	StateDir string
	// LogOutput receives the log. Never stdout, which carries the MCP
	// protocol. Nil means stderr.
	LogOutput io.Writer
	// LogLevel is the log's level.
	LogLevel slog.Level
	// HTTPClient and Dialer are for tests; nil means the defaults.
	HTTPClient *http.Client
	Dialer     *websocket.Dialer
	// AckTimeout bounds act's wait for the server's ack or error (§6.4).
	// Past it, act answers `unknown` and the model reads the state.
	AckTimeout time.Duration
	// Build names this binary ("v0.1.0, commit abc"), for the out-of-date
	// note on join. Empty means "this seat".
	Build string
	// Revision is the seat revision this binary was built at; 0 means
	// protocol.SeatRevision. A test sets it lower to be an old seat.
	Revision int
	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

// Limits from §3 and §8.
const (
	maxRejections     = 3
	chatMaxRunes      = 500
	maxCardNameValue  = 200
	defaultWait       = 25
	maxWait           = 50
	firstSnapshotWait = 15 * time.Second
	movesReplyWait    = 15 * time.Second
	sinceLogLines     = 30
	sinceChatLines    = 20
	defaultAckTimeout = 10 * time.Second
	defaultName       = "Agent"
)

// winState is where a decision window stands.
type winState int

const (
	// winPending: being resolved (the full list fetched, Layer A run).
	winPending winState = iota
	// winAuto: answered without the model; waiting for the server.
	winAuto
	// winDecision: a real choice, for the model.
	winDecision
	// winActed: the model's move was accepted.
	winActed
)

// windowKey names the state a window was opened in.
type windowKey struct{ gen, seq uint64 }

func (k windowKey) token() string { return fmt.Sprintf("w%d.%d", k.gen, k.seq) }

// window is one decision window: the seat's full move list in one state.
// Every index a tool shows refers to one window's list.
type window struct {
	key        windowKey
	token      string
	moves      []legal.Move
	cuts       []protocol.LegalCutView
	partial    bool
	state      winState
	rejections int
	openedAt   time.Time
	kind       string
	// me is the seat's own player id, so a move line can say "you".
	me string
	// folded is the moves the agent last saw only as part of a row that
	// names no target (foldtargets.go).
	folded map[int]bool
}

// reply is a frame answering one of the seat's own frames, by id, or the
// news that the socket dropped before one came.
type reply struct {
	kind    protocol.Kind // KindAck, KindError, KindLegalMoves, or replyDropped
	ack     protocol.AckPayload
	err     protocol.ErrorPayload
	payload json.RawMessage
}

const replyDropped protocol.Kind = "dropped"

// Seat is the one seat this process holds. One binary, one seat: two
// seats are two MCP server entries (Out of scope).
type Seat struct {
	cfg   Config
	log   *slog.Logger
	sec   *secrets
	api   *api
	store stateStore
	now   func() time.Time

	actions *bucket // 4/s, burst 8 — Layer A's answers count
	chat    *bucket // one line per 5 s
	cards   *bucket // 5 lookups/s
	// moveReqs paces legal_moves_request to the server's own limit.
	moveReqs *spanLimit

	opMu sync.Mutex // serialises join, set_deck and leave

	mu       sync.Mutex
	client   string
	sess     *savedSession
	lock     *stateLock // the claim on the saved session (#2274)
	conn     *wsConn
	stopAuto chan struct{}
	autoDone chan struct{}
	poke     chan struct{}
	changed  chan struct{} // closed and replaced on every change

	isConnected bool
	endReason   string // why the connection ended for good
	haveView    bool
	view        *protocol.GameView
	key         windowKey
	moves       []legal.Move
	truncated   bool

	win          *window
	lastCounted  windowKey
	passMode     passMode
	lastActive   int
	reportedOver bool
	noMoveReq    bool // the server answered legal_moves_request as unknown
	probed       bool // the wire probe has been sent for this seat

	pending map[string]chan reply
	moveSem chan struct{}

	autoSince   map[string]int
	logSeqShown uint64
	// What a later frame may no longer carry (noteViewLocked).
	logTurnShown int
	logPending   []protocol.LogEvent
	commanders   map[string]protocol.CardView
	out          *protocol.LogEvent // the entry that put this seat out
	toldOut      bool
	chatSince    []string

	cardCache map[string]*cardMeta
	stats     stats
}

// NewSeat builds a seat from the owner's configuration.
func NewSeat(cfg Config) (*Seat, error) {
	if cfg.Origins == nil {
		al, err := NewOriginAllowlist(nil)
		if err != nil {
			return nil, err
		}
		cfg.Origins = al
	}
	if cfg.Absorb == nil {
		cfg.Absorb = map[string]bool{}
		for _, r := range DefaultAbsorb {
			cfg.Absorb[r] = true
		}
	}
	if cfg.StateDir == "" {
		d, err := DefaultStateDir()
		if err != nil {
			return nil, err
		}
		cfg.StateDir = d
	}
	if cfg.LogOutput == nil {
		cfg.LogOutput = os.Stderr
	}
	if cfg.AckTimeout <= 0 {
		cfg.AckTimeout = defaultAckTimeout
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	sec := newSecrets()
	s := &Seat{
		cfg:     cfg,
		sec:     sec,
		log:     newLogger(cfg.LogOutput, sec, cfg.LogLevel),
		api:     newAPI(cfg.HTTPClient),
		store:   stateStore{root: cfg.StateDir},
		now:     now,
		actions: newBucket(4, 8, now),
		chat:    newBucket(0.2, 1, now),
		cards:   newBucket(5, 5, now),
		// A margin over the server's second, for the frames' transit.
		moveReqs:   newSpanLimit(protocol.LegalMovesRequestsPerSecond, time.Second+50*time.Millisecond, nil),
		changed:    make(chan struct{}),
		pending:    map[string]chan reply{},
		moveSem:    make(chan struct{}, 1),
		autoSince:  map[string]int{},
		cardCache:  map[string]*cardMeta{},
		stats:      newStats(),
		lastActive: -1,
	}
	return s, nil
}

// Logger is the seat's scrubbing logger, for main's own lines.
func (s *Seat) Logger() *slog.Logger { return s.log }

// SetClient records the MCP client's clientInfo.name, for the badge (§7).
func (s *Seat) SetClient(name string) {
	if name == "" {
		return
	}
	s.mu.Lock()
	s.client = name
	s.mu.Unlock()
}

// Scrub removes every credential the seat holds from text. transport.go
// runs every tool result through it.
func (s *Seat) Scrub(text string) string { return s.sec.scrub(text) }

// NoteToolBytes counts what a tool returned, for §9's report.
func (s *Seat) NoteToolBytes(n int) {
	s.mu.Lock()
	s.stats.toolBytes += n
	s.mu.Unlock()
}

// Close leaves the table connection without touching the saved session,
// so a restarted binary can reattach. Called when the MCP client goes.
func (s *Seat) Close() {
	s.mu.Lock()
	conn := s.conn
	stop, done := s.stopAuto, s.autoDone
	s.conn, s.stopAuto, s.autoDone = nil, nil, nil
	held := s.lock
	s.lock = nil
	s.mu.Unlock()
	defer held.Release()
	if stop != nil {
		close(stop)
		<-done
	}
	if conn != nil {
		conn.close()
	}
}

// broadcastLocked wakes every waiter. Callers hold s.mu.
func (s *Seat) broadcastLocked() {
	close(s.changed)
	s.changed = make(chan struct{})
}

func (s *Seat) pokeAutopilot() {
	if s.poke == nil {
		return
	}
	select {
	case s.poke <- struct{}{}:
	default:
	}
}

// --- frameSink: called on the connection's read goroutine ---------------

func (s *Seat) connected() {
	s.mu.Lock()
	s.isConnected = true
	probe := !s.probed
	s.probed = true
	s.broadcastLocked()
	s.mu.Unlock()
	if probe {
		go s.probeWire()
	}
}

// legacyAckWait is how long act waits on a server that predates ADR 0122
// PR 5, which never acknowledges anything: long enough for an error frame
// to arrive, short enough that a test game is not mostly waiting.
const legacyAckWait = 2 * time.Second

// probeWire asks once, on the first connection, whether the server knows
// legal_moves_request. A server from before PR 5 answers "unknown or
// unsupported kind", and it sends no ack either, so act stops waiting
// the full AckTimeout for one and says why its answer is `unknown`.
// Nothing is inferred from the probe about any move: act still reports
// only an ack or an error as an outcome.
func (s *Seat) probeWire() {
	ctx, cancel := context.WithTimeout(context.Background(), movesReplyWait)
	defer cancel()
	select {
	case s.moveSem <- struct{}{}:
	case <-ctx.Done():
		return
	}
	defer func() { <-s.moveSem }()
	if err := s.moveReqs.wait(ctx); err != nil {
		return
	}
	ch, err := s.sendFrame(protocol.KindLegalMovesRequest, protocol.LegalMovesRequestPayload{})
	if err != nil {
		return
	}
	select {
	case r := <-ch:
		if r.kind == protocol.KindError && r.err.Code == protocol.CodeBadRequest &&
			strings.Contains(r.err.Message, "unknown or unsupported kind") {
			s.mu.Lock()
			s.noMoveReq = true
			s.mu.Unlock()
			s.log.Info("this server predates ADR 0122 PR 5: no acks and no full move lists")
		}
	case <-ctx.Done():
	}
}

// ackWait is how long act and concede wait for the server's answer.
func (s *Seat) ackWait() (time.Duration, bool) {
	s.mu.Lock()
	legacy := s.noMoveReq
	s.mu.Unlock()
	if legacy && legacyAckWait < s.cfg.AckTimeout {
		return legacyAckWait, true
	}
	return s.cfg.AckTimeout, legacy
}

func (s *Seat) dropped() {
	s.mu.Lock()
	s.isConnected = false
	for id, ch := range s.pending {
		ch <- reply{kind: replyDropped}
		delete(s.pending, id)
	}
	// An automatic answer lost with the socket is decided again on the
	// first snapshot after the redial; a decision stays the model's.
	if s.win != nil && (s.win.state == winPending || s.win.state == winAuto) {
		s.win = nil
	}
	s.broadcastLocked()
	s.mu.Unlock()
}

func (s *Seat) ended(reason string) {
	s.mu.Lock()
	s.isConnected = false
	s.endReason = reason
	for id, ch := range s.pending {
		ch <- reply{kind: replyDropped}
		delete(s.pending, id)
	}
	s.broadcastLocked()
	s.mu.Unlock()
	s.log.Warn("table connection ended", "reason", reason)
}

func (s *Seat) frame(f protocol.Frame) {
	switch string(f.Kind) {
	case string(protocol.KindSnapshot):
		s.onSnapshot(f.Payload)
	case string(protocol.KindAck):
		var p protocol.AckPayload
		_ = json.Unmarshal(f.Payload, &p)
		s.deliver(f.ID, reply{kind: protocol.KindAck, ack: p})
	case string(protocol.KindError):
		var p protocol.ErrorPayload
		_ = json.Unmarshal(f.Payload, &p)
		if !s.deliver(f.ID, reply{kind: protocol.KindError, err: p}) {
			s.log.Info("server error", "code", p.Code, "message", p.Message)
		}
	case string(protocol.KindLegalMoves):
		s.deliver(f.ID, reply{kind: protocol.KindLegalMoves, payload: f.Payload})
	case string(protocol.KindChat):
		var p protocol.ChatPayload
		if json.Unmarshal(f.Payload, &p) != nil {
			return
		}
		s.mu.Lock()
		if s.sess == nil || p.AuthorID != s.sess.PlayerID.String() {
			s.chatSince = append(s.chatSince, chatLine(p))
			if len(s.chatSince) > sinceChatLines {
				s.chatSince = s.chatSince[len(s.chatSince)-sinceChatLines:]
			}
		}
		s.mu.Unlock()
	}
}

// deliver hands a reply to whoever is waiting on that id.
func (s *Seat) deliver(id string, r reply) bool {
	if id == "" {
		return false
	}
	s.mu.Lock()
	ch, ok := s.pending[id]
	if ok {
		delete(s.pending, id)
	}
	s.mu.Unlock()
	if ok {
		ch <- r
	}
	return ok
}

func (s *Seat) onSnapshot(raw json.RawMessage) {
	var p protocol.SnapshotPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		s.log.Warn("unreadable snapshot", "err", err)
		return
	}
	s.mu.Lock()
	// docs/protocol.md: seq never falls within a generation; a new
	// generation is a deliberate rewind and is always taken.
	if s.haveView && p.Generation == s.key.gen && p.Seq < s.key.seq {
		s.mu.Unlock()
		return
	}
	rewound := s.haveView && p.Generation != s.key.gen
	view := p.Game
	s.view = &view
	s.haveView = true
	s.key = windowKey{gen: p.Generation, seq: p.Seq}
	s.moves = view.LegalMoves
	s.truncated = view.LegalMovesTruncated
	if self := s.selfLocked(); self != nil {
		// The start of the seat's own turn clears pass_until (§4), as
		// the browser's safety belt does. "smart" (#3603) is not cleared:
		// it stops at the windows that matter on the seat's own turn
		// itself.
		if onTurn(&view, self) && !view.TakesTurnOf(self.Seat, s.lastActive) && s.passMode == passOthers {
			s.passMode = passNone
		}
	}
	s.noteViewLocked(&view, rewound)
	s.lastActive = view.Turn.ActiveSeat
	over := gameOver(&view) && !s.reportedOver
	if over {
		s.reportedOver = true
	}
	sess := s.sess
	s.broadcastLocked()
	s.mu.Unlock()
	if over {
		s.mu.Lock()
		line := s.stats.oneLine()
		s.mu.Unlock()
		s.log.Info("game over", "report", line)
		if sess != nil {
			if err := s.store.remove(sess.Origin, sess.GameID); err != nil {
				s.log.Warn("could not delete the saved session", "err", err)
			}
			// Nothing is left to protect: free the table's claim.
			s.mu.Lock()
			held := s.lock
			s.lock = nil
			s.mu.Unlock()
			held.Release()
		}
	}
	s.pokeAutopilot()
}

func gameOver(v *protocol.GameView) bool {
	return v.State == "ended" || v.Outcome != nil
}

// selfLocked is this seat's PlayerView in the current view.
func (s *Seat) selfLocked() *protocol.PlayerView {
	if s.view == nil || s.sess == nil {
		return nil
	}
	return mySeat(s.view, s.sess.PlayerID.String())
}

// --- the autopilot ------------------------------------------------------

// autopilot answers trivial windows as they open (§4), with no MinThink
// delay, the way a browser's autopass does.
func (s *Seat) autopilot(stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-stop
		cancel()
	}()
	for {
		select {
		case <-stop:
			return
		case <-s.poke:
		}
		s.step(ctx)
	}
}

// step opens a window for the current state, if the seat owes a decision
// and none is open for it yet, and answers it or hands it to the model.
func (s *Seat) step(ctx context.Context) {
	s.mu.Lock()
	if s.sess == nil || !s.haveView || s.view.State != "active" || len(s.moves) == 0 {
		s.mu.Unlock()
		return
	}
	if self := s.selfLocked(); self == nil || self.Eliminated {
		s.mu.Unlock()
		return
	}
	key := s.key
	if s.win != nil && s.win.key == key {
		s.mu.Unlock()
		return
	}
	// An automatic answer is still out (#2271). A snapshot from another
	// seat's action can arrive before this seat's own ack, and in that
	// view the seat still seems to owe the same answer: stepping on it
	// would send the answer twice. awaitAuto pokes the autopilot when the
	// answer is acknowledged, refused or timed out, and the step then
	// runs on the latest snapshot.
	if s.win != nil && s.win.state == winAuto {
		s.mu.Unlock()
		return
	}
	w := &window{key: key, token: key.token(), moves: append([]legal.Move(nil), s.moves...),
		cuts: digestCuts(s.view, s.moves), state: winPending, me: s.sess.PlayerID.String()}
	s.win = w
	if key != s.lastCounted {
		s.lastCounted = key
		s.stats.windows++
		// #4737: a list is cut when the wire degraded it OR the enumerator
		// cut a card's moves or a prompt's answers (#4765); only the first
		// raises legal_moves_truncated.
		if s.truncated || len(w.cuts) > 0 {
			s.stats.truncatedWindows++
		}
	}
	truncated, noReq := s.truncated, s.noMoveReq
	s.mu.Unlock()

	// §4: when the frame says the list was cut, the full list is fetched
	// before Layer A or the model sees anything.
	if truncated {
		if noReq {
			s.mu.Lock()
			w.partial = true
			s.mu.Unlock()
		} else {
			rep, err := s.requestMoves(ctx, moveRequest{})
			s.mu.Lock()
			if s.win != w {
				s.mu.Unlock()
				return
			}
			switch {
			case errors.Is(err, errNoDecision), err == nil && (rep.Generation != key.gen || rep.Seq != key.seq):
				// The board moved while the request was out: the
				// next snapshot opens the next window.
				s.win = nil
				s.mu.Unlock()
				s.pokeAutopilot()
				return
			case err == nil:
				w.moves, w.cuts = rep.Moves, rep.Truncated
				s.mu.Unlock()
				s.expandSearches(ctx, w)
				s.mu.Lock()
				if s.win != w {
					s.mu.Unlock()
					return
				}
			default:
				w.partial = true
				s.log.Info("full move list unavailable; using the cut list", "err", err)
			}
			s.mu.Unlock()
		}
	} else if !noReq && hasPromptCut(w.cuts) {
		// #4765: the frame names a cut prompt on a list the wire did not
		// cut, so no full-list reply brings the cut; a capped search is
		// fetched in full all the same.
		s.expandSearches(ctx, w)
	}

	s.mu.Lock()
	if s.win != w {
		s.mu.Unlock()
		return
	}
	view, me := s.view, s.sess.PlayerID
	ans, auto := decideAutomatically(view, me, w.moves, s.cfg.Absorb, s.passMode)
	if !auto {
		// #4737: every card the enumerator cut is fetched in full before
		// the model sees the window. Layer A has answered from the list as
		// it came: a card with a cut has a dozen moves of its own, so no
		// rule it runs turns on which of them the list holds.
		if len(cutCards(w.cuts)) > 0 && !s.noMoveReq {
			s.mu.Unlock()
			moved := s.expandCards(ctx, w)
			s.mu.Lock()
			if s.win != w {
				s.mu.Unlock()
				return
			}
			if moved || s.key != w.key {
				s.win = nil
				s.mu.Unlock()
				s.pokeAutopilot()
				return
			}
		}
		s.openDecisionLocked(w)
		s.mu.Unlock()
		return
	}
	w.state = winAuto
	s.mu.Unlock()

	if err := s.actions.wait(ctx); err != nil {
		return
	}
	ch, err := s.sendAction(w.moves[ans.index], nil)
	if err != nil {
		s.mu.Lock()
		if s.win == w {
			s.win = nil
		}
		s.mu.Unlock()
		s.log.Info("automatic answer not sent", "rule", ans.rule, "err", err)
		return
	}
	go s.awaitAuto(w, ans.rule, ch)
}

// kindSearchLibrary is game.PendingChoiceSearchLibrary's wire value; this
// package may not import internal/game (imports_test.go).
const kindSearchLibrary = "search_library"

// maxSearchExpansions bounds how many capped searches one window fetches
// in full on its own.
const maxSearchExpansions = 3

// expandSearches fetches, in full, every capped "search your library"
// prompt in the window before the model sees it (#2277). A search is the
// one prompt whose list is the point of it, and a model that has to learn
// a choice id to ask for the rest picks from the visible few instead. Other
// capped prompts stay capped, with the hint to expand them: a three-card
// pick over a big pool is the 512-move ceiling's worth of lines. A failed
// request leaves the cut in place and the hint says how to retry.
func (s *Seat) expandSearches(ctx context.Context, w *window) {
	s.mu.Lock()
	var ids []string
	for _, c := range w.cuts {
		if c.Choice == "" || len(ids) >= maxSearchExpansions {
			continue
		}
		for i := range s.view.PendingChoices {
			if pc := &s.view.PendingChoices[i]; pc.ID == c.Choice && pc.Kind == kindSearchLibrary {
				ids = append(ids, c.Choice)
			}
		}
	}
	s.mu.Unlock()
	for _, id := range ids {
		req := moveRequest{Choice: id}
		rep, err := s.requestMoves(ctx, req)
		s.mu.Lock()
		if err != nil || s.win != w || rep.Generation != w.key.gen || rep.Seq != w.key.seq {
			s.mu.Unlock()
			if err != nil {
				s.log.Info("search not expanded", "choice", id, "err", err)
			}
			return
		}
		mergeMoves(w, rep, req)
		s.mu.Unlock()
	}
}

// hasPromptCut reports whether any cut is in answering a prompt.
func hasPromptCut(cuts []protocol.LegalCutView) bool {
	for _, c := range cuts {
		if c.Choice != "" {
			return true
		}
	}
	return false
}

// digestCuts is the enumerator's cut report as a snapshot carries it
// (ADR 0122 §6.2): each card's entry in the seat's own legal_actions, and
// in the digest of each seat it plays for (ADR 0167 §7), names the count
// caps that left some of that card's moves out. legal_moves_truncated says
// only whether the 48-move wire cap degraded the list, so a list under it
// whose cards were cut carries the news here alone (#4737). A prompt's
// cuts (a search, a discard) ride legal_prompt_cuts, with the card that
// raised the prompt when one did (#4765). The cuts come in the order
// their cards' moves do, and a prompt no card raised comes last.
func digestCuts(v *protocol.GameView, moves []legal.Move) []protocol.LegalCutView {
	if v == nil {
		return nil
	}
	digests := []*protocol.LegalActionsView{v.LegalActions}
	for _, d := range v.ControlledLegalActions {
		digests = append(digests, d)
	}
	bySource := map[string][]protocol.LegalCutView{}
	for _, d := range digests {
		if d == nil {
			continue
		}
		for id, src := range d.Sources {
			for _, c := range src.Truncated {
				c.Source = id
				bySource[id] = append(bySource[id], c)
			}
		}
	}
	var sourceless []protocol.LegalCutView
	for _, c := range v.LegalPromptCuts {
		if c.Source == "" {
			sourceless = append(sourceless, c)
			continue
		}
		bySource[c.Source] = append(bySource[c.Source], c)
	}
	var out []protocol.LegalCutView
	for _, m := range moves {
		id := m.Source.String()
		if cs, ok := bySource[id]; ok && m.Source != uuid.Nil {
			out = append(out, cs...)
			delete(bySource, id)
		}
	}
	// A card the list has no move for is still named (render.go).
	rest := make([]string, 0, len(bySource))
	for id := range bySource {
		rest = append(rest, id)
	}
	sort.Strings(rest)
	for _, id := range rest {
		out = append(out, bySource[id]...)
	}
	return append(out, sourceless...)
}

// Bounds on what the binary fetches for one window on its own (#4737).
const (
	// maxCardExpansions is how many cut cards are fetched.
	maxCardExpansions = 6
	// expandLineBudget is how many lines, once folded (fold.go), the
	// fetched cards may add to the window's list. A removal spell over a
	// busy board is a few dozen; a sacrifice outlet that also targets
	// (Goblin Bombardment) is every creature times every target, which
	// is the 512-move ceiling's worth.
	expandLineBudget = 128
)

// cutCards is each card with a cut a request for the card could lift, in
// the order the cuts come. A cut at the ceiling is already past what one
// request returns, and a prompt's cut is the prompt's to lift.
func cutCards(cuts []protocol.LegalCutView) []string {
	var ids []string
	seen := map[string]bool{}
	for _, c := range cuts {
		if c.Choice != "" || c.Source == "" || c.Cap == string(legal.CapCeiling) || seen[c.Source] {
			continue
		}
		seen[c.Source] = true
		ids = append(ids, c.Source)
	}
	return ids
}

// expandCards fetches in full each card the enumerator cut, as
// legal_moves(card: …) would, and adds its moves to the window (#4737).
// docs/mcp-seat.md promises the agent every move a card has, and a
// removal spell offered the first twelve permanents the engine walked is
// a removal spell that cannot reach the thirteenth.
//
// The window keeps a fetched card's moves when they fit what is left of
// expandLineBudget; a card whose moves do not fit keeps its listed ones,
// and its cut, now counted exactly, still names the call that lists the
// rest. So does every card past maxCardExpansions, and every card whose
// request failed. moved reports that the board changed while a request
// was out.
func (s *Seat) expandCards(ctx context.Context, w *window) (moved bool) {
	s.mu.Lock()
	ids := cutCards(w.cuts)
	view, me := s.view, w.me
	s.mu.Unlock()
	if len(ids) > maxCardExpansions {
		ids = ids[:maxCardExpansions]
	}
	fd := newFolder(view, me, newNameWrapper(view))
	budget := expandLineBudget
	for _, id := range ids {
		req := moveRequest{Source: id}
		rep, err := s.requestMoves(ctx, req)
		if errors.Is(err, errNoDecision) {
			return true
		}
		if err != nil {
			s.log.Info("card not expanded", "card", id, "err", err)
			return false
		}
		s.mu.Lock()
		if s.win != w {
			s.mu.Unlock()
			return false
		}
		if rep.Generation != w.key.gen || rep.Seq != w.key.seq {
			s.mu.Unlock()
			return true
		}
		var listed []legal.Move
		for _, m := range w.moves {
			if m.Source.String() == id {
				listed = append(listed, m)
			}
		}
		added := fd.lines(rep.Moves) - fd.lines(listed)
		if added <= budget {
			budget -= max(added, 0)
			mergeMoves(w, rep, req)
		} else {
			recount(w, id, len(listed), rep)
		}
		s.mu.Unlock()
	}
	return false
}

// recount replaces a card's cut with the exact count a request for the
// card found, when the window does not take the card's moves.
func recount(w *window, id string, listed int, rep *protocol.LegalMovesPayload) {
	atLeast := false
	for _, c := range rep.Truncated {
		atLeast = atLeast || c.Source == id
	}
	cuts := w.cuts[:0:0]
	done := false
	for _, c := range w.cuts {
		if c.Source != id || c.Choice != "" {
			cuts = append(cuts, c)
			continue
		}
		if !done {
			done = true
			cuts = append(cuts, protocol.LegalCutView{Source: id, Cap: c.Cap, Omitted: max(len(rep.Moves)-listed, 0), AtLeast: atLeast})
		}
	}
	w.cuts = cuts
}

// openDecisionLocked hands a window to the model.
func (s *Seat) openDecisionLocked(w *window) {
	w.state = winDecision
	w.openedAt = s.now()
	// #2793: only the model's list is extended; Layer A answered from
	// the server's own.
	w.moves = withAttackDeclaration(s.view, s.sess.PlayerID.String(), w.moves, w.partial)
	w.kind = windowKind(s.view, s.sess.PlayerID.String(), w.moves)
	s.stats.shown++
	s.broadcastLocked()
}

// awaitAuto waits for the server's answer to an automatic move. The
// answer counts as absorbed only once the server accepted it (#2271). A
// refusal hands the window to the model, which the binary never answers
// for it, but only while the board has not moved since: a refusal for a
// superseded window has nothing left to hand on. However the wait ends,
// the autopilot is poked, because step holds back while an answer is out.
func (s *Seat) awaitAuto(w *window, rule string, ch chan reply) {
	wait, legacy := s.ackWait()
	t := time.NewTimer(wait)
	defer t.Stop()
	var r reply
	timedOut := false
	select {
	case r = <-ch:
	case <-t.C:
		timedOut = true
	}
	s.mu.Lock()
	switch {
	case timedOut && legacy:
		// A server from before ADR 0122 PR 5 never acknowledges: the
		// silence is its only yes, and resending would double the answer.
		s.autoSince[rule]++
		s.stats.absorbed[rule]++
		if s.win == w && w.state == winAuto {
			w.state = winActed
		}
		s.mu.Unlock()
		s.pokeAutopilot()
		return
	case timedOut:
		// No word either way: decide again on the state now.
		if s.win == w && w.state == winAuto {
			s.win = nil
		}
		s.mu.Unlock()
		s.pokeAutopilot()
		return
	case r.kind == protocol.KindAck:
		s.autoSince[rule]++
		s.stats.absorbed[rule]++
		if s.win == w && w.state == winAuto {
			w.state = winActed
		}
		s.mu.Unlock()
		s.pokeAutopilot()
		return
	case r.kind != protocol.KindError:
		// The socket dropped; dropped() already cleared the window.
		s.mu.Unlock()
		return
	}
	s.stats.autoErrors++
	if s.win == w && w.state == winAuto {
		if s.key == w.key {
			w.rejections++
			s.openDecisionLocked(w)
		} else {
			s.win = nil
		}
	}
	s.mu.Unlock()
	s.log.Info("automatic answer refused", "code", r.err.Code, "message", r.err.Message)
	s.pokeAutopilot()
}

// sendAction sends a move as an action frame with a fresh id, and returns
// the channel its ack or error will arrive on.
func (s *Seat) sendAction(m legal.Move, params json.RawMessage) (chan reply, error) {
	if params == nil {
		params = m.Params
	}
	p := protocol.ActionPayload{Type: m.Type, Params: params}
	if m.Player != uuid.Nil {
		p.Player = m.Player.String()
	}
	return s.sendFrame(protocol.KindAction, p)
}

// sendFrame sends a frame that the server answers by id.
func (s *Seat) sendFrame(kind protocol.Kind, payload any) (chan reply, error) {
	id := uuid.NewString()
	ch := make(chan reply, 1)
	s.mu.Lock()
	conn := s.conn
	if conn == nil {
		s.mu.Unlock()
		return nil, errNotConnected
	}
	s.pending[id] = ch
	s.mu.Unlock()
	if err := conn.send(string(kind), id, payload); err != nil {
		s.mu.Lock()
		delete(s.pending, id)
		s.mu.Unlock()
		return nil, err
	}
	return ch, nil
}

// errNoMoveRequest is an older server's answer to legal_moves_request.
var errNoMoveRequest = errors.New("this server cannot send a full move list (it predates ADR 0122 PR 5)")

// moveRequest names what a legal_moves_request asks for: the whole list
// (both empty), one card, or one prompt (a pending choice's id, or
// "cleanup_discard").
type moveRequest = protocol.LegalMovesRequestPayload

// errNoDecision is the server's no_decision: the seat owes nothing in the
// state the server holds now, so the window the request was for has
// closed.
var errNoDecision = errors.New("the server says this seat owes no decision now: the board moved")

// requestMoves asks for the seat's full move list, or one card's or one
// prompt's moves with the caps lifted (§6.1, §6.2). At most one request
// is in flight; a rate_limited answer is retried after a short wait.
func (s *Seat) requestMoves(ctx context.Context, req moveRequest) (*protocol.LegalMovesPayload, error) {
	select {
	case s.moveSem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-s.moveSem }()
	for attempt := 0; ; attempt++ {
		rep, err := s.requestMovesOnce(ctx, req)
		if !errors.Is(err, errMovesRateLimited) || attempt >= 3 {
			return rep, err
		}
		if err := sleepCtx(ctx, 300*time.Millisecond); err != nil {
			return nil, err
		}
	}
}

var errMovesRateLimited = errors.New("the server rate-limited the move-list request")

func (s *Seat) requestMovesOnce(ctx context.Context, req moveRequest) (*protocol.LegalMovesPayload, error) {
	if err := s.moveReqs.wait(ctx); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.stats.fullListRequests++
	s.mu.Unlock()
	ch, err := s.sendFrame(protocol.KindLegalMovesRequest, req)
	if err != nil {
		return nil, err
	}
	t := time.NewTimer(movesReplyWait)
	defer t.Stop()
	var r reply
	select {
	case r = <-ch:
	case <-t.C:
		return nil, errors.New("no answer to the move-list request")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	switch r.kind {
	case protocol.KindLegalMoves:
		var rep protocol.LegalMovesPayload
		if err := json.Unmarshal(r.payload, &rep); err != nil {
			return nil, err
		}
		return &rep, nil
	case protocol.KindError:
		switch {
		case r.err.Code == protocol.CodeNoDecision:
			return nil, errNoDecision
		case r.err.Code == protocol.CodeRateLimited:
			return nil, errMovesRateLimited
		case r.err.Code == protocol.CodeBadRequest && strings.Contains(r.err.Message, "unknown or unsupported kind"):
			s.mu.Lock()
			s.noMoveReq = true
			s.mu.Unlock()
			return nil, errNoMoveRequest
		}
		return nil, fmt.Errorf("the server refused the move-list request: %s", r.err.Message)
	default:
		return nil, errNotConnected
	}
}
