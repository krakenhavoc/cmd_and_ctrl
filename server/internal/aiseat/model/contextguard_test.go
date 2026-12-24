package model

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// guardWindow is castWindow with an opponent's graveyard worth dropping.
func guardWindow() aiseat.Input {
	in := castWindow()
	for i := range 20 {
		in.View.Seats[1].Graveyard.Cards = append(in.View.Seats[1].Graveyard.Cards,
			protocol.CardView{Name: fmt.Sprintf("Buried Card Number %d", i)})
	}
	return in
}

func guardDeck() DeckProfile {
	d := DeckProfile{Name: "Test Deck", Archetype: "Attack."}
	for i := range 60 {
		d.Cards = append(d.Cards, DeckCard{Name: fmt.Sprintf("Listed Card %d", i), Oracle: "Some rules text that takes up room."})
	}
	return d
}

func guardPolicy(t *testing.T, c Client, contextTokens int, log *slog.Logger) *Policy {
	return testPolicy(t, c, &stubB{index: 0}, func(cfg *Config) {
		cfg.Deck, cfg.ContextTokens = guardDeck(), contextTokens
		if log != nil {
			cfg.Log = log
		}
	})
}

// ADR 0052 §5: off is the whole prompt; on, material goes from the back
// in a fixed order, only as far as it has to, and each drop is recorded.
func TestTheContextGuardDropsInOrder(t *testing.T) {
	build := func(contextTokens int) Request {
		req, _, _ := guardPolicy(t, nil, contextTokens, nil).BuildRequest(context.Background(), guardWindow())
		return req
	}
	whole := build(0)
	reply := whole.MaxTokens
	full := estimateRequest(whole)
	noGraves := estimateRequest(build(full + reply - 1))
	if noGraves >= full {
		t.Fatalf("estimate %d after dropping the graveyards, from %d", noGraves, full)
	}

	for name, tc := range map[string]struct {
		context int
		dropped []string
	}{
		"off":                    {0, nil},
		"fits exactly":           {full + reply, nil},
		"one token over":         {full + reply - 1, []string{DroppedGraveyards}},
		"fits without graves":    {noGraves + reply, []string{DroppedGraveyards}},
		"needs the decklist too": {noGraves + reply - 1, []string{DroppedGraveyards, DroppedDecklist}},
		"smaller than the reply": {1, []string{DroppedGraveyards, DroppedDecklist}},
	} {
		t.Run(name, func(t *testing.T) {
			client := AlwaysIndex(2)
			p := guardPolicy(t, client, tc.context, nil)
			d, tr := decideTraced(t, p, guardWindow())
			if d.Index != 2 {
				t.Errorf("index = %d, want the model's 2", d.Index)
			}
			if !reflect.DeepEqual(tr.PromptDropped, tc.dropped) || !reflect.DeepEqual(p.Records()[0].PromptDropped, tc.dropped) {
				t.Errorf("dropped %v (record %v), want %v", tr.PromptDropped, p.Records()[0].PromptDropped, tc.dropped)
			}
			sent := client.Requests()[0]
			var system string
			for _, b := range sent.System {
				system += b.Text
			}
			if got, want := strings.Contains(sent.User, "Buried Card"), len(tc.dropped) < 1; got != want {
				t.Errorf("the opponent's graveyard is in the prompt: %v, want %v", got, want)
			}
			if got, want := strings.Contains(system, "Listed Card"), len(tc.dropped) < 2; got != want {
				t.Errorf("the decklist is in the prompt: %v, want %v", got, want)
			}
			// Never the instructions, the plan, the hand or the moves.
			if !strings.Contains(system, rulesPrimer) || !strings.Contains(system, "THE PLAN\nAttack.") ||
				!strings.Contains(sent.User, "your hand: Lightning Bolt") || !reflect.DeepEqual(sent.Choices, whole.Choices) {
				t.Error("the guard dropped something outside its list")
			}
			if last := sent.System[len(sent.System)-1]; !last.Cache {
				t.Error("the last system block lost its cache breakpoint")
			}
			if tc.dropped == nil && (sent.User != whole.User || !reflect.DeepEqual(sent.System, whole.System)) {
				t.Error("a prompt that fits was changed")
			}
			if req, _, _ := p.BuildRequest(context.Background(), guardWindow()); req.User != sent.User || !reflect.DeepEqual(req.System, sent.System) {
				t.Error("BuildRequest does not build what the seat sends")
			}
		})
	}
}

// With no graveyard to drop, none is claimed.
func TestTheContextGuardClaimsOnlyWhatItDropped(t *testing.T) {
	_, tr := decideTraced(t, guardPolicy(t, AlwaysIndex(2), 1, nil), castWindow())
	if want := []string{DroppedDecklist}; !reflect.DeepEqual(tr.PromptDropped, want) {
		t.Errorf("dropped %v, want %v", tr.PromptDropped, want)
	}
}

func TestAPromptStillOverTheContextIsSaidOnce(t *testing.T) {
	for contextTokens, want := range map[int]int{0: 0, 1: 1, 1 << 20: 0} {
		var log bytes.Buffer
		p := guardPolicy(t, AlwaysIndex(2), contextTokens, slog.New(slog.NewTextHandler(&log, nil)))
		for range 3 {
			decide(t, p, guardWindow(), 2*time.Second)
		}
		if n := strings.Count(log.String(), "over CMDCTRL_BOT_CONTEXT_TOKENS"); n != want {
			t.Errorf("context %d: %d warnings, want %d", contextTokens, n, want)
		}
	}
}

func TestContextTokensFromEnv(t *testing.T) {
	for raw, want := range map[string]int{"": 0, "0": 0, " 8192 ": 8192} {
		t.Setenv(EnvBotContextTokens, raw)
		if got, err := ContextTokensFromEnv(); err != nil || got != want {
			t.Errorf("%q: got %d, %v; want %d", raw, got, err, want)
		}
	}
	for _, raw := range []string{"8k", "-1", "1.5"} {
		t.Setenv(EnvBotContextTokens, raw)
		if got, err := ContextTokensFromEnv(); err == nil {
			t.Errorf("%q was accepted as %d", raw, got)
		}
	}
}
