package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_test.go pins Config.StarAware (ADR 0252 §6, #8524, star.go): at a
// Star table the bot's enemies are the two players not beside it, fixed
// by the seats, and its allies count for less.

func starPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.StarAware = on
	return heuristic.NewWithConfig(c)
}

// starSeats is a Star table: seat s's enemies are s+2 and s+3 (mod 5).
func starSeats() []protocol.PlayerView {
	var seats []protocol.PlayerView
	for i := range 5 {
		s := newSeat(i)
		s.StarEnemies = []string{seatID((i + 2) % 5).String(), seatID((i + 3) % 5).String()}
		s.Hand.Count = 4
		seats = append(seats, s)
	}
	return seats
}

// starAttackBoard: the bot on seat 0 has a 3/3. Its ally on seat 1 has
// the table's biggest board, all tapped, so it leads the free-for-all
// threat ranking; its enemy on seat 2 has a smaller one.
func starAttackBoard() []protocol.CardView {
	bear := creature(cardID(1), 0, "Bear", 3, 3)
	var board []protocol.CardView
	board = append(board, bear)
	for k, p := range []int{6, 6, 5} {
		c := creature(cardID(10+k), 1, "Ally Brute", p, p)
		c.Tapped = true
		board = append(board, c)
	}
	e := creature(cardID(20), 2, "Enemy Cub", 2, 2)
	e.Tapped = true
	board = append(board, e)
	return board
}

func starAttackInput(t *testing.T, seats []protocol.PlayerView) (string, []legal.Move) {
	t.Helper()
	moves := []legal.Move{passMove(0)}
	for s := 1; s < 5; s++ {
		moves = append(moves, attackMove(t, 0, cardID(1), s))
	}
	v := newView(seats, withBattlefield(starAttackBoard()...), withTurn(9, 0, "declare_attackers"))
	in := input(0, v, moves...)
	dOn := decide(t, starPolicy(true), in)
	t.Logf("on: %s", dOn.Reason)
	on := chose(t, in, dOn)
	off := chose(t, in, decide(t, starPolicy(false), in))
	return on + "|" + off, moves
}

// ADR 0252 §6: the bot attacks an enemy, not the ally who leads the
// table. Without the switch it goes for the leader.
func TestStarBotAttacksAnEnemyNotTheLeadingAlly(t *testing.T) {
	got, _ := starAttackInput(t, starSeats())
	on, off, _ := strings.Cut(got, "|")
	if !strings.Contains(on, "Seat2") && !strings.Contains(on, "Seat3") {
		t.Errorf("StarAware chose %q, want an attack at an enemy (seat 2 or 3)", on)
	}
	if !strings.Contains(off, "Seat1") {
		t.Errorf("switch off chose %q, want the leading ally; the test no longer shows the difference", off)
	}
}

// ADR 0252 §6: enemies weigh StarEnemyWeight and allies StarAllyWeight
// in ScoreEval; an ally whose own first enemy is out weighs
// StarRacingAllyWeight.
func TestStarWeights(t *testing.T) {
	w := heuristic.DefaultWeights()
	evals := func(foe *heuristic.SeatEval) map[string]*heuristic.SeatEval {
		return map[string]*heuristic.SeatEval{"me": {ID: "me", Strength: 10}, "foe": foe}
	}
	plain := w.ScoreEval(evals(&heuristic.SeatEval{ID: "foe", Strength: 10}), "me")
	enemy := w.ScoreEval(evals(&heuristic.SeatEval{ID: "foe", Strength: 10, StarWeight: heuristic.StarEnemyWeight}), "me")
	ally := w.ScoreEval(evals(&heuristic.SeatEval{ID: "foe", Strength: 10, StarWeight: heuristic.StarAllyWeight}), "me")
	if !(enemy < plain && plain < ally) {
		t.Errorf("scores enemy %.2f, plain %.2f, ally %.2f: want an enemy's strength to weigh most and an ally's least", enemy, plain, ally)
	}
	if !(heuristic.StarAllyWeight < heuristic.StarRacingAllyWeight && heuristic.StarRacingAllyWeight < heuristic.StarEnemyWeight) {
		t.Error("a racing ally should weigh between an ally and an enemy")
	}
}

