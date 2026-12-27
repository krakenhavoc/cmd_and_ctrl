package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// destroy_rows_kept_test.go is #8669's Config.DestroyRowsSeeKeptPicks: a
// destroy-only trigger's or row's pick is worth what its controller pays
// to keep the creature, as a cast's is (destroy_kept_picks_test.go). The
// pick is at seat 1, a 3/3 Ogre at seat 2.

func destroyRowsBlind() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DestroyRowsSeeKeptPicks = false
	return heuristic.NewWithConfig(c)
}

// chupacabraTable is Ravenous Chupacabra's enter trigger, the bot's own,
// asking for its pick: the given creature (with others beside it at seat
// 1) or the Ogre.
func chupacabraTable(t *testing.T, pick protocol.CardView, others ...protocol.CardView) (aiseat.Input, string, string) {
	t.Helper()
	chupa := creature(cardID(1), 0, "Ravenous Chupacabra", 2, 2)
	ogre := creature(cardID(2), 2, "Ogre", 3, 3)
	key := chupa.InstanceID + "|triggered|0|Ravenous Chupacabra — Destroy target creature an opponent controls.|step0"
	v := newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1, withHandCount(2)), newSeat(2, withHandCount(2))},
		withBattlefield(append([]protocol.CardView{chupa, pick, ogre}, others...)...),
		withTurn(5, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "chupa", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature an opponent controls",
			Source: chupa.InstanceID, SharedTargetKey: key, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
	atPick, atOgre := "destroy "+pick.Name, "destroy the Ogre"
	in := input(0, v,
		choiceMove(t, 0, "chupa", atPick, map[string]any{"target": cardTarget(pick.InstanceID)}),
		choiceMove(t, 0, "chupa", atOgre, map[string]any{"target": cardTarget(ogre.InstanceID)}),
	)
	return in, atPick, atOgre
}

// Each 4/4 or 6/6 outprices the Ogre as removed, and each keeps itself:
// an undying one comes back bigger, Yahenni sacrifices the Vampire, and
// the shield counter takes the destroy. The trigger goes at the Ogre;
// off, at the bigger creature.
func TestChupacabraPassesACreatureItsControllerKeeps(t *testing.T) {
	for name, table := range map[string][]protocol.CardView{
		"undying":        {undyingWurm()},
		"Yahenni":        {yahenni(), vampireFodder()},
		"shield counter": {shieldedWurm()},
	} {
		in, atPick, atOgre := chupacabraTable(t, table[0], table[1:]...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != atOgre {
			t.Errorf("%s: the heuristic chose %q, want %q", name, got, atOgre)
		}
		if got := chose(t, in, decide(t, destroyRowsBlind(), in)); got != atPick {
			t.Errorf("%s: with DestroyRowsSeeKeptPicks off the heuristic chose %q; the test no longer shows #8669", name, got)
		}
	}
}

// A Yahenni with nothing to sacrifice, and an undying creature that has
// its counter already, die: the trigger still goes at them.
func TestChupacabraStillTakesACreatureThatStaysDead(t *testing.T) {
	for name, pick := range map[string]protocol.CardView{
		"Yahenni with no fodder": yahenni(),
		"undying with a counter": undyingWurm(withCounters("+1/+1", 1)),
	} {
		in, atPick, _ := chupacabraTable(t, pick)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != atPick {
			t.Errorf("%s: the heuristic chose %q, want %q", name, got, atPick)
		}
	}
}

// An exile trigger takes the undying creature for good.
func TestAnExileTriggerStillTakesAnUndyingCreature(t *testing.T) {
	src := creature(cardID(1), 0, "Banisher Priest", 2, 2)
	wurm, ogre := undyingWurm(), creature(cardID(2), 2, "Ogre", 3, 3)
	key := src.InstanceID + "|triggered|0|Banisher Priest — exile target creature an opponent controls|step0"
	v := newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1, withHandCount(2)), newSeat(2, withHandCount(2))},
		withBattlefield(src, wurm, ogre),
		withTurn(5, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "x", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature an opponent controls",
			Source: src.InstanceID, SharedTargetKey: key, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
	in := input(0, v,
		choiceMove(t, 0, "x", "exile the Wurm", map[string]any{"target": cardTarget(wurm.InstanceID)}),
		choiceMove(t, 0, "x", "exile the Ogre", map[string]any{"target": cardTarget(ogre.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "exile the Wurm" {
		t.Errorf("the heuristic chose %q, want the Wurm an exile removes", got)
	}
}

// A "{T}: Destroy target creature." row is priced the same way: at the
// shielded 4/4 it is worth less than at the Ogre, and off it is not.
func TestADestroyRowPricesTheShieldItOnlyTakes(t *testing.T) {
	const label = "{T}: Destroy target creature."
	assassin := creature(cardID(1), 0, "Assassin", 1, 1)
	assassin.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label}}
	wurm, ogre := shieldedWurm(), creature(cardID(2), 2, "Ogre", 3, 3)
	atWurm, atOgre := "Assassin: "+label+" targeting the Wurm", "Assassin: "+label+" targeting the Ogre"
	in := input(0, newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1, withHandCount(2)), newSeat(2, withHandCount(2))},
		withBattlefield(assassin, wurm, ogre),
		withTurn(5, 0, "postcombat_main")),
		passMove(0),
		activateMove(t, 0, assassin.InstanceID, atWurm, nil, map[string]string{"kind": "card", "id": wurm.InstanceID}),
		activateMove(t, 0, assassin.InstanceID, atOgre, nil, map[string]string{"kind": "card", "id": ogre.InstanceID}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	if got := chose(t, in, decide(t, destroyRowsBlind(), in)); got != atWurm {
		t.Errorf("with DestroyRowsSeeKeptPicks off the heuristic chose %q; the test no longer shows #8669", got)
	}
}
