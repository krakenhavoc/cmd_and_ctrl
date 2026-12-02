package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d035_test.go — gap batch d035 (S82 OLD, #5609, Legions). Every card is
// the real catalog entry played through the engine.

const (
	d035Liege      = "d838969a-b219-4964-bc7e-df0348392bbe"
	d035Seaswift   = "268f423e-b368-4561-ae24-db0f7ca775f4"
	d035MistSliver = "d29f59a4-b956-40e0-acd4-c2560e538baf"
	d035Ultimus    = "7bf0e628-06b5-4e12-a526-a2bce08844f2"
	d035Wakecaster = "7108f2a2-1541-4bbf-aeb8-2a892a6dc337"
	d035Gourna     = "8a04fd45-6526-4c73-8b38-5e40a2380451"
	d035Patron     = "7ba8ae5b-8025-40eb-969d-38a85eefe7d6"
	d035Guide      = "75701981-b9fc-471f-a97f-e897bb3dfb77"
	d035Plated     = "89d9641c-84a4-41df-af1f-5b552305e895"
	d035Whisperer  = "dfe51046-12db-4be8-a4b4-ffa6359cac15"
)

func TestS82OldD035EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d035Liege: "Liege of the Axe", d035Seaswift: "Mistform Seaswift", d035MistSliver: "Mistform Sliver",
		d035Ultimus: "Mistform Ultimus", d035Wakecaster: "Mistform Wakecaster", d035Gourna: "Needleshot Gourna",
		d035Patron: "Patron of the Wild", d035Guide: "Planar Guide", d035Plated: "Plated Sliver",
		d035Whisperer: "Primal Whisperer",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func TestS82OldD035PrintedKeywords(t *testing.T) {
	for oracle, kw := range map[string]string{
		d035Liege: "vigilance", d035Seaswift: "flying", d035Wakecaster: "flying", d035Gourna: "reach",
		d035Ultimus: game.KeywordChangeling,
	} {
		spec, _ := effects.Lookup(oracle)
		if !slices.Contains(spec.PrintedKeywords, kw) {
			t.Errorf("%s lacks %s: %v", spec.Name, kw, spec.PrintedKeywords)
		}
	}
}

func TestS82OldD035LiegeOfTheAxeUntapsWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.S36CastFaceDown(t, g, "Liege of the Axe", "Creature — Human Soldier", d035Liege, "morph", 2, 3)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(id) })
	effectstest.MkmMPTurnFaceUp(t, g, me, id, "W", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, id); c.Tapped {
		t.Error("the Liege is still tapped after being turned face up")
	}
}

func TestS82OldD035PatronOfTheWildPumpsATargetWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 4, 4)
	id := effectstest.S36CastFaceDown(t, g, "Patron of the Wild", "Creature — Elf", d035Patron, "morph", 1, 1)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.MkmMPTurnFaceUp(t, g, me, id, "G", "C", "C")
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := effectstest.MkmMPPT(t, g, ogre); p != 7 || tt != 7 {
		t.Errorf("the target is %d/%d, want 7/7", p, tt)
	}
}

func TestS82OldD035PlatedSliverGivesEverySliverPlusZeroPlusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	plated := effectstest.PushCatalogPermanent(g, me.ID, "Plated Sliver", "Creature — Sliver", d035Plated, false)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for id, want := range map[uuid.UUID]int{plated: 2, theirs: 3, bear: 2} {
		if tt := effectstest.EffectiveToughness(t, g, id); tt != want {
			t.Errorf("toughness %d, want %d", tt, want)
		}
	}
	if p := effectstest.EffectivePower(t, g, theirs); p != 2 {
		t.Errorf("power changed to %d", p)
	}
}

func TestS82OldD035MistformUltimusIsEveryCreatureType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Plated Sliver", "Creature — Sliver", d035Plated, false)
	ultimus := effectstest.PushCatalogPermanent(g, me.ID, "Mistform Ultimus", "Legendary Creature — Illusion", d035Ultimus, false)
	// A Sliver lord's +0/+1 reaches it only if it counts as a Sliver.
	if tt := effectstest.EffectiveToughness(t, g, ultimus); tt != 2 {
		t.Errorf("toughness %d, want 2 (a Sliver for Plated Sliver)", tt)
	}
}

func TestS82OldD035PrimalWhispererGrowsPerFaceDownCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	whisperer := effectstest.B12Push(g, me.ID, "Primal Whisperer", "Creature — Elf Soldier", d035Whisperer, 2, 2)
	effectstest.AdvanceToMain(t, g)
	if p, tt := effectstest.MkmMPPT(t, g, whisperer); p != 2 || tt != 2 {
		t.Fatalf("alone it is %d/%d, want 2/2", p, tt)
	}
	effectstest.FdSeatFaceDown(g, me.ID)
	effectstest.FdSeatFaceDown(g, opp.ID)
	if p, tt := effectstest.MkmMPPT(t, g, whisperer); p != 6 || tt != 6 {
		t.Errorf("with two face-down creatures it is %d/%d, want 6/6", p, tt)
	}
}

func TestS82OldD035MistformSeaswiftBecomesTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	swift := effectstest.PushCatalogPermanent(g, me.ID, "Mistform Seaswift", "Creature — Illusion", d035Seaswift, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, swift, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	effectstest.PassPriorityAroundTable(t, g)
	got := effectstest.EffectiveSubtypes(t, g, swift)
	if !slices.Equal(got, []string{"Goblin"}) {
		t.Errorf("types %v, want only Goblin", got)
	}
}

func TestS82OldD035MistformWakecasterChangesEveryCreatureYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	caster := effectstest.PushCatalogPermanent(g, me.ID, "Mistform Wakecaster", "Creature — Illusion", d035Wakecaster, false)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("U", "U", "C", "C")...) })
	if err := g.ActivateCatalogAbility(me.ID, caster, 1, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{caster, mine} {
		if got := effectstest.EffectiveSubtypes(t, g, id); !slices.Equal(got, []string{"Elf"}) {
			t.Errorf("own creature types %v, want only Elf", got)
		}
	}
	if got := effectstest.EffectiveSubtypes(t, g, theirs); !slices.Equal(got, []string{"Bear"}) {
		t.Errorf("an opponent's creature types %v, want Bear unchanged", got)
	}
}

func TestS82OldD035MistformSliverGivesEverySliverTheAddedTypeAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Mistform Sliver", "Creature — Illusion Sliver", d035MistSliver, false)
	other := effectstest.B12Creature(g, me.ID, "Plain Sliver", "Creature — Sliver", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, other, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("a plain Sliver could not use the granted ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	effectstest.PassPriorityAroundTable(t, g)
	got := effectstest.EffectiveSubtypes(t, g, other)
	if !slices.Contains(got, "Sliver") || !slices.Contains(got, "Goblin") {
		t.Errorf("types %v, want Sliver and Goblin", got)
	}
}

func TestS82OldD035PlanarGuideExilesEveryCreatureAndReturnsThemAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	guide := effectstest.PushCatalogPermanent(g, me.ID, "Planar Guide", "Creature — Human Cleric", d035Guide, false)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("W", "C", "C", "C")...) })
	if err := g.ActivateCatalogAbility(me.ID, guide, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) || g.Battlefield.Contains(guide) {
		t.Fatal("a creature is still on the battlefield")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	var names []string
	for _, c := range g.Battlefield.Cards {
		names = append(names, c.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"My Bear", "Their Bear"}) {
		t.Errorf("battlefield %v after the end step, want both Bears back and no Guide", names)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Their Bear" && c.Controller != opp.ID {
			t.Error("their Bear returned under the wrong control")
		}
	}
}
