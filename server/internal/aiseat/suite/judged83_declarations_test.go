package suite

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// judged83_declarations_test.go is #3615 judged83's two catalog
// declarations, read from the windows that found them. Each position
// carries the view today's server sends; stripping the one declaration
// gives back the view the game was played on, and the miss it made.

// judged83Position is a deep copy of position id: loadStrength's
// positions are shared with every other test in the package, and these
// tests strip a declaration from theirs.
func judged83Position(t *testing.T, id string) Position {
	t.Helper()
	for _, p := range loadStrength(t) {
		if p.ID == id {
			raw, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			var out Position
			if err := json.Unmarshal(raw, &out); err != nil {
				t.Fatal(err)
			}
			return out
		}
	}
	t.Fatalf("%s is not in %s", id, strengthDir)
	return Position{}
}

func judged83Pick(t *testing.T, pos Position) Result {
	t.Helper()
	return Run(context.Background(), []Position{pos}, heuristic.New(), RunOptions{}).Results[0]
}

// TestFateCounterAtAnOpponentIsAGift (seed 8383305, round 8,
// judged-8ba342f9-1528-s3): at 1 life, Oblivion Stone's fate counter at an
// opponent's Gisela was priced as removal (+22.00). Declared Beneficial,
// it spares the opponent's creature from the wipe, so it is not taken.
func TestFateCounterAtAnOpponentIsAGift(t *testing.T) {
	const fate = "Put a fate counter on target permanent. targeting Gisela"
	pos := judged83Position(t, "judged-8ba342f9-1528-s3")
	if r := judged83Pick(t, pos); strings.Contains(r.Label, fate) {
		t.Errorf("declared: the bot still chose %q (%s)", r.Label, r.Reason)
	}
	stripped := judged83Position(t, "judged-8ba342f9-1528-s3")
	for i := range stripped.Input.View.Battlefield.Cards {
		c := &stripped.Input.View.Battlefield.Cards[i]
		if c.Name == "Oblivion Stone" && c.ActivatedAbilities[0].LegalTargets != nil {
			c.ActivatedAbilities[0].LegalTargets.Beneficial = false
		}
	}
	// #8368's switches read the wipe that turns this window; off, the
	// stripped view is the one the game was played on.
	cfg := heuristic.DefaultConfig()
	cfg.SweepSparesCounter = false
	cfg.ActivatedSweepStopsNextKill = false
	if r := Run(context.Background(), []Position{stripped}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; !strings.Contains(r.Label, fate) {
		t.Errorf("undeclared: the bot chose %q (%s), want the fate counter at Gisela it made in the game", r.Label, r.Reason)
	}
}

// TestCloakedReturnsChargeUnexplainedAbsence (seed 8383301, round 3,
// judged-dd43aba7-299-s2): with Unexplained Absence's cloaks declared as
// returns, turn 3's four mana casts the commander, not the Absence at two
// 2-drops and a Talisman.
func TestCloakedReturnsChargeUnexplainedAbsence(t *testing.T) {
	pos := judged83Position(t, "judged-dd43aba7-299-s2")
	if r := judged83Pick(t, pos); !strings.HasPrefix(r.Label, "Cast Nelly Borca") {
		t.Errorf("declared: the bot chose %q (%s)", r.Label, r.Reason)
	}
	stripped := judged83Position(t, "judged-dd43aba7-299-s2")
	for _, s := range stripped.Input.View.Seats {
		for i := range s.Hand.Cards {
			if c := &s.Hand.Cards[i]; c.Name == "Unexplained Absence" && c.Purpose != nil {
				c.Purpose.Targets = nil
			}
		}
	}
	if r := judged83Pick(t, stripped); !strings.HasPrefix(r.Label, "Cast Unexplained Absence") {
		t.Errorf("undeclared: the bot chose %q (%s), want the Absence it cast in the game", r.Label, r.Reason)
	}
}
