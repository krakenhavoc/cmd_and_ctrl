package game

import (
	"testing"

	"github.com/google/uuid"
)

// greatest_artifact_footprint_10049_test.go — #10049: Padeem, Consul of
// Innovation's "if you control the artifact with the greatest mana value"
// as FootprintCondGreatestArtifact.

func TestGreatestArtifactReadBesideEntriesAndWrites(t *testing.T) {
	f, idol, bear, golem := artifactReadFixture(t) // my {3} Idol and {4} Golem
	padeem := func() triggerAccess {
		return f.accessFrom(t, f.src, nil, cond(FootprintCondGreatestArtifact, 0), drawOne)
	}
	token := func(typeLine string, mv int, known bool) FootprintStep {
		return FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: typeLine, TokenNonland: true,
			TokenManaValue: mv, TokenManaValueKnown: known}
	}
	thopter := token("Token Artifact Creature — Thopter", 0, true)
	for _, c := range []struct {
		name string
		with triggerAccess
		want bool
	}{
		{"a mana value 0 Thopter of mine", f.accessFrom(t, bear, nil, thopter), false},
		{"a draw", f.accessFrom(t, bear, nil, drawOne), false},
		{"a pump of the Bear", f.accessFrom(t, bear, nil, FootprintStep{Kind: FootprintPumpSource, N: 1}), false},
		{"an artifact token whose mana value isn't known", f.accessFrom(t, bear, nil, token("Token Artifact — Construct", 0, false)), true},
		{"a mana value 5 artifact token", f.accessFrom(t, bear, nil, token("Token Artifact — Idol", 5, true)), true},
		{"a counter on the Golem", f.accessFrom(t, golem, nil, FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne}), true},
		{"a pump of the Golem", f.accessFrom(t, golem, nil, FootprintStep{Kind: FootprintPumpSource, N: 1}), true},
		{"a destroy of the Idol", f.accessFrom(t, bear, []uuid.UUID{idol}, FootprintStep{Kind: FootprintDestroyTargets}), true},
	} {
		if r := f.conflict(padeem(), c.with); (r != "") != c.want {
			t.Errorf("beside %s: %q, want a conflict %v", c.name, r, c.want)
		}
	}
}

// A token that ties the greatest mana value under me, while only an
// opponent ties it now, changes the answer; one under an opponent doesn't.
func TestGreatestArtifactReadSeesATieUnderItsController(t *testing.T) {
	f := newCondFixture(t)
	f.g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: "Their Rock", TypeLine: "Artifact", ManaCost: "{2}", Owner: f.opp.ID, Controller: f.opp.ID})
	padeem := f.accessFrom(t, f.src, nil, cond(FootprintCondGreatestArtifact, 0), drawOne)
	two := FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Artifact — Rock", TokenNonland: true,
		TokenManaValue: 2, TokenManaValueKnown: true}
	mine := f.accessFrom(t, f.src, nil, two)
	if r := f.conflict(padeem, mine); r == "" {
		t.Error("a tying artifact entering under me: no conflict")
	}
	theirs := newTriggerAccess(f.opp.ID)
	if !f.g.addFootprintStepLocked(&theirs, &StackItem{Kind: StackItemTriggered, ID: uuid.New(), Controller: f.opp.ID, SourceCardID: f.src}, two, nil) {
		t.Fatal("the check refused the opponent's token")
	}
	theirs.steps = []FootprintStep{two}
	if r := f.conflict(padeem, theirs); r != "" {
		t.Errorf("a tying artifact entering under the opponent: %q", r)
	}
}
