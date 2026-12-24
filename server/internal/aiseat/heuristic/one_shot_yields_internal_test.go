package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_yields_internal_test.go and the equip tests below it are #7635:
// early mana spent on the play that could wait.

// ownCard is the bot's card of that name in in's view, in hand or on the
// battlefield.
func ownCard(t *testing.T, in aiseat.Input, name string) *protocol.CardView {
	t.Helper()
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == name && c.Controller == in.Seat.String() {
			return c
		}
	}
	for i := range in.View.Seats {
		if in.View.Seats[i].ID != in.Seat.String() {
			continue
		}
		for j := range in.View.Seats[i].Hand.Cards {
			if c := &in.View.Seats[i].Hand.Cards[j]; c.Name == name {
				return c
			}
		}
	}
	t.Fatalf("the bot has no %s", name)
	return nil
}

func TestOneShotCastWaitsForACreature(t *testing.T) {
	const id, snare, lonis = "judged-b8c02274-514-s1", "Cast Soul Snare", "Cast Lonis, Cryptozoologist"
	off := DefaultConfig()
	off.OneShotCastYields = false
	for _, tc := range []struct {
		name   string
		mutate func(in aiseat.Input)
		want   string
	}{
		{"two lands for one of them", func(aiseat.Input) {}, lonis},
		{"a body worth less than the card", func(in aiseat.Input) {
			c := ownCard(t, in, "Lonis, Cryptozoologist")
			c.Power, c.Toughness, c.AbilityRows = 1, 1, nil
		}, snare},
		{"a one-shot that finds a land", func(in aiseat.Input) {
			c := ownCard(t, in, "Soul Snare")
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated",
				Label: "{2}, {T}, Sacrifice Soul Snare: Search your library for a basic land card, put that card onto the battlefield tapped, then shuffle."}}
		}, snare},
	} {
		in := loadStrengthPosition(t, id)
		tc.mutate(in)
		if got := decideLabel(t, off, in); got != snare {
			t.Errorf("%s, OneShotCastYields off: took %q, want %q", tc.name, got, snare)
		}
		if got := decideLabel(t, DefaultConfig(), in); got != tc.want {
			t.Errorf("%s: took %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestLonisDeclaredClues: with Lonis's trigger declared, as a live view
// has it since #7635, its cast is priced by the Clues its controller's
// creatures will make and beats Soul Snare without OneShotCastYields.
func TestLonisDeclaredClues(t *testing.T) {
	in := loadStrengthPosition(t, "judged-b8c02274-514-s1")
	ownCard(t, in, "Lonis, Cryptozoologist").AbilityRows[0].Purpose = &protocol.PurposeView{Fires: "creature_enters", Tokens: 1}
	cfg := DefaultConfig()
	cfg.OneShotCastYields = false
	if got, want := decideLabel(t, cfg, in), "Cast Lonis, Cryptozoologist"; got != want {
		t.Errorf("took %q, want %q", got, want)
	}
	cfg.PriceEngineYield = false
	if got, want := decideLabel(t, cfg, in), "Cast Soul Snare"; got != want {
		t.Errorf("PriceEngineYield off: took %q, want %q", got, want)
	}
}
