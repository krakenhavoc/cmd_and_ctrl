package testsex

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9535: Dread Defiler, Corpse Explosion, Corpse Lunge, scavenge and Effluence
// Devourer's Ooze ability use the exiled card's power as it last existed in the graveyard, before their cost exiled
// it. Lhurgoyf counts itself there, so it is 1 smaller once it is in exile.

// exiledPowerTable is my turn's main phase with Lhurgoyf and one other
// creature card in my graveyard and one in the opponent's: Lhurgoyf is a 3/4.
func exiledPowerTable(t *testing.T) (g *game.Game, me, opp *game.Player, goyf uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.E7Main(t, g)
	opp.Life = 100
	goyf = uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: goyf, Name: "Lhurgoyf", TypeLine: "Creature — Lhurgoyf", ManaCost: "{2}{G}{G}",
		OracleID: "0fe76004-b2f4-4b11-abce-75fd76f68b4d", VariableToughness: true, Owner: me.ID, Controller: me.ID})
	effectstest.PushGraveyardPermanent(me, "My Bear", "Creature — Bear", "{1}{G}")
	effectstest.PushGraveyardPermanent(opp, "Their Bear", "Creature — Bear", "{1}{G}")
	return g, me, opp, goyf
}

// exiledPowerCase announces one of the three cards, exiling `fuel`, and
// returns what it did once it has resolved.
type exiledPowerCase struct {
	name string
	// announce returns the stack item's ID and the damage or life loss read.
	announce func(t *testing.T, g *game.Game, me, opp *game.Player, fuel uuid.UUID) func(*game.Game) int
}

func exiledPowerCases() []exiledPowerCase {
	marked := func(t *testing.T, victim uuid.UUID) func(*game.Game) int {
		return func(g *game.Game) int { return effectstest.DamageOn(t, g, victim) }
	}
	return []exiledPowerCase{
		{"Dread Defiler", func(t *testing.T, g *game.Game, me, opp *game.Player, fuel uuid.UUID) func(*game.Game) int {
			dd := effectstest.B12Push(g, me.ID, "Dread Defiler", "Creature — Eldrazi", "ebdd0027-3340-459e-a598-dd416e76744f", 6, 8)
			for range 4 {
				effectstest.FloatMana(t, g, me, "{C}")
			}
			effectstest.S82Activate(t, g, me.ID, dd, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID), ExileIDs: []uuid.UUID{fuel}})
			return func(g *game.Game) int { return 100 - g.Seats[1].Life }
		}},
		{"Corpse Explosion", func(t *testing.T, g *game.Game, _, opp *game.Player, fuel uuid.UUID) func(*game.Game) int {
			victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 1, 50)
			effectstest.PaCast(t, g, "Corpse Explosion", "Sorcery", "{1}{B}{R}", "ab715312-0103-4681-b559-520026abd350",
				game.CastSpellParams{ExileIDs: []uuid.UUID{fuel}})
			return marked(t, victim)
		}},
		{"Corpse Lunge", func(t *testing.T, g *game.Game, _, opp *game.Player, fuel uuid.UUID) func(*game.Game) int {
			victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 1, 50)
			effectstest.PaCast(t, g, "Corpse Lunge", "Instant", "{2}{B}", "1392cfbc-ea8a-4eb3-8680-ddd12a3bbb6d",
				game.CastSpellParams{Targets: effectstest.CardTarget(victim), ExileIDs: []uuid.UUID{fuel}})
			return marked(t, victim)
		}},
		// Varolz's 2013-04-15 ruling: the counters are "based on the card's
		// power as it last existed in the graveyard".
		{"scavenge", func(t *testing.T, g *game.Game, me, _ *game.Player, fuel uuid.UUID) func(*game.Game) int {
			effectstest.B12Push(g, me.ID, "Varolz, the Scar-Striped", "Legendary Creature — Troll Warrior", "b6b83b88-0660-4227-895e-78ac43d01b66", 2, 2)
			target := effectstest.B12Creature(g, me.ID, "Target", "Creature — Elf", 1, 1)
			effectstest.B06AddMana(me, "G", "G", "C", "C")
			if err := g.ActivateCatalogAbility(me.ID, fuel, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(target)}); err != nil {
				t.Fatalf("scavenge: %v", err)
			}
			return func(g *game.Game) int { return effectstest.CounterCount(g, target, game.CounterPlusOne) }
		}},
		{"Effluence Devourer's Ooze", func(t *testing.T, g *game.Game, me, _ *game.Player, fuel uuid.UUID) func(*game.Game) int {
			effectstest.PushCatalogPermanent(g, me.ID, "Effluence Devourer", "Creature — Crocodile", "2a097ff7-6ae3-4773-8bbc-7c827075d92e", false)
			g.WithWriteLock(func() {
				ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: me.ID})
				if err := effects.PerpetuallyModifyCard(ctx, fuel, game.GrantAbilitiesMod("effluence-devourer/ooze-from-graveyard")); err != nil {
					t.Fatalf("grant: %v", err)
				}
			})
			effectstest.B06AddMana(me, "C", "C")
			if err := g.ActivateCatalogAbility(me.ID, fuel, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			return func(g *game.Game) int {
				for _, c := range g.Battlefield.Cards {
					if c.Name == "Ooze" {
						return c.Power
					}
				}
				return 0
			}
		}},
	}
}

