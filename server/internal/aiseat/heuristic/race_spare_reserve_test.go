package heuristic_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_spare_reserve_test.go pins #7413's second window (judged40,
// `judged-ed97f330-1181-s2`) under Config.RaceSpendsSpareReserve: a race
// whose next-turn kill rests on a goaded Bird alone, at a seat on 3,
// while nothing any opponent has could kill the bot with every creature
// of its away.

// rendmawBoard is the window as the judge saw it. Mine: the goaded 2/2
// flying Bird token, Rendmaw, Creaking Nest (5/5 reach, menace) and Bolg
// of the North (5/5), at 33 life. heuristic1 on 3: Dockside Extortionist
// 1/2, Vorinclex 6/6 trample haste and an unkicked Faerie Squadron 1/1,
// none of which can block a flier. The two other seats sit behind walls,
// one with a tapped 6/6. giant is that 6/6's power: at 33 or more the
// opponents' power is enough to kill the bot with nothing home.
func rendmawBoard(t *testing.T, giant int) (protocol.GameView, []legal.Move) {
	t.Helper()
	bird := creature(cardID(1), 0, "Bird", 2, 2, keywords("flying"), func(c *protocol.CardView) {
		c.TypeLine = "Token Creature — Bird"
		c.MustAttack = true
		c.GoadedBy = seatID(2).String()
		c.Goaders = []string{seatID(2).String()}
	})
	cards := []protocol.CardView{
		bird,
		creature(cardID(2), 0, "Rendmaw, Creaking Nest", 5, 5, keywords("reach", "menace")),
		creature(cardID(3), 0, "Bolg of the North", 5, 5),
		creature(cardID(20), 1, "Dockside Extortionist", 1, 2),
		creature(cardID(21), 1, "Vorinclex, Monstrous Raider", 6, 6, keywords("trample", "haste")),
		creature(cardID(22), 1, "Faerie Squadron", 1, 1),
		creature(cardID(30), 2, "Wall", 0, 6), creature(cardID(32), 2, "Wall", 0, 6),
		creature(cardID(31), 3, "Wall", 0, 6), creature(cardID(33), 3, "Wall", 0, 6),
		creature(cardID(34), 3, "Giant", giant, 6, tapped()),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(33)), newSeat(1, withLife(3)), newSeat(2, withLife(20)), newSeat(3, withLife(20))},
		withBattlefield(cards...), withTurn(20, 0, "declare_attackers"))
	var moves []legal.Move
	for _, id := range []string{cardID(1), cardID(2), cardID(3)} {
		for s := 1; s <= 3; s++ {
			if id == cardID(1) && s == 2 {
				continue // goaded: not at its goader
			}
			moves = append(moves, attackMove(t, 0, id, s))
		}
	}
	return v, append(moves, passMove(0))
}

// declareRace plays the attack declaration out: the bot's choice is
// declared and its moves dropped until it passes. It returns the
// attackers declared at seat 1, in order, and the first reason.
func declareRace(t *testing.T, v protocol.GameView, moves []legal.Move, tweak func(*heuristic.Config)) ([]string, string) {
	t.Helper()
	var got []string
	first := ""
	for step := 0; step < 6; step++ {
		in := input(0, v, moves...)
		d := decideWith(t, in, tweak)
		if first == "" {
			first = d.Reason
		}
		m := in.Moves[d.Index]
		if m.Kind != legal.KindAttack {
			return got, first
		}
		var ap struct{ Attacker, Target string }
		if err := json.Unmarshal(m.Params, &ap); err != nil {
			t.Fatal(err)
		}
		if ap.Target != seatID(1).String() {
			t.Fatalf("step %d: attacked %s with %s (%s); want only seat 1", step, ap.Target, ap.Attacker, d.Reason)
		}
		got = append(got, ap.Attacker)
		cards := append([]protocol.CardView(nil), v.Battlefield.Cards...)
		for i := range cards {
			if cards[i].InstanceID == ap.Attacker {
				cards[i].AttackingTarget, cards[i].Tapped, cards[i].MustAttack = ap.Target, true, false
			}
		}
		v.Battlefield.Cards = cards
		var left []legal.Move
		for _, mm := range moves {
			if mm.Kind != legal.KindAttack || mm.Source.String() != ap.Attacker {
				left = append(left, mm)
			}
		}
		moves = left
	}
	t.Fatal("the declaration never ended")
	return nil, ""
}

func holdsReserve(c *heuristic.Config) { c.RaceSpendsSpareReserve = false }

