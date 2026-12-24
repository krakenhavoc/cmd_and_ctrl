package model

import (
	"sort"
	"sync"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// metrics.go is the sub-PR's "per-decision instrumentation: layer
// used, latency, tokens, escalation reason".
//
// It is not optional decoration. The funnel is a COST argument — ADR
// 0033 §5 estimates "cents per game" and then says the estimate is
// "to be replaced with measurements from the first bot-vs-bot run" —
// and an argument nobody can check is a guess. Everything here exists
// so that after a game somebody can say which layer answered, how
// often the escalation triggers fired, what the calls cost and how
// long the table waited.

// Layer names, as they appear in a record and a log line.
const (
	LayerA = "A" // the rules filter answered
	LayerB = "B" // the heuristic answered
	LayerC = "C" // the model answered
)

// Fallback causes: why a window that reached Layer C came back with
// Layer B's answer anyway. Empty means Layer C's answer was used, or
// that the window never reached it.
const (
	// FallbackNoClient — the tier wants a model and none is
	// configured. This is a supported deployment, not a fault.
	FallbackNoClient = "no-client"
	// FallbackNoBudget — the runner's deadline left too little time
	// to try. No call was made.
	FallbackNoBudget = "no-budget"
	// FallbackBudgetCapped — the server's daily or monthly model cap
	// is spent, or an admin switched model calls off (#2980). No call
	// was made and nothing was billed; the seat plays Layer B exactly
	// as it does with no key.
	FallbackBudgetCapped = "budget-capped"
	// FallbackError — the call failed: outage, HTTP error, timeout.
	FallbackError = "error"
	// FallbackMalformed — the reply was not an index.
	FallbackMalformed = "malformed"
	// FallbackOutOfRange — the reply was a number that is not a move.
	FallbackOutOfRange = "out-of-range"
	// FallbackPolicyError — Layer B itself failed, which is the one
	// case with nothing left underneath; the runner's own fallback
	// takes it from here.
	FallbackPolicyError = "policy-error"
)

// Pick kinds: how a model reply that WAS used mapped onto the move
// list (#2196). The reply carries a number and that entry's label, and
// the two can disagree; these say which one decided, so a run can
// tell a model that numbers its moves correctly from one the label is
// carrying. A reply that named nothing on the list is not a pick at
// all — it is FallbackOutOfRange.
const (
	// PickIndex — the number named a move and the label agreed.
	PickIndex = "index"
	// PickUnlabelled — the number named a move and no label came with
	// it (a bare integer, or a reply in the old index-only shape).
	PickUnlabelled = "index-unlabelled"
	// PickLabelRescued — the number is not a move, and the label
	// named exactly one listed move, which was taken.
	PickLabelRescued = "label-rescued"
	// PickLabelCorrected — the number named one listed move and the
	// label exactly one OTHER; the label was taken.
	PickLabelCorrected = "label-corrected"
	// PickLabelMismatch — the number named a move, and the label
	// named no single listed move (nothing, or two identical
	// entries); the number was taken.
	PickLabelMismatch = "label-mismatch"
)

// DecisionRecord is one window, after the fact.
type DecisionRecord struct {
	// Layer is which layer produced the answer.
	Layer string
	// Rule is the Layer A rule that fired, when Layer == LayerA.
	Rule string
	// Escalations are the triggers that fired, sorted. Empty means
	// the cheap model was the right one.
	Escalations []string
	// Model is the model id that was asked, empty when none was.
	Model string
	// Attempted is true when a model call was actually made — the
	// difference between "the model was wrong" and "the model was
	// never reached", which is the distinction the outage drill turns
	// on.
	Attempted bool
	// Fallback names why Layer C's answer was not used.
	Fallback string
	// TimedOut refines Fallback == FallbackError: the call did not
	// fail, it did not finish. On a self-hosted model this is the
	// failure mode to watch — every window timing out is a seat
	// playing Layer B under a model tier's name.
	TimedOut bool
	// Latency is the whole Decide call.
	Latency time.Duration
	// ModelLatency is the model call alone, zero when none was made.
	ModelLatency time.Duration
	// Usage is what the call cost.
	Usage Usage
	// ReasoningChars is the length, in bytes, of the thinking the
	// reply carried apart from its answer (Response.Reasoning). Zero
	// with thinking off, which is the default (#2196).
	ReasoningChars int
	// StopReason is why the provider says the reply ended, in its own
	// word: "stop" or "end_turn" for a whole reply, "length" or
	// "max_tokens" for one that reached the budget. Empty when no reply
	// came or the server gave none. Telemetry: no decision reads it.
	StopReason string
	// PromptTruncation is the sign that the server cut this window's
	// prompt short — one of the Truncation* constants — or empty.
	PromptTruncation string
	// PromptDropped is what the context guard left out of this window's
	// prompt, in the order it went — Dropped* constants. Nil when
	// nothing was, which is always with the guard off.
	PromptDropped []string
	// Pick is how the model's reply mapped onto the move list — one
	// of the Pick* constants — when Layer C's answer was used; empty
	// otherwise.
	Pick string
	// Index and Reason are the decision that came out.
	Index  int
	Reason string
}

// Stats are the aggregate counters, readable while the game runs.
type Stats struct {
	// Windows is every Decide call.
	Windows int64
	// ByLayer counts windows by the layer that answered them.
	ByLayer map[string]int64
	// ByEscalation counts how many windows each trigger fired on. A
	// window with two triggers counts in both.
	ByEscalation map[string]int64
	// ByFallback counts the reasons Layer C's answer was discarded.
	ByFallback map[string]int64
	// ByPick counts how the replies Layer C's answer WAS taken from
	// mapped onto the move list: by their number, or by the label
	// when the number disagreed (#2196). Read it next to
	// ByFallback[FallbackOutOfRange]: those are the replies neither
	// could place.
	ByPick map[string]int64
	// Escalated counts windows where at least one trigger fired —
	// i.e. windows that asked the frontier model rather than the
	// cheap one. Counted once per window, unlike ByEscalation.
	Escalated int64
	// ModelCalls is how many calls were actually attempted.
	ModelCalls int64
	// ModelTimeouts is how many of them ran out of budget rather than
	// failing. Read it next to MaxModelLatency: a deployment whose
	// model cannot answer inside MaxThink shows up here as a number
	// climbing toward ModelCalls, and nowhere else.
	ModelTimeouts int64
	// Usage totals every call.
	Usage Usage
	// ModelLatency totals the time spent inside model calls, and
	// MaxModelLatency is the worst one — the number that says whether
	// MaxThink is in danger.
	ModelLatency    time.Duration
	MaxModelLatency time.Duration
	// ReasoningReplies counts the decision calls whose reply carried
	// thinking apart from the answer, and ReasoningChars totals its
	// length in bytes. Both stay zero with thinking off, the default;
	// with CMDCTRL_BOT_THINK on they say how much the model thought
	// per answer (#2196).
	ReasoningReplies int64
	ReasoningChars   int64
	// PromptTruncations counts the answered calls that looked as if the
	// server had dropped the front of the prompt: its own token count
	// far under the estimate, or a reply that ignored the format
	// (ADR 0052 §5). A suspicion, not a proof; `boteval probe` checks.
	PromptTruncations int64

	// ByImprov counts the outcomes of ADR 0033 §8's improvisation
	// windows — one entry per window in which this seat had an
	// uncatalogued spell it could have improvised. ImprovOffered is
	// the only one that produced a bundle, and even that one says
	// only what was OFFERED: whether the rail then applied it is the
	// runner's counter (aiseat.Stats.Improvisations).
	ByImprov map[string]int64
	// ImprovCalls and ImprovUsage are the improvisation half of the
	// spend, kept apart from ModelCalls and Usage rather than folded
	// in. They are a different question with a different cap
	// (Config.MaxImprovCalls) and a much larger reply, so averaging
	// them into the decision numbers would make both unreadable.
	// TOTAL SPEND FOR A SEAT IS Usage PLUS ImprovUsage.
	ImprovCalls int64
	ImprovUsage Usage
	// ImprovLatency totals the time spent inside improvisation calls.
	ImprovLatency time.Duration
}

// AbsorptionRate is the share of windows Layer A answered — ADR 0033
// §5's number, as this policy measured it.
func (s Stats) AbsorptionRate() float64 {
	if s.Windows == 0 {
		return 0
	}
	return float64(s.ByLayer[LayerA]) / float64(s.Windows)
}

// EscalationRate is the share of windows that survived Layer A and
// asked the frontier model rather than the cheap one. ADR 0033 §5
// estimates "~20% escalating" and says plainly that the estimate is
// to be replaced by a measurement; this is the measurement.
func (s Stats) EscalationRate() float64 {
	reached := s.ByLayer[LayerB] + s.ByLayer[LayerC]
	if reached == 0 {
		return 0
	}
	return float64(s.Escalated) / float64(reached)
}

// Triggers lists the escalation reasons seen, most frequent first.
func (s Stats) Triggers() []string {
	out := make([]string, 0, len(s.ByEscalation))
	for k := range s.ByEscalation {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if s.ByEscalation[out[i]] != s.ByEscalation[out[j]] {
			return s.ByEscalation[out[i]] > s.ByEscalation[out[j]]
		}
		return out[i] < out[j]
	})
	return out
}

