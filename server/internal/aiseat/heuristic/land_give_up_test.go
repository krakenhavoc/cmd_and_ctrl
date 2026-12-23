package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_give_up_test.go is #7258 (Config.LandGiveUpColors): a land the
// bot gives up is priced by the colours it makes, so a redundant basic
// goes before the source of a colour the hand needs. The audit window:
// Yuma, Proud Protector sacrificed Rootbound Crag with four Forests out
// and Cataclysmic Prospecting {X}{R}{R} in hand (otc desert-bloom, seed
// 250104, seat 1, turn 11).

func giveUpBasic(id, name, produced string) protocol.CardView {
	c := land(id, 0, tapped())
	c.Name, c.TypeLine = name, "Basic Land — "+name
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced}}
	return c
}

// An Annihilator-style forced pick among the bot's own lands: the Crag
// (a red source, with {R}{R} wanted) is offered first, and the switch
// off keeps that order.
func TestAGivenUpLandIsARedundantBasicNotTheRedSource(t *testing.T) {
	const choiceID = "choice-annihilator"
	crag := land(cardID(1), 0, tapped())
	crag.Name, crag.TypeLine = "Rootbound Crag", "Land"
	crag.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{R|G}"}}
	mountain := giveUpBasic(cardID(2), "Mountain", "{R}")
	forests := []protocol.CardView{
		giveUpBasic(cardID(3), "Forest", "{G}"), giveUpBasic(cardID(4), "Forest", "{G}"),
		giveUpBasic(cardID(5), "Forest", "{G}"), giveUpBasic(cardID(6), "Forest", "{G}"),
	}
	bf := append([]protocol.CardView{crag, mountain}, forests...)
	prospecting := spell(cardID(9), 0, "Cataclysmic Prospecting", "{X}{R}{R}")
	prospecting.TypeLine = "Sorcery"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(prospecting)), newSeat(1)},
		withBattlefield(bf...),
		withChoice(ownPermanentsChoice(choiceID, 1, 1, bf...)))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "sacrifice the Crag", ids(cardID(1))),
		choiceMove(t, 0, choiceID, "sacrifice the Mountain", ids(cardID(2))),
		choiceMove(t, 0, choiceID, "sacrifice a Forest", ids(cardID(3))),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice a Forest" {
		t.Errorf("chose %q, want a Forest: the Crag and the Mountain are the red the hand needs", got)
	}
	off := heuristic.DefaultConfig()
	off.LandGiveUpColors = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "sacrifice the Crag" {
		t.Errorf("LandGiveUpColors off chose %q, want the enumerator's first (the test no longer shows the difference)", got)
	}
}

func TestLandGiveUpColorsSwitch(t *testing.T) {
	if heuristic.BaselineConfig().LandGiveUpColors || !heuristic.DefaultConfig().LandGiveUpColors {
		t.Error("want LandGiveUpColors on in DefaultConfig and off in BaselineConfig")
	}
}

// The audit window itself: Yuma's draw with nine lands. The Crag is
// offered first; the switch off gives it up, on gives up a Forest.
func TestYumaGivesUpAForestNotTheRedSource(t *testing.T) {
	yuma := creature(cardID(1), 0, "Yuma, Proud Protector", 3, 3, attacking(1),
		withSacrificePayoff("Yuma, Proud Protector — you may sacrifice a land; if you do, draw a card", protocol.SacrificePayoffView{Draws: 1}))
	crag := land(cardID(10), 0)
	crag.Name, crag.TypeLine = "Rootbound Crag", "Land"
	crag.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{R|G}"}}
	opts := []protocol.CardView{crag, giveUpBasic(cardID(11), "Mountain", "{R}")}
	for i := range 7 {
		opts = append(opts, giveUpBasic(cardID(12+i), "Forest", "{G}"))
	}
	prospecting := spell(cardID(50), 0, "Cataclysmic Prospecting", "{X}{R}{R}")
	prospecting.TypeLine = "Sorcery"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(prospecting)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{yuma}, opts...)...),
		withTurn(11, 0, "declare_attackers"))
	in := sacrificePrompt(t, v, yuma, opts[:3]...)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got != "choose Forest" {
		t.Errorf("chose %q, want a Forest: the Crag and the Mountain are the red {X}{R}{R} needs", got)
	}
	off := heuristic.DefaultConfig()
	off.LandGiveUpColors = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose Rootbound Crag" {
		t.Errorf("LandGiveUpColors off chose %q, want the Crag (the audit window's pick)", got)
	}
}

// #7496 (data52, seed 7560102 A, turn 4): Custody Battle's "sacrifice a
// land" is a sacrifice_choice. Brushland is the one green source on the
// battlefield, Prosperous Innkeeper {G} is in hand, and the two Plains
// make a colour nothing needs. Brushland is offered first, and with the
// switch off it went.
func TestASacrificedLandIsAPlainsNotTheGreenSource(t *testing.T) {
	const choiceID = "choice-custody-battle"
	brushland := land(cardID(1), 0, tapped())
	brushland.Name, brushland.TypeLine = "Brushland", "Land"
	brushland.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G|W}"}}
	plains1 := giveUpBasic(cardID(2), "Plains", "{W}")
	plains2 := giveUpBasic(cardID(3), "Plains", "{W}")
	innkeeper := spell(cardID(9), 0, "Prosperous Innkeeper", "{G}")
	innkeeper.TypeLine = "Creature — Halfling Citizen"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(innkeeper)), newSeat(1)},
		withBattlefield(brushland, plains1, plains2),
		withTurn(4, 0, "upkeep"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "sacrifice_choice", Chooser: seatID(0).String(), Reason: "Custody Battle — sacrifice a land",
		}))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "choose Brushland", map[string]any{"card_ids": []string{cardID(1)}}),
		choiceMove(t, 0, choiceID, "choose Plains", map[string]any{"card_ids": []string{cardID(2)}}),
		choiceMove(t, 0, choiceID, "choose the other Plains", map[string]any{"card_ids": []string{cardID(3)}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Plains" {
		t.Errorf("chose %q, want a Plains: Brushland is the green Prosperous Innkeeper needs", got)
	}
	off := heuristic.DefaultConfig()
	off.LandGiveUpColors = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose Brushland" {
		t.Errorf("LandGiveUpColors off chose %q, want Brushland (the replay's pick)", got)
	}
}
