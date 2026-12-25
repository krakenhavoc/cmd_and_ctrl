package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_rock_on_color_test.go is Config.SpareRockWantsOnColor (#8225),
// on the board of seed 12100403, seat 3, turn 6: Deadly Dispute in hand
// beside Loran of the Third Path and Ondu Spiritdancer, both white, and
// no white source among four Swamps and Islands, Mind Stone and Dimir
// Signet. The opponent's end step.

func onColorBasic(id, name, produced string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine = name, "Basic Land — "+name
	c.ManaAbilities[0].Produced = produced
	return c
}

// onColorDispute is that board with `lands` and the extra permanents,
// offering a pass and Deadly Dispute sacrificing `sac`.
func onColorDispute(t *testing.T, lands []protocol.CardView, sac string, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	dispute := spell(cardID(20), 0, "Deadly Dispute", "{1}{B}")
	dispute.Purpose = &protocol.PurposeView{Draws: 2, Tokens: 1, Answers: &[]string{"sac_outlet"}}
	loran := spell(cardID(21), 0, "Loran of the Third Path", "{2}{W}")
	loran.TypeLine = "Legendary Creature — Human Artificer"
	ondu := spell(cardID(22), 0, "Ondu Spiritdancer", "{4}{W}")
	ondu.TypeLine = "Creature — Kor Druid"
	stone := rampRock(cardID(6), "Mind Stone", "{2}", "{C}")
	stone.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{1}, {T}, Sacrifice Mind Stone: Draw a card.", Purpose: &protocol.PurposeView{Draws: 1}}}
	signet := rampRock(cardID(7), "Dimir Signet", "{2}", "{U}{B}")
	signet.ManaAbilities[0].ManaCost = "{1}"
	bf := append(append(lands, stone, signet), extra...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(dispute, loran, ondu)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(6, 3, "end"))
	return input(0, v, passMove(0),
		legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: "Cast Deadly Dispute", Source: uuid.MustParse(cardID(20)),
			Params: mustJSON(t, map[string]any{"instance_id": cardID(20), "from_zone": "hand", "sacrifice_ids": []string{sac}})})
}

func noWhite() []protocol.CardView {
	return []protocol.CardView{onColorBasic(cardID(1), "Swamp", "{B}"), onColorBasic(cardID(2), "Swamp", "{B}"),
		onColorBasic(cardID(3), "Island", "{U}"), onColorBasic(cardID(4), "Swamp", "{B}"), onColorBasic(cardID(5), "Island", "{U}")}
}

func onColorPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SpareRockWantsOnColor = on
	return heuristic.NewWithConfig(cfg)
}

func TestDisputeCashesARockTheOffColourHandCantUse(t *testing.T) {
	in := onColorDispute(t, noWhite(), cardID(6))
	if got := chose(t, in, decide(t, onColorPolicy(false), in)); got != "Pass priority" {
		t.Fatalf("with SpareRockWantsOnColor off the bot chose %q; this board no longer shows the problem", got)
	}
	if got := chose(t, in, decide(t, onColorPolicy(true), in)); got != "Cast Deadly Dispute" {
		t.Errorf("chose %q, want Deadly Dispute: no colourless mana casts Loran or Ondu Spiritdancer", got)
	}
}

func TestARockStaysWantedForCardsItsSourcesCanCast(t *testing.T) {
	plains := func() []protocol.CardView {
		l := noWhite()
		l[4] = onColorBasic(cardID(5), "Plains", "{W}")
		return l
	}
	orzhov := rampRock(cardID(8), "Orzhov Signet", "{2}", "{W}{B}")
	orzhov.ManaAbilities[0].ManaCost = "{1}"
	for _, tc := range []struct {
		name string
		in   aiseat.Input
	}{
		{"a Plains on the battlefield", onColorDispute(t, plains(), cardID(6))},
		{"the rock given up makes the white", onColorDispute(t, noWhite(), cardID(8), orzhov)},
	} {
		off, on := valueOfMove(t, onColorPolicy(false), tc.in, 1), valueOfMove(t, onColorPolicy(true), tc.in, 1)
		if !nearly(on, off) {
			t.Errorf("%s: SpareRockWantsOnColor moved Deadly Dispute from %.2f to %.2f", tc.name, off, on)
		}
		if got := chose(t, tc.in, decide(t, onColorPolicy(true), tc.in)); got != "Pass priority" {
			t.Errorf("%s: chose %q, want the rock kept for the white cards it can cast", tc.name, got)
		}
	}
}

// Config.LeftoverSpareRockCasts: the spare rock's Dispute, +1.20, is
// under InstantThreshold in the end step before the bot's turn unless the
// sacrifice of a spare rock is a leftover cost.
func TestASpareRocksDisputeTakesTheLeftoverWindow(t *testing.T) {
	in := onColorDispute(t, noWhite(), cardID(6))
	for _, on := range []bool{false, true} {
		cfg := heuristic.DefaultConfig()
		cfg.LeftoverSpareRockCasts = on
		want := "Pass priority"
		if on {
			want = "Cast Deadly Dispute"
		}
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != want {
			t.Errorf("LeftoverSpareRockCasts %v: chose %q, want %q", on, got, want)
		}
	}
}

// A sacrifice of anything but a spare rock keeps InstantThreshold: a
// Treasure, and a rock the hand still wants.
func TestOnlyASpareRocksSacrificeIsALeftoverCost(t *testing.T) {
	treasure := protocol.CardView{InstanceID: cardID(9), Name: "Treasure", TypeLine: "Token Artifact — Treasure", IsToken: true,
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, SacrificeCost: true, Produced: "{W}"}}}
	plains := noWhite()
	plains[4] = onColorBasic(cardID(5), "Plains", "{W}")
	for _, tc := range []struct {
		name string
		in   aiseat.Input
	}{
		{"a Treasure", onColorDispute(t, noWhite(), cardID(9), treasure)},
		{"a wanted rock", onColorDispute(t, plains, cardID(6))},
	} {
		if got := chose(t, tc.in, decide(t, heuristic.New(), tc.in)); got != "Pass priority" {
			t.Errorf("%s: chose %q, want the pass", tc.name, got)
		}
	}
}

func TestSpareRockWantsOnColorIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().SpareRockWantsOnColor || heuristic.BaselineConfig().SpareRockWantsOnColor {
		t.Error("SpareRockWantsOnColor is on in DefaultConfig and off in BaselineConfig")
	}
	if !heuristic.DefaultConfig().LeftoverSpareRockCasts || heuristic.BaselineConfig().LeftoverSpareRockCasts {
		t.Error("LeftoverSpareRockCasts is on in DefaultConfig and off in BaselineConfig")
	}
}
