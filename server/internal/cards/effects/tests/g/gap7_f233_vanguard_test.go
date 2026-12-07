package testsg

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap7_f233_vanguard_test.go — the vanguards of GAP7 batch f233 (S82 #6479,
// seam S7-20, ADR 0232), each played from its real catalog entry while it
// sits in its owner's command zone.

const (
	f233Gerrard = "ca9c2d92-5629-449c-9ff8-ff3df8de7275"
	f233Gix     = "2bf0d278-4678-4c6b-b447-d4b025f9b27a"
	f233Greven  = "e4d9c50e-d248-43df-bdc3-665cbe5085ea"
	f233Hanna   = "7a416a25-56a6-4ab7-9832-4c3f2ceacc73"
	f233Karn    = "1cd1c251-a813-49d9-a8f7-5e6c977902e6"
	f233Lyna    = "b193d5df-f649-46db-ab3f-d3a16c60ca21"
	f233Maraxus = "9d00fef4-d417-4c6d-87a0-88765c3d1e97"
	f233Mirri   = "e758193b-9162-44d5-a624-74ba6f266af3"
	f233Mishra  = "5ad380b9-18e0-4613-859d-8a378c4dfebd"
	f233Multani = "7892f444-3c37-4258-b0ce-66e8337066c7"
)

func TestF233VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f233Gerrard: "Gerrard", f233Gix: "Gix", f233Greven: "Greven il-Vec", f233Hanna: "Hanna",
		f233Karn: "Karn", f233Lyna: "Lyna", f233Maraxus: "Maraxus", f233Mirri: "Mirri",
		f233Mishra: "Mishra", f233Multani: "Multani",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f233HandAfterDrawStep is the size of seat 0's hand once its draw step's
// triggers and turn-based draw have resolved.
func f233HandAfterDrawStep(t *testing.T, withVanguard bool) int {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	if withVanguard {
		effectstest.GiveVanguard(t, g, me, f233Gerrard, -4, 0)
	}
	effectstest.AdvanceToDrawStepOfSeat(t, g, 1)
	effectstest.AdvanceToDrawStepOfSeat(t, g, 0)
	before := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToMainOf(t, g, 0)
	return me.Hand.Size() - before
}

// "At the beginning of your draw step, draw an additional card." — one more
// card than the turn's own draw, on my draw step only.
func TestF233GerrardDrawsAnAdditionalCard(t *testing.T) {
	plain := f233HandAfterDrawStep(t, false)
	with := f233HandAfterDrawStep(t, true)
	if with != plain+1 {
		t.Errorf("hand grew by %d with Gerrard, by %d without; want exactly 1 more", with, plain)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f233Gerrard, -4, 0)
	effectstest.AdvanceToDrawStepOfSeat(t, g, 1)
	before := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before {
		t.Errorf("an opponent's draw step changed my hand %d → %d", before, me.Hand.Size())
	}
}

// "{3}: Return target creature card from your graveyard to your hand." — my
// own graveyard's creature cards only.
func TestF233GixReturnsACreatureCardFromYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f233Gix, -2, 18)
	dead := effectstest.PushGraveyardCardForTest(me, "Dead Bear")
	theirs := effectstest.PushGraveyardCardForTest(opp, "Their Bear")
	spell := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: spell, Name: "Old Spell", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "B", "B", "B")
	for _, id := range []uuid.UUID{theirs, spell} {
		if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: id}}}); err == nil {
			t.Fatal("a card that is not a creature card in my graveyard was a legal target")
		}
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: dead}}})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(dead) || me.Graveyard.Contains(dead) {
		t.Error("the creature card did not return to my hand")
	}
}

// "Whenever a creature you control deals damage to a creature, destroy the
// other creature. It can't be regenerated." — only my creatures' damage, only
// to a creature.
func TestF233GrevenIlVecDestroysWhatYourCreaturesDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f233Greven, -1, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 5)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 5)
	prey := effectstest.B12Creature(g, opp.ID, "Prey", "Creature — Bear", 2, 5)
	effectstest.B27Damage(g, theirs, mine, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(mine) {
		t.Fatal("an opponent's creature's damage destroyed my creature")
	}
	effectstest.Pr7Hit(t, g, mine, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(theirs) || !g.Battlefield.Contains(prey) {
		t.Fatal("damage to a player destroyed a creature")
	}
	effectstest.B27Damage(g, mine, prey, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(prey) {
		t.Error("the creature my creature damaged survived")
	}
	if !g.Battlefield.Contains(mine) {
		t.Error("my own creature was destroyed")
	}
}

// "Spells you cast cost {1} less to cast." — mine only; generic mana only.
func TestF233HannaMakesYourSpellsCostOneLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f233Hanna, 1, -5)
	effectstest.AdvanceToMainOf(t, g, 0)
	bear := func() game.Card {
		return game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2}
	}
	if err := effectstest.SocB19CastWithPool(g, me, bear(), "G", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("a {1}{G} spell was not {1} cheaper: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Elf", TypeLine: "Creature — Elf", ManaCost: "{G}", Colors: []string{"G"}, Power: 1, Toughness: 1}, "G", 0, game.CastSpellParams{}); err == nil {
		t.Fatal("a {G} spell was free")
	}
	effectstest.AdvanceToMainOf(t, g, 1)
	if err := effectstest.SocB19CastWithPool(g, opp, bear(), "G", 1, game.CastSpellParams{}); err == nil {
		t.Fatal("an opponent's spell was {1} cheaper")
	}
}

