package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestAPutLandIsPricedByTheSubtypeItHas (#6764, Config.PutSeesLandSubtype)
// is judged-a747fe19-2654-s1's shape: a land or a card, with a row that pays
// two tokens for a Desert on the battlefield. The Desert is put; without one
// in hand, or without the row, the card is drawn.
func TestAPutLandIsPricedByTheSubtypeItHas(t *testing.T) {
	const choiceID = "choice-put"
	desert := manaLand(cardID(1), 0, "Shefet Dunes", "Land — Desert", "{C}")
	mountain := manaLand(cardID(2), 0, "Mountain", "Basic Land — Mountain", "{R}")
	hazezon := withLandfallPayoff(creature(cardID(22), 0, "Hazezon, Shaper of Sand", 3, 3),
		protocol.LandfallPayoffView{Tokens: 2, LandSubtype: "Desert"})
	answer := func(cfg heuristic.Config, payoff bool, offered ...protocol.CardView) string {
		bf := manaLands(8, 0, 100)
		if payoff {
			bf = append(bf, hazezon)
		}
		c := putChoice(choiceID, "battlefield", offered...)
		c.DeclineDraws = 1
		v := newView([]protocol.PlayerView{newSeat(0, withHand(offered...)), newSeat(1)}, withBattlefield(bf...), withChoice(c))
		moves := []protocolMove{{"choose nothing", nil}}
		for _, o := range offered {
			moves = append(moves, protocolMove{"put " + o.Name, []string{o.InstanceID}})
		}
		in := input(0, v)
		for _, m := range moves {
			in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, m.label, ids(m.cards...)))
		}
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.PutSeesLandSubtype = false

	if got := answer(on, true, mountain, desert); got != "put Shefet Dunes" {
		t.Errorf("a Desert with a Desert payoff out: %s, want it put", got)
	}
	if got := answer(off, true, mountain, desert); got != "choose nothing" {
		t.Errorf("back-out: %s, want the card, as before", got)
	}
	if got := answer(on, true, mountain); got != "choose nothing" {
		t.Errorf("only a Mountain, which the payoff doesn't pay for: %s, want the card", got)
	}
	if got := answer(on, false, mountain, desert); got != "choose nothing" {
		t.Errorf("no payoff out: %s, want the card", got)
	}
}

type protocolMove struct {
	label string
	cards []string
}

// A payoff for any land pays for the land put as it did before.
func TestAPutLandKeepsAnyLandPayoffs(t *testing.T) {
	const choiceID = "choice-put"
	mountain := manaLand(cardID(2), 0, "Mountain", "Basic Land — Mountain", "{R}")
	c := putChoice(choiceID, "battlefield", mountain)
	c.DeclineDraws = 1
	v := newView([]protocol.PlayerView{newSeat(0, withHand(mountain)), newSeat(1)},
		withBattlefield(append(manaLands(8, 0, 100), tatyova(cardID(22), 0))...), withChoice(c))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "choose nothing", ids()),
		choiceMove(t, 0, choiceID, "put the land", ids(mountain.InstanceID)))
	off := heuristic.DefaultConfig()
	off.PutSeesLandSubtype = false
	on := rankValue(t, heuristic.New(), in, "put the land")
	if before := rankValue(t, heuristic.NewWithConfig(off), in, "put the land"); !nearly(on, before) {
		t.Errorf("with Tatyova out the put is worth %+.2f, want %+.2f as before", on, before)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "put the land" {
		t.Errorf("with Tatyova out the bot %s, want the land put", got)
	}
}

func TestPutSeesLandSubtypeIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().PutSeesLandSubtype || !heuristic.DefaultConfig().PutSeesLandSubtype {
		t.Error("want PutSeesLandSubtype on in DefaultConfig and off in BaselineConfig")
	}
}
