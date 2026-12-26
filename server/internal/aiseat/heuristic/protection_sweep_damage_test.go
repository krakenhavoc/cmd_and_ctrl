package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// protection_sweep_damage_test.go — #8525
// (Config.ProtectionStopsSweepDamage): protection prevents a damage
// sweep's damage (CR 702.16e).

func sweepProtectionOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ProtectionStopsSweepDamage = false })
}

// redAct is seat 1's red Blasphemous Act on the stack, 13 damage to each
// creature.
func redAct(opts ...func(*protocol.StackItemView)) viewOpt {
	c := colored(blasphemousAct(), "R")
	c.InstanceID = cardID(30)
	it := protocol.StackItemView{ID: "item-" + cardID(30), Kind: "spell", Controller: seatID(1).String(), SourceCardID: cardID(30)}
	for _, o := range opts {
		o(&it)
	}
	return func(v *protocol.GameView) {
		withStack(c)(v)
		withStackItems(it)(v)
	}
}

// sweepTable is the bot holding priority on seat 1's turn with Mother of
// Runes and its 6/6 commander under `sweep`.
func sweepTable(sweep viewOpt, opts ...viewOpt) protocol.GameView {
	cmdr := creature(cardID(3), 0, "Commander", 6, 6, commander())
	cmdr.ManaCost = "{3}{W}{W}"
	all := append([]viewOpt{withBattlefield(motherOfRunes(cardID(2)), cmdr), sweep, withTurn(9, 1, "precombat_main")}, opts...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, all...)
	v.Turn.PriorityHolder = 0
	return v
}

// judged90's missing play: under a red Blasphemous Act Mother of Runes
// protects the commander. With the switch off the bot passed, as on
// develop.
func TestMotherOfRunesProtectsTheCommanderFromBlasphemousAct(t *testing.T) {
	v := sweepTable(redAct())
	if i, why := decideOn(t, sweepProtectionOff(), v, passMove(0), motherMove(t, cardID(2), cardID(3))); i != 0 {
		t.Fatalf("switch off: chose %d (%s); the test needs develop's pass", i, why)
	}
	if i, why := decideOn(t, heuristic.New(), v, passMove(0), motherMove(t, cardID(2), cardID(3))); i != 1 {
		t.Errorf("under a red Blasphemous Act: chose %d (%s); want Mother of Runes on the commander", i, why)
	}
}

// Protection saves nothing from a destroy sweep, nor from damage that
// can't be prevented (CR 615.12).
func TestProtectionStillSavesNothingFromOtherSweeps(t *testing.T) {
	w, item := wrath(1, cardID(30))
	w = colored(w, "W")
	for name, v := range map[string]protocol.GameView{
		"Wrath of God":              sweepTable(func(v *protocol.GameView) { withStack(w)(v); withStackItems(item)(v) }),
		"damage can't be prevented": sweepTable(redAct(func(it *protocol.StackItemView) { it.DamageCantBePrevented = true })),
	} {
		if i, why := decideOn(t, heuristic.New(), v, passMove(0), motherMove(t, cardID(2), cardID(3))); i != 0 {
			t.Errorf("%s: chose %d (%s); protection saves nothing here", name, i, why)
		}
	}
}

// When Mother's ability resolves, the colour named is red: the Act's,
// though a black 12/12 flier on the opposing board is the bigger card.
func TestProtectionNamesTheDamageSweepsColour(t *testing.T) {
	v := sweepTable(redAct(), withColorChoice(0, "protect"), func(v *protocol.GameView) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, colored(creature(cardID(40), 1, "Demon", 12, 12, keywords("flying")), "B"))
		v.Battlefield.Count = len(v.Battlefield.Cards)
	})
	off := sweepProtectionOff()
	in := input(0, v, colorMoves(t, 0)...)
	if got := chose(t, in, decide(t, off, in)); got == "choose R" {
		t.Fatalf("switch off: named red already; the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose R" {
		t.Errorf("under a red Blasphemous Act the protection named %q, want red", got)
	}
}

func TestProtectionStopsSweepDamageIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().ProtectionStopsSweepDamage {
		t.Error("DefaultConfig: ProtectionStopsSweepDamage off")
	}
	if heuristic.BaselineConfig().ProtectionStopsSweepDamage {
		t.Error("BaselineConfig: ProtectionStopsSweepDamage on")
	}
}
