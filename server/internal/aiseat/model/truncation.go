package model

import (
	"strings"
	"sync"
	"time"
)

// truncation.go is ADR 0052 §5's post-call detector. A local model
// server drops the FRONT of a prompt that does not fit its context and
// reports no error, so the rules primer and the answer format go first
// and the seat plays on. The client cannot set the context or ask for
// it on /v1/chat/completions, so it reads the two signs a cut prompt
// leaves. It always runs on that transport, and it changes nothing about
// the decision.

// EstimateDivisor turns prompt bytes into a rough token count. Three
// bytes per token is conservative for English prose with a lot of
// punctuation and card names, which is what this prompt is; it is a
// yardstick for "did roughly what I sent arrive", not an accounting.
const EstimateDivisor = 3

// TruncationRatio is how far below the estimate the server's own count
// has to land before truncation is the likely explanation. Tokenisers
// vary by a lot less than 40%.
const TruncationRatio = 0.6

// EstimateTokens is the client-side guess at a prompt's tokens.
func EstimateTokens(bytes int) int { return bytes / EstimateDivisor }

// estimateRequest is EstimateTokens over everything req's prompt holds.
func estimateRequest(req Request) int {
	n := len(req.User)
	for _, b := range req.System {
		n += len(b.Text)
	}
	return EstimateTokens(n)
}

// The signs of a cut prompt, as DecisionRecord.PromptTruncation and the
// trace name them.
const (
	// TruncationCount: the server counted far fewer prompt tokens than
	// were sent.
	TruncationCount = "count"
	// TruncationFormat: the reply ignored the requested format, which a
	// model that never saw the instructions does. The weaker sign: a
	// model that saw them and ignored them looks the same.
	TruncationFormat = "format"
)

// truncationSign reads one answered call. malformed says the reply was
// not in the requested shape. Empty means neither sign.
func truncationSign(req Request, resp Response, malformed bool) string {
	// A server that reports no count says nothing about the prompt.
	if n := promptTokens(resp.Usage); n > 0 && float64(n) < float64(estimateRequest(req))*TruncationRatio {
		return TruncationCount
	}
	// A reply that thought, or that ran out of its own budget, has a
	// better explanation than a prompt it never saw.
	if malformed && strings.TrimSpace(resp.Reasoning) == "" && !stoppedAtBudget(resp.StopReason) {
		return TruncationFormat
	}
	return ""
}

// cutsPrompts reports a transport whose server may cut an overlong
// prompt and answer anyway. Anthropic's refuses one with an error, so a
// malformed reply there says nothing about the prompt.
func cutsPrompts(c Client) bool {
	_, anthropic := c.(*AnthropicClient)
	return !anthropic
}

// stoppedAtBudget reports a reply cut off by its own token budget, in
// either transport's word for it.
func stoppedAtBudget(stop string) bool { return stop == "length" || stop == "max_tokens" }

// truncationWarnEvery is the least time between one seat's warnings. A
// server with too small a context cuts every prompt of the game.
const truncationWarnEvery = 10 * time.Minute

// warnLimiter lets one warning through per interval.
type warnLimiter struct {
	mu   sync.Mutex
	last time.Time
}

func (l *warnLimiter) allow(now time.Time, every time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.last.IsZero() && now.Sub(l.last) < every {
		return false
	}
	l.last = now
	return true
}

// warnTruncated logs a suspected cut, at most once per
// truncationWarnEvery for this seat. Counts only: never the prompt.
func (p *Policy) warnTruncated(sign string, req Request, resp Response) {
	if !p.truncWarn.allow(time.Now(), truncationWarnEvery) {
		return
	}
	p.cfg.Log.Warn("bot prompt may have been cut short by the model server, which drops the front of a prompt that does not fit its context; raise the server's context (OLLAMA_CONTEXT_LENGTH on Ollama)",
		"tier", p.cfg.Tier, "model", req.Model, "sign", sign,
		"prompt_tokens", promptTokens(resp.Usage), "estimated_tokens", estimateRequest(req),
		"earlier_windows", p.rec.snapshot().PromptTruncations)
}
