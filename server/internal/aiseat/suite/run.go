package suite

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// run.go asks a policy every labelled question in the suite and
// counts the answers.
//
// The classification is deliberately the funnel's own, not a second
// opinion invented here: when the policy is an aiseat.Tracer, a
// malformed reply, an index that is not a move and a call that did
// not come back are read off Trace.Fallback — the same field the
// decision log records and the same one Stats.ByFallback counts. A
// suite that classified failures differently from the live seat would
// report numbers nobody could act on.

// Outcome is how one position came out.
type Outcome string

const (
	// OutcomeAgree — the policy chose one of the accepted moves (or
	// declined on a position where declining is defensible).
	OutcomeAgree Outcome = "agree"
	// OutcomeRejectHit — the policy chose a move the label names as
	// specifically wrong. Worse than a disagreement: somebody wrote
	// down that this exact move is a blunder.
	OutcomeRejectHit Outcome = "reject-hit"
	// OutcomeDisagree — a legal move that is neither accepted nor
	// rejected.
	OutcomeDisagree Outcome = "disagree"
	// OutcomeMalformed — the model answered something that is not an
	// index (Trace.Fallback == model.FallbackMalformed).
	OutcomeMalformed Outcome = "malformed"
	// OutcomeOutOfRange — the answer was a number that is not a move.
	OutcomeOutOfRange Outcome = "out-of-range"
	// OutcomeTimeout — the decision did not come back inside MaxThink,
	// or the model call inside it did not.
	OutcomeTimeout Outcome = "timeout"
	// OutcomeError — the policy returned an error.
	OutcomeError Outcome = "error"
	// OutcomeDecline — the policy declined on a position where the
	// label does not allow it.
	OutcomeDecline Outcome = "decline"
	// OutcomeSkipped — the position carries no label yet.
	OutcomeSkipped Outcome = "skipped"
)

// Miss reports whether an outcome is anything other than agreement on
// a labelled position. A skipped position is not a miss: nobody has
// said what the right answer is.
func (o Outcome) Miss() bool { return o != OutcomeAgree && o != OutcomeSkipped }

// Result is one position's answer.
type Result struct {
	ID      string   `json:"id"`
	Tags    []string `json:"tags,omitempty"`
	Gate    []string `json:"gate,omitempty"`
	Note    string   `json:"note,omitempty"`
	Outcome Outcome  `json:"outcome"`
	// Index and Label are what the policy chose; Index is
	// aiseat.Decline when it declined.
	Index int    `json:"index"`
	Label string `json:"label,omitempty"`
	// Reason is the policy's own explanation.
	Reason string `json:"reason,omitempty"`
	// Want is the labels of the accepted moves, for the report.
	Want []string `json:"want,omitempty"`
	// Err is the policy's error, when there was one.
	Err string `json:"err,omitempty"`
	// Layer, Fallback and HeuristicIndex come off the trace: which
	// layer answered, why the model's answer was not used, and what
	// Layer B would have played.
	Layer          string `json:"layer,omitempty"`
	Fallback       string `json:"fallback,omitempty"`
	HeuristicIndex int    `json:"heuristic_index"`
	// Latency is the whole decision. PromptBytes is the model prompt
	// this window assembled, zero when no call was made.
	Latency     time.Duration     `json:"latency_ns"`
	PromptBytes int               `json:"prompt_bytes,omitempty"`
	Usage       aiseat.TokenUsage `json:"usage"`
	// ReasoningChars is how much the model thought before it answered,
	// in bytes, when it was let think (#2196). Zero otherwise.
	ReasoningChars int `json:"reasoning_chars,omitempty"`
}

// TagStats is one tag's slice of the report.
type TagStats struct {
	Positions  int `json:"positions"`
	Labelled   int `json:"labelled"`
	Agree      int `json:"agree"`
	RejectHits int `json:"reject_hits"`
}

// AgreeRate is agreement over labelled positions, 0 when none.
func (t TagStats) AgreeRate() float64 {
	if t.Labelled == 0 {
		return 0
	}
	return float64(t.Agree) / float64(t.Labelled)
}

