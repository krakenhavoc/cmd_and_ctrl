package botarena_test

import (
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

// graveyard_target_order_test.go is #8024 (bot81, seed 8181206, round
// 12): Scavenging Ooze's "exile target card from a graveyard" has one
// candidate per card in every graveyard, and the enumerator's cap (12)
// kept the engine's own order, the first seat's graveyard oldest first.
// Sheoldred, Whispering One, the reanimation target, was never offered.

const (
	oracleScavengingOoze          = "1ff25f67-36a7-4cfa-a2b1-2135b5b6fb67"
	oracleSheoldredWhisperingOne  = "9218b56d-aaec-482f-99e9-d95d227bfe25"
	sheoldredWhisperingOneName    = "Sheoldred, Whispering One"
	graveyardTargetOrderFillCount = 20
)

// oozeBoard is the bot's Scavenging Ooze and an untapped Forest in its
// precombat main phase, and an opponent's graveyard of twenty one-mana
// sorceries put there before Sheoldred, Whispering One.
func oozeBoard(t *testing.T) (*game.Game, *game.Player) {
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
	if err := g.Start(rand.New(rand.NewPCG(8, 24))); err != nil {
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
	known := func(c *game.Card) {
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
	}
	for _, c := range []game.Card{
		{Name: "Scavenging Ooze", TypeLine: "Creature — Ooze", ManaCost: "{1}{G}", OracleID: oracleScavengingOoze, Power: 2, Toughness: 2},
		{Name: "Forest", TypeLine: "Basic Land — Forest"},
	} {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		known(&c)
		g.Battlefield.PushTop(c)
	}
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i := 0; i < graveyardTargetOrderFillCount; i++ {
		c := game.Card{InstanceID: uuid.New(), Name: fmt.Sprintf("Spent %d", i), TypeLine: "Sorcery", ManaCost: "{B}", Owner: opp.ID, Controller: opp.ID}
		known(&c)
		opp.Graveyard.PushTop(c)
	}
	sheoldred := game.Card{InstanceID: uuid.New(), Name: sheoldredWhisperingOneName, TypeLine: "Legendary Creature — Phyrexian Praetor",
		ManaCost: "{5}{B}{B}", OracleID: oracleSheoldredWhisperingOne, Power: 6, Toughness: 6, Owner: opp.ID, Controller: opp.ID}
	known(&sheoldred)
	opp.Graveyard.PushTop(sheoldred)
	return g, me
}

// oozeOffers counts the Ooze's activations on offer and whether one
// targets Sheoldred.
func oozeOffers(t *testing.T, pol *heuristic.Policy, g *game.Game, me *game.Player) (n int, sheoldred bool) {
	t.Helper()
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	for _, m := range legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()}) {
		if m.Kind != legal.KindActivate || !strings.HasPrefix(m.Label, "Scavenging Ooze:") {
			continue
		}
		n++
		if strings.HasSuffix(m.Label, "targeting "+sheoldredWhisperingOneName) {
			sheoldred = true
		}
	}
	return n, sheoldred
}

func TestGraveyardTargetOrderOffersTheReanimationTargetPastTheCap(t *testing.T) {
	g, me := oozeBoard(t)
	n, got := oozeOffers(t, heuristic.New(), g, me)
	if n == 0 || n > graveyardTargetOrderFillCount {
		t.Fatalf("%d Ooze activations on offer; want the cap to bite on %d graveyard cards", n, graveyardTargetOrderFillCount+1)
	}
	if !got {
		t.Errorf("Scavenging Ooze was offered %d targets and none was Sheoldred, Whispering One", n)
	}
	off := heuristic.New().Config()
	off.GraveyardTargetOrder = false
	if _, got := oozeOffers(t, heuristic.NewWithConfig(off), g, me); got {
		t.Errorf("with GraveyardTargetOrder off Sheoldred was offered; the fixture no longer shows the cap")
	}
}

// bot222 (graveyard_exile_order.go, seed 222108, turns 8 and 9): with
// the order by mana value alone, the bot's own big creature cards
// filled the Ooze's twelve offers and an opponent's Birds of Paradise
// was never one of them. The bot's own graveyard holds fourteen
// five-mana creature cards here; the opponent's holds Birds.
func TestGraveyardExileOffersTheOpponentsCardBeforeTheBotsOwn(t *testing.T) {
	g, me := oozeBoard(t)
	const own = 14
	for i := 0; i < own; i++ {
		c := game.Card{InstanceID: uuid.New(), Name: fmt.Sprintf("Own Beast %d", i), TypeLine: "Creature — Beast", ManaCost: "{4}{G}",
			Power: 5, Toughness: 5, Owner: me.ID, Controller: me.ID}
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		me.Graveyard.PushTop(c)
	}
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	opp.Graveyard.Cards = nil
	birds := game.Card{InstanceID: uuid.New(), Name: "Birds of Paradise", TypeLine: "Creature — Bird", ManaCost: "{G}",
		Power: 0, Toughness: 1, Owner: opp.ID, Controller: opp.ID}
	birds.KnownBy = map[uuid.UUID]bool{}
	for _, s := range g.Seats {
		birds.KnownBy[s.ID] = true
	}
	opp.Graveyard.PushTop(birds)
	offered := func(pol *heuristic.Policy) (n int, got bool) {
		in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
		for _, m := range legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()}) {
			if m.Kind != legal.KindActivate || !strings.HasPrefix(m.Label, "Scavenging Ooze:") {
				continue
			}
			n++
			if strings.HasSuffix(m.Label, "targeting Birds of Paradise") {
				got = true
			}
		}
		return n, got
	}
	n, got := offered(heuristic.New())
	if n == 0 || n > own {
		t.Fatalf("%d Ooze activations on offer; want the cap to bite on %d graveyard cards", n, own+1)
	}
	if !got {
		t.Errorf("Scavenging Ooze was offered %d targets and none was the opponent's Birds of Paradise", n)
	}
	off := heuristic.New().Config()
	off.GraveyardExileOrdersOwnLast = false
	if _, got := offered(heuristic.NewWithConfig(off)); got {
		t.Errorf("with GraveyardExileOrdersOwnLast off Birds was offered; the fixture no longer shows the cap")
	}
}
