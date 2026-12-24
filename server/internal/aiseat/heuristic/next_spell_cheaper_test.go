package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const kazaLabel = "{T}: The next instant or sorcery spell you cast this turn costs {X} less to cast, where X is the number of Wizards you control as this ability resolves."

// kazaBoard is judged-53bb5a74-495-s2's shape (#7896): the bot's main
// phase with two Mountains open, Kaza, Roil Chaser untapped (a Wizard)
// and `hand`.
func kazaBoard(t *testing.T, active int, step string, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	kaza := creature(cardID(1), 0, "Kaza, Roil Chaser", 3, 3, keywords("flying", "haste"))
	kaza.ManaCost = "{U}{R}"
	kaza.TypeLine = "Legendary Creature — Human Wizard"
	kaza.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: kazaLabel, TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, NextSpellReducesPer: "Wizard", NextSpellReducesInstantSorcery: true}}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(mountains(2, 40), kaza)...), withTurn(9, active, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), "Kaza, Roil Chaser: "+kazaLabel, nil))
}

func embraceTheUnknown() protocol.CardView {
	return protocol.CardView{InstanceID: cardID(5), Name: "Embrace the Unknown", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{2}{R}", KnownByYou: true}
}

// TestKazaUnlocksTheSpellItMakesAffordable is #7896: Embrace the Unknown
// ({2}{R}) is one mana more than the two Mountains, and Kaza's tap takes
// {1} off it. Before, the move list held only the tap, at ActivateBase
// beside the Boots' equip, and the bot never tapped Kaza for the cast.
func TestKazaUnlocksTheSpellItMakesAffordable(t *testing.T) {
	in := kazaBoard(t, 0, "precombat_main", embraceTheUnknown())
	d := decide(t, heuristic.New(), in)
	if d.Index != 1 {
		t.Errorf("chose %q (%s), want Kaza's tap: it makes Embrace the Unknown castable", in.Moves[d.Index].Label, d.Reason)
	}
	off := heuristic.DefaultConfig()
	off.PriceNextSpellReductions = false
	if d := decide(t, heuristic.NewWithConfig(off), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass: the test shows nothing", in.Moves[d.Index].Label, d.Reason)
	}
	onVal := rankValue(t, heuristic.New(), in, in.Moves[1].Label)
	offVal := rankValue(t, heuristic.NewWithConfig(off), in, in.Moves[1].Label)
	if onVal <= offVal {
		t.Errorf("Kaza's tap is %.2f, %.2f with PriceNextSpellReductions off; want it priced by the cast it unlocks", onVal, offVal)
	}

	// A spell the Mountains already pay for needs no reduction.
	shock := protocol.CardView{InstanceID: cardID(5), Name: "Shock", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Instant", ManaCost: "{R}", KnownByYou: true}
	if in := kazaBoard(t, 0, "precombat_main", shock); decide(t, heuristic.New(), in).Index != 0 {
		t.Errorf("Shock in hand: tapped Kaza, want a pass")
	}
	// Two more than the Mountains is past one Wizard's {1}.
	big := embraceTheUnknown()
	big.ManaCost = "{3}{R}"
	if in := kazaBoard(t, 0, "precombat_main", big); decide(t, heuristic.New(), in).Index != 0 {
		t.Errorf("a four-mana sorcery in hand: tapped Kaza, want a pass")
	}
	// A creature is not an instant or sorcery.
	bear := creature(cardID(5), 0, "Hill Giant", 3, 3)
	bear.ManaCost = "{2}{R}"
	if in := kazaBoard(t, 0, "precombat_main", bear); decide(t, heuristic.New(), in).Index != 0 {
		t.Errorf("a three-mana creature in hand: tapped Kaza, want a pass")
	}
	// A sorcery waits for a main phase of the bot's own.
	in = kazaBoard(t, 1, "end", embraceTheUnknown())
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("a sorcery on an opponent's end step: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}
