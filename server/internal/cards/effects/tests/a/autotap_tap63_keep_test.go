package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap63_keep_test.go — tap63 (#8507). #6690's Keep holds a
// utility land or rock back so its non-mana ability stays open. Keeping
// it back is worth something only while the sources the payment leaves
// could still activate that ability before the permanent would untap
// anyway: its mana cost, and a legal target. When they can't, the kept
// permanent is a plain source, and holding it back spent a coloured land,
// or one tap more, for nothing. Ordering only (#1212).

const (
	tap63HedronOracle    = "32263baa-d3f0-463f-92b3-4e9938476add"
	tap63GorgeOracle     = "e90a1381-c9c1-4f57-928c-5d19dc065274"
	tap63HallOracle      = "2fc070dc-f2f7-4648-8069-31d74790a39c"
	tap63CliffOracle     = "d7faa3c8-46cf-46b2-bfa4-89000307cf18"
	tap63MutavaultOracle = "6b3cc59a-7ea5-4eb5-9bf9-5a9c07f80e2b"
	tap63GavonyOracle    = "8a44e4e7-dfa2-427b-bbff-11c398fa60bb"
	tap63PassageOracle   = "f29dc596-2121-4421-8463-15f6c2e8b9b3"
)

// tap63Board seats a commander of colour identity `identity` (which
// can't be cast, so nothing is held) and puts `names` on seat 0's
// battlefield in order. It returns each permanent's id by position.
func tap63Board(t *testing.T, identity []string, names ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", identity)
	var ids []uuid.UUID
	for _, name := range names {
		switch name {
		case "Hedron Archive":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", tap63HedronOracle, false))
		case "Shivan Gorge":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Legendary Land", tap63GorgeOracle, false))
		case "Hall of Heliod's Generosity":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Legendary Land", tap63HallOracle, false))
		case "Clifftop Retreat":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap63CliffOracle, false))
		default:
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false))
		}
	}
	return g, me, ids
}

func tap63Cast(t *testing.T, g *game.Game, me *game.Player, cost string) {
	t.Helper()
	spell := effectstest.HandSpell(me, "Probe Sorcery", "Sorcery", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of %s: %v", cost, err)
	}
}

func tap63Want(t *testing.T, g *game.Game, names []string, ids []uuid.UUID, tapped ...bool) {
	t.Helper()
	for i, name := range names {
		assertTapped(t, g, ids[i], tapped[i], name)
	}
}

// Board 1: {2} from a Forest, a Swamp and Hedron Archive. Paid with the
// two lands, nothing is left for the Archive's {2}: the Archive alone
// pays, one tap, and both colours stay open.
func TestTap63HedronArchivePaysWhenNothingLeftFundsItsDraw(t *testing.T) {
	names := []string{"Forest", "Swamp", "Hedron Archive"}
	g, me, ids := tap63Board(t, []string{"B", "U", "G"}, names...)
	tap63Cast(t, g, me, "{2}")
	tap63Want(t, g, names, ids, false, false, true)
}

// Board 2: {2}{B} from two Swamps, a Mountain and Shivan Gorge. Paid with
// the Mountain and the Swamps, nothing is left for the Gorge's {2}{R}:
// the Gorge and the Swamps pay, and the Mountain's {R} stays open.
func TestTap63ShivanGorgePaysWhenNothingLeftFundsItsPing(t *testing.T) {
	names := []string{"Swamp", "Swamp", "Mountain", "Shivan Gorge"}
	g, me, ids := tap63Board(t, []string{"B", "R"}, names...)
	tap63Cast(t, g, me, "{2}{B}")
	tap63Want(t, g, names, ids, true, true, false, true)
}

// Board 3: {3} from a Mountain, a Plains, Hedron Archive and Clifftop
// Retreat. Paid with the three lands, nothing is left for the Archive:
// the Archive and one land pay, two taps, and both colours stay open.
func TestTap63HedronArchiveBesideACheckLand(t *testing.T) {
	names := []string{"Mountain", "Plains", "Hedron Archive", "Clifftop Retreat"}
	g, me, ids := tap63Board(t, []string{"R", "W"}, names...)
	tap63Cast(t, g, me, "{3}")
	assertTapped(t, g, ids[2], true, "Hedron Archive")
	untapped := 0
	for _, i := range []int{0, 1, 3} {
		if c, ok := effectstest.AangCardOnBF(g, ids[i]); ok && !c.Tapped {
			untapped++
		}
	}
	if untapped != 2 {
		t.Fatalf("%d lands left untapped, want 2: the Archive's {C}{C} pays two of the {3}", untapped)
	}
}

