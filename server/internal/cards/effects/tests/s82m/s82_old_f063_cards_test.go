package testss82m

import (
	"github.com/google/uuid"

	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f063_cards_test.go — gap7 batch f063 (#6479). Each test plays the
// real catalog entry and asserts what its text says.

const (
	f063Oil     = "2e7d04df-f754-43fe-b207-412d382e6a56"
	f063Snacks  = "baf113e1-0b01-45ce-9dee-245b3e0161cd"
	f063Math    = "1048c9f7-5b8f-4abd-be8c-881b58c97ec2"
	f063Tree    = "5a357a92-e6b0-40b3-a7a2-816b81de5a94"
	f063Margle  = "1b7d03d5-4592-4188-9e84-91b974159572"
	f063Mijo    = "b7af87c7-1f69-4224-a84a-2d3a8f5f1cd6"
	f063Toolkit = "8a782e99-78f8-4de4-b46e-3465fe6c8da5"
	f063Monet   = "29690252-2136-4990-af75-8393eaff72cb"
	f063Memnar  = "87d325ef-9274-466d-aa87-3bd4e7f6cc1f"
)

func f063Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Errorf("%s is not registered", name)
		return
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestF063MoreOfThatStrangeOilProliferatesAndDraws(t *testing.T) {
	f063Full(t, f063Oil, "More of That Strange Oil...")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(bear, game.CounterPlusOne, 1); err != nil {
			t.Fatal(err)
		}
	})
	hand := len(me.Hand.Cards)
	effectstest.FillPool(me, 2)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.CastFromHandForTest(t, g, me, "More of That Strange Oil...", "Instant", "{2}{U}", f063Oil,
		game.CastSpellParams{Strict: true, Modes: []int{0}})
	effectstest.SettleAnsweringProliferate(t, g)
	if got := len(me.Hand.Cards) - hand; got != 1 {
		t.Errorf("drew %d cards, want 1", got)
	}
	if got := effectstest.PlusOnes(g, bear); got != 2 {
		t.Errorf("%d counters on the Bear, want 2 (proliferated)", got)
	}
}

func TestF063MoreOfThatStrangeOilCountersACreatureArtifactOrPlaneswalkerSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	artifact := effectstest.CastCatalogSpell(t, g, "Plain Rock", "Artifact", "bbbbbbbb-0000-0000-0000-000000000003", nil)
	instant := effectstest.CastCatalogSpell(t, g, "Plain Instant", "Instant", "bbbbbbbb-0000-0000-0000-000000000002", nil)
	effectstest.FillPool(opp, 1)
	effectstest.FillPoolColored(opp, "U", 1)
	effectstest.FillPool(opp, 1)
	refused := effectstest.PushCatalogHandCard(opp, "More of That Strange Oil...", "Instant", f063Oil)
	if err := g.CastSpell(opp.ID, refused, game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTarget(instant)}); err == nil {
		t.Fatal("the counter mode accepted an instant spell")
	}
	spell := effectstest.PushCatalogHandCard(opp, "More of That Strange Oil...", "Instant", f063Oil)
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTarget(artifact)}); err != nil {
		t.Fatalf("cast countering an artifact spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(artifact) {
		t.Error("the artifact spell was not countered")
	}
	if effectstest.ScryChoiceFor(g, opp.ID) == nil {
		t.Error("no scry 1 for the controller")
	}
	_ = me
}