// recorder holds the counters and a bounded ring of recent records.
// One per policy, and a policy is one seat, so the lock is
// uncontended in practice; it is here because Stats is read from a
// test or an operator's goroutine while the seat plays.
type recorder struct {
	mu sync.Mutex
	// tier is the tier label of this policy's process-wide totals
	// (ADR 0123 §3, the cmdctrl_bot_* families), which record and
	// improv add to beside the per-seat counters.
	tier    string
	stats   Stats
	ring    []DecisionRecord
	keep    int
	nextIdx int
	full    bool
}

func newRecorder(keep int, tier string) *recorder {
	if keep <= 0 {
		keep = 256
	}
	return &recorder{
		tier: metrics.BotTierLabel(tier),
		keep: keep,
		ring: make([]DecisionRecord, keep),
		stats: Stats{
			ByLayer:      map[string]int64{},
			ByEscalation: map[string]int64{},
			ByFallback:   map[string]int64{},
			ByPick:       map[string]int64{},
			ByImprov:     map[string]int64{},
		},
	}
}

// improv records one improvisation window. latency and usage are zero
// for the outcomes that never reached the endpoint.
func (r *recorder) improv(outcome string, latency time.Duration, u Usage) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stats.ByImprov[outcome]++
	if latency == 0 && u == (Usage{}) {
		return
	}
	// An improvisation's tokens are spend like a decision's (total
	// spend is Usage plus ImprovUsage), so they count in the token
	// total; the call is not a decision call and does not count in
	// cmdctrl_bot_model_calls_total.
	metrics.AddBotModelTokens(r.tier, promptTokens(u), u.OutputTokens)
	r.stats.ImprovCalls++
	r.stats.ImprovLatency += latency
	r.stats.ImprovUsage.InputTokens += u.InputTokens
	r.stats.ImprovUsage.OutputTokens += u.OutputTokens
	r.stats.ImprovUsage.CacheReadTokens += u.CacheReadTokens
	r.stats.ImprovUsage.CacheWriteTokens += u.CacheWriteTokens
	r.stats.ImprovUsage.CachedPromptTokens += u.CachedPromptTokens
}