func TestTheExiledCardsPowerIsItsPowerInTheGraveyard(t *testing.T) {
	for _, tc := range exiledPowerCases() {
		selfExile := tc.name == "scavenge" || tc.name == "Effluence Devourer's Ooze"
		check := func(t *testing.T, got, want int) {
			t.Helper()
			if got != want {
				t.Errorf("%s used %d as the exiled Lhurgoyf's power, want %d", tc.name, got, want)
			}
		}
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp, goyf := exiledPowerTable(t)
			result := tc.announce(t, g, me, opp, goyf)
			effectstest.PassPriorityAroundTable(t, g)
			check(t, result(g), 3)
		})
		t.Run(tc.name+", a graveyard changed in response", func(t *testing.T) {
			g, me, opp, goyf := exiledPowerTable(t)
			result := tc.announce(t, g, me, opp, goyf)
			for range 4 {
				effectstest.PushGraveyardPermanent(opp, "Late Bear", "Creature — Bear", "{1}{G}")
			}
			effectstest.PassPriorityAroundTable(t, g)
			check(t, result(g), 3)
		})
		t.Run(tc.name+", after a save and restore", func(t *testing.T) {
			g, me, opp, goyf := exiledPowerTable(t)
			result := tc.announce(t, g, me, opp, goyf)
			restored := effectstest.RestoreThroughJSON(t, g)
			effectstest.PassPriorityAroundTable(t, restored)
			check(t, result(restored), 3)
		})
		// A game saved before the power was recorded has only the card's ID,
		// and reads the card where it is, as it did then.
		t.Run(tc.name+", from an older save", func(t *testing.T) {
			g, me, opp, goyf := exiledPowerTable(t)
			result := tc.announce(t, g, me, opp, goyf)
			restored, err := effectstest.DecodeRestorePoint(t, withoutExiledPowers(t, g)).RestoreStrict()
			if err != nil {
				t.Fatalf("RestoreStrict: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, restored)
			check(t, result(restored), 2)
		})
		if selfExile {
			continue // under Yixlid Jailer the card has no ability to activate
		}
		// Yixlid Jailer's 2021-03-19 ruling: a * defined by an ability of a
		// card in a graveyard is 0 while it has no abilities.
		t.Run(tc.name+", with Yixlid Jailer", func(t *testing.T) {
			g, me, opp, goyf := exiledPowerTable(t)
			effectstest.B12Push(g, opp.ID, "Yixlid Jailer", "Creature — Zombie Wizard", "1f55303e-1369-4e42-9ed4-36609887c7c1", 2, 60)
			result := tc.announce(t, g, me, opp, goyf)
			effectstest.PassPriorityAroundTable(t, g)
			check(t, result(g), 0)
		})
	}
}

// CR 707.10: a copy uses the objects used to pay the original's costs, so it
// deals the original's damage too.
func TestACopyOfCorpseLungeUsesTheSamePower(t *testing.T) {
	g, me, opp, goyf := exiledPowerTable(t)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 1, 50)
	lunge := effectstest.PaCast(t, g, "Corpse Lunge", "Instant", "{2}{B}", "1392cfbc-ea8a-4eb3-8680-ddd12a3bbb6d",
		game.CastSpellParams{Targets: effectstest.CardTarget(victim), ExileIDs: []uuid.UUID{goyf}})
	var err error
	g.WithWriteLock(func() { err = g.CopySpellForEffect(lunge, me.ID, false, nil) })
	if err != nil {
		t.Fatalf("CopySpellForEffect: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageOn(t, g, victim); got != 6 {
		t.Errorf("Corpse Lunge and its copy dealt %d, want 3 each", got)
	}
}

// withoutExiledPowers is the game's save as it was written before the
// paid-cost record had the exiled cards' power.
func withoutExiledPowers(t *testing.T, g *game.Game) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(effectstest.MustMarshal(t, g.CaptureSnapshot()), &doc); err != nil {
		t.Fatal(err)
	}
	for _, it := range doc["stackMeta"].([]any) {
		paid := it.(map[string]any)["paid"].(map[string]any)
		if paid["exiledPowers"] == nil {
			t.Fatal("the save does not record the exiled card's power")
		}
		delete(paid, "exiledPowers")
	}
	return effectstest.MustMarshal(t, doc)
}
