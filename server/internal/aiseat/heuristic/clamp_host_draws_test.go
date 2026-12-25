package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_host_draws_test.go — #8007 (judged66, T1-04): a second Skullclamp
// onto the creature the first one holds kills it, and both clamps draw.

// twoClampBoard is judged66's window cut down: a 3/1 under one clamp,
// a second clamp unattached, two untapped lands and an empty hand.
func twoClampBoard() protocol.GameView {
	shade := creature(cardID(1), 0, "Ukkima, Stalking Shadow", 3, 1)
	shade.ManaCost = "{1}{U}{B}"
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			shade,
			skullclamp(cardID(3), 0, attachedToCard(cardID(1))),
			skullclamp(cardID(4), 0),
			land(cardID(10), 0),
			land(cardID(11), 0),
		))
}

func TestSecondClampCountsTheFirstClampsDraws(t *testing.T) {
	kill := clampMove(t, cardID(4), cardID(1), "Ukkima, Stalking Shadow")
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		want   string
	}{
		{"on", heuristic.New(), kill.Label},
		{"off", withConfig(func(c *heuristic.Config) { c.ClampCountsHostDraws = false }), passMove(0).Label},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := input(0, twoClampBoard(), passMove(0), kill)
			if got := chose(t, in, decide(t, tc.policy, in)); got != tc.want {
				t.Errorf("the bot chose %q, want %q", got, tc.want)
			}
		})
	}
}

// An opponent's clamp on the host draws its controller nothing for the bot:
// only the bot's own clamps count.
func TestSecondClampIgnoresAnOpponentsClamp(t *testing.T) {
	v := twoClampBoard()
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].InstanceID == cardID(3) {
			v.Battlefield.Cards[i].Controller = seatID(1).String()
		}
	}
	kill := clampMove(t, cardID(4), cardID(1), "Ukkima, Stalking Shadow")
	in := input(0, v, passMove(0), kill)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: an opponent's clamp draws the bot nothing", got)
	}
}
