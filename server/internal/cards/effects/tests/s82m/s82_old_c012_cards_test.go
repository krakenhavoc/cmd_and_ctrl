package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c012_cards_test.go — S82 older-set gap batch c012. Every test plays
// the real catalog entry through the engine.

const (
	oldC012Biomantic = "c302d64b-8026-401a-a8dd-52cf01160046"
	oldC012Ancient   = "41797e0c-94bb-42a1-81ed-ed8c6af79e80"
	oldC012Peril     = "f5a74cee-6b17-4ed4-bc05-94fac53f87d7"
	oldC012Giant     = "f71d8073-d265-4387-8d08-0b9815fd2242"
	oldC012Hatchery  = "65fb1945-ed7a-4f1b-bc6b-166cbec1d8ec"
	oldC012Retreat   = "cc0cda37-9fea-48c6-897a-45f6b84e1eae"
	oldC012Smother   = "acdf9fb0-96eb-4520-bd4b-b6480c7c9b29"
	oldC012Empath    = "0f71416c-e244-48b4-acbe-2a8ef540db0f"
	oldC012Pyro      = "794b9ddf-1660-441f-9cc2-a0f5d4d0cf22"
	oldC012Advocate  = "beaf7a85-426a-4a33-80c8-33ad01614ad3"
)

func TestOldC012EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		oldC012Biomantic, oldC012Ancient, oldC012Peril, oldC012Giant, oldC012Hatchery,
		oldC012Retreat, oldC012Smother, oldC012Empath, oldC012Pyro, oldC012Advocate,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func oldC012Activate(g *game.Game, me *game.Player, id uuid.UUID, params game.ActivateAbilityParams) error {
	params.Strict = true
	return g.ActivateCatalogAbility(me.ID, id, 0, params)
}

func TestOldC012SmotherDestroysASmallCreatureWithoutRegeneration(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	small := effectstest.B12Push(g, opp.ID, "Small", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, small).ManaCost = "{2}{G}" })
	big := effectstest.B12Push(g, opp.ID, "Big", "Creature — Giant", "", 5, 5)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, big).ManaCost = "{3}{G}" })
	effectstest.FloatForTest(g, me, "BB")
	spell := effectstest.HandCardForTest(me, "Smother", "Instant", oldC012Smother)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(big)}); err == nil {
		t.Fatal("targeted a creature with mana value 4")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(small)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(small) {
		t.Error("the small creature survived")
	}
}

func TestOldC012MagmaGiantDamagesEverythingOnEntering(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	tough := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 5)
	meLife, oppLife := me.Life, opp.Life
	effectstest.DftABCast(t, g, me, game.Card{Name: "Magma Giant", TypeLine: "Creature — Giant", OracleID: oldC012Giant, Power: 5, Toughness: 5})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the Bear survived 2 damage")
	}
	if !g.Battlefield.Contains(tough) {
		t.Error("the Wall died to 2 damage")
	}
	if me.Life != meLife-2 || opp.Life != oppLife-2 {
		t.Errorf("life %d / %d, want each player down 2", me.Life, opp.Life)
	}
}

func TestOldC012PyrotechnicsDividesFourDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := effectstest.SeatsForCombat(g)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	before := opp.Life
	targets := []game.TargetRef{
		{Kind: game.TargetCard, ID: bear},
		{Kind: game.TargetPlayer, ID: opp.ID},
	}
	spell := effectstest.HandCardForTest(me, "Pyrotechnics", "Sorcery", oldC012Pyro)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: targets, Distribution: map[uuid.UUID]int{bear: 3, opp.ID: 2}}); err == nil {
		t.Fatal("cast with a division that does not add up to 4")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: targets, Distribution: map[uuid.UUID]int{bear: 2, opp.ID: 2}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the Bear survived 2 damage")
	}
	if opp.Life != before-2 {
		t.Errorf("life %d → %d, want 2 damage", before, opp.Life)
	}
}

func TestOldC012RetreatToEmeriaOffersBothModes(t *testing.T) {
	spec, _ := effects.Lookup(oldC012Retreat)
	if len(spec.Triggered) != 1 || spec.Triggered[0].Modes == nil || len(spec.Triggered[0].Modes.Options) != 2 {
		t.Fatalf("Retreat to Emeria triggers = %+v, want one two-mode landfall", spec.Triggered)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Retreat to Emeria", "Enchantment", oldC012Retreat, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.EnterFromHand(t, g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.AdvanceUntilModePick(t, g, me.ID)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1}, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, bear); p != 3 {
		t.Errorf("Bear power %d, want 3 from the pump mode", p)
	}
	effectstest.EnterFromHand(t, g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.AdvanceUntilModePick(t, g, me.ID)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1}, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefieldByName(g, "Kor Ally", me.ID); n != 1 {
		t.Errorf("%d Kor Ally tokens, want 1 from the token mode", n)
	}
}

