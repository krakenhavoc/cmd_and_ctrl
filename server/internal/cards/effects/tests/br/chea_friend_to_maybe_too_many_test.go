package testsbr

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const cheaOracle = "c3020f78-15d5-4166-a610-75522a454e0a"

func TestCheaIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(cheaOracle)
	if !ok {
		t.Fatal("Chea, Friend to Maybe Too Many is not registered")
	}
	if spec.Name != "Chea, Friend to Maybe Too Many" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// "Familiar spells you cast have flash": a Bird and a creature with
// "Familiar" in its name are cast on an opponent's turn; a Bear, and a
// noncreature card named "Familiar", are not.
func TestCheaGivesFamiliarSpellsFlash(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Chea, Friend to Maybe Too Many", "Legendary Creature — Human Wizard", cheaOracle, 2, 4)
	effectstest.AdvanceToMainOf(t, g, 1)
	cast := func(name, typeLine string) error {
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		})
		return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
	}
	if err := cast("Bear", "Creature — Bear"); !errors.Is(err, game.ErrSorcerySpeedRequired) {
		t.Fatalf("a Bear on an opponent's turn: got %v, want ErrSorcerySpeedRequired", err)
	}
	if err := cast("Familiar Ground", "Enchantment"); !errors.Is(err, game.ErrSorcerySpeedRequired) {
		t.Fatalf("a noncreature named Familiar on an opponent's turn: got %v, want ErrSorcerySpeedRequired", err)
	}
	if err := cast("Owl", "Creature — Bird"); err != nil {
		t.Fatalf("a Bird on an opponent's turn: %v", err)
	}
	if err := cast("Rat Familiar", "Creature — Rat"); err != nil {
		t.Fatalf("a creature named Familiar on an opponent's turn: %v", err)
	}
}

// Without Chea the Bird keeps its sorcery-speed window.
func TestCheaFlashNeedsChea(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 1)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Owl", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); !errors.Is(err, game.ErrSorcerySpeedRequired) {
		t.Fatalf("a Bird without Chea: got %v, want ErrSorcerySpeedRequired", err)
	}
}

// "{T}: Add X {G} and each opponent loses X life": X counts the familiars
// you control (a Bird, a Cat, a changeling), not a Bear and not an
// opponent's Bird.
func TestCheaAddsGreenAndDrainsEachOpponentPerFamiliar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	chea := effectstest.B12Push(g, me.ID, "Chea, Friend to Maybe Too Many", "Legendary Creature — Human Wizard", cheaOracle, 2, 4)
	effectstest.B12Creature(g, me.ID, "Owl", "Creature — Bird", 1, 1)
	effectstest.B12Creature(g, me.ID, "Kitty", "Creature — Cat", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, g.Seats[1].ID, "Their Owl", "Creature — Bird", 1, 1)
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Life
	}
	if err := g.ActivateManaAbility(me.ID, chea, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if pool := effectstest.PoolColours(me); pool["G"] != 2 {
		t.Errorf("pool %v, want {G}{G}", pool)
	}
	if g.Stack.Size() != 0 {
		t.Error("a mana ability used the stack")
	}
	for _, p := range g.Seats {
		want := before[p.ID] - 2
		if p.ID == me.ID {
			want = before[p.ID]
		}
		if p.Life != want {
			t.Errorf("seat %v life %d, want %d", p.ID, p.Life, want)
		}
	}
}

// No familiars: no mana and no life loss, but the ability still taps.
func TestCheaWithNoFamiliarsAddsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	chea := effectstest.B12Push(g, me.ID, "Chea, Friend to Maybe Too Many", "Legendary Creature — Human Wizard", cheaOracle, 2, 4)
	opp := g.Seats[1]
	life := opp.Life
	if err := g.ActivateManaAbility(me.ID, chea, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if me.ManaPool.Total() != 0 || opp.Life != life {
		t.Errorf("pool %d, opponent life %d (was %d)", me.ManaPool.Total(), opp.Life, life)
	}
}
