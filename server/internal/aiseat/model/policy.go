// Package aiseat runs a bot in a seat: a goroutine that watches a
// ws.Room, asks a Policy which legal move to make whenever the seat
// has a decision, and dispatches it through the same action path a
// WebSocket client uses. ADR 0033 §2–§3.
//
// The hidden-information guarantee is structural: a Policy receives
// an Input built only from the seat's filtered protocol.GameView and
// the legal.Move list, never a *game.Game. Real policies (heuristic,
// model-backed) land in subpackages under aiseat/ that are forbidden
// from importing internal/game. That ban is enforced by
// TestPolicyPackagesDoNotImportGame in aiseat/heuristic — it walks
// every package under aiseat/ rather than just its own, so a policy
// written later is covered without its author having to know.
package model

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
)

// ModelProfile is one model and how to ask it. Two of these make the
// cheap/frontier split ADR 0033 §5 asks for.
//
// Effort and Thinking are strings rather than bools because the
// options differ by model and a wrong one is a 400: some models
// reject output_config.effort outright, and disabling thinking is
// accepted on some and refused on others at high effort. Empty omits
// the field, which is always valid.
type ModelProfile struct {
	// ID is the provider's model id.
	ID string
	// Effort maps to output_config.effort. Empty omits it.
	Effort string
	// Thinking is "", "adaptive" or "disabled". Empty omits it and
	// takes the model's own default.
	Thinking string
	// MaxTokens caps the reply. The reply is one small JSON object.
	MaxTokens int
	// Temperature and Seed are Request's own (ADR 0052 §5). Nil, the
	// shipped value of both, omits the field.
	Temperature *float64
	Seed        *int64
}

// Config tunes the funnel. Use DefaultConfig or StrongConfig; the
// zero value has no models in it.
type Config struct {
	// Tier is the reported policy name: "assisted" or "strong".
	Tier string
	// Fallback is Layer B. Nil installs heuristic.New(), which is
	// what every tier should use — ADR 0033 §6 defines the heuristic
	// as the fallback under every model failure, and a policy
	// configured without one is a policy with nothing underneath it.
	Fallback aiseat.Policy
	// Client is the model transport. **Nil is legal**: the policy
	// then runs as Layer A + Layer B and says so in every record.
	// A deployment with no API key is a supported deployment.
	Client Client
	// Routine answers the ordinary windows; Frontier answers the
	// escalated ones.
	Routine  ModelProfile
	Frontier ModelProfile
	// Deck is the static, prompt-cached half of the prompt.
	Deck DeckProfile
	// Meter is the shared Layer A absorption meter. Optional.
	Meter *rules.Meter

	// MaxCandidates caps how many moves the model is shown. The pass
	// and Layer B's own pick are always among them.
	MaxCandidates int
	// MaxZoneCards caps how much of a zone the prompt renders.
	MaxZoneCards int

	// Epsilon is the margin under which the heuristic's top two
	// candidates count as a tie and the window escalates.
	Epsilon float64
	// ThreatPower is the total creature power one opponent must have
	// on board before "removal is available" counts as a high-stakes
	// window, and ThreatCreature is the same for a single creature.
	ThreatPower    int
	ThreatCreature int
	// DangerLife is the life total at or below which every removal
	// window is a high-stakes window.
	DangerLife int
	// WideTargetCount is ADR 0033's ">4 candidates" on a pick_target
	// choice.
	WideTargetCount int
	// AlwaysEscalate makes every window that survives Layer A go to
	// the frontier model. This is the `strong` tier.
	AlwaysEscalate bool

	// Improvise turns ADR 0033 §8 improvisation on for this seat: an
	// uncatalogued spell of the seat's own that resolves into silence
	// is applied by hand, through a validated, announced, undoable
	// bundle. See improvise.go. On for the model tiers by default;
	// `false` is a complete, supported seat that simply never
	// improvises — which is what every tier did before #686.
	Improvise bool
	// ContextTokens is the model server's context size. Zero, the
	// default, never shrinks a prompt; set, a decision prompt estimated
	// not to fit loses material in a fixed order. See contextguard.go.
	ContextTokens int
	// Improv is the model profile an improvisation call uses. The
	// FRONTIER model, not the routine one: writing a bundle from
	// oracle text is the hardest thing a seat is ever asked to do and
	// the rarest, and MaxTokens is larger because a bundle is a
	// paragraph where a decision is a number. Empty ID takes
	// Frontier.ID.
	Improv ModelProfile
	// MaxImprovCalls is the hard per-game, per-seat cap on
	// improvisation model calls — the thing that makes improvisation
	// spend bounded rather than merely rare. Zero takes
	// defaultMaxImprovCalls.
	MaxImprovCalls int

	// Reserve is held back from the runner's deadline so that a
	// model call which runs long still leaves time to return Layer
	// B's answer and dispatch it. ADR 0033 §10: the table never
	// waits on a bot.
	Reserve time.Duration
	// MinBudget is the least time worth starting a call with. Below
	// it the policy does not dial at all.
	MinBudget time.Duration
	// MaxCall bounds a call when the caller supplied no deadline —
	// which the runner always does, but a Policy is a public
	// interface and a test may not.
	MaxCall time.Duration

	// RecordsKept bounds the per-decision record ring. Default 256.
	RecordsKept int
	// Log receives one line per model call. Nil uses slog.Default.
	Log *slog.Logger
}

