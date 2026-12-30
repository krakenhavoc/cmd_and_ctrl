package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_spells_test.go is #9479's Config.PriceTapSpells: Pressure Point, "Tap
// target creature. Draw a card.", is worth the attack or the block it stops.

const tapSpellID = 90

// tapSpell is an instant for {1}{W} that only taps one target, and draws.
func tapSpell(draws int, targets ...string) protocol.CardView {
	return protocol.CardView{InstanceID: cardID(tapSpellID), Name: "Pressure Point", TypeLine: "Instant", ManaCost: "{1}{W}",
		KnownByYou: true, Owner: seatID(0).String(),
		LegalTargets: &protocol.LegalTargetsView{Cards: targets, Min: 1, Max: 1},
		Purpose: &protocol.PurposeView{Draws: draws, Answers: &[]string{"restrict"},
			Targets: &[]protocol.TargetPurposeView{{Taps: "tap"}}}}
}

// tapSpellInput offers a pass, then the spell at each of targets.
func tapSpellInput(t *testing.T, active int, step string, draws int, seats []protocol.PlayerView, board []protocol.CardView, targets ...string) aiseat.Input {
	t.Helper()
	sp := tapSpell(draws, targets...)
	seats[0].Hand.Cards, seats[0].Hand.Count = []protocol.CardView{sp}, 1
	v := newView(seats, withBattlefield(append([]protocol.CardView{land(cardID(70), 0), land(cardID(71), 0)}, board...)...), withTurn(8, active, step))
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0)}
	for _, id := range targets {
		moves = append(moves, castMove(t, 0, sp.InstanceID, "tap "+id, cardTarget(id)))
	}
	return input(0, v, moves...)
}

func tapSpellPolicies() (on, off *heuristic.Policy) {
	return withConfig(func(c *heuristic.Config) { c.PriceTapSpells = true }), heuristic.New()
}

func moveValue(t *testing.T, p *heuristic.Policy, in aiseat.Input, i int) float64 {
	t.Helper()
	for _, r := range p.Rank(context.Background(), in) {
		if r.Index == i {
			return r.Value
		}
	}
	t.Fatalf("move %d is not ranked", i)
	return 0
}

func duelAt(life int) []protocol.PlayerView {
	return []protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1)}
}

// The issue's three positions. A giant already tapped is offered beside the
// one the tap stops: the removal price took the bigger, tapped one.
func TestATapSpellIsWorthWhatTheTapStops(t *testing.T) {
	on, off := tapSpellPolicies()
	giant := creature(cardID(10), 1, "Hill Giant", 5, 5)
	done := creature(cardID(11), 1, "Tapped Giant", 9, 9, tapped())
	mine := creature(cardID(1), 0, "Bear", 4, 4)
	for _, tc := range []struct {
		name          string
		active        int
		step          string
		draws         int
		board         []protocol.CardView
		targets       []string
		want, wantOff int
	}{
		{"the attacker before attacks", 1, "begin_combat", 1, []protocol.CardView{giant, done}, []string{cardID(11), cardID(10)}, 2, 1},
		// #9479: off, a tap that draws nothing is no longer cast at the tapped one
		// (wasted_targets.go).
		{"the attacker before attacks, without the draw", 1, "begin_combat", 0, []protocol.CardView{giant, done}, []string{cardID(11), cardID(10)}, 2, 2},
		{"the same creature already tapped", 1, "begin_combat", 1, []protocol.CardView{done}, []string{cardID(11)}, 0, 1},
		{"the blocker before its own attack", 0, "precombat_main", 1, []protocol.CardView{mine, giant, done}, []string{cardID(11), cardID(10)}, 2, 1},
	} {
		in := tapSpellInput(t, tc.active, tc.step, tc.draws, duelAt(8), tc.board, tc.targets...)
		if got := decide(t, on, in).Index; got != tc.want {
			t.Errorf("%s: chose move %d, want %d", tc.name, got, tc.want)
		}
		if got := decide(t, off, in).Index; got != tc.wantOff {
			t.Errorf("%s: with the switch off chose move %d, want %d", tc.name, got, tc.wantOff)
		}
	}
}

