package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// burn3 is "3 damage to any target", the purpose Lightning Bolt and
// Lightning Strike both declare.
func burn3() *protocol.PurposeView {
	return &protocol.PurposeView{
		Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}},
		Answers: &[]string{"remove"},
	}
}

func boltCard(id string) protocol.CardView {
	c := spell(id, 0, "Lightning Bolt", "{R}")
	c.Purpose = burn3()
	return c
}

func strikeCard(id string) protocol.CardView {
	c := spell(id, 0, "Lightning Strike", "{1}{R}")
	c.Purpose = burn3()
	return c
}

// Config.DiscardKeepsCheaperTwin (discard_twin.go, #9669), from bot275 seed
// 27510020 turn 6: Necrogoyf's upkeep discard with Beetleback Chief,
// Lightning Strike and Lightning Bolt in hand discarded the Bolt.
func TestDiscardKeepsTheCheaperTwin(t *testing.T) {
	chief := creature(cardID(3), 0, "Beetleback Chief", 2, 2, withCost("{2}{R}{R}"))
	chief.Purpose = &protocol.PurposeView{Tokens: 2, CreatureTokens: 2}
	in := ownDiscard(t, 35, 5, chief, strikeCard(cardID(2)), boltCard(cardID(1)))
	off := heuristic.DefaultConfig()
	off.DiscardKeepsCheaperTwin = false
	wantDiscard(t, in, heuristic.NewWithConfig(off), "Lightning Bolt")
	wantDiscard(t, in, heuristic.New(), "Lightning Strike")
}

// From seed 27510003's cleanup: an instant is the twin of a dearer sorcery
// with the same removal, never the other way round.
func TestDiscardKeepsTheFasterTwin(t *testing.T) {
	removal := func() *protocol.PurposeView {
		return &protocol.PurposeView{
			Targets:             &[]protocol.TargetPurposeView{{Slot: 0}},
			Answers:             &[]string{"remove"},
			ControllerLosesLife: 2,
		}
	}
	grasp := spell(cardID(1), 0, "Infernal Grasp", "{1}{B}")
	grasp.Purpose = removal()
	torment := sorcery(cardID(2), 0, "Withering Torment", "{2}{B}", removal())
	in := ownDiscard(t, 30, 6, grasp, torment)
	wantDiscard(t, in, heuristic.New(), "Withering Torment")

	// The same mana value: the instant is still the faster twin.
	fast := spell(cardID(1), 0, "Fast", "{2}{B}")
	fast.Purpose = removal()
	slow := sorcery(cardID(2), 0, "Slow", "{2}{B}", removal())
	wantDiscard(t, ownDiscard(t, 30, 6, fast, slow), heuristic.New(), "Slow")
}

// Two spells whose purposes differ in any field are not twins: the cheaper
// Shock keeps its mana value against a 3-damage Strike.
func TestDiscardTwinNeedsTheSamePurpose(t *testing.T) {
	shock := spell(cardID(1), 0, "Shock", "{R}")
	shock.Purpose = &protocol.PurposeView{
		Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 2}},
		Answers: &[]string{"remove"},
	}
	in := ownDiscard(t, 30, 6, shock, strikeCard(cardID(2)))
	off := heuristic.DefaultConfig()
	off.DiscardKeepsCheaperTwin = false
	for _, p := range []*heuristic.Policy{heuristic.New(), heuristic.NewWithConfig(off)} {
		wantDiscard(t, in, p, "Shock")
	}
	// A dearer pip is no twin either: {U}{U} doesn't do {1}{U}'s job for less.
	a := spell(cardID(1), 0, "Pips", "{U}{U}")
	a.Purpose = burn3()
	b := spell(cardID(2), 0, "Generic", "{2}{U}")
	b.Purpose = burn3()
	pips := ownDiscard(t, 30, 6, a, b)
	if on, was := chose(t, pips, decide(t, heuristic.New(), pips)), chose(t, pips, decide(t, heuristic.NewWithConfig(off), pips)); on != was {
		t.Errorf("a card with more coloured pips moved the discard: %q, was %q", on, was)
	}
}
