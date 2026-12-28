package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9416: the bot pays {E}{E} for a jump-start only when a card in its
// graveyard could be cast with it this turn.
func TestEnergyForAJumpStartNeedsACast(t *testing.T) {
	const reason = "Filigree Racer — pay {E}{E} to give an instant or sorcery card in your graveyard jump-start until end of turn?"
	beast := graveyardCardView(cardID(1), 0, "Beast Within", "Instant", "{2}{G}")
	negate := graveyardCardView(cardID(2), 0, "Negate", "Instant", "{1}{U}")
	negate.Purpose = &protocol.PurposeView{TargetsSpell: true}
	elf := creature(cardID(3), 0, "Elvish Mystic", 1, 1)
	forest := land(cardID(4), 0)
	for _, tc := range []struct {
		name   string
		reason string
		hand   []protocol.CardView
		grave  protocol.CardView
		lands  int
		pays   bool
	}{
		{"an empty hand can't pay the discard", reason, nil, beast, 6, false},
		{"a card to discard and the mana", reason, []protocol.CardView{elf}, beast, 3, true},
		{"too little mana", reason, []protocol.CardView{elf}, beast, 2, false},
		{"the only card can't be both the land and the discard", reason, []protocol.CardView{forest}, beast, 2, false},
		{"a land to play and a card to discard", reason, []protocol.CardView{forest, elf}, beast, 2, true},
		{"only a counterspell", reason, []protocol.CardView{elf}, negate, 6, false},
		{"another payment is left alone", "Thriving Turtle — pay {E}{E} to put a +1/+1 counter on it?", nil, beast, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			two := 2
			me := newSeat(0, withHand(tc.hand...), withGraveyard(tc.grave))
			me.LandDropsPerTurn = 1
			v := newView([]protocol.PlayerView{me, newSeat(1)},
				withBattlefield(manaLands(tc.lands, 0, 100)...),
				withTurn(7, 0, "declare_attackers"),
				withChoice(protocol.PendingChoiceView{ID: "racer", Kind: "pay_unless", Chooser: seatID(0).String(), Reason: tc.reason, PayEnergy: &two}))
			in := input(0, v,
				choiceMove(t, 0, "racer", "pay", map[string]any{"apply": true}),
				choiceMove(t, 0, "racer", "decline", map[string]any{"apply": false}))
			want := map[bool]string{true: "pay", false: "decline"}[tc.pays]
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
				t.Errorf("chose %q, want %q", got, want)
			}
			cfg := heuristic.DefaultConfig()
			cfg.EnergyBuysUsableJumpStart = false
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "pay" {
				t.Errorf("with the switch off chose %q, want the payment as before", got)
			}
		})
	}
}
