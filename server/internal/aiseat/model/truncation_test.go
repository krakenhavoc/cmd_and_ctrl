package model

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// TestAPromptTheServerCutIsCounted: the detector reads the two signs
// ADR 0052 §5 names, on every answered call, and never moves a decision.
func TestAPromptTheServerCutIsCounted(t *testing.T) {
	// The size of the prompt this window really sends.
	probe, _ := tracedPolicy(t, AlwaysIndex(2))
	req, _, _ := probe.BuildRequest(t.Context(), castWindow())
	est := estimateRequest(req)
	short, whole := est/2, est*3/4
	const good, bad = `{"index": 2}`, `I would cast the Bear.`

	for name, tc := range map[string]struct {
		resp  Response
		want  string
		index int
	}{
		"whole prompt, good reply":   {Response{Text: good, Usage: Usage{InputTokens: whole}}, "", 2},
		"half the prompt was read":   {Response{Text: good, Usage: Usage{InputTokens: short}}, TruncationCount, 2},
		"cache reads are the prompt": {Response{Text: good, Usage: Usage{InputTokens: 10, CacheReadTokens: whole}}, "", 2},
		"no count is no evidence":    {Response{Text: good}, "", 2},
		"format ignored":             {Response{Text: bad, StopReason: "stop", Usage: Usage{InputTokens: whole}}, TruncationFormat, 1},
		"both signs, the stronger":   {Response{Text: bad, Usage: Usage{InputTokens: short}}, TruncationCount, 1},
		"out of range is in format":  {Response{Text: `{"index": 99}`, Usage: Usage{InputTokens: whole}}, "", 1},
		"cut off at its own budget":  {Response{Text: `{"ind`, StopReason: "length"}, "", 1},
		"the hosted word for it":     {Response{Text: `{"ind`, StopReason: "max_tokens"}, "", 1},
		"thought instead":            {Response{Reasoning: "Hmm.", StopReason: "stop"}, "", 1},
	} {
		t.Run(name, func(t *testing.T) {
			p, _ := tracedPolicy(t, &FakeClient{Reply: func(int, Request) (Response, error) { return tc.resp, nil }})
			d, tr := decideTraced(t, p, castWindow())
			if d.Index != tc.index {
				t.Errorf("index = %d, want %d", d.Index, tc.index)
			}
			var n int64
			if tc.want != "" {
				n = 1
			}
			if got := p.Stats().PromptTruncations; tr.PromptTruncation != tc.want || got != n {
				t.Errorf("sign %q counted %d, want %q counted %d", tr.PromptTruncation, got, tc.want, n)
			}
			if recs := p.Records(); len(recs) != 1 || recs[0].PromptTruncation != tc.want {
				t.Errorf("record = %+v, want sign %q", recs, tc.want)
			}
		})
	}
}

func TestAFailedCallIsNoSignOfTruncation(t *testing.T) {
	p, _ := tracedPolicy(t, AlwaysFails(nil))
	if _, tr := decideTraced(t, p, castWindow()); tr.Fallback != FallbackError || tr.PromptTruncation != "" {
		t.Errorf("fallback %q sign %q, want an error and no sign", tr.Fallback, tr.PromptTruncation)
	}
}

// Anthropic's API refuses a prompt that does not fit, so its seats never
// report a cut one.
func TestOnlyALocalServerCutsAPrompt(t *testing.T) {
	if cutsPrompts(&AnthropicClient{}) || !cutsPrompts(&OpenAIClient{}) {
		t.Error("the detector should watch the OpenAI-compatible transport and not Anthropic's")
	}
}

// Every window counts; the log gets one line, and the line carries the
// counts and none of the prompt or the reply.
func TestTheTruncationWarningIsRateLimited(t *testing.T) {
	var log bytes.Buffer
	p := testPolicy(t, &FakeClient{Reply: func(int, Request) (Response, error) {
		return Response{Text: `{"index": 2, "why": "SECRET"}`, Usage: Usage{InputTokens: 7}}, nil
	}}, &stubB{index: 0}, func(c *Config) { c.Log = slog.New(slog.NewTextHandler(&log, nil)) })
	for range 5 {
		decide(t, p, castWindow(), 2*time.Second)
	}
	if got := p.Stats().PromptTruncations; got != 5 {
		t.Errorf("PromptTruncations = %d, want 5", got)
	}
	out := log.String()
	if n := strings.Count(out, "cut short"); n != 1 {
		t.Errorf("%d warnings, want 1:\n%s", n, out)
	}
	if !strings.Contains(out, "prompt_tokens=7") || strings.Contains(out, "SECRET") || strings.Contains(out, "Bear") {
		t.Errorf("the warning should carry counts and no text:\n%s", out)
	}

	var l warnLimiter
	now := time.Now()
	if !l.allow(now, time.Minute) || l.allow(now.Add(59*time.Second), time.Minute) || !l.allow(now.Add(time.Minute), time.Minute) {
		t.Error("the limiter should allow the first warning and one per interval")
	}
}
