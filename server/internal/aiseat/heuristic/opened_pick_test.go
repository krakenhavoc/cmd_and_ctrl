package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opened_pick_test.go is #9038's Config.BestPickKeepsOpening: held removal
// let go in the bot's own main phase for the attack it opens keeps its pick
// when KeepBestPick weighs it against the card's best held pick, unless that
// pick is worth more than the opener plus the attack it opens.

func noKeepOpening() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.BestPickKeepsOpening = false
	return heuristic.NewWithConfig(c)
}

// openerTable: the bot (seat 0) holds Mortify in its own first main phase
// with a 6/6 Giant. Seat 1, on life, blocks with its only creature, a 3/3
// Ogre. Seat 2 has a held/held Beast with kw, which the hold keeps for an
// opponent's turn and which opens nothing.
func openerTable(t *testing.T, life, held int, kw ...string) (in aiseat.Input, ogreLabel, beastLabel string) {
	t.Helper()
	giant := creature(cardID(5), 0, "Giant", 6, 6)
	ogre := creature(cardID(1), 1, "Ogre", 3, 3)
	beast := creature(cardID(2), 2, "Beast", held, held, func(c *protocol.CardView) {
		c.ManaCost = "{4}{G}{G}"
		c.Abilities = kw
	})
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1, withLife(life)), newSeat(2)},
		withBattlefield(append([]protocol.CardView{giant, ogre, beast}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	ogreLabel, beastLabel = "Mortify the Ogre", "Mortify the Beast"
	return input(0, v, passMove(0),
		castMove(t, 0, mine, ogreLabel, cardTarget(ogre.InstanceID)),
		castMove(t, 0, mine, beastLabel, cardTarget(beast.InstanceID))), ogreLabel, beastLabel
}

// The Ogre (+4.08) is let go for the Giant's swing at seat 1. A 3/3 Beast
// (+5.82) is more than HeldPickMargin above the Ogre alone, so without the
// switch the card goes at the Beast and nothing is opened; the swing it
// opens makes the Ogre worth as much. So does a lethal swing at 6 life
// against a 6/6 flier (+15.15).
func TestRemovalLetGoForTheAttackItOpensKeepsItsPick(t *testing.T) {
	for _, tc := range []struct {
		name string
		life int
		held int
		kw   []string
	}{
		{"a swing at 7 life, a 3/3 held", 7, 3, nil},
		{"a lethal swing at 6 life, a 6/6 flier held", 6, 6, []string{"flying"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, ogre, beast := openerTable(t, tc.life, tc.held, tc.kw...)
			if d := decide(t, noKeepOpening(), in); chose(t, in, d) != beast || !strings.Contains(d.Reason, "best pick") {
				t.Fatalf("without BestPickKeepsOpening chose %q (%q), want %q at the best pick: the test shows nothing", chose(t, in, d), d.Reason, beast)
			}
			if d := decide(t, heuristic.New(), in); chose(t, in, d) != ogre {
				t.Errorf("chose %q (%q), want %q: the attack it opens is why the card was let go", chose(t, in, d), d.Reason, ogre)
			}
		})
	}
}

// A held 5/5 (+9.44) is worth more than the Ogre and the swing at 7 life
// it opens, so the card still goes at it, as it does without the switch.
func TestRemovalLetGoForAnAttackStillGoesAtAMuchBiggerPick(t *testing.T) {
	in, _, beast := openerTable(t, 7, 5)
	for name, p := range map[string]*heuristic.Policy{"on": heuristic.New(), "off": noKeepOpening()} {
		if d := decide(t, p, in); chose(t, in, d) != beast || !strings.Contains(d.Reason, "best pick") {
			t.Errorf("switch %s: chose %q (%q), want %q at the best pick", name, chose(t, in, d), d.Reason, beast)
		}
	}
}

func TestBaselineDoesNotKeepTheOpener(t *testing.T) {
	if heuristic.BaselineConfig().BestPickKeepsOpening {
		t.Error("BaselineConfig sets BestPickKeepsOpening")
	}
	if !heuristic.DefaultConfig().BestPickKeepsOpening {
		t.Error("DefaultConfig does not set BestPickKeepsOpening (#9038)")
	}
}
