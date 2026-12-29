package rules_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_burn_test.go is #7533's rule: in a quiet window of another
// player's turn, plain burn instants stay in hand.

const burnID = "00000000-0000-0000-0000-0000000000b0"

func burnSeat(i int) string {
	if i == 0 {
		return seat.String()
	}
	return fmt.Sprintf("22222222-2222-2222-2222-22222222222%d", i)
}

func burnCard(damage int) protocol.CardView {
	return protocol.CardView{InstanceID: burnID, Name: "Lightning Bolt", Owner: seat.String(), Controller: seat.String(),
		TypeLine: "Instant", ManaCost: "{R}", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Damage: damage}}, Answers: &[]string{"remove"}}}
}

func burnCreature(n, controller, power, toughness int) protocol.CardView {
	return protocol.CardView{InstanceID: fmt.Sprintf("00000000-0000-0000-0000-0000000001%02d", n), Name: fmt.Sprintf("Creature %d", n),
		Owner: burnSeat(controller), Controller: burnSeat(controller), TypeLine: "Creature — Bear", Power: power, Toughness: toughness}
}

// burnWindow is seat 1's precombat main phase at a table of `seats`, the
// bot in seat 0 holding a three-damage instant and one creature on each
// side.
func burnWindow(seats int) protocol.GameView {
	next := 2 % seats
	v := protocol.GameView{ID: "g", Turn: protocol.TurnView{Seq: 9, Number: 9, ActiveSeat: 1, Step: "precombat_main", NextSeat: &next}}
	for i := 0; i < seats; i++ {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: burnSeat(i), Name: fmt.Sprintf("Bot%d", i), Life: 40, MaxHandSize: 7})
	}
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Count: 1, Cards: []protocol.CardView{burnCard(3)}}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: []protocol.CardView{burnCreature(0, 0, 2, 2), burnCreature(1, 1, 3, 3)}}
	return v
}

func burnCast(t *testing.T, kind, id string, extra map[string]any) legal.Move {
	t.Helper()
	params := map[string]any{"instance_id": burnID, "from_zone": "hand", "strict": true, "auto_tap": true,
		"targets": []map[string]any{{"kind": kind, "id": id}}}
	for k, v := range extra {
		params[k] = v
	}
	b, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	return legal.Move{Type: legal.TypeCastSpell, Kind: legal.KindCast, Player: seat, Label: "Cast Lightning Bolt at " + id,
		Params: b, Cost: &legal.MoveCost{Mana: "{R}"}, HasTargets: true}
}

// burnMoves is the pass, a floating mana move, and the burn at every
// seat and every permanent, as the enumerator offers it.
func burnMoves(t *testing.T, v protocol.GameView) []legal.Move {
	t.Helper()
	moves := []legal.Move{pass(), mv(legal.KindMana, "Tap Mountain for R")}
	for _, s := range v.Seats {
		moves = append(moves, burnCast(t, "player", s.ID, nil))
	}
	for _, c := range v.Battlefield.Cards {
		moves = append(moves, burnCast(t, "card", c.InstanceID, nil))
	}
	return moves
}

func burnInput(t *testing.T, v protocol.GameView) aiseat.Input {
	t.Helper()
	return aiseat.Input{Seat: seat, View: v, Moves: burnMoves(t, v)}
}

