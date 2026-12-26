package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// teams_test.go pins Config.TeamAware (#8521, teams.go): at a
// Two-Headed Giant table the bot's teammate is not an opponent (CR
// 102.3), and the team's life is one total (CR 810.4).

func teamPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.TeamAware = on
	return heuristic.NewWithConfig(c)
}

// teamSeats is a 2HG table as ADR 0248 seats it: seats 0 and 1 are team
// 1, seats 2 and 3 team 2, each player showing the team's life.
func teamSeats(life1, life2 int, opts ...func([]protocol.PlayerView)) []protocol.PlayerView {
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	for i := range seats {
		seats[i].Team = 1 + i/2
		seats[i].Life = life1
		if i >= 2 {
			seats[i].Life = life2
		}
		seats[i].Hand.Count = 4
	}
	for _, o := range opts {
		o(seats)
	}
	return seats
}

// The teammate's Shivan Dragon is the biggest creature on the table, but
// it is the bot's team's: the removal goes at the other team's Angel.
func TestRemovalNeverGoesAtTheTeammate(t *testing.T) {
	dragon := creature(cardID(1), 1, "Shivan Dragon", 5, 5, keywords("flying"))
	dragon.ManaCost, dragon.TypeLine = "{4}{R}{R}", "Creature — Dragon"
	angel := creature(cardID(2), 2, "Serra Angel", 4, 4, keywords("flying", "vigilance"))
	angel.ManaCost, angel.TypeLine = "{3}{W}{W}", "Creature — Angel"
	mine := cardID(20)
	seats := teamSeats(30, 30)
	seats[0].Hand.Cards = []protocol.CardView{myThroat(mine, "remove")}
	v := newView(seats,
		withBattlefield(append([]protocol.CardView{dragon, angel}, manaLands(2, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Throat the Dragon", cardTarget(dragon.InstanceID)),
		castMove(t, 0, mine, "Throat the Angel", cardTarget(angel.InstanceID)))
	if got := chose(t, in, decide(t, teamPolicy(true), in)); got != "Throat the Angel" {
		t.Errorf("chose %q, want the other team's Angel", got)
	}
	if got := chose(t, in, decide(t, teamPolicy(false), in)); got != "Throat the Dragon" {
		t.Errorf("switch off chose %q, want the Dragon; the test no longer shows the difference", got)
	}
}

// A teammate's planeswalker on one loyalty is the kill a free-for-all
// bot takes (attack_walker_test.go). At a team table it is the bot's own
// side's: no attack is declared at it, nor at the teammate.
func TestNoAttackAtTheTeammateOrItsPlaneswalker(t *testing.T) {
	v := newView(teamSeats(30, 30),
		withBattlefield(
			creature(cardID(1), 0, "Coruscation Mage", 2, 2),
			walkerCard(cardID(900), 1, "Teferi", 1),
		),
		withTurn(16, 0, "declare_attackers"))
	moves := []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
		walkerAttackMove(t, 0, cardID(1), cardID(900), "Teferi"),
	}
	in := input(0, v, moves...)
	got := chose(t, in, decide(t, teamPolicy(true), in))
	if strings.Contains(got, "Teferi") || strings.Contains(got, "Seat1") {
		t.Fatalf("chose %q; want no attack at the bot's own team", got)
	}
	if off := chose(t, in, decide(t, teamPolicy(false), in)); !strings.Contains(off, "Teferi") {
		t.Errorf("switch off chose %q, want the Teferi kill; the test no longer shows the difference", off)
	}
}

// CR 810.4 and 805.10d: a 14/14 at the teammate takes the team's last 14
// life, so the bot chumps it as it would one at itself.
func TestTheBotBlocksForItsTeammate(t *testing.T) {
	ogre := creature(cardID(5), 2, "Craterhoof Ogre", 14, 14, attacking(1))
	token := creature(cardID(6), 0, "Grizzly Bears", 2, 2)
	v := newView(teamSeats(14, 30), withBattlefield(ogre, token), withTurn(9, 2, "declare_blockers"))
	in := input(0, v, finishBlocksMove(0), blockMove(t, 0, token.InstanceID, ogre.InstanceID))
	if got := chose(t, in, decide(t, teamPolicy(true), in)); !strings.HasPrefix(got, "Block") {
		t.Errorf("chose %q, want the chump that saves the team", got)
	}
	if got := chose(t, in, decide(t, teamPolicy(false), in)); strings.HasPrefix(got, "Block") {
		t.Errorf("switch off chose %q (%s), want no block; the test no longer shows the difference", got, decide(t, teamPolicy(false), in).Reason)
	}
}

// At a table with no teams the switch changes nothing.
func TestTeamAwareIsInertWithoutTeams(t *testing.T) {
	v, moves := teferiBoard(t, 1)
	in := input(0, v, moves...)
	on, off := decide(t, teamPolicy(true), in), decide(t, teamPolicy(false), in)
	if on.Index != off.Index {
		t.Errorf("free-for-all: on chose %q, off %q", chose(t, in, on), chose(t, in, off))
	}
}

// CR 805.10d: seat 3's untapped 6/6 blocks for its teammate, so seat 2's
// empty board is no open door for the bot's 3/3.
func TestTheOtherDefenderBlocksForItsTeammate(t *testing.T) {
	v := newView(teamSeats(30, 30),
		withBattlefield(
			creature(cardID(1), 0, "Centaur Courser", 3, 3),
			creature(cardID(2), 3, "Craw Wurm", 6, 6),
		),
		withTurn(9, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 2), attackMove(t, 0, cardID(1), 3))
	if got := chose(t, in, decide(t, teamPolicy(true), in)); strings.HasPrefix(got, "Attack") {
		t.Errorf("chose %q, want no attack into the Wurm's block", got)
	}
	if got := chose(t, in, decide(t, teamPolicy(false), in)); got != "Attack Seat2 with "+cardID(1) {
		t.Errorf("switch off chose %q, want the open seat; the test no longer shows the difference", got)
	}
}

// var2hg3's first 2HG arena game (seed 2, round 9): the bot Bolted its
// own teammate, the seat its declared-purpose damage read as an opponent
// in reach. The team's 3 life is the bot's own: the Bolt goes at the
// other team.
func TestBurnNeverGoesAtTheTeammate(t *testing.T) {
	bolt := spell(cardID(20), 0, "Lightning Bolt", "{R}")
	bolt.TargetMode = "any"
	dmg := []protocol.TargetPurposeView{{Slot: 0, Damage: 3}}
	bolt.Purpose = &protocol.PurposeView{Targets: &dmg}
	seats := teamSeats(3, 30)
	seats[0].Hand.Cards = []protocol.CardView{bolt}
	v := newView(seats, withBattlefield(land(cardID(100), 0)), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0),
		castMove(t, 0, bolt.InstanceID, "Bolt Seat1", playerTarget(1)),
		castMove(t, 0, bolt.InstanceID, "Bolt Seat2", playerTarget(2)))
	if got := chose(t, in, decide(t, teamPolicy(true), in)); got == "Bolt Seat1" {
		t.Errorf("chose %q, want no Bolt at the teammate", got)
	}
	if got := chose(t, in, decide(t, teamPolicy(false), in)); got != "Bolt Seat1" {
		t.Errorf("switch off chose %q, want the teammate in reach; the test no longer shows the difference", got)
	}
}

// var2hg3's curated 2HG run (t1 seed 8535, round 4): a Goblin token that
// must attack (CR 508.1d) went at the teammate, "the seat it does most
// against", on the owed-attack path that runs when no pass is on offer.
// It goes at the other team.
func TestAnOwedAttackNeverGoesAtTheTeammate(t *testing.T) {
	gob := creature(cardID(1), 0, "Goblin", 1, 1)
	gob.TypeLine, gob.IsToken = "Token Creature — Goblin", true
	// The other team's seats have blockers, the teammate none: the seat
	// a free-for-all bot "does most against" is the teammate.
	v := newView(teamSeats(30, 30),
		withBattlefield(gob,
			creature(cardID(2), 2, "Wall", 0, 4), creature(cardID(3), 3, "Wall", 0, 4)),
		withTurn(9, 0, "declare_attackers"))
	owed := func(target int) legal.Move {
		m := attackMove(t, 0, cardID(1), target)
		m.AlwaysLegal = true
		return m
	}
	in := input(0, v, owed(1), owed(2), owed(3))
	if got := chose(t, in, decide(t, teamPolicy(true), in)); got == "Attack Seat1 with "+cardID(1) {
		t.Errorf("chose %q, want the owed attack at the other team", got)
	}
	if got := chose(t, in, decide(t, teamPolicy(false), in)); got != "Attack Seat1 with "+cardID(1) {
		t.Errorf("switch off chose %q, want the teammate; the test no longer shows the difference", got)
	}
}