// ADR 0252 §6: once the ally on seat 1 has one of its own enemies (3,
// 4) out, it is a departure from winning; with its board the bot turns
// on it. Seat 3 is out, so the bot's remaining enemy is seat 2. It runs
// on DefaultConfig, where StarAllyChipAttacks is on, so it also pins that
// the switch leaves an attack at a racing ally alone (#10183).
func TestStarBotChecksARacingAlly(t *testing.T) {
	seats := starSeats()
	seats[3].Eliminated = true
	got, _ := starAttackInput(t, seats)
	on, _, _ := strings.Cut(got, "|")
	if !strings.Contains(on, "Seat1") {
		t.Errorf("StarAware chose %q, want the racing ally on seat 1 (its board outweighs the enemy's at 1.5 against 2)", on)
	}
}

// starKingmakerInput: Star seed 26300000's round 6 (star_kingmaker.go). Seat
// 2 is out, so seat 4 (enemies 1 and 2) wins the moment seat 1 leaves. The
// bot on seat 0 (enemies 2 and 3) has three 6/6s and seat 1 is on 12 with
// nothing to block: an all-in kill at an ally that hands seat 4 the game.
// Seat 3, the bot's last enemy, is on 40 with one tapped creature.
func starKingmakerInput(t *testing.T, on bool) string {
	t.Helper()
	seats := starSeats()
	seats[2].Eliminated = true
	seats[2].Life = 0
	seats[1].Life = 12
	board := []protocol.CardView{}
	for k := range 3 {
		board = append(board, creature(cardID(1+k), 0, "Beast", 6, 6))
	}
	e := creature(cardID(20), 3, "Enemy Cub", 2, 2)
	e.Tapped = true
	board = append(board, e)
	moves := []legal.Move{passMove(0)}
	for k := range 3 {
		for _, s := range []int{1, 3, 4} {
			moves = append(moves, attackMove(t, 0, cardID(1+k), s))
		}
	}
	v := newView(seats, withBattlefield(board...), withTurn(11, 0, "declare_attackers"))
	in := input(0, v, moves...)
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.StarKingmakerSeat = on
	// Seat 1 is also an ally of convenience: off is every switch that
	// spares one off (StarAllyChipAttacks too, #10183).
	c.StarSparesAllies = on
	c.StarAllyChipAttacks = on
	d := decide(t, heuristic.NewWithConfig(c), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return chose(t, in, d)
}

// star_kingmaker.go: the bot doesn't kill the ally whose departure wins
// seat 4 the game. Without the switch it goes all in at it.
func TestStarBotDoesNotKillTheSeatThatHandsAnotherTheWin(t *testing.T) {
	on, off := starKingmakerInput(t, true), starKingmakerInput(t, false)
	if strings.Contains(on, "Seat1") {
		t.Errorf("StarKingmakerSeat chose %q, want no attack at seat 1 (its departure wins seat 4 the game)", on)
	}
	if !strings.Contains(off, "Seat1") {
		t.Errorf("switch off chose %q, want the all-in at seat 1; the test no longer shows the difference", off)
	}
}

// star_kingmaker.go: the bot's own last enemy is never kept alive, even
// when its departure also wins an ally the game (a shared win).
func TestStarKingmakerSharedWinIsTaken(t *testing.T) {
	seats := starSeats()
	// Seat 2 out: the bot's last enemy is seat 3, which is also seat 1's
	// last enemy once seat 4 is out.
	seats[2].Eliminated = true
	seats[4].Eliminated = true
	seats[3].Life = 12
	board := []protocol.CardView{}
	for k := range 3 {
		board = append(board, creature(cardID(1+k), 0, "Beast", 6, 6))
	}
	moves := []legal.Move{passMove(0)}
	for k := range 3 {
		for _, s := range []int{1, 3} {
			moves = append(moves, attackMove(t, 0, cardID(1+k), s))
		}
	}
	v := newView(seats, withBattlefield(board...), withTurn(11, 0, "declare_attackers"))
	in := input(0, v, moves...)
	got := chose(t, in, decide(t, starPolicy(true), in))
	if !strings.Contains(got, "Seat3") {
		t.Errorf("chose %q, want the kill at seat 3 (the bot wins with seat 1)", got)
	}
}

// star_kingmaker.go: the lethal-line search doesn't burn out the ally whose
// departure wins seat 4 the game (seat 2 out, seat 4's enemies 1 and 2).
// Kessig Flamebreather's ping and Lightning Strike make the 4 seat 1 has.
func TestStarLethalLineSkipsTheSeatThatHandsAnotherTheWin(t *testing.T) {
	flame := castPayer(cardID(1), "Kessig Flamebreather", "noncreature", 1)
	strike := lightningStrike(cardID(3))
	seats := starSeats()
	seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: seatID(0).String(), Count: 2, Cards: []protocol.CardView{flame, strike}}
	seats[2].Eliminated = true
	seats[2].Life = 0
	seats[1].Life = 4
	v := newView(seats, withBattlefield(mountains(6, 40)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1)),
		castMove(t, 0, cardID(1), "Cast Kessig Flamebreather"),
	}
	off := heuristic.DefaultConfig()
	off.StarKingmakerSeat = false
	off.StarSparesAllies = false
	if _, why := decideOn(t, heuristic.NewWithConfig(off), v, moves...); !strings.Contains(why, "lethal line") {
		t.Fatalf("switch off found no line (%s); the test no longer shows the difference", why)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") || i == 1 {
		t.Errorf("chose %q (%s), want no kill at seat 1", moves[i].Label, why)
	}
}

