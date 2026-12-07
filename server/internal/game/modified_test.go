package game

import (
	"testing"

	"github.com/google/uuid"
)

// modified.go (Louvaq, the Aberrant, S82 S9-20): the printed version is the
// card's own text applied to its printed characteristics.
func TestModifiedReadsThePrintedVersion(t *testing.T) {
	const cda, selfFlier = "test-modified-cda", "test-modified-self-flier"
	withCatalogDefs(t, map[string]*CardDef{
		cda: {Static: []StaticAbility{{
			Label: "This creature's power and toughness are each 4.", Layer: Layer7PT, SubLayer: SubLayer7A_CDA,
			AppliesTo: func(target *Card, _ *Game, source *Card) bool { return target.InstanceID == source.InstanceID },
			Apply:     func(c *Characteristic, _ *Card, _ *Game, _ *Card) { c.Power, c.Toughness = 4, 4 },
		}}},
		selfFlier: {Static: []StaticAbility{{
			Label: "This creature has flying.", Layer: Layer6Ability,
			AppliesTo: func(target *Card, _ *Game, source *Card) bool { return target.InstanceID == source.InstanceID },
			Apply: func(c *Characteristic, _ *Card, _ *Game, _ *Card) {
				c.Abilities = AppendKeywordAbility(c.Abilities, "flying")
			},
		}}},
	})
	g := newActiveGame(t)
	me := g.Seats[0]
	push := func(name, oracle string, kw ...string) uuid.UUID {
		c := NewCard(name, me.ID)
		c.TypeLine = "Creature — Test"
		c.OracleID = oracle
		c.Power, c.Toughness = 2, 2
		c.Keywords = kw
		g.WithWriteLock(func() { g.Battlefield.PushTop(c) })
		return c.InstanceID
	}
	louvaq := push("Louvaq", "", ProtectionFromModifiedCreatures)
	goyf := push("Star", cda)
	flier := push("Self Flier", selfFlier)
	vanilla := push("Vanilla", "")
	judge := func() map[uuid.UUID]bool {
		out := map[uuid.UUID]bool{}
		g.WithWriteLock(func() {
			g.layerVersion.Add(1)
			g.RecomputeLayersIfStaleLocked()
			for _, id := range []uuid.UUID{louvaq, goyf, flier, vanilla} {
				out[id] = findBattlefieldCard(g, id).IsModified()
			}
		})
		return out
	}
	for id, m := range judge() {
		if m {
			t.Errorf("%s is modified with nothing on it", findBattlefieldCard(g, id).Name)
		}
	}
	// A counter added after the pass is read live.
	g.WithWriteLock(func() { findBattlefieldCard(g, vanilla).Counters = map[string]int{CounterPlusOne: 1} })
	g.WithWriteLock(func() {
		if !findBattlefieldCard(g, vanilla).IsModified() {
			t.Error("a +1/+1 counter did not make it modified")
		}
	})
	// No reader, no judgement: nothing is modified.
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == louvaq {
				g.Battlefield.Cards = append(g.Battlefield.Cards[:i], g.Battlefield.Cards[i+1:]...)
				break
			}
		}
	})
	if judge()[vanilla] {
		t.Error("judged modified with no permanent that reads it")
	}
	q, ok := ParseProtectionQuality(ProtectionFromModifiedCreatures)
	if !ok || q.Kind != ProtectionQualityModifiedCreatures || q.Kind.String() != "modified_creatures" {
		t.Fatalf("parse %+v %v", q, ok)
	}
	if q.Matches(&Characteristic{Types: []string{"creature"}}) || !q.Matches(&Characteristic{Types: []string{"creature"}, SourceModified: true}) ||
		q.Matches(&Characteristic{Types: []string{"artifact"}, SourceModified: true}) {
		t.Error("the quality matches the wrong sources")
	}
}
