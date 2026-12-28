package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap76_float_costed_test.go — tap76, #8734's costed rows. tap74's
// float step (floatOneMoreLocked) taps one more source so that a bounce
// land's spare mana floats for a held card. A costed source makes two mana
// the same way: a filter land funded by a land, or a Signet funded by
// another Signet. Boards from tap74's probe over real deck lists.

const (
	orzhovSignetTap76Oracle  = "de3dcb5d-775a-479f-99f5-d1883ed9b1b5"
	simicSignetTap76Oracle   = "44503105-3e13-408d-a44f-37d503c61d72"
	borosSignetTap76Oracle   = "41c84665-1f99-40ab-aaca-1188649eb263"
	godlessShrineTap76Oracle = "73864fcc-1bde-4bc0-831e-2b93e546e417"
)

var (
	tap76Vantage = tap74Source{"Inspiring Vantage", "Land", effectstest.B13InspiringVantageOracle}
	tap76Prairie = tap74Source{"Rugged Prairie", "Land", effectstest.B02cRuggedPrairieOracle}
	tap76Shrine  = tap74Source{"Godless Shrine", "Land — Plains Swamp", godlessShrineTap76Oracle}
	tap76Orzhov  = tap74Source{"Orzhov Signet", "Artifact", orzhovSignetTap76Oracle}
	tap76Simic   = tap74Source{"Simic Signet", "Artifact", simicSignetTap76Oracle}
	tap76Boros   = tap74Source{"Boros Signet", "Artifact", borosSignetTap76Oracle}
)

// boros-voltron's board (probe trial 5442): Selfless Spirit's {1}{W} with
// Danitha's {2}{W} held. Inspiring Vantage funds Rugged Prairie for
// {W}{W}; Mind Stone pays the {1}, a {W} floats, and Sol Ring's two make
// Danitha's {2}.
func TestAutoTapFloatsAFilterLandsSpareForAHeldCard(t *testing.T) {
	g, me, ids := tap74Board(t, tap76Vantage, tap76Prairie, tap74MindStone, tap74SolRing)
	spirit := effectstest.HandCardOf(g, me, "Selfless Spirit", "Creature — Spirit Cleric", "{1}{W}", "")
	danitha := effectstest.HandCardOf(g, me, "Danitha, Sword of Hope", "Legendary Creature — Human Knight", "{2}{W}", "")
	if err := g.CastSpell(me.ID, spirit, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Selfless Spirit: %v", err)
	}
	if tap74Tapped(g, ids["Sol Ring"]) {
		t.Error("Sol Ring was tapped for Selfless Spirit: Danitha has no {2} left")
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, danitha) {
		t.Fatalf("Danitha is not offered after Selfless Spirit resolves (pool %v)", me.ManaPool)
	}
	if err := g.CastSpell(me.ID, danitha, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Danitha: %v", err)
	}
}

// dragon-hoard's board (probe trial 806): Sylvan Library's {1}{G} with
// Swords to Plowshares held. Godless Shrine funds Orzhov Signet, whose {B}
// funds Simic Signet: {G}{U} pay, and Orzhov's {W} floats for Swords.
func TestAutoTapFloatsASignetChainsSpareForAHeldCard(t *testing.T) {
	g, me, _ := tap74Board(t, tap76Shrine, tap76Simic, tap76Orzhov, tap76Boros)
	library := effectstest.HandCardOf(g, me, "Sylvan Library", "Enchantment", "{1}{G}", "")
	swords := effectstest.HandCardOf(g, me, "Swords to Plowshares", "Instant", "{W}", "")
	if err := g.CastSpell(me.ID, library, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Sylvan Library: %v", err)
	}
	if !tap74Offered(g, me, swords) {
		t.Fatalf("Swords to Plowshares is not offered after Sylvan Library (pool %v)", me.ManaPool)
	}
}

