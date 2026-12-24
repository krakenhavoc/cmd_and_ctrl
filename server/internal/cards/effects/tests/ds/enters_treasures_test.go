package testsds

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enters_treasures_test.go covers the two facts #7871's turn plan reads:
// the Treasures an enters row is sure to make, and a clause that makes
// artifacts enter tapped.

// The registry reads the number off the row's Effect, and says nothing for
// a row that makes them tapped, asks, or lets the board decide.
func TestEntersTreasuresOfCatalogRows(t *testing.T) {
	want := map[string]int{
		"Prosperous Innkeeper":      1,
		"Rapacious Dragon":          2,
		"Namazu Trader":             1,
		"Frost Fair Lure Fish":      0,
		"Long-Bodied Grey Dog":      0,
		"Sarkhan, Dragon Ascendant": 0,
		"Dockside Extortionist":     0,
	}
	for _, spec := range effects.All() {
		def := effects.LookupDef(spec.OracleID)
		if def == nil {
			continue
		}
		n := 0
		for _, row := range def.Triggered {
			if row.EntersTreasures > 0 {
				t.Logf("%s: %d (%s)", spec.Name, row.EntersTreasures, row.Key)
			}
			n += row.EntersTreasures
		}
		if w, ok := want[spec.Name]; ok {
			delete(want, spec.Name)
			if n != w {
				t.Errorf("%s: enters_treasures %d, want %d", spec.Name, n, w)
			}
		}
	}
	for name := range want {
		t.Errorf("%s is not in the catalog", name)
	}
}

// A row whose condition was narrowed after WhenThisEnters is not sure.
func TestEntersTreasuresOfANarrowedRow(t *testing.T) {
	row := func() game.TriggeredAbility {
		return effects.WhenThisEnters("Probe — create a Treasure", effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 1}))
	}
	if got := effects.EntersTreasuresOf(row()); got != 1 {
		t.Fatalf("the plain row makes %d, want 1", got)
	}
	narrowed := row()
	narrowed.AppliesTo = effects.SelfEnteredUntapped
	for name, r := range map[string]game.TriggeredAbility{
		"optional":           effects.Optional(row(), "Create a Treasure?"),
		"narrowed condition": narrowed,
		"for someone else": effects.WhenThisEnters("Probe — an opponent creates one",
			effects.Do(effects.CreateToken{Controller: uuid.New(), Template: effects.TreasureToken(), N: 1})),
		"another token": effects.WhenThisEnters("Probe — a Food", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
	} {
		if got := effects.EntersTreasuresOf(r); got != 0 {
			t.Errorf("%s: %d, want 0", name, got)
		}
	}
}

// Every catalogued replacement that makes another player's or its own
// controller's Treasure enter tapped declares it
// (ReplacementEffect.TapsArtifacts), and none declares more.
func TestReplacementsThatTapATreasureDeclareIt(t *testing.T) {
	seen := 0
	for _, spec := range effects.All() {
		if spec.Name == "Undeclared Enters Tapped" {
			continue // effectstest's own fixture, not a card
		}
		for i := range spec.Replacements {
			r := &spec.Replacements[i]
			if r.AppliesTo == nil || r.Replace == nil || r.EntryOnly || !slices.Contains(r.Watches, game.EventZoneMove) {
				continue
			}
			for _, mine := range []bool{true, false} {
				taps := tapsTreasure(t, spec, r, mine)
				if taps {
					seen++
				}
				if says := r.TapsArtifacts == game.ArtifactTapAll || (!mine && r.TapsArtifacts == game.ArtifactTapOpponents); says != taps {
					t.Errorf("%s: %q taps an entering Treasure (its controller's: %v): %v, and it declares %q", spec.Name, r.Label, mine, taps, r.TapsArtifacts)
				}
			}
		}
	}
	if seen < 9 {
		t.Errorf("saw %d, want Kismet's kind and Root Maze's", seen)
	}
}

// tapsTreasure runs r on a Treasure entering under its controller or an
// opponent.
func tapsTreasure(t *testing.T, spec effects.Spec, r *game.ReplacementEffect, mine bool) (tapped bool) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, owner := g.Seats[0], g.Seats[1]
	if mine {
		owner = me
	}
	src := effectstest.B12Push(g, me.ID, spec.Name, "Enchantment", spec.OracleID, 0, 0)
	token := effects.TreasureToken()
	token.InstanceID, token.Owner, token.Controller = uuid.New(), owner.ID, owner.ID
	id := effectstest.PushBattlefieldCardWithTimestamp(g, token)
	g.WithWriteLock(func() {
		s, ok := g.LookupCardForEffect(src)
		if !ok {
			t.Fatalf("%s is not on the battlefield", spec.Name)
		}
		ev := &game.ReplacementEvent{Kind: game.RepEventMove, CardID: id, NewZone: game.ZoneBattlefield, NewZoneOwner: owner.ID}
		if !r.AppliesTo(ev, g, &s) {
			return
		}
		if err := r.Replace(ev, g, &s); err != nil {
			t.Logf("%s: %v", spec.Name, err)
		}
		tapped = ev.EntersTapped
	})
	return tapped
}

// Both reach the wire: the row in the hand, and the static in play.
func TestTreasureRowsOnTheWire(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	inn := game.Card{InstanceID: uuid.New(), Name: "Prosperous Innkeeper", OracleID: "da785227-cf8a-4d44-9e7c-fc909ea868f2",
		TypeLine: "Creature — Halfling Citizen", ManaCost: "{1}{G}", Owner: me.ID, Controller: me.ID}
	inn.AddKnower(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(inn) })
	effectstest.B12Push(g, me.ID, "Kismet", "Enchantment", "81fdd1c4-d43b-4f8b-8712-7c2bf45a3e0b", 0, 0)
	v := protocol.ViewOfGameFor(g, me.ID.String())
	made, taps := 0, ""
	for _, c := range v.Seats[0].Hand.Cards {
		for _, r := range c.AbilityRows {
			made += r.EntersTreasures
		}
	}
	for _, c := range protocol.ViewOfGame(g).Battlefield.Cards {
		for _, r := range c.AbilityRows {
			taps += r.TapsArtifacts
		}
	}
	if made != 1 || taps != "opponents" {
		t.Errorf("the Innkeeper in hand makes %d and Kismet taps %q, want 1 and opponents", made, taps)
	}
}