// Board 4: {1} from a Forest, two Plains, Hall of Heliod's Generosity and
// Hedron Archive, with no enchantment card in the graveyard. The Hall's
// ability has no target, so it pays the {1} and the Forest's {G} stays.
func TestTap63HallWithNoEnchantmentInTheGraveyardPays(t *testing.T) {
	names := []string{"Forest", "Plains", "Plains", "Hall of Heliod's Generosity", "Hedron Archive"}
	g, me, ids := tap63Board(t, []string{"G", "W"}, names...)
	tap63Cast(t, g, me, "{1}")
	tap63Want(t, g, names, ids, false, false, false, true, false)
}

// The guards: where the sources left can still fund the ability, the
// utility source stays back as #6690 has it.
func TestTap63KeepsHedronArchiveWhenTheLandsLeftFundIt(t *testing.T) {
	names := []string{"Forest", "Swamp", "Island", "Plains", "Hedron Archive"}
	g, me, ids := tap63Board(t, []string{"G", "W"}, names...)
	tap63Cast(t, g, me, "{2}")
	assertTapped(t, g, ids[4], false, "Hedron Archive")
}

func TestTap63KeepsHallWhenAnEnchantmentIsInTheGraveyard(t *testing.T) {
	names := []string{"Forest", "Plains", "Plains", "Hall of Heliod's Generosity"}
	g, me, ids := tap63Board(t, []string{"G", "W"}, names...)
	effectstest.P1g2Graveyard(me, "Enchantment", 1)
	tap63Cast(t, g, me, "{1}")
	assertTapped(t, g, ids[3], false, "Hall of Heliod's Generosity")
}

// A manland's animation has no {T} in its cost, but a tapped creature
// can neither attack nor block, so it needs the land untapped and its
// cost paid by other sources. Mutavault beside one Forest: paid with the
// Forest, nothing is left for the {1}, so Mutavault pays and the {G}
// stays open. Beside two lands one is left, and Mutavault stays back.
func TestTap63MutavaultPaysWhenNothingLeftAnimatesIt(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", []string{"G", "U"})
	forest := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	vault := effectstest.PushCatalogPermanent(g, me.ID, "Mutavault", "Land", tap63MutavaultOracle, false)
	tap63Cast(t, g, me, "{1}")
	assertTapped(t, g, vault, true, "Mutavault")
	assertTapped(t, g, forest, false, "Forest")
}

func TestTap63KeepsMutavaultWhenALandLeftAnimatesIt(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", []string{"G", "U"})
	effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	vault := effectstest.PushCatalogPermanent(g, me.ID, "Mutavault", "Land", tap63MutavaultOracle, false)
	tap63Cast(t, g, me, "{1}")
	assertTapped(t, g, vault, false, "Mutavault")
}

// Two futile sources: with only a Swamp beside them, Shivan Gorge's
// {2}{R} and Gavony Township's {2}{G}{W} can't be paid after a {2}
// either way. A {2} kept one of them back and spent the Swamp; ranked
// plain one at a time they only traded places. Both pay, and the {B}
// stays open.
func TestTap63TwoFutileUtilityLandsBothPay(t *testing.T) {
	names := []string{"Shivan Gorge", "Swamp", "Gavony Township"}
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", []string{"B", "G", "R", "W"})
	ids := []uuid.UUID{
		effectstest.PushCatalogPermanent(g, me.ID, names[0], "Legendary Land", tap63GorgeOracle, false),
		effectstest.PushCatalogPermanent(g, me.ID, names[1], "Basic Land — Swamp", "", false),
		effectstest.PushCatalogPermanent(g, me.ID, names[2], "Land", tap63GavonyOracle, false),
	}
	tap63Cast(t, g, me, "{2}")
	tap63Want(t, g, names, ids, true, false, true)
}

// A futile source the plan taps: {3} from Hedron Archive, Rogue's Passage
// and a Swamp, with no creature for the Passage to target. The Archive
// kept back would have only the Passage's {C} for its {2}, so both are
// plain sources: the Archive and the Passage pay, and the {B} stays.
func TestTap63HedronArchiveAndRoguesPassageWithNoCreaturePay(t *testing.T) {
	names := []string{"Hedron Archive", "Rogue's Passage", "Swamp"}
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", []string{"B", "W"})
	ids := []uuid.UUID{
		effectstest.PushCatalogPermanent(g, me.ID, names[0], "Artifact", tap63HedronOracle, false),
		effectstest.PushCatalogPermanent(g, me.ID, names[1], "Land", tap63PassageOracle, false),
		effectstest.PushCatalogPermanent(g, me.ID, names[2], "Basic Land — Swamp", "", false),
	}
	tap63Cast(t, g, me, "{3}")
	tap63Want(t, g, names, ids, true, true, false)
}
