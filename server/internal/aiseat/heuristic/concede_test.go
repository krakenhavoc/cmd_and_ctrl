package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hopelessAt builds the S31 concede-path fixture: the bot at 1 life
// with an empty hand and an empty board, and an opponent with a
// creature that will finish it.
func hopelessAt(turn int, opts ...seatOpt) aiseat.Input {
	me := append([]seatOpt{withLife(1), withHandCount(0)}, opts...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, me...), newSeat(1)},
		withBattlefield(creature(cardID(20), 1, "Killer", 4, 4)),
		withTurn(turn, 1, "upkeep"),
	)
	return input(0, v, passMove(0))
}

func TestConcedeOnlyAfterThreeHopelessTurns(t *testing.T) {
	p := heuristic.New()
	for turn := 1; turn <= 2; turn++ {
		if p.ShouldConcede(hopelessAt(turn)) {
			t.Fatalf("conceded on turn %d after %d hopeless turns; the bar is three", turn, turn)
		}
	}
	if !p.ShouldConcede(hopelessAt(3)) {
		t.Fatal("three consecutive hopeless turns must end in a concede")
	}
}

func TestConcedeCounterIsPerTurnNotPerDecision(t *testing.T) {
	p := heuristic.New()
	// Twenty decisions in one turn is one hopeless turn, not twenty.
	for i := 0; i < 20; i++ {
		if p.ShouldConcede(hopelessAt(1)) {
			t.Fatalf("conceded after %d decisions inside a single turn", i+1)
		}
	}
	if got := p.HopelessTurns(); got != 1 {
		t.Fatalf("HopelessTurns = %d after one turn, want 1", got)
	}
}

// The heuristic is tuned conservative on purpose (S31: "default
// conservative so humans get the finish"). Each of these is a
// position a bot must keep playing.
func TestConcedeIsConservative(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   func(turn int) aiseat.Input
	}{
		{
			name: "a card in hand is an upswing",
			in:   func(turn int) aiseat.Input { return hopelessAt(turn, withHandCount(1)) },
		},
		{
			name: "life above the floor",
			in:   func(turn int) aiseat.Input { return hopelessAt(turn, withLife(9)) },
		},
		{
			name: "a creature on the board",
			in: func(turn int) aiseat.Input {
				v := newView(
					[]protocol.PlayerView{newSeat(0, withLife(1), withHandCount(0)), newSeat(1)},
					withBattlefield(
						creature(cardID(10), 0, "Mine", 1, 1),
						creature(cardID(20), 1, "Killer", 4, 4),
					),
					withTurn(turn, 1, "upkeep"),
				)
				return input(0, v, passMove(0))
			},
		},
		{
			name: "nobody left who can finish it",
			in: func(turn int) aiseat.Input {
				v := newView(
					[]protocol.PlayerView{newSeat(0, withLife(1), withHandCount(0)), newSeat(1, withHandCount(0))},
					withTurn(turn, 1, "upkeep"),
				)
				return input(0, v, passMove(0))
			},
		},
		{
			name: "last seat standing",
			in: func(turn int) aiseat.Input {
				v := newView(
					[]protocol.PlayerView{newSeat(0, withLife(1), withHandCount(0)), newSeat(1, withEliminated())},
					withTurn(turn, 0, "upkeep"),
				)
				return input(0, v, passMove(0))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := heuristic.New()
			for turn := 1; turn <= 8; turn++ {
				if p.ShouldConcede(tc.in(turn)) {
					t.Fatalf("conceded on turn %d", turn)
				}
			}
		})
	}
}

// One turn of hope resets the count: a bot that drew an answer and
// then lost it again starts the clock over.
func TestConcedeCounterResetsOnAnyHope(t *testing.T) {
	p := heuristic.New()
	p.ShouldConcede(hopelessAt(1))
	p.ShouldConcede(hopelessAt(2))
	if p.ShouldConcede(hopelessAt(3, withHandCount(2))) {
		t.Fatal("conceded on the turn it drew into a hand")
	}
	if got := p.HopelessTurns(); got != 0 {
		t.Fatalf("HopelessTurns = %d, want the counter reset", got)
	}
	if p.ShouldConcede(hopelessAt(4)) || p.ShouldConcede(hopelessAt(5)) {
		t.Fatal("the count must restart from zero")
	}
	if !p.ShouldConcede(hopelessAt(6)) {
		t.Fatal("three fresh hopeless turns must end in a concede")
	}
}

func TestConcedeCanBeDisabled(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.Concede = false
	p := heuristic.NewWithConfig(cfg)
	for turn := 1; turn <= 10; turn++ {
		if p.ShouldConcede(hopelessAt(turn)) {
			t.Fatalf("conceded on turn %d with Concede disabled", turn)
		}
	}
}

// #9302 (Config.ConcedeReadsTurnStart): heads-up, every other turn is
// the bot's own, and the card it draws for that turn sits in its hand
// until it plays it. Judged at every decision, that card reset the count
// each time, so the bot never conceded heads-up. Each turn is judged once,
// at the bot's first decision in it.
func TestConcedeIsNotResetByTheCardDrawnForTheTurn(t *testing.T) {
	play := func(p *heuristic.Policy) bool {
		p.ShouldConcede(hopelessAt(1)) // the opponent's turn
		p.ShouldConcede(hopelessAt(2)) // the bot's upkeep, before its draw
		p.ShouldConcede(hopelessAt(2, withHandCount(1)))
		p.ShouldConcede(hopelessAt(2)) // the drawn land played
		return p.ShouldConcede(hopelessAt(3))
	}
	if !play(heuristic.New()) {
		t.Errorf("a land drawn and played mid-turn reset the count (HopelessTurns after turn 3: want 3)")
	}
	off := withConfig(func(c *heuristic.Config) { c.ConcedeReadsTurnStart = false })
	if play(off) {
		t.Error("with ConcedeReadsTurnStart off the drawn card resets the count: the test shows nothing")
	}
	if heuristic.BaselineConfig().ConcedeReadsTurnStart {
		t.Error("BaselineConfig must judge every decision, as before")
	}
}

func TestConcedeStillResetsWhenATurnStartsWithHope(t *testing.T) {
	p := heuristic.New()
	p.ShouldConcede(hopelessAt(1))
	p.ShouldConcede(hopelessAt(2))
	// Turn 3 starts with a creature drawn and cast last turn on the board.
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(1), withHandCount(0)), newSeat(1)},
		withBattlefield(creature(cardID(10), 0, "Mine", 1, 1), creature(cardID(20), 1, "Killer", 4, 4)),
		withTurn(3, 1, "upkeep"),
	)
	if p.ShouldConcede(input(0, v, passMove(0))) {
		t.Fatal("conceded with a creature on the board")
	}
	// It dies during turn 3: that turn was judged at its start, so the
	// count starts again from turn 4.
	if p.ShouldConcede(hopelessAt(3)) || p.ShouldConcede(hopelessAt(4)) || p.ShouldConcede(hopelessAt(5)) {
		t.Fatal("conceded before three fresh hopeless turns")
	}
	if !p.ShouldConcede(hopelessAt(6)) {
		t.Fatal("three fresh hopeless turns must end in a concede")
	}
}
