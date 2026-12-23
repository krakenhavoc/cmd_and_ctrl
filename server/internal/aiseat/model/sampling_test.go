package model

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

// sampling_test.go pins the temperature and seed plumbing (ADR 0052 §5,
// #837): absent unless a profile sets them, zero sent as zero, and the
// seed only where the provider has one.

func TestTheShippedProfilesSendNoSampling(t *testing.T) {
	for name, cfg := range map[string]Config{"assisted": DefaultConfig(), "strong": StrongConfig()} {
		for slot, m := range map[string]ModelProfile{"routine": cfg.Routine, "frontier": cfg.Frontier, "improv": cfg.Improv} {
			if m.Temperature != nil || m.Seed != nil {
				t.Errorf("%s %s sets a temperature or a seed; both are opt-in until measured", name, slot)
			}
		}
	}
	c, bodies := captureOpenAI(t, answerBear)
	decide(t, testPolicy(t, c, &stubB{index: 0}, nil), castWindow(), 2*time.Second)
	for _, f := range []string{"temperature", "seed"} {
		if v, ok := (*bodies)[0][f]; ok {
			t.Errorf("%s = %v was sent by default", f, v)
		}
	}
}

// Zero is the value ADR 0052 is after, and the one omitempty would lose.
func TestAProfilesSamplingReachesTheOpenAIWire(t *testing.T) {
	zero, seed := 0.0, int64(0)
	c, bodies := captureOpenAI(t, answerBear)
	p := testPolicy(t, c, &stubB{index: 0}, func(cfg *Config) {
		*cfg = cfg.WithTemperature(&zero)
		cfg.Routine.Seed, cfg.Frontier.Seed = &seed, &seed
	})
	decide(t, p, castWindow(), 2*time.Second)
	got := (*bodies)[0]
	if got["temperature"] != float64(0) || got["seed"] != float64(0) {
		t.Errorf("temperature = %v, seed = %v; want both sent as 0", got["temperature"], got["seed"])
	}
	// The probe and the labelling screen build the request without
	// sending it, and must build the same one.
	req, _, _ := p.BuildRequest(context.Background(), castWindow())
	if req.Temperature == nil || *req.Temperature != 0 || req.Seed == nil || *req.Seed != 0 {
		t.Errorf("BuildRequest: temperature %v seed %v, want 0 and 0", req.Temperature, req.Seed)
	}
}

func TestAnthropicSendsTheTemperatureAndNeverASeed(t *testing.T) {
	var bodies []map[string]any
	c, _ := serve(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var got map[string]any
		_ = json.Unmarshal(raw, &got)
		bodies = append(bodies, got)
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"0"}]}`))
	})
	temp, seed := 0.0, int64(7)
	for _, req := range []Request{{Model: "m", User: "x"}, {Model: "m", User: "x", Temperature: &temp, Seed: &seed}} {
		if _, err := c.Complete(context.Background(), req); err != nil {
			t.Fatal(err)
		}
	}
	if v, ok := bodies[0]["temperature"]; ok {
		t.Errorf("temperature = %v was sent for a request that sets none", v)
	}
	if bodies[1]["temperature"] != float64(0) {
		t.Errorf("temperature = %v, want 0", bodies[1]["temperature"])
	}
	if v, ok := bodies[1]["seed"]; ok {
		t.Errorf("seed = %v was sent; the Messages API has no such field", v)
	}
}

func TestWithTemperatureTouchesOnlyTheDecisionProfiles(t *testing.T) {
	temp := 0.3
	base := DefaultConfig()
	on := base.WithTemperature(&temp)
	if on.Routine.Temperature != &temp || on.Frontier.Temperature != &temp {
		t.Error("the decision profiles did not get the temperature")
	}
	if on.Improv != base.Improv {
		t.Errorf("Improv changed: %+v", on.Improv)
	}
	if got := on.WithTemperature(nil); got.Routine.Temperature != &temp {
		t.Error("WithTemperature(nil) changed something")
	}
}

func TestTemperatureFromEnv(t *testing.T) {
	for raw, want := range map[string]float64{"0": 0, " 0.7 ": 0.7, "2": 2} {
		t.Setenv(EnvBotTemperature, raw)
		if got, err := TemperatureFromEnv(); err != nil || got == nil || *got != want {
			t.Errorf("%q: got %v, %v; want %v", raw, got, err, want)
		}
	}
	t.Setenv(EnvBotTemperature, "")
	if got, err := TemperatureFromEnv(); err != nil || got != nil {
		t.Errorf("unset: got %v, %v; want none", got, err)
	}
	for _, raw := range []string{"hot", "-0.1", "2.1", "NaN", "Inf"} {
		t.Setenv(EnvBotTemperature, raw)
		if got, err := TemperatureFromEnv(); err == nil {
			t.Errorf("%q was accepted as %v", raw, *got)
		}
	}
}
