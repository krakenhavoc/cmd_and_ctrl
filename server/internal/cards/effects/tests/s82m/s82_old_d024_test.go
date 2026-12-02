package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d024_test.go — Odyssey, gap batch d024 (#5613).

const (
	oldD024Volley    = "47860e92-e86a-49f2-80e3-fd144de08b4d"
	oldD024Angel     = "bf169a7a-e3cf-44b2-83eb-c2597bcf22d9"
	oldD024Whip      = "8c5a6c0e-53a3-4fc4-bb6e-c52f4d0e9490"
	oldD024Mongrel   = "e9441ab3-7a17-4f9b-a873-e5e82f6e9690"
	oldD024Words     = "cff1b9bb-2a4c-4522-94a4-a674f942e376"
	oldD024Assassin  = "7d8af783-e73f-49ce-bcdb-ba55e1650481"
	oldD024Cannibal  = "baab3245-6616-4a4a-a168-3215a7878073"
	oldD024Zoologist = "878e4e3b-c546-4174-906e-6fe8e64d9d41"
)

func oldD024Fill(g *game.Game, p *game.Player, n int) { effectstest.BlbMPFillGraveyard(g, p, n) }

func TestOldD024CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD024Volley: "Volley of Boulders", oldD024Angel: "Wayward Angel", oldD024Whip: "Whipkeeper",
		oldD024Mongrel: "Wild Mongrel", oldD024Words: "Words of Wisdom", oldD024Assassin: "Zombie Assassin",
		oldD024Cannibal: "Zombie Cannibal", oldD024Zoologist: "Zoologist",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func TestOldD024VolleyOfBouldersDividesSixAndHasFlashback(t *testing.T) {
	spec, _ := effects.Lookup(oldD024Volley)
	found := false
	for _, ac := range spec.AlternativeCosts {
		if ac.Key == "flashback" {
			found = true
		}
	}
	if !found {
		t.Error("no flashback")
	}
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Ox", 1, 9)
	life := opp.Life
	effectstest.D1658Cast(t, g, "Volley of Boulders", "Sorcery", oldD024Volley, game.CastSpellParams{
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: a}, {Kind: game.TargetPlayer, ID: opp.ID}},
		Distribution: map[uuid.UUID]int{a: 2, opp.ID: 4},
	})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DamageOn(t, g, a) != 2 || opp.Life != life-4 {
		t.Errorf("damage %d to the creature and %d to the player, want 2 and 4", effectstest.DamageOn(t, g, a), life-opp.Life)
	}
}

func TestOldD024WaywardAngelAtThreshold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	angel := effectstest.B12Push(g, me.ID, "Wayward Angel", "Creature — Angel Horror", oldD024Angel, 4, 4)
	if p, tough := effectstest.PtOf(t, g, angel); p != 4 || tough != 4 {
		t.Fatalf("below threshold got %d/%d", p, tough)
	}
	oldD024Fill(g, me, 7)
	if p, tough := effectstest.PtOf(t, g, angel); p != 7 || tough != 7 {
		t.Errorf("at threshold got %d/%d, want 7/7", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, angel, "trample") {
		t.Error("no trample at threshold")
	}
	cols := effectstest.EffectiveColors(t, g, angel)
	if len(cols) != 1 || (cols[0] != "B" && cols[0] != "black") {
		t.Errorf("colors %v, want black only", cols)
	}
	other := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Ox", 1, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, me.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(other) {
		t.Error("the upkeep sacrifice did not happen")
	}
}

func TestOldD024WhipkeeperDealsTheDamageAlreadyDealt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	whip := effectstest.PushCatalogPermanent(g, me.ID, "Whipkeeper", "Creature — Dwarf", oldD024Whip, false)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Ox", 1, 9)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(whip, victim, 2) })
	if err := g.ActivateCatalogAbility(me.ID, whip, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageOn(t, g, victim); got != 4 {
		t.Errorf("damage %d, want 2 + 2", got)
	}
}