// Report is the whole run.
type Report struct {
	Policy string `json:"policy"`
	// Note is the caller's description of the run — which model, and
	// whether it was let think (#2196). Printed under the heading.
	Note string `json:"note,omitempty"`
	// MaxThink is the per-position deadline the run used.
	MaxThink  time.Duration `json:"max_think_ns,omitempty"`
	Positions int           `json:"positions"`
	// Labelled is how many positions had an answer to grade against;
	// everything else in this report is computed over those.
	Labelled   int `json:"labelled"`
	Agree      int `json:"agree"`
	RejectHits int `json:"reject_hits"`
	Disagree   int `json:"disagree"`
	Malformed  int `json:"malformed"`
	OutOfRange int `json:"out_of_range"`
	Timeouts   int `json:"timeouts"`
	Errors     int `json:"errors"`
	// Declines is the labelled positions the policy declined where
	// the label does not allow it. It is its own bucket because a
	// declining policy is a different operational problem from one
	// that picks the wrong move.
	Declines int                 `json:"declines"`
	ByTag    map[string]TagStats `json:"by_tag,omitempty"`
	Latency  aiseat.Percentiles  `json:"latency"`
	// Tokens is the SUM over the run, not a per-window figure.
	Tokens         aiseat.TokenUsage `json:"tokens"`
	PromptBytesP50 int               `json:"prompt_bytes_p50,omitempty"`
	// OutputTokensP50 is the median reply length over the positions
	// that made a model call — the number that moves when a model is
	// let think.
	OutputTokensP50 int `json:"output_tokens_p50,omitempty"`
	// ReasoningReplies counts the positions whose reply carried
	// thinking apart from the answer; ReasoningCharsP50 and
	// ReasoningCharsMax are over those (#2196).
	ReasoningReplies  int      `json:"reasoning_replies,omitempty"`
	ReasoningCharsP50 int      `json:"reasoning_chars_p50,omitempty"`
	ReasoningCharsMax int      `json:"reasoning_chars_max,omitempty"`
	Results           []Result `json:"results"`
}

// AgreeRate is agreement over labelled positions, 0 when none.
func (r Report) AgreeRate() float64 {
	if r.Labelled == 0 {
		return 0
	}
	return float64(r.Agree) / float64(r.Labelled)
}

// GateFailures returns one line per gated position the named policy
// missed. An empty slice is a passing gate.
//
// The policy name is a parameter rather than r.Policy because the
// gate is a property of the POSITION: a position gated on `heuristic`
// pins a heuristic invariant, and running the assisted tier over the
// same suite must not fail the build on it — the assisted tier is
// allowed to play differently, and often better.
func (r Report) GateFailures(policyName string) []string {
	var out []string
	for _, res := range r.Results {
		if !gatedBy(res.Gate, policyName) || !res.Outcome.Miss() {
			continue
		}
		line := fmt.Sprintf("%s: %s — chose %d %q; expected one of %v",
			res.ID, res.Outcome, res.Index, res.Label, res.Want)
		if res.Note != "" {
			line += " (" + res.Note + ")"
		}
		if res.Err != "" {
			line += " [" + res.Err + "]"
		}
		out = append(out, line)
	}
	return out
}

func gatedBy(gate []string, policy string) bool {
	for _, g := range gate {
		if strings.EqualFold(strings.TrimSpace(g), policy) {
			return true
		}
	}
	return false
}

// RunOptions pace a run.
type RunOptions struct {
	// MaxThink is the hard deadline on each position, the same
	// deadline the runner would impose at a table. Zero takes
	// DefaultMaxThink.
	MaxThink time.Duration
	// Parallel is how many positions run at once. Zero or one runs
	// them in order, which is what a heuristic run wants (it is
	// microseconds) and what a single-GPU model endpoint wants (more
	// in flight is slower, not faster).
	Parallel int
	// Log receives progress. Nil discards it.
	Log *slog.Logger
	// PolicyFor, when set, is asked for the policy that answers a
	// position carrying its seat's decklist (Position.OwnDeck), in
	// place of Run's policy; nil from it keeps Run's (#9999). A model
	// tier's deck block is fixed when the policy is built, so `boteval
	// suite run` builds one whose block is that position's own list,
	// rather than telling the model the --deck profile's library.
	PolicyFor func(Position) aiseat.Policy
}