// What the tap stops counts the bot's life.
func TestATapSpellCountsTheBotsLife(t *testing.T) {
	on, off := tapSpellPolicies()
	giant := creature(cardID(10), 1, "Hill Giant", 5, 5)
	at := func(p *heuristic.Policy, life int) float64 {
		return moveValue(t, p, tapSpellInput(t, 1, "begin_combat", 0, duelAt(life), []protocol.CardView{giant}, cardID(10)), 1)
	}
	if low, high := at(on, 8), at(on, 40); low <= high+1 {
		t.Errorf("the tap is worth %.2f at 8 life and %.2f at 40; want well more at 8", low, high)
	}
	if low, high := at(off, 8), at(off, 40); low != high {
		t.Errorf("with the switch off it is worth %.2f at 8 life and %.2f at 40; want the same", low, high)
	}
}

// Taps that stop nothing leave only the draw, which pays for the card.
func TestATapSpellThatStopsNothingIsHeld(t *testing.T) {
	on, off := tapSpellPolicies()
	id := cardID(10)
	four := []protocol.PlayerView{newSeat(0, withLife(8)), newSeat(1), newSeat(2), newSeat(3)}
	for _, tc := range []struct {
		name   string
		active int
		step   string
		seats  []protocol.PlayerView
		c      protocol.CardView
		mine   []protocol.CardView
	}{
		{"defender", 1, "begin_combat", duelAt(8), creature(id, 1, "Wall", 5, 5, keywords("defender")), nil},
		{"just cast", 1, "begin_combat", duelAt(8), creature(id, 1, "Giant", 5, 5, sick()), nil},
		{"attacking already", 1, "declare_attackers", duelAt(8), creature(id, 1, "Giant", 5, 5, tapped(), attacking(0)), nil},
		{"attacking with vigilance", 1, "declare_attackers", duelAt(8), creature(id, 1, "Giant", 5, 5, keywords("vigilance"), attacking(0)), nil},
		{"a third player's turn", 2, "begin_combat", four, creature(id, 1, "Giant", 5, 5), nil},
		{"its own turn, at a creature that can't block", 0, "precombat_main", duelAt(8), creature(id, 1, "Giant", 5, 5, restricted("cant_block")), []protocol.CardView{creature(cardID(1), 0, "Bear", 4, 4)}},
		{"its own turn after combat", 0, "postcombat_main", duelAt(8), creature(id, 1, "Giant", 5, 5), nil},
		{"its own turn with nothing to attack with", 0, "precombat_main", duelAt(8), creature(id, 1, "Giant", 5, 5), nil},
	} {
		in := tapSpellInput(t, tc.active, tc.step, 1, tc.seats, append([]protocol.CardView{tc.c}, tc.mine...), id)
		if v := moveValue(t, on, in, 1); v > 0.01 {
			t.Errorf("%s: the tap is worth %.2f, want nothing", tc.name, v)
		}
		if v := moveValue(t, off, in, 1); v < 1 {
			t.Errorf("%s: with the switch off the tap is worth %.2f, want the removal price", tc.name, v)
		}
	}
	// A vigilant creature can be stopped before it attacks, and a hasty one
	// just cast.
	for _, c := range []protocol.CardView{creature(id, 1, "Giant", 5, 5, keywords("vigilance")), creature(id, 1, "Giant", 5, 5, sick(), keywords("haste"))} {
		if v := moveValue(t, on, tapSpellInput(t, 1, "begin_combat", 1, duelAt(8), []protocol.CardView{c}, id), 1); v < 1 {
			t.Errorf("%v: the tap before attacks is worth %.2f, want more", c.Abilities, v)
		}
	}
}

// The draw is counted once: with it the cast is worth one card more.
func TestATapSpellsDrawCountsOnce(t *testing.T) {
	on, _ := tapSpellPolicies()
	giant := creature(cardID(10), 1, "Hill Giant", 5, 5)
	at := func(draws int) float64 {
		return moveValue(t, on, tapSpellInput(t, 1, "begin_combat", draws, duelAt(8), []protocol.CardView{giant}, cardID(10)), 1)
	}
	if got, want := at(1)-at(0), heuristic.DefaultConfig().Weights.Hand; got < want-0.01 || got > want+0.01 {
		t.Errorf("the draw adds %.2f, want %.2f", got, want)
	}
}

