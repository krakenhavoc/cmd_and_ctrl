package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const startingTownNPCOracle = "88309ff4-a49f-4a16-b3ac-4fc1710e5223"

func TestStartingTownNPCIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(startingTownNPCOracle)
	if !ok {
		t.Fatal("Starting Town NPC is not registered")
	}
	if spec.Name != "Starting Town NPC" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func npcHandCard(g *game.Game, p *game.Player, name, typeLine, cost string, power, toughness int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost,
			Power: power, Toughness: toughness, PrintedPTKnown: true, Owner: p.ID, Controller: p.ID})
	})
	return id
}

func npcWhere(g *game.Game, id uuid.UUID) (game.Card, game.ZoneKind) {
	var out game.Card
	var zone game.ZoneKind
	g.ReadSnapshot(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			zone = z.Kind
			for _, c := range z.Cards {
				if c.InstanceID == id {
					out = c
				}
			}
		}
	})
	return out, zone
}

// A creature card in hand is cast as Fetch Herbs for {1}{G}: you gain 2
// life, the card goes on an adventure in exile, and cast from there later it
// is the creature, entering with an additional +1/+1 counter.
func TestStartingTownNPCFetchHerbsThenTheCreatureFromExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Starting Town NPC", "Creature — Human Peasant", startingTownNPCOracle, 3, 3)
	ogre := npcHandCard(g, me, "Hill Giant", "Creature — Giant", "{3}{R}", 3, 3)
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, ogre, game.SpecialActionCastAs, game.SpecialActionParams{}); err != nil {
		t.Fatalf("declare Fetch Herbs: %v", err)
	}
	if c, _ := npcWhere(g, ogre); c.Name != "Fetch Herbs" || !c.IsSorcery() {
		t.Fatalf("the declared card is %q (%s), want the sorcery Fetch Herbs", c.Name, c.TypeLine)
	}
	life := effectstest.LifeOf(g, me.ID)
	effectstest.B06AddMana(me, "G", "C")
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Fetch Herbs: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life+2 {
		t.Errorf("life %d, want %d", got, life+2)
	}
	c, zone := npcWhere(g, ogre)
	if zone != game.ZoneExile || c.Name != "Hill Giant" {
		t.Fatalf("after the Adventure the card is %q in %s, want its own Hill Giant in exile", c.Name, zone)
	}
	effectstest.B06AddMana(me, "R", "C", "C", "C")
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{Strict: true, FromZone: string(game.ZoneExile)}); err != nil {
		t.Fatalf("cast the creature from exile: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	perm := effectstest.FindBattlefieldCardForTest(g, ogre)
	if perm == nil {
		t.Fatal("the Hill Giant is not on the battlefield")
	}
	if n := perm.Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("+1/+1 counters %d, want 1", n)
	}
}

// Only creature cards in your hand, and only while you control the NPC; a
// declaration you don't cast is undone when you pass.
func TestStartingTownNPCReachesOnlyCreatureCardsInYourHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Starting Town NPC", "Creature — Human Peasant", startingTownNPCOracle, 3, 3)
	shock := npcHandCard(g, me, "Shock", "Instant", "{R}", 0, 0)
	theirs := npcHandCard(g, opp, "Hill Giant", "Creature — Giant", "{3}{R}", 3, 3)
	ogre := npcHandCard(g, me, "Hill Giant", "Creature — Giant", "{3}{R}", 3, 3)
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, shock, game.SpecialActionCastAs, game.SpecialActionParams{}); err == nil {
		t.Error("an instant was given the Adventure")
	}
	if err := g.PerformSpecialAction(opp.ID, theirs, game.SpecialActionCastAs, game.SpecialActionParams{}); err == nil {
		t.Error("an opponent's creature card was given the Adventure")
	}
	if err := g.PerformSpecialAction(me.ID, ogre, game.SpecialActionCastAs, game.SpecialActionParams{}); err != nil {
		t.Fatalf("declare: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if c, _ := npcWhere(g, ogre); c.Name != "Hill Giant" || c.CastAs != nil {
		t.Errorf("an uncast declaration was not undone: %q", c.Name)
	}
}

// A countered Fetch Herbs is an ordinary card in the graveyard, with no
// adventure.
func TestStartingTownNPCCounteredFetchHerbsGoesToTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Starting Town NPC", "Creature — Human Peasant", startingTownNPCOracle, 3, 3)
	ogre := npcHandCard(g, me, "Hill Giant", "Creature — Giant", "{3}{R}", 3, 3)
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, ogre, game.SpecialActionCastAs, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.B06AddMana(me, "G", "C")
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	var cerr error
	g.WithWriteLock(func() { cerr = g.CounterIfStillOnStackForEffect(ogre) })
	if cerr != nil {
		t.Fatal(cerr)
	}
	c, zone := npcWhere(g, ogre)
	if zone != game.ZoneGraveyard || c.Name != "Hill Giant" {
		t.Errorf("a countered Adventure is %q in %s, want Hill Giant in the graveyard", c.Name, zone)
	}
}

// A creature card cast from exile by another permission gets the counter
// too; one cast from the hand does not.
func TestStartingTownNPCCounterOnlyFromExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Starting Town NPC", "Creature — Human Peasant", startingTownNPCOracle, 3, 3)
	bear := npcHandCard(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "G", "C")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if perm := effectstest.FindBattlefieldCardForTest(g, bear); perm == nil || perm.Counters[game.CounterPlusOne] != 0 {
		t.Error("a creature cast from the hand got a counter")
	}
}
