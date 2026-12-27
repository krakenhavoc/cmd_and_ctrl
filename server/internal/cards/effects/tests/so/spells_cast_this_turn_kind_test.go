package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "The first outlaw / Human / historic / artifact spell you cast each turn"
// asks what each earlier spell was as it became cast (CR 601.2i). An Adventure
// cast from an outlaw's card is not an outlaw spell (CR 715.3b), though its
// card is an outlaw creature card in exile by the time the next spell is cast.

// castKindAdventure casts and resolves a sorcery Adventure named `name` from a
// creature card with the type line `creature`.
func castKindAdventure(t *testing.T, g *game.Game, creature, name string) *game.Player {
	t.Helper()
	me, id := effectstest.HobA6HandAdventure(t, g, "",
		effectstest.HobA6Face("Test Adventurer", creature, "{1}", 2, 2, "U"),
		effectstest.HobA6Face(name, "Sorcery — Adventure", "{1}", 0, 0, "U"))
	effectstest.HobA6MustCast(t, g, me, id, 1, nil)
	effectstest.HobA6WentOnAnAdventure(t, g, id)
	return me
}

func castKindHand(g *game.Game, me *game.Player, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
	g.WithWriteLock(func() { me.Hand.PushTop(c) })
	return c.InstanceID
}

func TestDiscreetRetreatDrawsForTheFirstOutlawSpellAfterAnOutlawsAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Plain Land", TypeLine: "Land", Owner: me.ID, Controller: me.ID})
	effectstest.PushAuraOnLand(t, g, me.ID, "Discreet Retreat", "0158634a-08a3-4eb8-8216-bf85161fd168", land)
	castKindAdventure(t, g, "Creature — Faerie Rogue", "Test Theft")
	hand, life := me.Hand.Size(), me.Life
	effectstest.CastCatalogSpell(t, g, "Test Rogue", "Creature — Human Rogue", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if d := me.Hand.Size() - hand; d != 1 || me.Life != life-1 {
		t.Errorf("the first outlaw spell: drew %d and lost %d, want 1 and 1", d, life-me.Life)
	}
}

func TestTorgalCountsTheFirstHumanAfterAHumansAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Torgal, A Fine Hound", "Legendary Creature — Wolf", "9d6ab594-aea9-4f13-8802-f3794ee45425", 2, 2)
	castKindAdventure(t, g, "Creature — Human Knight", "Test Quest")
	human := effectstest.TdCastFromHand(t, g, game.Card{Name: "Soldier", TypeLine: "Creature — Human Soldier", Power: 2, Toughness: 2}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, human, game.CounterPlusOne); n != 1 {
		t.Errorf("the first Human creature spell got %d counters, want 1", n)
	}
	// A changeling is the second.
	shifter := effectstest.TdCastFromHand(t, g, game.Card{Name: "Shifter", TypeLine: "Creature — Shapeshifter", Power: 2, Toughness: 2, Keywords: []string{"changeling"}}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, shifter, game.CounterPlusOne); n != 0 {
		t.Errorf("the second Human creature spell got %d counters, want 0", n)
	}
}

func TestRelicRunnerCanBeBlockedAfterALegendsAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	runner := effectstest.B12Push(g, me.ID, "Relic Runner", "Creature — Human Rogue", "69e4e5bf-f0e2-4ed1-8b17-c8c7a9381551", 2, 1)
	blocker := effectstest.PushVanillaCreature(g, opp.ID, "Blocker", 1, 1)
	castKindAdventure(t, g, "Legendary Creature — Human Noble", "Test Quest")
	effectstest.BrAttack(t, g, runner)
	if err := g.DeclareBlocker(blocker, runner); err != nil {
		t.Errorf("no historic spell was cast, and the Runner could not be blocked: %v", err)
	}
}

func TestPeriBrownConvokesTheFirstHistoricSpellAfterALegendsAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Peri Brown", "Legendary Creature — Human", "2fadf4aa-1b7e-4e72-ad20-809a59ddccf8", 2, 3)
	elves := []uuid.UUID{effectstest.B12Creature(g, me.ID, "Elf One", "Creature — Elf", 1, 1), effectstest.B12Creature(g, me.ID, "Elf Two", "Creature — Elf", 1, 1)}
	castKindAdventure(t, g, "Legendary Creature — Human Noble", "Test Quest")
	rock := castKindHand(g, me, game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{2}"})
	if err := g.CastSpell(me.ID, rock, game.CastSpellParams{Strict: true, TapIDs: elves}); err != nil {
		t.Errorf("convoking the first historic spell: %v", err)
	}
}

func TestAshadGivesTheFirstArtifactSpellCasualtyAfterAnArtifactsAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Ashad, the Lone Cyberman", "Legendary Artifact Creature — Cyberman", "f3902dfd-6d09-425f-8446-a68cae2eea50", 3, 3)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Goblin", 2, 2)
	castKindAdventure(t, g, "Artifact Creature — Construct", "Test Quest")
	rock := castKindHand(g, me, game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{1}"})
	effectstest.FloatForTest(g, me, "C")
	if err := g.CastSpell(me.ID, rock, game.CastSpellParams{OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{fodder}, Strict: true}); err != nil {
		t.Errorf("casualty on the first nonlegendary artifact spell: %v", err)
	}
}

func TestSiftThroughSandsReadsTheNameTheSpellWasCastWith(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := castKindAdventure(t, g, "Creature — Spirit", "Peer Through Depths")
	unspeakable := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: unspeakable, Name: "The Unspeakable", TypeLine: "Legendary Creature — Spirit", Owner: me.ID, Controller: me.ID})
	})
	effectstest.SeedLibraryTop(me, "Filler One", "Sorcery", "{1}")
	effectstest.SeedLibraryTop(me, "Filler Two", "Sorcery", "{1}")
	effectstest.CastCatalogSpell(t, g, "Reach Through Mists", "Instant — Arcane", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Sift Through Sands", "Instant — Arcane", "4f5978a6-40c2-49df-8277-48a6d4f6f23e", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCardsOrDiscard(t, g, me)
	if len(g.PendingChoices) == 0 {
		t.Error("no search: a spell named Peer Through Depths was cast")
	}
}
