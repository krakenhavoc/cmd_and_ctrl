package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsri "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/ri"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// robby_another_dwarf_test.go — S82 GAP9 seam S9-16 (#6479): a granted
// squad whose ONE entry trigger makes every copy.

func robbyCast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) (uuid.UUID, error) {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	return c.InstanceID, g.CastSpell(p.ID, c.InstanceID, params)
}

func robbyCopies(g *game.Game, name string) (cards, tokens []*game.Card) {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Name != name {
			continue
		}
		if c.IsToken() {
			tokens = append(tokens, c)
		} else {
			cards = append(cards, c)
		}
	}
	return cards, tokens
}

func robbyBoard(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Robby, Another Dwarf", "Legendary Creature — Dwarf Warrior", cardsri.RobbyAnotherDwarfOracle, 3, 3)
	return g, me
}

func TestRobbyAnotherDwarfIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(cardsri.RobbyAnotherDwarfOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%s caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
}

// A legendary Dwarf paid squad twice: one trigger, two token copies made
// together, neither legendary, and the card keeps its supertype.
func TestRobbySquadMakesEveryCopyFromOneTrigger(t *testing.T) {
	g, me := robbyBoard(t)
	effectstest.B10AddMana(me, "W", "W", "W", "W", "W", "W")
	lord, err := robbyCast(t, g, me, game.Card{Name: "Dwarf Lord", TypeLine: "Legendary Creature — Dwarf Noble", ManaCost: "{1}{W}", Power: 2, Toughness: 2},
		game.CastSpellParams{Strict: true, OptionalCosts: []int{0, 0}})
	if err != nil {
		t.Fatalf("cast with squad paid twice: %v", err)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana left, want 0: {1}{W} plus {2} twice", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	triggers := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventTrigger && ev.Source == lord {
			triggers++
		}
	}
	if triggers != 1 {
		t.Errorf("%d squad triggers placed, want 1", triggers)
	}
	effectstest.PassPriorityAroundTable(t, g)
	cards, tokens := robbyCopies(g, "Dwarf Lord")
	if len(cards) != 1 || len(tokens) != 2 {
		t.Fatalf("%d cards and %d tokens, want 1 and 2", len(cards), len(tokens))
	}
	for _, tok := range tokens {
		if tok.IsLegendary() {
			t.Error("a squad token is legendary")
		}
	}
	if !cards[0].IsLegendary() {
		t.Error("the card lost legendary")
	}
}

// An Equipment spell has squad too; a Bear does not; squad not paid makes
// nothing.
func TestRobbySquadReachesEquipmentButNotOtherCreatures(t *testing.T) {
	g, me := robbyBoard(t)
	effectstest.B10AddMana(me, "W", "W", "W", "W", "W")
	if _, err := robbyCast(t, g, me, game.Card{Name: "Plain Sword", TypeLine: "Artifact — Equipment", ManaCost: "{1}"},
		game.CastSpellParams{Strict: true, OptionalCosts: []int{0, 0}}); err != nil {
		t.Fatalf("Equipment with squad: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if _, tokens := robbyCopies(g, "Plain Sword"); len(tokens) != 2 {
		t.Errorf("%d Equipment tokens, want 2", len(tokens))
	}

	g2, me2 := robbyBoard(t)
	effectstest.B10AddMana(me2, "G", "G", "G", "G")
	if _, err := robbyCast(t, g2, me2, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2},
		game.CastSpellParams{Strict: true, OptionalCosts: []int{0}}); err == nil {
		t.Error("a Bear was cast paying a squad Robby does not give it")
	}

	g3, me3 := robbyBoard(t)
	effectstest.B10AddMana(me3, "W", "W")
	if _, err := robbyCast(t, g3, me3, game.Card{Name: "Hill Dwarf", TypeLine: "Creature — Dwarf", ManaCost: "{1}{W}", Power: 2, Toughness: 2},
		game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast without squad: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g3)
	effectstest.PassPriorityAroundTable(t, g3)
	if _, tokens := robbyCopies(g3, "Hill Dwarf"); len(tokens) != 0 {
		t.Errorf("%d tokens without squad paid", len(tokens))
	}
}
