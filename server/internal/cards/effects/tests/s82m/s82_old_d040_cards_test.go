package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// s82_old_d040_cards_test.go — Onslaught, gap batch d040 (#5610, S82). Every
// test plays the real catalog entry through the engine.

const (
	d040ConvalescentCare = "162407d9-3e3c-440f-a7a9-22936d99fc8a"
	d040CrownAscension   = "32ddb0a3-2848-4939-87ad-ebcc5547fd60"
	d040CrownAwe         = "602d0d09-00c6-4073-80ec-2ad33aef1a97"
	d040CrownFury        = "8ce4a4c0-3350-43ef-95d9-2b2f76ca61d9"
	d040CrownSuspicion   = "6586f8d1-196d-42a4-816f-629d432ece2f"
	d040CrownVigor       = "0b5f94be-7e56-44ee-9af2-d664d9f91193"
	d040CustodyBattle    = "9a9664d7-2299-43dc-89b6-d74fe69e0e4a"
	d040DaruCavalier     = "ba0291ad-09ea-4fee-baa9-7778fbbb6ba7"
	d040DaruHealer       = "630b1685-d0c9-4d94-97dc-70058fb52e5d"
	d040DaruLancer       = "21edfe1a-2c53-44b3-b0d1-3dba8fb3346d"
)

func TestD040EveryCardIsRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Convalescent Care": d040ConvalescentCare, "Crown of Ascension": d040CrownAscension,
		"Crown of Awe": d040CrownAwe, "Crown of Fury": d040CrownFury,
		"Crown of Suspicion": d040CrownSuspicion, "Crown of Vigor": d040CrownVigor,
		"Custody Battle": d040CustodyBattle, "Daru Cavalier": d040DaruCavalier,
		"Daru Healer": d040DaruHealer, "Daru Lancer": d040DaruLancer,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered as %q, %v, caveats %v; want its name, Full and none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestD040MorphCostsArePrinted(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Daru Healer", d040DaruHealer, "{W}"},
		{"Daru Lancer", d040DaruLancer, "{2}{W}{W}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s has the wrong morph cost: %+v", tc.name, ac)
		}
	}
}

func TestD040ConvalescentCareGainsAndDrawsAtFiveOrLess(t *testing.T) {
	for _, tc := range []struct {
		start, wantLife int
		draws           bool
	}{{5, 8, true}, {1, 4, true}, {6, 6, false}, {20, 20, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushPermanentForTest(g, me.ID, "Convalescent Care", d040ConvalescentCare, "Enchantment")
		g.WithWriteLock(func() { me.Life = tc.start })
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		hand := me.Hand.Size()
		effectstest.PassPriorityAroundTable(t, g)
		if me.Life != tc.wantLife {
			t.Errorf("start %d: life %d, want %d", tc.start, me.Life, tc.wantLife)
		}
		if got := me.Hand.Size() - hand; tc.draws && got < 1 || !tc.draws && got > 0 {
			t.Errorf("start %d: hand changed by %d, draws=%v", tc.start, got, tc.draws)
		}
	}
}

func d040Size(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	if gp, gt := effectstest.EffectivePTOf(t, g, id); gp != p || gt != tough {
		t.Errorf("creature is %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

func TestD040CrownsEnchantAndSacrificeForTheTribe(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		dp, dt       int
		keywords     []string
		sacrificeKws []string
	}{
		{"Crown of Ascension", d040CrownAscension, 0, 0, []string{"flying"}, []string{"flying"}},
		{"Crown of Awe", d040CrownAwe, 0, 0, []string{game.ProtectionFromColor("B"), game.ProtectionFromColor("R")}, []string{game.ProtectionFromColor("B"), game.ProtectionFromColor("R")}},
		{"Crown of Fury", d040CrownFury, 1, 0, []string{"first strike"}, []string{"first strike"}},
		{"Crown of Suspicion", d040CrownSuspicion, 2, -1, nil, nil},
		{"Crown of Vigor", d040CrownVigor, 1, 1, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Elf Warrior", 3, 3)
			kin := effectstest.B12Creature(g, opp.ID, "Kin", "Creature — Elf Druid", 3, 3)
			bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 3, 3)
			aura := effectstest.Enchant(t, g, tc.name, tc.oracle, host)
			d040Size(t, g, host, 3+tc.dp, 3+tc.dt)
			d040Size(t, g, kin, 3, 3)
			for _, kw := range tc.keywords {
				if !effectstest.HasEffectiveKeyword(t, g, host, kw) {
					t.Errorf("the enchanted creature lacks %q", kw)
				}
				if effectstest.HasEffectiveKeyword(t, g, kin, kw) {
					t.Errorf("an unenchanted creature has %q", kw)
				}
			}
			effectstest.AdvanceToMain(t, g)
			if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
				t.Fatalf("sacrifice: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if g.Battlefield.Contains(aura) {
				t.Error("the Aura was not sacrificed")
			}
			// The Aura is gone: the permanent bonus ended, the turn-long one is
			// on the host and on every creature that shares a type with it.
			d040Size(t, g, host, 3+tc.dp, 3+tc.dt)
			d040Size(t, g, kin, 3+tc.dp, 3+tc.dt)
			d040Size(t, g, bear, 3, 3)
			for _, kw := range tc.sacrificeKws {
				if !effectstest.HasEffectiveKeyword(t, g, host, kw) || !effectstest.HasEffectiveKeyword(t, g, kin, kw) {
					t.Errorf("the host or its kin lacks %q after the sacrifice", kw)
				}
				if effectstest.HasEffectiveKeyword(t, g, bear, kw) {
					t.Errorf("a creature sharing no type has %q", kw)
				}
			}
			g.WithWriteLock(func() { g.ClearEndOfTurnScopedStaticsLocked() })
			d040Size(t, g, host, 3, 3)
			d040Size(t, g, kin, 3, 3)
		})
	}
}

func d040Controller(g *game.Game, id uuid.UUID) uuid.UUID {
	var c uuid.UUID
	g.ReadSnapshot(func() {
		if card := effectstest.FindBattlefieldCardForTest(g, id); card != nil {
			c = card.Controller
		}
	})
	return c
}

func TestD040CustodyBattleHandsTheCreatureOverUnlessALandIsSacrificed(t *testing.T) {
	setup := func(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 3, 3)
		effectstest.Enchant(t, g, "Custody Battle", d040CustodyBattle, host)
		land := effectstest.SeedLand(g, me.ID, "Swamp", "Basic Land — Swamp", "")
		effectstest.BeginUpkeep(t, g, me.ID)
		effectstest.PickPlayerTarget(t, g, me.ID, opp.ID)
		effectstest.PassPriorityAroundTable(t, g)
		return g, me, opp, host, land
	}
	t.Run("sacrifices a land", func(t *testing.T) {
		g, me, _, host, land := setup(t)
		effectstest.AnswerOptionPick(t, g, me.ID, 0)
		effectstest.AnswerChooseCards(t, g, me.ID, land)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(land) || d040Controller(g, host) != me.ID {
			t.Error("the land should be sacrificed and the creature kept")
		}
	})
	t.Run("declines", func(t *testing.T) {
		g, me, opp, host, land := setup(t)
		effectstest.AnswerOptionPick(t, g, me.ID, 1)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(land) || d040Controller(g, host) != opp.ID {
			t.Error("the opponent should have the creature and the land should stay")
		}
	})
	t.Run("no land", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 3, 3)
		effectstest.Enchant(t, g, "Custody Battle", d040CustodyBattle, host)
		effectstest.BeginUpkeep(t, g, me.ID)
		effectstest.PickPlayerTarget(t, g, me.ID, opp.ID)
		effectstest.PassPriorityAroundTable(t, g)
		if d040Controller(g, host) != opp.ID {
			t.Error("with no land to sacrifice the opponent should take the creature")
		}
	})
}

