package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// alt_cost_sacrifice_test.go is Config.AltCostSacrificeLoss (#7976):
// Flare of Denial's "sacrifice a nontoken blue creature rather than pay
// this spell's mana cost" priced as the sacrifice it is.

func withoutAltCostSacrificeLoss() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.AltCostSacrificeLoss = false
	return heuristic.NewWithConfig(c)
}

// flareOfDenial is the bot's Flare of Denial, its sacrifice offer
// listing `options`.
func flareOfDenial(options ...string) protocol.CardView {
	c := spell(cardID(1), 0, "Flare of Denial", "{1}{U}{U}")
	c.AlternativeCosts = []protocol.AlternativeCostView{{
		Key:              "sacrifice",
		Label:            "Sacrifice a nontoken blue creature rather than pay this spell's mana cost",
		SacrificeOptions: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: options},
	}}
	return c
}

// flareTable is four seats, in the bot's own combat, with seat 1's `cast` on the stack, aimed at
// `targets`, the bot (seat 0) holding Flare of Denial and no mana, so its
// one offer sacrifices `sacrificed`. Every opponent holds four cards.
func flareTable(t *testing.T, cast protocol.CardView, targets []protocol.TargetRefView, sacrificed protocol.CardView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	flare := flareOfDenial(sacrificed.InstanceID)
	item := protocol.StackItemView{
		ID: "item-" + cast.InstanceID, Kind: "spell", Controller: cast.Controller,
		SourceCardID: cast.InstanceID, Targets: targets,
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(flare)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append(board, sacrificed)...),
		withStack(cast), withStackItems(item),
		withTurn(4, 0, "declare_attackers"),
	)
	sac := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Flare it", Source: uuid.MustParse(flare.InstanceID),
		Params: mustJSON(t, map[string]any{
			"instance_id": flare.InstanceID, "from_zone": "hand", "alternative_cost": "sacrifice",
			"alt_cost_ids": []string{sacrificed.InstanceID}, "targets": []map[string]string{cardTarget(cast.InstanceID)},
		}),
	}
	return input(0, v, passMove(0), sac)
}

// bot74's 7400404 turn 4: Infernal Grasp at the bot's Faerie Mastermind,
// and Flare of Denial's one offer sacrifices that Mastermind. Countering
// saves nothing the cost does not take, and costs Flare: pass.
func TestFlareKeepsOffSacrificingTheCreatureItSaves(t *testing.T) {
	mastermind := creature(cardID(10), 0, "Faerie Mastermind", 2, 1, keywords("flying"))
	mastermind.ManaCost = "{1}{U}"
	mastermind.Colors = []string{"U"}
	grasp := spell(cardID(30), 1, "Infernal Grasp", "{1}{B}")
	in := flareTable(t, grasp, []protocol.TargetRefView{{Kind: "card", ID: mastermind.InstanceID}}, mastermind)
	in.View.Seats[1].Hand.Count = 3 // the game's hands: 3, 4 and 4
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to let the Grasp take the Mastermind and keep Flare", got)
	}
	if got := chose(t, in, decide(t, withoutAltCostSacrificeLoss(), in)); got == "Pass priority" {
		t.Errorf("with AltCostSacrificeLoss off the heuristic passed; the test no longer shows #7976")
	}
}

// bot74's 7400203 turn 5: an opponent's Imperiosaur (a 5/5) on the
// stack, and Flare of Denial's one offer sacrifices the bot's own tapped
// commander, Dragonlord Ojutai. A commander sacrificed is the deck's best
// card and a recast two mana dearer, and Flare is a second card spent:
// pass.
func TestFlareKeepsOffSacrificingTheCommander(t *testing.T) {
	ojutai := creature(cardID(10), 0, "Dragonlord Ojutai", 5, 4, keywords("flying"))
	ojutai.ManaCost = "{3}{W}{U}"
	ojutai.Colors = []string{"W", "U"}
	ojutai.TypeLine = "Legendary Creature — Elder Dragon"
	ojutai.IsCommander = true
	ojutai.Tapped = true
	saur := creature(cardID(30), 1, "Imperiosaur", 5, 5)
	saur.ManaCost = "{2}{G}{G}"
	saur.TypeLine = "Creature — Dinosaur"
	// #9287: seat 1 leads the table, so the counter takes LeaderBoost.
	in := flareTable(t, saur, nil, ojutai, creature(cardID(31), 1, "Craw Wurm", 6, 4))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep its commander", got)
	}
	if got := chose(t, in, decide(t, withoutAltCostSacrificeLoss(), in)); got == "Pass priority" {
		t.Errorf("with AltCostSacrificeLoss off the heuristic passed; the test no longer shows #7976")
	}
}

// A spare creature still pays for a counter worth it: Flare sacrificing
// a 1/1 at a Wurmcoil Engine.
func TestFlareSacrificesASpareCreatureForAThreat(t *testing.T) {
	spare := creature(cardID(10), 0, "Spectral Sailor", 1, 1, keywords("flying"))
	spare.ManaCost = "{U}"
	spare.Colors = []string{"U"}
	wurm := creature(cardID(30), 1, "Wurmcoil Engine", 6, 6, keywords("lifelink", "deathtouch"))
	wurm.ManaCost = "{6}"
	wurm.TypeLine = "Artifact Creature — Phyrexian Wurm"
	in := flareTable(t, wurm, nil, spare)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Flare it" {
		t.Errorf("the heuristic chose %q, want Flare of Denial on the Wurmcoil", got)
	}
}
