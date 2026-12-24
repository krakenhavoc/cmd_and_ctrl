package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_leg_test.go is Config.PriceKeepLegs (keep_leg.go, #7768): judged54's
// seed 7854301, round 8. The Eternal Wanderer's −4 left heuristic2 Mondrak,
// Glory Dominus, the first creature listed, where a 1/1 Warrior token was
// on offer.

const wandererKeep = "The Eternal Wanderer — choose the creature that player keeps"

func wandererBoard(kind string, chooseFrom int, opts []protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0, func(s *protocol.PlayerView) { s.Life = 31 }), newSeat(1, func(s *protocol.PlayerView) { s.Life = 34 })},
		withBattlefield(append(ownIslands(100, 6), opts...)...),
		withTurn(30, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "ew", Kind: kind, Chooser: seatID(0).String(), FromPlayer: seatID(chooseFrom).String(),
			Reason: wandererKeep, ChooseMin: 1, ChooseMax: 1, Options: opts,
		}))
}

func wandererPick(t *testing.T, v protocol.GameView, opts []protocol.CardView) func(*heuristic.Policy) string {
	t.Helper()
	in := input(0, v)
	for _, c := range opts {
		in.Moves = append(in.Moves, choiceMove(t, 0, "ew", c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	return func(p *heuristic.Policy) string { return chose(t, in, decide(t, p, in)) }
}

func TestEternalWandererLeavesAnOpponentTheirLeast(t *testing.T) {
	flier := func(c *protocol.CardView) {
		c.ManaCost, c.TypeLine = "{2}{W}{W}", "Legendary Creature — Phyrexian Angel"
		c.Abilities = append(c.Abilities, "flying")
	}
	token := func(c *protocol.CardView) { c.IsToken, c.ManaCost, c.TypeLine = true, "", "Token Creature — Warrior" }
	opts := []protocol.CardView{
		creature(cardID(11), 1, "Mondrak, Glory Dominus", 4, 4, flier),
		creature(cardID(12), 1, "Fanatic of Rhonas", 1, 4),
		creature(cardID(13), 1, "Warrior", 1, 1, token),
	}
	pick := wandererPick(t, wandererBoard("their_permanents", 1, opts), opts)
	if got := pick(heuristic.New()); got != "Warrior" {
		t.Errorf("the heuristic left the opponent %q, want the 1/1 Warrior token", got)
	}
	if got := pick(withConfig(func(c *heuristic.Config) { c.PriceKeepLegs = false })); got != "Mondrak, Glory Dominus" {
		t.Errorf("with PriceKeepLegs off the heuristic left %q; the test no longer shows the difference", got)
	}
}

func TestEternalWandererKeepsTheBotsBest(t *testing.T) {
	opts := []protocol.CardView{
		creature(cardID(1), 0, "Llanowar Elves", 1, 1),
		creature(cardID(2), 0, "Craterhoof Behemoth", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{5}{G}{G}{G}" }),
	}
	pick := wandererPick(t, wandererBoard("own_permanents", 0, opts), opts)
	if got := pick(heuristic.New()); got != "Craterhoof Behemoth" {
		t.Errorf("the heuristic kept %q of its own, want Craterhoof Behemoth", got)
	}
}
