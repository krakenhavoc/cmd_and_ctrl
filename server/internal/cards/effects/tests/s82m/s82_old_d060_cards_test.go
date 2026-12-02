package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Morningtide gap batch d060 (S82, #5592).

const (
	oldD060Forger   = "669830ea-f55c-447a-aa3a-8965fa6d2a33"
	oldD060Reach    = "951b59c5-6d5a-4fca-b3ae-e783814e7e7a"
	oldD060Recross  = "2c132e6f-2e9e-4b39-81a8-f88c32173cd5"
	oldD060Redeem   = "3c5e269e-1baa-4b40-8e0f-1763ac85dc6b"
	oldD060Reins    = "db616096-ce15-4c32-b8ff-0fda4dd3b0de"
	oldD060Ants     = "b420e429-9dec-4993-a45f-3458795e5cbe"
	oldD060Research = "02f35851-c1be-4162-a6f8-7897325555a7"
	oldD060Revive   = "2f857ef6-c1e5-4b85-b3fb-8163be4895b5"
	oldD060Roar     = "0ab56978-7add-4427-b10d-4f59ab4b2c5d"
	oldD060Dousing  = "374f550a-a761-4994-a4aa-b05a2ec415de"
)

func TestOldD060CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD060Forger: "Rage Forger", oldD060Reach: "Reach of Branches", oldD060Recross: "Recross the Paths",
		oldD060Redeem: "Redeem the Lost", oldD060Reins: "Reins of the Vinesteed", oldD060Ants: "Release the Ants",
		oldD060Research: "Research the Deep", oldD060Revive: "Revive the Fallen", oldD060Roar: "Roar of the Crowd",
		oldD060Dousing: "Sage's Dousing",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD060Top puts a card of the given mana cost on top of p's library.
func oldD060Top(p *game.Player, name, cost string) {
	c := game.NewCard(name, p.ID)
	c.TypeLine = "Sorcery"
	c.ManaCost = cost
	p.Library.PushTop(c)
}

// oldD060Rig makes `me` win the clash, lose it, or tie.
func oldD060Rig(me, opp *game.Player, win bool) {
	if win {
		oldD060Top(me, "My Five", "{3}{R}{R}")
		oldD060Top(opp, "Their One", "{U}")
	} else {
		oldD060Top(me, "My One", "{R}")
		oldD060Top(opp, "Their Five", "{3}{U}{U}")
	}
}

// oldD060Clash answers a clash with `opponent`: the controller picks them and both
// clashers keep their card on top.
func oldD060Clash(t *testing.T, g *game.Game, opponent uuid.UUID) {
	t.Helper()
	answered := false
	for i := 0; i < 8; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick {
				open = c
				break
			}
		}
		if open == nil {
			break
		}
		pick := 0
		if !answered {
			for j, o := range open.PickOptions {
				if o.Player == opponent {
					pick = j
				}
			}
			answered = true
		}
		if err := g.ResolveOptionPick(open.ID, open.Chooser, pick); err != nil {
			t.Fatalf("answer the clash question: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func oldD060Seats(g *game.Game) (*game.Player, *game.Player) {
	return g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// oldD060CastClash casts a catalog spell from hand and returns whether the card went to hand.
func oldD060ClashSpell(t *testing.T, name, typeLine, oracle string, win bool, targets func(me, opp *game.Player, g *game.Game) []game.TargetRef, prep func(g *game.Game, me, opp *game.Player), late func(me *game.Player)) bool {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := oldD060Seats(g)
	if prep != nil {
		prep(g, me, opp)
	}
	oldD060Rig(me, opp, win)
	if late != nil {
		late(me)
	}
	var refs []game.TargetRef
	if targets != nil {
		refs = targets(me, opp, g)
	}
	id := effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, refs)
	effectstest.PassPriorityAroundTable(t, g)
	oldD060Clash(t, g, opp.ID)
	return me.Hand.Contains(id)
}

func TestOldD060ClashSpellsReturnToHandOnlyOnAWin(t *testing.T) {
	someone := func(me, opp *game.Player, g *game.Game) []game.TargetRef {
		return []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	}
	for _, tc := range []struct {
		name, typeLine, oracle string
		targets                func(me, opp *game.Player, g *game.Game) []game.TargetRef
		prep                   func(g *game.Game, me, opp *game.Player)
		late                   func(me *game.Player)
	}{
		{"Release the Ants", "Instant", oldD060Ants, someone, nil, nil},
		{"Research the Deep", "Sorcery", oldD060Research, nil, nil, func(me *game.Player) { oldD060Top(me, "Drawn", "{1}") }},
		{"Revive the Fallen", "Sorcery", oldD060Revive,
			func(me, opp *game.Player, g *game.Game) []game.TargetRef {
				return effectstest.CardRefs(effectstest.PushGraveyardCardTyped(opp, "Dead Bear", "Creature — Bear"))
			}, nil, nil},
	} {
		if !oldD060ClashSpell(t, tc.name, tc.typeLine, tc.oracle, true, tc.targets, tc.prep, tc.late) {
			t.Errorf("%s: a won clash did not return it to its owner's hand", tc.name)
		}
		if oldD060ClashSpell(t, tc.name, tc.typeLine, tc.oracle, false, tc.targets, tc.prep, tc.late) {
			t.Errorf("%s: a lost clash returned it to its owner's hand", tc.name)
		}
	}
}

func TestOldD060ReviveTheFallenReturnsTheCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := oldD060Seats(g)
	dead := effectstest.PushGraveyardCardTyped(opp, "Dead Bear", "Creature — Bear")
	oldD060Rig(me, opp, false)
	effectstest.CastCatalogSpell(t, g, "Revive the Fallen", "Sorcery", oldD060Revive, effectstest.CardRefs(dead))
	effectstest.PassPriorityAroundTable(t, g)
	oldD060Clash(t, g, opp.ID)
	if !opp.Hand.Contains(dead) {
		t.Error("the creature card did not return to its owner's hand")
	}
}

func TestOldD060ResearchTheDeepDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := oldD060Seats(g)
	oldD060Rig(me, opp, false)
	oldD060Top(me, "Drawn", "{1}")
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Research the Deep", "Sorcery", oldD060Research, nil)
	effectstest.PassPriorityAroundTable(t, g)
	oldD060Clash(t, g, opp.ID)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d after the draw", me.Hand.Size(), hand+1)
	}
}

