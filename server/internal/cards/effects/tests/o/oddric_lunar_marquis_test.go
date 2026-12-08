package testso

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// oddric_lunar_marquis_test.go — Oddric, Lunar Marquis (S82 seam S10-14,
// #6479): at the beginning of each combat, every listed ability a creature
// you control has is given to every creature you control until end of
// turn, read through the layered view; devoid makes the creatures
// colourless (the Q23 reading) and ingest is the engine keyword.

const oddricOracle = "99db3404-1b0e-4d31-8781-b12b01ee68f6"

func oddricPush(g *game.Game, owner uuid.UUID, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), owner, owner
	return effectstest.PushBattlefieldCardWithTimestamp(g, c)
}

// oddricResolveAtCombat walks into the beginning of combat and resolves
// everything that triggered there.
func oddricResolveAtCombat(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOddricIsFullWithItsQ23Reading(t *testing.T) {
	spec, ok := effects.Lookup(oddricOracle)
	if !ok {
		t.Fatal("Oddric is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
		t.Errorf("completeness %v, reading %v, caveats %v; want Full with one reading caveat", spec.Completeness, spec.CaveatIsReading, spec.Caveats)
	}
}

func TestOddricSharesListedKeywordsAmongYourCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Oddric, Lunar Marquis", "Legendary Creature — Human Soldier", oddricOracle, false)
	rider := oddricPush(g, me.ID, game.Card{Name: "Rider", TypeLine: "Creature — Human Knight", Power: 2, Toughness: 2,
		Keywords: []string{"fear", "islandwalk", game.KeywordIngest, "flying"}})
	bear := oddricPush(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, ManaCost: "{1}{G}"})
	theirs := oddricPush(g, opp.ID, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	oddricResolveAtCombat(t, g)

	for _, kw := range []string{"fear", "islandwalk", game.KeywordIngest} {
		if !effectstest.EffectiveAbilitiesContain(t, g, bear, kw) {
			t.Errorf("the Bear lacks %s", kw)
		}
		if effectstest.EffectiveAbilitiesContain(t, g, theirs, kw) {
			t.Errorf("an opponent's creature gained %s", kw)
		}
	}
	// Ingest is cumulative: the Rider gains a second instance.
	if c := effectstest.LayeredCard(t, g, rider); game.IngestCount(&c) != 2 {
		t.Errorf("the Rider has %d ingest instances, want 2", game.IngestCount(&c))
	}
	// Not listed, and not had: no flying, banding or devoid.
	for _, kw := range []string{"flying", game.KeywordBanding, game.KeywordDevoid} {
		if effectstest.EffectiveAbilitiesContain(t, g, bear, kw) {
			t.Errorf("the Bear gained %s, which is not shared", kw)
		}
	}
	if cols := effectstest.EffectiveColors(t, g, bear); !slices.Equal(cols, []string{"G"}) {
		t.Errorf("the Bear is %v with no devoid shared, want green", cols)
	}

	// Until end of turn.
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "fear") {
		t.Error("the Bear still has fear after the turn ended")
	}
}

// Devoid (the Q23 reading), changeling and the Spawn's mana ability.
func TestOddricSharesDevoidChangelingAndTheSpawnManaAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Oddric, Lunar Marquis", "Legendary Creature — Human Soldier", oddricOracle, false)
	oddricPush(g, me.ID, game.Card{Name: "Drone", TypeLine: "Creature — Eldrazi Drone", Power: 1, Toughness: 1, ManaCost: "{1}{U}",
		Keywords: []string{game.KeywordDevoid, game.KeywordChangeling}})
	effectstest.PushToken(g, me.ID, effects.EldraziSpawnToken())
	bear := oddricPush(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, ManaCost: "{1}{G}"})

	hasSac := func() bool {
		c := effectstest.LayeredCard(t, g, bear)
		for _, a := range game.ManaAbilitiesOf(&c) {
			if a.SacrificeCost && a.Produced == "{C}" && !a.TapCost {
				return true
			}
		}
		return false
	}
	if hasSac() {
		t.Fatal("the Bear has the Spawn's mana ability before Oddric triggered")
	}
	oddricResolveAtCombat(t, g)

	if cols := effectstest.EffectiveColors(t, g, bear); len(cols) != 0 {
		t.Errorf("the Bear is %v after gaining devoid, want colourless", cols)
	}
	c := effectstest.LayeredCard(t, g, bear)
	if !game.HasAllCreatureTypes(&c) || !c.HasSubtype("Elf") {
		t.Error("the Bear gained changeling but is not every creature type")
	}
	if !hasSac() {
		t.Error("the Bear lacks \"Sacrifice this creature: Add {C}.\"")
	}
}

// Nothing to share: the trigger changes nothing.
func TestOddricWithNothingToShareGrantsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Oddric, Lunar Marquis", "Legendary Creature — Human Soldier", oddricOracle, false)
	bear := oddricPush(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Keywords: []string{"trample"}})
	oddricResolveAtCombat(t, g)
	c := effectstest.LayeredCard(t, g, bear)
	if got := game.AbilityTokensOf(&c); !slices.Equal(got, []string{"trample"}) {
		t.Errorf("the Bear has %v, want only its own trample", got)
	}
}
