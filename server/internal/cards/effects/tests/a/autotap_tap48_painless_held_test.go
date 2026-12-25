package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap48_painless_held_test.go — tap48: the held-cards judge
// counted a held card payable whether what was left paid it for life or
// not, so of two payments that cost no life now it could take the one
// that makes the held card cost life later.

const (
	tap48RiverOracle    = "857febd9-cdd7-4f8e-a852-d88084b0cfbc" // Underground River
	tap48HeathOracle    = "42bf259d-4bb9-49c3-b4ec-223dca62f4d6" // Fetid Heath
	tap48HierarchOracle = "98aa9424-5912-4bd6-9300-b3972a31d8af" // Noble Hierarch
)

func tap48Push(g *game.Game, me *game.Player, name, typeLine, oracle string) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
}

// The Island pays the {1}, and the Swamp then funds Fetid Heath's {B}{B}
// for the held card. Fetid Heath's {C} left only the Swamp and the
// River's {B}, 1 damage.
func TestAutoTapKeepsAFilterLandForAHeldCardOverAPainland(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	island := tap48Push(g, me, "Island", "Basic Land — Island", "")
	river := tap48Push(g, me, "Underground River", "Land", tap48RiverOracle)
	heath := tap48Push(g, me, "Fetid Heath", "Land", tap48HeathOracle)
	tap48Push(g, me, "Swamp", "Basic Land — Swamp", "")
	held := effectstest.HandSpell(me, "Held", "Instant", "{B}{B}")
	spell := effectstest.HandSpell(me, "Spell", "Sorcery", "{1}")
	tap44Cast(t, g, me, spell, "the {1}")
	assertTapped(t, g, island, true, "Island")
	assertTapped(t, g, heath, false, "Fetid Heath")
	assertTapped(t, g, river, false, "Underground River")
	effectstest.ResolveTopOfStack(t, g)
	me.ManaPool = game.ManaPool{}
	before := me.Life
	tap44Cast(t, g, me, held, "the held {B}{B}")
	if me.Life != before {
		t.Errorf("the held {B}{B} cost %d life, want 0", before-me.Life)
	}
}

// Guard: a Keep source still outranks a held card's later life (#6690;
// the owner's question on #8184). The Mountain pays the {1} and Noble
// Hierarch stays untapped, so the held {R} costs a point of life from
// City of Brass, as on develop.
func TestAutoTapStillKeepsTheManaCreatureOverAHeldCardsLaterLife(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	city := tap48Push(g, me, "City of Brass", "Land", cityOfBrassOracle)
	hierarch := tap48Push(g, me, "Noble Hierarch", "Creature — Human Druid", tap48HierarchOracle)
	mountain := tap48Push(g, me, "Mountain", "Basic Land — Mountain", "")
	effectstest.HandSpell(me, "Held", "Instant", "{R}")
	tap44Cast(t, g, me, effectstest.HandSpell(me, "Spell", "Sorcery", "{1}"), "the {1}")
	assertTapped(t, g, mountain, true, "Mountain")
	assertTapped(t, g, hierarch, false, "Noble Hierarch")
	assertTapped(t, g, city, false, "City of Brass")
}

// Guard: with nothing held, the same.
func TestAutoTapStillKeepsTheManaCreatureWithNothingHeld(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	tap48Push(g, me, "City of Brass", "Land", cityOfBrassOracle)
	hierarch := tap48Push(g, me, "Noble Hierarch", "Creature — Human Druid", tap48HierarchOracle)
	mountain := tap48Push(g, me, "Mountain", "Basic Land — Mountain", "")
	tap44Cast(t, g, me, effectstest.HandSpell(me, "Spell", "Sorcery", "{1}"), "the {1}")
	assertTapped(t, g, mountain, true, "Mountain")
	assertTapped(t, g, hierarch, false, "Noble Hierarch")
}

// Guard: no life is spent now to save life later (heldThrift). With only
// City of Brass and a Mountain, the {1} is paid with the Mountain for no
// life, and the City pays the held {R}: the same life over both casts.
func TestAutoTapSpendsNoLifeNowToSaveLifeLater(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	city := tap48Push(g, me, "City of Brass", "Land", cityOfBrassOracle)
	mountain := tap48Push(g, me, "Mountain", "Basic Land — Mountain", "")
	held := effectstest.HandSpell(me, "Held", "Instant", "{R}")
	spell := effectstest.HandSpell(me, "Spell", "Sorcery", "{1}")
	before := me.Life
	tap44Cast(t, g, me, spell, "the {1}")
	if me.Life != before {
		t.Errorf("the {1} cost %d life, want 0", before-me.Life)
	}
	assertTapped(t, g, mountain, true, "Mountain")
	assertTapped(t, g, city, false, "City of Brass")
	effectstest.ResolveTopOfStack(t, g)
	me.ManaPool = game.ManaPool{}
	tap44Cast(t, g, me, held, "the held {R}")
}
