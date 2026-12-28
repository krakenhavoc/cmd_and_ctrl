package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	copyTextTyphon   = "f62784c0-9c67-4a05-a09b-aabf03a9390f"
	copyTextChimera  = "fe983088-6e0d-4544-90bd-f5ebb95c3418"
	copyTextOverlord = "4669e8c7-fc37-4b97-9cb7-8d29b43d9176"
	copyTextEssence  = "9d105f83-583d-438b-8f26-b39e818ed295"
	copyTextMystic   = "491dc110-b459-412e-8a0b-45e5744ee8d1"
)

// copyTextEntry is one creature spell cast in a way its own text reads, that
// enters as a copy of another creature.
type copyTextEntry struct {
	name, typeLine, cost, oracle string
	// altCost is the alternative cost paid; escape is cast from the graveyard,
	// exiling `exile` cards.
	altCost string
	exile   int
	// mana is what the spell is paid with, when that matters.
	mana string
	// onto is the copied creature's oracle ID.
	onto string
}

// castOnto casts the spell and lets it enter as a copy: of Essence of the Wild
// by its static, of `onto` by the Clone's own choice, or of `onto` by a Mystic
// Reflection cast in response.
func (e copyTextEntry) castOnto(t *testing.T) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	onto := effectstest.B12Push(g, me.ID, "The Copied One", "Artifact Creature — Bear", e.onto, 2, 2)
	params := game.CastSpellParams{AlternativeCost: e.altCost}
	var id uuid.UUID
	if e.altCost == game.AltCostKeyEscape {
		effectstest.PushCatalogPermanent(g, me.ID, "Underworld Breach", "Enchantment", "27e0948b-9916-473b-8d8c-a51bdfbc7457", false)
		id = effectstest.PushToGraveyard(g, me, game.Card{Name: e.name, TypeLine: e.typeLine, ManaCost: e.cost, OracleID: e.oracle, Power: 1, Toughness: 1})
		params.FromZone, params.AltCostIDs = "graveyard", effectstest.SeedGraveyardFodder(t, g, e.exile)
	} else {
		id = effectstest.HandCardFull(me, e.name, e.typeLine, e.cost, e.oracle, nil)
	}
	if e.mana != "" {
		effectstest.FloatForTest(g, me, e.mana)
		params.Strict = true
	}
	if err := g.CastSpell(me.ID, id, params); err != nil {
		t.Fatalf("cast %s: %v", e.name, err)
	}
	switch {
	case e.oracle == effectstest.OracleClone:
		effectstest.ResolveWithCopyChoice(t, g, onto)
	case e.onto != copyTextEssence:
		effectstest.CastCatalogSpell(t, g, "Mystic Reflection", "Instant", copyTextMystic, effectstest.CardTarget(onto))
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := g.LookupCardForEffect(id); !ok || c.Name != "The Copied One" {
		t.Fatalf("%s entered as %q", e.name, c.Name)
	}
	return g, id
}

// CR 614.12, 616.1f: "a creature that would normally enter with counters on it
// will enter as an Essence of the Wild with no counters" (ruling). Escape's,
// impending's and sunburst's counters are such text as well. The copied card's
// text applies instead: a creature that escaped enters with the counters of the
// "escapes with" ability it copied (CR 702.138b, 702.138c).
func TestACreatureEnteringAsACopyLosesItsOwnEscapeImpendingAndSunburstCounters(t *testing.T) {
	typhon := copyTextEntry{name: "Voracious Typhon", typeLine: "Creature — Snake Beast", cost: "{2}{G}{G}", oracle: copyTextTyphon, altCost: "escape", exile: 4}
	chimera := copyTextEntry{name: "Loathsome Chimera", typeLine: "Creature — Chimera", cost: "{2}{G}", oracle: copyTextChimera, altCost: "escape", exile: 3}
	overlord := copyTextEntry{name: "Overlord of the Hauntwoods", typeLine: "Enchantment Creature — Avatar Horror", cost: "{3}{G}{G}", oracle: copyTextOverlord, altCost: "impending"}
	oracle := copyTextEntry{name: "Etched Oracle", typeLine: "Artifact Creature — Wizard", cost: "{4}", oracle: effectstest.EtchedOracleOracle, mana: "WUBR"}
	bear := copyTextEntry{name: "Grizzly Bears", typeLine: "Creature — Bear", cost: "{1}{G}", mana: "RG"}
	for _, tc := range []struct {
		entry copyTextEntry
		onto  string
		kind  string
		want  int
	}{
		{typhon, "", game.CounterPlusOne, 0},
		{typhon, copyTextEssence, game.CounterPlusOne, 0},
		{chimera, copyTextTyphon, game.CounterPlusOne, 3},
		{overlord, "", game.CounterTime, 0},
		{overlord, copyTextOverlord, game.CounterTime, 0},
		{oracle, "", game.CounterPlusOne, 0},
		{oracle, copyTextEssence, game.CounterPlusOne, 0},
		{bear, effectstest.EtchedOracleOracle, game.CounterPlusOne, 2},
	} {
		tc.entry.onto = tc.onto
		g, id := tc.entry.castOnto(t)
		if got := effectstest.CounterCount(g, id, tc.kind); got != tc.want {
			t.Errorf("%s entering as %q has %d %s counters, want %d", tc.entry.name, tc.onto, got, tc.kind, tc.want)
		}
	}
}

