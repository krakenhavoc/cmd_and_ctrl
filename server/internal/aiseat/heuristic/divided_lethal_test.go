package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// divided_lethal_test.go is the round-11 judged windows of #6763 and
// #6771 on divided damage: Polukranos' X of 1, whose one-pick prompt
// carries no distribution, and Ureni's 6 at 2 life, where the commander
// whose next hit kills the bot was priced at its #2679 cap.

// dividedView is the bot's own divided-damage trigger from src asking
// for one pick of total damage.
func dividedView(src, label string, total int, seats []protocol.PlayerView, bf ...protocol.CardView) protocol.GameView {
	return newView(seats,
		withBattlefield(bf...),
		withTurn(25, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "any number of target creatures your opponents control",
			Source: src, SharedTargetKey: src + "|triggered|0|" + label + "|step0",
			PickTarget: &protocol.LegalTargetsView{Min: 0, Max: 1, Divide: &protocol.DivideView{Total: total}},
		}))
}

// judged-ad052ef7-1057-s2: X=1 kills only the 1/1 Human; a point on Sun
// Titan does nothing. Before, the one pick (no distribution) was priced
// as a removal of whatever it named.
func TestADividedPointGoesWhereItKills(t *testing.T) {
	polukranos := creature(cardID(1), 0, "Polukranos, World Eater", 6, 6)
	titan := creature(cardID(2), 1, "Sun Titan", 6, 6, keywords("vigilance"))
	titan.ManaCost = "{4}{W}{W}"
	human := creature(cardID(3), 1, "Human", 1, 1)
	human.ManaCost = ""
	in := input(0, dividedView(polukranos.InstanceID, "Polukranos — X damage divided among opponents' creatures", 1,
		[]protocol.PlayerView{newSeat(0), newSeat(1)}, polukranos, titan, human),
		choiceMove(t, 0, "pick", "Sun Titan", map[string]any{"target": cardTarget(titan.InstanceID)}),
		choiceMove(t, 0, "pick", "Human", map[string]any{"target": cardTarget(human.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Human" {
		t.Errorf("the heuristic chose %q, want the Human its 1 damage kills", got)
	}
}

func noLifeLethal() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.LethalHitByLife = false
	return heuristic.NewWithConfig(c)
}

// judged-28080870-963-s3: at 2 life Ureni's 6 kills either Adeline (a
// 9/4 commander, untapped) or an opponent's Lyra. Adeline's next hit
// takes the bot's last 2 life, so she does not come back in time to
// matter and loses the commander cap.
func TestACommanderWhoseHitKillsByLifeIsNotCapped(t *testing.T) {
	ureni := creature(cardID(1), 0, "Ureni, the Song Unending", 10, 10)
	adeline := creature(cardID(2), 1, "Adeline, Resplendent Cathar", 9, 4, keywords("vigilance"), func(c *protocol.CardView) {
		c.IsCommander = true
		c.ManaCost = "{1}{W}{W}"
	})
	// #8587: Lyra keeps to the ground here. A 5/5 flier at a bot on 2
	// with no flier to block is a lethal swing of its own
	// (OneDrawFromLethal), and this test is about Adeline's cap.
	lyra := creature(cardID(3), 2, "Lyra Dawnbringer", 5, 5, keywords("first strike", "lifelink"), func(c *protocol.CardView) {
		c.ManaCost = "{3}{W}{W}"
	})
	view := func() protocol.GameView {
		return dividedView(ureni.InstanceID, "Ureni, the Song Unending — X damage divided among the targets, where X is the number of lands you control", 6,
			[]protocol.PlayerView{newSeat(0, withLife(2)), newSeat(1), newSeat(2)}, ureni, adeline, lyra)
	}
	in := input(0, view(),
		choiceMove(t, 0, "pick", "Lyra", map[string]any{"targets": []map[string]string{cardTarget(lyra.InstanceID)}, "distribution": map[string]int{lyra.InstanceID: 6}}),
		choiceMove(t, 0, "pick", "Adeline", map[string]any{"targets": []map[string]string{cardTarget(adeline.InstanceID)}, "distribution": map[string]int{adeline.InstanceID: 6}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Adeline" {
		t.Errorf("at 2 life the heuristic chose %q, want Adeline, whose next hit kills it", got)
	}
	if got := chose(t, in, decide(t, noLifeLethal(), in)); got != "Lyra" {
		t.Errorf("with LethalHitByLife off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
