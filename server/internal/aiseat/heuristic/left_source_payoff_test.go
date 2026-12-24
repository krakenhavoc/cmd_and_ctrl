package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// left_source_payoff_test.go is Config.SacrificePayoffReadsLeftSource
// (left_source_payoff.go, #7771). data63's seed 7950500, round 13: the
// bot's Grist, the Hunger Tide used its −2 from 2 loyalty to destroy
// the last opponent's Gisela, Blade of Goldnight. Grist died to its own
// cost before the ability resolved, and the prompt "sacrifice a
// creature to destroy target creature or planeswalker?" was answered
// "choose nothing" (unrecognised choice).

// gristGonePrompt is the −2's prompt as it resolves, with Grist in the
// bot's graveyard and its ability on the stack.
func gristGonePrompt(t *testing.T, mine []protocol.CardView, opposing ...protocol.CardView) aiseat.Input {
	t.Helper()
	grist := protocol.CardView{
		InstanceID: cardID(1), Name: "Grist, the Hunger Tide",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker Creature — Grist Insect", ManaCost: "{1}{B}{G}",
		Power: 1, Toughness: 1, KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "activated", Label: gristPlus[len("Grist, the Hunger Tide: "):]},
			{Kind: "activated", Label: gristMinus[len("Grist, the Hunger Tide: "):],
				Purpose: &protocol.PurposeView{SacrificePayoff: &protocol.SacrificePayoffView{DestroysCreatureOrPlaneswalker: true}}},
		},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(9), withGraveyard(grist)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(mine, opposing...)...), withTurn(13, 0, "precombat_main"),
	)
	v.StackItems = []protocol.StackItemView{{
		ID: "minus", Kind: "activated", Controller: seatID(0).String(), Owner: seatID(0).String(),
		SourceCardID: grist.InstanceID, Label: gristMinus[len("Grist, the Hunger Tide: "):],
	}}
	v.Turn.PriorityHolder = 0
	return sacrificePrompt(t, v, grist, mine...)
}

func gristGoneBoard() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(2), 0, "Zulaport Cutthroat", 1, 1),
		creature(cardID(3), 0, "Eternal Witness", 2, 1),
	}
}

func gisela() protocol.CardView {
	g := creature(cardID(11), 3, "Gisela, Blade of Goldnight", 5, 5)
	g.Abilities = []string{"Flying", "First strike"}
	return g
}

func TestGristGonePromptStillDestroysGisela(t *testing.T) {
	in := gristGonePrompt(t, gristGoneBoard(), gisela())
	off := heuristic.DefaultConfig()
	off.SacrificePayoffReadsLeftSource = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose nothing" {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Zulaport Cutthroat" {
		t.Errorf("the heuristic chose %q, want Zulaport Cutthroat given up to destroy Gisela", got)
	}
}

// Nothing opposing to destroy: the creature stays.
func TestGristGonePromptKeepsItsCreatureWithNothingToDestroy(t *testing.T) {
	in := gristGonePrompt(t, gristGoneBoard())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q with nothing to destroy, want nothing sacrificed", got)
	}
}

// Without its ability on the stack the graveyard card asks nothing of
// this prompt: the row is not read.
func TestGristInGraveyardWithoutItsAbilityIsNotRead(t *testing.T) {
	in := gristGonePrompt(t, gristGoneBoard(), gisela())
	in.View.StackItems = nil
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q with no Grist ability on the stack, want the prompt unread", got)
	}
}
