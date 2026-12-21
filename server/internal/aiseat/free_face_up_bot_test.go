package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6764: a free "you may turn a face-down creature you control face up"
// (Ugin's Mastery here; Zimone and Bustle ask the same question) is
// taken. Every answer scored the same before, so the bot chose nothing.
// This also pins the engine's wording to what free_face_up.go keys on,
// since the policy cannot import game.
func TestHeuristicTurnsItsManifestFaceUpForFree(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cfg    func() heuristic.Config
		faceUp bool
	}{
		{"on", heuristic.DefaultConfig, true},
		{"off", func() heuristic.Config { c := heuristic.DefaultConfig(); c.PriceFreeFaceUp = false; return c }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSettledTable(t, 11)
			seat := g.Seats[0]
			bear := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: seat.ID, Controller: seat.ID}
			rock := game.Card{InstanceID: uuid.New(), Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{6}", Owner: seat.ID, Controller: seat.ID}
			g.WithWriteLock(func() {
				seat.Library.PushTop(bear)
				seat.Library.PushTop(rock)
				if err := g.ManifestDreadKeyedForEffect(seat.ID, uuid.Nil, hookTail(func(*game.Game, game.TailOutcome) error { return nil })); err != nil {
					t.Fatalf("ManifestDreadKeyedForEffect: %v", err)
				}
			})
			pol := heuristic.NewWithConfig(tc.cfg())
			driveChoices(t, g, pol, seat.ID, 4)
			g.WithWriteLock(func() {
				if err := effects.Cmdr2S37OfferTurnFaceUp(g, &game.StackItem{Kind: game.StackItemSpell, Controller: seat.ID, Owner: seat.ID}); err != nil {
					t.Fatalf("offer: %v", err)
				}
			})
			if took := driveChoices(t, g, pol, seat.ID, 4); len(took) != 1 {
				t.Fatalf("took %v, want one answer to the face-up prompt", took)
			}
			var faceDown, found bool
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					if c := &g.Battlefield.Cards[i]; c.InstanceID == bear.InstanceID {
						found, faceDown = true, c.FaceDown
					}
				}
			})
			if !found {
				t.Fatal("the bear was not manifested")
			}
			if faceDown == tc.faceUp {
				t.Errorf("face down after the prompt: %v, want %v", faceDown, !tc.faceUp)
			}
		})
	}
}
