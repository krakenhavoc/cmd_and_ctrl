package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// activation_watch_sacrificed_source_test.go — #7665: "whenever … activates
// an ability of a …" sees a source its own cost took off the battlefield,
// and nothing activated from another zone.

const (
	watchWilds     = "a75445d3-1303-4bb5-89ad-26ea93fecd48"
	watchBauble    = "31f15274-301b-47c5-ba19-0ced04520878"
	watchEffigy    = "34909cf0-780d-4bc7-9926-9f7625b8f200"
	watchShigeki   = "cbad3570-5417-42e6-b3ef-f42194098314"
	watchElder     = "e3afc704-220f-498f-9eaa-0821b17dc24c"
	watchWraith    = "bd7867f4-4f58-49c2-9c24-a124dfdb506d"
	watchSkeleton  = "9dbc3530-b278-4c8d-b2cc-a09dfac9d5e5"
	watchSpirit    = "44e0ffa3-8915-4c1f-8f1a-4aeea1365f07"
	watchHarsh     = "168336e2-d795-4b75-bf21-ce128b0dd7b0"
	watchImmolate  = "cf681c9e-a644-44c7-b744-34faafc67d50"
	watchArmasaur  = "48e8ae59-a234-498e-9dae-bac8d1424ea5"
	watchWizened   = "6eb5193b-5ef0-4261-acdc-958e161c8118"
	watchAvalanche = "4eb1414c-ba12-4bae-b410-79d51925d6fa"
	watchCrackdown = "bccbd5ae-4e3f-43ee-a51b-d0ec2c645238"
	watchElrond    = "3f4d6f91-95ad-4687-8899-5a21a0abb49e"
	watchWind      = "cbd2d38b-6402-44b7-ba27-d854268e31d0"
	watchLeech     = "877d42be-f74d-4521-87b7-bb59824d0acc"
	watchExtract   = "ac2711b7-318d-478a-b69c-d44baff46f2d"
	watchShaman    = "8593e899-8e6f-4d40-96ab-98788b3d9486"
)

// watchTriggers counts the watcher's triggers still waiting: on the stack,
// queued for it, or asking a "you may" as they would go there.
func watchTriggers(g *game.Game, watcher uuid.UUID) int {
	n := 0
	for _, it := range g.StackMeta {
		if it != nil && it.SourceCardID == watcher {
			n++
		}
	}
	for _, it := range g.PendingTriggers {
		if it.SourceCardID == watcher {
			n++
		}
	}
	for _, pc := range g.PendingChoices {
		if pc.Source == watcher {
			n++
		}
	}
	return n
}

func watchTreasure(g *game.Game, owner uuid.UUID) uuid.UUID {
	c := effects.TreasureToken()
	c.InstanceID, c.Owner, c.Controller = uuid.New(), owner, owner
	return effectstest.PushBattlefieldCardWithTimestamp(g, c)
}

func watchActivate(t *testing.T, g *game.Game, p *game.Player, src uuid.UUID, targets ...game.TargetRef) {
	t.Helper()
	if err := g.ActivateCatalogAbility(p.ID, src, 0, game.ActivateAbilityParams{Targets: targets}); err != nil {
		t.Fatalf("activate: %v", err)
	}
}

// watchCastRedInstant makes the auto-tapper find {R} for p.
func watchCastRedInstant(g *game.Game, p *game.Player) error {
	spell := effectstest.HandSpell(p, "Red Instant", "Instant", "{R}")
	return g.CastSpell(p.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true})
}

