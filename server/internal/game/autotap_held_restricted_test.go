package game

import "testing"

// autotap_held_restricted_test.go — #7676: restricted mana is mana left
// for a held card its restriction admits, and for no other.

// restrictedPayment pays `cost` for a spell of the given type from the
// named basics and one restricted land, with `held` (name, type line and
// cost) in hand, in both orders of the battlefield.
func restrictedPayment(t *testing.T, land string, shape []ManaAbilityShape, basics []string, held [][3]string, typeLine, cost string, want ...string) {
	t.Helper()
	for _, landFirst := range []bool{false, true} {
		g, p := heldTimingBoard(t, true)
		if landFirst {
			pushIntrinsicPermanent(g, p, land, "Land", shape, nil)
		}
		pushLands(t, g, p, basics...)
		if !landFirst {
			pushIntrinsicPermanent(g, p, land, "Land", shape, nil)
		}
		for _, h := range held {
			pushHandSpell(p, h[0], h[1], h[2])
		}
		if got := paidLands(t, g, p, typeLine, cost); !sameNames(got, want...) {
			t.Errorf("%s first=%v: tapped %v, want %v", land, landFirst, got, want)
		}
	}
}

var (
	heldGuide = [3]string{"Goblin Guide", "Creature — Goblin Scout", "{R}"}
	heldBolt  = [3]string{"Lightning Bolt", "Instant", "{R}"}
	heldElves = [3]string{"Llanowar Elves", "Creature — Elf Druid", "{G}"}
	heldElf2  = [3]string{"Elvish Mystic", "Creature — Elf Druid", "{G}"}
)

const ziggurat = "Ancient Ziggurat"

// The issue's first board: Delver of Secrets {U} from two Islands and
// Ancient Ziggurat. An Island pays, and the Ziggurat casts Goblin Guide.
func TestAutoTapLeavesZigguratForAHeldCreature(t *testing.T) {
	restrictedPayment(t, ziggurat, zigguratShape(), []string{"Island", "Island"},
		[][3]string{heldGuide}, "Creature — Human Wizard", "{U}", "Island")
}

// The issue's second board: Think Twice {1}{U} with Lightning Bolt and two
// green creatures held. The Ziggurat casts a creature, so the Forest can
// go and the Mountain stays for the Bolt.
func TestAutoTapCountsZigguratForTheHeldCreaturesBesideABolt(t *testing.T) {
	restrictedPayment(t, ziggurat, zigguratShape(), []string{"Island", "Forest", "Mountain"},
		[][3]string{heldBolt, heldElves, heldElf2}, "Instant", "{1}{U}", "Island", "Forest")
}

// The guards: with nothing held, or only an instant the Ziggurat can't
// cast, it still pays for the creature first (#7325).
func TestAutoTapStillSpendsZigguratFirstWithNothingItCouldCast(t *testing.T) {
	for _, held := range [][][3]string{nil, {heldBolt}} {
		restrictedPayment(t, ziggurat, zigguratShape(), []string{"Island", "Island"},
			held, "Creature — Human Wizard", "{U}", ziggurat)
	}
}

// Cavern of Souls: its coloured mana is left for a held creature of the
// chosen type. For a creature of another type, or a card that is no
// creature, it is worth its {C}, and the Island stays for Opt.
func TestAutoTapLeavesCavernForAHeldCreatureOfItsType(t *testing.T) {
	opt := [3]string{"Opt", "Instant", "{U}"}
	for _, tc := range []struct {
		tribe string
		held  [][3]string
		want  string
	}{
		{"Goblin", [][3]string{heldGuide}, "Island"},
		{"Elf", [][3]string{heldGuide, opt}, "Cavern of Souls"},
		{"", [][3]string{heldGuide, opt}, "Cavern of Souls"},
		{"Goblin", [][3]string{heldBolt, opt}, "Cavern of Souls"},
	} {
		t.Run(tc.tribe+" "+tc.held[0][0], func(t *testing.T) {
			restrictedPayment(t, "Cavern of Souls", cavernShape(tc.tribe), []string{"Island"},
				tc.held, "Artifact", "{1}", tc.want)
		})
	}
}