// star_kingmaker.go's starSpared: no race at an ally of convenience. Star
// seed 26300001 (round 5): the bot on seat 0 has 22 power against its ally
// on seat 1, at 30, with nothing to block, while its enemies on seats 2 and
// 3 each hold a 7/7 back. Killing seat 1 wins the bot nothing.
func TestStarBotPlansNoKillAtAnAllyOfConvenience(t *testing.T) {
	run := func(on bool) string {
		seats := starSeats()
		seats[1].Life = 30
		var board []protocol.CardView
		for k, pw := range []int{8, 7, 7} {
			board = append(board, creature(cardID(1+k), 0, "Beast", pw, pw))
		}
		board = append(board, creature(cardID(20), 2, "Wall", 7, 7), creature(cardID(21), 3, "Wall", 7, 7))
		moves := []legal.Move{passMove(0)}
		for k := range 3 {
			for _, s := range []int{1, 2, 3, 4} {
				moves = append(moves, attackMove(t, 0, cardID(1+k), s))
			}
		}
		v := newView(seats, withBattlefield(board...), withTurn(11, 0, "declare_attackers"))
		in := input(0, v, moves...)
		c := heuristic.DefaultConfig()
		c.HoldInstantRemoval = false
		c.StarSparesAllies = on
		// #10183: the chip-attack switch would hide the race as well.
		c.StarAllyChipAttacks = on
		d := decide(t, heuristic.NewWithConfig(c), in)
		t.Logf("on=%v: %s", on, d.Reason)
		return chose(t, in, d) + " | " + d.Reason
	}
	on, off := run(true), run(false)
	if strings.Contains(on, "Seat1") {
		t.Errorf("StarSparesAllies chose %q, want no kill plan at the ally on seat 1", on)
	}
	if !strings.Contains(off, "Seat1") || !(strings.Contains(off, "race") || strings.Contains(off, "attrition")) {
		t.Errorf("switch off chose %q, want the race at seat 1; the test no longer shows the difference", off)
	}
}
