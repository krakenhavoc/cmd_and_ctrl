package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d092_cards_test.go — S82 gap batch d092 (#5594): Future Sight.
// Every test plays the real catalog entry through the engine.

const (
	d092Tarox      = "e195f2f8-2db7-46b8-948c-c3c27f2e5825"
	d092Charge     = "b4f31434-b7c4-489b-9385-70ee0cc3125e"
	d092Bleb       = "f6dec1e0-148a-4742-815f-56806305897d"
	d092Mycon      = "492dafd8-0393-4151-845c-d9ca10bda03e"
	d092Aethermage = "271b37b6-b60b-4687-bd82-ecacf3b66cb3"
	d092Amulet     = "55e21534-ec3e-46e1-8faf-59f0c3d48128"
	d092Diffusion  = "048f4bb9-c5da-42d4-9af0-bd8754afce1a"
	d092Whetwheel  = "c5b0cd1c-6f9b-4b48-9430-af78731e1a45"
	d092Meteor     = "6cf5edd6-1ca2-46a5-83b4-7ddff590ef96"
	d092Boomerang  = "dc4a4996-108a-4aac-850f-2d9f76403446"
)

func TestS82OldD092EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d092Tarox: "Tarox Bladewing", d092Charge: "Thunderblade Charge", d092Bleb: "Unblinking Bleb",
		d092Mycon: "Utopia Mycon", d092Aethermage: "Vedalken Aethermage", d092Amulet: "Veilstone Amulet",
		d092Diffusion: "Venser's Diffusion", d092Whetwheel: "Whetwheel",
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

func d092Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func d092Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

func d092Hand(p *game.Player, name, typeLine, oracle, cost string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	return id
}

func TestS82OldD092TaroxGrandeurDoublesItsPowerAndToughness(t *testing.T) {
	g, me, _ := d092Table(t)
	tarox := effectstest.PushCatalogPermanent(g, me.ID, "Tarox Bladewing", "Legendary Creature — Dragon", d092Tarox, false)
	g.WithWriteLock(func() { c := effectstest.FindBattlefieldCardForTest(g, tarox); c.Power, c.Toughness = 4, 3 })
	if err := g.ActivateCatalogAbility(me.ID, tarox, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("grandeur was activated with no other Tarox Bladewing in hand")
	}
	other := d092Hand(me, "Tarox Bladewing", "Legendary Creature — Dragon", d092Tarox, "{2}{R}{R}{R}")
	effectstest.B16Activate(t, g, me.ID, tarox, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{other}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePower(t, g, tarox), effectstest.EffectiveToughness(t, g, tarox); p != 8 || tough != 7 {
		t.Errorf("Tarox is %d/%d, want 8/7 (+4/+4)", p, tough)
	}
	for _, kw := range []string{"flying", "haste"} {
		if !effectstest.HasEffectiveKeyword(t, g, tarox, kw) {
			t.Errorf("Tarox has no %s", kw)
		}
	}
}

func TestS82OldD092ThunderbladeChargeDealsThreeDamage(t *testing.T) {
	g, _, opp := d092Table(t)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Thunderblade Charge", "Sorcery", d092Charge, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("life %d, want %d", opp.Life, life-3)
	}
}

func d092ChargeInGraveyard(g *game.Game, me *game.Player) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Thunderblade Charge", TypeLine: "Sorcery", ManaCost: "{1}{R}{R}", OracleID: d092Charge, Owner: me.ID, Controller: me.ID})
	})
	return id
}

func TestS82OldD092ThunderbladeChargeIsCastFreeFromTheGraveyardAfterCombatDamage(t *testing.T) {
	g, me, opp := d092Table(t)
	charge := d092ChargeInGraveyard(g, me)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.DealCombatDamage(g, me.ID, bear, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("no payment was offered")
	}
	effectstest.FloatMana(t, g, me, "{C}{C}{R}{R}{R}")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast) == nil {
		t.Fatal("paying {2}{R}{R}{R} offered no free cast")
	}
	life := opp.Life
	if err := g.CastSpell(me.ID, charge, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: game.AltCostKeyGrantedCost, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("the free cast from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("life %d, want %d after the recast", opp.Life, life-3)
	}
	if !me.Graveyard.Contains(charge) {
		t.Error("the card is not back in the graveyard after resolving")
	}
}

