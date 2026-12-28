package testsl

import (
	"regexp"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// givesCounters is an effect that starts by putting +1/+1 or keyword
// counters on any creature, whoever controls it.
var givesCounters = regexp.MustCompile(`: (?:Put|Move) [^.]*?(?:\+1/\+1|flying|lifelink|trample|reach|deathtouch|vigilance|shield) counters? [^.]*?\btarget (?:[a-z]+ )?creature\b(?: with [^.]*)?(?:[.,]| or Vehicle)`)

// TestCounterRowsOffTheBattlefieldAreBeneficial is #9522: an activated
// ability that works from the graveyard or the hand (renew, scavenge,
// reinforce) and gives counters to any creature declares its clause
// Beneficial. The bot reads an undeclared pick of an opponent's creature
// as removal, and its own reading of the words covers only a permanent's
// abilities, so it grew the opponent's creature.
func TestCounterRowsOffTheBattlefieldAreBeneficial(t *testing.T) {
	scoped := 0
	for spec := range effects.Each() {
		for _, a := range spec.Activated {
			if len(a.Zones) == 0 || slices.Contains(a.Zones, game.ZoneBattlefield) || a.Targets == nil || !givesCounters.MatchString(a.Label) {
				continue
			}
			scoped++
			if !a.Targets.Beneficial {
				t.Errorf("%s: %q does not declare its target clause effects.Beneficial", spec.Name, a.Label)
			}
		}
	}
	if scoped < 30 {
		t.Errorf("only %d rows matched; has the labels' wording changed?", scoped)
	}
}
