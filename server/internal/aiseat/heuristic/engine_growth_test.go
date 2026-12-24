package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// engine_growth_test.go covers Config.PriceEngineGrowth (#6658, #6719):
// an opposing Avenger of Zendikar is priced, as a wipe's or a removal's
// target, with the board its landfall grows.

func avengerOnTable(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Avenger of Zendikar", 5, 5)
	c.TypeLine = "Creature — Elemental"
	c.ManaCost = "{5}{G}{G}"
	c.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "+1/+1 counter on each Plant (landfall)",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{TeamCounters: 1, TeamSubtype: "Plant"}},
	}}
	return c
}

func plantToken(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Plant", 0, 1, sick())
	c.TypeLine = "Token Creature — Plant"
	c.IsToken = true
	return c
}

// judged-d3615cc7-559-s3's shape: an Avenger and six 0/1 Plants against
// the bot's empty board, opponents holding cards, Damnation against a
// creature of the bot's own to cast. The growth puts the wipe first.
func TestAWipeCountsTheBoardAnAvengerGrows(t *testing.T) {
	wipe := sorcery(cardID(1), 0, "Damnation", "{2}{B}{B}", &protocol.PurposeView{
		Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	body := sorcery(cardID(2), 0, "Hill Giant", "{3}{R}", nil)
	body.TypeLine = "Creature — Giant"
	body.Power, body.Toughness = 3, 3
	bf := append(lands(4), avengerOnTable(cardID(40), 1))
	for i := 0; i < 6; i++ {
		bf = append(bf, plantToken(cardID(50+i), 1))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(wipe, body)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(6)), newSeat(3, withHandCount(7)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, wipe.InstanceID, "Cast Damnation"), castMove(t, 0, body.InstanceID, "Cast Hill Giant"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Damnation" {
		t.Errorf("Avenger and six Plants: chose %q, want Damnation", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceEngineGrowth = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "Cast Damnation" {
		t.Errorf("knob off chose %q; the test no longer shows the difference", got)
	}
}

// A spot removal picks the Avenger over a bigger vanilla body once its
// Plants are counted.
func TestRemovalPicksTheEngineOverABiggerBody(t *testing.T) {
	kill := spell(cardID(1), 0, "Murder", "{1}{B}{B}")
	big := creature(cardID(31), 2, "Colossal Dreadmaw", 6, 6, keywords("trample"))
	bf := append(lands(3), avengerOnTable(cardID(40), 1), big)
	for i := 0; i < 6; i++ {
		bf = append(bf, plantToken(cardID(50+i), 1))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Avenger of Zendikar", cardTarget(cardID(40))),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Colossal Dreadmaw", cardTarget(cardID(31))))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Murder targeting Avenger of Zendikar" {
		t.Errorf("chose %q, want the Avenger", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceEngineGrowth = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "Cast Murder targeting Avenger of Zendikar" {
		t.Errorf("knob off chose %q; the test no longer shows the difference", got)
	}
}

// judged12's 1ad1651b-851-s1 (#6767): Generous Gift in the bot's own
// removal window, with Hydra Broodmaster's 7/7 on one side and Avenger of
// Zendikar with nine Plants on the other. The Broodmaster priced higher
// (+6.75 against +4.51) and the Plants grew to 11/12.
func TestRemovalTakesTheAvengerWithNinePlantsOverTheBroodmaster(t *testing.T) {
	gift := spell(cardID(1), 0, "Generous Gift", "{2}{W}")
	gift.TypeLine = "Instant"
	gift.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{Slot: 0,
		Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}}}
	brood := creature(cardID(31), 2, "Hydra Broodmaster", 7, 7, withCost("{4}{G}{G}"))
	bf := append(lands(3), avengerOnTable(cardID(40), 1), brood)
	for i := 0; i < 9; i++ {
		bf = append(bf, plantToken(cardID(50+i), 1))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(gift)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(5, 3, "end"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0),
		castMove(t, 0, gift.InstanceID, "Gift the Broodmaster", cardTarget(brood.InstanceID)),
		castMove(t, 0, gift.InstanceID, "Gift the Avenger", cardTarget(cardID(40))))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Gift the Avenger" {
		t.Errorf("chose %q, want the Avenger", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceEngineGrowth = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "Gift the Broodmaster" {
		t.Errorf("knob off chose %q; the test no longer shows the difference", got)
	}
}
