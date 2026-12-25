package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// activation_watch_attached_source_test.go — #7883: "whenever an ability of
// equipped creature is activated", and the same said of an enchanted permanent,
// when the ability's own cost took the permanent or the Equipment off the
// battlefield.

const (
	watchIllusionist = "1d1d78af-7982-419d-b9be-2bf4c149d97d"
	watchBattlemage  = "bd56225e-8c80-4328-9ca0-0fff4969573d"
	watchImprison    = "632de66b-2314-4299-847c-16a84bf9121f"
	watchPossession  = "5c641df8-97d7-484b-8d0e-790279fd6177"
	watchFain        = "31b990e3-9bad-4b0a-a9d5-f5b9ed2ad0b0"
	watchHarvester   = "419a8ab2-cff6-4811-a559-8791c9bb3d8e"
)

// Fain, the Broker's abilities, by index.
const (
	fainSacCreature = 0
	fainSacArtifact = 2
	fainMana        = 3
)

const fainArtifactType = "Legendary Artifact Creature — Human Warlock"

var watchBracers = []struct {
	name, oracle string
	pays         bool
}{
	{"Illusionist's Bracers", watchIllusionist, false},
	{"Battlemage's Bracers", watchBattlemage, true},
}

func TestBracersDontCopyAnAbilityWhoseCostEndedTheAttachment(t *testing.T) {
	for _, b := range watchBracers {
		for _, tc := range []struct {
			name, host, typeLine, oracle string
			mana                         []string
			index                        int
			// sacrifice is what pays "sacrifice a …": "host", "bracers" or none.
			sacrifice string
			target    bool
		}{
			{"creature sacrifices itself", "Moonglove Extract", "Artifact Creature — Test", watchExtract, nil, 0, "", true},
			{"creature taps and sacrifices itself", "Bloodtithe Harvester", "Creature — Vampire", watchHarvester, nil, 0, "", true},
			{"creature pays for sacrifice a creature", "Fain, the Broker", fainArtifactType, watchFain, nil, fainSacCreature, "host", true},
			{"Equipment is sacrificed", "Fain, the Broker", fainArtifactType, watchFain, nil, fainSacArtifact, "bracers", false},
			{"creature is exiled", "Brittle Effigy", "Artifact Creature — Test", watchEffigy, []string{"C", "C", "C", "C"}, 0, "", true},
			{"creature is returned to hand", "Shigeki, Jukai Visionary", "Legendary Creature — Snake Druid", watchShigeki, []string{"G", "C"}, 0, "", false},
		} {
			t.Run(b.name+"/"+tc.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				effectstest.AdvanceToMain(t, g)
				me := g.Seats[0]
				bracers := effectstest.SeedEquipment(g, me.ID, b.name, b.oracle)
				host := effectstest.B21Push(g, me.ID, tc.host, tc.typeLine, tc.oracle, 3, 3)
				effectstest.AttachForTest(t, g, bracers, host)
				effectstest.B06AddMana(me, tc.mana...)
				params := game.ActivateAbilityParams{}
				switch tc.sacrifice {
				case "host":
					params.SacrificeIDs = []uuid.UUID{host}
				case "bracers":
					params.SacrificeIDs = []uuid.UUID{bracers}
				}
				if tc.target {
					params.Targets = effectstest.CardRefs(effectstest.SeedBear(g, g.Seats[1].ID))
				}
				if err := g.ActivateCatalogAbility(me.ID, host, tc.index, params); err != nil {
					t.Fatalf("activate: %v", err)
				}
				if g.Battlefield.Contains(host) && g.Battlefield.Contains(bracers) {
					t.Fatal("the cost took neither off the battlefield, so this tests nothing")
				}
				if n := watchTriggers(g, bracers); n != 0 {
					t.Errorf("%d triggers, want none: the Bracers were no longer attached once the cost was paid", n)
				}
			})
		}
	}
}

