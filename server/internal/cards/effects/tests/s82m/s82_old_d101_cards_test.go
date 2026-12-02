package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d101_cards_test.go — Time Spiral, gap batch d101 (#5596, S82). Every
// test plays the real catalog entry through the engine.

const (
	d101ShellDweller = "481e3a30-fbe9-4ed3-a982-8a73f0dca33b"
	d101Thelon       = "c673b7b0-c1e7-4bcd-8fe0-66d83f22ecb9"
	d101Goblin       = effects.ThickSkinnedGoblinOracleID
	d101ThunderTotem = "89560e1c-b7fb-46b7-955e-647e3ae9091b"
	d101Clutch       = "64296644-70f3-4698-923f-0794fe5d0d2b"
	d101TruthOrTale  = "10674c2f-7920-4505-b8d5-e96f3da1cda3"
	d101VampSliver   = "448037c0-20b5-4ca4-9d8f-2702b4697127"
	d101VensersSlvr  = "54d65915-3833-4e4d-a066-37ae9507846f"
	d101Lemures      = "738d8d1c-4ceb-4115-89e1-1f2149fb4f5f"
	d101Husher       = "cdb1f944-a5ac-4683-a4eb-eebb82feea8d"
)

func TestD101EveryCardIsRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Thallid Shell-Dweller": d101ShellDweller, "Thelon of Havenwood": d101Thelon,
		"Thick-Skinned Goblin": d101Goblin, "Thunder Totem": d101ThunderTotem,
		"Traitor's Clutch": d101Clutch, "Truth or Tale": d101TruthOrTale,
		"Vampiric Sliver": d101VampSliver, "Venser's Sliver": d101VensersSlvr,
		"Viscid Lemures": d101Lemures, "Voidmage Husher": d101Husher,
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

func d101Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	return g, me, opp
}

func TestD101ShellDwellerSpendsThreeSporesOnASaproling(t *testing.T) {
	g, me, _ := d101Table(t)
	dweller := effectstest.B12Push(g, me.ID, "Thallid Shell-Dweller", "Creature — Fungus", d101ShellDweller, 0, 5)
	if !effectstest.HasEffectiveKeyword(t, g, dweller, "defender") {
		t.Error("the Shell-Dweller lacks defender")
	}
	if err := g.ActivateCatalogAbility(me.ID, dweller, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with no spore counters")
	}
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(dweller, effects.S82OldB853SporeCounter, 3) })
	if err := g.ActivateCatalogAbility(me.ID, dweller, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, dweller, effects.S82OldB853SporeCounter); got != 0 {
		t.Errorf("spore counters left %d, want 0", got)
	}
	if n := effectstest.B43TokensNamed(g, me.ID, "Saproling"); n != 1 {
		t.Errorf("Saprolings %d, want 1", n)
	}
}

func TestD101ThelonPumpsEachFungusBySporesAndSpreadsThem(t *testing.T) {
	g, me, opp := d101Table(t)
	thelon := effectstest.B12Push(g, me.ID, "Thelon of Havenwood", "Legendary Creature — Elf Druid", d101Thelon, 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Fungus", "Creature — Fungus", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Fungus", "Creature — Fungus", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		_ = g.AddCounterForEffect(theirs, effects.S82OldB853SporeCounter, 2)
		_ = g.AddCounterForEffect(bear, effects.S82OldB853SporeCounter, 2)
	})
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 3 || tough != 3 {
		t.Errorf("their Fungus with two spores is %d/%d, want 3/3", p, tough)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Errorf("a non-Fungus with spore counters is power %d, want 2", p)
	}
	if err := g.ActivateCatalogAbility(me.ID, thelon, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with no Fungus card in a graveyard")
	}
	dead := effectstest.PushToGraveyard(g, opp, game.Card{Name: "Dead Fungus", TypeLine: "Creature — Fungus"})
	effectstest.FloatMana(t, g, me, "{B}{G}")
	if err := g.ActivateCatalogAbility(me.ID, thelon, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{dead}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, mine, effects.S82OldB853SporeCounter); got != 1 {
		t.Errorf("my Fungus has %d spore counters, want 1", got)
	}
	if got := effectstest.CounterCount(g, theirs, effects.S82OldB853SporeCounter); got != 3 {
		t.Errorf("their Fungus has %d spore counters, want 3", got)
	}
	if got := effectstest.CounterCount(g, bear, effects.S82OldB853SporeCounter); got != 2 {
		t.Errorf("the Bear has %d spore counters, want 2 (it is no Fungus)", got)
	}
}

