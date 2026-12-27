package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// An attachment's "enchanted creature" once the attachment has left with its
// ability on the stack (CR 608.2h, #8893): the creature it was attached to as
// it last existed. Every Aura here is really cast and every Equipment really
// equipped, so the link names its host as an object (CR 400.7).

const (
	lastHostForcedAdaptation = "Forced Adaptation"
	lastHostEverflame        = "Everflame Eidolon"
)

func lastHostOracle(t *testing.T, name string) string {
	t.Helper()
	for s := range effects.Each() {
		if s.Name == name {
			return s.OracleID
		}
	}
	t.Fatalf("no card %q", name)
	return ""
}

func lastHostOn(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneBattlefield
}

// lastHostDestroy destroys the permanents at once, in the one batch.
func lastHostDestroy(t *testing.T, g *game.Game, ids ...uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if len(ids) == 1 {
			if err := g.DestroyPermanentForEffect(ids[0]); err != nil {
				t.Fatalf("destroy: %v", err)
			}
			return
		}
		g.DestroyPermanentsForEffect(ids)
	})
	for _, id := range ids {
		if lastHostOn(g, id) {
			t.Fatalf("setup: %s was not destroyed", id)
		}
	}
}

// lastHostExileAndReturn blinks a card, attached to `host` if one is named.
// It comes back as a new object.
func lastHostExileAndReturn(t *testing.T, g *game.Game, controller, id uuid.UUID, host game.TargetRef) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.ExileCardForEffect(id); err != nil {
			t.Fatalf("exile: %v", err)
		}
		if _, err := g.ReturnFromExileAttachedForEffect(id, controller, host); err != nil {
			t.Fatalf("return: %v", err)
		}
	})
}

// lastHostAuraWithTrigger has the named Aura on a creature or artifact "Host",
// both seat 0's, with the Aura's upkeep trigger on the stack.
func lastHostAuraWithTrigger(t *testing.T, name, hostType string) (*game.Game, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	host := effectstest.B12Creature(g, me.ID, "Host", hostType, 3, 3)
	aura := effectstest.Enchant(t, g, name, lastHostOracle(t, name), host)
	effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepUpkeep)
	effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	if effectstest.StackFullyEmpty(g) {
		t.Fatalf("%s: setup: no trigger", name)
	}
	return g, host, aura
}

func TestLastAttachedHostAuraDestroyedInResponse(t *testing.T) {
	counters := func(kind string) func(*testing.T, *game.Game, uuid.UUID) (int, int) {
		return func(_ *testing.T, g *game.Game, host uuid.UUID) (int, int) {
			return effectstest.CountersOn(g, host, kind), 1
		}
	}
	hosts := func(_ *testing.T, g *game.Game, _ uuid.UUID) (int, int) {
		return effectstest.CountBattlefieldNamed(g, g.Seats[0].ID, "Host"), 2
	}
	for _, tc := range []struct {
		name, host string
		// got and want of what the trigger does to, or with, the host.
		read func(*testing.T, *game.Game, uuid.UUID) (int, int)
	}{
		{lastHostForcedAdaptation, "Creature — Bear", counters(game.CounterPlusOne)},
		{"Glistening Oil", "Creature — Bear", counters(game.CounterMinusOne)},
		{"Endless Evil", "Creature — Bear", hosts},
		{"Followed Footsteps", "Creature — Bear", hosts},
		{"Mark of Eviction", "Creature — Bear", func(_ *testing.T, g *game.Game, host uuid.UUID) (int, int) {
			return effectstest.CountBattlefieldNamed(g, g.Seats[0].ID, "Host"), 0
		}},
	} {
		for _, destroyed := range []bool{false, true} {
			g, host, aura := lastHostAuraWithTrigger(t, tc.name, tc.host)
			if destroyed {
				lastHostDestroy(t, g, aura)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got, want := tc.read(t, g, host); got != want {
				t.Errorf("%s, destroyed in response %v: got %d, want %d", tc.name, destroyed, got, want)
			}
		}
	}
}

// Endless Evil's copy is 1/1 whichever way the host is found.
func TestLastAttachedHostEndlessEvilTokenIsOneOne(t *testing.T) {
	g, host, aura := lastHostAuraWithTrigger(t, "Endless Evil", "Creature — Bear")
	lastHostDestroy(t, g, aura)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name != "Host" || c.InstanceID == host {
			continue
		}
		if p, tough := effectstest.PtOf(t, g, c.InstanceID); p != 1 || tough != 1 {
			t.Errorf("the token is %d/%d, want 1/1", p, tough)
		}
		return
	}
	t.Error("no token")
}

