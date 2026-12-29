package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_loot_test.go is #7652: Config.LandLootBeforeDrop and
// Config.CreditLandLoot, Lord Windgrace's +2 and a land in hand.

func landLootWindgrace() protocol.CardView {
	return protocol.CardView{
		InstanceID: cardID(1), Name: "Lord Windgrace",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Windgrace", ManaCost: "{2}{B}{R}{G}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 5}, StartingLoyalty: 5,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", SorcerySpeed: true, LoyaltyCost: loyaltyp(2),
			Label:   "+2: Discard a card, then draw a card. If a land card is discarded this way, draw an additional card.",
			Purpose: &protocol.PurposeView{Draws: 1, Discards: 1}}},
	}
}

// landLootTable is the bot's main phase with Windgrace out, `lands` lands,
// a Mountain and `rest` in hand, offered the land drop and the +2.
func landLootTable(t *testing.T, lands int, bf []protocol.CardView, rest ...protocol.CardView) aiseat.Input {
	t.Helper()
	w := landLootWindgrace()
	board := append(append([]protocol.CardView{w}, manaLands(lands, 0, 100)...), bf...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(append([]protocol.CardView{land(cardID(3), 0)}, rest...)...)), newSeat(1)},
		withBattlefield(board...), withTurn(21, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), landMove(t, 0, cardID(3)), walkerRow(t, w, 0, 2, windgracePlus))
}

func TestASpareLandIsLootedBeforeTheLandDrop(t *testing.T) {
	const drop = "Play Mountain"
	off := heuristic.DefaultConfig()
	off.LandLootBeforeDrop = false
	eight := creature(cardID(4), 0, "Colossus", 8, 8, func(c *protocol.CardView) { c.ManaCost = "{12}" })
	provisioner := creature(cardID(5), 0, "Tireless Provisioner", 3, 2, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a Treasure (landfall)",
			Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 1}}}}
	})
	bigLandfall := creature(cardID(6), 0, "Archive Keeper", 2, 2, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw five cards (landfall)",
			Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Draws: 5}}}}
	})
	for _, tc := range []struct {
		name string
		in   aiseat.Input
		want string
	}{
		{"eleven lands and a spare one", landLootTable(t, 11, nil), windgracePlus},
		{"five lands", landLootTable(t, 5, nil), drop},
		{"the land casts the spell in hand", landLootTable(t, 11, nil, eight), drop},
		// #9991: the loot's two draws keep the drop for a land, so a
		// Treasure's landfall is worth less than the extra card...
		{"a small landfall payoff is out", landLootTable(t, 11, []protocol.CardView{provisioner}), windgracePlus},
		// ...and five cards a land are not: they outweigh one card at the
		// two draws' chance of finding no land.
		{"a big landfall payoff is out", landLootTable(t, 11, []protocol.CardView{bigLandfall}), drop},
	} {
		if got := chose(t, tc.in, decide(t, heuristic.New(), tc.in)); got != tc.want {
			t.Errorf("%s: the heuristic chose %q, want %q", tc.name, got, tc.want)
		}
		if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(off), tc.in)); got != drop {
			t.Errorf("%s: with LandLootBeforeDrop off the heuristic chose %q, want the land drop", tc.name, got)
		}
	}
}

// Config.LandLootRisksLandfall (#9991) off: any landfall payoff keeps the
// land drop first, as before.
func TestLandLootBesideLandfallNeedsTheSwitch(t *testing.T) {
	provisioner := creature(cardID(5), 0, "Tireless Provisioner", 3, 2, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a Treasure (landfall)",
			Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 1}}}}
	})
	in := landLootTable(t, 11, []protocol.CardView{provisioner})
	off := heuristic.DefaultConfig()
	off.LandLootRisksLandfall = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Play Mountain" {
		t.Errorf("with LandLootRisksLandfall off the heuristic chose %q, want the land drop", got)
	}
}

// The +2's own prompt: a spell a little cheaper to lose than the land is
// kept, since the land draws two.
func TestTheLandLootPromptCreditsTheLand(t *testing.T) {
	prompt := func(source string) aiseat.Input {
		w := landLootWindgrace()
		hand := []protocol.CardView{land(cardID(3), 0),
			{InstanceID: cardID(4), Name: "Shock", Owner: seatID(0).String(), Controller: seatID(0).String(),
				TypeLine: "Instant", ManaCost: "{R}", KnownByYou: true}}
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
			withBattlefield(append([]protocol.CardView{w}, manaLands(6, 0, 100)...)...),
			withTurn(21, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{ID: "wg", Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
				Source: source, Reason: "Lord Windgrace — discard a card, then draw a card", Options: hand, ChooseMin: 1, ChooseMax: 1}))
		return input(0, v,
			choiceMove(t, 0, "wg", "the land", map[string]any{"card_ids": []string{hand[0].InstanceID}}),
			choiceMove(t, 0, "wg", "Shock", map[string]any{"card_ids": []string{hand[1].InstanceID}}))
	}
	off := heuristic.DefaultConfig()
	off.CreditLandLoot = false
	gap := func(cfg heuristic.Config, in aiseat.Input) float64 {
		p := heuristic.NewWithConfig(cfg)
		return rankValue(t, p, in, "the land") - rankValue(t, p, in, "Shock")
	}
	in := prompt(cardID(1))
	want := heuristic.DefaultConfig().Weights.Unknown
	if got := gap(heuristic.DefaultConfig(), in) - gap(off, in); got < want-1e-9 || got > want+1e-9 {
		t.Errorf("the switch adds %.2f to the land, want the extra card's %.2f", got, want)
	}
	// Lord Windgrace also declares the extra card, which DiscardSeesGains
	// reads (#7242): the land is credited with it once.
	declared := prompt(cardID(1))
	row := &declared.View.Battlefield.Cards[0].ActivatedAbilities[0]
	row.Purpose = &protocol.PurposeView{Draws: 1, Discards: 1, DiscardPayoff: &protocol.DiscardPayoffView{Types: []string{"land"}, Draws: 1}}
	declared.View.StackItems = []protocol.StackItemView{{Kind: "activated", SourceCardID: cardID(1), Controller: seatID(0).String(), Label: row.Label}}
	gainsOff := off
	gainsOff.DiscardSeesGains = false
	if got := gap(heuristic.DefaultConfig(), declared) - gap(gainsOff, declared); got < want-1e-9 || got > want+1e-9 {
		t.Errorf("a declared row adds %.2f to the land, want the extra card once, %.2f", got, want)
	}
	other := prompt(cardID(100))
	if gap(heuristic.DefaultConfig(), other) != gap(off, other) {
		t.Error("a prompt from a source with no such clause is priced differently")
	}
}