// Tier names (ADR 0033 §6).
const (
	TierAssisted = "assisted"
	TierStrong   = "strong"
)

// DefaultConfig is the `assisted` tier: Layer A, Layer B, a cheap
// model on routine windows and a frontier model on the escalation
// triggers. This is ADR 0033's default tier.
//
// The model ids are the shipped default and are meant to be
// overridden from configuration; they are named here rather than
// left blank so that a caller who supplies only a Client gets a
// working policy instead of a 404.
//
// # The latency budget is tight and nobody has measured it yet
//
// ADR 0033 §10 sets MaxThink at 2s for `assisted`. Reserve takes
// 250ms of that, MaxCall caps the rest at 1.5s, and a frontier model
// with thinking on can take longer than 1.5s on a hard position. The
// failure is safe — the window falls back to the heuristic and the
// table never waits — but a funnel that pays for frontier calls and
// then discards most of them is worse than not making them.
//
// This cannot be settled offline: there is no endpoint in CI, so the
// real distribution of call latencies is unknown. The knobs for when
// somebody has one are all here — lower Frontier.Effort, set
// Frontier.Thinking to "disabled", raise the tier's MaxThink, or
// point Frontier at the routine model and keep the escalation only
// for the wider candidate list. Watch Stats.MaxModelLatency and
// Stats.ByFallback[FallbackError] to decide which.
func DefaultConfig() Config {
	return Config{
		Tier: TierAssisted,
		// Cheap and fast: the routine model answers windows where the
		// heuristic already has a defensible answer and the model is
		// being asked to do better, not to rescue anything.
		Routine: ModelProfile{ID: "claude-haiku-4-5", MaxTokens: 128},
		// The frontier model, at low effort. Low is not a cost
		// dodge — MaxThink is two seconds, and a deep reasoning pass
		// that lands after the deadline is worth exactly as much as
		// no answer at all.
		Frontier: ModelProfile{ID: "claude-opus-5", Effort: "low", MaxTokens: 256},
		// ADR 0033 §8 (amended 2026-09-19, #686). The frontier model,
		// with room for a bundle rather than an index.
		Improvise:      true,
		Improv:         ModelProfile{ID: "claude-opus-5", Effort: "low", MaxTokens: 1024},
		MaxImprovCalls: defaultMaxImprovCalls,

		MaxCandidates:   24,
		MaxZoneCards:    24,
		Epsilon:         0.75,
		ThreatPower:     8,
		ThreatCreature:  5,
		DangerLife:      12,
		WideTargetCount: 4,

		Reserve:     250 * time.Millisecond,
		MinBudget:   200 * time.Millisecond,
		MaxCall:     1500 * time.Millisecond,
		RecordsKept: 256,
	}
}

// StrongConfig is the `strong` tier: ADR 0033 §6's "A + C, wider
// candidates".
//
// One line of that row is not implemented and saying so is better
// than pretending: **"1-ply sim on top-K" is not here.** Simulating a
// move means cloning a game, cloning a game means holding a
// *game.Game, and a policy may not have one (ADR 0033 §3; the import
// test fails the build over it). This is the same collision sub-PR 6
// hit with "Δscore on a cloned game", and it resolves the same way —
// the guarantee is worth more than the lookahead. What `strong`
// actually buys is a wider candidate list and the frontier model on
// every window that Layer A did not settle, with a larger MaxThink
// (5s, per ADR 0033 §10) to pay for it.
func StrongConfig() Config {
	c := DefaultConfig()
	c.Tier = TierStrong
	c.AlwaysEscalate = true
	c.MaxCandidates = 40
	c.MaxZoneCards = 40
	c.Frontier.Effort = "medium"
	c.Improv.Effort = "medium"
	c.MaxCall = 4 * time.Second
	return c
}

// ThinkingAdaptive is the ModelProfile.Thinking value that asks for
// the model's own thinking: `think: true` and no `reasoning_effort` on
// the OpenAI-compatible transport, `thinking: {"type": "adaptive"}` on
// Anthropic's.
const ThinkingAdaptive = "adaptive"

