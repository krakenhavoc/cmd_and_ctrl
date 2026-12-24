package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_bin_test.go — #7643's audit: a look that puts one card into the
// hand and the rest into the graveyard prices what it bins as well.

const alchemyReason = "Forbidden Alchemy — put one of them into your hand and the rest into your graveyard"

// lookToHand is Forbidden Alchemy's pick over opts, the bot holding hand
// with bf beside its five Islands.
func lookToHand(t *testing.T, reason string, hand, bf []protocol.CardView, opts ...protocol.CardView) aiseat.Input {
	t.Helper()
	seat := newSeat(0, withHand(hand...), withLibrary(opts...))
	return pickOne(t, seat, append(islands(5), bf...), "end", libraryChoice("alchemy", reason, 1, 1, opts...))
}

// With a Reanimate in hand the look keeps the castable card and bins the
// eight-mana body it can bring back for one. Before, only the card taken
// was priced, so it took Griselbrand.
func TestALookThatBinsTheRestBinsTheReanimationTarget(t *testing.T) {
	grisel := creature(cardID(1), 0, "Griselbrand", 7, 7, withCost("{4}{B}{B}{B}{B}"), withAbilities("flying", "lifelink"))
	bolt := spell(cardID(2), 0, "Lightning Bolt", "{R}")
	bolt.TypeLine = "Instant"
	sign := spell(cardID(3), 0, "Arcane Signet", "{2}")
	sign.TypeLine = "Artifact"
	hand := []protocol.CardView{sorcery(cardID(21), 0, "Reanimate", "{B}", reanimateBack)}
	in := lookToHand(t, alchemyReason, hand, nil, grisel, bolt, sign)
	off := withConfig(func(c *heuristic.Config) { c.LookBinsByUse = false })
	if got := chose(t, in, decide(t, off, in)); got != "take Griselbrand" {
		t.Fatalf("switch off: the bot chose %q; the window no longer shows the miss", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "take Griselbrand" {
		t.Errorf("the bot took Griselbrand into its hand and binned the rest, with Reanimate in hand")
	}
}

// Nothing to reanimate and no graveyard use: the look still takes the
// better card, as it did before.
func TestALookThatBinsTheRestStillTakesTheBestCard(t *testing.T) {
	bolt := spell(cardID(2), 0, "Lightning Bolt", "{R}")
	bolt.TypeLine = "Instant"
	wrath := wrathOfGod(cardID(4), 0)
	opp := bigArmy(1, 3, 40)
	in := lookToHand(t, alchemyReason, nil, opp, bolt, wrath)
	want := chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.LookBinsByUse = false }), in))
	checkPick(t, in, heuristic.New(), want)
}

// A look whose rest go to the bottom is not a bin.
func TestALookToTheBottomIsNotABin(t *testing.T) {
	grisel := creature(cardID(1), 0, "Griselbrand", 7, 7, withCost("{4}{B}{B}{B}{B}"), withAbilities("flying", "lifelink"))
	bolt := spell(cardID(2), 0, "Lightning Bolt", "{R}")
	bolt.TypeLine = "Instant"
	hand := []protocol.CardView{sorcery(cardID(21), 0, "Reanimate", "{B}", reanimateBack)}
	in := lookToHand(t, "Impulse — put one of them into your hand and the rest on the bottom of your library in any order", hand, nil, grisel, bolt)
	want := chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.LookBinsByUse = false }), in))
	checkPick(t, in, heuristic.New(), want)
}

// Worldspine Wurm shuffles itself into its owner's library as soon as it
// is put into a graveyard, so with a Reanimate in hand Entomb takes a
// body that stays, and a look that bins the rest does not count binning
// the Wurm as setting up the reanimation.
func TestAGraveyardPickSeesTheWurmShuffleAway(t *testing.T) {
	wurm := creature(cardID(1), 0, "Worldspine Wurm", 15, 15, withCost("{8}{G}{G}{G}"), withAbilities("trample"))
	wurm.LeavesGraveyard = true
	wurm.GraveyardUses = 0
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2, withCost("{1}{G}"))
	hand := []protocol.CardView{sorcery(cardID(21), 0, "Reanimate", "{B}", reanimateBack)}
	off := withConfig(func(c *heuristic.Config) { c.GraveyardLeaversWorthless = false })

	in := searchToYard(t, "Entomb — put a card into your graveyard", nil, hand, nil, wurm, bear)
	if got := chose(t, in, decide(t, off, in)); got != "take Worldspine Wurm" {
		t.Fatalf("switch off: Entomb chose %q; the window no longer shows the miss", got)
	}
	checkPick(t, in, heuristic.New(), "take Grizzly Bears")

	// The look: the Wurm's bin is worth nothing, the Bear's is a target.
	stone := spell(cardID(3), 0, "Mind Stone", "{2}")
	stone.TypeLine = "Artifact"
	in = lookToHand(t, alchemyReason, hand, nil, wurm, stone)
	on := heuristic.New()
	if got := chose(t, in, decide(t, on, in)); got != chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.LookBinsByUse = false }), in)) {
		t.Errorf("a look over the Wurm and a rock chose %q, unlike the switch off: the Wurm's bin should be worth nothing", got)
	}
}

// With no reanimation in sight, binning a creature earns nothing, so the
// look's pick is the switch-off one: a castable creature left behind is
// not paid for as a target some day.
func TestALookWithoutReanimationDoesNotPayForBinnedCreatures(t *testing.T) {
	wurm := creature(cardID(1), 0, "Worldspine Wurm", 15, 15, withCost("{8}{G}{G}{G}"), withAbilities("trample"))
	wurm.LeavesGraveyard = true
	shep := creature(cardID(2), 0, "Nightmare Shepherd", 4, 4, withCost("{2}{B}{B}"), withAbilities("flying"))
	slime := sorcery(cardID(3), 0, "Convert to Slime", "{2}{B}{G}", nil)
	in := lookToHand(t, "Professor Onyx — put one of them into your hand and the rest into your graveyard", nil, nil, slime, wurm, shep)
	want := chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.LookBinsByUse = false }), in))
	checkPick(t, in, heuristic.New(), want)
}
