package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_targets_test.go is #6896's Config.PriceUnpaidWard: no trigger at
// a ward permanent the bot cannot pay for.

// wardPick is a removal-like pick_target from the bot's own source over
// an opposing warded 6/6 and an opposing 2/2, with lands untapped lands.
func wardPick(t *testing.T, ward string, lands int, seatOpts ...func(*protocol.PlayerView)) (warded, plain protocol.CardView, view protocol.GameView) {
	t.Helper()
	src := creature(cardID(9), 0, "Source", 1, 1)
	warded = creature(cardID(1), 1, "Watcher", 6, 6, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: ward}}
	})
	plain = creature(cardID(2), 1, "Bear", 2, 2)
	bf := []protocol.CardView{src, warded, plain}
	for i := 0; i < lands; i++ {
		bf = append(bf, land(cardID(20+i), 0))
	}
	me := newSeat(0)
	for _, o := range seatOpts {
		o(&me)
	}
	view = newView([]protocol.PlayerView{me, newSeat(1)},
		withBattlefield(bf...),
		withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature",
			Source: src.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{warded.InstanceID, plain.InstanceID}},
		}))
	return warded, plain, view
}

func TestATriggerSkipsAWardItCannotPay(t *testing.T) {
	ignore := heuristic.DefaultConfig()
	ignore.PriceUnpaidWard = false
	for _, tc := range []struct {
		name, ward string
		lands      int
		seat       []func(*protocol.PlayerView)
		want       string
	}{
		{"ward {3}, no mana", "Ward {3}", 0, nil, "at the Bear"},
		{"ward {3}, three lands", "Ward {3}", 3, nil, "at the Watcher"},
		{"ward pay 4 life at 3", "Ward—Pay 4 life", 0, []func(*protocol.PlayerView){withLife(3)}, "at the Bear"},
		{"ward pay 4 life at 40", "Ward—Pay 4 life", 0, nil, "at the Watcher"},
	} {
		warded, plain, view := wardPick(t, tc.ward, tc.lands, tc.seat...)
		in := input(0, view,
			choiceMove(t, 0, "pick", "at the Watcher", map[string]any{"target": cardTarget(warded.InstanceID)}),
			choiceMove(t, 0, "pick", "at the Bear", map[string]any{"target": cardTarget(plain.InstanceID)}),
		)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("%s: the heuristic chose %q, want %q", tc.name, got, tc.want)
		}
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(ignore), in)); got != "at the Watcher" {
			t.Errorf("%s: with PriceUnpaidWard off the heuristic chose %q; the bigger body should win as before", tc.name, got)
		}
	}
}

// judged-1971e4b2-1140-s0 (#7099, Config.FaceDownWard): a face-down
// cloaked or disguised 2/2 has ward {2} (CR 701.58a, CR 702.168a), which
// its view does not show. With every land tapped the trigger at it is
// countered, so the pick goes at the 1/1; with two lands it is payable and
// the bigger body wins. A face-down permanent that is only manifested has
// no ward.
func TestATriggerReadsAFaceDownWard(t *testing.T) {
	blind := heuristic.DefaultConfig()
	blind.FaceDownWard = false
	for _, tc := range []struct {
		name, kind string
		lands      int
		want       string
	}{
		{"cloaked, no mana", "cloaked", 0, "at the Elf"},
		{"disguised, no mana", "disguised", 0, "at the Elf"},
		{"cloaked, two lands", "cloaked", 2, "at the face-down"},
		{"manifested, no mana", "manifested", 0, "at the face-down"},
	} {
		src := creature(cardID(9), 0, "Source", 1, 1)
		hidden := creature(cardID(1), 1, "", 2, 2, func(c *protocol.CardView) {
			c.FaceDown, c.FaceDownKind = true, tc.kind
		})
		elf := creature(cardID(2), 1, "Elf", 1, 1)
		bf := []protocol.CardView{src, hidden, elf}
		for i := 0; i < tc.lands; i++ {
			bf = append(bf, land(cardID(20+i), 0))
		}
		view := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(bf...),
			withTurn(6, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{
				ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature",
				Source: src.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{hidden.InstanceID, elf.InstanceID}},
			}))
		in := input(0, view,
			choiceMove(t, 0, "pick", "at the face-down", map[string]any{"target": cardTarget(hidden.InstanceID)}),
			choiceMove(t, 0, "pick", "at the Elf", map[string]any{"target": cardTarget(elf.InstanceID)}),
		)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("%s: the heuristic chose %q, want %q", tc.name, got, tc.want)
		}
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(blind), in)); got != "at the face-down" {
			t.Errorf("%s: with FaceDownWard off the heuristic chose %q; the bigger body should win as before", tc.name, got)
		}
	}
}
