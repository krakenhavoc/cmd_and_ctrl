package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9065: abilities that trigger once for damage dealt at one time, however
// many sources dealt it (CR 603.2c).

const (
	oneTriggerMalcolm  = "a66f8b44-0163-4456-b152-4acefab896a4"
	oneTriggerBreeches = "eb77f7dc-e9e4-44ef-8616-9f4e737e8ca5"
	oneTriggerXorn     = "11d8fab8-93af-4291-80bd-cf9436e99f4b"
	oneTriggerLukka    = "1ca97394-4e8c-4698-bea1-554f9b10927b"
)

// oneTriggerPirateRaid sends three Pirates at three opponents.
func oneTriggerPirateRaid(t *testing.T, g *game.Game) {
	t.Helper()
	me := g.Seats[0]
	var pirates []uuid.UUID
	for i := 0; i < 3; i++ {
		pirates = append(pirates, effectstest.B12Creature(g, me.ID, "Pirate", "Creature — Human Pirate", 1, 1))
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for i, p := range pirates {
		if err := g.DeclareAttacker(p, g.Seats[i+1].ID); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
}

// "Create a Treasure token for each opponent dealt damage" is one creation of
// three, so Xorn's "plus an additional Treasure" adds one.
func TestMalcolmMakesATreasureForEachOpponentInOneCreation(t *testing.T) {
	for _, tc := range []struct {
		name string
		xorn bool
		want int
	}{{"alone", false, 3}, {"with Xorn", true, 4}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			malcolm := effectstest.B12Push(g, me.ID, "Malcolm, Keen-Eyed Navigator", "Legendary Creature — Siren Pirate", oneTriggerMalcolm, 2, 2)
			if tc.xorn {
				effectstest.B12Push(g, me.ID, "Xorn", "Creature — Elemental", oneTriggerXorn, 3, 2)
			}
			oneTriggerPirateRaid(t, g)
			if n := effectstest.ValiantTriggersFrom(g, malcolm); n != 1 {
				t.Errorf("Malcolm triggered %d times, want 1", n)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if n := effectstest.CountBattlefieldNamed(g, me.ID, "Treasure"); n != tc.want {
				t.Errorf("%d Treasures, want %d", n, tc.want)
			}
		})
	}
}

// Two Pirates into one opponent are one opponent dealt damage, and a Pirate
// that died in the same combat still counted.
func TestMalcolmCountsOpponentsNotPirates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Malcolm, Keen-Eyed Navigator", "Legendary Creature — Siren Pirate", oneTriggerMalcolm, 2, 2)
	a := effectstest.B12Creature(g, me.ID, "Pirate", "Creature — Human Pirate", 1, 1)
	b := effectstest.B12Creature(g, me.ID, "Pirate", "Creature — Human Pirate", 1, 1)
	effectstest.AttackWith(t, g, g.Seats[1].ID, a, b)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(a) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Treasure"); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

func TestBreechesExilesFromEveryOpponentWithOneTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	breeches := effectstest.B12Push(g, me.ID, "Breeches, Brazen Plunderer", "Legendary Creature — Goblin Pirate", oneTriggerBreeches, 3, 3)
	var loot []uuid.UUID
	for _, p := range g.Seats[1:4] {
		loot = append(loot, effectstest.StackLibrary(p, "Loot", "Instant", "{U}"))
	}
	oneTriggerPirateRaid(t, g)
	if n := effectstest.ValiantTriggersFrom(g, breeches); n != 1 {
		t.Errorf("Breeches triggered %d times, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i, id := range loot {
		if p := effectstest.ExiledPermission(g, id); p.Player != me.ID || !p.AnyColor {
			t.Errorf("opponent %d's top card: %+v", i+1, p)
		}
	}
}

// Lukka's -7: each creature you control deals damage to each opponent, all at
// once. Each opponent is dealt noncombat damage one time, so there are three
// triggers whatever the number of creatures (Chandra's Spitfire's rulings).
func TestAnOpponentIsDealtNoncombatDamageOncePerOpponent(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, typeLine string
		power                  int
	}{
		{"Chandra's Spitfire", "5a0eb270-b142-45da-87a2-2f1c4e25db17", "Creature — Elemental", 1 + 9},
		{"Massacre Girl, Most Wanted", "81f35914-73bf-429f-ba20-32e23ac30159", "Legendary Creature — Human Assassin", 1 + 3},
		{"War Elemental", "07947d01-ebb1-46b7-9bdd-ea00e034805b", "Creature — Elemental", 1 + 15},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.ToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			watcher := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 1, 3)
			effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			lukka := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Lukka, Coppercoat Outcast", "Legendary Planeswalker — Lukka", oneTriggerLukka, 8)
			if err := g.ActivateCatalogAbility(me.ID, lukka, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
				t.Fatal(err)
			}
			most := 0
			for i := 0; i < 30 && (len(g.StackMeta) > 0 || len(g.PendingTriggers) > 0); i++ {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
				most = max(most, effectstest.ValiantTriggersFrom(g, watcher))
			}
			if most != 3 {
				t.Errorf("%d triggers for three opponents hit by three creatures at once, want 3", most)
			}
			c := effectstest.FindBattlefieldCardForTest(g, watcher)
			// The watcher deals its own 1, the Bears 2 each: 5 to each opponent.
			if c.CurrentPower() != tc.power {
				t.Errorf("power %d, want %d", c.CurrentPower(), tc.power)
			}
		})
	}
}