func TestOldD024WildMongrelDiscardsToGrowAndChangeColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	dog := effectstest.PushCatalogPermanent(g, me.ID, "Wild Mongrel", "Creature — Dog", oldD024Mongrel, false)
	card := effectstest.RfdHandCard(me, "Spare", "Sorcery", "", "", 0, 0)
	if err := g.ActivateCatalogAbility(me.ID, dog, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(card) {
		t.Error("not discarded")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, dog); p != 2 || tough != 2 {
		t.Errorf("got %d/%d, want 2/2 (harness 1/1 +1/+1)", p, tough)
	}
	cols := effectstest.EffectiveColors(t, g, dog)
	if len(cols) != 1 || (cols[0] != "R" && cols[0] != "red") {
		t.Errorf("colors %v, want red only", cols)
	}
}

func TestOldD024WordsOfWisdomDrawsTwoThenEveryoneElseOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Hand.Size()
	}
	effectstest.CastCatalogSpell(t, g, "Words of Wisdom", "Instant", oldD024Words, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := before[p.ID] + 1
		if p.ID == me.ID {
			want = before[p.ID] + 2 // two drawn; the spell entered and left the hand
		}
		if p.Hand.Size() != want {
			t.Errorf("%s hand %d, want %d", p.Name, p.Hand.Size(), want)
		}
	}
}

func TestOldD024ZombieAssassinExilesItselfAndTwoCardsToDestroyANonblackCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	za := effectstest.PushCatalogPermanent(g, me.ID, "Zombie Assassin", "Creature — Zombie Assassin", oldD024Assassin, false)
	oldD024Fill(g, me, 2)
	var pick []uuid.UUID
	for _, c := range me.Graveyard.Cards {
		pick = append(pick, c.InstanceID)
	}
	victim := effectstest.SeedColoredCreature(g, opp.ID, "Victim", []string{"G"}, 0)
	if err := g.ActivateCatalogAbility(me.ID, za, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: pick,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) || g.Battlefield.Contains(za) {
		t.Error("the victim survived or the Assassin stayed")
	}
	if me.Graveyard.Size() != 0 {
		t.Errorf("graveyard has %d cards, want the two exiled", me.Graveyard.Size())
	}
}

func TestOldD024ZombieCannibalMayExileACardFromThatPlayersGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	z := effectstest.B12Push(g, me.ID, "Zombie Cannibal", "Creature — Zombie", oldD024Cannibal, 1, 1)
	mine := uuid.New()
	theirs := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: mine, Name: "Mine", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		opp.Graveyard.PushTop(game.Card{InstanceID: theirs, Name: "Theirs", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	})
	effectstest.DealCombatDamageToPlayer(g, z, opp.ID, 1)
	effectstest.AnswerTriggerTargets(t, g, me.ID, theirs)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(theirs) {
		t.Error("the card was not exiled")
	}
	if !me.Graveyard.Contains(mine) {
		t.Error("the controller's own graveyard was touched")
	}
}

func TestOldD024ZoologistPutsACreatureOntoTheBattlefieldOrAGraveyard(t *testing.T) {
	for _, creature := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		z := effectstest.PushCatalogPermanent(g, me.ID, "Zoologist", "Creature — Human Druid", oldD024Zoologist, false)
		typ := "Sorcery"
		if creature {
			typ = effectstest.TestCreatureTypeLine
		}
		top := effectstest.SeedLibraryTop(me, "Top", typ, "")
		effectstest.FloatForTest(g, me, "GGGG")
		if err := g.ActivateCatalogAbility(me.ID, z, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if creature && !g.Battlefield.Contains(top) {
			t.Error("a creature card did not enter the battlefield")
		}
		if !creature && !me.Graveyard.Contains(top) {
			t.Error("a noncreature card did not go to the graveyard")
		}
	}
}
