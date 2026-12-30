package heuristic

import (
	"strings"
	"testing"
)

// goad_rows_team_test.go is #9688, pinned on Config.TeamGoadRows (#9601, goad_rows_team.go), which fixed it first.

func noTeamGoadRows9688(c *Config) { c.TeamGoadRows = false }

// judged120's seed 12012601, turn 8, at a Two-Headed Giant table: Laurine
// sacrificed Talisman of Indulgence to goad the teammate's Lamentation.
func TestAGoadRowNeverGoadsTheTeammate(t *testing.T) {
	const id = "judged-5ad17254-1013-s3"
	in := loadStrengthPosition(t, id)
	if got := decidedLabel(t, switchedOff(noTeamGoadRows9688), in); !strings.HasSuffix(got, "targeting Lamentation") {
		t.Fatalf("with the switch off chose %q, want the goad at Lamentation as played; the test shows nothing", got)
	}
	if got := decidedLabel(t, DefaultConfig(), in); strings.Contains(got, "targeting Lamentation") {
		t.Errorf("chose %q, want no goad at the teammate's Lamentation", got)
	}
	if BaselineConfig().TeamGoadRows {
		t.Fatal("baseline must price goad rows as before")
	}
}

// The same window with the teams taken away is a free-for-all table:
// Lamentation's controller is one more opponent, and the switch changes
// nothing there.
func TestAGoadRowIsUnchangedWithoutTeams(t *testing.T) {
	in := loadStrengthPosition(t, "judged-5ad17254-1013-s3")
	for i := range in.View.Seats {
		in.View.Seats[i].Team = 0
	}
	in.View.Teams = nil
	on := decidedLabel(t, DefaultConfig(), in)
	off := decidedLabel(t, switchedOff(noTeamGoadRows9688), in)
	if on != off {
		t.Errorf("free-for-all: chose %q, want %q as with the switch off", on, off)
	}
}
