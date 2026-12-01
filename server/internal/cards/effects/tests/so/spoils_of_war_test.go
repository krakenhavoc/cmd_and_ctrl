package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// spoils_of_war_test.go — #5458 (S82): "X is the number of artifact and/or
// creature cards in an opponent's graveyard as you cast this spell.
// Distribute X +1/+1 counters among any number of target creatures."

const spoilsOfWarOracle = "f3240a86-28b6-4338-9a59-1fb6f795d713"

func spoilsGraveyard(g *game.Game, p *game.Player, typeLines ...string) {
	g.WithWriteLock(func() {
		p.Graveyard.Cards = nil
		for _, tl := range typeLines {
			c := game.NewCard("Dead "+tl, p.ID)
			c.TypeLine = tl
			p.Graveyard.PushTop(c)
		}
	})
}

// The clause it was skipped for (CR 107.3c): X must be one opponent's
// count of artifact and/or creature cards; an artifact creature counts
// once, and an instant not at all.
func TestSpoilsOfWarXIsAnOpponentsGraveyardCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spoilsGraveyard(g, g.Seats[1], "Artifact", "Creature — Bear", "Artifact Creature — Golem", "Instant")
	spoilsGraveyard(g, g.Seats[2], "Creature — Elf")
	spoilsGraveyard(g, g.Seats[3])
	a := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Elk", "Creature — Elk", 2, 2)
	spell := effectstest.PutInHand(me, game.Card{Name: "Spoils of War", TypeLine: "Sorcery", OracleID: spoilsOfWarOracle, ManaCost: "{X}{B}"})
	effectstest.FillPoolColored(me, "B", 4)
	targets := []game.TargetRef{{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: b}}
	for _, x := range []int{2, 4} {
		dist := map[uuid.UUID]int{a: 1, b: x - 1}
		if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, XValue: x, Targets: targets, Distribution: dist}); err == nil {
			t.Fatalf("X = %d, no opponent's count, was accepted", x)
		}
		if me.ManaPool.Total() != 4 || !me.Hand.Contains(spell) {
			t.Fatalf("X = %d: a refused cast paid something", x)
		}
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, XValue: 3, Targets: targets,
		Distribution: map[uuid.UUID]int{a: 1, b: 2}}); err != nil {
		t.Fatalf("X = 3: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, a, game.CounterPlusOne); got != 1 {
		t.Errorf("the Bear has %d counters, want 1", got)
	}
	if got := effectstest.CounterCount(g, b, game.CounterPlusOne); got != 2 {
		t.Errorf("the Elk has %d counters, want 2", got)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v, want {3}{B} spent", me.ManaPool)
	}
}

// An empty opponent graveyard makes X = 0 a legal count.
func TestSpoilsOfWarAtZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats[1:] {
		spoilsGraveyard(g, p)
	}
	spell := effectstest.PutInHand(me, game.Card{Name: "Spoils of War", TypeLine: "Sorcery", OracleID: spoilsOfWarOracle, ManaCost: "{X}{B}"})
	effectstest.FillPoolColored(me, "B", 2)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, XValue: 1}); err == nil {
		t.Fatal("X = 1 with every opponent's graveyard empty was accepted")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, XValue: 0}); err != nil {
		t.Fatalf("X = 0: %v", err)
	}
}
