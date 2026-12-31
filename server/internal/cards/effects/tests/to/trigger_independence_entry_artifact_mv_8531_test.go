package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_entry_artifact_mv_8531_test.go — #8531: Simulacrum
// Synthesizer's "another artifact you control with mana value 3 or
// greater enters" sat in a closure, so data115's seed 11510803 asked five
// times "Simulacrum Synthesizer watches permanents entering the
// battlefield" for Sai, Master Thopterist's Thopter beside Vedalken
// Archmage's draw. A Thopter token has no mana cost, so its mana value is
// 0 (CR 202.3a) and the Synthesizer can't see it.

const (
	t83SaiOracle         = "52241b9c-7a69-4176-9234-8bdab09d8e64"
	t83ArchmageOracle    = "568cf486-0261-4634-ac36-a6507101b2d0"
	t83SynthesizerOracle = "eb7a1f21-a66d-415b-8520-710b44890bb6"
)

// t83SaiAndArchmageCast is Sai and Vedalken Archmage under the active
// player, with the extra permanents named, and an Ornithopter cast: Sai's
// Thopter beside the Archmage's draw.
func t83SaiAndArchmageCast(t *testing.T, extra ...[3]string) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Sai, Master Thopterist", "Legendary Creature — Human Artificer", t83SaiOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Vedalken Archmage", "Creature — Vedalken Wizard", t83ArchmageOracle, false)
	for _, e := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, e[0], e[1], e[2], false)
	}
	effectstest.ToMain(t, g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Ornithopter", TypeLine: "Artifact Creature — Thopter", ManaCost: "{0}",
		Power: 0, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Ornithopter: %v", err)
	}
	return g
}

var t83Synthesizer = [3]string{"Simulacrum Synthesizer", "Artifact", t83SynthesizerOracle}

func t83Count(g *game.Game, p uuid.UUID, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.Name == name {
			n++
		}
	}
	return n
}

// Sai's Thopter beside the Archmage's draw, with the Synthesizer out:
// the Thopter's mana value is 0, so every order is the same game.
func TestSaisThopterBesideADrawWithSimulacrumSynthesizerDoesNotAsk(t *testing.T) {
	for name, extra := range map[string][][3]string{
		"alone":                  nil,
		"Simulacrum Synthesizer": {t83Synthesizer},
	} {
		t.Run(name, func(t *testing.T) {
			g := t83SaiAndArchmageCast(t, extra...)
			me := g.Seats[0]
			hand := me.Hand.Size()
			if ch := t61Settle(t, g); ch != nil {
				t.Fatalf("Sai's Thopter beside Vedalken Archmage's draw (%s) asked: %q", name, ch.TriggerOrderWhy)
			}
			if got := me.Hand.Size() - hand; got != 1 {
				t.Errorf("drew %d, want 1", got)
			}
			if got := t83Count(g, me.ID, "Thopter"); got != 1 {
				t.Errorf("%d Thopters, want 1", got)
			}
			if got := t83Count(g, me.ID, "Construct"); got != 0 {
				t.Errorf("%d Constructs: the Synthesizer saw a mana value 0 entry", got)
			}
		})
	}
}

// The Synthesizer's Construct row declares its filter, and
// TestEntryWatchRowsMatchOnlyTheirFilter holds it to the row.
func TestSimulacrumSynthesizerDeclaresItsEntryFilter(t *testing.T) {
	d := effects.Defs[t83SynthesizerOracle]
	if d == nil {
		t.Fatal("no catalog definition for Simulacrum Synthesizer")
	}
	want := game.EntryWatch{Artifact: true, YourControl: true, MinManaValue: 3}
	for _, r := range d.Triggered {
		if r.EntryWatch.Artifact == want.Artifact && r.EntryWatch.YourControl == want.YourControl && r.EntryWatch.MinManaValue == want.MinManaValue {
			return
		}
	}
	t.Errorf("Simulacrum Synthesizer declares no entry watch %+v", want)
}

// #8601: Young Pyromancer's Elemental is no artifact, so Reckless
// Fireweaver can't see it. Storm-Kiln Artist's Treasure is one.
func TestRecklessFireweaverWatchesOnlyArtifacts(t *testing.T) {
	parallelUnlessRace(t)
	g, me := board8833(t, nil, "Young Pyromancer", "Guttersnipe", "Reckless Fireweaver")
	if ch := cast8833(t, g, me, "Instant"); ch != nil {
		t.Errorf("an Elemental beside Guttersnipe asked: %q", ch.TriggerOrderWhy)
	}
	if got := t83Count(g, me.ID, "Elemental"); got != 1 {
		t.Errorf("%d Elementals, want 1", got)
	}
	// Fireweaver's fixed ping for the Treasure commutes with the batch
	// (#9791). Beside it no prompt, and beside Quicksmith Genius's "you
	// may" loot for the Treasure, the prompt stays.
	g, me = board8833(t, nil, "Storm-Kiln Artist", "Guttersnipe", "Reckless Fireweaver")
	if ch := cast8833(t, g, me, "Instant"); ch != nil {
		t.Errorf("a Treasure beside Guttersnipe and Reckless Fireweaver asked: %q", ch.TriggerOrderWhy)
	}
	g, me = board8833(t, nil, "Storm-Kiln Artist", "Guttersnipe", "Quicksmith Genius")
	if ch := cast8833(t, g, me, "Instant"); ch == nil {
		t.Error("a Treasure beside Guttersnipe did not ask with Quicksmith Genius out")
	}
}
