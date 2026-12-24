package legal_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// BenchmarkHeldCardsPayment times one auto-tap plan weighed against a
// hand of seven, with the real card catalog wired: what every payment
// runs (#7677 prices each held card once per payment). "wait" is the same
// payment on an opponent's turn (#7678).
func BenchmarkHeldCardsPayment(b *testing.B) {
	for _, extra := range []int{0, 60, 180} {
		for _, turn := range []string{"own", "wait"} {
			g := game.NewGame()
			for i := range 4 {
				deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
				for j := range 20 {
					deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
				}
				if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
					b.Fatal(err)
				}
			}
			if err := g.Start(rand.New(rand.NewPCG(7677, 1))); err != nil {
				b.Fatal(err)
			}
			for _, p := range g.Seats {
				if err := g.KeepHand(p.ID); err != nil {
					b.Fatal(err)
				}
			}
			for i := 0; g.Turn.Step != game.StepPrecombatMain; i++ {
				if _, err := g.AdvanceStep(); err != nil || i > 40 {
					b.Fatalf("never reached the main phase: %v", err)
				}
			}
			me := g.Seats[g.Turn.ActiveSeat]
			if turn == "wait" {
				me = g.Seats[(g.Turn.ActiveSeat+1)%4]
			}
			card := func(p *game.Player, name, cost, typeLine string) game.Card {
				c := game.NewCard(name, p.ID)
				c.Controller, c.ManaCost, c.TypeLine = p.ID, cost, typeLine
				return c
			}
			var board []game.Card
			for _, s := range []string{"Forest", "Island", "Mountain", "Swamp", "Plains", "Forest", "Island", "Mountain"} {
				board = append(board, card(me, s, "", "Basic Land — "+s))
			}
			signet := card(me, "Izzet Signet", "{2}", "Artifact")
			signet.ManaAbilities = []game.ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}", Label: "{1}, {T}: Add {U}{R}"}}
			board = append(board, signet)
			for i := range extra {
				board = append(board, card(g.Seats[i%4], fmt.Sprintf("Bear %d", i), "{1}{G}", "Creature — Bear"))
			}
			g.WithWriteLock(func() {
				for _, c := range board {
					g.Battlefield.PushTop(c)
				}
				me.Hand.Cards = nil
				for _, c := range [][3]string{
					{"Bolt", "{R}", "Instant"},
					{"Counterspell", "{U}{U}", "Instant"},
					{"Bear", "{1}{G}", "Creature — Bear"},
					{"Angel", "{3}{W}{W}", "Creature — Angel"},
					{"Charm", "{U}{R}", "Instant"},
					{"Planning", "{1}{U}", "Sorcery"},
					{"Zombie", "{2}{B}", "Creature — Zombie"},
				} {
					me.Hand.PushTop(card(me, c[0], c[1], c[2]))
				}
			})
			cost, err := game.ParseCost("{2}{G}")
			if err != nil {
				b.Fatal(err)
			}
			b.Run(fmt.Sprintf("%s/extra=%d", turn, extra), func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					if _, ok := g.AutoTapPlanToppingUp(me.ID, cost, 0, game.ManaSpendContext{}, nil, 0); !ok {
						b.Fatal("no plan")
					}
				}
			})
		}
	}
}
