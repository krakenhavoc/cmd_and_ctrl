package suite

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// loadJudged43 reads one of judged43's positions from its own file.
func loadJudged43(t *testing.T, id string) Position {
	t.Helper()
	p, err := LoadFile(strengthDir + "/" + id + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// agreesWith runs one position under cfg and reports the result.
func agreesWith(t *testing.T, p Position, cfg *heuristic.Config) Result {
	t.Helper()
	var r Report
	if cfg == nil {
		cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
		if err != nil {
			t.Fatal(err)
		}
		r = Run(context.Background(), []Position{p}, cur, RunOptions{})
	} else {
		r = Run(context.Background(), []Position{p}, heuristic.NewWithConfig(*cfg), RunOptions{})
	}
	if len(r.Results) != 1 {
		t.Fatalf("%s: %d results", p.ID, len(r.Results))
	}
	return r.Results[0]
}

// TestSquallLoneAttackerKills pins #7450 (Config.LoneAttackGrants): with
// Squall's "attacks alone, it gains double strike", Glamer Spinners 2/4
// flying alone deals 4 to heuristic0 at 3, who has no flier or reach.
func TestSquallLoneAttackerKills(t *testing.T) {
	p := loadJudged43(t, "judged-1c9d2e24-1607-s1")
	if r := agreesWith(t, p, nil); r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.LoneAttackGrants = false
	if r := agreesWith(t, p, &cfg); r.Outcome == OutcomeAgree {
		t.Error("with LoneAttackGrants off it still agrees; the switch is not what fixes it")
	}
}

// TestSquallLoneAttackerStaysAlone: once Glamer Spinners is declared at
// heuristic0, nothing joins it, since a second attacker ends the double
// strike that makes the kill.
func TestSquallLoneAttackerStaysAlone(t *testing.T) {
	p := loadJudged43(t, "judged-1c9d2e24-1607-s1")
	in := p.Input
	var spinners, target string
	for _, m := range in.Moves {
		if m.Label == "Attack heuristic0 with Glamer Spinners" {
			ap := struct {
				Attacker string `json:"attacker"`
				Target   string `json:"target"`
			}{}
			decodeParams(t, m.Params, &ap)
			spinners, target = ap.Attacker, ap.Target
		}
	}
	if spinners == "" {
		t.Fatal("no Glamer Spinners attack in the position")
	}
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.InstanceID == spinners {
			c.AttackingTarget = target
		}
	}
	var moves []legal.Move
	for _, m := range in.Moves {
		if !strings.Contains(m.Label, "Glamer Spinners") {
			moves = append(moves, m)
		}
	}
	in.Moves = moves
	d, err := heuristic.NewWithConfig(heuristic.DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index]; got.Type == legal.TypeDeclareAttacker {
		t.Errorf("declared %q beside the lone attacker (%s)", got.Label, d.Reason)
	}
}

func decodeParams(t *testing.T, raw json.RawMessage, v any) {
	t.Helper()
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
}
