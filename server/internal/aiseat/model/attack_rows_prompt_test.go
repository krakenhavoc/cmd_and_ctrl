package model

import (
	"fmt"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7581: the MCP seat prints interchangeable attackers' rows once. That is
// the seat's own rendering (internal/mcpseat/fold.go); the bot's prompt
// still lists every attack, byte for byte what it was before.
func TestThePromptListsEveryIdenticalAttacker(t *testing.T) {
	fake := AlwaysIndex(0)
	p := testPolicy(t, fake, &stubB{index: 1, reason: "b"}, func(c *Config) { c.Deck = testDeck() })
	in := castWindow()
	in.View.Turn.Step = "declare_attackers"
	in.Moves = []legal.Move{pass()}
	for i := range 6 {
		id := fmt.Sprintf("00000000-0000-0000-0000-00000000000%d", i)
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, protocol.CardView{InstanceID: id, Name: "Pest",
			TypeLine: "Token Creature — Pest", Power: 1, Toughness: 1, IsToken: true, Owner: meSeat.String(), Controller: meSeat.String()})
		in.Moves = append(in.Moves, mv(legal.KindAttack, "Attack Bot1 with Pest", `{"attacker":"`+id+`","target":"`+oppSeat.String()+`"}`))
	}
	decide(t, p, in, 2*time.Second)
	reqs := fake.Requests()
	if len(reqs) != 1 {
		t.Fatalf("calls = %d, want 1", len(reqs))
	}
	want := `TURN 7 (round 7) — declare attackers — active player: Bot0 (YOU) — priority: Bot0 (YOU)

Bot0 (YOU) — 40 life, 2 cards in hand, 60 in library
  battlefield: Pest 1/1 x6
  your hand: Lightning Bolt {R} — Instant; Bear {1}{R} — Creature — Bear

Bot1 — 31 life, 4 cards in hand, 55 in library

YOUR LEGAL MOVES — answer with one of these numbers
  0: Pass priority
  1: Attack Bot1 with Pest   <- the rule-based fallback would take this
  2: Attack Bot1 with Pest
  3: Attack Bot1 with Pest
  4: Attack Bot1 with Pest
  5: Attack Bot1 with Pest
  6: Attack Bot1 with Pest

Which number?`
	if got := reqs[0].User; got != want {
		t.Errorf("the bot's prompt changed:\n%s\nwant:\n%s", got, want)
	}
}
