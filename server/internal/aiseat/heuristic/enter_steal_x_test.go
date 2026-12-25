package heuristic_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_steal_x_test.go covers Config.StealAtCheapestX (#8259): the bot
// names the X values worth kicking Thieving Skydiver for, takes a permanent
// for the least X that takes it, and weighs a cheaper steal beside another
// spell against a dearer one alone.

func TestStealAtCheapestXSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().StealAtCheapestX || heuristic.BaselineConfig().StealAtCheapestX {
		t.Error("want StealAtCheapestX on in DefaultConfig and off in BaselineConfig")
	}
}

const stealXThief = 20

func oppArtifact(n int, cost string, abilities ...string) protocol.CardView {
	return protocol.CardView{InstanceID: cardID(n), Name: "Artifact " + cost, TypeLine: "Artifact", ManaCost: cost, Abilities: abilities,
		Owner: seatID(1).String(), Controller: seatID(1).String(), KnownByYou: true}
}

// oppGolem is an artifact with a body.
func oppGolem(n int, cost string, size int) protocol.CardView {
	c := creature(cardID(n), 1, "Golem "+cost, size, size)
	c.TypeLine, c.ManaCost = "Artifact Creature — Golem", cost
	return c
}

// stealXInput is the bot with `mana` lands, a kicker-{X} thief in hand and
// others beside it, offered the thief unkicked and at the X values the bot
// itself names (the largest first, as the enumerator does).
func stealXInput(t *testing.T, cfg heuristic.Config, mana int, others []protocol.CardView, theirs ...protocol.CardView) (aiseat.Input, []int) {
	t.Helper()
	id := cardID(stealXThief)
	thief := creature(id, 0, "Thieving Skydiver", 2, 1)
	thief.ManaCost = "{1}{U}"
	thief.Purpose = &protocol.PurposeView{Kicked: &protocol.PurposeView{EntersSteals: "artifact", EntersStealsUpToX: true}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(append([]protocol.CardView{thief}, others...)...)), newSeat(1)},
		withBattlefield(append(theirs, manaLandsAnyColour(mana)...)...), withTurn(5, 0, "precombat_main"))

	lo, hi := 1, mana-2
	xs := []int{hi}
	if offer := heuristic.NewWithConfig(cfg).XOffer(input(0, v)); offer != nil {
		for _, x := range offer(uuid.MustParse(id), lo, hi) {
			if x != hi {
				xs = append(xs, x)
			}
		}
	}
	moves := []legal.Move{passMove(0), stampedCast(t, id, "unkicked", "{1}{U}")}
	for _, x := range xs {
		m := stampedCast(t, id, fmt.Sprintf("X=%d", x), fmt.Sprintf("{%d}{U}", x+1))
		m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "optional_costs": []int{0}, "x_value": x})
		m.Value = &legal.MoveValue{Kind: legal.ValueX, Min: &lo, Max: &hi}
		moves = append(moves, m)
	}
	for _, c := range others {
		moves = append(moves, stampedCast(t, c.InstanceID, c.Name, c.ManaCost))
	}
	slices.Sort(xs)
	return input(0, v, moves...), xs
}

func stealXPick(t *testing.T, cfg heuristic.Config, in aiseat.Input) (string, []string) {
	t.Helper()
	d, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	var plan []string
	for _, m := range tr.Plan {
		plan = append(plan, m.Label)
	}
	return moveLabel(in, d), plan
}

func TestTheOfferedXIsEachOneThatTakesMore(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.StealAtCheapestX = false
	theirs := []protocol.CardView{oppArtifact(30, "{1}"), oppArtifact(31, "{2}"), oppGolem(32, "{3}", 5),
		oppArtifact(33, "{4}"), oppGolem(34, "{5}", 9), oppGolem(35, "{9}", 12)}
	// {2} is worth no more than {1}, nor {4} than the Golem, and {9} is out
	// of reach. 6 is the enumerator's own.
	if _, xs := stealXInput(t, on, 8, nil, theirs...); !slices.Equal(xs, []int{1, 3, 5, 6}) {
		t.Errorf("X offered at %v, want [1 3 5 6]", xs)
	}
	if _, xs := stealXInput(t, off, 8, nil, theirs...); !slices.Equal(xs, []int{6}) {
		t.Errorf("with StealAtCheapestX off X is offered at %v, want [6]", xs)
	}
	// What it can't take is no reason to announce an X.
	if _, xs := stealXInput(t, on, 8, nil, oppArtifact(30, "{1}", "hexproof"), oppArtifact(31, "{2}", "shroud")); !slices.Equal(xs, []int{6}) {
		t.Errorf("with nothing it can take X is offered at %v, want [6]", xs)
	}
}

