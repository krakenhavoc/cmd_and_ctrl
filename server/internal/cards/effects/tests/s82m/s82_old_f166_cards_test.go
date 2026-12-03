package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f166Rocker = "e402664d-b9ae-4b18-a4a0-b7e8033dd9b3"
	f166Maro   = "4efc68ba-6366-4e3c-8539-4cde0cc45e82"
	f166Wizard = "29ef75e2-e3c9-4491-8345-b40ff39caadd"
)

func TestF166CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f166Rocker: "The Karfell Rocker", f166Maro: "The Water Maro", f166Wizard: "The Unknown Wizard",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF166NameHasWord(t *testing.T) {
	for _, tc := range []struct {
		name string
		want bool
	}{{"Cunning Maro", true}, {"Maro", true}, {"Maro-Sorcerer", false}, {"Cunning Maro, Deluxe", true}, {"Maroon Guard", false}, {"Cuckoo", false}} {
		if got := effects.F166NameHasWord(tc.name, "Maro"); got != tc.want {
			t.Errorf("F166NameHasWord(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestF166KarfellRockerDrawsForLoudSpellsOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	effectstest.B7Put(g, me.ID, "The Karfell Rocker", "Legendary Creature — Human Bard", f166Rocker, 2, 3)
	effectstest.TrekB48Library(me, game.Card{Name: "A", TypeLine: "Instant"}, game.Card{Name: "B", TypeLine: "Instant"}, game.Card{Name: "C", TypeLine: "Instant"})
	cast := func(name, cost string) int {
		t.Helper()
		effectstest.FloatForTest(g, me, "CCCCCC")
		before := len(me.Library.Cards)
		effectstest.CastFromHandForTest(t, g, me, name, "Sorcery", cost, "", game.CastSpellParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
		return before - len(me.Library.Cards)
	}
	if n := cast("Two Words", "{1}"); n != 0 {
		t.Errorf("a quiet spell drew %d", n)
	}
	if n := cast("Three Whole Words", "{1}"); n != 1 {
		t.Errorf("a three-word name drew %d, want 1", n)
	}
	if n := cast("Big", "{5}"); n != 1 {
		t.Errorf("a mana value 5 spell drew %d, want 1", n)
	}
	if n := cast("Four", "{4}"); n != 0 {
		t.Errorf("a mana value 4 spell drew %d", n)
	}
}

func TestF166WaterMaroCountsTokensAndMaroNamedPermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	maro := effectstest.B7Put(g, me.ID, "The Water Maro", "Legendary Creature — Elemental", f166Maro, 0, 0)
	put := func(owner uuid.UUID, name, typeLine string) {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Owner: owner, Controller: owner})
	}
	put(me.ID, "Goblin", "Token Creature — Goblin")
	put(me.ID, "Cunning Maro", "Creature — Elemental")
	put(me.ID, "Maro Token", "Token Creature — Elemental")
	put(me.ID, "Maroon", "Creature — Bear")
	put(them.ID, "Theirs", "Token Creature — Goblin")
	// The Maro itself, a token, Cunning Maro and the Maro token: its own name has the word.
	if p, tt := effectstest.PtOf(t, g, maro); p != 4 || tt != 4 {
		t.Errorf("The Water Maro is %d/%d, want 4/4", p, tt)
	}
}

func TestF166WaterMaroCastMakesANonlegendaryTokenCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "The Water Maro", "Legendary Creature — Elemental", f166Maro, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var real, token int
	for _, c := range g.Battlefield.Cards {
		if c.Name != "The Water Maro" || c.Controller != me.ID {
			continue
		}
		if c.IsToken() {
			token++
			if c.HasSupertype("legendary") {
				t.Error("the token copy is legendary")
			}
		} else {
			real++
		}
	}
	if real != 1 || token != 1 {
		t.Errorf("the battlefield has %d Maros and %d token copies, want 1 and 1", real, token)
	}
}

func TestF166UnknownWizardTakesALegendaryPlaytestCardAndReducesPlaytestSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Library.Cards = nil })
	legendaryPlaytest := game.Card{Name: "Legend", TypeLine: "Legendary Creature — Elf", Power: 1, Toughness: 1, Printed: &game.PrintedFacts{PromoTypes: []string{"playtest"}}}
	plainLegend := game.Card{Name: "Plain Legend", TypeLine: "Legendary Creature — Elf", Power: 1, Toughness: 1}
	playtestOnly := game.Card{Name: "Playtest", TypeLine: "Creature — Elf", Power: 1, Toughness: 1, Printed: &game.PrintedFacts{PromoTypes: []string{"playtest"}}}
	var cs []game.Card
	cs = append(cs, plainLegend, playtestOnly, legendaryPlaytest)
	for i := 0; i < 9; i++ {
		cs = append(cs, game.Card{Name: "Filler", TypeLine: "Instant"})
	}
	lib := effectstest.TrekB48Library(me, cs...)
	effectstest.CastCatalogSpell(t, g, "The Unknown Wizard", "Legendary Creature — Human Wizard", f166Wizard, nil)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.LatestChooseCards(g, me.ID)
	if ch == nil {
		t.Fatal("no pick")
	}
	if err := g.ResolveChooseCards(ch.ID, me.ID, []uuid.UUID{lib[0]}); err == nil {
		t.Error("a legendary card that is not a playtest card was accepted")
	}
	if err := g.ResolveChooseCards(ch.ID, me.ID, []uuid.UUID{lib[1]}); err == nil {
		t.Error("a playtest card that is not legendary was accepted")
	}
	if err := g.ResolveChooseCards(ch.ID, me.ID, []uuid.UUID{lib[2]}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(lib[2]) {
		t.Error("the legendary playtest card is not on the battlefield")
	}
	// Eminence: another playtest spell costs {1} less; a plain one does not.
	effectstest.ToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Cheap", TypeLine: "Sorcery", ManaCost: "{1}", Owner: me.ID, Controller: me.ID, Printed: &game.PrintedFacts{PromoTypes: []string{"playtest"}}})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("a playtest spell was not made cheaper: %v", err)
	}
}
