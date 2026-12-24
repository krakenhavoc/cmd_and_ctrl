package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7626_test.go pins #7626's Config.ReadLifeGainLock (gain_lock.go) and
// Config.ShieldCommanderAfterCombat (shield_commander.go).

const (
	postGoat = "Trading Post: {1}, {T}, Pay 1 life: Create a 0/1 white Goat"
	postDraw = "Trading Post: {1}, {T}, Sacrifice an artifact: Draw a card (sacrificing Food)"
)

// postWindow is judged-803493ee-2548-s2 at a readable size: Trading Post, a
// Food and `mine` 1/1s against `theirs` 5/5s.
func postWindow(t *testing.T, locked bool, mine, theirs int) aiseat.Input {
	t.Helper()
	post := protocol.CardView{
		InstanceID: cardID(1), Name: "Trading Post", KnownByYou: true, ManaCost: "{4}", TypeLine: "Artifact",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Label: "{1}, {T}, Pay 1 life: Create a 0/1 white Goat", ManaCost: "{1}", TapCost: true, LifeCost: 1,
				Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}}},
			{Index: 1, Label: "{1}, {T}, Sacrifice an artifact: Draw a card", ManaCost: "{1}", TapCost: true,
				Purpose: &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}},
		},
	}
	board := append(manaLands(1, 0, 90), post, food(cardID(3), 0))
	for i := range mine {
		board = append(board, creature(cardID(10+i), 0, "Squirrel", 1, 1))
	}
	for i := range theirs {
		board = append(board, creature(cardID(30+i), 1, "Dinosaur", 5, 5))
	}
	me := newSeat(0, withLife(12))
	me.CantGainLife = locked
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	draw := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate, Label: postDraw,
		Source: uuid.MustParse(cardID(1)), Params: mustJSON(t, map[string]any{
			"source_card_id": cardID(1), "ability_index": 1, "sacrifice_ids": []string{cardID(3)},
		}),
	}
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), postGoat, payLife(1)), draw)
}

func TestAFoodNobodyCanEatIsSpentForACard(t *testing.T) {
	in := postWindow(t, true, 6, 2)
	if got := decide(t, heuristic.New(), in); got.Index != 2 {
		t.Errorf("chose %d (%s); want the Food for a card", got.Index, got.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.ReadLifeGainLock = false })
	if got := decide(t, off, in); got.Index == 2 {
		t.Error("switch off still spends the Food; the test shows nothing")
	}
	// A bot that can gain life keeps its Food.
	if got := decide(t, heuristic.New(), postWindow(t, false, 6, 2)); got.Index == 2 {
		t.Error("spent a Food it can eat")
	}
}

func TestAFoodIsNotEatenUnderALifeGainLock(t *testing.T) {
	in := foodWindow(t, 12, false)
	in.View.Seats[0].CantGainLife = true
	if got := decide(t, heuristic.New(), in); got.Index != 0 {
		t.Errorf("chose %d (%s); eating the Food gains nothing", got.Index, got.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.ReadLifeGainLock = false })
	if got := decide(t, off, in); got.Index != 1 {
		t.Errorf("switch off: chose %d; the test shows nothing", got.Index)
	}
}

// shieldWindow is judged-db6f0673-1842-s0 at a readable size: Greaves on one
// of the bot's 2/3 Birds and its 3/3 commander, `on` the wearer's card id.
func shieldWindow(t *testing.T, step, on, to string, bird int) aiseat.Input {
	t.Helper()
	worn := func(id string) cardOpt {
		if id == on {
			return keywords("haste", "shroud")
		}
		return func(*protocol.CardView) {}
	}
	cmdr := creature(cardID(1), 0, "Grumgully, the Generous", 3, 3, worn(cardID(1)))
	cmdr.IsCommander = true
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cmdr,
			creature(cardID(2), 0, "Birds of Paradise", bird, bird+1, keywords("flying"), worn(cardID(2))),
			staticGreaves(cardID(3), 0, attachedToCard(on)), land(cardID(10), 0)),
		withTurn(9, 0, step))
	return input(0, v, passMove(0), equipMove(t, 0, cardID(3), to))
}

func TestGreavesReturnToTheCommanderAfterCombat(t *testing.T) {
	cmdr, birds := cardID(1), cardID(2)
	off := withConfig(func(c *heuristic.Config) { c.ShieldCommanderAfterCombat = false })
	in := shieldWindow(t, "postcombat_main", birds, cmdr, 2)
	if got := decide(t, heuristic.New(), in); got.Index != 1 {
		t.Errorf("chose %d (%s); want the Greaves on the commander", got.Index, got.Reason)
	}
	if got := decide(t, off, in); got.Index != 0 {
		t.Errorf("switch off: chose %d; the test shows nothing", got.Index)
	}
	// Whatever the other creature's size, at most one direction pays, or
	// the two equips would loop (#2449).
	for size := range 12 {
		there := decide(t, heuristic.New(), shieldWindow(t, "postcombat_main", birds, cmdr, size)).Index
		back := decide(t, heuristic.New(), shieldWindow(t, "postcombat_main", cmdr, birds, size)).Index
		if there == 1 && back == 1 {
			t.Errorf("a %d/%d: the Greaves move both ways", size, size+1)
		}
	}
	// A far better creature keeps them, and before combat nothing changes.
	if got := decide(t, heuristic.New(), shieldWindow(t, "postcombat_main", birds, cmdr, 9)); got.Index != 0 {
		t.Errorf("took the Greaves off a 9/10 flier: %s", got.Reason)
	}
	pre := shieldWindow(t, "precombat_main", birds, cmdr, 2)
	if on, was := decide(t, heuristic.New(), pre).Index, decide(t, off, pre).Index; on != was {
		t.Errorf("before combat: chose %d on, %d off", on, was)
	}
}
