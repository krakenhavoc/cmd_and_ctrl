package botarena

import (
	"fmt"
	"math"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// report.go is ADR 0052's report block: the thing a run is FOR.
//
// The shape is fixed on purpose. Every PR in the Part 2 sequence
// pastes one of these into its description, and the whole point of
// the exercise is that two of them can be read side by side — which
// only works if the same numbers are in the same places.
//
// Three things are reported about every policy and none of them is
// optional:
//
//   - the win rate WITH an interval and WITH the null rate. "assisted
//     won 30% of a four-seat table" is not a result; the null is 25%
//     and ten games cannot tell them apart. Wilson is the interval
//     that behaves at the small n and the extreme p this harness
//     lives at — a normal-approximation interval on 0 wins from 10
//     games is [0, 0], which is a confident statement of something
//     false.
//   - the funnel. A model tier whose every window fell back to Layer
//     B has a win rate identical to the heuristic's and a completely
//     different explanation.
//   - the tails. A p50 says nothing about a seat that hangs the table
//     twice a game.

// DefaultZ is the 95% two-sided normal quantile.
const DefaultZ = 1.96

// Wilson is the Wilson score interval for wins out of n at z
// standard deviations.
//
// Why not the textbook p ± z·sqrt(p(1−p)/n): at the sample sizes an
// arena run can afford (10 games, sometimes 4) and the proportions it
// produces (0, 1, or something near the 1/seats null), the normal
// approximation is wrong in the direction that matters. It gives a
// zero-width interval at p = 0 and p = 1, and intervals that run
// outside [0,1] near them. Wilson is derived by inverting the score
// test instead, never leaves [0,1], and has a sane width at 0 wins —
// 0 of 10 comes back [0, 0.28], which is the honest statement that
// ten games have not ruled out a 25% policy.
//
// n == 0 returns the whole range: no games is no evidence.
func Wilson(wins, n int, z float64) (lo, hi float64) {
	if n <= 0 {
		return 0, 1
	}
	if z <= 0 {
		z = DefaultZ
	}
	nf := float64(n)
	p := float64(wins) / nf
	z2 := z * z
	denom := 1 + z2/nf
	centre := (p + z2/(2*nf)) / denom
	margin := z * math.Sqrt(p*(1-p)/nf+z2/(4*nf*nf)) / denom
	lo, hi = centre-margin, centre+margin
	return clamp01(lo), clamp01(hi)
}

func clamp01(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 1:
		return 1
	default:
		return v
	}
}

// TurnPercentiles is the nearest-rank distribution of a run's game
// lengths. It is not aiseat.Percentiles because a turn count is not a
// duration, and a report that prints "turns p50: 47ns" is a report
// nobody trusts the rest of.
type TurnPercentiles struct {
	Count int `json:"count"`
	P50   int `json:"p50"`
	P99   int `json:"p99"`
	Max   int `json:"max"`
}

// turnPercentiles reuses aiseat's nearest-rank implementation by
// borrowing its type for the arithmetic — one definition of "p99",
// not two that drift.
func turnPercentiles(turns []int) TurnPercentiles {
	if len(turns) == 0 {
		return TurnPercentiles{}
	}
	d := make([]time.Duration, 0, len(turns))
	for _, t := range turns {
		d = append(d, time.Duration(t))
	}
	p := aiseat.PercentilesOf(d)
	return TurnPercentiles{Count: p.Count, P50: int(p.P50), P99: int(p.P99), Max: int(p.Max)}
}

func medianInt(v []int) int {
	if len(v) == 0 {
		return 0
	}
	s := append([]int(nil), v...)
	sort.Ints(s)
	return s[(len(s)-1)/2]
}

// PolicyTotals is everything one policy did across a run.
//
// Games counts SEAT-games, not games: two heuristic seats in one
// four-seat game is two games of evidence about the heuristic, and
// Wins+Losses+Draws == Games.
type PolicyTotals struct {
	Policy string `json:"policy"`
	// Deck is the contestant's deck in Summary.PerContestant, and empty
	// in Summary.PerPolicy, which folds every deck a policy played.
	Deck  string `json:"deck,omitempty"`
	Games int    `json:"games"`
	// Decided is the seat-games that produced a single survivor:
	// Wins+Losses, which is Games minus Draws. It is the win rate's
	// denominator — see WinRate.
	Decided int `json:"decided"`
	Wins    int `json:"wins"`
	Losses  int `json:"losses"`
	// Draws are the seat-games nobody won: the turn budget ran out,
	// the wall clock did, the table stalled, or several seats were
	// still alive at the end.
	Draws int `json:"draws"`
	// Stalled counts SEAT-games in stalled games, not games — two
	// heuristic seats in one stalled four-seat game is 2 here and 1
	// in Summary.Stalls(). The report's column says so.
	Stalled int `json:"stalled"`
	// WinRate is Wins/DECIDED, not Wins/Games, and CILow/CIHigh are
	// its Wilson 95% interval on the same denominator. Null is what a
	// seat wins by chance at this table size (1/seats).
	//
	// The denominator is the whole point. Null is P(win | somebody
	// won): on a four-seat table exactly one of the four chairs takes
	// a decided game, so the four rates sum to 1 and 1/seats is the
	// no-skill rate. Undecided games produce no winner at all, so
	// counting them in the denominator scales every policy's rate
	// down by the decided fraction while leaving Null where it is. On
	// a run where 40% of games hit the turn budget, every policy's
	// ceiling would be 0.60, a policy winning 45% of the games that
	// ended would report 27%, and `beats null` would say no about a
	// policy that is beating chance by 20 points. Games, Draws and
	// Stalled stay in the table so the undecided share is visible
	// rather than hidden in a denominator.
	WinRate float64 `json:"win_rate"`
	CILow   float64 `json:"ci_low"`
	CIHigh  float64 `json:"ci_high"`
	Null    float64 `json:"null"`

	Turns          TurnPercentiles    `json:"turns"`
	Decision       aiseat.Percentiles `json:"decision_latency"`
	ModelCall      aiseat.Percentiles `json:"model_call_latency"`
	PromptBytesP50 int                `json:"prompt_bytes_p50,omitempty"`

	Funnel model.Stats      `json:"funnel"`
	Runner aiseat.Stats     `json:"runner"`
	Meter  rules.MeterStats `json:"meter"`

	// TurnMana is ADR 0136 §8's stranded mana and plan misses, summed
	// over the seat-games (turnmana.go).
	TurnMana TurnMana `json:"turn_mana"`
	// Opening is the mulligans, kept hands and land drops on own turns
	// 2–4, summed over the seat-games (opening.go).
	Opening Opening `json:"opening"`
}

