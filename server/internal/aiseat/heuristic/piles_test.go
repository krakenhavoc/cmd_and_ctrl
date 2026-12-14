package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// piles_test.go pins #3615's pile pricing (piles.go). Arena game, seed
// 1002, table A, turn 8: an opponent's Fact or Fiction revealed Tundra,
// Infernal Grasp, Utter End, Lurking Green Dragon and Dimir Signet. The
// bot, splitting, put none of them in pile 1 (the first answer), and the
// caster, a bot too, took pile 1: Fact or Fiction drew nothing.

// fofCards is what the Fact or Fiction revealed, owned by `owner`.
func fofCards(owner int) []protocol.CardView {
	dragon := creature(cardID(13), owner, "Lurking Green Dragon", 4, 4)
	dragon.ManaCost = "{3}{G}"
	signet := spell(cardID(14), owner, "Dimir Signet", "{2}")
	signet.TypeLine = "Artifact"
	return []protocol.CardView{
		manaLand(cardID(10), owner, "Tundra", "Land — Plains Island", "{W|U}"),
		spell(cardID(11), owner, "Infernal Grasp", "{1}{B}"),
		spell(cardID(12), owner, "Utter End", "{2}{W}{B}"),
		dragon, signet,
	}
}

// pileLands gives a seat four lands, so the revealed cards are castable.
func pileLands(controller int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < 4; i++ {
		out = append(out, land(cardID(100+10*controller+i), controller))
	}
	return out
}

func TestTheCasterOfFactOrFictionTakesTheBiggerPile(t *testing.T) {
	const choiceID = "choice-fof-take"
	cards := fofCards(0)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(pileLands(0)...), withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "option_pick", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason: "Fact or Fiction — take one pile into your hand; the other goes to your graveyard",
			PickOptions: []protocol.PickOptionView{
				{Label: "Take pile 1 (1 card)", Cards: cards[3:4]},
				{Label: "Take pile 2 (4 cards)", Cards: []protocol.CardView{cards[0], cards[1], cards[2], cards[4]}},
			},
		}))
	in := input(0, v)
	for i, l := range []string{"take pile 1", "take pile 2"} {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, l, map[string]any{"option_index": i}))
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take pile 2" {
		t.Errorf("chose %q, want the four-card pile", got)
	}
	off := heuristic.DefaultConfig()
	off.PricePiles = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "take pile 1" {
		t.Errorf("PricePiles off chose %q, want the old first answer", got)
	}
}

func TestAnOpponentsFactOrFictionIsSplitEvenly(t *testing.T) {
	const choiceID = "choice-fof-split"
	cards := fofCards(1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(pileLands(1)...), withTurn(8, 1, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "reveal_pick", Chooser: seatID(0).String(), FromPlayer: seatID(1).String(),
			Reason:  "Fact or Fiction — separate these five cards into two piles",
			Options: cards, Count: len(cards), ChooseMax: len(cards),
		}))
	in := input(0, v)
	answer := func(label string, ids ...string) {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, label, map[string]any{"card_ids": ids}))
	}
	answer("nothing in pile 1")
	answer("the Tundra alone", cardID(10))
	answer("the Dragon alone", cardID(13))
	answer("the Dragon and the Tundra", cardID(13), cardID(10))
	answer("all five", cardID(10), cardID(11), cardID(12), cardID(13), cardID(14))

	got := chose(t, in, decide(t, heuristic.New(), in))
	if got == "nothing in pile 1" || got == "all five" || got == "the Tundra alone" {
		t.Errorf("chose %q, want a split that leaves no big pile", got)
	}
	off := heuristic.DefaultConfig()
	off.PricePiles = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "nothing in pile 1" {
		t.Errorf("PricePiles off chose %q, want the old first answer", got)
	}
}

// A split of permanents (Do or Die, Liliana of the Veil) loses the pile
// it names, so it is not priced as a Fact or Fiction.
func TestASplitOfPermanentsKeepsItsOldAnswer(t *testing.T) {
	const choiceID = "choice-do-or-die"
	a := creature(cardID(20), 1, "Grizzly Bears", 2, 2)
	b := creature(cardID(21), 1, "Craw Wurm", 6, 4)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(a, b), withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "reveal_pick", Chooser: seatID(0).String(), FromPlayer: seatID(1).String(),
			Reason: "Do or Die — separate those creatures into two piles", Options: []protocol.CardView{a, b},
			Count: 2, ChooseMax: 2,
		}))
	in := input(0, v)
	in.Moves = append(in.Moves,
		choiceMove(t, 0, choiceID, "nothing", map[string]any{"card_ids": []string{}}),
		choiceMove(t, 0, choiceID, "the Bears", map[string]any{"card_ids": []string{cardID(20)}}))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "nothing" {
		t.Errorf("chose %q, want the first answer kept", got)
	}
}
