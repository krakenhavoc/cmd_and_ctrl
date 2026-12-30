package game

import (
	"testing"
)

// autotap_tap127_held_alt_cost_test.go — #10278, the auto-tapper's half.
// Seed 15250802 stranded Baleful Mastery's {1}{B} (its alternative to the
// printed {3}{B}, CR 118.9) because the heuristic's mana keep locked a
// Plains and a Mountain: with those left out, Olivia's six mana could
// only come from the other six sources. These tests pin that the tapper
// itself, given no locks, already leaves a black source for the held
// card: the colour hold reads the printed {3}{B}'s {B}, which the {1}{B}
// shares. So the fix belongs to the keep (keep_mana.go, the pricing
// lane), not here.

func init() {
	board7247Mana["Luxury Suite"] = []string{"{B|R}"}
	board7247Mana["Smoldering Marsh"] = []string{"{B|R}"}
}

const testTap127Mastery = "test-tap127-baleful-mastery"

// pushTap127Mastery puts Baleful Mastery in hand with its {1}{B}
// alternative.
func pushTap127Mastery(t *testing.T, p *Player) {
	t.Helper()
	withCatalogAlternativeCosts(t, altCostFor(testTap127Mastery, AlternativeCost{
		Key: "baleful-mastery", Label: "Pay {1}{B} rather than pay this spell's mana cost", ManaCost: "{1}{B}",
	}))
	c := NewCard("Baleful Mastery", p.ID)
	c.TypeLine, c.ManaCost, c.OracleID = "Instant", "{3}{B}", testTap127Mastery
	p.Hand.PushTop(c)
}

// Seed 15250802 seq 1515 (otc-most-wanted at 3 life), with no locked
// sources: Olivia, Opulent Outlaw {3}{R}{W}{B} from Command Tower, Swamp,
// Plains, three Mountains, Luxury Suite and Smoldering Marsh, with Baleful
// Mastery held. Six of the eight pay; the two left must be a black source
// and one more, or the held answer is stranded.
func TestAutoTapKeepsAHeldCardsAlternativeManaCost(t *testing.T) {
	g, p, _ := board7247(t, "Command Tower,Swamp,Plains,Mountain,Mountain,Mountain,Luxury Suite,Smoldering Marsh")
	pushTap127Mastery(t, p)
	if n := pay7247(t, g, p, "{3}{R}{W}{B}"); n != 6 {
		t.Errorf("tapped %d permanents, want 6", n)
	}
	wantStillPays7247(t, g, p, "{1}{B}")
}

// The printed cost still comes first: beside a two-mana cast the four
// sources {3}{B} needs stay.
func TestAutoTapStillKeepsAHeldCardsPrintedCostWhenItFits(t *testing.T) {
	g, p, _ := board7247(t, "Forest,Swamp,Plains,Mountain,Mountain,Mountain,Luxury Suite")
	pushTap127Mastery(t, p)
	if n := pay7247(t, g, p, "{1}{G}"); n != 2 {
		t.Errorf("tapped %d permanents, want 2", n)
	}
	wantStillPays7247(t, g, p, "{3}{B}")
}

// tap127 audit, the hybrid check: Kiora, Behemoth Beckoner {2}{G/U}
// beside a held Cankerbloom {1}{G}, with Nissa, Who Shakes the World out
// (a Forest taps for {G}{G}), a Forest, an Island, a Swamp and a Thought
// Vessel. The Island pays {G/U} and the Swamp and the Vessel the {2}, so
// the Forest stays for the held card. (In seed 1275101's game, turn 28,
// Thrummingbird {1}{U} was held too, so leaving the Island instead kept
// one held card either way, and the engine's choice there was a tie.)
func TestAutoTapPaysAHybridPipWithTheIslandBesideAHeldGreenCard(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	const nissa = "test-tap127-nissa"
	withCatalogManaTriggers(t, func(key string) []ManaTrigger {
		if key != nissa {
			return nil
		}
		return []ManaTrigger{{
			Label: "Nissa, Who Shakes the World — add an additional {G}",
			AppliesTo: func(prod ManaProduced, source *Card, _ *Game) bool {
				return prod.Controller == source.Controller && prod.Source.IsLand() && prod.Source.HasSubtype("Forest")
			},
			Produced: func(ManaProduced, *Card, *Game) string { return "{G}" },
		}}
	})
	advanceTo(t, g, StepPrecombatMain)
	// An enchantment stands in for the planeswalker, which a stub with no
	// loyalty would lose to state-based actions.
	pushPlannerSource(g, me, "Nissa, Who Shakes the World", "Legendary Enchantment", nissa)
	forest := pushForest(g, me)
	pushLandFor(g, me, "Island", "Basic Land — Island")
	pushLandFor(g, me, "Swamp", "Basic Land — Swamp")
	pushPlannerSource(g, me, "Thought Vessel", "Artifact", "", tapAbility("{C}"))
	me.Hand.Cards = nil
	pushHandSpell(me, "Cankerbloom", "Creature — Phyrexian Fungus", "{1}{G}")
	kiora := pushHandSpell(me, "Kiora, Behemoth Beckoner", "Legendary Planeswalker — Kiora", "{2}{G/U}")
	if !topUpPays(g, me.ID, costFor(t, "{2}{G/U}{1}{G}")) {
		t.Fatal("the board should pay both together")
	}

	castHeld(t, g, me, kiora)
	if isTapped(t, g, forest) {
		t.Error("the Forest was tapped; the held Cankerbloom needs its {G}")
	}
	if !topUpPays(g, me.ID, costFor(t, "{1}{G}")) {
		t.Error("the payment leaves nothing that pays the held {1}{G}")
	}
}