func TestF063MelirasSnacksDrawsGainsLifeAndToleratesPoison(t *testing.T) {
	f063Full(t, f063Snacks, "Melira's Snacks")
	spec, _ := effects.Lookup(f063Snacks)
	if spec.PoisonTolerance != 3 {
		t.Errorf("poison tolerance %d, want 3", spec.PoisonTolerance)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	hand := len(me.Hand.Cards)
	snacks := effectstest.EnterFromHand(t, g, me.ID, "Melira's Snacks", "Artifact — Food", f063Snacks)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - hand; got != 1 {
		t.Errorf("drew %d cards on entering, want 1", got)
	}
	life := me.Life
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, snacks, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 || g.Battlefield.Contains(snacks) {
		t.Errorf("life %d (want %d), still on battlefield=%v", me.Life, life+3, g.Battlefield.Contains(snacks))
	}
}

func TestF063MathIsForBlockersGrantsKeywordsAndForcesAttacks(t *testing.T) {
	f063Full(t, f063Math, "Math is for Blockers")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.FillPool(me, 4)
	effectstest.FillPoolColored(me, "R", 2)
	effectstest.CastFromHandForTest(t, g, me, "Math is for Blockers", "Sorcery", "{4}{R}{R}", f063Math, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	for _, kw := range []string{"double strike", "trample"} {
		if !effectstest.HasEffectiveAbility(t, g, mine, kw) {
			t.Errorf("my creature lacks %s", kw)
		}
		if effectstest.HasEffectiveAbility(t, g, theirs, kw) {
			t.Errorf("their creature has %s", kw)
		}
	}
	if !effectstest.HasRequirementRecord(g) {
		t.Error("my creatures have no must-attack requirement")
	}
}

func TestF063MaitreTreeOffersTheMenuToEveryOpponent(t *testing.T) {
	f063Full(t, f063Tree, "Maître Tree")
	g := effectstest.NewCatalogGame(t)
	me, b, c, d := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	effectstest.AdvanceToMain(t, g)
	effectstest.EnterFromHand(t, g, me.ID, "Maître Tree", "Creature — Tree", f063Tree)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 0) // Treasure
	effectstest.AnswerOptionPick(t, g, b.ID, 1)  // Food
	effectstest.AnswerOptionPick(t, g, c.ID, 4)  // no token
	effectstest.AnswerOptionPick(t, g, d.ID, 3)  // 3/3 Beast
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountTreasures(g, me.ID); got != 1 {
		t.Errorf("%d Treasures for me, want 1", got)
	}
	if got := effectstest.B43TokensNamed(g, me.ID, "Food"); got != 1 {
		t.Errorf("%d Foods for me, want 1 (the same type as the first opponent's)", got)
	}
	if got := effectstest.B43TokensNamed(g, me.ID, "Beast"); got != 1 {
		t.Errorf("%d Beasts for me, want 1 (the same type as the last opponent's)", got)
	}
	if got := effectstest.B43TokensNamed(g, b.ID, "Food"); got != 1 {
		t.Errorf("the first opponent has %d Foods, want 1", got)
	}
	if got := effectstest.B43TokensNamed(g, d.ID, "Beast"); got != 1 {
		t.Errorf("the last opponent has %d Beasts, want 1", got)
	}
	for _, name := range []string{"Treasure", "Food", "Squirrel", "Beast"} {
		if n := effectstest.B43TokensNamed(g, c.ID, name); n != 0 {
			t.Errorf("the opponent who declined has %d %s tokens", n, name)
		}
	}
}

func TestF063MemnarchitectGivesAffinityForCreaturesMadeArtifacts(t *testing.T) {
	f063Full(t, f063Memnar, "Memnarchitect")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	memnar := effectstest.B12Push(g, me.ID, "Memnarchitect", "Creature — Vedalken Artificer", f063Memnar, 1, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	golem := effectstest.B12Creature(g, me.ID, "Real Golem", "Artifact Creature — Golem", 2, 2)
	card := effectstest.HandCardFull(me, "Test Spell", "Sorcery", "{2}{G}", "bbbbbbbb-0000-0000-0000-000000000009", []string{"G"})
	effectstest.FillPoolColored(me, "G", 1)
	effectstest.FillPool(me, 1)
	// Only the Bear is a non-original artifact creature after this: nothing yet, one fewer with a printed artifact creature.
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a printed artifact creature reduced the cost")
	}
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	effectstest.FillPool(me, 3)
	if err := g.ActivateCatalogAbility(me.ID, memnar, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("activated with no blue mana")
	}
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	effectstest.FillPool(me, 1)
	effectstest.FillPoolColored(me, "U", 2)
	if err := g.ActivateCatalogAbility(me.ID, memnar, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	eff := effectstest.LayeredCard(t, g, bear).Effective()
	if !effects.HasFold(eff.Types, "Artifact") || !effects.HasFold(eff.Types, "Creature") {
		t.Fatalf("the Bear's types %v, want an artifact creature", eff.Types)
	}
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	effectstest.FillPoolColored(me, "G", 1)
	effectstest.FillPool(me, 1)
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the {2}{G} spell should cost {1} less with an artifact Bear: %v", err)
	}
	_ = golem
}

func TestF063MijoMakesARockAndTurnsExactlyTwoDamageIntoThree(t *testing.T) {
	f063Full(t, f063Mijo, "Mijo, the Bull")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.EnterFromHand(t, g, me.ID, "Mijo, the Bull", "Legendary Creature — Ox Athlete", f063Mijo)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B43TokensNamed(g, me.ID, "Rock"); got != 1 {
		t.Fatalf("%d Rock tokens, want 1", got)
	}
	mine := effectstest.B12Creature(g, me.ID, "My Source", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Source", "Creature — Bear", 2, 2)
	for _, tc := range []struct {
		source uuid.UUID
		amount int
		want   int
	}{{mine, 2, 3}, {mine, 1, 1}, {mine, 3, 3}, {theirs, 2, 2}} {
		life := opp.Life
		g.WithWriteLock(func() {
			if err := g.DealDamageToPlayerForEffect(tc.source, opp.ID, tc.amount); err != nil {
				t.Fatal(err)
			}
		})
		g.RunStateChecksForTest()
		if got := life - opp.Life; got != tc.want {
			t.Errorf("%d damage from a source I control=%v dealt %d, want %d", tc.amount, tc.source == mine, got, tc.want)
		}
	}
}

func TestF063MindslaverToolkitChangesHandsForGood(t *testing.T) {
	f063Full(t, f063Toolkit, "Mindslaver Toolkit")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	toolkit := effectstest.B12Push(g, me.ID, "Mindslaver Toolkit", "Artifact", f063Toolkit, 0, 0)
	if err := g.ActivateCatalogAbility(me.ID, toolkit, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Fatal("the Toolkit could be given to me")
	}
	if err := g.ActivateCatalogAbility(me.ID, toolkit, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, toolkit)
	if !ok || c.Controller != opp.ID {
		t.Errorf("the Toolkit is controlled by %v (found %v), want the opponent", c.Controller, ok)
	}
}

func TestF063MindslaverToolkitLosesDiscardsAndSacrificesX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	toolkit := effectstest.B12Push(g, me.ID, "Mindslaver Toolkit", "Artifact", f063Toolkit, 0, 0)
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, me.ID, "C", "Creature — Bear", 2, 2)
	life := me.Life
	hand := len(me.Hand.Cards)
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, toolkit, 1, game.ActivateAbilityParams{Strict: true, XValue: 2, Modes: []int{0, 1, 2}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 {
		t.Errorf("life %d, want %d", me.Life, life-2)
	}
	if effectstest.DiscardChoiceFor(g, me.ID) == nil {
		t.Fatal("no discard prompt for X cards")
	}
	effectstest.DiscardFromHand(t, g, me.ID)
	effectstest.AnswerChooseCards(t, g, me.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !g.Battlefield.Contains(c) {
		t.Errorf("sacrificed: A on battlefield=%v B=%v, C=%v; want only A and B gone", g.Battlefield.Contains(a), g.Battlefield.Contains(b), g.Battlefield.Contains(c))
	}
	if got := len(me.Hand.Cards); got != hand-2 {
		t.Errorf("hand %d, want %d", got, hand-2)
	}
}