// DefaultThinkingMaxTokens is the per-call reply budget WithThinking
// uses when the caller names none (#2196). The routine profile's 128
// is sized for a JSON object with a number in it; a thinking model
// writes its reasoning out of the same budget. qwen3.6:35b-a3b on the
// position suite (#2196) wrote about 1,700 tokens a window at the
// median and up to ~3,600; at 4000 one reply in 66 ran out before the
// answer, at 8000 none did. A budget the thinking runs past leaves
// `content` empty and the window malformed, so this errs long. See
// docs/bot.md, "Letting the model think".
const DefaultThinkingMaxTokens = 8000

// DefaultThinkingMaxThink is the per-window deadline a thinking run
// gets when the operator named none (CMDCTRL_BOT_MAX_THINK, boteval's
// --max-think). The local transport's 20s is sized for a model that
// answers with a number; thinking at the ~80 tokens a second
// qwen3.6:35b-a3b manages on a 16 GB card, a full DefaultThinkingMaxTokens
// budget is about 100s on top of the prompt. See docs/bot.md, "Letting
// the model think".
const DefaultThinkingMaxThink = 120 * time.Second

// WithThinking returns c with the decision profiles — Routine and
// Frontier — asking for the model's own thinking, and their reply
// budget raised to maxTokens (DefaultThinkingMaxTokens when <= 0).
//
// It is an EXPERIMENT switch (#2196), off unless a deployment or a
// boteval run asks for it: ADR 0052 §7 keeps native thinking off
// because it is unbounded and a trace cut off by the cap loses the
// whole answer. That is still true, and nothing here changes the
// default; this exists so the suite and the arena can measure what
// thinking buys on a local model whose time is cheap.
//
// Improv is left alone. Improvisation writes a bundle, not a pick, and
// has its own budget and its own question; thinking there is a
// separate experiment.
func (c Config) WithThinking(maxTokens int) Config {
	if maxTokens <= 0 {
		maxTokens = DefaultThinkingMaxTokens
	}
	c.Routine.Thinking, c.Frontier.Thinking = ThinkingAdaptive, ThinkingAdaptive
	c.Routine.MaxTokens, c.Frontier.MaxTokens = maxTokens, maxTokens
	return c
}

// The thinking experiment's env vars (#2196). cmd/server reads them at
// boot and boteval takes them as fallbacks for --think and
// --max-tokens.
const (
	// EnvBotThink set truthy turns the model's own thinking on for the
	// decision calls. Unset or falsey is the default: off.
	EnvBotThink = "CMDCTRL_BOT_THINK"
	// EnvBotMaxTokens is the decision calls' reply budget, in tokens.
	// Unset keeps each profile's own, or DefaultThinkingMaxTokens with
	// thinking on.
	EnvBotMaxTokens = "CMDCTRL_BOT_MAX_TOKENS"
)

// ThinkingFromEnv reads EnvBotThink and EnvBotMaxTokens. A value it
// does not recognise is an error rather than a default: an experiment
// that silently ran with thinking off would report the baseline under
// the experiment's name.
func ThinkingFromEnv() (think bool, maxTokens int, err error) {
	switch raw := strings.ToLower(strings.TrimSpace(os.Getenv(EnvBotThink))); raw {
	case "", "0", "false", "no", "off":
	case "1", "true", "yes", "on":
		think = true
	default:
		return false, 0, fmt.Errorf("%s=%q: want 1 or 0", EnvBotThink, raw)
	}
	if raw := strings.TrimSpace(os.Getenv(EnvBotMaxTokens)); raw != "" {
		n, perr := strconv.Atoi(raw)
		if perr != nil || n <= 0 {
			return false, 0, fmt.Errorf("%s=%q: want a positive number of tokens", EnvBotMaxTokens, raw)
		}
		maxTokens = n
	}
	return think, maxTokens, nil
}

// WithMaxTokens returns c with the decision profiles' reply budget set
// to n, leaving thinking as it is. Zero or less changes nothing.
func (c Config) WithMaxTokens(n int) Config {
	if n > 0 {
		c.Routine.MaxTokens, c.Frontier.MaxTokens = n, n
	}
	return c
}

// EnvBotTemperature is the decision calls' sampling temperature on a
// self-hosted model (ADR 0052 §5). Unset sends none, so the server's own
// default applies.
const EnvBotTemperature = "CMDCTRL_BOT_TEMPERATURE"

// maxStopReason bounds the stop reason a record keeps, in bytes. The
// real ones are one word; the text is the server's, so it is not
// trusted to be.
const maxStopReason = 40

// maxTemperature is the top of the OpenAI-compatible range.
const maxTemperature = 2