func heuristicPick(t *testing.T, in aiseat.Input) aiseat.Decision {
	t.Helper()
	d, err := heuristic.New().Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestHoldBurnPassesAQuietWindowOfAnotherPlayersTurn(t *testing.T) {
	for _, seats := range []int{2, 3, 4} {
		for _, step := range []string{"upkeep", "draw", "precombat_main", "begin_combat", "end_combat", "postcombat_main", "end"} {
			v := burnWindow(seats)
			v.Turn.Step = step
			in := burnInput(t, v)
			got := rules.Resolve(in)
			if step == "end" && seats == 2 {
				// The end step before the bot's own turn.
				if got.Absorbed() {
					t.Errorf("%d seats, %s: absorbed by %s, want an escalation", seats, step, got.Rule)
				}
				continue
			}
			if !got.Absorbed() || got.Rule != rules.RuleHoldBurn || got.Index != 0 {
				t.Errorf("%d seats, %s: got %+v, want a hold-burn pass", seats, step, got)
				continue
			}
			if d := heuristicPick(t, in); d.Index != got.Index {
				t.Errorf("%d seats, %s: the heuristic chose %q (%s)", seats, step, in.Moves[d.Index].Label, d.Reason)
			}
		}
	}
}

// The windows next to the rule. Each differs from burnWindow in one
// thing. `casts` marks those where the heuristic does spend the burn, so
// an absorbed window would be a wrong answer.
func TestHoldBurnEscalates(t *testing.T) {
	cases := []struct {
		name   string
		casts  bool
		seats  int
		change func(v *protocol.GameView)
		moves  func(t *testing.T, v protocol.GameView, m []legal.Move) []legal.Move
	}{
		{name: "the end step before the bot's turn", casts: true, change: func(v *protocol.GameView) {
			me := 0
			v.Turn.Step, v.Turn.NextSeat = "end", &me
		}},
		{name: "an end step whose next turn the view does not name", change: func(v *protocol.GameView) {
			v.Turn.Step, v.Turn.NextSeat = "end", nil
		}},
		{name: "marked damage makes the kill", casts: true, change: func(v *protocol.GameView) {
			v.Battlefield.Cards[1] = burnCreature(1, 1, 6, 5)
			v.Battlefield.Cards[1].DamageMarked = 3
		}},
		{name: "an opponent the burn kills", casts: true, change: func(v *protocol.GameView) { v.Seats[1].Life = 3 }},
		{name: "an opponent in danger", casts: true, change: func(v *protocol.GameView) { v.Seats[1].Life = 10 }},
		{name: "an opponent the burn leaves at the danger line", change: func(v *protocol.GameView) { v.Seats[1].Life = 13 }},
		{name: "more damage than the rule bounds", change: func(v *protocol.GameView) {
			v.Seats[0].Hand.Cards[0] = burnCard(rules.HoldBurnMaxDamage + 1)
		}},
		{name: "a creature attacks", change: func(v *protocol.GameView) {
			v.Battlefield.Cards[1].AttackingTarget = burnSeat(0)
		}},
		{name: "a declare-attackers step", change: func(v *protocol.GameView) { v.Turn.Step = "declare_attackers" }},
		{name: "the bot's own turn", change: func(v *protocol.GameView) { v.Turn.ActiveSeat = 0 }},
		{name: "something on the stack", change: func(v *protocol.GameView) {
			v.StackItems = []protocol.StackItemView{{ID: "i", Kind: "triggered", Controller: burnSeat(1)}}
		}},
		{name: "a choice is owed", change: func(v *protocol.GameView) {
			v.PendingChoices = []protocol.PendingChoiceView{{ID: "c"}}
		}},
		{name: "a permanent pays when a creature enters", change: func(v *protocol.GameView) {
			v.Battlefield.Cards[1].AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
				Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 1}}}}
		}},
		{name: "a creature whose drains took the bot's life last round", casts: true, change: func(v *protocol.GameView) {
			// #10034: Mirkwood Bats beside a Treasure engine, the bot on 2.
			v.Seats[0].Life = 2
			bats := v.Battlefield.Cards[1].InstanceID
			v.Log = []protocol.LogEvent{
				{Seq: 1, Kind: protocol.LogLife, Turn: 7, Seat: 0, CardID: bats, Amount: -1},
				{Seq: 2, Kind: protocol.LogLife, Turn: 9, Seat: 0, CardID: bats, Amount: -1},
			}
		}},
		{name: "a planeswalker to burn", change: func(v *protocol.GameView) {
			v.Battlefield.Cards[1].TypeLine = "Legendary Planeswalker — Chandra"
			v.Battlefield.Cards[1].Counters = map[string]int{"loyalty": 3}
		}},
		{name: "the bot's creature passes to an opponent", change: func(v *protocol.GameView) {
			v.Battlefield.Cards[0].Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
			// An opponent's Alexios: one the bot owns can't attack it
			// and waits like its own (#7840).
			v.Battlefield.Cards[0].Owner = v.Seats[1].ID
		}},
		{name: "the burn also draws", change: func(v *protocol.GameView) {
			v.Seats[0].Hand.Cards[0].Purpose.Draws = 1
		}},
		{name: "the burn also gains its target life", change: func(v *protocol.GameView) {
			(*v.Seats[0].Hand.Cards[0].Purpose.Targets)[0].LifeGain = 3
		}},
		{name: "the burn declares nothing", change: func(v *protocol.GameView) { v.Seats[0].Hand.Cards[0].Purpose = nil }},
		{name: "the burn has flashback", change: func(v *protocol.GameView) { v.Seats[0].Hand.Cards[0].FlashbackCost = "{R}" }},
		{name: "the burn is a sorcery", change: func(v *protocol.GameView) { v.Seats[0].Hand.Cards[0].TypeLine = "Sorcery" }},
		{name: "a game of more than 40 life", change: func(v *protocol.GameView) {
			v.Settings = &protocol.TableSettingsView{StartingLife: 60}
		}},
		{name: "another cast is on offer", moves: func(_ *testing.T, _ protocol.GameView, m []legal.Move) []legal.Move {
			return append(m, mv(legal.KindCast, "Cast Opt"))
		}},
		{name: "an activation is on offer", moves: func(_ *testing.T, _ protocol.GameView, m []legal.Move) []legal.Move {
			return append(m, mv(legal.KindActivate, "Crack the Clue"))
		}},
		{name: "the cast announces an X", moves: func(t *testing.T, v protocol.GameView, m []legal.Move) []legal.Move {
			return append(m, burnCast(t, "player", v.Seats[1].ID, map[string]any{"x_value": 4}))
		}},
		{name: "the cast is from the graveyard", moves: func(t *testing.T, v protocol.GameView, m []legal.Move) []legal.Move {
			return append(m, burnCast(t, "player", v.Seats[1].ID, map[string]any{"from_zone": "graveyard"}))
		}},
		{name: "the cast costs life", moves: func(_ *testing.T, _ protocol.GameView, m []legal.Move) []legal.Move {
			m[len(m)-1].Cost = &legal.MoveCost{Mana: "{R}", Life: 3}
			return m
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := burnWindow(4)
			if c.change != nil {
				c.change(&v)
			}
			in := burnInput(t, v)
			if c.moves != nil {
				in.Moves = c.moves(t, v, in.Moves)
			}
			if got := rules.Resolve(in); got.Absorbed() {
				t.Fatalf("got %+v, want an escalation", got)
			}
			if !c.casts {
				return
			}
			if d := heuristicPick(t, in); in.Moves[d.Index].Kind != legal.KindCast {
				t.Errorf("the heuristic chose %q (%s), want it to cast: the case no longer shows why the rule stops here", in.Moves[d.Index].Label, d.Reason)
			}
		})
	}
}

