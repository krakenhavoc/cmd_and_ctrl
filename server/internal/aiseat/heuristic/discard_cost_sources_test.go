package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7814 (data67, seed 9967203, turns 8–9): eight lands out, six of them
// still tapped from the bot's main phase, and a spare Swamp beside
// Thrill of Possibility in hand. A discarded card is priced against
// every source the bot has, so the ninth land is a surplus one and two
// cards for it clear the leftover bar in the end step before the bot's
// turn. Read off the two untapped lands, the Swamp was a land the bot
// is short of plus the last-land penalty, and the cast fell to −1.30.
func TestADiscardIsPricedAgainstTappedSourcesToo(t *testing.T) {
	thrill := spell(cardID(1), 2, "Thrill of Possibility", "{1}{R}")
	thrill.Purpose = &protocol.PurposeView{Draws: 2}
	spare := land(cardID(30), 2)
	lands := manaLands(8, 2, 10)
	for i := range 6 {
		lands[i].Tapped = true
	}
	m := legal.Move{Type: legal.TypeCastSpell, Player: seatID(2), Kind: legal.KindCast, Label: "Cast Thrill",
		Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"instance_id": cardID(1), "from_zone": "hand", "discard_ids": []string{cardID(30)}})}
	in := input(2, newView(fourSeats(thrill, spare), withBattlefield(lands...), withTurn(9, 1, "end")), passMove(2), m)

	if v := rankValue(t, heuristic.New(), in, "Cast Thrill"); v <= 0 {
		t.Errorf("Thrill pitching a ninth land priced %+.2f, want above passing", v)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Thrill" {
		t.Errorf("chose %q, want the cast", got)
	}

	cfg := heuristic.DefaultConfig()
	cfg.DiscardCountsAllSources = false
	off := heuristic.NewWithConfig(cfg)
	if v := rankValue(t, off, in, "Cast Thrill"); v >= 0 {
		t.Errorf("switch off: priced %+.2f, want below passing (the untapped count, as before)", v)
	}
	if got := chose(t, in, decide(t, off, in)); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the pass", got)
	}
}

// The switch does not make the bot pitch the only land of a short hand:
// with three lands out, all tapped, the last land in hand still costs
// the land drop it may miss.
func TestADiscardStillKeepsALandTheBotIsShortOf(t *testing.T) {
	thrill := spell(cardID(1), 2, "Thrill of Possibility", "{1}{R}")
	thrill.Purpose = &protocol.PurposeView{Draws: 2}
	spare := land(cardID(30), 2)
	lands := manaLands(3, 2, 10)
	lands[0].Tapped = true
	m := legal.Move{Type: legal.TypeCastSpell, Player: seatID(2), Kind: legal.KindCast, Label: "Cast Thrill",
		Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"instance_id": cardID(1), "from_zone": "hand", "discard_ids": []string{cardID(30)}})}
	in := input(2, newView(fourSeats(thrill, spare), withBattlefield(lands...), withTurn(3, 1, "end")), passMove(2), m)
	on := rankValue(t, heuristic.New(), in, "Cast Thrill")
	cfg := heuristic.DefaultConfig()
	cfg.DiscardCountsAllSources = false
	if off := rankValue(t, heuristic.NewWithConfig(cfg), in, "Cast Thrill"); on != off {
		t.Errorf("three lands: priced %+.2f with the switch, %+.2f without; want the same", on, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("three lands: chose %q, want the pass", got)
	}
}