func TestActivationWatchersSeeASourceThatPaidForItsOwnAbility(t *testing.T) {
	for _, tc := range []struct {
		watcher, oracle          string
		source, typeLine, srcOID string
		mana                     []string
		mine, target             bool
		loss                     int
	}{
		// No source clause: it triggered before #7665 too.
		{"Burning-Tree Shaman", watchShaman, "Evolving Wilds", "Land", watchWilds, nil, false, false, 1},
		{"Harsh Mentor", watchHarsh, "Evolving Wilds", "Land", watchWilds, nil, false, false, 2},
		{"Immolation Shaman", watchImmolate, "Evolving Wilds", "Land", watchWilds, nil, false, false, 1},
		{"Runic Armasaur", watchArmasaur, "Evolving Wilds", "Land", watchWilds, nil, false, false, 0},
		{"Wizened Mentor", watchWizened, "Evolving Wilds", "Land", watchWilds, nil, false, false, 0},
		{"Avalanche of Sector 7", watchAvalanche, "Wayfarer's Bauble", "Artifact", watchBauble, []string{"C", "C"}, false, false, 1},
		{"Crackdown Construct", watchCrackdown, "Wayfarer's Bauble", "Artifact", watchBauble, []string{"C", "C"}, true, false, 0},
		// Exiled to its own cost, and returned to hand.
		{"Harsh Mentor", watchHarsh, "Brittle Effigy", "Artifact", watchEffigy, []string{"C", "C", "C", "C"}, false, true, 2},
		{"Harsh Mentor", watchHarsh, "Shigeki, Jukai Visionary", "Legendary Creature — Snake Druid", watchShigeki, []string{"G", "C"}, false, false, 2},
	} {
		t.Run(tc.watcher+" sees "+tc.source, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, activator := g.Seats[0], g.Seats[1]
			if tc.mine {
				activator = me
			}
			watcher := effectstest.B21Push(g, me.ID, tc.watcher, "Creature — Test", tc.oracle, 2, 2)
			src := effectstest.B21Push(g, activator.ID, tc.source, tc.typeLine, tc.srcOID, 0, 1)
			effectstest.B06AddMana(activator, tc.mana...)
			var targets []game.TargetRef
			if tc.target {
				targets = effectstest.CardRefs(effectstest.SeedBear(g, me.ID))
			}
			life := activator.Life
			watchActivate(t, g, activator, src, targets...)
			if g.Battlefield.Contains(src) {
				t.Fatalf("%s is still on the battlefield, so this tests nothing", tc.source)
			}
			if n := watchTriggers(g, watcher); n != 1 {
				t.Errorf("%d triggers, want 1", n)
			}
			if tc.loss > 0 {
				effectstest.PassPriorityAroundTable(t, g)
				if activator.Life != life-tc.loss {
					t.Errorf("activator's life = %d, want %d", activator.Life, life-tc.loss)
				}
			}
		})
	}
}

// A Treasure cracked by hand and one the auto-tapper spends are one kind of
// activation: Avalanche counts both, and "isn't a mana ability" neither.
func TestActivationWatchersOnACrackedTreasure(t *testing.T) {
	for name, crack := range map[string]func(*testing.T, *game.Game, *game.Player, uuid.UUID) error{
		"clicked": func(_ *testing.T, g *game.Game, p *game.Player, id uuid.UUID) error {
			return g.ActivateManaAbility(p.ID, id, 0, game.ManaAbilityParams{Colors: []string{"R"}})
		},
		"auto-tapped": func(_ *testing.T, g *game.Game, p *game.Player, _ uuid.UUID) error {
			return watchCastRedInstant(g, p)
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, them := g.Seats[1], g.Seats[0]
			avalanche := effectstest.B21Push(g, me.ID, "Avalanche of Sector 7", "Creature — Test", watchAvalanche, 2, 3)
			var silent []uuid.UUID
			for card, oracle := range map[string]string{
				"Harsh Mentor": watchHarsh, "Immolation Shaman": watchImmolate,
				"Runic Armasaur": watchArmasaur, "Wizened Mentor": watchWizened,
			} {
				silent = append(silent, effectstest.B21Push(g, me.ID, card, "Creature — Test", oracle, 2, 2))
			}
			silent = append(silent, effectstest.B21Push(g, them.ID, "Crackdown Construct", "Creature — Test", watchCrackdown, 2, 2))
			treasure := watchTreasure(g, them.ID)
			if err := crack(t, g, them, treasure); err != nil {
				t.Fatalf("crack the Treasure: %v", err)
			}
			if g.Battlefield.Contains(treasure) {
				t.Fatal("the Treasure was not spent")
			}
			if n := watchTriggers(g, avalanche); n != 1 {
				t.Errorf("Avalanche: %d triggers, want 1", n)
			}
			for _, id := range silent {
				c, _ := g.LookupCardForEffect(id)
				if n := watchTriggers(g, id); n != 0 {
					t.Errorf("%s: %d triggers for a mana ability, want 0", c.Name, n)
				}
			}
		})
	}
}

