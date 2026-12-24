package model

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// contextguard.go is ADR 0052 §5's opt-in guard. When the operator says
// how large the model server's context is, a prompt estimated not to fit
// it loses material here, from the back, in a fixed order — instead of
// at the server, which cuts from the front and takes the instructions.
//
// The ADR's order is recent events, half the glossary, the opponents'
// graveyards, the decklist. The first two are not in the prompt yet
// (its PRs 5 and 8); they join the front of this list when they are.

// EnvBotContextTokens is the model server's context size in tokens (ADR
// 0052 §5). Unset or 0 is off: no prompt is ever shrunk.
const EnvBotContextTokens = "CMDCTRL_BOT_CONTEXT_TOKENS"

// ContextTokensFromEnv reads EnvBotContextTokens. A malformed value is
// an error for ThinkingFromEnv's reason.
func ContextTokensFromEnv() (int, error) {
	raw := strings.TrimSpace(os.Getenv(EnvBotContextTokens))
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s=%q: want the server's context size in tokens, or 0 for off", EnvBotContextTokens, raw)
	}
	return n, nil
}

// What the guard dropped, as DecisionRecord.PromptDropped and the trace
// name it.
const (
	DroppedGraveyards = "opponent-graveyards"
	DroppedDecklist   = "decklist"
)

// request builds one decision call for a window, and names what the
// guard dropped from it, in order. With ContextTokens at 0 that is
// always nothing and the request is the whole prompt.
func (p *Policy) request(profile ModelProfile, in aiseat.Input, cands []heuristic.Candidate, fallback int) (Request, []string) {
	delta, shown := p.buildDelta(in, cands, fallback)
	req := Request{
		Model:     profile.ID,
		System:    p.static,
		User:      delta,
		MaxTokens: profile.MaxTokens,
		Effort:    profile.Effort,
		Thinking:  profile.Thinking,
		Choices:   choicesOf(shown),

		Temperature: profile.Temperature,
		Seed:        profile.Seed,
	}
	if p.cfg.ContextTokens <= 0 {
		return req, nil
	}

	// The reply is written into the same context as the prompt.
	limit := p.cfg.ContextTokens - profile.MaxTokens
	var dropped []string
	for _, step := range []struct {
		name string
		cut  func(*Request)
	}{
		{DroppedGraveyards, func(r *Request) {
			r.User, _ = p.buildDeltaWith(in, cands, fallback, boardtext.Options{
				MaxZoneCards: p.cfg.MaxZoneCards, OmitOpponentGraveyards: true,
			})
		}},
		{DroppedDecklist, func(r *Request) { r.System = p.staticNoList }},
	} {
		est := estimateRequest(req)
		if est <= limit {
			return req, dropped
		}
		less := req
		step.cut(&less)
		// Nothing there to drop: keep the text, and claim nothing.
		if estimateRequest(less) < est {
			req, dropped = less, append(dropped, step.name)
		}
	}
	return req, dropped
}

// warnOverContext says, at most once per truncationWarnEvery for this
// seat, that a prompt is over the configured context with everything the
// guard may drop already gone. It is still sent: the estimate is rough,
// and an unanswered window plays the heuristic either way.
func (p *Policy) warnOverContext(req Request) {
	est, limit := estimateRequest(req), p.cfg.ContextTokens-req.MaxTokens
	if p.cfg.ContextTokens <= 0 || est <= limit || !p.overWarn.allow(time.Now(), truncationWarnEvery) {
		return
	}
	p.cfg.Log.Warn("bot prompt is over CMDCTRL_BOT_CONTEXT_TOKENS even with everything the guard may drop gone; the model server may cut the rest from the front",
		"tier", p.cfg.Tier, "model", req.Model, "estimated_tokens", est,
		"context_tokens", p.cfg.ContextTokens, "reply_tokens", req.MaxTokens)
}
