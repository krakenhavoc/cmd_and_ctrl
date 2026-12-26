package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// archenemy_team_test.go pins Config.ArchenemyTeam (#8582, teams.go's
// archenemyTeams): at an Archenemy table (ADR 0231) the archenemy's
// opponents are one team (owner answer Q4(b)), so the archenemy is each
// one's only opponent. The team shares no life and no turns.

func archenemyPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.ArchenemyTeam = on
	return heuristic.NewWithConfig(c)
}

// archenemyView is a three-seat Archenemy table: seat 0 is the
// archenemy at 60 life (CR 904.13b), seats 1 and 2 its opponents.
func archenemyView(otherLife int, opts ...viewOpt) protocol.GameView {
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)}
	seats[0].Life = 60
	seats[1].Life, seats[2].Life = 40, otherLife
	for i := range seats {
		seats[i].Hand.Count = 4
	}
	v := newView(seats, opts...)
	v.Archenemy = &protocol.ArchenemyView{Archenemy: seats[0].ID, DeckCount: 19, Schemes: []protocol.CardView{}}
	return v
}

// data117's Archenemy tables: seat 2 is in Bolt reach, the archenemy is
// not. A free-for-all bot finishes seat 2; on the archenemy's opposing
// team, seat 2 is the bot's teammate and the Bolt goes at the archenemy.
func TestArchenemyOpponentsNeverBurnEachOther(t *testing.T) {
	bolt := spell(cardID(20), 1, "Lightning Bolt", "{R}")
	bolt.TargetMode = "any"
	dmg := []protocol.TargetPurposeView{{Slot: 0, Damage: 3}}
	bolt.Purpose = &protocol.PurposeView{Targets: &dmg}
	v := archenemyView(3, withBattlefield(land(cardID(100), 1)), withTurn(9, 1, "precombat_main"))
	v.Seats[1].Hand.Cards = []protocol.CardView{bolt}
	v.Turn.PriorityHolder = 1
	in := input(1, v, passMove(1),
		castMove(t, 1, bolt.InstanceID, "Bolt Seat0", playerTarget(0)),
		castMove(t, 1, bolt.InstanceID, "Bolt Seat2", playerTarget(2)))
	if got := chose(t, in, decide(t, archenemyPolicy(true), in)); got == "Bolt Seat2" {
		t.Errorf("chose %q, want no Bolt at the archenemy's other opponent", got)
	}
	if got := chose(t, in, decide(t, archenemyPolicy(false), in)); got != "Bolt Seat2" {
		t.Errorf("switch off chose %q, want seat 2 in reach; the test no longer shows the difference", got)
	}
}

// Seat 2's open board is the free-for-all bot's door; on the archenemy's
// opposing team it is the teammate's, and the attack goes at the
// archenemy or nowhere.
func TestArchenemyOpponentsNeverAttackEachOther(t *testing.T) {
	v := archenemyView(40,
		withBattlefield(
			creature(cardID(1), 1, "Centaur Courser", 3, 3),
			creature(cardID(2), 0, "Craw Wurm", 6, 6),
		),
		withTurn(9, 1, "declare_attackers"))
	in := input(1, v, passMove(1), attackMove(t, 1, cardID(1), 0), attackMove(t, 1, cardID(1), 2))
	if got := chose(t, in, decide(t, archenemyPolicy(true), in)); strings.Contains(got, "Seat2") {
		t.Errorf("chose %q, want no attack at the archenemy's other opponent", got)
	}
	if got := chose(t, in, decide(t, archenemyPolicy(false), in)); got != "Attack Seat2 with "+cardID(1) {
		t.Errorf("switch off chose %q, want the open seat; the test no longer shows the difference", got)
	}
}

// The archenemy has no teammate: both its opponents stay opponents, and
// the switch changes none of its choices.
func TestTheArchenemyStillFacesEveryone(t *testing.T) {
	bolt := spell(cardID(20), 0, "Lightning Bolt", "{R}")
	bolt.TargetMode = "any"
	dmg := []protocol.TargetPurposeView{{Slot: 0, Damage: 3}}
	bolt.Purpose = &protocol.PurposeView{Targets: &dmg}
	v := archenemyView(3, withBattlefield(land(cardID(100), 0)), withTurn(9, 0, "precombat_main"))
	v.Seats[0].Hand.Cards = []protocol.CardView{bolt}
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0),
		castMove(t, 0, bolt.InstanceID, "Bolt Seat1", playerTarget(1)),
		castMove(t, 0, bolt.InstanceID, "Bolt Seat2", playerTarget(2)))
	on, off := decide(t, archenemyPolicy(true), in), decide(t, archenemyPolicy(false), in)
	if got := chose(t, in, on); got != "Bolt Seat2" {
		t.Errorf("archenemy chose %q, want the kill on seat 2", got)
	}
	if on.Index != off.Index {
		t.Errorf("archenemy: on chose %q, off %q", chose(t, in, on), chose(t, in, off))
	}
}
