package botarena

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// perf_table_internal_test.go measures what a human (or MCP) seat at a
// four-seat table waits for while three heuristic bots play on big
// boards (#3615, perf3). Opt in:
//
//	BOTARENA_PERF=1 CMDCTRL_SCRYFALL_DUMP=<dump> \
//	  go test ./internal/botarena/ -run TestPerfBigBoardTable -v -timeout 2h
//
// It plays the token, aristocrats and wide tables LOCKSTEP, so two
// builds play the same moves and are measured on the same work. The
// fourth chair stands in for the human: it is a heuristic seat too (a
// lockstep table needs a policy in every chair), but its own windows
// are not counted as waiting. Reported per table and in total:
//
//   - bot window: the wall time of one bot decision window, from the
//     runner's enumeration through the policy and the commit (the
//     room's view rebuild included);
//   - decide: the policy's Decide call alone (DecisionEvent.Latency);
//   - view: one full room projection (protocol.ViewOfGame), timed at
//     sampled commits on boards of BOTARENA_PERF_MIN_BOARD (40) or
//     more permanents;
//   - enum: one fresh legal-move enumeration for the seat with
//     priority, timed at the same samples;
//   - human wait: the bots' wall time between two of the human seat's
//     decisions, counted only when some bot committed in between.
//
// The probes at the samples are reads, timed outside the bots' and the
// human's clocks. BOTARENA_PERF_SEEDS (comma-separated, default
// 47000,47001,47002), BOTARENA_PERF_TURNS (default 30),
// BOTARENA_PERF_TABLES (comma-separated names) and
// BOTARENA_PERF_MOVES=<path> (each game's move log, to <path>.<table>.<seed>,
// for a before/after comparison) tune it. Add -cpuprofile for a profile.
//
// BOTARENA_PERF_FIXED_IDS=1 draws every UUID from a seeded stream (per
// game), so two builds mint the same IDs, and each sample then also
// writes a digest of the full projection and of the enumerated moves
// into the move log: two builds whose logs match made the same moves
// AND showed the same views and offered the same moves at every sample.
// It also pins the engine's entry and layer clock to a per-game counter
// (perfFixClock), because some IDs hash a clock stamp (#10326).
func TestPerfBigBoardTable(t *testing.T) {
	if os.Getenv("BOTARENA_PERF") == "" {
		t.Skip("big-board table measurement: set BOTARENA_PERF=1 to run")
	}
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		t.Skip("needs CMDCTRL_SCRYFALL_DUMP: the decks are built from the real catalog")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatalf("load %s: %v", dump, err)
	}
	tables := []struct {
		name  string
		decks []string
	}{
		{"tokens", WideStrengthTables[0]},
		{"aristocrats", DefaultStrengthTables[2]},
		{"wide", WideStrengthTables[1]},
		{"precon-tokens", PreconStrengthTables[0]},
	}
	if s := os.Getenv("BOTARENA_PERF_TABLES"); s != "" {
		want := strings.Split(s, ",")
		tables = slices.DeleteFunc(tables, func(tb struct {
			name  string
			decks []string
		}) bool {
			return !slices.Contains(want, tb.name)
		})
	}
	seeds := []uint64{47000, 47001, 47002}
	if s := os.Getenv("BOTARENA_PERF_SEEDS"); s != "" {
		seeds = seeds[:0]
		for _, f := range strings.Split(s, ",") {
			n, err := strconv.ParseUint(strings.TrimSpace(f), 10, 64)
			if err != nil {
				t.Fatalf("BOTARENA_PERF_SEEDS: %v", err)
			}
			seeds = append(seeds, n)
		}
	}
	turns := 30
	if s := os.Getenv("BOTARENA_PERF_TURNS"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("BOTARENA_PERF_TURNS: %v", err)
		}
		turns = n
	}
	minBoard := 40
	if s := os.Getenv("BOTARENA_PERF_MIN_BOARD"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("BOTARENA_PERF_MIN_BOARD: %v", err)
		}
		minBoard = n
	}

	fixedIDs := os.Getenv("BOTARENA_PERF_FIXED_IDS") != ""
	if fixedIDs {
		t.Cleanup(func() { uuid.SetRand(nil) })
		restoreClock := perfFixClock(0)
		t.Cleanup(func() { restoreClock() })
	}
	var total perfSamples
	for _, tb := range tables {
		var tableSamples perfSamples
		for _, seed := range seeds {
			var seats []SeatSpec
			for _, d := range tb.decks {
				seats = append(seats, SeatSpec{Tier: tiers.Heuristic, Deck: d})
			}
			cfg := Config{Seats: seats, Games: 1, Seed: seed, TurnBudget: turns, Wall: 20 * time.Minute, Lockstep: true, Index: idx}
			if fixedIDs {
				var rs [32]byte
				rs[0], rs[1] = byte(seed), byte(seed>>8)
				uuid.SetRand(rand.NewChaCha8(rs))
				perfFixClock(seed)
			}
			s, moves := perfPlay(t, cfg, seed, minBoard, fixedIDs)
			t.Logf("%s seed %d: %s", tb.name, seed, s.line())
			if p := os.Getenv("BOTARENA_PERF_MOVES"); p != "" {
				path := fmt.Sprintf("%s.%s.%d", p, tb.name, seed)
				if err := os.WriteFile(path, []byte(strings.Join(moves, "\n")+"\n"), 0o644); err != nil {
					t.Fatalf("write move log: %v", err)
				}
			}
			tableSamples.add(s)
		}
		t.Logf("TABLE %s: %s", tb.name, tableSamples.line())
		total.add(tableSamples)
	}
	t.Logf("TOTAL: %s", total.line())
}

