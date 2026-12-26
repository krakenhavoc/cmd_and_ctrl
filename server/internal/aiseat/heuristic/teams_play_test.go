package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// teams_play_test.go pins Config.TeamCoordination (#8521, teams_play.go):
// at a Two-Headed Giant table the bot plays with its teammate. Each test
// that does not say it is a pin fails with the switch off.

func coordPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.TeamAware = true
	c.TeamCoordination = on
	return heuristic.NewWithConfig(c)
}

// CR 805.10b and 810.9: the other team is on 3. The bot's 3/3 alone runs
// into their 4/4, but its teammate, another bot, has a 3/3 that joins
// the team's one attack, and the 4/4 can block only one of them, so the
// swing kills.
func TestTheTeamsSwingIsOneKill(t *testing.T) {
	in := oneKillBoard(t, true)
	d := decide(t, coordPolicy(true), in)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Attack") {
		t.Errorf("chose %q (%s), want the team's lethal swing", got, d.Reason)
	}
	if got := chose(t, in, decide(t, coordPolicy(false), in)); strings.HasPrefix(got, "Attack") {
		t.Errorf("switch off chose %q, want no attack into the 4/4; the test no longer shows the difference", got)
	}
}

// The same board with a person as the teammate: they may not follow the
// bot into an all-in, so their 3/3 that has not attacked is not counted
// (team_race.go mateJoins), and the bot's lone 3/3 stays out of the 4/4.
func TestAPersonTeammateIsNotAssumedToJoin(t *testing.T) {
	in := oneKillBoard(t, false)
	d := decide(t, coordPolicy(true), in)
	if got := chose(t, in, d); strings.HasPrefix(got, "Attack") {
		t.Errorf("chose %q (%s), want no all-in that rests on a person's creature", got, d.Reason)
	}
}

func oneKillBoard(t *testing.T, mateIsBot bool) aiseat.Input {
	bear := creature(cardID(1), 0, "Hill Giant", 3, 3)
	mates := creature(cardID(2), 1, "Hill Giant", 3, 3)
	wall := creature(cardID(3), 2, "Ogre Brute", 4, 4)
	seats := teamSeats(30, 3, func(s []protocol.PlayerView) { s[1].IsBot = mateIsBot })
	v := newView(seats, withBattlefield(bear, mates, wall), withTurn(9, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, bear.InstanceID, 2), attackMove(t, 0, bear.InstanceID, 3))
}

// CR 805.10a and 805.10d: the team is on 6 and the other team has two
// 3/3s. The bot's flier is its only creature, so on its own reckoning
// tapping it leaves 6 coming through; but the teammate's two untapped
// 5/5s block at home with it, so the flier swings.
func TestTheTeammatesBlockersKeepHome(t *testing.T) {
	flier := creature(cardID(1), 0, "Wind Drake", 4, 4, keywords("flying"))
	g1 := creature(cardID(2), 1, "Craw Wurm", 5, 5)
	g2 := creature(cardID(3), 1, "Craw Wurm", 5, 5)
	o1 := creature(cardID(4), 2, "Hill Giant", 3, 3)
	o2 := creature(cardID(5), 3, "Hill Giant", 3, 3)
	v := newView(teamSeats(6, 30), withBattlefield(flier, g1, g2, o1, o2), withTurn(9, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, flier.InstanceID, 2), attackMove(t, 0, flier.InstanceID, 3))
	d := decide(t, coordPolicy(true), in)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Attack") {
		t.Errorf("chose %q (%s), want the flier to swing past the teammate's blockers", got, d.Reason)
	}
	off := decide(t, coordPolicy(false), in)
	if got := chose(t, in, off); strings.HasPrefix(got, "Attack") {
		t.Errorf("switch off chose %q (%s), want the flier home; the test no longer shows the difference", got, off.Reason)
	}
}