// ParseTemperature reads a temperature from an env var or a flag. Empty
// is nil: send none.
func ParseTemperature(raw string) (*float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := strconv.ParseFloat(raw, 64)
	// Negated so that NaN, which compares false to everything, is refused.
	if err != nil || !(t >= 0 && t <= maxTemperature) {
		return nil, fmt.Errorf("temperature %q: want a number from 0 to %d", raw, maxTemperature)
	}
	return &t, nil
}

// TemperatureFromEnv reads EnvBotTemperature. A malformed value is an
// error for ThinkingFromEnv's reason: a run that silently used the
// server's default would be reported under the setting's name.
func TemperatureFromEnv() (*float64, error) {
	t, err := ParseTemperature(os.Getenv(EnvBotTemperature))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", EnvBotTemperature, err)
	}
	return t, nil
}

// WithTemperature returns c with the decision profiles' temperature set
// to t. Nil changes nothing. Improv is left alone, as WithThinking
// leaves it.
//
// ADR 0052 §5 wants 0 as the local default. It is opt-in until a suite
// and arena run on a real model says what it does to play (#837).
func (c Config) WithTemperature(t *float64) Config {
	if t != nil {
		c.Routine.Temperature, c.Frontier.Temperature = t, t
	}
	return c
}

func (c Config) withDefaults() Config {
	if c.Tier == "" {
		c.Tier = TierAssisted
	}
	if c.Fallback == nil {
		c.Fallback = heuristic.New()
	}
	if c.MaxCandidates <= 0 {
		c.MaxCandidates = 24
	}
	if c.MaxZoneCards <= 0 {
		c.MaxZoneCards = 24
	}
	if c.Epsilon <= 0 {
		c.Epsilon = 0.75
	}
	if c.ThreatPower <= 0 {
		c.ThreatPower = 8
	}
	if c.ThreatCreature <= 0 {
		c.ThreatCreature = 5
	}
	if c.DangerLife <= 0 {
		c.DangerLife = 12
	}
	if c.WideTargetCount <= 0 {
		c.WideTargetCount = 4
	}
	if c.Reserve <= 0 {
		c.Reserve = 250 * time.Millisecond
	}
	if c.MinBudget <= 0 {
		c.MinBudget = 200 * time.Millisecond
	}
	if c.MaxCall <= 0 {
		c.MaxCall = 1500 * time.Millisecond
	}
	if c.RecordsKept <= 0 {
		c.RecordsKept = 256
	}
	if c.Improv.ID == "" {
		c.Improv.ID = c.Frontier.ID
	}
	if c.Improv.MaxTokens <= 0 {
		c.Improv.MaxTokens = 1024
	}
	if c.MaxImprovCalls <= 0 {
		c.MaxImprovCalls = defaultMaxImprovCalls
	}
	if c.Log == nil {
		c.Log = slog.Default()
	}
	return c
}

// ranker is the optional Layer B extension that exposes the scorer's
// working. aiseat/heuristic implements it; a policy that does not is
// still a complete fallback, it just cannot fire the close-call
// escalation trigger.
type ranker interface {
	Rank(ctx context.Context, in aiseat.Input) []heuristic.Candidate
}

// Policy is the funnel: Layer A, then Layer B, then — for the windows
// that earn it — Layer C. Construct one per bot seat.
type Policy struct {
	cfg    Config
	static []Block
	// staticNoList is static without the decklist's cards, for a prompt
	// the context guard has to shrink that far.
	staticNoList []Block
	rec          *recorder
	// improv is ADR 0033 §8's tracker: which of this seat's own
	// uncatalogued spells have crossed the stack. See improvise.go.
	improv *improvTracker
	// deckIndex is cfg.Deck.Cards by lowercased name, which is how
	// the improviser gets a card's oracle text. Built once: the
	// profile is configuration and does not change for the life of
	// the seat.
	deckIndex map[string]DeckCard
	// truncWarn limits the truncation warning. See truncation.go.
	truncWarn warnLimiter
	// overWarn limits the context guard's. See contextguard.go.
	overWarn warnLimiter
}

// New returns a funnel policy. cfg.Client may be nil, in which case
// this is Layer A + Layer B wearing the tier's name.
func New(cfg Config) *Policy {
	cfg = cfg.withDefaults()
	idx := make(map[string]DeckCard, len(cfg.Deck.Cards))
	for _, c := range cfg.Deck.Cards {
		idx[strings.ToLower(strings.TrimSpace(c.Name))] = c
	}
	noList := cfg.Deck
	noList.Cards = nil
	return &Policy{
		cfg:       cfg,
		static:    cfg.Deck.staticBlocks(),
		rec:       newRecorder(cfg.RecordsKept, cfg.Tier),
		improv:    newImprovTracker(),
		deckIndex: idx,

		staticNoList: noList.staticBlocks(),
	}
}