func TestOldC012CelestialAncientGrowsEveryCreatureOnAnEnchantmentCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ancient := effectstest.B12Push(g, me.ID, "Celestial Ancient", "Creature — Elemental", oldC012Ancient, 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Bear", 2, 2)
	effectstest.DftABCast(t, g, me, game.Card{Name: "Creature Spell", TypeLine: "Creature — Bear", Power: 1, Toughness: 1})
	if n := effectstest.CountersOn(g, bear, "+1/+1"); n != 0 {
		t.Fatalf("a creature spell put %d counters on the Bear", n)
	}
	effectstest.DftABCast(t, g, me, game.Card{Name: "Some Enchantment", TypeLine: "Enchantment"})
	for _, id := range []uuid.UUID{ancient, bear} {
		if n := effectstest.CountersOn(g, id, "+1/+1"); n != 1 {
			t.Errorf("a creature of yours has %d counters, want 1", n)
		}
	}
	if n := effectstest.CountersOn(g, foe, "+1/+1"); n != 0 {
		t.Errorf("an opponent's creature got %d counters", n)
	}
}

func TestOldC012BiomanticMasteryDrawsForEachPlayersCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a, b := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)], g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	effectstest.B12Creature(g, a.ID, "A1", "Creature — Bear", 1, 1)
	effectstest.B12Creature(g, a.ID, "A2", "Creature — Bear", 1, 1)
	effectstest.B12Creature(g, b.ID, "B1", "Creature — Bear", 1, 1)
	spell := effectstest.HandCardForTest(me, "Biomantic Mastery", "Sorcery", oldC012Biomantic)
	same := []game.TargetRef{{Kind: game.TargetPlayer, ID: a.ID}, {Kind: game.TargetPlayer, ID: a.ID}}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: same}); err == nil {
		t.Fatal("cast naming the same player twice")
	}
	before := me.Hand.Size()
	two := []game.TargetRef{{Kind: game.TargetPlayer, ID: a.ID}, {Kind: game.TargetPlayer, ID: b.ID}}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: two}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before-1+3 {
		t.Errorf("hand %d → %d, want the spell cast and three cards drawn (2 + 1)", before, got)
	}
}

func TestOldC012GravePerilDestroysANonblackCreatureAndSacrificesItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	peril := effectstest.PushCatalogPermanent(g, me.ID, "Grave Peril", "Enchantment", oldC012Peril, false)
	black := game.Card{Name: "Black Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{B}", Colors: []string{"B"}, Power: 2, Toughness: 2}
	effectstest.DftABCast(t, g, me, black)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(peril) {
		t.Fatal("a black creature set off Grave Peril")
	}
	green := game.Card{Name: "Green Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2}
	id := effectstest.DftABCast(t, g, me, green)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(peril) {
		t.Error("Grave Peril was not sacrificed")
	}
	if g.Battlefield.Contains(id) {
		t.Error("the nonblack creature was not destroyed")
	}
}

func TestOldC012OrochiHatcheryMakesASnakePerChargeCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	hatch := effectstest.PushCatalogPermanent(g, me.ID, "Orochi Hatchery", "Artifact", oldC012Hatchery, false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, hatch).Counters = map[string]int{game.CounterCharge: 3}
	})
	if err := oldC012Activate(g, me, hatch, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with no mana")
	}
	effectstest.FloatForTest(g, me, "GGGGG")
	if err := oldC012Activate(g, me, hatch, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefieldByName(g, "Snake", me.ID); n != 3 {
		t.Errorf("%d Snake tokens, want 3", n)
	}
}

func TestOldC012OrochiHatcheryEntersWithXChargeCounters(t *testing.T) {
	spec, _ := effects.Lookup(oldC012Hatchery)
	if len(spec.EntersWithCountersFromCast) != 1 || !spec.XMatters {
		t.Fatalf("Orochi Hatchery enters with %+v (XMatters %v), want X charge counters", spec.EntersWithCountersFromCast, spec.XMatters)
	}
}

func TestOldC012LlanowarEmpathKeepsACreatureOffTheTop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	top := game.Card{InstanceID: uuid.New(), Name: "Top Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(top)
	effectstest.DftABCast(t, g, me, game.Card{Name: "Llanowar Empath", TypeLine: "Creature — Elf Shaman", OracleID: oldC012Empath, Power: 2, Toughness: 2})
	for i := 0; i < 8 && effectstest.PendingOfKind(g, game.PendingChoiceScry) != nil; i++ {
		effectstest.AnswerScryKeepAll(t, g, me.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(top.InstanceID) {
		t.Error("the creature card on top of the library was not put into the hand")
	}
}

func TestOldC012SylvanAdvocateNeedsSixLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	adv := effectstest.B12Push(g, me.ID, "Sylvan Advocate", "Creature — Elf Druid Ally", oldC012Advocate, 2, 3)
	for i := 0; i < 5; i++ {
		effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	}
	if p, _ := effectstest.PtOf(t, g, adv); p != 2 {
		t.Fatalf("with five lands the Advocate has power %d, want 2", p)
	}
	effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	if p, tough := effectstest.PtOf(t, g, adv); p != 4 || tough != 5 {
		t.Errorf("with six lands the Advocate is %d/%d, want 4/5", p, tough)
	}
	creatureLand := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Manland", TypeLine: "Land Creature — Elemental", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	if p, _ := effectstest.PtOf(t, g, creatureLand); p != 3 {
		t.Errorf("a land creature has power %d, want 3", p)
	}
	other := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if p, _ := effectstest.PtOf(t, g, other); p != 2 {
		t.Errorf("a plain creature has power %d, want 2", p)
	}
}