// CR 903.10a: commander damage is dealt to one player. Seat 3 has taken
// 12 from the bot's commander and seat 2 none, so with the life shared
// the commander keeps hitting seat 3. The free-for-all kill tracks already
// read it here, so this is a pin of commanderTarget's guard, not a switch
// contrast.
func TestTheCommanderStaysOnItsVictim(t *testing.T) {
	cmdr := creature(cardID(1), 0, "Commander Drake", 5, 5, keywords("flying"), commander())
	big := creature(cardID(2), 3, "Craw Wurm", 6, 6, tapped())
	big2 := creature(cardID(3), 3, "Craw Wurm", 6, 6, tapped())
	seats := teamSeats(30, 30, func(s []protocol.PlayerView) {
		s[3].CommanderDamage = map[string]int{cardID(1): 12}
	})
	v := newView(seats, withBattlefield(cmdr, big, big2), withTurn(9, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cmdr.InstanceID, 3), attackMove(t, 0, cmdr.InstanceID, 2))
	d := decide(t, coordPolicy(true), in)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Attack") || !strings.Contains(got, "Seat3") {
		t.Errorf("chose %q (%s), want the commander at seat 3", got, d.Reason)
	}
}

// CR 810.8d and 810.10: a team loses at fifteen poison, not ten. At 9
// poison a 2-power infect attacker is no kill, so the bot does not throw
// its creature in front of it as it must at a free-for-all table.
func TestATeamHasFifteenPoison(t *testing.T) {
	rat := creature(cardID(5), 2, "Plague Rat", 2, 3, keywords("infect"), attacking(0))
	bear := creature(cardID(6), 0, "Grizzly Bears", 2, 2)
	seats := teamSeats(30, 30, func(s []protocol.PlayerView) { s[0].Poison, s[1].Poison = 9, 9 })
	v := newView(seats, withBattlefield(rat, bear), withTurn(9, 2, "declare_blockers"))
	in := input(0, v, finishBlocksMove(0), blockMove(t, 0, bear.InstanceID, rat.InstanceID))
	if d := decide(t, coordPolicy(true), in); strings.HasPrefix(chose(t, in, d), "Block") {
		t.Errorf("chose %q (%s), want no chump at 9 of 15 poison", chose(t, in, d), d.Reason)
	}
	if got := chose(t, in, decide(t, coordPolicy(false), in)); !strings.HasPrefix(got, "Block") {
		t.Errorf("switch off chose %q, want the chump at 9 of 10; the test no longer shows the difference", got)
	}
}

// The teammate's Anguished Unmaking is already on the stack at the other
// team's Baloth, so the bot's Doom Blade goes at their other creature
// (stack_doom.go reads a removal whoever cast it). A pin, not a switch.
func TestTeamRemovalSkipsTheTeammatesTarget(t *testing.T) {
	baloth := creature(cardID(1), 2, "Thunderfoot Baloth", 7, 7)
	ogre := creature(cardID(2), 3, "Ogre Brute", 4, 4)
	mine := cardID(20)
	blade := spell(mine, 0, "Doom Blade", "{1}{B}")
	blade.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c, it := unmaking(1, cardID(30), baloth.InstanceID)
	seats := teamSeats(30, 30)
	seats[0].Hand.Cards = []protocol.CardView{blade}
	v := newView(seats,
		withBattlefield(append([]protocol.CardView{baloth, ogre}, manaLands(2, 0, 100)...)...),
		withStack(c), withStackItems(it), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Doom Blade the Baloth", cardTarget(baloth.InstanceID)),
		castMove(t, 0, mine, "Doom Blade the Ogre", cardTarget(ogre.InstanceID)))
	if got := chose(t, in, decide(t, coordPolicy(true), in)); got == "Doom Blade the Baloth" {
		t.Errorf("chose %q, want the Blade kept off the Baloth the teammate is already removing", got)
	}
}

// At a table with no teams the switch changes nothing.
func TestTeamCoordinationIsInertWithoutTeams(t *testing.T) {
	v, moves := teferiBoard(t, 1)
	in := input(0, v, moves...)
	on, off := decide(t, coordPolicy(true), in), decide(t, coordPolicy(false), in)
	if on.Index != off.Index {
		t.Errorf("free-for-all: on chose %q, off %q", chose(t, in, on), chose(t, in, off))
	}
}