// Beats reports whether the whole interval is above the null rate —
// the only honest way to say "this policy is stronger than chance"
// from a handful of games.
//
// Decided, not Games: the interval is on decided seat-games and Null
// is P(win | somebody won), so those are the two numbers on the same
// scale. A run in which nothing was decided has no evidence and
// beats nothing.
func (t PolicyTotals) Beats() bool { return t.Decided > 0 && t.CILow > t.Null }

// GameDigest is one line about one game, for the summary. The full
// GameResult goes to games.jsonl; this is what fits in a table.
type GameDigest struct {
	Seed    uint64        `json:"seed"`
	GameID  uuid.UUID     `json:"game_id"`
	Turns   int           `json:"turns"`
	State   game.State    `json:"state"`
	Winner  string        `json:"winner,omitempty"`
	Elapsed time.Duration `json:"elapsed_ns"`
	Stalled bool          `json:"stalled,omitempty"`
}

func digest(r GameResult) GameDigest {
	return GameDigest{
		Seed: r.Seed, GameID: r.GameID, Turns: r.Turns, State: r.State,
		Winner: r.WinnerLabel(), Elapsed: r.Elapsed, Stalled: r.Stalled,
	}
}

// ConfigSummary is what the run was, recorded next to what it found.
// ADR 0052's "record with each run" list, minus the model's quant,
// which no API exposes and an operator writes into Note.
type ConfigSummary struct {
	Seats    []SeatSpec `json:"seats"`
	Games    int        `json:"games"`
	Seed     uint64     `json:"seed"`
	Rotate   bool       `json:"rotate"`
	Lockstep bool       `json:"lockstep"` // Config.Lockstep: did the seeds fix the games, or only the deals?
	// Emperor is Config.Emperor: the run played Emperor tables (ADR 0250).
	Emperor bool `json:"emperor,omitempty"`
	// Star is Config.Star: the run played Star tables (ADR 0252).
	Star       bool          `json:"star,omitempty"`
	TurnBudget int           `json:"turn_budget"`
	Wall       time.Duration `json:"wall_ns"`
	Stall      time.Duration `json:"stall_ns"`
	MaxThink   time.Duration `json:"max_think_ns"`
	// Think and MaxTokens are Config's own: whether the model seats
	// were let think, and the reply budget they were given (#2196).
	Think       bool   `json:"think,omitempty"`
	MaxTokens   int    `json:"max_tokens,omitempty"`
	Routine     string `json:"routine_model,omitempty"`
	Frontier    string `json:"frontier_model,omitempty"`
	Endpoint    string `json:"endpoint,omitempty"`
	HasIndex    bool   `json:"has_scryfall_index"`
	DecisionLog string `json:"decision_log_dir,omitempty"`
	ReplayDir   string `json:"replay_dir,omitempty"`
	// Revision is the build's VCS revision, stamped by the Go
	// toolchain. It answers "which prompt was this?" without anybody
	// having to remember to write it down.
	Revision string `json:"revision,omitempty"`
	// Note is free-form: the model's quantisation, what was being
	// tested, whatever the next reader will wish had been recorded.
	Note string `json:"note,omitempty"`
	// Temperature is Config's own; absent when none was sent.
	Temperature *float64 `json:"temperature,omitempty"`
	// Chairs is the seating this run produced: Chairs[k][p] is how
	// many games contestant k spent in chair p. Recorded because
	// rotation balances turn order only over a whole number of
	// rotations, and a run nobody can audit on that point is a run
	// whose headline number carries an unknown turn-order bias.
	Chairs [][]int `json:"chair_histogram,omitempty"`
	// ChairWarning is ChairBalanceWarning's verdict on this run, empty
	// when the seating is balanced.
	ChairWarning string `json:"chair_warning,omitempty"`
}

