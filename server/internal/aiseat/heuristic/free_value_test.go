package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_value_test.go is #6764's Config.PriceFreeChoiceValue: three of the
// round-10 judged windows, cut down to the cards that decide them. Each
// also checks the old answer, so the test shows the difference.

func noFreeChoiceValue() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceFreeChoiceValue = false
	return heuristic.NewWithConfig(c)
}

// ownIslands is n of the bot's own tapped Islands, ids from base.
func ownIslands(base, n int) []protocol.CardView {
	out := make([]protocol.CardView, 0, n)
	for i := range n {
		out = append(out, land(cardID(base+i), 0, tapped(), func(c *protocol.CardView) {
			c.Name = "Island"
			c.TypeLine = "Basic Land — Island"
			c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
		}))
	}
	return out
}

// judged-1a578ef0-962-s1: an opponent's Agitator Ant offers two +1/+1
// counters on a creature the bot controls. Taking them is free value.
func TestTheBotTakesFreeCountersOnItsOwnCreature(t *testing.T) {
	morska := creature(cardID(1), 0, "Morska, Undersea Sleuth", 2, 3)
	ant := creature(cardID(2), 1, "Agitator Ant", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(morska, ant),
		withTurn(6, 1, "end"),
		withChoice(protocol.PendingChoiceView{
			ID: "ant", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: ant.InstanceID, Reason: "You may put two +1/+1 counters on a creature you control",
			Options: []protocol.CardView{morska}, ChooseMax: 1,
		}))
	in := input(0, v,
		choiceMove(t, 0, "ant", "choose nothing", map[string]any{}),
		choiceMove(t, 0, "ant", "choose Morska", map[string]any{"card_ids": []string{morska.InstanceID}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Morska" {
		t.Errorf("the heuristic chose %q, want the counters on Morska", got)
	}
	if got := chose(t, in, decide(t, noFreeChoiceValue(), in)); got != "choose nothing" {
		t.Errorf("with PriceFreeChoiceValue off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// exploreView is an explore's "put <name> into your graveyard?" with the
// revealed card in the view's reveals, over nine lands of the bot's.
func exploreView(rc protocol.RevealedCardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(ownIslands(100, 9)...),
		withTurn(9, 0, "precombat_main"),
		func(v *protocol.GameView) {
			v.Reveals = []protocol.RevealView{{Seq: 1, Turn: 9, Seat: 0, Reason: "Zegana explores", From: "library", Cards: []protocol.RevealedCardView{rc}}}
		},
		withChoice(protocol.PendingChoiceView{
			ID: "explore", Kind: "confirm", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason:      fmt.Sprintf("Explore — put %s into your graveyard?", rc.Name),
			AcceptLabel: "Put it into your graveyard", DeclineLabel: "Leave it on top",
		}))
}

func exploreMoves(t *testing.T, v protocol.GameView) func() (string, string) {
	t.Helper()
	in := input(0, v,
		choiceMove(t, 0, "explore", "bin it", map[string]any{"apply": true}),
		choiceMove(t, 0, "explore", "keep it", map[string]any{"apply": false}),
	)
	return func() (string, string) {
		return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, noFreeChoiceValue(), in))
	}
}

// judged-9c22ffb1-1428-s0: with nine lands out, explore keeps Emperor
// Mihail II on top to draw, and still bins an extra land.
func TestExploreKeepsACardWorthDrawing(t *testing.T) {
	now, old := exploreMoves(t, exploreView(protocol.RevealedCardView{Name: "Emperor Mihail II", ManaCost: "{1}{U}{U}", TypeLine: "Legendary Creature — Merfolk Noble"}))()
	if now != "keep it" {
		t.Errorf("the heuristic chose %q, want Emperor Mihail II kept on top", now)
	}
	if old != "bin it" {
		t.Errorf("with PriceFreeChoiceValue off the heuristic chose %q; the test no longer shows the difference", old)
	}
	now, _ = exploreMoves(t, exploreView(protocol.RevealedCardView{Name: "Island", TypeLine: "Basic Land — Island"}))()
	if now != "bin it" {
		// A land reveal is put in the hand by explore itself; a
		// prompt naming one is still priced as a scry of it.
		t.Errorf("the heuristic chose %q for a tenth land, want it binned", now)
	}
}

// judged-93fa5dff-2305-s3: Brainstorm with ten lands out puts Ponder back
// on top, not the Plains.
func TestBrainstormPutsTheWantedCardOnTop(t *testing.T) {
	ponder := protocol.CardView{InstanceID: cardID(1), Name: "Ponder", TypeLine: "Sorcery", ManaCost: "{U}", Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	plains := land(cardID(2), 0, func(c *protocol.CardView) { c.Name = "Plains"; c.TypeLine = "Basic Land — Plains" })
	v := newView([]protocol.PlayerView{newSeat(0, withHand(ponder, plains)), newSeat(1)},
		withBattlefield(ownIslands(100, 10)...),
		withTurn(11, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "bs", Kind: "put_in_library", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason:    "Brainstorm — put two cards from your hand on top of your library — in what order? (the first is on top)",
			Placement: "top", Options: []protocol.CardView{ponder, plains},
		}))
	in := input(0, v,
		choiceMove(t, 0, "bs", "Ponder first", map[string]any{"top_order": []string{ponder.InstanceID, plains.InstanceID}, "bottom": []string{}}),
		choiceMove(t, 0, "bs", "Plains first", map[string]any{"top_order": []string{plains.InstanceID, ponder.InstanceID}, "bottom": []string{}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Ponder first" {
		t.Errorf("the heuristic chose %q, want Ponder on top", got)
	}
	if got := chose(t, in, decide(t, noFreeChoiceValue(), in)); got != "Plains first" {
		t.Errorf("with PriceFreeChoiceValue off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