// An ability activated from a hand or a graveyard is not a permanent's, even
// when the same card died earlier this turn and left a record behind.
func TestActivationWatchersIgnoreOtherZones(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		hand         bool
		activate     func(*testing.T, *game.Game, *game.Player, uuid.UUID)
	}{
		{"Street Wraith", watchWraith, true, func(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) {
			watchActivate(t, g, p, id)
		}},
		{"Reassembling Skeleton", watchSkeleton, false, func(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) {
			effectstest.B06AddMana(p, "B", "C")
			watchActivate(t, g, p, id)
		}},
		{"Simian Spirit Guide", watchSpirit, true, func(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) {
			if err := g.ActivateManaAbility(p.ID, id, 0, game.ManaAbilityParams{}); err != nil {
				t.Fatalf("exile the Guide for mana: %v", err)
			}
		}},
		{"Simian Spirit Guide, auto-tapped", watchSpirit, true, func(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) {
			if err := watchCastRedInstant(g, p); err != nil {
				t.Fatalf("cast off the Guide: %v", err)
			}
			if p.Hand.Contains(id) {
				t.Fatal("the auto-tapper did not spend the Guide")
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, them := g.Seats[1], g.Seats[0]
			src := effectstest.B21Push(g, them.ID, tc.name, "Creature — Test", tc.oracle, 1, 1)
			effectstest.PassPriorityAroundTable(t, g)
			var err error
			g.WithWriteLock(func() {
				if tc.hand {
					err = g.BounceToHandForEffect(src)
				} else {
					err = g.DestroyPermanentForEffect(src)
				}
			})
			if err != nil {
				t.Fatalf("remove %s: %v", tc.name, err)
			}
			// Elrond counts mana abilities too, so he is what a Guide could fool.
			watchers := []uuid.UUID{
				effectstest.B21Push(g, me.ID, "Harsh Mentor", "Creature — Test", watchHarsh, 2, 2),
				effectstest.B21Push(g, me.ID, "Wizened Mentor", "Creature — Test", watchWizened, 2, 2),
				effectstest.B21Push(g, them.ID, "Elrond, Moon-Reader", "Creature — Test", watchElrond, 3, 3),
			}
			tc.activate(t, g, them, src)
			for _, id := range watchers {
				if n := watchTriggers(g, id); n != 0 {
					c, _ := g.LookupCardForEffect(id)
					t.Errorf("%s: %d triggers, want 0", c.Name, n)
				}
			}
		})
	}
}

// Your own fetchland is not "an opponent".
func TestActivationWatchersIgnoreTheirOwnControllersFetch(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	mentor := effectstest.B21Push(g, me.ID, "Harsh Mentor", "Creature — Test", watchHarsh, 2, 2)
	watchActivate(t, g, me, effectstest.B21Push(g, me.ID, "Evolving Wilds", "Land", watchWilds, 0, 0))
	if n := watchTriggers(g, mentor); n != 0 {
		t.Errorf("%d triggers for its controller's own activation, want 0", n)
	}
}

// Two watchers of one activation each answer once, and a source that died,
// came back and died again this turn is a new object that answers once more.
func TestActivationWatchersCountEachObjectOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, them := g.Seats[0], g.Seats[1]
	first := effectstest.B21Push(g, me.ID, "Harsh Mentor", "Creature — Test", watchHarsh, 2, 2)
	second := effectstest.B21Push(g, g.Seats[2].ID, "Harsh Mentor", "Creature — Test", watchHarsh, 2, 2)
	elder := effectstest.B21Push(g, them.ID, "Sakura-Tribe Elder", "Creature — Snake Shaman", watchElder, 1, 1)

	for round := 1; round <= 2; round++ {
		watchActivate(t, g, them, elder)
		for _, id := range []uuid.UUID{first, second} {
			if n := watchTriggers(g, id); n != 1 {
				t.Errorf("round %d: %d triggers, want 1 each", round, n)
			}
		}
		life := them.Life
		for i := 0; i < 8 && them.Life > life-4; i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("round %d: pass: %v", round, err)
			}
		}
		if them.Life != life-4 {
			t.Errorf("round %d: life = %d, want %d", round, them.Life, life-4)
		}
		if round == 1 {
			var err error
			g.WithWriteLock(func() { err = g.ReturnFromGraveyardForEffect(elder, game.ZoneBattlefield) })
			if err != nil {
				t.Fatalf("return the Elder: %v", err)
			}
		}
	}
}

