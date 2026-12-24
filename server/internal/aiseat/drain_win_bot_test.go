package aiseat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_win_bot_test.go is #6610's Config.DrainWinsNow, whole-engine: the
// real Teysa Karlov, Elas il-Kor, Elenda and Viscera Seer, the real
// enumerator and the real heuristic. What the policy counts has to be what
// the engine then does.

const (
	botTeysaOracle       = "644eeefd-e684-4ca8-8aef-a892ca130c07"
	botElasOracle        = "a4d33e21-d3fe-4d5b-903c-b75e859d6f7f"
	botElendaOracle      = "ce35f262-b93f-4409-8b33-26a7ed7abac8"
	botViscSeerOracle    = "f82a4e85-526d-4456-b700-7760043a31be"
	botRestInPeaceOracle = "087f9ad7-e74f-40e2-8102-1ed2925d0418"
)

// elendaTable parks a two-seat game on the opponent's first main phase,
// the opponent at life with Murder on the stack at a Bear of its own (so
// that the bot gets priority). The bot has Teysa, Elas, Elenda, two
// tokens and Viscera Seer. The Bear and each token put two counters on
// Elenda, and each token drains 2; she dies 7/7 for 2 and fourteen
// Vampires, which drain 28, and Teysa's own death drains 2: 36 in all.
func elendaTable(t *testing.T, seed uint64, life int, extra ...game.Card) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g, me, them, mother, ogre, murder := murderTable(t, seed)
	bear := uuid.New()
	g.WithWriteLock(func() {
		kept := g.Battlefield.Cards[:0]
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID != mother && c.InstanceID != ogre {
				kept = append(kept, c)
			}
		}
		g.Battlefield.Cards = kept
		put := func(c game.Card, owner *game.Player) {
			if c.InstanceID == uuid.Nil {
				c.InstanceID = uuid.New()
			}
			c.Owner, c.Controller = owner.ID, owner.ID
			c.AddKnowersAll(seatIDs(g))
			g.Battlefield.PushTop(c)
		}
		put(game.Card{Name: "Teysa Karlov", OracleID: botTeysaOracle, TypeLine: "Legendary Creature — Human Advisor", Power: 2, Toughness: 4}, me)
		put(game.Card{Name: "Elas il-Kor, Sadistic Pilgrim", OracleID: botElasOracle, TypeLine: "Legendary Creature — Phyrexian Kor Cleric", Power: 2, Toughness: 2}, me)
		put(game.Card{Name: "Elenda, the Dusk Rose", OracleID: botElendaOracle, TypeLine: "Legendary Creature — Vampire Knight", Power: 1, Toughness: 1}, me)
		put(game.Card{Name: "Viscera Seer", OracleID: botViscSeerOracle, TypeLine: "Creature — Vampire Wizard", Power: 1, Toughness: 1}, me)
		put(game.Card{Name: "Spirit", TypeLine: "Token Creature — Spirit", Power: 1, Toughness: 1}, me)
		put(game.Card{Name: "Spirit", TypeLine: "Token Creature — Spirit", Power: 1, Toughness: 1}, me)
		put(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, them)
		for _, c := range extra {
			put(c, them)
		}
		them.Life = life
	})
	g.BumpLayerVersionForTest()
	castMurderAt(t, g, them, murder, bear)
	return g, me, them
}

// playTheMainPhase plays priority and prompts until the game ends or the
// opponent's main phase does: the bot by the policy, the opponent by
// passing. It returns how many creatures the bot sacrificed.
func playTheMainPhase(t *testing.T, g *game.Game, me *game.Player, pol aiseat.Policy) (sacrificed int) {
	t.Helper()
	for range 2000 {
		over := false
		var seat uuid.UUID
		g.ReadSnapshot(func() {
			over = g.State == game.StateEnded || g.Turn.Step != game.StepPrecombatMain
			for _, c := range g.PendingChoices {
				if c != nil {
					seat = c.Chooser
					break
				}
			}
			if h := g.Turn.PriorityHolder; seat == uuid.Nil && h >= 0 && h < len(g.Seats) {
				seat = g.Seats[h].ID
			}
		})
		if over {
			return sacrificed
		}
		moves := legal.EnumerateFor(g, seat)
		if len(moves) == 0 {
			t.Fatalf("%s was offered nothing", seat)
		}
		i := aiseat.PassIndex(moves)
		if seat == me.ID {
			d, err := pol.Decide(context.Background(), aiseat.Input{View: protocol.ViewOfGameFor(g, seat.String()), Seat: seat, Moves: moves})
			if err != nil {
				t.Fatalf("policy: %v", err)
			}
			if d.Index != aiseat.Decline {
				i = d.Index
			}
			if strings.Contains(d.Reason, "drain win") {
				sacrificed++
			}
		}
		if i < 0 {
			t.Fatalf("no pass on offer: %v", moves[0].Label)
		}
		dispatchMove(t, g, moves[i])
	}
	t.Fatal("the main phase never ended")
	return 0
}

// TestADrainWinTheBotStartsIsOneTheEngineFinishes: at every life total
// around what the board drains, the bot either sacrifices nothing or
// wins on the spot. Past 28 that takes more Vampires than one window's
// moves offer.
func TestADrainWinTheBotStartsIsOneTheEngineFinishes(t *testing.T) {
	started, held := 0, 0
	for life := 20; life <= 44; life++ {
		g, me, them := elendaTable(t, 6610, life)
		n := playTheMainPhase(t, g, me, heuristic.New())
		t.Logf("at %d: %d sacrifices, opponent at %d", life, n, them.Life)
		if n == 0 {
			held++
			continue
		}
		started++
		if g.State != game.StateEnded || me.Eliminated {
			t.Errorf("at %d the bot sacrificed %d creatures and the opponent is on %d", life, n, them.Life)
		}
	}
	if started == 0 || held == 0 {
		t.Errorf("started %d lines and held %d; the range no longer crosses the edge", started, held)
	}
}

// TestADrainWinUnderRestInPeaceCostsOneCreature: nothing on the wire says
// the deaths are exiles, so the bot starts, sees nothing drained, and
// stops.
func TestADrainWinUnderRestInPeaceCostsOneCreature(t *testing.T) {
	g, me, them := elendaTable(t, 6611, 20, game.Card{Name: "Rest in Peace", OracleID: botRestInPeaceOracle, TypeLine: "Enchantment"})
	if n := playTheMainPhase(t, g, me, heuristic.New()); n > 1 {
		t.Errorf("the bot sacrificed %d creatures for deaths that drain nothing (opponent at %d)", n, them.Life)
	}
}
