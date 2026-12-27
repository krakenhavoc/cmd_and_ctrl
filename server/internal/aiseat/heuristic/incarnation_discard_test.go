package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// incarnation_discard_test.go is Config.IncarnationDiscardKill
// (incarnation_discard.go, #8057), from judged-eba0d739-1995-s3: Brawn
// discarded through Wonderscape Sage gives the team trample, which kills.

func brawnCard(id string) protocol.CardView {
	c := creature(id, 0, "Brawn", 3, 3)
	c.ManaCost = "{3}{G}"
	c.Abilities = []string{"trample"}
	c.Purpose = &protocol.PurposeView{GraveyardTeamWith: "forest", GraveyardTeamKeyword: "trample"}
	return c
}

func sageCard(id string) protocol.CardView {
	c := creature(id, 0, "Wonderscape Sage", 1, 3)
	c.Abilities = []string{"flying"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{T}, Return a land you control to its owner's hand: Draw a card. Then discard a card unless that land had a nonbasic land type.",
		TapCost: true, Purpose: &protocol.PurposeView{Draws: 1, DiscardsUnlessNonbasic: 1},
	}}
	return c
}

// incarnationBoard is seat 0 with three 6/6s, two Forests, the Sage and
// Brawn in hand, against three untapped 0/3s of seat 1, which
// stop the 6/6s without trample and let 9 through with it.
func incarnationBoard() (bf []protocol.CardView, hand []protocol.CardView) {
	bf = []protocol.CardView{planForest(cardID(1)), planForest(cardID(2)), sageCard(cardID(3))}
	for i := range 3 {
		bf = append(bf, creature(cardID(10+i), 0, "Six Six", 6, 6))
		bf = append(bf, creature(cardID(20+i), 1, "Wall", 0, 3))
	}
	return bf, []protocol.CardView{brawnCard(cardID(30))}
}

func incarnationInput(t *testing.T, life int, gy ...protocol.CardView) aiseat.Input {
	t.Helper()
	bf, hand := incarnationBoard()
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(hand...), func(p *protocol.PlayerView) { p.Graveyard.Cards = gy }),
		newSeat(1, withLife(life)),
	}, withTurn(8, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(30), "Cast Brawn"),
		activate(t, 0, cardID(3), "Sage (returning Forest)", map[string]any{"return_ids": []string{cardID(1)}}))
}

func TestBrawnGoesThroughTheSageWhenTrampleKills(t *testing.T) {
	in := incarnationInput(t, 8)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sage (returning Forest)" {
		t.Errorf("chose %q, want the Sage: Brawn in the graveyard gives the 6/6s trample for 9 into 8", got)
	}
	off := heuristic.DefaultConfig()
	off.IncarnationDiscardKill = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "Sage (returning Forest)" {
		t.Errorf("with the switch off it chose the Sage too: the test shows nothing")
	}
}

func TestBrawnIsNotDiscardedWhenTrampleDoesNotKill(t *testing.T) {
	for name, in := range map[string]aiseat.Input{
		"trample is short":                    incarnationInput(t, 20),
		"a Brawn is in the graveyard already": incarnationInput(t, 8, brawnCard(cardID(40))),
	} {
		if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Sage (returning Forest)" {
			t.Errorf("%s: chose the Sage", name)
		}
	}
}

// The Sage's discard, once it resolves, throws Brawn.
func TestTheDiscardThrowsBrawnWhenTrampleKills(t *testing.T) {
	const choiceID = "choice-discard"
	bf, _ := incarnationBoard()
	for i := range bf {
		if bf[i].Name == "Wonderscape Sage" {
			bf[i].Tapped = true
		}
	}
	hand := []protocol.CardView{brawnCard(cardID(30)), planForest(cardID(1)), strike(cardID(31))}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withLife(8))},
		withTurn(8, 0, "precombat_main"), withBattlefield(bf[1:]...),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "discard_from_hand", Chooser: seatID(0).String(),
			FromPlayer: seatID(0).String(), Reason: "Discard a card", Options: hand,
			ChooseMin: 1, ChooseMax: 1, Count: 1,
		}))
	in := input(0, v)
	for i := range hand {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "discard "+hand[i].Name,
			map[string]any{"card_ids": []string{hand[i].InstanceID}}))
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Brawn" {
		t.Errorf("chose %q, want Brawn, whose trample kills from the graveyard", got)
	}
	off := heuristic.DefaultConfig()
	off.IncarnationDiscardKill = false
	// #7242's DiscardSeesIncarnation throws Brawn with a Forest out
	// whether or not it kills (discard_incarnation_test.go).
	off.DiscardSeesIncarnation = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "discard Brawn" {
		t.Errorf("with the switch off it threw Brawn too: the test shows nothing")
	}
}
