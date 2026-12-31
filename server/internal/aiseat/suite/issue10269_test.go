package suite

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestOwnPlanStackPosition10269 pins #10269's window
// (`judged-5bb523e0-1529-s1`): with its own Night's Whisper on the stack,
// the first cast of the plan Night's Whisper → Disa the Restless, the bot
// lets it resolve rather than pay Suffer the Past for X=2 (+1.50) with
// Disa's only black source. The plan is chosen in seq 1528's window, the
// position's lead-in, so the policy remembers it as it did at the table.
// Without the lead-in it starts with no plan and casts Suffer the Past,
// and so it does with Config.CastWaitsForOwnPlan off.
func TestOwnPlanStackPosition10269(t *testing.T) {
	pos := issue7652Position(t, "judged-5bb523e0-1529-s1")
	if len(pos.LeadIn) != 1 {
		t.Fatalf("%s has %d lead-in windows, want seq 1528's", pos.ID, len(pos.LeadIn))
	}
	check7652(t, pos, func(c *heuristic.Config) { c.CastWaitsForOwnPlan = false })

	cold := pos
	cold.LeadIn = nil
	if ok, chose := agrees7652(cold, heuristic.DefaultConfig()); ok {
		t.Errorf("%s without its lead-in still agrees (%s); the lead-in is not what the pass reads", pos.ID, chose)
	}
}

// TestLeadInMustBeThePositionsSeat is the Load check: a lead-in window is
// the same seat's, so a policy's memory of it is that seat's.
func TestLeadInMustBeThePositionsSeat(t *testing.T) {
	pos := issue7652Position(t, "judged-5bb523e0-1529-s1")
	other := pos.LeadIn[0]
	other.Seat = uuid.New()
	pos.LeadIn = []aiseat.Input{other}
	if err := pos.prepare(); err == nil {
		t.Error("a lead-in from another seat loaded")
	}
}

// TestLeadInRoundTrips writes a position with a lead-in and reads it
// back: the envelope carries the lead-in on its own compact line.
func TestLeadInRoundTrips(t *testing.T) {
	pos := issue7652Position(t, "judged-5bb523e0-1529-s1")
	path, err := pos.Write(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	back, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pos.path, back.path = "", ""
	if !reflect.DeepEqual(pos, back) {
		t.Fatal("a position with a lead-in did not survive a round trip through the file format")
	}
}
