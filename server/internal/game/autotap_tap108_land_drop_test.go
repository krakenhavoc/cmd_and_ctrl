package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap108_land_drop_test.go — #10045 (tap108, found by tap109). A
// held card counts as payable with one land from hand played first while
// the land drop is open (#6777), so a split that keeps its colour on the
// battlefield tied with one that leaves the colour only to the unplayed
// land, and the planner kept whichever it met first.

const (
	testTap108UR  = "test-10045-ur-dual"
	testTap108RG  = "test-10045-rg-dual"
	testTap108Any = "test-10045-any-colour-land"
)

// tap108Promise is wide table 2, game 10911004, round 9, seq 1862, as the
// move was sent: Promise of Loyalty {4}{W} from Forest, two Mountains,
// two Islands, Sulfur Falls, two Plains and Cinder Glade, with both
// Islands and a Plains locked for Kami of the Crescent Moon {U}{U} and
// Swords to Plowshares {W}, and Rites of Flourishing {2}{G} held
// besides. With `land`, City of Brass is in hand and the land drop open.
func tap108Promise(t *testing.T, land bool) (g *Game, p *Player, glade, falls uuid.UUID, locked []uuid.UUID) {
	t.Helper()
	g, p = tap105Table(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap108UR:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|R}", Label: "Add {U} or {R}"}}
		case testTap108RG:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}"}}
		case testTap108Any:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
		}
		return nil
	})
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap105Forest)
	for range 2 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap105Mountain)
	}
	for range 2 {
		locked = append(locked, pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap105Island))
	}
	falls = pushBattlefieldForTest(g, p.ID, "Sulfur Falls", "Land", testTap108UR)
	locked = append(locked, pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap105Plains))
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap105Plains)
	glade = pushBattlefieldForTest(g, p.ID, "Cinder Glade", "Land", testTap108RG)
	pushHandSpell(p, "Kami of the Crescent Moon", "Legendary Creature — Spirit", "{U}{U}")
	pushHandSpell(p, "Rites of Flourishing", "Enchantment", "{2}{G}")
	pushHandSpell(p, "Swords to Plowshares", "Instant", "{W}")
	if land {
		c := NewCard("City of Brass", p.ID)
		c.TypeLine = "Land"
		c.OracleID = testTap108Any
		p.Hand.PushTop(c)
	}
	return g, p, glade, falls, locked
}

// The board as filed: with City of Brass to play, Cinder Glade was tapped
// over Sulfur Falls, so Rites of Flourishing's {G} was left to the land
// drop. Sulfur Falls taps instead, and Cinder Glade keeps Rites payable
// from the battlefield beside the locks.
func TestAutoTapPromiseKeepsCinderGladeOverTheLandDrop(t *testing.T) {
	g, p, glade, falls, locked := tap108Promise(t, true)
	if err := castLockedAutoTapped(g, p, "{4}{W}", locked...); err != nil {
		t.Fatalf("auto-tapped {4}{W}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Sulfur Falls": falls},
		map[string]uuid.UUID{"Cinder Glade": glade, "a locked Island": locked[0], "the other locked Island": locked[1], "the locked Plains": locked[2]})
}

// The guard: with no land in hand, the split already kept Cinder Glade.
func TestAutoTapPromiseWithNoLandInHandKeepsCinderGlade(t *testing.T) {
	g, p, glade, falls, locked := tap108Promise(t, false)
	if err := castLockedAutoTapped(g, p, "{4}{W}", locked...); err != nil {
		t.Fatalf("auto-tapped {4}{W}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Sulfur Falls": falls},
		map[string]uuid.UUID{"Cinder Glade": glade, "the locked Plains": locked[2]})
}
