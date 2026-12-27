package heuristic_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_edict_x_test.go covers Config.PriceCastEdictX (#8951): Gluttonous
// Hellkite, "When you cast this spell, each player sacrifices X creatures.
// This creature enters with two +1/+1 counters on it for each creature
// sacrificed this way."

func castEdictXCfg(on bool) heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceCastEdictX = on
	return c
}

// hellkiteView is the bot (seat 0) with the Hellkite in hand and 2*hi+3
// lands, over board. With teams, seats 0 and 1 are one of them (teamSeats).
func hellkiteView(teams bool, hi int, board ...protocol.CardView) protocol.GameView {
	hk := creature(cardID(1), 0, "Gluttonous Hellkite", 3, 3, func(c *protocol.CardView) {
		c.ManaCost = "{X}{X}{B}{R}{G}"
		c.Abilities = []string{"flying", "trample"}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
			Label:   "each player sacrifices X creatures; this creature enters with two +1/+1 counters on it for each creature sacrificed this way",
			Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}, EachPlayerSacrificesX: "creature", CountersPerSacrificed: 2}}}
	})
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	if teams {
		seats = teamSeats(30, 30)
	}
	seats[0].Hand.Cards = []protocol.CardView{hk}
	return newView(seats, withBattlefield(append(manaLandsAnyColour(2*hi+3), board...)...), withTurn(9, 0, "precombat_main"))
}

func hellkiteCast(t *testing.T, x, hi int) legal.Move {
	t.Helper()
	lo, id := 0, cardID(1)
	m := stampedCast(t, id, fmt.Sprintf("X=%d", x), fmt.Sprintf("{%d}{B}{R}{G}", 2*x))
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x})
	m.Value = &legal.MoveValue{Kind: legal.ValueX, Min: &lo, Max: &hi}
	return m
}

func hellkiteValue(t *testing.T, on bool, v protocol.GameView, x int) float64 {
	t.Helper()
	return valueOf(t, heuristic.NewWithConfig(castEdictXCfg(on)), v, 1, passMove(0), hellkiteCast(t, x, 2))
}

// hellkitePick is the X the bot casts at, out of the largest and those it
// names itself, or "Pass priority".
func hellkitePick(t *testing.T, cfg heuristic.Config, v protocol.GameView, hi int) (string, []int) {
	t.Helper()
	xs := []int{hi}
	for _, x := range heuristic.NewWithConfig(cfg).XOffer(input(0, v))(uuid.MustParse(cardID(1)), 0, hi) {
		if x != hi {
			xs = append(xs, x)
		}
	}
	moves := []legal.Move{passMove(0)}
	for _, x := range xs {
		moves = append(moves, hellkiteCast(t, x, hi))
	}
	in := input(0, v, moves...)
	slices.Sort(xs)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)), xs
}

func TestPriceCastEdictXSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().PriceCastEdictX || heuristic.BaselineConfig().PriceCastEdictX {
		t.Error("want PriceCastEdictX on in DefaultConfig and off in BaselineConfig")
	}
}

// judged110 seed 11000301, round 4: X=2 takes two of the other team's
// creatures, one a commander, and two of the teammate's, for an 11/11.
func TestTheHellkiteIsCastWhereTheOpponentsLoseAsMuch(t *testing.T) {
	v := hellkiteView(true, 2,
		creature(cardID(10), 1, "Mate's Goblin", 1, 1), creature(cardID(11), 1, "Mate's Bear", 2, 2),
		creature(cardID(12), 2, "Sunfrill Imitator", 3, 3), creature(cardID(13), 2, "Omo, Queen of Vesuva", 1, 5))
	if got, _ := hellkitePick(t, castEdictXCfg(true), v, 2); got != "X=2" {
		t.Errorf("chose %q, want X=2", got)
	}
	on, off := hellkiteValue(t, true, v, 2), hellkiteValue(t, false, v, 2)
	if on <= off+3 {
		t.Errorf("X=2 scored %.2f, and %.2f with the switch off: want the creatures and the counters priced", on, off)
	}
}

