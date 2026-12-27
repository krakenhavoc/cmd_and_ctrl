package tiers

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
)

// factory.go is the injection this package's doc comment describes,
// made concrete: an aiseat.PolicyFactory that aiseat.Manager can hold
// without aiseat importing any policy package.
//
// The direction of the dependency is the whole point. aiseat defines
// the interface and holds one; tiers implements it and imports
// aiseat; main.go — the only place above both — constructs the
// implementation and hands it down. Nothing in aiseat ever names
// heuristic, model or rules, so the cycle that would otherwise exist
// does not, and the Manager still seats all four tiers.
//
// What the Manager gets out of it, beyond a policy, is the truth
// about availability: the factory is the only thing that knows
// whether a model transport was configured, so it is the only thing
// that can honestly answer "can this server seat an `assisted` bot".

// Factory builds seat policies for aiseat.Manager. Construct one at
// boot with NewFactory and pass it to Manager.SetPolicyFactory. Safe
// for concurrent use: everything it holds is read-only after
// construction, and the Meter has its own lock.
type Factory struct {
	opt FactoryOptions
}

// DeckProfileFunc resolves a curated-deck ID to the static, prompt-
// cached half of a model prompt. Returning false means "no profile
// for that deck" — a supported case, not an error: the seat then
// plays with the board and the move list but no decklist in the
// prompt.
//
// It is a func rather than an interface, and lives here rather than
// in internal/decks, so that this package does not depend on the deck
// catalog (which depends on the card index, which depends on a
// Scryfall dump). main.go closes over deckprofile.Build and the
// loaded index and passes the result down.
type DeckProfileFunc func(deckID string) (model.DeckProfile, bool)

// FactoryOptions configure every seat this factory builds.
type FactoryOptions struct {
	// Client is the model transport — an Anthropic client, an
	// OpenAI-compatible one pointed at a local model, or nil.
	//
	// Nil is a supported deployment, and it is what decides the
	// availability of the two model tiers: see TierStatus.
	Client model.Client
	// Models overrides the funnel's two model ids. A single-model
	// deployment sets Routine alone.
	Models Models
	// MaxThink overrides the model tiers' hard deadline. Zero takes
	// each tier's default (ADR 0033 §10: 2s, 5s for `strong`).
	MaxThink time.Duration
	// DeckProfile resolves SeatSpec.Deck for the model tiers. Nil
	// means no seat gets a decklist in its prompt.
	DeckProfile DeckProfileFunc
	// NoImprovise turns ADR 0033 §8 improvisation off for every seat
	// this factory builds (CMDCTRL_BOT_IMPROVISE=0). The model tiers
	// have it on by default since #686.
	NoImprovise bool
	// Think and MaxTokens are tiers.Options' own: the model's
	// thinking on for every model seat this factory builds, and the
	// decision calls' reply budget (CMDCTRL_BOT_THINK,
	// CMDCTRL_BOT_MAX_TOKENS; #2196). Both off by default.
	Think     bool
	MaxTokens int
	// Temperature is tiers.Options' own (CMDCTRL_BOT_TEMPERATURE). It is
	// for the server's model: a seat on its owner's own key never gets
	// it, because some hosted models refuse the field.
	Temperature *float64
	// ContextTokens is tiers.Options' own (CMDCTRL_BOT_CONTEXT_TOKENS):
	// the server's own model's context, so not an own-key seat's.
	ContextTokens int
	// Gate is the hosted-model spend guard (#2980). Nil means no guard.
	// It does NOT make a model tier unbuildable: a tier the gate blocks
	// is still built, and its seat plays the heuristic under the tier's
	// name for as long as the cap holds. What it changes is the PICKER,
	// which stops offering the tier (TierStatus) and says why.
	Gate ModelGate
	// Tables, when set, binds the shared client to the seat's table so
	// the spend guard can give each table a share of the pool (#3476).
	// *budget.Budget implements it. An own-key seat never reaches it.
	Tables TableScoper
	// Meter is the shared Layer A absorption meter. Nil allocates
	// one, so Factory.Meter is always readable.
	Meter *rules.Meter
	// OwnKeys builds the client for a seat that runs on its owner's own
	// model key (ADR 0182, *modelkeys.Service). Nil means the feature
	// is off on this server.
	OwnKeys OwnKeyClients
}

// ModelGate reports whether model calls are being made. Blocked is
// the note a player sees when they are not, and empty when they are.
// *budget.Budget implements it.
type ModelGate interface {
	Blocked() string
}

// TableScoper binds a model client to one table (a game id string).
type TableScoper interface {
	ForTable(c model.Client, table string) model.Client
}

// NewFactory builds the factory. The zero FactoryOptions is valid and
// yields a server that can seat `random` and `heuristic` — the two
// tiers that need nothing but the binary.
func NewFactory(opt FactoryOptions) *Factory {
	if opt.Meter == nil {
		opt.Meter = &rules.Meter{}
	}
	return &Factory{opt: opt}
}

