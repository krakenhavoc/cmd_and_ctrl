package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsa "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/a"
	cardshu "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/hu"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// adventure_status_cards_test.go — S82 GAP9 seam S9-22 (#6479): "on an
// adventure" as a status (game/adventure_status.go).

func TestAdventureStatusCardsAreRegisteredFull(t *testing.T) {
	for _, oracle := range []string{cardsa.AdventurerBeguilerOracle, cardshu.ImGoingOnAnAdventureOracle} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v completeness=%s caveats=%v", oracle, ok, spec.Completeness, spec.Caveats)
		}
	}
}

func advExploredCount(g *game.Game, id uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventExplored && ev.CardID == id {
			n++
		}
	}
	return n
}

// Exile my creature; it is on an adventure for me (its owner); cast from
// exile it enters and explores.
func TestImGoingOnAnAdventureExilesAndExploresOnReturn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].ManaCost = "{1}{G}"
			}
		}
	})
	effectstest.FloatMana(t, g, me, "{W}")
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "I'm Going On An Adventure!", TypeLine: "Sorcery", ManaCost: "{W}",
			OracleID: cardshu.ImGoingOnAnAdventureOracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bear) {
		t.Fatal("the creature was not exiled")
	}
	var holder uuid.UUID
	var on bool
	g.ReadSnapshot(func() { holder, on = g.OnAnAdventureLocked(bear) })
	if !on || holder != me.ID {
		t.Fatalf("on an adventure %v for %s, want on an adventure for its owner", on, holder)
	}
	effectstest.FloatMana(t, g, opp, "{G}{G}")
	if err := g.CastSpell(opp.ID, bear, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Error("another player cast the card on an adventure")
	}
	// A land on top: the explore puts it into my hand and asks nothing.
	land := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	})
	effectstest.FloatMana(t, g, me, "{G}{G}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast from the adventure: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the creature did not come back")
	}
	if n := advExploredCount(g, bear); n != 1 {
		t.Errorf("it explored %d times, want 1", n)
	}
	if !me.Hand.Contains(land) {
		t.Error("the explore did not put the land into my hand")
	}
}

// Beguiler takes a card on an opponent's adventure: I may cast it, they
// may not.
func TestAdventurerBeguilerTakesTheAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	card := uuid.New()
	plain := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: card, Name: "Giant", TypeLine: "Creature — Giant", ManaCost: "{2}{R}", Power: 4, Toughness: 3, Owner: opp.ID, Controller: opp.ID})
		g.Exile.PushTop(game.Card{InstanceID: plain, Name: "Exiled Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
		g.SendOnAnAdventureForEffect(card, opp.ID, uuid.Nil, "test")
	})
	g.BumpLayerVersionForTest()
	effectstest.CastCatalogSpell(t, g, "Adventurer Beguiler", "Creature — Human Warlock", cardsa.AdventurerBeguilerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// A card in exile that is not on an adventure is no legal target.
	var notOn bool
	g.ReadSnapshot(func() { notOn = !g.OnAnAdventureForEffect(plain) })
	if !notOn {
		t.Error("a plain exiled card reads as on an adventure")
	}
	pick := game.TargetRef{Kind: game.TargetCard, ID: card}
	effectstest.AssistCardSettle(t, g, me.ID, &pick, true)
	var holder uuid.UUID
	g.ReadSnapshot(func() { holder, _ = g.OnAnAdventureLocked(card) })
	if holder != me.ID {
		t.Fatalf("the card is on an adventure for %s, want me", holder)
	}
	effectstest.FloatMana(t, g, opp, "{R}{R}{R}")
	if err := g.CastSpell(opp.ID, card, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Error("the previous holder cast it")
	}
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("I cast it from its adventure: %v", err)
	}
}
