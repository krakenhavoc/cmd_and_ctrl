package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_no_mana_bard_test.go — S11-05 (#6479): "If a player would create a
// Treasure token, instead an opponent of your choice loses 2 life." Per
// Treasure (Q27 reading), one opponent chosen per Treasure.

const noManaBardOracle = "369d7e9c-ad11-4d06-a4a8-cdc65fe62141"

func TestTheNoManaBardIsRegisteredWithItsReading(t *testing.T) {
	spec, ok := effects.Lookup(noManaBardOracle)
	if !ok {
		t.Fatal("The No Mana Bard is not registered")
	}
	if spec.Name != "The No Mana Bard" || spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
		t.Errorf("name %q, completeness %s, reading %v, caveats %v", spec.Name, spec.Completeness, spec.CaveatIsReading, spec.Caveats)
	}
}

func nmbGame(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bard := effectstest.PushCatalogPermanent(g, me.ID, "The No Mana Bard", "Legendary Creature — Human Bard", noManaBardOracle, false)
	return g, me, bard
}

func nmbOpponentPrompt(g *game.Game) *game.PendingChoice {
	var out *game.PendingChoice
	g.WithWriteLock(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick && c.PickThen == "engine/token-life-loss-opponent" {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

func nmbLives(g *game.Game) map[uuid.UUID]int {
	out := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		out[p.ID] = p.Life
	}
	return out
}

// Two Treasures and a Food in one instruction: the Food is created, the
// Treasures are not, and the Bard's controller picks an opponent for each
// Treasure. The open question is a restore point.
func TestTheNoManaBardAsksForAnOpponentPerTreasure(t *testing.T) {
	g, me, _ := nmbGame(t)
	opps := []*game.Player{}
	for _, p := range g.Seats {
		if p.ID != me.ID {
			opps = append(opps, p)
		}
	}
	before := nmbLives(g)
	g.WithWriteLock(func() {
		err := g.CreateTokensKeyedForEffect(game.TokenCreation{Controller: me.ID, Groups: []game.TokenGroup{
			{Template: effects.RuleDefinedToken(effects.TreasureToken()), Count: 2},
			{Template: effects.RuleDefinedToken(effects.FoodToken()), Count: 1},
		}}, game.KeyedTail{})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
	})
	c := nmbOpponentPrompt(g)
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 3 {
		t.Fatalf("no three-opponent question for the Bard's controller: %+v", c)
	}
	if n := effectstest.CountTokensControlled(g, me.ID, "Food"); n != 0 {
		t.Fatalf("%d Food created before the question was answered", n)
	}

	restored := effectstest.RestoreRoundTrip(t, g, true)
	if nmbOpponentPrompt(restored) == nil {
		t.Fatal("the restored table lost the question")
	}

	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	c2 := nmbOpponentPrompt(g)
	if c2 == nil {
		t.Fatal("no question for the second Treasure")
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 2)
	if nmbOpponentPrompt(g) != nil {
		t.Fatal("a third question for two Treasures")
	}
	after := nmbLives(g)
	if after[me.ID] != before[me.ID] || after[opps[0].ID] != before[opps[0].ID] ||
		before[opps[1].ID]-after[opps[1].ID] != 2 || before[opps[2].ID]-after[opps[2].ID] != 2 {
		t.Errorf("lives %v, want the second and third opponents down 2 each (from %v)", after, before)
	}
	if n := effectstest.CountTokensControlled(g, me.ID, "Treasure"); n != 0 {
		t.Errorf("%d Treasures created", n)
	}
	if n := effectstest.CountTokensControlled(g, me.ID, "Food"); n != 1 {
		t.Errorf("%d Food created, want the instruction's 1", n)
	}

	// The restored table answers the same way.
	effectstest.AnswerOptionPick(t, restored, me.ID, 0)
	effectstest.AnswerOptionPick(t, restored, me.ID, 0)
	if n := effectstest.CountTokensControlled(restored, me.ID, "Food"); n != 1 {
		t.Errorf("restored: %d Food created, want 1", n)
	}
	var lost int
	for _, p := range restored.Seats {
		if p.ID == opps[0].ID {
			lost = before[p.ID] - p.Life
		}
	}
	if lost != 4 {
		t.Errorf("restored: the first opponent lost %d, want 4", lost)
	}
}

// Another player's Treasure is replaced too; the Bard's controller still
// chooses, and may choose the player who would have made it.
func TestTheNoManaBardReplacesAnOpponentsTreasure(t *testing.T) {
	g, me, _ := nmbGame(t)
	opp := effectstest.OpponentOf(g)
	before := opp.Life
	g.WithWriteLock(func() {
		if err := effects.TreasureTokens(g, opp.ID, 1); err != nil {
			t.Fatalf("create: %v", err)
		}
	})
	c := nmbOpponentPrompt(g)
	if c == nil || c.Chooser != me.ID {
		t.Fatalf("no question for the Bard's controller: %+v", c)
	}
	idx := -1
	for i, id := range c.OptionCarry {
		if id == opp.ID {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("the creating opponent is not offered: %v", c.OptionCarry)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, idx)
	if before-opp.Life != 2 {
		t.Errorf("lost %d, want 2", before-opp.Life)
	}
	if n := effectstest.CountTokensControlled(g, opp.ID, "Treasure"); n != 0 {
		t.Errorf("%d Treasures created", n)
	}
}

// With one opponent left nothing is asked.
func TestTheNoManaBardWithOneOpponentAsksNothing(t *testing.T) {
	g, me, _ := nmbGame(t)
	var last *game.Player
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		if last != nil {
			g.WithWriteLock(func() { last.Eliminated = true })
		}
		last = p
	}
	before := last.Life
	g.WithWriteLock(func() {
		if err := effects.TreasureTokens(g, me.ID, 3); err != nil {
			t.Fatalf("create: %v", err)
		}
	})
	if nmbOpponentPrompt(g) != nil {
		t.Fatal("asked with one opponent")
	}
	if before-last.Life != 6 {
		t.Errorf("lost %d, want 6 for three Treasures", before-last.Life)
	}
	if n := effectstest.CountTokensControlled(g, me.ID, "Treasure"); n != 0 {
		t.Errorf("%d Treasures created", n)
	}
}

// Whenever it attacks, paying {5}{R}{G} lets its controller put a creature
// card from their hand onto the battlefield tapped and attacking.
func TestTheNoManaBardAttackPaysToPutACreatureAttacking(t *testing.T) {
	g, me, bard := nmbGame(t)
	opp := effectstest.OpponentOf(g)
	ogre := game.NewCard("Hand Ogre", me.ID)
	ogre.TypeLine, ogre.ManaCost, ogre.Power, ogre.Toughness = "Creature — Ogre", "{4}", 4, 4
	me.Hand.PushTop(ogre)
	effectstest.DeclareAttack(t, g, opp.ID, bard)
	if !effectstest.HasPayUnlessFor(g, me.ID) {
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}{R}{G}")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.AnswerChooseCards(t, g, me.ID, ogre.InstanceID)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		effectstest.AnswerOptionPick(t, g, me.ID, 0)
	}
	if !g.Battlefield.Contains(ogre.InstanceID) {
		t.Fatal("the creature was not put onto the battlefield")
	}
	c := effectstest.FindCardAnywhere(t, g, ogre.InstanceID)
	if !c.Tapped || !effectstest.AttackingNow(g, ogre.InstanceID) {
		t.Errorf("tapped %v, attacking %v; want both", c.Tapped, effectstest.AttackingNow(g, ogre.InstanceID))
	}
}

// Declining the payment puts nothing.
func TestTheNoManaBardAttackDeclinedPutsNothing(t *testing.T) {
	g, me, bard := nmbGame(t)
	opp := effectstest.OpponentOf(g)
	ogre := game.NewCard("Hand Ogre", me.ID)
	ogre.TypeLine, ogre.ManaCost, ogre.Power, ogre.Toughness = "Creature — Ogre", "{4}", 4, 4
	me.Hand.PushTop(ogre)
	effectstest.DeclareAttack(t, g, opp.ID, bard)
	if !effectstest.HasPayUnlessFor(g, me.ID) {
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Error("offered a creature without paying")
	}
	if !me.Hand.Contains(ogre.InstanceID) {
		t.Error("the creature left the hand")
	}
}