// Name is the tier name (ADR 0033 §6).
func (p *Policy) Name() string { return p.cfg.Tier }

// Stats snapshots the per-decision instrumentation.
func (p *Policy) Stats() Stats { return p.rec.snapshot() }

// Records returns the retained per-decision records, oldest first.
func (p *Policy) Records() []DecisionRecord { return p.rec.records() }

// Compile-time assertion: the funnel reports its own spend (#735).
var _ aiseat.Spender = (*Policy)(nil)

// Spend is what this seat has cost so far, split into the two
// purposes a funnel dials a model for: deciding a window, and writing
// an improvisation bundle (ADR 0033 §5 and §8).
//
// It is the SAME counters Stats already publishes, projected into the
// package-neutral shape the runner, the decision log and the admin
// summary all read — see aiseat/spend.go. It is a projection rather
// than a second tally on purpose: two counters for one fact drift,
// and the one that drifts is always the one somebody is quoting.
//
// Safe to call while the seat plays; the recorder has its own lock.
func (p *Policy) Spend() aiseat.Spend {
	st := p.rec.snapshot()
	return aiseat.Spend{
		Decision: aiseat.PurposeSpend{
			Calls:   st.ModelCalls,
			Usage:   traceUsage(st.Usage),
			Latency: st.ModelLatency,
		},
		Improvisation: aiseat.PurposeSpend{
			Calls:   st.ImprovCalls,
			Usage:   traceUsage(st.ImprovUsage),
			Latency: st.ImprovLatency,
		},
	}
}

// Compile-time assertion: the funnel reports its own layer/escalation
// counters (#505 part 2).
var _ aiseat.PolicyStatser = (*Policy)(nil)

// PolicyStats projects the funnel's per-decision instrumentation into
// the package-neutral shape aiseat.Runner.PolicyStats reads — see
// aiseat/stats_accessor.go. Same reasoning as Spend just above: a
// projection of the counters Stats already publishes, not a second
// tally that could drift from it.
//
// Safe to call while the seat plays; the recorder has its own lock.
func (p *Policy) PolicyStats() aiseat.PolicyStats {
	st := p.rec.snapshot()
	return aiseat.PolicyStats{
		Windows:         st.Windows,
		ByLayer:         st.ByLayer,
		ByEscalation:    st.ByEscalation,
		ByFallback:      st.ByFallback,
		ByPick:          st.ByPick,
		Escalated:       st.Escalated,
		ModelCalls:      st.ModelCalls,
		ModelTimeouts:   st.ModelTimeouts,
		Usage:           traceUsage(st.Usage),
		ModelLatency:    st.ModelLatency,
		MaxModelLatency: st.MaxModelLatency,
		ByImprov:        st.ByImprov,
		ImprovCalls:     st.ImprovCalls,
		ImprovUsage:     traceUsage(st.ImprovUsage),
		ImprovLatency:   st.ImprovLatency,
	}
}

// Unwrap is Layer B, the policy underneath the funnel.
//
// It is what keeps every OPTIONAL Policy extension alive through this
// wrapper — #687's TargetOrderer, #1013's CostFuelPricer, and the one
// written next year — without the funnel having to name any of them.
// aiseat.Capability walks the chain and takes the outermost
// implementer, so an extension the funnel DOES implement (Tracer,
// Conceder, Improviser, Spender) is still the funnel's own. See
// aiseat/capability.go, and #1060 for what the absence of this cost:
// the `assisted` and `strong` seats ordered no targets and priced no
// fuel for a month, on every table the lobby could build.
func (p *Policy) Unwrap() aiseat.Policy { return p.cfg.Fallback }

// Compile-time assertion: the funnel says what it wraps.
var _ aiseat.Unwrapper = (*Policy)(nil)

// ShouldConcede forwards to Layer B. Conceding is a judgement about
// the position and the heuristic already makes it conservatively; a
// model call to decide whether to scoop would be the most expensive
// possible way to answer the question least often asked.
func (p *Policy) ShouldConcede(in aiseat.Input) bool {
	c, ok := aiseat.Capability[aiseat.Conceder](p.cfg.Fallback)
	return ok && c.ShouldConcede(in)
}

// Decide runs the funnel.
//
// The order is the whole design. Layer B is computed BEFORE the model
// is called, so that by the time anything can go wrong there is
// already an answer in hand: an outage, a timeout, a reply that is
// not JSON and a number that is not a move all take the same path and
// all cost nothing but the latency already spent.
func (p *Policy) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	d, _, err := p.DecideTraced(ctx, in)
	return d, err
}

