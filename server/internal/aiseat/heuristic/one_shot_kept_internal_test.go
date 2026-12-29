package heuristic

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_kept_internal_test.go — #9993: Ransom Note's draw bullet on
// judged-dd718204-901-s2's board (the bot's turn-6 main phase, Sol Ring
// and a Mountain untapped, nothing held that wants the mana).

// ransomNoteBoard is the position with the Note's enters trigger marked
// as the live engine marks it (Enters, Spent: the fixture predates both).
func ransomNoteBoard(t *testing.T) aiseat.Input {
	t.Helper()
	in := loadStrengthPosition(t, "judged-dd718204-901-s2")
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Ransom Note" {
			continue
		}
		for j := range c.AbilityRows {
			if c.AbilityRows[j].Kind == "triggered" {
				c.AbilityRows[j].Enters, c.AbilityRows[j].Spent = true, true
			}
		}
		return in
	}
	t.Fatal("no Ransom Note on the board")
	return in
}

func ransomNotePrices(t *testing.T, in aiseat.Input, on bool) (draw, goad float64) {
	t.Helper()
	cfg := DefaultConfig()
	cfg.OneShotKeepsBestRow = on
	draw, goad = -100, -100
	for _, c := range NewWithConfig(cfg).Rank(context.Background(), in) {
		l := in.Moves[c.Index].Label
		switch {
		case strings.HasPrefix(l, "Ransom Note") && strings.HasSuffix(l, "(Draw a card)"):
			draw = c.Value
		case strings.HasPrefix(l, "Ransom Note") && strings.Contains(l, "(Goad target creature)"):
			goad = max(goad, c.Value)
		}
	}
	if draw == -100 || goad == -100 {
		t.Fatal("the Note's draw or goad bullet is not on offer")
	}
	return draw, goad
}

func TestRansomNoteDrawBeatsPassing(t *testing.T) {
	in := ransomNoteBoard(t)
	if draw, _ := ransomNotePrices(t, in, false); draw > 0 {
		t.Fatalf("switch off: the draw prices %+.2f; this board no longer shows the problem", draw)
	}
	draw, goad := ransomNotePrices(t, in, true)
	if draw <= 0 {
		t.Errorf("switch on: the draw prices %+.2f, want above passing", draw)
	}
	// The goad is an answer: it keeps paying the Note's board value.
	if offDraw, offGoad := ransomNotePrices(t, in, false); goad != offGoad {
		t.Errorf("the goad moved from %+.2f to %+.2f (draw off %+.2f)", offGoad, goad, offDraw)
	}
}

// The draw keeps its board-value charge when a held instant wants the
// mana, outside the bot's own main phase, and on a permanent with a use
// besides the sacrifice.
func TestRansomNoteDrawWaits(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(st *state, in *aiseat.Input)
	}{
		{"a held instant", func(st *state, in *aiseat.Input) { st.myMana = 2; giveHeldInstant(st) }},
		{"not its main phase", func(st *state, in *aiseat.Input) { st.sorcerySpeed = false }},
		{"a live trigger", func(st *state, in *aiseat.Input) {
			for _, c := range st.bf {
				if c.Name == "Ransom Note" {
					c.AbilityRows[0].Enters, c.AbilityRows[0].Spent = false, false
				}
			}
		}},
	} {
		in := ransomNoteBoard(t)
		p := NewWithConfig(DefaultConfig())
		st := p.newState(in)
		tc.edit(st, &in)
		for i := range in.Moves {
			m := in.Moves[i]
			if !strings.HasSuffix(m.Label, "(Draw a card)") {
				continue
			}
			src := st.bf[decode[activateParams](m.Params).SourceCardID]
			if _, ok := p.keptOneShotCost(st, src, &src.ActivatedAbilities[0], m, 0, 1.2); ok {
				t.Errorf("%s: the draw is charged as a kept one-shot", tc.name)
			}
		}
	}
	// And the baseline arm.
	in := ransomNoteBoard(t)
	p := NewWithConfig(BaselineConfig())
	st := p.newState(in)
	for _, m := range in.Moves {
		if strings.HasSuffix(m.Label, "(Draw a card)") {
			src := st.bf[decode[activateParams](m.Params).SourceCardID]
			if _, ok := p.keptOneShotCost(st, src, &src.ActivatedAbilities[0], m, 0, 1.2); ok {
				t.Error("baseline: the draw is charged as a kept one-shot")
			}
		}
	}
}

// giveHeldInstant puts a one-mana instant in the bot's hand.
func giveHeldInstant(st *state) {
	seat := *st.seat
	seat.Hand.Cards = append(slices.Clone(seat.Hand.Cards), protocol.CardView{InstanceID: "bolt", Name: "Lightning Bolt",
		TypeLine: "Instant", ManaCost: "{R}", Owner: st.me, Controller: st.me, KnownByYou: true})
	st.seat = &seat
}
