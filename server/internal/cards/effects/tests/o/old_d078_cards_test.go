package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_d078_cards_test.go — Fifth Dawn, gap batch d078 (#5604, S82).

const (
	d078RedDawn      = "2ac11645-1290-4026-af19-e47e59c277b2"
	d078WhiteDawn    = "d6ee95a9-e518-49fd-bc11-02453c3220cd"
	d078Coils        = "dd42b9eb-c341-4712-88ee-fce38aace663"
	d078Bauble       = "4fd493b3-63f9-4633-8f88-8755e489da32"
	d078Larva        = "97428d25-d850-4a98-8852-9440e06a9091"
	d078Elemental    = "38ff7aa1-e2cb-450d-a18f-45841f9f9337"
	d078Aura         = "af8fba92-f7e5-485d-a1da-a30c46a3992e"
	d078Whispers     = "47630b28-c0bc-4911-8d76-33c6fcabf2d7"
	d078Scimitar     = "aa5865f5-aafc-4e46-995b-f005aeefde91"
	d078EonHub       = "84342991-b925-4064-a88f-b6d60fd931e7"
	d078BringerAlt   = 1
	d078CreatureLine = "Creature — Bear"
)

func d078Full(t *testing.T, ids ...string) {
	t.Helper()
	for _, id := range ids {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Completeness != effects.CompletenessFull {
			t.Errorf("%s is not registered Full", id)
		}
	}
}

func TestD078AreFull(t *testing.T) {
	d078Full(t, d078RedDawn, d078WhiteDawn, d078Coils, d078Bauble, d078Larva, d078Elemental, d078Aura, d078Whispers, d078Scimitar, d078EonHub)
	for _, id := range []string{d078RedDawn, d078WhiteDawn} {
		if spec, _ := effects.Lookup(id); len(spec.AlternativeCosts) != d078BringerAlt {
			t.Errorf("%s: want the {W}{U}{B}{R}{G} alternative cost", id)
		}
	}
}

// Red Dawn: untap and take the creature until end of turn, with haste.
func TestD078BringerOfTheRedDawnStealsAtUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	effectstest.B12Push(g, me.ID, "Bringer of the Red Dawn", "Creature — Bringer", d078RedDawn, 5, 5)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", d078CreatureLine, 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AnswerTriggerTargets(t, g, me.ID, bear)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardFor(g, bear)
	if c == nil || c.Controller != me.ID {
		t.Fatalf("the bear is %+v, want it under my control", c)
	}
	if c.Tapped {
		t.Error("the bear is still tapped")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "haste") {
		t.Error("the bear has no haste")
	}
}

func TestD078BringerOfTheRedDawnDecliningTakesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	effectstest.B12Push(g, me.ID, "Bringer of the Red Dawn", "Creature — Bringer", d078RedDawn, 5, 5)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", d078CreatureLine, 2, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AnswerTriggerTargets(t, g, me.ID, bear)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, bear); c == nil || c.Controller != opp.ID {
		t.Errorf("the bear changed hands: %+v", c)
	}
}

// White Dawn returns an artifact card from my graveyard, only an artifact.
func TestD078BringerOfTheWhiteDawnReturnsAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	effectstest.B12Push(g, me.ID, "Bringer of the White Dawn", "Creature — Bringer", d078WhiteDawn, 5, 5)
	rock := effectstest.PushGraveyardTyped(me, "Rock", "Artifact")
	dead := effectstest.PushGraveyardTyped(me, "Dead Bear", d078CreatureLine)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AnswerTriggerTargets(t, g, me.ID, rock)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, rock) == nil {
		t.Error("the artifact did not return")
	}
	if effectstest.BattlefieldCardFor(g, dead) != nil {
		t.Error("the creature card returned")
	}
}

// Chimeric Coils: X = 3 makes it a 3/3 Construct artifact creature, and the
// next end step sacrifices it.
func TestD078ChimericCoilsAnimatesThenIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	coils := effectstest.PushPermanentForTest(g, me.ID, "Chimeric Coils", d078Coils, "Artifact")
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.FillPool(me, 4)
	if err := g.ActivateCatalogAbility(me.ID, coils, 0, game.ActivateAbilityParams{XValue: 3}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardFor(g, coils)
	if c == nil || !c.IsCreature() || !c.HasSubtype("Construct") {
		t.Fatalf("coils = %+v, want a Construct creature", c)
	}
	if effectstest.EffectivePower(t, g, coils) != 3 {
		t.Errorf("power = %d, want 3", effectstest.EffectivePower(t, g, coils))
	}
	for i := 0; i < 400 && g.Turn.Step != game.StepEnd; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, coils) != nil {
		t.Error("the coils survived the end step")
	}
}

// Conjurer's Bauble tucks the target and draws; with no target it still draws.
func TestD078ConjurersBauble(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	bauble := effectstest.PushPermanentForTest(g, me.ID, "Conjurer's Bauble", d078Bauble, "Artifact")
	card := effectstest.PushGraveyardTyped(me, "Old Card", "Sorcery")
	effectstest.PushLibraryTyped(me, "Top Card", "Sorcery")
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, bauble, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(card)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.InGraveyardOf(g, me.ID, card) {
		t.Error("the card is still in the graveyard")
	}
	if got := me.Library.Size(); got < 1 {
		t.Errorf("library = %d", got)
	}
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d, want 1", got)
	}
	if effectstest.BattlefieldCardFor(g, bauble) != nil {
		t.Error("the bauble was not sacrificed")
	}

	b2 := effectstest.PushPermanentForTest(g, me.ID, "Conjurer's Bauble", d078Bauble, "Artifact")
	hand = me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, b2, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate with no target: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("no-target draw = %d, want 1", got)
	}
}