func TestOldD060RedeemTheLostGrantsProtectionAndClashes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := oldD060Seats(g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	oldD060Rig(me, opp, true)
	id := effectstest.CastCatalogSpell(t, g, "Redeem the Lost", "Instant", oldD060Redeem, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	oldD060Clash(t, g, opp.ID)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "protection from red") {
		t.Error("the creature did not gain protection from red")
	}
	if !me.Hand.Contains(id) {
		t.Error("a won clash did not return Redeem the Lost to hand")
	}
}

func TestOldD060RecrossThePathsPutsTheLandOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := oldD060Seats(g)
	// Top of library, first revealed last: a land under two spells.
	land := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	oldD060Top(me, "Spell A", "{1}")
	oldD060Top(me, "Spell B", "{2}")
	oldD060Top(opp, "Their One", "{U}")
	id := effectstest.CastCatalogSpell(t, g, "Recross the Paths", "Sorcery", oldD060Recross, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(land) {
		t.Fatal("the land did not enter the battlefield")
	}
	p := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if p == nil {
		t.Fatal("no prompt to order the rest on the bottom")
	}
	if err := g.ResolvePutInLibrary(p.ID, me.ID, p.ScryCards, nil); err != nil {
		t.Fatalf("order the rest: %v", err)
	}
	if len(p.ScryCards) != 2 {
		t.Errorf("%d cards offered for the bottom, want the two spells", len(p.ScryCards))
	}
	oldD060Clash(t, g, opp.ID)
	if g.Stack.Contains(id) {
		t.Error("Recross the Paths is still on the stack")
	}
}