// #7496: the open prompt says what each branch gives up, without naming the
// creature (it may be face down), and a restored table answers it the same.
func TestD040CustodyBattleDeclaresWhatEachBranchGivesUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 3, 3)
	effectstest.Enchant(t, g, "Custody Battle", d040CustodyBattle, host)
	effectstest.SeedLand(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.PickPlayerTarget(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)

	g = effectstest.RestoreRoundTrip(t, g, true)
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatal("no option pick after the restore")
	}
	if c.Source != host {
		t.Errorf("the prompt's source is %s, want the enchanted creature %s", c.Source, host)
	}
	if o := c.PickOptions; len(o) != 2 || o[0].Sacrifices != "land" || o[0].GivesSourceTo != uuid.Nil ||
		o[1].Sacrifices != "" || o[1].GivesSourceTo != opp.ID {
		t.Fatalf("options %+v, want a land sacrifice and the creature to %s", o, opp.ID)
	}
	var view *protocol.PendingChoiceView
	v := protocol.ViewOfGame(g)
	for i := range v.PendingChoices {
		if v.PendingChoices[i].ID == c.ID.String() {
			view = &v.PendingChoices[i]
		}
	}
	if view == nil || view.PickOptions[0].Sacrifices != "land" || view.PickOptions[1].GivesSourceTo != opp.ID.String() {
		t.Fatalf("the wire prompt is %+v, want both declarations", view)
	}
	if strings.Contains(view.Reason+view.PickOptions[0].Label+view.PickOptions[1].Label, "Host") {
		t.Error("the prompt's text names the creature, which may be face down")
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if d040Controller(g, host) != opp.ID {
		t.Error("the restored prompt should hand the creature over")
	}
}

func TestD040DaruCavalierFetchesAnotherCavalier(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedSearchLibrary(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	spare := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Daru Cavalier", TypeLine: "Creature — Human Soldier"})
	effectstest.CastCatalogSpell(t, g, "Daru Cavalier", "Creature — Human Soldier", d040DaruCavalier, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if len(c.SearchCards) != 1 || c.SearchCards[0] != spare {
		t.Fatalf("offered %d cards, want only the other Daru Cavalier", len(c.SearchCards))
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	effectstest.AnswerSearchByID(t, g, me.ID, spare)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(spare) {
		t.Error("the second Cavalier did not reach the hand")
	}
}

func TestD040DaruHealerPreventsOneDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	healer := effectstest.B12Push(g, me.ID, "Daru Healer", "Creature — Human Cleric", d040DaruHealer, 1, 2)
	effectstest.Unsick(g, healer)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, healer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(bear, bear, 2); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if got := effectstest.DamageMarkedOn(g, bear); got != 1 {
		t.Errorf("the Bear has %d damage, want 1 (one prevented)", got)
	}
}

func TestD040DaruLancerHasFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lancer := effectstest.B12Push(g, me.ID, "Daru Lancer", "Creature — Human Soldier", d040DaruLancer, 3, 4)
	if !effectstest.HasEffectiveKeyword(t, g, lancer, "first strike") {
		t.Error("Daru Lancer lacks first strike")
	}
}
