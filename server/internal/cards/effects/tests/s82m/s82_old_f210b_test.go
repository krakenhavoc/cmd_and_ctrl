package testss82m

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f210b_test.go — the cards of S82 gap7 batch f210 (#6479) that develop
// did not register: Garruk, Wrath of the Wilds and Hinterland Chef.
// f210Draft and f210ConjuredIn are in s82_old_f210_test.go.

const (
	f210bGarrukOracle = "5967ced4-fd2b-4434-8747-7335c2bec201"
	f210bChefOracle   = "b4616040-d450-40c6-b1ca-0fa9ed6a00a7"
)

func f210bBattlefield(g *game.Game, pred func(c game.Card) bool) (out []game.Card) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if pred(c) {
				out = append(out, c)
			}
		}
	})
	return out
}

func TestF210bEveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f210bGarrukOracle: "Garruk, Wrath of the Wilds",
		f210bChefOracle:   "Hinterland Chef",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF210bGarrukPlusOneBuffsAChosenCreatureCardPerpetually(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	garruk := effectstest.PushWalkerForTest(g, me.ID, "Garruk, Wrath of the Wilds", f210bGarrukOracle, 4)
	bear := effectstest.HandCardForTest(me, "Hand Bear", "Creature — Bear", "")
	spell := effectstest.HandCardForTest(me, "Hand Bolt", "Instant", "")
	other := effectstest.HandCardForTest(me, "Hand Ogre", "Creature — Ogre", "")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			switch me.Hand.Cards[i].InstanceID {
			case bear:
				me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness, me.Hand.Cards[i].ManaCost = 2, 2, "{2}{G}"
			case other:
				me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = 3, 3
			}
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, garruk, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate +1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 2 {
		t.Fatalf("pick %+v, want the two creature cards (not the instant)", pick)
	}
	for _, o := range pick.PickOptions {
		if len(o.Cards) == 1 && o.Cards[0] == spell {
			t.Fatal("the instant was offered")
		}
	}
	idx := 0
	for i, o := range pick.PickOptions {
		if o.Label == "Hand Bear" {
			idx = i
		}
	}
	effectstest.AnswerOptionPick(t, g, me.ID, idx)
	var c game.Card
	g.ReadSnapshot(func() {
		for _, h := range me.Hand.Cards {
			if h.InstanceID == bear {
				c = h
			}
		}
	})
	if len(c.Perpetual) != 2 {
		t.Fatalf("Hand Bear has %d perpetual changes, want 2 (+1/+1 and the cost reduction): %+v", len(c.Perpetual), c.Perpetual)
	}
}

func TestF210bGarrukMinusOneDraftsOntoTheBattlefieldAndMinusSixPumpsTheTeam(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	garruk := effectstest.PushWalkerForTest(g, me.ID, "Garruk, Wrath of the Wilds", f210bGarrukOracle, 7)
	bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, garruk, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate −1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Garruk, Wrath of the Wilds", 0)
	if got := f210bBattlefield(g, func(c game.Card) bool { return c.Conjured }); len(got) != 1 || got[0].Name != took {
		t.Fatalf("conjured onto the battlefield %+v, want %q", got, took)
	}
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.AdvanceTo(t, g2, game.StepPrecombatMain)
	garruk2 := effectstest.PushWalkerForTest(g2, me2.ID, "Garruk, Wrath of the Wilds", f210bGarrukOracle, 7)
	bear2 := effectstest.B12Push(g2, me2.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	if err := g2.ActivateCatalogAbility(me2.ID, garruk2, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate −6: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if p, tough := effectstest.EffectivePower(t, g2, bear2), effectstest.EffectiveToughness(t, g2, bear2); p != 5 || tough != 5 {
		t.Errorf("the Bear is %d/%d, want 5/5", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g2, bear2, "trample") {
		t.Error("the Bear has no trample")
	}
	_ = bear
}

func TestF210bHinterlandChefDraftsACardThatBecomesAFoodWithALifeAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Hinterland Chef", "Creature — Human Scout", f210bChefOracle)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Hinterland Chef", 0)
	c, ok := effectstest.HandCardNamed(me, took)
	if !ok || !c.Conjured {
		t.Fatalf("the drafted %q is not in hand", took)
	}
	eff := c.Effective()
	if !slices.Contains(eff.Types, "Artifact") || !slices.Contains(eff.Subtypes, "Food") {
		t.Errorf("the drafted card is %v %v, want an artifact Food in addition to its types", eff.Types, eff.Subtypes)
	}
}
