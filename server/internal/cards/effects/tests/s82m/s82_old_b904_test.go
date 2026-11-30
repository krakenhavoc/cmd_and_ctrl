package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b904_test.go — Limited Edition Alpha, mana and ramp and other
// creatures, batch 904 (#5642, S82 OLD). Every test plays the real catalog
// entry. The five Moxen were already on develop and are not rebuilt.

const (
	o904PlagueRats   = "16cf1cf9-6900-406c-a5b4-0e5750f530e0"
	o904Warlord      = "acc869f8-dcbe-4d57-baa0-3eef4aceb251"
	o904Doppelganger = "aeaccab9-3e2c-4a40-a483-52c4972b2014"
	o904Basilisk     = "c4822813-cd81-465d-9fe8-3a4c2dcd31ef"
	o904Orcs         = "c645a616-0d7d-416c-b5f3-057b3a1666a0"
)

func TestS82OldB904RegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		o904PlagueRats: "Plague Rats", o904Warlord: "Keldon Warlord", o904Doppelganger: "Vesuvan Doppelganger",
		o904Basilisk: "Thicket Basilisk", o904Orcs: "Ironclaw Orcs",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func o904Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func TestS82OldB904PlagueRatsCountsEveryCreatureNamedPlagueRats(t *testing.T) {
	g, me, opp := o904Table(t)
	first := effectstest.B12Push(g, me.ID, "Plague Rats", "Creature — Rat", o904PlagueRats, 0, 0)
	o904WantPT(t, g, first, 1, 1)
	second := effectstest.B12Push(g, opp.ID, "Plague Rats", "Creature — Rat", o904PlagueRats, 0, 0)
	effectstest.B12Creature(g, opp.ID, "Rat", "Creature — Rat", 1, 1)
	o904WantPT(t, g, first, 2, 2)
	o904WantPT(t, g, second, 2, 2)
}

func TestS82OldB904KeldonWarlordCountsYourNonWallCreatures(t *testing.T) {
	g, me, opp := o904Table(t)
	lord := effectstest.B12Push(g, me.ID, "Keldon Warlord", "Creature — Human Barbarian", o904Warlord, 0, 0)
	o904WantPT(t, g, lord, 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 4)
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	o904WantPT(t, g, lord, 2, 2)
}

func o904BlockFight(t *testing.T, g *game.Game, opp *game.Player, attacker, blocker uuid.UUID) {
	t.Helper()
	effectstest.Pr7bAttack(t, g, opp.ID, attacker)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{blocker: attacker})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestS82OldB904ThicketBasiliskDestroysANonWallAtEndOfCombatOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bas := effectstest.B12Push(g, me.ID, "Thicket Basilisk", "Creature — Basilisk", o904Basilisk, 2, 4)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 1, 9)
	o904BlockFight(t, g, opp, bas, bear)
	if g.Battlefield.Contains(bear) {
		t.Error("the non-Wall blocker survived the end of combat")
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	bas = effectstest.B12Push(g, me.ID, "Thicket Basilisk", "Creature — Basilisk", o904Basilisk, 2, 4)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
	o904BlockFight(t, g, opp, bas, wall)
	if !g.Battlefield.Contains(wall) {
		t.Error("a Wall was destroyed")
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	att := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 1, 9)
	bas = effectstest.B12Push(g, opp.ID, "Thicket Basilisk", "Creature — Basilisk", o904Basilisk, 2, 4)
	o904BlockFight(t, g, opp, att, bas)
	if g.Battlefield.Contains(att) {
		t.Error("the creature the Basilisk blocked survived the end of combat")
	}
}

func TestS82OldB904IronclawOrcsCantBlockPowerTwoOrGreater(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	orcs := effectstest.B12Push(g, opp.ID, "Ironclaw Orcs", "Creature — Orc", o904Orcs, 2, 2)
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 1, 1)
	big := effectstest.B12Creature(g, me.ID, "Big", "Creature — Bear", 2, 2)
	effectstest.BrAttack(t, g, small, big)
	if err := g.DeclareBlocker(orcs, big); err == nil {
		t.Error("the Orcs blocked a creature with power 2")
	}
	if err := g.DeclareBlocker(orcs, small); err != nil {
		t.Errorf("the Orcs could not block a creature with power 1: %v", err)
	}
}

func o904Green(g *game.Game, owner uuid.UUID, name string, p, tough int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Colors: []string{"G"},
		ManaCost: "{1}{G}", Power: p, Toughness: tough, Owner: owner, Controller: owner,
	})
}

func TestS82OldB904DoppelgangerEntersAsACopyKeepingItsOwnColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bears := o904Green(g, me.ID, "Grizzly Bears", 2, 2)
	dop := effectstest.CastCatalogSpell(t, g, "Vesuvan Doppelganger", "Creature — Shapeshifter", o904Doppelganger, nil)
	effectstest.ResolveWithCopyChoice(t, g, bears)
	c := effectstest.LayeredCard(t, g, dop)
	if c.Name != "Grizzly Bears" {
		t.Fatalf("the Doppelganger is %q, want a copy of Grizzly Bears", c.Name)
	}
	o904WantPT(t, g, dop, 2, 2)
	if cols := c.Effective().Colors; !slices.Equal(cols, []string{"U"}) {
		t.Errorf("colors = %v, want only blue: the copy doesn't copy that creature's color", cols)
	}
	if !g.Battlefield.Contains(bears) {
		t.Error("the copied creature is gone")
	}
}

func TestS82OldB904DoppelgangerMayBecomeACopyAtUpkeepAndKeepsTheAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dop := effectstest.B12Push(g, me.ID, "Vesuvan Doppelganger", "Creature — Shapeshifter", o904Doppelganger, 0, 0)
	ogre := o904Green(g, opp.ID, "Ogre", 4, 4)
	effectstest.AdvanceToStepOf(t, g, 1, game.StepUpkeep)
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	if effectstest.LatestPickTarget(g, me.ID) == nil {
		t.Fatal("no target prompt for the upkeep trigger")
	}
	effectstest.PickCard(t, g, me.ID, ogre)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, dop)
	if c.Name != "Ogre" {
		t.Fatalf("the Doppelganger is %q, want a copy of the Ogre", c.Name)
	}
	o904WantPT(t, g, dop, 4, 4)
	if cols := c.Effective().Colors; !slices.Equal(cols, []string{"U"}) {
		t.Errorf("colors = %v, want only blue", cols)
	}

	// The copy has the upkeep ability still: next upkeep it can copy again.
	effectstest.AdvanceToStepOf(t, g, 1, game.StepUpkeep)
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	if effectstest.LatestPickTarget(g, me.ID) == nil {
		t.Error("the copy of the Ogre did not keep the Doppelganger's upkeep ability")
	}
}

func o904WantPT(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	if gp, gt := effectstest.EffectivePTOf(t, g, id); gp != p || gt != tough {
		t.Errorf("power/toughness = %d/%d, want %d/%d", gp, gt, p, tough)
	}
}
