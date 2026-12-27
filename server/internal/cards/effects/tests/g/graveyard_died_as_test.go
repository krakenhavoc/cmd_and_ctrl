package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_died_as_test.go — a "whenever a <type> you control dies" trigger
// reads the permanent as it last existed on the battlefield (CR 603.10a), not
// the card as it sits in the graveyard.

func diedAsSacrifice(t *testing.T, g *game.Game, player, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := (effects.SacrificePermanent{Target: id}).Apply(effectstest.CtxFor(g, &game.StackItem{Controller: player})); err != nil {
			t.Fatal(err)
		}
	})
}

// diedAsGrant gives the creature the subtype or supertype until it leaves,
// and checks that it has it: the layers settle before anything dies.
func diedAsGrant(t *testing.T, g *game.Game, id uuid.UUID, mod game.Mod) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := (effects.ScopedEffectFor{Target: id, Mods: []game.Mod{mod}, Duration: game.IndefiniteDuration(), Label: "test"}).
			Apply(effectstest.CtxFor(g, &game.StackItem{Controller: g.Seats[0].ID})); err != nil {
			t.Fatal(err)
		}
		g.RecomputeLayersIfStaleLocked()
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			t.Fatal("the creature is gone")
		}
		for _, s := range mod.Subtypes {
			if !c.HasSubtype(s) {
				t.Fatalf("the creature is not a %s on the battlefield", s)
			}
		}
		for _, s := range mod.Supertypes {
			if !c.HasSupertype(s) {
				t.Fatalf("the creature is not %s on the battlefield", s)
			}
		}
	})
}

func TestDiedAsATypeItOnlyHadOnTheBattlefield(t *testing.T) {
	plusOnes := func(g *game.Game, id uuid.UUID) int {
		c, _ := g.LookupCardForEffect(id)
		return c.Counters[game.CounterPlusOne]
	}
	asked := func(g *game.Game, me *game.Player, _ uuid.UUID) int {
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			return 1
		}
		return 0
	}
	for _, c := range []struct {
		name, typeLine, oracle string
		mod                    game.Mod
		theirs                 bool // the creature that dies is an opponent's
		what                   string
		check                  func(g *game.Game, me *game.Player, self uuid.UUID) int
		want                   int
	}{
		{"Kratos, Stoic Father", "Legendary Creature — God Warrior", "c000d5c3-5b0c-4c5c-9919-76640da0a1e4",
			game.AddSubtypesMod("God"), false, "experience counters",
			func(g *game.Game, me *game.Player, _ uuid.UUID) int { return effects.ExperienceCounters(g, me.ID) }, 1},
		{"Uglúk of the White Hand", "Legendary Creature — Orc Soldier", "ebd6a3a0-ae8d-44e6-8d0b-048da6dd1f03",
			game.AddSubtypesMod("Goblin"), false, "+1/+1 counters",
			func(g *game.Game, _ *game.Player, self uuid.UUID) int { return plusOnes(g, self) }, 2},
		{"The Balrog, Flame of Udûn", "Legendary Creature — Avatar Demon", "de12ca82-4824-4975-9a31-309a6d9101a7",
			game.AddSupertypesMod("Legendary"), true, "Balrogs on the battlefield",
			func(g *game.Game, _ *game.Player, self uuid.UUID) int {
				if g.Battlefield.Contains(self) {
					return 1
				}
				return 0
			}, 0},
		{"The Watcher in the Water", "Legendary Creature — Kraken", "a9ddb3dc-f289-46a1-af17-3a8523a26b0d",
			game.AddSubtypesMod("Tentacle"), false, "target prompts", asked, 1},
		{"Marshland Hordemaster", "Creature — Lizard Warlock", "dcd91d2b-8cf2-411b-8fa1-e199590c8838",
			game.AddSubtypesMod("Lizard"), false, "target prompts", asked, 1},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		self := effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, c.oracle, false)
		owner := me.ID
		if c.theirs {
			owner = g.Seats[1].ID
		}
		dying := effectstest.PushBattlefieldCreature(g, owner)
		diedAsGrant(t, g, dying, c.mod)
		diedAsSacrifice(t, g, owner, dying)
		if c.want != 1 || c.what == "experience counters" {
			effectstest.PassPriorityAroundTable(t, g)
		}
		if got := c.check(g, me, self); got != c.want {
			t.Errorf("%s, after a creature that had the type only on the battlefield died: %d %s, want %d", c.name, got, c.what, c.want)
		}
	}
}

// B.O.B.'s loyalty follows the Beebles you control, a creature that only an
// effect made a Beeble included.
func TestBobLosesLoyaltyWhenAGrantedBeebleDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bob := effectstest.PushCatalogPermanent(g, me.ID, "B.O.B. (Bevy of Beebles)", "Legendary Planeswalker — B.O.B.",
		"c33af24f-3371-4af9-af33-940078d3cef2", false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bob {
				g.Battlefield.Cards[i].Counters = map[string]int{game.CounterLoyalty: 4}
			}
		}
	})
	var last uuid.UUID
	for range 4 {
		last = effectstest.PushBattlefieldCreature(g, me.ID)
		diedAsGrant(t, g, last, game.AddSubtypesMod("Beeble"))
	}
	diedAsSacrifice(t, g, me.ID, last)
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := g.LookupCardForEffect(bob)
	if got := c.Counters[game.CounterLoyalty]; got != 3 {
		t.Errorf("loyalty %d after one of four Beebles died, want 3", got)
	}
}

// Dragon-Kami's Egg is a back face, so it is put onto the battlefield as one.
func TestDragonKamisEggSeesAGrantedDragonDie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	egg := effectstest.ImportToHand(effectstest.TransformRow("c3a46eb3-38d9-4f47-9b71-26c9ea7ef1ce",
		"The Dragon-Kami Reborn", "Enchantment — Saga", "{2}{G}",
		"Dragon-Kami's Egg", "Enchantment Creature — Egg", "0", "1", []string{"G"}), me)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == egg {
				me.Hand.Cards[i].SetFace(1)
			}
		}
		if _, err := g.PutFromHandOntoBattlefieldForEffect(egg, game.HandEntryOptions{}); err != nil {
			t.Fatal(err)
		}
	})
	dying := effectstest.PushBattlefieldCreature(g, me.ID)
	diedAsGrant(t, g, dying, game.AddSubtypesMod("Dragon"))
	diedAsSacrifice(t, g, me.ID, dying)
	g.RunStateChecksForTest()
	if effectstest.LatestTriggerPrompt(g, me.ID) == nil && effectstest.StackFullyEmpty(g) {
		t.Error("Dragon-Kami's Egg did not trigger after a creature that was a Dragon only on the battlefield died")
	}
}