// A thief whose own cost holds the {X}, with no kicker, reads the same way.
func TestAnUnkickedXThiefNamesItsXToo(t *testing.T) {
	id := cardID(stealXThief)
	thief := creature(id, 0, "X Thief", 1, 1)
	thief.ManaCost = "{X}{U}"
	thief.Purpose = &protocol.PurposeView{EntersSteals: "creature", EntersStealsUpToX: true}
	mine := creature(cardID(40), 0, "Mine", 6, 6)
	mine.ManaCost = "{1}"
	small, big := creature(cardID(41), 1, "Small", 2, 2), creature(cardID(42), 1, "Big", 6, 6)
	small.ManaCost, big.ManaCost = "{2}", "{5}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(thief)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{mine, small, big}, manaLands(8, 0, 100)...)...), withTurn(5, 0, "precombat_main"))
	if xs := heuristic.New().XOffer(input(0, v))(uuid.MustParse(id), 0, 7); !slices.Equal(xs, []int{2, 5}) {
		t.Errorf("XOffer named %v, want [2 5]", xs)
	}
}

func TestTheSamePermanentIsTakenForLess(t *testing.T) {
	on := heuristic.DefaultConfig()
	in, _ := stealXInput(t, on, 8, nil, oppArtifact(30, "{1}"))
	if got, _ := stealXPick(t, on, in); got != "X=1" {
		t.Errorf("the bot chose %s, want X=1", got)
	}
	// The same moves with the switch off: the first of two equal casts.
	off := on
	off.StealAtCheapestX = false
	if got, _ := stealXPick(t, off, in); got != "X=6" {
		t.Errorf("with StealAtCheapestX off the bot chose %s, want X=6: the test shows no difference", got)
	}
}

func TestABiggerXThatTakesMoreIsKept(t *testing.T) {
	on := heuristic.DefaultConfig()
	in, _ := stealXInput(t, on, 6, nil, oppArtifact(30, "{1}"), oppGolem(31, "{4}", 6))
	if got, _ := stealXPick(t, on, in); got != "X=4" {
		t.Errorf("the bot chose %s, want X=4", got)
	}
}

// Seven mana, a rock at X=1, a 2/2 Golem at X=5 and a four-drop in hand:
// the plan takes the rock and casts a 5/5. Beside a 0/1 the Golem stands.
func TestThePlanWeighsACheaperStealBesideAnotherSpell(t *testing.T) {
	beside := func(size int) []protocol.CardView {
		c := creature(cardID(21), 0, "Beside", size, max(size, 1))
		c.ManaCost = "{3}{U}"
		return []protocol.CardView{c}
	}
	theirs := []protocol.CardView{oppArtifact(30, "{1}"), oppGolem(31, "{5}", 2)}
	on := heuristic.DefaultConfig()
	in, xs := stealXInput(t, on, 7, beside(5), theirs...)
	if !slices.Equal(xs, []int{1, 5}) {
		t.Fatalf("X offered at %v, want [1 5]", xs)
	}
	if got, plan := stealXPick(t, on, in); len(plan) != 2 || !slices.Contains(plan, "X=1") || !slices.Contains(plan, "Beside") {
		t.Errorf("the bot chose %s (plan %v), want X=1 and the spell beside it", got, plan)
	}
	off := on
	off.StealAtCheapestX = false
	if _, plan := stealXPick(t, off, in); slices.Contains(plan, "X=1") {
		t.Errorf("with StealAtCheapestX off the plan is %v: the test shows no difference", plan)
	}
	in, _ = stealXInput(t, on, 7, beside(0), theirs...)
	if got, plan := stealXPick(t, on, in); got != "X=5" {
		t.Errorf("beside a 0/1 the bot chose %s (plan %v), want X=5", got, plan)
	}
}

// A stolen rock is ramp to the plan as a cast one is: short of mana for the
// eight-drop in hand, the bot takes a Sol Ring beside its two-drop rather
// than cast the thief unkicked beside it.
func TestThePlanCountsAStolenRocksMana(t *testing.T) {
	bear := creature(cardID(21), 0, "Beside", 2, 2)
	bear.ManaCost = "{1}{U}"
	giant := creature(cardID(22), 0, "Giant", 8, 8)
	giant.ManaCost = "{7}{U}"
	ring := oppArtifact(30, "{1}")
	ring.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}{C}"}}
	cfg := heuristic.DefaultConfig()
	in, _ := stealXInput(t, cfg, 5, []protocol.CardView{bear, giant}, ring)
	in.Moves = slices.DeleteFunc(in.Moves, func(m legal.Move) bool { return m.Label == "Giant" })
	if got, plan := stealXPick(t, cfg, in); len(plan) != 2 || !slices.Contains(plan, "X=1") {
		t.Errorf("the bot chose %s (plan %v), want X=1 and the two-drop", got, plan)
	}
}

// The land drop still comes before the steal (landBeforeX): X=1 stays on
// offer after it, though the tie-break prices X=2 a little lower.
func TestTheLandDropComesBeforeACheapSteal(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	// A Golem, so the steal is worth more than the land drop.
	in, _ := stealXInput(t, cfg, 5, nil, oppGolem(30, "{1}", 8))
	hand := &in.View.Seats[0].Hand
	hand.Cards = append(hand.Cards, land(cardID(23), 0))
	in.Moves = append(in.Moves, landMove(t, 0, cardID(23)))
	if d := decide(t, heuristic.NewWithConfig(cfg), in); in.Moves[d.Index].Kind != legal.KindLand {
		t.Errorf("the bot chose %s (%s), want its land drop first", in.Moves[d.Index].Label, d.Reason)
	}
}