func TestD101ThickSkinnedGoblinWaivesEchoToZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	effectstest.SeatEchoCard(g, me.ID, "Thick-Skinned Goblin", "Creature — Goblin Shaman")
	pat := effectstest.SeatEchoCard(g, me.ID, "Acridian", "Creature — Test")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.EchoPrompt(g, me.ID)
	if p == nil {
		t.Fatal("no echo prompt")
	}
	if p.PayCost != "{0}" {
		t.Fatalf("echo cost = %q, want {0} with Thick-Skinned Goblin in play", p.PayCost)
	}
	if err := g.ResolvePayUnless(p.ID, me.ID, true); err != nil {
		t.Fatalf("pay {0}: %v", err)
	}
	if _, ok := effectstest.BattlefieldCard(g, pat); !ok {
		t.Error("the creature was sacrificed after its echo was paid")
	}
}

func TestD101ThickSkinnedGoblinOnlyHelpsItsControllersPermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, other := g.Seats[1], g.Seats[2]
	effectstest.SeatEchoCard(g, other.ID, "Thick-Skinned Goblin", "Creature — Goblin Shaman")
	effectstest.SeatEchoCard(g, me.ID, "Acridian", "Creature — Test")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.EchoPrompt(g, me.ID)
	if p == nil || p.PayCost != "{1}{G}" {
		t.Fatalf("an opponent's Goblin changed the echo prompt: %+v", p)
	}
}

func TestD101ThickSkinnedGoblinGainsProtectionFromRed(t *testing.T) {
	g, me, _ := d101Table(t)
	gob := effectstest.B12Push(g, me.ID, "Thick-Skinned Goblin", "Creature — Goblin Shaman", d101Goblin, 2, 1)
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.ActivateCatalogAbility(me.ID, gob, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, gob, "protection from red") {
		t.Error("the Goblin lacks protection from red")
	}
}

func d101AnimateTotem(t *testing.T, name, oracle, mana string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, _ := d101Table(t)
	id := effectstest.B12Push(g, me.ID, name, "Artifact", oracle, 0, 0)
	effectstest.FloatMana(t, g, me, mana)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, id
}

func TestD101ThunderTotemBecomesAFlyingFirstStriker(t *testing.T) {
	g, _, id := d101AnimateTotem(t, "Thunder Totem", d101ThunderTotem, "{C}{W}{W}")
	c := effectstest.LayeredCard(t, g, id)
	if !c.IsCreature() || !c.HasSubtype("Spirit") || !c.HasColor("W") || c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Errorf("Thunder Totem is %q %d/%d, want a 2/2 white Spirit creature", c.TypeLine, c.CurrentPower(), c.CurrentToughness())
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "flying") || !effectstest.HasEffectiveKeyword(t, g, id, "first strike") {
		t.Error("Thunder Totem lacks flying or first strike")
	}
}

func TestD101TraitorsClutchBlackensPumpsAndGrantsShadow(t *testing.T) {
	g, me, opp := d101Table(t)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Traitor's Clutch", "Instant", d101Clutch, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, bear)
	if c.CurrentPower() != 3 || c.CurrentToughness() != 2 || !c.HasColor("B") {
		t.Errorf("the Bear is %d/%d black=%v, want 3/2 black", c.CurrentPower(), c.CurrentToughness(), c.HasColor("B"))
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "shadow") {
		t.Error("the Bear lacks shadow")
	}
	// Flashback {1}{B}.
	id := effectstest.SeedGraveyardCard(t, g, "Traitor's Clutch", "Instant", d101Clutch)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "flashback", Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("flashback cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(id) {
		t.Error("the flashed-back spell is not exiled")
	}
	if p := effectstest.LayeredCard(t, g, bear).CurrentPower(); p != 4 {
		t.Errorf("the Bear has power %d after two Clutches, want 4", p)
	}
}