func describeConfig(cfg Config) ConfigSummary {
	c := ConfigSummary{
		Seats: append([]SeatSpec(nil), cfg.Seats...), Games: cfg.Games, Seed: cfg.Seed,
		Rotate: cfg.Rotate, Lockstep: cfg.Lockstep, TurnBudget: cfg.TurnBudget, Wall: cfg.Wall, Stall: cfg.Stall,
		MaxThink: cfg.MaxThink, Think: cfg.Think, MaxTokens: cfg.MaxTokens,
		Routine: cfg.Models.Routine, Frontier: frontierOf(cfg),
		HasIndex: cfg.Index != nil, ReplayDir: cfg.ReplayDir, Revision: revision(), Note: cfg.Note, Temperature: cfg.Temperature,
		Emperor: cfg.Emperor, Star: cfg.Star,
	}
	if cfg.DecisionLog != nil {
		c.DecisionLog = cfg.DecisionLog.Dir()
	}
	if u, ok := cfg.Client.(interface{ URL() string }); ok {
		c.Endpoint = u.URL()
	}
	return c
}

// Schedule names a run's seat schedule the way the report and
// `boteval arena` print it: "lockstep" (a seed is a game) or
// "concurrent" (a seed is a deal).
func Schedule(lockstep bool) string {
	if lockstep {
		return "lockstep"
	}
	return "concurrent"
}

// frontierOf mirrors tiers.Models' own rule: a deployment that set
// one model id is running one model, and a report that says
// "frontier: —" about it is reporting a gap that is not there.
func frontierOf(cfg Config) string {
	if cfg.Models.Frontier != "" {
		return cfg.Models.Frontier
	}
	return cfg.Models.Routine
}

func revision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			return s.Value
		}
	}
	return ""
}

// DecisionLogTotals is the decision log's own tally across a run.
//
// It is in the report because the writer is asynchronous and drops
// rather than blocks a bot seat, so a corpus can have holes in it and
// nothing else would say so. Dropped > 0 means the position suite
// harvested from this run is missing windows: DroppedQueue is the
// seats outrunning the writer, DroppedCap the per-game byte cap,
// DroppedError a marshal or write that failed.
type DecisionLogTotals struct {
	Records      int64 `json:"records"`
	Dropped      int64 `json:"dropped"`
	DroppedQueue int64 `json:"dropped_queue"`
	DroppedCap   int64 `json:"dropped_cap"`
	DroppedError int64 `json:"dropped_error"`
	Bytes        int64 `json:"bytes"`
}

// Add folds one game's stats in.
func (t *DecisionLogTotals) Add(s decisionlog.Stats) {
	t.Records += s.Records
	t.Dropped += s.Dropped
	t.DroppedQueue += s.DroppedQueue
	t.DroppedCap += s.DroppedCap
	t.DroppedError += s.DroppedError
	t.Bytes += s.Bytes
}

// Summary is a whole run.
type Summary struct {
	Config    ConfigSummary            `json:"config"`
	Started   time.Time                `json:"started"`
	Elapsed   time.Duration            `json:"elapsed_ns"`
	Games     []GameDigest             `json:"games"`
	PerPolicy map[string]*PolicyTotals `json:"per_policy"`
	// PerContestant is the Play table again, one row per policy AND
	// deck (ADR 0126 §1 item 1): four heuristic seats on four decks are
	// one PerPolicy row and four rows here. Sorted by policy, then deck.
	PerContestant []*PolicyTotals `json:"per_contestant"`
	// Cards is the Cards section (ADR 0126 §1 item 2), one entry per
	// contestant, and Canaries is ADR 0126's acceptance-bar cards read
	// off it (A2's mana rocks and dorks, A3's six named canaries).
	Cards    []ContestantCards `json:"cards"`
	Canaries []CanaryResult    `json:"canaries"`
	// DecisionLog is the writer's tally, zero when no log was on.
	DecisionLog DecisionLogTotals `json:"decision_log"`
	// Autopass is #4734 slice 8's smart auto-pass measurement, nil
	// unless Config.Autopass was on.
	Autopass *AutopassReport `json:"autopass,omitempty"`
	// Teams is a Two-Headed Giant run's team tally (teams.go), nil at
	// any other table.
	Teams *TeamSummary `json:"teams,omitempty"`
	// Star is a Star run's tally (star.go, ADR 0252): nil otherwise.
	Star *StarSummary `json:"star,omitempty"`
}

// Policies returns the tally keys in a stable order: most games
// first, then alphabetically.
func (s Summary) Policies() []string {
	out := make([]string, 0, len(s.PerPolicy))
	for k := range s.PerPolicy {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := s.PerPolicy[out[i]], s.PerPolicy[out[j]]
		if a.Games != b.Games {
			return a.Games > b.Games
		}
		return out[i] < out[j]
	})
	return out
}

// Stalls counts the games that stopped committing moves.
func (s Summary) Stalls() int {
	n := 0
	for _, g := range s.Games {
		if g.Stalled {
			n++
		}
	}
	return n
}

