package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_death_library_test.go is Config.ClampDeathReadsLibrary (#10232):
// a clamped creature's death draws are counted against the library.

func clampDeathBlind() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ClampDeathReadsLibrary = false })
}

// worldspineWurm is the 15/15 whose dies trigger makes three 5/5 Wurms.
func worldspineWurm(id string, opts ...cardOpt) protocol.CardView {
	w := creature(id, 0, "Worldspine Wurm", 15, 15, append([]cardOpt{keywords("trample")}, opts...)...)
	w.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Worldspine Wurm — create three 5/5 green Wurm tokens with trample",
		Purpose: &protocol.PurposeView{Fires: "self_dies", Tokens: 3, CreatureTokens: 3, CreatureTokenPower: 5, CreatureTokenToughness: 5}}}
	return w
}

// garruksUprising draws a card when a 4-power creature enters under the
// bot's control.
func garruksUprising(id string) protocol.CardView {
	g := creature(id, 0, "Garruk's Uprising", 0, 0, func(c *protocol.CardView) {
		c.TypeLine = "Enchantment"
		c.Power, c.Toughness = 0, 0
	})
	g.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Garruk's Uprising — draw a card",
		Purpose: &protocol.PurposeView{Fires: "creature_enters", Draws: 1, DrawsAtPower: 4}}}
	return g
}

// sixBlockers is the opponent's team that blocked the Wurm: six 3/3s.
func sixBlockers() []protocol.CardView {
	var out []protocol.CardView
	for i := range 6 {
		out = append(out, creature(cardID(20+i), 1, "Bear", 3, 3))
	}
	return out
}

// Seed 17710500, T18 in small: Skullclamp's two cards and Garruk's
// Uprising's three (the Wurm's three 5/5s) are five, from a library of 3.
func TestClampIsNotEquippedOntoAHostWhoseDeathDecks(t *testing.T) {
	board := func(lib int) protocol.GameView {
		cards := append([]protocol.CardView{worldspineWurm(cardID(1)), garruksUprising(cardID(2)), skullclamp(cardID(3), 0), land(cardID(10), 0)}, sixBlockers()[:2]...)
		return newView([]protocol.PlayerView{newSeat(0, withLife(43), withLibraryCount(lib)), newSeat(1, withLife(21))},
			withBattlefield(cards...), withTurn(18, 0, "precombat_main"))
	}
	equip := clampMove(t, cardID(3), cardID(1), "Worldspine Wurm")
	if got := clampPick(t, heuristic.New(), board(3), equip); got == equip.Label {
		t.Errorf("the bot equipped Skullclamp to the Wurm with a library of 3: its death draws 5")
	}
	if got := clampPick(t, clampDeathBlind(), board(3), equip); got != equip.Label {
		t.Errorf("with ClampDeathReadsLibrary off the bot chose %q; the test no longer shows the difference", got)
	}
	if a, b := clampPick(t, heuristic.New(), board(30), equip), clampPick(t, clampDeathBlind(), board(30), equip); a != b {
		t.Errorf("a 30-card library changed the pick: %q, off %q", a, b)
	}
}

// The clamped Wurm doesn't attack into six blockers that kill it together
// when its death draws the bot out; with a deep library it may.
func TestAClampedHostWhoseDeathDecksStaysHome(t *testing.T) {
	swing := func(lib int) aiseat.Input {
		wurm := worldspineWurm(cardID(1), func(c *protocol.CardView) { c.Power, c.Toughness = 16, 14 })
		cards := append([]protocol.CardView{wurm, garruksUprising(cardID(2)), skullclampOn(cardID(1)), land(cardID(10), 0)}, sixBlockers()...)
		view := newView([]protocol.PlayerView{newSeat(0, withLife(43), withLibraryCount(lib)), newSeat(1, withLife(21))},
			withBattlefield(cards...), withTurn(18, 0, "declare_attackers"))
		return input(0, view, passMove(0), attackMove(t, 0, cardID(1), 1))
	}
	in := swing(3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "pass" && got != in.Moves[0].Label {
		t.Errorf("the heuristic chose %q: a block that kills the Wurm draws 5 from a library of 3", got)
	}
	if got := chose(t, in, decide(t, clampDeathBlind(), in)); got == in.Moves[0].Label {
		t.Errorf("with ClampDeathReadsLibrary off the heuristic passed; the test no longer shows the difference")
	}
	deep := swing(30)
	if a, b := chose(t, deep, decide(t, heuristic.New(), deep)), chose(t, deep, decide(t, clampDeathBlind(), deep)); a != b {
		t.Errorf("a 30-card library changed the pick: %q, off %q", a, b)
	}
}

// A host with no death trigger draws only the clamp's two. From a library
// of 3 that leaves 1, under the clock's floor of two turns' draws, so the
// equip is declined; from 30 the pick is the same as with the switch off.
// Seed 17710500's clamp went on Moldgraf Monstrosity instead, whose
// undeclared death trigger returns two creatures to the same draw engines.
func TestClampIsNotEquippedUnderTheLibraryFloor(t *testing.T) {
	board := func(lib int) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0, withLife(43), withLibraryCount(lib)), newSeat(1, withLife(21))},
			withBattlefield(creature(cardID(1), 0, "Moldgraf Monstrosity", 8, 8, keywords("trample")), skullclamp(cardID(3), 0), land(cardID(10), 0),
				creature(cardID(20), 1, "Bear", 3, 3)),
			withTurn(18, 0, "precombat_main"))
	}
	equip := clampMove(t, cardID(3), cardID(1), "Moldgraf Monstrosity")
	if got := clampPick(t, heuristic.New(), board(3), equip); got == equip.Label {
		t.Errorf("the bot equipped Skullclamp with a library of 3: its host's death leaves 1")
	}
	if got := clampPick(t, clampDeathBlind(), board(3), equip); got != equip.Label {
		t.Errorf("with ClampDeathReadsLibrary off the bot chose %q; the test no longer shows the difference", got)
	}
	if a, b := clampPick(t, heuristic.New(), board(30), equip), clampPick(t, clampDeathBlind(), board(30), equip); a != b {
		t.Errorf("a 30-card library changed the pick: %q, off %q", a, b)
	}
}

func TestClampDeathReadsLibraryDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().ClampDeathReadsLibrary {
		t.Error("DefaultConfig has ClampDeathReadsLibrary off")
	}
	if heuristic.BaselineConfig().ClampDeathReadsLibrary {
		t.Error("BaselineConfig has ClampDeathReadsLibrary on")
	}
}
