package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	gap7F262Charm   = "df44f8ba-ee15-4e04-af1b-4c30705d5d7f"
	gap7F262Bringer = "c6c156bc-15ae-4a99-a33d-1e7cca6ee298"
)

func TestGap7F262EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap7F262Charm:   "Kamigawa Charm",
		gap7F262Bringer: "The Bringer of the Red Beard",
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

func TestGap7F262CharmChantGainsSixAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Top", TypeLine: "Creature — Bear"})
	life, hand := me.Life, me.Hand.Size()
	effectstest.P1g3CastModal(t, g, "Kamigawa Charm", "Sorcery", gap7F262Charm, []int{0})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+6 {
		t.Errorf("life %d -> %d, want +6", life, me.Life)
	}
	// The Charm left the hand for the stack, so the one card drawn is the whole change.
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("hand grew by %d (the cast and the draw), want 1", got)
	}
}

func TestGap7F262CharmReachFindsTwoBasicsOneTappedOneToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Library.Cards = nil
	var forests []uuid.UUID
	for i := 0; i < 2; i++ {
		forests = append(forests, effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}))
	}
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear"})
	effectstest.P1g3CastModal(t, g, "Kamigawa Charm", "Sorcery", gap7F262Charm, []int{1})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOrDecline(t, g, me.ID, 0, forests)
	effectstest.AnswerOrDecline(t, g, me.ID, 1, forests)
	if !g.Battlefield.Contains(forests[0]) || !effectstest.IsTapped(g, forests[0]) {
		t.Error("the first basic did not enter the battlefield tapped")
	}
	if !me.Hand.Contains(forests[1]) {
		t.Error("the second basic did not go to hand")
	}
}

func TestGap7F262CharmTimeOfNeedFindsOnlyALegendaryCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Library.Cards = nil
	plain := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Plain Bear", TypeLine: "Creature — Bear"})
	legend := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Legend", TypeLine: "Legendary Creature — Human"})
	effectstest.P1g3CastModal(t, g, "Kamigawa Charm", "Sorcery", gap7F262Charm, []int{2})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, legend)
	if !me.Hand.Contains(legend) {
		t.Error("the legendary creature did not go to hand")
	}
	if me.Hand.Contains(plain) {
		t.Error("a nonlegendary creature was found")
	}
}

func gap7F262Red(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	g.BumpLayerVersionForTest()
	return slices.Contains(effectstest.EffectiveColors(t, g, id), "R")
}

func TestGap7F262BringerMakesRedBeardAndBuffsRedAndEquippedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	red := effectstest.PushCatalogPermanent(g, me.ID, "Red Bear", "Creature — Bear", "", false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, red)
		c.Colors, c.Power, c.Toughness = []string{"R"}, 2, 2
	})
	effectstest.CastCatalogSpell(t, g, "The Bringer of the Red Beard", "Legendary Creature — Human Warrior", gap7F262Bringer, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var beard uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me.ID && c.Name == "Red Beard" && c.IsToken() {
			beard = c.InstanceID
			if !slices.Contains(c.Colors, "R") || !c.IsArtifact() {
				t.Errorf("Red Beard is %v %q, want a red artifact", c.Colors, c.TypeLine)
			}
		}
	}
	if beard == uuid.Nil {
		t.Fatal("no Red Beard token")
	}
	if gap7F262Red(t, g, bear) {
		t.Fatal("the Bear was red before it was equipped")
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Errorf("the unequipped nonred Bear has power %d, want 2", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, red); p != 3 {
		t.Errorf("the red Bear has power %d, want 3", p)
	}
	effectstest.B06AddMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, beard, 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !gap7F262Red(t, g, bear) {
		t.Error("the equipped Bear is not red")
	}
	// Red from the Beard, +1/+0 as a red creature, +1/+0 as an equipped creature.
	if p, tt := effectstest.EffectivePTOf(t, g, bear); p != 4 || tt != 2 {
		t.Errorf("the equipped Bear is %d/%d, want 4/2", p, tt)
	}
}

func TestGap7F262BringerAnthemsIgnoreTheOpponentsCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "The Bringer of the Red Beard", "Legendary Creature — Human Warrior", gap7F262Bringer, false)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, theirs).Colors = []string{"R"} })
	g.BumpLayerVersionForTest()
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 2 {
		t.Errorf("the opponent's red creature has power %d, want 2", p)
	}
}
