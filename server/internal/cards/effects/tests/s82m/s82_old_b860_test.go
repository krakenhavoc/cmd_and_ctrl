package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b860_test.go — The Dark, batch 860 (Auras, #5638): each test plays the real catalog
// entry through the real engine paths.

const (
	b860Erosion  = "155ee24f-a458-4df4-86d5-5eb7396ebf45"
	b860Caves    = "3ab5c3a7-12e7-4394-a495-0bc7c310bf9c"
	b860Brainwsh = "5a81755f-bc44-47ac-8039-8847a5e37922"
	b860Shrine   = "5e35df8a-2404-4b3b-888a-25d663bd4383"
	b860Venom    = "ee55ca31-73f3-4e9d-8373-0a44009a25bd"
	b860Curse    = "f08ae501-8b96-40ee-aa7b-c25293ddfa88"
)

func TestS82OldB860CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		b860Erosion: "Erosion", b860Caves: "Goblin Caves", b860Brainwsh: "Brainwash",
		b860Shrine: "Goblin Shrine", b860Venom: "Venom", b860Curse: "Curse Artifact",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func b860Land(g *game.Game, owner uuid.UUID, typeLine string) uuid.UUID {
	return effectstest.BlbB1Push(g, owner, "Land", typeLine, "", 0, 0)
}

func TestS82OldB860ErosionDestroysTheLandUnlessOneManaOrOneLifeIsPaid(t *testing.T) {
	for _, tc := range []struct {
		name               string
		payMana, payLife   bool
		wantLand           bool
		wantLifeLost       int
		wantSecondQuestion bool
	}{
		{"pays {1}", true, false, true, 0, false},
		{"declines {1}, pays life", false, true, true, 1, true},
		{"pays nothing", false, false, false, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			land := b860Land(g, me.ID, "Basic Land — Forest")
			effectstest.AuraCast(t, g, "Erosion", b860Erosion, land)
			life := me.Life
			effectstest.WalkToUpkeepOfSeat0(t, g)
			if tc.payMana {
				effectstest.FloatForTest(g, me, "C")
			}
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerPayUnless(t, g, me.ID, tc.payMana)
			if tc.wantSecondQuestion {
				if !effectstest.HasPayUnlessFor(g, me.ID) {
					t.Fatal("no second question about 1 life")
				}
				effectstest.AnswerPayUnless(t, g, me.ID, tc.payLife)
			} else if effectstest.HasPayUnlessFor(g, me.ID) {
				t.Error("asked about life after {1} was paid")
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := g.Battlefield.Contains(land); got != tc.wantLand {
				t.Errorf("land on the battlefield = %v, want %v", got, tc.wantLand)
			}
			if me.Life != life-tc.wantLifeLost {
				t.Errorf("life %d, want %d", me.Life, life-tc.wantLifeLost)
			}
		})
	}
}

func TestS82OldB860GoblinCavesAndShrinePumpGoblinsOnlyOverABasicMountain(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		power, tough int
	}{{"Goblin Caves", b860Caves, 0, 2}, {"Goblin Shrine", b860Shrine, 1, 0}} {
		for _, mountain := range []bool{true, false} {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			typeLine := "Basic Land — Forest"
			if mountain {
				typeLine = "Basic Land — Mountain"
			}
			land := b860Land(g, me.ID, typeLine)
			goblin := effectstest.B12Creature(g, opp.ID, "Goblin", "Creature — Goblin", 1, 1)
			bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			effectstest.AuraCast(t, g, tc.name, tc.oracle, land)
			wantP, wantT := 1, 1
			if mountain {
				wantP, wantT = 1+tc.power, 1+tc.tough
			}
			if p, tough := effectstest.PtOf(t, g, goblin); p != wantP || tough != wantT {
				t.Errorf("%s over a Mountain=%v: the opposing Goblin is %d/%d, want %d/%d", tc.name, mountain, p, tough, wantP, wantT)
			}
			if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 2 {
				t.Errorf("%s: a Bear is %d/%d, want 2/2", tc.name, p, tough)
			}
		}
	}
}