// WallPerGame is the mean wall clock a game took.
func (s Summary) WallPerGame() time.Duration {
	if len(s.Games) == 0 {
		return 0
	}
	var total time.Duration
	for _, g := range s.Games {
		total += g.Elapsed
	}
	return total / time.Duration(len(s.Games))
}

// runAcc is everything Run folds a game into: the Play table by
// policy and by contestant, and the Cards section.
type runAcc struct {
	policy     *accumulator
	contestant *accumulator
	cards      *cardsAcc
}

func newRunAcc(seats int) *runAcc {
	byDeck := newAccumulator(seats)
	byDeck.byDeck = true
	return &runAcc{policy: newAccumulator(seats), contestant: byDeck, cards: newCardsAcc()}
}

// twoHeadedGiant makes the run's Play tables count a team's win as each
// of its seats' (accumulator.teams, #8598).
func (a *runAcc) twoHeadedGiant() { a.teamTable(TwoHeadedGiantSeats / 2) }

// emperor is twoHeadedGiant for an Emperor run of `teams` teams (#9996):
// a team's win is each of its seats', whoever of them is still in.
func (a *runAcc) emperor(teams int) { a.teamTable(teams) }

func (a *runAcc) teamTable(teams int) {
	a.policy.teams, a.contestant.teams = teams, teams
}

// star marks a Star run (star.go): a shared Star win is each winner's.
func (a *runAcc) star() {
	a.policy.star, a.contestant.star = true, true
}

func (a *runAcc) add(r GameResult) {
	a.policy.add(r)
	a.contestant.add(r)
	a.cards.add(r)
}

// fill writes the run's tables into sum.
func (a *runAcc) fill(sum *Summary, seats int) {
	sum.PerPolicy = a.policy.totals(seats)
	sum.PerContestant = make([]*PolicyTotals, 0, len(a.contestant.per))
	for _, t := range a.contestant.totals(seats) {
		sum.PerContestant = append(sum.PerContestant, t)
	}
	sort.Slice(sum.PerContestant, func(i, j int) bool {
		x, y := sum.PerContestant[i], sum.PerContestant[j]
		if x.Policy != y.Policy {
			return x.Policy < y.Policy
		}
		return x.Deck < y.Deck
	})
	sum.Cards = a.cards.totals()
	sum.Canaries = canaries(sum.Cards)
}

// accumulator folds GameResults into PolicyTotals.
type accumulator struct {
	seats  int
	per    map[string]*policyAcc
	stalls map[string]int
	// byDeck keys the tally by policy AND deck: the per-contestant
	// table rather than the per-policy one.
	byDeck bool
	// teams is a team run's team count, 0 at a free-for-all: a Two-Headed
	// Giant run (Config.TwoHeadedGiant) has 2 and an Emperor run
	// (Config.Emperor, #9996) its EffectiveEmperorTeams. A game is decided
	// when a team wins, every seat of that team wins, and the null rate is
	// one in the team count, not one in the seats.
	teams int
	// star is a Star run (Config.Star, ADR 0252): two players whose last
	// enemies leave together both win (GameResult.Winners), so a shared
	// win is decided, a win for each of them and a loss for the rest,
	// rather than a draw.
	star bool
}

type policyAcc struct {
	totals      PolicyTotals
	turns       []int
	decision    []time.Duration
	modelCall   []time.Duration
	promptBytes []int
}

func newAccumulator(seats int) *accumulator {
	return &accumulator{seats: seats, per: map[string]*policyAcc{}, stalls: map[string]int{}}
}

func (a *accumulator) add(r GameResult) {
	for _, s := range r.Seats {
		key := s.Spec.Label()
		if a.byDeck {
			key += "\x00" + s.Spec.Deck
		}
		p := a.per[key]
		if p == nil {
			p = &policyAcc{}
			p.totals.Policy = s.Spec.Label()
			if a.byDeck {
				p.totals.Deck = s.Spec.Deck
			}
			a.per[key] = p
		}
		t := &p.totals
		t.Games++
		switch {
		case a.teams > 0:
			// Two-Headed Giant (#8598) and Emperor (#9996): a team wins
			// together, so each of its seats has won and each of the other
			// teams' has lost.
			switch w := TeamWinner(r); {
			case w == 0:
				t.Draws++
			case teamOfResult(r, s.Position) == w:
				t.Wins++
			default:
				t.Losses++
			}
		case a.star && r.Winner < 0 && len(r.Winners) > 0:
			if slices.Contains(r.Winners, s.Position) {
				t.Wins++
			} else {
				t.Losses++
			}
		case r.Winner < 0:
			t.Draws++
		case s.Position == r.Winner:
			t.Wins++
		default:
			t.Losses++
		}
		if r.Stalled {
			t.Stalled++
		}
		p.turns = append(p.turns, r.Turns)
		t.TurnMana.add(s.TurnMana)
		t.Opening.add(s.Opening)
		mergeRunner(&t.Runner, s.Runner)
		mergeMeter(&t.Meter, s.Meter)
		if s.Funnel != nil {
			mergeFunnel(&t.Funnel, *s.Funnel)
		}
		if s.raw != nil {
			s.raw.mu.Lock()
			p.decision = append(p.decision, s.raw.decision...)
			p.modelCall = append(p.modelCall, s.raw.modelCall...)
			p.promptBytes = append(p.promptBytes, s.raw.promptBytes...)
			s.raw.mu.Unlock()
		}
	}
}

