package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// destroy_token_teammate_test.go pins Config.DestroyForTokenSparesTeammate
// (#10313): data185 Emperor seed 18530309, round 9. Sakashima's Student,
// a copy of Terastodon, aimed its "Elephants for their controllers" pick at
// the teammate's Karn, the Great Creator (8 loyalty) at +1.96 over no
// target. The Elephant goes to the teammate, so the pick is the bot's
// team trading a planeswalker for a 3/3.

const terastodonLabel = "Sakashima's Student — destroy up to three noncreature permanents, Elephants for their controllers"

func destroyTokenPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DestroyForTokenSparesTeammate = on
	return heuristic.NewWithConfig(c)
}

// terastodonAtKarn answers the pick with Karn controlled by seat owner,
// at a six-seat Emperor table (seats 0–2 one team, 3–5 the other).
func terastodonAtKarn(t *testing.T, p *heuristic.Policy, owner int) string {
	t.Helper()
	student := creature(cardID(1), 0, "Sakashima's Student", 9, 9)
	karn := walkerCard(cardID(2), owner, "Karn, the Great Creator", 8)
	karn.TypeLine, karn.ManaCost = "Legendary Planeswalker — Karn", "{4}"
	v := outcomeView(student.InstanceID, terastodonLabel, emperorSeats(), student, karn)
	v.PendingChoices[0].PickTarget.Min = 0
	in := input(0, v,
		choiceMove(t, 0, "pick", "destroy Karn", map[string]any{"target": cardTarget(karn.InstanceID)}),
		noPick(t),
	)
	return chose(t, in, decide(t, p, in))
}

func TestTerastodonSparesTheTeammatesPlaneswalker(t *testing.T) {
	if got := terastodonAtKarn(t, destroyTokenPolicy(true), 1); got != noTarget {
		t.Errorf("chose %q with Karn the teammate's, want no target", got)
	}
	if got := terastodonAtKarn(t, destroyTokenPolicy(false), 1); got != "destroy Karn" {
		t.Errorf("switch off chose %q; the test no longer shows the difference", got)
	}
}

// An opponent's Karn is still removal worth more than the Elephant it
// hands over.
func TestTerastodonStillDestroysAnOpponentsPlaneswalker(t *testing.T) {
	if got := terastodonAtKarn(t, destroyTokenPolicy(true), 4); got != "destroy Karn" {
		t.Errorf("chose %q with Karn an opponent's, want Karn", got)
	}
}
