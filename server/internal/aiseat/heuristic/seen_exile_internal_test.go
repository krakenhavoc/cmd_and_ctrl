package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_exile_internal_test.go pins Config.SeenReadsExilePlay (#9263
// question (2), ADR 0247 amendment 8): the seen-wipe and seen-fog readers
// read an opponent's face-up exiled card that its public grant
// (exile_play) lets that opponent cast, and nothing else in exile.

func exilePlayCfg() Config {
	c := DefaultConfig()
	c.SeenReadsExilePlay = true
	return c
}

// exileBoard is odlBoard's table at turn seq 9, seat activeSeat active,
// with exile carrying cards.
func exileBoard(t *testing.T, p *Policy, activeSeat int, exile []protocol.CardView, bf ...protocol.CardView) *state {
	t.Helper()
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 9, Number: 9, ActiveSeat: activeSeat, Step: "precombat_main"}}
	for i, id := range []uuid.UUID{seatA, seatB, seatC} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: 40,
			Hand: protocol.ZoneView{Kind: "hand", Count: 3, Cards: blankHand(3)}, Library: protocol.ZoneView{Kind: "library", Count: 60}})
	}
	v.Exile = protocol.ZoneView{Kind: "exile", Count: len(exile), Cards: exile}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: bf}
	return p.newState(aiseat.Input{View: v, Seat: seatA})
}

// granted is c in exile with a grant held by holder.
func granted(c protocol.CardView, holder string, until string) protocol.CardView {
	c.KnownByYou = true
	c.ExilePlay = &protocol.ExilePlayView{Player: holder, Until: until}
	return c
}

func TestSeenWipeReadsAnOpponentsExilePlay(t *testing.T) {
	b := seatB.String()
	lands := seenWipePlainsIn(b, 4)
	wrath := seenWipeWrath("wrath", b, true)
	on := NewWithConfig(exilePlayCfg())

	for _, tc := range []struct {
		name   string
		exile  protocol.CardView
		active int
		want   bool
	}{
		{"while exiled (plot, foretell)", granted(wrath, b, "while_exiled"), 0, true},
		{"until the end of its next turn", granted(wrath, b, "end_of_next_turn"), 0, true},
		{"this turn only, on its own turn", granted(wrath, b, "end_of_turn"), 1, true},
		{"this turn only, on the bot's turn", granted(wrath, b, "end_of_turn"), 0, false},
		{"another seat's grant", granted(wrath, seatC.String(), "while_exiled"), 0, false},
		{"the bot's own grant", granted(wrath, seatA.String(), "while_exiled"), 0, false},
		{"no grant", func() protocol.CardView { c := wrath; return c }(), 0, false},
		{"condition unmet", func() protocol.CardView {
			c := granted(wrath, b, "while_exiled")
			c.ExilePlay.ConditionUnmet = true
			return c
		}(), 0, false},
		{"face down", func() protocol.CardView {
			c := granted(wrath, b, "while_exiled")
			c.FaceDown = true
			return c
		}(), 0, false},
		{"live only after its next turn", func() protocol.CardView {
			c := granted(wrath, b, "while_exiled")
			c.ExilePlay.NotBeforeSeq = 30
			return c
		}(), 0, false},
	} {
		st := exileBoard(t, on, tc.active, []protocol.CardView{tc.exile}, lands...)
		if sw, _ := st.seenWipe(b); (sw != nil) != tc.want {
			t.Errorf("%s: wipe read %t, want %t", tc.name, sw != nil, tc.want)
		}
	}

	// A grant's cost replaces the printed one, and "any colour" lifts
	// the colour check: Wrath for {1}{W}{W} off two Plains is not
	// castable; at a {2} override it is.
	two := seenWipePlainsIn(b, 2)
	c := granted(wrath, b, "while_exiled")
	if sw, _ := exileBoard(t, on, 0, []protocol.CardView{c}, two...).seenWipe(b); sw != nil {
		t.Error("a Wrath its two Plains can't pay was read")
	}
	c.ExilePlay.CostOverride = "{2}"
	if sw, _ := exileBoard(t, on, 0, []protocol.CardView{c}, two...).seenWipe(b); sw == nil {
		t.Error("a Wrath granted at {2} with two Plains was not read")
	}

	// Switched off, exile is not read.
	off := NewWithConfig(DefaultConfig())
	if sw, _ := exileBoard(t, off, 0, []protocol.CardView{granted(wrath, b, "while_exiled")}, lands...).seenWipe(b); sw != nil {
		t.Error("switch off: an exiled Wrath was read")
	}
	// And the shield hold reads it as a seen wipe.
	st := exileBoard(t, on, 0, []protocol.CardView{granted(wrath, b, "while_exiled")}, lands...)
	if got := st.seenWipeHoldChance(st.evals[b]); got != seenWipeShare {
		t.Errorf("shield hold over an exiled Wrath: chance %.2f, want %.2f", got, seenWipeShare)
	}
}

func TestSeenFogReadsAnOpponentsExilePlay(t *testing.T) {
	b := seatB.String()
	fog := protocol.CardView{InstanceID: "fog", Name: "Holy Day", Owner: b, Controller: b,
		TypeLine: "Instant", ManaCost: "{W}", KnownByYou: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"prevent"}}}
	lands := seenWipePlainsIn(b, 1)
	on := NewWithConfig(exilePlayCfg())

	// An impulse draw's "this turn" on the bot's own turn: live in its combat.
	if !exileBoard(t, on, 0, []protocol.CardView{granted(fog, b, "end_of_turn")}, lands...).seenFog(b) {
		t.Error("a fog its impulse grant lets it cast now was not read")
	}
	late := granted(fog, b, "while_exiled")
	late.ExilePlay.NotBeforeSeq = 10
	if exileBoard(t, on, 0, []protocol.CardView{late}, lands...).seenFog(b) {
		t.Error("a fog live only on a later turn was read in this combat")
	}
	if exileBoard(t, on, 0, []protocol.CardView{granted(fog, seatC.String(), "end_of_turn")}, lands...).seenFog(b) {
		t.Error("another seat's grant was read as seat B's")
	}
	if exileBoard(t, NewWithConfig(DefaultConfig()), 0, []protocol.CardView{granted(fog, b, "end_of_turn")}, lands...).seenFog(b) {
		t.Error("switch off: an exiled fog was read")
	}
}