// Guard: with nothing held, the Vantage-funded Prairie pays {1}{W} alone,
// and Mind Stone and Sol Ring stay up.
func TestAutoTapPaysWithAFundedFilterLandAloneWithNothingHeld(t *testing.T) {
	g, me, ids := tap74Board(t, tap76Vantage, tap76Prairie, tap74MindStone, tap74SolRing)
	spirit := effectstest.HandCardOf(g, me, "Selfless Spirit", "Creature — Spirit Cleric", "{1}{W}", "")
	if err := g.CastSpell(me.ID, spirit, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Selfless Spirit: %v", err)
	}
	if me.ManaPool.Total() != 0 || tap74Tapped(g, ids["Sol Ring"]) {
		t.Errorf("pool %v, Sol Ring tapped %v: with nothing held nothing floats", me.ManaPool, tap74Tapped(g, ids["Sol Ring"]))
	}
}

// Guard: on an opponent's turn a held sorcery-speed creature can't use
// mana floated now, so an instant's {1}{W} floats nothing.
func TestAutoTapFloatsNoFilterSpareForAHeldCardOfALaterStep(t *testing.T) {
	g, me, _ := tap74Board(t, tap76Vantage, tap76Prairie, tap74MindStone, tap74SolRing)
	effectstest.AdvanceToMainOf(t, g, 1)
	trick := effectstest.HandCardOf(g, me, "Test Trick", "Instant", "{1}{W}", "")
	effectstest.HandCardOf(g, me, "Danitha, Sword of Hope", "Legendary Creature — Human Knight", "{2}{W}", "")
	if err := g.CastSpell(me.ID, trick, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("trick: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v: Danitha can't be cast before the pool empties", me.ManaPool)
	}
}

// Guard: with nothing held, the Signet chain is not lengthened to float.
func TestAutoTapFloatsNoSignetSpareWithNothingHeld(t *testing.T) {
	g, me, _ := tap74Board(t, tap76Shrine, tap76Simic, tap76Orzhov, tap76Boros)
	library := effectstest.HandCardOf(g, me, "Sylvan Library", "Enchantment", "{1}{G}", "")
	if err := g.CastSpell(me.ID, library, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Sylvan Library: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v: with nothing held nothing floats", me.ManaPool)
	}
}

// Guard: a white land left untapped pays the held Swords, so the chain
// is not lengthened and nothing floats.
func TestAutoTapFloatsNoSignetSpareWhenAPlainsPaysTheHeldCard(t *testing.T) {
	g, me, ids := tap74Board(t, tap76Shrine, tap76Simic, tap76Orzhov, tap76Boros, tap74Source{"Plains", "Basic Land — Plains", ""})
	swordsLeft := func() bool { return !tap74Tapped(g, ids["Plains"]) || !tap74Tapped(g, ids["Godless Shrine"]) }
	library := effectstest.HandCardOf(g, me, "Sylvan Library", "Enchantment", "{1}{G}", "")
	effectstest.HandCardOf(g, me, "Swords to Plowshares", "Instant", "{W}", "")
	if err := g.CastSpell(me.ID, library, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Sylvan Library: %v", err)
	}
	if me.ManaPool.Total() != 0 || tap74Tapped(g, ids["Orzhov Signet"]) || !swordsLeft() {
		t.Errorf("pool %v, Orzhov tapped %v, a white land left %v: a land pays Swords, so nothing floats",
			me.ManaPool, tap74Tapped(g, ids["Orzhov Signet"]), swordsLeft())
	}
}

// Guard: a held card the float can't make castable either (a {B}{B}
// beside the chain) lengthens nothing.
func TestAutoTapFloatsNoSignetSpareThatPaysNothingHeld(t *testing.T) {
	g, me, _ := tap74Board(t, tap76Shrine, tap76Simic, tap76Orzhov, tap76Boros)
	library := effectstest.HandCardOf(g, me, "Sylvan Library", "Enchantment", "{1}{G}", "")
	effectstest.HandCardOf(g, me, "Test Doom", "Instant", "{B}{B}{B}", "")
	if err := g.CastSpell(me.ID, library, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Sylvan Library: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v: no float pays {B}{B}{B}", me.ManaPool)
	}
}
