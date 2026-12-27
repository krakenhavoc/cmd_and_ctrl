package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_lands_order_test.go — #8611, Config.UntapLandsOrderTapped
// (untap_lands_order.go): data121, Oathbreaker seed 12160605, turn 11.
// With eleven of its Forests tapped, Garruk Wildspeaker's +1 untapped one
// of them and an opponent's untapped Forest: no offer named two of its
// tapped lands, and every pick that netted mana was priced the same.

const garrukPlusOne = "+1: Untap two target lands."

func garrukPlusOneMove(t *testing.T, src string, targets ...string) legal.Move {
	t.Helper()
	ts := make([]map[string]string, 0, len(targets))
	label := "Garruk +1 on"
	for _, id := range targets {
		ts = append(ts, cardTarget(id))
		label += " " + id
	}
	params := map[string]any{"source_card_id": src, "ability_index": 0, "targets": ts}
	return legal.Move{Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(src), Params: mustJSON(t, params)}
}

type garrukBoard struct {
	garruk                 protocol.CardView
	ownTapped1, ownTapped2 protocol.CardView
	ownUntapped            protocol.CardView
	oppUntapped, oppTapped protocol.CardView
	view                   protocol.GameView
}

func newGarrukBoard() garrukBoard {
	b := garrukBoard{}
	b.garruk = protocol.CardView{InstanceID: cardID(1), Name: "Garruk Wildspeaker", Owner: seatID(0).String(),
		Controller: seatID(0).String(), TypeLine: "Legendary Planeswalker — Garruk", ManaCost: "{2}{G}{G}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: garrukPlusOne}}}
	forest := func(id string, seat int, tapped bool) protocol.CardView {
		f := land(id, seat)
		f.Name, f.TypeLine, f.Tapped = "Forest", "Basic Land — Forest", tapped
		f.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
		return f
	}
	b.ownTapped1 = forest(cardID(10), 0, true)
	b.ownTapped2 = forest(cardID(11), 0, true)
	b.ownUntapped = forest(cardID(12), 0, false)
	b.oppUntapped = forest(cardID(13), 1, false)
	b.oppTapped = forest(cardID(14), 1, true)
	b.view = newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(b.garruk, b.oppUntapped, b.oppTapped, b.ownUntapped, b.ownTapped1, b.ownTapped2),
		withTurn(11, 0, "precombat_main"))
	return b
}

func TestGarrukUntapsTwoOfItsTappedLands(t *testing.T) {
	b := newGarrukBoard()
	g := b.garruk.InstanceID
	one := garrukPlusOneMove(t, g, b.ownUntapped.InstanceID, b.ownTapped1.InstanceID)
	gift := garrukPlusOneMove(t, g, b.oppUntapped.InstanceID, b.ownTapped1.InstanceID)
	two := garrukPlusOneMove(t, g, b.ownTapped1.InstanceID, b.ownTapped2.InstanceID)
	in := input(0, b.view, passMove(0), one, gift, two)

	off := heuristic.DefaultConfig()
	off.UntapLandsOrderTapped = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == two.Label {
		t.Fatalf("switched off, chose both tapped Forests already; the test no longer shows the tie")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != two.Label {
		t.Errorf("chose %q; want Garruk's +1 on the two tapped Forests (%q), which nets two mana", got, two.Label)
	}
}

func TestGarrukOrdersItsTappedLandsFirst(t *testing.T) {
	b := newGarrukBoard()
	in := input(0, b.view, passMove(0))
	src := uuid.MustParse(b.garruk.InstanceID)
	rank := func(cfg heuristic.Config) map[string]float64 {
		order := heuristic.NewWithConfig(cfg).TargetOrder(in)
		out := map[string]float64{}
		for name, c := range map[string]protocol.CardView{
			"own tapped": b.ownTapped1, "own untapped": b.ownUntapped,
			"opponent's untapped": b.oppUntapped, "opponent's tapped": b.oppTapped,
		} {
			out[name] = order(legal.TargetCandidate{ID: uuid.MustParse(c.InstanceID), Source: src})
		}
		return out
	}
	on := rank(heuristic.DefaultConfig())
	want := []string{"own tapped", "own untapped", "opponent's untapped", "opponent's tapped"}
	for i := 1; i < len(want); i++ {
		if on[want[i-1]] <= on[want[i]] {
			t.Errorf("%s ranked %v, not above %s at %v", want[i-1], on[want[i-1]], want[i], on[want[i]])
		}
	}
	off := heuristic.DefaultConfig()
	off.UntapLandsOrderTapped = false
	// The cause: boardValue prices an untapped land above a tapped one,
	// so the bot's fullest own set was its untapped lands.
	if r := rank(off); r["own tapped"] >= r["own untapped"] {
		t.Errorf("switched off, a tapped Forest ranks %v and an untapped one %v; the test no longer shows the cause", r["own tapped"], r["own untapped"])
	}
}

func TestUntapLandsOrderTappedIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().UntapLandsOrderTapped {
		t.Error("DefaultConfig().UntapLandsOrderTapped is off")
	}
	if heuristic.BaselineConfig().UntapLandsOrderTapped {
		t.Error("BaselineConfig().UntapLandsOrderTapped is on")
	}
}
