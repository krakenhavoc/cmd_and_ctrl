package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_exiled_triggers_test.go is #6850's Config.SacrificeExiledTriggers
// and its steals: a triggered item is read by its source's row (Oblivion
// Ring's exile, Agent of Treachery's steal), and an Aura that steals what
// it enchants declares RemovesByExile like an exile spell.

// exileTrigger is an opponent's permanent whose ETB trigger, now on the
// stack, names target with a row declaring how it removes it.
func exileTrigger(controller int, srcID, name, rowLabel, target string) (protocol.CardView, protocol.StackItemView) {
	src := creature(srcID, controller, name, 0, 0)
	src.TypeLine = "Enchantment"
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: rowLabel,
		Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}}}
	item := protocol.StackItemView{ID: "item-" + srcID, Kind: "triggered", Controller: seatID(controller).String(),
		SourceCardID: srcID, Label: name + " — " + rowLabel,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target}}}
	return src, item
}

// Oblivion Ring's trigger at Butcher of Malakir with Viscera Seer out:
// sacrificed in response. With the switch off the trigger is read as any
// removal and the bot passes, as before.
func TestButcherIsSacrificedUnderOblivionRingsTrigger(t *testing.T) {
	seer := viscera(cardID(1), 0)
	butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
	ring, item := exileTrigger(1, cardID(9), "Oblivion Ring", "Exile another target nonland permanent", cardID(2))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, butcher, ring), withStackItems(item),
		withTurn(9, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Butcher" {
		t.Errorf("the heuristic chose %q, want to sacrifice Butcher in response", got)
	}
	c := heuristic.DefaultConfig()
	c.SacrificeExiledTriggers = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != "Pass priority" {
		t.Errorf("with SacrificeExiledTriggers off the heuristic chose %q; the test no longer shows the trigger", got)
	}
}

// Agent of Treachery's steal names Syr Konrad: the same.
func TestKonradIsSacrificedUnderAgentOfTreacherysSteal(t *testing.T) {
	seer := viscera(cardID(1), 0)
	konrad := selfDeathPayoff(cardID(2), "Syr Konrad, the Grim", 5, 4)
	agent, item := exileTrigger(1, cardID(9), "Agent of Treachery", "gain control of target permanent", cardID(2))
	agent.TypeLine = "Creature — Human Rogue"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, konrad, agent), withStackItems(item),
		withTurn(9, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Konrad", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Konrad" {
		t.Errorf("the heuristic chose %q, want to sacrifice Konrad in response", got)
	}
}

// Mind Control on the stack at Butcher: the Aura's declared steal is an
// exile for this purpose. With SacrificeExiledAnyway off the bot passes.
func TestButcherIsSacrificedUnderMindControl(t *testing.T) {
	seer := viscera(cardID(1), 0)
	butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
	mc, item := removal(1, cardID(9), cardID(2))
	mc.Name, mc.TypeLine = "Mind Control", "Enchantment — Aura"
	mc.Purpose = &protocol.PurposeView{RemovesByExile: true}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, butcher), withStack(mc), withStackItems(item),
		withTurn(9, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Butcher" {
		t.Errorf("the heuristic chose %q, want to sacrifice Butcher in response", got)
	}
	if got := chose(t, in, decide(t, noExiledSacrifice(), in)); got != "Pass priority" {
		t.Errorf("with SacrificeExiledAnyway off the heuristic chose %q; the test no longer shows #6850", got)
	}
}