func TestS82OldD092ThunderbladeChargeDecliningLeavesItInTheGraveyard(t *testing.T) {
	g, me, opp := d092Table(t)
	charge := d092ChargeInGraveyard(g, me)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.DealCombatDamage(g, me.ID, bear, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(charge) {
		t.Error("the card left the graveyard without being paid for")
	}
}

func TestS82OldD092BlebScriesWhenItIsTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.CastWithAltCost(t, g, "Unblinking Bleb", "Creature — Illusion", d092Bleb, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { c := effectstest.FindBattlefieldCardForTest(g, id); c.Power, c.Toughness = 1, 3 })
	d092Give(g, me, "U", "C", "C")
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	if effectstest.ScryChoiceFor(g, me.ID) == nil {
		t.Fatal("no scry prompt after accepting")
	}
}

func TestS82OldD092BlebScriesWhenAnotherPermanentIsTurnedFaceUpAndMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Unblinking Bleb", "Creature — Illusion", d092Bleb, false)
	wheel := effectstest.CastWithAltCost(t, g, "Whetwheel", "Artifact", d092Whetwheel, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	d092Give(g, me, "C", "C", "C")
	if err := g.PerformSpecialAction(me.ID, wheel, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	if effectstest.ScryChoiceFor(g, me.ID) != nil {
		t.Error("scried after declining")
	}
}

func TestS82OldD092UtopiaMyconMakesSaprolingsAndSacrificesThemForMana(t *testing.T) {
	g, me, _ := d092Table(t)
	mycon := effectstest.PushCatalogPermanent(g, me.ID, "Utopia Mycon", "Creature — Fungus", d092Mycon, false)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, mycon).Counters = map[string]int{"spore": 3} })
	if err := g.ActivateCatalogAbility(me.ID, mycon, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("remove three spore counters: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	sap := d092FindByName(g, "Saproling")
	if sap == uuid.Nil {
		t.Fatal("no Saproling token")
	}
	if got := effects.CounterCountOn(g, mycon, "spore"); got != 0 {
		t.Errorf("%d spore counters left, want 0", got)
	}
	if err := g.ActivateManaAbility(me.ID, mycon, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{mycon}}); err == nil {
		t.Fatal("sacrificed a creature that is not a Saproling")
	}
	if err := g.ActivateManaAbility(me.ID, mycon, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{sap}}); err != nil {
		t.Fatalf("sacrifice a Saproling: %v", err)
	}
	if got := effectstest.RiderAnswerManaPicks(t, g, me.ID, "G"); got != 1 {
		t.Fatalf("%d colour picks, want 1", got)
	}
	if g.Battlefield.Contains(sap) {
		t.Error("the Saproling was not sacrificed")
	}
	if me.ManaPool.Total() != 1 {
		t.Errorf("%d mana in the pool, want 1", me.ManaPool.Total())
	}
}

func d092HasBar(g *game.Game) bool {
	for _, e := range g.ScopedEffects {
		if e.Scope == game.ScopeYourCreatures {
			return true
		}
	}
	return false
}

func d092FindByName(g *game.Game, name string) uuid.UUID {
	var id uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == name {
				id = c.InstanceID
			}
		}
	})
	return id
}

