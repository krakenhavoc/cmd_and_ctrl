package teststo

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// token_flood_view_trig121_test.go — #9310 (trig121). The view of a
// token flood's trigger_order prompt built every offered order (642 at
// 320 triggers, each labelled with all 320) and the cap kept one. It
// now builds that one. Before: about 100–115 ms a view at 320 triggers.

// trig121Prompt is trig119's flood with Marauding Raptor, stopped at
// its first order prompt.
func trig121Prompt(t *testing.T, tokens int) (*game.Game, *game.PendingChoice) {
	t.Helper()
	g, _ := trig119Flood(t, trig119Raptor, tokens)
	for i := 0; i < 50; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			if c.Kind != game.PendingChoiceTriggerOrder {
				t.Fatalf("a %q prompt", c.Kind)
			}
			return g, c
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("never asked")
	return nil, nil
}

// The chooser's view ships the move the cap kept before (the first
// order, with the label naming every trigger), still says the list is
// truncated, and the suggestion is unchanged. Every other enumeration —
// the bot's, a legal_moves_request, the expanded prompt — still offers
// every order.
func TestTokenFloodPromptViewBuildsOnlyTheOrderItShips(t *testing.T) {
	parallelUnlessRace(t)
	for _, tokens := range []int{12, 80} {
		t.Run(fmt.Sprintf("tokens=%d", tokens), func(t *testing.T) {
			g, c := trig121Prompt(t, tokens)
			n := len(c.TriggerOrderIDs)
			if n != 4*tokens {
				t.Fatalf("%d triggers in the prompt, want %d", n, 4*tokens)
			}
			// Collected, reversed, each moved first and each moved last; moving
			// the first first and the last last is the collected order again.
			wantOrders := 2 * n
			full := legal.EnumerateFor(g, c.Chooser)
			if len(full) != wantOrders {
				t.Fatalf("the bot's enumeration offers %d orders, want %d", len(full), wantOrders)
			}
			rep := legal.EnumerateReport(g, c.Chooser, legal.Options{})
			if len(rep.Moves) != wantOrders || len(rep.Folded) != 0 {
				t.Fatalf("a legal_moves_request gets %d orders (folded %v), want %d", len(rep.Moves), rep.Folded, wantOrders)
			}
			exp := legal.EnumerateReport(g, c.Chooser, legal.Options{Choice: c.ID.String()})
			// An expanded request stops at legal.ExpandCeiling, as before.
			if want := min(wantOrders, legal.ExpandCeiling); len(exp.Moves) != want {
				t.Fatalf("the expanded prompt offers %d orders, want %d", len(exp.Moves), want)
			}

			v := protocol.ViewOfGameFor(g, c.Chooser.String())
			if len(v.LegalMoves) != 1 {
				t.Fatalf("the view ships %d moves, want the 1 the cap kept", len(v.LegalMoves))
			}
			m := v.LegalMoves[0]
			if m.Label != full[0].Label || !bytes.Equal(m.Params, full[0].Params) || m.Player != full[0].Player {
				t.Fatalf("the view ships %.80q, the cap kept %.80q", m.Label, full[0].Label)
			}
			if !v.LegalMovesTruncated {
				t.Fatal("the view no longer says its list is truncated")
			}
			var ch *protocol.PendingChoiceView
			for i := range v.PendingChoices {
				if v.PendingChoices[i].ID == c.ID.String() {
					ch = &v.PendingChoices[i]
				}
			}
			if ch == nil || len(ch.TriggerOrderSuggested) != n {
				t.Fatalf("no suggestion of %d places on the prompt", n)
			}

			// The bot still gets every order after the view (the
			// folded report is not kept for the other readers).
			legal.ShareEnumerations(g)
			g.ReadSnapshot(func() { _ = protocol.ViewOfGame(g) })
			if got := len(legal.EnumerateFor(g, c.Chooser)); got != wantOrders {
				t.Fatalf("after the view, the bot's enumeration offers %d orders, want %d", got, wantOrders)
			}

			// The measurement #9310 asks for (≤ 30 ms at 320 triggers),
			// logged rather than asserted: CI's runners are noisy.
			if tokens == 80 {
				const views = 20
				start := time.Now()
				for range views {
					_ = protocol.ViewOfGameFor(g, c.Chooser.String())
				}
				t.Logf("%d-trigger prompt: %v a view", n, time.Since(start)/views)
			}
		})
	}
}
