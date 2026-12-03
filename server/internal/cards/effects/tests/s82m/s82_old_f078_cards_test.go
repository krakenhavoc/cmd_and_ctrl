package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f078_cards_test.go — gap7 batch f078 (S82, #6479), Unknown Event
// cards. Each test plays the real catalog entry.

const (
	f078Speedster = "1a0ff3b5-cd25-4803-a7ee-614348b4e0aa"
	f078Kitten    = "eba38613-bb48-4d96-b1c8-c87f1a1f9446"
)

func f078Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

// f078BeginCombat advances to my beginning of combat and returns the mode prompt.
func f078BeginCombat(t *testing.T, g *game.Game, me *game.Player) *game.PendingChoice {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt at the beginning of combat")
	}
	return c
}

func TestF078WileySpeedsterPumpsAndHastesAnyCreature(t *testing.T) {
	f078Full(t, f078Speedster, "The Wiley Speedster")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Wiley Speedster", "Legendary Creature — Human Artificer", f078Speedster, 3, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.AnswerMode(t, g, f078BeginCombat(t, g, me), me.ID, 0)
	effectstest.PickCard(t, g, me.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, theirs); p != 4 {
		t.Errorf("the target has power %d, want 4", p)
	}
	if !effectstest.HasKeywordOf(g, theirs, "haste") {
		t.Error("the target lacks haste")
	}
}

func TestF078WileySpeedsterPingsAnyTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Wiley Speedster", "Legendary Creature — Human Artificer", f078Speedster, 3, 2)
	life := opp.Life
	effectstest.AnswerMode(t, g, f078BeginCombat(t, g, me), me.ID, 1)
	if err := g.ResolvePickTarget(effectstest.LatestPickTarget(g, me.ID).ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
		t.Fatalf("pick the player: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life %d -> %d, want -1", life, opp.Life)
	}
}

func TestF078WileySpeedsterMakesATreasure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "The Wiley Speedster", "Legendary Creature — Human Artificer", f078Speedster, 3, 2)
	effectstest.AnswerMode(t, g, f078BeginCombat(t, g, me), me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(effectstest.S46Tokens(g, me.ID, "Treasure")); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

func TestF078SwampKittenAnimatesASwampAndPumpsLandCreaturesAndMenaceCreatures(t *testing.T) {
	f078Full(t, f078Kitten, "The Swamp Kitten")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Swamp Kitten", "Legendary Creature — Cat", f078Kitten, 2, 2)
	swamp := effectstest.PushCatalogPermanent(g, me.ID, "Swamp", "Basic Land — Swamp", "", false)
	forest := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	menace := effectstest.M3cb1Push(g, me.ID, game.Card{Name: "Brute", TypeLine: "Creature — Ogre", Power: 2, Toughness: 2, Keywords: []string{"menace"}})
	theirMenace := effectstest.M3cb1Push(g, opp.ID, game.Card{Name: "Their Brute", TypeLine: "Creature — Ogre", Power: 2, Toughness: 2, Keywords: []string{"menace"}})
	plain := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	// The Swamp is the only legal target: a Forest is not.
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		if effectstest.HasID(p.PickTargetCards, forest) {
			t.Error("a Forest is offered")
		}
		effectstest.PickCard(t, g, me.ID, swamp)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, swamp)
	if !c.IsLand() || !c.IsCreature() || !c.HasSubtype("Swamp") {
		t.Fatalf("the Swamp is %q, want a land creature that is still a Swamp", c.TypeLine)
	}
	if !c.HasColor("B") || !effectstest.HasKeywordOf(g, swamp, "menace") {
		t.Errorf("the Swamp is %v with menace=%v, want black with menace", c.Colors, effectstest.HasKeywordOf(g, swamp, "menace"))
	}
	// 0/0 base, a +1/+1 counter, and the Kitten's +1/+1 for a land creature: 2/2.
	if p, tough := effectstest.PtOf(t, g, swamp); p != 2 || tough != 2 {
		t.Errorf("the Swamp is %d/%d, want 2/2", p, tough)
	}
	if p, _ := effectstest.PtOf(t, g, menace); p != 3 {
		t.Errorf("my menace creature has power %d, want 3", p)
	}
	if p, _ := effectstest.PtOf(t, g, theirMenace); p != 2 {
		t.Errorf("their menace creature has power %d, want 2 (only mine)", p)
	}
	if p, _ := effectstest.PtOf(t, g, plain); p != 2 {
		t.Errorf("my plain creature has power %d, want 2", p)
	}
	// It stays a creature: the effect has no duration.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if c := effectstest.LayeredCard(t, g, swamp); !c.IsCreature() {
		t.Error("the Swamp stopped being a creature at end of turn")
	}
}

func TestF078SwampKittenPumpsAnOpponentsLandCreatureToo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Swamp Kitten", "Legendary Creature — Cat", f078Kitten, 2, 2)
	landCreature := effectstest.M3cb1Push(g, opp.ID, game.Card{Name: "Dryad Arbor", TypeLine: "Land Creature — Forest Dryad", Power: 1, Toughness: 1})
	if p, tough := effectstest.PtOf(t, g, landCreature); p != 2 || tough != 2 {
		t.Errorf("an opponent's land creature is %d/%d, want 2/2", p, tough)
	}
	_ = uuid.Nil
}