func TestS82OldD092AethermageReturnsATargetSliverAndWizardcycles(t *testing.T) {
	g, me, opp := d092Table(t)
	sliver := effectstest.B12Creature(g, opp.ID, "Test Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Test Bear", "Creature — Bear", 2, 2)
	effectstest.CastAndResolveCreature(t, g, "Vedalken Aethermage", "Creature — Vedalken Wizard", d092Aethermage)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bear}); err == nil {
			t.Fatal("a non-Sliver was a legal target")
		}
	}
	effectstest.PickCard(t, g, me.ID, sliver)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(sliver) || !opp.Hand.Contains(sliver) {
		t.Error("the Sliver did not return to its owner's hand")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("the Bear was returned")
	}
	card := d092Hand(me, "Vedalken Aethermage", "Creature — Vedalken Wizard", d092Aethermage, "{1}{U}")
	d092Give(g, me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("wizardcycling: %v", err)
	}
	if !me.Graveyard.Contains(card) {
		t.Error("the cycled card was not discarded")
	}
}

func TestS82OldD092VeilstoneAmuletBarsOpponentsFromTargetingYourCreaturesThisTurn(t *testing.T) {
	g, me, opp := d092Table(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Veilstone Amulet", "Artifact", d092Amulet, false)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	free := d092Hand(me, "Free Spell", "Sorcery", "", "")
	if err := g.CastSpell(me.ID, free, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	// The trigger resolves, then the opponent gets priority with the spell
	// still on the stack and tries Boomerang on each creature.
	for i := 0; i < 4 && len(g.StackMeta) > 0 && !d092HasBar(g); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !d092HasBar(g) {
		t.Fatal("casting a spell registered no targeting bar")
	}
	late := effectstest.B12Creature(g, me.ID, "Late", "Creature — Bear", 2, 2)
	boom := func() uuid.UUID { return d092Hand(opp, "Boomerang", "Instant", d092Boomerang, "") }
	if err := g.CastSpell(opp.ID, boom(), game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(mine)}); err == nil {
		t.Error("the opponent targeted a creature you control")
	}
	if err := g.CastSpell(opp.ID, boom(), game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(late)}); err == nil {
		t.Error("the opponent targeted a creature that arrived after the Amulet triggered")
	}
	if err := g.CastSpell(opp.ID, boom(), game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(theirs)}); err != nil {
		t.Errorf("the opponent could not target their own creature: %v", err)
	}
}

func TestS82OldD092VensersDiffusionReturnsANonlandPermanentOrASuspendedCard(t *testing.T) {
	g, me, opp := d092Table(t)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	land := effectstest.PushCatalogPermanent(g, opp.ID, "Forest", "Basic Land — Forest", "", false)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Venser's Diffusion", "Instant", d092Diffusion, effectstest.CardRefs(land)); err == nil {
		t.Fatal("targeted a land")
	}
	effectstest.CastCatalogSpell(t, g, "Venser's Diffusion", "Instant", d092Diffusion, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(bear) {
		t.Error("the creature did not return to its owner's hand")
	}
	meteor := effectstest.HandCardForTest(me, "Shivan Meteor", "Sorcery", d092Meteor)
	d092Give(g, me, "R", "R", "C")
	if err := g.PerformSpecialAction(me.ID, meteor, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	effectstest.CastCatalogSpell(t, g, "Venser's Diffusion", "Instant", d092Diffusion, effectstest.CardRefs(meteor))
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(meteor) {
		t.Error("the suspended card did not return to its owner's hand")
	}
}

func TestS82OldD092WhetwheelMillsXCardsForTwoXMana(t *testing.T) {
	g, me, opp := d092Table(t)
	wheel := effectstest.PushCatalogPermanent(g, me.ID, "Whetwheel", "Artifact", d092Whetwheel, false)
	d092Give(g, me, "C", "C", "C", "C")
	before := len(opp.Library.Cards)
	if err := g.ActivateCatalogAbility(me.ID, wheel, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("activate with X=2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - len(opp.Library.Cards); got != 2 {
		t.Errorf("%d cards milled, want 2", got)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("%d mana left: {X}{X} for X=2 is four", me.ManaPool.Total())
	}
}