// With creatures on its own side alone the bot announces the X that takes
// none of them.
func TestTheHellkiteTakesNothingWhenOnlyItsTeamWouldLose(t *testing.T) {
	big := creature(cardID(10), 1, "Mate's Commander", 7, 7, func(c *protocol.CardView) { c.IsCommander = true })
	wurm := creature(cardID(11), 1, "Mate's Wurm", 6, 6)
	for name, board := range map[string][]protocol.CardView{
		"the teammate's":     {big, wurm},
		"the bot's":          {creature(cardID(12), 0, "Own Wurm", 7, 7), creature(cardID(13), 0, "Own Dragon", 6, 6)},
		"both of the team's": {big, wurm, creature(cardID(12), 0, "Own Wurm", 7, 7)},
	} {
		t.Run(name, func(t *testing.T) {
			v := hellkiteView(true, 2, board...)
			if got, xs := hellkitePick(t, castEdictXCfg(true), v, 2); got != "X=0" || !slices.Equal(xs, []int{0, 2}) {
				t.Errorf("chose %q out of %v, want X=0 of 0 and 2", got, xs)
			}
			if got, xs := hellkitePick(t, castEdictXCfg(false), v, 2); got != "X=2" || !slices.Equal(xs, []int{2}) {
				t.Errorf("switch off chose %q out of %v, want X=2: the test no longer shows the difference", got, xs)
			}
		})
	}
}

// The X follows the board: as many as the opponents' creatures are worth
// taking, no more than takes something.
func TestTheHellkitesXFollowsTheBoard(t *testing.T) {
	theirs := []protocol.CardView{creature(cardID(20), 1, "A", 4, 4), creature(cardID(21), 1, "B", 5, 5), creature(cardID(22), 2, "C", 4, 4)}
	mine := []protocol.CardView{
		creature(cardID(23), 0, "Token", 1, 1, func(c *protocol.CardView) { c.IsToken = true }),
		creature(cardID(24), 0, "Own Commander", 8, 8, func(c *protocol.CardView) { c.IsCommander = true }),
	}
	on := castEdictXCfg(true)
	for _, tc := range []struct {
		name  string
		board []protocol.CardView
		want  string
	}{
		{"nothing on the board", nil, "X=0"},
		{"two of an opponent's, none of its own", theirs, "X=2"},
		{"one opponent's creature", theirs[:1], "X=1"},
		{"a token to give up, then its commander", append(slices.Clone(mine), theirs[0], theirs[2]), "X=1"},
	} {
		if got, _ := hellkitePick(t, on, hellkiteView(false, 4, tc.board...), 4); got != tc.want {
			t.Errorf("%s: chose %q, want %s", tc.name, got, tc.want)
		}
	}
}

// Each X takes min(X, creatures) of each player's: another creature that no
// X reaches changes nothing, and one that goes adds two counters.
func TestTheHellkiteCountsWhatEachPlayerHas(t *testing.T) {
	bear := creature(cardID(20), 1, "Bear", 2, 2)
	one := hellkiteView(false, 2, bear)
	if a, b := hellkiteValue(t, true, one, 1), hellkiteValue(t, true, one, 2); a <= b || a > b+0.1 {
		t.Errorf("a lone creature: X=1 scored %.2f and X=2 %.2f, want the same but for the tie-break", a, b)
	}
	giant := creature(cardID(21), 1, "Giant", 9, 9)
	if a, b := hellkiteValue(t, true, hellkiteView(false, 2, bear, giant), 1), hellkiteValue(t, true, one, 1); a > b+0.5 {
		t.Errorf("X=1 scored %.2f with a Giant behind the Bear and %.2f without, want the opponent to keep the Giant", a, b)
	}
}

// Without the row's declaration, at X=0 and with the switch off the cast is
// the bare body.
func TestCastEdictXLeavesOtherCastsAlone(t *testing.T) {
	bear := creature(cardID(20), 1, "Bear", 2, 2)
	v := hellkiteView(false, 2, bear)
	if on, off := hellkiteValue(t, true, v, 0), hellkiteValue(t, false, v, 0); on != off {
		t.Errorf("X=0 scored %.2f with the switch and %.2f without", on, off)
	}
	if a, b := hellkiteValue(t, false, v, 1), hellkiteValue(t, false, v, 2); a != b {
		t.Errorf("switch off: X=1 scored %.2f and X=2 %.2f, want one price", a, b)
	}
	plain := hellkiteView(false, 2, bear)
	plain.Seats[0].Hand.Cards[0].AbilityRows[0].Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	if on, off := hellkiteValue(t, true, plain, 2), hellkiteValue(t, false, plain, 2); on != off {
		t.Errorf("an undeclared row scored %.2f with the switch and %.2f without", on, off)
	}
}