// DefaultMaxThink is the per-position deadline when RunOptions does
// not set one. It is deliberately generous: the suite is not a
// latency test of the table's pacing, it is a question of what the
// policy WOULD play, and a model on somebody's own GPU takes tens of
// seconds. The reported latency says what it cost.
const DefaultMaxThink = 60 * time.Second

// Run asks policy every position and grades the answers.
//
// Unlabelled positions are skipped without being asked: running them
// would cost a model call for a question nobody has answered.
func Run(ctx context.Context, positions []Position, policy aiseat.Policy, opt RunOptions) Report {
	if opt.MaxThink <= 0 {
		opt.MaxThink = DefaultMaxThink
	}
	if opt.Parallel <= 0 {
		opt.Parallel = 1
	}
	results := make([]Result, len(positions))
	tracer, _ := aiseat.Capability[aiseat.Tracer](policy)

	var (
		wg   sync.WaitGroup
		work = make(chan int)
	)
	ask := func(i int, policy aiseat.Policy, tracer aiseat.Tracer) {
		results[i] = decide(ctx, positions[i], policy, tracer, opt)
		if opt.Log != nil {
			opt.Log.Info("suite position",
				"id", positions[i].ID, "outcome", results[i].Outcome,
				"label", results[i].Label, "latency", results[i].Latency)
		}
	}
	for w := 0; w < opt.Parallel; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range work {
				ask(i, policy, tracer)
			}
		}()
	}
	var told []int
	for i := range positions {
		if len(positions[i].OwnDeck) > 0 || len(positions[i].LeadIn) > 0 {
			told = append(told, i)
			continue
		}
		work <- i
	}
	close(work)
	wg.Wait()
	// A position that carries its seat's decklist is asked alone, after
	// the rest: telling the policy a deck changes what it knows for
	// every decision after, so nothing else may run meanwhile, and the
	// policy is told no deck again before the next one (#8457). A
	// position with lead-in windows is asked alone for the same reason:
	// its lead-ins go first, in order, with nothing between them and it
	// (#10269).
	for _, i := range told {
		pol, tr := policy, tracer
		if opt.PolicyFor != nil {
			if q := opt.PolicyFor(positions[i]); q != nil {
				pol = q
				tr, _ = aiseat.Capability[aiseat.Tracer](q)
			}
		}
		reader, _ := aiseat.Capability[aiseat.OwnDeckReader](pol)
		if reader != nil {
			reader.SetOwnDeck(positions[i].Input.Seat, positions[i].OwnDeck)
		}
		leadIn(ctx, positions[i], pol, opt)
		ask(i, pol, tr)
		if reader != nil {
			reader.SetOwnDeck(uuid.Nil, nil)
		}
	}

	rep := summarise(policy.Name(), positions, results)
	rep.MaxThink = opt.MaxThink
	return rep
}

// leadIn asks policy p's lead-in windows in order, each under the
// position's deadline, so the policy remembers what it would have at the
// table when it reaches p.Input (#10269). The answers are not graded, and
// an error from one only means the policy remembers less: decide grades
// what it then does.
func leadIn(ctx context.Context, p Position, policy aiseat.Policy, opt RunOptions) {
	if !p.Labelled() {
		return
	}
	for _, in := range p.LeadIn {
		dctx, cancel := context.WithTimeout(ctx, opt.MaxThink)
		_, _ = policy.Decide(dctx, in)
		cancel()
	}
}

