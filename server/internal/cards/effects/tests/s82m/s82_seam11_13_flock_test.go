package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_13_flock_test.go — The Fearsome Flock (S82 GAP11 seam S11-13,
// batch k017, #6479), played through its real catalog row.

const (
	flockOracle     = "de5b1984-205f-481b-9c42-d72d69e65308"
	flockMindStone  = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
	flockFlockLabel = "The Fearsome Flock"
)

func flockLevel(t *testing.T, g *game.Game, id uuid.UUID, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(id, game.CounterLevel, n); err != nil {
			t.Fatalf("level counters: %v", err)
		}
	})
}

func TestFearsomeFlockIsFullWithItsQ30Reading(t *testing.T) {
	spec, ok := effects.Lookup(flockOracle)
	if !ok || spec.Name != flockFlockLabel || spec.Completeness != effects.CompletenessFull {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
	if len(spec.Caveats) != 1 || !spec.CaveatIsReading {
		t.Errorf("caveats %v (reading %v), want one owner reading", spec.Caveats, spec.CaveatIsReading)
	}
	if len(spec.Activated) != 1 || !spec.Activated[0].SplitSecond || !spec.Activated[0].SorcerySpeed {
		t.Errorf("level up = %+v, want one sorcery-speed row with split second", spec.Activated)
	}
}

// "split second level up {2}{U}": a sorcery-speed level up that can't be
// responded to (CR 702.61a, 702.87a).
func TestFearsomeFlockLevelUpHasSplitSecond(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	flock := effectstest.B12Push(g, me.ID, flockFlockLabel, "Legendary Creature — Bird", flockOracle, 2, 3)
	effectstest.ApaMana(me, "U", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, flock, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("level up: %v", err)
	}
	if !g.SplitSecondActive {
		t.Fatal("the level up is on the stack without split second")
	}
	bolt := effectstest.HandSpell(opp, "Shock", "Instant", "")
	if err := g.CastSpell(opp.ID, bolt, game.CastSpellParams{}); !errors.Is(err, game.ErrSplitSecondActive) {
		t.Errorf("a spell was cast in response: %v, want ErrSplitSecondActive", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, flock, game.CounterLevel); got != 1 {
		t.Errorf("%d level counters, want 1", got)
	}
	if g.SplitSecondActive {
		t.Error("split second outlived the level up")
	}
	if p, tg := effectstest.EffectivePower(t, g, flock), effectstest.EffectiveToughness(t, g, flock); p != 3 || tg != 3 {
		t.Errorf("a level 1 Flock is %d/%d, want 3/3", p, tg)
	}
}

// LEVEL 1-3: combat damage to a player steals one of that player's
// noncreature artifacts, which becomes a Treasure (Q30 reading): its artifact
// types are replaced by Treasure, it gains the Treasure's mana ability, and it
// keeps its other abilities.
func TestFearsomeFlockStealsANoncreatureArtifactAndMakesItATreasure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	flock := effectstest.B12Push(g, me.ID, flockFlockLabel, "Legendary Creature — Bird", flockOracle, 2, 3)
	flockLevel(t, g, flock, 1)
	stone := effectstest.B12Push(g, opp.ID, "Mind Stone", "Artifact — Clue", flockMindStone, 0, 0)
	golem := effectstest.B12Creature(g, opp.ID, "Golem", "Artifact Creature — Golem", 3, 3)
	elsewhere := effectstest.B12Push(g, other.ID, "Mind Stone", "Artifact", flockMindStone, 0, 0)
	effectstest.BrAttack(t, g, flock)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.B04WaitForPick(t, g, me.ID)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil || !effectstest.HasID(p.PickTargetCards, stone) || effectstest.HasID(p.PickTargetCards, golem) || effectstest.HasID(p.PickTargetCards, elsewhere) {
		t.Fatalf("pick offered %+v: only the damaged player's noncreature artifacts", p)
	}
	effectstest.PickCard(t, g, me.ID, stone)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	c := effectstest.LayeredCard(t, g, stone)
	if c.Controller != me.ID {
		t.Fatalf("the artifact is controlled by %v, want the Flock's controller", c.Controller)
	}
	if !c.IsArtifact() || c.IsCreature() || !c.HasSubtype("Treasure") || c.HasSubtype("Clue") {
		t.Errorf("the stolen artifact is %q, want a noncreature Treasure artifact with no other artifact type", c.TypeLine)
	}
	rows := game.ManaAbilitiesForCard(c)
	if len(rows) != 2 {
		t.Fatalf("the stolen artifact has %d mana rows, want its own and the Treasure's", len(rows))
	}
	if acts := game.ActivatedAbilitiesForCard(c); len(acts) != 1 {
		t.Errorf("the stolen artifact has %d activated rows, want its own draw ability kept", len(acts))
	}
}

// LEVEL 4+: an opponent's artifact's mana ability and activated ability are
// the Flock's controller's to activate, as though they controlled it; below
// the band, they are not.
func TestFearsomeFlockActivatesOpponentsArtifactsAtLevelFour(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	flock := effectstest.B12Push(g, me.ID, flockFlockLabel, "Legendary Creature — Bird", flockOracle, 2, 3)
	flockLevel(t, g, flock, 3)
	stone := effectstest.B12Push(g, opp.ID, "Mind Stone", "Artifact", flockMindStone, 0, 0)
	other := effectstest.B12Push(g, opp.ID, "Mind Stone", "Artifact", flockMindStone, 0, 0)
	if err := g.ActivateManaAbility(me.ID, stone, 0, game.ManaAbilityParams{}); !errors.Is(err, game.ErrCardCallerMismatch) {
		t.Fatalf("level 3: tapping an opponent's Mind Stone = %v, want ErrCardCallerMismatch", err)
	}
	flockLevel(t, g, flock, 1)
	if p, tg := effectstest.EffectivePower(t, g, flock), effectstest.EffectiveToughness(t, g, flock); p != 3 || tg != 4 {
		t.Errorf("a level 4 Flock is %d/%d, want 3/4", p, tg)
	}
	if err := g.ActivateManaAbility(me.ID, stone, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("level 4: tapping an opponent's Mind Stone: %v", err)
	}
	if got := effectstest.PoolCount(me, "C"); got != 1 {
		t.Errorf("the activator has %d {C}, want 1", got)
	}
	if got := effectstest.PoolCount(opp, "C"); got != 0 {
		t.Errorf("the artifact's controller has %d {C}, want 0", got)
	}
	effectstest.SeedLibrary(me, "A", "B")
	hand := me.Hand.Size()
	effectstest.P7Activate(t, g, me, other, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("the activator's hand is %d, want %d (they drew)", me.Hand.Size(), hand+1)
	}
	if effectstest.FindBattlefieldCardForTest(g, other) != nil {
		t.Error("the sacrificed Mind Stone is still on the battlefield")
	}
}
