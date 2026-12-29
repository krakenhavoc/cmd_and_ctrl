package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap105_held_sorcery_test.go — #9973 (tap105). In the payer's
// own main phase, with nothing reserved, a cast was paid so that a
// sorcery-speed card still in hand could no longer be cast, where another
// split of the same untapped sources pays the cast and keeps it castable.

const (
	testTap105Swamp    = "test-9973-swamp"
	testTap105Island   = "test-9973-island"
	testTap105Forest   = "test-9973-forest"
	testTap105Plains   = "test-9973-plains"
	testTap105Mountain = "test-9973-mountain"
	testTap105RW       = "test-9973-rw-dual"
	testTap105WB       = "test-9973-wb-dual"
)

func tap105Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap105Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testTap105Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap105Forest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap105Plains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		case testTap105Mountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testTap105RW:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|W}", Label: "Add {R} or {W}"}}
		case testTap105WB:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}"}}
		}
		return nil
	})
	return g, p
}

func tap105Swamps(g *Game, p *Player, n int) []uuid.UUID {
	out := make([]uuid.UUID, n)
	for i := range out {
		out[i] = pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap105Swamp)
	}
	return out
}

// castLockedAutoTapped casts a spell of `cost` auto-tapped with `locked`
// as the cast's LockedSources, as the bot's move asks (keep_mana.go).
func castLockedAutoTapped(g *Game, p *Player, cost string, locked ...uuid.UUID) error {
	id := pushTypedCardToHandWithCost(p, "Spell "+cost, "Creature", cost)
	return g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true, LockedSources: locked})
}

// tap105Stockpile is T6, game 15110602, turn 10, as the move was sent:
// Kamber, the Plunderer {3}{B} from Clifftop Retreat, Isolated Chapel, a
// Plains, two Mountains and two Swamps, with a Swamp and the Plains
// locked for the plan's Predators' Hour {1}{B}, and Glittering Stockpile
// {2}{R} and Alchemist's Talent {3}{R} in hand besides.
func tap105Stockpile(t *testing.T, held bool) (g *Game, p *Player, red []uuid.UUID, swamp, plains uuid.UUID) {
	t.Helper()
	g, p = tap105Table(t)
	clifftop := pushBattlefieldForTest(g, p.ID, "Clifftop Retreat", "Land", testTap105RW)
	swamps := tap105Swamps(g, p, 1)
	pushBattlefieldForTest(g, p.ID, "Isolated Chapel", "Land", testTap105WB)
	plains = pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap105Plains)
	m1 := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap105Mountain)
	m2 := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap105Mountain)
	swamp = tap105Swamps(g, p, 1)[0]
	_ = swamps
	pushHandSpell(p, "Predators' Hour", "Sorcery", "{1}{B}")
	if held {
		pushHandSpell(p, "Alchemist's Talent", "Enchantment — Class", "{3}{R}")
		pushHandSpell(p, "Glittering Stockpile", "Artifact — Treasure", "{2}{R}")
	}
	return g, p, []uuid.UUID{clifftop, m1, m2}, swamp, plains
}

// The board as filed: the locks stay untapped, and a red source is left
// beside them, so Glittering Stockpile stays castable in Predators'
// Hour's place.
func TestAutoTapKamberLeavesARedSourceBesideTheLockedReserve(t *testing.T) {
	g, p, red, swamp, plains := tap105Stockpile(t, true)
	if err := castLockedAutoTapped(g, p, "{3}{B}", swamp, plains); err != nil {
		t.Fatalf("auto-tapped {3}{B}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"the locked Swamp": swamp, "the locked Plains": plains})
	left := 0
	for _, id := range red {
		if !tappedForTest(g, id) {
			left++
		}
	}
	if left != 1 {
		t.Errorf("%d red sources left untapped, want 1 for Glittering Stockpile {2}{R}", left)
	}
}

// The guard: with no red card held, nothing asks for a red source, and
// the payment still pays from four of the five unlocked sources.
func TestAutoTapKamberWithNoRedCardHeldStillPaysFromTheUnlocked(t *testing.T) {
	g, p, _, swamp, plains := tap105Stockpile(t, false)
	if err := castLockedAutoTapped(g, p, "{3}{B}", swamp, plains); err != nil {
		t.Fatalf("auto-tapped {3}{B}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"the locked Swamp": swamp, "the locked Plains": plains})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// T3, game 15110302, turn 7, as the move was sent: Gonti, Canny
// Acquisitor {2}{B}{G}{U} from three Swamps, three Islands and two
// Forests, with no land in hand, one Island locked for Slither Blade
// {U}, and Nashi, Moon Sage's Scion {1}{B}{B} and Lobelia {2}{B} held
// besides. Two Swamps left beside the locked Island pay any one of the
// three; a Swamp and an Island pay only Slither Blade or Lobelia.
func tap105Gonti(t *testing.T, nashi bool) (g *Game, p *Player, swamps []uuid.UUID, lock uuid.UUID) {
	t.Helper()
	g, p = tap105Table(t)
	swamps = tap105Swamps(g, p, 3)
	lock = pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap105Island)
	for range 2 {
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap105Island)
	}
	for range 2 {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap105Forest)
	}
	if nashi {
		pushHandSpell(p, "Nashi, Moon Sage's Scion", "Legendary Creature — Rat Ninja", "{1}{B}{B}")
	}
	pushHandSpell(p, "Lobelia, Defender of Bag End", "Legendary Creature — Halfling Citizen", "{2}{B}")
	pushHandSpell(p, "Slither Blade", "Creature — Snake Rogue", "{U}")
	return g, p, swamps, lock
}

func TestAutoTapGontiKeepsTwoSwampsBesideTheLockedIslandForNashi(t *testing.T) {
	g, p, swamps, lock := tap105Gonti(t, true)
	if err := castLockedAutoTapped(g, p, "{2}{B}{G}{U}", lock); err != nil {
		t.Fatalf("auto-tapped {2}{B}{G}{U}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"the locked Island": lock})
	untapped := 0
	for _, id := range swamps {
		if !tappedForTest(g, id) {
			untapped++
		}
	}
	if untapped != 2 {
		t.Errorf("%d Swamps left untapped, want 2 for Nashi's {1}{B}{B}", untapped)
	}
}