// Compile-time assertion: the funnel is a Tracer.
var _ aiseat.Tracer = (*Policy)(nil)

// DecideTraced is Decide with the funnel's working attached: which
// layer answered, what Layer B ranked, the exact prompt the model was
// shown, its raw reply, the index parsed out of it, and what the call
// cost.
//
// It is the same decision, not a second one — Decide is a thin
// wrapper around the same code — so a caller must use one or the
// other and never both on a window: two calls are two model calls.
func (p *Policy) DecideTraced(ctx context.Context, in aiseat.Input) (aiseat.Decision, aiseat.Trace, error) {
	d, tr, err := p.decideTraced(ctx, in)
	// The layer that answered, for the runner's
	// cmdctrl_bot_decisions_total (aiseat.NoteLayer).
	aiseat.NoteLayer(ctx, tr.Layer)
	return d, tr, err
}

func (p *Policy) decideTraced(ctx context.Context, in aiseat.Input) (aiseat.Decision, aiseat.Trace, error) {
	started := time.Now()
	tr := aiseat.Trace{HeuristicIndex: aiseat.Decline}
	if len(in.Moves) == 0 {
		return aiseat.Decision{}, tr, aiseat.ErrNoMoves
	}

	// --- Layer A ---------------------------------------------------
	v := rules.Resolve(in)
	p.cfg.Meter.Observe(v)
	if v.Absorbed() {
		p.rec.record(DecisionRecord{
			Layer: LayerA, Rule: v.Rule, Index: v.Index,
			Reason: v.Reason, Latency: time.Since(started),
		})
		tr.Layer, tr.Rule = LayerA, v.Rule
		return aiseat.Decision{Index: v.Index, Reason: v.Reason}, tr, nil
	}

	// --- Layer B ---------------------------------------------------
	var cands []heuristic.Candidate
	if r, ok := aiseat.Capability[ranker](p.cfg.Fallback); ok {
		cands = r.Rank(ctx, in)
	}
	tr.Candidates = traceCandidates(cands)
	base, err := p.cfg.Fallback.Decide(ctx, in)
	if err != nil {
		// Nothing is left underneath. Hand the error up; the runner
		// takes the pass.
		p.rec.record(DecisionRecord{
			Layer: LayerB, Fallback: FallbackPolicyError,
			Index: base.Index, Latency: time.Since(started),
		})
		tr.Layer, tr.Fallback = LayerB, FallbackPolicyError
		return base, tr, err
	}

	rec := DecisionRecord{
		Layer:       LayerB,
		Escalations: p.escalationReasons(in, cands),
		Index:       base.Index,
		Reason:      base.Reason,
	}
	tr.Layer, tr.HeuristicIndex, tr.Escalations = LayerB, base.Index, rec.Escalations
	finish := func(d aiseat.Decision) (aiseat.Decision, aiseat.Trace) {
		rec.Latency = time.Since(started)
		p.rec.record(rec)
		tr.Layer, tr.Fallback = rec.Layer, rec.Fallback
		return d, tr
	}

	// --- Layer C ---------------------------------------------------
	if p.cfg.Client == nil {
		rec.Fallback = FallbackNoClient
		d, tr := finish(base)
		return d, tr, nil
	}
	budget := p.budget(ctx)
	if budget < p.cfg.MinBudget {
		rec.Fallback = FallbackNoBudget
		d, tr := finish(base)
		return d, tr, nil
	}
	profile := p.cfg.Routine
	if len(rec.Escalations) > 0 {
		profile = p.cfg.Frontier
	}
	rec.Model = profile.ID
	tr.Model = profile.ID

	req, dropped := p.request(profile, in, cands, base.Index)
	rec.PromptDropped, tr.PromptDropped = dropped, dropped
	p.warnOverContext(req)
	tr.Prompt = tracePrompt(req)

	callCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	callStarted := time.Now()
	resp, cerr := p.cfg.Client.Complete(callCtx, req)
	if errors.Is(cerr, ErrBudgetExceeded) {
		// The spend guard refused before any request left the process
		// (#2980): not an attempt, not an error, and not worth a WARN
		// per window while the cap stays spent. Layer B's answer was
		// computed first, so this costs nothing but the lookup.
		rec.Fallback = FallbackBudgetCapped
		rec.Model, tr.Model = "", ""
		p.cfg.Log.Debug("bot model call skipped: spend cap reached or model calls switched off", "tier", p.cfg.Tier)
		d, tr := finish(base)
		return d, tr, nil
	}
	rec.Attempted = true
	rec.ModelLatency = time.Since(callStarted)
	rec.Usage = resp.Usage
	rec.ReasoningChars = len(resp.Reasoning)
	tr.ModelLatency, tr.Usage, tr.Reply = rec.ModelLatency, traceUsage(resp.Usage), resp.Text
	tr.ReasoningChars = rec.ReasoningChars
	rec.StopReason = Truncate(OneLine(resp.StopReason), maxStopReason)
	tr.StopReason = rec.StopReason
	if cerr != nil {
		rec.Fallback = FallbackError
		// A deadline miss is a different operational problem from an
		// outage or a 500, and on a self-hosted model it is the
		// LIKELY one: the machine is simply slower than this tier's
		// MaxThink. It stays under FallbackError — it is still a call
		// that failed — but it is counted and named separately,
		// because "your model is too slow, raise the deadline" and
		// "your endpoint is down" have different fixes and the seat
		// looks identical from the table either way.
		if errors.Is(cerr, context.DeadlineExceeded) {
			rec.TimedOut = true
			tr.TimedOut = true
			p.cfg.Log.Warn("bot model call TIMED OUT; playing the heuristic's move — the model is slower than this tier's deadline (raise CMDCTRL_BOT_MAX_THINK)",
				"tier", p.cfg.Tier, "model", profile.ID, "took", rec.ModelLatency, "budget", budget)
			d, tr := finish(base)
			return d, tr, nil
		}
		p.cfg.Log.Warn("bot model call failed; playing the heuristic's move",
			"tier", p.cfg.Tier, "model", profile.ID, "took", rec.ModelLatency, "err", cerr)
		d, tr := finish(base)
		return d, tr, nil
	}

	ans := ResolveAnswer(resp.Text, req.Choices, len(in.Moves))
	if sign := truncationSign(req, resp, ans.Fallback == FallbackMalformed); sign != "" && cutsPrompts(p.cfg.Client) {
		rec.PromptTruncation, tr.PromptTruncation = sign, sign
		p.warnTruncated(sign, req, resp)
	}
	if ans.Err == nil {
		parsed := ans.Parsed
		tr.ParsedIndex = &parsed
		tr.ParsedMove = ans.Move
	}
	switch ans.Fallback {
	case FallbackMalformed:
		rec.Fallback = FallbackMalformed
		p.cfg.Log.Warn("bot model reply was not an index; playing the heuristic's move",
			"tier", p.cfg.Tier, "model", profile.ID, "reply", Truncate(resp.Text, 200))
		d, tr := finish(base)
		return d, tr, nil
	case FallbackOutOfRange:
		// The one failure the closed move list makes harmless: a
		// number that is not a move, with no label that names exactly
		// one listed move either, is not a move. See answer.go.
		rec.Fallback = FallbackOutOfRange
		p.cfg.Log.Warn("bot model chose a move that was not offered; playing the heuristic's move",
			"tier", p.cfg.Tier, "model", profile.ID, "index", ans.Parsed,
			"move", Truncate(OneLine(ans.Move), 120), "moves", len(in.Moves))
		d, tr := finish(base)
		return d, tr, nil
	}
	if ans.Pick != PickIndex && ans.Pick != PickUnlabelled {
		// The number and the words disagreed and one of them was
		// taken. Not a failure — the answer is a listed move — but
		// the rate at which it happens is what says whether a model
		// can number its moves at all, so each one is a line.
		p.cfg.Log.Info("bot model's number and label disagreed; resolved by "+ans.Pick,
			"tier", p.cfg.Tier, "model", profile.ID, "index", ans.Parsed,
			"move", Truncate(OneLine(ans.Move), 120), "took", ans.Index)
	}

	rec.Layer = LayerC
	rec.Index = ans.Index
	rec.Pick = ans.Pick
	rec.Reason = modelReason(profile.ID, ans.Why)
	chosen := ans.Index
	tr.ModelIndex, tr.Pick = &chosen, ans.Pick
	d, tr := finish(aiseat.Decision{Index: ans.Index, Reason: rec.Reason})
	return d, tr, nil
}