func (a *accumulator) totals(seats int) map[string]*PolicyTotals {
	out := make(map[string]*PolicyTotals, len(a.per))
	null := 0.0
	if seats > 0 {
		null = 1 / float64(seats)
	}
	if a.teams > 0 {
		null = 1 / float64(a.teams)
	}
	for k, p := range a.per {
		t := p.totals
		// Decided rather than counted: it is Games minus the
		// undecided ones by construction, so it cannot drift from the
		// three counters above it.
		t.Decided = t.Wins + t.Losses
		if t.Decided > 0 {
			t.WinRate = float64(t.Wins) / float64(t.Decided)
		}
		t.CILow, t.CIHigh = Wilson(t.Wins, t.Decided, DefaultZ)
		t.Null = null
		t.Turns = turnPercentiles(p.turns)
		t.Decision = aiseat.PercentilesOf(p.decision)
		t.ModelCall = aiseat.PercentilesOf(p.modelCall)
		t.PromptBytesP50 = medianInt(p.promptBytes)
		t.Runner.Latency = t.Decision
		total := t
		out[k] = &total
	}
	return out
}

func mergeRunner(dst *aiseat.Stats, s aiseat.Stats) {
	dst.Decisions += s.Decisions
	dst.Applied += s.Applied
	dst.Rejected += s.Rejected
	dst.Fallbacks += s.Fallbacks
	dst.Passes += s.Passes
	dst.Improvisations += s.Improvisations
	dst.ImprovRefused += s.ImprovRefused
	// #735: a run's spend is the sum of its games'. Folded here
	// rather than recomputed from the funnel stats so that one
	// definition of "what this cost" reaches summary.json.
	dst.Spend = dst.Spend.Add(s.Spend)
	// Bounded: the rejection list is evidence, not a tally, and a
	// hundred-game run would otherwise carry thousands of them into
	// summary.json.
	for _, r := range s.Rejections {
		if len(dst.Rejections) >= 32 {
			break
		}
		dst.Rejections = append(dst.Rejections, r)
	}
}

func mergeMeter(dst *rules.MeterStats, s rules.MeterStats) {
	dst.Windows += s.Windows
	dst.Absorbed += s.Absorbed
	if len(s.ByRule) > 0 && dst.ByRule == nil {
		dst.ByRule = map[string]int64{}
	}
	for k, v := range s.ByRule {
		dst.ByRule[k] += v
	}
}

func mergeFunnel(dst *model.Stats, s model.Stats) {
	dst.Windows += s.Windows
	dst.Escalated += s.Escalated
	dst.ModelCalls += s.ModelCalls
	dst.ModelTimeouts += s.ModelTimeouts
	dst.ModelLatency += s.ModelLatency
	if s.MaxModelLatency > dst.MaxModelLatency {
		dst.MaxModelLatency = s.MaxModelLatency
	}
	dst.Usage.InputTokens += s.Usage.InputTokens
	dst.Usage.OutputTokens += s.Usage.OutputTokens
	dst.Usage.CacheReadTokens += s.Usage.CacheReadTokens
	dst.Usage.CacheWriteTokens += s.Usage.CacheWriteTokens
	dst.Usage.CachedPromptTokens += s.Usage.CachedPromptTokens
	dst.ByLayer = mergeCounts(dst.ByLayer, s.ByLayer)
	dst.ByEscalation = mergeCounts(dst.ByEscalation, s.ByEscalation)
	dst.ByFallback = mergeCounts(dst.ByFallback, s.ByFallback)
	dst.ByPick = mergeCounts(dst.ByPick, s.ByPick)
	dst.ReasoningReplies += s.ReasoningReplies
	dst.ReasoningChars += s.ReasoningChars
	dst.PromptTruncations += s.PromptTruncations
}

func mergeCounts(dst, src map[string]int64) map[string]int64 {
	if len(src) == 0 {
		return dst
	}
	if dst == nil {
		dst = map[string]int64{}
	}
	for k, v := range src {
		dst[k] += v
	}
	return dst
}

// --- the report -----------------------------------------------------

