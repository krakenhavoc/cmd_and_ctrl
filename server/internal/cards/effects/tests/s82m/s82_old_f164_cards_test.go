package testss82m

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f164Chic     = "23d8a960-e911-480b-84ae-62e6919ef513"
	f164Crux     = "e8446c97-6760-452f-9bdd-53fdd1fdf391"
	f164Gen      = "85014e2f-668d-4814-ae9e-be511e036421"
	f164Atlanta  = "f0e46721-580e-4b6f-acef-a39186f07545"
	f164Designer = "7c996399-29e5-463a-af70-36856863bce9"
)

func TestF164CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f164Chic: "Chic", f164Chic + "#1": "Ago", f164Crux: "Crux of Mirrodin", f164Gen: "Gen, Confider of Ages",
		f164Atlanta: "Lord of Atlanta", f164Designer: "Magic Designer",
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

func TestF164PrintedHistoryFacts(t *testing.T) {
	c := game.Card{Printed: &game.PrintedFacts{OriginalSet: "mrd", PrintingSets: 5, ReleasedAt: "2003-10-02"}}
	if !c.PrintedOriginallyInSet("MRD") || c.PrintedOriginallyInSet("som") {
		t.Error("originally printed in")
	}
	if c.PrintedReleaseYear() != 2003 || !c.PrintedInAtLeastSets(5) || c.PrintedInAtLeastSets(6) {
		t.Error("year or set count")
	}
	var none game.Card
	if none.PrintedOriginallyInSet("mrd") || none.PrintedReleaseYear() != 0 || none.PrintedInAtLeastSets(1) {
		t.Error("a card with no printing has a history")
	}
}

func TestF164GenCountsDifferentYearsOfOtherNontokenPermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	gen := effectstest.B7Put(g, me.ID, "Gen, Confider of Ages", "Legendary Creature — Human Wizard", f164Gen, 0, 0)
	put := func(owner uuid.UUID, name, released string, token bool) {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Artifact", Owner: owner, Controller: owner}
		if token {
			c.TypeLine = "Token Artifact"
		}
		if released != "" {
			c.Printed = &game.PrintedFacts{ReleasedAt: released}
		}
		effectstest.PushBattlefieldCardWithTimestamp(g, c)
	}
	put(me.ID, "A", "1993-08-05", false)
	put(me.ID, "B", "1993-12-01", false)
	put(me.ID, "C", "2004-10-01", false)
	put(me.ID, "D", "", false)
	put(me.ID, "Token", "2010-01-01", true)
	put(them.ID, "Theirs", "2020-01-01", false)
	if p, tt := effectstest.PtOf(t, g, gen); p != 2 || tt != 2 {
		t.Errorf("Gen is %d/%d, want 2/2 (1993 and 2004)", p, tt)
	}
}

func TestF164LordOfAtlantaPumpsAndGrantsTownwalkToMerfolkAndPlaytestCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lord := effectstest.B7Put(g, me.ID, "Lord of Atlanta", "Creature — Merfolk Gamer", f164Atlanta, 2, 2)
	fish := effectstest.B12Creature(g, me.ID, "Fish", "Creature — Merfolk", 1, 1)
	plain := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	playtest := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Test Bear", TypeLine: "Creature — Bear",
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID, Printed: &game.PrintedFacts{PromoTypes: []string{"playtest"}}})
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Their Fish", "Creature — Merfolk", 1, 1)
	for id, want := range map[uuid.UUID]int{fish: 2, playtest: 2, plain: 1, theirs: 1, lord: 2} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("%v has power %d, want %d", id, p, want)
		}
	}
	if !effectstest.HasKeywordOf(g, fish, "townwalk") || !effectstest.HasKeywordOf(g, playtest, "townwalk") {
		t.Error("a Merfolk or playtest creature lacks townwalk")
	}
	if effectstest.HasKeywordOf(g, plain, "townwalk") || effectstest.HasKeywordOf(g, lord, "townwalk") {
		t.Error("another creature, or the lord, has townwalk")
	}
}

