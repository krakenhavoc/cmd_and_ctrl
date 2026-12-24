package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const botKaustOracle = "af78c13f-67f8-42bf-b012-482a48af4f31"

// #7644: through a whole combat on the engine, the bot attacks with its
// face-down creature, keeps Kaust home, turns the attacker up with him and
// draws the card. This also pins the engine's wording to what
// face_up_tapper.go keys on, since the policy cannot import game. With the
// switch off Kaust is never used.
func TestHeuristicTurnsItsFaceDownAttackerUpWithKaust(t *testing.T) {
	for _, tc := range []struct {
		name string
		on   bool
	}{{"on", true}, {"off", false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSettledTable(t, 11)
			seat := g.Seats[g.Turn.ActiveSeat]
			bear := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{4}{G}", Power: 5, Toughness: 5, Owner: seat.ID, Controller: seat.ID}
			rock := game.Card{InstanceID: uuid.New(), Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{6}", Owner: seat.ID, Controller: seat.ID}
			g.WithWriteLock(func() {
				seat.Library.PushTop(bear)
				seat.Library.PushTop(rock)
				if err := g.ManifestDreadKeyedForEffect(seat.ID, uuid.Nil, hookTail(func(*game.Game, game.TailOutcome) error { return nil })); err != nil {
					t.Fatalf("ManifestDreadKeyedForEffect: %v", err)
				}
			})
			cfg := heuristic.DefaultConfig()
			cfg.PriceFaceUpTapper = tc.on
			pol := heuristic.NewWithConfig(cfg)
			driveChoices(t, g, pol, seat.ID, 4)
			kaust := limitPush(g, seat, "Kaust, Eyes of the Glade", "Legendary Creature — Dryad Detective", botKaustOracle, 2, 2)
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					g.Battlefield.Cards[i].SummonedThisTurn = false
				}
			})
			advanceToStep(t, g, game.StepDeclareAttackers)
			hand := seat.Hand.Size()
			var bearAttacked, kaustAttacked, upBeforeBlocks bool
			driveOneCombatWatching(t, g, pol, func() {
				for i := range g.Battlefield.Cards {
					c := &g.Battlefield.Cards[i]
					if c.AttackingTarget != uuid.Nil {
						bearAttacked = bearAttacked || c.InstanceID == bear.InstanceID
						kaustAttacked = kaustAttacked || c.InstanceID == kaust
					}
					if c.InstanceID == bear.InstanceID && !c.FaceDown && g.Turn.Step == game.StepDeclareAttackers {
						upBeforeBlocks = true
					}
				}
			})
			faceUp := false
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.InstanceID == bear.InstanceID {
					faceUp = !c.FaceDown
				}
			}
			if !bearAttacked || upBeforeBlocks {
				t.Errorf("the face-down creature attacked: %v, turned up before blocks: %v; want true, false", bearAttacked, upBeforeBlocks)
			}
			if faceUp != tc.on || kaustAttacked == tc.on {
				t.Errorf("turned up: %v, Kaust attacked: %v; want %v, %v", faceUp, kaustAttacked, tc.on, !tc.on)
			}
			want := hand
			if tc.on {
				want++
			}
			if got := seat.Hand.Size(); got != want {
				t.Errorf("hand after combat: %d cards, want %d", got, want)
			}
		})
	}
}
