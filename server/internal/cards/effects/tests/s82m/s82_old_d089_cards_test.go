package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d089_cards_test.go — S82 gap batch d089 (#5594): Future Sight.
// Every test plays the real catalog entry through the engine.

const (
	d089Djinn    = "351988f0-59c6-492d-8a39-efa0329e1447"
	d089Magus    = "a035f865-b4db-4b9f-bccc-8572acd2033c"
	d089Petro    = "e6eff050-f1f6-49ce-a92e-1d1e13e51084"
	d089Nix      = "fe1a9af0-1774-4d54-b59f-f42dc8afcbe9"
	d089Crown    = "e690461b-2925-4484-b6fa-69ca1166f5a2"
	d089Scorn    = "0dc9acfb-3f8b-4a34-b44c-5cc62689904b"
	d089Plating  = "8ace3c6b-b2b3-4cd1-9828-dcb9ba5b71ae"
	d089Venom    = "4933c2a9-0ef7-4b59-8c55-faa1cb3abbc2"
	d089Cyclops  = "8bcb0f45-902d-41d6-a10c-60bc27befd30"
	d089Swath    = "9931a999-ee1b-465b-a912-9f4697a01014"
	d089Meteor   = "6cf5edd6-1ca2-46a5-83b4-7ddff590ef96"
	d089AuraType = "Enchantment — Aura"
	d089Bear     = "Creature — Bear"
)

func TestS82OldD089EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d089Djinn: "Maelstrom Djinn", d089Magus: "Magus of the Moat", d089Petro: "Muraganda Petroglyphs", d089Nix: "Nix",
		d089Crown: "Oblivion Crown", d089Scorn: "Patrician's Scorn", d089Plating: "Petrified Plating",
		d089Venom: "Pooling Venom", d089Cyclops: "Putrid Cyclops", d089Swath: "Pyromancer's Swath",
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

func d089Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func d089Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

func d089Attach(g *game.Game, owner uuid.UUID, name, oracle string, host uuid.UUID) uuid.UUID {
	aura := effectstest.PushCatalogPermanent(g, owner, name, d089AuraType, oracle, false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, aura).AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
	})
	return aura
}

func d089HandCard(p *game.Player, name, typeLine, oracle, cost string, colors ...string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost, Colors: colors, Owner: p.ID, Controller: p.ID})
	return id
}

func TestS82OldD089MaelstromDjinnGainsVanishingWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.CastWithAltCost(t, g, "Maelstrom Djinn", "Creature — Djinn", d089Djinn, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, id)
		c.Power, c.Toughness = 5, 6
	})
	d089Give(g, me, "U", "C", "C")
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effects.CounterCountOn(g, id, game.CounterTime); got != 2 {
		t.Fatalf("%d time counters, want 2", got)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effects.CounterCountOn(g, id, game.CounterTime); got != 1 {
		t.Fatalf("%d time counters after the upkeep, want 1: the gained vanishing did not run", got)
	}
}

func TestS82OldD089MagusOfTheMoatStopsCreaturesWithoutFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	walker := effectstest.B16Creature(g, me.ID, "Walker", d089Bear, 2, 2, "G")
	flyer := effectstest.Pr7bCreature(g, me.ID, "Flyer", 2, "{1}", []string{"U"}, "flying")
	effectstest.B12Push(g, opp.ID, "Magus of the Moat", "Creature — Human Wizard", d089Magus, 0, 3)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(walker, opp.ID); err == nil {
		t.Error("a creature without flying attacked under Magus of the Moat")
	}
	if err := g.DeclareAttacker(flyer, opp.ID); err != nil {
		t.Errorf("a creature with flying could not attack: %v", err)
	}
}

func TestS82OldD089PetroglyphsPumpOnlyCreaturesWithNoAbilities(t *testing.T) {
	g, me, _ := d089Table(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", d089Bear, 2, 2)
	flyer := effectstest.Pr7bCreature(g, me.ID, "Flyer", 2, "{1}", []string{"U"}, "flying")
	effectstest.B12Push(g, me.ID, "Muraganda Petroglyphs", "Enchantment", d089Petro, 0, 0)
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("vanilla bear is %d/%d, want 4/4", p, tough)
	}
	if p := effectstest.EffectivePower(t, g, flyer); p != 2 {
		t.Errorf("a creature with flying is %d power, want 2", p)
	}
}

func TestS82OldD089NixCountersASpellCastForNoMana(t *testing.T) {
	g, me, _ := d089Table(t)
	free := d089HandCard(me, "Free Spell", "Sorcery", "", "")
	if err := g.CastSpell(me.ID, free, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast free spell: %v", err)
	}
	d089Give(g, me, "U")
	effectstest.CastCatalogSpell(t, g, "Nix", "Instant", d089Nix, []game.TargetRef{{Kind: game.TargetCard, ID: free}})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.P7Countered(g, free) {
		t.Error("the spell cast for no mana was not countered")
	}
}