// Markdown renders ADR 0052's report block. It is what gets pasted
// into a PR description, so it is Markdown, it fits in a comment, and
// every table has the same columns in every run.
func (s Summary) Markdown() string {
	var b strings.Builder
	c := s.Config
	fmt.Fprintf(&b, "## Arena — %d games, %d seats\n\n", len(s.Games), len(c.Seats))
	fmt.Fprintf(&b, "- **seats**: %s\n", seatLine(c.Seats))
	fmt.Fprintf(&b, "- **games**: %d, seed %d, rotation %s, turn budget %d, schedule %s\n",
		c.Games, c.Seed, onOff(c.Rotate), c.TurnBudget, Schedule(c.Lockstep))
	if c.Routine != "" || c.Endpoint != "" {
		fmt.Fprintf(&b, "- **model**: %s (frontier %s) at %s, max think %s%s\n",
			orDash(c.Routine), orDash(c.Frontier), orDash(c.Endpoint), c.MaxThink, thinkingLine(c)+temperatureLine(c))
	} else {
		b.WriteString("- **model**: none (no model tier in this run)\n")
	}
	fmt.Fprintf(&b, "- **started**: %s, elapsed %s, %s per game\n",
		s.Started.UTC().Format(time.RFC3339), s.Elapsed.Round(time.Millisecond), s.WallPerGame().Round(time.Millisecond))
	fmt.Fprintf(&b, "- **stalls**: %d of %d games\n", s.Stalls(), len(s.Games))
	if c.Revision != "" {
		fmt.Fprintf(&b, "- **revision**: `%s`\n", c.Revision)
	}
	if c.DecisionLog != "" {
		fmt.Fprintf(&b, "- **decision log**: `%s` — %d records, %s (operator-only; never attach it to a bug report)\n",
			c.DecisionLog, s.DecisionLog.Records, droppedLine(s.DecisionLog))
	}
	if c.ReplayDir != "" {
		// Named in full because ws.Room uses this one root for three
		// artifacts, and an operator sizing a disk from "replays"
		// alone is out by the authoritative-state dump.
		fmt.Fprintf(&b, "- **replays**: `%s` — `replays/*.jsonl`, plus `games/*.json` (the full authoritative state, rewritten on every committed move) and `restore/*.json` while a game is live\n", c.ReplayDir)
	}
	if c.ChairWarning != "" {
		fmt.Fprintf(&b, "- **WARNING**: %s\n", c.ChairWarning)
	}
	if c.Note != "" {
		fmt.Fprintf(&b, "- **note**: %s\n", c.Note)
	}

	names := s.Policies()

	if t := s.Teams; t != nil {
		// teams.go: a Two-Headed Giant run.
		if c.Emperor {
			b.WriteString("\n### Emperor teams\n\n")
		} else {
			b.WriteString("\n### Two-Headed Giant teams\n\n")
		}
		b.WriteString("| team | wins | of games | 95% CI |\n|---|---:|---:|---|\n")
		labels := make([]string, 0, len(t.Wins))
		for l := range t.Wins {
			labels = append(labels, l)
		}
		sort.Strings(labels)
		for _, l := range labels {
			lo, hi := Wilson(t.Wins[l], t.Games, 1.96)
			fmt.Fprintf(&b, "| %s | %d | %d | %.0f–%.0f%% |\n", l, t.Wins[l], t.Games, 100*lo, 100*hi)
		}
		fmt.Fprintf(&b, "| no team won | %d | %d |\n", t.NoWinner, t.Games)
		fmt.Fprintf(&b, "\nTeammate fire: %d attacks and %d removals at a teammate (%d of them targeted; %d games with any), %d damage and %d other life loss from a teammate's sources.\n",
			t.Fire.Attacks, t.Fire.Removed, t.Fire.RemovedTargeted, t.FireGames, t.Fire.Damage, t.Fire.LifeLoss)
	}

	if st := s.Star; st != nil {
		// star.go: a Star run.
		b.WriteString("\n### Star\n\n| ended by | games | 95% CI |\n|---|---:|---|\n")
		causes := make([]string, 0, len(st.ByCause))
		for c := range st.ByCause {
			causes = append(causes, c)
		}
		sort.Strings(causes)
		for _, c := range causes {
			lo, hi := Wilson(st.ByCause[c], st.Games, 1.96)
			fmt.Fprintf(&b, "| %s | %d of %d | %.0f–%.0f%% |\n", c, st.ByCause[c], st.Games, 100*lo, 100*hi)
		}
		fmt.Fprintf(&b, "\nAttacks at enemies %d, at allies %d; removals of an enemy's permanents %d, of an ally's %d.\n",
			st.Fire.EnemyAttacks, st.Fire.AllyAttacks, st.Fire.EnemyRemoved, st.Fire.AllyRemoved)
	}

	b.WriteString("\n### Play\n\n")
	b.WriteString("| policy | seat-games | decided | wins | win% of decided | 95% CI of decided | null | draws | stalled seat-games | turns p50 | beats null |\n")
	b.WriteString("|---|---:|---:|---:|---:|---|---:|---:|---:|---:|:--:|\n")
	for _, n := range names {
		t := s.PerPolicy[n]
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %s | %s–%s | %s | %d | %d | %d | %s |\n",
			n, t.Games, t.Decided, t.Wins, pct(t.WinRate), pct(t.CILow), pct(t.CIHigh), pct(t.Null),
			t.Draws, t.Stalled, t.Turns.P50, yesNo(t.Beats()))
	}
	b.WriteString(playFootnote)
	switch {
	case s.Teams != nil && c.Emperor:
		b.WriteString(emperorPlayFootnote)
	case s.Teams != nil:
		b.WriteString(teamPlayFootnote)
	}

	if len(s.PerContestant) > 0 {
		b.WriteString("\n### Play by contestant\n\n")
		b.WriteString("| policy | deck | seat-games | decided | wins | win% of decided | 95% CI of decided | null | draws | stalled seat-games | turns p50 | beats null |\n")
		b.WriteString("|---|---|---:|---:|---:|---:|---|---:|---:|---:|---:|:--:|\n")
		for _, t := range s.PerContestant {
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %d | %s | %s–%s | %s | %d | %d | %d | %s |\n",
				t.Policy, orDash(t.Deck), t.Games, t.Decided, t.Wins, pct(t.WinRate), pct(t.CILow), pct(t.CIHigh), pct(t.Null),
				t.Draws, t.Stalled, t.Turns.P50, yesNo(t.Beats()))
		}
		b.WriteString("\n*A contestant is a policy on a deck. Same columns and the same footnote as the Play table; `—` is the synthetic battle deck.*\n")
	}

	writeCards(&b, s)
	writeTurnMana(&b, s)
	writeOpening(&b, s)

	b.WriteString("\n### Funnel\n\n")
	b.WriteString("| policy | windows | A | B | C | escalated | calls | timeouts | fallbacks | picks | in tok | out tok | prompt B p50 |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---|---|---:|---:|---:|\n")
	for _, n := range names {
		t := s.PerPolicy[n]
		windows := t.Funnel.Windows
		if windows == 0 {
			// A heuristic or random seat has no funnel; the Layer A
			// meter is the only record of its windows.
			windows = t.Meter.Windows
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d | %d | %d | %s | %s | %d | %d | %d |\n",
			n, windows, layer(t, model.LayerA), layer(t, model.LayerB), t.Funnel.ByLayer[model.LayerC],
			t.Funnel.Escalated, t.Funnel.ModelCalls, t.Funnel.ModelTimeouts, counts(t.Funnel.ByFallback),
			counts(t.Funnel.ByPick), t.Funnel.Usage.InputTokens, t.Funnel.Usage.OutputTokens, t.PromptBytesP50)
	}
	b.WriteString(funnelFootnote)
	for _, n := range names {
		// Only a thinking run has anything to say here, and the
		// table above keeps its columns in every run.
		if f := s.PerPolicy[n].Funnel; f.ReasoningReplies > 0 {
			fmt.Fprintf(&b, "\n*%s thought before %d of its %d model answers, %d chars on average.*\n",
				n, f.ReasoningReplies, f.ModelCalls, f.ReasoningChars/f.ReasoningReplies)
		}
		if f := s.PerPolicy[n].Funnel; f.PromptTruncations > 0 {
			fmt.Fprintf(&b, "\n*%s: %d of %d model calls looked as if the server had CUT THE PROMPT SHORT (its token count far under what was sent, or a reply that ignored the format). Check its context length with `boteval probe` before reading these numbers.*\n",
				n, f.PromptTruncations, f.ModelCalls)
		}
	}

	b.WriteString("\n### Latency\n\n")
	b.WriteString("| policy | decisions | decision p50 | p99 | p999 | max | model p50 | model p99 | model max |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, n := range names {
		t := s.PerPolicy[n]
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s | %s | %s | %s | %s |\n",
			n, t.Decision.Count, dur(t.Decision.P50), dur(t.Decision.P99), dur(t.Decision.P999), dur(t.Decision.Max),
			dur(t.ModelCall.P50), dur(t.ModelCall.P99), dur(t.ModelCall.Max))
	}

	if len(c.Chairs) > 0 {
		b.WriteString("\n### Seating\n\n")
		b.WriteString("| contestant |")
		for i := range c.Chairs {
			fmt.Fprintf(&b, " chair %d |", i+1)
		}
		b.WriteString("\n|---|")
		for range c.Chairs {
			b.WriteString("---:|")
		}
		b.WriteString("\n")
		for k, row := range c.Chairs {
			fmt.Fprintf(&b, "| %d %s |", k, contestant(c.Seats, k))
			for _, n := range row {
				fmt.Fprintf(&b, " %d |", n)
			}
			b.WriteString("\n")
		}
		b.WriteString("\nChair 1 is the first turn. Rotation balances these columns only over a whole number of rotations; anything else leaves a turn-order bias in the Play table above.\n")
	}

	if md := s.Autopass.Markdown(); md != "" {
		b.WriteString("\n")
		b.WriteString(md)
	}

	b.WriteString("\n### Games\n\n")
	b.WriteString("| seed | turns | state | winner | wall | stalled |\n")
	b.WriteString("|---:|---:|---|---|---:|:--:|\n")
	for _, g := range s.Games {
		fmt.Fprintf(&b, "| %d | %d | %s | %s | %s | %s |\n",
			g.Seed, g.Turns, g.State, orDash(g.Winner), g.Elapsed.Round(time.Millisecond), yesNo(g.Stalled))
	}
	return b.String()
}