// BuildRequest assembles exactly the model call this window WOULD
// make, and makes none: Layer A, then Layer B's ranking and pick,
// then the prompt.
//
// It exists for the tools that need the prompt without the cost — the
// position suite's labelling screen renders it, `boteval probe` sends
// one of them by hand, and the prompt-size metric measures it. Pulling
// the same bytes out of a Trace would mean paying for a call to see
// what the call would have said.
//
// The returned Verdict is Layer A's. When it absorbed the window
// there is no request to build and the zero Request comes back: the
// model would never have been asked.
func (p *Policy) BuildRequest(ctx context.Context, in aiseat.Input) (Request, []heuristic.Candidate, rules.Verdict) {
	// Resolve, deliberately WITHOUT Meter.Observe: this is not a
	// window the seat played, and counting it would move the
	// absorption rate with calls nobody made.
	v := rules.Resolve(in)
	if len(in.Moves) == 0 || v.Absorbed() {
		return Request{}, nil, v
	}
	var cands []heuristic.Candidate
	if r, ok := aiseat.Capability[ranker](p.cfg.Fallback); ok {
		cands = r.Rank(ctx, in)
	}
	fallback := 0
	if base, err := p.cfg.Fallback.Decide(ctx, in); err == nil {
		fallback = base.Index
	}
	profile := p.cfg.Routine
	if len(p.escalationReasons(in, cands)) > 0 {
		profile = p.cfg.Frontier
	}
	req, _ := p.request(profile, in, cands, fallback)
	return req, cands, v
}