func (r *recorder) record(rec DecisionRecord) {
	r.recordTotals(rec)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stats.Windows++
	r.stats.ByLayer[rec.Layer]++
	if len(rec.Escalations) > 0 {
		r.stats.Escalated++
	}
	for _, e := range rec.Escalations {
		r.stats.ByEscalation[e]++
	}
	if rec.Fallback != "" {
		r.stats.ByFallback[rec.Fallback]++
	}
	if rec.Pick != "" {
		r.stats.ByPick[rec.Pick]++
	}
	if rec.TimedOut {
		r.stats.ModelTimeouts++
	}
	if rec.Attempted {
		r.stats.ModelCalls++
		r.stats.ModelLatency += rec.ModelLatency
		if rec.ModelLatency > r.stats.MaxModelLatency {
			r.stats.MaxModelLatency = rec.ModelLatency
		}
	}
	r.stats.Usage.InputTokens += rec.Usage.InputTokens
	r.stats.Usage.OutputTokens += rec.Usage.OutputTokens
	r.stats.Usage.CacheReadTokens += rec.Usage.CacheReadTokens
	r.stats.Usage.CacheWriteTokens += rec.Usage.CacheWriteTokens
	r.stats.Usage.CachedPromptTokens += rec.Usage.CachedPromptTokens
	if rec.ReasoningChars > 0 {
		r.stats.ReasoningReplies++
		r.stats.ReasoningChars += int64(rec.ReasoningChars)
	}
	if rec.PromptTruncation != "" {
		r.stats.PromptTruncations++
	}

	r.ring[r.nextIdx] = rec
	r.nextIdx = (r.nextIdx + 1) % r.keep
	if r.nextIdx == 0 {
		r.full = true
	}
}

