package model

import (
	"strings"
	"testing"
)

// #9630: the improviser's own list of players says who is on whose team,
// and says nothing at a table without teams.
func TestTheImprovisationPromptNamesTeammates(t *testing.T) {
	p := improvPolicy(t, bundleReply(), nil)
	v := resolvedInGraveyard(grimID, "Grim Tutor", "Sorcery")
	prompt := func() string {
		return p.buildImprovPrompt(improvInput(v), resolvedSpell{ID: grimID, Name: "Grim Tutor", Where: "in your graveyard"}, DeckCard{Name: "Grim Tutor"})
	}
	plain := prompt()
	if !strings.Contains(plain, "\n  Bot1 — player=") || strings.Contains(plain, "[team") {
		t.Errorf("a table without teams changed:\n%s", plain)
	}
	v.Seats[0].Team, v.Seats[1].Team = 1, 1
	if got := prompt(); !strings.Contains(got, "\n  Bot1 [team 1, your teammate] — player=") {
		t.Errorf("the teammate is not named in\n%s", got)
	}
}
