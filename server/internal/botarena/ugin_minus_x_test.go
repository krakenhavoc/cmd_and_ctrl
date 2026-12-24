package botarena_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ugin_minus_x_test.go is #7789 (judged55, seed 7855502, round 13): Ugin,
// the Spirit Dragon's −X ("Exile each permanent with mana value X or less
// that's one or more colors") declared no sweep, so every X was priced at
// the flat activate, and the bot took X=9 (+2.30): it exiled its own
// Atraxa, two Lilianas and Tyvar for a smaller opposing board.

const oracleUginSpiritDragon = "eecb3047-a563-441a-9175-200421981ac3"

// uginBoard is the bot's Ugin at 10 loyalty, its `mine` permanents and
// two colored creatures for each opponent, with mana values 2 and 4.
func uginBoard(t *testing.T, mine []game.Card) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := 0; j < 20; j++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 40 && g.Turn.Step != game.StepPrecombatMain; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards = nil
	put := func(p *game.Player, c game.Card) uuid.UUID {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	ugin := put(me, game.Card{
		Name: "Ugin, the Spirit Dragon", TypeLine: "Legendary Planeswalker — Ugin",
		ManaCost: "{8}", OracleID: oracleUginSpiritDragon,
		Counters: map[string]int{"loyalty": 10},
	})
	for _, c := range mine {
		put(me, c)
	}
	for k := 1; k < 4; k++ {
		opp := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
		put(opp, game.Card{Name: fmt.Sprintf("Bear %d", k), TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		put(opp, game.Card{Name: fmt.Sprintf("Knight %d", k), TypeLine: "Creature — Human Knight", ManaCost: "{2}{W}{W}", Power: 3, Toughness: 4})
	}
	return g, me, ugin
}

// uginChoice is the label of the move the policy makes on the board.
func uginChoice(t *testing.T, pol *heuristic.Policy, g *game.Game, me *game.Player) string {
	t.Helper()
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	in.Moves = moves
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return moves[d.Index].Label + " | " + d.Reason
}

func TestUginMinusXSparesTheBotsOwnColoredBoard(t *testing.T) {
	g, me, _ := uginBoard(t, []game.Card{
		{Name: "Atraxa, Praetors' Voice", TypeLine: "Legendary Creature — Phyrexian Angel Horror", ManaCost: "{G}{W}{U}{B}", Power: 4, Toughness: 4},
		{Name: "Liliana, Dreadhorde General", TypeLine: "Legendary Planeswalker — Liliana", ManaCost: "{4}{B}{B}", Counters: map[string]int{"loyalty": 7}},
		{Name: "Liliana, Death's Majesty", TypeLine: "Legendary Planeswalker — Liliana", ManaCost: "{3}{B}{B}", Counters: map[string]int{"loyalty": 7}},
		{Name: "Tyvar, Jubilant Brawler", TypeLine: "Legendary Planeswalker — Tyvar", ManaCost: "{1}{B}{G}", Counters: map[string]int{"loyalty": 6}},
	})
	got := uginChoice(t, heuristic.New(), g, me)
	for x := 3; x <= 10; x++ {
		if strings.Contains(got, fmt.Sprintf("−X: Exile each permanent with mana value X or less that's one or more colors. for X=%d ", x)) {
			t.Errorf("the heuristic exiled its own Tyvar, Lilianas and Atraxa: %s", got)
		}
	}
}

func TestUginMinusXTakesAnOpposingColoredBoard(t *testing.T) {
	g, me, _ := uginBoard(t, []game.Card{
		{Name: "Karn's Construct", TypeLine: "Artifact Creature — Construct", ManaCost: "{6}", Power: 6, Toughness: 6},
	})
	got := uginChoice(t, heuristic.New(), g, me)
	if !strings.Contains(got, "for X=4 ") && !strings.Contains(got, "for X=5 ") {
		t.Errorf("the heuristic chose %s; want Ugin's −X at 4, which exiles all six opposing creatures and nothing of its own", got)
	}
	off := heuristic.New().Config()
	off.PriceColoredSweeps = false
	if got := uginChoice(t, heuristic.NewWithConfig(off), g, me); strings.Contains(got, "for X=4 ") {
		t.Errorf("with PriceColoredSweeps off the heuristic still chose %s; the test no longer shows the difference", got)
	}
}