func TestBracersStillCopyAnAbilityWithAnotherCostOnce(t *testing.T) {
	for _, b := range watchBracers {
		for _, tc := range []struct {
			name  string
			mana  []string
			index int
			// typeLine of the other permanent sacrificed; empty for none.
			fodder string
			target bool
		}{
			{"mana", []string{"C", "C", "C", "B"}, fainMana, "", false},
			{"tap and sacrifice another creature", nil, fainSacCreature, "Creature — Bear", true},
			{"tap and sacrifice another artifact", nil, fainSacArtifact, "Artifact", false},
		} {
			t.Run(b.name+"/"+tc.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				effectstest.AdvanceToMain(t, g)
				me := g.Seats[0]
				bracers := effectstest.SeedEquipment(g, me.ID, b.name, b.oracle)
				host := effectstest.B21Push(g, me.ID, "Fain, the Broker", fainArtifactType, watchFain, 3, 3)
				effectstest.AttachForTest(t, g, bracers, host)
				effectstest.B06AddMana(me, tc.mana...)
				params := game.ActivateAbilityParams{}
				if tc.fodder != "" {
					params.SacrificeIDs = []uuid.UUID{effectstest.B21Push(g, me.ID, "Fodder", tc.fodder, "", 1, 1)}
				}
				if tc.target {
					params.Targets = effectstest.CardRefs(effectstest.SeedBear(g, me.ID))
				}
				if err := g.ActivateCatalogAbility(me.ID, host, tc.index, params); err != nil {
					t.Fatalf("activate: %v", err)
				}
				if n := watchTriggers(g, bracers); n != 1 {
					t.Fatalf("%d triggers, want 1", n)
				}
				// Resolve the trigger alone, leaving the ability and its copy on the stack.
				for i := 0; i < 40 && effectstest.AcCopiesOnStack(g) == 0; i++ {
					if effectstest.HasPayUnlessFor(g, me.ID) {
						if !b.pays {
							t.Fatal("a free copy asked for a payment")
						}
						effectstest.B06AddMana(me, "C")
						effectstest.AnswerPayUnless(t, g, me.ID, true)
						continue
					}
					if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
						if err := g.ResolvePickTarget(pick.ID, me.ID, params.Targets[0]); err != nil {
							t.Fatalf("ResolvePickTarget: %v", err)
						}
						continue
					}
					if err := g.PassPriority(); err != nil {
						t.Fatalf("pass: %v", err)
					}
				}
				if n := effectstest.AcCopiesOnStack(g); n != 1 {
					t.Errorf("%d copies on the stack, want 1", n)
				}
			})
		}
	}
}

