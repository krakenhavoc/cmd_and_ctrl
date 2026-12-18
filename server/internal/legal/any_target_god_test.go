package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// any_target_god_test.go — #6946: a trigger's "any target" offered a
// God that had just stopped being a creature. Pashalik Mons's ping
// (a Goblin died) went on the stack in the same state-based pass that
// put a devotion permanent of Athreos's controller into the graveyard.
// The zone change only marked the layers stale, so the prompt read
// Athreos as a creature, offered it, and the dispatcher, reading
// current characteristics, refused it: the seat retried until it gave
// up and the table stalled (#544).

const (
	oracleAthreosShroudVeiled = "9aacc1ce-8d0d-4a24-9a15-74635f2f127d"
	oraclePashalikMons        = "bdb94ccd-1bb5-4bb7-9539-e1b1c97c19c5"
)

func TestAnyTargetDropsAGodWhoseDevotionDiedWithTheTrigger(t *testing.T) {
	g := newTable(t)
	me, them := g.Seats[0], g.Seats[1]
	// Athreos is {4}{W}{B}, two of the seven symbols it needs; the
	// pad holds the other five and dies with the Goblin.
	athreos := battlefieldCard(g, them, game.Card{
		Name: "Athreos, Shroud-Veiled", TypeLine: "Legendary Enchantment Creature — God",
		OracleID: oracleAthreosShroudVeiled, ManaCost: "{4}{W}{B}", Power: 4, Toughness: 7,
	})
	pad := creature("Devotion Pad", "{W}{W}{B}{B}{B}", 1, 1)
	pad.DamageMarked = 1
	battlefieldCard(g, them, pad)
	battlefieldCard(g, me, game.Card{
		Name: "Pashalik Mons", TypeLine: "Legendary Creature — Goblin Warrior",
		OracleID: oraclePashalikMons, ManaCost: "{2}{R}", Power: 2, Toughness: 2,
	})
	goblin := game.Card{Name: "Doomed Goblin", TypeLine: "Creature — Goblin", ManaCost: "{R}", Power: 1, Toughness: 1, DamageMarked: 1}
	battlefieldCard(g, me, goblin)
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if !godIsCreature(g, athreos) {
		t.Fatal("fixture is wrong: Athreos should be a creature at seven devotion")
	}

	g.RunStateChecksForTest()

	var prompt *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget && c.Chooser == me.ID {
			prompt = c
		}
	}
	if prompt == nil {
		t.Fatalf("no pick_target for Pashalik Mons's trigger; prompts: %d", len(g.PendingChoices))
	}
	for _, id := range prompt.PickTargetCards {
		if id == athreos {
			t.Error("the prompt offers Athreos, which is not a creature below seven devotion")
		}
	}
	moves := legal.EnumerateFor(g, me.ID)
	choices := 0
	for _, m := range moves {
		if m.Kind != legal.KindChoice {
			continue
		}
		choices++
		if strings.Contains(string(m.Params), athreos.String()) {
			t.Errorf("move %q targets Athreos", m.Label)
		}
	}
	if choices == 0 {
		t.Fatal("no target was offered at all")
	}
	dispatchAll(t, g, me.ID, moves)
}

func godIsCreature(g *game.Game, id uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.IsCreature()
		}
	}
	return false
}