// "If another creature enters the battlefield as a copy of Chamber Sentry,
// consider what mana was spent to cast that creature to determine how many
// +1/+1 counters it enters with" (ruling; CR 707.5). Sunburst reads the same
// mana, and "escapes with" reads whether the Clone escaped (CR 702.138b).
func TestACloneCountsItsOwnManaAndEscapeForTheCardItCopies(t *testing.T) {
	const chamberSentry, hangarback = "65f8e726-be50-49ee-96fc-d3a2080d7b8c", "dde55256-5259-44e7-a267-fca45a7f0d04"
	clone := copyTextEntry{name: "Clone", typeLine: "Creature — Shapeshifter", cost: "{3}{U}", oracle: effectstest.OracleClone, mana: "WUBR"}
	escaped := clone
	escaped.altCost, escaped.exile, escaped.mana = "escape", 3, ""
	for _, tc := range []struct {
		entry copyTextEntry
		onto  string
		want  int
	}{
		{clone, effectstest.EtchedOracleOracle, 4},
		{clone, chamberSentry, 4},
		{clone, hangarback, 0},
		{clone, copyTextTyphon, 0},
		{escaped, copyTextTyphon, 3},
	} {
		tc.entry.onto = tc.onto
		g, id := tc.entry.castOnto(t)
		if got := effectstest.CounterCount(g, id, game.CounterPlusOne); got != tc.want {
			t.Errorf("a Clone (%q) of %s has %d +1/+1 counters, want %d", tc.entry.altCost, tc.onto, got, tc.want)
		}
	}
}

// "Return the permanent this spell becomes to its owner's hand" (dash, CR
// 702.109a), blitz's sacrifice (CR 702.152a) and warp's exile (CR 702.185a) are
// abilities of the spell, so they hold for the copy it entered as. Haste and
// evoke's sacrifice are the permanent's own (CR 702.74a), and are gone.
func TestADashedBlitzedOrWarpedCreatureStillLeavesAfterEnteringAsACopy(t *testing.T) {
	for _, tc := range []struct {
		entry copyTextEntry
		in    func(g *game.Game, p *game.Player, id uuid.UUID) bool
	}{
		{copyTextEntry{name: "Zurgo Bellstriker", typeLine: "Legendary Creature — Orc Warrior", cost: "{R}", oracle: "46808926-d95b-4313-89d1-6bdfe13fcb77", altCost: "dash"},
			func(_ *game.Game, p *game.Player, id uuid.UUID) bool { return p.Hand.Contains(id) }},
		{copyTextEntry{name: "Riveteers Decoy", typeLine: "Creature — Human Warrior", cost: "{4}{G}", oracle: "1c4918e6-3810-458e-a11b-949bbc43e7cc", altCost: "blitz"},
			func(_ *game.Game, p *game.Player, id uuid.UUID) bool { return p.Graveyard.Contains(id) }},
		{copyTextEntry{name: "Quantum Riddler", typeLine: "Creature — Sphinx", cost: "{3}{U}{U}", oracle: "58582fac-4c42-4a1c-9ab1-4a892b500da4", altCost: "warp"},
			func(g *game.Game, _ *game.Player, id uuid.UUID) bool { return g.Exile.Contains(id) }},
		{copyTextEntry{name: "Mulldrifter", typeLine: "Creature — Elemental", cost: "{4}{U}", oracle: "24d0f5e7-0d9e-4b76-900e-a7274e80312d", altCost: "evoke"},
			func(g *game.Game, _ *game.Player, id uuid.UUID) bool { return g.Battlefield.Contains(id) }},
	} {
		g, id := tc.entry.castOnto(t)
		me := g.Seats[g.Turn.ActiveSeat]
		if effectstest.HasKeywordOf(g, id, "haste") {
			t.Errorf("%s has haste as a copy of a creature without it", tc.entry.name)
		}
		effectstest.AdvanceToEndStep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if !tc.in(g, me, id) {
			t.Errorf("%s (%s) is not where its spell's text leaves it after the end step", tc.entry.name, tc.entry.altCost)
		}
	}
}