// Imprison and Artifact Possession follow the Bracers' ruling by analogy, by
// owner decision (#7883): neither Aura has a ruling of its own. An activation
// whose cost took the enchanted permanent off the battlefield triggers neither,
// and any other cost triggers each once, as before.
func TestAuraActivationWatchersIgnoreAHostItsOwnCostTook(t *testing.T) {
	const none, fodder, host = "", "fodder", "host"
	for _, tc := range []struct {
		watcher, oracle, name      string
		host, typeLine, hostOracle string
		mana                       []string
		index                      int
		sacrifice                  string
		target                     bool
		wantTriggers, wantLoss     int
	}{
		{"Imprison", watchImprison, "taps and sacrifices itself",
			"Bloodtithe Harvester", "Creature — Vampire", watchHarvester, nil, 0, none, true, 0, 0},
		{"Imprison", watchImprison, "pays for sacrifice a creature",
			"Fain, the Broker", fainArtifactType, watchFain, nil, fainSacCreature, host, true, 0, 0},
		{"Imprison", watchImprison, "taps and sacrifices another artifact",
			"Fain, the Broker", fainArtifactType, watchFain, nil, fainSacArtifact, fodder, false, 1, 0},

		{"Artifact Possession", watchPossession, "sacrifices itself",
			"Moonglove Extract", "Artifact", watchExtract, nil, 0, none, true, 0, 0},
		// {T} is in the cost: the tap triggers it, while still enchanted.
		{"Artifact Possession", watchPossession, "taps and sacrifices itself",
			"Wayfarer's Bauble", "Artifact", watchBauble, []string{"C", "C"}, 0, none, false, 1, 2},
		{"Artifact Possession", watchPossession, "taps and is exiled",
			"Brittle Effigy", "Artifact", watchEffigy, []string{"C", "C", "C", "C"}, 0, none, true, 1, 2},
		{"Artifact Possession", watchPossession, "pays mana only",
			"Fain, the Broker", fainArtifactType, watchFain, []string{"C", "C", "C", "B"}, fainMana, none, false, 1, 2},
		{"Artifact Possession", watchPossession, "taps and sacrifices another artifact",
			"Fain, the Broker", fainArtifactType, watchFain, nil, fainSacArtifact, fodder, false, 1, 2},
	} {
		t.Run(tc.watcher+"/"+tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[0], g.Seats[1]
			src, aura := watchEnchantedStolen(t, g, tc.watcher, tc.oracle, tc.host, tc.typeLine, tc.hostOracle)
			effectstest.B06AddMana(me, tc.mana...)
			params := game.ActivateAbilityParams{}
			switch tc.sacrifice {
			case host:
				params.SacrificeIDs = []uuid.UUID{src}
			case fodder:
				params.SacrificeIDs = []uuid.UUID{effectstest.B21Push(g, me.ID, "Fodder", "Artifact", "", 0, 0)}
			}
			if tc.target {
				params.Targets = effectstest.CardRefs(effectstest.SeedBear(g, opp.ID))
			}
			life, ownerLife := me.Life, g.Seats[2].Life
			if err := g.ActivateCatalogAbility(me.ID, src, tc.index, params); err != nil {
				t.Fatalf("activate: %v", err)
			}
			if n := watchTriggers(g, aura); n != tc.wantTriggers {
				t.Errorf("%d triggers, want %d", n, tc.wantTriggers)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if me.Life != life-tc.wantLoss {
				t.Errorf("the host's last controller has %d life, want %d", me.Life, life-tc.wantLoss)
			}
			if g.Seats[2].Life != ownerLife {
				t.Errorf("the host's owner lost %d life, want none", ownerLife-g.Seats[2].Life)
			}
		})
	}
}

// Artifact Possession counts mana abilities too, under the same rule.
func TestArtifactPossessionWatchesManaAbilitiesByTheSameRule(t *testing.T) {
	const oracle = "test-7883-mana-rock"
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: oracle,
		Name:     "Mana Rock",
		ManaAbilities: []effects.ManaAbility{
			{Cost: effects.ManaAbilityCost{Sacrifice: true}, Produced: "{C}", Label: "Sacrifice this artifact: Add {C}"},
			{Cost: effects.ManaAbilityCost{Life: 1}, Produced: "{C}", Label: "Pay 1 life: Add {C}"},
		},
	})
	for _, tc := range []struct {
		name               string
		index, want, spent int
	}{
		{"sacrifices itself", 0, 0, 0},
		{"pays life", 1, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[0]
			src, aura := watchEnchantedStolen(t, g, "Artifact Possession", watchPossession, "Mana Rock", "Artifact", oracle)
			life := me.Life
			if err := g.ActivateManaAbility(me.ID, src, tc.index, game.ManaAbilityParams{}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			if n := watchTriggers(g, aura); n != tc.want {
				t.Errorf("%d triggers, want %d", n, tc.want)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if want := life - tc.spent - 2*tc.want; me.Life != want {
				t.Errorf("life = %d, want %d", me.Life, want)
			}
		})
	}
}

// watchEnchantedStolen gives seat 0 control of a permanent seat 2 owns, with
// seat 1's Aura on it, so the last controller and the owner are told apart.
func watchEnchantedStolen(t *testing.T, g *game.Game, auraName, auraOracle, name, typeLine, oracle string) (host, aura uuid.UUID) {
	t.Helper()
	host = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: 3, Toughness: 3, Owner: g.Seats[2].ID, Controller: g.Seats[0].ID,
	})
	aura = effectstest.B21Push(g, g.Seats[1].ID, auraName, "Enchantment — Aura", auraOracle, 0, 0)
	effectstest.AttachForTest(t, g, aura, host)
	return host, aura
}
