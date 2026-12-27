package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_heads_up_picks_test.go is #7627's Config.HeadsUpGoadPicks, from
// judged53's judged-b5113989-2648-s3 (seed 7853602, round 13): heads-up,
// the bot's 28/28 flying Havoc Eater attacks, and Puppet Master, String
// Puller's "goad target creature an opponent controls. It can't block this
// turn" went to the tapped Hazel of the Rootbloom (the biggest body) over
// The Odd Acorn Gang, the one untapped creature with reach.

const puppetReason = "Goad target creature an opponent controls. It can't block this turn."

// puppetBoard is the trigger's pick with `alive` opponents left, seat 1
// first. reason is the trigger's wording.
func puppetBoard(t *testing.T, alive int, reason string) aiseat.Input {
	t.Helper()
	eater := creature(cardID(1), 0, "Havoc Eater", 28, 28, keywords("flying"), attacking(1), tapped())
	puppet := creature(cardID(2), 0, "Puppet Master, String Puller", 2, 2)
	hazel := creature(cardID(3), 1, "Hazel of the Rootbloom", 6, 6, tapped(), func(c *protocol.CardView) {
		c.TypeLine = "Legendary Creature — Squirrel Warlock"
		c.IsCommander = true
	})
	gang := creature(cardID(4), 1, "The Odd Acorn Gang", 5, 5, keywords("reach"))
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	for i := alive + 1; i < 4; i++ {
		seats[i].Eliminated = true
		seats[i].Life = 0
	}
	ch := protocol.PendingChoiceView{
		ID: "goad", Kind: "pick_target", Chooser: seatID(0).String(), Reason: reason,
		Source: puppet.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
	}
	v := newView(seats, withBattlefield(eater, puppet, hazel, gang), withTurn(13, 0, "declare_attackers"), withChoice(ch))
	return input(0, v,
		choiceMove(t, 0, "goad", "Hazel", map[string]any{"target": cardTarget(hazel.InstanceID)}),
		choiceMove(t, 0, "goad", "Gang", map[string]any{"target": cardTarget(gang.InstanceID)}),
	)
}

func noHeadsUpGoadPicks(c *heuristic.Config) { c.HeadsUpGoadPicks = false }

func TestHeadsUpAGoadPickStopsTheBlockerNotTheBiggestBody(t *testing.T) {
	for _, tc := range []struct {
		name   string
		alive  int
		reason string
		tweak  func(*heuristic.Config)
		want   string
	}{
		{"heads-up: the untapped reach creature", 1, puppetReason, nil, "Gang"},
		{"heads-up, switch off: the biggest body", 1, puppetReason, noHeadsUpGoadPicks, "Hazel"},
		// Guard: with another opponent to attack the goad turns Hazel's
		// attack away, and the price is the body as before.
		{"three opponents: the biggest body", 3, puppetReason, nil, "Hazel"},
		{"three opponents, switch off", 3, puppetReason, noHeadsUpGoadPicks, "Hazel"},
	} {
		in := puppetBoard(t, tc.alive, tc.reason)
		if got := chose(t, in, decideWith(t, in, tc.tweak)); got != tc.want {
			t.Errorf("%s: the heuristic chose %q, want %q", tc.name, got, tc.want)
		}
	}
}