// Meter is the shared Layer A absorption meter, for whatever reports
// it. One per server rather than one per table: ADR 0033 §5's
// acceptance number is a property of the funnel, not of a game.
func (f *Factory) Meter() *rules.Meter { return f.opt.Meter }

// Models is the resolved model-id pair this factory builds seats
// with, for the boot log.
func (f *Factory) Models() Models { return f.opt.Models.resolve() }

// HasClient reports whether a model transport is configured — the one
// fact that decides whether the model tiers are on offer.
func (f *Factory) HasClient() bool { return f.opt.Client != nil }

// TierStatus answers whether this server can seat a bot at t.
//
// `random` and `heuristic` need nothing but the binary. `assisted`
// and `strong` need a model transport, AND THIS IS THE DELIBERATE
// PART: without one they are reported unavailable rather than
// offered.
//
// tiers.Options says plainly that a nil Client is legal and that the
// seat "plays on Layer A + B under the tier's own name", and that is
// still true of the POLICY — it is a complete policy, and the outage
// drill depends on it being one. What is not acceptable is OFFERING
// that seat in the picker. A player who chooses "assisted" and gets
// heuristic play under the assisted label has been told something
// false about the game they are playing, and aiseat/tier.go names
// that exact failure as worse than no bot at all. The nil-Client path
// therefore remains fully supported for a seat that is ALREADY
// running when a transport goes away mid-game (which is what the
// funnel's fallback is for), and is not something a picker offers up
// front.
//
// A spend cap or the admin kill switch (#2980) also reports a model
// tier unavailable, with the cap's own note as the reason. That is the
// picker's answer only: see buildable, which NewPolicy asks instead.
func (f *Factory) TierStatus(t aiseat.Tier) aiseat.TierStatus {
	st := f.buildable(t)
	if !st.Available {
		return st
	}
	tier, _ := Parse(string(t))
	if tier.NeedsModel() && f.opt.Gate != nil {
		if note := f.opt.Gate.Blocked(); note != "" {
			return aiseat.TierStatus{Reason: note}
		}
	}
	return st
}

// noModelReason is what the Add bot picker tells a player (#8858). How to
// set a model up is for the operator: cmd/server logs it at boot, and
// docs/bot.md has the detail.
const noModelReason = "this server has no AI model for them to use"

// buildable is TierStatus without the spend gate: can this server
// construct a policy for t at all. A seat whose tier the gate blocks
// is still built, because the lobby may have added it before the cap
// tripped and a seat left idle would stall its table; its model
// client refuses every call and the seat plays Layer B.
func (f *Factory) buildable(t aiseat.Tier) aiseat.TierStatus {
	tier, err := Parse(string(t))
	if err != nil {
		return aiseat.TierStatus{Reason: fmt.Sprintf("%q is not a tier this build knows", t)}
	}
	if tier.NeedsModel() && f.opt.Client == nil {
		return aiseat.TierStatus{Reason: noModelReason}
	}
	return aiseat.TierStatus{Available: true}
}

// RunnerConfig is the pacing a runner gets for this tier: the tier's
// own MaxThink, widened by the deployment's override.
func (f *Factory) RunnerConfig(t aiseat.Tier) aiseat.Config {
	tier, err := Parse(string(t))
	if err != nil {
		return aiseat.ConfigFor(t)
	}
	return tier.RunnerConfigWith(f.opt.MaxThink)
}

// NewPolicy builds the policy for one seat.
//
// A tier this server cannot seat is an error wrapping
// aiseat.ErrTierUnavailable — never a weaker policy under the
// requested name. The Manager logs it and leaves the seat idle, which
// is loud; a downgrade would be silent.
func (f *Factory) NewPolicy(seat aiseat.SeatSpec) (aiseat.Policy, error) {
	tier, err := Parse(seat.Tier)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", aiseat.ErrUnknownTier, seat.Tier)
	}
	if seat.KeyOwner != uuid.Nil && tier.NeedsModel() {
		return f.ownKeyPolicy(tier, seat)
	}
	if st := f.buildable(aiseat.Tier(tier)); !st.Available {
		return nil, fmt.Errorf("%w: %q: %s", aiseat.ErrTierUnavailable, tier, st.Reason)
	}
	client := f.opt.Client
	if tier.NeedsModel() && f.opt.Tables != nil && seat.GameID != uuid.Nil {
		client = f.opt.Tables.ForTable(client, seat.GameID.String())
	}
	opt := Options{
		Meter:       f.opt.Meter,
		Client:      client,
		Models:      f.opt.Models,
		MaxThink:    f.opt.MaxThink,
		NoImprovise: f.opt.NoImprovise,
		Think:       f.opt.Think,
		MaxTokens:   f.opt.MaxTokens,
		Temperature: f.opt.Temperature,

		ContextTokens: f.opt.ContextTokens,
	}
	if tier.NeedsModel() && f.opt.DeckProfile != nil && seat.Deck != "" {
		if profile, ok := f.opt.DeckProfile(seat.Deck); ok {
			opt.Deck = profile
		}
	}
	return New(tier, opt)
}
