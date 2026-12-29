package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_far_removal_test.go pins Config.DiscardKeepsLiveRemoval (#9965,
// discard_far_removal.go): a discard keeps removal castable now at a live
// target over the cards in hand that are far from castable.

// farPath is Path to Exile with its exile declared as removal.
func farPath(id string) protocol.CardView {
	c := spell(id, 0, "Path to Exile", "{W}")
	c.TargetMode = "creature"
	c.Purpose = &protocol.PurposeView{
		Targets: &[]protocol.TargetPurposeView{{Slot: 0}},
		Answers: &[]string{"remove"},
	}
	return c
}

func farRemovalOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.DiscardKeepsLiveRemoval = false
	return heuristic.NewWithConfig(cfg)
}

// pantlazaHand is bot301's seed 30100006 round 7 hand (Pantlaza on five
// lands, none in hand): Path to Exile beside two nine-drops four mana
// short and five dinosaurs nearer castable.
func pantlazaHand() []protocol.CardView {
	return []protocol.CardView{
		farPath(cardID(1)),
		typed(cardID(2), "Zacama, Primal Calamity", "{6}{R}{G}{W}", "Legendary Creature — Elder Dinosaur", 9, 9),
		typed(cardID(3), "Apex Altisaur", "{7}{G}{G}", "Creature — Dinosaur", 10, 10),
		typed(cardID(4), "Chimil, the Inner Sun", "{6}", "Legendary Artifact", 0, 0),
		typed(cardID(5), "Scion of Calamity", "{4}{R}{G}", "Creature — Dinosaur", 6, 6),
		typed(cardID(6), "Hulking Raptor", "{2}{G}{G}", "Creature — Dinosaur", 5, 3),
		typed(cardID(7), "Raging Swordtooth", "{3}{R}{G}", "Creature — Dinosaur", 5, 5),
		typed(cardID(8), "Raging Regisaur", "{2}{R}{G}", "Creature — Dinosaur", 4, 4),
	}
}

// cleanupWith is the bot's own cleanup at five tapped mana sources with
// hand size 7 and the hand given, one card owed; with a 3/3 across the
// table when bear is set.
func cleanupWith(t *testing.T, bear bool, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	me := newSeat(0, withLife(30), withHand(hand...))
	me.MaxHandSize = len(hand) - 1
	bf := manaLands(5, 0, 100)
	for i := range bf {
		bf[i].Tapped = true
		bf[i].Name, bf[i].TypeLine = "Command Tower", "Land"
		bf[i].ManaAbilities[0].Produced = "{W|U|B|R|G}"
	}
	if bear {
		bf = append(bf, creature(cardID(50), 1, "Opposing Beast", 3, 3, withCost("{2}{G}")))
	}
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(7, 0, "cleanup"))
	var moves []legal.Move
	for _, c := range hand {
		moves = append(moves, discardMove(t, 0, "discard "+c.Name, c.InstanceID))
	}
	return input(0, v, moves...)
}

func TestDiscardKeepsLiveRemovalOverFarNineDrops(t *testing.T) {
	in := cleanupWith(t, true, pantlazaHand()...)
	wantDiscard(t, in, farRemovalOff(), "Path to Exile")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Apex Altisaur" && got != "discard Zacama, Primal Calamity" {
		t.Fatalf("chose %q, want a nine-drop four mana short to go before Path to Exile, the only answer", got)
	}
	if heuristic.BaselineConfig().DiscardKeepsLiveRemoval || !heuristic.DefaultConfig().DiscardKeepsLiveRemoval {
		t.Error("want DiscardKeepsLiveRemoval on in DefaultConfig and off in BaselineConfig")
	}
}

// With nothing across the table to exile, Path is priced as before.
func TestDiscardFarRemovalNeedsALiveTarget(t *testing.T) {
	in := cleanupWith(t, false, pantlazaHand()...)
	on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, farRemovalOff(), in))
	if on != off {
		t.Fatalf("on chose %q, off %q: no live target, so the switch should not move the pick", on, off)
	}
}

// With no card in hand three mana short, the removal is priced as
// before: the near comparisons are left alone.
func TestDiscardFarRemovalNeedsAFarCard(t *testing.T) {
	hand := pantlazaHand()
	in := cleanupWith(t, true, hand[0], hand[5], hand[6], hand[7])
	on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, farRemovalOff(), in))
	if on != off {
		t.Fatalf("on chose %q, off %q: no far card, so the switch should not move the pick", on, off)
	}
}