// decide runs one position under its own deadline and classifies the
// answer.
func decide(ctx context.Context, p Position, policy aiseat.Policy, tracer aiseat.Tracer, opt RunOptions) Result {
	res := Result{
		ID: p.ID, Tags: p.Tags, Gate: p.Gate, Note: p.Note,
		Index: aiseat.Decline, HeuristicIndex: aiseat.Decline,
		Want: p.AcceptLabels(),
	}
	if !p.Labelled() {
		res.Outcome = OutcomeSkipped
		return res
	}
	if p.Expected.Keep != nil {
		started := time.Now()
		res.Outcome, res.Label = keepGrade(p, policy)
		res.Latency = time.Since(started)
		return res
	}

	dctx, cancel := context.WithTimeout(ctx, opt.MaxThink)
	defer cancel()
	started := time.Now()
	var (
		d   aiseat.Decision
		tr  aiseat.Trace
		err error
	)
	if tracer != nil {
		d, tr, err = tracer.DecideTraced(dctx, p.Input)
	} else {
		d, err = policy.Decide(dctx, p.Input)
		tr = aiseat.Trace{HeuristicIndex: aiseat.Decline}
	}
	res.Latency = time.Since(started)
	res.Layer, res.Fallback, res.HeuristicIndex = tr.Layer, tr.Fallback, tr.HeuristicIndex
	res.Usage = tr.Usage
	res.ReasoningChars = tr.ReasoningChars
	if tr.Prompt != nil {
		res.PromptBytes = len(tr.Prompt.User)
		for _, b := range tr.Prompt.System {
			res.PromptBytes += len(b)
		}
	}
	res.Index, res.Reason = d.Index, d.Reason
	if d.Index >= 0 && d.Index < len(p.Input.Moves) {
		res.Label = p.Input.Moves[d.Index].Label
	}

	// The policy failed outright. This mirrors runner.decide: a
	// deadline miss and a policy that threw take the same fallback
	// and are counted apart, because the fixes are different.
	if err != nil {
		res.Err = err.Error()
		res.Outcome = OutcomeError
		if errors.Is(err, context.DeadlineExceeded) || dctx.Err() != nil {
			res.Outcome = OutcomeTimeout
		}
		return res
	}

	// The funnel's own classification of a model failure, ahead of
	// the grading. A window where the model produced nothing usable
	// is a model failure even though Layer B's move underneath may
	// well be the accepted one — and counting it as agreement would
	// hide exactly the transport bug this harness exists to find.
	switch {
	case tr.TimedOut:
		res.Outcome = OutcomeTimeout
		return res
	case tr.Fallback == model.FallbackMalformed:
		res.Outcome = OutcomeMalformed
		return res
	case tr.Fallback == model.FallbackOutOfRange:
		res.Outcome = OutcomeOutOfRange
		return res
	case tr.Fallback == model.FallbackError || tr.Fallback == model.FallbackPolicyError:
		res.Outcome = OutcomeError
		return res
	case tr.Fallback == model.FallbackNoBudget:
		res.Outcome = OutcomeError
		return res
	case tr.Fallback == model.FallbackNoClient:
		// A model tier built with no transport answers every window
		// out of Layer B and reports "no-client". tiers documents a
		// nil Client as legal, so this is reachable by construction —
		// and without this case a run of `assisted` against nothing
		// would report the HEURISTIC's agreement under the model
		// tier's name. That is the single most misleading number this
		// harness could print, so it is an error like the rest of the
		// funnel's failures.
		res.Outcome = OutcomeError
		return res
	}

	switch {
	case d.Index == aiseat.Decline:
		res.Outcome, res.Label = declineGrade(p)
	case d.Index < 0 || d.Index >= len(p.Input.Moves):
		res.Outcome = OutcomeOutOfRange
	case p.Rejects(d.Index):
		res.Outcome = OutcomeRejectHit
	case p.Accepts(d.Index):
		res.Outcome = OutcomeAgree
	default:
		res.Outcome = OutcomeDisagree
	}
	return res
}

// declineGrade grades a decline the way a real table would resolve
// it, and returns the outcome plus the label to show in the report.
//
// runner.decide substitutes the PASS move for a decline from a seat
// that holds priority ("decline → pass"), because a seat that
// declines while holding priority stalls the table. Grading a decline
// as agreement on DeclineOK alone would therefore report agreement
// for a move the label never endorsed — live plays the pass, and
// nothing said the pass was right — and would let a policy that
// declines because it is BROKEN score as agreement.
//
// So a tolerated decline is graded as the pass the runner would
// substitute. Load already refuses a decline_ok label that does not
// also accept its pass (Position.prepare), which makes the two
// consistent by construction; this is the same rule applied to
// positions built in memory, which never go through Load.
//
// A decline the label does not allow stays its own bucket whatever
// the pass would have been: a policy that stops answering is a
// different operational problem from one that answers badly. And
// where there is no pass on offer the runner leaves the decline
// standing (the window really does stall), so DeclineOK is graded on
// its own there.
func declineGrade(p Position) (Outcome, string) {
	if !p.Expected.DeclineOK {
		return OutcomeDecline, ""
	}
	pi := aiseat.PassIndex(p.Input.Moves)
	if pi < 0 {
		return OutcomeAgree, ""
	}
	label := "decline → " + p.Input.Moves[pi].Label
	switch {
	case p.Rejects(pi):
		return OutcomeRejectHit, label
	case p.Accepts(pi):
		return OutcomeAgree, label
	default:
		return OutcomeDisagree, label
	}
}

