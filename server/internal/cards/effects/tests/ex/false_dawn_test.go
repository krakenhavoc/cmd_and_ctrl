package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// false_dawn_test.go — S82 seam "mana-color-replacement" (#5458, #5614):
// False Dawn driven through the engine.

const falseDawnOracle = "efd9cc25-f445-4de0-9a69-adab9f8878f4"

func castFalseDawn(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "False Dawn", "Sorcery", falseDawnOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
}

// castGreenStrict casts a {G} creature from my hand paying from my pool.
func castGreenStrict(g *game.Game, me *game.Player) error {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid",
		OracleID: effectstest.ActLlanowarElvesOracle, ManaCost: "{G}", Power: 1, Toughness: 1,
		Owner: me.ID, Controller: me.ID})
	return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
}

// The coloured mana my abilities add is white; an opponent's is not; and
// I draw a card.
func TestFalseDawnMakesTheColoredManaYouAddWhite(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B21Push(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", effectstest.ActLlanowarElvesOracle, 1, 1, "G")
	theirs := effectstest.B21Push(g, opp.ID, "Llanowar Elves", "Creature — Elf Druid", effectstest.ActLlanowarElvesOracle, 1, 1, "G")
	hand := me.Hand.Size()
	castFalseDawn(t, g)
	if me.Hand.Size() != hand+1 {
		t.Fatalf("hand %d → %d: False Dawn draws a card", hand, me.Hand.Size())
	}
	g.WithWriteLock(func() { me.ManaPool = nil; opp.ManaPool = nil })
	effectstest.TapForMana(t, g, me.ID, mine)
	if got := effectstest.SortedPool(me); len(got) != 1 || got[0] != "W" {
		t.Fatalf("my Elves made %v, want {W}", got)
	}
	effectstest.TapForMana(t, g, opp.ID, theirs)
	if got := effectstest.SortedPool(opp); len(got) != 1 || got[0] != "G" {
		t.Fatalf("an opponent's Elves made %v, want {G}", got)
	}
}

// White mana pays a {G} this turn; without False Dawn it does not.
func TestFalseDawnLetsWhiteManaPayAnyColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool = nil })
	effectstest.FloatForTest(g, me, "W")
	if err := castGreenStrict(g, me); err == nil {
		t.Fatal("white mana paid {G} without False Dawn")
	}
	castFalseDawn(t, g)
	g.WithWriteLock(func() { me.ManaPool = nil })
	effectstest.FloatForTest(g, me, "W")
	if err := castGreenStrict(g, me); err != nil {
		t.Fatalf("white mana could not pay {G} under False Dawn: %v", err)
	}
}

// Both effects end with the turn.
func TestFalseDawnLastsUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	elf := effectstest.B21Push(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", effectstest.ActLlanowarElvesOracle, 1, 1, "G")
	castFalseDawn(t, g)
	effectstest.StepToSeat(t, g, 0, game.StepUpkeep)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool = nil })
	effectstest.TapForMana(t, g, me.ID, elf)
	if got := effectstest.SortedPool(me); len(got) != 1 || got[0] != "G" {
		t.Fatalf("next turn my Elves made %v, want {G}", got)
	}
	g.WithWriteLock(func() { me.ManaPool = nil })
	effectstest.FloatForTest(g, me, "W")
	if err := castGreenStrict(g, me); err == nil {
		t.Fatal("white mana paid {G} on a later turn")
	}
}
