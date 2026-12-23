package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_x_hit_test.go pins #7365 (judged35, judged-6eddd497-3018-s0): Myr
// Battlesphere attacks, and its "tap X untapped Myr" prompt was answered
// "choose nothing", the enumerator's first answer.
func myrPrompt(t *testing.T) (in aiseat.Input, ids []string) {
	t.Helper()
	const choiceID = "choice-myr"
	sphere := creature(cardID(1), 0, "Myr Battlesphere", 4, 7, tapped())
	var myr []protocol.CardView
	for i := 0; i < 4; i++ {
		myr = append(myr, asToken(creature(cardID(10+i), 0, "Myr", 1, 1)))
		ids = append(ids, cardID(10+i))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{sphere}, myr...)...), withTurn(0, 0, "declare_attackers"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "choose_cards", Chooser: seatID(0).String(), Source: cardID(1),
			Reason: "Myr Battlesphere — tap X untapped Myr you control", Options: myr, ChooseMax: 4,
		}))
	in = input(0, v)
	in.Moves = append(in.Moves,
		choiceMove(t, 0, choiceID, "choose nothing", map[string]any{"card_ids": []string{}}),
		choiceMove(t, 0, choiceID, "choose two Myr", map[string]any{"card_ids": ids[:2]}),
		choiceMove(t, 0, choiceID, "choose all four Myr", map[string]any{"card_ids": ids}),
	)
	return in, ids
}

func TestMyrBattlesphereTapsItsMyrForTheDamage(t *testing.T) {
	in, _ := myrPrompt(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose all four Myr" {
		t.Errorf("chose %q, want every Myr tapped for 4 damage and +4/+0", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceTapXHits = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose nothing" {
		t.Errorf("PriceTapXHits off chose %q, want the old first answer", got)
	}
}