func summarise(policyName string, positions []Position, results []Result) Report {
	rep := Report{
		Policy:    policyName,
		Positions: len(positions),
		ByTag:     map[string]TagStats{},
		Results:   results,
	}
	var (
		lat       []time.Duration
		prompt    []int
		outTokens []int
		reasoning []int
	)
	for i, res := range results {
		labelled := res.Outcome != OutcomeSkipped
		if labelled {
			rep.Labelled++
			lat = append(lat, res.Latency)
		}
		if res.PromptBytes > 0 {
			prompt = append(prompt, res.PromptBytes)
		}
		if res.Usage.OutputTokens > 0 {
			outTokens = append(outTokens, res.Usage.OutputTokens)
		}
		if res.ReasoningChars > 0 {
			reasoning = append(reasoning, res.ReasoningChars)
		}
		rep.Tokens.InputTokens += res.Usage.InputTokens
		rep.Tokens.OutputTokens += res.Usage.OutputTokens
		rep.Tokens.CacheReadTokens += res.Usage.CacheReadTokens
		rep.Tokens.CacheWriteTokens += res.Usage.CacheWriteTokens
		rep.Tokens.CachedPromptTokens += res.Usage.CachedPromptTokens

		switch res.Outcome {
		case OutcomeAgree:
			rep.Agree++
		case OutcomeRejectHit:
			rep.RejectHits++
		case OutcomeDisagree:
			rep.Disagree++
		case OutcomeMalformed:
			rep.Malformed++
		case OutcomeOutOfRange:
			rep.OutOfRange++
		case OutcomeTimeout:
			rep.Timeouts++
		case OutcomeError:
			rep.Errors++
		case OutcomeDecline:
			rep.Declines++
		case OutcomeSkipped:
		}
		for _, tag := range positions[i].Tags {
			t := rep.ByTag[tag]
			t.Positions++
			if labelled {
				t.Labelled++
			}
			switch res.Outcome {
			case OutcomeAgree:
				t.Agree++
			case OutcomeRejectHit:
				t.RejectHits++
			}
			rep.ByTag[tag] = t
		}
	}
	rep.Latency = aiseat.PercentilesOf(lat)
	rep.PromptBytesP50 = medianInt(prompt)
	rep.OutputTokensP50 = medianInt(outTokens)
	rep.ReasoningReplies = len(reasoning)
	rep.ReasoningCharsP50 = medianInt(reasoning)
	for _, n := range reasoning {
		if n > rep.ReasoningCharsMax {
			rep.ReasoningCharsMax = n
		}
	}
	return rep
}

// medianInt is the lower median, 0 for an empty slice. It sorts xs.
func medianInt(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	sort.Ints(xs)
	return xs[(len(xs)-1)/2]
}

