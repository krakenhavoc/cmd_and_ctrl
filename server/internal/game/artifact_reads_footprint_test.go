package game

import (
	"testing"

	"github.com/google/uuid"
)

// artifact_reads_footprint_test.go — #9883: FootprintCondArtifacts reads
// the artifacts the item's controller controls. A pump of a creature that
// isn't one of them is read past; a pump of one, a write to one, a
// permanent leaving, and an artifact token entering under that player are
// not.

// artifactReadFixture adds a {3} artifact and a second creature of mine,
// and an artifact creature of mine, to a condFixture.
func artifactReadFixture(t *testing.T) (f condFixture, idol, bear, golem uuid.UUID) {
	t.Helper()
	f = newCondFixture(t)
	idol, bear, golem = uuid.New(), uuid.New(), uuid.New()
	f.g.Battlefield.PushTop(Card{InstanceID: idol, Name: "Idol", TypeLine: "Artifact", ManaCost: "{3}", Owner: f.me.ID, Controller: f.me.ID})
	f.g.Battlefield.PushTop(Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: f.me.ID, Controller: f.me.ID})
	f.g.Battlefield.PushTop(Card{InstanceID: golem, Name: "Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{4}", Power: 3, Toughness: 3, Owner: f.me.ID, Controller: f.me.ID})
	return f, idol, bear, golem
}

// accessFrom resolves steps against an item of mine whose source is src.
func (f condFixture) accessFrom(t *testing.T, src uuid.UUID, targets []uuid.UUID, steps ...FootprintStep) triggerAccess {
	t.Helper()
	item := f.item()
	item.SourceCardID = src
	a := newTriggerAccess(item.Controller)
	a.source = src
	for _, s := range steps {
		if !f.g.addFootprintStepLocked(&a, item, s, targets) {
			t.Fatalf("the check refused %+v", steps)
		}
	}
	f.g.markRulesLocked(&a)
	a.steps = append(steps[:len(steps):len(steps)], a.folded...)
	return a
}

func TestArtifactReadBesidePumpsAndWrites(t *testing.T) {
	f, idol, bear, golem := artifactReadFixture(t)
	hawk := func() triggerAccess {
		return f.accessFrom(t, f.src, nil, cond(FootprintCondArtifacts, 0), FootprintStep{Kind: FootprintPumpSource})
	}
	// Another Hawk-like pump of a creature that isn't an artifact.
	if r := f.conflict(hawk(), f.accessFrom(t, bear, nil, cond(FootprintCondArtifacts, 0), FootprintStep{Kind: FootprintPumpSource})); r != "" {
		t.Errorf("two artifact readers pumping non-artifacts conflict: %q", r)
	}
	if r := f.conflict(hawk(), f.accessFrom(t, bear, nil, FootprintStep{Kind: FootprintPumpSource, N: 1})); r != "" {
		t.Errorf("a prowess-style pump of the Bear conflicts: %q", r)
	}
	// A pump of an artifact creature I control is still read as a change.
	if r := f.conflict(hawk(), f.accessFrom(t, golem, nil, FootprintStep{Kind: FootprintPumpSource, N: 1})); r == "" {
		t.Error("a pump of my artifact creature does not conflict with the read")
	}
	// A +1/+1 counter on the Idol writes it.
	if r := f.conflict(hawk(), f.accessFrom(t, idol, nil, FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne})); r == "" {
		t.Error("a counter on my artifact does not conflict with the read")
	}
	// A Treasure entering under me joins the set.
	treasure := FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Artifact — Treasure", TokenNonland: true, TokenName: "Treasure"}
	if r := f.conflict(hawk(), f.accessFrom(t, bear, nil, treasure)); r == "" {
		t.Error("a Treasure entering under me does not conflict with the read")
	}
}
