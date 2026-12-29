package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rock_funds_unpayable_instant_test.go — data81's seed 8181300, turn 4:
// with an Island and Perception Bobblehead untapped, Talisman of
// Dominance in hand and Skullclamp's equip {1} on offer, the bot equipped
// first because Beast Within ({2}{G}) was in hand, though one mana after
// the equip could not cast it either. The Talisman was discarded at
// cleanup. On #7622's board, a three-mana instant is the same: it can't
// be paid after the activation alone, so it doesn't keep the rock back.

func withHandInstant(in *aiseat.Input, id, name, cost string) {
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
			s.Hand.Cards = append(s.Hand.Cards, protocol.CardView{InstanceID: id, Name: name,
				TypeLine: "Instant", ManaCost: cost, Owner: in.Seat.String(), Controller: in.Seat.String(), KnownByYou: true})
			s.Hand.Count++
		}
	}
}

func TestRockFundsPastAnInstantTheActivationStrands(t *testing.T) {
	pick := func(on bool) string {
		in := loadStrengthPosition(t, "judged-dd718204-901-s2")
		withHandInstant(&in, "beast", "Beast Within", "{2}{G}")
		cfg := DefaultConfig()
		cfg.RockFundsPastUnpayableInstants = on
		cfg.PriceChosenGoadMode = false // #9698: see rockFundsPick
		d, err := NewWithConfig(cfg).Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(true); got != "Cast Arcane Signet" {
		t.Errorf("chose %q, want Arcane Signet first: Beast Within can't be cast after the activation alone", got)
	}
	if got := pick(false); got == "Cast Arcane Signet" {
		t.Errorf("switch off: %q; the switch changes nothing on this board", got)
	}
}