// Markdown renders the report as the block that goes into a PR
// description or the ADR. It is the same shape the arena prints, so
// the two read as one report when both are pasted.
func (r Report) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "### Position suite — `%s`\n\n", r.Policy)
	if r.Note != "" {
		fmt.Fprintf(&b, "%s · max think %s\n\n", r.Note, r.MaxThink)
	}
	fmt.Fprintf(&b, "%d positions, %d labelled, **%.0f%% agreement**", r.Positions, r.Labelled, r.AgreeRate()*100)
	if skipped := r.Positions - r.Labelled; skipped > 0 {
		fmt.Fprintf(&b, " (%d unlabelled, skipped)", skipped)
	}
	b.WriteString("\n\n")

	b.WriteString("| agree | reject-hit | disagree | decline | malformed | out-of-range | timeout | error |\n")
	b.WriteString("|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	fmt.Fprintf(&b, "| %d | %d | %d | %d | %d | %d | %d | %d |\n\n",
		r.Agree, r.RejectHits, r.Disagree, r.Declines, r.Malformed, r.OutOfRange, r.Timeouts, r.Errors)

	if len(r.ByTag) > 0 {
		tags := make([]string, 0, len(r.ByTag))
		for t := range r.ByTag {
			tags = append(tags, t)
		}
		sort.Strings(tags)
		b.WriteString("| tag | labelled | agree | agree % | reject-hits |\n")
		b.WriteString("|---|---:|---:|---:|---:|\n")
		for _, t := range tags {
			s := r.ByTag[t]
			fmt.Fprintf(&b, "| %s | %d | %d | %.0f%% | %d |\n", t, s.Labelled, s.Agree, s.AgreeRate()*100, s.RejectHits)
		}
		b.WriteString("\n")
	}

	fmt.Fprintf(&b, "latency p50 %v · p99 %v · max %v",
		r.Latency.P50.Round(time.Microsecond), r.Latency.P99.Round(time.Microsecond), r.Latency.Max.Round(time.Microsecond))
	if r.PromptBytesP50 > 0 {
		fmt.Fprintf(&b, " · prompt bytes p50 %d", r.PromptBytesP50)
	}
	if r.Tokens.InputTokens > 0 || r.Tokens.OutputTokens > 0 {
		fmt.Fprintf(&b, " · tokens in %d / out %d", r.Tokens.InputTokens, r.Tokens.OutputTokens)
	}
	if r.OutputTokensP50 > 0 {
		fmt.Fprintf(&b, " · out tokens p50 %d", r.OutputTokensP50)
	}
	b.WriteString("\n")
	if r.ReasoningReplies > 0 {
		fmt.Fprintf(&b, "\nreasoning: %d of %d labelled positions, chars p50 %d · max %d\n",
			r.ReasoningReplies, r.Labelled, r.ReasoningCharsP50, r.ReasoningCharsMax)
	}

	var misses []Result
	for _, res := range r.Results {
		if res.Outcome.Miss() {
			misses = append(misses, res)
		}
	}
	if len(misses) > 0 {
		b.WriteString("\nMisses:\n\n")
		for _, m := range misses {
			fmt.Fprintf(&b, "- `%s` **%s** — chose %d %q, wanted %v", m.ID, m.Outcome, m.Index, m.Label, m.Want)
			if m.Note != "" {
				fmt.Fprintf(&b, " — %s", m.Note)
			}
			if len(m.Gate) > 0 {
				fmt.Fprintf(&b, " (gated: %s)", strings.Join(m.Gate, ", "))
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// keepGrade grades a payment label (Expected.Keep, #6677, #6678): the
// policy's ManaKeeper must price every source to keep above 0 and above
// the cheapest source that could pay in its place (Spend), for the
// labelled cast. The enumerator locks the dearest first, so a keep
// priced above a source that can pay instead is one it locks. A policy
// without the hook, or one that prices nothing, disagrees: its seat pays
// from every source. The label shown is the cheapest source kept and the
// cheapest that could pay instead.
func keepGrade(p Position, policy aiseat.Policy) (Outcome, string) {
	k := p.Expected.Keep
	keeper, ok := aiseat.Capability[aiseat.ManaKeeper](policy)
	if !ok {
		return OutcomeDisagree, "no mana kept"
	}
	order := keeper.ManaKeep(p.Input)
	if order == nil {
		return OutcomeDisagree, "no mana kept"
	}
	spell, err := uuid.Parse(k.Spell)
	if err != nil {
		return OutcomeError, "bad spell id"
	}
	cast := legal.ManaKeepCast{Spell: spell, Mana: k.Mana}
	price := func(id string) float64 {
		u, err := uuid.Parse(id)
		if err != nil {
			return 0
		}
		return order(cast, legal.TargetCandidate{ID: u})
	}
	minKeep, minSpend := 0.0, 0.0
	for i, id := range k.Keep {
		if v := price(id); i == 0 || v < minKeep {
			minKeep = v
		}
	}
	for i, id := range k.Spend {
		if v := price(id); i == 0 || v < minSpend {
			minSpend = v
		}
	}
	label := fmt.Sprintf("keep %.2f over spend %.2f", minKeep, minSpend)
	if minKeep > 0 && minKeep > minSpend {
		return OutcomeAgree, label
	}
	return OutcomeDisagree, label
}
