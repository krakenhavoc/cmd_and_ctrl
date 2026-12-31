package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_leave_closures_trig179_test.go — #10050 (trig179):
// the last two closure "dies" rows a census of develop found undeclared,
// Timothar, Baron of Bats ("another nontoken Vampire you control dies",
// left by trig165 because trig163-1 rewrote its line) and Lifeline
// ("whenever a creature dies"). Beside Demonic Covenant sacrificing
// itself next to Athreos, no creature leaves the battlefield, so neither
// row can see the batch (CR 700.4, CR 603.3b).
func TestTimotharAndLifelineBesideANoncreatureLeavingDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Timothar, Baron of Bats", "Lifeline"} {
		t.Run(name, func(t *testing.T) {
			why, g, me := tTrig156Covenant(t, name)
			if why != "" {
				t.Fatalf("asked for an order: %q", why)
			}
			grave := me.Graveyard.Size()
			effectstest.SettleWithoutPrompts(t, g)
			if got := me.Graveyard.Size(); got != grave+3 {
				t.Errorf("graveyard %d → %d, want the two milled lands and the Covenant", grave, got)
			}
			if got := effectstest.CountOnBattlefield(g, "Demon", me.ID); got != 1 {
				t.Errorf("%d Demons, want 1", got)
			}
		})
	}
}