// "Each noncreature artifact you control is an artifact creature with power
// and toughness each equal to its mana value." — mine only; a creature
// artifact keeps its own.
func TestF233KarnAnimatesNoncreatureArtifacts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f233Karn, 1, 6)
	rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID,
	})
	golem := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Own Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{5}", Power: 1, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Their Rock", TypeLine: "Artifact", ManaCost: "{4}", Owner: opp.ID, Controller: opp.ID,
	})
	g.BumpLayerVersionForTest()
	if p, tough := effectstest.EffectivePTOf(t, g, rock); p != 3 || tough != 3 {
		t.Errorf("a mana value 3 artifact is %d/%d, want 3/3", p, tough)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, rock); !slices.Contains(c.Effective().Types, "Creature") {
		t.Error("my noncreature artifact is not a creature")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, golem); p != 1 || tough != 2 {
		t.Errorf("an artifact creature is %d/%d, want its own 1/2", p, tough)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, theirs); slices.Contains(c.Effective().Types, "Creature") {
		t.Error("an opponent's artifact is a creature")
	}
}

// "Creatures you control have shadow." — mine only.
func TestF233LynaGivesShadow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f233Lyna, 2, -4)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if !effectstest.HasKeywordOnBattlefield(t, g, mine, "shadow") || effectstest.HasKeywordOnBattlefield(t, g, theirs, "shadow") {
		t.Error("shadow is not on exactly my creature")
	}
}

// "Creatures you control get +1/+0." — mine only.
func TestF233MaraxusPumpsYourCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f233Maraxus, 1, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 3 || tough != 2 {
		t.Errorf("my creature is %d/%d, want 3/2", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("an opponent's creature is %d/%d, want 2/2", p, tough)
	}
}

// "If a basic land you control is tapped for mana, it produces mana of a color
// of your choice instead of any other type." — a Swamp pays {G}; a nonbasic
// land is unchanged.
func TestF233MirriLetsBasicLandsMakeAnyColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f233Mirri, 0, 5)
	effectstest.ToMainForCost(t, g)
	swamp := effectstest.FreeSpellPermanent(g, me.ID, "Swamp", "Basic Land — Swamp")
	spell := effectstest.HandCardFull(me, "Green Test", "Sorcery", "{G}", "", []string{"G"})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("a {G} spell paid with only a Swamp under Mirri: %v", err)
	}
	if c, _ := g.LookupCardForEffect(swamp); !c.Tapped {
		t.Error("the Swamp should have been tapped to pay")
	}
	waste := effectstest.FreeSpellPermanent(g, me.ID, "Wastes Test", "Land")
	spell2 := effectstest.HandCardFull(me, "Green Test 2", "Sorcery", "{G}", "", []string{"G"})
	if err := g.CastSpell(me.ID, spell2, game.CastSpellParams{Strict: true, AutoTap: true}); err == nil {
		if c, _ := g.LookupCardForEffect(waste); c.Tapped {
			t.Error("a nonbasic land should not have paid {G}")
		}
	}
}

// "If a creature you control would deal damage, it deals double that damage
// instead." — mine only, and not a noncreature source's.
func TestF233MishraDoublesYourCreaturesDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f233Mishra, 0, -3)
	mine := effectstest.Pr7Creature(g, me.ID, "My Dragon", 3, "R")
	theirs := effectstest.Pr7Creature(g, opp.ID, "Their Dragon", 3, "R")
	third := g.Seats[2]
	life := third.Life
	effectstest.Pr7Hit(t, g, mine, third.ID, 3)
	if third.Life != life-6 {
		t.Errorf("my creature's 3 damage: life %d → %d, want -6", life, third.Life)
	}
	life = third.Life
	effectstest.Pr7Hit(t, g, theirs, third.ID, 3)
	if third.Life != life-3 {
		t.Errorf("an opponent's creature's 3 damage: life %d → %d, want -3", life, third.Life)
	}
	life = third.Life
	effectstest.BoltFrom(t, g, me, third.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if third.Life != life-3 {
		t.Errorf("a Bolt I cast: life %d → %d, want -3", life, third.Life)
	}
	// Damage to a creature is doubled too.
	toughOne := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
	effectstest.B27Damage(g, mine, toughOne, 2)
	if got := effectstest.DamageMarkedOn(g, toughOne); got != 4 {
		t.Errorf("%d damage marked, want 4", got)
	}
}

// "Creatures you control get +X/+0, where X is the number of cards in your
// hand." — mine only, live.
func TestF233MultaniPumpsByCardsInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f233Multani, -3, -2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.D2dSetHand(me, 4)
	g.BumpLayerVersionForTest()
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 6 || tough != 2 {
		t.Errorf("with 4 cards in hand my creature is %d/%d, want 6/2", p, tough)
	}
	effectstest.D2dSetHand(me, 1)
	g.BumpLayerVersionForTest()
	if p, _ := effectstest.EffectivePTOf(t, g, mine); p != 3 {
		t.Errorf("with 1 card in hand my creature has power %d, want 3", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 2 {
		t.Errorf("an opponent's creature has power %d, want 2", p)
	}
}
