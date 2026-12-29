package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const (
	lootLabel     = "+2: Discard a card, then draw a card."
	landLootLabel = lootLabel + " If a land card is discarded this way, draw an additional card."
)

// lootOrLand is seat 0's precombat main with n lands out, a Mountain and
// `extra` in hand, and a planeswalker whose free +2 is `label` on offer
// beside the land drop, with `board` on its side.
func lootOrLand(t *testing.T, n int, label string, extra, board []protocol.CardView) aiseat.Input {
	t.Helper()
	walker := protocol.CardView{
		InstanceID: cardID(1), Name: "Looting Walker", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Test", ManaCost: "{2}{R}", KnownByYou: true,
		Counters: map[string]int{"loyalty": 4}, StartingLoyalty: 4,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", Label: label, SorcerySpeed: true, LoyaltyCost: loyaltyp(2),
			Purpose: &protocol.PurposeView{Draws: 1, Discards: 1},
		}},
	}
	mountain := land(cardID(30), 0)
	bf := append([]protocol.CardView{walker}, board...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(append([]protocol.CardView{mountain}, extra...)...)), newSeat(1)},
		withBattlefield(append(bf, manaLands(n, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	plus := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate, Label: label,
		Source: uuid.MustParse(walker.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": walker.InstanceID, "ability_index": 0}),
		Cost:   &legal.MoveCost{Loyalty: 2},
	}
	return input(0, v, passMove(0), landMove(t, 0, mountain.InstanceID), plus)
}

func playsLand(t *testing.T, cfg heuristic.Config, in aiseat.Input) bool {
	t.Helper()
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	return in.Moves[d.Index].Kind == legal.KindLand
}

// judged-17abae7f-2057-s0 in small: eight lands and only a Mountain in
// hand. Discarded it draws two cards; as a ninth land it does nothing.
func TestSpareLandIsDiscardedBeforeTheDrop(t *testing.T) {
	in := lootOrLand(t, 8, landLootLabel, nil, nil)
	if playsLand(t, heuristic.DefaultConfig(), in) {
		t.Error("played the spare land; want the +2 first")
	}
	off := heuristic.DefaultConfig()
	off.LandLootBeforeDrop = false
	if !playsLand(t, off, in) {
		t.Error("with the switch off the land no longer goes first; the test shows no difference")
	}
}

// Every nearer case still makes its land drop first.
func TestALandTheBotWantsIsPlayedNotDiscarded(t *testing.T) {
	big := creature(cardID(31), 0, "Nine-Drop", 9, 9, withCost("{8}{R}"))
	for name, in := range map[string]aiseat.Input{
		"short of mana":            lootOrLand(t, 4, landLootLabel, nil, nil),
		"the hand needs one more":  lootOrLand(t, 8, landLootLabel, []protocol.CardView{big}, nil),
		"no extra card for a land": lootOrLand(t, 8, lootLabel, nil, nil),
		// #9991: a payoff worth more than the extra card at the two
		// draws' chance of finding no land.
		"a big landfall payoff is waiting": lootOrLand(t, 8, landLootLabel, nil, []protocol.CardView{fiveCardLandfall(cardID(2))}),
	} {
		if !playsLand(t, heuristic.DefaultConfig(), in) {
			t.Errorf("%s: the land drop waited", name)
		}
	}
	// Courser of Kruphix's 1 life is not: with Config.LandLootRisksLandfall
	// the loot goes first, and without it the land still does.
	in := lootOrLand(t, 8, landLootLabel, nil, []protocol.CardView{courser(cardID(2), 0)})
	if playsLand(t, heuristic.DefaultConfig(), in) {
		t.Error("Courser of Kruphix out: played the land; want the +2 first, whose draws likely find the drop")
	}
	off := heuristic.DefaultConfig()
	off.LandLootRisksLandfall = false
	if !playsLand(t, off, in) {
		t.Error("Courser of Kruphix out, LandLootRisksLandfall off: the land drop waited")
	}
}

// fiveCardLandfall is a creature whose landfall draws five cards.
func fiveCardLandfall(id string) protocol.CardView {
	c := creature(id, 0, "Archive Keeper", 2, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw five cards (landfall)",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Draws: 5}}}}
	return c
}

// With a permanent that plays lands from the graveyard the land drop is
// kept, so the +2 goes first at any land count, and the land is what the
// bot discards. An opponent's permanent gives no such permission.
func TestReplayableLandIsDiscardedBeforeTheDrop(t *testing.T) {
	explorer := func(seat int) []protocol.CardView {
		c := creature(cardID(2), seat, "Icetill Explorer", 2, 4)
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Play a land from your graveyard"}}
		return []protocol.CardView{c}
	}
	hand := []protocol.CardView{creature(cardID(31), 0, "Big Bear", 4, 4, withCost("{5}{R}"))}
	if playsLand(t, heuristic.DefaultConfig(), lootOrLand(t, 4, lootLabel, hand, explorer(0))) {
		t.Error("played the land; want the +2 first, the land is played from the graveyard after")
	}
	if !playsLand(t, heuristic.DefaultConfig(), lootOrLand(t, 4, lootLabel, hand, explorer(1))) {
		t.Error("an opponent's Explorer made the land drop wait")
	}
}

// The +2's own prompt names the same card. Six sources short of
// RampWantCap, a Mystic is the cheaper discard, unless the land can be
// played from the graveyard; seen in a game at seed 6765000's table, where
// the bot threw Elvish Mystic with Icetill Explorer out.
func TestTheDiscardPromptNamesTheReplayableLand(t *testing.T) {
	forest := land(cardID(30), 0)
	mystic := creature(cardID(31), 0, "Elvish Mystic", 1, 1, withCost("{G}"))
	hand := []protocol.CardView{forest, mystic}
	prompt := func(explorer bool) aiseat.Input {
		bf := manaLands(5, 0, 100)
		if explorer {
			c := creature(cardID(2), 0, "Icetill Explorer", 2, 4)
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Play a land from your graveyard"}}
			bf = append(bf, c)
		}
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
			withBattlefield(bf...), withTurn(5, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{
				ID: "lw", Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
				Reason: "Lord Windgrace — discard a card, then draw a card", Options: hand, ChooseMax: 1,
			}))
		return input(0, v,
			choiceMove(t, 0, "lw", "the land", map[string]any{"card_ids": []string{forest.InstanceID}}),
			choiceMove(t, 0, "lw", "the Mystic", map[string]any{"card_ids": []string{mystic.InstanceID}}))
	}
	for explorer, want := range map[bool]string{true: "the land", false: "the Mystic"} {
		in := prompt(explorer)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
			t.Errorf("Explorer out %v: discarded %s, want %s", explorer, got, want)
		}
	}
}

// A permanent that exiles the bot's discards ends the replay, so the land is
// played first.
func TestAReplayableLandWaitsWhenDiscardsAreExiled(t *testing.T) {
	explorer := creature(cardID(2), 0, "Icetill Explorer", 2, 4)
	explorer.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Play a land from your graveyard"}}
	exiler := creature(cardID(3), 0, "Discard Exiler", 1, 1)
	exiler.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile it", Purpose: &protocol.PurposeView{ExilesDiscard: "always"}}}
	hand := []protocol.CardView{creature(cardID(31), 0, "Big Bear", 4, 4, withCost("{5}{R}"))}
	if !playsLand(t, heuristic.DefaultConfig(), lootOrLand(t, 4, lootLabel, hand, []protocol.CardView{explorer, exiler})) {
		t.Error("discarded the land into exile; want it played")
	}
}