// "Whenever you're dealt damage" with two attackers connecting together is one
// trigger for the total.
func TestYoureDealtDamageByTwoAttackersIsOneTrigger(t *testing.T) {
	for _, tc := range []struct{ name, oracle, typeLine string }{
		{"Sun Droplet", "1820af5c-9cc2-4b77-b4ca-86084442f087", "Artifact"},
		{"Angelheart Vial", "efbc9b9c-2b8c-4121-b232-350c80f12a2a", "Artifact"},
		{"Darien, King of Kjeldor", "d05336cb-6157-47e7-942f-43becd67a5bf", "Legendary Creature — Human Soldier"},
		{"Lich", "5b7515f2-7a5a-4e2a-9784-6cbacd768172", "Enchantment"},
		{"Living Artifact", "4ff9af56-ac18-4966-9e48-183e1ca1c2d0", "Enchantment — Aura"},
		{"Blood Hound", "ace532a3-fa6e-479d-b169-1fb24c3d0f8c", "Creature — Dog"},
		{"Swarmborn Giant", "9d09697f-8c5c-4bf9-811f-2f847ee374f0", "Creature — Giant"},
		{"Contested Game Ball", "876c9620-216c-45dd-b8a6-b9e0cba63e3d", "Artifact"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			watcher := effectstest.B12Push(g, opp.ID, tc.name, tc.typeLine, tc.oracle, 6, 6)
			if tc.name == "Living Artifact" {
				rock := effectstest.B12Push(g, opp.ID, "Rock", "Artifact", "", 0, 0)
				effectstest.AttachForTest(t, g, watcher, rock)
			}
			a := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			b := effectstest.B12Creature(g, me.ID, "Giant", "Creature — Giant", 3, 3)
			effectstest.AttackWith(t, g, opp.ID, a, b)
			if n := effectstest.ValiantTriggersFrom(g, watcher); n != 1 {
				t.Errorf("%d triggers, want 1", n)
			}
			for _, item := range g.StackMeta {
				if item.SourceCardID == watcher && item.Trigger.Event.Amount != 5 {
					t.Errorf("the trigger reads %d damage, want 5", item.Trigger.Event.Amount)
				}
			}
			effectstest.PassPriorityAroundTable(t, g)
			c := effectstest.FindBattlefieldCardForTest(g, watcher)
			for name, kind := range map[string]string{"Sun Droplet": game.CounterCharge, "Living Artifact": "vitality"} {
				if name == tc.name && c.Counters[kind] != 5 {
					t.Errorf("%d %s counters, want 5", c.Counters[kind], kind)
				}
			}
		})
	}
}

// A painland's damage comes from a mana ability, outside any resolution: the
// trigger is on the stack before anyone can act on an empty one.
func TestAPainlandsDamageStillTriggersSunDroplet(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	droplet := effectstest.B12Push(g, me.ID, "Sun Droplet", "Artifact", "1820af5c-9cc2-4b77-b4ca-86084442f087", 0, 0)
	reef := effectstest.PushCatalogPermanent(g, me.ID, "Shivan Reef", "Land", "0fe16212-66c3-4e45-a641-7391e9b2e304", false)
	effectstest.AdvanceToMain(t, g)
	step, life := g.Turn.Step, me.Life
	if err := g.ActivateManaAbility(me.ID, reef, 1, game.ManaAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.RiderAnswerManaPicks(t, g, me.ID, "R")
	if me.Life != life-1 {
		t.Fatalf("life %d, want %d", me.Life, life-1)
	}
	for i := 0; i < len(g.Seats); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if n := effectstest.CountersOn(g, droplet, game.CounterCharge); n != 1 || g.Turn.Step != step {
		t.Errorf("%d charge counters in %s, want 1 in %s", n, g.Turn.Step, step)
	}
}