// --- trace projections ----------------------------------------------

func traceCandidates(cands []heuristic.Candidate) []aiseat.Candidate {
	if len(cands) == 0 {
		return nil
	}
	out := make([]aiseat.Candidate, 0, len(cands))
	for _, c := range cands {
		out = append(out, aiseat.Candidate{Index: c.Index, Value: c.Value, Reason: c.Reason})
	}
	return out
}

func tracePrompt(req Request) *aiseat.Prompt {
	pr := &aiseat.Prompt{User: req.User}
	for _, b := range req.System {
		pr.System = append(pr.System, b.Text)
	}
	return pr
}

func traceUsage(u Usage) aiseat.TokenUsage {
	return aiseat.TokenUsage{
		InputTokens:        u.InputTokens,
		OutputTokens:       u.OutputTokens,
		CacheReadTokens:    u.CacheReadTokens,
		CacheWriteTokens:   u.CacheWriteTokens,
		CachedPromptTokens: u.CachedPromptTokens,
	}
}

// budget is how long a model call may take: whatever the runner's
// deadline leaves, less Reserve so there is still time to come back
// with Layer B's answer and dispatch it.
func (p *Policy) budget(ctx context.Context) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return p.cfg.MaxCall
	}
	left := time.Until(deadline) - p.cfg.Reserve
	if left > p.cfg.MaxCall {
		left = p.cfg.MaxCall
	}
	return left
}

// --- parsing the reply ---------------------------------------------

// wireAnswer is the reply's JSON shape. Move is the label the model
// copied (#2196); a reply without it is still an answer.
type wireAnswer struct {
	Index *int   `json:"index"`
	Move  string `json:"move"`
	Why   string `json:"why"`
}

// reply is a parsed reply, before it is resolved against the list.
type reply struct {
	index int
	move  string
	why   string
}

// parseAnswer pulls an index, and the label beside it, out of the
// reply. ResolveAnswer decides what they mean.
//
// It is deliberately tolerant of packaging and strict about content:
// a fenced block, leading prose or a trailing sentence are all
// survivable, because none of them changes which move was chosen and
// the alternative is throwing away a correct answer over a code
// fence. Anything that is not ultimately an integer is malformed and
// goes to Layer B — which is the specified behaviour and a cheap
// failure.
func parseAnswer(text string) (reply, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return reply{}, errors.New("empty reply")
	}
	// A bare integer is a valid answer and costs the fewest tokens.
	if n, err := strconv.Atoi(s); err == nil {
		return reply{index: n}, nil
	}
	// Otherwise the first balanced JSON object in the reply.
	if obj := firstJSONObject(s); obj != "" {
		var a wireAnswer
		if err := json.Unmarshal([]byte(obj), &a); err == nil && a.Index != nil {
			return reply{index: *a.Index, move: a.Move, why: a.Why}, nil
		}
	}
	return reply{}, fmt.Errorf("no index in reply %q", Truncate(s, 120))
}

// firstJSONObject returns the first balanced {...} run in s, ignoring
// braces inside strings. Empty when there is none.
func firstJSONObject(s string) string {
	start, depth := -1, 0
	inStr, escaped := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			if depth == 0 {
				start = i
			}
			depth++
		case '}':
			if depth > 0 {
				depth--
				if depth == 0 && start >= 0 {
					return s[start : i+1]
				}
			}
		}
	}
	return ""
}

func modelReason(model, why string) string {
	why = OneLine(strings.TrimSpace(why))
	if why == "" {
		return model
	}
	return model + ": " + Truncate(why, 120)
}

// Truncate cuts s to at most n bytes, at a rune boundary, adding an
// ellipsis when it cut.
//
// Exported because every caller that shows a model's own text has the
// same problem and there should be one answer to it: a Decision.Reason
// reaches the chat log behind the "show bot reasoning" setting, and a
// probe prints the first 300 characters of a reply. Half a rune is a
// rendering bug in somebody else's code either way.
func Truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}