// Followed Footsteps's and Mechanized Production's rulings: the Aura and its
// host leaving at once copy the host as it last existed, and a host that left
// first is copied by nothing.
func TestLastAttachedHostCopiesAHostThatLeftWithTheAura(t *testing.T) {
	for _, tc := range []struct{ name, host string }{
		{"Endless Evil", "Creature — Bear"},
		{"Followed Footsteps", "Creature — Bear"},
	} {
		g, host, aura := lastHostAuraWithTrigger(t, tc.name, tc.host)
		lastHostDestroy(t, g, aura, host)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountBattlefieldNamed(g, g.Seats[0].ID, "Host"); n != 1 {
			t.Errorf("%s: left together: %d tokens, want 1", tc.name, n)
		}

		g, host, aura = lastHostAuraWithTrigger(t, tc.name, tc.host)
		lastHostDestroy(t, g, host)
		if lastHostOn(g, aura) {
			lastHostDestroy(t, g, aura)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountBattlefieldNamed(g, g.Seats[0].ID, "Host"); n != 0 {
			t.Errorf("%s: the host left first: %d tokens, want 0", tc.name, n)
		}
	}
}

// CR 400.7: an Aura that left and came back on another creature is a new
// object. The old trigger still means the creature it was on.
func TestLastAttachedHostIgnoresTheAurasNewObject(t *testing.T) {
	g, host, aura := lastHostAuraWithTrigger(t, lastHostForcedAdaptation, "Creature — Bear")
	me := g.Seats[0]
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	lastHostExileAndReturn(t, g, me.ID, aura, game.TargetRef{Kind: game.TargetCard, ID: other})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PlusOnes(g, host); n != 1 {
		t.Errorf("the creature it was on has %d counters, want 1", n)
	}
	if n := effectstest.PlusOnes(g, other); n != 0 {
		t.Errorf("the returned Aura's creature has %d counters, want 0", n)
	}
}

// CR 400.7: a creature that left and came back is not the enchanted creature.
func TestLastAttachedHostIgnoresTheHostsNewObject(t *testing.T) {
	g, host, aura := lastHostAuraWithTrigger(t, lastHostForcedAdaptation, "Creature — Bear")
	lastHostDestroy(t, g, aura)
	lastHostExileAndReturn(t, g, g.Seats[0].ID, host, game.TargetRef{})
	if effectstest.CountBattlefieldNamed(g, g.Seats[0].ID, "Host") != 1 {
		t.Fatal("setup: the creature did not come back")
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Host" && effectstest.PlusOnes(g, c.InstanceID) != 0 {
			t.Error("the creature's new object got the counter")
		}
	}
}

