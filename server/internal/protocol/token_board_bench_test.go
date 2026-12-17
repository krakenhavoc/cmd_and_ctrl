package protocol

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// BenchmarkViewOfGameTokenBoard is #6753's board: four seats of 50
// permanents each (10 each of Forest, Treasure, Food, Clue and Squirrel).
// The view asks the "players can't pay life or sacrifice …" world rules
// per ability row, and the enumeration per activated ability; each ask
// was a walk of the battlefield.
func BenchmarkViewOfGameTokenBoard(b *testing.B) {
	for _, perKind := range []int{5, 10} {
		g := tokenBoard(b, perKind)
		b.Run(fmt.Sprintf("permanents=%d", len(g.Battlefield.Cards)), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_ = ViewOfGame(g)
			}
		})
	}
}

func tokenBoard(tb testing.TB, perKind int) *game.Game {
	tb.Helper()
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			tb.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(6753, 1))); err != nil {
		tb.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			tb.Fatalf("KeepHand: %v", err)
		}
	}
	for i := 0; g.Turn.Step != game.StepPrecombatMain; i++ {
		if i > 40 {
			tb.Fatalf("never reached the main phase (at %s)", g.Turn.Step)
		}
		if _, err := g.AdvanceStep(); err != nil {
			tb.Fatalf("AdvanceStep: %v", err)
		}
	}
	nothing := func(*game.Game, *game.StackItem) error { return nil }
	kinds := []game.Card{
		{Name: "Forest", TypeLine: "Basic Land — Forest"},
		{Name: "Treasure", TypeLine: "Token Artifact — Treasure", ManaAbilities: []game.ManaAbilityShape{{
			TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color",
		}}},
		{Name: "Food", TypeLine: "Token Artifact — Food", ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label: "{2}, {T}, Sacrifice this artifact: You gain 3 life",
			Cost:  game.AbilityCost{Tap: true, SacrificeSelf: true, Mana: "{2}"}, Effect: nothing,
		}}},
		{Name: "Clue", TypeLine: "Token Artifact — Clue", ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label: "{2}, Sacrifice this artifact: Draw a card",
			Cost:  game.AbilityCost{SacrificeSelf: true, Mana: "{2}"}, Effect: nothing,
		}}},
		{Name: "Squirrel", TypeLine: "Token Creature — Squirrel", Power: 1, Toughness: 1, Colors: []string{"G"}},
	}
	for _, p := range g.Seats {
		p.Hand.Cards = nil
		for range perKind {
			for _, k := range kinds {
				c := k
				c.InstanceID = uuid.New()
				c.Owner, c.Controller = p.ID, p.ID
				c.KnownBy = make(map[uuid.UUID]bool, len(g.Seats))
				for _, s := range g.Seats {
					c.KnownBy[s.ID] = true
				}
				g.Battlefield.PushTop(c)
			}
		}
	}
	return g
}
