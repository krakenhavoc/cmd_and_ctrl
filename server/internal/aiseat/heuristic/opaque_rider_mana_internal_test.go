package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func hourglassView(me uuid.UUID) protocol.CardView {
	return protocol.CardView{InstanceID: uuid.NewString(), Name: "Hourglass of the Lost", TypeLine: "Artifact", ManaCost: "{2}{W}",
		Owner: me.String(), Controller: me.String(),
		ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{W}",
			Label: "{T}: Add {W}. Put a time counter on this artifact.", AutoTapSkips: true}}}
}

// #8121, seed 10010503 (own turn 4): Island, Mountain and Hourglass of the
// Lost untapped. The auto-tapper never plans the Hourglass's row, so it is
// no mana to the turn plan, on the battlefield or on one still in hand, nor
// a source ManaKeep and #8821's reserve may keep.
func TestARowAutoPayNeverPlansIsNoMana(t *testing.T) {
	me := uuid.New()
	v := planSeatView(me, []protocol.CardView{planLand("{U}"), planLand("{R}"), hourglassView(me)})
	v.Seats[0].Hand.Cards = []protocol.CardView{hourglassView(me)}

	for _, c := range []struct {
		on   bool
		want int
	}{{true, 2}, {false, 3}} {
		cfg := DefaultConfig()
		cfg.DropOpaqueRiderMana = c.on
		p := NewWithConfig(cfg)
		st := p.newState(aiseat.Input{Seat: me, View: v})
		mm := p.manaModel(st)
		if got := len(st.manaAvailable(mm)); got != c.want {
			t.Errorf("DropOpaqueRiderMana %v: %d mana available, want %d", c.on, got, c.want)
		}
		if got := len(st.newManaKeep(mm).sources); got != c.want {
			t.Errorf("DropOpaqueRiderMana %v: %d sources to keep, want %d", c.on, got, c.want)
		}
		if got := len(castAddsMana(&st.seatHand()[0], purposeSet{}, mm)); got != c.want-2 {
			t.Errorf("DropOpaqueRiderMana %v: a second Hourglass in hand adds %d sources, want %d", c.on, got, c.want-2)
		}
	}
	if v.Battlefield.Cards[2].ManaAbilities[0].AddsNoMana || v.Seats[0].Hand.Cards[0].ManaAbilities[0].AddsNoMana {
		t.Error("the shared view was written")
	}
}

// An opponent may tap theirs by hand, so it stays open mana.
func TestAnOpponentsUnplannedRowIsStillOpenMana(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	v := planSeatView(me, []protocol.CardView{hourglassView(me)})
	theirs := hourglassView(opp)
	v.Battlefield.Cards = append(v.Battlefield.Cards, theirs)
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp.String(), Life: 40})
	st := New().newState(aiseat.Input{Seat: me, View: v})
	if got := st.openManaOf(opp.String()); got != 1 {
		t.Errorf("the opponent's Hourglass: %d open mana, want 1", got)
	}
	if got := st.openManaOf(me.String()); got != 0 {
		t.Errorf("the bot's own Hourglass: %d open mana, want 0", got)
	}
}

// The row stays on the card. Glittering Stockpile ("{T}: Add {R}. Put a
// stash counter on this artifact" and a row that sacrifices it) with the
// first row gone would be a one-shot, whose cast is free (#6666).
func TestAnUnplannedRowDoesNotMakeAOneShot(t *testing.T) {
	me := uuid.New()
	stockpile := protocol.CardView{InstanceID: uuid.NewString(), Name: "Glittering Stockpile", TypeLine: "Artifact — Treasure",
		ManaCost: "{2}{R}", Owner: me.String(), Controller: me.String(),
		ManaAbilities: []protocol.ManaAbilityView{
			{TapCost: true, Produced: "{R}", AutoTapSkips: true},
			{TapCost: true, SacrificeCost: true},
		}}
	v := planSeatView(me, nil)
	v.Seats[0].Hand.Cards = []protocol.CardView{stockpile}
	st := New().newState(aiseat.Input{Seat: me, View: v})
	c := &st.seatHand()[0]
	if oneShotCard(c) {
		t.Error("Glittering Stockpile reads as a one-shot")
	}
	if !c.ManaAbilities[0].AddsNoMana || c.ManaAbilities[1].AddsNoMana {
		t.Errorf("rows add no mana: %v and %v, want only the first", c.ManaAbilities[0].AddsNoMana, c.ManaAbilities[1].AddsNoMana)
	}
}
