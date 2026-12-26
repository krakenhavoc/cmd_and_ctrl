package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_valakut_linked_impulse_8460_test.go — #8460:
// Valakut Exploration's landfall "exile the top card of your library. You
// may play that card for as long as it remains exiled" is a linked
// impulse exile, written as a closure, so #8129's footprint never
// reached it and every land drop beside another landfall row asked
// ("The game can't yet compare Valakut Exploration's trigger with the
// others"): beside Courser of Kruphix's gain and Evolution Sage's
// proliferate in trig71's arena games (seed 7172004, T5–T7). Proliferate
// has no footprint of its own, so those batches still ask, naming the
// Sage; the board here is Courser and Rampaging Baloths.

const (
	t71ValakutOracle = "d6861319-ae16-4e6c-af87-a264f667d694"
	t71IcetillOracle = "109cdefd-e8cc-4ac7-b6ba-2cfdef8d780f"
	t71BalothsOracle = "2d3e6549-6cc6-434f-a189-ba3b55e64c34"
)

// t71ValakutLandDrop is Valakut Exploration and the landfall rows named
// under the active player, three cards on top of the library, and a
// land played from hand.
func t71ValakutLandDrop(t *testing.T, others ...[3]string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Valakut Exploration", "Enchantment", t71ValakutOracle, false)
	for _, o := range others {
		effectstest.PushCatalogPermanent(g, me.ID, o[0], o[1], o[2], false)
	}
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	return g, me
}

// Courser's life and the Baloths' Beast touch nothing the exile does,
// and neither landfall row sees a Beast enter: every order is the same
// game.
func TestValakutExplorationBesideOtherLandfallDoesNotAsk(t *testing.T) {
	g, me := t71ValakutLandDrop(t,
		[3]string{"Courser of Kruphix", "Enchantment Creature — Centaur", effectstest.CourserOracle},
		[3]string{"Rampaging Baloths", "Creature — Beast", t71BalothsOracle},
	)
	life := me.Life
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := exiledBy(g, me); got != 1 {
		t.Errorf("%d cards exiled off the library, want 1", got)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Courser's +1", life, me.Life)
	}
	if got := effectstest.CountOnBattlefield(g, "Beast", me.ID); got != 1 {
		t.Errorf("%d Beasts, want the Baloths' one", got)
	}
}

// Icetill Explorer mills the same library: which card is milled and
// which exiled depends on the order, so it still asks.
func TestValakutExplorationBesideAMillOfTheSameLibraryStillAsks(t *testing.T) {
	g, _ := t71ValakutLandDrop(t,
		[3]string{"Icetill Explorer", "Creature — Human Scout", t71IcetillOracle},
	)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Valakut Exploration's exile beside Icetill Explorer's mill did not ask")
	}
}
