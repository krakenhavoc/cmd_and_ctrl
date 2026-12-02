package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d011_test.go — Odyssey, gap batch d011 (#5613, S82).

const (
	d011Bloodcurdler = "3f53fd3e-9116-4599-81df-a9390461b549"
	d011Sands        = "262dd956-d90d-4782-91b6-6d183ec08b6c"
	d011Inquisitor   = "5bebf38e-bff6-470b-a2b8-cb0a87a7372f"
	d011CabalShrine  = "3a1b4d0f-7051-4913-bced-bf7596b36668"
	d011Cantivore    = "2ed5083e-1c58-48c0-8413-390971021d94"
	d011Stone        = "d32f7af3-b371-4883-b619-5a569767ff89"
	d011CeaseFire    = "9e48eb8e-ec62-4d73-ac80-31e6fe74ec31"
	d011Scout        = "0ee042ce-7cb2-47a8-9a48-6ffc07ba07b3"
	d011CephShrine   = "95f05f77-bdc3-4799-910b-5ca7ffadffe3"
	d011Chainflinger = "cfaf4871-2157-495d-bca8-d169bd1f7ae3"
	// Develop cards used as fixtures.
	d011BeastAttack = "3f5acd90-199c-4ed3-9c8a-eeac4670d876"
	d011Giant       = "471f6ad3-cf01-42dd-a519-ea8e13039fea" // a card named Afflict; nothing else about it matters
)

func TestOldD011CardsAreRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Bloodcurdler": d011Bloodcurdler, "Burning Sands": d011Sands, "Cabal Inquisitor": d011Inquisitor,
		"Cabal Shrine": d011CabalShrine, "Cantivore": d011Cantivore, "Catalyst Stone": d011Stone,
		"Cease-Fire": d011CeaseFire, "Cephalid Scout": d011Scout, "Cephalid Shrine": d011CephShrine,
		"Chainflinger": d011Chainflinger,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered as %q, %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD011BloodcurdlerMillsAndGrowsAtThreshold(t *testing.T) {
	for _, tc := range []struct{ cards, want int }{{6, 1}, {7, 2}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AcGraveyardCards(me, tc.cards)
		b := effectstest.B12Push(g, me.ID, "Bloodcurdler", "Creature — Horror", d011Bloodcurdler, 1, 1)
		if !effectstest.HasKeywordOnBattlefield(t, g, b, "flying") {
			t.Error("flying")
		}
		if p, tough := effectstest.Mrd2Size(t, g, b); p != tc.want || tough != tc.want {
			t.Errorf("%d cards: %d/%d, want %d/%d", tc.cards, p, tough, tc.want, tc.want)
		}
	}
}

func TestOldD011BloodcurdlerUpkeepMillsOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Bloodcurdler", "Creature — Horror", d011Bloodcurdler, 1, 1)
	effectstest.Mm2Library(me, effectstest.Mm2Spell("A"), effectstest.Mm2Spell("B"))
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Size() < 1 {
		t.Error("the upkeep trigger should mill a card")
	}
}

func TestOldD011BurningSandsMakesTheControllerSacrificeALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Burning Sands", "Enchantment", d011Sands, false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	l1 := effectstest.B12Permanent(g, opp.ID, "Forest", "Basic Land — Forest")
	l2 := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	mine := effectstest.B12Permanent(g, me.ID, "Plains", "Basic Land — Plains")
	effectstest.SacrificeNow(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, opp.ID, l1)
	effectstest.PassPriorityAroundTable(t, g)
	_, a := effectstest.BattlefieldCard(g, l1)
	_, b := effectstest.BattlefieldCard(g, l2)
	if a || !b {
		t.Errorf("the chosen land goes and only it: first on battlefield %v, second %v", a, b)
	}
	if _, ok := effectstest.BattlefieldCard(g, mine); !ok {
		t.Error("the Enchantment's controller keeps their land")
	}
}

