package aiseat_test

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// landfall_kick_game_test.go is #7995's second row (seed 7507404 turn 7,
// otc-desert-bloom) through the production runner and the engine's own mana
// payment: Sol Ring and five lands, with Dune Chanter's "lands you control
// have {T}: Add one mana of any color", and a Forest to play. A creature card
// in the graveyard is what Marshal's Anthem's kick returns.
//
// Forest first makes 6 lands + 2 = 8: the Anthem kicked once (6) and Lotus
// Cobra (2), and Llanowar Elves stay in hand. Cobra first leaves 5, and the
// Forest adds its own mana and Cobra's: 7, the same Anthem and the Elves.

// landfallKickTurn plays the bot's precombat main and returns the cards that
// left its hand, in order, and whether Lost Bear came back.
func landfallKickTurn(t *testing.T, graveyard []game.Card, off ...func(*heuristic.Config)) (played []string, returned bool) {
	t.Helper()
	room := newRoom(t, 4, 7995)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	creature := func(name, oracle, typeLine, cost string, power, toughness int) game.Card {
		c := giftCard(name, oracle, "Creature — "+typeLine, cost)
		c.Power, c.Toughness = power, toughness
		return c
	}
	hand := []game.Card{
		{Name: "Forest", TypeLine: "Basic Land — Forest"},
		giftCard("Marshal's Anthem", "41fb2b0e-d0a0-4e47-a6f3-fc9860ade65a", "Enchantment", "{2}{W}{W}"),
		creature("Lotus Cobra", "8ad91f64-ccab-4edc-bd54-b2ee9267d614", "Snake", "{1}{G}", 2, 1),
		creature("Beast Whisperer", "5da7eea8-bb9e-47ce-a554-8a1ee058bd7a", "Elf Druid", "{2}{G}{G}", 2, 3),
		creature("Llanowar Elves", "68954295-54e3-4303-a6bc-fc4547a4e3a3", "Elf Druid", "{G}", 1, 1),
	}
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards, p.Command.Cards = nil, nil
		}
		for _, c := range []game.Card{
			{Name: "Mountain", TypeLine: "Basic Land — Mountain"},
			{Name: "Forest", TypeLine: "Basic Land — Forest"},
			{Name: "Forest", TypeLine: "Basic Land — Forest"},
			giftCard("Spectator Seating", "cf6d10ed-85c3-48f2-8ba0-2960e03b408b", "Land", ""),
			giftCard("Cactus Preserve", "8da29533-f389-4bc2-ab9b-b469f893a362", "Land — Desert", ""),
			giftCard("Sol Ring", "6ad8011d-3471-4369-9d68-b264cc027487", "Artifact", "{1}"),
			creature("Dune Chanter", "7811b50d-af76-43cd-8753-43cf65fbefa3", "Plant Druid", "{2}{G}", 2, 3),
		} {
			seedBattlefield(g, me, c)
		}
		for _, c := range graveyard {
			seedGraveyard(g, me, c)
		}
		for _, c := range hand {
			seedHand(g, me, c)
		}
	})
	g.BumpLayerVersionForTest()

	cfg := heuristic.DefaultConfig()
	for _, f := range off {
		f(&cfg)
	}
	var bots []*aiseat.Runner
	for _, p := range g.Seats {
		c := heuristic.DefaultConfig()
		if p.ID == me.ID {
			c = cfg
		}
		bots = append(bots, aiseat.NewStepped(room, p.ID, heuristic.NewWithConfig(c), aiseat.Config{MaxActionsPerWake: 1}, testLogger()))
	}
	inHand := func(name string) bool {
		return slices.ContainsFunc(me.Hand.Cards, func(c game.Card) bool { return c.Name == name })
	}
	for i := 0; i < 80 && g.Turn.Step == game.StepPrecombatMain; i++ {
		for j, b := range bots {
			if g.Turn.Step != game.StepPrecombatMain {
				break
			}
			b.Step(context.Background())
			if n := b.Stats().Rejected; n != 0 {
				t.Fatalf("the engine refused %d of seat %d's moves", n, j)
			}
			for _, c := range hand {
				if !inHand(c.Name) && !slices.Contains(played, c.Name) {
					played = append(played, c.Name)
				}
			}
		}
	}
	for i := range g.Battlefield.Cards {
		returned = returned || g.Battlefield.Cards[i].Name == "Lost Bear"
	}
	return played, returned
}

func kicksOff(c *heuristic.Config) { c.LandfallSpendCountsKicks = false }

func TestAKickedCastPutsCobraAheadOfTheLand7995(t *testing.T) {
	kick := []game.Card{stealBear("Lost Bear", "{3}{G}", 4)}
	played, returned := landfallKickTurn(t, kick)
	if want := []string{"Lotus Cobra", "Forest", "Marshal's Anthem", "Llanowar Elves"}; !slices.Equal(played, want) || !returned {
		t.Errorf("played %v, Lost Bear back %v; want %v and the Bear", played, returned, want)
	}
	played, returned = landfallKickTurn(t, kick, kicksOff)
	if want := []string{"Forest", "Marshal's Anthem", "Lotus Cobra"}; !slices.Equal(played, want) || !returned {
		t.Errorf("switch off: played %v, Lost Bear back %v; want the game's %v (the test shows no difference)", played, returned, want)
	}
}

// With no creature card to return, the bot pays no kick, so the turn is the
// one it plays with the switch off.
func TestAnAnthemWithNothingToReturnIsReadUnkicked7995(t *testing.T) {
	played, _ := landfallKickTurn(t, nil)
	was, _ := landfallKickTurn(t, nil, kicksOff)
	if !slices.Equal(played, was) || len(played) == 0 || played[0] != "Forest" {
		t.Errorf("played %v, switch off %v; want the same turn, the Forest first", played, was)
	}
}
