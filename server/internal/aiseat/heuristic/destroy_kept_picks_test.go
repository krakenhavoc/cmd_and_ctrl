package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// destroy_kept_picks_test.go is #8222's Config.DestroySeesKeptPicks: a
// destroy pick is worth what its controller pays to keep the creature.
// The board is cut down from bot120's windows (seeds 12012002 R8 and
// R10, 12012004 R9, 12012006 R6): an opponent's Yahenni, Undying
// Partisan with a creature to sacrifice, against a smaller creature at
// another seat.

func destroyBlindToSaves() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.DestroySeesKeptPicks = false
	return heuristic.NewWithConfig(c)
}

// keptPickTable is the bot (seat 0) with removal card in hand, seat 1
// with pick and its others, and seat 2 with a 3/3 Ogre.
func keptPickTable(t *testing.T, removal protocol.CardView, pick protocol.CardView, others ...protocol.CardView) (aiseat.Input, string, string) {
	t.Helper()
	ogre := creature(cardID(2), 2, "Ogre", 3, 3)
	bf := append([]protocol.CardView{pick, ogre}, others...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(removal)), newSeat(1, withHandCount(2)), newSeat(2, withHandCount(2))},
		withBattlefield(append(bf, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	atPick, atOgre := "Destroy "+pick.Name, "Destroy the Ogre"
	in := input(0, v, passMove(0),
		castMove(t, 0, removal.InstanceID, atPick, cardTarget(pick.InstanceID)),
		castMove(t, 0, removal.InstanceID, atOgre, cardTarget(ogre.InstanceID)))
	return in, atPick, atOgre
}

func vampireFodder() protocol.CardView {
	return asToken(creature(cardID(904), 1, "Vampire", 1, 1))
}

// 12012004 R9 and 12012006 R6: the destroy goes at what it can remove,
// not at a Yahenni its controller keeps for a 1/1 token.
func TestDestroyPassesAYahenniThatSavesItself(t *testing.T) {
	in, atYahenni, atOgre := keptPickTable(t, myGrip(cardID(20)), yahenni(), vampireFodder())
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	if got := chose(t, in, decide(t, destroyBlindToSaves(), in)); got != atYahenni {
		t.Errorf("with DestroySeesKeptPicks off the heuristic chose %q; the test no longer shows #8222", got)
	}
}

// With nothing to sacrifice, the save can't be paid and Yahenni is the
// pick again.
func TestDestroyTakesAYahenniWithNoFodder(t *testing.T) {
	in, atYahenni, _ := keptPickTable(t, myGrip(cardID(20)), yahenni())
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atYahenni {
		t.Errorf("the heuristic chose %q, want %q with nothing for Yahenni to sacrifice", got, atYahenni)
	}
}

// A save that costs mana is not free: the pick keeps its price.
func TestDestroyPriceIgnoresASaveThatCostsMana(t *testing.T) {
	y := yahenni()
	y.ActivatedAbilities[0].ManaCost = "{B}"
	in, atYahenni, _ := keptPickTable(t, myGrip(cardID(20)), y, vampireFodder())
	on, off := rankValue(t, noHoldRemoval(), in, atYahenni), rankValue(t, destroyBlindToSaves(), in, atYahenni)
	if on != off {
		t.Errorf("a {B} save: Yahenni priced %.3f with the switch, %.3f without; want the same", on, off)
	}
}

// An exile removes an indestructible creature (CR 702.12b), so the save
// takes nothing off its pick.
func TestExileKeepsItsPriceAtAYahenniThatSavesItself(t *testing.T) {
	in, atYahenni, _ := keptPickTable(t, myUnmaking(cardID(20)), yahenni(), vampireFodder())
	on, off := rankValue(t, noHoldRemoval(), in, atYahenni), rankValue(t, destroyBlindToSaves(), in, atYahenni)
	if on != off {
		t.Errorf("an exile at Yahenni priced %.3f with the switch, %.3f without; want the same", on, off)
	}
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atYahenni {
		t.Errorf("the heuristic chose %q, want the exile at Yahenni", got)
	}
}

// Selfless Spirit keeps its controller's 6/6 for the Spirit's own
// price: the destroy goes at the Ogre.
func TestDestroyPassesACreatureASelflessSpiritKeeps(t *testing.T) {
	big := creature(cardID(3), 1, "Wurm", 6, 6)
	in, atWurm, atOgre := keptPickTable(t, myGrip(cardID(20)), big, opponentsSpirit(cardID(5), 1))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	if got := chose(t, in, decide(t, destroyBlindToSaves(), in)); got != atWurm {
		t.Errorf("with DestroySeesKeptPicks off the heuristic chose %q; the test no longer shows #8222", got)
	}
}

// 12015000 R14: Enduring Curiosity comes back as an enchantment, so a
// destroy takes only its body.
func TestDestroyAtACreatureThatReturnsAsAnEnchantmentTakesItsBody(t *testing.T) {
	ec := creature(cardID(3), 1, "Enduring Curiosity", 4, 3)
	ec.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return it to the battlefield; it's an enchantment, not a creature",
		Purpose: &protocol.PurposeView{Fires: "self_dies", ReturnsSource: "noncreature"}, Dies: true}}
	in, atEC, _ := keptPickTable(t, myGrip(cardID(20)), ec)
	on, off := rankValue(t, noHoldRemoval(), in, atEC), rankValue(t, destroyBlindToSaves(), in, atEC)
	if !(on < off) {
		t.Errorf("a destroy at Enduring Curiosity priced %.3f, want below the old %.3f", on, off)
	}
}

// A creature that returns to the battlefield by itself (Bloodghast) keeps
// only IndestructibleShare of its price.
func TestDestroyAtACreatureThatReturnsByItself(t *testing.T) {
	bg := creature(cardID(3), 1, "Bloodghast", 4, 4)
	bg.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return it from your graveyard to the battlefield",
		Purpose: &protocol.PurposeView{ReturnsSource: "battlefield"}}}
	in, atBG, atOgre := keptPickTable(t, myGrip(cardID(20)), bg)
	on, off := rankValue(t, noHoldRemoval(), in, atBG), rankValue(t, destroyBlindToSaves(), in, atBG)
	if !(on < off) {
		t.Errorf("a destroy at a self-returning 4/4 priced %.3f, want below the old %.3f", on, off)
	}
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
}
