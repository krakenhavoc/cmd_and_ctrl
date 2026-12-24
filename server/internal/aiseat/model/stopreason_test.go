package model

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// stopreason_test.go: why a reply ended is on every window's record and
// trace (ADR 0052 §5, #837). Without it a reply cut off at the budget
// and a reply that was never JSON are the same "malformed".
func TestTheStopReasonIsRecorded(t *testing.T) {
	reply := func(r Response, err error) *FakeClient {
		return &FakeClient{Reply: func(int, Request) (Response, error) { return r, err }}
	}
	long := strings.Repeat("x", 500)
	for name, tc := range map[string]struct {
		client   *FakeClient
		want     string
		index    int
		fallback string
	}{
		"answered":       {reply(Response{Text: `{"index": 2}`, StopReason: "stop"}, nil), "stop", 2, ""},
		"cut off":        {reply(Response{Text: `{"ind`, StopReason: "length"}, nil), "length", 1, FallbackMalformed},
		"none given":     {reply(Response{Text: `{"index": 2}`}, nil), "", 2, ""},
		"failed call":    {reply(Response{}, errors.New("down")), "", 1, FallbackError},
		"not one word":   {reply(Response{Text: `{"index": 2}`, StopReason: "a\nb"}, nil), "a b", 2, ""},
		"unbounded text": {reply(Response{Text: `{"index": 2}`, StopReason: long}, nil), long[:maxStopReason] + "…", 2, ""},
		// The reason is telemetry: an index that parses is played even
		// when the server says the reply was cut off after it.
		"cut off after the answer": {reply(Response{Text: `{"index": 2}`, StopReason: "length"}, nil), "length", 2, ""},
	} {
		t.Run(name, func(t *testing.T) {
			p, _ := tracedPolicy(t, tc.client)
			d, tr := decideTraced(t, p, castWindow())
			if d.Index != tc.index || tr.Fallback != tc.fallback {
				t.Errorf("index %d fallback %q, want %d %q", d.Index, tr.Fallback, tc.index, tc.fallback)
			}
			if tr.StopReason != tc.want {
				t.Errorf("trace stop reason = %q, want %q", tr.StopReason, tc.want)
			}
			if recs := p.Records(); len(recs) != 1 || recs[0].StopReason != tc.want {
				t.Errorf("records = %+v, want one with stop reason %q", recs, tc.want)
			}
			// The trace is what the decision log writes.
			blob, err := json.Marshal(tr)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(blob), `"stop_reason"`); got != (tc.want != "") {
				t.Errorf("stop_reason in the logged trace: %v, want %v", got, tc.want != "")
			}
		})
	}
}
