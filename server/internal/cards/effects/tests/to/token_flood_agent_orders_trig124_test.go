package teststo

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// token_flood_agent_orders_trig124_test.go — #9519 (trig124, ADR 0122's
// fourth amendment). An agent seat's legal_moves_request for trig121's
// 320-trigger order prompt was 23.9 MB: 640 orders, each labelled with all
// 320 triggers, and the expanded request stopped at 512 of them. Past 16
// triggers an agent is now offered the prompt's rows moved together.

// trig124AgentPrompt is trig121Prompt with the chooser an agent seat.
func trig124AgentPrompt(t *testing.T, tokens int) (*game.Game, *game.PendingChoice) {
	t.Helper()
	g, c := trig121Prompt(t, tokens)
	for _, p := range g.Seats {
		if p.ID == c.Chooser {
			p.Agent, p.IsBot = true, false
		}
	}
	return g, c
}

func movesJSON(t *testing.T, moves []legal.Move) int {
	t.Helper()
	b, err := json.Marshal(moves)
	if err != nil {
		t.Fatal(err)
	}
	return len(b)
}

func TestAnAgentIsOfferedALongTriggerOrderByRow(t *testing.T) {
	parallelUnlessRace(t)
	for _, tokens := range []int{12, 80} {
		t.Run(fmt.Sprintf("tokens=%d", tokens), func(t *testing.T) {
			g, c := trig124AgentPrompt(t, tokens)
			n := len(c.TriggerOrderIDs)
			plain := legal.EnumerateReport(g, c.Chooser, legal.Options{})
			exp := legal.EnumerateReport(g, c.Chooser, legal.Options{Choice: c.ID.String()})
			// Four rows (Soul Warden, Impact Tremors, Cathars' Crusade,
			// Marauding Raptor): the collected order, its reverse, each row
			// first and each row last, and the remembered order.
			if len(plain.Moves) < 3 || len(plain.Moves) > 2*4+2+1 {
				t.Fatalf("%d triggers: %d orders, want the rows' 2k+2 and the remembered one", n, len(plain.Moves))
			}
			if len(exp.Moves) < len(plain.Moves) {
				t.Fatalf("the expanded request offers %d orders, the plain one %d", len(exp.Moves), len(plain.Moves))
			}
			if size := movesJSON(t, plain.Moves); size >= 1<<20 {
				t.Fatalf("a legal_moves_request is %d bytes, want under 1 MB", size)
			} else if tokens == 80 {
				t.Logf("%d triggers: %d orders, %d bytes (was 23.9 MB)", n, len(plain.Moves), size)
			}
			var remember, first bool
			for i, m := range plain.Moves {
				if len(m.Label) > 400 {
					t.Errorf("order %d's label is %d bytes: %.120q", i, len(m.Label), m.Label)
				}
				var p struct {
					Order    []string `json:"order"`
					Remember *bool    `json:"remember"`
				}
				if err := json.Unmarshal(m.Params, &p); err != nil {
					t.Fatal(err)
				}
				if len(p.Order) != n {
					t.Fatalf("order %d names %d triggers, want %d", i, len(p.Order), n)
				}
				seen := map[string]bool{}
				for _, id := range p.Order {
					seen[id] = true
				}
				if len(seen) != n {
					t.Fatalf("order %d is not a permutation", i)
				}
				if p.Remember != nil && *p.Remember {
					remember = true
					if !strings.HasSuffix(m.Label, "and use this order again") || !strings.Contains(m.Label, fmt.Sprintf("(%d triggers)", tokens)) {
						t.Errorf("the remembered order reads %q", m.Label)
					}
				}
				if strings.Contains(m.Label, "Cathars' Crusade") && strings.Contains(m.Label, "first, then the rest") {
					first = true
				}
			}
			if !remember {
				t.Error("no remembered-order move")
			}
			if !first {
				t.Error("no order that puts Cathars' Crusade's triggers first")
			}
			// An agent answers with the row it wants first, and the game
			// takes it.
			var pick *legal.Move
			for i := range plain.Moves {
				if strings.Contains(plain.Moves[i].Label, "Cathars' Crusade") && strings.Contains(plain.Moves[i].Label, "first, then the rest") {
					pick = &plain.Moves[i]
				}
			}
			var p struct {
				Order []string `json:"order"`
			}
			if err := json.Unmarshal(pick.Params, &p); err != nil {
				t.Fatal(err)
			}
			order := make([]uuid.UUID, len(p.Order))
			for i, s := range p.Order {
				order[i] = uuid.MustParse(s)
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, order); err != nil {
				t.Fatalf("the game refused the order: %v", err)
			}
		})
	}
}

// The bot and a person still get every trigger-level order.
func TestTheBotStillGetsEveryTriggerOrder(t *testing.T) {
	parallelUnlessRace(t)
	g, c := trig121Prompt(t, 12)
	n := len(c.TriggerOrderIDs)
	if got := len(legal.EnumerateFor(g, c.Chooser)); got != 2*n {
		t.Fatalf("the bot is offered %d orders, want %d", got, 2*n)
	}
}
