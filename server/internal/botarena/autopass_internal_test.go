package botarena

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// autopass_internal_test.go pins #4734 slice 8's measurement (autopass.go).

// agreementFrame is one frame of ADR 0009's shared smart auto-pass
// fixture, as internal/legal's smart_pass_agreement_test.go writes it.
type agreementFrame struct {
	Name    string            `json:"name"`
	Viewer  string            `json:"viewer"`
	View    protocol.GameView `json:"view"`
	Verdict string            `json:"verdict"`
	Why     string            `json:"why"`
}

// TestAutopassReadsTheSharedFixture is the measurement's parity test: the
// verdict it records for a window is the one the shared fixture declares
// by hand, which client/src/lib/smartPassAgreement.test.ts holds the
// browser's autopassDecision to and mcpseat's smart_test.go holds the
// seat's port to. If the browser's rule changes and the fixture with it,
// this test fails until the measurement reads the same rule, so the arena
// cannot report numbers for a rule the browser no longer runs.
func TestAutopassReadsTheSharedFixture(t *testing.T) {
	body, err := os.ReadFile("../legal/testdata/smart_pass_agreement.json")
	if err != nil {
		t.Fatalf("read the shared fixture: %v", err)
	}
	var frames []agreementFrame
	if err := json.Unmarshal(body, &frames); err != nil {
		t.Fatalf("unmarshal the shared fixture: %v", err)
	}
	if len(frames) == 0 {
		t.Fatal("the shared fixture is empty")
	}
	stops, passes := 0, 0
	for _, f := range frames {
		t.Run(f.Name, func(t *testing.T) {
			win, ok := readWindow(&f.View, f.Viewer, f.View.LegalMoves, aiseat.Decline)
			if !ok {
				t.Fatalf("the measurement does not count this frame as a window; the fixture declares %q (%s)", f.Verdict, f.Why)
			}
			switch f.Verdict {
			case "stop":
				stops++
				if !win.stop {
					t.Errorf("recorded a pass; the fixture declares a stop (%s)", f.Why)
				}
			case "pass":
				passes++
				if win.stop {
					t.Errorf("recorded a stop; the fixture declares a pass (%s)", f.Why)
				}
			default:
				t.Fatalf("verdict %q is neither stop nor pass", f.Verdict)
			}
		})
	}
	if stops == 0 || passes == 0 {
		t.Errorf("the fixture should hold both verdicts: %d stops, %d passes", stops, passes)
	}
}

// A frame smart auto-pass does not decide is not a window: no pass on
// offer (a block declaration before priority), or a choice owed first.
func TestAutopassSkipsFramesThatAreNotWindows(t *testing.T) {
	me := "seat-a"
	v := &protocol.GameView{State: "active",
		Seats: []protocol.PlayerView{{ID: me, Seat: 0}, {ID: "seat-b", Seat: 1}},
		Turn:  protocol.TurnView{ActiveSeat: 1, Step: "declare_blockers"}}
	if _, ok := readWindow(v, me, []legal.Move{{Kind: legal.KindBlock}}, 0); ok {
		t.Error("a block declaration with no pass was counted as a window")
	}
	pass := legal.Move{Kind: legal.KindPass, Type: legal.TypePassPriority}
	if _, ok := readWindow(v, me, []legal.Move{pass, {Kind: legal.KindChoice}}, 0); ok {
		t.Error("a window with a choice owed was counted")
	}
	win, ok := readWindow(v, me, []legal.Move{pass}, 0)
	if !ok || win.stop || win.kind != "opp declare_blockers" {
		t.Errorf("a bare pass in an opponent's declare blockers: %+v %v", win, ok)
	}
}

// The tallies: a quiet hold the bot acted in is the acceptance bar's
// failure, a stop the bot passed is a false stop, own main phases are no
// false stop, and a pass the bot answered in is a miss.
func TestAutopassTallies(t *testing.T) {
	w := newAutopassWatch(4)
	r := &w.rep
	r.record(autopassWindow{kind: "own precombat_main", ownMain: true, stop: true, oldStop: true})
	r.record(autopassWindow{kind: "opp end", stop: true, oldStop: true, matched: true, holders: []string{"X", "X"}})
	r.record(autopassWindow{kind: "opp upkeep", stop: false, oldStop: true, acted: true, took: "Y"})
	r.record(autopassWindow{kind: "opp upkeep", stop: true, oldStop: false, acted: true, took: "Z"})
	r.record(autopassWindow{kind: "stack: opponent's spell", stop: false, threat: true, heldOld: true})
	got := w.report()
	want := AutopassTally{Windows: 5, Stops: 3, Passes: 2, OldStops: 3, Acted: 2, FalseStops: 1, FalseStopsMatched: 1,
		Missed: 1, ThreatMisses: 1, QuietHolds: 1, RemovedActed: 1, AddedStops: 1, AddedActed: 1}
	if got.Total != want {
		t.Errorf("total = %+v\nwant    %+v", got.Total, want)
	}
	if got.FalseStopCards["X"] != 1 || got.MissedCards["Y"] != 1 || got.RemovedCards["Y"] != 1 {
		t.Errorf("card lists: %v %v %v", got.FalseStopCards, got.MissedCards, got.RemovedCards)
	}
	var sum AutopassReport
	sum.merge(got)
	sum.merge(got)
	if sum.Games != 2 || sum.SeatGames != 8 || sum.Total.Windows != 10 || sum.ByKind["opp upkeep"].Windows != 4 {
		t.Errorf("merge: %+v", sum)
	}
}

// A short real game with the measurement on records windows into the game
// and the run, and the Markdown carries the section.
func TestRunMeasuresAutopass(t *testing.T) {
	cfg := Config{
		Seats: []SeatSpec{
			{Tier: tiers.Heuristic, Deck: AnswersDeckID}, {Tier: tiers.Heuristic, Deck: TricksDeckID},
			{Tier: tiers.Heuristic, Deck: AnswersDeckID}, {Tier: tiers.Heuristic, Deck: TricksDeckID},
		},
		Games: 1, Seed: 4734, TurnBudget: 4, Wall: 2 * time.Minute, Lockstep: true, Autopass: true,
		Runner: aiseat.Config{BlockGrace: -1},
	}
	sum, err := Run(context.Background(), cfg, nil)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	a := sum.Autopass
	if a == nil || a.Games != 1 || a.SeatGames != 4 {
		t.Fatalf("Summary.Autopass = %+v", a)
	}
	tt := a.Total
	if tt.Windows == 0 || tt.Stops+tt.Passes != tt.Windows || tt.FalseStops > tt.Stops || tt.Missed > tt.Passes {
		t.Errorf("impossible or empty tally %+v", tt)
	}
	// Every seat's own first main phase stops: the default grid ticks it.
	if a.ByKind["own precombat_main"].Stops == 0 {
		t.Errorf("no own precombat main stop: %+v", a.ByKind)
	}
	if md := sum.Markdown(); !strings.Contains(md, "### Smart auto-pass (#4734 slice 8)") || !strings.Contains(md, "| own precombat_main |") {
		t.Errorf("Markdown is missing the section:\n%s", md)
	}
	cfg.Autopass = false
	off, err := Run(context.Background(), cfg, nil)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if off.Autopass != nil {
		t.Error("the measurement ran with Config.Autopass off")
	}
}
