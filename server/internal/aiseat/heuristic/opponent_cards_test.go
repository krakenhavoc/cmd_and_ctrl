package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opponent_cards_test.go — #7270: a free cast of an opponent's card is
// priced as the card.

// data29's 395105 A, turn 6, cut down: Extract Brain shows the bot
// Eternal Witness in seat 1's hand and offers it for free. The Witness is
// cast. With the switch off it is an unknown card at −1.20 and the
// decline wins.
func TestExtractBrainCastsTheOpponentsCard(t *testing.T) {
	const choiceID = "00000000-0000-4000-8000-000000007270"
	witness := creature(cardID(5), 1, "Eternal Witness", 2, 1, withCost("{1}{G}{G}"))
	mine := creature(cardID(2), 0, "Bear", 4, 4)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withHand(witness)), newSeat(2)},
		withBattlefield(append([]protocol.CardView{mine}, manaLands(4, 0, 100)...)...),
		withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "resolution_cast", Chooser: seatID(0).String(),
			Options: []protocol.CardView{witness}}))
	free := func(c protocol.CardView) string { return "Extract Brain: Cast " + c.Name }
	cast := func(c protocol.CardView) legal.Move {
		m := castMove(t, 0, c.InstanceID, free(c))
		m.ResolutionCast = choiceID
		m.Params = mustJSON(t, map[string]any{"instance_id": c.InstanceID, "from_zone": "hand",
			"alternative_cost": "granted-cost", "resolution_cast": choiceID})
		return m
	}
	decline := choiceMove(t, 0, choiceID, "Extract Brain: don't cast", map[string]any{})
	decline.AlwaysLegal, decline.ResolutionCast = true, choiceID
	in := input(0, v, cast(witness), decline)
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		want   string
	}{
		{"on", heuristic.New(), free(witness)},
		{"off", withConfig(func(c *heuristic.Config) { c.CastSeesOpponentCards = false }), decline.Label},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := decide(t, tc.policy, in)
			if got := chose(t, in, d); got != tc.want {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, tc.want)
			}
		})
	}
	if heuristic.BaselineConfig().CastSeesOpponentCards {
		t.Fatal("baseline must price an opponent's card as unknown, as before")
	}
}
