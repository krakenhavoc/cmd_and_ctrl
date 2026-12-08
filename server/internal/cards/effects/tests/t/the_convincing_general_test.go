package testst

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_convincing_general_test.go — The Convincing General (S82 seam S10-02,
// #6479), played from its real catalog entry.

const (
	convincingGeneralOracle = "5dd4e011-c5e7-488f-a592-d72dfe00a493"
	convincingGoblinKing    = "d236b3fc-0d3f-4d99-875d-e32a33fe5767"
)

func TestConvincingGeneralIsRegisteredFull(t *testing.T) {
	def, ok := effects.Lookup(convincingGeneralOracle)
	if !ok || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
		t.Fatalf("registered %v, completeness %v, caveats %v", ok, def.Completeness, def.Caveats)
	}
}

// convincingGeneralGame starts a two-seat game whose seat 0 commander is The
// Convincing General (asCommander) or whose General is a library card, and
// answers the start-of-game choice with Elf and Goblin when one is asked.
func convincingGeneralGame(t *testing.T, asCommander bool) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 2 {
		deck := make([]game.Card, 0, 60)
		if i == 0 && asCommander {
			general := game.NewCommander("The Convincing General", uuid.Nil)
			general.OracleID = convincingGeneralOracle
			general.TypeLine = "Legendary Creature — Shapeshifter"
			deck = append(deck, general)
		} else {
			deck = append(deck, game.NewCommander("Plain Commander", uuid.Nil))
		}
		for range 59 {
			deck = append(deck, game.NewCard("basic-filler", uuid.Nil))
		}
		if i == 0 && !asCommander {
			deck[1].OracleID = convincingGeneralOracle
			deck[1].TypeLine = "Legendary Creature — Shapeshifter"
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 8))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if asCommander {
		me := g.Seats[0]
		if me.Hand.Size() != 0 {
			t.Fatal("the hands were dealt before the General's types were chosen")
		}
		effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
		effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

// The two types are the same among my creatures: a Goblin King's "Other
// Goblins get +1/+1" reaches my Elf and not an opponent's, and my Elf card in
// hand is a Goblin card.
func TestConvincingGeneralMakesTheTwoTypesTheSame(t *testing.T) {
	g := convincingGeneralGame(t, true)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Goblin King", OracleID: convincingGoblinKing, TypeLine: "Creature — Goblin",
		Owner: opp.ID, Controller: opp.ID, Power: 2, Toughness: 2,
	})
	myElf := effectstest.PushTribalCreature(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	theirElf := effectstest.PushTribalCreature(g, opp.ID, "Elvish Mystic", "Creature — Elf Druid", 1, 1)
	if ch := effectstest.EffectiveOf(t, g, myElf); ch.Power != 2 || ch.Toughness != 2 {
		t.Errorf("my Elf is %d/%d under a Goblin King, want 2/2", ch.Power, ch.Toughness)
	}
	if ch := effectstest.EffectiveOf(t, g, theirElf); ch.Power != 1 {
		t.Errorf("the opponent's Elf is %d/%d, want 1/1", ch.Power, ch.Toughness)
	}
	card := game.NewCard("Elf Card", me.ID)
	card.TypeLine = "Creature — Elf"
	me.Hand.PushTop(card)
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	found := false
	g.ReadSnapshot(func() {
		for _, c := range me.Hand.Cards {
			if c.InstanceID == card.InstanceID {
				found = c.HasSubtype("Goblin")
			}
		}
	})
	if !found {
		t.Error("my Elf card in hand is not a Goblin card")
	}
}

// A General that is not its owner's commander asks nothing.
func TestConvincingGeneralAsksOnlyAsTheCommander(t *testing.T) {
	g := convincingGeneralGame(t, false)
	if effectstest.PendingOfKind(g, game.PendingChoiceCreatureType) != nil {
		t.Error("a library General asked for creature types")
	}
	if len(game.TypeEquivalencesOf(g.Seats[0])) != 0 {
		t.Error("a library General made a record")
	}
}

// "{3}, {T}: Choose a creature type. Draw a card for each creature you control
// of that type." Goblin counts my Goblin, my Elf (the same type now) and the
// General itself (changeling); not a Bear, not the opponent's Goblin.
func TestConvincingGeneralDrawsForEachCreatureOfTheType(t *testing.T) {
	g := convincingGeneralGame(t, true)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMainOf(t, g, 0)
	general := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "The Convincing General", OracleID: convincingGeneralOracle,
		TypeLine: "Legendary Creature — Shapeshifter", Owner: me.ID, Controller: me.ID, Power: 5, Toughness: 5,
		Keywords: []string{game.KeywordChangeling},
	})
	effectstest.PushTribalCreature(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	effectstest.PushTribalCreature(g, me.ID, "Goblin Guide", "Creature — Goblin Scout", 2, 2)
	effectstest.PushTribalCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	effectstest.PushTribalCreature(g, opp.ID, "Goblin Piker", "Creature — Goblin Warrior", 2, 1)
	effectstest.B06AddMana(me, "C", "C", "C")
	before := effectstest.HandSize(me)
	effectstest.P7Activate(t, g, me, general, 0, game.ActivateAbilityParams{})
	effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	if got := effectstest.HandSize(me) - before; got != 3 {
		t.Errorf("drew %d, want 3 (the Goblin, the Elf treated as one, the changeling General)", got)
	}
}