// Cosmic Larva with fewer than two lands is sacrificed; with two it may
// sacrifice them instead.
func TestD078CosmicLarvaWithoutLandsIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	larva := effectstest.B12Push(g, me.ID, "Cosmic Larva", "Creature — Beast", d078Larva, 7, 6)
	effectstest.PushTypedCard(g, me.ID, "Lonely Land", "Land", "")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, larva) != nil {
		t.Error("the Larva survived with one land")
	}
}

func TestD078CosmicLarvaSacrificingTwoLandsKeepsIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	larva := effectstest.B12Push(g, me.ID, "Cosmic Larva", "Creature — Beast", d078Larva, 7, 6)
	l1 := effectstest.PushTypedCard(g, me.ID, "Land A", "Land", "")
	l2 := effectstest.PushTypedCard(g, me.ID, "Land B", "Land", "")
	l3 := effectstest.PushTypedCard(g, me.ID, "Land C", "Land", "")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	opt := effectstest.LatestOptionPickFor(g, me.ID)
	if opt == nil {
		t.Fatal("no choice between two lands and the Larva")
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	prompt := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if prompt == nil {
		t.Fatal("no prompt for the two lands")
	}
	if err := g.ResolveOwnPermanents(prompt.ID, me.ID, []uuid.UUID{l1, l2}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, larva) == nil {
		t.Error("the Larva is gone")
	}
	if effectstest.BattlefieldCardFor(g, l1) != nil || effectstest.BattlefieldCardFor(g, l2) != nil || effectstest.BattlefieldCardFor(g, l3) == nil {
		t.Error("the wrong lands were sacrificed")
	}
}

// Desecration Elemental: any player's cast makes its controller sacrifice.
func TestD078DesecrationElementalSacrificesOnAnyCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	elemental := effectstest.B12Push(g, me.ID, "Desecration Elemental", "Creature — Elemental", d078Elemental, 8, 8)
	bear := effectstest.B12Creature(g, me.ID, "Bear", d078CreatureLine, 2, 2)
	effectstest.CastCatalogSpell(t, g, "Opt", "Instant", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if prompt := effectstest.LatestChooseCards(g, me.ID); prompt != nil {
		if err := g.ResolveChooseCards(prompt.ID, me.ID, []uuid.UUID{bear}); err != nil {
			t.Fatal(err)
		}
	} else {
		for _, c := range g.PendingChoices {
			t.Logf("pending: %s chooser=%s", c.Kind, c.Chooser)
		}
		t.Fatal("no sacrifice prompt")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, bear) != nil {
		t.Error("the bear was not sacrificed")
	}
	if effectstest.BattlefieldCardFor(g, elemental) == nil {
		t.Error("the Elemental was sacrificed")
	}
}

// Disruption Aura: the enchanted artifact's controller pays its mana cost at
// their upkeep or sacrifices it.
func TestD078DisruptionAuraSacrificesUnlessItsManaCostIsPaid(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Costly Rock", TypeLine: "Artifact", ManaCost: "{2}",
			Owner: me.ID, Controller: me.ID,
		})
		effectstest.CastCatalogSpell(t, g, "Disruption Aura", effectstest.AuraTypeLine, d078Aura, effectstest.CardTarget(rock))
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(rock) || effectstest.HasPayUnlessFor(g, me.ID) {
			t.Fatalf("pay=%v: the trigger fired at another player's upkeep", pay)
		}
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		if pay {
			effectstest.FloatMana(t, g, me, "{C}{C}")
		}
		for i := 0; i < 8 && !effectstest.HasPayUnlessFor(g, me.ID); i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(rock) != pay {
			t.Errorf("pay=%v: artifact on the battlefield = %v", pay, g.Battlefield.Contains(rock))
		}
	}
}

// Endless Whispers: a creature that dies comes back under an opponent's
// control at the beginning of the next end step.
func TestD078EndlessWhispersGivesTheDeadCreatureToAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	opp := g.Seats[(seat+1)%len(g.Seats)]
	effectstest.PushPermanentForTest(g, me.ID, "Endless Whispers", d078Whispers, "Enchantment")
	bear := effectstest.B12Creature(g, me.ID, "Bear", d078CreatureLine, 2, 2)
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, bear) != nil {
		t.Fatal("the bear returned immediately")
	}
	for i := 0; i < 400 && g.Turn.Step != game.StepEnd; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardFor(g, bear)
	if c == nil || c.Controller != opp.ID {
		t.Fatalf("the bear = %+v, want it under %s's control", c, opp.ID)
	}
}

// Ensouled Scimitar: +1/+5 when equipped; {3} animates a 1/5 flier.
func TestD078EnsouledScimitar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	sw := effectstest.PushPermanentForTest(g, me.ID, "Ensouled Scimitar", d078Scimitar, "Artifact — Equipment")
	bear := effectstest.B12Creature(g, me.ID, "Bear", d078CreatureLine, 2, 2)
	effectstest.FillPool(me, 5)
	if err := g.ActivateCatalogAbility(me.ID, sw, 1, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, bear); got != 3 {
		t.Errorf("equipped power = %d, want 3", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, sw, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("animate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardFor(g, sw)
	if c == nil || !c.IsCreature() {
		t.Fatalf("scimitar = %+v, want a creature", c)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, sw, "flying") {
		t.Error("the animated Scimitar has no flying")
	}
}

// Eon Hub: nobody gets an upkeep step.
func TestD078EonHubSkipsUpkeeps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.PushPermanentForTest(g, g.Seats[0].ID, "Eon Hub", d078EonHub, "Artifact")
	seen := false
	for i := 0; i < 80; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
		if g.Turn.Step == game.StepUpkeep {
			seen = true
		}
	}
	if seen {
		t.Error("an upkeep step began")
	}
	_ = uuid.Nil
}