type perfSamples struct {
	botWindow, decide, view, enum, humanWait []time.Duration
	maxBoard                                 int
	moves                                    int
	play                                     time.Duration
}

func (s *perfSamples) add(o perfSamples) {
	s.botWindow = append(s.botWindow, o.botWindow...)
	s.decide = append(s.decide, o.decide...)
	s.view = append(s.view, o.view...)
	s.enum = append(s.enum, o.enum...)
	s.humanWait = append(s.humanWait, o.humanWait...)
	s.maxBoard = max(s.maxBoard, o.maxBoard)
	s.moves += o.moves
	s.play += o.play
}

func perfPct(d []time.Duration, p float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	c := slices.Clone(d)
	slices.Sort(c)
	i := int(p * float64(len(c)-1))
	return c[i]
}

func perfMean(d []time.Duration) time.Duration {
	if len(d) == 0 {
		return 0
	}
	var sum time.Duration
	for _, x := range d {
		sum += x
	}
	return sum / time.Duration(len(d))
}

func (s perfSamples) line() string {
	f := func(name string, d []time.Duration) string {
		return fmt.Sprintf("%s n=%d mean=%s p50=%s p95=%s", name, len(d),
			perfMean(d).Round(10*time.Microsecond), perfPct(d, 0.5).Round(10*time.Microsecond), perfPct(d, 0.95).Round(10*time.Microsecond))
	}
	return fmt.Sprintf("play=%s moves=%d maxBoard=%d | %s | %s | %s | %s | %s",
		s.play.Round(time.Millisecond), s.moves, s.maxBoard,
		f("botWindow", s.botWindow), f("decide", s.decide), f("view", s.view), f("enum", s.enum), f("humanWait", s.humanWait))
}

// perfFixClockBase is where a fixed clock starts: an instant in 2026,
// so a stamp still reads as UnixNano and is never 0 (the engine's "not
// on the battlefield").
const perfFixClockBase int64 = 1_790_000_000_000_000_000

// perfFixClock pins the engine's clock (game.SetClockForTest) to a
// counter that starts at perfFixClockBase plus the seed's offset and
// steps 1000 ns a call, and returns what puts the real clock back. The
// engine stamps battlefield entries and layer effects with that clock,
// and an ID can hash a stamp: the earthbend return trigger's does
// (earthbendReturnTriggerID), so with the wall clock its view digest
// differed between two runs of one build (#10326). A counter keeps
// every stamp's order, which is all the engine reads from it besides
// that hash. Calling it again only resets the counter, so each game
// starts from its own seed's base, as the UUID stream does.
func perfFixClock(seed uint64) (restore func()) {
	perfFixClockNow.Store(perfFixClockBase + int64(seed%1_000_000)*1_000_000_000)
	if perfFixClockRestore == nil {
		perfFixClockRestore = game.SetClockForTest(func() int64 { return perfFixClockNow.Add(1000) })
	}
	return func() {
		if perfFixClockRestore != nil {
			perfFixClockRestore()
			perfFixClockRestore = nil
		}
	}
}

var (
	perfFixClockNow     atomic.Int64
	perfFixClockRestore func()
)

// perfClock is a wall-clock timestamp in a marshalled view: the one
// thing two runs of the same lockstep game legitimately differ in.
var perfClock = regexp.MustCompile(`"\d{4}-\d{2}-\d{2}T[0-9:.]+(Z|[+-]\d{2}:\d{2})"`)

