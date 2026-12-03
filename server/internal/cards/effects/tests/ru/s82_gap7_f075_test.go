package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	gap7F075Keeper    = "72020878-cc20-4cc4-8a74-225203e6a9df"
	gap7F075Zatcatl   = "7b85a1a9-b52b-4a97-a21c-d82475ac8127"
	gap7F075Scientist = "258e4da4-e7fd-4049-92df-e5433b9f0ce9"
)

func TestGap7F075EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap7F075Keeper:    "The Keeper of Four Scythes",
		gap7F075Zatcatl:   "The Massive Zatcatl",
		gap7F075Scientist: "The Marvelous Scientist",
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

func TestGap7F075KeeperMakesFourScythesAndBuffsEquippedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	other := effectstest.PushVanillaCreature(g, me.ID, "Other Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "The Keeper of Four Scythes", "Legendary Creature — Human Wizard", gap7F075Keeper, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var scythes []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me.ID && c.Name == "Scythe" && c.IsToken() {
			scythes = append(scythes, c.InstanceID)
		}
	}
	if len(scythes) != 4 {
		t.Fatalf("%d Scythe tokens, want 4", len(scythes))
	}
	effectstest.B06AddMana(me, "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, scythes[0], 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.BumpLayerVersionForTest()
	// +1/+1 from the Scythe and +1/+1 from The Keeper's anthem for equipped creatures.
	if p, tt := effectstest.EffectivePTOf(t, g, bear); p != 4 || tt != 4 {
		t.Errorf("the equipped Bear is %d/%d, want 4/4", p, tt)
	}
	if p, tt := effectstest.EffectivePTOf(t, g, other); p != 2 || tt != 2 {
		t.Errorf("the unequipped Bear is %d/%d, want 2/2", p, tt)
	}
}

func TestGap7F075ZatcatlDrawsOnCreatureSpellsAndTapsThreeForGreen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	zat := effectstest.PushCatalogPermanent(g, me.ID, "The Massive Zatcatl", "Legendary Creature — Elf Cat Wizard", gap7F075Zatcatl, true)
	a := effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "Bear B", 2, 2)
	if err := g.ActivateManaAbility(me.ID, zat, 0, game.ManaAbilityParams{TapIDs: []uuid.UUID{a, b}}); err == nil {
		t.Fatal("two creatures paid a three-creature cost")
	}
	effectstest.AssertTapped(t, g, false, a, b, zat)
	effectstest.ActivateManaFor(t, g, me.ID, zat, 0, game.ManaAbilityParams{TapIDs: []uuid.UUID{a, b, zat}})
	effectstest.AssertTapped(t, g, true, a, b, zat)
	if got := me.ManaPool.Total(); got != 3 {
		t.Errorf("mana pool %d, want {G}{G}{G}", got)
	}

	hand := len(me.Hand.Cards)
	effectstest.CastWithCost(t, g, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	effectstest.PassPriorityAroundTable(t, g)
	// The creature spell left the hand for the stack and the trigger drew a card.
	if got := len(me.Hand.Cards) - hand; got != 1 {
		t.Errorf("hand grew by %d (the cast and the draw), want 1", got)
	}
}

func TestGap7F075ScientistCosplaySetsBasePTToTheSpellsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := gap7F075CastScientist(t, g, "Cosplay")
	effectstest.CastWithCost(t, g, "Big Bear", "Creature — Bear", "{3}{G}", "")
	effectstest.PassPriorityAroundTable(t, g)
	g.BumpLayerVersionForTest()
	if p, tt := effectstest.EffectivePTOf(t, g, id); p != 4 || tt != 4 {
		t.Errorf("after a mana value 4 creature spell it is %d/%d, want 4/4", p, tt)
	}
	// A noncreature spell does nothing in Cosplay mode.
	before := opp.Life
	effectstest.CastWithCost(t, g, "Zap", "Instant", "{R}", "")
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before {
		t.Error("the Science trigger ran in Cosplay mode")
	}
	_ = me
}

func TestGap7F075ScientistScienceDamagesEachOpponentPerInstantOrSorcery(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := gap7F075CastScientist(t, g, "Science")
	before := opp.Life
	effectstest.CastWithCost(t, g, "Zap", "Instant", "{R}", "")
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - opp.Life; got != 2 {
		t.Errorf("opponent lost %d, want 2", got)
	}
	effectstest.CastWithCost(t, g, "Big Bear", "Creature — Bear", "{3}{G}", "")
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - opp.Life; got != 2 {
		t.Errorf("opponent lost %d after a creature spell, want still 2", got)
	}
	g.BumpLayerVersionForTest()
	if p, tt := effectstest.EffectivePTOf(t, g, id); p == 4 && tt == 4 {
		t.Error("the Cosplay trigger ran in Science mode")
	}
}

// gap7F075CastScientist casts The Marvelous Scientist and answers its
// as-enters choice with word.
func gap7F075CastScientist(t *testing.T, g *game.Game, word string) uuid.UUID {
	t.Helper()
	active := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.CastCatalogSpell(t, g, "The Marvelous Scientist", "Legendary Creature — Human Wizard", gap7F075Scientist, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerAnchorWord(t, g, active.ID, word)
	if got := g.ChosenOptionOf(id); got != word {
		t.Fatalf("The Marvelous Scientist chose %q, want %q", got, word)
	}
	return id
}

func TestGap7F075KeeperHasEchoAtItsControllersUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	id := effectstest.SeatEchoCard(g, me.ID, "The Keeper of Four Scythes", "Legendary Creature — Human Wizard")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if effectstest.TriggerOnStack(g, id) == nil {
		t.Fatal("echo did not trigger")
	}
}