// funnelFootnote is under the Funnel table on every run: `picks` is
// new with #2196 and reads wrong without the out-of-range count beside
// it.
const funnelFootnote = "\n*`picks` says how the model replies that were USED became a move: `index` (the number, label agreeing), `index-unlabelled` (a number and no label), `label-rescued` (the number was not on the list and the label named exactly one listed move), `label-corrected` (the label named a different listed move than the number, and won), `label-mismatch` (the label named no single listed move, so the number was taken). Replies that named no move at all are `out-of-range` and `malformed` under `fallbacks`.*\n"

// emperorPlayFootnote is teamPlayFootnote at an Emperor run (#9996).
const emperorPlayFootnote = "\n*Emperor: a game is decided when a team wins, and every seat of that team wins it, a general who left before the end included, so the null rate is 1 in the number of teams. A policy seated in several chairs of a team plays the same game more than once over; read the Emperor teams table above for one count per game.*\n"

// teamPlayFootnote follows playFootnote at a Two-Headed Giant run
// (#8598), where the Play tables count a team's win for both its seats.
const teamPlayFootnote = "\n*Two-Headed Giant: a game is decided when a team wins, and both of its seats win it, so the null rate is 1/2. A policy seated as both players of a team plays the same game twice over; read the Two-Headed Giant table above for one count per game.*\n"