// An attachment that is still there names what it is attached to now.
func TestLastAttachedHostFollowsAnEquipmentThatMoved(t *testing.T) {
	for _, moved := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		a := effectstest.B12Creature(g, me.ID, "First", "Creature — Bear", 2, 2)
		b := effectstest.B12Creature(g, me.ID, "Second", "Creature — Bear", 2, 2)
		fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 2, 2)
		cleaver := effectstest.SeedEquipment(g, me.ID, "Tarrian's Soulcleaver", effectstest.TarriansSoulcleaverOracle)
		effectstest.FloatForTest(g, me, "CC")
		effectstest.EquipTo(t, g, me.ID, cleaver, a)
		lastHostDestroy(t, g, fodder)
		want := a
		if moved {
			want = b
			g.WithWriteLock(func() {
				if err := g.AttachForEffect(cleaver, game.TargetRef{Kind: game.TargetCard, ID: b}); err != nil {
					t.Fatal(err)
				}
			})
		}
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range []uuid.UUID{a, b} {
			n, w := effectstest.PlusOnes(g, id), 0
			if id == want {
				w = 1
			}
			if n != w {
				t.Errorf("moved %v: a creature has %d counters, want %d", moved, n, w)
			}
		}
	}
}

// "If it's an Aura, enchanted creature gets +1/+0": a bestowed Aura that left
// is judged as it last existed.
func TestLastAttachedHostBestowedAuraDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
		card := effectstest.BestowCard(t, g, lastHostEverflame, "Enchantment Creature — Spirit", lastHostOracle(t, lastHostEverflame), 1, 1)
		effectstest.CastBestowed(t, g, card, host)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.FloatForTest(g, me, "R")
		if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		want := 4 // 2, +1 from the Aura, +1 from the ability
		if destroyed {
			lastHostDestroy(t, g, card)
			want = 3
		}
		effectstest.PassPriorityAroundTable(t, g)
		if p, _ := effectstest.PtOf(t, g, host); p != want {
			t.Errorf("destroyed %v: the creature's power is %d, want %d", destroyed, p, want)
		}
	}
}

// "Enchanted artifact's controller" when the Aura and the artifact both left.
func TestLastAttachedHostControllerAfterBothLeft(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		opp := g.Seats[1]
		rock := effectstest.B12Creature(g, opp.ID, "Rock", "Artifact", 0, 0)
		aura := effectstest.Enchant(t, g, "Gremlin Infestation", lastHostOracle(t, "Gremlin Infestation"), rock)
		effectstest.AdvanceToEndStep(t, g)
		if effectstest.StackFullyEmpty(g) {
			t.Fatal("setup: no trigger")
		}
		life := opp.Life
		if destroyed {
			lastHostDestroy(t, g, aura, rock)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if d := life - opp.Life; d != 2 {
			t.Errorf("destroyed %v: the artifact's controller lost %d life, want 2", destroyed, d)
		}
	}
}

// "That player" is the enchanted opponent though the Aura is gone.
func TestTenuousTruceDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
		truce := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Tenuous Truce", TypeLine: "Enchantment — Aura", OracleID: lastHostOracle(t, "Tenuous Truce"),
			Owner: me.ID, Controller: me.ID, AttachedTo: game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID},
		})
		effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepEnd)
		if effectstest.StackFullyEmpty(g) {
			t.Fatal("setup: no trigger")
		}
		a, b, c := me.Hand.Size(), opp.Hand.Size(), third.Hand.Size()
		if destroyed {
			lastHostDestroy(t, g, truce)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if x, y, z := me.Hand.Size()-a, opp.Hand.Size()-b, third.Hand.Size()-c; x != 1 || y != 1 || z != 0 {
			t.Errorf("destroyed %v: drew %d, %d and %d, want 1, 1 and 0", destroyed, x, y, z)
		}
	}
}

// Springheart Nantuko asks about the present: "if this permanent is attached
// to a creature you control". Destroyed in response, it is attached to nothing
// and makes the Insect.
func TestSpringheartNantukoDestroyedInResponseMakesAnInsect(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	nantuko := effectstest.SweepFBestowed(g, me.ID, bear)
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	lastHostDestroy(t, g, nantuko)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Insect"); n != 1 {
		t.Errorf("%d Insects, want 1 with no payment offered", n)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Bear"); n != 1 {
		t.Errorf("%d Bears, want no copy", n)
	}
}
