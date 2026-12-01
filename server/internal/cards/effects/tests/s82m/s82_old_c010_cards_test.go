package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c010_cards_test.go — S82 older-set gap batch c010. Every test plays
// the real catalog entry through the engine.

const (
	oldC010Silumgar = "7052fbd6-94df-41a9-a382-641701086804"
	oldC010Wonder   = "d9688f6e-7163-408b-b32b-b9645aed1f8c"
	oldC010Trial    = "a40bebe3-6f00-4754-9f70-351055e3b524"
	oldC010Strength = "23195903-04e1-4461-a4ac-f0ce39f21c20"
	oldC010Pair     = "4fdde84f-4103-4209-a296-60d1bf94af65"
	oldC010Centaur  = "3010ff0c-8ee6-4df3-96c1-a58096586469"
	oldC010Sage     = "29182a24-3bdb-4fd0-8a1d-a196340c0858"
	oldC010Demon    = "246d7f6b-7ffa-46dc-b5cb-6959f47a7dc3"
)

func TestOldC010EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		oldC010Silumgar, oldC010Wonder, oldC010Trial, oldC010Trial + "#1", oldC010Strength,
		oldC010Pair, oldC010Centaur, oldC010Sage, oldC010Demon,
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

func TestOldC010SilumgarsCommandShrinksAndBounces(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	land := effectstest.SeedLand(g, opp.ID, "Island", "Basic Land — Island", "")
	effectstest.P1g3CastModal(t, g, "Silumgar's Command", "Instant", oldC010Silumgar, []int{1, 2},
		effectstest.P1g3ModeCard(land, 0), effectstest.P1g3ModeCard(bear, 1))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the -3/-3 left the Bear on the battlefield")
	}
	if g.Battlefield.Contains(land) || !opp.Hand.Contains(land) {
		t.Error("the Island was not returned to its owner's hand")
	}
	_ = me
}

func TestOldC010SilumgarsCommandDestroysAPlaneswalkerOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	walker := effectstest.B12Push(g, opp.ID, "Test Walker", "Legendary Planeswalker — Test", "", 0, 0)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.P1g3CastModal(t, g, "Silumgar's Command", "Instant", oldC010Silumgar, []int{2, 3},
		effectstest.P1g3ModeCard(bear, 0), effectstest.P1g3ModeCard(walker, 1))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(walker) {
		t.Error("the planeswalker survived")
	}
}

func TestOldC010StrengthInNumbersCountsAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "Attacker A", "Creature — Ogre", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Attacker B", "Creature — Ogre", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	if err := g.CastSpell(me.ID, effectstest.HandCardForTest(me, "Strength in Numbers", "Instant", oldC010Strength), game.CastSpellParams{
		Strict: true, Targets: effectstest.CardRefs(a),
	}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, a); p != 4 || tough != 4 {
		t.Errorf("target is %d/%d, want 4/4 (+2/+2 for two attackers)", p, tough)
	}
	if p, _ := effectstest.PtOf(t, g, b); p != 2 {
		t.Errorf("the other attacker has power %d, want 2", p)
	}
	if !effectstest.HasEffectiveKeyword(t, g, a, "trample") {
		t.Error("the target has no trample")
	}
}

func TestOldC010TrialReturnsTheBlockersButNotTheAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	atk := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 0, 9)
	blk := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	bystander := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, atk)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blk, atk); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	if err := g.CastSpell(me.ID, effectstest.HandCardForTest(me, "Trial", "Instant", oldC010Trial), game.CastSpellParams{
		Strict: true, Targets: effectstest.CardRefs(atk),
	}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(blk) || !opp.Hand.Contains(blk) {
		t.Error("the blocker was not returned to its owner's hand")
	}
	if !g.Battlefield.Contains(atk) || !g.Battlefield.Contains(bystander) {
		t.Error("Trial returned a creature that was neither blocking nor blocked by the target")
	}
}

func TestOldC010ErrorCountersOnlyAMulticoloredSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	multi := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: multi, Name: "Gold Trick", TypeLine: "Instant", ManaCost: "{W}{U}", Colors: []string{"W", "U"}, Owner: me.ID, Controller: me.ID})
	mono := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: mono, Name: "Plain Trick", TypeLine: "Instant", ManaCost: "{1}{G}", Colors: []string{"G"}, Owner: me.ID, Controller: me.ID})
	effectstest.FloatForTest(g, me, "WUGG")
	for _, id := range []uuid.UUID{multi, mono} {
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
	}
	legal := effectstest.LegalCards(g, me.ID, oldC010Trial+"#1")
	if !legal[multi] {
		t.Error("Error cannot target a multicolored spell")
	}
	if legal[mono] {
		t.Error("Error can target a monocolored spell")
	}
	err := g.CastSpell(me.ID, effectstest.HandCardForTest(me, "Error", "Instant", oldC010Trial+"#1"), game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(mono)})
	if err == nil {
		t.Error("Error was cast at a monocolored spell")
	}
}

func TestOldC010HavocDemonShrinksEverythingWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	demon := effectstest.B12Push(g, me.ID, "Havoc Demon", "Creature — Demon", oldC010Demon, 5, 5)
	small := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, opp.ID, "Giant", "Creature — Giant", 7, 7)
	effectstest.UsgB3Destroy(t, g, demon)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(small) {
		t.Error("the Bear survived -5/-5")
	}
	if p, tough := effectstest.PtOf(t, g, big); p != 2 || tough != 2 {
		t.Errorf("the Giant is %d/%d, want 2/2", p, tough)
	}
}

func oldC010Graveyard(g *game.Game, me *game.Player, n int) {
	for i := 0; i < n; i++ {
		c := game.NewCard("Fodder", me.ID)
		c.TypeLine = "Instant"
		me.Graveyard.PushTop(c)
	}
}

func TestOldC010CentaurChieftainPumpsOnlyWithThreshold(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cards int
		want  int
	}{{"below threshold", 6, 2}, {"threshold", 7, 3}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			oldC010Graveyard(g, me, tc.cards)
			effectstest.DftABCast(t, g, me, game.Card{Name: "Centaur Chieftain", TypeLine: "Creature — Centaur", OracleID: oldC010Centaur, Power: 3, Toughness: 3, Keywords: []string{"haste"}})
			effectstest.PassPriorityAroundTable(t, g)
			if p, _ := effectstest.PtOf(t, g, bear); p != tc.want {
				t.Errorf("Bear power %d, want %d", p, tc.want)
			}
			if got := effectstest.HasEffectiveKeyword(t, g, bear, "trample"); got != (tc.cards >= 7) {
				t.Errorf("Bear trample = %v with %d cards in the graveyard", got, tc.cards)
			}
		})
	}
}

func TestOldC010CephalidSageLootsOnlyWithThreshold(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cards int
		draws bool
	}{{"below threshold", 6, false}, {"threshold", 7, true}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			oldC010Graveyard(g, me, tc.cards)
			before := me.Hand.Size()
			effectstest.DftABCast(t, g, me, game.Card{Name: "Cephalid Sage", TypeLine: "Creature — Octopus", OracleID: oldC010Sage, Power: 2, Toughness: 3})
			effectstest.PassPriorityAroundTable(t, g)
			if tc.draws {
				if n := effectstest.DiscardOwed(g, me.ID); n != 2 {
					t.Fatalf("owes %d discards, want 2", n)
				}
				effectstest.DiscardFromHand(t, g, me.ID)
				if me.Hand.Size() != before+1 {
					t.Errorf("hand %d → %d, want net +1 (draw three, discard two)", before, me.Hand.Size())
				}
			} else if me.Hand.Size() != before {
				t.Errorf("hand %d → %d, want no change below threshold", before, me.Hand.Size())
			}
		})
	}
}

func TestOldC010WildPairFindsACreatureWithTheSameTotal(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Wild Pair", "Enchantment", oldC010Pair, false)
	match := game.Card{InstanceID: uuid.New(), Name: "Tall Bear", TypeLine: "Creature — Bear", Power: 1, Toughness: 3, Owner: me.ID, Controller: me.ID}
	miss := game.Card{InstanceID: uuid.New(), Name: "Big Bear", TypeLine: "Creature — Bear", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(miss)
	me.Library.PushTop(match)
	effectstest.DftABCast(t, g, me, game.Card{Name: "Square Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt opened")
	}
	if effectstest.SearchOptionNamed(g, c, "Big Bear") != uuid.Nil {
		t.Error("the search offered a creature with a different total")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Tall Bear")
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(match.InstanceID) {
		t.Error("the Tall Bear did not enter the battlefield")
	}
}

func TestOldC010WildPairIgnoresACreatureThatWasNotCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Wild Pair", "Enchantment", oldC010Pair, false)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Tall Bear", TypeLine: "Creature — Bear", Power: 1, Toughness: 3, Owner: me.ID, Controller: me.ID})
	effectstest.EnterFromHand(t, g, me.ID, "Square Bear", "Creature — Bear", "")
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestTriggerPrompt(g, me.ID) != nil || effectstest.SearchChoiceFor(g, me.ID) != nil {
		t.Error("Wild Pair triggered for a creature that was put onto the battlefield, not cast")
	}
}

func TestOldC010OpenIntoWonderGrantsEachTargetADraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "Attacker A", "Creature — Ogre", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Attacker B", "Creature — Ogre", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, oldC010HandSpell(me, oldC010Wonder), game.CastSpellParams{Strict: true, XValue: 1, Targets: effectstest.CardRefs(a, b)}); err == nil {
		t.Fatal("cast with two targets for X = 1")
	}
	effectstest.P1g2Cast(t, g, "Open into Wonder", "Sorcery", oldC010Wonder, "", game.CastSpellParams{
		Strict: true, XValue: 2, Targets: effectstest.CardRefs(a, b),
	})
	effectstest.PassPriorityAroundTable(t, g)
	before := me.Hand.Size()
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before+2 {
		t.Errorf("hand %d → %d, want one card per creature that connected", before, me.Hand.Size())
	}
}

func oldC010HandSpell(me *game.Player, oracle string) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Open into Wonder", TypeLine: "Sorcery", OracleID: oracle, ManaCost: "{X}{U}{U}", Owner: me.ID, Controller: me.ID})
	return id
}