func TestD101VampiricSliverGrowsAnySliverWhoseVictimDies(t *testing.T) {
	g, me, opp := d101Table(t)
	effectstest.B12Push(g, me.ID, "Vampiric Sliver", "Creature — Sliver", d101VampSliver, 3, 3)
	theirs := effectstest.TspB1Sliver(g, opp.ID, "Their Sliver", 2, 2)
	runt := effectstest.PushVanillaCreature(g, me.ID, "Runt", 1, 1)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureKeyedForEffect(theirs, runt, 2, game.KeyedTail{}) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, theirs, game.CounterPlusOne); got != 1 {
		t.Errorf("their Sliver has %d +1/+1 counters after its victim died, want 1", got)
	}
}

func TestD101ViscidLemuresShrinksAndGainsSwampwalk(t *testing.T) {
	g, me, _ := d101Table(t)
	lem := effectstest.B12Push(g, me.ID, "Viscid Lemures", "Creature — Spirit", d101Lemures, 4, 3)
	if err := g.ActivateCatalogAbility(me.ID, lem, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, lem); p != 3 || tough != 3 {
		t.Errorf("Viscid Lemures is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, lem, "swampwalk") {
		t.Error("Viscid Lemures lacks swampwalk")
	}
}

func TestD101VoidmageHusherCountersAnActivatedAbility(t *testing.T) {
	g, me, _ := d101Table(t)
	lem := effectstest.B12Push(g, me.ID, "Viscid Lemures", "Creature — Spirit", d101Lemures, 4, 3)
	if err := g.ActivateCatalogAbility(me.ID, lem, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.CastCatalogSpell(t, g, "Voidmage Husher", "Creature — Human Wizard", d101Husher, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, lem); p != 4 {
		t.Errorf("Viscid Lemures has power %d, want 4: its ability should have been countered", p)
	}
	if effectstest.HasEffectiveKeyword(t, g, lem, "swampwalk") {
		t.Error("the countered ability still gave swampwalk")
	}
}

func TestD101VoidmageHusherMayReturnWhenYouCastASpell(t *testing.T) {
	g, me, opp := d101Table(t)
	husher := effectstest.B12Push(g, me.ID, "Voidmage Husher", "Creature — Human Wizard", d101Husher, 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Traitor's Clutch", "Instant", d101Clutch, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(husher) {
		t.Error("the Husher did not return to its owner's hand")
	}
}

func TestD101TruthOrTaleSplitsAndPutsOneCardInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	revealed := effectstest.SeedFactOrFictionLibrary(me, "TT One", "TT Two", "TT Three", "TT Four", "TT Five")
	hand, lib := me.Hand.Size(), me.Library.Size()
	effectstest.CastCatalogSpell(t, g, "Truth or Tale", "Instant", d101TruthOrTale, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	split := effectstest.LatestRevealPickFor(g, me.ID)
	if split == nil {
		t.Fatalf("the caster separates the piles: %+v", g.PendingChoices)
	}
	if err := g.ResolveRevealPick(split.ID, me.ID, revealed[:2]); err != nil {
		t.Fatalf("ResolveRevealPick: %v", err)
	}
	// The opponent takes the pile of two (the first option).
	effectstest.AnswerOptionPick(t, g, opp.ID, 0)
	pick := effectstest.LatestChooseCards(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 2 {
		t.Fatalf("the caster picks from the two cards of the chosen pile: %+v", pick)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{revealed[1]}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	order := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if order == nil {
		t.Fatal("no order prompt for the cards on the bottom")
	}
	if len(order.ScryCards) != 4 {
		t.Errorf("%d cards to put on the bottom, want 4 (one of the chosen pile and all three of the other)", len(order.ScryCards))
	}
	if err := g.ResolvePutInLibrary(order.ID, me.ID, order.ScryCards, nil); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 || !me.Hand.Contains(revealed[1]) {
		t.Errorf("hand %d, want %d with the picked card in it", me.Hand.Size(), hand+1)
	}
	if me.Library.Size() != lib-1 {
		t.Errorf("library %d, want %d", me.Library.Size(), lib-1)
	}
}