// Haunting Wind and Powerleech watch an artifact becoming tapped and an
// ability of one without {T}. A sacrificed artifact answers the second half
// once, and a cost with {T} only ever answers the first.
func TestArtifactAbilityWatchersCountASacrificedArtifactOnce(t *testing.T) {
	for _, w := range []struct {
		name, oracle        string
		activator, watching int // life change
	}{
		{"Haunting Wind", watchWind, -1, 0},
		{"Powerleech", watchLeech, 0, 1},
	} {
		for _, src := range []struct {
			name, oracle string
			target       bool
		}{
			{"Moonglove Extract", watchExtract, true}, // no {T}
			{"Wayfarer's Bauble", watchBauble, false}, // {T}: the tap alone
			{"Treasure", "", false},                   // {T}, a mana ability
		} {
			t.Run(w.name+" sees "+src.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				effectstest.AdvanceToMain(t, g)
				me, them, third := g.Seats[0], g.Seats[1], g.Seats[2]
				watcher := effectstest.B21Push(g, them.ID, w.name, "Enchantment", w.oracle, 0, 0)
				mine, theirs := me.Life, them.Life
				var id uuid.UUID
				if src.name == "Treasure" {
					id = watchTreasure(g, me.ID)
					if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{Colors: []string{"R"}}); err != nil {
						t.Fatalf("crack the Treasure: %v", err)
					}
				} else {
					id = effectstest.B21Push(g, me.ID, src.name, "Artifact", src.oracle, 0, 0)
					effectstest.B06AddMana(me, "C", "C")
					var targets []game.TargetRef
					if src.target {
						targets = effectstest.PlayerRefs(third.ID)
					}
					watchActivate(t, g, me, id, targets...)
				}
				if g.Battlefield.Contains(id) {
					t.Fatalf("%s was not sacrificed", src.name)
				}
				if n := watchTriggers(g, watcher); n != 1 {
					t.Errorf("%d triggers, want 1", n)
				}
				effectstest.PassPriorityAroundTable(t, g)
				if got := me.Life - mine; got != w.activator {
					t.Errorf("the artifact's controller's life changed by %d, want %d", got, w.activator)
				}
				if got := them.Life - theirs; got != w.watching {
					t.Errorf("the watcher's controller's life changed by %d, want %d", got, w.watching)
				}
			})
		}
	}
}

// "That artifact's controller" is who controlled it as it last existed, not
// its owner, whose graveyard it is in by then.
func TestHauntingWindHitsTheLastControllerOfASacrificedArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, them, owner := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.B21Push(g, them.ID, "Haunting Wind", "Enchantment", watchWind, 0, 0)
	extract := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Moonglove Extract", TypeLine: "Artifact", OracleID: watchExtract,
		Owner: owner.ID, Controller: me.ID,
	})
	mine, owners := me.Life, owner.Life
	watchActivate(t, g, me, extract, effectstest.PlayerRefs(them.ID)...)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != mine-1 || owner.Life != owners {
		t.Errorf("controller %d->%d, owner %d->%d, want only the controller down 1", mine, me.Life, owners, owner.Life)
	}
}

// "An ability of a creature" has no mana exclusion, so an Eldrazi Spawn
// sacrificed for its own mana draws Elrond's card.
func TestElrondDrawsForAnEldraziSpawnSacrificedForMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	effectstest.B21Push(g, me.ID, "Elrond, Moon-Reader", "Creature — Elf Noble", watchElrond, 3, 3)
	spawn := effects.EldraziSpawnToken()
	spawn.InstanceID, spawn.Owner, spawn.Controller = uuid.New(), me.ID, me.ID
	id := effectstest.PushBattlefieldCardWithTimestamp(g, spawn)
	hand := me.Hand.Size()
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("sacrifice the Spawn: %v", err)
	}
	if g.Battlefield.Contains(id) {
		t.Fatal("the Spawn was not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d cards, want 1", got)
	}
}
