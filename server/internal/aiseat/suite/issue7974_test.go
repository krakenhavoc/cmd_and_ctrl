package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7974_test.go replays the windows of #7974. Their frozen views
// predate the declarations, so each test stamps on what the catalog now
// declares (issue7974_declarations_test.go in cards/effects/tests/i pins it).

// stamp7974 sets the card-level purpose, or the triggered row's, of every
// card named name in the view.
func stamp7974(t *testing.T, p *Position, name string, card, row *protocol.PurposeView) {
	t.Helper()
	n := 0
	apply := func(cs []protocol.CardView) {
		for i := range cs {
			c := &cs[i]
			if c.Name != name {
				continue
			}
			if card != nil {
				c.Purpose = card
				n++
			}
			for r := range c.AbilityRows {
				if row != nil && c.AbilityRows[r].Kind == "triggered" {
					c.AbilityRows[r].Purpose = row
					n++
				}
			}
		}
	}
	apply(p.Input.View.Battlefield.Cards)
	for s := range p.Input.View.Seats {
		apply(p.Input.View.Seats[s].Hand.Cards)
	}
	if n != 1 {
		t.Fatalf("stamped %d purposes on %s, want 1", n, name)
	}
}

func TestDeclaredCastsAreMade(t *testing.T) {
	for _, tc := range []struct {
		id    string
		stamp func(t *testing.T, p *Position)
		// off turns the fix's switch off. Nil when the declaration is the
		// whole fix.
		off func(*heuristic.Config)
	}{
		{"judged-4790f403-1731-s2", func(t *testing.T, p *Position) {
			stamp7974(t, p, "Faerie Mastermind", nil, &protocol.PurposeView{Fires: "opponent_second_draw", Draws: 1})
			stamp7974(t, p, "Howling Mine", nil, &protocol.PurposeView{DrawStepDraws: 1})
			stamp7974(t, p, "Rites of Flourishing", nil, &protocol.PurposeView{DrawStepDraws: 1})
		}, func(c *heuristic.Config) { c.FlashForSecondDraws = false }},
		{"judged-9fd6b6f6-1521-s1", func(t *testing.T, p *Position) {
			stamp7974(t, p, "Rishkar's Expertise", &protocol.PurposeView{DrawsCounted: "greatest_power", FreeCastFromHandMaxMV: 5}, nil)
		}, func(c *heuristic.Config) { c.FreeHandCastFirst = false }},
		{"judged-eef18a84-1481-s2", func(t *testing.T, p *Position) {
			const kin = "Insect,Rat,Spider,Squirrel"
			stamp7974(t, p, "Swarmyard Massacre", &protocol.PurposeView{Tokens: 2, CreatureTokens: 2, Sweep: &protocol.SweepView{
				Matches: "creatures", How: "minus", Amount: 2, AmountCounted: "subtype_you_control", CountSubtype: kin, SparesSubtype: kin}}, nil)
		}, nil},
		{"judged-ad052ef7-1252-s3", func(t *testing.T, p *Position) {
			stamp7974(t, p, "Flawless Maneuver", &protocol.PurposeView{Answers: &[]string{"survive"}, FreeWithCommander: true}, nil)
		}, func(c *heuristic.Config) { c.CommanderFreesHolds = false }},
	} {
		t.Run(tc.id, func(t *testing.T) {
			decide := func(stamped bool, off func(*heuristic.Config)) Outcome {
				p, err := LoadFile(strengthDir + "/" + tc.id + ".json.gz")
				if err != nil {
					t.Fatal(err)
				}
				if stamped {
					tc.stamp(t, &p)
				}
				cfg := heuristic.DefaultConfig()
				if off != nil {
					off(&cfg)
				}
				d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), p.Input)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("stamped %v: %s (%s)", stamped, p.Input.Moves[d.Index].Label, d.Reason)
				return Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0].Outcome
			}
			if got := decide(true, nil); got != OutcomeAgree {
				t.Errorf("with the declaration: %v, want agree", got)
			}
			if tc.off != nil && decide(true, tc.off) == OutcomeAgree {
				t.Error("it agrees with the switch off too; the switch is not what fixes it")
			}
			if got := decide(false, nil); got == OutcomeAgree {
				t.Error("it agrees without the declaration; the declaration is not what fixes it")
			}
		})
	}
}