// TestRaceSpendsASpareReserveOnAKillOneRemovalCannotStop is the window.
// Off, the race sends the Bird alone ("2 now + 2 next turn"): the
// defender's three blockers can't touch it, and Rendmaw and Bolg stay
// home. But that kill is the Bird's alone. With the switch on, the race
// reads that Rendmaw needs two blockers (CR 702.111b), so all three
// attacking leave the seat on 3 only Vorinclex, which can't hold
// Rendmaw's menace next turn whether or not the Bird lives; and the
// reserve is spare, since every opponent's creature together (14) is
// short of the bot's 33. All three go, Bolg's free death to Vorinclex
// included: it is what keeps Vorinclex off Rendmaw.
//
// That reading needs Config.RaceMenaceGangJoins off: the race's defender
// then can't gang Rendmaw, since Vorinclex alone kills it and menace
// wants a second blocker. TestRaceSeesAMenaceGangOnRendmaw is this board
// with it on.
func TestRaceSpendsASpareReserveOnAKillOneRemovalCannotStop(t *testing.T) {
	v, moves := rendmawBoard(t, 6)
	got, why := declareRace(t, v, moves, noRaceMenaceGang)
	if len(got) != 3 || !strings.Contains(why, "two-turn race") {
		t.Fatalf("declared %v (%s); want the Bird, Rendmaw and Bolg in the race", got, why)
	}

	v, moves = rendmawBoard(t, 6)
	got, why = declareRace(t, v, moves, holdsReserve)
	if len(got) != 1 || got[0] != cardID(1) || !strings.Contains(why, "2 now + 2 next turn") {
		t.Fatalf("switch off: declared %v (%s); want the Bird's race alone, as before #7413", got, why)
	}
}

func noRaceMenaceGang(c *heuristic.Config) { c.RaceMenaceGangJoins = false }

// TestRaceSeesAMenaceGangOnRendmaw is #8490's second half, on the board
// above. Vorinclex (6/6) kills Rendmaw (5/5 menace) alone, and with
// Config.RaceMenaceGangJoins the race's defender adds its cheapest
// other blocker (CR 702.111b): Vorinclex and the Faerie kill Rendmaw,
// Dockside chumps Bolg, and the seat on 3 takes the Bird's 2. Next turn
// Vorinclex holds Bolg, so the all-in's kill rests on the Bird as much
// as the Bird's own race does, and it costs Rendmaw: the Bird races
// alone. Off, the race saw no gang and sent all three into it.
func TestRaceSeesAMenaceGangOnRendmaw(t *testing.T) {
	v, moves := rendmawBoard(t, 6)
	got, why := declareRace(t, v, moves, nil)
	if len(got) != 1 || got[0] != cardID(1) || !strings.Contains(why, "2 now + 2 next turn") {
		t.Fatalf("declared %v (%s); want the Bird's race alone, Rendmaw kept from the gang", got, why)
	}
	v, moves = rendmawBoard(t, 6)
	if got, why = declareRace(t, v, moves, noRaceMenaceGang); len(got) != 3 {
		t.Fatalf("switch off: declared %v (%s); want all three, the gang unseen", got, why)
	}
}

// TestRaceKeepsAReserveTheCrackBackMayNeed is the same board with the
// tapped Giant a 25/6: the opponents' power with nothing home is 33, the
// bot's life, so the reserve is not spare and the Bird races alone.
func TestRaceKeepsAReserveTheCrackBackMayNeed(t *testing.T) {
	v, moves := rendmawBoard(t, 25)
	got, why := declareRace(t, v, moves, nil)
	if len(got) != 1 || got[0] != cardID(1) {
		t.Fatalf("declared %v (%s); want the Bird alone, the reserve kept", got, why)
	}
}

// TestRaceSpendsNoReserveIntoAnAttackCountTrigger is the window with an
// Aurelia, the Law Above row at seat 2 ("whenever a player attacks with
// three or more creatures, you draw a card"). The all-in would be the
// third attacker that sets it off, and attackPunisherGate would keep
// Bolg home after Rendmaw, so the race would go out half declared. Such
// a swing is never the one the switch prefers: the Bird races alone, as
// with the switch off.
func TestRaceSpendsNoReserveIntoAnAttackCountTrigger(t *testing.T) {
	v, moves := rendmawBoard(t, 6)
	v.Battlefield.Cards = append(append([]protocol.CardView(nil), v.Battlefield.Cards...), aurelia(cardID(35), 2))
	v.Battlefield.Count = len(v.Battlefield.Cards)
	got, why := declareRace(t, v, moves, nil)
	if len(got) != 1 || got[0] != cardID(1) {
		t.Fatalf("declared %v (%s); want the Bird's race alone", got, why)
	}
}
