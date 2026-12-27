package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor_test.go pins Config.EmperorAware (#8523, emperor.go): at an
// Emperor table a team wins and loses with its emperor (CR 809.5a–b),
// and an emperor that can't attack (CR 809.3c) arms a general (CR 804.2).

func emperorPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.EmperorAware = on
	return heuristic.NewWithConfig(c)
}

// emperorSeats is an Emperor table as ADR 0250 seats it: seats 0–2 team
// 1 and 3–5 team 2, the emperor in the middle of each.
func emperorSeats() []protocol.PlayerView {
	var seats []protocol.PlayerView
	for i := range 6 {
		s := newSeat(i)
		s.Team = 1 + i/3
		s.Emperor = i%3 == 1
		s.RangeOfInfluence = 1
		if s.Emperor {
			s.RangeOfInfluence = 2
		}
		s.Hand.Count = 4
		seats = append(seats, s)
	}
	return seats
}

func deployTo(t *testing.T, seat int, src, name string, to int) legal.Move {
	return activate(t, seat, src, "Deploy "+name+" to Seat"+string(rune('0'+to)), map[string]any{
		"ref":     "grant:rules/deploy-creatures:0:0",
		"targets": []map[string]string{{"kind": "player", "id": seatID(to).String()}},
	})
}

// CR 809.3c: the emperor on seat 1 sits between its generals and can't
// attack, so it deploys its biggest creature to a general (CR 804.2).
func TestTheEmperorArmsAGeneral(t *testing.T) {
	ogre := creature(cardID(1), 1, "Hill Giant", 3, 3)
	elf := creature(cardID(2), 1, "Llanowar Elves", 1, 1)
	v := newView(emperorSeats(), withBattlefield(ogre, elf), withTurn(3, 1, "precombat_main"))
	in := input(1, v, passMove(1),
		deployTo(t, 1, elf.InstanceID, "Llanowar Elves", 0),
		deployTo(t, 1, ogre.InstanceID, "Hill Giant", 0), deployTo(t, 1, ogre.InstanceID, "Hill Giant", 2))
	got := chose(t, in, decide(t, emperorPolicy(true), in))
	if !strings.HasPrefix(got, "Deploy Hill Giant") {
		t.Errorf("chose %q, want the Hill Giant deployed to a general", got)
	}
	if off := chose(t, in, decide(t, emperorPolicy(false), in)); strings.HasPrefix(off, "Deploy") {
		t.Errorf("switch off chose %q, want no deploy; the test no longer shows the difference", off)
	}
}

// A general has an opponent beside it to attack, so it keeps its
// creatures: a deploy is never chosen, whatever else is offered.
func TestAGeneralKeepsItsCreatures(t *testing.T) {
	ogre := creature(cardID(1), 0, "Hill Giant", 3, 3)
	v := newView(emperorSeats(), withBattlefield(ogre), withTurn(3, 0, "precombat_main"))
	in := input(0, v, passMove(0), deployTo(t, 0, ogre.InstanceID, "Hill Giant", 1))
	for _, on := range []bool{true, false} {
		if got := chose(t, in, decide(t, emperorPolicy(on), in)); strings.HasPrefix(got, "Deploy") {
			t.Errorf("EmperorAware=%v: the general chose %q", on, got)
		}
	}
}

// CR 809.5a–b: the emperor's strength counts EmperorWeight times, so the
// same board is worth more on the bot's emperor and hurts more on the
// other team's.
func TestAnEmperorCountsMore(t *testing.T) {
	w := heuristic.DefaultWeights()
	evals := func(emperor bool) map[string]*heuristic.SeatEval {
		return map[string]*heuristic.SeatEval{
			"me":  {ID: "me", Strength: 10},
			"foe": {ID: "foe", Strength: 10, Emperor: emperor},
		}
	}
	if w.ScoreEval(evals(true), "me") >= w.ScoreEval(evals(false), "me") {
		t.Error("an opposing emperor's strength should weigh more against the bot than a general's")
	}
	mine := map[string]*heuristic.SeatEval{"me": {ID: "me", Strength: 10, Emperor: true}, "foe": {ID: "foe", Strength: 10}}
	if w.ScoreEval(mine, "me") <= w.ScoreEval(evals(false), "me") {
		t.Error("the bot's own emperor strength should weigh more")
	}
}

// hopelessEmperorTable is concede.go's hopeless position at an Emperor
// table: seat `me` at 1 life with no hand and no creatures, and a 4/4 on
// seat `killer`.
func hopelessEmperorTable(turn, me, killer int) aiseat.Input {
	seats := emperorSeats()
	seats[me].Life = 1
	seats[me].Hand.Count = 0
	v := newView(seats, withBattlefield(creature(cardID(20), killer, "Killer", 4, 4)), withTurn(turn, killer, "upkeep"))
	return input(me, v, passMove(me))
}

func concedesWithin3(p *heuristic.Policy, me, killer int) bool {
	for turn := 1; turn <= 3; turn++ {
		if p.ShouldConcede(hopelessEmperorTable(turn, me, killer)) {
			return true
		}
	}
	return false
}

// CR 809.5b: a team loses when its emperor loses, so an emperor that
// concedes takes both its generals out. The emperor never scoops while a
// teammate is still in the game; without the switch it does.
func TestTheEmperorNeverConcedesForItsTeam(t *testing.T) {
	if concedesWithin3(emperorPolicy(true), 1, 3) {
		t.Error("the emperor conceded with both generals still in the game")
	}
	if !concedesWithin3(emperorPolicy(false), 1, 3) {
		t.Error("switch off kept the emperor in; the test no longer shows the difference")
	}
}

// CR 809.3c: only an opponent seated next to a player can attack them,
// so the general on seat 0 is hopeless against a board on seat 5 beside
// it, and not against one on seat 4, three seats away.
func TestAGeneralIsHopelessOnlyAgainstItsNeighbour(t *testing.T) {
	if concedesWithin3(emperorPolicy(true), 0, 4) {
		t.Error("the general conceded to a board that can't attack it")
	}
	if !concedesWithin3(emperorPolicy(true), 0, 5) {
		t.Error("the general kept playing a lost position against the opponent beside it")
	}
}
