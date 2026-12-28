package heuristic_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_mass_goad_test.go pins Config.TeamMassGoad (#8814,
// team_mass_goad.go): at a team table a mass goad turns no attack away
// from the bot's team, and the goaded attackers that can reach a
// teammate on low life are priced as the heads-up forced attack is.

func teamMassGoadPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.TeamMassGoad = on
	return heuristic.NewWithConfig(c)
}

const tauntLabel = "Cast Taunt from the Rampart"

// tauntEmperorView is judged109's seed 10900001 round 7, cut down: the
// bot is team 1's emperor on seat 1, with no creature of its own (its
// creatures were deployed), five lands and Taunt from the Rampart and an
// Ogre in hand. Its general on seat 2 is on mateLife. The other team's
// general on seat 3 sits beside seat 2, so with a range of influence of
// 1 (CR 801, 809) seat 2 is the only player its creatures can attack;
// the goad (CR 701.15b) makes them attack a player other than the bot
// if able, which is seat 2 whatever the goad says.
func tauntEmperorView(mateLife int) protocol.GameView {
	taunt := spell(cardID(1), 1, "Taunt from the Rampart", "{3}{R}{W}")
	taunt.TypeLine = "Sorcery"
	taunt.Purpose = &protocol.PurposeView{GoadsOpponents: true, OpponentsCantBlock: true}
	ogre := creature(cardID(2), 1, "Ogre Brute", 3, 3)
	ogre.ManaCost = "{3}{R}"
	seats := emperorSeats()
	seats[1].Hand = protocol.ZoneView{Kind: "hand", Owner: seatID(1).String(), Count: 2, Cards: []protocol.CardView{taunt, ogre}}
	seats[2].Life = mateLife
	var bf []protocol.CardView
	for i := range 5 {
		l := manaLand(cardID(40+i), 1, "Plateau", "Land — Mountain Plains", "{R}")
		l.ManaAbilities = append(l.ManaAbilities, protocol.ManaAbilityView{Index: 1, TapCost: true, Produced: "{W}"})
		bf = append(bf, l)
	}
	for i := range 4 {
		bf = append(bf, creature(cardID(60+i), 3, "Squirrel", 3, 3))
	}
	bf = append(bf,
		creature(cardID(70), 4, "Demon of Fate's Design", 6, 6, keywords("flying")),
		creature(cardID(71), 5, "Lamentation", 5, 4),
		creature(cardID(80), 0, "Blaster Hulk", 8, 8),
		creature(cardID(81), 2, "Yuma's Beast", 3, 3))
	return newView(seats, withBattlefield(bf...), withTurn(7, 1, "precombat_main"))
}

func tauntMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(1),
		castMove(t, 1, cardID(2), "Cast Ogre Brute"),
		castMove(t, 1, cardID(1), tauntLabel),
	}
}

// The teammate on 7 faces twelve goaded power from the only seat that
// can reach it: the goad sends all of it there, so the cast is priced
// below the Ogre. With the switch off the goad is priced as at a
// free-for-all table, where each of those attacks is turned at another
// opponent, and it tops the window, as it did in the game.
func TestTeamMassGoadSparesALowTeammate(t *testing.T) {
	v := tauntEmperorView(7)
	in := input(1, v, tauntMoves(t)...)
	if got := chose(t, in, decide(t, teamMassGoadPolicy(true), in)); got == tauntLabel {
		t.Errorf("chose %q, want no mass goad that sends 12 power at a teammate on 7", got)
	}
	if got := chose(t, in, decide(t, teamMassGoadPolicy(false), in)); got != tauntLabel {
		t.Errorf("switch off chose %q, want %q as before; the test no longer shows the difference", got, tauntLabel)
	}
}

// With the teammate on 30 the goad kills nobody, but it still turns no
// attack away from the bot's team: what it is worth falls to the tap
// share alone, well under the free-for-all price.
func TestTeamMassGoadTurnsNothingAwayFromTheTeam(t *testing.T) {
	v := tauntEmperorView(30)
	in := input(1, v, tauntMoves(t)...)
	vOn, vOff := goadRankValue(t, teamMassGoadPolicy(true), in, 2), goadRankValue(t, teamMassGoadPolicy(false), in, 2)
	if !(vOn < vOff) {
		t.Errorf("Taunt priced %.2f with the switch on, %.2f off; want less on: no attack is turned away from the team", vOn, vOff)
	}
}

// At a free-for-all table the switch changes nothing (mass_goad_test.go's
// window, Disrupt Decorum over the Ogre, three opponents).
func TestTeamMassGoadLeavesFreeForAll(t *testing.T) {
	v := decorumView(4, 40,
		creature(cardID(60), 1, "Morska, Undersea Sleuth", 4, 5),
		creature(cardID(61), 2, "Overseer of the Damned", 5, 5, keywords("flying")),
		creature(cardID(62), 3, "Kaust, Eyes of the Glade", 2, 2),
		creature(cardID(63), 3, "Ogre", 3, 3))
	in := input(0, v, decorumMoves(t)...)
	on, off := decide(t, teamMassGoadPolicy(true), in), decide(t, teamMassGoadPolicy(false), in)
	vOn, vOff := goadRankValue(t, teamMassGoadPolicy(true), in, 2), goadRankValue(t, teamMassGoadPolicy(false), in, 2)
	// massGoadValue sums over a map, so the last bits of a price may
	// differ from one call to the next.
	if on.Index != off.Index || math.Abs(vOn-vOff) > 1e-9 {
		t.Errorf("free-for-all: switch on chose %d (%s, ranked %.4f), off %d (%s, ranked %.4f); want the same", on.Index, on.Reason, vOn, off.Index, off.Reason, vOff)
	}
	if !strings.Contains(on.Reason, "mass goad") {
		t.Errorf("free-for-all chose %q, want Disrupt Decorum as before", on.Reason)
	}
}

// goadRankValue is the price pol's ranking gives move i of in.
func goadRankValue(t *testing.T, pol *heuristic.Policy, in aiseat.Input, i int) float64 {
	t.Helper()
	for _, c := range pol.Rank(context.Background(), in) {
		if c.Index == i {
			return c.Value
		}
	}
	t.Fatalf("move %d is not in the ranking", i)
	return 0
}