func TestS82OldB860GoblinShrineDamagesEveryGoblinWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	land := b860Land(g, me.ID, "Basic Land — Mountain")
	small := effectstest.B12Creature(g, opp.ID, "Small Goblin", "Creature — Goblin", 1, 1)
	big := effectstest.B12Creature(g, me.ID, "Big Goblin", "Creature — Goblin", 2, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	aura := effectstest.AuraCast(t, g, "Goblin Shrine", b860Shrine, land)
	effectstest.LeaveBattlefield(t, g, me.ID, aura)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Settle(t, g)
	if g.Battlefield.Contains(small) {
		t.Error("the 1/1 Goblin survived 1 damage")
	}
	if !g.Battlefield.Contains(big) || !g.Battlefield.Contains(bear) {
		t.Error("a Goblin with toughness 3 or a non-Goblin was destroyed")
	}
}

func TestS82OldB860BrainwashTaxesTheEnchantedCreaturesAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tax := effectstest.B12Creature(g, me.ID, "Taxed", "Creature — Bear", 2, 2)
	free := effectstest.B12Creature(g, me.ID, "Free", "Creature — Bear", 2, 2)
	effectstest.AuraCast(t, g, "Brainwash", b860Brainwsh, tax)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if p := g.PriceAttackDeclaration([]game.AttackDeclaration{{Attacker: tax, Target: opp.ID}}); p.Total.Generic != 3 {
		t.Errorf("attacking with the enchanted creature costs %d, want 3", p.Total.Generic)
	}
	if p := g.PriceAttackDeclaration([]game.AttackDeclaration{{Attacker: free, Target: opp.ID}}); !p.IsFree() {
		t.Errorf("attacking with another creature costs %+v, want nothing", p.Total)
	}
	if err := g.DeclareAttacker(tax, opp.ID); !errors.Is(err, game.ErrAttackTaxUnpaid) {
		t.Fatalf("attacking with no mana: %v, want ErrAttackTaxUnpaid", err)
	}
	effectstest.FillPool(me, 3)
	if err := g.DeclareAttacker(tax, opp.ID); err != nil {
		t.Fatalf("attacking with {3}: %v", err)
	}
}

func TestS82OldB860VenomDestroysTheNonWallItBlocksOrIsBlockedBy(t *testing.T) {
	for _, wall := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 1, 9)
		typeLine := "Creature — Ogre"
		if wall {
			typeLine = "Creature — Wall"
		}
		blocker := effectstest.B12Creature(g, opp.ID, "Blocker", typeLine, 0, 9)
		effectstest.AuraCast(t, g, "Venom", b860Venom, host)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := g.DeclareAttacker(host, opp.ID); err != nil {
			t.Fatal(err)
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		if err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: blocker, Attacker: host}}); err != nil {
			t.Fatal(err)
		}
		effectstest.LockInBlocks(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(blocker) {
			t.Fatalf("wall=%v: the blocker died before the end of combat", wall)
		}
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(blocker) == !wall {
			t.Errorf("wall=%v: the blocker is on the battlefield = %v", wall, g.Battlefield.Contains(blocker))
		}
		if !g.Battlefield.Contains(host) {
			t.Errorf("wall=%v: the enchanted creature was destroyed", wall)
		}
	}
}

func TestS82OldB860VenomAlsoFiresWhenTheEnchantedCreatureBlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 1, 9)
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 1, 9)
	effectstest.AuraCast(t, g, "Venom", b860Venom, host)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: host, Attacker: attacker}}); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(attacker) {
		t.Error("the creature blocked by the enchanted one was not destroyed")
	}
}

func TestS82OldB860CurseArtifactDamagesUnlessTheArtifactIsSacrificed(t *testing.T) {
	for _, sacrifice := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		rock := effectstest.BlbB1Push(g, me.ID, "Rock", "Artifact", "", 0, 0)
		effectstest.AuraCast(t, g, "Curse Artifact", b860Curse, rock)
		life := me.Life
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
		if c == nil {
			t.Fatal("no choice was offered")
		}
		idx := 0
		if sacrifice {
			idx = 1
		}
		if err := g.ResolveOptionPick(c.ID, me.ID, idx); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(rock) == sacrifice {
			t.Errorf("sacrifice=%v: the artifact is on the battlefield = %v", sacrifice, g.Battlefield.Contains(rock))
		}
		want := life - 2
		if sacrifice {
			want = life
		}
		if me.Life != want {
			t.Errorf("sacrifice=%v: life %d, want %d", sacrifice, me.Life, want)
		}
	}
}
