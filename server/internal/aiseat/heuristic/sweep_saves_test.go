package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_saves_test.go pins #7123's Config.SweepSeesFreeSaves
// (sweep_saves.go).

func sweepSavesPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SweepSeesFreeSaves = on
	return heuristic.NewWithConfig(cfg)
}

// opponentsSpirit is Selfless Spirit under seat `controller`, its row
// declared as the catalog declares it.
func opponentsSpirit(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Selfless Spirit", 2, 1)
	c.ManaCost = "{1}{W}"
	survive := []string{"survive"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Sacrifice this creature: Creatures you control gain indestructible until end of turn.",
		SacrificeSelf: true,
		Purpose:       &protocol.PurposeView{Answers: &survive, Saves: &protocol.SavesView{Matches: "creatures"}},
	}}
	return c
}

// sweepSavesBoard is seed 125105's round 9 at a readable size: the bot's
// three 3/3s against the last opponent's three 6/6s and, unless spirit is
// nil, its Selfless Spirit.
func sweepSavesBoard(t *testing.T, how string, spirit *protocol.CardView) (protocol.GameView, []legal.Move) {
	wrath := sorcery(cardID(1), 0, "Blasphemous Act", "{4}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: how}})
	bf := append(lands(4),
		creature(cardID(10), 0, "Vampire", 3, 3), creature(cardID(11), 0, "Vampire", 3, 3), creature(cardID(12), 0, "Vampire", 3, 3),
		creature(cardID(20), 1, "Angel", 6, 6), creature(cardID(21), 1, "Angel", 6, 6), creature(cardID(22), 1, "Angel", 6, 6),
	)
	if spirit != nil {
		bf = append(bf, *spirit)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(60), withHand(wrath)), newSeat(1, withLife(38))},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return v, []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Blasphemous Act")}
}

// With the Spirit untapped the wipe kills only the bot's own board: off,
// the bot casts it as it did in 125105; on, it does not.
func TestTheWipeSeesTheOpponentsSelflessSpirit(t *testing.T) {
	spirit := opponentsSpirit(cardID(23), 1)
	v, moves := sweepSavesBoard(t, "destroy", &spirit)
	if i, why := decideOn(t, sweepSavesPolicy(false), v, moves...); i != 1 {
		t.Fatalf("switch off: chose %d (%s); want the old cast, or the test shows nothing", i, why)
	}
	if i, why := decideOn(t, sweepSavesPolicy(true), v, moves...); i == 1 {
		t.Errorf("switch on: cast the wipe (%s); the Spirit keeps the Angels and only the Vampires die", why)
	}
}

// Without the Spirit, or against an exile sweep the Spirit does not
// answer, the wipe is cast either way.
func TestTheWipeWithoutAFreeSaveIsUnchanged(t *testing.T) {
	v, moves := sweepSavesBoard(t, "destroy", nil)
	if i, why := decideOn(t, sweepSavesPolicy(true), v, moves...); i != 1 {
		t.Errorf("no Spirit: chose %d (%s); want the wipe", i, why)
	}
	spirit := opponentsSpirit(cardID(23), 1)
	v, moves = sweepSavesBoard(t, "exile", &spirit)
	if i, why := decideOn(t, sweepSavesPolicy(true), v, moves...); i != 1 {
		t.Errorf("exile sweep: chose %d (%s); indestructible does not answer an exile", i, why)
	}
}
