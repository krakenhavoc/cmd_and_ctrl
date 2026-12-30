package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookahead_commander_internal_test.go is #10180: with the lookahead on,
// Ms. Bumbleflower (a 1/5 vigilant engine) in the command zone lost to a
// 3/3 flier that hits harder next turn (seeds 34006 and 34008, turns 3
// and 4).

// laCommander is laInput with seat 0's commander, a vigilant 1/5, in its
// command zone, cast from there, beside a 3/4 flier in hand that today's price puts just below it.
func laCommander(t *testing.T) (in aiseat.Input, cmd, flier int) {
	t.Helper()
	f := laCard(uuid.NewString(), 0, "Exemplar of Light", "Creature — Angel", "{2}{W}{W}", 3, 4)
	f.Abilities = []string{"Flying"}
	in = laInput(t, 40, f)
	c := laCard(uuid.NewString(), 0, "Ms. Bumbleflower", "Legendary Creature — Rabbit Citizen", "{1}{G}{W}{U}", 1, 5)
	c.Abilities = []string{"Vigilance"}
	c.IsCommander = true
	in.View.Seats[0].Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{c}}
	b, err := json.Marshal(map[string]any{"instance_id": c.InstanceID, "from_zone": "command"})
	if err != nil {
		t.Fatal(err)
	}
	in.Moves = append(in.Moves, legal.Move{Type: legal.TypeCastSpell, Player: laSeats[0], Kind: legal.KindCast,
		Label: "Cast Ms. Bumbleflower from the command zone", Source: uuid.MustParse(c.InstanceID), Params: b})
	return in, 2, 1
}

// The commander keeps its rank over the flier the forecast prefers; with
// the switch off the forecast puts the flier first.
func TestLookaheadKeepsTheCommandersRank(t *testing.T) {
	in, cmd, flier := laCommander(t)
	def := New()
	dst := def.newState(in)
	cv, _ := def.valueOf(dst, in.Moves[cmd])
	fv, _ := def.valueOf(dst, in.Moves[flier])
	if cv <= fv {
		t.Fatalf("the test needs today's price to put the commander first: %.2f against %.2f", cv, fv)
	}
	for _, keep := range []bool{false, true} {
		cfg := LookaheadConfig()
		cfg.LookaheadKeepsCommander = keep
		p := NewWithConfig(cfg)
		if !p.ownCommanderCast(p.newState(in), in.Moves[cmd]) || p.ownCommanderCast(p.newState(in), in.Moves[flier]) {
			t.Fatal("ownCommanderCast misreads the casts")
		}
		adj := laPrices(p, in)
		_, _, best := laTop(p, in, adj, cmd, flier)
		if keep && best != cmd {
			t.Fatalf("kept, the flier still went over the commander: %v", adj)
		}
		if !keep && best != flier {
			t.Fatalf("the test does not reach the forecast's preference for the flier: %v", adj)
		}
	}
}

// An opponent's commander is not the bot's, and a commander cast from
// hand is not from the command zone.
func TestLookaheadKeepsOnlyItsOwnCommanderFromTheCommandZone(t *testing.T) {
	in, cmd, _ := laCommander(t)
	p := NewWithConfig(LookaheadConfig())
	in.View.Seats[0].Command.Cards[0].Owner = laSeats[1].String()
	if p.ownCommanderCast(p.newState(in), in.Moves[cmd]) {
		t.Fatal("read an opponent's card as the bot's commander")
	}
	in, cmd, _ = laCommander(t)
	c := in.View.Seats[0].Command.Cards[0]
	in.View.Seats[0].Command = protocol.ZoneView{Kind: "command"}
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, c)
	in.Moves[cmd] = laCast(t, c, 0)
	if p.ownCommanderCast(p.newState(in), in.Moves[cmd]) {
		t.Fatal("read a cast from hand as one from the command zone")
	}
}

// Another cast's survival credit (a lethal crack-back it stops) puts the
// commander back among the casts weighed.
func TestLookaheadCommanderYieldsToSurvival(t *testing.T) {
	in, cmd, flier := laCommander(t)
	p := NewWithConfig(LookaheadConfig())
	st := p.newState(in)
	if !p.lookaheadKeepsCommander(st, in.Moves[cmd], nil, cmd) || !p.lookaheadKeepsCommander(st, in.Moves[cmd], map[int]float64{cmd: 3}, cmd) {
		t.Fatal("the commander's own survival credit should not undo the keep")
	}
	if p.lookaheadKeepsCommander(st, in.Moves[cmd], map[int]float64{flier: 3}, cmd) {
		t.Fatal("kept the commander over a cast that stops a lethal crack-back")
	}
}
