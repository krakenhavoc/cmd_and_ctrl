package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// scry_rank_test.go pins Config.ScryKeepsByRank (#9141, scry_rank.go).

// ranked adds the answer legal's ranked half offers: keep top, in that
// order, the rest of shown away.
func ranked(t *testing.T, kind string, shown []protocol.CardView, top ...protocol.CardView) map[string]any {
	t.Helper()
	keep := map[string]bool{}
	ids := []string{}
	for _, c := range top {
		keep[c.InstanceID] = true
		ids = append(ids, c.InstanceID)
	}
	away := []string{}
	for _, c := range shown {
		if !keep[c.InstanceID] {
			away = append(away, c.InstanceID)
		}
	}
	if kind == "surveil" {
		return map[string]any{"graveyard": away, "top_order": ids}
	}
	return map[string]any{"bottom": away, "top_order": ids}
}

// Four lands out, none in hand, and a scry 2 that shows Serra Angel over
// a Plains (look11, seed 1110001's Thousand-Year Storm over a Mountain).
// Both are worth keeping, but in the order seen the next draw is the
// five-drop the bot can't cast without the land under it: it misses the
// land drop, and the Angel waits a turn. It keeps the Plains first.
func TestAScryDrawsTheLandBeforeTheSpellItUnlocks(t *testing.T) {
	angel := creature(cardID(1), 0, "Serra Angel", 4, 4)
	angel.ManaCost = "{3}{W}{W}"
	plains := land(cardID(2), 0)
	in := scry(t, nil, scryLands(4), angel, plains)
	in.View.Seats[0].Library = protocol.ZoneView{Kind: "library", Count: 2, Cards: []protocol.CardView{angel, plains}}
	in.Moves = append(in.Moves, choiceMove(t, 0, "choice-scry", "keep the Plains, then the Angel",
		ranked(t, "scry", []protocol.CardView{angel, plains}, plains, angel)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "keep the Plains, then the Angel" {
		t.Errorf("chose %q, want the Plains drawn first", got)
	}
	off := heuristic.DefaultConfig()
	off.ScryKeepsByRank = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "keep all on top" {
		t.Errorf("ScryKeepsByRank off chose %q, want the order seen", got)
	}
	// legal reads a ranking of the bot's own scry.
	order := heuristic.NewWithConfig(heuristic.DefaultConfig()).SearchOrder(in)
	if order == nil {
		t.Fatal("no ranking for the bot's own scry")
	}
	if p, a := order(legal.TargetCandidate{ID: uuid.MustParse(plains.InstanceID)}), order(legal.TargetCandidate{ID: uuid.MustParse(angel.InstanceID)}); p == a {
		t.Errorf("the Plains and the Angel both rank %v", p)
	}
	if heuristic.NewWithConfig(off).SearchOrder(in) != nil {
		t.Error("with the switch off the scry is ranked")
	}
}

// Nine lands out and a surveil 3 that shows two lands around a removal
// spell: only one of three could go to the graveyard. The bot bins both
// lands and keeps the removal.
func TestASurveilBinsBothLateLands(t *testing.T) {
	const choiceID = "choice-surveil"
	l1, l2 := land(cardID(1), 0), land(cardID(3), 0)
	grasp := spell(cardID(2), 0, "Infernal Grasp", "{1}{B}")
	grasp.TypeLine = "Instant"
	hand := []protocol.CardView{spell(cardID(10), 0, "Lightning Bolt", "{R}")}
	shown := []protocol.CardView{l1, grasp, l2}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(scryLands(9)...), withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "surveil", Chooser: seatID(0).String(), Count: 3,
			Reason: "Surveil 3", Options: shown,
		}))
	in := input(0, v)
	all := []string{l1.InstanceID, grasp.InstanceID, l2.InstanceID}
	in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "keep all on top", map[string]any{"graveyard": []string{}, "top_order": all}))
	in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "all to graveyard", map[string]any{"graveyard": all, "top_order": []string{}}))
	for i, c := range shown {
		rest := []string{}
		for j, o := range shown {
			if j != i {
				rest = append(rest, o.InstanceID)
			}
		}
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, c.Name+" to graveyard", map[string]any{"graveyard": []string{c.InstanceID}, "top_order": rest}))
	}
	in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "keep Infernal Grasp, the rest to graveyard",
		ranked(t, "surveil", shown, grasp)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "keep Infernal Grasp, the rest to graveyard" {
		t.Errorf("chose %q, want both lands binned", got)
	}
}