func TestS82OldD089NixLeavesASpellThatHadManaSpent(t *testing.T) {
	g, me, _ := d089Table(t)
	paid := d089HandCard(me, "Paid Spell", "Sorcery", "", "{1}")
	d089Give(g, me, "C")
	if err := g.CastSpell(me.ID, paid, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast paid spell: %v", err)
	}
	d089Give(g, me, "U")
	effectstest.CastCatalogSpell(t, g, "Nix", "Instant", d089Nix, []game.TargetRef{{Kind: game.TargetCard, ID: paid}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.P7Countered(g, paid) {
		t.Error("Nix countered a spell that had mana spent on it")
	}
}

func TestS82OldD089OblivionCrownGivesTheCreatureADiscardPump(t *testing.T) {
	g, me, _ := d089Table(t)
	host := effectstest.B12Creature(g, me.ID, "Host", d089Bear, 2, 2)
	d089Attach(g, me.ID, "Oblivion Crown", d089Crown, host)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, host)
	if idx < 0 {
		t.Fatal("the enchanted creature has no granted ability")
	}
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	effectstest.B16Activate(t, g, me.ID, host, idx, game.ActivateAbilityParams{Ref: ref, DiscardIDs: []uuid.UUID{pitch}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePower(t, g, host), effectstest.EffectiveToughness(t, g, host); p != 3 || tough != 3 {
		t.Errorf("after one discard the host is %d/%d, want 3/3", p, tough)
	}
	if !me.Graveyard.Contains(pitch) {
		t.Error("the discarded card is not in the graveyard")
	}
}

func TestS82OldD089PatriciansScornIsFreeOnlyAfterAnotherWhiteSpell(t *testing.T) {
	g, me, opp := d089Table(t)
	ench := effectstest.B12Push(g, opp.ID, "Some Enchantment", "Enchantment", "", 0, 0)
	scorn := d089HandCard(me, "Patrician's Scorn", "Instant", d089Scorn, "{3}{W}", "W")
	if err := g.CastSpell(me.ID, scorn, game.CastSpellParams{Strict: true, AlternativeCost: "free"}); err == nil {
		t.Fatal("the free cast was offered with no other white spell cast this turn")
	}
	white := d089HandCard(me, "White Spell", "Sorcery", "", "", "W")
	if err := g.CastSpell(me.ID, white, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast white spell: %v", err)
	}
	if err := g.CastSpell(me.ID, scorn, game.CastSpellParams{Strict: true, AlternativeCost: "free"}); err != nil {
		t.Fatalf("free cast after a white spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ench) {
		t.Error("the enchantment survived Patrician's Scorn")
	}
}

func TestS82OldD089PetrifiedPlatingPumpsAndSuspends(t *testing.T) {
	g, me, _ := d089Table(t)
	host := effectstest.B12Creature(g, me.ID, "Host", d089Bear, 2, 2)
	d089Attach(g, me.ID, "Petrified Plating", d089Plating, host)
	if p, tough := effectstest.EffectivePower(t, g, host), effectstest.EffectiveToughness(t, g, host); p != 4 || tough != 4 {
		t.Errorf("enchanted creature is %d/%d, want 4/4", p, tough)
	}
	card := effectstest.HandCardForTest(me, "Petrified Plating", d089AuraType, d089Plating)
	d089Give(g, me, "G")
	if err := g.PerformSpecialAction(me.ID, card, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if got := effects.CounterCountOn(g, card, game.CounterTime); got != 2 {
		t.Errorf("%d time counters after suspending, want 2", got)
	}
}

func TestS82OldD089PoolingVenomDrainsOnTapAndDestroysTheLand(t *testing.T) {
	g, me, opp := d089Table(t)
	land := effectstest.PushCatalogPermanent(g, opp.ID, "Swamp", "Basic Land — Swamp", "", false)
	venom := d089Attach(g, me.ID, "Pooling Venom", d089Venom, land)
	life := opp.Life
	effectstest.TapForTest(t, g, land)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("land's controller at %d life, want %d", opp.Life, life-2)
	}
	d089Give(g, me, "B", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, venom, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the enchanted land survived")
	}
}

func TestS82OldD089PutridCyclopsShrinksByTheRevealedCardsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedLibraryTop(me, "One Drop", "Creature — Bear", "{G}")
	id := effectstest.CastHoldCreature(t, g, "Putrid Cyclops", "Creature — Zombie Cyclops", d089Cyclops, 3, 3)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerScryKeepAll(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id); p != 2 || tough != 2 {
		t.Errorf("the Cyclops is %d/%d, want 2/2 (a 1-mana card on top)", p, tough)
	}
}

func TestS82OldD089PyromancersSwathAddsTwoToInstantAndSorceryDamageAndDiscardsAtEachEndStep(t *testing.T) {
	g, me, opp := d089Table(t)
	effectstest.B12Push(g, me.ID, "Pyromancer's Swath", "Enchantment", d089Swath, 0, 0)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 14)
	effectstest.CastCatalogSpell(t, g, "Shivan Meteor", "Instant", d089Meteor, effectstest.CardRefs(wall))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Error("13 damage plus 2 should have killed a 0/14")
	}
	d089HandCard(me, "Card", "Sorcery", "", "")
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(me.Hand.Cards); n != 0 {
		t.Errorf("%d cards in hand after the end step, want 0", n)
	}
}