// playFootnote is under the Play table on every run, because both
// halves of it are ways to misread the numbers directly above.
const playFootnote = "\n*Win % and its interval are over DECIDED seat-games — the ones that produced a single survivor — which is the scale the null rate (1/seats) is on. `seat-games` counts every seat of every game; `decided` drops the draws: turn budget, wall clock, stalls, and multi-survivor ends. Two chairs of the same policy contribute two seat-games to one game and at most one of them can win, so those trials are negatively correlated; the interval treats them as independent, which makes it CONSERVATIVE (it will not manufacture a `beats null`) but means `seat-games` must not be read as a count of independent trials.*\n"

// thinkingLine is the model line's tail on a run that changed the
// reply budget or let the model think (#2196). Empty otherwise, so a
// default run's report reads as it always has.
func thinkingLine(c ConfigSummary) string {
	switch {
	case c.Think && c.MaxTokens > 0:
		return fmt.Sprintf(", **thinking on**, max tokens %d", c.MaxTokens)
	case c.Think:
		return ", **thinking on**"
	case c.MaxTokens > 0:
		return fmt.Sprintf(", max tokens %d", c.MaxTokens)
	}
	return ""
}

// temperatureLine follows it on a run that set the model's sampling
// temperature (ADR 0052 §5). Empty otherwise.
func temperatureLine(c ConfigSummary) string {
	if c.Temperature == nil {
		return ""
	}
	return fmt.Sprintf(", temperature %g", *c.Temperature)
}

// contestant names the spec sitting in a seating row, for the report.
func contestant(seats []SeatSpec, k int) string {
	if k < 0 || k >= len(seats) {
		return ""
	}
	return seats[k].Label()
}

// layer reads a layer's share from whichever counter has it.
//
// A model seat records the whole funnel in model.Stats. A heuristic
// seat has no funnel at all — it is a rules.Filter wrapping the
// heuristic — so its only record is the Layer A meter, where the
// windows Layer A did not absorb are by definition the ones Layer B
// answered. Without this the report would say a heuristic seat played
// two thousand windows on no layer whatsoever.
func layer(t *PolicyTotals, name string) int64 {
	if v := t.Funnel.ByLayer[name]; v > 0 {
		return v
	}
	if t.Funnel.Windows > 0 {
		return 0
	}
	switch name {
	case model.LayerA:
		return t.Meter.Absorbed
	case model.LayerB:
		return t.Meter.Windows - t.Meter.Absorbed
	}
	return 0
}

// droppedLine says whether the corpus is complete, and when it is
// not, which way it leaked.
func droppedLine(t DecisionLogTotals) string {
	if t.Dropped == 0 {
		return "nothing dropped"
	}
	parts := make([]string, 0, 3)
	if t.DroppedQueue > 0 {
		parts = append(parts, fmt.Sprintf("%d queue", t.DroppedQueue))
	}
	if t.DroppedCap > 0 {
		parts = append(parts, fmt.Sprintf("%d cap", t.DroppedCap))
	}
	if t.DroppedError > 0 {
		parts = append(parts, fmt.Sprintf("%d error", t.DroppedError))
	}
	return fmt.Sprintf("**%d DROPPED** (%s) — this corpus has holes", t.Dropped, strings.Join(parts, ", "))
}

func seatLine(seats []SeatSpec) string {
	parts := make([]string, 0, len(seats))
	for _, s := range seats {
		if s.Deck != "" {
			parts = append(parts, fmt.Sprintf("%s(%s)", s.Label(), s.Deck))
			continue
		}
		parts = append(parts, s.Label())
	}
	return strings.Join(parts, ", ")
}

func counts(m map[string]int64) string {
	if len(m) == 0 {
		return "—"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if m[keys[i]] != m[keys[j]] {
			return m[keys[i]] > m[keys[j]]
		}
		return keys[i] < keys[j]
	})
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}

func pct(v float64) string { return fmt.Sprintf("%.1f%%", v*100) }

// dur prints a latency at a precision that keeps it a latency. A
// heuristic decision is a few hundred nanoseconds and a model call is
// ten seconds, and rounding both to the millisecond turns half the
// table into "0s".
func dur(d time.Duration) string {
	switch {
	case d == 0:
		return "—"
	case d < time.Microsecond:
		return d.String()
	case d < time.Millisecond:
		return d.Round(10 * time.Nanosecond).String()
	case d < time.Second:
		return d.Round(time.Microsecond).String()
	default:
		return d.Round(time.Millisecond).String()
	}
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}