// The bot's own creature, and its teammate's, are not worth tapping before
// the team attacks.
func TestATapSpellSparesTheBotsTeam(t *testing.T) {
	on, off := tapSpellPolicies()
	mine := creature(cardID(1), 0, "Bear", 4, 4)
	mates := creature(cardID(2), 1, "Ox", 4, 4)
	in := tapSpellInput(t, 0, "precombat_main", 1, duelAt(8), []protocol.CardView{mine}, cardID(1))
	if v := moveValue(t, on, in, 1); v >= 0 {
		t.Errorf("tapping its own attacker is worth %.2f, want a cost", v)
	}
	in = tapSpellInput(t, 0, "precombat_main", 1, twoTeams(), []protocol.CardView{mates}, cardID(2))
	if v := moveValue(t, on, in, 1); v >= 0 {
		t.Errorf("tapping its teammate's attacker is worth %.2f, want a cost", v)
	}
	if v := moveValue(t, off, in, 1); v <= 0 {
		t.Errorf("with the switch off it is worth %.2f, want a gain", v)
	}
}

func twoTeams() []protocol.PlayerView {
	seats := []protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(20)), newSeat(2, withLife(20)), newSeat(3, withLife(20))}
	for i := range seats {
		seats[i].Team, seats[i].IsBot = i/2+1, true
	}
	return seats
}

// At a Two-Headed Giant table both opponents attack on the active one's turn,
// and the teammate's attack is the team's.
func TestATapSpellReadsTheTeamsAttacks(t *testing.T) {
	on, _ := tapSpellPolicies()
	giant := creature(cardID(10), 3, "Hill Giant", 5, 5)
	in := tapSpellInput(t, 2, "begin_combat", 1, twoTeams(), []protocol.CardView{giant}, cardID(10))
	if v := moveValue(t, on, in, 1); v < 1 {
		t.Errorf("the active player's teammate's attacker: %.2f, want a gain", v)
	}
	ox := creature(cardID(2), 1, "Ox", 4, 4)
	seats := twoTeams()
	in = tapSpellInput(t, 0, "precombat_main", 1, seats, []protocol.CardView{ox, giant}, cardID(10))
	if v := moveValue(t, on, in, 1); v < 1 {
		t.Errorf("the blocker in front of a bot teammate's attacker: %.2f, want a gain", v)
	}
	// A person may hold back.
	seats[1].IsBot = false
	in = tapSpellInput(t, 0, "precombat_main", 1, seats, []protocol.CardView{ox, giant}, cardID(10))
	if v := moveValue(t, on, in, 1); v > 0.01 {
		t.Errorf("the blocker in front of a person's creature: %.2f, want nothing", v)
	}
}

// One tap of a creature is enough.
func TestASecondTapOfTheSameCreatureStopsNothing(t *testing.T) {
	on, _ := tapSpellPolicies()
	giant := creature(cardID(10), 1, "Hill Giant", 5, 5)
	in := tapSpellInput(t, 1, "begin_combat", 1, duelAt(8), []protocol.CardView{giant}, cardID(10))
	first := tapSpell(1, cardID(10))
	first.InstanceID, first.Controller = cardID(91), seatID(0).String()
	in.View.Stack.Cards = []protocol.CardView{first}
	in.View.StackItems = []protocol.StackItemView{{ID: cardID(91), Kind: "spell", Controller: seatID(0).String(), SourceCardID: cardID(91),
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(10)}}}}
	if v := moveValue(t, on, in, 1); v > 0.01 {
		t.Errorf("a second tap of the giant is worth %.2f, want nothing", v)
	}
}

// Measured, it lost head to head.
func TestPriceTapSpellsIsOffByDefault(t *testing.T) {
	if heuristic.DefaultConfig().PriceTapSpells || heuristic.BaselineConfig().PriceTapSpells {
		t.Error("PriceTapSpells is on by default; the measurement page says why it is off")
	}
}
