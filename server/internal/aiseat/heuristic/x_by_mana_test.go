package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func xHydra(cost string, declared bool) *protocol.CardView {
	c := &protocol.CardView{InstanceID: "hydra", Name: "Hydra", TypeLine: "Creature — Hydra", ManaCost: cost, KnownByYou: true}
	if declared {
		c.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}}
	}
	return c
}

// #9420: X is what the sources pay past the rest of the cost, at least 1.
func TestXByManaSizesTheCard(t *testing.T) {
	cfg := DefaultConfig()
	st := &state{}
	for _, tc := range []struct {
		name     string
		cost     string
		declared bool
		sources  int
		wantCost string
		body     int
	}{
		{"both X's share the mana", "{X}{X}", true, 7, "{3}{3}", 3},
		{"the coloured mana comes off first", "{X}{G}{G}", true, 6, "{4}{G}{G}", 4},
		{"an undeclared 0/0 takes X", "{X}{G}{G}", false, 6, "{4}{G}{G}", 4},
		{"out of reach it is at X=1", "{X}{G}{G}", true, 1, "{1}{G}{G}", 1},
	} {
		c := xHydra(tc.cost, tc.declared)
		got := st.xByMana(cfg, c, tc.sources)
		if got.ManaCost != tc.wantCost || got.Power != tc.body || got.Toughness != tc.body {
			t.Errorf("%s: %s %d/%d, want %s %d/%d", tc.name, got.ManaCost, got.Power, got.Toughness, tc.wantCost, tc.body, tc.body)
		}
		if c.ManaCost != tc.cost || c.Power != 0 {
			t.Errorf("%s: the view's card was changed", tc.name)
		}
	}
	bear := &protocol.CardView{TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
	if st.xByMana(cfg, bear, 9) != bear {
		t.Error("a card with no {X} was changed")
	}
	cfg.XCardsByMana = false
	if h := xHydra("{X}{X}", true); st.xByMana(cfg, h, 9) != h {
		t.Error("the switch off still sizes the card")
	}
}

// A card in hand or drawn next is priced by its X; one put straight onto the
// battlefield still enters at X = 0, and dies.
func TestXByManaIsOnlyForACast(t *testing.T) {
	seat := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	me := seat.String()
	view := &protocol.GameView{Seats: []protocol.PlayerView{{ID: me, Life: 40}}}
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		view.Battlefield.Cards = append(view.Battlefield.Cards, protocol.CardView{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest",
			Owner: me, Controller: me, KnownByYou: true, ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}})
	}
	on, off := DefaultConfig(), DefaultConfig()
	off.XCardsByMana = false
	pOn, pOff := NewWithConfig(on), NewWithConfig(off)
	st := pOn.newState(aiseat.Input{View: *view, Seat: seat})
	h := xHydra("{X}{G}{G}", true)
	if a, b := st.handKeepValue(on, h), st.handKeepValue(off, h); a <= b {
		t.Errorf("kept in hand at %.2f, want above %.2f", a, b)
	}
	if a, b := st.drawValue(on, h), st.drawValue(off, h); a <= on.ScryKeep || a <= b {
		t.Errorf("as the next draw %.2f, want above ScryKeep and %.2f", a, b)
	}
	if a, b := pOn.returnedPermanentValue(st, h), pOff.returnedPermanentValue(st, h); a != b {
		t.Errorf("put onto the battlefield %.2f, want the X=0 price %.2f", a, b)
	}
	if a, b := st.cardValue(on, h), st.cardValue(off, h); a != b {
		t.Errorf("cardValue %.2f, want %.2f", a, b)
	}
}
