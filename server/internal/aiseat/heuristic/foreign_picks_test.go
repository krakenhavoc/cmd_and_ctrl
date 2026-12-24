package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// foreign_picks_test.go is #7085's Config.PriceForeignPermanentPicks: an
// own_permanents prompt that lists the opponents' creatures.

func noForeignPicks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceForeignPermanentPicks = false
	return heuristic.NewWithConfig(c)
}

// 54501 B T5: Benthic Anomaly's "choose one of those creatures to copy"
// over Anger and Omo, Queen of Vesuva copies Omo, not the weakest.
func TestBenthicAnomalyCopiesTheBestCreature(t *testing.T) {
	benthic := creature(cardID(1), 0, "Benthic Anomaly", 7, 8)
	anger := creature(cardID(2), 1, "Anger", 2, 2)
	omo := creature(cardID(3), 2, "Omo, Queen of Vesuva", 1, 5, func(c *protocol.CardView) {
		c.IsCommander = true
		c.Abilities = []string{"vigilance"}
	})
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(benthic, anger, omo),
		withTurn(5, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "copy", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: benthic.InstanceID, Reason: "Benthic Anomaly — choose one of those creatures to copy",
			Options: []protocol.CardView{anger, omo}, ChooseMin: 1, ChooseMax: 1,
		}))
	in := input(0, v,
		choiceMove(t, 0, "copy", "copy Anger", map[string]any{"card_ids": []string{anger.InstanceID}}),
		choiceMove(t, 0, "copy", "copy Omo", map[string]any{"card_ids": []string{omo.InstanceID}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "copy Omo" {
		t.Errorf("the heuristic chose %q, want the copy of Omo", got)
	}
	if got := chose(t, in, decide(t, noForeignPicks(), in)); got != "copy Anger" {
		t.Errorf("with PriceForeignPermanentPicks off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A karoo's return of the bot's own land still gives up the least.
func TestOwnPermanentPickStillGivesUpTheLeast(t *testing.T) {
	src := creature(cardID(1), 0, "Source", 1, 1)
	small := creature(cardID(2), 0, "Small", 1, 1)
	big := creature(cardID(3), 0, "Big", 5, 5)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(src, small, big),
		withTurn(5, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "ret", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: src.InstanceID, Reason: "Return a creature you control to its owner's hand",
			Options: []protocol.CardView{small, big}, ChooseMin: 1, ChooseMax: 1,
		}))
	in := input(0, v,
		choiceMove(t, 0, "ret", "return Big", map[string]any{"card_ids": []string{big.InstanceID}}),
		choiceMove(t, 0, "ret", "return Small", map[string]any{"card_ids": []string{small.InstanceID}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "return Small" {
		t.Errorf("the heuristic chose %q, want to give up the Small one", got)
	}
}

// #6764, data53: Benthic Anomaly's first leg, one prompt an opponent, took
// the first creature listed 24 times of 24.
func TestBenthicAnomalyNamesEachPlayersBest(t *testing.T) {
	benthic := creature(cardID(1), 0, "Benthic Anomaly", 7, 8)
	scout := creature(cardID(2), 1, "Sand Scout", 2, 2)
	wurm := creature(cardID(3), 1, "Wurm", 6, 6)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(benthic, scout, wurm), withTurn(5, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "leg", Kind: "their_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(1).String(),
			Source: benthic.InstanceID, Reason: "Benthic Anomaly — choose a creature that player controls",
			Options: []protocol.CardView{scout, wurm}, ChooseMin: 1, ChooseMax: 1, ChooseDestination: "copy",
		}))
	in := input(0, v,
		choiceMove(t, 0, "leg", "Sand Scout", map[string]any{"card_ids": []string{scout.InstanceID}}),
		choiceMove(t, 0, "leg", "Wurm", map[string]any{"card_ids": []string{wurm.InstanceID}}),
	)
	off := heuristic.DefaultConfig()
	off.PriceCopyPicks = false
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Wurm" {
		t.Errorf("the heuristic named %q, want the 6/6", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Sand Scout" {
		t.Errorf("with PriceCopyPicks off it named %q; the test no longer shows the difference", got)
	}
}