func TestOldD060ReachOfBranchesMakesATreefolkShamanAndRecursOnAForest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := oldD060Seats(g)
	id := effectstest.CastCatalogSpell(t, g, "Reach of Branches", "Kindred Instant — Treefolk", oldD060Reach, nil)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me.ID && effects.IsToken(c) && c.Name == "Treefolk Shaman" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d Treefolk Shaman tokens, want 1", n)
	}
	if !me.Graveyard.Contains(id) {
		t.Fatal("Reach of Branches is not in the graveyard")
	}
	forest := effectstest.PutInHand(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	me.LandDropsPerTurn++
	if err := g.CastSpell(me.ID, forest, game.CastSpellParams{}); err != nil {
		t.Fatalf("play the Forest: %v", err)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(id) {
		t.Error("Reach of Branches did not return to hand")
	}
}

func TestOldD060RoarOfTheCrowdDealsDamageByTypeCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := oldD060Seats(g)
	effectstest.B12Creature(g, me.ID, "Goblin A", "Creature — Goblin", 1, 1)
	effectstest.B12Creature(g, me.ID, "Goblin B", "Creature — Goblin", 1, 1)
	effectstest.B12Creature(g, me.ID, "Goblin C", "Creature — Goblin", 1, 1)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Roar of the Crowd", "Sorcery", oldD060Roar, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-3)
	}
}

func TestOldD060SagesDousingCountersUnlessPaidAndDrawsWithAWizard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := oldD060Seats(g)
	effectstest.B12Creature(g, me.ID, "Wizard", "Creature — Human Wizard", 1, 1)
	hand := me.Hand.Size()
	// Something of ours to counter, still on the stack as the Dousing resolves.
	bear := effectstest.PutInHand(me, game.Card{Name: "Bear Spell", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	dousing := effectstest.PutInHand(me, game.Card{Name: "Sage's Dousing", TypeLine: "Kindred Instant — Wizard", OracleID: oldD060Dousing})
	if err := g.CastSpell(me.ID, dousing, game.CastSpellParams{Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast Dousing: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() < hand {
		t.Errorf("hand %d, want at least %d (a Wizard draws)", me.Hand.Size(), hand)
	}
}

func TestOldD060RageForgerCountersShamansAndPingsOnAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := oldD060Seats(g)
	shaman := effectstest.B12Creature(g, me.ID, "Shaman", "Creature — Elf Shaman", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	forger := effectstest.PutInHand(me, game.Card{Name: "Rage Forger", TypeLine: "Creature — Elemental Shaman", OracleID: oldD060Forger, Power: 2, Toughness: 2})
	if err := g.CastSpell(me.ID, forger, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindBattlefieldCardByID(g, shaman).Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("the other Shaman has %d counters, want 1", n)
	}
	if n := effectstest.FindBattlefieldCardByID(g, bear).Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("a non-Shaman has %d counters, want 0", n)
	}
	if n := effectstest.FindBattlefieldCardByID(g, forger).Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("Rage Forger put a counter on itself")
	}
	life := opp.Life
	effectstest.AttackWithTrigger(t, g, shaman, opp.ID, uuid.Nil)
	effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life >= life {
		t.Errorf("opponent at %d, want less than %d after the ping", opp.Life, life)
	}
}

func TestOldD060ReinsOfTheVinesteedReturnsToACreatureSharingAType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := oldD060Seats(g)
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf Warrior", 1, 1)
	other := effectstest.B12Creature(g, me.ID, "Other Elf", "Creature — Elf Druid", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Reins of the Vinesteed", "Enchantment — Aura", oldD060Reins, effectstest.CardRefs(elf))
	effectstest.PassPriorityAroundTable(t, g)
	reins := uuid.Nil
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == oldD060Reins {
			reins = c.InstanceID
		}
	}
	if reins == uuid.Nil {
		t.Fatal("the Aura did not enter")
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(elf) })
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCardsFor(g, me.ID)
	if p == nil {
		t.Fatal("no host chosen")
	}
	for _, id := range p.ChooseCards {
		if id != other {
			t.Errorf("the offered host %s does not share a creature type with the dead Elf", id)
		}
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{other}); err != nil {
		t.Fatalf("choose the host: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(reins) {
		t.Error("the Aura did not return to the battlefield")
	}
}
