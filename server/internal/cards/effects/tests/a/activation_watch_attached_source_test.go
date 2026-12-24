package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// activation_watch_attached_source_test.go — #7883: "whenever an ability of
// equipped creature is activated" when the ability's own cost took the
// creature or the Equipment off the battlefield.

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

// Imprison and Artifact Possession watch an Aura's host, and no ruling says
// whether a host sacrificed to its own ability still counts. These pin what
// the two cards do, so a change to the Bracers' rule doesn't move them.
func TestAuraActivationWatchersSeeAHostSacrificedToItsOwnAbility(t *testing.T) {
	for _, tc := range []struct {
		watcher, oracle, host, typeLine, hostOracle string
		mana                                        []string
		target                                      bool
		loss                                        int
	}{
		{"Imprison", watchImprison, "Bloodtithe Harvester", "Creature — Vampire", watchHarvester, nil, true, 0},
		{"Artifact Possession", watchPossession, "Moonglove Extract", "Artifact", watchExtract, nil, true, 2},
		// {T} is in the cost, so the tap is what triggers, once.
		{"Artifact Possession", watchPossession, "Wayfarer's Bauble", "Artifact", watchBauble, []string{"C", "C"}, false, 2},
	} {
		t.Run(tc.watcher+" on "+tc.host, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[0], g.Seats[1]
			host := effectstest.B21Push(g, me.ID, tc.host, tc.typeLine, tc.hostOracle, 3, 3)
			aura := effectstest.B21Push(g, opp.ID, tc.watcher, "Enchantment — Aura", tc.oracle, 0, 0)
			effectstest.AttachForTest(t, g, aura, host)
			effectstest.B06AddMana(me, tc.mana...)
			var targets []game.TargetRef
			if tc.target {
				targets = effectstest.CardRefs(effectstest.SeedBear(g, opp.ID))
			}
			life := me.Life
			watchActivate(t, g, me, host, targets...)
			if g.Battlefield.Contains(host) {
				t.Fatalf("%s is still on the battlefield, so this tests nothing", tc.host)
			}
			if n := watchTriggers(g, aura); n != 1 {
				t.Errorf("%d triggers, want 1", n)
			}
			if tc.loss > 0 {
				effectstest.PassPriorityAroundTable(t, g)
				if me.Life != life-tc.loss {
					t.Errorf("life = %d, want %d", me.Life, life-tc.loss)
				}
			}
		})
	}
}
