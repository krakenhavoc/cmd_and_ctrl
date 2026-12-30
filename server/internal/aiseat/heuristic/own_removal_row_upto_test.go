package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_removal_row_upto_test.go is Config.RemovalRowsUpToN (#10345,
// data189): a destroy row that picks "up to N target" permanents and
// declares only its tokens prices a pick of the team's own permanent as
// the loss it is, as RemovalRowsHarmOwn does for "destroy target".

const windgraceUlt = "−11: Destroy up to six target nonland permanents, then create six 2/2 green Cat Warrior creature tokens with forestwalk."

// windgraceUltTable is seed 18930105's round 9 (Emperor, data189) cut down:
// the jund general on seat 2, its range of influence 1, reaches only its
// own Lord Windgrace (11 loyalty) and its emperor's (seat 1) Yuriko and
// Cloud of Faeries. The −11 is offered with no pick, at each of the
// emperor's two, and at all three.
func windgraceUltTable(t *testing.T) (aiseat.Input, []string) {
	w := walker(cardID(1), 11, protocol.ActivatedAbilityView{
		Index: 0, Ref: "own:0", Label: windgraceUlt, SorcerySpeed: true, LoyaltyCost: loyaltyp(-11),
		TargetMode: "permanent",
		Purpose: &protocol.PurposeView{Tokens: 6, CreatureTokens: 6, CreatureTokenPower: 2,
			CreatureTokenToughness: 2, CreatureTokenKeywords: "forestwalk"},
	})
	w.Name, w.Owner, w.Controller = "Lord Windgrace", seatID(2).String(), seatID(2).String()
	w.IsCommander = true
	yuriko := creature(cardID(2), 1, "Yuriko, the Tiger's Shadow", 1, 3)
	yuriko.IsCommander = true
	cloud := creature(cardID(3), 1, "Cloud of Faeries", 1, 1, keywords("flying"))
	v := newView(emperorSeats(), withBattlefield(append([]protocol.CardView{w, yuriko, cloud}, manaLands(5, 2, 100)...)...),
		withTurn(49, 2, "precombat_main"))
	v.Turn.PriorityHolder = 2
	ult := func(label string, targets ...map[string]string) legal.Move {
		m := loyaltyMove(t, w, 0, -11, "Lord Windgrace: "+windgraceUlt+label, targets...)
		m.Player = seatID(2)
		return m
	}
	in := input(2, v, passMove(2),
		ult(""),
		ult(" targeting Yuriko, the Tiger's Shadow", cardTarget(yuriko.InstanceID)),
		ult(" targeting Cloud of Faeries", cardTarget(cloud.InstanceID)),
		ult(" targeting Lord Windgrace and Cloud of Faeries and Yuriko, the Tiger's Shadow",
			cardTarget(w.InstanceID), cardTarget(cloud.InstanceID), cardTarget(yuriko.InstanceID)),
	)
	return in, []string{"Yuriko", "Cloud of Faeries"}
}

// On, the general keeps its emperor's Yuriko and Cloud of Faeries. Off,
// each pick was the flat OwnPermanentTarget and the −11 took all three.
func TestWindgracesUltimateSparesTheEmperorsBoard(t *testing.T) {
	in, mates := windgraceUltTable(t)
	got := chose(t, in, decide(t, heuristic.New(), in))
	for _, name := range mates {
		if strings.Contains(got, name) {
			t.Errorf("the general chose %q, destroying its emperor's %s", got, name)
		}
	}
	off := without(func(c *heuristic.Config) { c.RemovalRowsUpToN = false })
	if got := chose(t, in, decide(t, off, in)); !strings.Contains(got, "Yuriko") {
		t.Errorf("with RemovalRowsUpToN off the general chose %q; the test no longer shows the bug", got)
	}
}

// An opponent's permanent in reach is still the −11's pick: the switch
// prices only the team's own.
func TestWindgracesUltimateStillDestroysAnOpponentsPermanent(t *testing.T) {
	w := walker(cardID(1), 11, protocol.ActivatedAbilityView{
		Index: 0, Ref: "own:0", Label: windgraceUlt, SorcerySpeed: true, LoyaltyCost: loyaltyp(-11),
		TargetMode: "permanent",
		Purpose: &protocol.PurposeView{Tokens: 6, CreatureTokens: 6, CreatureTokenPower: 2,
			CreatureTokenToughness: 2, CreatureTokenKeywords: "forestwalk"},
	})
	w.Name, w.Owner, w.Controller = "Lord Windgrace", seatID(2).String(), seatID(2).String()
	cloud := creature(cardID(3), 1, "Cloud of Faeries", 1, 1, keywords("flying"))
	dragon := creature(cardID(4), 3, "Shivan Dragon", 5, 5, keywords("flying"))
	v := newView(emperorSeats(), withBattlefield(append([]protocol.CardView{w, cloud, dragon}, manaLands(5, 2, 100)...)...),
		withTurn(49, 2, "precombat_main"))
	v.Turn.PriorityHolder = 2
	ult := func(label string, targets ...map[string]string) legal.Move {
		m := loyaltyMove(t, w, 0, -11, "Lord Windgrace: "+windgraceUlt+label, targets...)
		m.Player = seatID(2)
		return m
	}
	in := input(2, v, passMove(2),
		ult(""),
		ult(" targeting Shivan Dragon", cardTarget(dragon.InstanceID)),
		ult(" targeting Cloud of Faeries and Shivan Dragon", cardTarget(cloud.InstanceID), cardTarget(dragon.InstanceID)),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Lord Windgrace: "+windgraceUlt+" targeting Shivan Dragon" {
		t.Errorf("chose %q, want the −11 at the opposing Shivan Dragon alone", got)
	}
}
