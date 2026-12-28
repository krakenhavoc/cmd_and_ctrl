package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Seed 9400001, turn 10, as recorded: the bot on 1 life under Blood Seeker
// casts Gonti, Canny Acquisitor and dies. What the catalog now declares of
// the Seeker is added to its row.
func TestNoGontiIntoBloodSeeker(t *testing.T) {
	in := loadTestdataInput(t, "testdata/9415-gonti-into-blood-seeker.json.gz")
	found := false
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		for j := range c.AbilityRows {
			if r := &c.AbilityRows[j]; c.Name == "Blood Seeker" && r.Kind == "triggered" {
				r.Purpose = &protocol.PurposeView{Fires: "opponent_creature_enters", EntererLosesLife: 1}
				found = true
			}
		}
	}
	if !found {
		t.Fatal("no Blood Seeker with a triggered row in the window")
	}
	const gonti = "Cast Gonti, Canny Acquisitor"
	if got := windowPick(t, in, func(c *Config) { c.RefuseFatalEntries = false }); !strings.HasPrefix(got, gonti) {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	got := windowPick(t, in, nil)
	if strings.HasPrefix(got, gonti) {
		t.Errorf("chose %q; the Seeker takes its last life", got)
	}
}