func TestOldD011CabalInquisitorNeedsThresholdAndSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	c := effectstest.B12Push(g, me.ID, "Cabal Inquisitor", "Creature — Human Minion", d011Inquisitor, 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{B}{B}")
	effectstest.AcGraveyardCards(me, 6)
	if err := g.ActivateCatalogAbility(me.ID, c, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{me.Graveyard.Cards[0].InstanceID, me.Graveyard.Cards[1].InstanceID}, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err == nil {
		t.Fatal("six cards in the graveyard is below threshold")
	}
	effectstest.AcGraveyardCards(me, 1)
	hand := opp.Hand.Size()
	exile := []uuid.UUID{me.Graveyard.Cards[0].InstanceID, me.Graveyard.Cards[1].InstanceID}
	if err := g.ActivateCatalogAbility(me.ID, c, 0, game.ActivateAbilityParams{ExileIDs: exile, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if me.Graveyard.Size() != 5 {
		t.Errorf("two cards exiled as the cost: graveyard %d, want 5", me.Graveyard.Size())
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DiscardFromHand(t, g, opp.ID)
	if opp.Hand.Size() != hand-1 {
		t.Errorf("target discards one: hand %d, want %d", opp.Hand.Size(), hand-1)
	}
}

func TestOldD011CabalShrineDiscardsPerSameNamedCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Cabal Shrine", "Enchantment", d011CabalShrine, false)
	effectstest.PushGraveyardCardForTest(opp, "Afflict")
	effectstest.PushGraveyardCardForTest(me, "Afflict")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.Mm2Library(me, effectstest.Mm2Spell("Top"))
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Afflict", "Instant", d011Giant, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 20; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Chooser == me.ID && len(c.ChooseCards) > 0 {
				n := c.ChooseMin
				if n == 0 {
					n = 1
				}
				if err := g.ResolveChooseCards(c.ID, me.ID, c.ChooseCards[:n]); err != nil {
					t.Fatalf("ResolveChooseCards: %v", err)
				}
				answered = true
				break
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !answered && effectstest.StackFullyEmpty(g) {
			break
		}
	}
	// Two cards are discarded, and Afflict (registered by batch d009) then
	// draws one as it resolves.
	if got := me.Hand.Size(); got != hand-1+1-2+1 {
		t.Errorf("hand %d, want %d", got, hand-1+1-2+1)
	}
}

func TestOldD011CantivoreCountsEnchantmentsInAllGraveyards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	c := effectstest.B12Push(g, me.ID, "Cantivore", "Creature — Lhurgoyf", d011Cantivore, 0, 0)
	for _, p := range []*game.Player{me, opp, opp} {
		p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Ench", TypeLine: "Enchantment", Owner: p.ID, Controller: p.ID})
	}
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Not", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.Settle(t, g)
	if p, tough := effectstest.Mrd2Size(t, g, c); p != 3 || tough != 3 {
		t.Errorf("Cantivore is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, c, "vigilance") {
		t.Error("vigilance")
	}
}

func TestOldD011CatalystStoneDiscountsYourFlashbackAndTaxesOpponents(t *testing.T) {
	cast := func(stoneOwner int, mana string) error {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, g.Seats[stoneOwner].ID, "Catalyst Stone", "Artifact", d011Stone, false)
		id := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Beast Attack", TypeLine: "Instant", OracleID: d011BeastAttack, ManaCost: "{2}{G}{G}", Owner: me.ID, Controller: me.ID})
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatMana(t, g, me, mana)
		return g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "flashback", Strict: true})
	}
	if err := cast(0, "{G}{G}{G}"); err != nil {
		t.Errorf("my Stone makes flashback {G}{G}{G}: %v", err)
	}
	if err := cast(1, "{C}{C}{G}{G}{G}"); err == nil {
		t.Error("an opponent's Stone makes the flashback cost {2} more")
	}
	if err := cast(1, "{C}{C}{C}{C}{G}{G}{G}"); err != nil {
		t.Errorf("seven mana pays the taxed flashback: %v", err)
	}
}

func TestOldD011CeaseFireStopsCreatureSpellsAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.Mm2Library(me, effectstest.Mm2Spell("Top"))
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Cease-Fire", "Instant", d011CeaseFire, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
	var creatureErr, instantErr error
	g.WithWriteLock(func() {
		creatureErr = g.CastGateLocked(opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear"}, game.ZoneHand, game.CastSpellParams{})
		instantErr = g.CastGateLocked(opp.ID, game.Card{Name: "Shock", TypeLine: "Instant"}, game.ZoneHand, game.CastSpellParams{})
	})
	if creatureErr == nil {
		t.Error("the target can't cast creature spells")
	}
	if instantErr != nil {
		t.Errorf("a noncreature spell was banned: %v", instantErr)
	}
}

func TestOldD011CephalidScoutSacrificesALandToDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	scout := effectstest.B12Push(g, me.ID, "Cephalid Scout", "Creature — Octopus Wizard Scout", d011Scout, 1, 1)
	land := effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	effectstest.Mm2Library(me, effectstest.Mm2Spell("Top"))
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	effectstest.FloatMana(t, g, me, "{U}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, scout, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{land}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
	if _, ok := effectstest.BattlefieldCard(g, land); ok {
		t.Error("the land is sacrificed")
	}
}

func TestOldD011CephalidShrineCountersUnlessThePlayerPaysX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Cephalid Shrine", "Enchantment", d011CephShrine, false)
	effectstest.PushGraveyardCardForTest(me, "Afflict")
	effectstest.PushGraveyardCardForTest(opp, "Afflict")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.Mm2Library(me, effectstest.Mm2Spell("Top"))
	effectstest.CastCatalogSpell(t, g, "Afflict", "Instant", d011Giant, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoicePayUnless) == nil {
		t.Fatal("the caster should be asked to pay {2}")
	}
}

func TestOldD011ChainflingerBothAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	c := effectstest.B12Push(g, me.ID, "Chainflinger", "Creature — Beast", d011Chainflinger, 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	target := []game.TargetRef{effectstest.PlayerTarget(opp.ID)}
	effectstest.AcGraveyardCards(me, 6)
	if err := g.ActivateCatalogAbility(me.ID, c, 1, game.ActivateAbilityParams{Targets: target}); err == nil {
		t.Fatal("the threshold ability needs seven cards")
	}
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, c, 0, game.ActivateAbilityParams{Targets: target}); err != nil {
		t.Fatalf("activate 0: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life %d, want %d", opp.Life, life-1)
	}
	effectstest.AcGraveyardCards(me, 1)
	effectstest.P1g3Untap(g, c)
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.ActivateCatalogAbility(me.ID, c, 1, game.ActivateAbilityParams{Targets: target}); err != nil {
		t.Fatalf("activate 1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("life %d, want %d", opp.Life, life-3)
	}
}