// recordTotals adds one decision record to the process-wide totals
// (ADR 0123 §3): the funnel's fallback cause, the model call and how
// it ended, and its tokens. The decision itself and its layer are the
// runner's to count (aiseat.NoteLayer), so a funnel driven without a
// runner adds nothing to cmdctrl_bot_decisions_total.
func (r *recorder) recordTotals(rec DecisionRecord) {
	if rec.Fallback != "" {
		metrics.RecordModelFallback(r.tier, rec.Fallback)
	}
	if !rec.Attempted {
		return
	}
	metrics.RecordBotModelCall(r.tier, modelCallResult(rec), rec.ModelLatency)
	metrics.AddBotModelTokens(r.tier, promptTokens(rec.Usage), rec.Usage.OutputTokens)
}

// modelCallResult is the result label of an attempted call.
func modelCallResult(rec DecisionRecord) string {
	switch {
	case rec.TimedOut:
		return metrics.ModelResultTimeout
	case rec.Fallback == FallbackError:
		return metrics.ModelResultError
	case rec.Fallback == FallbackMalformed:
		return metrics.ModelResultMalformed
	case rec.Fallback == FallbackOutOfRange:
		return metrics.ModelResultOutOfRange
	case rec.Fallback == "":
		return metrics.ModelResultOK
	}
	return metrics.ModelResultError
}

// promptTokens is everything a call read: its input, plus Anthropic's
// cache reads and writes, which input_tokens leaves out. A local
// server's CachedPromptTokens is already inside its InputTokens.
func promptTokens(u Usage) int {
	return u.InputTokens + u.CacheReadTokens + u.CacheWriteTokens
}

func (r *recorder) snapshot() Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.stats
	out.ByLayer = copyCounts(r.stats.ByLayer)
	out.ByEscalation = copyCounts(r.stats.ByEscalation)
	out.ByFallback = copyCounts(r.stats.ByFallback)
	out.ByPick = copyCounts(r.stats.ByPick)
	out.ByImprov = copyCounts(r.stats.ByImprov)
	return out
}

// records returns the retained records, oldest first.
func (r *recorder) records() []DecisionRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.full {
		return append([]DecisionRecord(nil), r.ring[:r.nextIdx]...)
	}
	out := make([]DecisionRecord, 0, r.keep)
	out = append(out, r.ring[r.nextIdx:]...)
	out = append(out, r.ring[:r.nextIdx]...)
	return out
}

func copyCounts(m map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