func TestF164CruxDestroysByOriginalSet(t *testing.T) {
	for mode, want := range map[int]map[string]bool{0: {"old": true}, 1: {"new": true}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		mk := func(name, typeLine, orig string) uuid.UUID {
			c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Owner: me.ID, Controller: me.ID}
			if orig != "" {
				c.Printed = &game.PrintedFacts{OriginalSet: orig, SetCode: "zzz"}
			}
			return effectstest.PushBattlefieldCardWithTimestamp(g, c)
		}
		ids := map[string]uuid.UUID{
			"old": mk("Old", "Artifact", "dst"), "new": mk("New", "Artifact", "nph"), "land": mk("Old Land", "Land", "mrd"),
			"other": mk("Other", "Artifact", "lea"), "bare": mk("Bare", "Artifact", ""),
		}
		effectstest.CastCatalogSpellWithModes(t, g, "Crux of Mirrodin", "Sorcery", f164Crux, []int{mode})
		effectstest.PassPriorityAroundTable(t, g)
		for name, id := range ids {
			if gone := !g.Battlefield.Contains(id); gone != want[name] {
				t.Errorf("mode %d: %s destroyed = %v, want %v", mode, name, gone, want[name])
			}
		}
	}
}

func TestF164ChicCountersGrantsHexproofAndDrawsForALongName(t *testing.T) {
	for _, tc := range []struct {
		name string
		draw bool
	}{{"Bear", false}, {"Fifteen Lettersx!", true}, {"Fourteen Letter", false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.TrekB48Library(me, game.Card{Name: "Top", TypeLine: "Instant"})
		target := effectstest.B12Creature(g, me.ID, tc.name, "Creature — Bear", 1, 1)
		before := len(me.Hand.Cards)
		effectstest.CastCatalogSpell(t, g, "Chic", "Instant", f164Chic, []game.TargetRef{{Kind: game.TargetCard, ID: target}})
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.CounterCountOf(t, g, target, game.CounterPlusOne) != 1 || !effectstest.HasKeywordOf(g, target, "hexproof") {
			t.Errorf("%s: no counter or no hexproof", tc.name)
		}
		if drew := len(me.Hand.Cards) > before; drew != tc.draw {
			t.Errorf("%s: drew = %v, want %v", tc.name, drew, tc.draw)
		}
	}
}

func TestF164AgoPutsACreatureOnTopOfItsOwnersLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	target := effectstest.B12Creature(g, g.Seats[1].ID, "Bear", "Creature — Bear", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Ago", "Instant", f164Chic+"#1", []game.TargetRef{{Kind: game.TargetCard, ID: target}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(target) || len(g.Seats[1].Library.Cards) == 0 || g.Seats[1].Library.Cards[len(g.Seats[1].Library.Cards)-1].InstanceID != target {
		t.Error("the creature is not on top of its owner's library")
	}
	_ = me
}

func TestF164MagicDesignerTakesAPlaytestCardFromTheTopTen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Library.Cards = nil })
	var cs []game.Card
	for i := 0; i < 12; i++ {
		c := game.Card{Name: fmt.Sprintf("Card %d", i), TypeLine: "Instant"}
		if i == 3 || i == 11 {
			c.Printed = &game.PrintedFacts{PromoTypes: []string{"playtest"}}
		}
		cs = append(cs, c)
	}
	lib := effectstest.TrekB48Library(me, cs...)
	effectstest.CastCatalogSpell(t, g, "Magic Designer", "Creature — Human Gamer", f164Designer, nil)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.LatestChooseCards(g, me.ID)
	if ch == nil {
		t.Fatal("no pick")
	}
	if err := g.ResolveChooseCards(ch.ID, me.ID, []uuid.UUID{lib[0]}); err == nil {
		t.Error("a non-playtest card was accepted")
	}
	if err := g.ResolveChooseCards(ch.ID, me.ID, []uuid.UUID{lib[11]}); err == nil {
		t.Error("a playtest card below the top ten was accepted")
	}
	if err := g.ResolveChooseCards(ch.ID, me.ID, []uuid.UUID{lib[3]}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(lib[3]) {
		t.Error("the playtest card is not in hand")
	}
	if n := len(me.Library.Cards); n != 11 {
		t.Errorf("library has %d cards, want 11", n)
	}
}