// The rule's boundary at an opponent's face, one point on each side.
func TestHoldBurnFaceBoundary(t *testing.T) {
	for _, c := range []struct {
		damage, life int
		want         bool
	}{
		{3, rules.HoldBurnSafeLife + 4, true},
		{3, rules.HoldBurnSafeLife + 3, false},
		{rules.HoldBurnMaxDamage, 40, true},
		{rules.HoldBurnMaxDamage + 1, 40, false},
	} {
		v := burnWindow(4)
		v.Seats[2].Life = c.life
		v.Seats[0].Hand.Cards[0] = burnCard(c.damage)
		if got := rules.Resolve(burnInput(t, v)); got.Absorbed() != c.want {
			t.Errorf("%d damage at %d life: absorbed %v, want %v", c.damage, c.life, got.Absorbed(), c.want)
		}
	}
}

// Over random boards, the rule never passes where the heuristic does not.
func TestHoldBurnAgreesWithTheHeuristicOnRandomBoards(t *testing.T) {
	rng := rand.New(rand.NewPCG(7533, 1))
	steps := []string{"upkeep", "draw", "precombat_main", "begin_combat", "end_combat", "postcombat_main", "end"}
	keywords := []string{"flying", "deathtouch", "lifelink", "hexproof", "indestructible", "haste", "ward"}
	kinds := []string{"triggered", "static", "activated"}
	absorbed := 0
	for i := 0; i < 3000; i++ {
		seats := 2 + rng.IntN(3)
		v := burnWindow(seats)
		v.Turn.ActiveSeat = 1 + rng.IntN(seats-1)
		next := (v.Turn.ActiveSeat + 1) % seats
		v.Turn.NextSeat, v.Turn.Step = &next, steps[rng.IntN(len(steps))]
		v.Seats[0].Hand.Cards[0] = burnCard(1 + rng.IntN(rules.HoldBurnMaxDamage+1))
		for s := range v.Seats {
			v.Seats[s].Life = 1 + rng.IntN(45)
			if s > 0 && rng.IntN(3) > 0 {
				v.Seats[s].Life = 14 + rng.IntN(30)
			}
			v.Seats[s].Library.Count = rng.IntN(80)
			if s > 0 {
				v.Seats[s].Hand.Count = rng.IntN(8)
			}
		}
		v.Battlefield.Cards = nil
		for n := rng.IntN(9); n > 0; n-- {
			c := burnCreature(n, rng.IntN(seats), rng.IntN(12), 1+rng.IntN(10))
			c.Tapped, c.SummoningSick = rng.IntN(3) == 0, rng.IntN(4) == 0
			c.IsToken, c.IsCommander = rng.IntN(5) == 0, rng.IntN(5) == 0
			if rng.IntN(2) == 0 {
				c.Abilities = []string{keywords[rng.IntN(len(keywords))]}
			}
			for r := rng.IntN(3); r > 0; r-- {
				c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: kinds[rng.IntN(len(kinds))]})
			}
			if rng.IntN(12) == 0 {
				c.DamageMarked = 1
			}
			v.Battlefield.Cards = append(v.Battlefield.Cards, c)
		}
		in := burnInput(t, v)
		got := rules.Resolve(in)
		if !got.Absorbed() {
			continue
		}
		absorbed++
		if d := heuristicPick(t, in); d.Index != got.Index {
			t.Fatalf("board %d (%d seats, %s): Layer A passed, the heuristic chose %q (%s)", i, seats, v.Turn.Step, in.Moves[d.Index].Label, d.Reason)
		}
	}
	if absorbed < 500 {
		t.Errorf("only %d of 3000 boards were absorbed: the sweep shows little", absorbed)
	}
	t.Logf("%d of 3000 boards absorbed", absorbed)
}

// NoHoldBurn turns the rule off, for a heuristic whose Config does not
// hold the burn.
func TestHoldBurnOffUnderNoHoldBurn(t *testing.T) {
	if v := rules.ResolveWith(burnInput(t, burnWindow(4)), rules.Options{NoHoldBurn: true}); v.Absorbed() {
		t.Errorf("got %+v, want an escalation", v)
	}
}

// #7840: an Alexios the bot owns can't attack it, so the burn waits for
// it as for any creature of the bot's, and the heuristic agrees.
func TestHoldBurnHoldsAtAnAlexiosTheBotOwns(t *testing.T) {
	v := burnWindow(4)
	v.Battlefield.Cards[0].Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	in := burnInput(t, v)
	got := rules.Resolve(in)
	if !got.Absorbed() || got.Rule != rules.RuleHoldBurn {
		t.Fatalf("got %+v, want a hold-burn pass", got)
	}
	if d := heuristicPick(t, in); d.Index != got.Index {
		t.Errorf("the heuristic chose %q (%s)", in.Moves[d.Index].Label, d.Reason)
	}
}
