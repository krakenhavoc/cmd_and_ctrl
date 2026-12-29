package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_ally_face_test.go pins Config.StarSparesAllyFace (#9869,
// star_ally_face.go): at a Star table the bot pays no finishing premium
// for damage at an ally of convenience's face and plans no ping kill at
// one. starSeats: seat s's enemies are s+2 and s+3, so the bot on seat 1
// has enemies 3 and 4 and allies 0 and 2.

func starFacePolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.StarSparesAllyFace = on
	return heuristic.NewWithConfig(c)
}

// starBurnInput is seed 12500100 turn 8: the bot on seat 1 holds
// Lightning Strike, its ally on seat 0 is on allyLife, its enemies on
// seats 3 and 4 are on 22 and 18.
func starBurnInput(t *testing.T, allyLife int, out ...int) aiseat.Input {
	t.Helper()
	strike := spell(cardID(20), 1, "Lightning Strike", "{1}{R}")
	strike.TargetMode = "any"
	dmg := []protocol.TargetPurposeView{{Slot: 0, Damage: 3}}
	strike.Purpose = &protocol.PurposeView{Targets: &dmg}
	seats := starSeats()
	seats[0].Life, seats[1].Life, seats[2].Life, seats[3].Life, seats[4].Life = allyLife, 12, 29, 22, 18
	for _, i := range out {
		seats[i].Eliminated = true
	}
	seats[1].Hand.Cards = []protocol.CardView{strike}
	v := newView(seats, withBattlefield(land(cardID(100), 1), land(cardID(101), 1)), withTurn(8, 1, "precombat_main"))
	v.Turn.PriorityHolder = 1
	moves := []legal.Move{passMove(1)}
	for s := range 5 {
		if s != 1 {
			moves = append(moves, castMove(t, 1, strike.InstanceID, "Strike Seat"+string(rune('0'+s)), playerTarget(s)))
		}
	}
	return input(1, v, moves...)
}

// #9869: the Strike doesn't go at the ally on 6. Without the switch it
// does: the danger premium outweighs the ally's half weight.
func TestStarBurnSparesAnAllyOfConvenience(t *testing.T) {
	in := starBurnInput(t, 6)
	if got := chose(t, in, decide(t, starFacePolicy(true), in)); got == "Strike Seat0" || got == "Strike Seat2" {
		t.Errorf("chose %q, want no Strike at an ally of convenience", got)
	}
	if got := chose(t, in, decide(t, starFacePolicy(false), in)); got != "Strike Seat0" {
		t.Errorf("switch off chose %q, want the ally on 6; the test no longer shows the difference", got)
	}
	// An ally in the Strike's reach is the lethal search's pick, which
	// #9459 (Config.StarSparesAllies) covers, not this switch.
}

// A racing ally keeps the premium: with seat 3 (one of seat 0's own
// enemies) out, seat 0 on 6 is a departure from winning, and the Strike
// goes at it.
func TestStarBurnStillAimsAtARacingAlly(t *testing.T) {
	in := starBurnInput(t, 6, 3)
	if got := chose(t, in, decide(t, starFacePolicy(true), in)); got != "Strike Seat0" {
		t.Errorf("chose %q, want the racing ally on 6", got)
	}
}

// #9869: seed 12500100 turn 9. A Ballista with two counters, the ally on
// seat 0 at 2: no ping kill. Without the switch the bot pings it out. An
// enemy in reach is still pinged out.
func TestStarPingKillSparesAnAllyOfConvenience(t *testing.T) {
	b := ballista(cardID(1), 2)
	b.Owner, b.Controller = seatID(1).String(), seatID(1).String()
	seats := starSeats()
	seats[0].Life, seats[1].Life, seats[2].Life, seats[3].Life, seats[4].Life = 2, 18, 26, 22, 12
	v := newView(seats, withBattlefield(b), withTurn(9, 1, "end"))
	moves := []legal.Move{passMove(1)}
	for s := range 5 {
		if s != 1 {
			m := pingMove(t, cardID(1), 1, s, "Walking Ballista: ping Seat"+string(rune('0'+s)))
			m.Player = seatID(1)
			moves = append(moves, m)
		}
	}
	in := input(1, v, moves...)
	if d := decide(t, starFacePolicy(true), in); strings.Contains(d.Reason, "ping kill") {
		t.Errorf("chose %q (%s), want no ping kill at an ally of convenience", chose(t, in, d), d.Reason)
	}
	if d := decide(t, starFacePolicy(false), in); !strings.Contains(d.Reason, "ping kill") || chose(t, in, d) != "Walking Ballista: ping Seat0" {
		t.Errorf("switch off chose %q (%s), want the ping kill at seat 0; the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
	in.View.Seats[4].Life = 2
	if d := decide(t, starFacePolicy(true), in); chose(t, in, d) != "Walking Ballista: ping Seat4" {
		t.Errorf("enemy on 2: chose %q (%s), want the ping kill at the enemy", chose(t, in, d), d.Reason)
	}
}