var perfUUID = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// perfObserver records each window's move log line, IDs canonised as
// the lockstep tests do. One for the table; perfSeatObs is its per-seat
// face, which also counts the seat's windows and keeps a bot seat's
// Decide latency.
type perfObserver struct {
	mu    sync.Mutex
	ids   map[string]string
	moves []string
}

func (o *perfObserver) canon(id string) string {
	if c, ok := o.ids[id]; ok {
		return c
	}
	c := fmt.Sprintf("#%d", len(o.ids))
	o.ids[id] = c
	return c
}

type perfSeatObs struct {
	o     *perfObserver
	human bool
	count *int
	lat   *[]time.Duration
}

func (s perfSeatObs) Observe(ev aiseat.DecisionEvent) {
	o := s.o
	o.mu.Lock()
	defer o.mu.Unlock()
	params := ""
	if ev.Index >= 0 && ev.Index < len(ev.Input.Moves) {
		params = perfUUID.ReplaceAllStringFunc(string(ev.Input.Moves[ev.Index].Params), o.canon)
	}
	o.moves = append(o.moves, fmt.Sprintf("%s seq=%d applied=%v %q %s {%s}",
		o.canon(ev.Seat.String()), ev.Seq, ev.Applied, ev.Label, params, ev.Reason))
	*s.count++
	if !s.human {
		*s.lat = append(*s.lat, ev.Latency)
	}
}

// perfPlay is Play's lockstep path with clocks on it: the same deal,
// the same seats, the same stepping order.
func perfPlay(t testing.TB, cfg Config, seed uint64, minBoard int, digests bool) (perfSamples, []string) {
	return perfPlayChecked(t, cfg, seed, minBoard, digests, nil)
}

// perfPlayChecked is perfPlay with afterCommit called after every step
// that committed a move (outside the clocks); the game stops when it
// returns true.
func perfPlayChecked(t testing.TB, cfg Config, seed uint64, minBoard int, digests bool, afterCommit func(g *game.Game) bool) (perfSamples, []string) {
	t.Helper()
	cfg = cfg.withDefaults()
	n := len(cfg.Seats)
	order := Order(n, 0, false)
	g := game.NewGame()
	for pos := 0; pos < n; pos++ {
		spec := cfg.Seats[order[pos]]
		list, err := seatDeck(cfg, spec)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("%s%d", spec.Label(), pos), list); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.StartWithFirstPlayerRoll(rand.New(rand.NewPCG(seed, seed+1))); err != nil {
		t.Fatal(err)
	}
	room := ws.NewRoom(g, cfg.Log, "")
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Wall)
	defer cancel()

	obs := &perfObserver{ids: map[string]string{}}
	var s perfSamples
	counts := make([]int, n)
	runners := make([]*aiseat.Runner, 0, n)
	const human = 3
	for pos, p := range g.Seats {
		pol, _, err := newSeat(cfg, cfg.Seats[order[pos]], seed, pos)
		if err != nil {
			t.Fatal(err)
		}
		rc := cfg.Runner
		if rc.MaxThink <= 0 {
			rc.MaxThink = cfg.Seats[order[pos]].Tier.RunnerConfigWith(cfg.MaxThink).MaxThink
		}
		rc.Observer = perfSeatObs{o: obs, human: pos == human, count: &counts[pos], lat: &s.decide}
		runners = append(runners, aiseat.NewStepped(room, p.ID, pol, rc, cfg.Log))
	}

	started := time.Now()
	var probes time.Duration
	var wait time.Duration
	botCommitted := false
	lastSampleSeq := uint64(0)
	for {
		snap := g.Snapshot()
		if snap.State != game.StateActive || snap.Turn.Round > cfg.TurnBudget || ctx.Err() != nil {
			break
		}
		before := room.Seq()
		for i, r := range runners {
			c0 := counts[i]
			seqBefore := room.Seq()
			t0 := time.Now()
			r.Step(ctx)
			el := time.Since(t0)
			decided := counts[i] - c0
			if i == human {
				if decided > 0 {
					if botCommitted {
						s.humanWait = append(s.humanWait, wait)
					}
					wait, botCommitted = 0, false
				}
			} else {
				wait += el
				if decided > 0 {
					botCommitted = true
					per := el / time.Duration(decided)
					for k := 0; k < decided; k++ {
						s.botWindow = append(s.botWindow, per)
					}
				}
			}
			if g.CurrentState() != game.StateActive {
				break
			}
			if afterCommit != nil && room.Seq() != seqBefore {
				p0 := time.Now()
				stop := afterCommit(g)
				probes += time.Since(p0)
				if stop {
					cancel()
					break
				}
			}
			// Probes: a full projection and the priority seat's
			// enumeration, every 8th commit on a big board.
			if seq := room.Seq(); seq >= lastSampleSeq+8 {
				p0 := time.Now()
				var board int
				var prio = g.Seats[0].ID
				g.ReadSnapshot(func() {
					board = len(g.Battlefield.Cards)
					if h := g.Turn.PriorityHolder; h >= 0 && h < len(g.Seats) {
						prio = g.Seats[h].ID
					}
				})
				s.maxBoard = max(s.maxBoard, board)
				if board >= minBoard {
					lastSampleSeq = seq
					v0 := time.Now()
					view := protocol.ViewOfGame(g)
					s.view = append(s.view, time.Since(v0))
					e0 := time.Now()
					// A fresh enumeration (EnumerateFor may answer
					// from the view's shared one: legal/shared_enumeration.go).
					moves := legal.EnumerateForWithOptions(g, prio, legal.Options{})
					s.enum = append(s.enum, time.Since(e0))
					if digests {
						vb, err := json.Marshal(view)
						if err != nil {
							t.Fatalf("marshal view: %v", err)
						}
						vb = perfClock.ReplaceAll(vb, []byte(`"T"`))
						if dir := os.Getenv("BOTARENA_PERF_VIEWDUMP"); dir != "" {
							_ = os.WriteFile(fmt.Sprintf("%s/%d.json", dir, seq), vb, 0o644)
						}
						mb, err := json.Marshal(moves)
						if err != nil {
							t.Fatalf("marshal moves: %v", err)
						}
						obs.mu.Lock()
						obs.moves = append(obs.moves, fmt.Sprintf("sample seq=%d board=%d view=%x moves=%x",
							seq, board, sha256.Sum256(vb), sha256.Sum256(mb)))
						obs.mu.Unlock()
					}
				}
				probes += time.Since(p0)
			}
		}
		if g.CurrentState() != game.StateActive {
			break
		}
		if room.Seq() == before {
			t.Logf("seed %d: stalled", seed)
			break
		}
	}
	cancel()
	for _, r := range runners {
		<-r.Done()
	}
	s.play = time.Since(started) - probes
	obs.mu.Lock()
	moves := slices.Clone(obs.moves)
	obs.mu.Unlock()
	s.moves = len(moves)
	return s, moves
}

// BenchmarkPerf3BigBoardCommit is what one commit costs the table on a
// big board (#3615, perf3): the room's view rebuild, and then the four
// seats' "has this seat a decision?" asks of the same state, as the
// runners make them. The tokens table at seed 47004 is played lockstep
// to its first board of 150 permanents (Exotic Orchard and Reflecting
// Pool among them); each iteration takes a write lock first, so every
// view is built for a new generation as after a real commit. Needs
// CMDCTRL_SCRYFALL_DUMP:
//
//	CMDCTRL_SCRYFALL_DUMP=<dump> go test ./internal/botarena/ -run '^$' -bench Perf3BigBoard
func BenchmarkPerf3BigBoardCommit(b *testing.B) {
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		b.Skip("needs CMDCTRL_SCRYFALL_DUMP: the decks are built from the real catalog")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		b.Fatalf("load %s: %v", dump, err)
	}
	var seats []SeatSpec
	for _, d := range WideStrengthTables[0] {
		seats = append(seats, SeatSpec{Tier: tiers.Heuristic, Deck: d})
	}
	cfg := Config{Seats: seats, Games: 1, Seed: 47004, TurnBudget: 40, Wall: 20 * time.Minute, Lockstep: true, Index: idx}
	var big *game.Game
	perfPlayChecked(b, cfg, 47004, 1<<30, false, func(g *game.Game) bool {
		var n int
		g.ReadSnapshot(func() { n = len(g.Battlefield.Cards) })
		if n >= 150 {
			big = g
			return true
		}
		return false
	})
	if big == nil {
		b.Fatal("the game never reached 150 permanents")
	}
	g := big
	b.Run("view", func(b *testing.B) {
		for b.Loop() {
			g.WithWriteLock(func() {})
			_ = protocol.ViewOfGame(g)
		}
	})
	b.Run("view+seat-asks", func(b *testing.B) {
		for b.Loop() {
			g.WithWriteLock(func() {})
			_ = protocol.ViewOfGame(g)
			for _, p := range g.Seats {
				_ = legal.EnumerateFor(g, p.ID)
			}
		}
	})
}
